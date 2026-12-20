// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

const (
	testSurfacePlatformID           = "go-wenyi-surface-test"
	testSurfaceNoSoftwarePlatformID = "go-wenyi-surface-no-software-test"

	testSurfaceCapabilityWindow          uint32 = 1 << 0
	testSurfaceCapabilitySurface         uint32 = 1 << 2
	testSurfaceCapabilitySoftwarePresent uint32 = 1 << 6
	testSurfaceCapabilityPresentMode     uint32 = 1 << 20
)

type fakeSurfaceState struct {
	mu sync.Mutex

	windowWidth  int32
	windowHeight int32
	windowMode   int32
	title        string

	presentCalls  int
	presentWindow uintptr
	presentWidth  int32
	presentHeight int32
	presentStride int32
	failPresent   bool

	destroyCalls int
	destroyCount int

	queryCalls    int
	lastQueryMode int32
	modes         map[PresentMode]bool
}

var (
	fakeSurface             fakeSurfaceState
	fakeSurfaceWindowByte   byte
	fakeSurfaceNativeSlot   byte
	fakeSurfaceRegisterOnce sync.Once
	fakeSurfaceRegisterErr  error
)

func resetFakeSurfaceState() {
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fakeSurface.windowWidth = 0
	fakeSurface.windowHeight = 0
	fakeSurface.windowMode = 0
	fakeSurface.title = ""
	fakeSurface.presentCalls = 0
	fakeSurface.presentWindow = 0
	fakeSurface.presentWidth = 0
	fakeSurface.presentHeight = 0
	fakeSurface.presentStride = 0
	fakeSurface.failPresent = false
	fakeSurface.destroyCalls = 0
	fakeSurface.destroyCount = 0
	fakeSurface.queryCalls = 0
	fakeSurface.lastQueryMode = -1
	fakeSurface.modes = map[PresentMode]bool{
		PresentModeDefault: true,
		PresentModeVSync:   true,
		PresentModeMailbox: true,
	}
}

func withFakeSurface(fn func(*fakeSurfaceState)) {
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fn(&fakeSurface)
}

func fakeSurfacePresentSoftware(_ uintptr, window uintptr, pixels uintptr, width, height, stride int32) int {
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fakeSurface.presentCalls++
	fakeSurface.presentWindow = window
	fakeSurface.presentWidth = width
	fakeSurface.presentHeight = height
	fakeSurface.presentStride = stride
	_ = pixels
	if fakeSurface.failPresent {
		return 0
	}
	return 1
}

func fakeSurfaceCreateWindow(_ uintptr, desc *fakePlatformWindowDesc, out **byte) int {
	if desc == nil || out == nil {
		return 1
	}
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fakeSurface.windowWidth = desc.Width
	fakeSurface.windowHeight = desc.Height
	fakeSurface.windowMode = desc.PresentMode
	fakeSurface.title = cGoString(desc.Title)
	*out = &fakeSurfaceWindowByte
	return 0
}

func fakeSurfaceDestroyWindow(_ uintptr, _ uintptr) int            { return 1 }
func fakeSurfaceSetWindowTitle(_ uintptr, _ uintptr, _ *byte) int  { return 1 }
func fakeSurfaceShowWindow(_ uintptr, _ uintptr, _ int32) int      { return 1 }
func fakeSurfaceSetFullscreen(_ uintptr, _ uintptr, _ int32) int   { return 1 }
func fakeSurfaceResizeWindow(_ uintptr, _ uintptr, _, _ int32) int { return 1 }
func fakeSurfaceWindowMinimized(_ uintptr, _ uintptr) int          { return 0 }

func fakeSurfaceCreateSurface(_ uintptr, _ uintptr, out *fakeNativeSurface) int {
	if out == nil {
		return 1
	}
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	width, height := fakeSurface.windowWidth, fakeSurface.windowHeight
	if width <= 0 || height <= 0 {
		width, height = 400, 300
	}
	*out = fakeNativeSurface{
		StructSize:  uint32(unsafe.Sizeof(fakeNativeSurface{})),
		Window:      unsafe.Pointer(&fakeSurfaceNativeSlot),
		Display:     nil,
		Width:       width,
		Height:      height,
		Scale:       1,
		PresentMode: fakeSurface.windowMode,
	}
	return 0
}

func fakeSurfaceDestroy(_ uintptr, _ uintptr) int {
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fakeSurface.destroyCalls++
	return 1
}

func fakeSurfaceQueryPresentMode(_ uintptr, _ uintptr, mode int32) int {
	fakeSurface.mu.Lock()
	defer fakeSurface.mu.Unlock()
	fakeSurface.queryCalls++
	fakeSurface.lastQueryMode = mode
	if fakeSurface.modes[PresentMode(mode)] {
		return 1
	}
	return 0
}

