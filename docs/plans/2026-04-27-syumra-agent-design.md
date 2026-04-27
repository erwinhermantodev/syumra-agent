# Syumra AI Agent — Design Document

**Date:** 2026-04-27  
**Status:** Approved  
**Author:** Syumra Team

---

## 1. Overview

A self-hosted AI agent system that automates 60–70% of the Syumra growth strategy execution. It runs entirely in Docker (locally first, then a dedicated VPS) and is controlled exclusively via a single Telegram bot.

Three specialized agents, one Telegram interface:

- **Commander** (Go) — Instagram & TikTok posting/scheduling
- **Reporter** (Go) — KPI analytics & daily digest
- **Community** (Python + Ollama) — LLM-powered content generation

---

## 2. Architecture

### High-Level

```
You (Telegram)
     │
     ▼
┌─────────────────────────────────────────┐
│         syumra-agent/                   │
│                                         │
│  ┌─────────────────────────────────┐    │
│  │  🤖 Bot Router (Go) :8080       │    │
│  │  Single Telegram webhook        │    │
│  │  Routes commands internally     │    │
│  └──────┬──────────┬──────────┬───┘    │
│         │          │          │         │
│         ▼          ▼          ▼         │
│  ┌──────────┐ ┌────────┐ ┌──────────┐  │
│  │Commander │ │Reporter│ │Community │  │
│  │(Go):8081 │ │(Go)    │ │(Python)  │  │
│  │          │ │:8082   │ │:8083     │  │
│  └────┬─────┘ └───┬────┘ └────┬─────┘  │
│       │           │           │         │
│       ▼           ▼           ▼         │
│  IG/TikTok    IG/TikTok    Ollama LLM   │
│  APIs         Analytics    :11434       │
└─────────────────────────────────────────┘
```

### Services

| Service      | Language         | Internal Port       | Role                              |
| ------------ | ---------------- | ------------------- | --------------------------------- |
| `bot-router` | Go               | 8080 (host-exposed) | Telegram webhook + command router |
| `commander`  | Go               | 8081                | IG/TikTok posting & scheduling    |
| `reporter`   | Go               | 8082                | Analytics pull, KPI digest        |
| `community`  | Python (FastAPI) | 8083                | LLM caption/tips/DM generation    |
| `ollama`     | -                | 11434               | Local LLM (llama3)                |

All services on shared internal Docker network `agent-net`. Only `bot-router:8080` is host-mapped.

---

## 3. Telegram Commands

### Commander Agent

| Command                         | Action                                  |
| ------------------------------- | --------------------------------------- |
| `/post_ig <caption>`            | Post to Instagram via Meta Graph API    |
| `/post_tt <caption>`            | Queue TikTok post (returns upload link) |
| `/schedule_ig <caption> <time>` | Schedule IG post at specified time      |
| `/status`                       | Show last 3 posts and their status      |

### Reporter Agent

| Command     | Action                                           |
| ----------- | ------------------------------------------------ |
| `/kpi`      | Live IG + TikTok metrics vs. strategy targets    |
| `/report`   | Full daily digest (followers, reach, engagement) |
| `/alert_on` | Enable auto-daily digest at 08:00 WIB            |

### Community Agent (Python + Ollama)

| Command                 | Action                                     |
| ----------------------- | ------------------------------------------ |
| `/tips`                 | Generate Umrah tip in Indonesian           |
| `/caption <topic>`      | Draft IG carousel caption with viral hooks |
| `/dm <tier> <username>` | Generate influencer DM (nano/micro/macro)  |
| `/faq <question>`       | Answer Umrah FAQ in Indonesian             |

---

## 4. Folder Structure

