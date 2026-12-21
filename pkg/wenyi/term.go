// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Terminal cell flags (WY_COMPONENT_TERM_CELL_*).
const (
	TermCellContinuation       uint32 = cabi.ComponentTermCellContinuation
	TermCellDefaultFG          uint32 = cabi.ComponentTermCellDefaultFG
	TermCellDefaultBG          uint32 = cabi.ComponentTermCellDefaultBG
	TermCellBold               uint32 = cabi.ComponentTermCellBold
	TermCellItalic             uint32 = cabi.ComponentTermCellItalic
	TermCellBlink              uint32 = cabi.ComponentTermCellBlink
	TermCellReverse            uint32 = cabi.ComponentTermCellReverse
	TermCellConceal            uint32 = cabi.ComponentTermCellConceal
	TermCellStrike             uint32 = cabi.ComponentTermCellStrike
	TermCellSmall              uint32 = cabi.ComponentTermCellSmall
	TermCellWide               uint32 = cabi.ComponentTermCellWide
	TermCellSelected           uint32 = cabi.ComponentTermCellSelected
	TermCellCursor             uint32 = cabi.ComponentTermCellCursor
	TermCellSearchMatch        uint32 = cabi.ComponentTermCellSearchMatch
	TermCellDoubleWidthLine    uint32 = cabi.ComponentTermCellDoubleWidthLine
	TermCellDoubleHeightTop    uint32 = cabi.ComponentTermCellDoubleHeightTop
	TermCellDoubleHeightBottom uint32 = cabi.ComponentTermCellDoubleHeightBottom
)

// Terminal row flags (WY_COMPONENT_TERM_ROW_*).
const (
	TermRowContinuation    uint32 = cabi.ComponentTermRowContinuation
	TermRowCursorRow       uint32 = cabi.ComponentTermRowCursorRow
	TermRowAlternateScreen uint32 = cabi.ComponentTermRowAlternateScreen
)

// Terminal metrics flags (WY_COMPONENT_TERM_METRICS_*).
const (
	TermMetricsAlternateScreen   uint32 = cabi.ComponentTermMetricsAlternateScreen
	TermMetricsCursorVisible     uint32 = cabi.ComponentTermMetricsCursorVisible
	TermMetricsCursorBlink       uint32 = cabi.ComponentTermMetricsCursorBlink
	TermMetricsMouseTracking     uint32 = cabi.ComponentTermMetricsMouseTracking
	TermMetricsFocusReporting    uint32 = cabi.ComponentTermMetricsFocusReporting
	TermMetricsBracketedPaste    uint32 = cabi.ComponentTermMetricsBracketedPaste
	TermMetricsApplicationCursor uint32 = cabi.ComponentTermMetricsApplicationCursor
	TermMetricsApplicationKeypad uint32 = cabi.ComponentTermMetricsApplicationKeypad
	TermMetricsAutoWrap          uint32 = cabi.ComponentTermMetricsAutoWrap
	TermMetricsReverseVideo      uint32 = cabi.ComponentTermMetricsReverseVideo
	TermMetricsOriginMode        uint32 = cabi.ComponentTermMetricsOriginMode
	TermMetricsScrollbarVisible  uint32 = cabi.ComponentTermMetricsScrollbarVisible
	TermMetricsIMEActive         uint32 = cabi.ComponentTermMetricsIMEActive
)

// Terminal selection flags (WY_COMPONENT_TERM_SELECTION_*).
const (
	TermSelectionActive uint32 = cabi.ComponentTermSelectionActive
	TermSelectionBlock  uint32 = cabi.ComponentTermSelectionBlock
)

// Terminal link flags (WY_COMPONENT_TERM_LINK_*).
const (
	TermLinkExplicit uint32 = cabi.ComponentTermLinkExplicit
)

// TermCell is a decoded WY_QUERY_TERM_CELL_AT record together with copied cell
// text. The native query delivers the record bytes and borrowed text
// separately; both are copied before CellAt returns.
type TermCell struct {
	Flags        uint32
	BufferRow    int32
	Col          int32
	Width        int32
	Font         int32
	Underline    int32
	Baseline     int32
	DoubleHeight uint32
	DoubleWidth  uint32
	FG           Color
	BG           Color
	ResolvedFG   Color
	ResolvedBG   Color
	Text         string
}

// TermRow is a decoded WY_QUERY_TERM_ROW_TEXT record together with copied row
// text.
type TermRow struct {
	Flags     uint32
	BufferRow int32
	Cols      int32
	CursorCol int32
	Text      string
}

// TermMetrics is the decoded terminal metrics snapshot returned by
// WY_QUERY_TERM_METRICS.
type TermMetrics struct {
	Flags                uint32
	Cols                 int32
	Rows                 int32
	ScrollbackRows       int32
	ScrollbackLimit      int32
	BufferRows           int32
	ScrollOffset         int32
	CursorRow            int32
	CursorCol            int32
	CursorStyle          int32
	MouseMode            int32
	SelectionMode        int32
	SearchMatchCount     int32
	ActiveSearchMatch    int32
	CellWidth            float32
	CellHeight           float32
	FontSize             float32
	Baseline             float32
	ScrollbarThumbTop    float32
	ScrollbarThumbHeight float32
	ScrollbarWidth       float32
}

// TermSelection is the decoded terminal selection returned by
// WY_QUERY_TERM_SELECTION.
type TermSelection struct {
	Flags    uint32
	StartRow int32
	StartCol int32
	EndRow   int32
	EndCol   int32
}

// TermSearchMatch is one decoded WY_QUERY_TERM_SEARCH_MATCHES record.
type TermSearchMatch struct {
	Flags  uint32
	Row    int32
	Col    int32
	EndRow int32
	EndCol int32
	Length int32
}

// TermLink is one decoded WY_QUERY_TERM_LINKS record with its copied target
// URI.
type TermLink struct {
	Flags    uint32
	StartRow int32
	StartCol int32
	EndRow   int32
	EndCol   int32
	URI      string
}

