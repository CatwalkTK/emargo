package llm

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/emargo/api/internal/models"
)

type claudeClient struct {
	key   string
	model string
}

func (c *claudeClient) Provider() models.Provider { return models.ProviderClaude }

func (c *claudeClient) CompleteJSON(system, user string, maxTokens int) ([]byte, error) {
	if maxTokens <= 0 {
		maxTokens = 4096
	}
	body := map[string]any{
		"model":      c.model,
		"max_tokens": maxTokens,
		"temperature": 0.2,
		"system":     system + "\n\nRespond with valid JSON only. No markdown.",
		"messages": []map[string]string{
			{"role": "user", "content": user},
		},
	}
	payload, _ := json.Marshal(body)

	req, err := http.NewRequest(http.MethodPost, "https://api.anthropic.com/v1/messages", bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("x-api-key", c.key)
	req.Header.Set("anthropic-version", "2023-06-01")

	client := &http.Client{Timeout: 60 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, _ := io.ReadAll(resp.Body)
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("anthropic api error: %s", resp.Status)
	}

	var parsed struct {
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
	}
	if err := json.Unmarshal(data, &parsed); err != nil {
		return nil, err
	}
	for _, block := range parsed.Content {
		if block.Type == "text" {
			return []byte(block.Text), nil
		}
	}
	return []byte("{}"), nil
}
