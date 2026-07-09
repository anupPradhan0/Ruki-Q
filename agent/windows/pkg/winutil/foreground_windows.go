//go:build windows

package winutil

import (
	"path/filepath"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ForegroundInfo describes the active foreground window.
type ForegroundInfo struct {
	HWND         uintptr
	WindowTitle  string
	PID          uint32
	ProcessName  string
	Executable   string
	DocumentPath string
	URL          string
	InnerTitle   string
	IsBrowser    bool
	BrowserName  string
}

// Foreground-window Win32 procs, resolved once at package load instead of on
// every GetForeground call (the reporter calls it every 5s). LazyProc resolves
// the address on first use and caches it.
var (
	modUser32                    = windows.NewLazySystemDLL("user32.dll")
	procGetForegroundWindow      = modUser32.NewProc("GetForegroundWindow")
	procGetWindowTextW           = modUser32.NewProc("GetWindowTextW")
	procGetWindowThreadProcessId = modUser32.NewProc("GetWindowThreadProcessId")
)

// GetForeground returns the current foreground window metadata (panic-safe).
func GetForeground() (info ForegroundInfo, err error) {
	defer func() {
		if r := recover(); r != nil {
			info = ForegroundInfo{}
			err = nil
		}
	}()
	return getForegroundUnsafe()
}

func getForegroundUnsafe() (ForegroundInfo, error) {
	hwnd, _, _ := procGetForegroundWindow.Call()
	if hwnd == 0 {
		return ForegroundInfo{}, nil
	}

	title := windowText(procGetWindowTextW, hwnd)
	var pid uint32
	// GetWindowThreadProcessId(hwnd, lpdwProcessId) takes exactly two args.
	procGetWindowThreadProcessId.Call(hwnd, uintptr(unsafe.Pointer(&pid)))

	exe := queryProcessImageName(pid)
	base := strings.ToLower(filepath.Base(exe))
	inner, doc, url := accessibleExtrasSafe(hwnd, title, base)

	info := ForegroundInfo{
		HWND:         hwnd,
		WindowTitle:  title,
		PID:          pid,
		ProcessName:  base,
		Executable:   exe,
		DocumentPath: doc,
		URL:          url,
		InnerTitle:   inner,
	}
	if b := classifyBrowser(base, title); b != "" {
		info.IsBrowser = true
		info.BrowserName = b
		if info.URL == "" {
			info.URL = urlFromTitle(title)
		}
	}
	return info, nil
}

func accessibleExtrasSafe(hwnd uintptr, title, exeBase string) (inner, docPath, url string) {
	defer func() {
		if recover() != nil {
			inner = title
			docPath = guessDocFromTitle(title, exeBase)
			url = ""
		}
	}()
	return accessibleExtras(hwnd, title, exeBase)
}

func windowText(proc *windows.LazyProc, hwnd uintptr) string {
	buf := make([]uint16, 512)
	n, _, _ := proc.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(len(buf)))
	if n == 0 {
		return ""
	}
	return windows.UTF16ToString(buf[:n])
}

func classifyBrowser(exeBase, title string) string {
	switch exeBase {
	case "chrome.exe":
		return "chrome"
	case "msedge.exe":
		return "edge"
	case "firefox.exe":
		return "firefox"
	case "brave.exe":
		return "brave"
	case "opera.exe", "opera_gx.exe":
		return "opera"
	case "vivaldi.exe":
		return "vivaldi"
	case "zen.exe":
		return "zen"
	case "librewolf.exe":
		return "librewolf"
	case "waterfox.exe":
		return "waterfox"
	case "thorium.exe":
		return "thorium"
	case "arc.exe":
		return "arc"
	case "chromium.exe":
		return "chromium"
	}
	lower := strings.ToLower(title)
	switch {
	case strings.Contains(lower, "google chrome"):
		return "chrome"
	case strings.Contains(lower, "microsoft edge"):
		return "edge"
	case strings.Contains(lower, "mozilla firefox"):
		return "firefox"
	}
	return ""
}

func urlFromTitle(title string) string {
	if strings.HasPrefix(title, "http://") || strings.HasPrefix(title, "https://") {
		return strings.Fields(title)[0]
	}
	return ""
}
