// Package instagram provides a client for the Meta Graph API v19.0.
// Integration Layer — wraps all external Instagram API calls.
package instagram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

// Client holds credentials for the Meta Graph API.
type Client struct {
	AccessToken string
	IGUserID    string
}

// New creates a Client from environment variables.
func New() *Client {
	return &Client{
		AccessToken: os.Getenv("META_ACCESS_TOKEN"),
		IGUserID:    os.Getenv("META_IG_USER_ID"),
	}
}

// Insights holds key account metrics.
type Insights struct {
	Followers  int
	MediaCount int
}

// GetInsights pulls follower count and media count from the Graph API.
func (c *Client) GetInsights() (Insights, error) {
	if c.IGUserID == "" || c.AccessToken == "" {
		return Insights{}, fmt.Errorf("META credentials not configured")
	}
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s?fields=followers_count,media_count&access_token=%s",
		c.IGUserID, c.AccessToken,
	)
	resp, err := http.Get(url)
	if err != nil {
		return Insights{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var data map[string]interface{}
	json.Unmarshal(b, &data)
	return Insights{
		Followers:  int(getFloat(data, "followers_count")),
		MediaCount: int(getFloat(data, "media_count")),
	}, nil
}

// PostRequest holds the caption for a new post.
type PostRequest struct {
	Caption string
}

// PostResult holds the result of a publish call.
type PostResult struct {
	PostID string
}

// Publish creates a media container and publishes it to Instagram.
func (c *Client) Publish(req PostRequest) (PostResult, error) {
	containerID, err := c.createContainer(req.Caption)
	if err != nil {
		return PostResult{}, fmt.Errorf("create container: %w", err)
	}
	postID, err := c.publishContainer(containerID)
	if err != nil {
		return PostResult{}, fmt.Errorf("publish container: %w", err)
	}
	return PostResult{PostID: postID}, nil
}

func (c *Client) createContainer(caption string) (string, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v19.0/%s/media", c.IGUserID)
	payload := map[string]string{"caption": caption, "access_token": c.AccessToken}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	if id, ok := result["id"].(string); ok {
		return id, nil
	}
	return "", fmt.Errorf("IG API: %s", string(body))
}

func (c *Client) publishContainer(containerID string) (string, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v19.0/%s/media_publish", c.IGUserID)
	payload := map[string]string{"creation_id": containerID, "access_token": c.AccessToken}
	b, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(b))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)
	if id, ok := result["id"].(string); ok {
		return id, nil
	}
	return "", fmt.Errorf("IG publish: %s", string(body))
}

func getFloat(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}

// MediaInsights holds per-post engagement metrics.
type MediaInsights struct {
	MediaID     string
	Likes       int
	Comments    int
	Shares      int
	Saves       int
	Impressions int
	Reach       int
}

// GetRecentMedia fetches the most recent N media IDs from the account.
func (c *Client) GetRecentMedia(limit int) ([]string, error) {
	if c.IGUserID == "" || c.AccessToken == "" {
		return nil, fmt.Errorf("META credentials not configured")
	}
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s/media?fields=id&limit=%d&access_token=%s",
		c.IGUserID, limit, c.AccessToken,
	)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var data struct {
		Data []struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &data); err != nil {
		return nil, fmt.Errorf("parse media list: %w", err)
	}
	ids := make([]string, len(data.Data))
	for i, d := range data.Data {
		ids[i] = d.ID
	}
	return ids, nil
}

// GetMediaInsights fetches engagement metrics for a single media post.
func (c *Client) GetMediaInsights(mediaID string) (MediaInsights, error) {
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s/insights?metric=likes,comments,shares,saved,impressions,reach&access_token=%s",
		mediaID, c.AccessToken,
	)
	resp, err := http.Get(url)
	if err != nil {
		return MediaInsights{}, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)

	var result struct {
		Data []struct {
			Name   string `json:"name"`
			Values []struct {
				Value float64 `json:"value"`
			} `json:"values"`
		} `json:"data"`
	}
	if err := json.Unmarshal(b, &result); err != nil {
		return MediaInsights{}, fmt.Errorf("parse media insights: %w", err)
	}

	mi := MediaInsights{MediaID: mediaID}
	for _, metric := range result.Data {
		if len(metric.Values) == 0 {
			continue
		}
		val := int(metric.Values[0].Value)
		switch metric.Name {
		case "likes":
			mi.Likes = val
		case "comments":
			mi.Comments = val
		case "shares":
			mi.Shares = val
		case "saved":
			mi.Saves = val
		case "impressions":
			mi.Impressions = val
		case "reach":
			mi.Reach = val
		}
	}
	return mi, nil
}
