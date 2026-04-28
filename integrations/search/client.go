// Package search provides a RAG search integration.
// Integration Layer — fetches real-world facts from Wikipedia + DuckDuckGo.
// No business logic here — only HTTP fetching and result parsing.
package search

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

// Client fetches search context for RAG (Retrieval Augmented Generation).
type Client struct {
	http *http.Client
}

// Result holds a single search snippet.
type Result struct {
	Title   string
	Snippet string
	Source  string
}

// New returns a search Client.
func New() *Client {
	return &Client{http: &http.Client{Timeout: 10 * time.Second}}
}

// Search returns a combined context from Wikipedia (ID+EN) and DuckDuckGo.
func (c *Client) Search(query string) []Result {
	var results []Result

	// 1. Wikipedia Indonesia (preferred — Bahasa Indonesia facts)
	if r, err := c.wikiSearch(query, "id"); err == nil {
		results = append(results, r...)
	}
	// 2. Wikipedia English (fallback for Masjidil Haram specifics)
	if r, err := c.wikiSearch(query+" masjidil haram umrah", "en"); err == nil {
		results = append(results, r...)
	}
	// 3. DuckDuckGo Instant Answer (zero API key required)
	if r, err := c.ddgSearch(query); err == nil {
		results = append(results, r...)
	}

	// Deduplicate and cap at 6 results
	seen := map[string]bool{}
	var deduped []Result
	for _, r := range results {
		if !seen[r.Title] && strings.TrimSpace(r.Snippet) != "" {
			seen[r.Title] = true
			deduped = append(deduped, r)
		}
		if len(deduped) >= 6 {
			break
		}
	}
	return deduped
}

// FormatContext converts results into an LLM-ready context block.
func FormatContext(results []Result) string {
	if len(results) == 0 {
		return ""
	}
	var sb strings.Builder
	sb.WriteString("=== INFORMASI FAKTUAL (gunakan ini, jangan mengarang) ===\n")
	for i, r := range results {
		sb.WriteString(fmt.Sprintf("\n[%d] %s (%s)\n%s\n", i+1, r.Title, r.Source, r.Snippet))
	}
	sb.WriteString("=== END CONTEXT ===")
	return sb.String()
}

// ── Wikipedia ─────────────────────────────────────────────────────────────────

func (c *Client) wikiSearch(query, lang string) ([]Result, error) {
	// Step 1: Search API to find relevant pages
	searchURL := fmt.Sprintf(
		"https://%s.wikipedia.org/w/api.php?action=query&list=search&srsearch=%s&srnamespace=0&srlimit=3&format=json",
		lang, url.QueryEscape(query),
	)
	body, err := c.get(searchURL)
	if err != nil {
		return nil, err
	}

	var searchResp struct {
		Query struct {
			Search []struct {
				Title   string `json:"title"`
				Snippet string `json:"snippet"`
			} `json:"search"`
		} `json:"query"`
	}
	if err := json.Unmarshal(body, &searchResp); err != nil {
		return nil, err
	}

	var results []Result
	for _, s := range searchResp.Query.Search {
		// Step 2: Fetch page summary for clean text
		summaryURL := fmt.Sprintf(
			"https://%s.wikipedia.org/api/rest_v1/page/summary/%s",
			lang, url.PathEscape(s.Title),
		)
		sb, err := c.get(summaryURL)
		if err != nil {
			continue
		}
		var sumResp struct {
			Extract string `json:"extract"`
			Title   string `json:"title"`
		}
		if err := json.Unmarshal(sb, &sumResp); err != nil {
			continue
		}
		snippet := sumResp.Extract
		if len(snippet) > 600 {
			snippet = snippet[:600] + "..."
		}
		if snippet == "" {
			// Fall back to search snippet (strip HTML)
			snippet = stripHTML(s.Snippet)
		}
		results = append(results, Result{
			Title:   sumResp.Title,
			Snippet: snippet,
			Source:  "Wikipedia " + strings.ToUpper(lang),
		})
	}
	return results, nil
}

// ── DuckDuckGo ────────────────────────────────────────────────────────────────

func (c *Client) ddgSearch(query string) ([]Result, error) {
	ddgURL := fmt.Sprintf(
		"https://api.duckduckgo.com/?q=%s&format=json&no_html=1&skip_disambig=1",
		url.QueryEscape(query+" umrah"),
	)
	body, err := c.get(ddgURL)
	if err != nil {
		return nil, err
	}

	var ddg struct {
		AbstractText string `json:"AbstractText"`
		AbstractURL  string `json:"AbstractURL"`
		AbstractSource string `json:"AbstractSource"`
		RelatedTopics []struct {
			Text     string `json:"Text"`
			FirstURL string `json:"FirstURL"`
		} `json:"RelatedTopics"`
	}
	if err := json.Unmarshal(body, &ddg); err != nil {
		return nil, err
	}

	var results []Result
	if ddg.AbstractText != "" {
		snippet := ddg.AbstractText
		if len(snippet) > 500 {
			snippet = snippet[:500] + "..."
		}
		results = append(results, Result{
			Title:   "DuckDuckGo: " + query,
			Snippet: snippet,
			Source:  ddg.AbstractSource,
		})
	}
	for _, rt := range ddg.RelatedTopics {
		if rt.Text != "" && len(results) < 3 {
			results = append(results, Result{
				Title:   "DDG Related",
				Snippet: rt.Text,
				Source:  "DuckDuckGo",
			})
		}
	}
	return results, nil
}

// ── Helpers ───────────────────────────────────────────────────────────────────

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
		if r == '<' {
			inTag = true
			continue
		}
		if r == '>' {
			inTag = false
			continue
		}
		if !inTag {
			result.WriteRune(r)
		}
	}
	return strings.TrimSpace(result.String())
}
