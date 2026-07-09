//go:build windows

package winutil

import (
	"runtime"
	"strings"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// BrowserURL reads the URL from the address bar of the foreground browser window
// (Chrome/Edge/Firefox, etc.) using UI Automation. Returns "" if it can't read
// one — it never faults: every COM method is dispatched with syscall.SyscallN
// (the correct __stdcall ABI), unlike the old MSAA code that cast the method
// address to a Go func and crashed.
//
// How it works: get the UIAutomation element for the window, find the first
// Edit control (the address/omnibox bar) anywhere in its subtree, and read that
// control's Value — which for a browser is the current page URL.
func BrowserURL(hwnd uintptr) (result string) {
	if hwnd == 0 {
		return ""
	}
	// COM is thread-affine; pin the goroutine so init + calls + uninit all run on
	// the same OS thread. recover() is a backstop for Go panics (it cannot catch
	// an access violation, but the correct ABI below should never raise one).
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	defer func() { _ = recover() }()

	hr, _, _ := procCoInitializeEx.Call(0, coInitMultithreaded)
	// S_OK (0) or S_FALSE (1, already initialised on this thread) are fine; only
	// balance CoUninitialize when we actually incremented the init count.
	if hr == 0 || hr == 1 {
		defer procCoUninitialize.Call()
	}

	var uia uintptr
	r, _, _ := procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidCUIAutomation)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIUIAutomation)),
		uintptr(unsafe.Pointer(&uia)),
	)
	if r != 0 || uia == 0 {
		return ""
	}
	defer comRelease(uia)

	// IUIAutomation::ElementFromHandle (vtable slot 6)
	var elem uintptr
	if comCall(uia, 6, hwnd, uintptr(unsafe.Pointer(&elem))) != 0 || elem == 0 {
		return ""
	}
	defer comRelease(elem)

	// IUIAutomation::CreatePropertyCondition (slot 23): ControlType == Edit.
	// The VARIANT arg is 16 bytes, which the x64 ABI passes BY POINTER.
	condVal := comVariant{vt: vtI4, val: uiaEditControlTypeID}
	var cond uintptr
	if comCall(uia, 23, uiaControlTypePropertyID,
		uintptr(unsafe.Pointer(&condVal)), uintptr(unsafe.Pointer(&cond))) != 0 || cond == 0 {
		return ""
	}
	defer comRelease(cond)

	// IUIAutomationElement::FindFirst (slot 5): first Edit in the subtree.
	var edit uintptr
	if comCall(elem, 5, treeScopeSubtree, cond, uintptr(unsafe.Pointer(&edit))) != 0 || edit == 0 {
		return ""
	}
	defer comRelease(edit)

	// IUIAutomationElement::GetCurrentPropertyValue (slot 10): the Edit's Value.
	var out comVariant
	if comCall(edit, 10, uiaValueValuePropertyID, uintptr(unsafe.Pointer(&out))) != 0 {
		return ""
	}
	if out.vt != vtBSTR || out.val == 0 {
		return ""
	}
	bstr := uintptr(out.val)
	defer procSysFreeString.Call(bstr)

	return strings.TrimSpace(windows.UTF16PtrToString((*uint16)(unsafe.Pointer(bstr))))
}

// ── COM plumbing ─────────────────────────────────────────────────────────────

// procCoInitializeEx / procCoUninitialize / procCoCreateInstance and the
// coInitMultithreaded const are already declared in location_windows.go (same
// package); we reuse them here and only add the oleaut32 BSTR helper.
var (
	modOleaut32       = windows.NewLazySystemDLL("oleaut32.dll")
	procSysFreeString = modOleaut32.NewProc("SysFreeString")
)

// CLSID_CUIAutomation {ff48dba4-60ef-4201-aa87-54103eef594e}
var clsidCUIAutomation = windows.GUID{
	Data1: 0xff48dba4, Data2: 0x60ef, Data3: 0x4201,
	Data4: [8]byte{0xaa, 0x87, 0x54, 0x10, 0x3e, 0xef, 0x59, 0x4e},
}

// IID_IUIAutomation {30cbe57d-d9d0-452a-ab13-7ac5ac4825ee}
var iidIUIAutomation = windows.GUID{
	Data1: 0x30cbe57d, Data2: 0xd9d0, Data3: 0x452a,
	Data4: [8]byte{0xab, 0x13, 0x7a, 0xc5, 0xac, 0x48, 0x25, 0xee},
}

const (
	clsctxInprocServer       = 0x1
	treeScopeSubtree         = 0x7
	uiaControlTypePropertyID = 30003
	uiaValueValuePropertyID  = 30045
	uiaEditControlTypeID     = 50004
	vtI4                     = 3
	vtBSTR                   = 8
)

// comVariant mirrors the 16-byte Win32 VARIANT (header + 8-byte value union).
type comVariant struct {
	vt         uint16
	w1, w2, w3 uint16
	val        uint64
}

// comCall invokes COM vtable method `idx` on `obj` via the correct __stdcall ABI.
func comCall(obj, idx uintptr, args ...uintptr) uintptr {
	vtbl := *(*uintptr)(unsafe.Pointer(obj))
	method := *(*uintptr)(unsafe.Pointer(vtbl + idx*unsafe.Sizeof(uintptr(0))))
	all := append([]uintptr{obj}, args...)
	ret, _, _ := syscall.SyscallN(method, all...)
	return ret
}

// comRelease calls IUnknown::Release (vtable slot 2).
func comRelease(obj uintptr) {
	if obj != 0 {
		comCall(obj, 2)
	}
}