func termCellFromC(raw cabi.ComponentTermCell, text string) TermCell {
	return TermCell{
		Flags:        raw.Flags,
		BufferRow:    raw.BufferRow,
		Col:          raw.Col,
		Width:        raw.Width,
		Font:         raw.Font,
		Underline:    raw.Underline,
		Baseline:     raw.Baseline,
		DoubleHeight: raw.DoubleHeight,
		DoubleWidth:  raw.DoubleWidth,
		FG:           colorFromC(raw.FG),
		BG:           colorFromC(raw.BG),
		ResolvedFG:   colorFromC(raw.ResolvedFG),
		ResolvedBG:   colorFromC(raw.ResolvedBG),
		Text:         text,
	}
}

func termRowFromC(raw cabi.ComponentTermRow, text string) TermRow {
	return TermRow{
		Flags:     raw.Flags,
		BufferRow: raw.BufferRow,
		Cols:      raw.Cols,
		CursorCol: raw.CursorCol,
		Text:      text,
	}
}

func termMetricsFromC(raw cabi.ComponentTermMetrics) TermMetrics {
	return TermMetrics{
		Flags:                raw.Flags,
		Cols:                 raw.Cols,
		Rows:                 raw.Rows,
		ScrollbackRows:       raw.ScrollbackRows,
		ScrollbackLimit:      raw.ScrollbackLimit,
		BufferRows:           raw.BufferRows,
		ScrollOffset:         raw.ScrollOffset,
		CursorRow:            raw.CursorRow,
		CursorCol:            raw.CursorCol,
		CursorStyle:          raw.CursorStyle,
		MouseMode:            raw.MouseMode,
		SelectionMode:        raw.SelectionMode,
		SearchMatchCount:     raw.SearchMatchCount,
		ActiveSearchMatch:    raw.ActiveSearchMatch,
		CellWidth:            raw.CellWidth,
		CellHeight:           raw.CellHeight,
		FontSize:             raw.FontSize,
		Baseline:             raw.Baseline,
		ScrollbarThumbTop:    raw.ScrollbarThumbTop,
		ScrollbarThumbHeight: raw.ScrollbarThumbHeight,
		ScrollbarWidth:       raw.ScrollbarWidth,
	}
}

func termSelectionFromC(raw cabi.ComponentTermSelection) TermSelection {
	return TermSelection{
		Flags:    raw.Flags,
		StartRow: raw.StartRow,
		StartCol: raw.StartCol,
		EndRow:   raw.EndRow,
		EndCol:   raw.EndCol,
	}
}

func termSearchMatchFromC(raw cabi.ComponentTermSearchMatch) TermSearchMatch {
	return TermSearchMatch{
		Flags:  raw.Flags,
		Row:    raw.Row,
		Col:    raw.Col,
		EndRow: raw.EndRow,
		EndCol: raw.EndCol,
		Length: raw.Length,
	}
}

func termLinkFromC(raw cabi.ComponentTermLink, uri string) TermLink {
	return TermLink{
		Flags:    raw.Flags,
		StartRow: raw.StartRow,
		StartCol: raw.StartCol,
		EndRow:   raw.EndRow,
		EndCol:   raw.EndCol,
		URI:      uri,
	}
}

// NewTerm creates a Term component (WY_TYPE_TERM, type 27) under parent. The
// native component owns the terminal parser, grid, scrollback, selection,
// search, input encoding and accessibility metadata; the Go wrapper only maps
// the public component API. Construction and property errors are recorded on
// Element.Err.
func NewTerm(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeTerm, style, TextStyle{})
}

// NewTermE is the explicit error-returning variant of NewTerm.
func NewTermE(parent *Element, style Style) (*Element, error) {
	return newElement(parent, cabi.TypeTerm, style, TextStyle{})
}

func (e *Element) invokeTerm(action uint32, op string, args ...cabi.Value) (cabi.Value, error) {
	if err := e.require(op); err != nil {
		return cabi.Value{}, err
	}
	var argPtr *cabi.Value
	if len(args) != 0 {
		argPtr = &args[0]
	}
	result := cabi.Value{StructSize: cabi.SizeofValue}
	status := e.app.api.ComponentInvoke(e.ctx, e.handle, action, argPtr, uint32(len(args)), &result)
	runtime.KeepAlive(args)
	runtime.KeepAlive(result)
	if status != cabi.OK {
		return cabi.Value{}, contextError(e.ctx, op, status)
	}
	return result, nil
}

func (e *Element) invokeTermString(action uint32, op, text string, extra ...cabi.Value) (cabi.Value, error) {
	if err := e.require(op); err != nil {
		return cabi.Value{}, err
	}
	if uint64(len(text)) > uint64(^uint32(0)) {
		return cabi.Value{}, &Error{Op: op, Status: StatusLimit, Message: "text exceeds the C ABI uint32 length limit"}
	}
	ptr, buf := cstr(text)
	args := make([]cabi.Value, 0, 1+len(extra))
	args = append(args, cabi.MakeStr(ptr, uint32(len(text))))
	args = append(args, extra...)
	result, err := e.invokeTerm(action, op, args...)
	runtime.KeepAlive(buf)
	return result, err
}

// Write feeds UTF-8 terminal output bytes (including ANSI/VT escape
// sequences) into the terminal parser via WY_ACTION_TERM_WRITE.
func (e *Element) Write(bytes string) error {
	_, err := e.invokeTermString(cabi.ActionTermWrite, "Element.Write", bytes)
	return err
}

// SendText encodes UTF-8 text as terminal input and emits it through the
// terminal output stream via WY_ACTION_TERM_SEND_TEXT.
func (e *Element) SendText(text string) error {
	_, err := e.invokeTermString(cabi.ActionTermSendText, "Element.SendText", text)
	return err
}

// Paste pastes validated UTF-8 text into the terminal input stream through
// WY_ACTION_TERM_PASTE (honoring bracketed paste mode).
func (e *Element) Paste(text string) error {
	_, err := e.invokeTermString(cabi.ActionTermPaste, "Element.Paste", text)
	return err
}

// Resize changes the terminal grid to cols by rows via WY_ACTION_TERM_RESIZE
// and disables auto-fit.
func (e *Element) Resize(cols, rows int64) error {
	_, err := e.invokeTerm(cabi.ActionTermResize, "Element.Resize", cabi.MakeI64(cols), cabi.MakeI64(rows))
	return err
}

