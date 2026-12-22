// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Platform input capability bits reported in PlatformInfo.InputCapabilities
// (WY_INPUT_CAP_*). A set bit means the selected platform adapter implements
// that event route; the attached hardware still decides what arrives.
const (
	InputCapPointer        uint32 = cabi.InputCapPointer
	InputCapMultiPointer   uint32 = cabi.InputCapMultiPointer
	InputCapPressure       uint32 = cabi.InputCapPressure
	InputCapTouch          uint32 = cabi.InputCapTouch
	InputCapPen            uint32 = cabi.InputCapPen
	InputCapGesture        uint32 = cabi.InputCapGesture
	InputCapCursor         uint32 = cabi.InputCapCursor
	InputCapPointerCapture uint32 = cabi.InputCapPointerCapture
)

// Platform service capability bits reported in
// PlatformInfo.ServiceCapabilities (WY_SERVICE_CAP_*).
const (
	ServiceCapClipboardText uint32 = cabi.ServiceCapClipboardText
	ServiceCapDragDrop      uint32 = cabi.ServiceCapDragDrop
	ServiceCapDialogOpen    uint32 = cabi.ServiceCapDialogOpen
	ServiceCapDialogSave    uint32 = cabi.ServiceCapDialogSave
	ServiceCapDialogMessage uint32 = cabi.ServiceCapDialogMessage
	ServiceCapSystemTheme   uint32 = cabi.ServiceCapSystemTheme
)

// Font provider capability bits reported in
// PlatformInfo.FontCapabilities (WY_FONT_CAP_*).
const (
	FontCapSystemFallback uint32 = cabi.FontCapSystemFallback
	FontCapFontDir        uint32 = cabi.FontCapFontDir
	FontCapColorEmoji     uint32 = cabi.FontCapColorEmoji
)

// Window backdrop field bits (WY_WINDOW_BACKDROP_*).
const (
	WindowBackdropBlur       uint32 = cabi.WindowBackdropBlur
	WindowBackdropTint       uint32 = cabi.WindowBackdropTint
	WindowBackdropNoise      uint32 = cabi.WindowBackdropNoise
	WindowBackdropDesaturate uint32 = cabi.WindowBackdropDesaturate
)

// PlatformCapabilityWindowBackdrop mirrors
// WY_PLATFORM_CAPABILITY_WINDOW_BACKDROP, the adapter capability bit for
// generic native window backdrops.
const PlatformCapabilityWindowBackdrop uint32 = cabi.PlatformCapabilityWindowBackdrop

// WindowBackdropDesc is a generic window backdrop request. Flags selects the
// requested fields (WindowBackdropBlur, WindowBackdropTint,
// WindowBackdropNoise, WindowBackdropDesaturate); unselected fields are
// ignored. BlurRadius is in logical pixels (0..64); NoiseOpacity and
// Desaturate are 0..1. FallbackColor is used as an opaque deterministic
// background when requested fields are unsupported or suppressed by OS high
// contrast; alpha 0 still resolves to an opaque fallback.
type WindowBackdropDesc struct {
	Flags         uint32
	BlurRadius    float32
	Tint          Color
	NoiseOpacity  float32
	Desaturate    float32
	FallbackColor Color
}

// DefaultWindowBackdropDesc mirrors wy_window_backdrop_desc_init: zero flags
// (disabled) with opaque black fallback color.
func DefaultWindowBackdropDesc() WindowBackdropDesc {
	return WindowBackdropDesc{FallbackColor: RGB(0, 0, 0)}
}

func (d WindowBackdropDesc) toC() cabi.WindowBackdropDesc {
	return cabi.WindowBackdropDesc{
		StructSize:    cabi.SizeofWindowBackdropDesc,
		Flags:         d.Flags,
		BlurRadius:    d.BlurRadius,
		Tint:          d.Tint.toC(),
		NoiseOpacity:  d.NoiseOpacity,
		Desaturate:    d.Desaturate,
		FallbackColor: d.FallbackColor.toC(),
	}
}

// WindowBackdropState is the resolved per-window backdrop request,
// native-capability and activation state reported by Window.Metrics.
type WindowBackdropState struct {
	SupportedFlags       uint32
	RequestedFlags       uint32
	ActiveFlags          uint32
	Supported            bool
	Active               bool
	NativeActive         bool
	FallbackActive       bool
	HighContrastDisabled bool
	FallbackColor        Color
}

