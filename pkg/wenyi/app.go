// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"os"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Renderer selects the wenyi render backend (wy_renderer).
type Renderer int32

const (
	RendererAuto     Renderer = Renderer(cabi.RendererAuto)
	RendererGPU      Renderer = Renderer(cabi.RendererGPU)
	RendererSoftware Renderer = Renderer(cabi.RendererSoftware)
	RendererNull     Renderer = Renderer(cabi.RendererNull)
)

// AppOptions configures a wenyi context and application runtime.
type AppOptions struct {
	Width, Height int
	Headless      bool
	Renderer      Renderer
	ContentScale  float32
	MaxFPS        uint32
	GPUDriver     string
	// PlatformID selects a platform adapter ("android" or "sdl3" on Android,
	// "sdl3" on desktop SDL3, "headless" for the built-in headless adapter).
	// Empty resolves the default adapter.
	PlatformID  string
	BackendID   string
	FontDir     string
	LibraryPath string
}

// WindowOptions configures a framework window or a headless scene window.
// Boolean fields are literal: set Show true for a visible native window and
// HighDPI true to render at the display device scale.
type WindowOptions struct {
	Title         string
	Width, Height int
	Show          bool
	Resizable     bool
	HighDPI       bool
	CustomChrome  bool
	Fullscreen    bool
}

// RunOptions configures Window.Run.
type RunOptions struct {
	MaxFrames  int
	MaxSeconds float64
	// Present calls wy_window_present after each nonzero visible commit. Set it
	// to true for interactive visible windows; headless runs ignore it. (The
	// zero value is false, so a visible loop that omits this never swaps out its
	// initial frame.)
	Present bool
	OnFrame func(dt float64)
	OnEvent func(WindowEvent)
}

// WindowEventType mirrors wy_window_event_type.
type WindowEventType int32

const (
	WindowEventNone           WindowEventType = WindowEventType(cabi.WindowEventNone)
	WindowEventQuit           WindowEventType = WindowEventType(cabi.WindowEventQuit)
	WindowEventCloseRequested WindowEventType = WindowEventType(cabi.WindowEventCloseRequested)
	WindowEventMinimized      WindowEventType = WindowEventType(cabi.WindowEventMinimized)
	WindowEventRestored       WindowEventType = WindowEventType(cabi.WindowEventRestored)
	WindowEventMaximized      WindowEventType = WindowEventType(cabi.WindowEventMaximized)
	WindowEventFocusGained    WindowEventType = WindowEventType(cabi.WindowEventFocusGained)
	WindowEventFocusLost      WindowEventType = WindowEventType(cabi.WindowEventFocusLost)
	WindowEventResized        WindowEventType = WindowEventType(cabi.WindowEventResized)
	WindowEventDPIChanged     WindowEventType = WindowEventType(cabi.WindowEventDPIChanged)
	WindowEventExposed        WindowEventType = WindowEventType(cabi.WindowEventExposed)
	WindowEventThemeChanged   WindowEventType = WindowEventType(cabi.WindowEventThemeChanged)
)

// WindowEvent is a framework window lifecycle event.
type WindowEvent struct {
	Type      WindowEventType
	Width     int32
	Height    int32
	Scale     float32
	Timestamp float64
}

// None reports whether the event is empty.
func (e WindowEvent) None() bool { return e.Type == WindowEventNone }

// Quit reports whether the window asked the application to stop.
func (e WindowEvent) Quit() bool {
	return e.Type == WindowEventQuit || e.Type == WindowEventCloseRequested
}

// Resized reports a client size or DPI change.
func (e WindowEvent) Resized() bool {
	return e.Type == WindowEventResized || e.Type == WindowEventDPIChanged
}

// sceneRef tracks one live scene context. Elements hold a scene reference so a
// closed window or app invalidates wrappers without touching destroyed C state.
type sceneRef struct {
	app   *App
	ctx   unsafe.Pointer
	alive atomic.Bool
}

