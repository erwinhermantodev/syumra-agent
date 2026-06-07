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

// EnrichFacts searches the web for a topic, combines it with the user's manual facts,
// and asks the LLM to format it into structured bullet points for the Knowledge Base.
func (a *Agent) EnrichFacts(topic, userFacts string) (string, error) {
	// Bypass KB, search the real web
	results := a.search.SearchWebOnly(topic)
	ctx := search.FormatContext(results)

	prompt := fmt.Sprintf(
		"Kamu adalah Asisten Peneliti Syumra. Tugasmu adalah menyusun Fakta Knowledge Base tentang \"%s\".\n"+
			"Poin WAJIB dari admin: \"%s\"\n\n"+
			"Referensi tambahan dari internet:\n%s\n\n"+
			"ATURAN SANGAT PENTING:\n"+
			"1. Fakta dari admin WAJIB menjadi fokus utama.\n"+
			"2. JIKA referensi internet SAMA SEKALI TIDAK RELEVAN dengan topik \"%s\" (misalnya membahas biografi tokoh, sejarah Wikipedia yang tidak nyambung), BUANG referensi internet itu! JANGAN MASUKKAN data yang tidak relevan.\n"+
			"3. Format hasil akhir menjadi struktur ringkas dengan poin-poin (Gunakan simbol bullet •).\n"+
			"WAJIB Berbahasa Indonesia. HANYA TULIS FAKTANYA SAJA, TANPA kalimat pembuka/penutup.",
		topic, userFacts, ctx, topic)

	result, err := a.llm.Generate(ollama.GenerateRequest{Prompt: prompt, System: ""})
	if err != nil {
		return "", fmt.Errorf("enrich_facts: %w", err)
	}
	return strings.TrimSpace(result), nil
}

// --- draft_writer.go logic ---

const syumraPersona = `Kamu melengkapi caption Instagram untuk aplikasi Syumra (panduan Umrah).
Lanjutkan dari "🔥 Hook:" yang sudah ditulis.
Format output:
🔥 [1-2 kalimat hook menarik]
📌 [poin 1 — fakta dari FAKTA YANG TERSEDIA]
📌 [poin 2 — fakta dari FAKTA YANG TERSEDIA]
📌 [poin 3 — fakta dari FAKTA YANG TERSEDIA]
💡 [CTA: download Syumra atau simpan post ini]
#umrah #umroh #syumra #masjidilharam #makkah #tipsumrah #jamaahumbrah

WAJIB: Gunakan HANYA nama/fakta yang ada di bagian FAKTA YANG TERSEDIA. Jangan mengarang.`

// DraftResult holds a generated caption with hashtags.
type DraftResult struct {
	Caption  string
	Hook     string
	Hashtags string
}

// DraftCaption generates an IG carousel caption.
// KB match   → deterministic template (no LLM, guaranteed accurate)
// No KB      → web search fallback with relevancy filter → LLM (best-effort)
func (a *Agent) DraftCaption(topic string) (DraftResult, error) {
	results := a.search.Search(topic)

	// KB-matched: build caption directly — no LLM involved
	if len(results) == 1 && results[0].Source == "Syumra KB" {
		caption := buildKBCaption(topic, results[0].Snippet)
		return DraftResult{Caption: caption, Hashtags: extractHashtags(caption)}, nil
	}

	// No KB match: fallback to web search (SearXNG → Tavily → Wikipedia → DDG)
	webResults := a.search.SearchWebOnly(topic)

	// Relevancy filter — discard geographic noise, keep Umrah-related content
	var filtered []search.Result
	relevancyKeywords := []string{
		"umrah", "umroh", "tawaf", "sai", "sa'i", "ihram", "miqat",
		"kabah", "ka'bah", "makkah", "madinah", "islam", "haji",
		"masjidil haram", "zamzam", "safa", "marwah", "tahallul",
	}
	for _, r := range webResults {
		lowerContent := strings.ToLower(r.Snippet)
		for _, kw := range relevancyKeywords {
			if strings.Contains(lowerContent, kw) {
				filtered = append(filtered, r)
				break
			}
		}
	}

	ctx := search.FormatContext(filtered)
	var prompt string
	if ctx != "" {
		prompt = fmt.Sprintf(
			`Kamu copywriter Syumra. Buat caption Instagram tentang "%s".
Fakta dari internet: %s
Format: hook singkat → 3 poin fakta (pakai •) → hashtag.
Bahasa Indonesia.
PENTING: Jika Fakta dari internet di atas SAMA SEKALI TIDAK RELEVAN dengan topik "%s" (misalnya hanya menyebut profil tokoh atau sejarah kota secara umum), ABAIKAN fakta tersebut dan gunakan pengetahuan aslimu sendiri mengenai topik ini! Jangan membuat caption tentang hal yang tidak relevan.`, topic, ctx, topic)
	} else {
		prompt = fmt.Sprintf(
			`Kamu copywriter Syumra. Buat caption Instagram tips Umrah tentang "%s".
Format: hook singkat → 3 poin (pakai •) → hashtag.
Bahasa Indonesia.`, topic)
	}

	result, err := a.llm.Generate(ollama.GenerateRequest{Prompt: prompt, System: ""})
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
			cleaned := strings.TrimRight(word, ".,!?;:")
			if cleaned != "#" {
				tags = append(tags, cleaned)
			}
		}
	}
	return strings.Join(tags, " ")
}

