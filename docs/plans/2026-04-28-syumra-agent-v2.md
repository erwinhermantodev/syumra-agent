# Syumra AI Agent — Design Document v2

**Date:** 2026-04-28  
**Status:** Live (running locally)  
**Bot:** [@SyumraBot](https://t.me/SyumraBot)  
**Author:** Syumra Team

> v2 replaces the original flat microservices design (4 separate Go modules) with a
> single layered Go binary + Python community service, following the same
> layered architecture pattern used in `syumra-backend`.

---

## 1. Overview

A self-hosted AI agent system that automates 60–70% of the Syumra growth strategy
execution. Runs entirely in Docker (locally first, then a dedicated VPS) and is
controlled exclusively via a single Telegram bot (admin-only gate).

**Three agents, one bot:**

| Agent | Language | Role |
| --- | --- | --- |
| Agent 1 — Content Factory | Go | Research trending topics, draft captions, schedule posts |
| Agent 2 — Analytics & Insights | Go | Pull IG/TikTok metrics, find patterns, write KPI report |
| Agent 3 — Influencer Outreach | Go | Find prospects, generate DMs, track outreach CRM |
| Agent 4 — Community | Python + Ollama | LLM-powered FAQ, caption drafting, daily tips |

---

## 2. Architecture

### Layered Architecture (v2)

Modelled after the Silent Bug layered API pattern:

```
TELEGRAM MESSAGE (go-telegram-bot-api v5)
Admin Command — You Only
        │
        ▼  calls
┌──────────────────────────────────────────┐ GATEWAY LAYER
│  gateway/telegram.go                     │
│  Admin gate · Command dispatcher         │
└────────┬───────────┬───────────┬─────────┘
         │           │           │  orchestrates
         ▼           ▼           ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐  AGENT LAYER
│agents/content│ │agents/analyti│ │agents/outreac│
│Agent 1       │ │Agent 2       │ │Agent 3       │
│researcher.go │ │collector.go  │ │prospector.go │
│draft_writer  │ │pattern_finder│ │dm_writer.go  │
│scheduler.go  │ │reporter.go   │ │crm.go        │
└──────┬───────┘ └──────┬───────┘ └──────┬───────┘
       │                │                │  delegates to
       ▼                ▼                ▼
┌──────────────┐ ┌──────────────┐ ┌──────────────┐  INTEGRATION LAYER
│integrations/ │ │integrations/ │ │integrations/ │
│instagram/    │ │tiktok/       │ │ollama/       │
│client.go     │ │client.go     │ │client.go     │
│Meta Graph    │ │TikTok API v2 │ │Ollama :11434 │
│API v19.0     │ │              │ │llama3.2:1b   │
└──────────────┘ └──────────────┘ └──────────────┘

─────────────────────── SEPARATE SERVICE ───────────────────────

┌──────────────────────────────────────────┐  COMMUNITY AGENT (Python)
│  community/gateway/router.py             │  GATEWAY LAYER
│  FastAPI — routes to agents              │
│                ▼                         │
│  community/agents/                       │  AGENT LAYER
│  caption.py · tips.py · faq.py          │
│                ▼                         │
│  community/integrations/ollama.py        │  INTEGRATION LAYER
└──────────────────────────────────────────┘
```

### Docker Services

| Service | Image | Internal Port | Role |
| --- | --- | --- | --- |
| `agent` | Go 1.23 binary | — | Gateway + 3 Go agents (single binary) |
| `community` | Python 3.12 FastAPI | 8083 | Agent 4 — LLM content generation |
| `ollama` | `ollama/ollama:latest` | 11434 | Local LLM, zero API cost |

All services on shared internal Docker network `agent-net`. No ports exposed to host.

> **Why 3 containers instead of 5?** v1 had `bot-router`, `commander`, `reporter`,
> `community`, `ollama` as separate services. v2 consolidates the three Go services
> into one binary with internal layering — fewer moving parts, no internal HTTP calls.

---

## 3. Folder Structure

```
syumra-agent/
├── cmd/
│   └── main.go                    # Entry point — wires layers together
│
├── gateway/
│   └── telegram.go                # GATEWAY LAYER
│                                  # Admin gate, command dispatcher, cron jobs
│
├── agents/                        # AGENT LAYER — business logic
│   ├── content/
│   │   └── agent.go              # Agent 1: researcher + draft_writer + scheduler
│   ├── analytics/
│   │   └── agent.go              # Agent 2: collector + pattern_finder + reporter
│   └── outreach/
│       └── agent.go              # Agent 3: prospector + dm_writer + crm
│
├── integrations/                  # INTEGRATION LAYER — external API clients
│   ├── instagram/
│   │   └── client.go             # Meta Graph API v19.0
│   ├── tiktok/
│   │   └── client.go             # TikTok Open API v2
│   └── ollama/
│       └── client.go             # Ollama local LLM
│
├── kpi/
│   └── targets.go                # Phase 1 KPI targets + report formatter
│
├── community/                     # Agent 4 — Python (separate Docker service)
│   ├── gateway/
│   │   └── router.py             # FastAPI routes (GATEWAY LAYER)
│   ├── agents/
│   │   ├── caption.py            # Caption generation use-case
│   │   ├── tips.py               # Daily tip generation use-case
│   │   └── faq.py                # FAQ answering use-case
│   ├── integrations/
│   │   └── ollama.py             # Ollama client (INTEGRATION LAYER)
│   ├── Dockerfile
│   └── requirements.txt
│
├── docs/
│   └── plans/
│       ├── 2026-04-27-syumra-agent-design.md   # v1 (archived)
│       └── 2026-04-28-syumra-agent-v2.md       # this file
│
├── Dockerfile                     # Go agent Dockerfile
├── docker-compose.yml
├── go.mod                         # Single Go module: github.com/syumra/agent
├── .env                           # Local secrets (gitignored)
└── .env.example
```

---

## 4. Telegram Commands

> All commands are admin-only. Non-admin messages are silently dropped in `gateway/telegram.go`.

### Agent 1 — Content Factory

| Command | Agent sub-function | Action |
| --- | --- | --- |
| `/research` | `researcher.go` | Trending Umrah keywords & topics |
| `/caption <topic>` | `draft_writer.go` | Draft IG carousel caption with viral hooks |
| `/tips` | `draft_writer.go` | Generate daily Umrah tip (LLM via Ollama) |
| `/schedule` | `scheduler.go` | Show optimal IG/TikTok posting times |
| `/learn <topic> \| <triggers> \| <facts>` | `integrations/knowledge` | Train agent with new curated facts (stored in MongoDB) |

### Agent 2 — Analytics & Insights

| Command | Agent sub-function | Action |
| --- | --- | --- |
| `/kpi` | `collector.go` | Live IG + TikTok metrics vs Phase 1 targets |
| `/report` | `reporter.go` | Full report + pattern analysis |
| `/patterns` | `pattern_finder.go` | Actionable insights from current data |
| `/alert_on` | cron in gateway | Enable auto-digest at 08:00 WIB |
| `/alert_off` | cron in gateway | Disable auto-digest |

### Agent 3 — Influencer Outreach

| Command | Agent sub-function | Action |
| --- | --- | --- |
| `/prospect` | `prospector.go` | Ranked influencer prospect list |
| `/dm <tier> <username>` | `dm_writer.go` | Generate DM (nano / micro / macro) |
| `/crm` | `crm.go` | Outreach tracking log |

### Agent 4 — Community (Python)

| Command | Service | Action |
| --- | --- | --- |
| `/faq <question>` | `community/agents/faq.py` | Answer Umrah FAQ in Indonesian + Islamic ref |

### Platform Commands

| Command | Action |
| --- | --- |
| `/post_ig <caption>` | Post to Instagram via Meta Graph API |
| `/post_tt <caption>` | Queue TikTok post (returns caption + manual upload link) |
| `/status` | Last 3 posts and their status |
| `/help` | Full command reference |

---

## 5. Entry Point — Layer Wiring (`cmd/main.go`)

```go
func main() {
    cfg := gateway.LoadConfig()

    // ── Integration Layer ──────────────────────────────
    ig  := instagram.New()
    tt  := tiktok.New()
    llm := ollama.New()

    // ── Agent Layer ────────────────────────────────────
    contentAgent   := content.New(llm)
    analyticsAgent := analytics.New(ig, tt)
    outreachAgent  := outreach.New(llm)

    // ── Gateway Layer ──────────────────────────────────
    bot, _ := gateway.New(cfg, ig, tt, contentAgent, analyticsAgent, outreachAgent)
    bot.StartCron()
    bot.Run() // blocks on Telegram long-poll
}
```

---

## 6. KPI Targets (Phase 1)

Defined in `kpi/targets.go`, shared across analytics agent and gateway cron:

```go
var Phase1 = Targets{
    IGFollowers:      1000,
    TikTokFollowers:  500,
    IGEngagementRate: 5.0,   // %
    WeeklyPosts:      14,    // 2/day target
    StoriesPerDay:    3,
}
```

Sample `/kpi` output:

```
📊 Syumra KPI Report

Instagram
  👥 Followers: 11 / 1000 (1.1%)  🔴
  💬 Engagement: 14.2%            ✅
  📸 Posts/week: 3 / 14           🔴

TikTok
  👥 Followers: 23 / 500 (4.6%)   🔴

⚡ Top priority: Run /tips · /caption · /prospect to grow faster.
```

---

## 7. Knowledge-First RAG Pipeline (MongoDB)

To combat LLM hallucinations (especially on small local models like `llama3.2:1b`), Syumra Agent implements a deterministric RAG (Retrieval Augmented Generation) engine using MongoDB.

1. **MongoDB Text Indexing:** The `integrations/knowledge` layer stores facts in a MongoDB database with a `$text` index on `topic` and `triggers`.
2. **Deterministic Lookup:** Before calling the LLM, the agent searches MongoDB for an exact knowledge match. If a match is found, the agent bypasses the LLM completely and formats the facts deterministically into a caption.
3. **Dynamic Training:** Admins can inject new facts at runtime via Telegram using the `/learn` command. The facts are instantly indexed in MongoDB.
4. **Fallback:** If no KB match is found, it falls back to Wikipedia (ID/EN) and DuckDuckGo via `integrations/search`, injecting the web results into the Ollama LLM prompt.

### Process Flow Diagram

```mermaid
sequenceDiagram
    participant Admin as Telegram Admin
    participant Gateway as Telegram Gateway
    participant Content as Content Agent
    participant KB as Knowledge Base (MongoDB)
    participant Search as Web Search (Wiki/DDG)
    participant LLM as Ollama LLM

    %% Learning Process
    rect rgb(230, 240, 255)
        Note right of Admin: 1. Learning Process (/learn)
        Admin->>Gateway: /learn Topik | triggers | Fakta
        Gateway->>KB: Upsert Facts & Update Text Index
        KB-->>Gateway: Success
        Gateway-->>Admin: ✅ Knowledge Base diupdate!
    end

    %% Query Process
    rect rgb(240, 255, 240)
        Note right of Admin: 2. Query Process (/caption)
        Admin->>Gateway: /caption [topic]
        Gateway->>Content: DraftCaption(topic)
        Content->>Search: Search(topic)
        
        Search->>KB: Lookup(topic) using $text search
        alt KB Match Found (Deterministic)
            KB-->>Search: Return exact facts
            Search-->>Content: Return 1 KB result
            Content->>Content: buildKBCaption()
            Note over Content: Bypasses LLM completely!
        else No KB Match (Generative)
            KB-->>Search: No match
            Search->>Search: Fallback to Wikipedia / DDG
            Search-->>Content: Return web context
            Content->>LLM: Generate(Prompt + Context)
            LLM-->>Content: Return generated caption
        end
        
        Content-->>Gateway: DraftResult
        Gateway-->>Admin: Send formatted message
    end
```

---

## 8. Daily Automation (Cron in `gateway/telegram.go`)

| Time (WIB) | Action |
| --- | --- |
| 08:00 | Auto-send KPI digest if `/alert_on` is active |
| 09:00 | Auto-generate + send daily Umrah tip |
| 21:00 | Evening check — flag if daily post target not met |

---

## 9. Error Handling

| Scenario | Behavior |
| --- | --- |
| Ollama model not found | Immediately returns `❌ ollama: model 'X' not found` (no hang) |
| Ollama timeout | Returns `⚠️ Ollama timeout — model is loading. Try again in 30s.` |
| IG API credentials missing | Returns `❌ META credentials not configured` |
| Analytics API fail | Returns last cached snapshot with `⚠️ cached` label |
| Community service down | Gateway catches failed HTTP call, replies `❌ community agent unavailable` |
| Non-admin message | Silently dropped, logged as `⛔ Ignored chat_id=X` |
| Telegram Markdown failure | Catches error, retries send instantly as Plain Text (`gateway/telegram.go`) |

---

## 10. Environment Variables

```env
# Telegram
TELEGRAM_BOT_TOKEN=<from @BotFather>
TELEGRAM_CHAT_ID=<your personal chat ID>

# Telegram MTProto (for future user-level features)
TELEGRAM_API_ID=<api_id>
TELEGRAM_API_HASH=<api_hash>

# Meta Graph API v19.0
META_ACCESS_TOKEN=
META_PAGE_ID=
META_IG_USER_ID=

# TikTok Open API v2
TIKTOK_ACCESS_TOKEN=
TIKTOK_OPEN_ID=

# Internal (Docker network)
COMMUNITY_URL=http://community:8083

# MongoDB
MONGODB_URI=mongodb://mongodb:27017

# Ollama
OLLAMA_BASE_URL=http://ollama:11434
OLLAMA_MODEL=llama3.2:1b          # or llama3 (4.7 GB) for better quality
```

> `.env` is in `.gitignore`. Never commit real tokens.

---

## 11. Security

- **Admin-only gate:** `gateway/telegram.go` checks every message against `TELEGRAM_CHAT_ID`. Non-matching messages are silently dropped.
- **No external exposure:** All services communicate only on the internal `agent-net` Docker bridge. No ports mapped to host.
- **Secrets:** All credentials via `.env` → Docker env vars. `.env` in `.gitignore`.
- **VPS:** Place `.env` on server, use Traefik reverse proxy (same pattern as `syumra-backend`).

---

## 12. LLM Models

| Model | Size | Speed | Quality | Use |
| --- | --- | --- | --- | --- |
| `llama3.2:1b` | 1.3 GB | ⚡ Fast (~5s) | Good | Current default (local dev) |
| `llama3:latest` | 4.7 GB | Moderate (~15s) | Better | Production / VPS |

Switch model in `.env`:
```env
OLLAMA_MODEL=llama3
```
Then restart: `docker compose up -d --build agent community`

Both models are already pulled in the local Ollama volume.

---

## 13. Running Locally

```bash
# 1. Start all services
cd syumra-agent/
docker compose up -d

# 2. Check status
docker compose ps
docker compose logs -f agent

# 3. Model is pre-pulled. To pull a different model:
docker exec syumra-agent-ollama-1 ollama pull llama3

# 4. Test in Telegram → @SyumraBot
# /help     — full command list
# /research — trending keywords
# /kpi      — live metrics
# /tips     — LLM-generated Umrah tip
```

No webhook needed — uses Telegram long-poll (bot-initiated connection).

---

## 13. VPS Deployment

```bash
# 1. Copy project to VPS
rsync -avz syumra-agent/ user@vps:/opt/syumra-agent/

# 2. Create .env on VPS (do NOT rsync .env)
ssh user@vps "nano /opt/syumra-agent/.env"

# 3. Start
ssh user@vps "cd /opt/syumra-agent && docker compose up -d"

# 4. Pull model on VPS
ssh user@vps "docker exec syumra-agent-ollama-1 ollama pull llama3"
```

No Traefik or reverse proxy needed — bot uses long-poll, not webhook.

---

## 14. Comparison: v1 vs v2

| Aspect | v1 (flat microservices) | v2 (layered) |
| --- | --- | --- |
| Go modules | 3 separate `go.mod` | 1 root `go.mod` |
| Docker services | 5 containers | 3 containers |
| Business logic location | Mixed into HTTP handlers | `agents/` layer only |
| External API clients | Scattered per-service | Centralized `integrations/` |
| Internal communication | HTTP calls between Go services | Direct function calls |
| Python service structure | Flat `main.py → generators.py` | Layered `gateway → agents → integrations` |
| Agent count | 3 | 4 (added Outreach agent) |
| Commands | 11 | 17 |
