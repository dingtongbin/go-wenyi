// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/binary"
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

type imageDiffDocument struct {
	Schema            string  `json:"schema"`
	Kind              string  `json:"kind"`
	Source            string  `json:"source"`
	Available         bool    `json:"available"`
	UnavailableReason string  `json:"unavailable_reason"`
	Width             *uint32 `json:"width"`
	Height            *uint32 `json:"height"`
	Tolerance         uint32  `json:"tolerance"`
	Equal             bool    `json:"equal"`
	MaxError          uint32  `json:"max_error"`
	MeanError         float64 `json:"mean_error"`
	DiffPixels        uint64  `json:"diff_pixels"`
	LargeErrorPixels  uint64  `json:"large_error_pixels"`
	Differences       []struct {
		X               uint32   `json:"x"`
		Y               uint32   `json:"y"`
		Before          [4]uint8 `json:"before"`
		After           [4]uint8 `json:"after"`
		MaxChannelError uint32   `json:"max_channel_error"`
	} `json:"differences"`
	Truncated bool `json:"truncated"`
}

func decodeImageDiff(t *testing.T, doc string) imageDiffDocument {
	t.Helper()
	requireValidJSON(t, "image diff", doc)
	var parsed imageDiffDocument
	if err := json.Unmarshal([]byte(doc), &parsed); err != nil {
		t.Fatalf("unmarshal image diff: %v", err)
	}
	return parsed
}

func capturedRGBAAt(pixels []byte, stride, x, y int) Color {
	offset := y*stride + x*4
	return Color{R: pixels[offset], G: pixels[offset+1], B: pixels[offset+2], A: pixels[offset+3]}
}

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