// Fit enables auto-fit and resizes the grid to the current layout via
// WY_ACTION_TERM_FIT.
func (e *Element) Fit() error {
	_, err := e.invokeTerm(cabi.ActionTermFit, "Element.Fit")
	return err
}

// SetCellSize sets explicit cell width and height overrides through
// WY_ACTION_TERM_SET_CELL_SIZE.
func (e *Element) SetCellSize(width, height float32) error {
	_, err := e.invokeTerm(cabi.ActionTermSetCellSize, "Element.SetCellSize",
		cabi.MakeF64(float64(width)), cabi.MakeF64(float64(height)))
	return err
}

// ScrollLines scrolls the scrollback viewport by delta lines through
// WY_ACTION_TERM_SCROLL_LINES.
func (e *Element) ScrollLines(delta int64) error {
	_, err := e.invokeTerm(cabi.ActionTermScrollLines, "Element.ScrollLines", cabi.MakeI64(delta))
	return err
}

// ScrollToOffset scrolls the scrollback viewport to an absolute offset (0 is
// the live bottom) through WY_ACTION_TERM_SCROLL_TO.
func (e *Element) ScrollToOffset(offset int64) error {
	_, err := e.invokeTerm(cabi.ActionTermScrollTo, "Element.ScrollToOffset", cabi.MakeI64(offset))
	return err
}

// ScrollToBottom scrolls the scrollback viewport to the live bottom through
// WY_ACTION_TERM_SCROLL_TO_BOTTOM.
func (e *Element) ScrollToBottom() error {
	_, err := e.invokeTerm(cabi.ActionTermScrollToBottom, "Element.ScrollToBottom")
	return err
}

// SetSelection sets the active terminal selection from (startRow, startCol) to
// (endRow, endCol) through WY_ACTION_TERM_SET_SELECTION.
func (e *Element) SetSelection(startRow, startCol, endRow, endCol int64) error {
	_, err := e.invokeTerm(cabi.ActionTermSetSelection, "Element.SetSelection",
		cabi.MakeI64(startRow), cabi.MakeI64(startCol), cabi.MakeI64(endRow), cabi.MakeI64(endCol))
	return err
}

// ClearSelection clears the active terminal selection through
// WY_ACTION_CLEAR_SELECTION.
func (e *Element) ClearSelection() error {
	_, err := e.invokeTerm(cabi.ActionClearSelection, "Element.ClearSelection")
	return err
}

// CopySelection copies the active terminal selection to the clipboard through
// WY_ACTION_TERM_COPY_SELECTION.
func (e *Element) CopySelection() error {
	_, err := e.invokeTerm(cabi.ActionTermCopySelection, "Element.CopySelection")
	return err
}

// PasteClipboard reads clipboard text and pastes it into the terminal input
// stream through WY_ACTION_TERM_PASTE_CLIPBOARD.
func (e *Element) PasteClipboard() error {
	_, err := e.invokeTerm(cabi.ActionTermPasteClipboard, "Element.PasteClipboard")
	return err
}

// SendKey sends a terminal key code and modifier bitmask through
// WY_ACTION_TERM_SEND_KEY.
func (e *Element) SendKey(key, modifiers int64) error {
	_, err := e.invokeTerm(cabi.ActionTermSendKey, "Element.SendKey", cabi.MakeI64(key), cabi.MakeI64(modifiers))
	return err
}

// Search searches the terminal buffer via WY_ACTION_TERM_SEARCH and returns
// the match count. flags bit 0 is case-sensitive, bit 1 whole-word and bit 2
// regular-expression.
func (e *Element) Search(query string, flags int64) (int64, error) {
	result, err := e.invokeTermString(cabi.ActionTermSearch, "Element.Search", query, cabi.MakeI64(flags))
	if err != nil {
		return 0, err
	}
	return valueToI64(result)
}

// SearchNext selects and scrolls to the next search match through
// WY_ACTION_TERM_SEARCH_NEXT.
func (e *Element) SearchNext() error {
	_, err := e.invokeTerm(cabi.ActionTermSearchNext, "Element.SearchNext")
	return err
}

// SearchPrevious selects and scrolls to the previous search match through
// WY_ACTION_TERM_SEARCH_PREVIOUS.
func (e *Element) SearchPrevious() error {
	_, err := e.invokeTerm(cabi.ActionTermSearchPrevious, "Element.SearchPrevious")
	return err
}

// ClearSearch clears the active search through WY_ACTION_TERM_CLEAR_SEARCH.
func (e *Element) ClearSearch() error {
	_, err := e.invokeTerm(cabi.ActionTermClearSearch, "Element.ClearSearch")
	return err
}

// ScrollToMatch activates and scrolls to a search match index through
// WY_ACTION_TERM_SCROLL_TO_MATCH.
func (e *Element) ScrollToMatch(index int64) error {
	_, err := e.invokeTerm(cabi.ActionTermScrollToMatch, "Element.ScrollToMatch", cabi.MakeI64(index))
	return err
}

// ActivateLink activates the hyperlink at (row, col) through
// WY_ACTION_TERM_ACTIVATE_LINK, emitting the link-activated event.
func (e *Element) ActivateLink(row, col int64) error {
	_, err := e.invokeTerm(cabi.ActionTermActivateLink, "Element.ActivateLink",
		cabi.MakeI64(row), cabi.MakeI64(col))
	return err
}

// SetPaletteColor sets one palette entry (0..255) through
// WY_ACTION_TERM_SET_PALETTE_COLOR.
func (e *Element) SetPaletteColor(index int64, color Color) error {
	_, err := e.invokeTerm(cabi.ActionTermSetPaletteColor, "Element.SetPaletteColor",
		cabi.MakeI64(index), cabi.MakeColor(color.toC()))
	return err
}

// ResetPalette restores the default 256-color palette through
// WY_ACTION_TERM_RESET_PALETTE.
func (e *Element) ResetPalette() error {
	_, err := e.invokeTerm(cabi.ActionTermResetPalette, "Element.ResetPalette")
	return err
}

