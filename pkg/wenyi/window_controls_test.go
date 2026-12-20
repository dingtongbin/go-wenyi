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

const (
	testControlPlatformID   = "go-wenyi-window-controls-test"
	testNoControlPlatformID = "go-wenyi-no-window-controls-test"

	testPlatformCapabilityWindow          uint32 = 1 << 0
	testPlatformCapabilitySurface         uint32 = 1 << 2
	testPlatformCapabilityDisplay         uint32 = 1 << 3
	testPlatformCapabilitySoftwarePresent uint32 = 1 << 6
	testPlatformCapabilityCursor          uint32 = 1 << 7
	testPlatformCapabilityPointerCapture  uint32 = 1 << 8
	testPlatformCapabilityPresentMode     uint32 = 1 << 20
	testPlatformCapabilityWindowParenting uint32 = 1 << 22
	testPlatformCapabilityWindowModal     uint32 = 1 << 23
	testPlatformCapabilityWindowFocus     uint32 = 1 << 24
)

// fakePlatformDisplayInfo mirrors wy_platform_display_info (56 bytes).
type fakePlatformDisplayInfo struct {
	StructSize uint32
	Display    unsafe.Pointer
	Bounds     cabi.Rect
	WorkArea   cabi.Rect
	Scale      float32
	Primary    uint8
}

type fakeControlWindow struct {
	slot         int
	title        string
	width        int32
	height       int32
	presentMode  int32
	displayIndex uint32
}

type fakeControlState struct {
	mu sync.Mutex

	nextSlot        int
	windows         map[uintptr]*fakeControlWindow
	createCalls     int
	destroyCalls    int
	destroyedTitle  string
	minimizeCalls   int
	restoreCalls    int
	maximizeCalls   int
	resizeCalls     int
	lastResizeW     int32
	lastResizeH     int32
	focusCalls      int
	raiseCalls      int
	cursorCalls     int
	lastCursor      int32
	captureCalls    int
	lastCapture     bool
	parentCalls     int
	lastParentWin   uintptr
	lastParentArg   uintptr
	modalCalls      int
	lastModal       bool
	queryCalls      int
	lastQueryMode   int32
	windowDispCalls int

	displayCount  uint32
	windowDisplay uint32
	displays      []DisplayInfo
	queryModes    map[PresentMode]bool

	failFocus          bool
	failRaise          bool
	failCursor         bool
	failPointerCapture bool
	failSetParent      bool
	failSetModal       bool
}

var (
	fakeControl             fakeControlState
	fakeControlWindowSlots  [16]byte
	fakeControlSurfaceSlots [16]byte
	fakeControlDisplaySlots [4]byte

	fakeControlRegisterOnce sync.Once
	fakeControlRegisterErr  error
	fakeControlCallbacks    []uintptr
)

func resetFakeControlState() {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.nextSlot = 0
	fakeControl.windows = make(map[uintptr]*fakeControlWindow)
	fakeControl.createCalls = 0
	fakeControl.destroyCalls = 0
	fakeControl.destroyedTitle = ""
	fakeControl.minimizeCalls = 0
	fakeControl.restoreCalls = 0
	fakeControl.maximizeCalls = 0
	fakeControl.resizeCalls = 0
	fakeControl.lastResizeW = 0
	fakeControl.lastResizeH = 0
	fakeControl.focusCalls = 0
	fakeControl.raiseCalls = 0
	fakeControl.cursorCalls = 0
	fakeControl.lastCursor = -1
	fakeControl.captureCalls = 0
	fakeControl.lastCapture = false
	fakeControl.parentCalls = 0
	fakeControl.lastParentWin = 0
	fakeControl.lastParentArg = 0
	fakeControl.modalCalls = 0
	fakeControl.lastModal = false
	fakeControl.queryCalls = 0
	fakeControl.lastQueryMode = -1
	fakeControl.windowDispCalls = 0
	fakeControl.displayCount = 2
	fakeControl.windowDisplay = 1
	fakeControl.displays = []DisplayInfo{
		{
			Index:    0,
			Primary:  true,
			Bounds:   Rect{X: 0, Y: 0, W: 1920, H: 1080},
			WorkArea: Rect{X: 0, Y: 0, W: 1920, H: 1040},
			Scale:    1,
		},
		{
			Index:    1,
			Primary:  false,
			Bounds:   Rect{X: 1920, Y: 0, W: 2560, H: 1440},
			WorkArea: Rect{X: 1920, Y: 40, W: 2560, H: 1400},
			Scale:    1.5,
		},
	}
	fakeControl.queryModes = map[PresentMode]bool{
		PresentModeDefault: true,
		PresentModeVSync:   true,
		PresentModeMailbox: true,
	}
	fakeControl.failFocus = false
	fakeControl.failRaise = false
	fakeControl.failCursor = false
	fakeControl.failPointerCapture = false
	fakeControl.failSetParent = false
	fakeControl.failSetModal = false
}

func withFakeControl(fn func(*fakeControlState)) {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fn(&fakeControl)
}

func fakeControlCreateWindow(_ uintptr, desc *fakePlatformWindowDesc, out **byte) int {
	if desc == nil || out == nil {
		return 1
	}
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	if fakeControl.nextSlot >= len(fakeControlWindowSlots) {
		return 1
	}
	slot := fakeControl.nextSlot
	fakeControl.nextSlot++
	handle := uintptr(unsafe.Pointer(&fakeControlWindowSlots[slot]))
	w := &fakeControlWindow{
		slot:         slot,
		title:        cGoString(desc.Title),
		width:        desc.Width,
		height:       desc.Height,
		presentMode:  desc.PresentMode,
		displayIndex: 0,
	}
	if fakeControl.windowDisplay < fakeControl.displayCount {
		w.displayIndex = fakeControl.windowDisplay
	}
	if fakeControl.windows == nil {
		fakeControl.windows = make(map[uintptr]*fakeControlWindow)
	}
	fakeControl.windows[handle] = w
	fakeControl.createCalls++
	*out = &fakeControlWindowSlots[slot]
	return 0
}

func fakeControlDestroyWindow(_ uintptr, window uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	if w, ok := fakeControl.windows[window]; ok {
		fakeControl.destroyedTitle = w.title
		delete(fakeControl.windows, window)
	}
	fakeControl.destroyCalls++
	return 1
}

func fakeControlSetWindowTitle(_ uintptr, _ uintptr, _ *byte) int { return 1 }
func fakeControlShowWindow(_ uintptr, _ uintptr, _ int32) int     { return 1 }
func fakeControlSetFullscreen(_ uintptr, _ uintptr, _ int32) int  { return 1 }
func fakeControlWindowMinimized(_ uintptr, _ uintptr) int         { return 0 }
func fakeControlPresentSoftware(_ uintptr, _ uintptr, _ uintptr, _, _, _ int32) int {
	return 1
}

func fakeControlMinimizeWindow(_ uintptr, _ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.minimizeCalls++
	return 1
}

func fakeControlRestoreWindow(_ uintptr, _ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.restoreCalls++
	return 1
}

func fakeControlMaximizeWindow(_ uintptr, _ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.maximizeCalls++
	return 1
}

