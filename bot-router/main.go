package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	tgbotapi "github.com/go-telegram-bot-api/telegram-bot-api/v5"
)

type Config struct {
	BotToken      string
	AdminChatID   int64
	CommanderURL  string
	ReporterURL   string
	CommunityURL  string
}

func loadConfig() Config {
	adminID := int64(0)
	fmt.Sscanf(os.Getenv("TELEGRAM_CHAT_ID"), "%d", &adminID)
	return Config{
		BotToken:     os.Getenv("TELEGRAM_BOT_TOKEN"),
		AdminChatID:  adminID,
		CommanderURL: getEnv("COMMANDER_URL", "http://commander:8081"),
		ReporterURL:  getEnv("REPORTER_URL", "http://reporter:8082"),
		CommunityURL: getEnv("COMMUNITY_URL", "http://community:8083"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func proxyPost(url string, payload map[string]string) (string, error) {
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("service unavailable: %w", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	// Try to extract "result" field (community agent returns JSON)
	var parsed map[string]interface{}
	if json.Unmarshal(b, &parsed) == nil {
		if result, ok := parsed["result"].(string); ok {
			return result, nil
		}
	}
	return string(b), nil
}

func handleCommand(cfg Config, bot *tgbotapi.BotAPI, msg *tgbotapi.Message) {
	cmd := msg.Command()
	args := msg.CommandArguments()
	var reply string

	switch cmd {
	// Commander
	case "post_ig":
		r, err := proxyPost(cfg.CommanderURL+"/post/instagram", map[string]string{"caption": args})
		if err != nil { reply = "❌ commander unavailable" } else { reply = r }
	case "post_tt":
		r, err := proxyPost(cfg.CommanderURL+"/post/tiktok", map[string]string{"caption": args})
		if err != nil { reply = "❌ commander unavailable" } else { reply = r }
	case "schedule_ig":
		parts := strings.SplitN(args, " ", 2)
		payload := map[string]string{}
		if len(parts) == 2 { payload["caption"] = parts[0]; payload["time"] = parts[1] } else { payload["caption"] = args }
		r, err := proxyPost(cfg.CommanderURL+"/schedule/instagram", payload)
		if err != nil { reply = "❌ commander unavailable" } else { reply = r }
	case "status":
		r, err := proxyPost(cfg.CommanderURL+"/status", map[string]string{})
		if err != nil { reply = "❌ commander unavailable" } else { reply = r }

	// Reporter
	case "kpi":
		r, err := proxyPost(cfg.ReporterURL+"/kpi", map[string]string{})
		if err != nil { reply = "❌ reporter unavailable" } else { reply = r }
	case "report":
		r, err := proxyPost(cfg.ReporterURL+"/report", map[string]string{})
		if err != nil { reply = "❌ reporter unavailable" } else { reply = r }
	case "alert_on":
		r, err := proxyPost(cfg.ReporterURL+"/alert/on", map[string]string{})
		if err != nil { reply = "❌ reporter unavailable" } else { reply = r }

	// Community
	case "tips":
		r, err := proxyPost(cfg.CommunityURL+"/tips", map[string]string{})
		if err != nil { reply = "❌ community unavailable" } else { reply = r }
	case "caption":
		r, err := proxyPost(cfg.CommunityURL+"/caption", map[string]string{"topic": args})
		if err != nil { reply = "❌ community unavailable" } else { reply = r }
	case "dm":
		parts := strings.SplitN(args, " ", 2)
		payload := map[string]string{}
		if len(parts) == 2 { payload["tier"] = parts[0]; payload["username"] = parts[1] }
		r, err := proxyPost(cfg.CommunityURL+"/dm", payload)
		if err != nil { reply = "❌ community unavailable" } else { reply = r }
	case "faq":
		r, err := proxyPost(cfg.CommunityURL+"/faq", map[string]string{"question": args})
		if err != nil { reply = "❌ community unavailable" } else { reply = r }

	case "start", "help":
		reply = `🤖 *Syumra AI Agent*

*Commander:*
/post\_ig <caption> — Post to Instagram
/post\_tt <caption> — Post to TikTok
/schedule\_ig <caption> <time> — Schedule IG post
/status — Last 3 posts status

*Reporter:*
/kpi — Live KPI vs targets
/report — Daily digest
/alert\_on — Enable daily auto-report

*Community:*
/tips — Generate Umrah tip
/caption <topic> — Draft IG caption
/dm <tier> <username> — Influencer DM
/faq <question> — Answer Umrah FAQ`

	default:
		reply = fmt.Sprintf("❓ Unknown command: /%s\nSend /help for available commands.", cmd)
	}

	m := tgbotapi.NewMessage(msg.Chat.ID, reply)
	m.ParseMode = "Markdown"
	bot.Send(m)
}

func main() {
	cfg := loadConfig()
	if cfg.BotToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is required")
	}

	bot, err := tgbotapi.NewBotAPI(cfg.BotToken)
	if err != nil {
		log.Fatalf("failed to create bot: %v", err)
	}
	bot.Debug = false
	log.Printf("✅ Bot authorized: @%s", bot.Self.UserName)

	u := tgbotapi.NewUpdate(0)
	u.Timeout = 60
	updates := bot.GetUpdatesChan(u)

	for update := range updates {
		if update.Message == nil || !update.Message.IsCommand() {
			continue
		}
		// Admin-only gate
		if update.Message.Chat.ID != cfg.AdminChatID {
			log.Printf("⛔ Ignored message from chat_id=%d", update.Message.Chat.ID)
			continue
		}
		go handleCommand(cfg, bot, update.Message)
	}
}
