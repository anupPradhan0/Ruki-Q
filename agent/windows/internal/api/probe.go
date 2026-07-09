package api

import (
	"context"
	"fmt"
	"io"
	"net/http"

	"rukiq/agent/internal/models"
)

// ProbeServer checks that the server is reachable without sending fake telemetry.
func ProbeServer(cfg models.ServerConfig) error {
	client := NewClient(cfg)
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Timeout)
	defer cancel()

	url := cfg.BaseURL + "/health"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Ruki-Q/1.0")
	req.Header.Set("ngrok-skip-browser-warning", "true")
	if cfg.APIKey != "" {
		req.Header.Set("Authorization", "Bearer "+cfg.APIKey)
	}

	resp, err := client.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot reach server at %s: %w", url, err)
	}
	defer resp.Body.Close()
	slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("health check status %d: %s", resp.StatusCode, string(slurp))
	}
	return nil
}