func fakeControlResizeWindow(_ uintptr, window uintptr, width, height int32) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	if w, ok := fakeControl.windows[window]; ok {
		w.width = width
		w.height = height
	}
	fakeControl.resizeCalls++
	fakeControl.lastResizeW = width
	fakeControl.lastResizeH = height
	return 1
}

func fakeControlCreateSurface(_ uintptr, window uintptr, out *fakeNativeSurface) int {
	if out == nil {
		return 1
	}
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	w, ok := fakeControl.windows[window]
	if !ok {
		return 1
	}
	*out = fakeNativeSurface{
		StructSize:  uint32(unsafe.Sizeof(fakeNativeSurface{})),
		Window:      unsafe.Pointer(&fakeControlSurfaceSlots[w.slot]),
		Display:     nil,
		Width:       w.width,
		Height:      w.height,
		Scale:       1,
		PresentMode: w.presentMode,
	}
	return 0
}

func fakeControlDestroySurface(_ uintptr, _ uintptr) int { return 1 }

func fakeControlWindowDPI(_ uintptr, window uintptr, out *fakePlatformDPI) int {
	if out == nil {
		return 1
	}
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	w, ok := fakeControl.windows[window]
	if !ok {
		return 1
	}
	*out = fakePlatformDPI{
		StructSize:    uint32(unsafe.Sizeof(fakePlatformDPI{})),
		Scale:         1,
		PixelWidth:    w.width,
		PixelHeight:   w.height,
		LogicalWidth:  w.width,
		LogicalHeight: w.height,
	}
	return 0
}

func fillFakeControlDisplayLocked(index uint32, out *fakePlatformDisplayInfo) bool {
	if out == nil || index >= fakeControl.displayCount ||
		int(index) >= len(fakeControl.displays) || int(index) >= len(fakeControlDisplaySlots) {
		return false
	}
	info := fakeControl.displays[index]
	*out = fakePlatformDisplayInfo{
		StructSize: uint32(unsafe.Sizeof(fakePlatformDisplayInfo{})),
		Display:    unsafe.Pointer(&fakeControlDisplaySlots[index]),
		Bounds: cabi.Rect{
			X: info.Bounds.X,
			Y: info.Bounds.Y,
			W: info.Bounds.W,
			H: info.Bounds.H,
		},
		WorkArea: cabi.Rect{
			X: info.WorkArea.X,
			Y: info.WorkArea.Y,
			W: info.WorkArea.W,
			H: info.WorkArea.H,
		},
		Scale:   info.Scale,
		Primary: boolToU8(info.Primary),
	}
	return true
}

func fakeControlDisplayCount(_ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	return int(fakeControl.displayCount)
}

func fakeControlDisplayInfo(_ uintptr, index uint32, out *fakePlatformDisplayInfo) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	if !fillFakeControlDisplayLocked(index, out) {
		return 1
	}
	return 0
}

func fakeControlWindowDisplay(_ uintptr, window uintptr, out *fakePlatformDisplayInfo) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	w, ok := fakeControl.windows[window]
	if !ok {
		return 1
	}
	fakeControl.windowDispCalls++
	if !fillFakeControlDisplayLocked(w.displayIndex, out) {
		return 1
	}
	return 0
}

func fakeControlSetCursor(_ uintptr, _ uintptr, shape int32) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.cursorCalls++
	fakeControl.lastCursor = shape
	if fakeControl.failCursor {
		return 0
	}
	return 1
}

func fakeControlSetPointerCapture(_ uintptr, _ uintptr, capture int32) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.captureCalls++
	fakeControl.lastCapture = capture != 0
	if fakeControl.failPointerCapture {
		return 0
	}
	return 1
}

func fakeControlQueryPresentMode(_ uintptr, _ uintptr, mode int32) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.queryCalls++
	fakeControl.lastQueryMode = mode
	if fakeControl.queryModes[PresentMode(mode)] {
		return 1
	}
	return 0
}

func fakeControlWindowFocused(_ uintptr, _ uintptr) int { return 0 }

func fakeControlFocusWindow(_ uintptr, _ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.focusCalls++
	if fakeControl.failFocus {
		return 0
	}
	return 1
}

func fakeControlRaiseWindow(_ uintptr, _ uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.raiseCalls++
	if fakeControl.failRaise {
		return 0
	}
	return 1
}

func fakeControlSetWindowParent(_ uintptr, window, parent uintptr) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.parentCalls++
	fakeControl.lastParentWin = window
	fakeControl.lastParentArg = parent
	if fakeControl.failSetParent {
		return 0
	}
	return 1
}

func fakeControlSetWindowModal(_ uintptr, window uintptr, modal int32) int {
	fakeControl.mu.Lock()
	defer fakeControl.mu.Unlock()
	fakeControl.modalCalls++
	fakeControl.lastModal = modal != 0
	if fakeControl.failSetModal {
		return 0
	}
	return 1
}

