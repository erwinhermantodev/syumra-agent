# Syumra AI Agent

> Telegram-controlled AI growth agent for [@syumraid](https://instagram.com/syumraid).  
> Bot: [@SyumraBot](https://t.me/SyumraBot)

Automates 60–70% of the Syumra growth strategy — content creation, analytics, and influencer outreach — via a single Telegram bot. Admin-only gate. Runs fully local on Docker with no external LLM API costs.

---

## Architecture

```
TELEGRAM → gateway/telegram.go (GATEWAY)
               │
      ┌────────┼────────┐
      ▼        ▼        ▼
 agents/    agents/   agents/          AGENT LAYER
 content/   analytics/ outreach/
      │        │        │
      └────────┼────────┘
               ▼
        integrations/                  INTEGRATION LAYER
     instagram/ tiktok/ ollama/

+ community/ (Python FastAPI)          AGENT 4 (separate service)
  gateway/router.py → agents/ → integrations/ollama.py
```

## Quick Start

```bash
# 1. Configure
cp .env.example .env
# Edit .env: add TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID

# 2. Start
docker compose up -d

# 3. Test — send /help to @SyumraBot in Telegram
```

Model `llama3.2:1b` is pre-pulled. `/tips` and `/caption` work immediately.

## Commands

| Agent | Commands |
| --- | --- |
| **Content Factory** | `/research` `/caption <topic>` `/tips` `/schedule` |
| **Analytics** | `/kpi` `/report` `/patterns` `/alert_on` `/alert_off` |
| **Outreach** | `/prospect` `/dm <tier> <username>` `/crm` |
| **Community** | `/faq <question>` |
| **Platform** | `/post_ig` `/post_tt` `/status` |

## Services

| Container | Role |
| --- | --- |
| `agent` | Go binary — gateway + 3 agents |
| `community` | Python FastAPI — LLM content (Agent 4) |
| `ollama` | Local LLM (`llama3.2:1b` / `llama3`) |

## Environment

```env
TELEGRAM_BOT_TOKEN=   # from @BotFather
TELEGRAM_CHAT_ID=     # your personal chat ID
META_ACCESS_TOKEN=    # Meta Graph API
META_IG_USER_ID=      # IG Business account ID
TIKTOK_ACCESS_TOKEN=  # TikTok Open API
OLLAMA_MODEL=llama3.2:1b
```

## Useful Commands

```bash
docker compose ps                          # service status
docker compose logs -f agent               # live bot logs
docker compose up -d --build agent         # rebuild after code change
docker exec syumra-agent-ollama-1 ollama list  # available LLM models
```

## Docs

- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md) — Layered architecture, data flows, and sequence diagrams.
- [`docs/COMMANDS.md`](docs/COMMANDS.md) — Detailed Telegram command reference and pipeline flows.
- [`docs/INTEGRATIONS.md`](docs/INTEGRATIONS.md) — Configuration and technical details of external integrations.
- [`docs/KNOWLEDGE_BASE.md`](docs/KNOWLEDGE_BASE.md) — MongoDB schema, text indexing, and the RAG pipeline priority.
- [`docs/DEPLOYMENT.md`](docs/DEPLOYMENT.md) — Local Docker Compose setup, environment parameters, and troubleshooting.
- [`docs/CONTRIBUTING.md`](docs/CONTRIBUTING.md) — Guide for adding new agents, commands, and modifying schemas.
- [`docs/plans/2026-04-28-syumra-agent-v2.md`](docs/plans/2026-04-28-syumra-agent-v2.md) — Full design doc.
- [`docs/plans/2026-04-27-syumra-agent-design.md`](docs/plans/2026-04-27-syumra-agent-design.md) — v1 design (archived).
