// Package search provides a RAG search integration.
// Integration Layer — fetches real-world facts from:
//  1. MongoDB search cache (24h TTL)
//  2. Curated Umrah knowledge base (most reliable)
//  3. SearXNG self-hosted metasearch
//  4. Tavily AI Search API (if TAVILY_API_KEY set)
//  5. Wikipedia ID/EN section
//  6. DuckDuckGo Instant Answer (fallback)
//
// No business logic here — only fetching and result parsing.
package search

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"time"

	"github.com/syumra/agent/integrations/knowledge"
)

// Client fetches search context for RAG (Retrieval Augmented Generation).
type Client struct {
	http       *http.Client
	searxngURL string
	tavilyKey  string
}

// Result holds a single search snippet.
type Result struct {
	Title   string `bson:"title"   json:"title"`
	Snippet string `bson:"snippet" json:"snippet"`
	Source  string `bson:"source"  json:"source"`
}

// New returns a search Client.
func New() *Client {
	return &Client{
		http:       &http.Client{Timeout: 10 * time.Second},
		searxngURL: getEnv("SEARXNG_URL", "http://searxng:8080"),
		tavilyKey:  os.Getenv("TAVILY_API_KEY"),
	}
}

// Search returns context ONLY from the Curated Knowledge Base.
// It deliberately does NOT fall back to Wikipedia/DDG because Wikipedia
// returns highly noisy/irrelevant results for specific Umrah queries,
// which confuses the small local LLM.
func (c *Client) Search(query string) []Result {
	if facts, ok := knowledge.Lookup(query); ok {
		return []Result{{
			Title:   "Fakta Umrah",
			Snippet: facts,
			Source:  "Syumra KB",
		}}
	}

	// KB miss — return nil to force LLM to use its own internal knowledge
	// rather than hallucinating based on garbage Wikipedia extracts.
	return nil
}

// SearchWebOnly forces a web search, bypassing the Knowledge Base.
// Provider chain: Cache → SearXNG → Tavily → Wikipedia ID → Wikipedia EN → DuckDuckGo.
// Results are cached asynchronously with a 24-hour TTL.
func (c *Client) SearchWebOnly(query string) []Result {
	// 1. Check MongoDB cache first (~0ms)
	if cached, ok := GetCache(query); ok {
		return cached
	}

	var results []Result

	// 2. Try SearXNG (self-hosted, Bahasa ID)
	if r, err := c.searxngSearch(query); err == nil && len(r) > 0 {
		results = append(results, r...)
	} else {
		// 3. Fallback to Tavily (only if TAVILY_API_KEY set)
		if r, err := c.tavilySearch(query); err == nil && len(r) > 0 {
			results = append(results, r...)
		}
	}

	// 4. Wikipedia Indonesia (always appended as supplement)
	if r, err := c.wikiPageSections(query, "id"); err == nil {
		results = append(results, r...)
	}
	// 5. Wikipedia English (translated query)
	enQuery := buildEnglishQuery(query)
	if r, err := c.wikiPageSections(enQuery, "en"); err == nil {
		results = append(results, r...)
	}
	// 6. DuckDuckGo fallback
	if r, err := c.ddgSearch(query); err == nil {
		results = append(results, r...)
	}

	// Deduplicate, cap at 4
	seen := map[string]bool{}
	var out []Result
	for _, r := range results {
		if !seen[r.Title] && strings.TrimSpace(r.Snippet) != "" {
			seen[r.Title] = true
			out = append(out, r)
		}
		if len(out) >= 4 {
			break
		}
	}

	// Cache asynchronously for 24h
	if len(out) > 0 {
		SetCacheAsync(query, out)
	}

	return out
}

// FormatContext outputs plain-text facts (no numbering/labels).
// Small LLMs copy numbered structures into their output — plain text prevents this.
func FormatContext(results []Result) string {
	if len(results) == 0 {
		return ""
	}
	var sb strings.Builder
	for _, r := range results {
		sb.WriteString(r.Snippet)
		sb.WriteString("\n\n")
	}
	return strings.TrimSpace(sb.String())
}

// ── SearXNG (self-hosted metasearch) ──────────────────────────────────────────

func (c *Client) searxngSearch(query string) ([]Result, error) {
	reqURL := fmt.Sprintf("%s/search?q=%s&format=json&language=id", c.searxngURL, url.QueryEscape(query))
	body, err := c.get(reqURL)
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
			URL     string `json:"url"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	var results []Result
	for i, r := range data.Results {
		if i >= 5 {
			break
		}
		snippet := stripHTML(r.Content)
		if len(snippet) > 500 {
			snippet = snippet[:500] + "..."
		}
		results = append(results, Result{
			Title:   r.Title,
			Snippet: snippet,
			Source:  "SearXNG",
		})
	}
	return results, nil
}

// ── Tavily AI Search API ──────────────────────────────────────────────────────

func (c *Client) tavilySearch(query string) ([]Result, error) {
	if c.tavilyKey == "" {
		return nil, fmt.Errorf("tavily: TAVILY_API_KEY not set")
	}
	payload := map[string]interface{}{
		"api_key":            c.tavilyKey,
		"query":              query,
		"search_depth":       "basic",
		"include_answer":     false,
		"max_results":        5,
	}
	b, _ := json.Marshal(payload)
	resp, err := c.http.Post("https://api.tavily.com/search", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return nil, fmt.Errorf("tavily: %w", err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)

	var data struct {
		Results []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
			URL     string `json:"url"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, fmt.Errorf("tavily parse: %w", err)
	}
	var results []Result
	for _, r := range data.Results {
		snippet := r.Content
		if len(snippet) > 500 {
			snippet = snippet[:500] + "..."
		}
		results = append(results, Result{
			Title:   r.Title,
			Snippet: snippet,
			Source:  "Tavily",
		})
	}
	return results, nil
}

