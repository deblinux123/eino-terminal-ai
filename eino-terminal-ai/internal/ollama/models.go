package ollama

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Model struct {
	Name       string       `json:"name"`
	Size       int64        `json:"size"`
	ModifiedAt string       `json:"modified_at"`
	Details    ModelDetails `json:"details"`
}

type ModelDetails struct {
	Family        string `json:"family"`
	ParameterSize string `json:"parameter_size"`
	Quantization  string `json:"quantization_level"`
}

type ModelResponse struct {
	Models []Model `json:"models"`
}

func (c *Client) ListModels() ([]Model, error) {
	resp, err := c.HTTPClient.Get(c.BaseURL + "/api/tags")

	if err != nil {
		return nil, fmt.Errorf("list Ollama models: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("Ollama returned status: %s", resp.Status)
	}

	var result ModelResponse

	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, fmt.Errorf("decode models response: %w", err)
	}

	return result.Models, nil
}
