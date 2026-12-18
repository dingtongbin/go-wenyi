// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package cabi

import (
	"fmt"

	"github.com/ebitengine/purego"
)

const rtldNow = 2

// LoadLibrary opens the shared library with dlopen semantics.
func LoadLibrary(path string) (uintptr, error) {
	handle, err := purego.Dlopen(path, rtldNow)
	if err != nil {
		return 0, fmt.Errorf("load %s: %w", path, err)
	}
	return handle, nil
}

// LoadSymbol resolves one exported C symbol from the loaded library.
func LoadSymbol(handle uintptr, name string) (uintptr, error) {
	addr, err := purego.Dlsym(handle, name)
	if err != nil {
		return 0, err
	}
	return addr, nil
}

// FreeLibrary releases a handle returned by LoadLibrary.
func FreeLibrary(handle uintptr) {
	if handle != 0 {
		_ = purego.Dlclose(handle)
	}
}
