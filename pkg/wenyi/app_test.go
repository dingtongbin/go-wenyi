// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func newHeadlessTestApp(t *testing.T) *App {
	t.Helper()
	app, err := NewApp(AppOptions{Width: 800, Height: 600, Headless: true, Renderer: RendererSoftware})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newHeadlessTestWindow(t *testing.T, app *App) *Window {
	t.Helper()
	window, err := app.NewWindow(WindowOptions{Title: "test", Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = window.Close() })
	return window
}

func TestAppHeadlessWindowLifecycle(t *testing.T) {
	app := newHeadlessTestApp(t)
	if !app.Headless() {
		t.Fatal("app should be headless")
	}
	app.RequestFrame()
	window := newHeadlessTestWindow(t, app)
	if !window.Headless() {
		t.Fatal("window should be headless")
	}
	root := window.Root()
	if root == nil || !root.Valid() {
		t.Fatalf("root invalid: %v", root.Err())
	}
	if err := root.SetDebugName("root"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	text := NewText(root, "hello", NewStyle().Width(200).Height(40), NewTextStyle().Size(18).Color(RGB(10, 20, 30)))
	if text.Err() != nil || !text.Valid() {
		t.Fatalf("NewText: valid=%v err=%v", text.Valid(), text.Err())
	}
	if err := text.SetDebugName("greeting"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := window.SetTitle("headless title"); err != nil {
		t.Fatalf("SetTitle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit(true): %v", err)
	}
	if passes := window.LayoutPasses(); passes == 0 {
		t.Fatal("LayoutPasses = 0 after commit")
	}
	rect, err := text.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	if rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("unexpected text layout: %+v", rect)
	}

	dir := t.TempDir()
	bmpPath := filepath.Join(dir, "capture.bmp")
	if err := window.CaptureBMP(bmpPath); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	data, err := os.ReadFile(bmpPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(data) < 54 || data[0] != 'B' || data[1] != 'M' {
		t.Fatalf("capture is not a BMP: len=%d header=%q", len(data), data[:2])
	}
	width := int32(binary.LittleEndian.Uint32(data[18:22]))
	height := int32(binary.LittleEndian.Uint32(data[22:26]))
	if width != 800 || height != -600 && height != 600 {
		t.Fatalf("BMP dimensions = %dx%d, want 800x600", width, height)
	}
	if len(data) < 800*600*3 {
		t.Fatalf("BMP payload too small: %d bytes", len(data))
	}

	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	if !json.Valid([]byte(tree)) {
		t.Fatalf("tree dump is not valid JSON: %s", tree[:min(200, len(tree))])
	}
	if !bytes.Contains([]byte(tree), []byte("greeting")) || !bytes.Contains([]byte(tree), []byte("hello")) {
		t.Fatalf("tree dump missing expected node/text: %s", tree)
	}

	window.RequestFrame()
	if err := window.Present(); err != nil {
		// Headless present may be unsupported on some backends; it must not panic.
		t.Logf("headless Present returned: %v", err)
	}

	// Run loop drives OnFrame exactly MaxFrames times and commits each frame.
	frames := 0
	var lastDT float64
	if err := window.Run(RunOptions{
		MaxFrames: 3,
		OnFrame: func(dt float64) {
			frames++
			lastDT = dt
		},
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if frames != 3 {
		t.Fatalf("OnFrame called %d times, want 3", frames)
	}
	if lastDT < 0 {
		t.Fatalf("negative dt: %v", lastDT)
	}

	// Close invalidates elements and the window; repeated closes are safe.
	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if err := window.Close(); err != nil {
		t.Fatalf("second Window.Close: %v", err)
	}
	if text.Valid() {
		t.Fatal("element should be invalid after window close")
	}
	if _, err := text.Layout(); err == nil {
		t.Fatal("Layout after window close should fail")
	}
	if err := window.Commit(true); err == nil {
		t.Fatal("Commit after window close should fail")
	}
	if _, err := window.DumpTree(); err == nil {
		t.Fatal("DumpTree after window close should fail")
	}
	if err := window.Run(RunOptions{MaxFrames: 1}); err == nil {
		t.Fatal("Run after window close should fail")
	}
	// A new headless window is still possible after closing a previous one.
	window2 := newHeadlessTestWindow(t, app)
	if !window2.Root().Valid() {
		t.Fatal("new window root should be valid")
	}

	app.Close()
	app.Close()
	if app.Context() != nil {
		t.Fatal("Context should be nil after Close")
	}
	if _, err := app.NewWindow(WindowOptions{}); err == nil {
		t.Fatal("NewWindow after App.Close should fail")
	}
	app.RequestFrame()
}

func TestAppRunMaxSecondsAndInvalidOptions(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	frames := 0
	if err := window.Run(RunOptions{
		MaxSeconds: 0.05,
		OnFrame:    func(dt float64) { frames++ },
	}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if frames < 2 {
		t.Fatalf("expected several frames within MaxSeconds, got %d", frames)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree, err := window.DumpTree()
	if err != nil || len(tree) == 0 {
		t.Fatalf("DumpTree: len=%d err=%v", len(tree), err)
	}
}

func TestErrorHandlingAndStatus(t *testing.T) {
	app, err := NewApp(AppOptions{Width: 320, Height: 240, Headless: true, Renderer: RendererSoftware, LibraryPath: filepath.Join(t.TempDir(), "nope.dll")})
	if err == nil || app != nil {
		t.Fatalf("NewApp with missing library should fail: app=%v err=%v", app, err)
	}
	app = newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	// Invalid handle operation returns a structured *Error with operation/status.
	stale := NewButton(root, "x", Style{}, TextStyle{})
	_ = stale.Destroy()
	err = stale.SetLabel("y")
	if err == nil {
		t.Fatal("expected error for destroyed element")
	}
	var structured *Error
	if !errors.As(err, &structured) {
		t.Fatalf("error is not *wenyi.Error: %T %v", err, err)
	}
	if structured.Op == "" || structured.Status == StatusOK {
		t.Fatalf("incomplete structured error: %+v", structured)
	}
	if got := structured.Status.Name(); got == "" {
		t.Fatal("empty status name")
	}
	// Invalid construction (nil parent) returns a non-nil element carrying the error.
	orphan := NewButton(nil, "x", Style{}, TextStyle{})
	if orphan == nil {
		t.Fatal("constructor must return non-nil element")
	}
	if orphan.Valid() || orphan.Err() == nil {
		t.Fatalf("orphan button valid=%v err=%v", orphan.Valid(), orphan.Err())
	}
	if orphan.Handle() != 0 {
		t.Fatalf("orphan handle = %d", orphan.Handle())
	}
	// Invalid property values surface a structured C error with context message.
	bad := NewRange(root, 1, 0, 10, 1, NewStyle().Width(100))
	if bad.Err() != nil {
		t.Fatalf("NewRange: %v", bad.Err())
	}
	err = bad.SetStep(-2)
	if err == nil {
		t.Fatal("expected negative step error")
	}
	if !errors.As(err, &structured) || structured.Message == "" {
		t.Fatalf("expected context error message, got %v (%+v)", err, err)
	}
}

func TestFonts(t *testing.T) {
	app := newHeadlessTestApp(t)
	_ = app.DefaultFont()
	if _, err := app.LoadFontFile(filepath.Join(t.TempDir(), "missing.ttf")); err == nil {
		t.Fatal("expected error for missing font")
	}
	badFont := filepath.Join(t.TempDir(), "bad.ttf")
	if err := os.WriteFile(badFont, []byte("not a font"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := app.LoadFontFile(badFont); err == nil {
		t.Fatal("expected error for invalid font data")
	}
	candidates := []string{
		`C:\Windows\Fonts\segoeui.ttf`,
		`C:\Windows\Fonts\arial.ttf`,
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	}
	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			font, err := app.LoadFontFile(candidate)
			if err != nil {
				t.Fatalf("LoadFontFile(%s): %v", candidate, err)
			}
			if font == 0 {
				t.Fatalf("LoadFontFile(%s) returned zero font", candidate)
			}
			window := newHeadlessTestWindow(t, app)
			text := NewText(window.Root(), "font", NewStyle().Width(120).Height(30), NewTextStyle().Font(font).Size(16))
			if text.Err() != nil {
				t.Fatalf("text with loaded font: %v", text.Err())
			}
			if err := window.Commit(true); err != nil {
				t.Fatalf("commit with font: %v", err)
			}
			tree, err := window.DumpTree()
			if err != nil || !bytes.Contains([]byte(tree), []byte("font")) {
				t.Fatalf("tree with font: err=%v", err)
			}
			return
		}
	}
	t.Skip("no system font available for LoadFontFile check")
}

func loadTestFontBytes(t *testing.T) []byte {
	t.Helper()
	candidates := []string{
		filepath.Join("..", "..", "..", "wenyi", "assets", "fonts", "Inter-Regular.ttf"),
		filepath.Join("assets", "fonts", "Inter-Regular.ttf"),
		`C:\Windows\Fonts\segoeui.ttf`,
		`C:\Windows\Fonts\arial.ttf`,
		"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf",
	}
	if root := os.Getenv("WENYI_ROOT"); root != "" {
		candidates = append([]string{filepath.Join(root, "assets", "fonts", "Inter-Regular.ttf")}, candidates...)
	}
	if library := os.Getenv("WENYI_LIBRARY"); library != "" {
		root := filepath.Dir(filepath.Dir(filepath.Dir(library)))
		candidates = append([]string{filepath.Join(root, "assets", "fonts", "Inter-Regular.ttf")}, candidates...)
	}
	for _, candidate := range candidates {
		data, err := os.ReadFile(candidate)
		if err == nil && len(data) != 0 {
			return data
		}
	}
	t.Skip("no TTF/OTF font available for LoadFontBytes check")
	return nil
}

func TestLoadFontBytes(t *testing.T) {
	data := loadTestFontBytes(t)
	app := newHeadlessTestApp(t)

	for _, tc := range []struct {
		name string
		data []byte
	}{
		{"nil", nil},
		{"empty", []byte{}},
	} {
		if _, err := app.LoadFontBytes(tc.data); err == nil {
			t.Fatalf("LoadFontBytes(%s) should fail", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidArgument, "App.LoadFontBytes")
		}
	}
	if _, err := app.LoadFontBytes([]byte("not a font")); err == nil {
		t.Fatal("LoadFontBytes(invalid) should fail")
	} else {
		structured := requireErrorStatusOp(t, err, StatusInvalidArgument, "App.LoadFontBytes")
		if structured.Message == "" {
			t.Fatal("invalid font error should include the native context message")
		}
	}

	// The core copies font data during the call, so mutating the Go slice
	// afterwards must not affect the loaded face.
	buf := append([]byte(nil), data...)
	font, err := app.LoadFontBytes(buf)
	if err != nil {
		t.Fatalf("LoadFontBytes(valid): %v", err)
	}
	if font == 0 {
		t.Fatal("LoadFontBytes(valid) returned zero font")
	}
	for i := range buf {
		buf[i] = 0
	}

	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "embedded font", NewStyle().Width(220).Height(40), NewTextStyle().Size(16))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if err := text.SetTextStyle(NewTextStyle().Font(font).Size(18)); err != nil {
		t.Fatalf("SetTextStyle with loaded font: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("commit with loaded font: %v", err)
	}
	tree, err := window.DumpTree()
	if err != nil || !bytes.Contains([]byte(tree), []byte("embedded font")) {
		t.Fatalf("tree with loaded font: err=%v", err)
	}

	// Off-owner-thread calls fail before touching native resources.
	wrongThread := make(chan error, 1)
	go func() {
		_, err := app.LoadFontBytes(data)
		wrongThread <- err
	}()
	requireErrorStatusOp(t, <-wrongThread, StatusWrongThread, "App.LoadFontBytes")

	app.Close()
	if _, err := app.LoadFontBytes(data); err == nil {
		t.Fatal("LoadFontBytes after App.Close should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.LoadFontBytes")
	}
}

func TestStyleAndStateStyleErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	button := NewButton(root, "styled", NewStyle().Width(140).Height(40), NewTextStyle().Size(14))
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := button.SetStyle(NewStyle().Width(160).Height(44).Background(RGB(240, 240, 240))); err != nil {
		t.Fatalf("SetStyle: %v", err)
	}
	if err := button.ApplyStyle(); err != nil {
		t.Fatalf("ApplyStyle: %v", err)
	}
	if err := button.SetStateStyle(StateHover, NewStyle().Background(RGB(220, 220, 220))); err != nil {
		t.Fatalf("SetStateStyle hover: %v", err)
	}
	if err := button.SetPressedStyle(NewStyle().Background(RGB(200, 200, 200))); err != nil {
		t.Fatalf("SetPressedStyle: %v", err)
	}
	if err := button.SetFocusStyle(NewStyle().Border(1, RGB(0, 0, 0))); err != nil {
		t.Fatalf("SetFocusStyle: %v", err)
	}
	if err := button.SetDisabledStyle(NewStyle().Background(RGB(230, 230, 230))); err != nil {
		t.Fatalf("SetDisabledStyle: %v", err)
	}
	if err := button.ClearStateStyle(StateHover); err != nil {
		t.Fatalf("ClearStateStyle: %v", err)
	}
	if err := button.SetTextStyle(NewTextStyle().Size(15).Color(RGB(20, 20, 20))); err != nil {
		t.Fatalf("SetTextStyle: %v", err)
	}
	if err := button.SetVisible(false); err != nil {
		t.Fatalf("SetVisible: %v", err)
	}
	if button.Visible() {
		t.Fatal("Visible should be false")
	}
	if err := button.SetVisible(true); err != nil {
		t.Fatalf("SetVisible true: %v", err)
	}
	if !button.Visible() {
		t.Fatal("Visible should be true")
	}
	if err := button.SetEnabled(false); err != nil {
		t.Fatalf("SetEnabled: %v", err)
	}
	if button.Enabled() {
		t.Fatal("Enabled should be false")
	}
	if err := button.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled true: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := button.Layout()
	if err != nil || rect.W != 160 || rect.H != 44 {
		t.Fatalf("layout after style = %+v err=%v", rect, err)
	}
}
