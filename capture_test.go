// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"
)

func TestCaptureRendersScenePixels(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	red := RGB(220, 40, 20)
	box := NewContainer(root, NewStyle().Width(120).Height(80).FlexShrink(0).Background(red))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	text := NewText(box, "INK", NewStyle().Width(120).Height(80).FlexShrink(0), NewTextStyle().Size(28).Color(RGB(255, 255, 255)))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := box.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	if rect.W != 120 || rect.H != 80 {
		t.Fatalf("box layout = %+v", rect)
	}
	path := filepath.Join(t.TempDir(), "pixels.bmp")
	if err := window.CaptureBMP(path); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 54 || data[0] != 'B' || data[1] != 'M' {
		t.Fatalf("invalid BMP header")
	}
	pixelOffset := int(binary.LittleEndian.Uint32(data[10:14]))
	width := int(int32(binary.LittleEndian.Uint32(data[18:22])))
	heightRaw := int32(binary.LittleEndian.Uint32(data[22:26]))
	height := int(heightRaw)
	topDown := heightRaw < 0
	if topDown {
		height = -height
	}
	bpp := int(binary.LittleEndian.Uint16(data[28:30]))
	if bpp != 24 && bpp != 32 {
		t.Fatalf("unexpected BMP bpp %d", bpp)
	}
	bytesPerPixel := bpp / 8
	stride := (width*bytesPerPixel + 3) &^ 3
	pixel := func(x, y int) (r, g, b uint8) {
		row := y
		if !topDown {
			row = height - 1 - y
		}
		offset := pixelOffset + row*stride + x*bytesPerPixel
		return data[offset+2], data[offset+1], data[offset]
	}
	// Sample the red area left of the text glyphs.
	cx := int(rect.X) + 6
	cy := int(rect.Y) + 6
	r, g, b := pixel(cx, cy)
	if r != red.R || g != red.G || b != red.B {
		t.Fatalf("pixel (%d,%d) = rgb(%d,%d,%d), want rgb(%d,%d,%d)", cx, cy, r, g, b, red.R, red.G, red.B)
	}
	// White text pixels must appear inside the red box.
	whiteFound := false
	for y := int(rect.Y); y < int(rect.Y+rect.H) && !whiteFound; y++ {
		for x := int(rect.X); x < int(rect.X+rect.W); x++ {
			pr, pg, pb := pixel(x, y)
			if pr > 240 && pg > 240 && pb > 240 {
				whiteFound = true
				break
			}
		}
	}
	if !whiteFound {
		t.Fatal("expected rendered white text pixels in the red box")
	}
}
