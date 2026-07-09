// Package client is the HTTP client for the Ruki-Q server: device enrollment,
// session start/end, and focus-segment ingest. Every authenticated request
// carries the device token in the x-device-token header.
package client

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"rukiq/agent/pkg/version"
)

const (
	requestTimeout   = 15 * time.Second
	maxResponseBytes = 1 << 20 // 1 MiB — far more than any response we expect
	// userAgent identifies the agent (also keeps ngrok from treating us as a browser).
	userAgent = "Ruki-Q-Agent/1.0 (windows)"
)

// setCommonHeaders applies headers every request needs. The ngrok header skips
// ngrok's free-tier browser-warning interstitial so the agent gets JSON, not HTML.
func setCommonHeaders(req *http.Request) {
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("ngrok-skip-browser-warning", "true")
}

// Client talks to one Ruki-Q server base URL.
type Client struct {
	baseURL string
	http    *http.Client
}

// New builds a client for the given base URL (e.g. http://localhost:4000).
func New(baseURL string) *Client {
	return &Client{
		baseURL: strings.TrimRight(baseURL, "/"),
		http:    &http.Client{Timeout: requestTimeout},
	}
}

// EnrollRequest is the body for POST /api/v1/auth/device/enroll.
type EnrollRequest struct {
	EnrollmentToken string `json:"enrollmentToken"`
	Hostname        string `json:"hostname"`
	Platform        string `json:"platform"`
	OSVersion       string `json:"osVersion"`
	AgentVersion    string `json:"agentVersion,omitempty"`
	AgentVariant    string `json:"agentVariant,omitempty"`
	MachineID       string `json:"machineId,omitempty"`
	Fingerprint     string `json:"fingerprint,omitempty"`
}

// EnrollResult is the server's response data for a successful enrollment.
type EnrollResult struct {
	DeviceID string `json:"deviceId"`
	Token    string `json:"token"`
}

// envelope is the server's standard response wrapper.
type envelope struct {
	Success bool            `json:"success"`
	Data    json.RawMessage `json:"data"`
	Error   string          `json:"error"`
	Message string          `json:"message"`
}

// Enroll registers this device and returns its long-lived device token.
func (c *Client) Enroll(ctx context.Context, req EnrollRequest) (*EnrollResult, error) {
	body, err := json.Marshal(req)
	if err != nil {
		return nil, err
	}

	url := c.baseURL + "/api/v1/auth/device/enroll"
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	setCommonHeaders(httpReq)

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return nil, fmt.Errorf("cannot reach server at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var env envelope
		_ = json.Unmarshal(raw, &env)
		return nil, fmt.Errorf("enrollment rejected (HTTP %d): %s", resp.StatusCode, serverMessage(env, raw))
	}
	if readErr != nil {
		return nil, fmt.Errorf("reading enroll response: %w", readErr)
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, fmt.Errorf("unexpected enroll response: %w", err)
	}

	var result EnrollResult
	if err := json.Unmarshal(env.Data, &result); err != nil {
		return nil, fmt.Errorf("unexpected enroll response: %w", err)
	}
	if result.Token == "" || result.DeviceID == "" {
		return nil, fmt.Errorf("enrollment succeeded but server returned no token/deviceId")
	}
	return &result, nil
}

// StartSessionResult is the server's response when a session begins.
type StartSessionResult struct {
	SessionID string `json:"sessionId"`
	StartedAt string `json:"startedAt"`
}

// sessionStartRequest reports the agent build on every session start, so a
// version upgrade (which restarts the agent) refreshes the server without a
// re-enroll.
type sessionStartRequest struct {
	AgentVersion string `json:"agentVersion,omitempty"`
	AgentVariant string `json:"agentVariant,omitempty"`
}

// StartSession opens a monitoring session for this device (called on boot).
func (c *Client) StartSession(ctx context.Context, deviceToken string) (*StartSessionResult, error) {
	var out StartSessionResult
	req := sessionStartRequest{AgentVersion: version.Version, AgentVariant: version.Variant}
	if err := c.post(ctx, "/api/v1/ingest/session/start", deviceToken, req, &out); err != nil {
		return nil, err
	}
	if out.SessionID == "" {
		return nil, fmt.Errorf("session start returned no sessionId")
	}
	return &out, nil
}

// EndSession closes a monitoring session (called on shutdown).
func (c *Client) EndSession(ctx context.Context, deviceToken, sessionID string) error {
	return c.post(ctx, "/api/v1/ingest/session/end", deviceToken,
		map[string]string{"sessionId": sessionID}, nil)
}

// Segment is one continuous stretch of focus on a single (app, title), or an
// idle stretch (state "idle"). Timestamps MUST be UTC RFC3339 (the server
// validates that there is no timezone offset).
type Segment struct {
	App         string `json:"app"`
	Title       string `json:"title"`
	URL         string `json:"url,omitempty"` // browser address-bar URL (active browser segments only)
	State       string `json:"state"`         // "active" | "idle"
	StartedAt   string `json:"startedAt"`
	EndedAt     string `json:"endedAt"`
	DurationSec int    `json:"durationSec"`
}

