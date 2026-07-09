//go:build windows

package systemevents

import (
	"context"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"rukiq/agent/pkg/logger"
	"golang.org/x/sys/windows"
)

type windowsImpl struct {
	mu     sync.Mutex
	events []Event
	once   sync.Once
	log    *logger.Logger
}

var activeWatcher atomic.Pointer[windowsImpl]

func newImpl() impl { return &windowsImpl{} }

func (w *windowsImpl) start(ctx context.Context, log *logger.Logger) {
	w.log = log
	w.once.Do(func() {
		w.append(EventAgentStart, "agent started")
		go w.runWatcher(ctx)
	})
}

func (w *windowsImpl) drain() []Event {
	w.mu.Lock()
	defer w.mu.Unlock()
	out := w.events
	w.events = nil
	return out
}

func (w *windowsImpl) append(t EventType, detail string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.events = append(w.events, Event{
		Type:       t,
		OccurredAt: time.Now().UTC(),
		Detail:     detail,
	})
}

func (w *windowsImpl) runWatcher(ctx context.Context) {
	activeWatcher.Store(w)
	defer activeWatcher.Store(nil)

	hwnd, err := createMessageWindow()
	if err != nil {
		if w.log != nil {
			w.log.Warn("systemevents: message window failed", "err", err)
		}
		return
	}
	defer destroyWindow(hwnd)

	registerSessionNotifications(hwnd)
	registerPowerNotifications(hwnd)

	user32 := windows.NewLazySystemDLL("user32.dll")
	getMessage := user32.NewProc("GetMessageW")
	translate := user32.NewProc("TranslateMessage")
	dispatch := user32.NewProc("DispatchMessageW")
	postQuit := user32.NewProc("PostQuitMessage")

	go func() {
		<-ctx.Done()
		postQuit.Call(0, 0)
	}()

	type msg struct {
		HWND    uintptr
		Message uint32
		WParam  uintptr
		LParam  uintptr
		Time    uint32
		Pt      struct{ X, Y int32 }
	}

	var m msg
	for {
		ret, _, _ := getMessage.Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if ret == 0 || ret == ^uintptr(0) {
			return
		}
		translate.Call(uintptr(unsafe.Pointer(&m)))
		dispatch.Call(uintptr(unsafe.Pointer(&m)))
	}
}

const (
	wmWtsSessionChange    = 0x02B1
	wmPowerBroadcast      = 0x218
	wtsSessionLock        = 0x7
	wtsSessionUnlock      = 0x8
	wtsSessionLogon       = 0x5
	wtsSessionLogoff      = 0x6
	pbtAPMSuspend         = 4
	pbtAPMResume          = 7
	pbtPowerSettingChange = 0x8013
)

func (w *windowsImpl) handleSession(wParam uintptr) {
	switch wParam {
	case wtsSessionLock:
		w.append(EventLock, "")
	case wtsSessionUnlock:
		w.append(EventUnlock, "")
	case wtsSessionLogon:
		w.append(EventLogon, "")
	case wtsSessionLogoff:
		w.append(EventLogoff, "")
	}
}

func (w *windowsImpl) handlePower(wParam, lParam uintptr) {
	switch wParam {
	case pbtAPMSuspend:
		w.append(EventSleep, "")
	case pbtAPMResume:
		w.append(EventResume, "")
	case pbtPowerSettingChange:
		if lParam != 0 {
			state := *(*byte)(unsafe.Pointer(lParam + 20))
			switch state {
			case 0:
				w.append(EventDisplayOff, "")
			case 1:
				w.append(EventDisplayOn, "")
			}
		}
	}
}

func createMessageWindow() (uintptr, error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	registerClass := user32.NewProc("RegisterClassW")
	createWindow := user32.NewProc("CreateWindowExW")

	className, _ := windows.UTF16PtrFromString("Ruki-QSysEvents")
	wndProc := windows.NewCallback(rukiqWndProc)

	var wc struct {
		Size       uint32
		Style      uint32
		WndProc    uintptr
		ClsExtra   int32
		WndExtra   int32
		Instance   uintptr
		Icon       uintptr
		Cursor     uintptr
		Background uintptr
		MenuName   uintptr
		ClassName  *uint16
	}
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.WndProc = wndProc
	wc.ClassName = className

	registerClass.Call(uintptr(unsafe.Pointer(&wc)))

	title, _ := windows.UTF16PtrFromString("Ruki-QEvents")
	hwnd, _, err := createWindow.Call(
		0, uintptr(unsafe.Pointer(className)), uintptr(unsafe.Pointer(title)),
		0, 0, 0, 0, 0, 0, 0, 0, 0,
	)
	if hwnd == 0 {
		return 0, err
	}
	return hwnd, nil
}

func rukiqWndProc(hwnd uintptr, msg uint32, wParam, lParam uintptr) uintptr {
	if sink := activeWatcher.Load(); sink != nil {
		switch msg {
		case wmWtsSessionChange:
			sink.handleSession(wParam)
		case wmPowerBroadcast:
			sink.handlePower(wParam, lParam)
		}
	}
	user32 := windows.NewLazySystemDLL("user32.dll")
	def := user32.NewProc("DefWindowProcW")
	r, _, _ := def.Call(hwnd, uintptr(msg), wParam, lParam)
	return r
}

func destroyWindow(hwnd uintptr) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	destroy := user32.NewProc("DestroyWindow")
	destroy.Call(hwnd)
}

func registerSessionNotifications(hwnd uintptr) {
	wtsapi32 := windows.NewLazySystemDLL("wtsapi32.dll")
	proc := wtsapi32.NewProc("WTSRegisterSessionNotification")
	proc.Call(hwnd, 1)
}

func registerPowerNotifications(hwnd uintptr) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	register := user32.NewProc("RegisterPowerSettingNotification")
	guid := struct {
		Data1 uint32
		Data2 uint16
		Data3 uint16
		Data4 [8]byte
	}{0x75660078, 0x9b8f, 0x441c, [8]byte{0x98, 0x7b, 0x1b, 0x13, 0xf8, 0x23, 0x4a, 0x2b}}
	register.Call(hwnd, uintptr(unsafe.Pointer(&guid)), 0)
}
