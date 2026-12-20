// SPDX-License-Identifier: Apache-2.0

package wenyi

// SystemIconKind selects one of the operating system's stock shell icons.
type SystemIconKind int

const (
	// SystemIconFile is the neutral shell icon for a generic file; it does not
	// depend on a filename or extension.
	SystemIconFile SystemIconKind = iota
	// SystemIconFolder is the shell icon for a directory (the standard folder
	// with tab on Windows).
	SystemIconFolder
)

// SystemIcon is a decoded, row-major RGBA8 icon bitmap with straight alpha
// (Pixels length is Width*Height*4). Pass Pixels to App.NewTexture to draw it
// through a Canvas or Image node.
type SystemIcon struct {
	Width  int
	Height int
	Pixels []byte
}

func validSystemIconKind(kind SystemIconKind) bool {
	return kind == SystemIconFile || kind == SystemIconFolder
}
