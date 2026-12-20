// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// PresentMode mirrors wy_present_mode for window surfaces. PresentModeDefault
// lets the platform/backend choose (normally VSYNC); explicit modes are
// capability-checked and never silently fall back.
type PresentMode int32

const (
	PresentModeDefault   PresentMode = PresentMode(cabi.PresentModeDefault)
	PresentModeVSync     PresentMode = PresentMode(cabi.PresentModeVSync)
	PresentModeMailbox   PresentMode = PresentMode(cabi.PresentModeMailbox)
	PresentModeImmediate PresentMode = PresentMode(cabi.PresentModeImmediate)
)

// String returns a short diagnostic name for the present mode.
func (m PresentMode) String() string {
	switch m {
	case PresentModeDefault:
		return "default"
	case PresentModeVSync:
		return "vsync"
	case PresentModeMailbox:
		return "mailbox"
	case PresentModeImmediate:
		return "immediate"
	default:
		return "present_mode"
	}
}

// WindowDisplayPrimary mirrors WY_WINDOW_DISPLAY_PRIMARY: the sentinel that
// selects the primary monitor for window placement.
const WindowDisplayPrimary uint32 = cabi.WindowDisplayPrimary

// DisplayInfo mirrors wy_display_info. Bounds and WorkArea are physical
// desktop pixels; Scale maps logical window units to physical pixels.
type DisplayInfo struct {
	Index    uint32
	Primary  bool
	Bounds   Rect
	WorkArea Rect
	Scale    float32
}

func displayInfoFromC(raw cabi.DisplayInfo) DisplayInfo {
	return DisplayInfo{
		Index:    raw.Index,
		Primary:  raw.Primary != 0,
		Bounds:   rectFromC(raw.Bounds),
		WorkArea: rectFromC(raw.WorkArea),
		Scale:    raw.Scale,
	}
}

// ScaleInfo mirrors wy_scale_info: the reflowed layout viewport, physical
// render target, device/page/pinch scale state and cumulative reflow/cache
// evidence counters.
type ScaleInfo struct {
	LayoutWidth     int32
	LayoutHeight    int32
	PhysicalWidth   int32
	PhysicalHeight  int32
	DeviceScale     float32
	PageZoom        float32
	PinchZoom       float32
	RenderScale     float32
	ContentOffsetX  float32
	ContentOffsetY  float32
	LayoutPasses    uint64
	LayoutSkips     uint64
	ScaleEpoch      uint64
	TileCacheResets uint64
}

func scaleInfoFromC(raw cabi.ScaleInfo) ScaleInfo {
	return ScaleInfo{
		LayoutWidth:     raw.LayoutWidth,
		LayoutHeight:    raw.LayoutHeight,
		PhysicalWidth:   raw.PhysicalWidth,
		PhysicalHeight:  raw.PhysicalHeight,
		DeviceScale:     raw.DeviceScale,
		PageZoom:        raw.PageZoom,
		PinchZoom:       raw.PinchZoom,
		RenderScale:     raw.RenderScale,
		ContentOffsetX:  raw.ContentOffsetX,
		ContentOffsetY:  raw.ContentOffsetY,
		LayoutPasses:    raw.LayoutPasses,
		LayoutSkips:     raw.LayoutSkips,
		ScaleEpoch:      raw.ScaleEpoch,
		TileCacheResets: raw.TileCacheResets,
	}
}

// Resize updates the application context's logical layout viewport, physical
// render target and device scale through wy_context_resize. logicalWidth and
// logicalHeight are logical client units; pixelWidth and pixelHeight are the
// physical output size; contentScale is the device/DPI scale (zero keeps the
// current scale). Page and pinch zoom remain separate state. Invalid values
// return the native StatusInvalidArgument error; closed or nil Apps return
// StatusInvalidHandle.
func (a *App) Resize(logicalWidth, logicalHeight, pixelWidth, pixelHeight int32, contentScale float32) error {
	const op = "App.Resize"
	if !a.alive() {
		return invalidHandleError(op)
	}
	status := a.api.ContextResize(a.ctx, logicalWidth, logicalHeight, pixelWidth, pixelHeight, contentScale)
	return opError(a.ctx, op, status)
}