// App owns one wenyi context, the attached application runtime, its windows,
// loaded fonts and the per-App component registry.
type App struct {
	api      *cabi.API
	ctx      unsafe.Pointer
	runtime  unsafe.Pointer
	rt       *Runtime
	options  AppOptions
	headless bool
	width    int
	height   int
	maxFPS   uint32
	locked   bool
	closed   atomic.Bool
	scene    *sceneRef

	windows []*Window
	fonts   []Font

	registryMu   sync.Mutex
	kits         map[string]bool
	components   map[string]ComponentDef
	installStack []*installFrame

	subsMu        sync.Mutex
	subscriptions map[*Subscription]struct{}
}

// NewApp loads the wenyi shared library (unless already loaded), creates a
// context and attaches the application runtime.
//
// The context is owner-thread confined. NewApp locks the calling goroutine to
// its OS thread for the lifetime of the App; Close unlocks it. All App, Window,
// Element, Canvas and Subscription operations must be performed from the
// goroutine that created the App (the owner thread).
func NewApp(opts AppOptions) (*App, error) {
	api, err := ensureLoaded(opts.LibraryPath)
	if err != nil {
		return nil, err
	}
	width := opts.Width
	if width <= 0 {
		width = 1180
	}
	height := opts.Height
	if height <= 0 {
		height = 820
	}

	runtime.LockOSThread()
	locked := true
	unlock := func() {
		if locked {
			runtime.UnlockOSThread()
			locked = false
		}
	}

	cfg := cabi.DefaultConfig()
	cfg.Width = int32(width)
	cfg.Height = int32(height)
	cfg.Renderer = int32(opts.Renderer)
	cfg.Headless = boolToU8(opts.Headless)
	cfg.ContentScale = opts.ContentScale
	cfg.MaxFPS = opts.MaxFPS
	gpuPtr, gpuBuf := cstr(opts.GPUDriver)
	fontDirPtr, fontDirBuf := cstr(opts.FontDir)
	platformPtr, platformBuf := cstr(opts.PlatformID)
	backendPtr, backendBuf := cstr(opts.BackendID)
	cfg.GPUDriver = gpuPtr
	cfg.FontDir = fontDirPtr
	cfg.PlatformID = platformPtr
	cfg.BackendID = backendPtr

	var ctx unsafe.Pointer
	status := api.ContextCreateEx(&cfg, &ctx)
	runtime.KeepAlive(&cfg)
	runtime.KeepAlive(gpuBuf)
	runtime.KeepAlive(fontDirBuf)
	runtime.KeepAlive(platformBuf)
	runtime.KeepAlive(backendBuf)
	if status != cabi.OK || ctx == nil {
		unlock()
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, &Error{
			Op:      "wy_context_create_ex",
			Status:  Status(status),
			Message: "failed to create wenyi context",
		}
	}

	appCfg := cabi.DefaultAppConfig()
	api.AppConfigInit(&appCfg)
	appCfg.Context = ctx
	var runtimeApp unsafe.Pointer
	status = api.AppCreate(&appCfg, &runtimeApp)
	runtime.KeepAlive(&appCfg)
	if status != cabi.OK || runtimeApp == nil {
		var err error
		if status != cabi.OK {
			err = contextError(ctx, "wy_app_create", status)
		} else {
			err = &Error{Op: "wy_app_create", Status: StatusInvalidState, Message: "application runtime was not created"}
		}
		api.ContextDestroy(ctx)
		unlock()
		return nil, err
	}

	app := &App{
		api:           api,
		ctx:           ctx,
		runtime:       runtimeApp,
		options:       opts,
		headless:      opts.Headless,
		width:         width,
		height:        height,
		maxFPS:        opts.MaxFPS,
		locked:        true,
		kits:          make(map[string]bool),
		components:    make(map[string]ComponentDef),
		subscriptions: make(map[*Subscription]struct{}),
	}
	app.scene = &sceneRef{app: app, ctx: ctx}
	app.scene.alive.Store(true)
	app.rt = newRuntime(app)
	return app, nil
}

