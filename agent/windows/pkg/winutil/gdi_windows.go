//go:build windows

package winutil

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/png"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	smXVIRTUALSCREEN = 76
	smYVIRTUALSCREEN = 77
	smCXVIRTUALSCREEN = 78
	smCYVIRTUALSCREEN = 79
	srccopy           = 0x00CC0020
	biRGB             = 0
	dibRGBColors      = 0
)

type bitmapInfoHeader struct {
	Size          uint32
	Width         int32
	Height        int32
	Planes        uint16
	BitCount      uint16
	Compression   uint32
	SizeImage     uint32
	XPelsPerMeter int32
	YPelsPerMeter int32
	ClrUsed       uint32
	ClrImportant  uint32
}

// CapturePrimaryDisplayPNG captures the primary/virtual desktop (multi-monitor safe).
func CapturePrimaryDisplayPNG() (width, height int, pngData []byte, err error) {
	user32 := windows.NewLazySystemDLL("user32.dll")
	gdi32 := windows.NewLazySystemDLL("gdi32.dll")

	getSystemMetrics := user32.NewProc("GetSystemMetrics")
	getDC := user32.NewProc("GetDC")
	releaseDC := user32.NewProc("ReleaseDC")
	createCompatibleDC := gdi32.NewProc("CreateCompatibleDC")
	selectObject := gdi32.NewProc("SelectObject")
	bitBlt := gdi32.NewProc("BitBlt")
	deleteDC := gdi32.NewProc("DeleteDC")
	deleteObject := gdi32.NewProc("DeleteObject")
	createDIBSection := gdi32.NewProc("CreateDIBSection")

	w, _, _ := getSystemMetrics.Call(smCXVIRTUALSCREEN)
	h, _, _ := getSystemMetrics.Call(smCYVIRTUALSCREEN)
	x, _, _ := getSystemMetrics.Call(smXVIRTUALSCREEN)
	y, _, _ := getSystemMetrics.Call(smYVIRTUALSCREEN)
	width = int(w)
	height = int(h)
	if width <= 0 || height <= 0 {
		// Fallback for older setups
		w, _, _ = getSystemMetrics.Call(0) // SM_CXSCREEN
		h, _, _ = getSystemMetrics.Call(1) // SM_CYSCREEN
		width = int(w)
		height = int(h)
		x, y = 0, 0
	}
	if width <= 0 || height <= 0 {
		return 0, 0, nil, fmt.Errorf("invalid screen size %dx%d", width, height)
	}

	hdcScreen, _, _ := getDC.Call(0)
	if hdcScreen == 0 {
		return 0, 0, nil, fmt.Errorf("GetDC failed")
	}
	defer releaseDC.Call(0, hdcScreen)

	var bi bitmapInfoHeader
	bi.Size = uint32(unsafe.Sizeof(bi))
	bi.Width = int32(width)
	bi.Height = -int32(height) // top-down DIB
	bi.Planes = 1
	bi.BitCount = 32
	bi.Compression = biRGB

	var bitsPtr unsafe.Pointer
	hbmp, _, _ := createDIBSection.Call(
		hdcScreen,
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
		uintptr(unsafe.Pointer(&bitsPtr)),
		0,
		0,
	)
	if hbmp == 0 || bitsPtr == nil {
		return captureWithGetDIBits(hdcScreen, width, height, int(x), int(y))
	}
	defer deleteObject.Call(hbmp)

	hdcMem, _, _ := createCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return 0, 0, nil, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer deleteDC.Call(hdcMem)

	old, _, _ := selectObject.Call(hdcMem, hbmp)
	if old == 0 {
		return 0, 0, nil, fmt.Errorf("SelectObject failed")
	}
	defer selectObject.Call(hdcMem, old)

	ret, _, _ := bitBlt.Call(
		hdcMem, 0, 0,
		uintptr(width), uintptr(height),
		hdcScreen, uintptr(int(x)), uintptr(int(y)),
		srccopy,
	)
	if ret == 0 {
		return 0, 0, nil, fmt.Errorf("BitBlt failed")
	}

	pixelBytes := width * height * 4
	pixels := unsafe.Slice((*byte)(bitsPtr), pixelBytes)
	return encodeScreenshot(width, height, pixels)
}