func registerFakeSurfacePlatforms(t *testing.T) {
	t.Helper()
	fakeSurfaceRegisterOnce.Do(func() {
		if unsafe.Sizeof(fakePlatformAdapter{}) != 392 {
			fakeSurfaceRegisterErr = errors.New("fakePlatformAdapter size is not 392 bytes")
			return
		}
		api, err := ensureLoaded("")
		if err != nil {
			fakeSurfaceRegisterErr = err
			return
		}
		registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
		if err != nil {
			fakeSurfaceRegisterErr = err
			return
		}
		var register func(adapter unsafe.Pointer) int32
		purego.RegisterFunc(&register, registerAddr)

		presentSoftware := purego.NewCallback(fakeSurfacePresentSoftware)
		queryPresentMode := purego.NewCallback(fakeSurfaceQueryPresentMode)
		destroySurface := purego.NewCallback(fakeSurfaceDestroy)
		createWindow := purego.NewCallback(fakeSurfaceCreateWindow)
		destroyWindow := purego.NewCallback(fakeSurfaceDestroyWindow)
		setTitle := purego.NewCallback(fakeSurfaceSetWindowTitle)
		showWindow := purego.NewCallback(fakeSurfaceShowWindow)
		minimizeWindow := purego.NewCallback(fakeSurfaceDestroyWindow)
		restoreWindow := purego.NewCallback(fakeSurfaceDestroyWindow)
		maximizeWindow := purego.NewCallback(fakeSurfaceDestroyWindow)
		windowMinimized := purego.NewCallback(fakeSurfaceWindowMinimized)
		setFullscreen := purego.NewCallback(fakeSurfaceSetFullscreen)
		resizeWindow := purego.NewCallback(fakeSurfaceResizeWindow)
		createSurface := purego.NewCallback(fakeSurfaceCreateSurface)

		registerOne := func(id string, capabilities uint32, presentSoftwareCB uintptr) {
			idPtr, idBuf := cstr(id)
			adapter := fakePlatformAdapter{
				StructSize:       uint32(unsafe.Sizeof(fakePlatformAdapter{})),
				ABIVersion:       api.Version(),
				ID:               idPtr,
				Capabilities:     capabilities,
				CreateWindow:     createWindow,
				DestroyWindow:    destroyWindow,
				SetWindowTitle:   setTitle,
				ShowWindow:       showWindow,
				MinimizeWindow:   minimizeWindow,
				RestoreWindow:    restoreWindow,
				MaximizeWindow:   maximizeWindow,
				WindowMinimized:  windowMinimized,
				SetFullscreen:    setFullscreen,
				ResizeWindow:     resizeWindow,
				CreateSurface:    createSurface,
				DestroySurface:   destroySurface,
				PresentSoftware:  presentSoftwareCB,
				QueryPresentMode: queryPresentMode,
			}
			status := register(unsafe.Pointer(&adapter))
			runtime.KeepAlive(&adapter)
			runtime.KeepAlive(idBuf)
			if status != cabi.OK {
				fakeSurfaceRegisterErr = &Error{Op: "wy_register_platform_adapter", Status: Status(status)}
			}
		}

		registerOne(testSurfacePlatformID,
			testSurfaceCapabilityWindow|testSurfaceCapabilitySurface|
				testSurfaceCapabilitySoftwarePresent|testSurfaceCapabilityPresentMode,
			presentSoftware)
		if fakeSurfaceRegisterErr == nil {
			registerOne(testSurfaceNoSoftwarePlatformID,
				testSurfaceCapabilityWindow|testSurfaceCapabilitySurface|
					testSurfaceCapabilityPresentMode,
				0)
		}
	})
	if fakeSurfaceRegisterErr != nil {
		t.Fatalf("register fake surface platforms: %v", fakeSurfaceRegisterErr)
	}
}

