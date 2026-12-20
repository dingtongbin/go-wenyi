// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ChromeRegion identifies a custom-chrome hit-test region
// (wy_window_chrome_region).
type ChromeRegion int32

const (
	ChromeRegionClient            ChromeRegion = ChromeRegion(cabi.WindowChromeClient)
	ChromeRegionDrag              ChromeRegion = ChromeRegion(cabi.WindowChromeDrag)
	ChromeRegionMinimize          ChromeRegion = ChromeRegion(cabi.WindowChromeMinimize)
	ChromeRegionMaximize          ChromeRegion = ChromeRegion(cabi.WindowChromeMaximize)
	ChromeRegionClose             ChromeRegion = ChromeRegion(cabi.WindowChromeClose)
	ChromeRegionResizeLeft        ChromeRegion = ChromeRegion(cabi.WindowChromeResizeLeft)
	ChromeRegionResizeTop         ChromeRegion = ChromeRegion(cabi.WindowChromeResizeTop)
	ChromeRegionResizeRight       ChromeRegion = ChromeRegion(cabi.WindowChromeResizeRight)
	ChromeRegionResizeBottom      ChromeRegion = ChromeRegion(cabi.WindowChromeResizeBottom)
	ChromeRegionResizeTopLeft     ChromeRegion = ChromeRegion(cabi.WindowChromeResizeTopLeft)
	ChromeRegionResizeTopRight    ChromeRegion = ChromeRegion(cabi.WindowChromeResizeTopRight)
	ChromeRegionResizeBottomLeft  ChromeRegion = ChromeRegion(cabi.WindowChromeResizeBottomLeft)
	ChromeRegionResizeBottomRight ChromeRegion = ChromeRegion(cabi.WindowChromeResizeBottomRight)
)

// Titlebar caption button bits (WY_TITLEBAR_BUTTON_*), in left-to-right
// visual order when combined in ChromeMetrics.CaptionButtons.
const (
	TitlebarButtonMinimize uint32 = cabi.TitlebarButtonMinimize
	TitlebarButtonMaximize uint32 = cabi.TitlebarButtonMaximize
	TitlebarButtonClose    uint32 = cabi.TitlebarButtonClose
)

// ChromeMetrics describes custom titlebar geometry shared by the framework
// TitleBar and native hit testing (wy_window_chrome_metrics). All values are
// logical client units; the platform adapter scales them by the window display
// scale. The top TitlebarHeight strip is draggable except for the rightmost
// caption buttons selected by CaptionButtons.
type ChromeMetrics struct {
	TitlebarHeight     float32
	CaptionButtonWidth float32
	CaptionButtons     uint32
	ResizeBorder       float32
}

// NewChromeMetrics returns the native default chrome geometry matching
// wy_window_chrome_metrics_init: a 36 px titlebar, 46 px caption buttons
// (minimize, maximize, close) and a 6 px resize border.
func NewChromeMetrics() ChromeMetrics {
	return chromeMetricsFromC(cabi.DefaultWindowChromeMetrics())
}

func chromeMetricsFromC(m cabi.WindowChromeMetrics) ChromeMetrics {
	return ChromeMetrics{
		TitlebarHeight:     m.TitlebarHeight,
		CaptionButtonWidth: m.CaptionButtonWidth,
		CaptionButtons:     m.CaptionButtons,
		ResizeBorder:       m.ResizeBorder,
	}
}

func (m ChromeMetrics) toC() cabi.WindowChromeMetrics {
	return cabi.WindowChromeMetrics{
		StructSize:         cabi.SizeofWindowChromeMetrics,
		TitlebarHeight:     m.TitlebarHeight,
		CaptionButtonWidth: m.CaptionButtonWidth,
		CaptionButtons:     m.CaptionButtons,
		ResizeBorder:       m.ResizeBorder,
	}
}

func (w *Window) requireNativeChrome(op string) error {
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless || w.native == nil {
		return &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native chrome"}
	}
	return nil
}

// SetCustomChrome enables or disables frameless native chrome at runtime.
// Opting in requires a platform adapter with custom-chrome support; otherwise
// the native WY_ERR_UNSUPPORTED status is returned as a structured *Error and
// the native titlebar stays in place. Headless windows return StatusUnsupported;
// closed or nil windows return StatusInvalidHandle.
func (w *Window) SetCustomChrome(enabled bool) error {
	const op = "Window.SetCustomChrome"
	if err := w.requireNativeChrome(op); err != nil {
		return err
	}
	status := w.api.WindowSetCustomChrome(w.native, boolToU8(enabled))
	return opError(w.ctx, op, status)
}

// CustomChrome reports whether this window currently uses custom chrome. It
// returns false for headless, closed or nil windows.
func (w *Window) CustomChrome() bool {
	if !w.valid() || w.headless || w.native == nil {
		return false
	}
	return w.api.WindowGetCustomChrome(w.native) != 0
}

// SetChromeMetrics publishes titlebar geometry to the native hit-test route.
// The core also keeps the metrics for HitTestChrome even when the platform has
// no native custom-chrome route, in which case the native WY_ERR_UNSUPPORTED
// status is returned as a structured *Error. Invalid geometry (non-finite or
// negative values) returns the native StatusInvalidArgument error. Headless
// windows return StatusUnsupported; closed or nil windows return
// StatusInvalidHandle.
func (w *Window) SetChromeMetrics(metrics ChromeMetrics) error {
	const op = "Window.SetChromeMetrics"
	if err := w.requireNativeChrome(op); err != nil {
		return err
	}
	raw := metrics.toC()
	status := w.api.WindowSetChromeMetrics(w.native, &raw)
	runtime.KeepAlive(&raw)
	return opError(w.ctx, op, status)
}

// HitTestChrome classifies a logical client point for custom chrome. It returns
// StatusInvalidState when custom chrome is not enabled, StatusInvalidArgument
// for non-finite coordinates, and the native StatusUnsupported error on
// headless windows. Closed or nil windows return StatusInvalidHandle.
func (w *Window) HitTestChrome(x, y float32) (ChromeRegion, error) {
	const op = "Window.HitTestChrome"
	if err := w.requireNativeChrome(op); err != nil {
		return ChromeRegionClient, err
	}
	region := cabi.WindowChromeClient
	status := w.api.WindowHitTestChrome(w.native, x, y, &region)
	runtime.KeepAlive(&region)
	if status != cabi.OK {
		return ChromeRegionClient, opError(w.ctx, op, status)
	}
	return ChromeRegion(region), nil
}

// BeginDrag starts a native window move from the current pointer position. It
// is a fallback for platforms without native hit-test dragging and returns the
// native WY_ERR_UNSUPPORTED status as a structured *Error when the platform
// adapter has no drag route. Headless windows return StatusUnsupported; closed
// or nil windows return StatusInvalidHandle.
func (w *Window) BeginDrag() error {
	const op = "Window.BeginDrag"
	if err := w.requireNativeChrome(op); err != nil {
		return err
	}
	status := w.api.WindowBeginDrag(w.native)
	return opError(w.ctx, op, status)
}

// ShowSystemMenu shows the native system menu at a logical client point. It
// returns the native WY_ERR_UNSUPPORTED status as a structured *Error when the
// platform adapter has no system-menu route. Headless windows return
// StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) ShowSystemMenu(x, y int32) error {
	const op = "Window.ShowSystemMenu"
	if err := w.requireNativeChrome(op); err != nil {
		return err
	}
	status := w.api.WindowShowSystemMenu(w.native, x, y)
	return opError(w.ctx, op, status)
}
