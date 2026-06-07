# Syumra Agent — Knowledge Base Reference

Syumra Agent leverages a **local RAG (Retrieval-Augmented Generation) pipeline** backed by a **MongoDB knowledge base** to generate 100% accurate, hallucination-free content on core Umrah topics.

---

## 1. Schema & Indexes

The knowledge base is stored in a MongoDB collection named `knowledge` under the `syumra` database.

### Document Schema
```json
{
  "topic": "Rukun & Wajib Umrah",
  "facts": "RUKUN UMRAH (jika ditinggalkan, umrah tidak sah):\n1. Ihram — niat masuk ihram dari miqat\n2. Tawaf...",
  "triggers": ["rukun umrah", "syarat umrah", "wajib umrah", "tata cara umrah", "urutan umrah"]
}
```

### Text Indexing
To support fuzzy querying, a text index is created over the `topic` and `triggers` fields:
- **Topic Weight**: `2`
- **Triggers Weight**: `10` (Triggers have the highest weight to ensure key phrase matching triggers the correct document)

---

## 2. RAG Pipeline Prioritization

When a user requests a caption via `/caption <topic>`, the system prioritizes accuracy:

```
                  /caption <topic>
                          │
                          ▼
            Query MongoDB Knowledge Base
                          │
            ┌─────────────┴─────────────┐
            ▼                           ▼
      [ Match Found ]            [ No Match Found ]
            │                           │
  Deterministic Template          Search Web Only
     (No LLM Call)             (DuckDuckGo + Wikipedia)
            │                           │
            │                     Format Context
            │                           │
            │                     Call Ollama LLM
            │                     (heartbeat 20s)
            ▼                           ▼
       Draft Caption               Draft Caption
```

### Path A: Deterministic KB Match (Zero Hallucination)
If a single KB match is found:
- The system bypasses Ollama completely.
- A deterministic template parser (`buildKBCaption`) formats the raw `facts` text with pre-designed hooks, emojis, and hashtags.
- **Benefit**: Guaranteed doctrinal accuracy for sacred rituals (Tawaf, Ihram, etc.) with 0ms LLM latency and no LLM API cost.

### Path B: Web-Search RAG Fallback
If no KB match is found:
- The system queries DuckDuckGo and Wikipedia for the topic.
- A clean context window is generated from search results.
- If the search results are found to be irrelevant (e.g. general geographic profiles instead of Umrah instructions), they are filtered out to prevent prompt pollution.
- The local Ollama LLM (`llama3`/`llama3.2:1b`) drafts a caption using the filtered context and fallback knowledge.

---

## 3. Search Matching Algorithm

To prevent false positives caused by raw MongoDB `$text` search score calculations (keyword stuffing), `knowledge.Lookup` implements a **Substring Match Filtering** step:

1. **Candidate Retrieval**: Fetches the top 10 scoring documents matching the search terms from MongoDB.
2. **Deterministic Scan**: Checks the topic name and every item in the `triggers` array.
3. **Trigger Weighting**: Finds the candidate document whose topic name or trigger contains the longest exact match to the query.
4. **Final Fallback**: If no direct exact substring match is found, it falls back to the top document returned by the MongoDB text score ranking.

---

## 4. Updates & Seeding

### Automatic Seeding
When the system starts up, the Go package `init()` function:
1. Connects to the MongoDB instance.
2. Checks if the `knowledge` collection has any documents.
3. If empty, it automatically seeds the database with the built-in `defaultIndex` — containing hundreds of seeded entries spanning Rukun Umrah, Miqat points, Tawaf prayers, and Medina history.

### The `/learn` Command
Admins can dynamically grow the knowledge base by running:
`/learn <topic> | <triggers> | <facts>`

**Under the Hood**:
1. The gateway bot triggers a DuckDuckGo search on the `<topic>`.
2. It sends the search results along with the admin's custom `<facts>` to Ollama.
3. Ollama acts as a researcher, filtering out spam or irrelevant details, and formats the facts into a concise list of bullet points.
4. The bot performs a MongoDB **Upsert** operations:
   - Sets the `facts` to the newly enriched text.
   - Appends any new triggers to the `triggers` array using `$addToSet` to prevent duplicates.