// ClearScrollback removes all scrollback rows through
// WY_ACTION_TERM_CLEAR_SCROLLBACK.
func (e *Element) ClearScrollback() error {
	_, err := e.invokeTerm(cabi.ActionTermClearScrollback, "Element.ClearScrollback")
	return err
}

// Reset resets the terminal screen and modes through WY_ACTION_TERM_RESET.
func (e *Element) Reset() error {
	_, err := e.invokeTerm(cabi.ActionTermReset, "Element.Reset")
	return err
}

// RefreshA11y rebuilds the terminal accessibility metadata through
// WY_ACTION_TERM_REFRESH_A11Y.
func (e *Element) RefreshA11y() error {
	_, err := e.invokeTerm(cabi.ActionTermRefreshA11y, "Element.RefreshA11y")
	return err
}

// TakeOutput drains and returns the buffered terminal output through
// WY_ACTION_TERM_TAKE_OUTPUT. The returned string is copied before returning.
func (e *Element) TakeOutput() (string, error) {
	result, err := e.invokeTerm(cabi.ActionTermTakeOutput, "Element.TakeOutput")
	if err != nil {
		return "", err
	}
	if result.Kind == cabi.ValueNone {
		return "", nil
	}
	if result.Kind != cabi.ValueStr {
		return "", &Error{Op: "Element.TakeOutput", Status: StatusInvalidArgument, Message: "terminal output is not a string"}
	}
	return cStringN(result.Str.Data, result.Str.Len), nil
}

// ----- Terminal properties ------------------------------------------------

// Cols returns WY_PROP_TERM_COLS.
func (e *Element) Cols() int64 {
	v, _ := e.getI64Prop(cabi.PropTermCols, "Element.Cols")
	return v
}

// Rows returns WY_PROP_TERM_ROWS.
func (e *Element) Rows() int64 {
	v, _ := e.getI64Prop(cabi.PropTermRows, "Element.Rows")
	return v
}

// SetFont sets WY_PROP_TERM_FONT to a loaded font handle (0 selects default).
func (e *Element) SetFont(f Font) error {
	return e.setHandleProp(cabi.PropTermFont, uint64(f), "Element.SetFont")
}

// Font returns WY_PROP_TERM_FONT.
func (e *Element) Font() Font {
	value, err := e.getPropValue(cabi.PropTermFont, "Element.Font")
	if err != nil || value.Kind != cabi.ValueHandle {
		return 0
	}
	return Font(value.Handle)
}

// SetFontSize sets WY_PROP_TERM_FONT_SIZE in logical units.
func (e *Element) SetFontSize(v float32) error {
	return e.setF64Prop(cabi.PropTermFontSize, float64(v), "Element.SetFontSize")
}

// FontSize returns WY_PROP_TERM_FONT_SIZE.
func (e *Element) FontSize() float32 {
	v, _ := e.getF64Prop(cabi.PropTermFontSize, "Element.FontSize")
	return float32(v)
}

// SetCellWidth sets the explicit terminal cell width override WY_PROP_TERM_CELL_WIDTH.
func (e *Element) SetCellWidth(v float32) error {
	return e.setF64Prop(cabi.PropTermCellWidth, float64(v), "Element.SetCellWidth")
}

// CellWidth returns WY_PROP_TERM_CELL_WIDTH.
func (e *Element) CellWidth() float32 {
	v, _ := e.getF64Prop(cabi.PropTermCellWidth, "Element.CellWidth")
	return float32(v)
}

// SetCellHeight sets the explicit terminal cell height override WY_PROP_TERM_CELL_HEIGHT.
func (e *Element) SetCellHeight(v float32) error {
	return e.setF64Prop(cabi.PropTermCellHeight, float64(v), "Element.SetCellHeight")
}

// CellHeight returns WY_PROP_TERM_CELL_HEIGHT.
func (e *Element) CellHeight() float32 {
	v, _ := e.getF64Prop(cabi.PropTermCellHeight, "Element.CellHeight")
	return float32(v)
}

// SetScrollbackLimit sets WY_PROP_TERM_SCROLLBACK_LIMIT.
func (e *Element) SetScrollbackLimit(v int64) error {
	return e.setI64Prop(cabi.PropTermScrollbackLimit, v, "Element.SetScrollbackLimit")
}

// ScrollbackLimit returns WY_PROP_TERM_SCROLLBACK_LIMIT.
func (e *Element) ScrollbackLimit() int64 {
	v, _ := e.getI64Prop(cabi.PropTermScrollbackLimit, "Element.ScrollbackLimit")
	return v
}

// SetScrollOffset sets WY_PROP_TERM_SCROLL_OFFSET (clamped by the core).
func (e *Element) SetScrollOffset(v int64) error {
	return e.setI64Prop(cabi.PropTermScrollOffset, v, "Element.SetScrollOffset")
}

// ScrollOffset returns WY_PROP_TERM_SCROLL_OFFSET.
func (e *Element) ScrollOffset() int64 {
	v, _ := e.getI64Prop(cabi.PropTermScrollOffset, "Element.ScrollOffset")
	return v
}

// ScrollbackRows returns WY_PROP_TERM_SCROLLBACK_ROWS.
func (e *Element) ScrollbackRows() int64 {
	v, _ := e.getI64Prop(cabi.PropTermScrollbackRows, "Element.ScrollbackRows")
	return v
}

// BufferRows returns WY_PROP_TERM_BUFFER_ROWS.
func (e *Element) BufferRows() int64 {
	v, _ := e.getI64Prop(cabi.PropTermBufferRows, "Element.BufferRows")
	return v
}

// AlternateScreen returns WY_PROP_TERM_ALTERNATE_SCREEN.
func (e *Element) AlternateScreen() bool {
	v, err := e.getBoolProp(cabi.PropTermAlternateScreen, "Element.AlternateScreen")
	return err == nil && v
}

// CursorVisible returns WY_PROP_TERM_CURSOR_VISIBLE.
func (e *Element) CursorVisible() bool {
	v, err := e.getBoolProp(cabi.PropTermCursorVisible, "Element.CursorVisible")
	return err == nil && v
}

// CursorRow returns WY_PROP_TERM_CURSOR_ROW.
func (e *Element) CursorRow() int64 {
	v, _ := e.getI64Prop(cabi.PropTermCursorRow, "Element.CursorRow")
	return v
}

