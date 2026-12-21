// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// SetScrollbarTrackColor sets WY_PROP_SCROLLBAR_TRACK_COLOR on ScrollArea and
// ScrollBar components. The default is transparent.
func (e *Element) SetScrollbarTrackColor(c Color) error {
	return e.setColorProp(cabi.PropScrollbarTrackColor, c, "Element.SetScrollbarTrackColor")
}

// ScrollbarTrackColor returns WY_PROP_SCROLLBAR_TRACK_COLOR.
func (e *Element) ScrollbarTrackColor() Color {
	return e.getColorProp(cabi.PropScrollbarTrackColor, "Element.ScrollbarTrackColor")
}

// SetScrollbarThumbHoverColor sets WY_PROP_SCROLLBAR_THUMB_HOVER_COLOR on
// ScrollArea and ScrollBar components.
func (e *Element) SetScrollbarThumbHoverColor(c Color) error {
	return e.setColorProp(cabi.PropScrollbarThumbHoverColor, c, "Element.SetScrollbarThumbHoverColor")
}

// ScrollbarThumbHoverColor returns WY_PROP_SCROLLBAR_THUMB_HOVER_COLOR.
func (e *Element) ScrollbarThumbHoverColor() Color {
	return e.getColorProp(cabi.PropScrollbarThumbHoverColor, "Element.ScrollbarThumbHoverColor")
}

// SetScrollbarThumbPressedColor sets WY_PROP_SCROLLBAR_THUMB_PRESSED_COLOR on
// ScrollArea and ScrollBar components.
func (e *Element) SetScrollbarThumbPressedColor(c Color) error {
	return e.setColorProp(cabi.PropScrollbarThumbPressedColor, c, "Element.SetScrollbarThumbPressedColor")
}

// ScrollbarThumbPressedColor returns WY_PROP_SCROLLBAR_THUMB_PRESSED_COLOR.
func (e *Element) ScrollbarThumbPressedColor() Color {
	return e.getColorProp(cabi.PropScrollbarThumbPressedColor, "Element.ScrollbarThumbPressedColor")
}

// SetScrollbarRadius sets WY_PROP_SCROLLBAR_RADIUS on ScrollArea and ScrollBar
// components. A negative radius (for example -1) selects the automatic pill
// radius; values below -1 or non-finite values are rejected by the native core.
func (e *Element) SetScrollbarRadius(v float32) error {
	return e.setF64Prop(cabi.PropScrollbarRadius, float64(v), "Element.SetScrollbarRadius")
}

// ScrollbarRadius returns WY_PROP_SCROLLBAR_RADIUS, or -1 for the automatic
// pill radius.
func (e *Element) ScrollbarRadius() float32 {
	v, _ := e.getF64Prop(cabi.PropScrollbarRadius, "Element.ScrollbarRadius")
	return float32(v)
}

// SetControlSize sets WY_PROP_CONTROL_SIZE on Checkbox, Radio, Toggle and
// Range components. Use ControlSizeDefault (0), ControlSizeSmall (1),
// ControlSizeMedium (2) or ControlSizeLarge (3); other values are rejected by
// the native core.
func (e *Element) SetControlSize(v int64) error {
	return e.setI64Prop(cabi.PropControlSize, v, "Element.SetControlSize")
}

// ControlSize returns WY_PROP_CONTROL_SIZE.
func (e *Element) ControlSize() int64 {
	v, _ := e.getI64Prop(cabi.PropControlSize, "Element.ControlSize")
	return v
}

// SetIndicatorSize sets WY_PROP_INDICATOR_SIZE on Checkbox and Radio
// components. Zero keeps the legacy geometry; negative values are rejected.
func (e *Element) SetIndicatorSize(v float32) error {
	return e.setF64Prop(cabi.PropIndicatorSize, float64(v), "Element.SetIndicatorSize")
}

// IndicatorSize returns WY_PROP_INDICATOR_SIZE.
func (e *Element) IndicatorSize() float32 {
	v, _ := e.getF64Prop(cabi.PropIndicatorSize, "Element.IndicatorSize")
	return float32(v)
}

// SetIndicatorColor sets WY_PROP_INDICATOR_COLOR on Checkbox, Radio, Toggle
// and Range components (active fill/ring/dot and accent fallback).
func (e *Element) SetIndicatorColor(c Color) error {
	return e.setColorProp(cabi.PropIndicatorColor, c, "Element.SetIndicatorColor")
}

