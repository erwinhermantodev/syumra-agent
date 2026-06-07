// Package gateway implements the GATEWAY LAYER.
// Receives Telegram commands, enforces admin-only gate, and dispatches to agents.
package gateway

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
	"github.com/robfig/cron/v3"
	"github.com/syumra/agent/agents/analytics"
	"github.com/syumra/agent/agents/content"
	"github.com/syumra/agent/agents/outreach"
	"github.com/syumra/agent/integrations/instagram"
	"github.com/syumra/agent/integrations/knowledge"
	"github.com/syumra/agent/integrations/tiktok"
)

// Config holds all credentials and service URLs.
type Config struct {
	BotToken     string
	AdminChatID  int64
	CommunityURL string
}

// LoadConfig reads configuration from environment variables.
func LoadConfig() Config {
	var adminID int64
	fmt.Sscanf(os.Getenv("TELEGRAM_CHAT_ID"), "%d", &adminID)
	return Config{
		BotToken:     os.Getenv("TELEGRAM_BOT_TOKEN"),
		AdminChatID:  adminID,
		CommunityURL: getEnv("COMMUNITY_URL", "http://community:8083"),
	}
}

// Bot is the main gateway struct wiring all agents.
type Bot struct {
	cfg          Config
	api          *tgbotapi.BotAPI
	ig           *instagram.Client
	tt           *tiktok.Client
	contentAgent *content.Agent
	analytics    *analytics.Agent
	outreach     *outreach.Agent
	postLog      []postRecord
	postMu       sync.Mutex
	lastSnap     analytics.Snapshot
	snapMu       sync.RWMutex
	alertEnabled bool
}

type postRecord struct {
	Platform  string
	Caption   string
	Status    string
	CreatedAt time.Time
}

// New creates and connects the Bot to Telegram.
func New(cfg Config, ig *instagram.Client, tt *tiktok.Client,
	ca *content.Agent, ana *analytics.Agent, out *outreach.Agent) (*Bot, error) {

	api, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		return nil, fmt.Errorf("telegram auth: %w", err)
	}
	log.Printf("✅ Telegram bot authorized: @%s", api.Self.UserName)

	return &Bot{
		cfg:          cfg,
		api:          api,
		ig:           ig,
		tt:           tt,
		contentAgent: ca,
		analytics:    ana,
		outreach:     out,
	}, nil
}

// StartCron registers WIB-scheduled jobs.
func (b *Bot) StartCron() {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		loc = time.UTC
	}
	c := cron.New(cron.WithLocation(loc))
	c.AddFunc("0 8 * * *", func() {
		if !b.alertEnabled {
			return
		}
		b.snapMu.RLock()
		s := b.lastSnap
		b.snapMu.RUnlock()
		b.send(b.cfg.AdminChatID, b.analytics.FormatKPIReport(s))
	})
	c.AddFunc("0 9 * * *", func() {
		tip, err := b.contentAgent.DraftTip()
		if err != nil {
			b.send(b.cfg.AdminChatID, "⚠️ Tip generation failed: "+err.Error())
			return
		}
		b.send(b.cfg.AdminChatID, "💡 *Daily Tip — ready to post:*\n\n"+tip)
	})
	c.AddFunc("0 21 * * *", func() {
		b.snapMu.RLock()
		s := b.lastSnap
		b.snapMu.RUnlock()
		if s.IGPostsThisWeek < 2 {
			b.send(b.cfg.AdminChatID, "⚠️ Evening check: daily post target not met!\nRun /caption <topic> to draft content.")
		}
	})
	c.Start()
	log.Println("⏰ Cron scheduler started (WIB timezone)")
}

// Run starts the Telegram long-poll loop.
func (b *Bot) Run() {
	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := b.api.GetUpdatesChan(u)

	log.Println("🤖 Bot listening for commands...")
	for update := range updates {
		if update.Message == nil || !update.Message.IsCommand() {
			continue
		}
		// Admin-only gate — drop all non-admin messages silently
		if update.Message.Chat.ID != b.cfg.AdminChatID {
			log.Printf("⛔ Ignored chat_id=%d", update.Message.Chat.ID)
			continue
		}
		go b.dispatch(update.Message)
	}
}

