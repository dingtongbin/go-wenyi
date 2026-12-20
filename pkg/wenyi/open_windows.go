// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	shell32DLL          = syscall.NewLazyDLL("shell32.dll")
	procShellExecuteW   = shell32DLL.NewProc("ShellExecuteW")
	shellExecuteSuccess = 32
	shellShowNormal     = 1
)

// OpenWithDefaultApp opens path using the operating system's default
// associated application (Windows ShellExecuteW "open" verb). It does not wait
// for the launched application and performs no network access itself.
func OpenWithDefaultApp(path string) error {
	const op = "OpenWithDefaultApp"
	if path == "" {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "path must not be empty"}
	}
	verb, err := syscall.UTF16PtrFromString("open")
	if err != nil {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: err.Error()}
	}
	target, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: err.Error()}
	}
	result, _, _ := procShellExecuteW.Call(
		0,
		uintptr(unsafe.Pointer(verb)),
		uintptr(unsafe.Pointer(target)),
		0,
		0,
		uintptr(shellShowNormal),
	)
	if result <= uintptr(shellExecuteSuccess) {
		return &Error{
			Op:      op,
			Status:  StatusIO,
			Message: fmt.Sprintf("ShellExecuteW failed with code %d", int(result)),
		}
	}
	return nil
}
