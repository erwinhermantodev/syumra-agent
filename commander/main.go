package main

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/syumra/agent/commander/instagram"
	"github.com/syumra/agent/commander/tiktok"
)

type PostRecord struct {
	Platform  string
	Caption   string
	Status    string
	CreatedAt time.Time
}

var (
	postLog []PostRecord
	mu      sync.Mutex
)

func addLog(platform, caption, status string) {
	mu.Lock()
	defer mu.Unlock()
	postLog = append([]PostRecord{{platform, caption, status, time.Now()}}, postLog...)
	if len(postLog) > 20 {
		postLog = postLog[:20]
	}
}

func main() {
	ig := instagram.NewClient()
	tt := tiktok.NewClient()

	e := echo.New()
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	e.POST("/post/instagram", func(c echo.Context) error {
		var body struct{ Caption string `json:"caption"` }
		c.Bind(&body)
		if body.Caption == "" {
			return c.String(http.StatusBadRequest, "❌ caption is required")
		}
		containerID, err := ig.CreateMediaContainer(body.Caption)
		if err != nil {
			addLog("instagram", body.Caption, "failed")
			return c.String(http.StatusOK, "❌ IG error: "+err.Error())
		}
		postID, err := ig.PublishMedia(containerID)
		if err != nil {
			addLog("instagram", body.Caption, "failed")
			return c.String(http.StatusOK, "❌ IG publish error: "+err.Error())
		}
		addLog("instagram", body.Caption, "published")
		return c.String(http.StatusOK, fmt.Sprintf("✅ Posted to Instagram!\nPost ID: %s", postID))
	})

	e.POST("/post/tiktok", func(c echo.Context) error {
		var body struct{ Caption string `json:"caption"` }
		c.Bind(&body)
		if body.Caption == "" {
			return c.String(http.StatusBadRequest, "❌ caption is required")
		}
		result, err := tt.PostVideo(body.Caption)
		if err != nil {
			addLog("tiktok", body.Caption, "failed")
			return c.String(http.StatusOK, "❌ TikTok error: "+err.Error())
		}
		addLog("tiktok", body.Caption, "queued")
		return c.String(http.StatusOK, result)
	})

	e.POST("/schedule/instagram", func(c echo.Context) error {
		var body struct {
			Caption string `json:"caption"`
			Time    string `json:"time"`
		}
		c.Bind(&body)
		addLog("instagram", body.Caption, "scheduled:"+body.Time)
		return c.String(http.StatusOK, fmt.Sprintf(
			"📅 Scheduled IG post for %s\nCaption: %s\n\n⚠️ Auto-scheduler not yet connected to cron — add to reporter cron.", body.Time, body.Caption,
		))
	})

	e.POST("/status", func(c echo.Context) error {
		mu.Lock()
		defer mu.Unlock()
		if len(postLog) == 0 {
			return c.String(http.StatusOK, "📭 No posts yet.")
		}
		out := "📋 *Last posts:*\n"
		limit := 3
		if len(postLog) < limit { limit = len(postLog) }
		for _, p := range postLog[:limit] {
			out += fmt.Sprintf("\n• [%s] %s — _%s_ @ %s",
				p.Platform, p.Status, truncate(p.Caption, 40), p.CreatedAt.Format("02 Jan 15:04"))
		}
		return c.String(http.StatusOK, out)
	})

	e.Logger.Fatal(e.Start(":8081"))
}

func truncate(s string, n int) string {
	if len(s) <= n { return s }
	return s[:n] + "..."
}
