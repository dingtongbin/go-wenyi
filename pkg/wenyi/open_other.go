// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package wenyi

// OpenWithDefaultApp is not implemented on this platform yet.
func OpenWithDefaultApp(path string) error {
	return &Error{
		Op:      "OpenWithDefaultApp",
		Status:  StatusUnsupported,
		Message: "opening a path with the default application is not implemented on this platform",
	}
}
