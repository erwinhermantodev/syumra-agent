// Package kpi defines Phase 1 KPI targets from the Syumra growth strategy doc.
package kpi

import "fmt"

// Targets defines the KPI thresholds for Phase 1 (Month 1-2).
type Targets struct {
	IGFollowers      int
	TikTokFollowers  int
	IGEngagementRate float64
	WeeklyPosts      int
	StoriesPerDay    int
}

// Phase1 holds the Phase 1 targets from the strategy document.
var Phase1 = Targets{
	IGFollowers:      1000,
	TikTokFollowers:  500,
	IGEngagementRate: 5.0,
	WeeklyPosts:      14,
	StoriesPerDay:    3,
}

// Snapshot holds a point-in-time metric reading.
type Snapshot struct {
	IGFollowers     int
	IGEngagement    float64
	IGPostsThisWeek int
	TikTokFollowers int
	Cached          bool
}

// FormatReport builds a Telegram-formatted KPI report.
func FormatReport(s Snapshot) string {
	igFPct := pct(s.IGFollowers, Phase1.IGFollowers)
	ttFPct := pct(s.TikTokFollowers, Phase1.TikTokFollowers)
	postPct := pct(s.IGPostsThisWeek, Phase1.WeeklyPosts)

	engIcon := icon(s.IGEngagement >= Phase1.IGEngagementRate)
	cacheNote := ""
	if s.Cached {
		cacheNote = " ⚠️ _cached_"
	}

	return "📊 *Syumra KPI Report*" + cacheNote + "\n\n" +
		"*Instagram*\n" +
		fmt.Sprintf("👥 Followers: %d / %d (%.1f%%) %s\n", s.IGFollowers, Phase1.IGFollowers, igFPct, trafficLight(igFPct)) +
		fmt.Sprintf("💬 Engagement: %.1f%% %s\n", s.IGEngagement, engIcon) +
		fmt.Sprintf("📸 Posts/week: %d / %d %s\n\n", s.IGPostsThisWeek, Phase1.WeeklyPosts, trafficLight(postPct)) +
		"*TikTok*\n" +
		fmt.Sprintf("👥 Followers: %d / %d (%.1f%%) %s\n\n", s.TikTokFollowers, Phase1.TikTokFollowers, ttFPct, trafficLight(ttFPct)) +
		"⚡ *Top priority:* Run /tips · /caption · /prospect to grow faster."
}

func pct(actual, target int) float64 {
	if target == 0 {
		return 0
	}
	return float64(actual) / float64(target) * 100
}

func trafficLight(pct float64) string {
	switch {
	case pct >= 75:
		return "🟢"
	case pct >= 40:
		return "🟡"
	default:
		return "🔴"
	}
}

func icon(ok bool) string {
	if ok {
		return "✅"
	}
	return "🔴"
}
