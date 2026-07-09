package api

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"time"

	"rukiq/agent/internal/models"
)

// Client posts telemetry to the configured backend.
type Client struct {
	baseURL  string
	apiKey   string
	timeout  time.Duration
	retryMax int
	http     *http.Client
}

// NewClient builds an HTTP API client from server config.
func NewClient(cfg models.ServerConfig) *Client {
	return &Client{
		baseURL:  cfg.BaseURL,
		apiKey:   cfg.APIKey,
		timeout:  cfg.Timeout,
		retryMax: cfg.RetryMax,
		http: &http.Client{
			Timeout: cfg.Timeout,
		},
	}
}

// Upload sends a JSON batch to POST {baseURL}/telemetry.
func (c *Client) Upload(ctx context.Context, body []byte) error {
	url := c.baseURL + "/telemetry"
	var lastErr error

	for attempt := 0; attempt <= c.retryMax; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}

		req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
		if err != nil {
			return err
		}
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("User-Agent", "Ruki-Q/1.0")
		// Required for ngrok free tier API uploads (avoids HTML interstitial).
		req.Header.Set("ngrok-skip-browser-warning", "true")
		if c.apiKey != "" {
			req.Header.Set("Authorization", "Bearer "+c.apiKey)
		}

		resp, err := c.http.Do(req)
		if err != nil {
			lastErr = err
			continue
		}

		slurp, _ := io.ReadAll(io.LimitReader(resp.Body, 4096))
		_ = resp.Body.Close()

		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			return nil
		}
		lastErr = fmt.Errorf("upload status %d: %s", resp.StatusCode, string(slurp))
	}

	return lastErr
}