```
syumra-agent/
├── docker-compose.yml
├── .env.example
├── .gitignore
│
├── bot-router/              # Go — Telegram webhook + router
│   ├── Dockerfile
│   ├── main.go
│   ├── handlers/
│   │   ├── commander.go
│   │   ├── reporter.go
│   │   └── community.go
│   └── go.mod
│
├── commander/               # Go — IG/TikTok posting
│   ├── Dockerfile
│   ├── main.go
│   ├── instagram/
│   │   └── client.go
│   ├── tiktok/
│   │   └── client.go
│   └── go.mod
│
├── reporter/                # Go — Analytics & KPI
│   ├── Dockerfile
│   ├── main.go
│   ├── analytics/
│   │   ├── instagram.go
│   │   └── tiktok.go
│   ├── kpi/
│   │   └── targets.go
│   └── go.mod
│
├── community/               # Python — LLM agent
│   ├── Dockerfile
│   ├── main.py              # FastAPI app
│   ├── agents/
│   │   ├── caption.py
│   │   ├── tips.py
│   │   ├── dm.py
│   │   └── faq.py
│   ├── prompts/
│   │   ├── caption.txt
│   │   ├── tips.txt
│   │   └── dm_nano.txt
│   └── requirements.txt
│
└── docs/
    └── plans/
        └── 2026-04-27-syumra-agent-design.md
```

---

## 5. Security

- **Admin-only gate:** `bot-router` checks every incoming message against `TELEGRAM_CHAT_ID`. Non-admin messages are silently dropped.
- **No external service exposure:** Only `bot-router:8080` is host-mapped. Ollama, community, commander, reporter are internal only.
- **Secrets management:** All tokens via `.env` → Docker env vars. `.env` in `.gitignore`.
- **VPS:** Use Docker secrets or private `.env` file, behind Traefik reverse proxy (same pattern as `syumra-backend`).

---

## 6. Error Handling

| Scenario                | Behavior                                                                 |
| ----------------------- | ------------------------------------------------------------------------ |
| Ollama timeout          | Returns cached fallback tip, notifies admin via Telegram                 |
| IG API rate limit       | Queues post, retries in 15 min, sends Telegram alert                     |
| TikTok post fails       | Returns manual upload link as fallback                                   |
| Reporter analytics fail | Returns last cached snapshot with `⚠️ cached` label                      |
| Any service down        | bot-router catches failed HTTP call, replies: `❌ [service] unavailable` |

---

## 7. KPI Targets (Phase 1 — from Strategy Doc)

```go
var Phase1Targets = KPITargets{
    IGFollowers:      1000,
    TikTokFollowers:  500,
    IGEngagementRate: 5.0,   // %
    WeeklyPosts:      14,    // 2/day
    StoriesPerDay:    3,
}
```

Sample `/kpi` output:

```
📊 Syumra KPI Report — 27 Apr 2026

Instagram
  👥 Followers:  11 / 1,000  (1.1%)  🔴
  💬 Engagement: 14.2%       ✅
  📸 Posts/week: 3 / 14      🔴

TikTok
  👥 Followers:  23 / 500    (4.6%) 🔴

⚡ Top priority: Post volume is the bottleneck.
   Run /tips to generate today's content.
```

---

## 8. Daily Automation (Cron in Reporter)

| Time (WIB) | Action                                            |
| ---------- | ------------------------------------------------- |
| 08:00      | Auto-send `/report` digest to Telegram            |
| 09:00      | Auto-generate + send daily Umrah tip              |
| 21:00      | Evening check — flag if daily post target not met |

---

## 9. Environment Variables

```env
TELEGRAM_BOT_TOKEN=88fc020dfcaa1553dcafbc0f2d593e9d
TELEGRAM_CHAT_ID=31870838
META_ACCESS_TOKEN=
META_PAGE_ID=
TIKTOK_ACCESS_TOKEN=
OLLAMA_BASE_URL=http://ollama:11434
OLLAMA_MODEL=llama3
COMMANDER_URL=http://commander:8081
REPORTER_URL=http://reporter:8082
COMMUNITY_URL=http://community:8083
```

---

## 10. Deployment

### Local (v1)

```bash
docker compose up -d
docker exec -it syumra-agent-ollama-1 ollama pull llama3
ngrok http 8080
# Set Telegram webhook to ngrok URL
```

### VPS (v2)

- Same `docker-compose.yml`
- Replace ngrok with Traefik (same pattern as `syumra-backend/traefik/`)
- Domain: `agent.syumra.id`
- `WEBHOOK_URL=https://agent.syumra.id/webhook`