// IndicatorColor returns WY_PROP_INDICATOR_COLOR.
func (e *Element) IndicatorColor() Color {
	return e.getColorProp(cabi.PropIndicatorColor, "Element.IndicatorColor")
}

// SetIndicatorBorderColor sets WY_PROP_INDICATOR_BORDER_COLOR on Checkbox and
// Radio components.
func (e *Element) SetIndicatorBorderColor(c Color) error {
	return e.setColorProp(cabi.PropIndicatorBorderColor, c, "Element.SetIndicatorBorderColor")
}

// IndicatorBorderColor returns WY_PROP_INDICATOR_BORDER_COLOR.
func (e *Element) IndicatorBorderColor() Color {
	return e.getColorProp(cabi.PropIndicatorBorderColor, "Element.IndicatorBorderColor")
}

// SetIndicatorBackgroundColor sets WY_PROP_INDICATOR_BACKGROUND_COLOR on
// Checkbox and Radio components.
func (e *Element) SetIndicatorBackgroundColor(c Color) error {
	return e.setColorProp(cabi.PropIndicatorBackgroundColor, c, "Element.SetIndicatorBackgroundColor")
}

// IndicatorBackgroundColor returns WY_PROP_INDICATOR_BACKGROUND_COLOR.
func (e *Element) IndicatorBackgroundColor() Color {
	return e.getColorProp(cabi.PropIndicatorBackgroundColor, "Element.IndicatorBackgroundColor")
}

// SetMarkColor sets WY_PROP_MARK_COLOR on Checkbox and Radio components.
func (e *Element) SetMarkColor(c Color) error {
	return e.setColorProp(cabi.PropMarkColor, c, "Element.SetMarkColor")
}

// MarkColor returns WY_PROP_MARK_COLOR.
func (e *Element) MarkColor() Color {
	return e.getColorProp(cabi.PropMarkColor, "Element.MarkColor")
}

// SetTrackColor sets WY_PROP_TRACK_COLOR on Toggle (off track) and Range
// (track) components.
func (e *Element) SetTrackColor(c Color) error {
	return e.setColorProp(cabi.PropTrackColor, c, "Element.SetTrackColor")
}

// TrackColor returns WY_PROP_TRACK_COLOR.
func (e *Element) TrackColor() Color {
	return e.getColorProp(cabi.PropTrackColor, "Element.TrackColor")
}

// SetTrackActiveColor sets WY_PROP_TRACK_ACTIVE_COLOR on Toggle (on track) and
// Range (filled track) components.
func (e *Element) SetTrackActiveColor(c Color) error {
	return e.setColorProp(cabi.PropTrackActiveColor, c, "Element.SetTrackActiveColor")
}

// TrackActiveColor returns WY_PROP_TRACK_ACTIVE_COLOR.
func (e *Element) TrackActiveColor() Color {
	return e.getColorProp(cabi.PropTrackActiveColor, "Element.TrackActiveColor")
}

// SetThumbColor sets WY_PROP_THUMB_COLOR on Toggle and Range components.
func (e *Element) SetThumbColor(c Color) error {
	return e.setColorProp(cabi.PropThumbColor, c, "Element.SetThumbColor")
}

// ThumbColor returns WY_PROP_THUMB_COLOR.
func (e *Element) ThumbColor() Color {
	return e.getColorProp(cabi.PropThumbColor, "Element.ThumbColor")
}

// SetTrackSize sets WY_PROP_TRACK_SIZE on Toggle (track height) and Range
// (track thickness) components. Zero keeps the legacy geometry; negative
// values are rejected by the native core.
func (e *Element) SetTrackSize(v float32) error {
	return e.setF64Prop(cabi.PropTrackSize, float64(v), "Element.SetTrackSize")
}

// TrackSize returns WY_PROP_TRACK_SIZE.
func (e *Element) TrackSize() float32 {
	v, _ := e.getF64Prop(cabi.PropTrackSize, "Element.TrackSize")
	return float32(v)
}

// SetThumbSize sets WY_PROP_THUMB_SIZE on Toggle and Range components. Zero
// keeps the legacy geometry; negative values are rejected by the native core.
func (e *Element) SetThumbSize(v float32) error {
	return e.setF64Prop(cabi.PropThumbSize, float64(v), "Element.SetThumbSize")
}

// ThumbSize returns WY_PROP_THUMB_SIZE.
func (e *Element) ThumbSize() float32 {
	v, _ := e.getF64Prop(cabi.PropThumbSize, "Element.ThumbSize")
	return float32(v)
}