func (a *App) alive() bool {
	return a != nil && !a.closed.Load() && a.ctx != nil
}

// Close releases subscriptions, windows, fonts, the application runtime and
// the context. It is idempotent. Must be called on the owner goroutine.
func (a *App) Close() {
	if a == nil {
		return
	}
	if !a.closed.CompareAndSwap(false, true) {
		return
	}
	// Release Go callback closures before native teardown.
	a.subsMu.Lock()
	subs := make([]*Subscription, 0, len(a.subscriptions))
	for s := range a.subscriptions {
		subs = append(subs, s)
	}
	a.subscriptions = make(map[*Subscription]struct{})
	a.subsMu.Unlock()
	for _, s := range subs {
		s.releaseGoOnly()
	}

	if a.scene != nil {
		a.scene.alive.Store(false)
	}
	// Destroy the native application runtime before the native windows it may
	// associate with, keeping Go callback closures alive for native teardown
	// callbacks (page dispose, effect cleanup) and releasing them afterwards.
	if a.rt != nil {
		a.rt.destroy()
	}
	if len(a.windows) != 0 {
		windows := append([]*Window(nil), a.windows...)
		for _, w := range windows {
			w.closeInternal(true)
		}
		a.windows = nil
	}
	api := a.api
	if api != nil && a.ctx != nil {
		for _, font := range a.fonts {
			api.FontRelease(a.ctx, uint64(font))
		}
		a.fonts = nil
		api.ContextDestroy(a.ctx)
		a.ctx = nil
	}
	if a.locked {
		runtime.UnlockOSThread()
		a.locked = false
	}
}

// RequestFrame requests a future commit opportunity without rendering.
func (a *App) RequestFrame() {
	if !a.alive() {
		return
	}
	a.api.ContextRequestFrame(a.ctx)
}

// Context returns the raw owner context pointer for advanced public ABI use.
// It is valid until Close.
func (a *App) Context() unsafe.Pointer {
	if !a.alive() {
		return nil
	}
	return a.ctx
}

// Headless reports whether the app was created in headless mode.
func (a *App) Headless() bool { return a != nil && a.headless }

func (a *App) pumpRuntime() bool {
	if a == nil || a.runtime == nil || !a.alive() {
		return false
	}
	pending := false
	var ran uint32
	if a.api.AppPumpTasks(a.runtime, 64, &ran) == cabi.OK && ran >= 64 {
		pending = true
	}
	runtime.KeepAlive(&ran)
	var delivered uint32
	if a.api.AppPumpMessages(a.runtime, 64, &delivered) == cabi.OK && delivered >= 64 {
		pending = true
	}
	runtime.KeepAlive(&delivered)
	return pending
}

// LoadFontFile loads a TTF/OTF face into the app context and returns its font
// handle. The font is released by App.Close.
func (a *App) LoadFontFile(path string) (Font, error) {
	if !a.alive() {
		return 0, invalidHandleError("App.LoadFontFile")
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return 0, &Error{Op: "App.LoadFontFile", Status: StatusIO, Message: err.Error()}
	}
	if len(data) == 0 {
		return 0, &Error{Op: "App.LoadFontFile", Status: StatusInvalidArgument, Message: "font file is empty"}
	}
	font := a.api.FontLoad(a.ctx, unsafe.Pointer(&data[0]), uint64(len(data)))
	runtime.KeepAlive(data)
	if font == 0 {
		return 0, contextError(a.ctx, "wy_font_load", cabi.ErrInvalidArgument)
	}
	a.fonts = append(a.fonts, Font(font))
	return Font(font), nil
}

// DefaultFont returns the handle for the embedded default font.
func (a *App) DefaultFont() Font {
	if !a.alive() {
		return 0
	}
	return Font(a.api.FontDefault(a.ctx))
}

