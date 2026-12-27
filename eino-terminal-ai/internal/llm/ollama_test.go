package llm

import (
	"context"
	"testing"
	"time"

	"github.com/deblinux123/eino-terminal-ai/configs"
)

func TestNewOllamaModel(t *testing.T) {
	ctx, cancel := context.WithTimeout(
		context.Background(),
		30*time.Second,
	)
	defer cancel()

	cfg := configs.DefaultConfig()
	cfg.Model = "qwen3.5:4b"

	chatModel, err := NewOllama(ctx, cfg)
	if err != nil {
		t.Fatalf("initialize model: %v", err)
	}

	if chatModel == nil {
		t.Fatal("expected a non-nil chat model")
	}
}