// captureWithGetDIBits fallback for environments where CreateDIBSection fails.
func captureWithGetDIBits(hdcScreen uintptr, width, height, originX, originY int) (int, int, []byte, error) {
	gdi32 := windows.NewLazySystemDLL("gdi32.dll")
	createCompatibleDC := gdi32.NewProc("CreateCompatibleDC")
	createCompatibleBitmap := gdi32.NewProc("CreateCompatibleBitmap")
	selectObject := gdi32.NewProc("SelectObject")
	bitBlt := gdi32.NewProc("BitBlt")
	deleteDC := gdi32.NewProc("DeleteDC")
	deleteObject := gdi32.NewProc("DeleteObject")
	getDIBits := gdi32.NewProc("GetDIBits")

	hdcMem, _, _ := createCompatibleDC.Call(hdcScreen)
	if hdcMem == 0 {
		return 0, 0, nil, fmt.Errorf("CreateCompatibleDC failed")
	}
	defer deleteDC.Call(hdcMem)

	hbmp, _, _ := createCompatibleBitmap.Call(hdcScreen, uintptr(width), uintptr(height))
	if hbmp == 0 {
		return 0, 0, nil, fmt.Errorf("CreateCompatibleBitmap failed")
	}
	defer deleteObject.Call(hbmp)

	old, _, _ := selectObject.Call(hdcMem, hbmp)
	if old == 0 {
		return 0, 0, nil, fmt.Errorf("SelectObject failed")
	}
	defer selectObject.Call(hdcMem, old)

	ret, _, _ := bitBlt.Call(
		hdcMem, 0, 0,
		uintptr(width), uintptr(height),
		hdcScreen, uintptr(originX), uintptr(originY),
		srccopy,
	)
	if ret == 0 {
		return 0, 0, nil, fmt.Errorf("BitBlt failed")
	}

	var bi bitmapInfoHeader
	bi.Size = uint32(unsafe.Sizeof(bi))
	bi.Width = int32(width)
	bi.Height = -int32(height)
	bi.Planes = 1
	bi.BitCount = 32
	bi.Compression = biRGB

	// First call fills in header
	_, _, _ = getDIBits.Call(
		hdcMem, hbmp, 0, uintptr(height),
		0, uintptr(unsafe.Pointer(&bi)), dibRGBColors,
	)

	pixelBytes := width * height * 4
	pixels := make([]byte, pixelBytes)
	r, _, _ := getDIBits.Call(
		hdcMem, hbmp, 0, uintptr(height),
		uintptr(unsafe.Pointer(&pixels[0])),
		uintptr(unsafe.Pointer(&bi)),
		dibRGBColors,
	)
	if r == 0 {
		return 0, 0, nil, fmt.Errorf("GetDIBits failed")
	}
	return encodeScreenshot(width, height, pixels)
}

func encodeScreenshot(width, height int, pixels []byte) (int, int, []byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	// image.RGBA.Pix is tightly packed RGBA, row-major, for a rect anchored at
	// (0,0) — exactly the same layout as the source DIB except the channel order
	// is BGRA. Copy straight into Pix with a single flat loop (swapping B<->R)
	// instead of calling SetRGBA per pixel: SetRGBA recomputes the offset and
	// bounds-checks on every call, which on a 4K display (~8.3M pixels) costs
	// 1-2s and stalls the capture goroutine. The flat loop is ~100x faster.
	dst := img.Pix
	n := width * height * 4
	if n > len(pixels) {
		n = len(pixels)
	}
	if n > len(dst) {
		n = len(dst)
	}
	for i := 0; i+3 < n; i += 4 {
		dst[i+0] = pixels[i+2] // R <- DIB blue
		dst[i+1] = pixels[i+1] // G
		dst[i+2] = pixels[i+0] // B <- DIB red
		dst[i+3] = 0xFF        // A (opaque)
	}
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		return 0, 0, nil, err
	}
	return width, height, buf.Bytes(), nil
}

// PNGToBase64 encodes PNG bytes as standard base64.
func PNGToBase64(pngData []byte) string {
	return base64.StdEncoding.EncodeToString(pngData)
}