// CursorCol returns WY_PROP_TERM_CURSOR_COL.
func (e *Element) CursorCol() int64 {
	v, _ := e.getI64Prop(cabi.PropTermCursorCol, "Element.CursorCol")
	return v
}

// CursorStyle returns WY_PROP_TERM_CURSOR_STYLE (0 block, 1 underline, 2 bar).
func (e *Element) CursorStyle() int64 {
	v, _ := e.getI64Prop(cabi.PropTermCursorStyle, "Element.CursorStyle")
	return v
}

// CursorBlink returns WY_PROP_TERM_CURSOR_BLINK.
func (e *Element) CursorBlink() bool {
	v, err := e.getBoolProp(cabi.PropTermCursorBlink, "Element.CursorBlink")
	return err == nil && v
}

// BellCount returns WY_PROP_TERM_BELL_COUNT.
func (e *Element) BellCount() int64 {
	v, _ := e.getI64Prop(cabi.PropTermBellCount, "Element.BellCount")
	return v
}

// MouseMode returns WY_PROP_TERM_MOUSE_MODE (0 none, 1 click, 2 drag, 3 move).
func (e *Element) MouseMode() int64 {
	v, _ := e.getI64Prop(cabi.PropTermMouseMode, "Element.MouseMode")
	return v
}

// FocusReporting returns WY_PROP_TERM_FOCUS_REPORTING.
func (e *Element) FocusReporting() bool {
	v, err := e.getBoolProp(cabi.PropTermFocusReporting, "Element.FocusReporting")
	return err == nil && v
}

// BracketedPaste returns WY_PROP_TERM_BRACKETED_PASTE.
func (e *Element) BracketedPaste() bool {
	v, err := e.getBoolProp(cabi.PropTermBracketedPaste, "Element.BracketedPaste")
	return err == nil && v
}

// ApplicationCursor returns WY_PROP_TERM_APPLICATION_CURSOR.
func (e *Element) ApplicationCursor() bool {
	v, err := e.getBoolProp(cabi.PropTermApplicationCursor, "Element.ApplicationCursor")
	return err == nil && v
}

// ApplicationKeypad returns WY_PROP_TERM_APPLICATION_KEYPAD.
func (e *Element) ApplicationKeypad() bool {
	v, err := e.getBoolProp(cabi.PropTermApplicationKeypad, "Element.ApplicationKeypad")
	return err == nil && v
}

// AutoWrap returns WY_PROP_TERM_AUTO_WRAP.
func (e *Element) AutoWrap() bool {
	v, err := e.getBoolProp(cabi.PropTermAutoWrap, "Element.AutoWrap")
	return err == nil && v
}

// ReverseVideo returns WY_PROP_TERM_REVERSE_VIDEO.
func (e *Element) ReverseVideo() bool {
	v, err := e.getBoolProp(cabi.PropTermReverseVideo, "Element.ReverseVideo")
	return err == nil && v
}

// OriginMode returns WY_PROP_TERM_ORIGIN_MODE.
func (e *Element) OriginMode() bool {
	v, err := e.getBoolProp(cabi.PropTermOriginMode, "Element.OriginMode")
	return err == nil && v
}

// SetAutoFit sets WY_PROP_TERM_AUTO_FIT.
func (e *Element) SetAutoFit(v bool) error {
	return e.setBoolProp(cabi.PropTermAutoFit, v, "Element.SetAutoFit")
}

// AutoFit returns WY_PROP_TERM_AUTO_FIT.
func (e *Element) AutoFit() bool {
	v, err := e.getBoolProp(cabi.PropTermAutoFit, "Element.AutoFit")
	return err == nil && v
}

// SetReflow sets WY_PROP_TERM_REFLOW.
func (e *Element) SetReflow(v bool) error {
	return e.setBoolProp(cabi.PropTermReflow, v, "Element.SetReflow")
}

// Reflow returns WY_PROP_TERM_REFLOW.
func (e *Element) Reflow() bool {
	v, err := e.getBoolProp(cabi.PropTermReflow, "Element.Reflow")
	return err == nil && v
}

// SetBackground sets WY_PROP_TERM_BACKGROUND.
func (e *Element) SetBackground(c Color) error {
	return e.setColorProp(cabi.PropTermBackground, c, "Element.SetBackground")
}

// Background returns WY_PROP_TERM_BACKGROUND.
func (e *Element) Background() Color {
	return e.getColorProp(cabi.PropTermBackground, "Element.Background")
}

// SetForeground sets WY_PROP_TERM_FOREGROUND.
func (e *Element) SetForeground(c Color) error {
	return e.setColorProp(cabi.PropTermForeground, c, "Element.SetForeground")
}

// Foreground returns WY_PROP_TERM_FOREGROUND.
func (e *Element) Foreground() Color {
	return e.getColorProp(cabi.PropTermForeground, "Element.Foreground")
}

// SetCursorColor sets WY_PROP_TERM_CURSOR_COLOR.
func (e *Element) SetCursorColor(c Color) error {
	return e.setColorProp(cabi.PropTermCursorColor, c, "Element.SetCursorColor")
}

// CursorColor returns WY_PROP_TERM_CURSOR_COLOR.
func (e *Element) CursorColor() Color {
	return e.getColorProp(cabi.PropTermCursorColor, "Element.CursorColor")
}

// SetCursorTextColor sets WY_PROP_TERM_CURSOR_TEXT_COLOR.
func (e *Element) SetCursorTextColor(c Color) error {
	return e.setColorProp(cabi.PropTermCursorTextColor, c, "Element.SetCursorTextColor")
}

// CursorTextColor returns WY_PROP_TERM_CURSOR_TEXT_COLOR.
func (e *Element) CursorTextColor() Color {
	return e.getColorProp(cabi.PropTermCursorTextColor, "Element.CursorTextColor")
}

// SetSelectionColor sets WY_PROP_TERM_SELECTION_COLOR.
func (e *Element) SetSelectionColor(c Color) error {
	return e.setColorProp(cabi.PropTermSelectionColor, c, "Element.SetSelectionColor")
}

