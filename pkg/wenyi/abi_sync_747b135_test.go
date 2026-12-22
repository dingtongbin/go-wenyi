// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

func TestLegacyWindowDescriptorAndQueryOutputSizes(t *testing.T) {
	resetFakeChromeState()
	supported := WindowBackdropBlur | WindowBackdropTint
	fakeChromeState.mu.Lock()
	fakeChromeState.backdropSupported = supported
	fakeChromeState.mu.Unlock()
	app := newFakeChromeApp(t, testChromePlatformID)

	// Exported wy_window_desc_init is the legacy-safe 72-byte initializer and
	// never reads/writes backdrop or trailing bytes.
	var initBuffer [int(unsafe.Sizeof(cabi.WindowDesc{})) + 32]byte
	for index := range initBuffer {
		initBuffer[index] = 0xAB
	}
	app.api.WindowDescInit((*cabi.WindowDesc)(unsafe.Pointer(&initBuffer[0])))
	rawInit := (*cabi.WindowDesc)(unsafe.Pointer(&initBuffer[0]))
	if rawInit.StructSize != 72 || rawInit.Width != 800 || rawInit.Height != 600 ||
		rawInit.Resizable != 1 || rawInit.HighDPI != 1 || rawInit.PresentMode != 0 ||
		rawInit.DisplayIndex != 0xffffffff || rawInit.Centered != 1 ||
		rawInit.Title == nil || cGoString(rawInit.Title) != "wenyi" {
		t.Fatalf("legacy wy_window_desc_init fields = %+v title=%q", *rawInit, cGoString(rawInit.Title))
	}
	for index := 72; index < len(initBuffer); index++ {
		if initBuffer[index] != 0xAB {
			t.Fatalf("legacy wy_window_desc_init wrote byte %d = %#x, want untouched 0xAB",
				index, initBuffer[index])
		}
	}
	if current := cabi.DefaultWindowDesc(); current.StructSize != 96 ||
		current.Backdrop.StructSize != 28 ||
		current.Backdrop.FallbackColor != (cabi.Color{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("current DefaultWindowDesc = %+v, want 96-byte desc with 28-byte backdrop", current)
	}

	titlePtr, titleBuf := cstr("legacy-window")
	makeLegacyDesc := func(declared uint32) cabi.WindowDesc {
		desc := cabi.WindowDesc{
			StructSize:   declared,
			Title:        titlePtr,
			Width:        40,
			Height:       30,
			Hidden:       1,
			DisplayIndex: 0xffffffff,
		}
		// Invalid backdrop flags live beyond the declared legacy layout and
		// must never be parsed for a 72-byte/zero-sized legacy descriptor.
		desc.Backdrop.Flags = 1 << 20
		return desc
	}
	createAndCheck := func(declared uint32) {
		t.Helper()
		desc := makeLegacyDesc(declared)
		var native unsafe.Pointer
		status := app.api.WindowCreate(app.ctx, &desc, &native)
		runtime.KeepAlive(&desc)
		runtime.KeepAlive(titleBuf)
		if status != cabi.OK || native == nil {
			t.Fatalf("legacy WindowCreate(declared=%d) = status %d window %v", declared, status, native)
		}
		defer app.api.WindowDestroy(native)

		checkLegacyMetrics := func(declaredSize uint32) {
			t.Helper()
			var buffer [int(unsafe.Sizeof(cabi.WindowMetrics{})) + 32]byte
			for index := range buffer {
				buffer[index] = 0xEF
			}
			for index := 0; index < 36; index++ {
				buffer[index] = 0
			}
			metrics := (*cabi.WindowMetrics)(unsafe.Pointer(&buffer[0]))
			metrics.StructSize = declaredSize
			status := app.api.WindowGetMetrics(native, metrics)
			runtime.KeepAlive(metrics)
			if status != cabi.OK {
				t.Fatalf("legacy WindowGetMetrics(declared=%d) = %d", declaredSize, status)
			}
			if metrics.StructSize != 36 || metrics.LogicalWidth != 40 || metrics.LogicalHeight != 30 {
				t.Fatalf("legacy metrics(declared=%d) = %+v", declaredSize, *metrics)
			}
			for index := 36; index < len(buffer); index++ {
				if buffer[index] != 0xEF {
					t.Fatalf("legacy WindowGetMetrics(declared=%d) wrote byte %d = %#x, want 0xEF",
						declaredSize, index, buffer[index])
				}
			}
		}
		checkLegacyMetrics(36)
		checkLegacyMetrics(0)

		var current cabi.WindowMetrics
		current.StructSize = cabi.SizeofWindowMetrics
		if status := app.api.WindowGetMetrics(native, &current); status != cabi.OK {
			t.Fatalf("current WindowGetMetrics(declared=%d) = %d", declared, status)
		}
		runtime.KeepAlive(&current)
		if current.StructSize != 64 || current.LogicalWidth != 40 || current.LogicalHeight != 30 ||
			current.Backdrop.SupportedFlags != supported || current.Backdrop.RequestedFlags != 0 ||
			current.Backdrop.Active != 0 || current.Backdrop.Supported == 0 {
			t.Fatalf("current metrics(declared=%d) = %+v", declared, current)
		}
	}
	createAndCheck(72)
	createAndCheck(0)

	// wy_context_get_info accepts legacy 104-byte, zero (legacy default) and
	// current 112-byte outputs and never writes trailing bytes for legacy sizes.
	checkInfo := func(declared uint32) {
		t.Helper()
		var buffer [int(unsafe.Sizeof(cabi.Info{})) + 32]byte
		for index := range buffer {
			buffer[index] = 0xCD
		}
		for index := 0; index < 104; index++ {
			buffer[index] = 0
		}
		info := (*cabi.Info)(unsafe.Pointer(&buffer[0]))
		info.StructSize = declared
		status := app.api.ContextGetInfo(app.ctx, info)
		runtime.KeepAlive(info)
		if status != cabi.OK {
			t.Fatalf("ContextGetInfo(declared=%d) = %d", declared, status)
		}
		if info.StructSize != 104 || cGoString(info.PlatformID) != testChromePlatformID {
			t.Fatalf("legacy info(declared=%d) = struct %d platform %q",
				declared, info.StructSize, cGoString(info.PlatformID))
		}
		if info.WindowBackdropCapabilities != 0xCDCDCDCD {
			t.Fatalf("legacy info(declared=%d) overwrote backdrop capabilities = %#x",
				declared, info.WindowBackdropCapabilities)
		}
		for index := 104; index < len(buffer); index++ {
			if buffer[index] != 0xCD {
				t.Fatalf("legacy ContextGetInfo(declared=%d) wrote byte %d = %#x, want 0xCD",
					declared, index, buffer[index])
			}
		}
	}
	checkInfo(104)
	checkInfo(0)

	var currentInfo cabi.Info
	currentInfo.StructSize = cabi.SizeofInfo
	if status := app.api.ContextGetInfo(app.ctx, &currentInfo); status != cabi.OK {
		t.Fatalf("current ContextGetInfo = %d", status)
	}
	runtime.KeepAlive(&currentInfo)
	if currentInfo.StructSize != 112 || cGoString(currentInfo.PlatformID) != testChromePlatformID ||
		currentInfo.WindowBackdropCapabilities != supported {
		t.Fatalf("current info = struct %d platform %q backdrop %#x, want 112/%q/%#x",
			currentInfo.StructSize, cGoString(currentInfo.PlatformID),
			currentInfo.WindowBackdropCapabilities, testChromePlatformID, supported)
	}
}

func TestPlatformAdapterLegacyAndCurrentSizes(t *testing.T) {
	api, err := ensureLoaded("")
	if err != nil {
		t.Fatalf("ensureLoaded: %v", err)
	}
	registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
	if err != nil {
		t.Fatalf("LoadSymbol(wy_register_platform_adapter): %v", err)
	}
	var register func(adapter unsafe.Pointer) int32
	purego.RegisterFunc(&register, registerAddr)

	registerAdapter := func(id string, adapter fakePlatformAdapter) int32 {
		idPtr, idBuf := cstr(id)
		adapter.ID = idPtr
		adapter.ABIVersion = api.Version()
		status := register(unsafe.Pointer(&adapter))
		runtime.KeepAlive(&adapter)
		runtime.KeepAlive(idBuf)
		return status
	}

	// Zero struct_size means the legacy 392-byte layout: appended backdrop
	// callback slots are neither read nor copied (poisoned trailing fields are
	// ignored and normalized to null).
	if status := registerAdapter("go-wenyi-legacy-zero-392", fakePlatformAdapter{
		StructSize:                 0,
		Capabilities:               0,
		WindowBackdropCapabilities: 0xDEADBEEF,
		SetWindowBackdrop:          0xDEADBEEF,
	}); status != cabi.OK {
		t.Fatalf("register legacy zero struct_size adapter = %d, want OK", status)
	}
	if status := registerAdapter("go-wenyi-legacy-zero-392", fakePlatformAdapter{
		StructSize:   0,
		Capabilities: 0,
	}); status != cabi.ErrInvalidState {
		t.Fatalf("duplicate legacy zero adapter = %d, want invalid state", status)
	}
	if status := registerAdapter("go-wenyi-legacy-explicit-392", fakePlatformAdapter{
		StructSize:                 392,
		Capabilities:               0,
		WindowBackdropCapabilities: 0xDEADBEEF,
		SetWindowBackdrop:          0xDEADBEEF,
	}); status != cabi.OK {
		t.Fatalf("register explicit 392-byte adapter = %d, want OK", status)
	}

	// Advertising the backdrop capability requires a full current 408-byte
	// descriptor with both appended callbacks; legacy 392/zero descriptors
	// normalize those callbacks to null and are rejected.
	for _, sized := range []struct {
		id   string
		size uint32
	}{
		{"go-wenyi-legacy-zero-backdrop-cap", 0},
		{"go-wenyi-legacy-392-backdrop-cap", 392},
	} {
		if status := registerAdapter(sized.id, fakePlatformAdapter{
			StructSize:                 sized.size,
			Capabilities:               fakeCapabilityWindowBackdrop,
			WindowBackdropCapabilities: 0x1234,
			SetWindowBackdrop:          0x5678,
		}); status != cabi.ErrInvalidArgument {
			t.Fatalf("register %s = %d, want invalid argument", sized.id, status)
		}
	}
	if status := registerAdapter("go-wenyi-current-408", fakePlatformAdapter{
		StructSize:                 408,
		Capabilities:               fakeCapabilityWindowBackdrop,
		WindowBackdropCapabilities: 0x1234,
		SetWindowBackdrop:          0x5678,
	}); status != cabi.OK {
		t.Fatalf("register current 408-byte adapter = %d, want OK", status)
	}
}

func TestWindowBackdropHighContrastTransitions(t *testing.T) {
	resetFakeChromeState()
	supported := WindowBackdropBlur | WindowBackdropTint
	fakeChromeState.mu.Lock()
	fakeChromeState.backdropSupported = supported
	fakeChromeState.mu.Unlock()
	app := newFakeChromeApp(t, testChromePlatformID)
	win, err := app.NewWindow(WindowOptions{
		Title: "contrast", Width: 400, Height: 300, Show: false,
		Backdrop: WindowBackdropDesc{
			Flags:         supported,
			FallbackColor: RGB(90, 80, 70),
		},
	})
	if err != nil {
		t.Fatalf("NewWindow(backdrop): %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	metrics, err := win.Metrics()
	if err != nil {
		t.Fatalf("initial Metrics: %v", err)
	}
	if !metrics.Backdrop.NativeActive || metrics.Backdrop.FallbackActive ||
		metrics.Backdrop.HighContrastDisabled || metrics.Backdrop.ActiveFlags != supported {
		t.Fatalf("initial backdrop = %+v, want native active", metrics.Backdrop)
	}
	fakeChromeState.mu.Lock()
	disableBefore := fakeChromeState.backdropDisableCalls
	fakeChromeState.themeFlags |= SystemThemeHighContrast
	fakeChromeState.themeEventPending = true
	fakeChromeState.mu.Unlock()

	var events []WindowEvent
	if err := win.pumpEvents(func(ev WindowEvent) bool {
		events = append(events, ev)
		return false
	}); err != nil {
		t.Fatalf("pump high-contrast theme event: %v", err)
	}
	if len(events) == 0 || events[len(events)-1].Type != WindowEventThemeChanged {
		t.Fatalf("theme change events = %+v, want WindowEventThemeChanged", events)
	}
	metrics, err = win.Metrics()
	if err != nil {
		t.Fatalf("high-contrast Metrics: %v", err)
	}
	if !metrics.Backdrop.HighContrastDisabled || metrics.Backdrop.NativeActive ||
		metrics.Backdrop.ActiveFlags != 0 || !metrics.Backdrop.FallbackActive ||
		!metrics.Backdrop.Active || metrics.Backdrop.FallbackColor != RGB(90, 80, 70) {
		t.Fatalf("high-contrast backdrop = %+v, want disabled native + fallback", metrics.Backdrop)
	}
	fakeChromeState.mu.Lock()
	disableAfter := fakeChromeState.backdropDisableCalls
	requestedAfter := fakeChromeState.backdropRequested
	fakeChromeState.themeFlags &^= SystemThemeHighContrast
	fakeChromeState.themeEventPending = true
	fakeChromeState.mu.Unlock()
	if disableAfter <= disableBefore || requestedAfter != 0 {
		t.Fatalf("entering high contrast disable calls=%d requested=%#x, want disable call and 0",
			disableAfter, requestedAfter)
	}

	events = nil
	if err := win.pumpEvents(func(ev WindowEvent) bool {
		events = append(events, ev)
		return false
	}); err != nil {
		t.Fatalf("pump high-contrast exit theme event: %v", err)
	}
	if len(events) == 0 || events[len(events)-1].Type != WindowEventThemeChanged {
		t.Fatalf("theme exit events = %+v, want WindowEventThemeChanged", events)
	}
	metrics, err = win.Metrics()
	if err != nil {
		t.Fatalf("restored Metrics: %v", err)
	}
	if metrics.Backdrop.HighContrastDisabled || !metrics.Backdrop.NativeActive ||
		metrics.Backdrop.ActiveFlags != supported || metrics.Backdrop.FallbackActive ||
		metrics.Backdrop.RequestedFlags != supported {
		t.Fatalf("restored backdrop = %+v, want native active again", metrics.Backdrop)
	}
	fakeChromeState.mu.Lock()
	requestedAfterRestore := fakeChromeState.backdropRequested
	fakeChromeState.mu.Unlock()
	if requestedAfterRestore != supported {
		t.Fatalf("restored native requested flags = %#x, want %#x", requestedAfterRestore, supported)
	}
}
