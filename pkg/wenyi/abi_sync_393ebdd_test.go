// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"math"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestStyleTransitionHelpersAndNativeBehavior(t *testing.T) {
	if StyleTransitionBackground != 1<<0 || StyleTransitionBorder != 1<<1 ||
		StyleTransitionOpacity != 1<<2 || StyleTransitionTransform != 1<<3 ||
		StyleTransitionGeometry != 1<<4 || StyleTransitionAll != 0x1f {
		t.Fatal("StyleTransition constants do not mirror WY_STYLE_TRANSITION_*")
	}
	if StyleTransitionFlagIgnoreReducedMotion != 1<<0 || StyleFlagOpacityExplicit != 1<<16 {
		t.Fatal("style transition flag constants do not mirror WY_STYLE_* flags")
	}
	if cabi.StyleTransitionBackground != 1 || cabi.StyleTransitionBorder != 2 ||
		cabi.StyleTransitionOpacity != 4 || cabi.StyleTransitionTransform != 8 ||
		cabi.StyleTransitionGeometry != 16 || cabi.StyleTransitionAll != 31 ||
		cabi.StyleTransitionFlagIgnoreReducedMotion != 1 || cabi.StyleFlagOpacityExplicit != 1<<16 {
		t.Fatal("cabi style transition constants mismatch")
	}

	style := NewStyle().
		Absolute().Left(10).Top(10).Width(100).Height(40).
		Background(RGB(0, 0, 0)).
		Opacity(1).
		Transition(StyleTransitionBackground|StyleTransitionOpacity, 100, EasingLinear).
		TransitionDelay(0).
		TransitionIgnoreReducedMotion(true)
	raw := style.toC()
	if raw.StructSize != cabi.SizeofStyle || raw.StructSize != 320 {
		t.Fatalf("style struct_size = %d, want 320", raw.StructSize)
	}
	if raw.TransitionProperties != uint32(StyleTransitionBackground|StyleTransitionOpacity) ||
		raw.TransitionDurationMS != 100 || raw.TransitionDelayMS != 0 ||
		raw.TransitionEasing != int32(EasingLinear) {
		t.Fatalf("transition fields = props %#x duration %d delay %d easing %d",
			raw.TransitionProperties, raw.TransitionDurationMS, raw.TransitionDelayMS, raw.TransitionEasing)
	}
	wantFlags := StyleTransitionFlagIgnoreReducedMotion | StyleFlagOpacityExplicit
	if raw.TransitionFlags != wantFlags {
		t.Fatalf("transition flags = %#x, want %#x", raw.TransitionFlags, wantFlags)
	}
	cleared := style.TransitionIgnoreReducedMotion(false).toC()
	if cleared.TransitionFlags != StyleFlagOpacityExplicit {
		t.Fatalf("cleared transition flags = %#x, want opacity explicit only", cleared.TransitionFlags)
	}
	if NewStyle().toC().TransitionFlags != 0 {
		t.Fatal("default style transition flags should be zero")
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	button := NewButton(root, "Fade", style, TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit base: %v", err)
	}
	computed, err := button.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle base: %v", err)
	}
	if computed.TransitionDurationMS != 100 || computed.TransitionDelayMS != 0 ||
		computed.TransitionEasing != EasingLinear ||
		computed.TransitionProperties != StyleTransitionBackground|StyleTransitionOpacity ||
		computed.TransitionFlags != wantFlags {
		t.Fatalf("computed transition fields = %+v", computed)
	}

	if err := button.SetStateStyle(StateHover, NewStyle().Background(RGB(200, 0, 0)).Opacity(0.5)); err != nil {
		t.Fatalf("SetStateStyle hover: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit hover state: %v", err)
	}
	if err := window.InjectPointer(PointerMove, 60, 30, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	if computed, err = button.ComputedStyle(); err != nil {
		t.Fatalf("ComputedStyle transition start: %v", err)
	}
	if computed.Background != RGB(0, 0, 0) || computed.Opacity != 1 {
		t.Fatalf("transition start = bg %v opacity %v, want black/1", computed.Background, computed.Opacity)
	}
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("App.Frame(0.05): %v", err)
	}
	computed, err = button.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle midpoint: %v", err)
	}
	if computed.Background.R < 95 || computed.Background.R > 105 ||
		computed.Background.G != 0 || computed.Background.B != 0 ||
		math.Abs(float64(computed.Opacity-0.75)) > 0.02 {
		t.Fatalf("transition midpoint = bg %v opacity %v, want red~100/opacity~0.75",
			computed.Background, computed.Opacity)
	}
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("App.Frame(0.05) finish: %v", err)
	}
	computed, err = button.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle target: %v", err)
	}
	if computed.Background != RGB(200, 0, 0) || computed.Opacity != 0.5 {
		t.Fatalf("transition target = bg %v opacity %v, want red/0.5", computed.Background, computed.Opacity)
	}

	// Optional delay holds the start value until the delay elapses.
	delayed := NewButton(root, "Delayed",
		NewStyle().Absolute().Left(10).Top(80).Width(100).Height(40).
			Background(RGB(0, 0, 0)).
			Transition(StyleTransitionBackground, 100, EasingEaseOut).
			TransitionDelay(50).
			TransitionIgnoreReducedMotion(true), TextStyle{})
	if delayed.Err() != nil {
		t.Fatalf("NewButton delayed: %v", delayed.Err())
	}
	if err := delayed.SetStateStyle(StateHover, NewStyle().Background(RGB(200, 0, 0))); err != nil {
		t.Fatalf("delayed SetStateStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit delayed: %v", err)
	}
	delayedComputed, err := delayed.ComputedStyle()
	if err != nil || delayedComputed.TransitionDelayMS != 50 ||
		delayedComputed.TransitionEasing != EasingEaseOut ||
		delayedComputed.TransitionFlags&StyleTransitionFlagIgnoreReducedMotion == 0 {
		t.Fatalf("delayed transition snapshot = delay %d easing %v flags %#x err=%v",
			delayedComputed.TransitionDelayMS, delayedComputed.TransitionEasing,
			delayedComputed.TransitionFlags, err)
	}
	if err := window.InjectPointer(PointerMove, 60, 100, 0); err != nil {
		t.Fatalf("InjectPointer delayed: %v", err)
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("Frame delayed partial: %v", err)
	}
	if computed, err = delayed.ComputedStyle(); err != nil || computed.Background != RGB(0, 0, 0) {
		t.Fatalf("delayed partial = bg %v err=%v, want black", computed.Background, err)
	}
	if err := app.Frame(0.20); err != nil {
		t.Fatalf("Frame delayed finish: %v", err)
	}
	if computed, err = delayed.ComputedStyle(); err != nil || computed.Background != RGB(200, 0, 0) {
		t.Fatalf("delayed finish = bg %v err=%v, want red", computed.Background, err)
	}

	// Explicit opacity 1.0 overrides a base opacity of 0.5, while an unset
	// opacity field in a state style inherits the base value.
	opacityBox := NewContainer(root, NewStyle().
		Absolute().Left(10).Top(140).Width(100).Height(40).
		Background(RGB(0, 0, 0)).Opacity(0.5))
	if opacityBox.Err() != nil {
		t.Fatalf("opacity container: %v", opacityBox.Err())
	}
	if err := opacityBox.SetStateStyle(StateHover, NewStyle().Background(RGB(20, 30, 40)).Opacity(1.0)); err != nil {
		t.Fatalf("opacity explicit SetStateStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit opacity: %v", err)
	}
	if err := window.InjectPointer(PointerMove, 60, 160, 0); err != nil {
		t.Fatalf("InjectPointer opacity: %v", err)
	}
	computed, err = opacityBox.ComputedStyle()
	if err != nil || computed.Background != RGB(20, 30, 40) || computed.Opacity != 1 {
		t.Fatalf("explicit opacity state = bg %v opacity %v err=%v, want 20,30,40/1",
			computed.Background, computed.Opacity, err)
	}
	inheritBox := NewContainer(root, NewStyle().
		Absolute().Left(130).Top(140).Width(100).Height(40).
		Background(RGB(0, 0, 0)).Opacity(0.5))
	if inheritBox.Err() != nil {
		t.Fatalf("inherit container: %v", inheritBox.Err())
	}
	if err := inheritBox.SetStateStyle(StateHover, NewStyle().Background(RGB(50, 60, 70))); err != nil {
		t.Fatalf("opacity inherit SetStateStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit opacity inherit: %v", err)
	}
	if err := window.InjectPointer(PointerMove, 180, 160, 0); err != nil {
		t.Fatalf("InjectPointer opacity inherit enter: %v", err)
	}
	computed, err = inheritBox.ComputedStyle()
	if err != nil || computed.Background != RGB(50, 60, 70) || math.Abs(float64(computed.Opacity-0.5)) > 0.001 {
		t.Fatalf("inherited opacity state = bg %v opacity %v err=%v, want 50,60,70/0.5",
			computed.Background, computed.Opacity, err)
	}

	// Invalid transition metadata is rejected by the native style validator.
	requireErrorStatusOp(t, opacityBox.SetStyle(NewStyle().Transition(StyleTransition(1<<20), 10, EasingLinear)),
		StatusInvalidArgument, "Element.SetStyle")
	requireErrorStatusOp(t, opacityBox.SetStyle(NewStyle().Transition(StyleTransitionBackground, 10, Easing(5))),
		StatusInvalidArgument, "Element.SetStyle")
}