// SelectionColor returns WY_PROP_TERM_SELECTION_COLOR.
func (e *Element) SelectionColor() Color {
	return e.getColorProp(cabi.PropTermSelectionColor, "Element.SelectionColor")
}

// SetSearchColor sets WY_PROP_TERM_SEARCH_COLOR.
func (e *Element) SetSearchColor(c Color) error {
	return e.setColorProp(cabi.PropTermSearchColor, c, "Element.SetSearchColor")
}

// SearchColor returns WY_PROP_TERM_SEARCH_COLOR.
func (e *Element) SearchColor() Color {
	return e.getColorProp(cabi.PropTermSearchColor, "Element.SearchColor")
}

// SetLinkColor sets WY_PROP_TERM_LINK_COLOR.
func (e *Element) SetLinkColor(c Color) error {
	return e.setColorProp(cabi.PropTermLinkColor, c, "Element.SetLinkColor")
}

// LinkColor returns WY_PROP_TERM_LINK_COLOR.
func (e *Element) LinkColor() Color {
	return e.getColorProp(cabi.PropTermLinkColor, "Element.LinkColor")
}

// SetLinkHoverColor sets WY_PROP_TERM_LINK_HOVER_COLOR.
func (e *Element) SetLinkHoverColor(c Color) error {
	return e.setColorProp(cabi.PropTermLinkHoverColor, c, "Element.SetLinkHoverColor")
}

// LinkHoverColor returns WY_PROP_TERM_LINK_HOVER_COLOR.
func (e *Element) LinkHoverColor() Color {
	return e.getColorProp(cabi.PropTermLinkHoverColor, "Element.LinkHoverColor")
}

// SetLinkHoverBackground sets WY_PROP_TERM_LINK_HOVER_BACKGROUND.
func (e *Element) SetLinkHoverBackground(c Color) error {
	return e.setColorProp(cabi.PropTermLinkHoverBackground, c, "Element.SetLinkHoverBackground")
}

// LinkHoverBackground returns WY_PROP_TERM_LINK_HOVER_BACKGROUND.
func (e *Element) LinkHoverBackground() Color {
	return e.getColorProp(cabi.PropTermLinkHoverBackground, "Element.LinkHoverBackground")
}

// SetScrollbarThumbColor sets the scrollbar thumb color. On Term components it
// sets WY_PROP_TERM_SCROLLBAR_THUMB_COLOR; on ScrollArea/ScrollBar components
// it sets WY_PROP_SCROLLBAR_THUMB_COLOR.
func (e *Element) SetScrollbarThumbColor(c Color) error {
	if e != nil && e.typeID == cabi.TypeTerm {
		return e.setColorProp(cabi.PropTermScrollbarThumbColor, c, "Element.SetScrollbarThumbColor")
	}
	return e.setColorProp(cabi.PropScrollbarThumbColor, c, "Element.SetScrollbarThumbColor")
}

// ScrollbarThumbColor returns the scrollbar thumb color. On Term components it
// reads WY_PROP_TERM_SCROLLBAR_THUMB_COLOR; on ScrollArea/ScrollBar components
// it reads WY_PROP_SCROLLBAR_THUMB_COLOR.
func (e *Element) ScrollbarThumbColor() Color {
	if e != nil && e.typeID == cabi.TypeTerm {
		return e.getColorProp(cabi.PropTermScrollbarThumbColor, "Element.ScrollbarThumbColor")
	}
	return e.getColorProp(cabi.PropScrollbarThumbColor, "Element.ScrollbarThumbColor")
}

// CompositionText returns WY_PROP_TERM_COMPOSITION_TEXT (active IME text).
func (e *Element) CompositionText() string {
	s, _ := e.getStringProp(cabi.PropTermCompositionText, "Element.CompositionText")
	return s
}

// SearchError returns WY_PROP_TERM_SEARCH_ERROR.
func (e *Element) SearchError() string {
	s, _ := e.getStringProp(cabi.PropTermSearchError, "Element.SearchError")
	return s
}

// ActiveSearchMatch returns WY_PROP_TERM_ACTIVE_SEARCH_MATCH.
func (e *Element) ActiveSearchMatch() int64 {
	v, _ := e.getI64Prop(cabi.PropTermActiveSearchMatch, "Element.ActiveSearchMatch")
	return v
}

// SearchMatchCount returns WY_PROP_TERM_SEARCH_MATCH_COUNT.
func (e *Element) SearchMatchCount() int64 {
	v, _ := e.getI64Prop(cabi.PropTermSearchMatchCount, "Element.SearchMatchCount")
	return v
}

// HoveredLink returns WY_PROP_TERM_HOVERED_LINK.
func (e *Element) HoveredLink() string {
	s, _ := e.getStringProp(cabi.PropTermHoveredLink, "Element.HoveredLink")
	return s
}

// SetOSC52Clipboard sets WY_PROP_TERM_OSC52_CLIPBOARD.
func (e *Element) SetOSC52Clipboard(v bool) error {
	return e.setBoolProp(cabi.PropTermOSC52Clipboard, v, "Element.SetOSC52Clipboard")
}

// OSC52Clipboard returns WY_PROP_TERM_OSC52_CLIPBOARD.
func (e *Element) OSC52Clipboard() bool {
	v, err := e.getBoolProp(cabi.PropTermOSC52Clipboard, "Element.OSC52Clipboard")
	return err == nil && v
}

// SetShowScrollbar sets WY_PROP_TERM_SHOW_SCROLLBAR.
func (e *Element) SetShowScrollbar(v bool) error {
	return e.setBoolProp(cabi.PropTermShowScrollbar, v, "Element.SetShowScrollbar")
}

// ShowScrollbar returns WY_PROP_TERM_SHOW_SCROLLBAR.
func (e *Element) ShowScrollbar() bool {
	v, err := e.getBoolProp(cabi.PropTermShowScrollbar, "Element.ShowScrollbar")
	return err == nil && v
}

// SetSelectionMode sets WY_PROP_TERM_SELECTION_MODE (0 stream, 1 block).
func (e *Element) SetSelectionMode(mode int64) error {
	return e.setI64Prop(cabi.PropTermSelectionMode, mode, "Element.SetSelectionMode")
}