// buildKBCaption formats curated KB facts into an IG caption — no LLM.
func buildKBCaption(topic, kbFacts string) string {
	var sb strings.Builder

	// Parse structured bullet points and section headers from KB text
	var points []string
	var sections []string
	var totalLine string
	for _, line := range strings.Split(kbFacts, "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(line, "•") {
			points = append(points, line)
		} else if strings.HasPrefix(strings.ToLower(line), "total") {
			totalLine = line
		} else if strings.HasSuffix(line, ":") && strings.ToUpper(line[:1]) == line[:1] {
			sections = append(sections, strings.TrimSuffix(line, ":"))
		}
	}

	// Hook
	sb.WriteString(fmt.Sprintf("🔥 *%s* — fakta yang wajib kamu tahu sebelum Umrah!\n\n",
		toTitleCase(topic)))

	// Up to 3 sections, 2 points each
	if len(points) == 0 {
		// Fallback for raw text without bullet points
		sb.WriteString(strings.TrimSpace(kbFacts) + "\n")
	} else {
		shown := 0
		secIdx := 0
		for i, p := range points {
			if shown >= 6 {
				break
			}
			if i%2 == 0 && secIdx < len(sections) {
				sb.WriteString(fmt.Sprintf("\n📍 *%s*\n", sections[secIdx]))
				secIdx++
			}
			sb.WriteString(p + "\n")
			shown++
		}
	}

	if totalLine != "" {
		sb.WriteString(fmt.Sprintf("\n✅ %s\n", totalLine))
	}

	sb.WriteString("\n💡 *Simpan post ini* untuk referensi saat di Makkah!\n")
	sb.WriteString("Download *Syumra* — panduan Umrah lengkap offline 📱\n")
	sb.WriteString("\n#umrah #umroh #masjidilharam #makkah #syumra #panduan_umroh #tipsumrah #jamaahumbrah")
	return sb.String()
}

func toTitleCase(s string) string {
	words := strings.Fields(s)
	for i, w := range words {
		if len(w) > 0 {
			words[i] = strings.ToUpper(string(w[0])) + strings.ToLower(w[1:])
		}
	}
	return strings.Join(words, " ")
}

// AutoLearnResult holds the generated triggers and facts.
type AutoLearnResult struct {
	Triggers string
	Facts    string
}

// AutoLearn fetches web search facts, filters them for relevancy, and uses the LLM to generate triggers and structured facts.
func (a *Agent) AutoLearn(topic string) (AutoLearnResult, error) {
	// 1. Search Web
	webResults := a.search.SearchWebOnly(topic)

	// Relevancy filter
	var filtered []search.Result
	relevancyKeywords := []string{
		"umrah", "umroh", "tawaf", "sai", "sa'i", "ihram", "miqat",
		"kabah", "ka'bah", "makkah", "madinah", "islam", "haji",
		"masjidil haram", "zamzam", "safa", "marwah", "tahallul",
	}
	for _, r := range webResults {
		lowerContent := strings.ToLower(r.Snippet)
		for _, kw := range relevancyKeywords {
			if strings.Contains(lowerContent, kw) {
				filtered = append(filtered, r)
				break
			}
		}
	}

	ctx := search.FormatContext(filtered)
	if ctx == "" {
		return AutoLearnResult{}, fmt.Errorf("no relevant web facts found for topic %q", topic)
	}

	// 2. Draft LLM Prompt
	prompt := fmt.Sprintf(
		`Kamu adalah Asisten Peneliti Syumra. Tugasmu adalah menganalisis topik "%s" dan menghasilkan data Knowledge Base untuk panduan Umrah.

Gunakan referensi fakta dari internet berikut:
%s

ATURAN OUTPUT:
1. Hasilkan 3-5 keyword trigger pencarian yang relevan, dipisahkan dengan koma (misalnya: trigger1, trigger2).
2. Hasilkan fakta terstruktur dalam bentuk bullet points (•) pendek dan akurat.
3. Format output harus persis seperti di bawah ini, tanpa kalimat pembuka atau penutup:

TRIGGERS: <tuliskan keyword triggers di sini>
FACTS:
• <fakta terstruktur 1>
• <fakta terstruktur 2>
• <fakta terstruktur 3>`,
		topic, ctx)

	result, err := a.llm.Generate(ollama.GenerateRequest{Prompt: prompt, System: ""})
	if err != nil {
		return AutoLearnResult{}, fmt.Errorf("llm generation: %w", err)
	}

	// 3. Parse LLM response
	var triggers string
	var facts []string

	lines := strings.Split(result, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		if strings.HasPrefix(strings.ToUpper(line), "TRIGGERS:") {
			triggers = strings.TrimSpace(line[len("TRIGGERS:"):])
		} else if strings.HasPrefix(line, "•") {
			facts = append(facts, line)
		} else if strings.HasPrefix(line, "-") {
			// Convert hyphens to bullet points just in case
			facts = append(facts, "•"+line[1:])
		}
	}

	if triggers == "" {
		// Fallback: use topic itself as the trigger if LLM missed it
		triggers = topic
	}

	if len(facts) == 0 {
		return AutoLearnResult{}, fmt.Errorf("llm failed to extract structured facts: %s", result)
	}

	return AutoLearnResult{
		Triggers: triggers,
		Facts:    strings.Join(facts, "\n"),
	}, nil
}

