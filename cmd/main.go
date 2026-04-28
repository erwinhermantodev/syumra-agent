// cmd/main.go — Entry point for the Syumra AI Agent (Go services).
// Wires all layers together: integrations → agents → gateway.
package main

import (
	"log"

	"github.com/syumra/agent/agents/analytics"
	"github.com/syumra/agent/agents/content"
	"github.com/syumra/agent/agents/outreach"
	"github.com/syumra/agent/gateway"
	"github.com/syumra/agent/integrations/instagram"
	"github.com/syumra/agent/integrations/ollama"
	"github.com/syumra/agent/integrations/search"
	"github.com/syumra/agent/integrations/tiktok"
)

func main() {
	cfg := gateway.LoadConfig()
	if cfg.BotToken == "" {
		log.Fatal("❌ TELEGRAM_BOT_TOKEN is required — get one from @BotFather")
	}

	// ── Integration Layer ──────────────────────────────────────────────────────
	ig  := instagram.New()
	tt  := tiktok.New()
	llm := ollama.New()
	src := search.New() // Wikipedia + DuckDuckGo RAG search

	// ── Agent Layer ────────────────────────────────────────────────────────────
	contentAgent   := content.New(llm, src) // RAG: search → LLM
	analyticsAgent := analytics.New(ig, tt)
	outreachAgent  := outreach.New(llm)

	// ── Gateway Layer ──────────────────────────────────────────────────────────
	bot, err := gateway.New(cfg, ig, tt, contentAgent, analyticsAgent, outreachAgent)
	if err != nil {
		log.Fatalf("❌ Failed to start bot: %v", err)
	}

	bot.StartCron()
	bot.Run() // blocks
}