func TestCaptureImageDataBMPDiffAndClose(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	boxColor := RGB(200, 40, 10)
	box := NewContainer(root, NewStyle().Width(120).Height(80).FlexShrink(0).Background(boxColor))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := box.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}

	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("Window.CaptureImage: %v", err)
	}
	t.Cleanup(func() { _ = img.Close() })
	if !img.Valid() {
		t.Fatal("captured image is not valid")
	}
	if img.Width() != 800 || img.Height() != 600 {
		t.Fatalf("captured size = %dx%d, want 800x600", img.Width(), img.Height())
	}
	if img.Stride() < img.Width()*4 {
		t.Fatalf("captured stride = %d, want >= %d", img.Stride(), img.Width()*4)
	}

	pixels, width, height, stride := img.Data()
	if width != 800 || height != 600 || stride != img.Stride() || len(pixels) != stride*height {
		t.Fatalf("Data() = len %d, %dx%d stride %d", len(pixels), width, height, stride)
	}
	if stride < width*4 {
		t.Fatalf("Data stride = %d, want >= %d", stride, width*4)
	}
	sx, sy := int(rect.X)+6, int(rect.Y)+6
	if got := capturedRGBAAt(pixels, stride, sx, sy); got != boxColor {
		t.Fatalf("captured pixel (%d,%d) = %+v, want %+v", sx, sy, got, boxColor)
	}
	// Mutating the Go copy must not modify the native capture.
	offset := sy*stride + sx*4
	pixels[offset] ^= 0x5a
	again, aw, ah, astride := img.Data()
	if aw != width || ah != height || astride != stride {
		t.Fatalf("second Data() = %dx%d stride %d", aw, ah, astride)
	}
	if again[offset] == pixels[offset] {
		t.Fatal("Data() returned memory aliased to the native image")
	}
	if got := capturedRGBAAt(again, stride, sx, sy); got != boxColor {
		t.Fatalf("second Data() pixel = %+v, want %+v", got, boxColor)
	}
	keep := append([]byte(nil), again...)

	bmpPath := filepath.Join(t.TempDir(), "capture.bmp")
	if err := img.SaveBMP(bmpPath); err != nil {
		t.Fatalf("SaveBMP: %v", err)
	}
	bmp, err := os.ReadFile(bmpPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(bmp) < 54 || bmp[0] != 'B' || bmp[1] != 'M' {
		t.Fatalf("SaveBMP produced invalid BMP header")
	}
	bmpOffset := int(binary.LittleEndian.Uint32(bmp[10:14]))
	bmpWidth := int(binary.LittleEndian.Uint32(bmp[18:22]))
	bmpHeight := int(binary.LittleEndian.Uint32(bmp[22:26]))
	bmpBPP := int(binary.LittleEndian.Uint16(bmp[28:30]))
	if bmpWidth != width || bmpHeight != height || bmpBPP != 32 {
		t.Fatalf("BMP header = %dx%d %dbpp, want %dx%d 32bpp", bmpWidth, bmpHeight, bmpBPP, width, height)
	}
	row := height - 1 - sy
	bmpPixel := bmpOffset + row*bmpWidth*4 + sx*4
	if bmp[bmpPixel+2] != boxColor.R || bmp[bmpPixel+1] != boxColor.G ||
		bmp[bmpPixel] != boxColor.B || bmp[bmpPixel+3] != boxColor.A {
		t.Fatalf("BMP pixel = BGRA(%d,%d,%d,%d), want %+v",
			bmp[bmpPixel], bmp[bmpPixel+1], bmp[bmpPixel+2], bmp[bmpPixel+3], boxColor)
	}

	requireErrorStatusOp(t, img.SaveBMP(""), StatusInvalidArgument, "CapturedImage.SaveBMP")
	requireErrorStatusOp(t, img.SaveBMP("bad\x00name.bmp"), StatusInvalidArgument, "CapturedImage.SaveBMP")
	requireErrorStatusOp(t, img.SaveBMP(filepath.Join(t.TempDir(), "missing", "capture.bmp")), StatusIO, "CapturedImage.SaveBMP")

	appImg, err := app.CaptureImage()
	if err != nil {
		t.Fatalf("App.CaptureImage: %v", err)
	}
	t.Cleanup(func() { _ = appImg.Close() })
	diff, err := DiffImages(img, appImg, 0)
	if err != nil {
		t.Fatalf("DiffImages equal: %v", err)
	}
	equalDoc := decodeImageDiff(t, diff)
	if equalDoc.Schema != "wenyi.image.diff" || equalDoc.Kind != "image" || equalDoc.Source != "memory" ||
		!equalDoc.Available || equalDoc.Width == nil || *equalDoc.Width != 800 ||
		equalDoc.Height == nil || *equalDoc.Height != 600 ||
		equalDoc.Tolerance != 0 || !equalDoc.Equal || equalDoc.MaxError != 0 ||
		equalDoc.DiffPixels != 0 || equalDoc.LargeErrorPixels != 0 {
		t.Fatalf("unexpected equal image diff: %+v", equalDoc)
	}
	selfDiff, err := DiffImages(img, img, 0)
	if err != nil {
		t.Fatalf("DiffImages self: %v", err)
	}
	if selfDoc := decodeImageDiff(t, selfDiff); !selfDoc.Equal || selfDoc.DiffPixels != 0 {
		t.Fatalf("unexpected self image diff: %+v", selfDoc)
	}

	changedColor := RGB(210, 40, 10)
	if err := box.SetStyle(NewStyle().Width(120).Height(80).FlexShrink(0).Background(changedColor)); err != nil {
		t.Fatalf("SetStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit changed: %v", err)
	}
	afterImg, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("Window.CaptureImage after change: %v", err)
	}
	t.Cleanup(func() { _ = afterImg.Close() })
	changedDiff, err := DiffImages(img, afterImg, 0)
	if err != nil {
		t.Fatalf("DiffImages changed: %v", err)
	}
	changedDoc := decodeImageDiff(t, changedDiff)
	if !changedDoc.Available || changedDoc.Equal || changedDoc.DiffPixels == 0 ||
		changedDoc.LargeErrorPixels != changedDoc.DiffPixels || changedDoc.MaxError < 10 ||
		len(changedDoc.Differences) == 0 {
		t.Fatalf("unexpected changed image diff: %+v", changedDoc)
	}
	tolerantDiff, err := DiffImages(img, afterImg, 255)
	if err != nil {
		t.Fatalf("DiffImages tolerant: %v", err)
	}
	tolerantDoc := decodeImageDiff(t, tolerantDiff)
	if !tolerantDoc.Available || tolerantDoc.Tolerance != 255 || tolerantDoc.DiffPixels == 0 ||
		tolerantDoc.LargeErrorPixels != 0 || tolerantDoc.Equal {
		t.Fatalf("unexpected tolerant image diff: %+v", tolerantDoc)
	}

	otherApp, err := NewApp(AppOptions{Width: 64, Height: 48, Headless: true, Renderer: RendererSoftware})
	if err != nil {
		t.Fatalf("NewApp small: %v", err)
	}
	t.Cleanup(otherApp.Close)
	otherWin := newHeadlessTestWindow(t, otherApp)
	if err := otherWin.Commit(true); err != nil {
		t.Fatalf("Commit other: %v", err)
	}
	otherImg, err := otherWin.CaptureImage()
	if err != nil {
		t.Fatalf("other CaptureImage: %v", err)
	}
	t.Cleanup(func() { _ = otherImg.Close() })
	mismatch, err := DiffImages(img, otherImg, 0)
	if err != nil {
		t.Fatalf("DiffImages mismatch: %v", err)
	}
	mismatchDoc := decodeImageDiff(t, mismatch)
	if mismatchDoc.Available || mismatchDoc.UnavailableReason != "size-mismatch" ||
		mismatchDoc.Equal || mismatchDoc.Width != nil || mismatchDoc.Height != nil {
		t.Fatalf("unexpected size mismatch diff: %+v", mismatchDoc)
	}

	requireErrorStatusOp(t, func() error {
		_, err := DiffImages(nil, img, 0)
		return err
	}(), StatusInvalidArgument, "DiffImages")
	requireErrorStatusOp(t, func() error {
		_, err := DiffImages(img, nil, 0)
		return err
	}(), StatusInvalidArgument, "DiffImages")

	if err := img.Close(); err != nil {
		t.Fatalf("CapturedImage.Close: %v", err)
	}
	if err := img.Close(); err != nil {
		t.Fatalf("CapturedImage.Close second: %v", err)
	}
	if img.Valid() || img.Width() != 0 || img.Height() != 0 || img.Stride() != 0 {
		t.Fatalf("closed image metadata = valid %v %dx%d stride %d", img.Valid(), img.Width(), img.Height(), img.Stride())
	}
	if p, w, h, s := img.Data(); p != nil || w != 0 || h != 0 || s != 0 {
		t.Fatalf("closed Data() = len %d %dx%d stride %d", len(p), w, h, s)
	}
	requireErrorStatusOp(t, img.SaveBMP(bmpPath), StatusInvalidHandle, "CapturedImage.SaveBMP")
	requireErrorStatusOp(t, func() error {
		_, err := DiffImages(img, appImg, 0)
		return err
	}(), StatusInvalidArgument, "DiffImages")
	if got := capturedRGBAAt(keep, stride, sx, sy); got != boxColor {
		t.Fatalf("previously returned pixels changed after Close: %+v", got)
	}
	if !appImg.Valid() {
		t.Fatal("closing one captured image invalidated another")
	}
}

