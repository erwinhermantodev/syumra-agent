# Syumra Agent — Architecture

## System Overview

Syumra Agent automates 60–70% of the Syumra Instagram/TikTok growth strategy via a single Telegram bot. The system is entirely self-hosted in Docker with no external LLM API costs.

```
Admin (You)
    │
    ▼  Telegram long-poll
┌─────────────────────────────────────────────────────┐
│  GATEWAY LAYER — gateway/telegram.go                │
│  Admin-only gate · Command dispatcher · Cron jobs   │
└──────────────┬──────────────┬──────────────┬────────┘
               │              │              │
               ▼              ▼              ▼
   ┌──────────────┐ ┌──────────────┐ ┌──────────────┐
   │ AGENT 1      │ │ AGENT 2      │ │ AGENT 3      │
   │ Content      │ │ Analytics &  │ │ Influencer   │
   │ Factory      │ │ Insights     │ │ Outreach     │
   │ (Go)         │ │ (Go)         │ │ (Go)         │
   └──────┬───────┘ └──────┬───────┘ └──────┬───────┘
          │                │                │
          ▼                ▼                ▼
┌─────────────────────────────────────────────────────┐
│  INTEGRATION LAYER                                  │
│  instagram/ · tiktok/ · ollama/ · search/ · know./ │
└─────────────────────────────────────────────────────┘

────────────────── Separate Service ──────────────────

┌─────────────────────────────────────────────────────┐
│  AGENT 4 — Community (Python FastAPI :8083)         │
│  community/gateway/router.py                        │
│    └── agents/caption.py · tips.py · faq.py        │
│           └── integrations/ollama.py                │
└─────────────────────────────────────────────────────┘
```

---

## Docker Services

| Container | Image | Internal Port | Role |
|-----------|-------|---------------|------|
| `agent` | Go 1.23 binary | — | Gateway + 3 Go agents (single binary) |
| `community` | Python 3.12 FastAPI | 8083 | Agent 4 — LLM content generation |
| `ollama` | `ollama/ollama:latest` | 11434 | Local LLM (`llama3.2:1b` default) |

All containers communicate on a shared Docker bridge `agent-net`. No ports are mapped to the host — the bot uses Telegram long-poll (not webhook).

---

## Layered Architecture Pattern

The Go binary follows a strict 3-layer pattern (modelled after `syumra-backend`):

```
┌─────────────────────────────┐
│  GATEWAY LAYER              │  Receives input, enforces auth, dispatches
│  gateway/telegram.go        │  → no business logic
├─────────────────────────────┤
│  AGENT LAYER                │  Business logic, orchestration
│  agents/content/agent.go   │  → calls integrations, never gateway
│  agents/analytics/agent.go │
│  agents/outreach/agent.go  │
├─────────────────────────────┤
│  INTEGRATION LAYER          │  External I/O only
│  integrations/instagram/   │  → no business logic
│  integrations/tiktok/      │
│  integrations/ollama/      │
│  integrations/search/      │
│  integrations/knowledge/   │
└─────────────────────────────┘
```

**Rule:** Each layer only calls the layer below it. Agents do not call the gateway. The gateway does not call integrations directly.

---

## RAG Pipeline (Knowledge-First)

The most critical design pattern: **deterministic retrieval before generative fallback**.

```
/caption <topic>
      │
      ▼
search.Search(topic)
      │
      ├─ KB Hit ──► knowledge.Lookup() ──► MongoDB $text search
      │                │
      │                └─ Return facts ──► buildKBCaption()
      │                                        │
      │                                        └─ Format output (NO LLM)
      │                                                │
      │                                                ▼
      │                                          Return caption ✅
      │
      └─ KB Miss ──► LLM prompt (Ollama)
                          │
                          └─ Return LLM-generated caption (best-effort)
```

**Why this matters:** `llama3.2:1b` is a 1.3 GB model and can hallucinate facts. For Umrah content, factual accuracy is critical (religious information). The KB route guarantees accuracy for any topic that has been taught via `/learn`.

---

## Data Flow — `/caption` Command

```mermaid
sequenceDiagram
    participant Admin as Telegram Admin
    participant GW as gateway/telegram.go
    participant CA as agents/content
    participant S as integrations/search
    participant KB as knowledge (MongoDB)
    participant LLM as Ollama

    Admin->>GW: /caption tawaf
    GW->>GW: Admin gate check
    GW->>CA: DraftCaption("tawaf")
    CA->>S: Search("tawaf")
    S->>KB: Lookup("tawaf") via $text
    KB-->>S: facts (tawaf = 400 chars)
    S-->>CA: [{Source:"Syumra KB", Snippet:...}]
    CA->>CA: buildKBCaption() — no LLM call
    CA-->>GW: DraftResult{Caption: "🔥 Tawaf..."}
    GW-->>Admin: Sends formatted caption
```

---

## Data Flow — `/learn` Command (KB Training)

```mermaid
sequenceDiagram
    participant Admin as Telegram Admin
    participant GW as gateway/telegram.go
    participant CA as agents/content
    participant S as integrations/search (web only)
    participant KB as knowledge (MongoDB)
    participant LLM as Ollama

    Admin->>GW: /learn Kiswah | kiswah, kain kabah | Kain Ka'bah diganti setiap 9 Dzulhijjah
    GW->>CA: EnrichFacts("Kiswah", userFacts)
    CA->>S: SearchWebOnly("Kiswah") — Wikipedia + DDG
    S-->>CA: web context snippets
    CA->>LLM: Prompt: combine userFacts + web context into structured bullet points
    LLM-->>CA: enriched facts
    CA-->>GW: enrichedFacts
    GW->>KB: Learn("Kiswah", triggers, enrichedFacts) — upsert
    KB-->>GW: success
    GW-->>Admin: ✅ Knowledge Base diupdate!
```

---

## Cron Jobs (WIB Timezone)

| Time | Trigger | Action |
|------|---------|--------|
| 08:00 | `if alertEnabled` | Send KPI digest to admin |
| 09:00 | Always | Generate + send daily Umrah tip |
| 21:00 | `if posts < 2` | Evening warning if post target not met |

Cron is registered in `gateway.StartCron()` via `robfig/cron/v3` with `Asia/Jakarta` timezone.

---

## Go Module Structure

**Single module:** `github.com/syumra/agent` — all Go code shares one `go.mod`.

Key dependencies:
- `github.com/go-telegram-bot-api/telegram-bot-api/v5` — Telegram Bot API
- `github.com/robfig/cron/v3` — WIB-aware cron scheduler
- `go.mongodb.org/mongo-driver` — MongoDB client for Knowledge Base

---

## Python Community Service

Agent 4 is a **separate FastAPI service** (`community/`) because:
1. Ollama's Python SDK is more mature than the Go HTTP approach for streaming
2. Allows independent scaling/restart without affecting the Go binary
3. Follows the same layered pattern as the Go service

The Go gateway proxies community commands via `proxyCommunity(path, payload)` — simple HTTP POST to `http://community:8083`.

---

## Security Model

1. **Admin-only gate:** Every Telegram update is checked: `msg.Chat.ID != adminChatID` → silently dropped + logged
2. **No host-exposed ports:** Ollama, Community, MongoDB are all internal only
3. **Secrets via env vars:** `.env` → Docker env vars → OS env. Never committed.
4. **Telegram long-poll:** No inbound ports needed — bot initiates connection to Telegram
