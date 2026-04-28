// Package ollama provides a client for the Ollama local LLM API.
// Integration Layer — wraps all Ollama generate calls.
package ollama

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// Client holds Ollama connection config.
type Client struct {
	BaseURL string
	Model   string
	Timeout time.Duration
}

// New creates a Client from environment variables.
func New() *Client {
	return &Client{
		BaseURL: getEnv("OLLAMA_BASE_URL", "http://ollama:11434"),
		Model:   getEnv("OLLAMA_MODEL", "llama3"),
		Timeout: 240 * time.Second,
	}
}

// GenerateRequest holds a prompt and optional system context.
type GenerateRequest struct {
	Prompt string
	System string
}

// Generate sends a prompt to Ollama and returns the LLM response.
func (c *Client) Generate(req GenerateRequest) (string, error) {
	payload := map[string]interface{}{
		"model":  c.Model,
		"prompt": req.Prompt,
		"system": req.System,
		"stream": false,
	}
	body, _ := json.Marshal(payload)

	httpClient := &http.Client{Timeout: c.Timeout}
	resp, err := httpClient.Post(c.BaseURL+"/api/generate", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", fmt.Errorf("ollama unreachable: %w", err)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var result map[string]interface{}
	if err := json.Unmarshal(b, &result); err != nil {
		return "", fmt.Errorf("ollama response parse error: %w", err)
	}
	// Surface Ollama-level errors immediately (e.g. model not found)
	if errMsg, ok := result["error"].(string); ok {
		return "", fmt.Errorf("ollama: %s", errMsg)
	}
	if r, ok := result["response"].(string); ok {
		return r, nil
	}
	return "", fmt.Errorf("ollama: unexpected response: %s", string(b))
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
