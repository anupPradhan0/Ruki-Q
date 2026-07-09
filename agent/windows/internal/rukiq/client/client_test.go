package client

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

// TestScreenshotUploadFlow exercises the two-step presigned upload: the agent
// asks the API (device-authenticated) for an upload URL, then PUTs the bytes to
// storage with the signed Content-Type and no extra headers.
func TestScreenshotUploadFlow(t *testing.T) {
	const wantToken = "device-token-xyz"
	var putBody []byte
	var putContentType, putDeviceHeader string

	mux := http.NewServeMux()
	mux.HandleFunc("/api/v1/screenshots/upload-url", func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("x-device-token"); got != wantToken {
			t.Errorf("upload-url x-device-token = %q, want %q", got, wantToken)
		}
		var body map[string]string
		_ = json.NewDecoder(r.Body).Decode(&body)
		if body["filename"] == "" {
			t.Errorf("upload-url body missing filename")
		}
		base := "http://" + r.Host
		_ = json.NewEncoder(w).Encode(map[string]any{
			"success": true,
			"data": map[string]string{
				"uploadUrl":    base + "/put-here",
				"screenshotId": "shot123",
				"s3Key":        "org/user/dev/123-x.png",
			},
		})
	})
	mux.HandleFunc("/put-here", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut {
			t.Errorf("storage method = %s, want PUT", r.Method)
		}
		putContentType = r.Header.Get("Content-Type")
		putDeviceHeader = r.Header.Get("x-device-token")
		putBody, _ = io.ReadAll(r.Body)
		w.WriteHeader(http.StatusOK)
	})

	srv := httptest.NewServer(mux)
	defer srv.Close()

	c := New(srv.URL)
	ctx := context.Background()

	res, err := c.GetScreenshotUploadURL(ctx, wantToken, "frame.png")
	if err != nil {
		t.Fatalf("GetScreenshotUploadURL: %v", err)
	}
	if res.ScreenshotID != "shot123" || res.UploadURL == "" {
		t.Fatalf("unexpected upload result: %+v", res)
	}

	png := []byte("\x89PNG\r\n\x1a\n fake png bytes")
	if err := c.PutObject(ctx, res.UploadURL, png, "image/png"); err != nil {
		t.Fatalf("PutObject: %v", err)
	}

	if putContentType != "image/png" {
		t.Errorf("PUT Content-Type = %q, want image/png", putContentType)
	}
	if putDeviceHeader != "" {
		t.Errorf("PUT leaked x-device-token = %q, want empty (clean storage upload)", putDeviceHeader)
	}
	if string(putBody) != string(png) {
		t.Errorf("PUT body mismatch: got %d bytes, want %d", len(putBody), len(png))
	}
}