// ScaleInfo returns the application context's scale model snapshot
// (wy_context_get_scale_info).
func (a *App) ScaleInfo() (ScaleInfo, error) {
	const op = "App.ScaleInfo"
	if !a.alive() {
		return ScaleInfo{}, invalidHandleError(op)
	}
	raw := cabi.ScaleInfo{StructSize: cabi.SizeofScaleInfo}
	status := a.api.ContextGetScaleInfo(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return ScaleInfo{}, contextError(a.ctx, op, status)
	}
	return scaleInfoFromC(raw), nil
}

// ScaleInfo returns this window scene's scale model snapshot
// (wy_window_get_scale_info). Headless windows query their shared context
// viewport through wy_context_get_scale_info. Closed or nil windows return
// StatusInvalidHandle.
func (w *Window) ScaleInfo() (ScaleInfo, error) {
	const op = "Window.ScaleInfo"
	if !w.valid() {
		return ScaleInfo{}, invalidHandleError(op)
	}
	raw := cabi.ScaleInfo{StructSize: cabi.SizeofScaleInfo}
	var status int32
	if w.headless {
		status = w.api.ContextGetScaleInfo(w.ctx, &raw)
	} else {
		status = w.api.WindowGetScaleInfo(w.native, &raw)
	}
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return ScaleInfo{}, contextError(w.ctx, op, status)
	}
	return scaleInfoFromC(raw), nil
}

// PageZoom returns the application context's page zoom
// (wy_context_get_page_zoom). Neutral is 1.0.
func (a *App) PageZoom() (float32, error) {
	const op = "App.PageZoom"
	if !a.alive() {
		return 0, invalidHandleError(op)
	}
	return a.api.ContextGetPageZoom(a.ctx), nil
}

// PinchZoom returns the application context's pinch zoom
// (wy_context_get_pinch_zoom). Neutral is 1.0.
func (a *App) PinchZoom() (float32, error) {
	const op = "App.PinchZoom"
	if !a.alive() {
		return 0, invalidHandleError(op)
	}
	return a.api.ContextGetPinchZoom(a.ctx), nil
}

// SetPageZoom sets the application context page zoom
// (wy_context_set_page_zoom). Zoom must be finite and in [0.1, 8.0]; equal
// values are idempotent. Invalid values return StatusInvalidArgument.
func (a *App) SetPageZoom(zoom float32) error {
	const op = "App.SetPageZoom"
	if !a.alive() {
		return invalidHandleError(op)
	}
	return opError(a.ctx, op, a.api.ContextSetPageZoom(a.ctx, zoom))
}

// SetPinchZoom sets the application context pinch zoom
// (wy_context_set_pinch_zoom). Zoom must be finite and in [0.1, 8.0]; equal
// values are idempotent. Invalid values return StatusInvalidArgument.
func (a *App) SetPinchZoom(zoom float32) error {
	const op = "App.SetPinchZoom"
	if !a.alive() {
		return invalidHandleError(op)
	}
	return opError(a.ctx, op, a.api.ContextSetPinchZoom(a.ctx, zoom))
}

// PageZoom returns this window scene's page zoom. Closed or nil windows return
// StatusInvalidHandle.
func (w *Window) PageZoom() (float32, error) {
	const op = "Window.PageZoom"
	if !w.valid() {
		return 0, invalidHandleError(op)
	}
	return w.api.ContextGetPageZoom(w.ctx), nil
}

// PinchZoom returns this window scene's pinch zoom. Closed or nil windows
// return StatusInvalidHandle.
func (w *Window) PinchZoom() (float32, error) {
	const op = "Window.PinchZoom"
	if !w.valid() {
		return 0, invalidHandleError(op)
	}
	return w.api.ContextGetPinchZoom(w.ctx), nil
}

// SetPageZoom sets the window-scoped page zoom (wy_window_set_page_zoom).
// Page zoom reflows the layout viewport inside the unchanged physical client
// area. Zoom must be finite and in [0.1, 8.0]; equal values are idempotent.
// Headless windows apply it to their shared context scene.
func (w *Window) SetPageZoom(zoom float32) error {
	const op = "Window.SetPageZoom"
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless {
		return opError(w.ctx, op, w.api.ContextSetPageZoom(w.ctx, zoom))
	}
	return opError(w.ctx, op, w.api.WindowSetPageZoom(w.native, zoom))
}