func windowBackdropStateFromC(raw cabi.WindowBackdropState) WindowBackdropState {
	return WindowBackdropState{
		SupportedFlags:       raw.SupportedFlags,
		RequestedFlags:       raw.RequestedFlags,
		ActiveFlags:          raw.ActiveFlags,
		Supported:            raw.Supported != 0,
		Active:               raw.Active != 0,
		NativeActive:         raw.NativeActive != 0,
		FallbackActive:       raw.FallbackActive != 0,
		HighContrastDisabled: raw.HighContrastDisabled != 0,
		FallbackColor:        colorFromC(raw.FallbackColor),
	}
}

// SystemTheme mirrors the public wy_system_theme OS appearance snapshot. It is
// platform appearance information (OS light/dark, contrast and colors), not a
// design theme.
type SystemTheme struct {
	ColorScheme int32
	Flags       uint32
	Accent      Color
	Background  Color
	Surface     Color
	Text        Color
}

// System color scheme values mirrored from wy_color_scheme.
const (
	ColorSchemeUnknown int32 = cabi.ColorSchemeUnknown
	ColorSchemeLight   int32 = cabi.ColorSchemeLight
	ColorSchemeDark    int32 = cabi.ColorSchemeDark
)

// System theme flag bits mirrored from WY_SYSTEM_THEME_*.
const (
	SystemThemeHighContrast  uint32 = cabi.SystemThemeHighContrast
	SystemThemeReducedMotion uint32 = cabi.SystemThemeReducedMotion
	SystemThemeSystemColors  uint32 = cabi.SystemThemeSystemColors
)

func systemThemeFromC(raw cabi.SystemTheme) SystemTheme {
	return SystemTheme{
		ColorScheme: raw.ColorScheme,
		Flags:       raw.Flags,
		Accent:      colorFromC(raw.Accent),
		Background:  colorFromC(raw.Background),
		Surface:     colorFromC(raw.Surface),
		Text:        colorFromC(raw.Text),
	}
}

// PlatformInfo mirrors the public wy_info snapshot returned by
// wy_context_get_info. On Android a framework window reports PlatformID
// "android", the backend "gpu" or "software", and the Android input/service
// capability mask; a headless context reports PlatformID "headless".
// SystemTheme is the last observed OS appearance snapshot stored in wy_info;
// call App.SystemTheme for a fresh platform query.
type PlatformInfo struct {
	Renderer                   Renderer
	Driver                     string
	Adapter                    string
	PixelWidth                 int
	PixelHeight                int
	DisplayScale               float32
	HDR                        bool
	SoftwareFallback           bool
	PlatformID                 string
	BackendID                  string
	Capabilities               uint32
	OutputColorSpace           int32
	InputCapabilities          uint32
	ServiceCapabilities        uint32
	SystemTheme                SystemTheme
	FontCapabilities           uint32
	WindowBackdropCapabilities uint32
}

// PlatformInfo returns the selected platform adapter, backend, size/scale and
// capability snapshot for this App. It is a single coarse C ABI call. The
// SystemTheme field is the last observed snapshot stored in wy_info; use
// App.SystemTheme to query the selected adapter on demand.
func (a *App) PlatformInfo() (PlatformInfo, error) {
	if !a.alive() {
		return PlatformInfo{}, invalidHandleError("App.PlatformInfo")
	}
	raw := cabi.Info{StructSize: cabi.SizeofInfo}
	status := a.api.ContextGetInfo(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return PlatformInfo{}, contextError(a.ctx, "App.PlatformInfo", status)
	}
	return PlatformInfo{
		Renderer:                   Renderer(raw.Renderer),
		Driver:                     cGoString(raw.Driver),
		Adapter:                    cGoString(raw.Adapter),
		PixelWidth:                 int(raw.PixelWidth),
		PixelHeight:                int(raw.PixelHeight),
		DisplayScale:               raw.DisplayScale,
		HDR:                        raw.HDR != 0,
		SoftwareFallback:           raw.SoftwareFallback != 0,
		PlatformID:                 cGoString(raw.PlatformID),
		BackendID:                  cGoString(raw.BackendID),
		Capabilities:               raw.Capabilities,
		OutputColorSpace:           raw.OutputColorSpace,
		InputCapabilities:          raw.InputCapabilities,
		ServiceCapabilities:        raw.ServiceCapabilities,
		SystemTheme:                systemThemeFromC(raw.SystemTheme),
		FontCapabilities:           raw.FontCapabilities,
		WindowBackdropCapabilities: raw.WindowBackdropCapabilities,
	}, nil
}

