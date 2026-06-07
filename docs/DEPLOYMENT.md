# Syumra Agent — Deployment & Hosting Guide

This document describes how to deploy the `syumra-agent` service suite locally or to a cloud Virtual Private Server (VPS).

---

## 1. System Requirements

Running a local Ollama model requires adequate hardware resource allocation:
- **CPU**: 4+ Cores recommended.
- **RAM**: 
  - Minimum: **8 GB RAM** (for small models like `llama3.2:1b`).
  - Recommended: **16 GB+ RAM** (for larger models like `llama3`).
- **Disk Space**: **10 GB** of free space for container images and downloaded models.
- **Runtime**: Docker Engine 20.10+ and Docker Compose v2.0+.

---

## 2. Quick Start Setup

### Step 1: Clone the Repository
Clone the project onto your target server or local machine:
```bash
git clone <repository-url> syumra-agent
cd syumra-agent
```

### Step 2: Configure Environment Variables
Copy the template and edit it:
```bash
cp .env.example .env
nano .env
```
Fill in the required credentials:
- `TELEGRAM_BOT_TOKEN`: The bot API token obtained from Telegram's `@BotFather`.
- `TELEGRAM_CHAT_ID`: Your personal numeric chat ID (use `@userinfobot` to find yours) to lock access to you.

### Step 3: Run with Docker Compose
Start the multi-container stack in detached mode:
```bash
docker compose up -d
```
Verify that all 4 containers (`agent`, `community`, `mongodb`, `ollama`) are running:
```bash
docker compose ps
```

---

## 3. Pulling the Ollama Model

Ollama requires downloading the LLM weights before it can answer queries.

1. Verify available models in the container:
   ```bash
   docker exec -it syumra-agent-ollama-1 ollama list
   ```
2. Pull the model configured in your `.env` (defaults to `llama3` or `llama3.2:1b`):
   ```bash
   docker exec -it syumra-agent-ollama-1 ollama pull llama3
   ```
3. Test the model directly inside the container to ensure it runs correctly:
   ```bash
   docker exec -it syumra-agent-ollama-1 ollama run llama3 "Halo"
   ```

---

## 4. Environment Variables Reference

| Variable Name | Required | Default Value | Description |
|---|---|---|---|
| `TELEGRAM_BOT_TOKEN` | **Yes** | None | Bot HTTP Token from `@BotFather`. |
| `TELEGRAM_CHAT_ID` | **Yes** | None | Your unique Telegram numeric Chat ID. |
| `META_ACCESS_TOKEN` | No | None | Meta Graph API access token. |
| `META_IG_USER_ID` | No | None | Instagram Professional Account ID. |
| `TIKTOK_ACCESS_TOKEN`| No | None | TikTok User Access Token. |
| `TIKTOK_OPEN_ID` | No | None | TikTok Open ID. |
| `OLLAMA_MODEL` | No | `llama3` | Local model tag to invoke. |
| `OLLAMA_BASE_URL` | No | `http://ollama:11434`| Target Ollama server URI. |
| `COMMUNITY_URL` | No | `http://community:8083`| Gateway proxy endpoint. |

---

## 5. Troubleshooting & Maintenance

### Check Container Logs
For general status or error diagnostics:
```bash
docker compose logs -f agent        # Go Telegram Bot Gateway
docker compose logs -f community    # Python FastAPI
docker compose logs -f ollama       # Ollama LLM
docker compose logs -f mongodb      # MongoDB
```

### Ollama Out Of Memory (OOM) Errors
If the server freezes or the Ollama container crashes during `/caption` or `/tips` calls:
- Check if your server has at least 8GB of free memory.
- Consider switching to a smaller, more efficient model tag like `llama3.2:1b` or `gemma:2b` in the `.env` file and pull the new model tag inside the Ollama container.

### Telegram Connectivity Failure
If logs show dial tcp timeouts:
- Ensure the host server has outbound internet access.
- If deploying in regions with restricted access (e.g. behind corporate firewalls), configure an HTTP/HTTPS proxy by adding `HTTP_PROXY` and `HTTPS_PROXY` environments under the `agent` service in `docker-compose.yml`.

### MongoDB Re-initialization
If the database needs to be wiped or re-seeded:
1. Shut down the containers: `docker compose down -v` (this destroys the persistent volumes).
2. Start up the containers again: `docker compose up -d`.
3. Check agent logs to verify it re-seeded MongoDB on startup.