func TestCaptureImageInvalidHandlesAndThread(t *testing.T) {
	var nilImg *CapturedImage
	if nilImg.Valid() || nilImg.Width() != 0 || nilImg.Height() != 0 || nilImg.Stride() != 0 {
		t.Fatal("nil image reported metadata")
	}
	if p, w, h, s := nilImg.Data(); p != nil || w != 0 || h != 0 || s != 0 {
		t.Fatalf("nil Data() = len %d %dx%d stride %d", len(p), w, h, s)
	}
	if err := nilImg.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
	requireErrorStatusOp(t, nilImg.SaveBMP("out.bmp"), StatusInvalidHandle, "CapturedImage.SaveBMP")
	requireErrorStatusOp(t, func() error {
		_, err := DiffImages(nil, nil, 0)
		return err
	}(), StatusInvalidArgument, "DiffImages")

	var nilApp *App
	if _, err := nilApp.CaptureImage(); err == nil {
		t.Fatal("nil App.CaptureImage succeeded")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.CaptureImage")
	}
	var nilWin *Window
	if _, err := nilWin.CaptureImage(); err == nil {
		t.Fatal("nil Window.CaptureImage succeeded")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.CaptureImage")
	}

	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)

	results := make(chan error, 2)
	go func() {
		_, err := win.CaptureImage()
		results <- err
	}()
	requireErrorStatusOp(t, <-results, StatusWrongThread, "Window.CaptureImage")
	go func() {
		_, err := app.CaptureImage()
		results <- err
	}()
	requireErrorStatusOp(t, <-results, StatusWrongThread, "App.CaptureImage")

	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := win.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if _, err := win.CaptureImage(); err == nil {
		t.Fatal("closed Window.CaptureImage succeeded")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.CaptureImage")
	}

	img, err := app.CaptureImage()
	if err != nil {
		t.Fatalf("App.CaptureImage: %v", err)
	}
	if !img.Valid() {
		t.Fatal("app capture is not valid")
	}
	app.Close()
	if _, err := app.CaptureImage(); err == nil {
		t.Fatal("closed App.CaptureImage succeeded")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.CaptureImage")
	}
	// A captured image owns its own native wy_image and stays safe to inspect,
	// save and release after the originating App closes.
	if !img.Valid() || img.Width() != 800 || img.Height() != 600 {
		t.Fatalf("image after App.Close = valid %v %dx%d", img.Valid(), img.Width(), img.Height())
	}
	if data, w, h, stride := img.Data(); len(data) != stride*h || w != 800 || h != 600 {
		t.Fatalf("image Data after App.Close = len %d %dx%d stride %d", len(data), w, h, stride)
	}
	savePath := filepath.Join(t.TempDir(), "after-app-close.bmp")
	if err := img.SaveBMP(savePath); err != nil {
		t.Fatalf("SaveBMP after App.Close: %v", err)
	}
	if err := img.Close(); err != nil {
		t.Fatalf("Close after App.Close: %v", err)
	}
	if err := img.Close(); err != nil {
		t.Fatalf("second Close after App.Close: %v", err)
	}
}