func registerFakeControlPlatforms(t *testing.T) {
	t.Helper()
	fakeControlRegisterOnce.Do(func() {
		if unsafe.Sizeof(fakePlatformAdapter{}) != 392 {
			fakeControlRegisterErr = errors.New("fakePlatformAdapter size is not 392 bytes")
			return
		}
		if unsafe.Sizeof(fakePlatformDisplayInfo{}) != 56 {
			fakeControlRegisterErr = errors.New("fakePlatformDisplayInfo size is not 56 bytes")
			return
		}
		api, err := ensureLoaded("")
		if err != nil {
			fakeControlRegisterErr = err
			return
		}
		registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
		if err != nil {
			fakeControlRegisterErr = err
			return
		}
		var register func(adapter unsafe.Pointer) int32
		purego.RegisterFunc(&register, registerAddr)

		cb := func(fn any) uintptr {
			ptr := purego.NewCallback(fn)
			fakeControlCallbacks = append(fakeControlCallbacks, ptr)
			return ptr
		}
		createWindow := cb(fakeControlCreateWindow)
		destroyWindow := cb(fakeControlDestroyWindow)
		setTitle := cb(fakeControlSetWindowTitle)
		showWindow := cb(fakeControlShowWindow)
		minimizeWindow := cb(fakeControlMinimizeWindow)
		restoreWindow := cb(fakeControlRestoreWindow)
		maximizeWindow := cb(fakeControlMaximizeWindow)
		windowMinimized := cb(fakeControlWindowMinimized)
		setFullscreen := cb(fakeControlSetFullscreen)
		resizeWindow := cb(fakeControlResizeWindow)
		createSurface := cb(fakeControlCreateSurface)
		destroySurface := cb(fakeControlDestroySurface)
		windowDPI := cb(fakeControlWindowDPI)
		presentSoftware := cb(fakeControlPresentSoftware)
		displayCount := cb(fakeControlDisplayCount)
		displayInfo := cb(fakeControlDisplayInfo)
		windowDisplay := cb(fakeControlWindowDisplay)
		setCursor := cb(fakeControlSetCursor)
		setPointerCapture := cb(fakeControlSetPointerCapture)
		queryPresentMode := cb(fakeControlQueryPresentMode)
		windowFocused := cb(fakeControlWindowFocused)
		focusWindow := cb(fakeControlFocusWindow)
		raiseWindow := cb(fakeControlRaiseWindow)
		setWindowParent := cb(fakeControlSetWindowParent)
		setWindowModal := cb(fakeControlSetWindowModal)

		registerOne := func(id string, capabilities uint32, full bool) {
			idPtr, idBuf := cstr(id)
			adapter := fakePlatformAdapter{
				StructSize:      uint32(unsafe.Sizeof(fakePlatformAdapter{})),
				ABIVersion:      api.Version(),
				ID:              idPtr,
				Capabilities:    capabilities,
				CreateWindow:    createWindow,
				DestroyWindow:   destroyWindow,
				SetWindowTitle:  setTitle,
				ShowWindow:      showWindow,
				MinimizeWindow:  minimizeWindow,
				RestoreWindow:   restoreWindow,
				MaximizeWindow:  maximizeWindow,
				WindowMinimized: windowMinimized,
				SetFullscreen:   setFullscreen,
				CreateSurface:   createSurface,
				DestroySurface:  destroySurface,
				WindowDPI:       windowDPI,
				PresentSoftware: presentSoftware,
			}
			if full {
				adapter.ResizeWindow = resizeWindow
				adapter.DisplayCount = displayCount
				adapter.DisplayInfo = displayInfo
				adapter.WindowDisplay = windowDisplay
				adapter.SetCursor = setCursor
				adapter.SetPointerCapture = setPointerCapture
				adapter.QueryPresentMode = queryPresentMode
				adapter.WindowFocused = windowFocused
				adapter.FocusWindow = focusWindow
				adapter.RaiseWindow = raiseWindow
				adapter.SetWindowParent = setWindowParent
				adapter.SetWindowModal = setWindowModal
			}
			status := register(unsafe.Pointer(&adapter))
			runtime.KeepAlive(&adapter)
			runtime.KeepAlive(idBuf)
			if status != cabi.OK {
				fakeControlRegisterErr = &Error{Op: "wy_register_platform_adapter", Status: Status(status)}
			}
		}

		fullCaps := testPlatformCapabilityWindow | testPlatformCapabilitySurface |
			testPlatformCapabilityDisplay | testPlatformCapabilitySoftwarePresent |
			testPlatformCapabilityCursor | testPlatformCapabilityPointerCapture |
			testPlatformCapabilityPresentMode | testPlatformCapabilityWindowParenting |
			testPlatformCapabilityWindowModal | testPlatformCapabilityWindowFocus
		registerOne(testControlPlatformID, fullCaps, true)
		if fakeControlRegisterErr == nil {
			registerOne(testNoControlPlatformID, testPlatformCapabilitySoftwarePresent, false)
		}
	})
	if fakeControlRegisterErr != nil {
		t.Fatalf("register fake control platforms: %v", fakeControlRegisterErr)
	}
}

