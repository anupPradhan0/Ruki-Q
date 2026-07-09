//go:build windows

package winutil

import (
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// GeoPosition is a latitude/longitude fix from the Windows Location API.
type GeoPosition struct {
	Latitude   float64
	Longitude  float64
	Altitude   float64
	Accuracy   float64
	Available  bool
}

var (
	ole32               = windows.NewLazySystemDLL("ole32.dll")
	procCoInitializeEx  = ole32.NewProc("CoInitializeEx")
	procCoUninitialize  = ole32.NewProc("CoUninitialize")
	procCoCreateInstance = ole32.NewProc("CoCreateInstance")

	clsidLocation = windows.GUID{
		Data1: 0xE5B8E079, Data2: 0xEE6D, Data3: 0x4E33,
		Data4: [8]byte{0xA4, 0x38, 0xC8, 0x7F, 0x2E, 0x95, 0x92, 0x54},
	}
	iidILocation = windows.GUID{
		Data1: 0xAB2ECE69, Data2: 0x56D9, Data3: 0x4F28,
		Data4: [8]byte{0xB5, 0x25, 0xDE, 0x1B, 0x0E, 0xE4, 0x37, 0x37},
	}
)

const (
	coInitMultithreaded     = 0x2
	locationReportDefault   = 1
)

// locationReport mirrors native LOCATION_REPORT layout (partial).
type locationReport struct {
	status           uint32
	_                [4]byte
	timestamp        int64
	latitude         float64
	longitude        float64
	altitude         float64
	accuracy         float64
}

// GetWindowsLocation reads the current position via COM ILocation when permitted.
// Returns Available=false without error when location is disabled or denied.
func GetWindowsLocation() (GeoPosition, error) {
	var pos GeoPosition

	hr, _, _ := procCoInitializeEx.Call(0, coInitMultithreaded)
	if hr != 0 && hr != 1 { // S_OK or S_FALSE
		return pos, nil
	}
	defer procCoUninitialize.Call()

	var locIface uintptr
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidLocation)),
		0,
		1, // CLSCTX_INPROC_SERVER
		uintptr(unsafe.Pointer(&iidILocation)),
		uintptr(unsafe.Pointer(&locIface)),
	)
	if hr != 0 || locIface == 0 {
		return pos, nil
	}
	defer releaseCOM(locIface)

	// ILocation::GetReport is vtable index 3 (after IUnknown).
	vtbl := *(*uintptr)(unsafe.Pointer(locIface))
	getReport := *(*uintptr)(unsafe.Pointer(vtbl + 3*unsafe.Sizeof(uintptr(0))))

	var report locationReport
	hr, _, _ = syscall.SyscallN(
		getReport,
		locIface,
		uintptr(locationReportDefault),
		uintptr(unsafe.Pointer(&report)),
	)
	if hr != 0 {
		return pos, nil
	}

	if report.latitude == 0 && report.longitude == 0 {
		return pos, nil
	}

	pos = GeoPosition{
		Latitude:  report.latitude,
		Longitude: report.longitude,
		Altitude:  report.altitude,
		Accuracy:  report.accuracy,
		Available: true,
	}
	return pos, nil
}

func releaseCOM(iface uintptr) {
	vtbl := *(*uintptr)(unsafe.Pointer(iface))
	release := *(*uintptr)(unsafe.Pointer(vtbl + 2*unsafe.Sizeof(uintptr(0))))
	_, _, _ = syscall.SyscallN(release, iface)
}
