package app

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"

	gh "github.com/zackproser/pr-babysitter/internal/github"
)

func LoadConfig(path string) (gh.Config, error) {
	if path == "" {
		return gh.Config{}, nil
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return gh.Config{}, fmt.Errorf("read config: %w", err)
	}
	var cfg gh.Config
	decoderErr := json.Unmarshal(data, &cfg)
	if decoderErr != nil {
		return gh.Config{}, fmt.Errorf("decode config: %w", decoderErr)
	}
	if cfg.MaxPRs < 0 {
		return gh.Config{}, errors.New("max_prs cannot be negative")
	}
	return cfg, nil
}
