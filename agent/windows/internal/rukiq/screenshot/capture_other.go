//go:build !windows

package screenshot

import "errors"

// capturePNG is a stub for non-Windows dev builds.
func capturePNG() ([]byte, error) {
	return nil, errors.New("screenshot capture requires windows")
}
