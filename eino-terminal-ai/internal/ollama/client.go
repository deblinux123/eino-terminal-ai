package ollama

import (
	"fmt"
	"net/http"
	"time"
)

type Client struct {
	BaseURL    string
	HTTPClient *http.Client
}

func Newclient(baseURL string) *Client {
	return &Client{
		BaseURL: baseURL,
		HTTPClient: &http.Client{
			Timeout: 30 * time.Second,
		},
	}
}

func (c *Client) CheckConnection() error {
	req, err := http.NewRequest(
		http.MethodGet,
		c.BaseURL+"/api/tags",
		nil,
	)

	if err != nil {
		return fmt.Errorf("create request: %w", err)
	}

	resp, err := c.HTTPClient.Do(req)

	if err != nil {
		return fmt.Errorf("connect to ollama: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("Ollama returned status: %s", resp.Status)
	}

	return nil
}