func newFakeControlApp(t *testing.T, platformID string, opts AppOptions) *App {
	t.Helper()
	registerFakeControlPlatforms(t)
	if opts.Width <= 0 {
		opts.Width = 400
	}
	if opts.Height <= 0 {
		opts.Height = 300
	}
	opts.Headless = false
	opts.Renderer = RendererSoftware
	opts.PlatformID = platformID
	app, err := NewApp(opts)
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

func newFakeControlWindow(t *testing.T, app *App, opts WindowOptions) *Window {
	t.Helper()
	if opts.Width <= 0 {
		opts.Width = 400
	}
	if opts.Height <= 0 {
		opts.Height = 300
	}
	win, err := app.NewWindow(opts)
	if err != nil {
		t.Fatalf("NewWindow(%+v): %v", opts, err)
	}
	t.Cleanup(func() { _ = win.Close() })
	return win
}

func requireAllWindowControlsInvalid(t *testing.T, win *Window) {
	t.Helper()
	checks := []struct {
		op   string
		call func() error
	}{
		{"Window.Minimize", win.Minimize},
		{"Window.Maximize", win.Maximize},
		{"Window.Restore", win.Restore},
		{"Window.Resize", func() error { return win.Resize(640, 480) }},
		{"Window.Focus", win.Focus},
		{"Window.Raise", win.Raise},
		{"Window.SetCursor", func() error { return win.SetCursor(CursorHand) }},
		{"Window.SetPointerCapture", func() error { return win.SetPointerCapture(true) }},
		{"Window.SetA11yEnabled", func() error { return win.SetA11yEnabled(true) }},
		{"Window.SetParent", func() error { return win.SetParent(nil, false) }},
		{"Window.SetModal", func() error { return win.SetModal(false) }},
		{"Window.PageZoom", func() error { _, err := win.PageZoom(); return err }},
		{"Window.PinchZoom", func() error { _, err := win.PinchZoom(); return err }},
		{"Window.SetPageZoom", func() error { return win.SetPageZoom(1) }},
		{"Window.SetPinchZoom", func() error { return win.SetPinchZoom(1) }},
		{"Window.ScaleInfo", func() error { _, err := win.ScaleInfo(); return err }},
		{"Window.DisplayInfo", func() error { _, err := win.DisplayInfo(); return err }},
		{"Window.PresentMode", func() error { _, err := win.PresentMode(); return err }},
		{"Window.QueryPresentMode", func() error { _, err := win.QueryPresentMode(PresentModeDefault); return err }},
	}
	for _, check := range checks {
		requireErrorStatusOp(t, check.call(), StatusInvalidHandle, check.op)
	}
}

func requireAllAppControlsInvalid(t *testing.T, app *App) {
	t.Helper()
	checks := []struct {
		op   string
		call func() error
	}{
		{"App.DisplayCount", func() error { _, err := app.DisplayCount(); return err }},
		{"App.DisplayInfo", func() error { _, err := app.DisplayInfo(0); return err }},
		{"App.ScaleInfo", func() error { _, err := app.ScaleInfo(); return err }},
		{"App.Resize", func() error { return app.Resize(640, 480, 640, 480, 1) }},
		{"App.PageZoom", func() error { _, err := app.PageZoom(); return err }},
		{"App.PinchZoom", func() error { _, err := app.PinchZoom(); return err }},
		{"App.SetPageZoom", func() error { return app.SetPageZoom(1) }},
		{"App.SetPinchZoom", func() error { return app.SetPinchZoom(1) }},
	}
	for _, check := range checks {
		requireErrorStatusOp(t, check.call(), StatusInvalidHandle, check.op)
	}
}

func TestPresentModeCursorAndDisplayConstants(t *testing.T) {
	if PresentModeDefault != 0 || PresentModeVSync != 1 || PresentModeMailbox != 2 ||
		PresentModeImmediate != 3 {
		t.Fatal("PresentMode constants do not mirror wy_present_mode")
	}
	if PresentModeDefault.String() != "default" || PresentModeVSync.String() != "vsync" ||
		PresentModeMailbox.String() != "mailbox" || PresentModeImmediate.String() != "immediate" ||
		PresentMode(99).String() != "present_mode" {
		t.Fatal("unexpected PresentMode strings")
	}
	if WindowDisplayPrimary != 0xffffffff {
		t.Fatalf("WindowDisplayPrimary = 0x%x, want 0xffffffff", WindowDisplayPrimary)
	}
	cursors := []struct {
		cursor Cursor
		want   int32
	}{
		{CursorAuto, 0},
		{CursorArrow, 1},
		{CursorIBeam, 2},
		{CursorHand, 3},
		{CursorCrosshair, 4},
		{CursorResizeHorizontal, 5},
		{CursorResizeVertical, 6},
		{CursorMove, 7},
		{CursorNotAllowed, 8},
		{CursorHidden, 9},
	}
	for _, tc := range cursors {
		if int32(tc.cursor) != tc.want {
			t.Fatalf("cursor constant = %d, want %d", tc.cursor, tc.want)
		}
	}
	if cabi.SizeofDisplayInfo != 48 {
		t.Fatalf("SizeofDisplayInfo = %d, want 48", cabi.SizeofDisplayInfo)
	}
	raw := cabi.DisplayInfo{
		StructSize: cabi.SizeofDisplayInfo,
		Index:      2,
		Primary:    1,
		Bounds:     cabi.Rect{X: 1, Y: 2, W: 300, H: 400},
		WorkArea:   cabi.Rect{X: 3, Y: 4, W: 500, H: 600},
		Scale:      1.25,
	}
	got := displayInfoFromC(raw)
	want := DisplayInfo{
		Index:    2,
		Primary:  true,
		Bounds:   Rect{X: 1, Y: 2, W: 300, H: 400},
		WorkArea: Rect{X: 3, Y: 4, W: 500, H: 600},
		Scale:    1.25,
	}
	if got != want {
		t.Fatalf("displayInfoFromC = %+v, want %+v", got, want)
	}
}

func TestHeadlessWindowControlsAndZoom(t *testing.T) {
	app := newHeadlessTestApp(t)
	if count, err := app.DisplayCount(); err != nil || count != 0 {
		t.Fatalf("headless DisplayCount = %d, err=%v; want 0, nil", count, err)
	}
	if _, err := app.DisplayInfo(0); err == nil {
		t.Fatal("headless DisplayInfo should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.DisplayInfo")
	}
	win := newHeadlessTestWindow(t, app)

	unsupported := []struct {
		op   string
		call func() error
	}{
		{"Window.Minimize", win.Minimize},
		{"Window.Maximize", win.Maximize},
		{"Window.Restore", win.Restore},
		{"Window.Resize", func() error { return win.Resize(640, 480) }},
		{"Window.Focus", win.Focus},
		{"Window.Raise", win.Raise},
		{"Window.SetCursor", func() error { return win.SetCursor(CursorHand) }},
		{"Window.SetPointerCapture", func() error { return win.SetPointerCapture(true) }},
		{"Window.SetA11yEnabled", func() error { return win.SetA11yEnabled(true) }},
		{"Window.SetA11yEnabled", func() error { return win.SetA11yEnabled(false) }},
		{"Window.SetParent", func() error { return win.SetParent(nil, false) }},
		{"Window.SetModal", func() error { return win.SetModal(false) }},
		{"Window.DisplayInfo", func() error { _, err := win.DisplayInfo(); return err }},
		{"Window.PresentMode", func() error { _, err := win.PresentMode(); return err }},
		{"Window.QueryPresentMode", func() error {
			_, err := win.QueryPresentMode(PresentModeDefault)
			return err
		}},
	}
	for _, check := range unsupported {
		requireErrorStatusOp(t, check.call(), StatusUnsupported, check.op)
	}

	// Headless windows share the application context scene; scale info and
	// page/pinch zoom remain available.
	appScale, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("App.ScaleInfo: %v", err)
	}
	winScale, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("Window.ScaleInfo: %v", err)
	}
	if appScale.LayoutWidth != 800 || appScale.LayoutHeight != 600 ||
		appScale.PhysicalWidth != 800 || appScale.PhysicalHeight != 600 ||
		appScale.DeviceScale != 1 || appScale.PageZoom != 1 || appScale.PinchZoom != 1 {
		t.Fatalf("initial app scale info = %+v", appScale)
	}
	if winScale.LayoutWidth != 800 || winScale.LayoutHeight != 600 {
		t.Fatalf("initial window scale info = %+v", winScale)
	}
	if z, err := app.PageZoom(); err != nil || z != 1 {
		t.Fatalf("initial App.PageZoom = %v, err=%v", z, err)
	}
	if z, err := app.PinchZoom(); err != nil || z != 1 {
		t.Fatalf("initial App.PinchZoom = %v, err=%v", z, err)
	}
	if z, err := win.PageZoom(); err != nil || z != 1 {
		t.Fatalf("initial Window.PageZoom = %v, err=%v", z, err)
	}
	if z, err := win.PinchZoom(); err != nil || z != 1 {
		t.Fatalf("initial Window.PinchZoom = %v, err=%v", z, err)
	}

	box := NewContainer(win.Root(), NewStyle().WidthPercent(100).Height(24))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := box.Layout()
	if err != nil || rect.W != 800 {
		t.Fatalf("layout before page zoom = %+v, err=%v", rect, err)
	}
	beforeZoom, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo before zoom: %v", err)
	}

	if err := app.SetPageZoom(2); err != nil {
		t.Fatalf("App.SetPageZoom(2): %v", err)
	}
	if z, err := app.PageZoom(); err != nil || z != 2 {
		t.Fatalf("App.PageZoom after set = %v, err=%v", z, err)
	}
	if z, err := win.PageZoom(); err != nil || z != 2 {
		t.Fatalf("Window.PageZoom after set = %v, err=%v", z, err)
	}
	zoomed, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("Window.ScaleInfo after page zoom: %v", err)
	}
	if zoomed.LayoutWidth != 400 || zoomed.LayoutHeight != 300 ||
		zoomed.PhysicalWidth != 800 || zoomed.PhysicalHeight != 600 ||
		zoomed.DeviceScale != 1 || zoomed.PageZoom != 2 || zoomed.PinchZoom != 1 ||
		zoomed.RenderScale != 2 {
		t.Fatalf("scale info after page zoom = %+v", zoomed)
	}
	if zoomed.ScaleEpoch <= beforeZoom.ScaleEpoch {
		t.Fatalf("ScaleEpoch did not advance: before=%d after=%d", beforeZoom.ScaleEpoch, zoomed.ScaleEpoch)
	}
	// Equal zoom is idempotent and keeps the scale epoch.
	if err := app.SetPageZoom(2); err != nil {
		t.Fatalf("idempotent SetPageZoom: %v", err)
	}
	idem, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after idempotent page zoom: %v", err)
	}
	if idem.ScaleEpoch != zoomed.ScaleEpoch {
		t.Fatalf("idempotent page zoom changed ScaleEpoch: %d -> %d", zoomed.ScaleEpoch, idem.ScaleEpoch)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after page zoom: %v", err)
	}
	rect, err = box.Layout()
	if err != nil || rect.W != 400 {
		t.Fatalf("layout after page zoom = %+v, err=%v, want width 400", rect, err)
	}

	if err := win.SetPinchZoom(1.5); err != nil {
		t.Fatalf("Window.SetPinchZoom(1.5): %v", err)
	}
	if z, err := win.PinchZoom(); err != nil || z != 1.5 {
		t.Fatalf("Window.PinchZoom after set = %v, err=%v", z, err)
	}
	if z, err := app.PinchZoom(); err != nil || z != 1.5 {
		t.Fatalf("App.PinchZoom after set = %v, err=%v", z, err)
	}
	pinched, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after pinch zoom: %v", err)
	}
	if pinched.LayoutWidth != 400 || pinched.LayoutHeight != 300 ||
		pinched.PinchZoom != 1.5 || pinched.PageZoom != 2 || pinched.RenderScale != 3 {
		t.Fatalf("scale info after pinch zoom = %+v", pinched)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after pinch zoom: %v", err)
	}
	rect, err = box.Layout()
	if err != nil || rect.W != 400 {
		t.Fatalf("layout after pinch zoom = %+v, err=%v, want unchanged width 400", rect, err)
	}

	for _, bad := range []float32{0.09, 8.01, float32(math.NaN()), float32(math.Inf(1)), float32(math.Inf(-1))} {
		requireErrorStatusOp(t, app.SetPageZoom(bad), StatusInvalidArgument, "App.SetPageZoom")
		requireErrorStatusOp(t, app.SetPinchZoom(bad), StatusInvalidArgument, "App.SetPinchZoom")
		requireErrorStatusOp(t, win.SetPageZoom(bad), StatusInvalidArgument, "Window.SetPageZoom")
		requireErrorStatusOp(t, win.SetPinchZoom(bad), StatusInvalidArgument, "Window.SetPinchZoom")
	}
	if z, _ := win.PageZoom(); z != 2 {
		t.Fatalf("page zoom changed after invalid input: %v", z)
	}
	if z, _ := win.PinchZoom(); z != 1.5 {
		t.Fatalf("pinch zoom changed after invalid input: %v", z)
	}

	// Context resize updates logical/physical viewport and device scale.
	if err := app.SetPageZoom(1); err != nil {
		t.Fatalf("reset page zoom: %v", err)
	}
	if err := app.SetPinchZoom(1); err != nil {
		t.Fatalf("reset pinch zoom: %v", err)
	}
	if err := app.Resize(640, 480, 1280, 960, 2); err != nil {
		t.Fatalf("App.Resize: %v", err)
	}
	resized, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after resize: %v", err)
	}
	if resized.LayoutWidth != 640 || resized.LayoutHeight != 480 ||
		resized.PhysicalWidth != 1280 || resized.PhysicalHeight != 960 ||
		resized.DeviceScale != 2 || resized.PageZoom != 1 || resized.PinchZoom != 1 ||
		resized.RenderScale != 2 || resized.ContentOffsetX != 0 || resized.ContentOffsetY != 0 {
		t.Fatalf("scale info after resize = %+v", resized)
	}
	// content_scale 0 keeps the current device scale.
	if err := app.Resize(640, 480, 1280, 960, 0); err != nil {
		t.Fatalf("App.Resize(zero scale): %v", err)
	}
	if kept, err := win.ScaleInfo(); err != nil || kept.DeviceScale != 2 {
		t.Fatalf("ScaleInfo after zero scale resize = %+v, err=%v", kept, err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit after resize: %v", err)
	}
	rect, err = box.Layout()
	if err != nil || rect.W != 640 {
		t.Fatalf("layout after resize = %+v, err=%v, want width 640", rect, err)
	}
	invalidResize := []struct {
		lw, lh, pw, ph int32
		scale          float32
	}{
		{0, 480, 1280, 960, 1},
		{640, 0, 1280, 960, 1},
		{640, 480, 0, 960, 1},
		{640, 480, 1280, 0, 1},
		{640, 480, 1280, 960, float32(math.NaN())},
		{640, 480, 1280, 960, float32(math.Inf(1))},
		{640, 480, 1280, 960, -1},
	}
	for _, bad := range invalidResize {
		requireErrorStatusOp(t,
			app.Resize(bad.lw, bad.lh, bad.pw, bad.ph, bad.scale),
			StatusInvalidArgument, "App.Resize")
	}
}

