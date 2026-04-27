package instagram

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
)

type Client struct {
	AccessToken string
	IGUserID    string
}

func NewClient() *Client {
	return &Client{
		AccessToken: os.Getenv("META_ACCESS_TOKEN"),
		IGUserID:    os.Getenv("META_IG_USER_ID"),
	}
}

type PostResult struct {
	ID      string `json:"id"`
	Message string `json:"message"`
}

// CreateMediaContainer creates a text/image container and returns its ID
func (c *Client) CreateMediaContainer(caption string) (string, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v19.0/%s/media", c.IGUserID)
	payload := map[string]string{
		"caption":      caption,
		"media_type":   "REELS", // adjust as needed
		"access_token": c.AccessToken,
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	if id, ok := result["id"].(string); ok {
		return id, nil
	}
	return "", fmt.Errorf("IG API error: %s", string(b))
}

// PublishMedia publishes a container
func (c *Client) PublishMedia(containerID string) (string, error) {
	url := fmt.Sprintf("https://graph.facebook.com/v19.0/%s/media_publish", c.IGUserID)
	payload := map[string]string{
		"creation_id":  containerID,
		"access_token": c.AccessToken,
	}
	body, _ := json.Marshal(payload)
	resp, err := http.Post(url, "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	if id, ok := result["id"].(string); ok {
		return id, nil
	}
	return "", fmt.Errorf("IG publish error: %s", string(b))
}

// GetInsights pulls basic account insights
func (c *Client) GetInsights() (map[string]interface{}, error) {
	url := fmt.Sprintf(
		"https://graph.facebook.com/v19.0/%s?fields=followers_count,media_count&access_token=%s",
		c.IGUserID, c.AccessToken,
	)
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(b, &result)
	return result, nil
}
