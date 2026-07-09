//go:build windows

package winutil

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const digcfDeviceInterface = 0x00000010

// USBDevice describes a USB device exposed via device interface paths.
type USBDevice struct {
	DevicePath  string
	InstanceID  string
	Description string
	HardwareID  string
	VendorID    string
	ProductID   string
	Status      string
}

// GUID_DEVINTERFACE_USB_DEVICE
var guidDevInterfaceUSB = windows.GUID{
	Data1: 0xA5DCBF10,
	Data2: 0x6530,
	Data3: 0x11D2,
	Data4: [8]byte{0x90, 0x1F, 0x00, 0xC0, 0x4F, 0xB9, 0x51, 0xD9},
}

type spDeviceInterfaceData struct {
	cbSize             uint32
	interfaceClassGuid windows.GUID
	flags              uint32
	reserved           uintptr
}

type spDeviceInterfaceDetailData struct {
	cbSize     uint32
	devicePath [1]uint16
}

// EnumerateUSBDeviceInterfaces lists USB devices via SetupDiEnumDeviceInterfaces.
func EnumerateUSBDeviceInterfaces() ([]USBDevice, error) {
	setupDiGetClassDevs := setupapi.NewProc("SetupDiGetClassDevsW")
	setupDiEnumDeviceInterfaces := setupapi.NewProc("SetupDiEnumDeviceInterfaces")
	setupDiGetDeviceInterfaceDetail := setupapi.NewProc("SetupDiGetDeviceInterfaceDetailW")
	setupDiGetDeviceRegistryProperty := setupapi.NewProc("SetupDiGetDeviceRegistryPropertyW")
	setupDiDestroyDeviceInfoList := setupapi.NewProc("SetupDiDestroyDeviceInfoList")

	devs, _, err := setupDiGetClassDevs.Call(
		uintptr(unsafe.Pointer(&guidDevInterfaceUSB)),
		0,
		0,
		uintptr(digcfPresent|digcfDeviceInterface),
	)
	if devs == uintptr(windows.InvalidHandle) {
		return nil, fmt.Errorf("SetupDiGetClassDevsW USB: %w", err)
	}
	defer setupDiDestroyDeviceInfoList.Call(devs)

	var out []USBDevice
	seen := make(map[string]struct{})
	var ifData spDeviceInterfaceData
	for i := uint32(0); ; i++ {
		ifData.cbSize = uint32(unsafe.Sizeof(ifData))
		r, _, enumErr := setupDiEnumDeviceInterfaces.Call(
			devs,
			0,
			uintptr(unsafe.Pointer(&guidDevInterfaceUSB)),
			uintptr(i),
			uintptr(unsafe.Pointer(&ifData)),
		)
		if r == 0 {
			if enumErr == windows.ERROR_NO_MORE_ITEMS {
				break
			}
			return out, enumErr
		}

		path, devInfo, err := deviceInterfaceDetail(setupDiGetDeviceInterfaceDetail, devs, &ifData)
		if err != nil || path == "" {
			continue
		}
		if _, ok := seen[path]; ok {
			continue
		}
		seen[path] = struct{}{}

		hwID := deviceProperty(setupDiGetDeviceRegistryProperty, devs, devInfo, spdrpHardwareID)
		if hwID == "" {
			hwID = path
		}
		desc := deviceProperty(setupDiGetDeviceRegistryProperty, devs, devInfo, spdrpDeviceDesc)
		friendly := deviceProperty(setupDiGetDeviceRegistryProperty, devs, devInfo, spdrpFriendlyName)
		if friendly == "" {
			friendly = desc
		}
		vendor, product := parseVIDPID(hwID + " " + path)

		out = append(out, USBDevice{
			DevicePath:  path,
			InstanceID:  usbInstanceIDFromPath(path),
			Description: friendly,
			HardwareID:  firstHWIDLine(hwID),
			VendorID:    vendor,
			ProductID:   product,
			Status:      "connected",
		})
	}
	return out, nil
}

func deviceInterfaceDetail(detailProc *windows.LazyProc, devs uintptr, ifData *spDeviceInterfaceData) (string, *spDevinfoData, error) {
	var devInfo spDevinfoData
	devInfo.cbSize = uint32(unsafe.Sizeof(devInfo))

	var reqSize uint32
	_, _, _ = detailProc.Call(
		devs,
		uintptr(unsafe.Pointer(ifData)),
		0,
		0,
		uintptr(unsafe.Pointer(&reqSize)),
		uintptr(unsafe.Pointer(&devInfo)),
	)
	if reqSize < 8 {
		reqSize = 512
	}

	buf := make([]byte, reqSize)
	detail := (*spDeviceInterfaceDetailData)(unsafe.Pointer(&buf[0]))
	detail.cbSize = 8

	r, _, err := detailProc.Call(
		devs,
		uintptr(unsafe.Pointer(ifData)),
		0,
		uintptr(unsafe.Pointer(detail)),
		uintptr(reqSize),
		uintptr(unsafe.Pointer(&reqSize)),
		uintptr(unsafe.Pointer(&devInfo)),
	)
	if r == 0 {
		return "", nil, err
	}
	pathPtr := (*uint16)(unsafe.Pointer(uintptr(unsafe.Pointer(detail)) + unsafe.Offsetof(detail.devicePath)))
	return windows.UTF16PtrToString(pathPtr), &devInfo, nil
}

func usbInstanceIDFromPath(path string) string {
	upper := strings.ToUpper(path)
	idx := strings.Index(upper, "USB#")
	if idx < 0 {
		return path
	}
	segment := path[idx+4:]
	segment = strings.ReplaceAll(segment, "#", "\\")
	if i := strings.Index(segment, "{"); i >= 0 {
		segment = segment[:i]
	}
	return strings.TrimSuffix(segment, "\\")
}
