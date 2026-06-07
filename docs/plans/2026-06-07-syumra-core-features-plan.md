# Syumra Agent Core Features Alignment Implementation Plan

> **For Claude:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task.

**Goal:** Complete the full RAG Search Provider Chain (SearXNG + Tavily + Wikipedia), MongoDB Search Cache, Instagram metrics dynamic engagement calculation, and Instagram/TikTok publishing and status command wiring in `syumra-agent`.

**Architecture:** Extend Search Integration Layer with SearXNG/Tavily client calls and MongoDB caching. Add dynamic media query API to Instagram Integration Layer. Update Content and Analytics Agents. Wire `/post_ig`, `/post_tt`, and `/status` in Gateway Layer.

**Tech Stack:** Go 1.23, MongoDB Driver, go-telegram-bot-api, HTTP REST

---

## User Review Required
* **Tavily API Key**: Ensure `TAVILY_API_KEY` is set in the local `.env` if testing Tavily fallback.
* **SearXNG local URL**: Local SearXNG container endpoint is assumed to be `http://localhost:8080` (or `http://searxng:8080` internally within the Docker bridge).

---

## Open Questions
* None. All aspects have been approved.

---

## Proposed Changes

### Task 1: Search Cache Implementation

**Files:**
- Create: `integrations/search/cache.go`
- Create: `integrations/search/cache_test.go`
- Modify: `integrations/search/client.go`

**Step 1: Write the Cache Client**
Create `integrations/search/cache.go` to handle caching queries in MongoDB:
```go
package search

import (
	"context"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type CacheEntry struct {
	Query     string    `bson:"query"`
	Results   []Result  `bson:"results"`
	CreatedAt time.Time `bson:"created_at"`
}

var cacheCol *mongo.Collection

func InitCache(dbClient *mongo.Client) {
	cacheCol = dbClient.Database("syumra").Collection("search_cache")
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// TTL Index of 24 hours
	indexModel := mongo.IndexModel{
		Keys:    bson.D{{Key: "created_at", Value: 1}},
		Options: options.Index().SetExpireAfterSeconds(24 * 3600),
	}
	cacheCol.Indexes().CreateOne(ctx, indexModel)
}

func GetCache(query string) ([]Result, bool) {
	if cacheCol == nil {
		return nil, false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	var entry CacheEntry
	err := cacheCol.FindOne(ctx, bson.M{"query": query}).Decode(&entry)
	if err != nil {
		return nil, false
	}
	return entry.Results, true
}

func SetCache(query string, results []Result) {
	if cacheCol == nil {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	entry := CacheEntry{
		Query:     query,
		Results:   results,
		CreatedAt: time.Now(),
	}
	opts := options.Update().SetUpsert(true)
	cacheCol.UpdateOne(ctx, bson.M{"query": query}, bson.M{"$set": entry}, opts)
}
```

**Step 2: Verify Compilation**
Run: `go build ./integrations/search/...`
Expected: PASS

---

### Task 2: SearXNG and Tavily Search Integration

**Files:**
- Modify: `integrations/search/client.go`
- Create: `integrations/search/client_test.go`

**Step 1: Write Search Methods**
Modify `integrations/search/client.go` to support SearXNG and Tavily Search API:
```go
// Add fields and env loading for SearXNG and Tavily API
type Client struct {
	http       *http.Client
	searxngURL string
	tavilyKey  string
}

func New() *Client {
	return &Client{
		http:       &http.Client{Timeout: 10 * time.Second},
		searxngURL: getEnv("SEARXNG_URL", "http://searxng:8080"),
		tavilyKey:  os.Getenv("TAVILY_API_KEY"),
	}
}
```
Add `searxngSearch` and `tavilySearch` methods:
```go
func (c *Client) searxngSearch(query string) ([]Result, error) {
	reqURL := fmt.Sprintf("%s/search?q=%s&format=json", c.searxngURL, url.QueryEscape(query))
	body, err := c.get(reqURL)
	if err != nil {
		return nil, err
	}
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	var results []Result
	for _, r := range data.Results {
		results = append(results, Result{
			Title:   r.Title,
			Snippet: stripHTML(r.Content),
			Source:  "SearXNG",
		})
	}
	return results, nil
}

func (c *Client) tavilySearch(query string) ([]Result, error) {
	if c.tavilyKey == "" {
		return nil, fmt.Errorf("no tavily api key")
	}
	payload := map[string]interface{}{
		"api_key": c.tavilyKey,
		"query":   query,
	}
	b, _ := json.Marshal(payload)
	resp, err := c.http.Post("https://api.tavily.com/search", "application/json", bytes.NewBuffer(b))
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var data struct {
		Results []struct {
			Title   string `json:"title"`
			Content string `json:"content"`
		} `json:"results"`
	}
	if err := json.Unmarshal(body, &data); err != nil {
		return nil, err
	}
	var results []Result
	for _, r := range data.Results {
		results = append(results, Result{
			Title:   r.Title,
			Snippet: r.Content,
			Source:  "Tavily",
		})
	}
	return results, nil
}
```
Update `SearchWebOnly` to follow the chain:
```go
func (c *Client) SearchWebOnly(query string) []Result {
	if cached, ok := GetCache(query); ok {
		return cached
	}

	var results []Result
	if r, err := c.searxngSearch(query); err == nil && len(r) > 0 {
		results = append(results, r...)
	} else if r, err := c.tavilySearch(query); err == nil && len(r) > 0 {
		results = append(results, r...)
	}

	if r, err := c.wikiPageSections(query, "id"); err == nil {
		results = append(results, r...)
	}
	
	// Deduplicate and limit to 4
	seen := map[string]bool{}
	var out []Result
	for _, r := range results {
		if !seen[r.Title] && strings.TrimSpace(r.Snippet) != "" {
			seen[r.Title] = true
			out = append(out, r)
		}
		if len(out) >= 4 {
			break
		}
	}

	if len(out) > 0 {
		SetCache(query, out)
	}
	return out
}
```

