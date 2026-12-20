// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"fmt"
	"runtime"
	"strings"
	"syscall"
	"unsafe"
)

var (
	ole32DLL             = syscall.NewLazyDLL("ole32.dll")
	procCoInitializeEx   = ole32DLL.NewProc("CoInitializeEx")
	procCoUninitialize   = ole32DLL.NewProc("CoUninitialize")
	procCoCreateInstance = ole32DLL.NewProc("CoCreateInstance")
	procCoTaskMemFree    = ole32DLL.NewProc("CoTaskMemFree")
	shell32FolderDLL     = syscall.NewLazyDLL("shell32.dll")
	procSHCreateItemPath = shell32FolderDLL.NewProc("SHCreateItemFromParsingName")
	user32FolderDLL      = syscall.NewLazyDLL("user32.dll")
	procGetActiveWindow  = user32FolderDLL.NewProc("GetActiveWindow")
	procGetForegroundWnd = user32FolderDLL.NewProc("GetForegroundWindow")
)

type comGUID struct {
	Data1 uint32
	Data2 uint16
	Data3 uint16
	Data4 [8]byte
}

var (
	clsidFileOpenDialog = comGUID{
		Data1: 0xDC1C5A9C,
		Data2: 0xE88A,
		Data3: 0x4DDE,
		Data4: [8]byte{0xA5, 0xA1, 0x60, 0xF8, 0x2A, 0x20, 0xAE, 0xF7},
	}
	iidIFileOpenDialog = comGUID{
		Data1: 0xD57C7288,
		Data2: 0xD4AD,
		Data3: 0x4768,
		Data4: [8]byte{0xBE, 0x02, 0x9D, 0x96, 0x95, 0x32, 0xD9, 0x60},
	}
	iidIShellItem = comGUID{
		Data1: 0x43826D1E,
		Data2: 0xE718,
		Data3: 0x42EE,
		Data4: [8]byte{0xBC, 0x55, 0xA1, 0xE2, 0x61, 0xC3, 0x7B, 0xFE},
	}
)

const (
	coinitApartmentThreaded = 0x2
	coinitDisableOle1DDE    = 0x4
	rpcEChangedMode         = 0x80010106
	clsctxInprocServer      = 0x1
	fosNoChangeDir          = 0x00000008
	fosPickFolders          = 0x00000020
	fosForceFileSystem      = 0x00000040
	fosPathMustExist        = 0x00000800
	errorCancelledHRESULT   = 0x800704C7
	sigdnFileSysPath        = 0x80058000
)

// COM vtable slots (IUnknown + IModalWindow + IFileDialog + IFileOpenDialog).
const (
	comRelease           = 2
	ifileOpenDialogShow  = 3
	ifileDialogSetOpts   = 9
	ifileDialogGetOpts   = 10
	ifileDialogSetFolder = 12
	ifileDialogSetTitle  = 17
	ifileDialogGetResult = 20
	shellItemDisplayName = 5
)

func comMethods(object unsafe.Pointer) *[64]uintptr {
	if object == nil {
		return nil
	}
	vtable := *(*unsafe.Pointer)(object)
	if vtable == nil {
		return nil
	}
	return (*[64]uintptr)(vtable)
}

func comCall(object unsafe.Pointer, method int, args ...uintptr) uintptr {
	methods := comMethods(object)
	if methods == nil || method < 0 || method >= len(methods) {
		return 0
	}
	fn := methods[method]
	if fn == 0 {
		return 0
	}
	callArgs := make([]uintptr, 0, len(args)+1)
	callArgs = append(callArgs, uintptr(object))
	callArgs = append(callArgs, args...)
	result, _, _ := syscall.SyscallN(fn, callArgs...)
	runtime.KeepAlive(object)
	return result
}

func acknowledgeCom(hr uintptr) bool { return int32(uint32(hr)) >= 0 }

func comError(op, action string, hr uintptr) error {
	return &Error{
		Op:      op,
		Status:  StatusPlatform,
		Message: fmt.Sprintf("%s failed with HRESULT 0x%08X", action, uint32(hr)),
	}
}

func validDialogString(value string) bool {
	return strings.IndexByte(value, 0) < 0
}

