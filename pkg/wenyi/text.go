// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// WrapMode selects line breaking for text measurement and caret geometry
// queries (wy_text_measure, wy_text_caret_at and wy_text_offset_at). The
// TextStyle wrap field is ignored by these APIs in favor of the explicit
// WrapMode argument.
type WrapMode int32

const (
	// WrapNone disables wrapping; explicit newlines still split lines
	// (0 = no wrap).
	WrapNone WrapMode = WrapMode(cabi.WrapNone)
	// WrapWord breaks lines at word/ICU line-break opportunities
	// (1 = word/ICU line breaking).
	WrapWord WrapMode = WrapMode(cabi.WrapWord)
	// WrapCharacter breaks lines between characters when needed
	// (2 = character breaking).
	WrapCharacter WrapMode = WrapMode(cabi.WrapCharacter)
)

// TextMetrics mirrors the fields of wy_text_metrics returned by
// App.MeasureText. Width and Height are layout extents in logical units,
// LineHeight is the resolved line box height, Ascent and Descent are the
// primary face metrics at the style font size, Baseline is the first-line
// baseline offset from the top of the layout box (0 when LineCount is 0), and
// LineCount is the number of laid-out lines (0 for empty text).
type TextMetrics struct {
	LineCount  int32
	Width      float32
	Height     float32
	LineHeight float32
	Ascent     float32
	Descent    float32
	Baseline   float32
}

// TextCaret mirrors the fields of wy_text_caret returned by App.TextCaretAt.
// Coordinates are relative to the text layout origin (the first line's
// left/top edge), not a node's border box. Height is the resolved line box
// height, LineIndex is the zero-based line index and ByteOffset is the UTF-8
// byte offset clamped to the text and snapped to a code point boundary.
type TextCaret struct {
	X          float32
	Y          float32
	Height     float32
	LineIndex  int32
	ByteOffset int32
}

func textMetricsFromC(raw cabi.TextMetrics) TextMetrics {
	return TextMetrics{
		LineCount:  raw.LineCount,
		Width:      raw.Width,
		Height:     raw.Height,
		LineHeight: raw.LineHeight,
		Ascent:     raw.Ascent,
		Descent:    raw.Descent,
		Baseline:   raw.Baseline,
	}
}

func textCaretFromC(raw cabi.TextCaret) TextCaret {
	return TextCaret{
		X:          raw.X,
		Y:          raw.Y,
		Height:     raw.Height,
		LineIndex:  raw.LineIndex,
		ByteOffset: raw.ByteOffset,
	}
}

func (a *App) textQueryContext(op string) (*cabi.API, unsafe.Pointer, error) {
	if !a.alive() {
		return nil, nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, nil, err
	}
	return a.api, a.ctx, nil
}

func validateTextQuery(op string, maxWidth float32, wrap WrapMode) error {
	if !finiteFloat32(maxWidth) || maxWidth < 0 {
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "maxWidth must be finite and non-negative",
		}
	}
	switch wrap {
	case WrapNone, WrapWord, WrapCharacter:
	default:
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "wrap mode must be none, word or character",
		}
	}
	return nil
}

// MeasureText measures UTF-8 text with the same deterministic shaping, font
// fallback and line metrics used by native Text nodes (wy_text_measure).
// style's wrap field is ignored in favor of wrap; maxWidth == 0 is
// unconstrained (no wrapping) and maxWidth > 0 constrains wrapped lines. The
// zero TextStyle selects the native default 16px style. The UTF-8 byte length
// of text is passed explicitly. Non-finite or negative maxWidth, unknown wrap
// modes and off-owner-thread calls return structured StatusInvalidArgument or
// StatusWrongThread errors before native code is called; closed or nil Apps
// return StatusInvalidHandle and native failures keep their status and context
// message.
func (a *App) MeasureText(text string, style TextStyle, maxWidth float32, wrap WrapMode) (TextMetrics, error) {
	const op = "App.MeasureText"
	api, ctx, err := a.textQueryContext(op)
	if err != nil {
		return TextMetrics{}, err
	}
	if err := validateTextQuery(op, maxWidth, wrap); err != nil {
		return TextMetrics{}, err
	}
	size, err := cArgSize(op, text)
	if err != nil {
		return TextMetrics{}, err
	}
	rawStyle := style.toC()
	raw := cabi.TextMetrics{StructSize: cabi.SizeofTextMetrics}
	status := api.TextMeasure(ctx, cBytes(text), size, &rawStyle, maxWidth, int32(wrap), &raw)
	runtime.KeepAlive(text)
	runtime.KeepAlive(&rawStyle)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return TextMetrics{}, contextError(ctx, op, status)
	}
	return textMetricsFromC(raw), nil
}

// TextCaretAt returns the caret geometry for a UTF-8 byte offset in the same
// text-layout coordinate space used by native Text nodes (wy_text_caret_at).
// style's wrap field is ignored in favor of wrap; maxWidth == 0 means no
// wrapping. byteOffset is clamped by the native core to [0, len(text)] and is
// snapped back to a preceding UTF-8 code point boundary, so the returned
// ByteOffset is the resolved offset. Empty text returns zero coordinates with
// the resolved line height. Arguments and errors follow MeasureText.
func (a *App) TextCaretAt(text string, style TextStyle, maxWidth float32, wrap WrapMode, byteOffset int32) (TextCaret, error) {
	const op = "App.TextCaretAt"
	api, ctx, err := a.textQueryContext(op)
	if err != nil {
		return TextCaret{}, err
	}
	if err := validateTextQuery(op, maxWidth, wrap); err != nil {
		return TextCaret{}, err
	}
	size, err := cArgSize(op, text)
	if err != nil {
		return TextCaret{}, err
	}
	rawStyle := style.toC()
	raw := cabi.TextCaret{StructSize: cabi.SizeofTextCaret}
	status := api.TextCaretAt(ctx, cBytes(text), size, &rawStyle, maxWidth, int32(wrap), byteOffset, &raw)
	runtime.KeepAlive(text)
	runtime.KeepAlive(&rawStyle)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return TextCaret{}, contextError(ctx, op, status)
	}
	return textCaretFromC(raw), nil
}

// TextOffsetAt returns the UTF-8 byte offset nearest to a layout-space point
// (x, y) for text laid out with the same style and wrapping as TextCaretAt
// (wy_text_offset_at). It is the inverse of TextCaretAt for pointer caret
// hit-testing; candidate offsets snap to UTF-8 code point boundaries and y is
// clamped to the available lines. Empty text returns 0. Arguments and errors
// follow MeasureText, with non-finite x or y returning StatusInvalidArgument
// before native code is called.
func (a *App) TextOffsetAt(text string, style TextStyle, maxWidth float32, wrap WrapMode, x, y float32) (int32, error) {
	const op = "App.TextOffsetAt"
	api, ctx, err := a.textQueryContext(op)
	if err != nil {
		return 0, err
	}
	if err := validateTextQuery(op, maxWidth, wrap); err != nil {
		return 0, err
	}
	if !finiteFloat32(x) || !finiteFloat32(y) {
		return 0, &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "coordinates must be finite",
		}
	}
	size, err := cArgSize(op, text)
	if err != nil {
		return 0, err
	}
	rawStyle := style.toC()
	var out int32
	status := api.TextOffsetAt(ctx, cBytes(text), size, &rawStyle, maxWidth, int32(wrap), x, y, &out)
	runtime.KeepAlive(text)
	runtime.KeepAlive(&rawStyle)
	runtime.KeepAlive(&out)
	if status != cabi.OK {
		return 0, contextError(ctx, op, status)
	}
	return out, nil
}
