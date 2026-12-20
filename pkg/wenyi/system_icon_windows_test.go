// SPDX-License-Identifier: Apache-2.0

//go:build windows

package wenyi

import (
	"bytes"
	"testing"
)

func TestLoadSystemIconFileAndFolder(t *testing.T) {
	folder, err := LoadSystemIcon(SystemIconFolder)
	if err != nil {
		t.Fatalf("LoadSystemIcon(folder): %v", err)
	}
	file, err := LoadSystemIcon(SystemIconFile)
	if err != nil {
		t.Fatalf("LoadSystemIcon(file): %v", err)
	}
	for name, icon := range map[string]SystemIcon{"folder": folder, "file": file} {
		if icon.Width < 16 || icon.Width > 64 || icon.Width != icon.Height {
			t.Fatalf("%s icon dimensions = %dx%d, want square 16..64", name, icon.Width, icon.Height)
		}
		if len(icon.Pixels) != icon.Width*icon.Height*4 {
			t.Fatalf("%s icon pixel bytes = %d, want %d", name, len(icon.Pixels), icon.Width*icon.Height*4)
		}
		transparent, opaque, colors := 0, 0, map[[4]byte]struct{}{}
		for i := 0; i+3 < len(icon.Pixels); i += 4 {
			a := icon.Pixels[i+3]
			if a == 0 {
				transparent++
			} else if a > 200 {
				opaque++
			}
			colors[[4]byte{icon.Pixels[i], icon.Pixels[i+1], icon.Pixels[i+2], a}] = struct{}{}
		}
		if transparent == 0 {
			t.Fatalf("%s icon has no transparent pixels", name)
		}
		if opaque == 0 || len(colors) < 8 {
			t.Fatalf("%s icon appears blank: opaque=%d colors=%d", name, opaque, len(colors))
		}
	}

	if bytes.Equal(folder.Pixels, file.Pixels) {
		t.Fatal("folder and generic file icons are identical")
	}
	// The Windows folder icon contains warm yellow/orange pixels; the generic
	// file icon is mostly neutral white/grey/blue.
	folderWarm := 0
	for i := 0; i+3 < len(folder.Pixels); i += 4 {
		r, g, b, a := folder.Pixels[i], folder.Pixels[i+1], folder.Pixels[i+2], folder.Pixels[i+3]
		if a > 200 && r > 180 && g > 100 && b < 120 {
			folderWarm++
		}
	}
	if folderWarm < 40 {
		t.Fatalf("folder icon has only %d warm yellow pixels", folderWarm)
	}

	if _, err := LoadSystemIcon(SystemIconKind(99)); err == nil {
		t.Fatal("invalid system icon kind should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
}
