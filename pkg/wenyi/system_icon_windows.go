// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"fmt"
	"runtime"
	"syscall"
	"unsafe"
)

var (
	shell32IconDLL     = syscall.NewLazyDLL("shell32.dll")
	user32IconDLL      = syscall.NewLazyDLL("user32.dll")
	gdi32IconDLL       = syscall.NewLazyDLL("gdi32.dll")
	procSHGetFileInfoW = shell32IconDLL.NewProc("SHGetFileInfoW")
	procDestroyIcon    = user32IconDLL.NewProc("DestroyIcon")
	procGetIconInfo    = user32IconDLL.NewProc("GetIconInfo")
	procIconGetDC      = user32IconDLL.NewProc("GetDC")
	procIconReleaseDC  = user32IconDLL.NewProc("ReleaseDC")
	procGetObjectW     = gdi32IconDLL.NewProc("GetObjectW")
	procGetDIBits      = gdi32IconDLL.NewProc("GetDIBits")
	procDeleteObject   = gdi32IconDLL.NewProc("DeleteObject")
)

const (
	shgfiIcon              = 0x000000100
	shgfiLargeIcon         = 0x000000000
	shgfiUseFileAttributes = 0x000000010
	fileAttributeDirectory = 0x00000010
	fileAttributeNormal    = 0x00000080
	dibRgbColors           = 0
	maxSystemIconDimension = 1024
)

type shFileInfoW struct {
	HIcon         uintptr
	IIcon         int32
	DwAttributes  uint32
	SzDisplayName [260]uint16
	SzTypeName    [80]uint16
}

type iconInfo struct {
	FIcon    uint32
	XHotspot uint32
	YHotspot uint32
	HbmMask  uintptr
	HbmColor uintptr
}

type iconBitmap struct {
	BmType       int32
	BmWidth      int32
	BmHeight     int32
	BmWidthBytes int32
	BmPlanes     uint16
	BmBitsPixel  uint16
	BmBits       unsafe.Pointer
}

type bitmapInfoHeader struct {
	BiSize          uint32
	BiWidth         int32
	BiHeight        int32
	BiPlanes        uint16
	BiBitCount      uint16
	BiCompression   uint32
	BiSizeImage     uint32
	BiXPelsPerMeter int32
	BiYPelsPerMeter int32
	BiClrUsed       uint32
	BiClrImportant  uint32
}

type bitmapInfo struct {
	Header bitmapInfoHeader
	Colors [4]uint32
}

// LoadSystemIcon loads the native Windows shell stock icon for a generic file
// or directory as RGBA8 pixels. It uses SHGetFileInfoW with
// SHGFI_USEFILEATTRIBUTES, so no file or directory named by the caller is
// touched and all filenames of a kind share one icon. The call is independent
// of any App and does not require the wenyi library. Failures return structured
// *Error values with StatusInvalidArgument or StatusPlatform.
func LoadSystemIcon(kind SystemIconKind) (SystemIcon, error) {
	const op = "LoadSystemIcon"
	if !validSystemIconKind(kind) {
		return SystemIcon{}, &Error{Op: op, Status: StatusInvalidArgument, Message: "system icon kind must be file or folder"}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOle1DDE)
	initialized := false
	switch uint32(hr) {
	case 0, 1:
		initialized = true
	case rpcEChangedMode:
		// The thread already uses another COM apartment; SHGetFileInfoW can
		// still run without a matching CoUninitialize.
	default:
		return SystemIcon{}, &Error{
			Op:      op,
			Status:  StatusPlatform,
			Message: fmt.Sprintf("CoInitializeEx failed with HRESULT 0x%08X", uint32(hr)),
		}
	}
	if initialized {
		defer procCoUninitialize.Call()
	}

	name := "file"
	attributes := uintptr(fileAttributeNormal)
	if kind == SystemIconFolder {
		name = "folder"
		attributes = fileAttributeDirectory
	}
	pathPtr, err := syscall.UTF16PtrFromString(name)
	if err != nil {
		return SystemIcon{}, &Error{Op: op, Status: StatusInvalidArgument, Message: err.Error()}
	}
	var info shFileInfoW
	result, _, callErr := procSHGetFileInfoW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		attributes,
		uintptr(unsafe.Pointer(&info)),
		unsafe.Sizeof(info),
		shgfiIcon|shgfiLargeIcon|shgfiUseFileAttributes,
	)
	runtime.KeepAlive(pathPtr)
	runtime.KeepAlive(&info)
	if result == 0 || info.HIcon == 0 {
		return SystemIcon{}, &Error{
			Op:      op,
			Status:  StatusPlatform,
			Message: fmt.Sprintf("SHGetFileInfoW failed: %v", callErr),
		}
	}
	hicon := info.HIcon
	defer procDestroyIcon.Call(hicon)

	icon, err := decodeIcon(hicon)
	runtime.KeepAlive(hicon)
	if err != nil {
		iconErr, ok := err.(*Error)
		if !ok {
			iconErr = &Error{Op: op, Status: StatusPlatform, Message: err.Error()}
		}
		iconErr.Op = op
		return SystemIcon{}, iconErr
	}
	return SystemIcon{Width: icon.w, Height: icon.h, Pixels: icon.pixels}, nil
}