func TestFakeWindowCaptureAndExtendedTreeDump(t *testing.T) {
	resetFakeControlState()
	app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 160, Height: 120})
	win := newFakeControlWindow(t, app, WindowOptions{Title: "capture", Width: 160, Height: 120})
	root := win.Root()
	text := NewText(root, "native", NewStyle().Width(80).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if err := text.SetDebugName("native.label"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	img, err := win.CaptureImage()
	if err != nil {
		t.Fatalf("Window.CaptureImage native: %v", err)
	}
	defer img.Close()
	if !img.Valid() || img.Width() != 160 || img.Height() != 120 {
		t.Fatalf("native capture = valid %v %dx%d", img.Valid(), img.Width(), img.Height())
	}
	pixels, width, height, stride := img.Data()
	if width != 160 || height != 120 || len(pixels) != stride*height {
		t.Fatalf("native capture Data = len %d %dx%d stride %d", len(pixels), width, height, stride)
	}
	if err := img.SaveBMP(filepath.Join(t.TempDir(), "native.bmp")); err != nil {
		t.Fatalf("native SaveBMP: %v", err)
	}
	tree, err := win.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty, DebugName: "native.label"})
	if err != nil {
		t.Fatalf("Window.DumpTreeEx native: %v", err)
	}
	requireValidJSON(t, "native extended tree dump", tree)
	if !json.Valid([]byte(tree)) || len(tree) == 0 || !containsAll(tree, "native.label", "\n  \"root\":") {
		t.Fatalf("unexpected native extended tree dump: %s", tree)
	}
	if TreeDumpPretty != 1 || TreeDumpSummary != 2 ||
		NodeKindBox != 0 || NodeKindText != 1 || NodeKindCanvas != 2 || NodeKindImage != 3 || NodeKindView3D != 4 {
		t.Fatal("tree dump constants do not mirror wenyi_diagnostics.h/wenyi.h")
	}
	if cabi.SizeofTreeDumpDesc != 48 || cabi.TreeDumpDescMinSize != 48 {
		t.Fatalf("wy_tree_dump_desc size = %d min = %d", cabi.SizeofTreeDumpDesc, cabi.TreeDumpDescMinSize)
	}
}