// Window is a framework-owned native window or a headless scene window.
type Window struct {
	app        *App
	api        *cabi.API
	native     unsafe.Pointer
	ctx        unsafe.Pointer
	scene      *sceneRef
	root       *Element
	headless   bool
	closed     atomic.Bool
	title      string
	width      int
	height     int
	maxFPS     uint32
	rootHandle uint64

	// pendingPresent records a committed visible frame that has not yet been
	// presented. Commit clears the core's dirty/frame_requested flags, so Run
	// cannot rely on WindowNeedsFrame alone after callbacks commit a frame.
	pendingPresent bool

	dialogMu        sync.Mutex
	pendingDialogID uintptr
}

func (w *Window) valid() bool {
	return w != nil && !w.closed.Load() && w.scene != nil && w.scene.alive.Load() && w.scene.app != nil && !w.scene.app.closed.Load()
}

// Headless reports whether the window uses the headless scene path.
func (w *Window) Headless() bool { return w != nil && w.headless }

func applyRootStyle(root *Element) error {
	if root == nil || !root.Valid() {
		return invalidHandleError("root style")
	}
	style := NewStyle().
		Display(DisplayColumn).
		WidthPercent(100).
		HeightPercent(100).
		AlignItems(AlignStretch).
		Background(RGB(255, 255, 255))
	if err := root.SetStyle(style); err != nil {
		return err
	}
	_ = root.invokeNoArgs(cabi.ActionFocus)
	return nil
}

// NewWindow creates a framework window, or a headless scene window over the app
// scene when the app is headless.
func (a *App) NewWindow(opts WindowOptions) (*Window, error) {
	if !a.alive() {
		return nil, invalidHandleError("App.NewWindow")
	}
	title := opts.Title
	if title == "" {
		title = "wenyi"
	}
	width := opts.Width
	if width <= 0 {
		width = a.width
	}
	height := opts.Height
	if height <= 0 {
		height = a.height
	}

	if a.headless {
		scene := &sceneRef{app: a, ctx: a.ctx}
		scene.alive.Store(true)
		rootHandle := a.api.ContextRoot(a.ctx)
		if rootHandle == 0 {
			return nil, &Error{Op: "wy_context_root", Status: StatusInvalidState, Message: "headless root is unavailable"}
		}
		w := &Window{
			app:        a,
			api:        a.api,
			ctx:        a.ctx,
			scene:      scene,
			headless:   true,
			title:      title,
			width:      width,
			height:     height,
			maxFPS:     a.maxFPS,
			rootHandle: rootHandle,
		}
		w.root = newRootElement(a, scene, rootHandle)
		if err := applyRootStyle(w.root); err != nil {
			scene.alive.Store(false)
			return nil, err
		}
		a.windows = append(a.windows, w)
		return w, nil
	}

	desc := cabi.DefaultWindowDesc()
	titlePtr, titleBuf := cstr(title)
	desc.Title = titlePtr
	desc.Width = int32(width)
	desc.Height = int32(height)
	desc.Resizable = boolToU8(opts.Resizable)
	desc.HighDPI = boolToU8(opts.HighDPI)
	desc.Hidden = boolToU8(!opts.Show)
	desc.Fullscreen = boolToU8(opts.Fullscreen)
	desc.CustomChrome = boolToU8(opts.CustomChrome)

	var native unsafe.Pointer
	status := a.api.WindowCreate(a.ctx, &desc, &native)
	runtime.KeepAlive(&desc)
	runtime.KeepAlive(titleBuf)
	if status != cabi.OK || native == nil {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, "wy_window_create", status)
	}
	sceneCtx := a.api.WindowContext(native)
	if sceneCtx == nil {
		sceneCtx = a.ctx
	}
	rootHandle := a.api.WindowRoot(native)
	scene := &sceneRef{app: a, ctx: sceneCtx}
	scene.alive.Store(true)
	w := &Window{
		app:        a,
		api:        a.api,
		native:     native,
		ctx:        sceneCtx,
		scene:      scene,
		title:      title,
		width:      width,
		height:     height,
		maxFPS:     a.maxFPS,
		rootHandle: rootHandle,
	}
	w.root = newRootElement(a, scene, rootHandle)
	if err := applyRootStyle(w.root); err != nil {
		scene.alive.Store(false)
		a.api.WindowDestroy(native)
		return nil, err
	}
	if opts.Show {
		showStatus := a.api.WindowShow(native, 1)
		if showStatus != cabi.OK {
			scene.alive.Store(false)
			a.api.WindowDestroy(native)
			return nil, contextError(sceneCtx, "wy_window_show", showStatus)
		}
	}
	a.windows = append(a.windows, w)
	return w, nil
}

