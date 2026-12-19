// SPDX-License-Identifier: Apache-2.0

//go:build windows

package cabi

import (
	"fmt"
	"syscall"
	"unsafe"
)

var (
	kernel32           = syscall.NewLazyDLL("kernel32.dll")
	procLoadLibraryExW = kernel32.NewProc("LoadLibraryExW")
	procFreeLibrary    = kernel32.NewProc("FreeLibrary")
)

const loadWithAlteredSearchPath = 0x00000008

// LoadLibrary loads a shared library by absolute or relative path. Dependencies
// in the same directory are resolved through LOAD_WITH_ALTERED_SEARCH_PATH.
func LoadLibrary(path string) (uintptr, error) {
	pathPtr, err := syscall.UTF16PtrFromString(path)
	if err != nil {
		return 0, fmt.Errorf("invalid library path %q: %w", path, err)
	}
	handle, _, callErr := procLoadLibraryExW.Call(
		uintptr(unsafe.Pointer(pathPtr)),
		0,
		loadWithAlteredSearchPath,
	)
	if handle == 0 {
		if callErr != syscall.Errno(0) {
			return 0, fmt.Errorf("load %s: %w", path, callErr)
		}
		return 0, fmt.Errorf("load %s: LoadLibraryExW failed", path)
	}
	return handle, nil
}

// LoadSymbol resolves one exported C symbol from the loaded library.
func LoadSymbol(handle uintptr, name string) (uintptr, error) {
	addr, err := syscall.GetProcAddress(syscall.Handle(handle), name)
	if err != nil {
		return 0, err
	}
	return addr, nil
}

// FreeLibrary releases a handle returned by LoadLibrary.
func FreeLibrary(handle uintptr) {
	if handle != 0 {
		_, _, _ = procFreeLibrary.Call(handle)
	}
}
