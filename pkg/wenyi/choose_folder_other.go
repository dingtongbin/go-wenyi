// SPDX-License-Identifier: Apache-2.0

//go:build !windows

package wenyi

// ChooseFolder is not implemented on this platform yet.
func (w *Window) ChooseFolder(opts FolderDialogOptions) (string, error) {
	return "", &Error{
		Op:      "Window.ChooseFolder",
		Status:  StatusUnsupported,
		Message: "native folder selection is not implemented on this platform",
	}
}