// Root returns the non-owning root element view of this window's scene.
func (w *Window) Root() *Element {
	if w == nil {
		return &Element{err: invalidHandleError("Window.Root")}
	}
	return w.root
}

// Commit builds and enqueues a frame snapshot. When force is true, a zero frame
// result is reported as an error.
func (w *Window) Commit(force bool) error {
	if !w.valid() {
		return invalidHandleError("Window.Commit")
	}
	flags := cabi.CommitNone
	if force {
		flags = cabi.CommitForce
	}
	var frame uint64
	if w.headless {
		frame = w.api.ContextCommit(w.ctx, flags)
	} else {
		frame = w.api.WindowCommit(w.native, flags)
	}
	if frame == 0 && force {
		return &Error{Op: "Window.Commit", Status: StatusInvalidState, Message: "forced commit produced no frame"}
	}
	if frame != 0 && !w.headless {
		w.pendingPresent = true
	}
	return nil
}

// Present presents the last committed frame.
func (w *Window) Present() error {
	if !w.valid() {
		return invalidHandleError("Window.Present")
	}
	var status int32
	if w.headless {
		status = w.api.ContextPresent(w.ctx)
	} else {
		status = w.api.WindowPresent(w.native)
	}
	if err := opError(w.ctx, "Window.Present", status); err != nil {
		return err
	}
	if !w.headless {
		w.pendingPresent = false
	}
	return nil
}

// RequestFrame requests a frame for this window.
func (w *Window) RequestFrame() {
	if !w.valid() {
		return
	}
	if w.headless {
		w.api.ContextRequestFrame(w.ctx)
	} else {
		w.api.WindowRequestFrame(w.native)
	}
}

// CaptureBMP writes the last committed frame as a BMP file.
func (w *Window) CaptureBMP(path string) error {
	if !w.valid() {
		return invalidHandleError("Window.CaptureBMP")
	}
	pathPtr, pathBuf := cstr(path)
	var status int32
	if w.headless {
		status = w.api.ContextCaptureBMP(w.ctx, pathPtr)
	} else {
		status = w.api.WindowCaptureBMP(w.native, pathPtr)
	}
	runtime.KeepAlive(pathBuf)
	return opError(w.ctx, "Window.CaptureBMP", status)
}

// DumpTree returns the tree/geometry JSON dump for this window's scene.
func (w *Window) DumpTree() (string, error) {
	if !w.valid() {
		return "", invalidHandleError("Window.DumpTree")
	}
	var buffer unsafe.Pointer
	var status int32
	if w.headless {
		status = w.api.ContextDumpTree(w.ctx, &buffer)
	} else {
		status = w.api.WindowDumpTree(w.native, &buffer)
	}
	runtime.KeepAlive(&buffer)
	if status != cabi.OK || buffer == nil {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return "", contextError(w.ctx, "Window.DumpTree", status)
	}
	var size uint32
	data := w.api.BufferData(buffer, &size)
	runtime.KeepAlive(&size)
	var result string
	if data != nil && size != 0 {
		result = cStringN(data, size)
	}
	w.api.BufferRelease(buffer)
	return result, nil
}

// SetTitle replaces the native window title. Headless windows keep the title
// in the wrapper only.
func (w *Window) SetTitle(title string) error {
	if !w.valid() {
		return invalidHandleError("Window.SetTitle")
	}
	w.title = title
	if w.headless {
		return nil
	}
	ptr, buf := cstr(title)
	status := w.api.WindowSetTitle(w.native, ptr)
	runtime.KeepAlive(buf)
	return opError(w.ctx, "Window.SetTitle", status)
}

