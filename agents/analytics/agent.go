// Package analytics implements Agent 2 — Analytics & Insights.
// Agent Layer — orchestrates data collection, pattern finding, and report writing.
package analytics

import (
	"fmt"
	"time"

	"github.com/syumra/agent/integrations/instagram"
	"github.com/syumra/agent/integrations/tiktok"
	"github.com/syumra/agent/kpi"
)

// Agent orchestrates analytics sub-agents.
type Agent struct {
	ig *instagram.Client
	tt *tiktok.Client
}

// New creates an Analytics Agent.
func New(ig *instagram.Client, tt *tiktok.Client) *Agent {
	return &Agent{ig: ig, tt: tt}
}

// --- collector.go logic ---

// Snapshot holds raw collected metrics.
type Snapshot struct {
	IGFollowers     int
	IGEngagement    float64
	IGPostsThisWeek int
	TikTokFollowers int
	CollectedAt     time.Time
	Cached          bool
}

// Collect pulls live data from IG and TikTok APIs.
// Engagement rate is now calculated dynamically from the last 10 posts.
func (a *Agent) Collect() (Snapshot, error) {
	igData, igErr := a.ig.GetInsights()
	ttData, ttErr := a.tt.GetCreatorInfo()
	if igErr != nil || ttErr != nil {
		return Snapshot{Cached: true}, fmt.Errorf("partial failure: ig=%v tt=%v", igErr, ttErr)
	}

	engagement := a.calculateEngagement()

	return Snapshot{
		IGFollowers:     igData.Followers,
		IGEngagement:    engagement,
		IGPostsThisWeek: igData.MediaCount,
		TikTokFollowers: ttData.FollowerCount,
		CollectedAt:     time.Now(),
	}, nil
}

// calculateEngagement computes the average engagement rate from the last 10 posts.
// Formula: (likes + comments + shares + saves) / reach × 100
// Returns 0.0 if no media data is available (safe fallback).
func (a *Agent) calculateEngagement() float64 {
	mediaIDs, err := a.ig.GetRecentMedia(10)
	if err != nil || len(mediaIDs) == 0 {
		return 0.0
	}

	var totalEngRate float64
	validPosts := 0

	for _, id := range mediaIDs {
		mi, err := a.ig.GetMediaInsights(id)
		if err != nil {
			continue
		}
		if mi.Reach == 0 {
			continue
		}
		interactions := float64(mi.Likes + mi.Comments + mi.Shares + mi.Saves)
		rate := (interactions / float64(mi.Reach)) * 100.0
		totalEngRate += rate
		validPosts++
	}

	if validPosts == 0 {
		return 0.0
	}
	return totalEngRate / float64(validPosts)
}

// --- pattern_finder.go logic ---

// Pattern represents an insight found from the data.
type Pattern struct {
	Metric  string
	Status  string
	Finding string
	Action  string
}

// FindPatterns analyzes a snapshot and returns actionable insights.
func (a *Agent) FindPatterns(s Snapshot) []Pattern {
	var patterns []Pattern

	if s.IGEngagement >= 14.0 {
		patterns = append(patterns, Pattern{
			Metric:  "IG Engagement",
			Status:  "✅",
			Finding: fmt.Sprintf("%.1f%% engagement — content quality is strong", s.IGEngagement),
			Action:  "Keep current content format, increase frequency",
		})
	}

	igPostRate := float64(s.IGPostsThisWeek) / float64(kpi.Phase1.WeeklyPosts) * 100
	if igPostRate < 50 {
		patterns = append(patterns, Pattern{
			Metric:  "Post Volume",
			Status:  "🔴",
			Finding: fmt.Sprintf("Only %.0f%% of weekly post target met", igPostRate),
			Action:  "Run /caption to generate content, run /schedule to see optimal times",
		})
	}

	if s.IGFollowers < 100 {
		patterns = append(patterns, Pattern{
			Metric:  "Follower Growth",
			Status:  "🔴",
			Finding: "Early stage — distribution is the bottleneck, not content quality",
			Action:  "Run /prospect to find nano-influencers, run /dm to generate outreach",
		})
	}

	return patterns
}

// --- reporter.go logic ---

// FormatKPIReport formats a full KPI report for Telegram.
func (a *Agent) FormatKPIReport(s Snapshot) string {
	return kpi.FormatReport(kpi.Snapshot{
		IGFollowers:     s.IGFollowers,
		IGEngagement:    s.IGEngagement,
		IGPostsThisWeek: s.IGPostsThisWeek,
		TikTokFollowers: s.TikTokFollowers,
		Cached:          s.Cached,
	})
}

// FormatPatternReport formats pattern findings as a Telegram message.
func (a *Agent) FormatPatternReport(patterns []Pattern) string {
	if len(patterns) == 0 {
		return "✅ No critical issues found. Keep executing the plan."
	}
	out := "🔍 *Pattern Analysis*\n\n"
	for _, p := range patterns {
		out += fmt.Sprintf("%s *%s*\n   Finding: %s\n   Action: _%s_\n\n", p.Status, p.Metric, p.Finding, p.Action)
	}
	return out
}