func newFakeSurfaceApp(t *testing.T, platformID string, opts AppOptions) *App {
	t.Helper()
	registerFakeSurfacePlatforms(t)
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

// newFakeSurfaceNativeWindow registers an adapter-owned native surface handle
// through a hidden helper framework window so standalone wy_surface creation
// and presentation use a handle the C platform adapter can resolve.
func newFakeSurfaceNativeWindow(t *testing.T, app *App) unsafe.Pointer {
	t.Helper()
	win, err := app.NewWindow(WindowOptions{
		Title: "surface-helper", Width: 400, Height: 300, Show: false,
	})
	if err != nil {
		t.Fatalf("helper NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	return unsafe.Pointer(&fakeSurfaceNativeSlot)
}

func TestSurfaceDescDefaultsAndBinding(t *testing.T) {
	if cabi.SizeofSurfaceDesc != 40 || unsafe.Sizeof(cabi.SurfaceDesc{}) != 40 {
		t.Fatalf("wy_surface_desc size = %d/%d, want 40",
			cabi.SizeofSurfaceDesc, unsafe.Sizeof(cabi.SurfaceDesc{}))
	}
	defaults := cabi.DefaultSurfaceDesc()
	if defaults.StructSize != 40 || defaults.PresentMode != cabi.PresentModeDefault ||
		defaults.NativeWindow != nil || defaults.NativeDisplay != nil ||
		defaults.Width != 0 || defaults.Height != 0 {
		t.Fatalf("DefaultSurfaceDesc() = %+v", defaults)
	}
	app := newHeadlessTestApp(t)
	if app.api.SurfaceDescInit == nil || app.api.SurfaceCreate == nil ||
		app.api.SurfaceCreateEx == nil || app.api.SurfaceDestroy == nil ||
		app.api.SurfaceResize == nil || app.api.SurfaceGetPresentMode == nil ||
		app.api.SurfaceQueryPresentMode == nil || app.api.Present == nil {
		t.Fatal("surface ABI symbols are not bound")
	}
	var dummy byte
	var native unsafe.Pointer = unsafe.Pointer(&dummy)
	raw := cabi.SurfaceDesc{
		StructSize:    7,
		NativeWindow:  native,
		NativeDisplay: native,
		Width:         320,
		Height:        200,
		PresentMode:   3,
	}
	app.api.SurfaceDescInit(&raw)
	if raw != defaults {
		t.Fatalf("wy_surface_desc_init = %+v, want %+v", raw, defaults)
	}
}

func TestSurfaceFakePlatformLifecycle(t *testing.T) {
	resetFakeSurfaceState()
	app := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{
		Width: 400, Height: 300, PresentMode: PresentModeVSync,
	})
	nativeWindow := newFakeSurfaceNativeWindow(t, app)

	// Default present mode inherits the context default (VSync).
	surface, err := app.NewSurface(SurfaceDesc{
		NativeWindow:  nativeWindow,
		NativeDisplay: nativeWindow,
		Width:         320,
		Height:        200,
	})
	if err != nil {
		t.Fatalf("NewSurface(default): %v", err)
	}
	if surface == nil || !surface.Valid() {
		t.Fatalf("new surface = %+v, want valid wrapper", surface)
	}
	mode, err := surface.PresentMode()
	if err != nil || mode != PresentModeVSync {
		t.Fatalf("default surface PresentMode = %v, err=%v; want vsync", mode, err)
	}
	withFakeSurface(func(s *fakeSurfaceState) {
		s.queryCalls = 0
		s.lastQueryMode = -1
	})

	// Query present mode negotiates support without changing the active mode.
	queryCases := []struct {
		mode PresentMode
		want bool
	}{
		{PresentModeDefault, true},
		{PresentModeVSync, true},
		{PresentModeMailbox, true},
		{PresentModeImmediate, false},
	}
	for _, tc := range queryCases {
		got, err := surface.QueryPresentMode(tc.mode)
		if err != nil || got != tc.want {
			t.Fatalf("QueryPresentMode(%v) = %v, err=%v; want %v", tc.mode, got, err, tc.want)
		}
	}
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.queryCalls != len(queryCases) || s.lastQueryMode != int32(PresentModeImmediate) {
			t.Fatalf("query state calls=%d last=%d", s.queryCalls, s.lastQueryMode)
		}
		s.queryCalls = 0
	})
	requireErrorStatusOp(t, func() error {
		_, err := surface.QueryPresentMode(PresentMode(9))
		return err
	}(), StatusInvalidArgument, "Surface.QueryPresentMode")
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.queryCalls != 0 {
			t.Fatalf("invalid mode reached native adapter: calls=%d", s.queryCalls)
		}
	})
	if mode, err := surface.PresentMode(); err != nil || mode != PresentModeVSync {
		t.Fatalf("PresentMode after queries = %v, err=%v; want vsync", mode, err)
	}

	// Resize updates the attached context layout/physical size.
	if err := surface.Resize(640, 480); err != nil {
		t.Fatalf("Surface.Resize(640, 480): %v", err)
	}
	scale, err := app.ScaleInfo()
	if err != nil {
		t.Fatalf("App.ScaleInfo after surface resize: %v", err)
	}
	if scale.LayoutWidth != 640 || scale.LayoutHeight != 480 ||
		scale.PhysicalWidth != 640 || scale.PhysicalHeight != 480 {
		t.Fatalf("scale info after surface resize = %+v", scale)
	}
	scaleEpoch := scale.ScaleEpoch
	for _, size := range [][2]int32{{0, 480}, {640, 0}, {-1, 480}, {640, -1}} {
		requireErrorStatusOp(t, surface.Resize(size[0], size[1]), StatusInvalidArgument, "Surface.Resize")
	}
	if again, err := app.ScaleInfo(); err != nil || again.ScaleEpoch != scaleEpoch {
		t.Fatalf("ScaleInfo after invalid resize = %+v, err=%v; want epoch %d", again, err, scaleEpoch)
	}
	requireErrorStatusOp(t, surface.Resize(100000, 480), StatusInvalidArgument, "Surface.Resize")
	if again, err := app.ScaleInfo(); err != nil || again.ScaleEpoch != scaleEpoch {
		t.Fatalf("ScaleInfo after oversized resize = %+v, err=%v; want epoch %d", again, err, scaleEpoch)
	}

	// Present renders through the fake software adapter and increments present
	// stats without synchronous readback.
	if err := surface.Present(); err != nil {
		t.Fatalf("Surface.Present: %v", err)
	}
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.presentCalls != 1 || s.presentWindow != uintptr(unsafe.Pointer(&fakeSurfaceWindowByte)) ||
			s.presentWidth != 640 || s.presentHeight != 480 {
			t.Fatalf("fake present state = calls %d window %#x size %dx%d",
				s.presentCalls, s.presentWindow, s.presentWidth, s.presentHeight)
		}
		if s.presentStride < s.presentWidth*4 {
			t.Fatalf("present stride = %d, want >= %d", s.presentStride, s.presentWidth*4)
		}
	})
	presentStats, err := app.PresentStats()
	if err != nil {
		t.Fatalf("App.PresentStats: %v", err)
	}
	if presentStats.PresentAttempts == 0 || presentStats.PresentFrames == 0 ||
		presentStats.SoftwarePresents == 0 || presentStats.PresentReadbacks != 0 ||
		presentStats.PresentDownloads != 0 || presentStats.PresentMode != PresentModeVSync {
		t.Fatalf("present stats after Surface.Present = %+v", presentStats)
	}

	// An adapter present failure surfaces the native StatusUnsupported error.
	withFakeSurface(func(s *fakeSurfaceState) { s.failPresent = true })
	requireErrorStatusOp(t, surface.Present(), StatusUnsupported, "Surface.Present")
	withFakeSurface(func(s *fakeSurfaceState) { s.failPresent = false })

	// Close destroys the native surface once; repeated Close is safe.
	if err := surface.Close(); err != nil {
		t.Fatalf("Surface.Close: %v", err)
	}
	if surface.Valid() {
		t.Fatal("Surface.Valid = true after Close")
	}
	if err := surface.Close(); err != nil {
		t.Fatalf("second Surface.Close: %v", err)
	}
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.destroyCalls != 1 {
			t.Fatalf("surface destroy calls = %d, want 1", s.destroyCalls)
		}
	})
	requireErrorStatusOp(t, surface.Resize(10, 10), StatusInvalidHandle, "Surface.Resize")
	requireErrorStatusOp(t, surface.Present(), StatusInvalidHandle, "Surface.Present")
	if _, err := surface.PresentMode(); err == nil {
		t.Fatal("closed Surface.PresentMode should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Surface.PresentMode")
	}
	if _, err := surface.QueryPresentMode(PresentModeDefault); err == nil {
		t.Fatal("closed Surface.QueryPresentMode should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Surface.QueryPresentMode")
	}
	// App.Close must not destroy an already closed surface a second time.
	app.Close()
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.destroyCalls != 1 {
			t.Fatalf("destroy calls after App.Close = %d, want 1", s.destroyCalls)
		}
	})
}