func (w *Window) closeInternal(destroyNative bool) {
	if w == nil {
		return
	}
	alreadyClosed := w.closed.Swap(true)
	if w.scene != nil {
		w.scene.alive.Store(false)
	}
	w.releasePendingDialog()
	if w.app != nil {
		w.app.releaseSubscriptionsForScene(w.scene)
	}
	if w.native != nil && destroyNative && w.api != nil {
		w.api.WindowDestroy(w.native)
		w.native = nil
	}
	if !alreadyClosed && w.app != nil {
		for i, candidate := range w.app.windows {
			if candidate == w {
				w.app.windows = append(w.app.windows[:i], w.app.windows[i+1:]...)
				break
			}
		}
	}
}

// Close destroys the window (or invalidates the headless scene window). It is
// idempotent.
func (w *Window) Close() error {
	if w == nil {
		return nil
	}
	if w.closed.Load() {
		return nil
	}
	w.closeInternal(true)
	return nil
}

// LayoutPasses returns the scene's cumulative layout pass counter.
func (w *Window) LayoutPasses() uint64 {
	if !w.valid() {
		return 0
	}
	info := cabi.ScaleInfo{StructSize: cabi.SizeofScaleInfo}
	status := w.api.ContextGetScaleInfo(w.ctx, &info)
	runtime.KeepAlive(&info)
	if status != cabi.OK {
		return 0
	}
	return info.LayoutPasses
}

func (w *Window) pumpEvents(callback func(WindowEvent) bool) error {
	if !w.valid() || w.headless {
		return nil
	}
	ensureCallbacks()
	id := windowEventCallbacks.add(callback)
	defer windowEventCallbacks.remove(id)
	status := w.api.WindowPumpEvents(w.native, windowEventCB, id)
	if status != cabi.OK {
		return contextError(w.ctx, "wy_window_pump_events", status)
	}
	return nil
}

// Run drives the owner-thread loop: pump events/runtime work, call OnFrame,
// commit, optionally present, and pace visible frames to a 16ms period (or
// 1/MaxFPS when configured). It idle-waits through the platform when nothing
// is dirty. MaxFrames and MaxSeconds bound the loop; 0 means unbounded.
func (w *Window) Run(opts RunOptions) error {
	if !w.valid() {
		return invalidHandleError("Window.Run")
	}
	api := w.api
	start := time.Now()
	last := start
	frames := 0
	running := true

	for running {
		if w.app.ShouldQuit() {
			break
		}
		iterationStart := time.Now()

		if w.headless {
			if status := api.ContextPollEvents(w.ctx); status != cabi.OK {
				return contextError(w.ctx, "wy_context_poll_events", status)
			}
		} else {
			err := w.pumpEvents(func(ev WindowEvent) bool {
				if ev.Quit() {
					running = false
					return true
				}
				if ev.Resized() {
					w.RequestFrame()
				}
				if opts.OnEvent != nil {
					opts.OnEvent(ev)
				}
				if w.app.ShouldQuit() {
					running = false
					return true
				}
				return false
			})
			if err != nil {
				return err
			}
			if !running {
				break
			}
		}

		pendingWork := w.app.pumpRuntime()

		now := time.Now()
		dt := now.Sub(last).Seconds()
		last = now
		if opts.OnFrame != nil {
			opts.OnFrame(dt)
		}

		var frame uint64
		if w.headless {
			frame = api.ContextCommit(w.ctx, cabi.CommitNone)
		} else if api.WindowNeedsFrame(w.native) != 0 {
			// WindowFrame advances core time-based motion (touch fling,
			// animations) before committing the frame snapshot.
			if status := api.WindowFrame(w.native, dt); status != cabi.OK {
				return contextError(w.ctx, "wy_window_frame", status)
			}
			frame = 1
			w.pendingPresent = true
		} else if opts.Present && w.pendingPresent {
			// A callback or pre-Run Commit already built a frame and cleared
			// the core's dirty flags; present it now instead of waiting for an
			// unrelated event to make WindowNeedsFrame true again.
			frame = 1
		}
		if opts.Present && frame != 0 && !w.headless {
			_ = w.Present()
		}

		frames++
		if opts.MaxFrames > 0 && frames >= opts.MaxFrames {
			break
		}
		if opts.MaxSeconds > 0 && time.Since(start).Seconds() >= opts.MaxSeconds {
			break
		}
		if !w.headless && !(pendingWork && opts.OnFrame == nil) {
			period := 16 * time.Millisecond
			if w.maxFPS > 0 {
				period = time.Second / time.Duration(w.maxFPS)
				if period <= 0 {
					period = time.Nanosecond
				}
			}
			wakeAt := iterationStart.Add(period)
			if opts.MaxSeconds > 0 {
				end := start.Add(time.Duration(opts.MaxSeconds * float64(time.Second)))
				if end.Before(wakeAt) {
					wakeAt = end
				}
			}
			if after := time.Now(); after.Before(wakeAt) {
				if frame == 0 {
					waitMS := uint32((wakeAt.Sub(after) + time.Millisecond - 1) / time.Millisecond)
					if waitMS > 0 {
						api.ContextWaitIdle(w.ctx, waitMS)
					}
				} else {
					time.Sleep(wakeAt.Sub(after))
				}
			}
		}
	}
	return nil
}

