# Syumra Agent — Developer & Contributor Guide

Welcome! This document outlines how to extend the `syumra-agent` codebase, add new Telegram commands, introduce new agents, or modify the local integrations.

---

## 1. Architectural Layers

The system follows a strict 3-tier layout:
1. **Gateway Layer**: Deals with entry points (incoming Telegram commands, web server requests, and WIB-scheduled cron jobs).
2. **Agent Layer**: Orchestrates business logic, runs search checks, schedules, or drafts content.
3. **Integration Layer**: Handles low-level network calls (Meta Graph API, TikTok Open API, Ollama LLM, MongoDB database clients, and web search engines).

---

## 2. How to Add a New Telegram Command

To introduce a new command (e.g. `/audit`):

1. **Implement the logic**: Add helper methods in the corresponding agent package (e.g., `agents/analytics/agent.go`).
2. **Register the switch case**:
   Open [telegram.go](file:///Users/Project/syumra-project/syumra-agent/gateway/telegram.go) and add your command to the dispatch switch block:
   ```go
   case "audit":
       reply = b.analytics.RunAudit()
   ```
3. **Update Help Reference**:
   Append the command syntax and a brief description to the `helpText` constant at the bottom of [telegram.go](file:///Users/Project/syumra-project/syumra-agent/gateway/telegram.go#L386-L414).

---

## 3. How to Create a New Agent

### In the Go Backend
1. Create a new directory under `agents/` (e.g., `agents/security/agent.go`).
2. Define the Agent struct:
   ```go
   package security
   
   type Agent struct {}
   func New() *Agent { return &Agent{} }
   ```
3. Wire the agent:
   - Instantiate the agent in [main.go](file:///Users/Project/syumra-project/syumra-agent/cmd/main.go).
   - Pass the new agent dependency to `gateway.New(...)` in [telegram.go](file:///Users/Project/syumra-project/syumra-agent/gateway/telegram.go#L65-L82).

### In the Python Community Service
1. Add a new route handler in the FastAPI router [router.py](file:///Users/Project/syumra-project/syumra-agent/community/gateway/router.py).
2. Implement the prompt templates or processing logic under `community/agents/`.
3. If dependencies are added, include them in `community/requirements.txt`.
4. Rebuild the container: `docker compose up -d --build community`.

---

## 4. Modifying the Knowledge Base & Database Schema

The database code is centralized in [umrah.go](file:///Users/Project/syumra-project/syumra-agent/integrations/knowledge/umrah.go).

- **Modify Fields**: Update the `Document` struct (annotated with `bson` tags).
- **Adding Search Indexes**: Update the `indexModel` inside `init()` if text search weights need adjustment.
- **Seeding New Default Facts**: Append entries to the package-private `defaultIndex` array. To force re-seeding on next container startup, wipe the collection:
  ```bash
  docker exec -it syumra-agent-mongodb-1 mongosh syumra --eval "db.knowledge.drop()"
  docker compose restart agent
  ```

---

## 5. Coding Standards

- **Go Code**:
  - Format your files using `go fmt ./...`.
  - Avoid using external APIs directly inside agents; always mock or abstract API calls under `integrations/`.
- **Python Code**:
  - Use `pydantic` schemas for validating requests/responses in API routers.
  - Standardize error responses using `fastapi.HTTPException`.
