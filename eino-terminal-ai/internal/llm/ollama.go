package llm

import (
	"context"
	"fmt"

	"github.com/cloudwego/eino-ext/components/model/ollama"
	"github.com/cloudwego/eino/components/model"
	"github.com/deblinux123/eino-terminal-ai/configs"
)

func NewOllama(
	ctx context.Context,
	cfg configs.Config,
) (model.ToolCallingChatModel, error) {
	chatModel, err := ollama.NewChatModel(
		ctx,
		&ollama.ChatModelConfig{
			BaseURL: cfg.BaseURL,
			Model:   cfg.Model,
			Timeout: cfg.Timeout,
		},
	)

	if err != nil {
		return nil, fmt.Errorf("initialize ollama model: %w", err)
	}

	return chatModel, nil
}
