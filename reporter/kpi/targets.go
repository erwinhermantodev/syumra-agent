package kpi

import "fmt"

// Phase1Targets defines KPI targets from Syumra growth strategy Phase 1
type Targets struct {
	IGFollowers      int
	TikTokFollowers  int
	IGEngagementRate float64 // percent
	WeeklyPosts      int
	StoriesPerDay    int
}

var Phase1 = Targets{
	IGFollowers:      1000,
	TikTokFollowers:  500,
	IGEngagementRate: 5.0,
	WeeklyPosts:      14,
	StoriesPerDay:    3,
}

type Snapshot struct {
	IGFollowers      int
	IGEngagement     float64
	IGPostsThisWeek  int
	TikTokFollowers  int
	Cached           bool
}

func FormatReport(s Snapshot) string {
	igFollowerPct := pct(s.IGFollowers, Phase1.IGFollowers)
	ttFollowerPct := pct(s.TikTokFollowers, Phase1.TikTokFollowers)
	postsPct := pct(s.IGPostsThisWeek, Phase1.WeeklyPosts)

	igEngIcon := "🔴"
	if s.IGEngagement >= Phase1.IGEngagementRate { igEngIcon = "✅" }

	cacheLabel := ""
	if s.Cached { cacheLabel = " ⚠️ cached" }

	return "📊 *Syumra KPI Report*" + cacheLabel + "\n\n" +
		"*Instagram*\n" +
		"👥 Followers: " + itoa(s.IGFollowers) + " / " + itoa(Phase1.IGFollowers) +
		" (" + fmtPct(igFollowerPct) + ") " + statusIcon(igFollowerPct, 50) + "\n" +
		"💬 Engagement: " + fmtF(s.IGEngagement) + "% " + igEngIcon + "\n" +
		"📸 Posts/week: " + itoa(s.IGPostsThisWeek) + " / " + itoa(Phase1.WeeklyPosts) +
		" " + statusIcon(postsPct, 50) + "\n\n" +
		"*TikTok*\n" +
		"👥 Followers: " + itoa(s.TikTokFollowers) + " / " + itoa(Phase1.TikTokFollowers) +
		" (" + fmtPct(ttFollowerPct) + ") " + statusIcon(ttFollowerPct, 50) + "\n\n" +
		"⚡ *Top priority:* Run /tips to generate content."
}

func pct(actual, target int) float64 {
	if target == 0 { return 0 }
	return float64(actual) / float64(target) * 100
}

func statusIcon(pct float64, threshold float64) string {
	if pct >= threshold { return "🟡" }
	return "🔴"
}

func fmtPct(f float64) string {
	return fmt.Sprintf("%.1f%%", f)
}

func fmtF(f float64) string {
	return fmt.Sprintf("%.1f", f)
}

func itoa(i int) string {
	return fmt.Sprintf("%d", i)
}