// dispatch routes commands to the appropriate agent.
func (b *Bot) dispatch(msg *tgbotapi.Message) {
	cmd := msg.Command()
	args := strings.TrimSpace(msg.CommandArguments())
	chatID := msg.Chat.ID

	log.Printf("📥 Received command from admin: /%s %s", cmd, args)

	var reply string

	switch cmd {
	// === Agent 1: Content Factory ===
	case "research":
		r := b.contentAgent.Research()
		reply = fmt.Sprintf("🔍 *Research Results*\n\n*Keywords:* %s\n\n*Topics:* %s",
			strings.Join(r.Keywords, " · "), strings.Join(r.Topics, " · "))

	case "caption":
		if args == "" {
			args = "umrah"
		}
		topic := args
		b.send(chatID, "✍️ Drafting caption for: "+topic+"...")
		stopHB := b.heartbeat(chatID, "✍️ Caption")
		draft, err := b.contentAgent.DraftCaption(topic)
		stopHB()
		if err != nil {
			reply = "❌ caption: " + err.Error()
		} else {
			reply = draft.Caption
		}

	case "tip", "tips":
		b.send(chatID, "💡 Generating daily tip...")
		stopHB := b.heartbeat(chatID, "💡 Tips")
		tip, err := b.contentAgent.DraftTip()
		stopHB()
		if err != nil {
			reply = "❌ tips: " + err.Error()
		} else {
			reply = tip
		}

	case "schedule":
		reply = b.contentAgent.FormatSchedule()

	case "learn":
		if args == "" {
			reply = "❌ Penggunaan:\n• Auto-Learn: `/learn <topik>`\n• Manual: `/learn <topik> | <triggers> | <fakta>`"
			break
		}

		// Check if it's the manual or auto-learn path
		if !strings.Contains(args, "|") {
			// Auto-learn path
			topic := args
			b.send(chatID, "🔍 Scraping web and auto-generating Knowledge Base for: "+topic+"...")
			stopHB := b.heartbeat(chatID, "🔍 Auto-learning")
			res, err := b.contentAgent.AutoLearn(topic)
			stopHB()
			if err != nil {
				reply = "❌ Auto-Learn failed: " + err.Error()
				break
			}

			if err := knowledge.Learn(topic, res.Triggers, res.Facts); err != nil {
				reply = "❌ Gagal menyimpan KB: " + err.Error()
			} else {
				reply = fmt.Sprintf("✅ Knowledge Base otomatis diupdate!\n\nTopik: *%s*\nTriggers: _%s_\n\n*Fakta Terstruktur:*\n%s", topic, res.Triggers, res.Facts)
			}
		} else {
			// Manual path
			parts := strings.SplitN(args, "|", 3)
			if len(parts) < 3 {
				reply = "❌ Format manual salah.\nGunakan:\n`/learn <topik> | <trigger1, trigger2> | <fakta panjang>`"
				break
			}
			topic := strings.TrimSpace(parts[0])
			triggers := strings.TrimSpace(parts[1])
			facts := strings.TrimSpace(parts[2])

			b.send(chatID, "🔍 Researching and enriching facts for: "+topic+"...")
			enrichedFacts, err := b.contentAgent.EnrichFacts(topic, facts)
			if err != nil {
				reply = "❌ Enrichment failed: " + err.Error()
				break
			}

			if err := knowledge.Learn(topic, triggers, enrichedFacts); err != nil {
				reply = "❌ Gagal: " + err.Error()
			} else {
				reply = fmt.Sprintf("✅ Knowledge Base diupdate dengan data web!\nTopik: *%s*\nTriggers: _%s_", topic, triggers)
			}
		}

	// === Agent 2: Analytics & Insights ===
	case "kpi":
		b.send(chatID, "📊 Fetching live metrics...")
		snap, err := b.analytics.Collect()
		if err != nil {
			snap.Cached = true
		}
		b.snapMu.Lock()
		b.lastSnap = snap
		b.snapMu.Unlock()
		reply = b.analytics.FormatKPIReport(snap)

	case "report":
		b.send(chatID, "📈 Building full report...")
		snap, err := b.analytics.Collect()
		if err != nil {
			snap.Cached = true
		}
		b.snapMu.Lock()
		b.lastSnap = snap
		b.snapMu.Unlock()
		patterns := b.analytics.FindPatterns(snap)
		reply = b.analytics.FormatKPIReport(snap) + "\n\n" + b.analytics.FormatPatternReport(patterns)

	case "patterns":
		b.snapMu.RLock()
		snap := b.lastSnap
		b.snapMu.RUnlock()
		reply = b.analytics.FormatPatternReport(b.analytics.FindPatterns(snap))

	case "alert_on":
		b.alertEnabled = true
		reply = "✅ Daily KPI digest enabled at 08:00 WIB."

	case "alert_off":
		b.alertEnabled = false
		reply = "🔕 Daily KPI digest disabled."

	// === Agent 3: Influencer Outreach ===
	case "prospect":
		reply = b.outreach.FormatProspectList()

	case "dm":
		parts := strings.SplitN(args, " ", 2)
		tier := outreach.TierNano
		username := "influencer"
		if len(parts) >= 1 {
			tier = outreach.DMTier(parts[0])
		}
		if len(parts) >= 2 {
			username = parts[1]
		}
		b.send(chatID, fmt.Sprintf("✍️ Generating %s DM for @%s...", tier, username))
		stopHB := b.heartbeat(chatID, "✍️ DM")
		dm, err := b.outreach.GenerateDM(tier, username)
		stopHB()
		if err != nil {
			reply = "❌ dm: " + err.Error()
		} else {
			b.outreach.LogOutreach(username, string(tier), "drafted")
			reply = dm + "\n\n⚠️ HUMAN: Send this from your official @syumraid account"
		}

	case "crm":
		reply = b.outreach.FormatCRMStatus()

	// === Agent 4: Community (Python service) ===
	case "faq":
		if args == "" {
			reply = "❓ Usage: /faq <question>"
		} else {
			reply = b.proxyCommunity("/faq", map[string]string{"question": args})
		}

	// === Posting (IG / TikTok) ===
	case "post_ig":
		if args == "" {
			reply = "❌ Usage: /post_ig <topic or caption>"
			break
		}
		caption := args
		if len(args) < 50 {
			b.send(chatID, "✍️ Drafting caption for topic: "+args+"...")
			draft, err := b.contentAgent.DraftCaption(args)
			if err != nil {
				reply = "❌ caption draft failed: " + err.Error()
				break
			}
			caption = draft.Caption
		}
		b.send(chatID, "📸 Publishing to Instagram...")
		result, err := b.ig.Publish(instagram.PostRequest{Caption: caption})
		if err != nil {
			b.addPostLog("Instagram", caption, "failed")
			reply = "❌ IG publish failed: " + err.Error()
		} else {
			b.addPostLog("Instagram", caption, "published")
			reply = "✅ Post published to Instagram! ID: " + result.PostID
		}

	case "post_tt":
		if args == "" {
			reply = "❌ Usage: /post_tt <topic or caption>"
			break
		}
		caption := args
		if len(args) < 50 {
			b.send(chatID, "✍️ Drafting caption for topic: "+args+"...")
			draft, err := b.contentAgent.DraftCaption(args)
			if err != nil {
				reply = "❌ caption draft failed: " + err.Error()
				break
			}
			caption = draft.Caption
		}
		b.addPostLog("TikTok", caption, "queued")
		reply = b.tt.PreparePost(caption)

	case "status":
		reply = b.formatPostStatus()

	// === Help ===
	case "start", "help":
		reply = helpText

	default:
		reply = fmt.Sprintf("❓ Unknown: /%s\nSend /help for commands.", cmd)
	}

	if reply != "" {
		b.send(chatID, reply)
	}
}

