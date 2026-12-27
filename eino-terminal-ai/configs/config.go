package configs

import "time"

type Config struct {
	BaseURL string
	Model   string
	Timeout time.Duration
}

func DefaultConfig() Config {
	return Config{
		BaseURL: "http://127.0.0.1:11434",
		Model:   "qwen3.5:4b",
		Timeout: 5 * time.Minute,
	}
}
