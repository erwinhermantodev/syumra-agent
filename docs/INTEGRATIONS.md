# Syumra Agent — Integrations Reference

This document details the configuration, endpoints, data flow, and error handling for all external integrations in `syumra-agent`.

---

## 1. Telegram Bot API
- **Client Library**: `github.com/go-telegram-bot-api/telegram-bot-api/v5`
- **Authentication**: Authenticates using `TELEGRAM_BOT_TOKEN` from `@BotFather`.
- **Gateway Mechanics**:
  - Uses Telegram long-polling via `GetUpdatesChan(u)` with a timeout of 60 seconds.
  - **Admin Gate**: Enforces a strict filter checking `update.Message.Chat.ID == TELEGRAM_CHAT_ID`. Non-matching IDs are ignored and logged in console as `⛔ Ignored chat_id=...`.
  - **Heartbeat Daemon**: Since local LLM operations can take upwards of 30–60 seconds, Go handles async heartbeats. When calling `/caption` or `/tips`, a background goroutine is spawned that pushes a reminder (`⏳ [Label] — LLM still generating... (Xs)`) every 20 seconds. It terminates immediately once the LLM client returns.
  - **Fallback Parsing**: Sends all messages with `ParseMode: Markdown`. If Telegram rejects the message due to syntax errors (e.g. unclosed asterisks), the bot catches the error and retries the send operation with plain text formatting.

---

## 2. Instagram Graph API (v19.0)
- **Path**: `integrations/instagram/client.go`
- **Config**: 
  - `META_ACCESS_TOKEN`: The System User token with `instagram_basic` and `instagram_content_publish` scopes.
  - `META_IG_USER_ID`: The ID of the Instagram Professional/Business account.
- **API Endpoints Wrapped**:
  - **Retrieve Metrics**: `GET https://graph.facebook.com/v19.0/{ig_user_id}?fields=followers_count,media_count&access_token={token}`
  - **Publish Flow (Two-Step)**:
    1. **Create Container**: `POST https://graph.facebook.com/v19.0/{ig_user_id}/media`
       - Payload: `{"caption": caption, "access_token": token}`
       - Returns a temporary `creation_id` (media container).
    2. **Publish Container**: `POST https://graph.facebook.com/v19.0/{ig_user_id}/media_publish`
       - Payload: `{"creation_id": container_id, "access_token": token}`
       - Returns the live post `id`.

---

## 3. TikTok Open API (v2)
- **Path**: `integrations/tiktok/client.go`
- **Config**:
  - `TIKTOK_ACCESS_TOKEN`: User Access Token.
  - `TIKTOK_OPEN_ID`: Unique TikTok user identifier.
- **API Endpoints Wrapped**:
  - **Creator Info**: `GET https://open.tiktokapis.com/v2/user/info/?fields=follower_count,likes_count,video_count`
    - Requires header: `Authorization: Bearer {access_token}`.
- **Posting Workaround**:
  - Due to TikTok API requirements that mandate uploading binary video chunks via a complex multipart process, direct video publishing is omitted.
  - Instead, the agent prepares and formats the caption text and displays a manual upload instruction referencing: `https://www.tiktok.com/upload`.

---

## 4. Ollama Local LLM
- **Paths**:
  - Go Client: `integrations/ollama/client.go`
  - Python Client: `community/integrations/ollama.py`
- **Config**:
  - `OLLAMA_BASE_URL`: Base address of the Ollama service container (`http://ollama:11434`).
  - `OLLAMA_MODEL`: Target model (defaults to `llama3` or `llama3.2:1b`).
- **Endpoint Call**:
  - `POST /api/generate`
  - Payload:
    ```json
    {
      "model": "llama3",
      "prompt": "<prompt>",
      "system": "<persona_system_prompt>",
      "stream": false
    }
    ```
- **Error & Timeout Handling**:
  - Set to a generous HTTP timeout of 120 seconds.
  - The Python helper handles `httpx.TimeoutException` by returning: `⚠️ Ollama timeout — model is loading. Try again in 30s.`.
  - Ollama system-level errors (like model not found) are extracted and surfaced directly.

---

## 5. Web Search (RAG Fallback)
- **Path**: `integrations/search/client.go`
- **DuckDuckGo Client**:
  - Performs non-API scraping of DuckDuckGo's HTML search interface (`https://html.duckduckgo.com/html/`).
  - Extracts title, URL, and snippet text from top results.
- **Wikipedia Client**:
  - Uses the official Wikipedia API: `https://id.wikipedia.org/w/api.php`
  - Resolves pages, queries details, and parses the clean summary page text.
- **Context Injection**:
  - Relevancy filters discard unrelated data (e.g. matching town histories instead of Umrah procedures).
  - The gathered content is formatted as context strings for prompt injection.