func (b *Bot) proxyCommunity(path string, payload map[string]string) string {
	body, _ := json.Marshal(payload)
	resp, err := http.Post(b.cfg.CommunityURL+path, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "❌ community agent unavailable"
	}
	defer resp.Body.Close()
	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	if r, ok := result["result"].(string); ok {
		return r
	}
	return "❌ community response error"
}

func (b *Bot) send(chatID int64, text string) {
	m := tgbotapi.NewMessage(chatID, text)
	m.ParseMode = "Markdown"
	_, err := b.api.Send(m)
	if err != nil {
		log.Printf("⚠️ Markdown send failed (%v), retrying as plain text", err)
		m2 := tgbotapi.NewMessage(chatID, text)
		m2.ParseMode = ""
		_, err2 := b.api.Send(m2)
		if err2 != nil {
			log.Printf("❌ send failed entirely: %v", err2)
		}
	}
}

// heartbeat sends a "still generating" ping every 20s while the LLM is working.
// Call the returned stop() function when the LLM is done.
func (b *Bot) heartbeat(chatID int64, label string) (stop func()) {
	doneCh := make(chan struct{})
	go func() {
		ticker := time.NewTicker(20 * time.Second)
		defer ticker.Stop()
		elapsed := 0
		for {
			select {
			case <-doneCh:
				return
			case <-ticker.C:
				elapsed += 20
				b.send(chatID, fmt.Sprintf("⏳ %s — LLM still generating... (%ds)", label, elapsed))
			}
		}
	}()
	return func() { close(doneCh) }
}

