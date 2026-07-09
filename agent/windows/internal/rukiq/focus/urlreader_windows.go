//go:build windows

package focus

import (
	"sync"
	"time"

	"rukiq/agent/pkg/winutil"
)

// urlReadTimeout bounds how long the reporter will wait for one browser-URL
// read before giving up on it. The reporter samples every 5s, so a read must
// finish well within that window; 2s is generous for a healthy UI Automation
// query yet short enough that a wedged browser never stalls a sample.
const urlReadTimeout = 2 * time.Second

type urlRequest struct {
	hwnd  uintptr
	reply chan string
}

var (
	urlOnce  sync.Once
	urlReqCh chan urlRequest
)

// browserURL reads the foreground browser's address-bar URL on a single
// long-lived background worker, bounded by urlReadTimeout.
//
// Why a worker instead of an inline call: winutil.BrowserURL drives UI
// Automation through COM, which can block indefinitely on a hung/wedged browser
// (a frozen tab, a crashed GPU process). Calling it inline would freeze the
// reporter's sample loop and stop ALL activity tracking. BrowserURL also pins
// its goroutine to an OS thread (LockOSThread); serializing every read onto one
// worker caps the number of threads a hung call can strand at exactly one.
//
// If the worker is still busy with a previous (possibly hung) read, or the read
// does not finish within urlReadTimeout, this returns "" — the URL is
// best-effort and a missing one just means that one timeline segment has no URL.
func browserURL(hwnd uintptr) string {
	if hwnd == 0 {
		return ""
	}
	urlOnce.Do(func() {
		urlReqCh = make(chan urlRequest)
		go urlWorker(urlReqCh)
	})

	// Buffered reply so the worker can always deliver its result without
	// blocking, even after we have already timed out and stopped listening.
	reply := make(chan string, 1)
	select {
	case urlReqCh <- urlRequest{hwnd: hwnd, reply: reply}:
		// handed off to the worker
	default:
		return "" // worker busy on a slow/hung read — skip the URL this sample
	}

	// NewTimer + Stop (not time.After) so the timer is released as soon as the
	// reply arrives on the fast path, instead of lingering until it fires.
	timer := time.NewTimer(urlReadTimeout)
	defer timer.Stop()
	select {
	case u := <-reply:
		return u
	case <-timer.C:
		return "" // read overran — abandon it; the worker drains reply on its own
	}
}

// urlWorker serially services URL reads. It never exits: it is a process-
// lifetime singleton that blocks (no CPU) on the request channel when idle.
func urlWorker(reqs <-chan urlRequest) {
	for req := range reqs {
		req.reply <- readURLSafe(req.hwnd)
	}
}

// readURLSafe wraps the COM/UIA read in a panic guard. winutil.BrowserURL
// already recovers internally, but this is a second backstop: an unrecovered
// panic in this dedicated worker goroutine would take down the ENTIRE agent
// (Go crashes the process on any goroutine's unrecovered panic), so the worker
// must never be allowed to die. On panic it yields "" and keeps serving.
func readURLSafe(hwnd uintptr) (url string) {
	defer func() {
		if recover() != nil {
			url = ""
		}
	}()
	return winutil.BrowserURL(hwnd)
}
