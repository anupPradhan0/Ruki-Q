//go:build windows

package screenshot

import "rukiq/agent/pkg/winutil"

// capturePNG grabs the primary display as PNG bytes via GDI.
func capturePNG() ([]byte, error) {
	_, _, png, err := winutil.CapturePrimaryDisplayPNG()
	return png, err
}