type decodedIcon struct {
	w, h   int
	pixels []byte
}

func decodeIcon(hicon uintptr) (decodedIcon, error) {
	var ii iconInfo
	ok, _, callErr := procGetIconInfo.Call(hicon, uintptr(unsafe.Pointer(&ii)))
	runtime.KeepAlive(&ii)
	if ok == 0 {
		return decodedIcon{}, fmt.Errorf("GetIconInfo failed: %v", callErr)
	}
	if ii.HbmMask != 0 {
		defer procDeleteObject.Call(ii.HbmMask)
	}
	if ii.HbmColor != 0 {
		defer procDeleteObject.Call(ii.HbmColor)
	}
	if ii.HbmColor == 0 {
		return decodedIcon{}, fmt.Errorf("shell icon has no color bitmap")
	}

	var bmp iconBitmap
	got, _, callErr := procGetObjectW.Call(
		ii.HbmColor,
		unsafe.Sizeof(bmp),
		uintptr(unsafe.Pointer(&bmp)),
	)
	runtime.KeepAlive(&bmp)
	if got == 0 {
		return decodedIcon{}, fmt.Errorf("GetObjectW(color bitmap) failed: %v", callErr)
	}
	w := int(bmp.BmWidth)
	h := int(bmp.BmHeight)
	if w <= 0 || h <= 0 || w > maxSystemIconDimension || h > maxSystemIconDimension {
		return decodedIcon{}, fmt.Errorf("shell icon dimensions %dx%d are invalid", w, h)
	}

	hdc, _, _ := procIconGetDC.Call(0)
	if hdc == 0 {
		return decodedIcon{}, fmt.Errorf("GetDC failed")
	}
	defer procIconReleaseDC.Call(0, hdc)

	bgra := make([]byte, w*h*4)
	header := bitmapInfo{
		Header: bitmapInfoHeader{
			BiSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:    int32(w),
			BiHeight:   -int32(h),
			BiPlanes:   1,
			BiBitCount: 32,
		},
	}
	rows, _, callErr := procGetDIBits.Call(
		hdc,
		ii.HbmColor,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&bgra[0])),
		uintptr(unsafe.Pointer(&header)),
		dibRgbColors,
	)
	runtime.KeepAlive(&bgra)
	runtime.KeepAlive(&header)
	if rows == 0 {
		return decodedIcon{}, fmt.Errorf("GetDIBits(color bitmap) failed: %v", callErr)
	}

	rgba := make([]byte, w*h*4)
	hasAlpha := false
	for i := 0; i < w*h; i++ {
		b := bgra[i*4]
		g := bgra[i*4+1]
		r := bgra[i*4+2]
		a := bgra[i*4+3]
		if a != 0 {
			hasAlpha = true
		}
		rgba[i*4] = r
		rgba[i*4+1] = g
		rgba[i*4+2] = b
		rgba[i*4+3] = a
	}
	if !hasAlpha {
		if err := applyIconMask(hdc, ii.HbmMask, w, h, rgba); err != nil {
			return decodedIcon{}, err
		}
	} else {
		// Clear RGB under fully transparent pixels so bilinear filtering does
		// not bleed hidden colors into icon edges.
		for i := 0; i < w*h; i++ {
			if rgba[i*4+3] == 0 {
				rgba[i*4], rgba[i*4+1], rgba[i*4+2] = 0, 0, 0
			}
		}
	}
	return decodedIcon{w: w, h: h, pixels: rgba}, nil
}

func applyIconMask(hdc, hbmMask uintptr, w, h int, rgba []byte) error {
	if hbmMask == 0 {
		for i := 0; i < w*h; i++ {
			rgba[i*4+3] = 255
		}
		return nil
	}
	stride := ((w + 31) / 32) * 4
	mask := make([]byte, stride*h)
	header := bitmapInfo{
		Header: bitmapInfoHeader{
			BiSize:     uint32(unsafe.Sizeof(bitmapInfoHeader{})),
			BiWidth:    int32(w),
			BiHeight:   -int32(h),
			BiPlanes:   1,
			BiBitCount: 1,
			BiClrUsed:  2,
		},
	}
	rows, _, callErr := procGetDIBits.Call(
		hdc,
		hbmMask,
		0,
		uintptr(h),
		uintptr(unsafe.Pointer(&mask[0])),
		uintptr(unsafe.Pointer(&header)),
		dibRgbColors,
	)
	runtime.KeepAlive(&mask)
	runtime.KeepAlive(&header)
	if rows == 0 {
		return fmt.Errorf("GetDIBits(mask bitmap) failed: %v", callErr)
	}
	for y := 0; y < h; y++ {
		row := mask[y*stride : (y+1)*stride]
		for x := 0; x < w; x++ {
			transparent := row[x/8]&(0x80>>uint(x%8)) != 0
			idx := (y*w + x) * 4
			if transparent {
				rgba[idx], rgba[idx+1], rgba[idx+2], rgba[idx+3] = 0, 0, 0, 0
			} else {
				rgba[idx+3] = 255
			}
		}
	}
	return nil
}