func TestAppAndWindowControlsInvalidHandles(t *testing.T) {
	var nilApp *App
	requireAllAppControlsInvalid(t, nilApp)
	var nilWindow *Window
	requireAllWindowControlsInvalid(t, nilWindow)

	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	if err := win.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	requireAllWindowControlsInvalid(t, win)
	if count, err := app.DisplayCount(); err != nil || count != 0 {
		t.Fatalf("live App.DisplayCount after window close = %d, err=%v", count, err)
	}
	app.Close()
	requireAllAppControlsInvalid(t, app)
	requireAllWindowControlsInvalid(t, win)
}

func TestFakeWindowStateAndInputControls(t *testing.T) {
	resetFakeControlState()
	app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 400, Height: 300})
	win := newFakeControlWindow(t, app, WindowOptions{Title: "main"})
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	info, err := win.ScaleInfo()
	if err != nil || info.LayoutWidth != 400 || info.LayoutHeight != 300 || info.LayoutPasses == 0 {
		t.Fatalf("initial Window.ScaleInfo = %+v, err=%v", info, err)
	}

	if err := win.Minimize(); err != nil {
		t.Fatalf("Minimize: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.minimizeCalls != 1 {
			t.Fatalf("minimizeCalls = %d, want 1", s.minimizeCalls)
		}
	})
	metrics, err := win.Metrics()
	if err != nil || !metrics.Minimized {
		t.Fatalf("Metrics after Minimize = %+v, err=%v", metrics, err)
	}
	if err := win.Restore(); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.restoreCalls != 1 {
			t.Fatalf("restoreCalls = %d, want 1", s.restoreCalls)
		}
	})
	metrics, err = win.Metrics()
	if err != nil || metrics.Minimized || metrics.Maximized {
		t.Fatalf("Metrics after Restore = %+v, err=%v", metrics, err)
	}
	if err := win.Maximize(); err != nil {
		t.Fatalf("Maximize: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.maximizeCalls != 1 {
			t.Fatalf("maximizeCalls = %d, want 1", s.maximizeCalls)
		}
	})
	metrics, err = win.Metrics()
	if err != nil || !metrics.Maximized || metrics.Minimized {
		t.Fatalf("Metrics after Maximize = %+v, err=%v", metrics, err)
	}
	if err := win.Restore(); err != nil {
		t.Fatalf("Restore after maximize: %v", err)
	}

	if err := win.Resize(640, 480); err != nil {
		t.Fatalf("Resize: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.resizeCalls != 1 || s.lastResizeW != 640 || s.lastResizeH != 480 {
			t.Fatalf("resize state = calls %d %dx%d", s.resizeCalls, s.lastResizeW, s.lastResizeH)
		}
	})
	metrics, err = win.Metrics()
	if err != nil || metrics.LogicalWidth != 640 || metrics.LogicalHeight != 480 ||
		metrics.PixelWidth != 640 || metrics.PixelHeight != 480 {
		t.Fatalf("Metrics after Resize = %+v, err=%v", metrics, err)
	}
	info, err = win.ScaleInfo()
	if err != nil || info.LayoutWidth != 640 || info.LayoutHeight != 480 ||
		info.PhysicalWidth != 640 || info.PhysicalHeight != 480 {
		t.Fatalf("ScaleInfo after Resize = %+v, err=%v", info, err)
	}
	for _, size := range [][2]int32{{0, 480}, {640, 0}, {-1, 480}, {640, -1}, {100000, 480}} {
		requireErrorStatusOp(t, win.Resize(size[0], size[1]), StatusInvalidArgument, "Window.Resize")
	}
	withFakeControl(func(s *fakeControlState) {
		if s.resizeCalls != 1 {
			t.Fatalf("invalid Resize reached adapter: calls=%d", s.resizeCalls)
		}
	})

	other := newFakeControlWindow(t, app, WindowOptions{Title: "other", Width: 320, Height: 240})
	if err := win.Focus(); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.focusCalls != 1 {
			t.Fatalf("focusCalls = %d, want 1", s.focusCalls)
		}
	})
	metrics, err = win.Metrics()
	if err != nil || !metrics.Focused {
		t.Fatalf("Metrics after Focus = %+v, err=%v", metrics, err)
	}
	if err := other.Focus(); err != nil {
		t.Fatalf("other Focus: %v", err)
	}
	winMetrics, err := win.Metrics()
	if err != nil || winMetrics.Focused {
		t.Fatalf("win Metrics after other Focus = %+v, err=%v", winMetrics, err)
	}
	otherMetrics, err := other.Metrics()
	if err != nil || !otherMetrics.Focused {
		t.Fatalf("other Metrics after Focus = %+v, err=%v", otherMetrics, err)
	}
	if err := win.Raise(); err != nil {
		t.Fatalf("Raise: %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.focusCalls != 2 || s.raiseCalls != 1 {
			t.Fatalf("focusCalls=%d raiseCalls=%d, want 2 and 1", s.focusCalls, s.raiseCalls)
		}
		s.failFocus = true
		s.failRaise = true
	})
	requireErrorStatusOp(t, win.Focus(), StatusUnsupported, "Window.Focus")
	requireErrorStatusOp(t, win.Raise(), StatusUnsupported, "Window.Raise")
	withFakeControl(func(s *fakeControlState) {
		s.failFocus = false
		s.failRaise = false
	})

	if err := win.SetCursor(CursorHand); err != nil {
		t.Fatalf("SetCursor(hand): %v", err)
	}
	if err := win.SetCursor(CursorHidden); err != nil {
		t.Fatalf("SetCursor(hidden): %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.cursorCalls != 2 || s.lastCursor != int32(CursorHidden) {
			t.Fatalf("cursor state = calls %d last %d", s.cursorCalls, s.lastCursor)
		}
	})
	requireErrorStatusOp(t, win.SetCursor(Cursor(-1)), StatusInvalidArgument, "Window.SetCursor")
	requireErrorStatusOp(t, win.SetCursor(Cursor(10)), StatusInvalidArgument, "Window.SetCursor")
	withFakeControl(func(s *fakeControlState) {
		if s.cursorCalls != 2 {
			t.Fatalf("invalid cursor reached adapter: calls=%d", s.cursorCalls)
		}
		s.failCursor = true
	})
	requireErrorStatusOp(t, win.SetCursor(CursorArrow), StatusUnsupported, "Window.SetCursor")
	withFakeControl(func(s *fakeControlState) { s.failCursor = false })

	if err := win.SetPointerCapture(true); err != nil {
		t.Fatalf("SetPointerCapture(true): %v", err)
	}
	if err := win.SetPointerCapture(false); err != nil {
		t.Fatalf("SetPointerCapture(false): %v", err)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.captureCalls != 2 || s.lastCapture {
			t.Fatalf("capture state = calls %d last %v", s.captureCalls, s.lastCapture)
		}
		s.failPointerCapture = true
	})
	requireErrorStatusOp(t, win.SetPointerCapture(true), StatusUnsupported, "Window.SetPointerCapture")
	withFakeControl(func(s *fakeControlState) { s.failPointerCapture = false })

	if err := win.SetA11yEnabled(false); err != nil {
		t.Fatalf("SetA11yEnabled(false): %v", err)
	}
	structured := requireErrorStatusOp(t, win.SetA11yEnabled(true), StatusUnsupported, "Window.SetA11yEnabled")
	if structured.Message == "" {
		t.Fatal("unsupported a11y error did not carry a context message")
	}
}

