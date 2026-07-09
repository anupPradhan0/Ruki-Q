// Package screenshot captures the primary display (GDI, via pkg/winutil) on a
// fixed interval and uploads each PNG to the Ruki-Q server using its presigned-URL
// flow: POST /api/v1/screenshot/upload-url -> PUT the bytes to S3/MinIO.
//
// Captures are skipped while the user is idle/away (no point capturing a lock
// screen). This is the Windows equivalent of the Linux agent's screenshot
// tracker, but it actually uploads (the Linux one currently saves locally).
package screenshot

import (
	"context"
	"fmt"
	"log"
	"time"

	"rukiq/agent/internal/rukiq/client"
)

const (
	// captureInterval: one screenshot every 30 seconds.
	captureInterval = 30 * time.Second
	// startupDelay lets the desktop settle before the first capture.
	startupDelay = 30 * time.Second
	// contentType must equal the type the presigned PUT URL was signed with.
	contentType = "image/png"
)

// IdleProvider reports whether the user is currently idle/away.
type IdleProvider interface{ IsIdle() bool }

// Uploader captures and uploads screenshots on an interval.
type Uploader struct {
	client      *client.Client
	deviceToken string
	idle        IdleProvider
	interval    time.Duration
}

// New builds a screenshot uploader for an enrolled device.
func New(c *client.Client, deviceToken string, idle IdleProvider) *Uploader {
	return &Uploader{
		client:      c,
		deviceToken: deviceToken,
		idle:        idle,
		interval:    captureInterval,
	}
}

// Run captures + uploads on the interval until ctx is cancelled.
func (u *Uploader) Run(ctx context.Context) {
	select {
	case <-ctx.Done():
		return
	case <-time.After(startupDelay):
	}

	t := time.NewTicker(u.interval)
	defer t.Stop()

	u.captureAndUpload(ctx) // one shortly after startup
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			u.captureAndUpload(ctx)
		}
	}
}

// captureAndUpload grabs one frame and ships it, logging (but not failing) on
// any error so the loop keeps running.
func (u *Uploader) captureAndUpload(ctx context.Context) {
	if u.idle != nil && u.idle.IsIdle() {
		return // skip while away — don't capture a lock/idle screen
	}

	png, err := capturePNG()
	if err != nil {
		log.Printf("[screenshot] capture failed: %v", err)
		return
	}

	res, err := u.client.GetScreenshotUploadURL(ctx, u.deviceToken, filename())
	if err != nil {
		log.Printf("[screenshot] upload-url request failed: %v", err)
		return
	}
	if err := u.client.PutObject(ctx, res.UploadURL, png, contentType); err != nil {
		log.Printf("[screenshot] upload failed: %v", err)
		if abortErr := u.client.AbortScreenshotUpload(ctx, u.deviceToken, res.ScreenshotID); abortErr != nil {
			log.Printf("[screenshot] abort pending record failed: %v", abortErr)
		}
		return
	}
	if err := u.client.ConfirmScreenshotUpload(ctx, u.deviceToken, res.ScreenshotID); err != nil {
		log.Printf("[screenshot] confirm failed: %v", err)
		_ = u.client.AbortScreenshotUpload(ctx, u.deviceToken, res.ScreenshotID)
		return
	}
	log.Printf("[screenshot] uploaded %s (%d bytes)", res.ScreenshotID, len(png))
}

// filename is a simple per-capture name; the server prefixes a unique timestamp
// and the org/user/device path, so it only needs to carry the extension.
func filename() string {
	return fmt.Sprintf("%d.png", time.Now().UnixNano())
}
