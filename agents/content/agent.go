// Package content implements Agent 1 — Content Factory.
// Agent Layer — orchestrates research, drafting, and scheduling use-cases.
package content

import (
	"fmt"
	"strings"
	"time"

	"github.com/syumra/agent/integrations/ollama"
	"github.com/syumra/agent/integrations/search"
)

// Agent orchestrates content creation sub-agents.
type Agent struct {
	llm    *ollama.Client
	search *search.Client
}

// New creates a Content Factory Agent.
func New(llm *ollama.Client, s *search.Client) *Agent {
	return &Agent{llm: llm, search: s}
}

// --- researcher.go logic ---

// ResearchResult holds trending keyword data.
type ResearchResult struct {
	Keywords []string
	Topics   []string
}

// Research returns trending Umrah keywords and topics (static seed, extendable to API).
func (a *Agent) Research() ResearchResult {
	return ResearchResult{
		Keywords: []string{"tata cara umrah", "panduan umrah mandiri", "tips umrah hemat", "doa tawaf", "sa'i umrah"},
		Topics:   []string{"niat ihram", "tawaf", "sa'i", "tahalul", "ziarah madinah", "persiapan umrah"},
	}
}

// --- draft_writer.go logic ---

const syumraPersona = `Kamu adalah asisten konten Syumra — aplikasi panduan Umrah.
ATURAN WAJIB:
1. Hanya gunakan fakta yang ada dalam konteks yang diberikan.
2. JANGAN mengarang nama tempat, gerbang, atau fakta yang tidak ada dalam konteks.
3. Jika konteks tidak memiliki detail cukup, tulis: "Simpan post ini untuk info [topik] di Syumra!"
4. Bahasa Indonesia conversational, hangat, islami.
5. Output: HANYA caption Instagram — tidak perlu penjelasan tambahan.`

// DraftResult holds a generated caption with hashtags.
type DraftResult struct {
	Caption  string
	Hook     string
	Hashtags string
}

// DraftCaption generates an IG carousel caption using a RAG pipeline:
// 1. Search Wikipedia + DuckDuckGo for real facts about the topic
// 2. Inject facts as context into the Ollama prompt
// 3. LLM writes a caption grounded in real data, not hallucination
func (a *Agent) DraftCaption(topic string) (DraftResult, error) {
	// ── Step 1: Retrieve real-world context ───────────────────────────────
	results := a.search.Search(topic)
	ctx := search.FormatContext(results)

	// ── Step 2: Build grounded prompt ────────────────────────────────────
	var prompt string
	if ctx != "" {
		prompt = fmt.Sprintf(
			`%s

Berdasarkan informasi faktual di atas, buat caption Instagram carousel tentang: %s

Format:
🔥 [Hook 1-2 kalimat menarik berdasarkan fakta di atas]

📌 [3-4 fakta penting dan akurat, tiap poin 1 kalimat, pakai emoji]

💡 [CTA: simpan post ini atau download Syumra untuk panduan lengkap]

#umrah #umroh #syumra #panduan_umroh #masjidilharam #makkah #tipsumrah #jamaahumbrah

Bahasa Indonesia. HANYA gunakan fakta dari konteks di atas — jangan mengarang.`,
			ctx, topic)
	} else {
		// Fallback: no search results — use LLM knowledge only
		prompt = fmt.Sprintf(
			`Buat caption Instagram carousel tentang: %s

Format:
🔥 [Hook 1-2 kalimat]
📌 [3-4 poin penting pakai emoji]
💡 [CTA Syumra]
#umrah #umroh #syumra #masjidilharam #makkah #tipsumrah

Bahasa Indonesia. Padat dan akurat.`, topic)
	}

	// ── Step 3: Generate with Ollama ─────────────────────────────────────
	result, err := a.llm.Generate(ollama.GenerateRequest{Prompt: prompt, System: syumraPersona})
	if err != nil {
		return DraftResult{}, fmt.Errorf("draft_writer: %w", err)
	}
	return DraftResult{Caption: result, Hashtags: extractHashtags(result)}, nil
}

// DraftTip generates a single daily Umrah tip.
func (a *Agent) DraftTip() (string, error) {
	prompt := `Buat 1 tips Umrah harian dalam Bahasa Indonesia yang inspiring dan praktis.
Format: 💡 Judul → 2-3 kalimat penjelasan → ayat/hadits singkat → CTA Syumra → hashtag.
Pilih topik acak dari: niat ihram, tawaf, sa'i, tahalul, ziarah, adab masjidil haram, persiapan fisik.`

	return a.llm.Generate(ollama.GenerateRequest{Prompt: prompt, System: syumraPersona})
}

// --- scheduler.go logic ---

// ScheduleSlot represents an optimal posting time.
type ScheduleSlot struct {
	Time     string
	Platform string
	Reason   string
}

// OptimalSlots returns the best posting windows based on the strategy doc.
func (a *Agent) OptimalSlots() []ScheduleSlot {
	return []ScheduleSlot{
		{Time: "06:30 WIB", Platform: "Instagram", Reason: "Pre-fajr audience — high engagement"},
		{Time: "12:00 WIB", Platform: "TikTok", Reason: "Lunch break scroll peak"},
		{Time: "20:00 WIB", Platform: "Instagram", Reason: "Evening leisure — highest reach"},
	}
}

// FormatSchedule formats slots as a Telegram-friendly message.
func (a *Agent) FormatSchedule() string {
	slots := a.OptimalSlots()
	out := "📅 *Optimal Posting Schedule*\n\n"
	for _, s := range slots {
		out += fmt.Sprintf("• %s [%s] — %s\n", s.Time, s.Platform, s.Reason)
	}
	out += "\n_Based on Syumra Phase 1 strategy: 2 posts/day target_"
	return out
}

// NextPostTime returns the next scheduled posting slot.
func (a *Agent) NextPostTime() string {
	now := time.Now()
	hour := now.Hour()
	switch {
	case hour < 6:
		return "06:30 WIB today"
	case hour < 12:
		return "12:00 WIB today"
	case hour < 20:
		return "20:00 WIB today"
	default:
		return "06:30 WIB tomorrow"
	}
}

func extractHashtags(text string) string {
	var tags []string
	for _, word := range strings.Fields(text) {
		if strings.HasPrefix(word, "#") {
			tags = append(tags, word)
		}
	}
	return strings.Join(tags, " ")
}