func TestFakeWindowParentAndModal(t *testing.T) {
	t.Run("parent modal transitions and validation", func(t *testing.T) {
		resetFakeControlState()
		app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 400, Height: 300})
		parent := newFakeControlWindow(t, app, WindowOptions{Title: "parent"})
		child := newFakeControlWindow(t, app, WindowOptions{Title: "child", Width: 200, Height: 150})

		requireErrorStatusOp(t, child.SetModal(true), StatusInvalidState, "Window.SetModal")

		closed := newFakeControlWindow(t, app, WindowOptions{Title: "closed"})
		if err := closed.Close(); err != nil {
			t.Fatalf("close parent: %v", err)
		}
		requireErrorStatusOp(t, child.SetParent(closed, false), StatusInvalidArgument, "Window.SetParent")
		requireErrorStatusOp(t, child.SetParent(nil, true), StatusInvalidArgument, "Window.SetParent")
		withFakeControl(func(s *fakeControlState) {
			if s.parentCalls != 0 || s.modalCalls != 0 {
				t.Fatalf("invalid parent reached adapter: parent=%d modal=%d", s.parentCalls, s.modalCalls)
			}
		})

		if err := child.SetParent(parent, false); err != nil {
			t.Fatalf("SetParent(parent, false): %v", err)
		}
		withFakeControl(func(s *fakeControlState) {
			if s.parentCalls != 1 || s.lastParentWin == 0 || s.lastParentArg == 0 ||
				s.lastParentWin == s.lastParentArg {
				t.Fatalf("parent state = calls %d win=%d target=%d", s.parentCalls, s.lastParentWin, s.lastParentArg)
			}
			if s.modalCalls != 1 || s.lastModal {
				t.Fatalf("modal state after SetParent(false) = calls %d modal=%v", s.modalCalls, s.lastModal)
			}
		})
		if err := child.SetParent(parent, true); err != nil {
			t.Fatalf("SetParent(parent, true): %v", err)
		}
		withFakeControl(func(s *fakeControlState) {
			if s.parentCalls != 2 || s.modalCalls != 2 || !s.lastModal {
				t.Fatalf("parent modal state = parent %d modal %d/%v", s.parentCalls, s.modalCalls, s.lastModal)
			}
		})
		if err := child.SetModal(false); err != nil {
			t.Fatalf("SetModal(false): %v", err)
		}
		if err := child.SetModal(true); err != nil {
			t.Fatalf("SetModal(true): %v", err)
		}
		withFakeControl(func(s *fakeControlState) {
			if s.modalCalls != 4 || !s.lastModal {
				t.Fatalf("SetModal calls=%d last=%v", s.modalCalls, s.lastModal)
			}
		})
		if err := child.SetParent(nil, false); err != nil {
			t.Fatalf("SetParent(nil, false): %v", err)
		}
		withFakeControl(func(s *fakeControlState) {
			if s.parentCalls != 3 || s.lastParentArg != 0 || s.modalCalls != 5 || s.lastModal {
				t.Fatalf("detach state = parent %d target %d modal %d/%v",
					s.parentCalls, s.lastParentArg, s.modalCalls, s.lastModal)
			}
		})
		requireErrorStatusOp(t, child.SetModal(true), StatusInvalidState, "Window.SetModal")
		withFakeControl(func(s *fakeControlState) {
			if s.modalCalls != 5 {
				t.Fatalf("invalid SetModal reached adapter: calls=%d", s.modalCalls)
			}
			s.failSetParent = true
		})
		requireErrorStatusOp(t, child.SetParent(parent, false), StatusUnsupported, "Window.SetParent")
		withFakeControl(func(s *fakeControlState) {
			if s.parentCalls != 4 || s.modalCalls != 5 {
				t.Fatalf("failed parent call state = parent %d modal %d", s.parentCalls, s.modalCalls)
			}
			s.failSetParent = false
			s.failSetModal = true
		})
		requireErrorStatusOp(t, child.SetParent(parent, true), StatusUnsupported, "Window.SetParent")
		requireErrorStatusOp(t, child.SetModal(true), StatusUnsupported, "Window.SetModal")
		withFakeControl(func(s *fakeControlState) {
			s.failSetModal = false
		})
		if err := child.SetParent(nil, false); err != nil {
			t.Fatalf("final detach: %v", err)
		}
	})

	t.Run("adapter without control routes returns native unsupported", func(t *testing.T) {
		resetFakeControlState()
		app := newFakeControlApp(t, testNoControlPlatformID, AppOptions{Width: 400, Height: 300})
		w1 := newFakeControlWindow(t, app, WindowOptions{Title: "minimal-1"})
		w2 := newFakeControlWindow(t, app, WindowOptions{Title: "minimal-2", Width: 320, Height: 240})

		requireErrorStatusOp(t, w1.Resize(500, 400), StatusUnsupported, "Window.Resize")
		requireErrorStatusOp(t, w1.Focus(), StatusUnsupported, "Window.Focus")
		requireErrorStatusOp(t, w1.Raise(), StatusUnsupported, "Window.Raise")
		requireErrorStatusOp(t, w1.SetCursor(CursorHand), StatusUnsupported, "Window.SetCursor")
		requireErrorStatusOp(t, w1.SetPointerCapture(true), StatusUnsupported, "Window.SetPointerCapture")
		requireErrorStatusOp(t, w1.SetParent(w2, false), StatusUnsupported, "Window.SetParent")
		requireErrorStatusOp(t, w1.SetModal(false), StatusUnsupported, "Window.SetModal")
		requireErrorStatusOp(t, func() error { _, err := w1.DisplayInfo(); return err }(),
			StatusUnsupported, "Window.DisplayInfo")
		if err := w1.SetA11yEnabled(false); err != nil {
			t.Fatalf("SetA11yEnabled(false): %v", err)
		}
		requireErrorStatusOp(t, w1.SetA11yEnabled(true), StatusUnsupported, "Window.SetA11yEnabled")

		if count, err := app.DisplayCount(); err != nil || count != 0 {
			t.Fatalf("minimal DisplayCount = %d, err=%v", count, err)
		}
		requireErrorStatusOp(t, func() error { _, err := app.DisplayInfo(0); return err }(),
			StatusInvalidArgument, "App.DisplayInfo")

		mode, err := w1.PresentMode()
		if err != nil || mode != PresentModeDefault {
			t.Fatalf("minimal PresentMode = %v, err=%v", mode, err)
		}
		if ok, err := w1.QueryPresentMode(PresentModeDefault); err != nil || !ok {
			t.Fatalf("minimal QueryPresentMode(default) = %v, err=%v", ok, err)
		}
		if ok, err := w1.QueryPresentMode(PresentModeVSync); err != nil || !ok {
			t.Fatalf("minimal QueryPresentMode(vsync) = %v, err=%v", ok, err)
		}
		if ok, err := w1.QueryPresentMode(PresentModeMailbox); err != nil || ok {
			t.Fatalf("minimal QueryPresentMode(mailbox) = %v, err=%v, want false/nil", ok, err)
		}
		requireErrorStatusOp(t, func() error { _, err := w1.QueryPresentMode(PresentMode(99)); return err }(),
			StatusInvalidArgument, "Window.QueryPresentMode")
		_, err = app.NewWindow(WindowOptions{Title: "bad-mode", Width: 320, Height: 240, PresentMode: PresentModeMailbox})
		requireErrorStatusOp(t, err, StatusUnsupported, "wy_window_create")
	})
}

