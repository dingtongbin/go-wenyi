// SPDX-License-Identifier: Apache-2.0

package wenyi

// FolderDialogOptions configures Window.ChooseFolder. Title replaces the native
// dialog caption when non-empty. DefaultLocation is an optional initial folder
// path; an empty or unavailable folder falls back to the system default.
type FolderDialogOptions struct {
	Title           string
	DefaultLocation string
}