// ChooseFolder shows the native Windows folder picker (IFileOpenDialog with
// FOS_PICKFOLDERS) owned by the active framework window. It blocks on the
// owner thread until the user selects a folder or cancels. Cancellation
// returns ("", nil); failures return a structured *Error.
func (w *Window) ChooseFolder(opts FolderDialogOptions) (string, error) {
	const op = "Window.ChooseFolder"
	if !w.valid() {
		return "", invalidHandleError(op)
	}
	if !validDialogString(opts.Title) || !validDialogString(opts.DefaultLocation) {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "folder dialog strings must not contain NUL bytes"}
	}
	if w.headless {
		return "", &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native folder dialog route"}
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	hr, _, _ := procCoInitializeEx.Call(0, coinitApartmentThreaded|coinitDisableOle1DDE)
	initialized := false
	switch uint32(hr) {
	case 0, 1:
		initialized = true
	case rpcEChangedMode:
		// The owner thread already uses a different apartment model; COM is
		// still initialized, so proceed without a matching uninitialize.
	default:
		return "", comError(op, "CoInitializeEx", hr)
	}
	if initialized {
		defer procCoUninitialize.Call()
	}

	var dialog unsafe.Pointer
	hr, _, _ = procCoCreateInstance.Call(
		uintptr(unsafe.Pointer(&clsidFileOpenDialog)),
		0,
		clsctxInprocServer,
		uintptr(unsafe.Pointer(&iidIFileOpenDialog)),
		uintptr(unsafe.Pointer(&dialog)),
	)
	runtime.KeepAlive(&clsidFileOpenDialog)
	runtime.KeepAlive(&iidIFileOpenDialog)
	if !acknowledgeCom(hr) || dialog == nil {
		return "", comError(op, "CoCreateInstance(IFileOpenDialog)", hr)
	}
	defer comCall(dialog, comRelease)

	var options uint32
	hr = comCall(dialog, ifileDialogGetOpts, uintptr(unsafe.Pointer(&options)))
	if acknowledgeCom(hr) {
		options |= fosPickFolders | fosForceFileSystem | fosPathMustExist | fosNoChangeDir
		hr = comCall(dialog, ifileDialogSetOpts, uintptr(options))
		if !acknowledgeCom(hr) {
			return "", comError(op, "IFileDialog.SetOptions", hr)
		}
	}

	title := opts.Title
	if title == "" {
		title = "选择文件夹"
	}
	titlePtr, err := syscall.UTF16PtrFromString(title)
	if err != nil {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: err.Error()}
	}
	hr = comCall(dialog, ifileDialogSetTitle, uintptr(unsafe.Pointer(titlePtr)))
	runtime.KeepAlive(titlePtr)
	if !acknowledgeCom(hr) {
		return "", comError(op, "IFileDialog.SetTitle", hr)
	}

	if opts.DefaultLocation != "" {
		if folderPtr, pathErr := syscall.UTF16PtrFromString(opts.DefaultLocation); pathErr == nil {
			var folder unsafe.Pointer
			hr, _, _ = procSHCreateItemPath.Call(
				uintptr(unsafe.Pointer(folderPtr)),
				0,
				uintptr(unsafe.Pointer(&iidIShellItem)),
				uintptr(unsafe.Pointer(&folder)),
			)
			runtime.KeepAlive(folderPtr)
			runtime.KeepAlive(&iidIShellItem)
			if acknowledgeCom(hr) && folder != nil {
				_ = comCall(dialog, ifileDialogSetFolder, uintptr(folder))
				comCall(folder, comRelease)
			}
		}
	}

	owner, _, _ := procGetActiveWindow.Call()
	if owner == 0 {
		owner, _, _ = procGetForegroundWnd.Call()
	}
	hr = comCall(dialog, ifileOpenDialogShow, owner)
	if uint32(hr) == errorCancelledHRESULT {
		return "", nil
	}
	if !acknowledgeCom(hr) {
		return "", comError(op, "IFileOpenDialog.Show", hr)
	}

	var item unsafe.Pointer
	hr = comCall(dialog, ifileDialogGetResult, uintptr(unsafe.Pointer(&item)))
	if !acknowledgeCom(hr) || item == nil {
		return "", comError(op, "IFileDialog.GetResult", hr)
	}
	defer comCall(item, comRelease)

	var displayName *uint16
	hr = comCall(item, shellItemDisplayName, sigdnFileSysPath, uintptr(unsafe.Pointer(&displayName)))
	if !acknowledgeCom(hr) || displayName == nil {
		return "", comError(op, "IShellItem.GetDisplayName", hr)
	}
	defer procCoTaskMemFree.Call(uintptr(unsafe.Pointer(displayName)))

	length := 0
	for ptr := displayName; *ptr != 0; ptr = (*uint16)(unsafe.Add(unsafe.Pointer(ptr), 2)) {
		length++
	}
	utf16 := unsafe.Slice(displayName, length)
	path := syscall.UTF16ToString(utf16)
	if path == "" {
		return "", &Error{Op: op, Status: StatusPlatform, Message: "folder dialog returned an empty path"}
	}
	return path, nil
}