func TestFakeWindowPresentModeSelectionAndQuery(t *testing.T) {
	t.Run("per-window query and explicit selection", func(t *testing.T) {
		resetFakeControlState()
		app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 400, Height: 300})
		win := newFakeControlWindow(t, app, WindowOptions{Title: "default-mode"})
		mode, err := win.PresentMode()
		if err != nil || mode != PresentModeDefault {
			t.Fatalf("default PresentMode = %v, err=%v", mode, err)
		}
		// NewWindow queries the adapter's present-mode route during surface
		// creation; reset counters before probing explicit modes.
		withFakeControl(func(s *fakeControlState) {
			s.queryCalls = 0
			s.lastQueryMode = -1
			s.queryModes = map[PresentMode]bool{
				PresentModeDefault: true,
				PresentModeVSync:   true,
				PresentModeMailbox: true,
			}
		})
		cases := []struct {
			mode PresentMode
			want bool
		}{
			{PresentModeDefault, true},
			{PresentModeVSync, true},
			{PresentModeMailbox, true},
			{PresentModeImmediate, false},
		}
		for _, tc := range cases {
			got, err := win.QueryPresentMode(tc.mode)
			if err != nil || got != tc.want {
				t.Fatalf("QueryPresentMode(%v) = %v, err=%v; want %v", tc.mode, got, err, tc.want)
			}
		}
		withFakeControl(func(s *fakeControlState) {
			if s.queryCalls != len(cases) || s.lastQueryMode != int32(PresentModeImmediate) {
				t.Fatalf("query state calls=%d last=%d", s.queryCalls, s.lastQueryMode)
			}
		})
		requireErrorStatusOp(t, func() error { _, err := win.QueryPresentMode(PresentMode(99)); return err }(),
			StatusInvalidArgument, "Window.QueryPresentMode")
		withFakeControl(func(s *fakeControlState) {
			if s.queryCalls != len(cases) {
				t.Fatalf("invalid mode reached adapter: calls=%d", s.queryCalls)
			}
			s.queryModes[PresentModeImmediate] = false
		})

		mailbox, err := app.NewWindow(WindowOptions{
			Title: "mailbox", Width: 320, Height: 240, PresentMode: PresentModeMailbox,
		})
		if err != nil {
			t.Fatalf("NewWindow(mailbox): %v", err)
		}
		t.Cleanup(func() { _ = mailbox.Close() })
		mode, err = mailbox.PresentMode()
		if err != nil || mode != PresentModeMailbox {
			t.Fatalf("mailbox PresentMode = %v, err=%v", mode, err)
		}
		withFakeControl(func(s *fakeControlState) {
			found := false
			for _, w := range s.windows {
				if w.title == "mailbox" {
					found = true
					if w.presentMode != int32(PresentModeMailbox) {
						t.Fatalf("adapter create_window present_mode = %d, want %d",
							w.presentMode, int32(PresentModeMailbox))
					}
				}
			}
			if !found {
				t.Fatal("mailbox window not recorded by fake adapter")
			}
		})

		_, err = app.NewWindow(WindowOptions{
			Title: "immediate", Width: 320, Height: 240, PresentMode: PresentModeImmediate,
		})
		requireErrorStatusOp(t, err, StatusUnsupported, "wy_window_create")
		_, err = app.NewWindow(WindowOptions{
			Title: "invalid-mode", Width: 320, Height: 240, PresentMode: PresentMode(9),
		})
		requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_window_create")
		// Existing windows remain usable after failed creation.
		if mode, err := mailbox.PresentMode(); err != nil || mode != PresentModeMailbox {
			t.Fatalf("mailbox PresentMode after failures = %v, err=%v", mode, err)
		}
	})

	t.Run("context default present mode and validation", func(t *testing.T) {
		resetFakeControlState()
		app := newFakeControlApp(t, testControlPlatformID, AppOptions{
			Width: 400, Height: 300, PresentMode: PresentModeVSync,
		})
		win := newFakeControlWindow(t, app, WindowOptions{Title: "inherited-mode"})
		mode, err := win.PresentMode()
		if err != nil || mode != PresentModeVSync {
			t.Fatalf("inherited PresentMode = %v, err=%v; want vsync", mode, err)
		}
		withFakeControl(func(s *fakeControlState) {
			for _, w := range s.windows {
				if w.title == "inherited-mode" && w.presentMode != int32(PresentModeVSync) {
					t.Fatalf("adapter create_window present_mode = %d, want %d",
						w.presentMode, int32(PresentModeVSync))
				}
			}
		})
		app.Close()
		resetFakeControlState()
		_, err = NewApp(AppOptions{
			Width: 400, Height: 300, Headless: false, Renderer: RendererSoftware,
			PlatformID: testControlPlatformID, PresentMode: PresentMode(9),
		})
		requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_context_create_ex")
	})
}

