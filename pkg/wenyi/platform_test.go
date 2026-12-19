// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestLibraryFileNameForPlatforms(t *testing.T) {
	cases := []struct {
		goos string
		want string
	}{
		{"windows", "libwenyi.dll"},
		{"darwin", "libwenyi.dylib"},
		{"ios", "libwenyi.dylib"},
		{"linux", "libwenyi.so"},
		{"android", "libwenyi.so"},
		{"freebsd", "libwenyi.so"},
	}
	for _, tc := range cases {
		if got := libraryFileNameFor(tc.goos); got != tc.want {
			t.Errorf("libraryFileNameFor(%q) = %q, want %q", tc.goos, got, tc.want)
		}
	}
}

func TestParseMapsLibraryDirs(t *testing.T) {
	maps := strings.Join([]string{
		"7a1b2c0000-7a1b2c4000 r--p 00000000 fd:04 12345 /data/app/~~AbC/org.wenyi.go-XyZ/lib/x86_64/libSDL3.so",
		"7a1b2c4000-7a1b2c8000 r-xp 00000000 fd:04 12346 /data/app/~~AbC/org.wenyi.go-XyZ/lib/x86_64/libwengigo.so",
		"7a1b2c8000-7a1b2cc000 r--p 00000000 fd:04 12347 /system/lib64/libc.so",
		"7a1b2cc000-7a1b2d0000 rw-p 00000000 00:00 0 [anon:libc_malloc]",
		"7a1b2d0000-7a1b2d4000 r--p 00000000 fd:04 12348 /data/app/org.wenyi.go/base.apk",
		"7a1b2d4000-7a1b2d8000 r-xp 00000000 fd:04 12349 /data/app/org.wenyi.go/lib/x86_64/libold.so (deleted)",
		"7a1b2d8000-7a1b2dc000 r--p 00000000 fd:04 12350 /data/app/org.wenyi.go/lib/x86_64/libagain.so",
	}, "\n")
	got := parseMapsLibraryDirs(maps)
	want := []string{
		"/data/app/~~AbC/org.wenyi.go-XyZ/lib/x86_64",
		"/system/lib64",
		"/data/app/org.wenyi.go/lib/x86_64",
	}
	if len(got) != len(want) {
		t.Fatalf("parseMapsLibraryDirs = %q, want %q", got, want)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("parseMapsLibraryDirs[%d] = %q, want %q (all=%q)", i, got[i], want[i], got)
		}
	}
	if got := parseMapsLibraryDirs(""); len(got) != 0 {
		t.Fatalf("empty maps dirs = %q", got)
	}
}