// SetPinchZoom sets the window-scoped pinch zoom (wy_window_set_pinch_zoom).
// Pinch zoom is transform-only and leaves layout unchanged; zoom must be finite
// and in [0.1, 8.0]; equal values are idempotent. Headless windows apply it to
// their shared context scene.
func (w *Window) SetPinchZoom(zoom float32) error {
	const op = "Window.SetPinchZoom"
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless {
		return opError(w.ctx, op, w.api.ContextSetPinchZoom(w.ctx, zoom))
	}
	return opError(w.ctx, op, w.api.WindowSetPinchZoom(w.native, zoom))
}

// DisplayCount returns the monitor count reported by the context's platform
// adapter (wy_context_get_display_count), or 0 when the context has no display
// support. Invalid/stale Apps return StatusInvalidHandle.
func (a *App) DisplayCount() (uint32, error) {
	const op = "App.DisplayCount"
	if !a.alive() {
		return 0, invalidHandleError(op)
	}
	return a.api.ContextGetDisplayCount(a.ctx), nil
}

// DisplayInfo returns one monitor's bounds/work area/scale
// (wy_context_get_display_info). Out-of-range indices return the native
// StatusInvalidArgument error. Invalid/stale Apps return StatusInvalidHandle.
func (a *App) DisplayInfo(index uint32) (DisplayInfo, error) {
	const op = "App.DisplayInfo"
	if !a.alive() {
		return DisplayInfo{}, invalidHandleError(op)
	}
	raw := cabi.DisplayInfo{StructSize: cabi.SizeofDisplayInfo}
	status := a.api.ContextGetDisplayInfo(a.ctx, index, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return DisplayInfo{}, contextError(a.ctx, op, status)
	}
	return displayInfoFromC(raw), nil
}

// DisplayInfo returns the monitor currently containing the native window
// (wy_window_get_display). Adapters without a display route return the native
// StatusUnsupported error. Headless windows return StatusUnsupported; closed or
// nil windows return StatusInvalidHandle.
func (w *Window) DisplayInfo() (DisplayInfo, error) {
	const op = "Window.DisplayInfo"
	if err := w.requireNativeWindow(op); err != nil {
		return DisplayInfo{}, err
	}
	raw := cabi.DisplayInfo{StructSize: cabi.SizeofDisplayInfo}
	status := w.api.WindowGetDisplay(w.native, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return DisplayInfo{}, contextError(w.ctx, op, status)
	}
	return displayInfoFromC(raw), nil
}

// PresentMode reports the negotiated wy_present_mode of the native window's
// presentation surface. Headless windows return StatusUnsupported; closed or
// nil windows return StatusInvalidHandle.
func (w *Window) PresentMode() (PresentMode, error) {
	const op = "Window.PresentMode"
	if err := w.requireNativeWindow(op); err != nil {
		return PresentModeDefault, err
	}
	var mode int32
	status := w.api.WindowGetPresentMode(w.native, &mode)
	runtime.KeepAlive(&mode)
	if status != cabi.OK {
		return PresentModeDefault, contextError(w.ctx, op, status)
	}
	return PresentMode(mode), nil
}

// QueryPresentMode reports whether the native window's presentation surface
// can use mode without changing the active mode (wy_window_query_present_mode).
// Unsupported modes report (false, nil) and invalid mode values return the
// native StatusInvalidArgument error. Headless windows return StatusUnsupported;
// closed or nil windows return StatusInvalidHandle.
func (w *Window) QueryPresentMode(mode PresentMode) (bool, error) {
	const op = "Window.QueryPresentMode"
	if err := w.requireNativeWindow(op); err != nil {
		return false, err
	}
	var supported uint8
	status := w.api.WindowQueryPresentMode(w.native, int32(mode), &supported)
	runtime.KeepAlive(&supported)
	if status != cabi.OK {
		return false, contextError(w.ctx, op, status)
	}
	return supported != 0, nil
}