// SelectionMode returns WY_PROP_TERM_SELECTION_MODE.
func (e *Element) SelectionMode() int64 {
	v, _ := e.getI64Prop(cabi.PropTermSelectionMode, "Element.SelectionMode")
	return v
}

// IMEActive returns WY_PROP_TERM_IME_ACTIVE.
func (e *Element) IMEActive() bool {
	v, err := e.getBoolProp(cabi.PropTermIMEActive, "Element.IMEActive")
	return err == nil && v
}

// ----- Terminal queries ----------------------------------------------------

func termQueryRecordError(op string) error {
	return &Error{Op: op, Status: StatusInvalidState, Message: "query returned no term record data"}
}

func termQueryText(item *cabi.QueryItem) string {
	if item.Text.Data != nil && item.Text.Len != 0 {
		return cStringN(item.Text.Data, item.Text.Len)
	}
	if item.Value.Kind == cabi.ValueStr && item.Value.Str.Data != nil && item.Value.Str.Len != 0 {
		return cStringN(item.Value.Str.Data, item.Value.Str.Len)
	}
	return ""
}

func (e *Element) queryTermSingle(op string, queryID uint32, args []cabi.Value, consume func(*cabi.QueryItem) error) error {
	found := false
	var decodeErr error
	err := e.queryOp(op, queryID, args, func(item *cabi.QueryItem) int {
		found = true
		decodeErr = consume(item)
		return cabi.QueryStop
	})
	if err != nil {
		return err
	}
	if decodeErr != nil {
		return decodeErr
	}
	if !found {
		return &Error{Op: op, Status: StatusInvalidState, Message: "query returned no record"}
	}
	return nil
}

func (e *Element) queryTermAll(op string, queryID uint32, args []cabi.Value, consume func(*cabi.QueryItem) error) error {
	var decodeErr error
	err := e.queryOp(op, queryID, args, func(item *cabi.QueryItem) int {
		decodeErr = consume(item)
		if decodeErr != nil {
			return cabi.QueryStop
		}
		return cabi.QueryContinue
	})
	if err != nil {
		return err
	}
	return decodeErr
}

// CellAt returns the decoded terminal cell at buffer row and column from
// WY_QUERY_TERM_CELL_AT together with its copied text.
func (e *Element) CellAt(row, col int64) (TermCell, error) {
	const op = "Element.CellAt"
	var out TermCell
	args := []cabi.Value{cabi.MakeI64(row), cabi.MakeI64(col)}
	err := e.queryTermSingle(op, cabi.QueryTermCellAt, args, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermCell{})) {
			return termQueryRecordError(op)
		}
		raw := *(*cabi.ComponentTermCell)(item.Data)
		out = termCellFromC(raw, termQueryText(item))
		return nil
	})
	if err != nil {
		return TermCell{}, err
	}
	return out, nil
}

func (e *Element) termRowAt(op string, row int64) (TermRow, error) {
	var out TermRow
	args := []cabi.Value{cabi.MakeI64(row)}
	err := e.queryTermSingle(op, cabi.QueryTermRowText, args, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermRow{})) {
			return termQueryRecordError(op)
		}
		raw := *(*cabi.ComponentTermRow)(item.Data)
		out = termRowFromC(raw, termQueryText(item))
		return nil
	})
	if err != nil {
		return TermRow{}, err
	}
	return out, nil
}

// RowAt returns the decoded terminal buffer row record and copied text from
// WY_QUERY_TERM_ROW_TEXT.
func (e *Element) RowAt(row int64) (TermRow, error) {
	return e.termRowAt("Element.RowAt", row)
}

// RowText returns the copied text of a terminal buffer row from
// WY_QUERY_TERM_ROW_TEXT.
func (e *Element) RowText(row int64) (string, error) {
	rowInfo, err := e.termRowAt("Element.RowText", row)
	if err != nil {
		return "", err
	}
	return rowInfo.Text, nil
}

// TermMetrics returns the decoded terminal metrics snapshot from
// WY_QUERY_TERM_METRICS.
func (e *Element) TermMetrics() (TermMetrics, error) {
	const op = "Element.TermMetrics"
	var out TermMetrics
	err := e.queryTermSingle(op, cabi.QueryTermMetrics, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermMetrics{})) {
			return termQueryRecordError(op)
		}
		out = termMetricsFromC(*(*cabi.ComponentTermMetrics)(item.Data))
		return nil
	})
	if err != nil {
		return TermMetrics{}, err
	}
	return out, nil
}

// Selection returns the active terminal selection snapshot from
// WY_QUERY_TERM_SELECTION.
func (e *Element) Selection() (TermSelection, error) {
	const op = "Element.Selection"
	var out TermSelection
	err := e.queryTermSingle(op, cabi.QueryTermSelection, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermSelection{})) {
			return termQueryRecordError(op)
		}
		out = termSelectionFromC(*(*cabi.ComponentTermSelection)(item.Data))
		return nil
	})
	if err != nil {
		return TermSelection{}, err
	}
	return out, nil
}

// SelectedText returns the copied text of the active terminal selection from
// WY_QUERY_TERM_SELECTED_TEXT.
func (e *Element) SelectedText() (string, error) {
	const op = "Element.SelectedText"
	var out string
	err := e.queryTermSingle(op, cabi.QueryTermSelectedText, nil, func(item *cabi.QueryItem) error {
		out = termQueryText(item)
		return nil
	})
	if err != nil {
		return "", err
	}
	return out, nil
}

