# Syumra Agent — Core Features Alignment Design Document

**Date:** 2026-06-07  
**Status:** Approved  
**Author:** Antigravity & Syumra Team  

---

## 1. Overview
This design document details the technical implementation plan to align the `syumra-agent` codebase with the architecture and features defined in the `index.html` concept reference. It addresses three primary areas:
1. **Instagram Publishing & History Logging**: Wiring `/post_ig` to the Meta Graph API publishing endpoint and logging all posts (`/status` integration).
2. **Advanced RAG Search Chain & Caching**: Integrating SearXNG, Tavily Search API, and a 24-hour TTL MongoDB cache for web search fallbacks.
3. **Dynamic Engagement Calculation**: Replacing the hardcoded `14.2%` engagement rate with dynamic statistics calculated from the last 10 Instagram posts.

---

## 2. Proposed Changes

### Integration Layer

#### `integrations/search/client.go`
* **SearXNG Integration**: Add a method to query the local SearXNG service at `http://searxng:8080/search?q=<query>&format=json`.
* **Tavily Integration**: Add a method to query the Tavily API at `https://api.tavily.com/search`, utilizing the `TAVILY_API_KEY` environment variable.
* **Search Cache (`syumra.search_cache`)**:
  * Define `CacheEntry` struct with `query`, `results`, and `created_at` fields.
  * Implement MongoDB query and insert helpers.
  * In the initialization block, create a TTL index on `created_at` with a 24-hour duration.
* **Unified Search Chain**:
  1. Check MongoDB cache.
  2. If cached, return results.
  3. If miss, query in order: SearXNG -> Tavily (if key set) -> Wikipedia -> DuckDuckGo.
  4. Deduplicate results, save to cache asynchronously, and return them.

#### `integrations/instagram/client.go`
* **GetMediaInsights**: Query `GET https://graph.facebook.com/v19.0/{ig_user_id}/media?fields=like_count,comments_count&limit=10&access_token={token}` to fetch the metrics of the last 10 posts. Return a struct containing the aggregated counts.

---

### Agent Layer

#### `agents/content/agent.go`
* **RAG Flow Update**:
  * In `DraftCaption`, on a KB miss, call the search client's search chain to fetch web results.
  * Run a keyword-based relevancy filter (e.g. searching for *Makkah, Madinah, Ihram, Tawaf, Sa'i, Umrah, Ka'bah, Islam*) on the snippets before constructing the LLM prompt.

#### `agents/analytics/agent.go`
* **Engagement Calculation**:
  * Update `Collect()` to fetch media metrics via `instagram.Client.GetMediaInsights()`.
  * Calculate engagement rate: `(Likes + Comments) / Followers * 100` (safety-checked for zero followers).

---

### Gateway Layer

#### `gateway/telegram.go`
* **`/post_ig` Wiring**: Draft a caption using `b.contentAgent.DraftCaption(args)` (or use the raw caption if already provided), call `b.ig.Publish()`, log status via `b.addPostLog()`, and reply to Telegram.
* **`/post_tt` Wiring**: Draft caption, call `b.tt.PreparePost()`, log status via `b.addPostLog()`, and return upload instructions.
* **`/status` Logging**: Automatically record post status to `b.postLog` so the status command displays accurate details.

---

## 3. Verification Plan

### Automated Tests
* We will verify compiled and test execution locally via:
  ```bash
  go test ./...
  ```

### Manual Verification
* Deploy containers locally using `docker compose up -d --build`.
* Run `/kpi` and check that engagement rate calculations succeed without crashing.
* Run `/post_ig` and `/post_tt` and check `/status` to confirm histories are correctly stored and retrieved.
