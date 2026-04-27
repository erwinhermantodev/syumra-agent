package tiktok

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	AccessToken string
	OpenID      string
}

func NewClient() *Client {
	return &Client{
		AccessToken: os.Getenv("TIKTOK_ACCESS_TOKEN"),
		OpenID:      os.Getenv("TIKTOK_OPEN_ID"),
	}
}

// GetCreatorInfo returns TikTok creator info and follower count
func (c *Client) GetCreatorInfo() (map[string]interface{}, error) {
	url := "https://open.tiktokapis.com/v2/user/info/?fields=follower_count,following_count,likes_count,video_count"
	req, _ := http.NewRequest("GET", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	return result, nil
}

// PostVideo returns an upload URL for manual TikTok video upload
// TikTok requires video files; caption-only posts are not supported
func (c *Client) PostVideo(caption string) (string, error) {
	// TikTok Content Posting API v2
	url := "https://open.tiktokapis.com/v2/post/publish/inbox/video/init/"
	payload := fmt.Sprintf(`{
		"post_info": {
			"title": "%s",
			"privacy_level": "PUBLIC_TO_EVERYONE",
			"disable_duet": false,
			"disable_comment": false,
			"disable_stitch": false,
			"video_cover_timestamp_ms": 1000
		},
		"source_info": {
			"source": "PULL_FROM_URL",
			"video_url": ""
		}
	}`, caption)
	req, _ := http.NewRequest("POST", url, nil)
	req.Header.Set("Authorization", "Bearer "+c.AccessToken)
	req.Header.Set("Content-Type", "application/json; charset=UTF-8")
	_ = payload
	// Note: Full TikTok video upload requires a video URL.
	// Return instruction for manual upload.
	return fmt.Sprintf("📱 TikTok caption ready:\n\n%s\n\n⚠️ Upload video manually at: https://www.tiktok.com/upload", caption), nil
}