// ── Wikipedia sections (full text, not just summary) ─────────────────────────

func (c *Client) wikiPageSections(query, lang string) ([]Result, error) {
	// Step 1: Find the best matching Wikipedia page
	searchURL := fmt.Sprintf(
		"https://%s.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s&srnamespace=0&srlimit=2&format=json",
		lang, url.QueryEscape(query),
	)
	body, err := c.get(searchURL)
	if err != nil {
		return nil, err
	}
	var searchResp struct {
		Query struct {
			Search []struct{ Title string `json:"title"` } `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &searchResp); err != nil || len(searchResp.Query.Search) == 0 {
		return nil, fmt.Errorf("no results")
	}

	pageTitle := searchResp.Query.Search[0].Title

	// Step 2: Fetch full extract (not just summary intro)
	extractURL := fmt.Sprintf(
		"https://%s.wikipedia.org/w/api.php?action=query&titles=%s&prop=extracts&exlimit=1&format=json",
		lang, url.QueryEscape(pageTitle),
	)
	body, err = c.get(extractURL)
	if err != nil {
		return nil, err
	}
	var extractResp struct {
		Query struct {
			Pages map[string]struct {
				Extract string `json:"extract"`
				Title   string `json:"title"`
			} `json:"pages"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &extractResp); err != nil {
		return nil, err
	}

	var results []Result
	for _, page := range extractResp.Query.Pages {
		text := stripHTML(page.Extract)
		// Extract most relevant paragraph — find the one containing query keywords
		snippet := extractRelevantParagraph(text, query, 800)
		if snippet == "" {
			if len(text) > 600 {
				snippet = text[:600] + "..."
			} else {
				snippet = text
			}
		}
		if snippet == "" {
			continue
		}
		results = append(results, Result{
			Title:   page.Title,
			Snippet: snippet,
			Source:  "Wikipedia " + strings.ToUpper(lang),
		})
	}
	return results, nil
}

// extractRelevantParagraph finds the paragraph(s) most relevant to the query keywords.
func extractRelevantParagraph(text, query string, maxLen int) string {
	keywords := strings.Fields(strings.ToLower(query))
	paragraphs := strings.Split(text, "\n")
	best := ""
	bestScore := 0

	for _, p := range paragraphs {
		p = strings.TrimSpace(p)
		if len(p) < 30 {
			continue
		}
		score := 0
		lower := strings.ToLower(p)
		for _, kw := range keywords {
			if strings.Contains(lower, kw) {
				score++
			}
		}
		if score > bestScore {
			bestScore = score
			best = p
		}
	}
	if len(best) > maxLen {
		return best[:maxLen] + "..."
	}
	return best
}

// buildEnglishQuery translates common Indonesian topic patterns to English for Wikipedia.
func buildEnglishQuery(query string) string {
	q := strings.ToLower(query)
	mappings := map[string]string{
		"gerbang":        "gates",
		"pintu":          "gates",
		"masjidil haram": "Great Mosque of Mecca",
		"tawaf":          "Tawaf circumambulation",
		"sai":            "Sa'i Safa Marwah",
		"sa'i":           "Sa'i Safa Marwah",
		"ihram":          "Ihram Islam",
		"miqat":          "Miqat pilgrimage",
		"ka'bah":         "Kaaba",
		"kabah":          "Kaaba",
		"zamzam":         "Zamzam Well",
	}
	result := q
	for id, en := range mappings {
		result = strings.ReplaceAll(result, id, en)
	}
	return result
}

// ── DuckDuckGo ────────────────────────────────────────────────────────────────

func (c *Client) ddgSearch(query string) ([]Result, error) {
	ddgURL := fmt.Sprintf(
		"https://api.duckduckgo.com/?q=%s&format=json&no_html=1&skip_disambig=1",
		url.QueryEscape(query+" umrah makkah"),
	)
	body, err := c.get(ddgURL)
	if err != nil {
		return nil, err
	}
	var ddg struct {
		AbstractText   string `json:"AbstractText"`
		AbstractSource string `json:"AbstractSource"`
	}
	if err := json.Unmarshal(body, &ddg); err != nil || ddg.AbstractText == "" {
		return nil, fmt.Errorf("no DDG result")
	}
	snippet := ddg.AbstractText
	if len(snippet) > 500 {
		snippet = snippet[:500] + "..."
	}
	return []Result{{
		Title:   "DuckDuckGo: " + query,
		Snippet: snippet,
		Source:  ddg.AbstractSource,
	}}, nil
}

// ── HTTP helper ───────────────────────────────────────────────────────────────

func (c *Client) get(rawURL string) ([]byte, error) {
	req, err := http.NewRequest("GET", rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "SyumraBot/2.0 (umrah content agent; contact@syumra.id)")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	return io.ReadAll(resp.Body)
}

func stripHTML(s string) string {
	var result strings.Builder
	inTag := false
	for _, r := range s {
		switch {
		case r == '<':
			inTag = true
		case r == '>':
			inTag = false
		case !inTag:
			result.WriteRune(r)
		}
	}
	// Collapse multiple newlines
	out := result.String()
	for strings.Contains(out, "\n\n\n") {
		out = strings.ReplaceAll(out, "\n\n\n", "\n\n")
	}
	return strings.TrimSpace(out)
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
