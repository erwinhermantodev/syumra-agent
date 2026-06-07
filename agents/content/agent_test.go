package content

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/syumra/agent/integrations/ollama"
	"github.com/syumra/agent/integrations/search"
)

func TestExtractHashtags(t *testing.T) {
	text := "Ini caption #umrah #makkah keren sekali #tips_umroh."
	expected := "#umrah #makkah #tips_umroh"
	actual := extractHashtags(text)
	if actual != expected {
		t.Errorf("extractHashtags() = %q; expected %q", actual, expected)
	}
}

func TestToTitleCase(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"tata cara tawaf", "Tata Cara Tawaf"},
		{"ihram", "Ihram"},
		{"", ""},
	}

	for _, tc := range tests {
		actual := toTitleCase(tc.input)
		if actual != tc.expected {
			t.Errorf("toTitleCase(%q) = %q; expected %q", tc.input, actual, tc.expected)
		}
	}
}

func TestBuildKBCaption(t *testing.T) {
	kbFacts := "📍 RUKUN:\n• Ihram\n• Tawaf\n• Sa'i\n• Tahallul\n\nTotal rukun ada 4."
	topic := "rukun umrah"
	caption := buildKBCaption(topic, kbFacts)

	// Verify crucial caption parts are present
	if !strings.Contains(caption, "Rukun Umrah") {
		t.Errorf("Caption should contain topic: %s", caption)
	}
	if !strings.Contains(caption, "• Ihram") {
		t.Errorf("Caption should contain facts: %s", caption)
	}
	if !strings.Contains(caption, "Total rukun ada 4") {
		t.Errorf("Caption should contain total line: %s", caption)
	}
	if !strings.Contains(caption, "#umrah #umroh") {
		t.Errorf("Caption should contain standard hashtags: %s", caption)
	}
}

func TestDraftCaptionWithLLMFallback(t *testing.T) {
	// Set up local test server to mock Ollama and SearXNG APIs
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/api/generate") {
			// Mock Ollama response
			resp := map[string]interface{}{
				"response": "Ini caption LLM dengan fakta • Tawaf wadah cinta #umrah.",
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		if strings.Contains(r.URL.Path, "/search") {
			// Mock SearXNG response containing relevant Umrah keyword
			resp := map[string]interface{}{
				"results": []map[string]string{
					{
						"title":   "Tawaf Info",
						"content": "Tawaf adalah berkeliling ka'bah 7 kali.",
					},
				},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// Override environment variables
	os.Setenv("OLLAMA_BASE_URL", server.URL)
	os.Setenv("SEARXNG_URL", server.URL)
	defer os.Unsetenv("OLLAMA_BASE_URL")
	defer os.Unsetenv("SEARXNG_URL")

	llm := ollama.New()
	src := search.New()
	agent := New(llm, src)

	// Since KB is empty/unseeded or misses "flying cars", it will fall back to Web Search
	draft, err := agent.DraftCaption("flying cars")
	if err != nil {
		t.Fatalf("DraftCaption failed: %v", err)
	}

	if !strings.Contains(draft.Caption, "Ini caption LLM") {
		t.Errorf("Expected fallback LLM response, got: %s", draft.Caption)
	}
	if draft.Hashtags != "#umrah" {
		t.Errorf("Expected extracted hashtags #umrah, got %q", draft.Hashtags)
	}
}

func TestAutoLearn(t *testing.T) {
	// Set up local test server to mock Ollama and SearXNG APIs
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "/api/generate") {
			// Mock Ollama response for Auto-Learning
			resp := map[string]interface{}{
				"response": "TRIGGERS: tawaf wajib, tawaf umrah\nFACTS:\n• Tawaf dilakukan 7 kali mengelilingi Ka'bah.\n• Putaran tawaf dimulai dari Hajar Aswad.",
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		if strings.Contains(r.URL.Path, "/search") {
			// Mock SearXNG response containing relevant Umrah keyword
			resp := map[string]interface{}{
				"results": []map[string]string{
					{
						"title":   "Tawaf Info",
						"content": "Tawaf adalah berkeliling ka'bah 7 kali.",
					},
				},
			}
			json.NewEncoder(w).Encode(resp)
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer server.Close()

	// Override environment variables
	os.Setenv("OLLAMA_BASE_URL", server.URL)
	os.Setenv("SEARXNG_URL", server.URL)
	defer os.Unsetenv("OLLAMA_BASE_URL")
	defer os.Unsetenv("SEARXNG_URL")

	llm := ollama.New()
	src := search.New()
	agent := New(llm, src)

	res, err := agent.AutoLearn("tawaf")
	if err != nil {
		t.Fatalf("AutoLearn failed: %v", err)
	}

	expectedTriggers := "tawaf wajib, tawaf umrah"
	if res.Triggers != expectedTriggers {
		t.Errorf("Expected triggers %q, got %q", expectedTriggers, res.Triggers)
	}

	if !strings.Contains(res.Facts, "• Tawaf dilakukan 7 kali") {
		t.Errorf("Expected facts to contain Tawaf dilakukan 7 kali, got %q", res.Facts)
	}
	if !strings.Contains(res.Facts, "• Putaran tawaf dimulai") {
		t.Errorf("Expected facts to contain Putaran tawaf dimulai, got %q", res.Facts)
	}
}