// Input event types for Window.InjectPointer and Window.InjectKey
// (WY_EVENT_*). They are diagnostics/testing helpers over the public C ABI.
const (
	PointerDown  int32 = 0
	PointerUp    int32 = 1
	PointerMove  int32 = 2
	PointerEnter int32 = 3
	PointerLeave int32 = 4
	KeyDown      int32 = 6
	KeyUp        int32 = 7
)

// Common key codes for Window.InjectKey (WY_KEY_*).
const (
	KeyTab   int32 = 9
	KeyEnter int32 = 13
)

// InjectPointer injects a raw pointer event through the public C ABI for
// deterministic input tests and diagnostics. eventType uses PointerDown,
// PointerUp, PointerMove, PointerEnter or PointerLeave; coordinates are logical
// window coordinates. button is 1 for the primary pointer button.
func (w *Window) InjectPointer(eventType int32, x, y float32, button uint32) error {
	if !w.valid() {
		return invalidHandleError("inject pointer")
	}
	return opError(w.ctx, "wy_context_inject_pointer", w.api.ContextInjectPointer(w.ctx, eventType, x, y, button))
}

// InjectKey injects a raw key event through the public C ABI for deterministic
// input tests and diagnostics. eventType uses KeyDown or KeyUp; key is a
// WY_KEY_* code such as KeyTab or KeyEnter.
func (w *Window) InjectKey(eventType int32, key int32, modifiers uint32) error {
	if !w.valid() {
		return invalidHandleError("inject key")
	}
	return opError(w.ctx, "wy_context_inject_key", w.api.ContextInjectKey(w.ctx, eventType, key, modifiers))
}

func (w *Window) injectText(text string) error {
	if !w.valid() {
		return invalidHandleError("inject text")
	}
	ptr := cBytes(text)
	status := w.api.ContextInjectText(w.ctx, ptr, uint32(len(text)))
	runtime.KeepAlive(text)
	return opError(w.ctx, "wy_context_inject_text", status)
}

func (w *Window) injectWheel(x, y, dx, dy float32, modifiers uint32) error {
	if !w.valid() {
		return invalidHandleError("inject wheel")
	}
	return opError(w.ctx, "wy_context_inject_wheel", w.api.ContextInjectWheel(w.ctx, x, y, dx, dy, modifiers))
}

// String returns a short diagnostic description.
func (w *Window) String() string {
	if w == nil {
		return "<nil window>"
	}
	kind := "native"
	if w.headless {
		kind = "headless"
	}
	return fmt.Sprintf("wenyi.Window{%s, title=%q, %dx%d}", kind, w.title, w.width, w.height)
}
