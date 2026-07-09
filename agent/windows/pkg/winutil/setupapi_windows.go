//go:build windows

package winutil

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

func firstHWIDLine(hwID string) string {
	if i := strings.IndexByte(hwID, 0); i >= 0 {
		hwID = hwID[:i]
	}
	return hwID
}

const (
	digcfPresent      = 0x00000002
	digcfAllClasses   = 0x00000004
	spdrpDeviceDesc   = 0x00000000
	spdrpHardwareID   = 0x00000001
	spdrpFriendlyName = 0x0000000C
	maxDeviceIDLen    = 256
)

// DeviceInfo holds SetupAPI device registry properties.
type DeviceInfo struct {
	InstanceID  string
	Description string
	HardwareID  string
	Friendly    string
}

type spDevinfoData struct {
	cbSize    uint32
	classGuid windows.GUID
	devInst   uint32
	reserved  uintptr
}

var setupapi = windows.NewLazySystemDLL("setupapi.dll")

// EnumeratePresentDevices lists installed devices via SetupDiEnumDeviceInfo.
func EnumeratePresentDevices() ([]DeviceInfo, error) {
	setupDiGetClassDevs := setupapi.NewProc("SetupDiGetClassDevsW")
	setupDiEnumDeviceInfo := setupapi.NewProc("SetupDiEnumDeviceInfo")
	setupDiGetDeviceRegistryProperty := setupapi.NewProc("SetupDiGetDeviceRegistryPropertyW")
	setupDiDestroyDeviceInfoList := setupapi.NewProc("SetupDiDestroyDeviceInfoList")

	devs, _, err := setupDiGetClassDevs.Call(
		0,
		0,
		0,
		uintptr(digcfPresent|digcfAllClasses),
	)
	if devs == uintptr(windows.InvalidHandle) {
		return nil, fmt.Errorf("SetupDiGetClassDevsW: %w", err)
	}
	defer setupDiDestroyDeviceInfoList.Call(devs)

	var results []DeviceInfo
	var devInfo spDevinfoData
	for i := uint32(0); ; i++ {
		devInfo.cbSize = uint32(unsafe.Sizeof(devInfo))
		r, _, enumErr := setupDiEnumDeviceInfo.Call(devs, uintptr(i), uintptr(unsafe.Pointer(&devInfo)))
		if r == 0 {
			if enumErr == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return results, enumErr
		}

		desc := deviceProperty(setupDiGetDeviceRegistryProperty, devs, &devInfo, spdrpDeviceDesc)
		hwID := deviceProperty(setupDiGetDeviceRegistryProperty, devs, &devInfo, spdrpHardwareID)
		friendly := deviceProperty(setupDiGetDeviceRegistryProperty, devs, &devInfo, spdrpFriendlyName)

		if friendly == "" {
			friendly = desc
		}
		if hwID == "" && desc == "" {
			continue
		}

		results = append(results, DeviceInfo{
			InstanceID:  firstHWIDLine(hwID),
			Description: desc,
			HardwareID:  hwID,
			Friendly:    friendly,
		})
	}
	return results, nil
}

func deviceProperty(proc *windows.LazyProc, devs uintptr, devInfo *spDevinfoData, property uint32) string {
	buf := make([]uint16, maxDeviceIDLen)
	var reqType uint32
	var size uint32
	r, _, _ := proc.Call(
		devs,
		uintptr(unsafe.Pointer(devInfo)),
		uintptr(property),
		uintptr(unsafe.Pointer(&reqType)),
		uintptr(unsafe.Pointer(&buf[0])),
		uintptr(len(buf)*2),
		uintptr(unsafe.Pointer(&size)),
	)
	if r == 0 {
		return ""
	}
	return windows.UTF16ToString(buf)
}

// ParseVIDPID extracts USB vendor and product IDs from a hardware ID string.
func ParseVIDPID(hardwareID string) (vendor, product string) {
	return parseVIDPID(hardwareID)
}

func parseVIDPID(hardwareID string) (vendor, product string) {
	// Hardware ID format: USB VID/PID prefixes in registry multi-sz values.
	const vid = "VID_"
	const pid = "PID_"
	if i := indexFold(hardwareID, vid); i >= 0 {
		start := i + len(vid)
		end := start + 4
		if end <= len(hardwareID) {
			vendor = hardwareID[start:end]
		}
	}
	if i := indexFold(hardwareID, pid); i >= 0 {
		start := i + len(pid)
		end := start + 4
		if end <= len(hardwareID) {
			product = hardwareID[start:end]
		}
	}
	return vendor, product
}

func indexFold(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		match := true
		for j := 0; j < len(sub); j++ {
			a, b := s[i+j], sub[j]
			if a >= 'A' && a <= 'Z' {
				a += 'a' - 'A'
			}
			if b >= 'A' && b <= 'Z' {
				b += 'a' - 'A'
			}
			if a != b {
				match = false
				break
			}
		}
		if match {
			return i
		}
	}
	return -1
}
