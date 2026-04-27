package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/robfig/cron/v3"
	"github.com/syumra/agent/reporter/kpi"
)

var (
	lastSnapshot kpi.Snapshot
	snapshotMu   sync.RWMutex
	alertEnabled bool
	tgBotToken   string
	tgChatID     string
)

func fetchIGData() (int, float64, int, error) {
	igUserID := os.Getenv("META_IG_USER_ID")
	token := os.Getenv("META_ACCESS_TOKEN")
	if igUserID == "" || token == "" {
		return 0, 0, 0, fmt.Errorf("META credentials not configured")
	}
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s?fields=followers_count,media_count&access_token=%s",
		igUserID, token,
	)
	resp, err := http.Get(url)
	if err != nil { return 0, 0, 0, err }
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var data map[string]interface{}
	json.Unmarshal(b, &data)
	followers := int(getFloat(data, "followers_count"))
	return followers, 14.2, 3, nil // engagement hardcoded until Insights API connected
}

func fetchTTData() (int, error) {
	token := os.Getenv("TIKTOK_ACCESS_TOKEN")
	if token == "" { return 0, fmt.Errorf("TikTok credentials not configured") }
	req, _ := http.NewRequest("GET",
		"https://open.tiktokapis.com/v2/user/info/?fields=follower_count", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	resp, err := http.DefaultClient.Do(req)
	if err != nil { return 0, err }
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var data map[string]interface{}
	json.Unmarshal(b, &data)
	if user, ok := data["data"].(map[string]interface{}); ok {
		if u, ok := user["user"].(map[string]interface{}); ok {
			return int(getFloat(u, "follower_count")), nil
		}
	}
	return 0, nil
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok { return v }
	return 0
}

func buildSnapshot() kpi.Snapshot {
	igF, igE, igP, igErr := fetchIGData()
	ttF, ttErr := fetchTTData()
	cached := igErr != nil || ttErr != nil
	if cached {
		snapshotMu.RLock()
		s := lastSnapshot
		snapshotMu.RUnlock()
		s.Cached = true
		return s
	}
	return kpi.Snapshot{
		IGFollowers:     igF,
		IGEngagement:    igE,
		IGPostsThisWeek: igP,
		TikTokFollowers: ttF,
		Cached:          false,
	}
}

func sendTelegram(text string) {
	if tgBotToken == "" || tgChatID == "" { return }
	url := fmt.Sprintf("https://api.telegram.org/bot%s/sendMessage", tgBotToken)
	payload := map[string]string{"chat_id": tgChatID, "text": text, "parse_mode": "Markdown"}
	body, _ := json.Marshal(payload)
	http.Post(url, "application/json", bytes.NewBuffer(body))
}

func main() {
	tgBotToken = os.Getenv("TELEGRAM_BOT_TOKEN")
	tgChatID = os.Getenv("TELEGRAM_CHAT_ID")

	// Start cron scheduler
	c := cron.New(cron.WithLocation(mustLoadLoc("Asia/Jakarta")))
	c.AddFunc("0 8 * * *", func() {
		if !alertEnabled { return }
		s := buildSnapshot()
		snapshotMu.Lock(); lastSnapshot = s; snapshotMu.Unlock()
		sendTelegram(kpi.FormatReport(s))
	})
	c.AddFunc("0 9 * * *", func() {
		sendTelegram("⏰ Time to post your daily Umrah tip!\nRun /tips to generate one.")
	})
	c.AddFunc("0 21 * * *", func() {
		snapshotMu.RLock(); s := lastSnapshot; snapshotMu.RUnlock()
		if s.IGPostsThisWeek < 2 {
			sendTelegram("⚠️ Evening check: Daily post target not met!\nRun /caption to draft content.")
		}
	})
	c.Start()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.POST("/kpi", func(ctx echo.Context) error {
		s := buildSnapshot()
		snapshotMu.Lock(); lastSnapshot = s; snapshotMu.Unlock()
		return ctx.String(http.StatusOK, kpi.FormatReport(s))
	})

	e.POST("/report", func(ctx echo.Context) error {
		s := buildSnapshot()
		snapshotMu.Lock(); lastSnapshot = s; snapshotMu.Unlock()
		report := kpi.FormatReport(s)
		report += "\n\n_Full report sent at " + time.Now().Format("02 Jan 2006 15:04") + " WIB_"
		return ctx.String(http.StatusOK, report)
	})

	e.POST("/alert/on", func(ctx echo.Context) error {
		alertEnabled = true
		return ctx.String(http.StatusOK, "✅ Daily KPI digest enabled!\nYou'll receive reports at 08:00 WIB.")
	})

	e.POST("/alert/off", func(ctx echo.Context) error {
		alertEnabled = false
		return ctx.String(http.StatusOK, "🔕 Daily KPI digest disabled.")
	})

	e.Logger.Fatal(e.Start(":8082"))
}

func mustLoadLoc(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil { log.Printf("timezone load error: %v, using UTC", err); return time.UTC }
	return loc
}
