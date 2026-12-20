// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package wenyi

// LoadSystemIcon is not implemented on this platform yet.
func LoadSystemIcon(kind SystemIconKind) (SystemIcon, error) {
	const op = "LoadSystemIcon"
	if !validSystemIconKind(kind) {
		return SystemIcon{}, &Error{Op: op, Status: StatusInvalidArgument, Message: "system icon kind must be file or folder"}
	}
	return SystemIcon{}, &Error{
		Op:      op,
		Status:  StatusUnsupported,
		Message: "native system shell icons are not implemented on this platform",
	}
}