func TestWindowBackdropBindingsWithFakePlatform(t *testing.T) {
	if WindowBackdropBlur != 1<<0 || WindowBackdropTint != 1<<1 ||
		WindowBackdropNoise != 1<<2 || WindowBackdropDesaturate != 1<<3 ||
		cabi.WindowBackdropBlur != 1 || cabi.WindowBackdropTint != 2 ||
		cabi.WindowBackdropNoise != 4 || cabi.WindowBackdropDesaturate != 8 {
		t.Fatal("WindowBackdrop constants do not mirror WY_WINDOW_BACKDROP_*")
	}
	if PlatformCapabilityWindowBackdrop != 1<<26 || cabi.PlatformCapabilityWindowBackdrop != 1<<26 {
		t.Fatal("PlatformCapabilityWindowBackdrop does not mirror 1<<26")
	}
	if def := DefaultWindowBackdropDesc(); def.Flags != 0 || def.FallbackColor != RGB(0, 0, 0) {
		t.Fatalf("DefaultWindowBackdropDesc = %+v, want disabled/opaque black", def)
	}

	resetFakeChromeState()
	supported := WindowBackdropBlur | WindowBackdropTint
	fakeChromeState.mu.Lock()
	fakeChromeState.backdropSupported = supported
	fakeChromeState.mu.Unlock()
	app := newFakeChromeApp(t, testChromePlatformID)
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.WindowBackdropCapabilities != supported {
		t.Fatalf("WindowBackdropCapabilities = %#x, want %#x", info.WindowBackdropCapabilities, supported)
	}

	requested := WindowBackdropBlur | WindowBackdropTint | WindowBackdropNoise
	win, err := app.NewWindow(WindowOptions{
		Title: "backdrop-native", Width: 400, Height: 300, Show: false,
		Backdrop: WindowBackdropDesc{
			Flags:         requested,
			BlurRadius:    12,
			Tint:          RGBA(20, 30, 40, 128),
			NoiseOpacity:  0.25,
			Desaturate:    0.5,
			FallbackColor: RGBA(10, 20, 30, 0),
		},
	})
	if err != nil {
		t.Fatalf("NewWindow(backdrop): %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	fakeChromeState.mu.Lock()
	callbackRequested := fakeChromeState.backdropRequested
	callbackCalls := fakeChromeState.backdropSetCalls
	fakeChromeState.mu.Unlock()
	if callbackRequested != supported || callbackCalls != 1 {
		t.Fatalf("native backdrop callback requested=%#x calls=%d, want %#x/1",
			callbackRequested, callbackCalls, supported)
	}
	metrics, err := win.Metrics()
	if err != nil {
		t.Fatalf("Window.Metrics: %v", err)
	}
	bd := metrics.Backdrop
	if bd.SupportedFlags != supported || bd.RequestedFlags != requested ||
		bd.ActiveFlags != supported || !bd.Supported || !bd.Active ||
		!bd.NativeActive || bd.FallbackActive || bd.HighContrastDisabled ||
		bd.FallbackColor != RGB(10, 20, 30) {
		t.Fatalf("native backdrop metrics = %+v", bd)
	}

	// Unsupported requested fields fall back to the resolved opaque fallback color.
	fakeChromeState.mu.Lock()
	fakeChromeState.backdropSupported = WindowBackdropBlur
	fakeChromeState.mu.Unlock()
	fallbackWin, err := app.NewWindow(WindowOptions{
		Title: "backdrop-fallback", Width: 400, Height: 300, Show: false,
		Backdrop: WindowBackdropDesc{
			Flags:         WindowBackdropTint,
			FallbackColor: RGB(90, 80, 70),
		},
	})
	if err != nil {
		t.Fatalf("NewWindow(fallback): %v", err)
	}
	t.Cleanup(func() { _ = fallbackWin.Close() })
	fallbackMetrics, err := fallbackWin.Metrics()
	if err != nil {
		t.Fatalf("fallback Window.Metrics: %v", err)
	}
	fb := fallbackMetrics.Backdrop
	if fb.SupportedFlags != WindowBackdropBlur || fb.RequestedFlags != WindowBackdropTint ||
		fb.ActiveFlags != 0 || !fb.Supported || !fb.Active || fb.NativeActive ||
		!fb.FallbackActive || fb.HighContrastDisabled || fb.FallbackColor != RGB(90, 80, 70) {
		t.Fatalf("fallback backdrop metrics = %+v", fb)
	}
	// Fallback backdrops composite as the deterministic opaque scene clear color.
	if err := fallbackWin.Root().SetStyle(NewStyle().
		WidthPercent(100).HeightPercent(100).Background(RGBA(0, 0, 0, 0))); err != nil {
		t.Fatalf("fallback root SetStyle: %v", err)
	}
	if err := fallbackWin.Commit(true); err != nil {
		t.Fatalf("fallback Commit: %v", err)
	}
	fallbackImage, err := fallbackWin.CaptureImage()
	if err != nil {
		t.Fatalf("fallback CaptureImage: %v", err)
	}
	fallbackPixels, fw, fh, fstride := fallbackImage.Data()
	if fw < 40 || fh < 30 || len(fallbackPixels) != fstride*fh {
		fallbackImage.Close()
		t.Fatalf("fallback capture = %dx%d stride %d len %d", fw, fh, fstride, len(fallbackPixels))
	}
	if got := capturedRGBAAt(fallbackPixels, fstride, 0, 0); got != RGB(90, 80, 70) {
		fallbackImage.Close()
		t.Fatalf("fallback capture pixel = %v, want %v", got, RGB(90, 80, 70))
	}
	fallbackImage.Close()

	// A disabled backdrop request reports capability only.
	plainWin, err := app.NewWindow(WindowOptions{Title: "backdrop-disabled", Width: 400, Height: 300, Show: false})
	if err != nil {
		t.Fatalf("NewWindow(plain): %v", err)
	}
	t.Cleanup(func() { _ = plainWin.Close() })
	plainMetrics, err := plainWin.Metrics()
	if err != nil {
		t.Fatalf("plain Window.Metrics: %v", err)
	}
	if plainMetrics.Backdrop.RequestedFlags != 0 || plainMetrics.Backdrop.Active ||
		plainMetrics.Backdrop.FallbackActive || plainMetrics.Backdrop.SupportedFlags != WindowBackdropBlur {
		t.Fatalf("disabled backdrop metrics = %+v", plainMetrics.Backdrop)
	}

	// Native validation rejects unknown backdrop bits before window creation.
	if _, err := app.NewWindow(WindowOptions{
		Title: "backdrop-invalid", Width: 400, Height: 300, Show: false,
		Backdrop: WindowBackdropDesc{Flags: 1 << 20},
	}); err == nil {
		t.Fatal("invalid backdrop flags should fail window creation")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_window_create")
	}
}

func TestPopupOverlayBindings(t *testing.T) {
	if TypePopup != 30 || cabi.TypePopup != 30 {
		t.Fatalf("TypePopup = %d/%d, want 30", TypePopup, cabi.TypePopup)
	}
	placements := []struct {
		got  PopupPlacement
		want PopupPlacement
	}{
		{PopupPlacementBottomStart, 0}, {PopupPlacementBottomEnd, 1},
		{PopupPlacementTopStart, 2}, {PopupPlacementTopEnd, 3},
		{PopupPlacementRightStart, 4}, {PopupPlacementRightEnd, 5},
		{PopupPlacementLeftStart, 6}, {PopupPlacementLeftEnd, 7},
		{PopupPlacementCenter, 8},
	}
	for _, placement := range placements {
		if placement.got != placement.want {
			t.Fatalf("PopupPlacement = %d, want %d", placement.got, placement.want)
		}
	}
	if bad := NewPopup(nil, NewStyle()); bad == nil || bad.Err() == nil {
		t.Fatal("NewPopup(nil) should record an error")
	}
	if bad, err := NewPopupE(nil, NewStyle()); err == nil || bad != nil {
		t.Fatal("NewPopupE(nil) should fail")
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	trigger := NewButton(root, "Trigger", NewStyle().Absolute().Left(10).Top(10).Width(80).Height(30), TextStyle{})
	if trigger.Err() != nil {
		t.Fatalf("trigger button: %v", trigger.Err())
	}
	popup, err := NewPopupE(root, NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	if info, err := popup.Info(); err != nil || info.TypeID != TypePopup {
		t.Fatalf("popup Info = %+v err=%v, want type %d", info, err, TypePopup)
	}
	if popup.Placement() != PopupPlacementBottomStart || popup.OffsetX() != 0 || popup.OffsetY() != 0 {
		t.Fatalf("popup defaults = placement %v offsets %v/%v", popup.Placement(), popup.OffsetX(), popup.OffsetY())
	}
	if err := popup.SetAnchor(trigger); err != nil {
		t.Fatalf("SetAnchor: %v", err)
	}
	if err := popup.SetPlacement(PopupPlacementBottomStart); err != nil {
		t.Fatalf("SetPlacement: %v", err)
	}
	if err := popup.SetOffsetX(0); err != nil {
		t.Fatalf("SetOffsetX: %v", err)
	}
	if err := popup.SetOffsetY(0); err != nil {
		t.Fatalf("SetOffsetY: %v", err)
	}
	if err := popup.SetCloseOnEscape(true); err != nil {
		t.Fatalf("SetCloseOnEscape: %v", err)
	}
	if err := popup.SetCloseOnBackdrop(true); err != nil {
		t.Fatalf("SetCloseOnBackdrop: %v", err)
	}
	if err := popup.SetTrapFocus(true); err != nil {
		t.Fatalf("SetTrapFocus: %v", err)
	}
	if err := popup.SetReturnFocus(trigger); err != nil {
		t.Fatalf("SetReturnFocus: %v", err)
	}
	first := NewButton(popup, "First", NewStyle().Width(80).Height(24), TextStyle{})
	second := NewButton(popup, "Second", NewStyle().Width(80).Height(24), TextStyle{})
	if first.Err() != nil || second.Err() != nil {
		t.Fatalf("popup children: first=%v second=%v", first.Err(), second.Err())
	}
	if _, err := popup.OnOpened(nil); err == nil {
		t.Fatal("OnOpened(nil) expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnOpened")
	}
	var opened, closed, shown, hidden, dismissed int
	closeSub := func(sub *Subscription, err error) {
		if err != nil {
			t.Fatalf("popup subscribe: %v", err)
		}
		t.Cleanup(func() { _ = sub.Close() })
	}
	sub, err := popup.OnOpened(func(Event) { opened++ })
	closeSub(sub, err)
	sub, err = popup.OnClosed(func(Event) { closed++ })
	closeSub(sub, err)
	sub, err = popup.OnShown(func(Event) { shown++ })
	closeSub(sub, err)
	sub, err = popup.OnHidden(func(Event) { hidden++ })
	closeSub(sub, err)
	sub, err = popup.OnDismissed(func(Event) { dismissed++ })
	closeSub(sub, err)

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit initial: %v", err)
	}
	if err := trigger.Focus(); err != nil {
		t.Fatalf("trigger Focus: %v", err)
	}
	if !trigger.Focused() {
		t.Fatal("trigger not focused before popup show")
	}
	if err := popup.Show(); err != nil {
		t.Fatalf("popup.Show: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit popup show: %v", err)
	}
	if !popup.Open() || !first.Focused() || trigger.Focused() {
		t.Fatalf("popup show state = open:%v first:%v trigger:%v", popup.Open(), first.Focused(), trigger.Focused())
	}
	if opened == 0 || shown == 0 {
		t.Fatalf("popup show events opened=%d shown=%d", opened, shown)
	}
	rect, err := popup.Layout()
	if err != nil {
		t.Fatalf("popup.Layout: %v", err)
	}
	if rect.W <= 0 || rect.H <= 0 || rect.X < 0 || rect.Y < 0 || rect.X+rect.W > 800.01 || rect.Y+rect.H > 600.01 {
		t.Fatalf("popup layout outside viewport = %+v", rect)
	}
	if err := window.InjectKey(KeyDown, KeyTab, 0); err != nil {
		t.Fatalf("InjectKey Tab: %v", err)
	}
	if !second.Focused() {
		t.Fatal("focus trap Tab did not move to second child")
	}
	if err := window.InjectKey(KeyDown, KeyTab, 0); err != nil {
		t.Fatalf("InjectKey Tab wrap: %v", err)
	}
	if !first.Focused() {
		t.Fatal("focus trap Tab did not wrap to first child")
	}
	if err := window.InjectKey(KeyDown, 27, 0); err != nil {
		t.Fatalf("InjectKey Escape: %v", err)
	}
	if popup.Open() || !trigger.Focused() || dismissed == 0 || closed == 0 || hidden == 0 {
		t.Fatalf("popup escape state open=%v triggerFocused=%v events opened=%d closed=%d shown=%d hidden=%d dismissed=%d",
			popup.Open(), trigger.Focused(), opened, closed, shown, hidden, dismissed)
	}

	// OpenAt places the popup at an explicit screen point, clamped in the viewport.
	if err := popup.OpenAt(780, 580); err != nil {
		t.Fatalf("popup.OpenAt: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit popup OpenAt: %v", err)
	}
	rect, err = popup.Layout()
	if err != nil {
		t.Fatalf("popup.Layout after OpenAt: %v", err)
	}
	if !popup.Open() || rect.X < 0 || rect.Y < 0 || rect.X+rect.W > 800.01 || rect.Y+rect.H > 600.01 {
		t.Fatalf("popup OpenAt layout = %+v open=%v", rect, popup.Open())
	}
	if err := popup.Hide(); err != nil {
		t.Fatalf("popup.Hide: %v", err)
	}
	if err := popup.SetPlacement(PopupPlacement(99)); err == nil {
		t.Fatal("invalid PopupPlacement should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.SetPlacement")
	}
	requireErrorStatusOp(t, popup.SetOffsetX(math.NaN()), StatusInvalidArgument, "Element.SetOffsetX")
}

func TestDataRowThunkValidationAndPanicContainment(t *testing.T) {
	ensureCallbacks()
	state := &dataProviderState{}
	id := dataProviders.add(state)
	defer dataProviders.remove(id)
	if got := dataRowThunk(id, nil, 0, 0); got != int(cabi.ErrUnsupported) {
		t.Fatalf("dataRowThunk without rowBuilder = %d, want unsupported", got)
	}
	state.rowBuilder = func(int, *Element) {}
	if got := dataRowThunk(id, nil, 0, 0); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("dataRowThunk nil context = %d, want invalid argument", got)
	}
	if got := dataRowThunk(id, unsafe.Pointer(&state), 0, 0); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("dataRowThunk zero host = %d, want invalid argument", got)
	}
	if got := dataRowThunk(0xdeadbeef, nil, 0, 0); got != int(cabi.ErrInvalidState) {
		t.Fatalf("dataRowThunk missing state = %d, want invalid state", got)
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	state.app = app
	state.scene = window.scene
	rootHandle := window.root.Handle()
	ctx := window.ctx

	state.rowBuilder = func(int, *Element) { panic("row builder boom") }
	if got := dataRowThunk(id, ctx, 0, rootHandle); got != int(cabi.ErrInvalidState) {
		t.Fatalf("panicking dataRowThunk = %d, want invalid state", got)
	}

	called := false
	state.rowBuilder = func(index int, host *Element) {
		called = true
		handle := uint64(0)
		if host != nil {
			handle = host.Handle()
		}
		if index != 3 || host == nil || handle != rootHandle {
			t.Errorf("row builder args index=%d host=%v handle=%#x, want 3/%#x",
				index, host, handle, rootHandle)
		}
	}
	if got := dataRowThunk(id, ctx, 3, rootHandle); got != int(cabi.OK) || !called {
		t.Fatalf("dataRowThunk valid = %d called=%v, want OK/true", got, called)
	}
}

func TestListRowBuilderAndRowStateStyles(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	list := NewList(root, 40, 20, NewStyle().Absolute().Left(10).Top(10).Width(180).Height(40), TextStyle{})
	if list.Err() != nil {
		t.Fatalf("NewList: %v", list.Err())
	}
	if list.RowStateStyles() {
		t.Fatal("new List RowStateStyles should default to false")
	}
	var builderIndices []int
	var builderErrs []error
	provider := DataProvider{
		Count: func() int { return 10 },
		RowBuilder: func(index int, host *Element) {
			builderIndices = append(builderIndices, index)
			if host == nil || !host.Valid() {
				builderErrs = append(builderErrs, &Error{Op: "RowBuilder", Status: StatusInvalidHandle, Message: "row host is invalid"})
				return
			}
			iconColor := RGB(255, 0, 0)
			if index%2 != 0 {
				iconColor = RGB(0, 255, 0)
			}
			icon := NewContainer(host, NewStyle().Width(12).Height(12).Background(iconColor))
			label := NewText(host, fmt.Sprintf("Row %d", index),
				NewStyle().Width(120).Height(20), NewTextStyle().Size(14).Color(RGB(255, 255, 255)))
			if icon.Err() != nil {
				builderErrs = append(builderErrs, icon.Err())
			}
			if label.Err() != nil {
				builderErrs = append(builderErrs, label.Err())
			}
		},
	}
	if err := NewList(root, 100, 20, NewStyle(), TextStyle{}).SetDataProvider(DataProvider{Count: func() int { return 1 }}); err == nil {
		t.Fatal("provider with Count only should be rejected")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.SetDataProvider")
	}
	if err := list.SetDataProvider(provider); err != nil {
		t.Fatalf("SetDataProvider RowBuilder: %v", err)
	}
	if info, err := list.GetDataProvider(); err != nil || !info.Installed || info.RowBuilder == 0 || info.Count == 0 {
		t.Fatalf("GetDataProvider = %+v err=%v, want installed with RowBuilder", info, err)
	}
	if err := list.SetMany(map[Property]Value{
		PropRecycle:        BoolValue(true),
		PropVariableHeight: BoolValue(true),
		PropOverscan:       IntValue(0),
	}); err != nil {
		t.Fatalf("SetMany list flags: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit row builder list: %v", err)
	}
	if len(builderErrs) != 0 {
		t.Fatalf("RowBuilder child construction errors: %v", builderErrs)
	}
	if len(builderIndices) < 2 {
		t.Fatalf("RowBuilder calls = %v, want at least visible rows 0 and 1", builderIndices)
	}
	if list.ItemCount() != 10 {
		t.Fatalf("ItemCount = %d, want 10", list.ItemCount())
	}
	rowHandle, err := list.ItemHandle(1)
	if err != nil || rowHandle == 0 {
		t.Fatalf("ItemHandle(1) = %#x err=%v", rowHandle, err)
	}
	row, err := window.Wrap(rowHandle)
	if err != nil {
		t.Fatalf("Window.Wrap(row): %v", err)
	}
	children, err := row.Children()
	if err != nil || len(children) != 2 {
		t.Fatalf("row children = %d err=%v, want 2", len(children), err)
	}
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage row builder: %v", err)
	}
	pixels, width, height, stride := img.Data()
	defer img.Close()
	if width != 800 || height != 600 {
		t.Fatalf("capture = %dx%d", width, height)
	}
	listRect, err := list.Layout()
	if err != nil {
		t.Fatalf("list.Layout: %v", err)
	}
	scan := func(y0, y1 int, want Color) bool {
		for y := y0; y < y1; y++ {
			for x := int(listRect.X); x < int(listRect.X+listRect.W); x++ {
				p := capturedRGBAAt(pixels, stride, x, y)
				if p.R == want.R && p.G == want.G && p.B == want.B {
					return true
				}
			}
		}
		return false
	}
	if !scan(int(listRect.Y), int(listRect.Y)+20, RGB(255, 0, 0)) {
		t.Fatal("row template 0 did not render its red icon")
	}
	if !scan(int(listRect.Y)+20, int(listRect.Y)+40, RGB(0, 255, 0)) {
		t.Fatal("row template 1 did not render its green icon")
	}

	// Recycling and scrolling call the builder again for new row indices.
	beforeScrollCalls := len(builderIndices)
	if err := list.SetOffset(40); err != nil {
		t.Fatalf("list.SetOffset: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit scrolled row builder list: %v", err)
	}
	if len(builderIndices) <= beforeScrollCalls {
		t.Fatalf("RowBuilder calls after scroll = %v (before %d)", builderIndices, beforeScrollCalls)
	}
	scrolled := map[int]bool{}
	for _, index := range builderIndices[beforeScrollCalls:] {
		scrolled[index] = true
	}
	if !scrolled[2] || !scrolled[3] {
		t.Fatalf("RowBuilder calls after scroll = %v, want rows 2 and 3", builderIndices[beforeScrollCalls:])
	}
	if len(builderErrs) != 0 {
		t.Fatalf("RowBuilder errors after scroll: %v", builderErrs)
	}

	// Default List applies state styles to the host; opting into row recipes
	// keeps the host base style and applies the state to materialized rows.
	styleList := NewList(root, 100, 20,
		NewStyle().Absolute().Left(210).Top(10).Width(180).Height(100).Background(RGB(0, 0, 255)), TextStyle{})
	if styleList.Err() != nil {
		t.Fatalf("NewList style: %v", styleList.Err())
	}
	if err := styleList.SetDataItems([]DataItem{
		{Text: "row 0", Height: 20}, {Text: "row 1", Height: 20},
		{Text: "row 2", Height: 20}, {Text: "row 3", Height: 20},
	}); err != nil {
		t.Fatalf("SetDataItems: %v", err)
	}
	if err := styleList.SetStateStyle(StateHover, NewStyle().Background(RGB(200, 0, 0))); err != nil {
		t.Fatalf("SetStateStyle hover: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit style list: %v", err)
	}
	if err := window.InjectPointer(PointerMove, 300, 20, 0); err != nil {
		t.Fatalf("InjectPointer style list: %v", err)
	}
	hostStyle, err := styleList.ComputedStyle()
	if err != nil || hostStyle.Background != RGB(200, 0, 0) {
		t.Fatalf("default host state style = %v err=%v, want hover red", hostStyle.Background, err)
	}
	if err := styleList.SetRowStateStyles(true); err != nil {
		t.Fatalf("SetRowStateStyles(true): %v", err)
	}
	if !styleList.RowStateStyles() {
		t.Fatal("RowStateStyles = false after setting true")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit row recipe list: %v", err)
	}
	if err := window.InjectPointer(PointerMove, 300, 20, 0); err != nil {
		t.Fatalf("InjectPointer row recipe list: %v", err)
	}
	hostStyle, err = styleList.ComputedStyle()
	if err != nil || hostStyle.Background != RGB(0, 0, 255) {
		t.Fatalf("row recipe host style = %v err=%v, want base blue", hostStyle.Background, err)
	}
	recipeRowHandle, err := styleList.ItemHandle(0)
	if err != nil || recipeRowHandle == 0 {
		t.Fatalf("styleList ItemHandle(0) = %#x err=%v", recipeRowHandle, err)
	}
	recipeRow, err := window.Wrap(recipeRowHandle)
	if err != nil {
		t.Fatalf("Wrap recipe row: %v", err)
	}
	rowStyle, err := recipeRow.ComputedStyle()
	if err != nil || rowStyle.Background != RGB(200, 0, 0) {
		t.Fatalf("hover row recipe style = %v err=%v, want red", rowStyle.Background, err)
	}
	if err := styleList.SetRowStateStyles(false); err != nil {
		t.Fatalf("SetRowStateStyles(false): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit toggled host style list: %v", err)
	}
	hostStyle, err = styleList.ComputedStyle()
	if err != nil || hostStyle.Background != RGB(200, 0, 0) {
		t.Fatalf("restored host state style = %v err=%v, want hover red", hostStyle.Background, err)
	}
	if err := styleList.SetRowStateStyles(true); err != nil {
		t.Fatalf("SetRowStateStyles(true) before reset: %v", err)
	}
	if err := styleList.ResetProperty(PropRowStateStyles); err != nil {
		t.Fatalf("ResetProperty(PropRowStateStyles): %v", err)
	}
	if styleList.RowStateStyles() {
		t.Fatal("ResetProperty(PropRowStateStyles) did not restore false")
	}
}