func TestSurfaceExplicitPresentModeAndAppClose(t *testing.T) {
	resetFakeSurfaceState()
	app := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{Width: 400, Height: 300})
	nativeWindow := newFakeSurfaceNativeWindow(t, app)

	surface, err := app.NewSurface(SurfaceDesc{
		NativeWindow: nativeWindow,
		Width:        320,
		Height:       200,
		PresentMode:  PresentModeMailbox,
	})
	if err != nil {
		t.Fatalf("NewSurface(mailbox): %v", err)
	}
	mode, err := surface.PresentMode()
	if err != nil || mode != PresentModeMailbox {
		t.Fatalf("mailbox PresentMode = %v, err=%v; want mailbox", mode, err)
	}

	// Explicit unsupported mode fails creation without returning a wrapper.
	_, err = app.NewSurface(SurfaceDesc{
		NativeWindow: nativeWindow,
		Width:        320,
		Height:       200,
		PresentMode:  PresentModeImmediate,
	})
	requireErrorStatusOp(t, err, StatusUnsupported, "App.NewSurface")

	// App.Close destroys outstanding surfaces and invalidates wrappers.
	withFakeSurface(func(s *fakeSurfaceState) { s.destroyCalls = 0 })
	app.Close()
	if surface.Valid() {
		t.Fatal("Surface.Valid = true after App.Close")
	}
	requireErrorStatusOp(t, surface.Resize(10, 10), StatusInvalidHandle, "Surface.Resize")
	requireErrorStatusOp(t, surface.Present(), StatusInvalidHandle, "Surface.Present")
	if _, err := surface.PresentMode(); err == nil {
		t.Fatal("post-App.Close Surface.PresentMode should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Surface.PresentMode")
	}
	if err := surface.Close(); err != nil {
		t.Fatalf("Surface.Close after App.Close: %v", err)
	}
	withFakeSurface(func(s *fakeSurfaceState) {
		if s.destroyCalls != 1 {
			t.Fatalf("destroy calls after App.Close = %d, want 1", s.destroyCalls)
		}
	})
}