**Step 2: Run tests**
Run: `go test -v ./integrations/search/...`
Expected: PASS

---

### Task 3: RAG Fallback and Relevancy Filter

**Files:**
- Modify: `agents/content/agent.go`
- Create: `agents/content/agent_test.go`

**Step 1: Implement Relevancy Filter and Fallback RAG**
In `agents/content/agent.go`, modify `DraftCaption`:
```go
func (a *Agent) DraftCaption(topic string) (DraftResult, error) {
	// 1. Try local KB first
	results := a.search.Search(topic)
	if len(results) == 1 && results[0].Source == "Syumra KB" {
		caption := buildKBCaption(topic, results[0].Snippet)
		return DraftResult{Caption: caption, Hashtags: extractHashtags(caption)}, nil
	}

	// 2. KB miss — Fallback to web search
	webResults := a.search.SearchWebOnly(topic)
	var filtered []search.Result
	keywords := []string{"umrah", "umroh", "tawaf", "sai", "sa'i", "ihram", "miqat", "kabah", "makkah", "madinah", "islam"}
	for _, r := range webResults {
		lowerContent := strings.ToLower(r.Snippet)
		isRelevant := false
		for _, kw := range keywords {
			if strings.Contains(lowerContent, kw) {
				isRelevant = true
				break
			}
		}
		if isRelevant {
			filtered = append(filtered, r)
		}
	}

	ctx := search.FormatContext(filtered)
	var prompt string
	if ctx != "" {
		prompt = fmt.Sprintf(
			`Kamu copywriter Syumra. Buat caption Instagram tentang "%s".
Fakta dari internet: %s
Format: hook singkat → 3 poin fakta (pakai •) → hashtag.
Bahasa Indonesia.`, topic, ctx)
	} else {
		prompt = fmt.Sprintf(
			`Kamu copywriter Syumra. Buat caption Instagram tips Umrah tentang "%s".
Format: hook singkat → 3 poin (pakai •) → hashtag.
Bahasa Indonesia.`, topic)
	}

	result, err := a.llm.Generate(ollama.GenerateRequest{Prompt: prompt})
	if err != nil {
		return DraftResult{}, err
	}
	return DraftResult{Caption: result, Hashtags: extractHashtags(result)}, nil
}
```

**Step 2: Run tests**
Run: `go test -v ./agents/content/...`
Expected: PASS

---

### Task 4: Instagram Media Insights Client Method

**Files:**
- Modify: `integrations/instagram/client.go`