func TestResolveLibraryPathForAndroid(t *testing.T) {
	dir := t.TempDir()
	lib := filepath.Join(dir, "libwenyi.so")
	if err := os.WriteFile(lib, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	noEnv := func(string) string { return "" }

	t.Run("android mapped native library dir", func(t *testing.T) {
		got, err := resolveLibraryPath("android", "", noEnv, "", "", []string{dir})
		if err != nil {
			t.Fatalf("resolveLibraryPath(android): %v", err)
		}
		want, _ := filepath.Abs(lib)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("explicit override", func(t *testing.T) {
		got, err := resolveLibraryPath("android", lib, noEnv, "", "", nil)
		if err != nil {
			t.Fatalf("resolveLibraryPath override: %v", err)
		}
		want, _ := filepath.Abs(lib)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("env exclusive", func(t *testing.T) {
		env := func(key string) string {
			if key == "WENYI_LIBRARY" {
				return lib
			}
			return ""
		}
		got, err := resolveLibraryPath("android", "", env, "", "", nil)
		if err != nil {
			t.Fatalf("resolveLibraryPath env: %v", err)
		}
		want, _ := filepath.Abs(lib)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})

	t.Run("missing reports structured error and so name", func(t *testing.T) {
		_, err := resolveLibraryPath("android", "", noEnv, "", "", []string{t.TempDir()})
		if err == nil {
			t.Fatal("expected missing library error")
		}
		var structured *Error
		if !errors.As(err, &structured) {
			t.Fatalf("error is not structured: %T %v", err, err)
		}
		if structured.Status != StatusNotFound {
			t.Fatalf("status = %s, want %s", structured.Status.Name(), StatusNotFound.Name())
		}
		if !strings.Contains(err.Error(), "libwenyi.so") || strings.Contains(err.Error(), "libwenyi.dll") {
			t.Fatalf("error should name libwenyi.so on android: %v", err)
		}
	})

	t.Run("WENYI_ROOT before android dirs", func(t *testing.T) {
		root := t.TempDir()
		shared := filepath.Join(root, "build", "shared")
		if err := os.MkdirAll(shared, 0o755); err != nil {
			t.Fatal(err)
		}
		rootLib := filepath.Join(shared, "libwenyi.so")
		if err := os.WriteFile(rootLib, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		env := func(key string) string {
			if key == "WENYI_ROOT" {
				return root
			}
			return ""
		}
		got, err := resolveLibraryPath("android", "", env, "", "", []string{dir})
		if err != nil {
			t.Fatalf("resolveLibraryPath root: %v", err)
		}
		want, _ := filepath.Abs(rootLib)
		if got != want {
			t.Fatalf("got %q, want %q", got, want)
		}
	})
}

func TestLoadMissingLibraryStructuredError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "libwenyi.so")
	err := Load(missing)
	if err == nil {
		t.Fatal("expected missing library error")
	}
	var structured *Error
	if !errors.As(err, &structured) {
		t.Fatalf("Load error is not structured: %T %v", err, err)
	}
	if structured.Status != StatusNotFound {
		t.Fatalf("status = %s, want %s", structured.Status.Name(), StatusNotFound.Name())
	}
}

func TestPlatformInfoAndMobileHooks(t *testing.T) {
	app := newHeadlessTestApp(t)
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.PlatformID != "headless" {
		t.Fatalf("headless PlatformID = %q, want headless", info.PlatformID)
	}
	if info.BackendID == "" || info.BackendID == "auto" {
		t.Fatalf("headless BackendID = %q", info.BackendID)
	}
	if info.Renderer != RendererSoftware {
		t.Fatalf("Renderer = %v, want software", info.Renderer)
	}
	if info.PixelWidth <= 0 || info.PixelHeight <= 0 {
		t.Fatalf("pixel size = %dx%d", info.PixelWidth, info.PixelHeight)
	}
	if info.Driver == "" || info.Adapter == "" {
		t.Fatalf("missing driver/adapter: %+v", info)
	}

	win := newHeadlessTestWindow(t, app)
	if _, err := win.Metrics(); err == nil {
		t.Fatal("headless Window.Metrics should be unsupported")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	if err := win.SetFullscreen(true); err == nil {
		t.Fatal("headless Window.SetFullscreen should be unsupported")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	if err := win.SetIMEArea(Rect{X: 10, Y: 20, W: 120, H: 32}, 6); err != nil {
		t.Fatalf("Window.SetIMEArea valid: %v", err)
	}
	requireStatus(t, win.SetIMEArea(Rect{X: 0, Y: 0, W: -1, H: 10}, 0), StatusInvalidArgument)

	requireStatus(t, win.Close(), StatusOK)
	if _, err := win.Metrics(); err == nil {
		t.Fatal("closed Window.Metrics should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := win.SetIMEArea(Rect{}, 0); err == nil {
		t.Fatal("closed Window.SetIMEArea should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestPlatformSelectionOptionError(t *testing.T) {
	_, err := NewApp(AppOptions{
		Width: 320, Height: 240, Headless: true, Renderer: RendererSoftware,
		PlatformID: "missing-platform-adapter",
	})
	if err == nil {
		t.Fatal("expected missing explicit platform to fail")
	}
	requireStatus(t, err, StatusUnsupported)
}

func TestDecodeTouchGestureAndIMEComposition(t *testing.T) {
	candA := []byte("nihao")
	candB := []byte("你好")
	stringsPtr := []cabi.Str{
		{Len: uint32(len(candA)), Data: &candA[0]},
		{Len: uint32(len(candB)), Data: &candB[0]},
	}
	text := []byte("hello")
	raw := cabi.ComponentEvent{
		EventID:           0x0020,
		EventClass:        EventClassPointer,
		PointerX:          12.5,
		PointerY:          34.5,
		DeltaX:            1,
		DeltaY:            2,
		Pressure:          0.75,
		PointerID:         7,
		PointerType:       cabi.PointerTypeTouch,
		Gesture:           cabi.GesturePinch,
		GestureScale:      1.25,
		SelectionStart:    1,
		SelectionEnd:      4,
		CompositionStart:  2,
		CompositionEnd:    5,
		CandidateCount:    2,
		SelectedCandidate: 1,
		Text:              cabi.Str{Len: uint32(len(text)), Data: &text[0]},
		Strings:           &stringsPtr[0],
		StringCount:       2,
	}
	ev := decodeEvent(&raw)
	if ev.PointerID != 7 || ev.PointerType != PointerTypeTouch || !ev.IsTouch() || ev.IsPen() {
		t.Fatalf("touch decode = id:%d type:%v", ev.PointerID, ev.PointerType)
	}
	if ev.Pressure != 0.75 || ev.Gesture != GesturePinch || ev.GestureScale != 1.25 {
		t.Fatalf("pressure/gesture decode = %+v", ev)
	}
	if ev.CompositionStart != 2 || ev.CompositionEnd != 5 || ev.SelectionStart != 1 || ev.SelectionEnd != 4 {
		t.Fatalf("composition/selection decode = %+v", ev)
	}
	if ev.CandidateCount != 2 || ev.SelectedCandidate != 1 || len(ev.Candidates) != 2 ||
		ev.Candidates[0] != "nihao" || ev.Candidates[1] != "你好" {
		t.Fatalf("candidates decode = %+v", ev)
	}
	if ev.Text != "hello" {
		t.Fatalf("text decode = %q", ev.Text)
	}
	if PointerTypeUnknown.String() != "unknown" || PointerTypeMouse.String() != "mouse" ||
		PointerTypePen.String() != "pen" || GestureKind(0).String() != "pinch" ||
		GestureKind(1).String() != "pan" {
		t.Fatal("unexpected pointer/gesture names")
	}
}