func TestSurfaceUnsupportedAndInvalidPaths(t *testing.T) {
	t.Run("headless surface creation unsupported", func(t *testing.T) {
		app := newHeadlessTestApp(t)
		_, err := app.NewSurface(SurfaceDesc{
			NativeWindow: unsafe.Pointer(&fakeSurfaceWindowByte),
			Width:        320,
			Height:       200,
		})
		requireErrorStatusOp(t, err, StatusUnsupported, "App.NewSurface")
	})

	t.Run("adapter without software presentation unsupported", func(t *testing.T) {
		resetFakeSurfaceState()
		app := newFakeSurfaceApp(t, testSurfaceNoSoftwarePlatformID, AppOptions{Width: 400, Height: 300})
		_, err := app.NewSurface(SurfaceDesc{
			NativeWindow: unsafe.Pointer(&fakeSurfaceWindowByte),
			Width:        320,
			Height:       200,
		})
		requireErrorStatusOp(t, err, StatusUnsupported, "App.NewSurface")
	})

	t.Run("invalid arguments and handles", func(t *testing.T) {
		resetFakeSurfaceState()
		app := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{Width: 400, Height: 300})
		nativeWindow := newFakeSurfaceNativeWindow(t, app)
		withFakeSurface(func(s *fakeSurfaceState) { s.queryCalls = 0 })
		invalid := []SurfaceDesc{
			{NativeWindow: nil, Width: 320, Height: 200},
			{NativeWindow: nativeWindow, Width: 0, Height: 200},
			{NativeWindow: nativeWindow, Width: 320, Height: 0},
			{NativeWindow: nativeWindow, Width: -1, Height: 200},
			{NativeWindow: nativeWindow, Width: 320, Height: -1},
			{NativeWindow: nativeWindow, Width: 320, Height: 200, PresentMode: PresentMode(9)},
		}
		for _, desc := range invalid {
			if _, err := app.NewSurface(desc); err == nil {
				t.Fatalf("NewSurface(%+v) should fail", desc)
			} else {
				requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewSurface")
			}
		}
		withFakeSurface(func(s *fakeSurfaceState) {
			if s.queryCalls != 0 || s.presentCalls != 0 {
				t.Fatalf("invalid descriptors reached native adapter: query=%d present=%d",
					s.queryCalls, s.presentCalls)
			}
		})

		var nilApp *App
		if _, err := nilApp.NewSurface(SurfaceDesc{
			NativeWindow: nativeWindow, Width: 320, Height: 200,
		}); err == nil {
			t.Fatal("nil App.NewSurface should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewSurface")
		}

		var nilSurface *Surface
		if nilSurface.Valid() {
			t.Fatal("nil Surface.Valid = true")
		}
		if err := nilSurface.Close(); err != nil {
			t.Fatalf("nil Surface.Close: %v", err)
		}
		requireErrorStatusOp(t, nilSurface.Resize(10, 10), StatusInvalidHandle, "Surface.Resize")
		requireErrorStatusOp(t, nilSurface.Present(), StatusInvalidHandle, "Surface.Present")
		if _, err := nilSurface.PresentMode(); err == nil {
			t.Fatal("nil Surface.PresentMode should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Surface.PresentMode")
		}
		if _, err := nilSurface.QueryPresentMode(PresentModeDefault); err == nil {
			t.Fatal("nil Surface.QueryPresentMode should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Surface.QueryPresentMode")
		}

		surface, err := app.NewSurface(SurfaceDesc{
			NativeWindow: nativeWindow, Width: 320, Height: 200,
		})
		if err != nil {
			t.Fatalf("NewSurface: %v", err)
		}

		// Wrong-thread calls return StatusWrongThread and leave the surface
		// live. Close on a foreign thread also leaves it live.
		runOffThread := func(call func() error) error {
			ch := make(chan error, 1)
			go func() { ch <- call() }()
			return <-ch
		}
		requireErrorStatusOp(t, runOffThread(func() error { return surface.Resize(10, 10) }),
			StatusWrongThread, "Surface.Resize")
		requireErrorStatusOp(t, runOffThread(func() error { return surface.Present() }),
			StatusWrongThread, "Surface.Present")
		requireErrorStatusOp(t, runOffThread(func() error {
			_, err := surface.PresentMode()
			return err
		}), StatusWrongThread, "Surface.PresentMode")
		requireErrorStatusOp(t, runOffThread(func() error {
			_, err := surface.QueryPresentMode(PresentModeDefault)
			return err
		}), StatusWrongThread, "Surface.QueryPresentMode")
		requireErrorStatusOp(t, runOffThread(func() error { return surface.Close() }),
			StatusWrongThread, "Surface.Close")
		if !surface.Valid() {
			t.Fatal("surface invalidated by off-thread calls")
		}

		requireErrorStatusOp(t, runOffThread(func() error {
			_, err := app.NewSurface(SurfaceDesc{
				NativeWindow: nativeWindow, Width: 320, Height: 200,
			})
			return err
		}), StatusWrongThread, "App.NewSurface")

		if err := surface.Close(); err != nil {
			t.Fatalf("owner Close: %v", err)
		}
		app.Close()
		if _, err := app.NewSurface(SurfaceDesc{
			NativeWindow: nativeWindow, Width: 320, Height: 200,
		}); err == nil {
			t.Fatal("closed App.NewSurface should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewSurface")
		}
	})
}