// SystemTheme queries the selected platform adapter for the current OS
// appearance through wy_context_get_system_theme and returns the refreshed
// snapshot (color scheme, high-contrast/reduced-motion/system-color flags and
// OS colors). Unlike PlatformInfo().SystemTheme, which only reports the last
// snapshot stored in wy_info, this call refreshes the platform route on demand
// and also updates the snapshot returned by later PlatformInfo calls. Headless
// or unsupported adapters return structured StatusUnsupported errors; closed or
// nil Apps return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread. The values are platform appearance information, not a
// design theme.
func (a *App) SystemTheme() (SystemTheme, error) {
	const op = "App.SystemTheme"
	if !a.alive() {
		return SystemTheme{}, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return SystemTheme{}, err
	}
	raw := cabi.SystemTheme{
		StructSize:  cabi.SizeofSystemTheme,
		ColorScheme: cabi.ColorSchemeUnknown,
	}
	status := a.api.ContextGetSystemTheme(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return SystemTheme{}, contextError(a.ctx, op, status)
	}
	return systemThemeFromC(raw), nil
}

// WindowMetrics mirrors the public wy_window_metrics snapshot.
type WindowMetrics struct {
	LogicalWidth  int32
	LogicalHeight int32
	PixelWidth    int32
	PixelHeight   int32
	Scale         float32
	DisplayScale  float32
	Minimized     bool
	Fullscreen    bool
	Focused       bool
	Visible       bool
	Maximized     bool
	Backdrop      WindowBackdropState
}

// Metrics returns the native window's logical/pixel client size, scale and
// lifecycle state. Headless windows have no native surface and report
// WY_ERR_UNSUPPORTED.
func (w *Window) Metrics() (WindowMetrics, error) {
	if !w.valid() {
		return WindowMetrics{}, invalidHandleError("Window.Metrics")
	}
	if w.headless {
		return WindowMetrics{}, &Error{Op: "Window.Metrics", Status: StatusUnsupported, Message: "headless window has no native metrics"}
	}
	raw := cabi.WindowMetrics{StructSize: cabi.SizeofWindowMetrics}
	status := w.api.WindowGetMetrics(w.native, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return WindowMetrics{}, opError(w.ctx, "Window.Metrics", status)
	}
	return WindowMetrics{
		LogicalWidth:  raw.LogicalWidth,
		LogicalHeight: raw.LogicalHeight,
		PixelWidth:    raw.PixelWidth,
		PixelHeight:   raw.PixelHeight,
		Scale:         raw.Scale,
		DisplayScale:  raw.DisplayScale,
		Minimized:     raw.Minimized != 0,
		Fullscreen:    raw.Fullscreen != 0,
		Focused:       raw.Focused != 0,
		Visible:       raw.Visible != 0,
		Maximized:     raw.Maximized != 0,
		Backdrop:      windowBackdropStateFromC(raw.Backdrop),
	}, nil
}

// SetFullscreen toggles native fullscreen for a framework window.
func (w *Window) SetFullscreen(fullscreen bool) error {
	if !w.valid() {
		return invalidHandleError("Window.SetFullscreen")
	}
	if w.headless {
		return &Error{Op: "Window.SetFullscreen", Status: StatusUnsupported, Message: "headless window has no native surface"}
	}
	status := w.api.WindowSetFullscreen(w.native, boolToU8(fullscreen))
	return opError(w.ctx, "Window.SetFullscreen", status)
}

// SetIMEArea forwards the public wy_context_set_ime_area call for this window's
// scene context: rect is the caret/text rectangle and caretX the caret X offset
// from rect.X, both in scene logical coordinates. The core also computes IME
// area for focused framework text inputs; this hook is for custom input code.
// A context without a native surface accepts the call as a no-op.
func (w *Window) SetIMEArea(rect Rect, caretX float32) error {
	if !w.valid() {
		return invalidHandleError("Window.SetIMEArea")
	}
	raw := cabi.Rect{X: rect.X, Y: rect.Y, W: rect.W, H: rect.H}
	status := w.api.ContextSetIMEArea(w.ctx, raw, caretX)
	runtime.KeepAlive(&raw)
	return opError(w.ctx, "Window.SetIMEArea", status)
}
