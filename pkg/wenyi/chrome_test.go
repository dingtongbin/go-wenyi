// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"math"
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

func TestChromeConstantsAndDefaultMetrics(t *testing.T) {
	if ChromeRegionClient != 0 || ChromeRegionDrag != 1 || ChromeRegionMinimize != 2 ||
		ChromeRegionMaximize != 3 || ChromeRegionClose != 4 ||
		ChromeRegionResizeLeft != 10 || ChromeRegionResizeTop != 11 ||
		ChromeRegionResizeRight != 12 || ChromeRegionResizeBottom != 13 ||
		ChromeRegionResizeTopLeft != 14 || ChromeRegionResizeTopRight != 15 ||
		ChromeRegionResizeBottomLeft != 16 || ChromeRegionResizeBottomRight != 17 {
		t.Fatal("ChromeRegion constants do not mirror wy_window_chrome_region")
	}
	if TitlebarButtonMinimize != 1<<0 || TitlebarButtonMaximize != 1<<1 || TitlebarButtonClose != 1<<2 {
		t.Fatal("TitlebarButton constants do not mirror WY_TITLEBAR_BUTTON_*")
	}

	want := ChromeMetrics{
		TitlebarHeight:     36,
		CaptionButtonWidth: 46,
		CaptionButtons:     TitlebarButtonMinimize | TitlebarButtonMaximize | TitlebarButtonClose,
		ResizeBorder:       6,
	}
	if got := NewChromeMetrics(); got != want {
		t.Fatalf("NewChromeMetrics() = %+v, want %+v", got, want)
	}
	raw := NewChromeMetrics().toC()
	if raw.StructSize != cabi.SizeofWindowChromeMetrics || raw.StructSize != 20 {
		t.Fatalf("chrome metrics struct_size = %d, want 20", raw.StructSize)
	}
	if raw.TitlebarHeight != want.TitlebarHeight || raw.CaptionButtonWidth != want.CaptionButtonWidth ||
		raw.CaptionButtons != want.CaptionButtons || raw.ResizeBorder != want.ResizeBorder {
		t.Fatalf("chrome metrics conversion = %+v, want %+v", raw, want)
	}
	if mirrored := cabi.DefaultWindowChromeMetrics(); mirrored != raw {
		t.Fatalf("cabi default chrome metrics = %+v, want %+v", mirrored, raw)
	}

	// The Go defaults must match the native wy_window_chrome_metrics_init output.
	app := newHeadlessTestApp(t)
	var native cabi.WindowChromeMetrics
	app.api.WindowChromeMetricsInit(&native)
	runtime.KeepAlive(&native)
	if native.StructSize != 20 || native.TitlebarHeight != 36 || native.CaptionButtonWidth != 46 ||
		native.CaptionButtons != 7 || native.ResizeBorder != 6 {
		t.Fatalf("wy_window_chrome_metrics_init = %+v, want default chrome metrics", native)
	}
	if got := chromeMetricsFromC(native); got != want {
		t.Fatalf("native default chrome metrics = %+v, want %+v", got, want)
	}
}

func requireErrorStatusOp(t *testing.T, err error, want Status, op string) *Error {
	t.Helper()
	if err == nil {
		t.Fatalf("%s: expected error %s, got nil", op, want.Name())
	}
	var structured *Error
	if !errors.As(err, &structured) {
		t.Fatalf("%s: error is not *wenyi.Error: %T %v", op, err, err)
	}
	if structured.Status != want {
		t.Fatalf("%s: status = %s, want %s (%v)", op, structured.Status.Name(), want.Name(), err)
	}
	if structured.Op != op {
		t.Fatalf("%s: error op = %q, want %q", op, structured.Op, op)
	}
	return structured
}

