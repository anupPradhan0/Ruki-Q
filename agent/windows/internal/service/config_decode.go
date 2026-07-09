package service

import (
	"fmt"
	"time"

	"gopkg.in/yaml.v3"
)

func decodeYAML(data []byte, cfg *Config) error {
	var raw map[string]any
	if err := yaml.Unmarshal(data, &raw); err != nil {
		return fmt.Errorf("parse yaml: %w", err)
	}
	if err := yaml.Unmarshal(data, cfg); err != nil {
		return fmt.Errorf("decode yaml: %w", err)
	}
	applyDurationDefaults(cfg)
	return nil
}

func applyDurationDefaults(cfg *Config) {
	if cfg.Server.Timeout == 0 {
		cfg.Server.Timeout = 30 * time.Second
	}
	if cfg.Agent.CollectionInterval == 0 {
		cfg.Agent.CollectionInterval = time.Minute
	}
	if cfg.Agent.UploadInterval == 0 {
		cfg.Agent.UploadInterval = time.Minute
	}
	if cfg.Agent.ScreenshotInterval == 0 {
		cfg.Agent.ScreenshotInterval = time.Minute
	}
	if cfg.Agent.FocusPollInterval == 0 {
		cfg.Agent.FocusPollInterval = 2 * time.Second
	}
	if cfg.Server.RetryMax == 0 {
		cfg.Server.RetryMax = 3
	}
}