// SearchMatches returns all decoded terminal search matches from
// WY_QUERY_TERM_SEARCH_MATCHES.
func (e *Element) SearchMatches() ([]TermSearchMatch, error) {
	const op = "Element.SearchMatches"
	var matches []TermSearchMatch
	err := e.queryTermAll(op, cabi.QueryTermSearchMatches, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermSearchMatch{})) {
			return termQueryRecordError(op)
		}
		matches = append(matches, termSearchMatchFromC(*(*cabi.ComponentTermSearchMatch)(item.Data)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return matches, nil
}

// Links returns all decoded terminal hyperlinks with copied URIs from
// WY_QUERY_TERM_LINKS.
func (e *Element) Links() ([]TermLink, error) {
	const op = "Element.Links"
	var links []TermLink
	err := e.queryTermAll(op, cabi.QueryTermLinks, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermLink{})) {
			return termQueryRecordError(op)
		}
		raw := *(*cabi.ComponentTermLink)(item.Data)
		links = append(links, termLinkFromC(raw, termQueryText(item)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return links, nil
}

// LinkAt returns the copied target URI and presence flag for the hyperlink at
// (row, col) from WY_QUERY_TERM_LINK_AT.
func (e *Element) LinkAt(row, col int64) (string, bool, error) {
	const op = "Element.LinkAt"
	var uri string
	present := false
	args := []cabi.Value{cabi.MakeI64(row), cabi.MakeI64(col)}
	err := e.queryTermSingle(op, cabi.QueryTermLinkAt, args, func(item *cabi.QueryItem) error {
		uri = termQueryText(item)
		if ok, err := valueToBool(item.Value); err == nil {
			present = ok
		} else if uri != "" {
			present = true
		}
		return nil
	})
	if err != nil {
		return "", false, err
	}
	return uri, present, nil
}

// AccessibilityLines returns the decoded visible terminal lines and copied
// text from WY_QUERY_TERM_ACCESSIBILITY_LINES.
func (e *Element) AccessibilityLines() ([]TermRow, error) {
	const op = "Element.AccessibilityLines"
	var rows []TermRow
	err := e.queryTermAll(op, cabi.QueryTermAccessibilityLines, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermRow{})) {
			return termQueryRecordError(op)
		}
		raw := *(*cabi.ComponentTermRow)(item.Data)
		rows = append(rows, termRowFromC(raw, termQueryText(item)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return rows, nil
}

// AccessibilityCells returns the decoded visible terminal cells and copied
// text from WY_QUERY_TERM_ACCESSIBILITY_CELLS.
func (e *Element) AccessibilityCells() ([]TermCell, error) {
	const op = "Element.AccessibilityCells"
	var cells []TermCell
	err := e.queryTermAll(op, cabi.QueryTermAccessibilityCells, nil, func(item *cabi.QueryItem) error {
		if item.Data == nil || item.DataSize < uint64(unsafe.Sizeof(cabi.ComponentTermCell{})) {
			return termQueryRecordError(op)
		}
		raw := *(*cabi.ComponentTermCell)(item.Data)
		cells = append(cells, termCellFromC(raw, termQueryText(item)))
		return nil
	})
	if err != nil {
		return nil, err
	}
	return cells, nil
}

// PaletteColor returns palette entry index (0..255) from
// WY_QUERY_TERM_PALETTE_COLOR.
func (e *Element) PaletteColor(index int64) (Color, error) {
	const op = "Element.PaletteColor"
	var out Color
	args := []cabi.Value{cabi.MakeI64(index)}
	err := e.queryTermSingle(op, cabi.QueryTermPaletteColor, args, func(item *cabi.QueryItem) error {
		if item.Value.Kind != cabi.ValueColor {
			return &Error{Op: op, Status: StatusInvalidState, Message: "palette query returned no color"}
		}
		out = colorFromC(item.Value.Color)
		return nil
	})
	if err != nil {
		return Color{}, err
	}
	return out, nil
}

// ----- Terminal event subscriptions ---------------------------------------

func (e *Element) subscribeTermEvent(eventID uint32, op string, fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassTerm), eventID, fn)
}

// OnTermOutput subscribes to WY_COMPONENT_EVENT_TERM_OUTPUT. The callback
// receives copied terminal output chunks (encoded keyboard/mouse/paste input
// written back to the terminal).
func (e *Element) OnTermOutput(fn func(string)) (*Subscription, error) {
	const op = "Element.OnTermOutput"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermOutput, op, func(ev Event) { fn(ev.Text) })
}

// OnTermTitleChanged subscribes to WY_COMPONENT_EVENT_TERM_TITLE_CHANGED. The
// callback receives the copied terminal title.
func (e *Element) OnTermTitleChanged(fn func(string)) (*Subscription, error) {
	const op = "Element.OnTermTitleChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermTitleChanged, op, func(ev Event) { fn(ev.Text) })
}

// OnTermBell subscribes to WY_COMPONENT_EVENT_TERM_BELL. The callback receives
// the cumulative bell count.
func (e *Element) OnTermBell(fn func(int64)) (*Subscription, error) {
	const op = "Element.OnTermBell"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermBell, op, func(ev Event) { fn(ev.Int64) })
}

// OnTermClipboard subscribes to WY_COMPONENT_EVENT_TERM_CLIPBOARD. The
// callback receives the copied clipboard text and the terminal selection mask.
func (e *Element) OnTermClipboard(fn func(text string, mask int64)) (*Subscription, error) {
	const op = "Element.OnTermClipboard"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermClipboard, op, func(ev Event) { fn(ev.Text, ev.Int64) })
}

// OnTermResize subscribes to WY_COMPONENT_EVENT_TERM_RESIZE. The callback
// receives the new column and row counts.
func (e *Element) OnTermResize(fn func(cols, rows int)) (*Subscription, error) {
	const op = "Element.OnTermResize"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermResize, op, func(ev Event) {
		fn(int(ev.Rect.W), int(ev.Rect.H))
	})
}

// OnTermLinkActivated subscribes to WY_COMPONENT_EVENT_TERM_LINK_ACTIVATED.
// The callback receives the copied target URI.
func (e *Element) OnTermLinkActivated(fn func(uri string)) (*Subscription, error) {
	const op = "Element.OnTermLinkActivated"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermLinkActivated, op, func(ev Event) { fn(ev.Text) })
}

// OnTermSearchChanged subscribes to WY_COMPONENT_EVENT_TERM_SEARCH_CHANGED.
// The callback receives the active search match index (-1 for none).
func (e *Element) OnTermSearchChanged(fn func(active int64)) (*Subscription, error) {
	const op = "Element.OnTermSearchChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeTermEvent(cabi.ComponentEventTermSearchChanged, op, func(ev Event) { fn(ev.Int64) })
}
