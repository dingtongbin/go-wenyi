// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

const (
	testSystemThemePlatformID           = "go-wenyi-system-theme-test"
	fakeCapabilitySystemTheme    uint32 = 1 << 18
	fakeSystemThemePlatformBytes        = 408
)

type fakeSystemThemeState struct {
	mu    sync.Mutex
	theme SystemTheme
	calls int
	fail  bool
}

type fakeSystemThemeEvent struct {
	StructSize uint32
	Type       int32
	Timestamp  float64
}

var (
	fakeSystemTheme             fakeSystemThemeState
	fakeSystemThemeRegisterOnce sync.Once
	fakeSystemThemeRegisterErr  error
	fakeSystemThemeCallbacks    []uintptr
)

func resetFakeSystemThemeState() {
	fakeSystemTheme.mu.Lock()
	defer fakeSystemTheme.mu.Unlock()
	fakeSystemTheme.theme = SystemTheme{
		ColorScheme: ColorSchemeDark,
		Flags: SystemThemeHighContrast | SystemThemeReducedMotion |
			SystemThemeSystemColors,
		Accent:     RGB(10, 20, 30),
		Background: RGBA(1, 2, 3, 4),
		Surface:    RGB(40, 50, 60),
		Text:       RGB(240, 241, 242),
	}
	fakeSystemTheme.calls = 0
	fakeSystemTheme.fail = false
}

func fakeSystemThemeGet(_ uintptr, out *cabi.SystemTheme) int {
	fakeSystemTheme.mu.Lock()
	defer fakeSystemTheme.mu.Unlock()
	fakeSystemTheme.calls++
	if out == nil || fakeSystemTheme.fail {
		return 0
	}
	theme := fakeSystemTheme.theme
	*out = cabi.SystemTheme{
		StructSize:  cabi.SizeofSystemTheme,
		ColorScheme: theme.ColorScheme,
		Flags:       theme.Flags,
		Accent:      theme.Accent.toC(),
		Background:  theme.Background.toC(),
		Surface:     theme.Surface.toC(),
		Text:        theme.Text.toC(),
	}
	return 1
}

func fakeSystemThemePollEvent(_ uintptr, _ uintptr, _ *fakeSystemThemeEvent) int { return 0 }

func registerFakeSystemThemePlatform(t *testing.T) {
	t.Helper()
	fakeSystemThemeRegisterOnce.Do(func() {
		if unsafe.Sizeof(fakePlatformAdapter{}) != fakeSystemThemePlatformBytes {
			fakeSystemThemeRegisterErr = &Error{
				Op:      "wy_register_platform_adapter",
				Status:  StatusInvalidState,
				Message: "fakePlatformAdapter has unexpected layout",
			}
			return
		}
		api, err := ensureLoaded("")
		if err != nil {
			fakeSystemThemeRegisterErr = err
			return
		}
		registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
		if err != nil {
			fakeSystemThemeRegisterErr = err
			return
		}
		var register func(adapter unsafe.Pointer) int32
		purego.RegisterFunc(&register, registerAddr)

		getTheme := purego.NewCallback(fakeSystemThemeGet)
		pollEvent := purego.NewCallback(fakeSystemThemePollEvent)
		fakeSystemThemeCallbacks = append(fakeSystemThemeCallbacks, getTheme, pollEvent)

		idPtr, idBuf := cstr(testSystemThemePlatformID)
		adapter := fakePlatformAdapter{
			StructSize:     uint32(unsafe.Sizeof(fakePlatformAdapter{})),
			ABIVersion:     api.Version(),
			ID:             idPtr,
			Capabilities:   fakeCapabilitySystemTheme,
			PollEvent:      pollEvent,
			GetSystemTheme: getTheme,
		}
		status := register(unsafe.Pointer(&adapter))
		runtime.KeepAlive(&adapter)
		runtime.KeepAlive(idBuf)
		if status != cabi.OK {
			fakeSystemThemeRegisterErr = &Error{
				Op:     "wy_register_platform_adapter",
				Status: Status(status),
			}
		}
	})
	if fakeSystemThemeRegisterErr != nil {
		t.Fatalf("register fake system-theme platform: %v", fakeSystemThemeRegisterErr)
	}
}

func newFakeSystemThemeApp(t *testing.T) *App {
	t.Helper()
	registerFakeSystemThemePlatform(t)
	app, err := NewApp(AppOptions{
		Width:      400,
		Height:     300,
		Headless:   true,
		Renderer:   RendererSoftware,
		PlatformID: testSystemThemePlatformID,
	})
	if err != nil {
		t.Fatalf("NewApp(%s): %v", testSystemThemePlatformID, err)
	}
	t.Cleanup(app.Close)
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.PlatformID != testSystemThemePlatformID {
		t.Fatalf("PlatformID = %q, want %q", info.PlatformID, testSystemThemePlatformID)
	}
	return app
}