func (b *Bot) addPostLog(platform, caption, status string) {
	b.postMu.Lock()
	defer b.postMu.Unlock()
	b.postLog = append([]postRecord{{platform, caption, status, time.Now()}}, b.postLog...)
	if len(b.postLog) > 20 {
		b.postLog = b.postLog[:20]
	}
}

func (b *Bot) formatPostStatus() string {
	b.postMu.Lock()
	defer b.postMu.Unlock()
	if len(b.postLog) == 0 {
		return "📭 No posts yet."
	}
	out := "📋 *Last posts:*\n"
	limit := 3
	if len(b.postLog) < limit {
		limit = len(b.postLog)
	}
	for _, p := range b.postLog[:limit] {
		caption := p.Caption
		if len(caption) > 40 {
			caption = caption[:40] + "..."
		}
		out += fmt.Sprintf("\n• [%s] %s — _%s_ @ %s", p.Platform, p.Status, caption, p.CreatedAt.Format("02 Jan 15:04"))
	}
	return out
}

const helpText = `🤖 *Syumra AI Agent*

*Agent 1 — Content Factory:*
/research — Trending Umrah keywords
/caption <topic> — Draft IG carousel caption
/tips — Generate daily Umrah tip
/schedule — Show optimal posting times

*Agent 2 — Analytics & Insights:*
/kpi — Live metrics vs Phase 1 targets
/report — Full report + pattern analysis
/patterns — Pattern findings only
/alert\_on | /alert\_off — Daily digest at 08:00 WIB

*Agent 3 — Influencer Outreach:*
/prospect — Ranked influencer prospect list
/dm <tier> <username> — Generate DM (nano/micro/macro)
/crm — Outreach tracking log

*Agent 4 — Community (Python + Ollama):*
/faq <question> — Answer Umrah FAQ

*Agent 5 — Knowledge Base:*
/learn <topik> | <triggers> | <fakta> — Tambah/Update KB

*Platform:*
/post\_ig <caption> — Post to Instagram
/post\_tt <caption> — Queue TikTok post
/status — Last 3 posts`

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