func TestSurfaceDirectCreateBindingAndMarshal(t *testing.T) {
	resetFakeSurfaceState()
	app := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{Width: 400, Height: 300})
	raw := cabi.SurfaceDesc{}
	app.api.SurfaceDescInit(&raw)
	raw.NativeWindow = newFakeSurfaceNativeWindow(t, app)
	raw.NativeDisplay = raw.NativeWindow
	raw.Width = 320
	raw.Height = 200
	raw.PresentMode = int32(PresentModeDefault)
	native := app.api.SurfaceCreate(app.ctx, &raw)
	if native == nil {
		t.Fatal("wy_surface_create returned nil")
	}
	app.api.SurfaceDestroy(native)

	// Invalid direct create returns nil without exposing a handle.
	bad := cabi.SurfaceDesc{StructSize: cabi.SizeofSurfaceDesc}
	if handle := app.api.SurfaceCreate(app.ctx, &bad); handle != nil {
		app.api.SurfaceDestroy(handle)
		t.Fatal("wy_surface_create with nil window should return nil")
	}
}

func TestSurfaceMarshalAndNativeErrorMapping(t *testing.T) {
	app := newHeadlessTestApp(t)
	cloned := *app.api
	var dummy byte
	var secondary byte
	var gotCtx unsafe.Pointer
	var gotDesc cabi.SurfaceDesc
	descInitCalls, createCalls, destroyCalls := 0, 0, 0
	resizeCalls, presentCalls, getModeCalls, queryCalls := 0, 0, 0, 0
	resizeStatus, presentStatus, getModeStatus, queryStatus := cabi.OK, cabi.OK, cabi.OK, cabi.OK
	createStatus := cabi.OK
	createReturnNil := false
	var gotHandle, gotPresentCtx, gotResizeHandle, gotModeHandle, gotQueryHandle unsafe.Pointer
	var gotResizeW, gotResizeH, gotQueryMode int32
	var gotQuerySupported uint8

	cloned.SurfaceDescInit = func(desc *cabi.SurfaceDesc) {
		descInitCalls++
		*desc = cabi.DefaultSurfaceDesc()
	}
	cloned.SurfaceCreateEx = func(ctx unsafe.Pointer, desc *cabi.SurfaceDesc, out *unsafe.Pointer) int32 {
		createCalls++
		gotCtx = ctx
		gotDesc = *desc
		if createStatus == cabi.OK && !createReturnNil {
			*out = unsafe.Pointer(&dummy)
		}
		return createStatus
	}
	cloned.SurfaceDestroy = func(surface unsafe.Pointer) {
		destroyCalls++
		gotHandle = surface
	}
	cloned.SurfaceResize = func(surface unsafe.Pointer, width, height int32) int32 {
		resizeCalls++
		gotResizeHandle = surface
		gotResizeW = width
		gotResizeH = height
		return resizeStatus
	}
	cloned.Present = func(ctx unsafe.Pointer, surface unsafe.Pointer) int32 {
		presentCalls++
		gotPresentCtx = ctx
		gotHandle = surface
		return presentStatus
	}
	cloned.SurfaceGetPresentMode = func(surface unsafe.Pointer, outMode *int32) int32 {
		getModeCalls++
		gotModeHandle = surface
		*outMode = int32(PresentModeMailbox)
		return getModeStatus
	}
	cloned.SurfaceQueryPresentMode = func(surface unsafe.Pointer, mode int32, outSupported *uint8) int32 {
		queryCalls++
		gotQueryHandle = surface
		gotQueryMode = mode
		*outSupported = gotQuerySupported
		return queryStatus
	}
	app.api = &cloned

	surface, err := app.NewSurface(SurfaceDesc{
		NativeWindow:  unsafe.Pointer(&dummy),
		NativeDisplay: unsafe.Pointer(&secondary),
		Width:         320,
		Height:        200,
		PresentMode:   PresentModeMailbox,
	})
	if err != nil {
		t.Fatalf("NewSurface spy: %v", err)
	}
	wantDesc := cabi.SurfaceDesc{
		StructSize:    cabi.SizeofSurfaceDesc,
		NativeWindow:  unsafe.Pointer(&dummy),
		NativeDisplay: unsafe.Pointer(&secondary),
		Width:         320,
		Height:        200,
		PresentMode:   int32(PresentModeMailbox),
	}
	if descInitCalls != 1 || createCalls != 1 || gotCtx != app.ctx || gotDesc != wantDesc {
		t.Fatalf("NewSurface marshal = init %d create %d ctx %p desc %+v, want %+v",
			descInitCalls, createCalls, gotCtx, gotDesc, wantDesc)
	}

	if err := surface.Resize(640, 480); err != nil {
		t.Fatalf("spy Resize: %v", err)
	}
	if resizeCalls != 1 || gotResizeHandle != unsafe.Pointer(&dummy) || gotResizeW != 640 || gotResizeH != 480 {
		t.Fatalf("Resize marshal = calls %d handle %p size %dx%d",
			resizeCalls, gotResizeHandle, gotResizeW, gotResizeH)
	}
	resizeStatus = cabi.ErrUnsupported
	requireErrorStatusOp(t, surface.Resize(100, 100), StatusUnsupported, "Surface.Resize")
	if resizeCalls != 2 {
		t.Fatalf("Resize error calls = %d, want 2", resizeCalls)
	}
	resizeStatus = cabi.OK

	if err := surface.Present(); err != nil {
		t.Fatalf("spy Present: %v", err)
	}
	if presentCalls != 1 || gotPresentCtx != app.ctx || gotHandle != unsafe.Pointer(&dummy) {
		t.Fatalf("Present marshal = calls %d ctx %p handle %p", presentCalls, gotPresentCtx, gotHandle)
	}
	presentStatus = cabi.ErrGPU
	requireErrorStatusOp(t, surface.Present(), StatusGPU, "Surface.Present")
	presentStatus = cabi.OK

	mode, err := surface.PresentMode()
	if err != nil || mode != PresentModeMailbox {
		t.Fatalf("spy PresentMode = %v, err=%v", mode, err)
	}
	if getModeCalls != 1 || gotModeHandle != unsafe.Pointer(&dummy) {
		t.Fatalf("PresentMode marshal = calls %d handle %p", getModeCalls, gotModeHandle)
	}
	getModeStatus = cabi.ErrInvalidState
	if _, err := surface.PresentMode(); err == nil {
		t.Fatal("PresentMode error path should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidState, "Surface.PresentMode")
	}
	getModeStatus = cabi.OK

	gotQuerySupported = 0
	if ok, err := surface.QueryPresentMode(PresentModeImmediate); err != nil || ok {
		t.Fatalf("spy QueryPresentMode unsupported = %v, err=%v; want false/nil", ok, err)
	}
	if queryCalls != 1 || gotQueryHandle != unsafe.Pointer(&dummy) || gotQueryMode != int32(PresentModeImmediate) {
		t.Fatalf("QueryPresentMode marshal = calls %d handle %p mode %d",
			queryCalls, gotQueryHandle, gotQueryMode)
	}
	gotQuerySupported = 1
	if ok, err := surface.QueryPresentMode(PresentModeVSync); err != nil || !ok {
		t.Fatalf("spy QueryPresentMode supported = %v, err=%v; want true/nil", ok, err)
	}
	queryStatus = cabi.ErrInvalidArgument
	if _, err := surface.QueryPresentMode(PresentModeDefault); err == nil {
		t.Fatal("QueryPresentMode error path should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Surface.QueryPresentMode")
	}
	queryStatus = cabi.OK
	queriesBeforeInvalid := queryCalls
	if _, err := surface.QueryPresentMode(PresentMode(9)); err == nil {
		t.Fatal("invalid QueryPresentMode should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Surface.QueryPresentMode")
	}
	resizeBeforeInvalid := resizeCalls
	requireErrorStatusOp(t, surface.Resize(0, 100), StatusInvalidArgument, "Surface.Resize")
	if queryCalls != queriesBeforeInvalid || resizeCalls != resizeBeforeInvalid {
		t.Fatalf("invalid arguments reached native spies: query %d->%d resize %d->%d",
			queriesBeforeInvalid, queryCalls, resizeBeforeInvalid, resizeCalls)
	}

	if err := surface.Close(); err != nil {
		t.Fatalf("spy Close: %v", err)
	}
	if err := surface.Close(); err != nil {
		t.Fatalf("second spy Close: %v", err)
	}
	if destroyCalls != 1 || gotHandle != unsafe.Pointer(&dummy) {
		t.Fatalf("Close marshal = calls %d handle %p", destroyCalls, gotHandle)
	}

	// Native creation errors keep their status; a returned handle on failure
	// is released immediately. An OK status without a handle is invalid state.
	beforeDestroy := destroyCalls
	createStatus = cabi.ErrUnsupported
	if _, err := app.NewSurface(SurfaceDesc{
		NativeWindow: unsafe.Pointer(&dummy), Width: 10, Height: 10,
	}); err == nil {
		t.Fatal("NewSurface native error should fail")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.NewSurface")
	}
	if destroyCalls != beforeDestroy {
		t.Fatalf("failed create with nil out destroyed %d handles", destroyCalls-beforeDestroy)
	}
	cloned.SurfaceCreateEx = func(ctx unsafe.Pointer, desc *cabi.SurfaceDesc, out *unsafe.Pointer) int32 {
		*out = unsafe.Pointer(&secondary)
		return cabi.ErrUnsupported
	}
	if _, err := app.NewSurface(SurfaceDesc{
		NativeWindow: unsafe.Pointer(&dummy), Width: 10, Height: 10,
	}); err == nil {
		t.Fatal("NewSurface native error with handle should fail")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.NewSurface")
	}
	if destroyCalls != beforeDestroy+1 || gotHandle != unsafe.Pointer(&secondary) {
		t.Fatalf("failed create cleanup = destroy calls %d handle %p", destroyCalls, gotHandle)
	}
	cloned.SurfaceCreateEx = func(ctx unsafe.Pointer, desc *cabi.SurfaceDesc, out *unsafe.Pointer) int32 {
		return cabi.OK
	}
	if _, err := app.NewSurface(SurfaceDesc{
		NativeWindow: unsafe.Pointer(&dummy), Width: 10, Height: 10,
	}); err == nil {
		t.Fatal("NewSurface OK with nil handle should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidState, "App.NewSurface")
	}
}

func TestSurfacesAreIndependentPerApp(t *testing.T) {
	resetFakeSurfaceState()
	appA := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{Width: 400, Height: 300})
	windowA := newFakeSurfaceNativeWindow(t, appA)
	surfaceA, err := appA.NewSurface(SurfaceDesc{NativeWindow: windowA, Width: 320, Height: 200})
	if err != nil {
		t.Fatalf("appA.NewSurface: %v", err)
	}

	appB := newFakeSurfaceApp(t, testSurfacePlatformID, AppOptions{Width: 400, Height: 300})
	windowB := newFakeSurfaceNativeWindow(t, appB)
	surfaceB, err := appB.NewSurface(SurfaceDesc{NativeWindow: windowB, Width: 320, Height: 200})
	if err != nil {
		t.Fatalf("appB.NewSurface: %v", err)
	}
	if err := surfaceB.Close(); err != nil {
		t.Fatalf("surfaceB.Close: %v", err)
	}
	appB.Close()
	if surfaceB.Valid() {
		t.Fatal("surfaceB still valid after App.Close")
	}
	if !surfaceA.Valid() {
		t.Fatal("closing appB invalidated appA surface")
	}
	if err := surfaceA.Present(); err != nil {
		t.Fatalf("surfaceA.Present after appB close: %v", err)
	}
	if err := surfaceA.Close(); err != nil {
		t.Fatalf("surfaceA.Close: %v", err)
	}
}