func TestSystemThemeConstants(t *testing.T) {
	if ColorSchemeUnknown != 0 || ColorSchemeLight != 1 || ColorSchemeDark != 2 {
		t.Fatal("color scheme constants do not mirror wy_color_scheme")
	}
	if SystemThemeHighContrast != 1 || SystemThemeReducedMotion != 2 ||
		SystemThemeSystemColors != 4 {
		t.Fatal("system theme flags do not mirror WY_SYSTEM_THEME_*")
	}
}

func TestSystemThemeHeadlessUnsupportedAndErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	if _, err := app.SystemTheme(); err == nil {
		t.Fatal("headless App.SystemTheme should fail")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.SystemTheme")
	}

	var nilApp *App
	if _, err := nilApp.SystemTheme(); err == nil {
		t.Fatal("nil App.SystemTheme should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.SystemTheme")
	}

	wrongThread := make(chan error, 1)
	go func() {
		_, err := app.SystemTheme()
		wrongThread <- err
	}()
	requireErrorStatusOp(t, <-wrongThread, StatusWrongThread, "App.SystemTheme")

	app.Close()
	if _, err := app.SystemTheme(); err == nil {
		t.Fatal("closed App.SystemTheme should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.SystemTheme")
	}
}

func TestSystemThemeFakeAdapter(t *testing.T) {
	resetFakeSystemThemeState()
	app := newFakeSystemThemeApp(t)

	// PlatformInfo reports the initial wy_system_theme snapshot (unknown until
	// a query or theme event refreshes the context state) and the adapter's
	// system-theme service capability.
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.ServiceCapabilities&ServiceCapSystemTheme == 0 {
		t.Fatalf("ServiceCapabilities = %#x, missing ServiceCapSystemTheme", info.ServiceCapabilities)
	}
	if info.SystemTheme.ColorScheme != ColorSchemeUnknown || info.SystemTheme.Flags != 0 ||
		info.SystemTheme.Accent != (Color{}) || info.SystemTheme.Background != (Color{}) ||
		info.SystemTheme.Surface != (Color{}) || info.SystemTheme.Text != (Color{}) {
		t.Fatalf("initial PlatformInfo SystemTheme = %+v, want unknown zero snapshot", info.SystemTheme)
	}

	first, err := app.SystemTheme()
	if err != nil {
		t.Fatalf("App.SystemTheme first: %v", err)
	}
	wantFirst := SystemTheme{
		ColorScheme: ColorSchemeDark,
		Flags: SystemThemeHighContrast | SystemThemeReducedMotion |
			SystemThemeSystemColors,
		Accent:     RGB(10, 20, 30),
		Background: RGBA(1, 2, 3, 4),
		Surface:    RGB(40, 50, 60),
		Text:       RGB(240, 241, 242),
	}
	if first != wantFirst {
		t.Fatalf("SystemTheme first = %+v, want %+v", first, wantFirst)
	}

	fakeSystemTheme.mu.Lock()
	calls := fakeSystemTheme.calls
	fakeSystemTheme.theme.ColorScheme = ColorSchemeLight
	fakeSystemTheme.theme.Flags = SystemThemeReducedMotion
	fakeSystemTheme.theme.Accent = RGB(200, 100, 50)
	fakeSystemTheme.mu.Unlock()
	if calls != 1 {
		t.Fatalf("adapter get_system_theme calls = %d, want 1", calls)
	}

	// Each call refreshes the adapter state rather than returning a cached
	// startup snapshot.
	second, err := app.SystemTheme()
	if err != nil {
		t.Fatalf("App.SystemTheme second: %v", err)
	}
	wantSecond := wantFirst
	wantSecond.ColorScheme = ColorSchemeLight
	wantSecond.Flags = SystemThemeReducedMotion
	wantSecond.Accent = RGB(200, 100, 50)
	if second != wantSecond {
		t.Fatalf("SystemTheme second = %+v, want %+v", second, wantSecond)
	}
	fakeSystemTheme.mu.Lock()
	calls = fakeSystemTheme.calls
	fakeSystemTheme.mu.Unlock()
	if calls != 2 {
		t.Fatalf("adapter get_system_theme calls = %d, want 2", calls)
	}

	// A fresh query updates the context's last observed snapshot returned by
	// PlatformInfo.
	info, err = app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo after query: %v", err)
	}
	if info.SystemTheme != second {
		t.Fatalf("PlatformInfo SystemTheme snapshot = %+v, want %+v", info.SystemTheme, second)
	}

	// A failing adapter callback maps to structured StatusUnsupported.
	fakeSystemTheme.mu.Lock()
	fakeSystemTheme.fail = true
	fakeSystemTheme.mu.Unlock()
	if _, err := app.SystemTheme(); err == nil {
		t.Fatal("failing system-theme adapter should return an error")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.SystemTheme")
	}
}