func TestCustomChromeHeadlessAndInvalidHandles(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	if win.CustomChrome() {
		t.Fatal("headless CustomChrome = true, want false")
	}

	requireErrorStatusOp(t, win.SetCustomChrome(true), StatusUnsupported, "Window.SetCustomChrome")
	requireErrorStatusOp(t, win.SetCustomChrome(false), StatusUnsupported, "Window.SetCustomChrome")
	requireErrorStatusOp(t, win.SetChromeMetrics(NewChromeMetrics()), StatusUnsupported, "Window.SetChromeMetrics")
	if region, err := win.HitTestChrome(10, 10); region != ChromeRegionClient {
		t.Fatalf("headless HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "Window.HitTestChrome")
	}
	requireErrorStatusOp(t, win.BeginDrag(), StatusUnsupported, "Window.BeginDrag")
	requireErrorStatusOp(t, win.ShowSystemMenu(1, 2), StatusUnsupported, "Window.ShowSystemMenu")

	var nilWin *Window
	if nilWin.CustomChrome() {
		t.Fatal("nil Window.CustomChrome = true")
	}
	requireErrorStatusOp(t, nilWin.SetCustomChrome(true), StatusInvalidHandle, "Window.SetCustomChrome")
	requireErrorStatusOp(t, nilWin.SetChromeMetrics(ChromeMetrics{}), StatusInvalidHandle, "Window.SetChromeMetrics")
	if region, err := nilWin.HitTestChrome(0, 0); region != ChromeRegionClient {
		t.Fatalf("nil HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.HitTestChrome")
	}
	requireErrorStatusOp(t, nilWin.BeginDrag(), StatusInvalidHandle, "Window.BeginDrag")
	requireErrorStatusOp(t, nilWin.ShowSystemMenu(0, 0), StatusInvalidHandle, "Window.ShowSystemMenu")

	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if win.CustomChrome() {
		t.Fatal("closed Window.CustomChrome = true")
	}
	requireErrorStatusOp(t, win.SetCustomChrome(true), StatusInvalidHandle, "Window.SetCustomChrome")
	requireErrorStatusOp(t, win.SetChromeMetrics(NewChromeMetrics()), StatusInvalidHandle, "Window.SetChromeMetrics")
	if region, err := win.HitTestChrome(0, 0); region != ChromeRegionClient {
		t.Fatalf("closed HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.HitTestChrome")
	}
	requireErrorStatusOp(t, win.BeginDrag(), StatusInvalidHandle, "Window.BeginDrag")
	requireErrorStatusOp(t, win.ShowSystemMenu(0, 0), StatusInvalidHandle, "Window.ShowSystemMenu")
}

const (
	testChromePlatformID   = "go-wenyi-custom-chrome-test"
	testNoChromePlatformID = "go-wenyi-no-chrome-test"

	fakeCapabilityWindow          uint32 = 1 << 0
	fakeCapabilitySurface         uint32 = 1 << 2
	fakeCapabilitySoftwarePresent uint32 = 1 << 6
	fakeCapabilityCustomChrome    uint32 = 1 << 25
	fakeCapabilityWindowBackdrop  uint32 = 1 << 26
)

// fakePlatformWindowDesc mirrors wy_platform_window_desc.
type fakePlatformWindowDesc struct {
	StructSize   uint32
	Title        *byte
	Width        int32
	Height       int32
	Resizable    uint8
	HighDPI      uint8
	Hidden       uint8
	Fullscreen   uint8
	PresentMode  int32
	X            int32
	Y            int32
	Positioned   uint8
	CustomChrome uint8
	Parent       unsafe.Pointer
	Modal        uint8
}

// fakeNativeSurface mirrors wy_native_surface.
type fakeNativeSurface struct {
	StructSize  uint32
	Window      unsafe.Pointer
	Display     unsafe.Pointer
	Width       int32
	Height      int32
	Scale       float32
	PresentMode int32
}

// fakePlatformDPI mirrors wy_platform_dpi.
type fakePlatformDPI struct {
	StructSize    uint32
	Scale         float32
	PixelWidth    int32
	PixelHeight   int32
	LogicalWidth  int32
	LogicalHeight int32
}

// fakePlatformAdapter mirrors wy_platform_adapter (408 bytes).
type fakePlatformAdapter struct {
	StructSize   uint32
	ABIVersion   uint32
	ID           *byte
	Capabilities uint32

	Create, Destroy uintptr

	CreateWindow, DestroyWindow, SetWindowTitle, ShowWindow        uintptr
	MinimizeWindow, RestoreWindow, MaximizeWindow, WindowMinimized uintptr
	SetFullscreen, ResizeWindow                                    uintptr

	CreateSurface, DestroySurface uintptr

	WindowCount, WindowAt uintptr

	DisplayCount, DisplayInfo, WindowDisplay, WindowDPI uintptr

	PollEvent uintptr

	StartTextInput, StopTextInput, TextInputActive, SetTextInputArea uintptr

	PresentSoftware uintptr

	SetCursor, SetPointerCapture uintptr

	ClipboardReadText, ClipboardWriteText uintptr

	OpenFileDialog, SaveFileDialog, PollFileDialog uintptr
	ShowMessageDialog                              uintptr

	GetSystemTheme, GetFallbackFonts, QueryPresentMode uintptr

	WindowFocused, FocusWindow, RaiseWindow                            uintptr
	SetWindowParent, SetWindowModal                                    uintptr
	SetCustomChrome, SetChromeMetrics, BeginWindowDrag, ShowSystemMenu uintptr
	WindowBackdropCapabilities, SetWindowBackdrop                      uintptr
}

type fakeChromePlatformState struct {
	mu sync.Mutex

	width, height int32
	descChrome    bool

	setCustomChromeCalls int
	setCustomChromeLast  int32
	chromeMetricsCalls   int
	chromeMetricsLast    cabi.WindowChromeMetrics
	dragCalls            int
	systemMenuCalls      int
	systemMenuX          int32
	systemMenuY          int32

	failSetCustomChrome  bool
	failSetChromeMetrics bool
	failBeginDrag        bool
	failShowSystemMenu   bool

	backdropSupported    uint32
	backdropRequested    uint32
	backdropActive       uint32
	backdropSetCalls     int
	backdropDisableCalls int
	failBackdrop         bool
	themeFlags           uint32
	themeEventPending    bool
}

type fakeChromePlatformEvent struct {
	StructSize uint32
	Type       int32
	Timestamp  float64
}

var (
	fakeChromeState  fakeChromePlatformState
	fakeChromeWindow byte
	fakeChromeSurf   byte

	fakeChromeRegisterOnce sync.Once
	fakeChromeRegisterErr  error
)

func resetFakeChromeState() {
	fakeChromeState.mu.Lock()
	fakeChromeState.width = 0
	fakeChromeState.height = 0
	fakeChromeState.descChrome = false
	fakeChromeState.setCustomChromeCalls = 0
	fakeChromeState.setCustomChromeLast = -1
	fakeChromeState.chromeMetricsCalls = 0
	fakeChromeState.chromeMetricsLast = cabi.WindowChromeMetrics{}
	fakeChromeState.dragCalls = 0
	fakeChromeState.systemMenuCalls = 0
	fakeChromeState.systemMenuX = 0
	fakeChromeState.systemMenuY = 0
	fakeChromeState.failSetCustomChrome = false
	fakeChromeState.failSetChromeMetrics = false
	fakeChromeState.failBeginDrag = false
	fakeChromeState.failShowSystemMenu = false
	fakeChromeState.backdropSupported = 0
	fakeChromeState.backdropRequested = 0
	fakeChromeState.backdropActive = 0
	fakeChromeState.backdropSetCalls = 0
	fakeChromeState.backdropDisableCalls = 0
	fakeChromeState.failBackdrop = false
	fakeChromeState.themeFlags = 0
	fakeChromeState.themeEventPending = false
	fakeChromeState.mu.Unlock()
}

func fakeChromeCreateWindow(_ uintptr, desc *fakePlatformWindowDesc, out **byte) int {
	if desc == nil || out == nil {
		return 1
	}
	fakeChromeState.mu.Lock()
	fakeChromeState.width = desc.Width
	fakeChromeState.height = desc.Height
	fakeChromeState.descChrome = desc.CustomChrome != 0
	fakeChromeState.mu.Unlock()
	*out = &fakeChromeWindow
	return 0
}

func fakeChromeNoopWindow(_ uintptr, _ uintptr) int               { return 1 }
func fakeChromeSetWindowTitle(_ uintptr, _ uintptr, _ *byte) int  { return 1 }
func fakeChromeShowWindow(_ uintptr, _ uintptr, _ int32) int      { return 1 }
func fakeChromeSetFullscreen(_ uintptr, _ uintptr, _ int32) int   { return 1 }
func fakeChromeResizeWindow(_ uintptr, _ uintptr, _, _ int32) int { return 1 }
func fakeChromeWindowMinimized(_ uintptr, _ uintptr) int          { return 0 }

func fakeChromeCreateSurface(_ uintptr, _ uintptr, out *fakeNativeSurface) int {
	if out == nil {
		return 1
	}
	fakeChromeState.mu.Lock()
	width, height := fakeChromeState.width, fakeChromeState.height
	fakeChromeState.mu.Unlock()
	if width <= 0 || height <= 0 {
		width, height = 800, 600
	}
	*out = fakeNativeSurface{
		StructSize:  uint32(unsafe.Sizeof(fakeNativeSurface{})),
		Window:      unsafe.Pointer(&fakeChromeSurf),
		Width:       width,
		Height:      height,
		Scale:       1,
		PresentMode: 0,
	}
	return 0
}

func fakeChromeDestroySurface(_ uintptr, _ uintptr) int { return 1 }

func fakeChromeWindowDPI(_ uintptr, _ uintptr, out *fakePlatformDPI) int {
	if out == nil {
		return 1
	}
	fakeChromeState.mu.Lock()
	width, height := fakeChromeState.width, fakeChromeState.height
	fakeChromeState.mu.Unlock()
	if width <= 0 || height <= 0 {
		width, height = 800, 600
	}
	*out = fakePlatformDPI{
		StructSize:    uint32(unsafe.Sizeof(fakePlatformDPI{})),
		Scale:         1,
		PixelWidth:    width,
		PixelHeight:   height,
		LogicalWidth:  width,
		LogicalHeight: height,
	}
	return 0
}

func fakeChromePresentSoftware(_ uintptr, _ uintptr, _ uintptr, _, _, _ int32) int { return 1 }

func fakeChromeSetCustomChrome(_ uintptr, _ uintptr, enabled int32) int {
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	fakeChromeState.setCustomChromeCalls++
	fakeChromeState.setCustomChromeLast = enabled
	if fakeChromeState.failSetCustomChrome {
		return 0
	}
	return 1
}

func fakeChromeSetChromeMetrics(_ uintptr, _ uintptr, metrics *cabi.WindowChromeMetrics) int {
	if metrics == nil {
		return 0
	}
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	fakeChromeState.chromeMetricsCalls++
	fakeChromeState.chromeMetricsLast = *metrics
	if fakeChromeState.failSetChromeMetrics {
		return 0
	}
	return 1
}

func fakeChromeBeginWindowDrag(_ uintptr, _ uintptr) int {
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	fakeChromeState.dragCalls++
	if fakeChromeState.failBeginDrag {
		return 0
	}
	return 1
}

func fakeChromeShowSystemMenu(_ uintptr, _ uintptr, x, y int32) int {
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	fakeChromeState.systemMenuCalls++
	fakeChromeState.systemMenuX = x
	fakeChromeState.systemMenuY = y
	if fakeChromeState.failShowSystemMenu {
		return 0
	}
	return 1
}

func fakeChromeWindowBackdropCapabilities(_ uintptr, _ uintptr, out *uint32) int {
	if out == nil {
		return 0
	}
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	*out = fakeChromeState.backdropSupported
	return 1
}

func fakeChromeSetWindowBackdrop(_ uintptr, _ uintptr, desc *cabi.WindowBackdropDesc, outActive *uint32) int {
	if desc == nil || outActive == nil {
		return 0
	}
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	if fakeChromeState.failBackdrop {
		return 0
	}
	fakeChromeState.backdropSetCalls++
	if desc.Flags == 0 {
		fakeChromeState.backdropDisableCalls++
	}
	fakeChromeState.backdropRequested = desc.Flags
	fakeChromeState.backdropActive = desc.Flags & fakeChromeState.backdropSupported
	*outActive = fakeChromeState.backdropActive
	return 1
}

func fakeChromeGetSystemTheme(_ uintptr, out *cabi.SystemTheme) int {
	if out == nil {
		return 0
	}
	fakeChromeState.mu.Lock()
	flags := fakeChromeState.themeFlags
	fakeChromeState.mu.Unlock()
	*out = cabi.SystemTheme{
		StructSize:  cabi.SizeofSystemTheme,
		ColorScheme: cabi.ColorSchemeDark,
		Flags:       flags,
		Accent:      cabi.Color{R: 1, G: 2, B: 3, A: 255},
		Background:  cabi.Color{R: 4, G: 5, B: 6, A: 255},
		Surface:     cabi.Color{R: 7, G: 8, B: 9, A: 255},
		Text:        cabi.Color{R: 10, G: 11, B: 12, A: 255},
	}
	return 1
}

func fakeChromePollEvent(_ uintptr, _ uintptr, out *fakeChromePlatformEvent) int {
	if out == nil {
		return 0
	}
	fakeChromeState.mu.Lock()
	defer fakeChromeState.mu.Unlock()
	if !fakeChromeState.themeEventPending {
		return 0
	}
	fakeChromeState.themeEventPending = false
	*out = fakeChromePlatformEvent{StructSize: uint32(unsafe.Sizeof(fakeChromePlatformEvent{})), Type: 30, Timestamp: 1}
	return 1
}

func registerFakeChromePlatforms(t *testing.T) {
	t.Helper()
	fakeChromeRegisterOnce.Do(func() {
		if unsafe.Sizeof(fakePlatformAdapter{}) != 408 {
			fakeChromeRegisterErr = errors.New("fakePlatformAdapter size is not 408 bytes")
			return
		}
		api, err := ensureLoaded("")
		if err != nil {
			fakeChromeRegisterErr = err
			return
		}
		registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
		if err != nil {
			fakeChromeRegisterErr = err
			return
		}
		var register func(adapter unsafe.Pointer) int32
		purego.RegisterFunc(&register, registerAddr)

		cb := func(fn any) uintptr { return purego.NewCallback(fn) }
		createWindow := cb(fakeChromeCreateWindow)
		destroyWindow := cb(fakeChromeNoopWindow)
		setTitle := cb(fakeChromeSetWindowTitle)
		showWindow := cb(fakeChromeShowWindow)
		minimizeWindow := cb(fakeChromeNoopWindow)
		restoreWindow := cb(fakeChromeNoopWindow)
		maximizeWindow := cb(fakeChromeNoopWindow)
		windowMinimized := cb(fakeChromeWindowMinimized)
		setFullscreen := cb(fakeChromeSetFullscreen)
		resizeWindow := cb(fakeChromeResizeWindow)
		createSurface := cb(fakeChromeCreateSurface)
		destroySurface := cb(fakeChromeDestroySurface)
		windowDPI := cb(fakeChromeWindowDPI)
		presentSoftware := cb(fakeChromePresentSoftware)
		setCustomChrome := cb(fakeChromeSetCustomChrome)
		setChromeMetrics := cb(fakeChromeSetChromeMetrics)
		beginWindowDrag := cb(fakeChromeBeginWindowDrag)
		showSystemMenu := cb(fakeChromeShowSystemMenu)
		windowBackdropCapabilities := cb(fakeChromeWindowBackdropCapabilities)
		setWindowBackdrop := cb(fakeChromeSetWindowBackdrop)
		getSystemTheme := cb(fakeChromeGetSystemTheme)
		pollEvent := cb(fakeChromePollEvent)

		registerOne := func(id string, capabilities uint32, chrome bool) {
			idPtr, idBuf := cstr(id)
			adapter := fakePlatformAdapter{
				StructSize:   uint32(unsafe.Sizeof(fakePlatformAdapter{})),
				ABIVersion:   api.Version(),
				ID:           idPtr,
				Capabilities: capabilities,

				CreateWindow:    createWindow,
				DestroyWindow:   destroyWindow,
				SetWindowTitle:  setTitle,
				ShowWindow:      showWindow,
				MinimizeWindow:  minimizeWindow,
				RestoreWindow:   restoreWindow,
				MaximizeWindow:  maximizeWindow,
				WindowMinimized: windowMinimized,
				SetFullscreen:   setFullscreen,
				ResizeWindow:    resizeWindow,

				CreateSurface:  createSurface,
				DestroySurface: destroySurface,

				WindowDPI:       windowDPI,
				PresentSoftware: presentSoftware,
				PollEvent:       pollEvent,
				GetSystemTheme:  getSystemTheme,

				WindowBackdropCapabilities: windowBackdropCapabilities,
				SetWindowBackdrop:          setWindowBackdrop,
			}
			if chrome {
				adapter.SetCustomChrome = setCustomChrome
				adapter.SetChromeMetrics = setChromeMetrics
				adapter.BeginWindowDrag = beginWindowDrag
				adapter.ShowSystemMenu = showSystemMenu
			}
			status := register(unsafe.Pointer(&adapter))
			runtime.KeepAlive(&adapter)
			runtime.KeepAlive(idBuf)
			if status != cabi.OK {
				fakeChromeRegisterErr = &Error{Op: "wy_register_platform_adapter", Status: Status(status)}
			}
		}

		windowCaps := fakeCapabilityWindow | fakeCapabilitySurface | fakeCapabilitySoftwarePresent |
			fakeCapabilityWindowBackdrop | fakeCapabilitySystemTheme
		registerOne(testChromePlatformID, windowCaps|fakeCapabilityCustomChrome, true)
		if fakeChromeRegisterErr == nil {
			registerOne(testNoChromePlatformID, windowCaps, false)
		}
	})
	if fakeChromeRegisterErr != nil {
		t.Fatalf("register fake chrome platform: %v", fakeChromeRegisterErr)
	}
}

func newFakeChromeApp(t *testing.T, platformID string) *App {
	t.Helper()
	registerFakeChromePlatforms(t)
	app, err := NewApp(AppOptions{
		Width:      400,
		Height:     300,
		Headless:   false,
		Renderer:   RendererSoftware,
		PlatformID: platformID,
	})
	if err != nil {
		t.Fatalf("NewApp(%s): %v", platformID, err)
	}
	t.Cleanup(app.Close)
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.PlatformID != platformID {
		t.Fatalf("PlatformID = %q, want %q", info.PlatformID, platformID)
	}
	return app
}

func TestCustomChromeFakePlatformAdapter(t *testing.T) {
	resetFakeChromeState()
	app := newFakeChromeApp(t, testChromePlatformID)
	win, err := app.NewWindow(WindowOptions{
		Title: "custom-chrome", Width: 400, Height: 300, Show: false, Resizable: true,
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })

	if win.Headless() {
		t.Fatal("fake platform window reported headless")
	}
	if win.CustomChrome() {
		t.Fatal("CustomChrome = true before enabling")
	}
	fakeChromeState.mu.Lock()
	createdW, createdH, createdChrome := fakeChromeState.width, fakeChromeState.height, fakeChromeState.descChrome
	fakeChromeState.mu.Unlock()
	if createdW != 400 || createdH != 300 || createdChrome {
		t.Fatalf("native window desc = %dx%d custom_chrome=%v", createdW, createdH, createdChrome)
	}

	if region, err := win.HitTestChrome(100, 18); region != ChromeRegionClient {
		t.Fatalf("disabled HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidState, "Window.HitTestChrome")
	}

	// Invalid metrics are rejected by the native core before the adapter call.
	requireErrorStatusOp(t, win.SetChromeMetrics(ChromeMetrics{TitlebarHeight: -1}), StatusInvalidArgument, "Window.SetChromeMetrics")
	requireErrorStatusOp(t, win.SetChromeMetrics(ChromeMetrics{ResizeBorder: float32(math.NaN())}), StatusInvalidArgument, "Window.SetChromeMetrics")
	fakeChromeState.mu.Lock()
	metricCalls := fakeChromeState.chromeMetricsCalls
	fakeChromeState.mu.Unlock()
	if metricCalls != 0 {
		t.Fatalf("invalid metrics reached adapter %d times", metricCalls)
	}

	if err := win.SetChromeMetrics(NewChromeMetrics()); err != nil {
		t.Fatalf("SetChromeMetrics(default): %v", err)
	}
	fakeChromeState.mu.Lock()
	gotMetrics := fakeChromeState.chromeMetricsLast
	metricCalls = fakeChromeState.chromeMetricsCalls
	fakeChromeState.mu.Unlock()
	if metricCalls != 1 || gotMetrics.StructSize != 20 || gotMetrics.TitlebarHeight != 36 ||
		gotMetrics.CaptionButtonWidth != 46 || gotMetrics.CaptionButtons != 7 || gotMetrics.ResizeBorder != 6 {
		t.Fatalf("adapter metrics call=%d got=%+v", metricCalls, gotMetrics)
	}

	if err := win.SetCustomChrome(true); err != nil {
		t.Fatalf("SetCustomChrome(true): %v", err)
	}
	if !win.CustomChrome() {
		t.Fatal("CustomChrome = false after enabling")
	}
	fakeChromeState.mu.Lock()
	enableCalls := fakeChromeState.setCustomChromeCalls
	enableLast := fakeChromeState.setCustomChromeLast
	fakeChromeState.mu.Unlock()
	if enableCalls != 1 || enableLast != 1 {
		t.Fatalf("adapter set_custom_chrome calls=%d last=%d", enableCalls, enableLast)
	}

	hitCases := []struct {
		x, y float32
		want ChromeRegion
	}{
		{100, 18, ChromeRegionDrag},
		{261.5, 18, ChromeRegionDrag},
		{262, 18, ChromeRegionMinimize},
		{307.5, 18, ChromeRegionMinimize},
		{308, 18, ChromeRegionMaximize},
		{353.5, 18, ChromeRegionMaximize},
		{354, 18, ChromeRegionClose},
		{393.5, 18, ChromeRegionClose},
		{394, 18, ChromeRegionResizeRight},
		{399.5, 18, ChromeRegionResizeRight},
		{100, 35.5, ChromeRegionDrag},
		{100, 36, ChromeRegionClient},
		{100, 100, ChromeRegionClient},
		{2, 150, ChromeRegionResizeLeft},
		{398, 150, ChromeRegionResizeRight},
		{100, 2, ChromeRegionResizeTop},
		{100, 298, ChromeRegionResizeBottom},
		{2, 2, ChromeRegionResizeTopLeft},
		{398, 2, ChromeRegionResizeTopRight},
		{2, 298, ChromeRegionResizeBottomLeft},
		{398, 298, ChromeRegionResizeBottomRight},
	}
	for _, tc := range hitCases {
		got, err := win.HitTestChrome(tc.x, tc.y)
		if err != nil {
			t.Fatalf("HitTestChrome(%v,%v): %v", tc.x, tc.y, err)
		}
		if got != tc.want {
			t.Fatalf("HitTestChrome(%v,%v) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}
	if region, err := win.HitTestChrome(float32(math.NaN()), 10); region != ChromeRegionClient {
		t.Fatalf("NaN HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Window.HitTestChrome")
	}
	if region, err := win.HitTestChrome(10, float32(math.Inf(1))); region != ChromeRegionClient {
		t.Fatalf("Inf HitTestChrome region = %v, want client", region)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Window.HitTestChrome")
	}

	custom := ChromeMetrics{
		TitlebarHeight:     40,
		CaptionButtonWidth: 50,
		CaptionButtons:     TitlebarButtonMaximize | TitlebarButtonClose,
		ResizeBorder:       4,
	}
	if err := win.SetChromeMetrics(custom); err != nil {
		t.Fatalf("SetChromeMetrics(custom): %v", err)
	}
	fakeChromeState.mu.Lock()
	gotMetrics = fakeChromeState.chromeMetricsLast
	fakeChromeState.mu.Unlock()
	if gotMetrics.TitlebarHeight != 40 || gotMetrics.CaptionButtonWidth != 50 ||
		gotMetrics.CaptionButtons != TitlebarButtonMaximize|TitlebarButtonClose || gotMetrics.ResizeBorder != 4 {
		t.Fatalf("adapter custom metrics = %+v", gotMetrics)
	}
	customCases := []struct {
		x, y float32
		want ChromeRegion
	}{
		{280, 30, ChromeRegionDrag},
		{299.5, 30, ChromeRegionDrag},
		{300, 30, ChromeRegionMaximize},
		{349.5, 30, ChromeRegionMaximize},
		{350, 30, ChromeRegionClose},
		{395.5, 30, ChromeRegionClose},
		{396, 30, ChromeRegionResizeRight},
		{100, 38, ChromeRegionDrag},
		{100, 40, ChromeRegionClient},
		{3, 100, ChromeRegionResizeLeft},
		{4, 100, ChromeRegionClient},
	}
	for _, tc := range customCases {
		got, err := win.HitTestChrome(tc.x, tc.y)
		if err != nil {
			t.Fatalf("HitTestChrome(custom %v,%v): %v", tc.x, tc.y, err)
		}
		if got != tc.want {
			t.Fatalf("HitTestChrome(custom %v,%v) = %v, want %v", tc.x, tc.y, got, tc.want)
		}
	}

	if err := win.BeginDrag(); err != nil {
		t.Fatalf("BeginDrag: %v", err)
	}
	fakeChromeState.mu.Lock()
	dragCalls := fakeChromeState.dragCalls
	fakeChromeState.mu.Unlock()
	if dragCalls != 1 {
		t.Fatalf("adapter begin_drag calls = %d, want 1", dragCalls)
	}
	if err := win.ShowSystemMenu(12, 34); err != nil {
		t.Fatalf("ShowSystemMenu: %v", err)
	}
	fakeChromeState.mu.Lock()
	menuCalls, menuX, menuY := fakeChromeState.systemMenuCalls, fakeChromeState.systemMenuX, fakeChromeState.systemMenuY
	fakeChromeState.mu.Unlock()
	if menuCalls != 1 || menuX != 12 || menuY != 34 {
		t.Fatalf("adapter show_system_menu calls=%d x=%d y=%d", menuCalls, menuX, menuY)
	}

	// Adapter failures surface as native WY_ERR_UNSUPPORTED errors.
	fakeChromeState.mu.Lock()
	fakeChromeState.failBeginDrag = true
	fakeChromeState.failShowSystemMenu = true
	fakeChromeState.failSetChromeMetrics = true
	fakeChromeState.failSetCustomChrome = true
	fakeChromeState.mu.Unlock()
	requireErrorStatusOp(t, win.BeginDrag(), StatusUnsupported, "Window.BeginDrag")
	requireErrorStatusOp(t, win.ShowSystemMenu(0, 0), StatusUnsupported, "Window.ShowSystemMenu")
	requireErrorStatusOp(t, win.SetChromeMetrics(custom), StatusUnsupported, "Window.SetChromeMetrics")
	requireErrorStatusOp(t, win.SetCustomChrome(false), StatusUnsupported, "Window.SetCustomChrome")
	if !win.CustomChrome() {
		t.Fatal("failed SetCustomChrome(false) changed chrome state")
	}
	fakeChromeState.mu.Lock()
	fakeChromeState.failBeginDrag = false
	fakeChromeState.failShowSystemMenu = false
	fakeChromeState.failSetChromeMetrics = false
	fakeChromeState.failSetCustomChrome = false
	fakeChromeState.mu.Unlock()

	if err := win.SetCustomChrome(false); err != nil {
		t.Fatalf("SetCustomChrome(false): %v", err)
	}
	if win.CustomChrome() {
		t.Fatal("CustomChrome = true after disabling")
	}

	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	requireErrorStatusOp(t, win.SetCustomChrome(true), StatusInvalidHandle, "Window.SetCustomChrome")
	requireErrorStatusOp(t, win.BeginDrag(), StatusInvalidHandle, "Window.BeginDrag")
	requireErrorStatusOp(t, win.ShowSystemMenu(0, 0), StatusInvalidHandle, "Window.ShowSystemMenu")
}

func TestCustomChromeWindowOptionAndUnsupportedAdapter(t *testing.T) {
	t.Run("window option enables custom chrome and default metrics", func(t *testing.T) {
		resetFakeChromeState()
		app := newFakeChromeApp(t, testChromePlatformID)
		win, err := app.NewWindow(WindowOptions{
			Title: "custom-chrome-option", Width: 400, Height: 300, Show: false,
			Resizable: true, CustomChrome: true,
		})
		if err != nil {
			t.Fatalf("NewWindow(CustomChrome): %v", err)
		}
		t.Cleanup(func() { _ = win.Close() })
		if !win.CustomChrome() {
			t.Fatal("CustomChrome = false for CustomChrome window option")
		}
		fakeChromeState.mu.Lock()
		descChrome := fakeChromeState.descChrome
		fakeChromeState.mu.Unlock()
		if !descChrome {
			t.Fatal("platform create_window desc did not carry custom_chrome")
		}
		got, err := win.HitTestChrome(270, 18)
		if err != nil {
			t.Fatalf("HitTestChrome default metrics: %v", err)
		}
		if got != ChromeRegionMinimize {
			t.Fatalf("default HitTestChrome(270,18) = %v, want minimize", got)
		}
		got, err = win.HitTestChrome(380, 18)
		if err != nil {
			t.Fatalf("HitTestChrome default metrics close: %v", err)
		}
		if got != ChromeRegionClose {
			t.Fatalf("default HitTestChrome(380,18) = %v, want close", got)
		}
	})

	t.Run("adapter without custom chrome returns native unsupported", func(t *testing.T) {
		resetFakeChromeState()
		app := newFakeChromeApp(t, testNoChromePlatformID)
		if _, err := app.NewWindow(WindowOptions{
			Title: "no-chrome-option", Width: 400, Height: 300, Show: false, CustomChrome: true,
		}); err == nil {
			t.Fatal("NewWindow(CustomChrome) on unsupported adapter succeeded")
		} else {
			requireErrorStatusOp(t, err, StatusUnsupported, "wy_window_create")
		}
		win, err := app.NewWindow(WindowOptions{
			Title: "no-chrome", Width: 400, Height: 300, Show: false, Resizable: true,
		})
		if err != nil {
			t.Fatalf("NewWindow: %v", err)
		}
		t.Cleanup(func() { _ = win.Close() })
		if win.CustomChrome() {
			t.Fatal("CustomChrome = true on unsupported adapter")
		}
		structured := requireErrorStatusOp(t, win.SetCustomChrome(true), StatusUnsupported, "Window.SetCustomChrome")
		if structured.Message == "" {
			t.Fatal("native unsupported error did not carry a context message")
		}
		requireErrorStatusOp(t, win.SetCustomChrome(false), StatusUnsupported, "Window.SetCustomChrome")
		requireErrorStatusOp(t, win.SetChromeMetrics(NewChromeMetrics()), StatusUnsupported, "Window.SetChromeMetrics")
		if region, err := win.HitTestChrome(100, 18); region != ChromeRegionClient {
			t.Fatalf("unsupported HitTestChrome region = %v, want client", region)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidState, "Window.HitTestChrome")
		}
		requireErrorStatusOp(t, win.BeginDrag(), StatusUnsupported, "Window.BeginDrag")
		requireErrorStatusOp(t, win.ShowSystemMenu(5, 6), StatusUnsupported, "Window.ShowSystemMenu")
		if err := win.Close(); err != nil {
			t.Fatalf("Close: %v", err)
		}
		requireErrorStatusOp(t, win.SetCustomChrome(true), StatusInvalidHandle, "Window.SetCustomChrome")
	})
}
