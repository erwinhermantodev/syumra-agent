// Package outreach implements Agent 3 — Influencer Outreach.
// Agent Layer — orchestrates prospect finding, DM writing, and CRM tracking.
package outreach

import (
	"fmt"
	"strings"
	"time"

	"github.com/syumra/agent/integrations/ollama"
)

// Agent orchestrates influencer outreach sub-agents.
type Agent struct {
	llm *ollama.Client
}

// New creates an Outreach Agent.
func New(llm *ollama.Client) *Agent {
	return &Agent{llm: llm}
}

// --- prospector.go logic ---

// Prospect represents a potential influencer target.
type Prospect struct {
	Username    string
	Tier        string // nano | micro | macro
	Topic       string
	EstFollowers string
}

// FindProspects returns a seeded list of prospect profiles by relevant hashtags.
// In production this would scrape hashtag feeds via the IG API.
func (a *Agent) FindProspects() []Prospect {
	return []Prospect{
		{Username: "umroh.id", Tier: "nano", Topic: "umrah tips", EstFollowers: "5K-10K"},
		{Username: "jamaahumbrah", Tier: "micro", Topic: "umrah journey", EstFollowers: "20K-50K"},
		{Username: "panduan.haji", Tier: "nano", Topic: "haji umrah guide", EstFollowers: "8K-15K"},
		{Username: "muslim.travel.id", Tier: "micro", Topic: "muslim travel", EstFollowers: "30K-80K"},
	}
}

// FormatProspectList formats the ranked prospect list for Telegram.
func (a *Agent) FormatProspectList() string {
	prospects := a.FindProspects()
	out := "📋 *Ranked Prospect List*\n_Ready for DM outreach — run /dm <tier> <username>_\n\n"
	for i, p := range prospects {
		out += fmt.Sprintf("%d. @%s [%s] — %s (~%s followers)\n", i+1, p.Username, p.Tier, p.Topic, p.EstFollowers)
	}
	out += "\n⚠️ HUMAN: Review and send DMs from your official account"
	return out
}

// --- dm_writer.go logic ---

// DMTier represents the tier-specific DM tone.
type DMTier string

const (
	TierNano  DMTier = "nano"
	TierMicro DMTier = "micro"
	TierMacro DMTier = "macro"
)

// GenerateDM creates a personalized influencer DM using Ollama.
func (a *Agent) GenerateDM(tier DMTier, username string) (string, error) {
	templates := map[DMTier]string{
		TierNano: fmt.Sprintf(`Buat DM Instagram casual untuk nano influencer @%s:
"Assalamu'alaikum kak @%s 👋 Saya dari tim Syumra, aplikasi panduan Umrah digital. Lihat konten umrah kakak dan masya Allah bagus! Mau kolaborasi? Kami kasih akses premium gratis + komisi per download. Boleh DM balik? 🤲"`, username, username),
		TierMicro: fmt.Sprintf(`Buat DM Instagram semi-formal untuk micro influencer @%s tentang partnership Syumra dengan tawaran: akses premium + komisi + co-branding konten Umrah.`, username),
		TierMacro: fmt.Sprintf(`Buat pesan partnership formal untuk macro influencer @%s tentang kerjasama konten dengan Syumra (platform panduan Umrah). Sertakan: partnership fee, akses platform, dukungan tim kreatif.`, username),
	}

	prompt, ok := templates[tier]
	if !ok {
		prompt = templates[TierNano]
	}

	result, err := a.llm.Generate(ollama.GenerateRequest{
		Prompt: prompt,
		System: "Kamu adalah social media manager Syumra. Buat DM yang personal, islami, dan persuasif.",
	})
	if err != nil {
		return "", fmt.Errorf("dm_writer: %w", err)
	}
	return result, nil
}

// --- crm.go logic ---

// OutreachRecord tracks a single DM outreach attempt.
type OutreachRecord struct {
	Username  string
	Tier      string
	Status    string // drafted | sent | replied | converted
	CreatedAt time.Time
	Notes     string
}

var crmLog []OutreachRecord

// LogOutreach records an outreach attempt.
func (a *Agent) LogOutreach(username, tier, status string) {
	crmLog = append([]OutreachRecord{{
		Username:  username,
		Tier:      tier,
		Status:    status,
		CreatedAt: time.Now(),
	}}, crmLog...)
	if len(crmLog) > 50 {
		crmLog = crmLog[:50]
	}
}

// FormatCRMStatus formats the CRM log for Telegram.
func (a *Agent) FormatCRMStatus() string {
	if len(crmLog) == 0 {
		return "📭 No outreach tracked yet. Run /prospect to find targets."
	}
	out := "📊 *Outreach CRM*\n\n"
	limit := 5
	if len(crmLog) < limit {
		limit = len(crmLog)
	}
	counts := map[string]int{}
	for _, r := range crmLog {
		counts[r.Status]++
	}
	out += fmt.Sprintf("Total: %d | Drafted: %d | Sent: %d | Replied: %d | Converted: %d\n\n",
		len(crmLog), counts["drafted"], counts["sent"], counts["replied"], counts["converted"])
	out += "*Recent:*\n"
	for _, r := range crmLog[:limit] {
		out += fmt.Sprintf("• @%s [%s] — %s @ %s\n", r.Username, r.Tier, r.Status, r.CreatedAt.Format("02 Jan"))
	}
	out += "\n⚠️ HUMAN: Update status after you send/receive replies"
	return strings.TrimSpace(out)
}