func TestFakeWindowDisplayAndZoom(t *testing.T) {
	resetFakeControlState()
	app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 400, Height: 300})
	win := newFakeControlWindow(t, app, WindowOptions{Title: "zoom-display"})
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	scale, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("Window.ScaleInfo: %v", err)
	}
	if scale.LayoutWidth != 400 || scale.LayoutHeight != 300 ||
		scale.PhysicalWidth != 400 || scale.PhysicalHeight != 300 ||
		scale.DeviceScale != 1 || scale.PageZoom != 1 || scale.PinchZoom != 1 ||
		scale.RenderScale != 1 || scale.LayoutPasses == 0 {
		t.Fatalf("initial native scale info = %+v", scale)
	}
	appScale, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("App.ScaleInfo: %v", err)
	}
	if appScale.LayoutWidth != 400 || appScale.LayoutHeight != 300 ||
		appScale.PhysicalWidth != 400 || appScale.PhysicalHeight != 300 {
		t.Fatalf("initial App.ScaleInfo = %+v", appScale)
	}

	if err := win.SetPageZoom(2); err != nil {
		t.Fatalf("Window.SetPageZoom(2): %v", err)
	}
	if z, err := win.PageZoom(); err != nil || z != 2 {
		t.Fatalf("Window.PageZoom = %v, err=%v", z, err)
	}
	scaled, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after page zoom: %v", err)
	}
	if scaled.LayoutWidth != 200 || scaled.LayoutHeight != 150 ||
		scaled.PhysicalWidth != 400 || scaled.PhysicalHeight != 300 ||
		scaled.PageZoom != 2 || scaled.RenderScale != 2 {
		t.Fatalf("native scale info after page zoom = %+v", scaled)
	}
	if scaled.ScaleEpoch <= scale.ScaleEpoch {
		t.Fatalf("ScaleEpoch did not advance: %d -> %d", scale.ScaleEpoch, scaled.ScaleEpoch)
	}
	if err := win.SetPinchZoom(0.5); err != nil {
		t.Fatalf("Window.SetPinchZoom(0.5): %v", err)
	}
	if z, err := win.PinchZoom(); err != nil || z != 0.5 {
		t.Fatalf("Window.PinchZoom = %v, err=%v", z, err)
	}
	pinched, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after pinch zoom: %v", err)
	}
	if pinched.LayoutWidth != 200 || pinched.LayoutHeight != 150 ||
		pinched.PageZoom != 2 || pinched.PinchZoom != 0.5 || pinched.RenderScale != 1 {
		t.Fatalf("native scale info after pinch zoom = %+v", pinched)
	}
	for _, bad := range []float32{0.09, 8.01, float32(math.NaN()), float32(math.Inf(1))} {
		requireErrorStatusOp(t, win.SetPageZoom(bad), StatusInvalidArgument, "Window.SetPageZoom")
		requireErrorStatusOp(t, win.SetPinchZoom(bad), StatusInvalidArgument, "Window.SetPinchZoom")
	}
	if z, _ := win.PageZoom(); z != 2 {
		t.Fatalf("page zoom changed after invalid input: %v", z)
	}
	if z, _ := win.PinchZoom(); z != 0.5 {
		t.Fatalf("pinch zoom changed after invalid input: %v", z)
	}
	if err := win.Resize(640, 480); err != nil {
		t.Fatalf("Resize with zoom: %v", err)
	}
	afterResize, err := win.ScaleInfo()
	if err != nil {
		t.Fatalf("ScaleInfo after resize: %v", err)
	}
	if afterResize.PhysicalWidth != 640 || afterResize.PhysicalHeight != 480 ||
		afterResize.LayoutWidth != 320 || afterResize.LayoutHeight != 240 ||
		afterResize.PageZoom != 2 || afterResize.PinchZoom != 0.5 || afterResize.RenderScale != 1 {
		t.Fatalf("native scale info after resize = %+v", afterResize)
	}

	count, err := app.DisplayCount()
	if err != nil || count != 2 {
		t.Fatalf("DisplayCount = %d, err=%v; want 2, nil", count, err)
	}
	primary, err := app.DisplayInfo(0)
	if err != nil {
		t.Fatalf("DisplayInfo(0): %v", err)
	}
	if primary.Index != 0 || !primary.Primary ||
		primary.Bounds != (Rect{X: 0, Y: 0, W: 1920, H: 1080}) ||
		primary.WorkArea != (Rect{X: 0, Y: 0, W: 1920, H: 1040}) || primary.Scale != 1 {
		t.Fatalf("DisplayInfo(0) = %+v", primary)
	}
	secondary, err := app.DisplayInfo(1)
	if err != nil {
		t.Fatalf("DisplayInfo(1): %v", err)
	}
	if secondary.Index != 1 || secondary.Primary ||
		secondary.Bounds != (Rect{X: 1920, Y: 0, W: 2560, H: 1440}) ||
		secondary.WorkArea != (Rect{X: 1920, Y: 40, W: 2560, H: 1400}) || secondary.Scale != 1.5 {
		t.Fatalf("DisplayInfo(1) = %+v", secondary)
	}
	requireErrorStatusOp(t, func() error { _, err := app.DisplayInfo(2); return err }(),
		StatusInvalidArgument, "App.DisplayInfo")
	windowDisplay, err := win.DisplayInfo()
	if err != nil {
		t.Fatalf("Window.DisplayInfo: %v", err)
	}
	if windowDisplay != secondary {
		t.Fatalf("Window.DisplayInfo = %+v, want %+v", windowDisplay, secondary)
	}
	withFakeControl(func(s *fakeControlState) {
		if s.windowDispCalls == 0 {
			t.Fatal("Window.DisplayInfo did not call adapter window_display")
		}
	})
}
