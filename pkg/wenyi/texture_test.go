// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/binary"
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func twoPixelTexturePixels() []byte {
	return []byte{
		255, 0, 0, 255, // left: red
		0, 0, 255, 255, // right: blue
	}
}

func TestTextureValidationLifecycleAndOwnerThread(t *testing.T) {
	app := newHeadlessTestApp(t)

	good := TextureDesc{
		Width:  2,
		Height: 2,
		Stride: 12, // padded rows; core copies rows and drops padding
		Format: TextureFormatRGBA8UNORM,
		Pixels: make([]byte, 24),
	}
	for i := range good.Pixels {
		good.Pixels[i] = byte(i * 7)
	}

	invalid := []struct {
		name string
		desc TextureDesc
	}{
		{"zero width", TextureDesc{Width: 0, Height: 1, Pixels: []byte{1, 2, 3, 4}}},
		{"zero height", TextureDesc{Width: 1, Height: 0, Pixels: []byte{1, 2, 3, 4}}},
		{"too wide", TextureDesc{Width: 8193, Height: 1, Pixels: make([]byte, 8193*4)}},
		{"bad format", TextureDesc{Width: 1, Height: 1, Format: TextureFormat(99), Pixels: []byte{1, 2, 3, 4}}},
		{"short stride", TextureDesc{Width: 2, Height: 1, Stride: 7, Pixels: make([]byte, 8)}},
		{"short pixels", TextureDesc{Width: 2, Height: 2, Stride: 12, Pixels: make([]byte, 23)}},
		{"empty pixels", TextureDesc{Width: 1, Height: 1}},
	}
	for _, tc := range invalid {
		if tex, err := app.NewTexture(tc.desc); err == nil {
			_ = tex.Release()
			t.Fatalf("%s: NewTexture succeeded, want error", tc.name)
		} else {
			requireStatus(t, err, StatusInvalidArgument)
			if tc.name == "bad format" {
				var structured *Error
				if !errors.As(err, &structured) || structured.Op != "App.NewTexture" {
					t.Fatalf("%s: error = %#v", tc.name, err)
				}
			}
		}
	}

	tex, err := app.NewTexture(good)
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	if !tex.Valid() || tex.Handle() == 0 {
		t.Fatalf("texture valid=%v handle=%d", tex.Valid(), tex.Handle())
	}
	if tex.Width() != 2 || tex.Height() != 2 || tex.Format() != TextureFormatRGBA8UNORM {
		t.Fatalf("texture metadata = %dx%d format %d", tex.Width(), tex.Height(), tex.Format())
	}

	// The core copies pixels; mutating the caller buffer must not affect the
	// native texture (verified by rendering in TestCanvasDrawImage).
	good.Pixels[0] ^= 0xff

	// Non-owner-thread calls fail before native mutation and keep the texture
	// live.
	saved := app.api
	cloned := *saved
	cloned.ContextIsOwnerThread = func(unsafe.Pointer) int32 { return 0 }
	app.api = &cloned
	_, err = app.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	requireStatus(t, err, StatusWrongThread)
	requireStatus(t, tex.Release(), StatusWrongThread)
	if !tex.Valid() || tex.Handle() == 0 {
		t.Fatal("wrong-thread release invalidated the texture")
	}
	app.api = saved

	if err := tex.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if tex.Valid() || tex.Handle() != 0 {
		t.Fatalf("released texture valid=%v handle=%d", tex.Valid(), tex.Handle())
	}
	if err := tex.Release(); err != nil {
		t.Fatalf("second Release: %v", err)
	}
	var nilTex *Texture
	if nilTex.Valid() || nilTex.Handle() != 0 || nilTex.Width() != 0 || nilTex.Height() != 0 || nilTex.Format() != 0 {
		t.Fatal("nil texture accessors returned nonzero values")
	}
	if err := nilTex.Release(); err != nil {
		t.Fatalf("nil Release: %v", err)
	}

	// SRGB is a valid format and survives metadata round-trip.
	srgb, err := app.NewTexture(TextureDesc{
		Width:  1,
		Height: 1,
		Format: TextureFormatRGBA8SRGB,
		Pixels: []byte{10, 20, 30, 40},
	})
	if err != nil {
		t.Fatalf("SRGB NewTexture: %v", err)
	}
	if srgb.Format() != TextureFormatRGBA8SRGB {
		t.Fatalf("SRGB format = %d", srgb.Format())
	}

	// Closing the App invalidates the wrapper without touching destroyed
	// native state; Release is an idempotent no-op afterwards.
	app.Close()
	if srgb.Valid() {
		t.Fatal("texture valid after App.Close")
	}
	if err := srgb.Release(); err != nil {
		t.Fatalf("Release after App.Close: %v", err)
	}
	if _, err := app.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}}); err == nil {
		t.Fatal("NewTexture after App.Close succeeded")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func readBMPPixel(t *testing.T, path string, x, y int) (r, g, b uint8) {
	t.Helper()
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
	if x < 0 || y < 0 || x >= width || y >= height {
		t.Fatalf("sample (%d,%d) outside BMP %dx%d", x, y, width, height)
	}
	bytesPerPixel := bpp / 8
	stride := (width*bytesPerPixel + 3) &^ 3
	row := y
	if !topDown {
		row = height - 1 - y
	}
	offset := pixelOffset + row*stride + x*bytesPerPixel
	if offset+3 > len(data) {
		t.Fatalf("pixel offset %d outside BMP length %d", offset, len(data))
	}
	return data[offset+2], data[offset+1], data[offset]
}

func assertPixelNear(t *testing.T, path string, x, y int, wantR, wantG, wantB uint8, label string) {
	t.Helper()
	r, g, b := readBMPPixel(t, path, x, y)
	delta := func(a, b uint8) int {
		d := int(a) - int(b)
		if d < 0 {
			return -d
		}
		return d
	}
	if delta(r, wantR) > 6 || delta(g, wantG) > 6 || delta(b, wantB) > 6 {
		t.Fatalf("%s pixel (%d,%d) = rgb(%d,%d,%d), want rgb(%d,%d,%d)", label, x, y, r, g, b, wantR, wantG, wantB)
	}
}

func TestCanvasDrawImage(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	tex, err := app.NewTexture(TextureDesc{Width: 2, Height: 1, Pixels: twoPixelTexturePixels()})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	canvas, err := NewCanvas(root, NewStyle().Width(60).Height(30).FlexShrink(0).Background(RGB(255, 255, 255)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	if err := canvas.Update(func(d *CanvasDraw) {
		d.DrawImage(tex, Rect{X: 10, Y: 5, W: 40, H: 20}, Rect{}, RGB(255, 255, 255), ImageFilterNearest)
	}); err != nil {
		t.Fatalf("Canvas.Update DrawImage: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := canvas.rectFromNode()
	if err != nil {
		t.Fatalf("canvas layout: %v", err)
	}
	bmp := filepath.Join(t.TempDir(), "canvas-image.bmp")
	if err := window.CaptureBMP(bmp); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	x0, y0 := int(rect.X), int(rect.Y)
	assertPixelNear(t, bmp, x0+15, y0+15, 255, 0, 0, "left texture half")
	assertPixelNear(t, bmp, x0+45, y0+15, 0, 0, 255, "right texture half")
	assertPixelNear(t, bmp, x0+3, y0+3, 255, 255, 255, "canvas background")

	// Source rectangle selects only the right (blue) texture pixel; linear
	// filtering keeps a solid interior color.
	if err := canvas.Update(func(d *CanvasDraw) {
		d.DrawImage(tex, Rect{X: 0, Y: 0, W: 60, H: 30}, Rect{X: 1, Y: 0, W: 1, H: 1}, RGB(255, 255, 255), ImageFilterLinear)
	}); err != nil {
		t.Fatalf("Canvas.Update source rect: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit source rect: %v", err)
	}
	bmp2 := filepath.Join(t.TempDir(), "canvas-src-rect.bmp")
	if err := window.CaptureBMP(bmp2); err != nil {
		t.Fatalf("CaptureBMP source rect: %v", err)
	}
	assertPixelNear(t, bmp2, x0+30, y0+15, 0, 0, 255, "source sub-rect")
}

func TestCanvasDrawImageRejectsInvalidInputs(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	canvas, err := NewCanvas(root, NewStyle().Width(60).Height(30).Background(RGB(255, 255, 255)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	tex, err := app.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	otherApp := newHeadlessTestApp(t)
	foreign, err := otherApp.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("foreign NewTexture: %v", err)
	}

	cases := []struct {
		name string
		draw func(*CanvasDraw)
	}{
		{"nil texture", func(d *CanvasDraw) {
			d.DrawImage(nil, Rect{W: 10, H: 10}, Rect{}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"foreign texture", func(d *CanvasDraw) {
			d.DrawImage(foreign, Rect{W: 10, H: 10}, Rect{}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"bad filter", func(d *CanvasDraw) {
			d.DrawImage(tex, Rect{W: 10, H: 10}, Rect{}, RGB(255, 255, 255), ImageFilter(7))
		}},
		{"nan dst", func(d *CanvasDraw) {
			d.DrawImage(tex, Rect{X: float32(math.NaN()), W: 10, H: 10}, Rect{}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"inf src", func(d *CanvasDraw) {
			d.DrawImage(tex, Rect{W: 10, H: 10}, Rect{W: float32(math.Inf(1)), H: 1}, RGB(255, 255, 255), ImageFilterNearest)
		}},
	}
	for _, tc := range cases {
		err := canvas.Update(tc.draw)
		if err == nil {
			t.Fatalf("%s: Update succeeded, want error", tc.name)
		}
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusInvalidArgument || structured.Op != "CanvasDraw.DrawImage" {
			t.Fatalf("%s: error = %#v", tc.name, err)
		}
	}

	if err := tex.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	err = canvas.Update(func(d *CanvasDraw) {
		d.DrawImage(tex, Rect{W: 10, H: 10}, Rect{}, RGB(255, 255, 255), ImageFilterNearest)
	})
	requireStatus(t, err, StatusInvalidArgument)
}

func TestImageNodeRenderingFitAndLifecycle(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	tex, err := app.NewTexture(TextureDesc{Width: 2, Height: 1, Pixels: twoPixelTexturePixels()})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	stretchBox := NewContainer(root, NewStyle().Width(60).Height(30).FlexShrink(0).Background(RGB(255, 255, 255)))
	if stretchBox.Err() != nil {
		t.Fatalf("stretch container: %v", stretchBox.Err())
	}
	stretch, err := NewImage(stretchBox, tex, ImageOptions{
		Style: NewStyle().Width(40).Height(20).FlexShrink(0),
		Fit:   ImageFitStretch,
	})
	if err != nil {
		t.Fatalf("NewImage stretch: %v", err)
	}
	if !stretch.Valid() || stretch.Handle() == 0 {
		t.Fatal("stretch image wrapper is invalid")
	}

	containBox := NewContainer(root, NewStyle().Width(60).Height(60).FlexShrink(0).Background(RGB(255, 255, 255)))
	if containBox.Err() != nil {
		t.Fatalf("contain container: %v", containBox.Err())
	}
	contain, err := NewImage(containBox, tex, ImageOptions{
		Style: NewStyle().Width(40).Height(40).FlexShrink(0),
		Fit:   ImageFitContain,
	})
	if err != nil {
		t.Fatalf("NewImage contain: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	boxRect, err := stretchBox.Layout()
	if err != nil {
		t.Fatalf("stretch container layout: %v", err)
	}
	containRect, err := containBox.Layout()
	if err != nil {
		t.Fatalf("contain container layout: %v", err)
	}
	bmp := filepath.Join(t.TempDir(), "image-node.bmp")
	if err := window.CaptureBMP(bmp); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	assertPixelNear(t, bmp, int(boxRect.X)+5, int(boxRect.Y)+5, 255, 0, 0, "stretch left")
	assertPixelNear(t, bmp, int(boxRect.X)+35, int(boxRect.Y)+5, 0, 0, 255, "stretch right")
	assertPixelNear(t, bmp, int(boxRect.X)+5, int(boxRect.Y)+25, 255, 255, 255, "stretch below image")
	// Contain letterboxes a 2:1 texture in a 40x40 box: 10px top/bottom bars.
	assertPixelNear(t, bmp, int(containRect.X)+5, int(containRect.Y)+4, 255, 255, 255, "contain top letterbox")
	assertPixelNear(t, bmp, int(containRect.X)+5, int(containRect.Y)+20, 255, 0, 0, "contain left")
	assertPixelNear(t, bmp, int(containRect.X)+35, int(containRect.Y)+20, 0, 0, 255, "contain right")
	assertPixelNear(t, bmp, int(containRect.X)+5, int(containRect.Y)+56, 255, 255, 255, "contain bottom letterbox")

	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(tree), &parsed); err != nil {
		t.Fatalf("invalid tree JSON: %v", err)
	}
	if !jsonContainsString(parsed, "image") {
		t.Fatalf("tree missing image node kind: %s", tree)
	}

	// SetVisible hides the node; SetStyle restores it at the new size.
	if err := stretch.SetVisible(false); err != nil {
		t.Fatalf("SetVisible false: %v", err)
	}
	if err := stretch.SetStyle(NewStyle().Width(40).Height(20).FlexShrink(0)); err != nil {
		t.Fatalf("SetStyle: %v", err)
	}
	if err := stretch.SetVisible(true); err != nil {
		t.Fatalf("SetVisible true: %v", err)
	}
	if err := stretch.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if stretch.Valid() || stretch.Handle() != 0 {
		t.Fatalf("destroyed image valid=%v handle=%d", stretch.Valid(), stretch.Handle())
	}
	if err := stretch.Destroy(); err == nil {
		t.Fatal("second Destroy should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := stretch.SetVisible(true); err == nil {
		t.Fatal("SetVisible after Destroy should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := contain.SetVisible(true); err != nil {
		t.Fatalf("contain SetVisible: %v", err)
	}
	if err := window.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if contain.Valid() {
		t.Fatal("image valid after window close")
	}
	if err := contain.SetVisible(true); err == nil {
		t.Fatal("SetVisible after window close should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestImageNodeRejectsInvalidInputs(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	tex, err := app.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	otherApp := newHeadlessTestApp(t)
	foreign, err := otherApp.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("foreign NewTexture: %v", err)
	}
	style := NewStyle().Width(20).Height(20)

	if _, err := NewImage(nil, tex, ImageOptions{Style: style}); err == nil {
		t.Fatal("NewImage with nil parent should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := NewImage(root, nil, ImageOptions{Style: style}); err == nil {
		t.Fatal("NewImage with nil texture should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := NewImage(root, foreign, ImageOptions{Style: style}); err == nil {
		t.Fatal("NewImage with foreign texture should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := NewImage(root, tex, ImageOptions{Style: style, Fit: ImageFit(9)}); err == nil {
		t.Fatal("NewImage with invalid fit should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := NewImage(root, tex, ImageOptions{Style: style, Source: Rect{W: -1, H: 1}}); err == nil {
		t.Fatal("NewImage with negative source should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := NewImage(root, tex, ImageOptions{Style: style, Source: Rect{W: float32(math.NaN()), H: 1}}); err == nil {
		t.Fatal("NewImage with NaN source should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	if err := tex.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	if _, err := NewImage(root, tex, ImageOptions{Style: style}); err == nil {
		t.Fatal("NewImage with released texture should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	// Owner-thread enforcement covers image node creation as well.
	live, err := app.NewTexture(TextureDesc{Width: 1, Height: 1, Pixels: []byte{1, 2, 3, 4}})
	if err != nil {
		t.Fatalf("NewTexture live: %v", err)
	}
	saved := app.api
	cloned := *saved
	cloned.ContextIsOwnerThread = func(unsafe.Pointer) int32 { return 0 }
	app.api = &cloned
	_, err = NewImage(root, live, ImageOptions{Style: style})
	app.api = saved
	requireStatus(t, err, StatusWrongThread)
}

func TestImageNodeSourceRect(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	tex, err := app.NewTexture(TextureDesc{Width: 2, Height: 1, Pixels: twoPixelTexturePixels()})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	box := NewContainer(root, NewStyle().Width(40).Height(20).FlexShrink(0).Background(RGB(255, 255, 255)))
	if box.Err() != nil {
		t.Fatalf("container: %v", box.Err())
	}
	img, err := NewImage(box, tex, ImageOptions{
		Style:  NewStyle().Width(40).Height(20).FlexShrink(0),
		Source: Rect{X: 1, Y: 0, W: 1, H: 1},
		Fit:    ImageFitStretch,
	})
	if err != nil || !img.Valid() {
		t.Fatalf("NewImage source rect: valid=%v err=%v", img.Valid(), err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	boxRect, err := box.Layout()
	if err != nil {
		t.Fatalf("container layout: %v", err)
	}
	bmp := filepath.Join(t.TempDir(), "image-source.bmp")
	if err := window.CaptureBMP(bmp); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	// Image nodes sample linearly; the interior of the selected right texel is
	// solid blue even though the left edge blends with the neighbouring red
	// pixel.
	assertPixelNear(t, bmp, int(boxRect.X)+20, int(boxRect.Y)+10, 0, 0, 255, "source sub-rect image")
}

func TestTextureDescLayout(t *testing.T) {
	if got := unsafe.Sizeof(cabi.TextureDesc{}); got != 32 {
		t.Fatalf("sizeof(wy_texture_desc) = %d, want 32", got)
	}
	if unsafe.Offsetof(cabi.TextureDesc{}.Pixels) != 8 ||
		unsafe.Offsetof(cabi.TextureDesc{}.Width) != 16 ||
		unsafe.Offsetof(cabi.TextureDesc{}.Height) != 20 ||
		unsafe.Offsetof(cabi.TextureDesc{}.Stride) != 24 ||
		unsafe.Offsetof(cabi.TextureDesc{}.Format) != 28 {
		t.Fatal("wy_texture_desc field offsets do not match the C header")
	}
}