**Step 1: Write GetMediaInsights Method**
In `integrations/instagram/client.go`, add `MediaInsights` struct and fetch method:
```go
type MediaInsights struct {
	TotalLikes    int
	TotalComments int
}

func (c *Client) GetMediaInsights() (MediaInsights, error) {
	if c.IGUserID == "" || c.AccessToken == "" {
		return MediaInsights{}, fmt.Errorf("META credentials not configured")
	}
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s/media?fields=like_count,comments_count&limit=10&access_token=%s",
		c.IGUserID, c.AccessToken,
	)
	resp, err := http.Get(url)
	if err != nil {
		return MediaInsights{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var result struct {
		Data []struct {
			LikeCount    int `json:"like_count"`
			CommentsCount int `json:"comments_count"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &result); err != nil {
		return MediaInsights{}, err
	}

	insights := MediaInsights{}
	for _, m := range result.Data {
		insights.TotalLikes += m.LikeCount
		insights.TotalComments += m.CommentsCount
	}
	return insights, nil
}
```

**Step 2: Verify Compilation**
Run: `go build ./integrations/instagram/...`
Expected: PASS

---

### Task 5: Dynamic Analytics Engagement Calculation

**Files:**
- Modify: `agents/analytics/agent.go`

**Step 1: Update Collect to calculate dynamically**
In `agents/analytics/agent.go`:
```go
func (a *Agent) Collect() (Snapshot, error) {
	igData, igErr := a.ig.GetInsights()
	ttData, ttErr := a.tt.GetCreatorInfo()
	if igErr != nil || ttErr != nil {
		return Snapshot{Cached: true}, fmt.Errorf("partial failure: ig=%v tt=%v", igErr, ttErr)
	}
	
	// Dynamic engagement calculation
	engagement := 0.0
	if igData.Followers > 0 {
		mediaInsights, err := a.ig.GetMediaInsights()
		if err == nil {
			engagement = float64(mediaInsights.TotalLikes+mediaInsights.TotalComments) / float64(igData.Followers) * 100
		}
	}

	return Snapshot{
		IGFollowers:     igData.Followers,
		IGEngagement:    engagement,
		IGPostsThisWeek: igData.MediaCount,
		TikTokFollowers: ttData.FollowerCount,
		CollectedAt:     time.Now(),
	}, nil
}
```

**Step 2: Verify Compilation**
Run: `go build ./agents/analytics/...`
Expected: PASS

---

### Task 6: Instagram Publishing Command Wiring

**Files:**
- Modify: `gateway/telegram.go`

**Step 1: Update case "post_ig"**
In `gateway/telegram.go`:
```go
	case "post_ig":
		if args == "" {
			reply = "❌ Penggunaan: /post_ig <topik atau caption>"
			break
		}
		caption := args
		// If short, assume it's a topic and draft a caption first
		if len(args) < 50 {
			b.send(chatID, "✍️ Drafting caption for topic: "+args+"...")
			draft, err := b.contentAgent.DraftCaption(args)
			if err != nil {
				reply = "❌ caption draft failed: " + err.Error()
				break
			}
			caption = draft.Caption
		}

		b.send(chatID, "📸 Publishing to Instagram...")
		result, err := b.api.Publish(instagram.PostRequest{Caption: caption}) // Wait, it should use b.contentAgent's client but b.api is tgbotapi, so we use b.analytics or pass client.
		// Wait, Bot does not have instagram.Client directly as a field, let's add it or pass it.
```
Wait! `Bot` constructor in `gateway/telegram.go`:
```go
func New(cfg Config, ig *instagram.Client, tt *tiktok.Client, ...)
```
So we can store `ig` and `tt` in `Bot` struct fields! Let's update `Bot` struct:
```go
type Bot struct {
	cfg          Config
	api          *tgbotapi.BotAPI
	contentAgent *content.Agent
	analytics    *analytics.Agent
	outreach     *outreach.Agent
	ig           *instagram.Client
	tt           *tiktok.Client
	postLog      []postRecord
	postMu       sync.Mutex
	lastSnap     analytics.Snapshot
	snapMu       sync.RWMutex
	alertEnabled bool
}
```
And wire in `New`:
```go
	return &Bot{
		cfg:          cfg,
		api:          api,
		contentAgent: ca,
		analytics:    ana,
		outreach:     out,
		ig:           ig,
		tt:           tt,
	}, nil
```
Then for `post_ig`:
```go
	case "post_ig":
		if args == "" {
			reply = "❌ Penggunaan: /post_ig <topik atau caption>"
			break
		}
		caption := args
		if len(args) < 50 {
			b.send(chatID, "✍️ Drafting caption for topic: "+args+"...")
			draft, err := b.contentAgent.DraftCaption(args)
			if err != nil {
				reply = "❌ caption draft failed: " + err.Error()
				break
			}
			caption = draft.Caption
		}

		b.send(chatID, "📸 Publishing to Instagram...")
		result, err := b.ig.Publish(instagram.PostRequest{Caption: caption})
		if err != nil {
			b.addPostLog("Instagram", caption, "failed")
			reply = "❌ IG publish failed: " + err.Error()
		} else {
			b.addPostLog("Instagram", caption, "published")
			reply = "✅ Post published to Instagram! ID: " + result.PostID
		}
```

---

### Task 7: TikTok Publishing Command Wiring

**Files:**
- Modify: `gateway/telegram.go`

**Step 1: Update case "post_tt"**
In `gateway/telegram.go`:
```go
	case "post_tt":
		if args == "" {
			reply = "❌ Penggunaan: /post_tt <topik atau caption>"
			break
		}
		caption := args
		if len(args) < 50 {
			b.send(chatID, "✍️ Drafting caption for topic: "+args+"...")
			draft, err := b.contentAgent.DraftCaption(args)
			if err != nil {
				reply = "❌ caption draft failed: " + err.Error()
				break
			}
			caption = draft.Caption
		}

		b.addPostLog("TikTok", caption, "queued")
		reply = b.tt.PreparePost(caption)
```

**Step 2: Verify Compilation**
Run: `go build ./cmd/main.go`
Expected: PASS

---

## Verification Plan

### Automated Tests
Run: `go test ./...` in the `syumra-agent` directory.

### Manual Verification
Run the bot locally:
`docker compose up -d --build agent`
Test commands in Telegram:
* `/post_ig rukun umrah` -> verify caption drafted, published to IG mock/live, and logged to `/status`.
* `/post_tt tawaf` -> verify caption drafted, manual instructions returned, and logged to `/status`.
* `/status` -> check list of last posts.
* `/kpi` -> verify dynamic ER percentage.