// SegmentReport is a batch of focus segments for one session.
type SegmentReport struct {
	SessionID string    `json:"sessionId"`
	Segments  []Segment `json:"segments"`
}

// IngestSegments ships a batch of focus segments for a session.
func (c *Client) IngestSegments(ctx context.Context, deviceToken string, report SegmentReport) error {
	return c.post(ctx, "/api/v1/ingest/segments", deviceToken, report, nil)
}

// ScreenshotUploadResult is the server's response to an upload-url request: a
// short-lived presigned PUT URL plus the created screenshot record's id/key.
type ScreenshotUploadResult struct {
	UploadURL    string `json:"uploadUrl"`
	ScreenshotID string `json:"screenshotId"`
	S3Key        string `json:"s3Key"`
}

// GetScreenshotUploadURL asks the server for a presigned URL to upload one
// screenshot. The server creates a pending Screenshot record; call Confirm after PUT.
func (c *Client) GetScreenshotUploadURL(ctx context.Context, deviceToken, filename string) (*ScreenshotUploadResult, error) {
	var out ScreenshotUploadResult
	// NOTE: the server mounts the screenshot router at "/screenshots" (plural) —
	// full path /api/v1/screenshots/upload-url. A singular path 404s.
	if err := c.post(ctx, "/api/v1/screenshots/upload-url", deviceToken,
		map[string]string{"filename": filename}, &out); err != nil {
		return nil, err
	}
	if out.UploadURL == "" {
		return nil, fmt.Errorf("upload-url returned no uploadUrl")
	}
	return &out, nil
}

// ConfirmScreenshotUpload marks a pending screenshot as ready after a successful PUT.
func (c *Client) ConfirmScreenshotUpload(ctx context.Context, deviceToken, screenshotID string) error {
	return c.post(ctx, "/api/v1/screenshots/"+screenshotID+"/confirm", deviceToken, struct{}{}, nil)
}

// AbortScreenshotUpload removes a pending screenshot record after a failed PUT.
func (c *Client) AbortScreenshotUpload(ctx context.Context, deviceToken, screenshotID string) error {
	return c.delete(ctx, "/api/v1/screenshots/"+screenshotID+"/upload", deviceToken)
}

// PutObject uploads raw bytes to a presigned S3/MinIO URL. It sends ONLY the
// Content-Type the URL was signed with — adding the agent's other headers (auth,
// ngrok) can invalidate the SigV4 signature, and the storage endpoint is not the
// API server.
func (c *Client) PutObject(ctx context.Context, presignedURL string, body []byte, contentType string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, presignedURL, bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", contentType)

	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("cannot upload to storage: %w", err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("storage upload rejected (HTTP %d): %s", resp.StatusCode, string(raw))
	}
	return nil
}

// delete sends an authenticated DELETE to the API server.
func (c *Client) delete(ctx context.Context, path, deviceToken string) error {
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodDelete, c.baseURL+path, nil)
	if err != nil {
		return err
	}
	setCommonHeaders(httpReq)
	if deviceToken != "" {
		httpReq.Header.Set("x-device-token", deviceToken)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("cannot reach server at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	raw, _ := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var env envelope
		_ = json.Unmarshal(raw, &env)
		return fmt.Errorf("DELETE %s rejected (HTTP %d): %s", path, resp.StatusCode, serverMessage(env, raw))
	}
	return nil
}

// post sends a JSON POST, optionally device-authenticated, and decodes the
// response envelope's `data` into out (out may be nil to ignore the body).
func (c *Client) post(ctx context.Context, path, deviceToken string, reqBody any, out any) error {
	body, err := json.Marshal(reqBody)
	if err != nil {
		return err
	}
	httpReq, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+path, bytes.NewReader(body))
	if err != nil {
		return err
	}
	setCommonHeaders(httpReq)
	if deviceToken != "" {
		httpReq.Header.Set("x-device-token", deviceToken)
	}

	resp, err := c.http.Do(httpReq)
	if err != nil {
		return fmt.Errorf("cannot reach server at %s: %w", c.baseURL, err)
	}
	defer resp.Body.Close()

	raw, readErr := io.ReadAll(io.LimitReader(resp.Body, maxResponseBytes))
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		var env envelope
		_ = json.Unmarshal(raw, &env)
		return fmt.Errorf("POST %s rejected (HTTP %d): %s", path, resp.StatusCode, serverMessage(env, raw))
	}
	if readErr != nil {
		return fmt.Errorf("reading response: %w", readErr)
	}
	if out == nil {
		return nil
	}

	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return fmt.Errorf("unexpected response: %w", err)
	}
	if err := json.Unmarshal(env.Data, out); err != nil {
		return fmt.Errorf("unexpected response: %w", err)
	}
	return nil
}

// serverMessage extracts the most useful error text from a response.
func serverMessage(env envelope, raw []byte) string {
	if env.Error != "" {
		return env.Error
	}
	if env.Message != "" {
		return env.Message
	}
	if len(raw) > 0 {
		return string(raw)
	}
	return "no response body"
}
