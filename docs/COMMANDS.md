# Syumra Agent — Commands Reference

This document provides a comprehensive reference for all commands available in the `@SyumraBot` Telegram interface. 

> [!IMPORTANT]
> All commands are protected by an admin-only gate. Any messages sent from a chat ID not matching the configured `TELEGRAM_CHAT_ID` are silently dropped to ensure secure operation.

---

## Command Categories

1. [Agent 1 — Content Factory](#agent-1--content-factory)
2. [Agent 2 — Analytics & Insights](#agent-2--analytics--insights)
3. [Agent 3 — Influencer Outreach](#agent-3--influencer-outreach)
4. [Agent 4 — Community FAQ](#agent-4--community-faq)
5. [Agent 5 — Knowledge Base](#agent-5--knowledge-base)
6. [Platform & Posting](#platform--posting)

---

## Agent 1 — Content Factory

The Content Factory handles research, copywriting, tips generation, and scheduling recommendations.

### `/research`
Fetches a list of trending Umrah keywords and topics based on seed data.
- **Arguments**: None
- **Response Format**:
  ```markdown
  🔍 *Research Results*

  *Keywords:* keyword1 · keyword2
  *Topics:* topic1 · topic2
  ```
- **Example**:
  ```
  🔍 *Research Results*

  *Keywords:* tata cara umrah · panduan umrah mandiri · tips umrah hemat · doa tawaf · sa'i umrah
  *Topics:* niat ihram · tawaf · sa'i · tahalul · ziarah madinah · persiapan umrah
  ```

### `/caption <topic>`
Drafts a structured Instagram/TikTok carousel caption for the specified topic.
- **Arguments**: `<topic>` (Defaults to `"umrah"` if omitted)
- **Pipeline Under the Hood**:
  1. Checks the local MongoDB Knowledge Base (KB) via the Search integration.
  2. **If KB match found**: Formats the caption deterministically using the cached facts. *No LLM is invoked, guaranteeing 100% accuracy.*
  3. **If NO KB match found**: Performs web-based RAG (DuckDuckGo + Wikipedia), constructs a context window, and asks the local Ollama LLM to draft the caption.
  4. **Heartbeat Pattern**: Sends updates every 20 seconds (`⏳ Caption — LLM still generating...`) while waiting for Ollama to finish.
- **Response Format**:
  ```markdown
  🔥 [1-2 sentences viral hook]
  📌 [Fact Point 1]
  📌 [Fact Point 2]
  📌 [Fact Point 3]
  💡 [Call-To-Action (CTA)]
  #hashtags...
  ```

### `/tips` (or `/tip`)
Generates an inspiring daily Umrah tip in Indonesian using Ollama.
- **Arguments**: None
- **Pipeline Under the Hood**:
  - Prompts Ollama using a tailored daily tip system prompt.
  - Selects randomly from topics like niat ihram, tawaf, sa'i, tahalul, ziarah, adab masjidil haram, and physical preparation.
- **Response Format**:
  ```markdown
  💡 *Tips Umrah Hari Ini*
  
  [Topic Title]
  [2-3 sentences practical explanation]
  📖 [Relevant short Quran/Hadith + Indonesian translation]
  
  📱 Download Syumra untuk panduan Umrah lengkap di genggamanmu.
  #syumra #tipsumrah ...
  ```

### `/schedule`
Lists the optimal posting times for Instagram and TikTok.
- **Arguments**: None
- **Response Format**:
  - Lists the target local times, platform, and strategic reason based on Indonesian user engagement patterns.

---

## Agent 2 — Analytics & Insights

The Analytics agent monitors profile stats and triggers warning flags when growth targets are missed.

### `/kpi`
Fetches live account-level metrics from Instagram (Meta Graph API) and TikTok (Creator Info API) and displays progress against the current phase targets.
- **Arguments**: None
- **Response Format**:
  - Detailed breakdown of Instagram followers, posts, TikTok followers, likes, videos, and percentage completion of phase targets.
  - *Note: If credentials are not configured, it uses cached metrics or default mocks.*

### `/report`
Generates a complete status report combining live KPI metrics and pattern findings (growth trends, anomalies, engagement drops).
- **Arguments**: None

### `/patterns`
Analyzes recent metrics to isolate specific growth patterns (e.g. low post frequency warnings, rapid follower changes).
- **Arguments**: None

### `/alert_on`
Enables the daily scheduled KPI digest message. The bot will automatically send a `/report` at `08:00 WIB` every morning.
- **Arguments**: None

### `/alert_off`
Disables the daily digest.
- **Arguments**: None

---

## Agent 3 — Influencer Outreach

The Outreach agent scans for potential brand ambassadors and drafts outreach messages.

### `/prospect`
Returns a ranked list of influencers to target for outreach.
- **Arguments**: None
- **Details**:
  - Influencers are grouped into Nano, Micro, and Macro tiers with estimated engagement and relevance score. (Currently uses a seeded static list).

### `/dm <tier> <username>`
Generates a personalized direct message draft for the target influencer using Ollama.
- **Arguments**: `<tier>` (nano, micro, macro) and `<username>` (influencer handle)
- **Pipeline Under the Hood**:
  1. Loads the matching tier template.
  2. Generates personalized copy using Ollama.
  3. Registers the draft attempt in the CRM.
- **Response Format**:
  ```markdown
  [Personalized outreach text...]

  ⚠️ HUMAN: Send this from your official @syumraid account
  ```

### `/crm`
Returns the list of recent outreach logs.
- **Arguments**: None
- **Details**:
  - Shows username, tier, status (e.g. "drafted"), and timestamp.
  - *Note: CRM storage is currently in-memory and will be lost on container restart.*

---

## Agent 4 — Community FAQ

### `/faq <question>`
Answers user questions about Umrah rituals, rules, and rules of conduct.
- **Arguments**: `<question>`
- **Pipeline Under the Hood**:
  - Proxies the request to the Python FastAPI community service.
  - Generates a warm, friendly, Islamic-style response utilizing local Ollama models.
- **Response Format**:
  - 2-3 paragraph answer.
  - Short Qur'anic/Hadith reference.
  - Mention of Syumra application features.
  - Closing dua.

---

## Agent 5 — Knowledge Base

The Knowledge Base agent handles fact enrichment and MongoDB storage updates.

### `/learn <topic> | <triggers> | <facts>`
Updates or adds facts to the local MongoDB knowledge base.
- **Arguments**:
  - `topic`: The subject name (e.g., `Tawaf`)
  - `triggers`: Comma-separated query strings that trigger this topic.
  - `facts`: Detailed description/notes.
- **Pipeline Under the Hood**:
  1. Performs a DuckDuckGo/Wikipedia search for the topic.
  2. Sends the manual facts and search context to Ollama to normalize, filter out irrelevant text, and enrich.
  3. Writes the enriched facts directly to MongoDB.
- **Response Format**:
  ```
  ✅ Knowledge Base diupdate dengan data web!
  Topik: <topic>
  Triggers: <triggers>
  ```

---

## Platform & Posting

### `/post_ig <caption>`
Prepares a post caption for Instagram.
- **Arguments**: `<caption>` or `<topic>`
- **Details**: Proxies to Python `/post/instagram` endpoint, returning the compiled caption. (Does not call the Go Meta Graph API Publish directly).

### `/post_tt <caption>`
Prepares a video post for TikTok.
- **Arguments**: `<caption>`
- **Response Format**:
  - Returns the TikTok caption alongside a link pointing to the manual TikTok Web Upload portal.

### `/status`
Shows the status of the last three post records from the log.
- **Arguments**: None
