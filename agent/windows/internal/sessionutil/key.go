package sessionutil

import "strconv"

// FocusKey uniquely identifies a focus session for deduplication.
type FocusKey struct {
	PID          uint32
	WindowTitle  string
	DocumentPath string
	URL          string
}

// String returns a stable key string.
func (k FocusKey) String() string {
	return strconv.FormatUint(uint64(k.PID), 10) + "|" +
		k.WindowTitle + "|" + k.DocumentPath + "|" + k.URL
}
