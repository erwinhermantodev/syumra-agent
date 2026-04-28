// Package tiktok provides a client for the TikTok Open API v2.
// Integration Layer — wraps all external TikTok API calls.
package tiktok

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Client holds TikTok API credentials.
type Client struct {
	AccessToken string
	OpenID      string
}

// New creates a Client from environment variables.
func New() *Client {
	return &Client{
		AccessToken: os.Getenv("TIKTOK_ACCESS_TOKEN"),
		OpenID:      os.Getenv("TIKTOK_OPEN_ID"),
	}
}

// CreatorInfo holds TikTok account metrics.
type CreatorInfo struct {
	FollowerCount int
	LikeCount     int
	VideoCount    int
}

// GetCreatorInfo fetches account-level metrics from TikTok.
func (c *Client) GetCreatorInfo() (CreatorInfo, error) {
	if c.AccessToken == "" {
		return CreatorInfo{}, fmt.Errorf("TikTok credentials not configured")
	}
	req, _ := http.NewRequest("GET",
		"https://open.tiktokapis.com/v2/user/info/?fields=follower_count,likes_count,video_count", nil)
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return CreatorInfo{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var data map[string]interface{}
	json.Unmarshal(b, &data)

	info := CreatorInfo{}
	if d, ok := data["data"].(map[string]interface{}); ok {
		if u, ok := d["user"].(map[string]interface{}); ok {
			info.FollowerCount = int(getFloat(u, "follower_count"))
			info.LikeCount = int(getFloat(u, "likes_count"))
			info.VideoCount = int(getFloat(u, "video_count"))
		}
	}
	return info, nil
}

// PreparePost returns a manual upload instruction since TikTok requires video files.
func (c *Client) PreparePost(caption string) string {
	return fmt.Sprintf(
		"📱 *TikTok caption ready:*\n\n%s\n\n"+
			"⚠️ Upload your video at: https://www.tiktok.com/upload\n"+
			"Then paste this caption.",
		caption,
	)
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}
