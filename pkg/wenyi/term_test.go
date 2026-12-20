// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func newTestTerm(t *testing.T, root *Element, cols, rows int) *Element {
	t.Helper()
	term := NewTerm(root, NewStyle().
		Width(float32(cols*8)).
		Height(float32(rows*16)))
	if term == nil {
		t.Fatal("NewTerm returned nil")
	}
	if term.Err() != nil {
		t.Fatalf("NewTerm: %v", term.Err())
	}
	if err := term.SetCellSize(8, 16); err != nil {
		t.Fatalf("SetCellSize: %v", err)
	}
	if err := term.SetFontSize(14); err != nil {
		t.Fatalf("SetFontSize: %v", err)
	}
	return term
}

func TestTermConstantsAndConstructor(t *testing.T) {
	if cabi.TypeTerm != 27 {
		t.Fatalf("cabi.TypeTerm = %d, want 27", cabi.TypeTerm)
	}
	if EventClassTerm != 18 {
		t.Fatalf("EventClassTerm = %d, want 18", EventClassTerm)
	}
	eventIDs := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"EventTermOutput", EventTermOutput, 0x0701},
		{"EventTermTitleChanged", EventTermTitleChanged, 0x0702},
		{"EventTermBell", EventTermBell, 0x0703},
		{"EventTermClipboard", EventTermClipboard, 0x0704},
		{"EventTermResize", EventTermResize, 0x0705},
		{"EventTermLinkActivated", EventTermLinkActivated, 0x0706},
		{"EventTermSearchChanged", EventTermSearchChanged, 0x0707},
	}
	for _, tc := range eventIDs {
		if tc.got != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, tc.got, tc.want)
		}
	}
	if ActionClearSelection != Action(0x000F) {
		t.Fatalf("ActionClearSelection = 0x%x, want 0x000F", uint32(ActionClearSelection))
	}
	if ActionTermWrite != Action(0x0401) || ActionTermTakeOutput != Action(0x041A) {
		t.Fatalf("term action range = 0x%x..0x%x", uint32(ActionTermWrite), uint32(ActionTermTakeOutput))
	}
	if PropTermCols != Property(0x0D01) || PropTermIMEActive != Property(0x0D2F) {
		t.Fatalf("term property range = 0x%x..0x%x", uint32(PropTermCols), uint32(PropTermIMEActive))
	}
	flags := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"TermCellContinuation", TermCellContinuation, 1 << 0},
		{"TermCellDefaultFG", TermCellDefaultFG, 1 << 1},
		{"TermCellWide", TermCellWide, 1 << 10},
		{"TermCellCursor", TermCellCursor, 1 << 12},
		{"TermCellDoubleHeightBottom", TermCellDoubleHeightBottom, 1 << 16},
		{"TermRowCursorRow", TermRowCursorRow, 1 << 1},
		{"TermMetricsIMEActive", TermMetricsIMEActive, 1 << 12},
		{"TermSelectionBlock", TermSelectionBlock, 1 << 1},
		{"TermLinkExplicit", TermLinkExplicit, 1 << 0},
	}
	for _, tc := range flags {
		if tc.got != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, tc.got, tc.want)
		}
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	term := NewTerm(root, NewStyle().Width(160).Height(64))
	if term == nil || term.Err() != nil {
		t.Fatalf("NewTerm: %v", term.Err())
	}
	if !term.Valid() || term.Handle() == 0 {
		t.Fatalf("term invalid: valid=%v handle=%d", term.Valid(), term.Handle())
	}
	if term.TypeID() != cabi.TypeTerm || term.TypeID() != 27 {
		t.Fatalf("TypeID = %d, want 27", term.TypeID())
	}
	info, err := term.Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.TypeID != cabi.TypeTerm {
		t.Fatalf("Info.TypeID = %d, want %d", info.TypeID, cabi.TypeTerm)
	}
	if err := term.SetDebugName("terminal"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if term.DebugName() != "terminal" {
		t.Fatalf("DebugName = %q", term.DebugName())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	a11y, err := term.A11y()
	if err != nil {
		t.Fatalf("A11y: %v", err)
	}
	if a11y.Role != A11yRoleTextInput {
		t.Fatalf("A11y.Role = %v, want TextInput", a11y.Role)
	}
	if a11y.Name != "Terminal" {
		t.Fatalf("A11y.Name = %q, want Terminal", a11y.Name)
	}
	if !strings.Contains(a11y.Description, "Terminal 80x24") && !strings.Contains(a11y.Description, "Terminal ") {
		t.Fatalf("A11y.Description = %q", a11y.Description)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("terminal")
	if node == nil {
		t.Fatal("TreeSnapshot missing terminal node")
	}
	if node.Kind != "term" || node.TypeID != cabi.TypeTerm || node.ID != term.Handle() {
		t.Fatalf("term tree node = %+v", node)
	}

	// Inline constructors with an invalid parent record a structured error.
	bad := NewTerm(nil, NewStyle())
	if bad == nil || bad.Err() == nil {
		t.Fatalf("NewTerm(nil) should record an error: %v", bad)
	}
	requireStatus(t, bad.Err(), StatusInvalidHandle)
	if bad.Valid() {
		t.Fatal("NewTerm(nil) should not be valid")
	}
	explicit, err := NewTermE(root, NewStyle().Width(80).Height(32))
	if err != nil || explicit == nil || !explicit.Valid() {
		t.Fatalf("NewTermE: element=%v err=%v", explicit, err)
	}
	if _, err := NewTermE(nil, NewStyle()); err == nil {
		t.Fatal("NewTermE(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.SetTitle("ignored"); err == nil {
		t.Fatal("SetTitle on Term should be read-only")
	} else {
		requireStatus(t, err, StatusReadOnly)
	}
}

func TestTermGridPropertiesAndMetrics(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	term := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if term.Cols() != 20 || term.Rows() != 4 {
		t.Fatalf("grid = %dx%d, want 20x4", term.Cols(), term.Rows())
	}
	if !term.AutoFit() || !term.Reflow() {
		t.Fatalf("auto-fit=%v reflow=%v, want true/true", term.AutoFit(), term.Reflow())
	}
	if term.CellWidth() != 8 || term.CellHeight() != 16 || term.FontSize() != 14 {
		t.Fatalf("metrics props cell=%.1fx%.1f font=%.1f", term.CellWidth(), term.CellHeight(), term.FontSize())
	}
	if term.Font() != 0 {
		t.Fatalf("Font = %d, want default 0", term.Font())
	}
	if term.ScrollbackLimit() != 1000 {
		t.Fatalf("ScrollbackLimit = %d, want 1000", term.ScrollbackLimit())
	}
	if term.ScrollOffset() != 0 || term.ScrollbackRows() != 0 || term.BufferRows() != 4 {
		t.Fatalf("scroll state offset=%d scrollback=%d buffer=%d", term.ScrollOffset(), term.ScrollbackRows(), term.BufferRows())
	}
	if term.AlternateScreen() || !term.CursorVisible() || term.CursorRow() != 0 || term.CursorCol() != 0 {
		t.Fatalf("cursor/screen state alt=%v visible=%v row=%d col=%d",
			term.AlternateScreen(), term.CursorVisible(), term.CursorRow(), term.CursorCol())
	}
	if !term.CursorBlink() || term.CursorStyle() != 0 || term.BellCount() != 0 {
		t.Fatalf("cursor style=%d blink=%v bell=%d", term.CursorStyle(), term.CursorBlink(), term.BellCount())
	}
	if term.MouseMode() != 0 || term.FocusReporting() || term.BracketedPaste() ||
		term.ApplicationCursor() || term.ApplicationKeypad() || !term.AutoWrap() ||
		term.ReverseVideo() || term.OriginMode() {
		t.Fatalf("unexpected default terminal modes")
	}
	if !term.OSC52Clipboard() || !term.ShowScrollbar() || term.SelectionMode() != 0 || term.IMEActive() {
		t.Fatalf("unexpected default terminal flags")
	}
	if term.Title() != "" || term.CompositionText() != "" || term.SearchError() != "" ||
		term.HoveredLink() != "" || term.ActiveSearchMatch() != -1 || term.SearchMatchCount() != 0 {
		t.Fatalf("unexpected default term strings/search state")
	}

	metrics, err := term.TermMetrics()
	if err != nil {
		t.Fatalf("TermMetrics: %v", err)
	}
	if metrics.Cols != 20 || metrics.Rows != 4 || metrics.BufferRows != 4 ||
		metrics.ScrollbackLimit != 1000 || metrics.CellWidth != 8 || metrics.CellHeight != 16 ||
		metrics.FontSize != 14 || metrics.CursorRow != 0 || metrics.CursorCol != 0 {
		t.Fatalf("metrics = %+v", metrics)
	}
	if metrics.Flags&TermMetricsCursorVisible == 0 || metrics.Flags&TermMetricsCursorBlink == 0 ||
		metrics.Flags&TermMetricsAutoWrap == 0 {
		t.Fatalf("metrics flags = %#x", metrics.Flags)
	}

	// Writable properties round-trip and validate.
	if err := term.SetFontSize(16); err != nil || term.FontSize() != 16 {
		t.Fatalf("SetFontSize: err=%v size=%v", err, term.FontSize())
	}
	if err := term.SetAutoFit(false); err != nil || term.AutoFit() {
		t.Fatalf("SetAutoFit(false): err=%v value=%v", err, term.AutoFit())
	}
	if err := term.SetReflow(false); err != nil || term.Reflow() {
		t.Fatalf("SetReflow(false): err=%v value=%v", err, term.Reflow())
	}
	if err := term.SetScrollbackLimit(64); err != nil || term.ScrollbackLimit() != 64 {
		t.Fatalf("SetScrollbackLimit: err=%v value=%d", err, term.ScrollbackLimit())
	}
	if err := term.SetShowScrollbar(false); err != nil || term.ShowScrollbar() {
		t.Fatalf("SetShowScrollbar(false): err=%v value=%v", err, term.ShowScrollbar())
	}
	if err := term.SetOSC52Clipboard(false); err != nil || term.OSC52Clipboard() {
		t.Fatalf("SetOSC52Clipboard(false): err=%v value=%v", err, term.OSC52Clipboard())
	}
	if err := term.SetSelectionMode(1); err != nil || term.SelectionMode() != 1 {
		t.Fatalf("SetSelectionMode(1): err=%v value=%d", err, term.SelectionMode())
	}
	if err := term.SetSelectionMode(0); err != nil || term.SelectionMode() != 0 {
		t.Fatalf("SetSelectionMode(0): err=%v value=%d", err, term.SelectionMode())
	}
	if err := term.SetScrollOffset(2); err != nil {
		t.Fatalf("SetScrollOffset: %v", err)
	}
	if term.ScrollOffset() != 0 {
		t.Fatalf("ScrollOffset with no scrollback = %d, want 0", term.ScrollOffset())
	}
	if err := term.SetFont(0); err != nil {
		t.Fatalf("SetFont(0): %v", err)
	}
	if term.Font() != 0 {
		t.Fatalf("Font after reset = %d", term.Font())
	}

	// Explicit cell size and fit action.
	if err := term.SetCellSize(9, 18); err != nil {
		t.Fatalf("SetCellSize: %v", err)
	}
	if term.CellWidth() != 9 || term.CellHeight() != 18 {
		t.Fatalf("cell overrides = %v x %v", term.CellWidth(), term.CellHeight())
	}
	resizes := make([][2]int, 0, 4)
	sub, err := term.OnTermResize(func(cols, rows int) {
		resizes = append(resizes, [2]int{cols, rows})
	})
	if err != nil {
		t.Fatalf("OnTermResize: %v", err)
	}
	defer sub.Close()
	if err := term.Resize(24, 5); err != nil {
		t.Fatalf("Resize: %v", err)
	}
	if term.Cols() != 24 || term.Rows() != 5 || term.AutoFit() {
		t.Fatalf("after Resize: %dx%d autoFit=%v", term.Cols(), term.Rows(), term.AutoFit())
	}
	if len(resizes) != 1 || resizes[0] != [2]int{24, 5} {
		t.Fatalf("resize events = %v", resizes)
	}
	if err := term.Fit(); err != nil {
		t.Fatalf("Fit: %v", err)
	}
	if !term.AutoFit() {
		t.Fatal("Fit should enable auto-fit")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit after Fit: %v", err)
	}
	metrics, err = term.TermMetrics()
	if err != nil || metrics.Cols != 17 || metrics.Rows != 3 {
		t.Fatalf("metrics after Fit = %+v err=%v", metrics, err)
	}
}

func TestTermWriteANSIAndQueries(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	term := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if err := term.Write("hello\r\nworld"); err != nil {
		t.Fatalf("Write: %v", err)
	}
	if got, err := term.RowText(0); err != nil || got != "hello" {
		t.Fatalf("RowText(0) = %q, err=%v", got, err)
	}
	if got, err := term.RowText(1); err != nil || got != "world" {
		t.Fatalf("RowText(1) = %q, err=%v", got, err)
	}
	row, err := term.RowAt(1)
	if err != nil {
		t.Fatalf("RowAt(1): %v", err)
	}
	if row.BufferRow != 1 || row.Cols != 20 || row.Text != "world" || row.CursorCol != 5 ||
		row.Flags&TermRowCursorRow == 0 {
		t.Fatalf("RowAt(1) = %+v", row)
	}
	if term.CursorRow() != 1 || term.CursorCol() != 5 {
		t.Fatalf("cursor = (%d,%d), want (1,5)", term.CursorRow(), term.CursorCol())
	}
	metrics, err := term.TermMetrics()
	if err != nil || metrics.CursorRow != 1 || metrics.CursorCol != 5 {
		t.Fatalf("metrics cursor = %+v err=%v", metrics, err)
	}

	// SGR bold, indexed foreground and 256-color background.
	if err := term.Write("\x1b[2J\x1b[H\x1b[1;31;48;5;236mX\x1b[0m"); err != nil {
		t.Fatalf("Write ANSI: %v", err)
	}
	cell, err := term.CellAt(0, 0)
	if err != nil {
		t.Fatalf("CellAt(0,0): %v", err)
	}
	if cell.Text != "X" || cell.BufferRow != 0 || cell.Col != 0 || cell.Width != 1 {
		t.Fatalf("cell = %+v", cell)
	}
	if cell.Flags&TermCellBold == 0 {
		t.Fatalf("cell flags = %#x, want bold", cell.Flags)
	}
	if cell.Flags&TermCellDefaultFG != 0 || cell.Flags&TermCellDefaultBG != 0 {
		t.Fatalf("explicit colors marked default: %#x", cell.Flags)
	}
	if cell.FG != RGB(205, 0, 0) || cell.BG != RGB(48, 48, 48) {
		t.Fatalf("cell colors fg=%v bg=%v", cell.FG, cell.BG)
	}
	if cell.ResolvedFG != cell.FG || cell.ResolvedBG != cell.BG {
		t.Fatalf("resolved colors fg=%v bg=%v", cell.ResolvedFG, cell.ResolvedBG)
	}
	if _, err := term.CellAt(0, 20); err == nil {
		t.Fatal("CellAt out of range expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := term.CellAt(-1, 0); err == nil {
		t.Fatal("CellAt negative row expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := term.RowText(4); err == nil {
		t.Fatal("RowText out of range expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	// Truecolor and attributes.
	if err := term.Write("\x1b[0m\x1b[38;2;1;2;3m\x1b[48;2;4;5;6mT"); err != nil {
		t.Fatalf("Write truecolor: %v", err)
	}
	cell, err = term.CellAt(0, 1)
	if err != nil {
		t.Fatalf("CellAt(0,1): %v", err)
	}
	if cell.Text != "T" || cell.FG != RGB(1, 2, 3) || cell.BG != RGB(4, 5, 6) {
		t.Fatalf("truecolor cell = %+v", cell)
	}
	if err := term.Write("\x1b[0m\x1b[3;4;7;9mQ\x1b[0m"); err != nil {
		t.Fatalf("Write attributes: %v", err)
	}
	cell, err = term.CellAt(0, 2)
	if err != nil {
		t.Fatalf("CellAt(0,2): %v", err)
	}
	if cell.Text != "Q" || cell.Flags&TermCellItalic == 0 || cell.Flags&TermCellReverse == 0 ||
		cell.Flags&TermCellStrike == 0 || cell.Underline != 1 {
		t.Fatalf("attribute cell = %+v", cell)
	}
	if cell.ResolvedFG != cell.BG || cell.ResolvedBG != cell.FG {
		t.Fatalf("reverse resolved colors = fg:%v bg:%v", cell.ResolvedFG, cell.ResolvedBG)
	}

	// Wide and combining characters plus cursor cell flag.
	if err := term.Write("\x1b[2J\x1b[H你e\u0301😀"); err != nil {
		t.Fatalf("Write unicode: %v", err)
	}
	cell, err = term.CellAt(0, 0)
	if err != nil {
		t.Fatalf("CellAt unicode: %v", err)
	}
	if cell.Text != "你" || cell.Width != 2 || cell.Flags&TermCellWide == 0 {
		t.Fatalf("wide cell = %+v", cell)
	}
	cell, err = term.CellAt(0, 1)
	if err != nil {
		t.Fatalf("CellAt continuation: %v", err)
	}
	if cell.Width != 0 || cell.Flags&TermCellContinuation == 0 {
		t.Fatalf("continuation cell = %+v", cell)
	}
	cell, err = term.CellAt(0, 2)
	if err != nil || cell.Text != "e\u0301" {
		t.Fatalf("combining cell = %+v err=%v", cell, err)
	}
	cell, err = term.CellAt(0, 3)
	if err != nil || cell.Text != "😀" || cell.Width != 2 || cell.Flags&TermCellWide == 0 {
		t.Fatalf("emoji cell = %+v err=%v", cell, err)
	}
	cursorCell, err := term.CellAt(0, 5)
	if err != nil {
		t.Fatalf("CellAt cursor: %v", err)
	}
	if cursorCell.Flags&TermCellCursor == 0 {
		t.Fatalf("cursor cell flags = %#x", cursorCell.Flags)
	}

	// Accessibility line and cell snapshots copy borrowed text.
	if err := term.Write("\x1b[2J\x1b[Hhello\r\nworld"); err != nil {
		t.Fatalf("Write a11y: %v", err)
	}
	lines, err := term.AccessibilityLines()
	if err != nil {
		t.Fatalf("AccessibilityLines: %v", err)
	}
	if len(lines) != 4 {
		t.Fatalf("AccessibilityLines len = %d, want 4", len(lines))
	}
	if lines[0].Text != "hello" || lines[1].Text != "world" || lines[0].Cols != 20 {
		t.Fatalf("AccessibilityLines[0..1] = %+v %+v", lines[0], lines[1])
	}
	if lines[1].Flags&TermRowCursorRow == 0 || lines[1].CursorCol != 5 {
		t.Fatalf("cursor line = %+v", lines[1])
	}
	cells, err := term.AccessibilityCells()
	if err != nil {
		t.Fatalf("AccessibilityCells: %v", err)
	}
	if len(cells) != 80 {
		t.Fatalf("AccessibilityCells len = %d, want 80", len(cells))
	}
	if cells[0].Text != "h" || cells[1].Text != "e" || cells[20].Text != "w" || cells[20].BufferRow != 1 {
		t.Fatalf("AccessibilityCells content = %+v %+v %+v", cells[0], cells[1], cells[20])
	}
	if cells[25].Flags&TermCellCursor == 0 {
		t.Fatalf("a11y cursor cell flags = %#x", cells[25].Flags)
	}
}

func TestTermSelectionSearchLinksAndPalette(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	term := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := term.Write("alpha beta\r\nsecond line\r\nalpha"); err != nil {
		t.Fatalf("Write: %v", err)
	}

	if err := term.SetSelection(0, 0, 0, 5); err != nil {
		t.Fatalf("SetSelection: %v", err)
	}
	sel, err := term.Selection()
	if err != nil {
		t.Fatalf("Selection: %v", err)
	}
	if sel.Flags&TermSelectionActive == 0 || sel.StartRow != 0 || sel.StartCol != 0 ||
		sel.EndRow != 0 || sel.EndCol != 5 {
		t.Fatalf("selection = %+v", sel)
	}
	if got, err := term.SelectedText(); err != nil || got != "alpha" {
		t.Fatalf("SelectedText = %q err=%v", got, err)
	}
	cell, err := term.CellAt(0, 0)
	if err != nil || cell.Flags&TermCellSelected == 0 {
		t.Fatalf("selected cell = %+v err=%v", cell, err)
	}
	if err := term.SetSelectionMode(1); err != nil {
		t.Fatalf("SetSelectionMode(1): %v", err)
	}
	sel, err = term.Selection()
	if err != nil || sel.Flags&TermSelectionBlock == 0 {
		t.Fatalf("block selection = %+v err=%v", sel, err)
	}
	if err := term.SetSelectionMode(0); err != nil {
		t.Fatalf("SetSelectionMode(0): %v", err)
	}
	if err := term.ClearSelection(); err != nil {
		t.Fatalf("ClearSelection: %v", err)
	}
	sel, err = term.Selection()
	if err != nil || sel.Flags&TermSelectionActive != 0 {
		t.Fatalf("selection after clear = %+v err=%v", sel, err)
	}
	if got, err := term.SelectedText(); err != nil || got != "" {
		t.Fatalf("SelectedText after clear = %q err=%v", got, err)
	}

	// Selection copy/paste require a platform clipboard; headless returns
	// StatusUnsupported after the native selection checks.
	if err := term.CopySelection(); err == nil {
		t.Fatal("CopySelection without selection expected error")
	} else {
		requireStatus(t, err, StatusInvalidState)
	}
	if err := term.SetSelection(0, 0, 0, 5); err != nil {
		t.Fatalf("SetSelection 2: %v", err)
	}
	if err := term.CopySelection(); err == nil {
		t.Fatal("CopySelection on headless expected unsupported error")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	if err := term.PasteClipboard(); err == nil {
		t.Fatal("PasteClipboard on headless expected unsupported error")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	if err := term.ClearSelection(); err != nil {
		t.Fatalf("ClearSelection 2: %v", err)
	}

	// Search: flags, match records, next/previous/scroll-to-match and clear.
	count, err := term.Search("alpha", 0)
	if err != nil || count != 2 {
		t.Fatalf("Search(alpha) = %d err=%v", count, err)
	}
	if term.SearchMatchCount() != 2 || term.ActiveSearchMatch() != 0 || term.SearchError() != "" {
		t.Fatalf("search state count=%d active=%d err=%q",
			term.SearchMatchCount(), term.ActiveSearchMatch(), term.SearchError())
	}
	matches, err := term.SearchMatches()
	if err != nil {
		t.Fatalf("SearchMatches: %v", err)
	}
	if len(matches) != 2 {
		t.Fatalf("SearchMatches len = %d", len(matches))
	}
	if matches[0].Row != 0 || matches[0].Col != 0 || matches[0].Length != 5 ||
		matches[1].Row != 2 || matches[1].Col != 0 || matches[1].Length != 5 {
		t.Fatalf("matches = %+v", matches)
	}
	if err := term.SearchNext(); err != nil || term.ActiveSearchMatch() != 1 {
		t.Fatalf("SearchNext: err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.SearchPrevious(); err != nil || term.ActiveSearchMatch() != 0 {
		t.Fatalf("SearchPrevious: err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.ScrollToMatch(1); err != nil || term.ActiveSearchMatch() != 1 {
		t.Fatalf("ScrollToMatch: err=%v active=%d", err, term.ActiveSearchMatch())
	}
	if err := term.ScrollToMatch(5); err == nil {
		t.Fatal("ScrollToMatch out of range expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	count, err = term.Search("line", 0)
	if err != nil || count != 1 {
		t.Fatalf("Search(line) = %d err=%v", count, err)
	}
	if matches, _ := term.SearchMatches(); len(matches) != 1 || matches[0].Row != 1 || matches[0].Col != 7 {
		t.Fatalf("line matches = %+v", matches)
	}
	count, err = term.Search("ALPHA", 0)
	if err != nil || count != 2 {
		t.Fatalf("case-insensitive Search(ALPHA) = %d err=%v", count, err)
	}
	count, err = term.Search("ALPHA", 1)
	if err != nil || count != 0 {
		t.Fatalf("case-sensitive Search(ALPHA) = %d err=%v", count, err)
	}
	if term.ActiveSearchMatch() != -1 || term.SearchMatchCount() != 0 {
		t.Fatalf("no-match state active=%d count=%d", term.ActiveSearchMatch(), term.SearchMatchCount())
	}
	if err := term.SearchNext(); err == nil {
		t.Fatal("SearchNext without matches expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := term.Search("(", 4); err != nil {
		t.Fatalf("regex search invalid pattern returned invoke error: %v", err)
	}
	if term.SearchError() == "" {
		t.Fatal("expected regex search error to be reported")
	}
	if err := term.ClearSearch(); err != nil {
		t.Fatalf("ClearSearch: %v", err)
	}
	if term.SearchMatchCount() != 0 || term.ActiveSearchMatch() != -1 || term.SearchError() != "" {
		t.Fatalf("cleared search state count=%d active=%d err=%q",
			term.SearchMatchCount(), term.ActiveSearchMatch(), term.SearchError())
	}
	if _, err := term.Search("x", 8); err == nil {
		t.Fatal("Search invalid flags expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	// Palette colors are explicit per-element state and reset to defaults.
	def, err := term.PaletteColor(1)
	if err != nil || def != RGB(205, 0, 0) {
		t.Fatalf("default palette[1] = %v err=%v", def, err)
	}
	if err := term.SetPaletteColor(1, RGB(1, 2, 3)); err != nil {
		t.Fatalf("SetPaletteColor: %v", err)
	}
	if got, err := term.PaletteColor(1); err != nil || got != RGB(1, 2, 3) {
		t.Fatalf("palette[1] = %v err=%v", got, err)
	}
	if err := term.ResetPalette(); err != nil {
		t.Fatalf("ResetPalette: %v", err)
	}
	if got, err := term.PaletteColor(1); err != nil || got != def {
		t.Fatalf("palette[1] after reset = %v err=%v", got, err)
	}
	if err := term.SetPaletteColor(-1, RGB(1, 2, 3)); err == nil {
		t.Fatal("SetPaletteColor(-1) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetPaletteColor(256, RGB(1, 2, 3)); err == nil {
		t.Fatal("SetPaletteColor(256) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.PaletteColor(-1); err == nil {
		t.Fatal("PaletteColor(-1) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.PaletteColor(256); err == nil {
		t.Fatal("PaletteColor(256) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	// OSC 8 hyperlinks.
	if err := term.Write("\x1b[2J\x1b[H\x1b]8;;https://example.com\x1b\\link\x1b]8;;\x1b\\"); err != nil {
		t.Fatalf("Write link: %v", err)
	}
	links, err := term.Links()
	if err != nil {
		t.Fatalf("Links: %v", err)
	}
	if len(links) != 1 {
		t.Fatalf("Links len = %d", len(links))
	}
	link := links[0]
	if link.URI != "https://example.com" || link.StartRow != 0 || link.StartCol != 0 ||
		link.EndRow != 0 || link.EndCol != 4 || link.Flags&TermLinkExplicit == 0 {
		t.Fatalf("link = %+v", link)
	}
	uri, present, err := term.LinkAt(0, 0)
	if err != nil || !present || uri != "https://example.com" {
		t.Fatalf("LinkAt(0,0) = %q present=%v err=%v", uri, present, err)
	}
	if uri, present, err := term.LinkAt(0, 5); err != nil || present || uri != "" {
		t.Fatalf("LinkAt(0,5) = %q present=%v err=%v", uri, present, err)
	}
	var activated []string
	linkSub, err := term.OnTermLinkActivated(func(uri string) { activated = append(activated, uri) })
	if err != nil {
		t.Fatalf("OnTermLinkActivated: %v", err)
	}
	defer linkSub.Close()
	if err := term.ActivateLink(0, 0); err != nil {
		t.Fatalf("ActivateLink: %v", err)
	}
	if len(activated) != 1 || activated[0] != "https://example.com" {
		t.Fatalf("activated links = %v", activated)
	}
	if err := term.ActivateLink(0, 5); err == nil {
		t.Fatal("ActivateLink without link expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
}

func TestTermScrollbackModesEventsAndOutput(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	term := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// Subscriptions cover every term event helper; nil callbacks are rejected.
	if _, err := term.OnTermOutput(nil); err == nil {
		t.Fatal("OnTermOutput(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermTitleChanged(nil); err == nil {
		t.Fatal("OnTermTitleChanged(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermBell(nil); err == nil {
		t.Fatal("OnTermBell(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermClipboard(nil); err == nil {
		t.Fatal("OnTermClipboard(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermResize(nil); err == nil {
		t.Fatal("OnTermResize(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermLinkActivated(nil); err == nil {
		t.Fatal("OnTermLinkActivated(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := term.OnTermSearchChanged(nil); err == nil {
		t.Fatal("OnTermSearchChanged(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	var outputs []string
	outSub, err := term.OnTermOutput(func(text string) { outputs = append(outputs, text) })
	if err != nil {
		t.Fatalf("OnTermOutput: %v", err)
	}
	defer outSub.Close()
	var titles []string
	titleSub, err := term.OnTermTitleChanged(func(title string) { titles = append(titles, title) })
	if err != nil {
		t.Fatalf("OnTermTitleChanged: %v", err)
	}
	defer titleSub.Close()
	var bells []int64
	bellSub, err := term.OnTermBell(func(count int64) { bells = append(bells, count) })
	if err != nil {
		t.Fatalf("OnTermBell: %v", err)
	}
	defer bellSub.Close()
	type clipboardEvent struct {
		text string
		mask int64
	}
	var clipboards []clipboardEvent
	clipSub, err := term.OnTermClipboard(func(text string, mask int64) {
		clipboards = append(clipboards, clipboardEvent{text: text, mask: mask})
	})
	if err != nil {
		t.Fatalf("OnTermClipboard: %v", err)
	}
	defer clipSub.Close()
	var searches []int64
	searchSub, err := term.OnTermSearchChanged(func(active int64) { searches = append(searches, active) })
	if err != nil {
		t.Fatalf("OnTermSearchChanged: %v", err)
	}
	defer searchSub.Close()

	// Raw subscription sees the documented class and payload fields.
	var rawEvent Event
	rawSub, err := term.Subscribe(EventClassMask(EventClassTerm), EventTermOutput, func(ev Event) {
		rawEvent = ev
	})
	if err != nil {
		t.Fatalf("Subscribe raw: %v", err)
	}
	defer rawSub.Close()
	if err := term.SendText("hi"); err != nil {
		t.Fatalf("SendText: %v", err)
	}
	if len(outputs) != 1 || outputs[0] != "hi" {
		t.Fatalf("output events = %v", outputs)
	}
	if rawEvent.ID != EventTermOutput || rawEvent.Class != EventClassTerm ||
		rawEvent.Target != term.Handle() || rawEvent.Phase != EventPhaseTarget || rawEvent.Text != "hi" {
		t.Fatalf("raw output event = %+v", rawEvent)
	}
	if got, err := term.TakeOutput(); err != nil || got != "hi" {
		t.Fatalf("TakeOutput = %q err=%v", got, err)
	}
	if got, err := term.TakeOutput(); err != nil || got != "" {
		t.Fatalf("second TakeOutput = %q err=%v", got, err)
	}
	if err := term.SendKey(13, 0); err != nil {
		t.Fatalf("SendKey: %v", err)
	}
	if got, err := term.TakeOutput(); err != nil || got != "\r" {
		t.Fatalf("SendKey output = %q err=%v", got, err)
	}

	// Bracketed paste encodes the paste sequence.
	if err := term.Write("\x1b[?2004h"); err != nil {
		t.Fatalf("Write bracketed mode: %v", err)
	}
	if !term.BracketedPaste() {
		t.Fatal("BracketedPaste should be true")
	}
	outputs = outputs[:0]
	if err := term.Paste("line1\r\nline2\nline3"); err != nil {
		t.Fatalf("Paste: %v", err)
	}
	if got, err := term.TakeOutput(); err != nil || got != "\x1b[200~line1\rline2\rline3\x1b[201~" {
		t.Fatalf("Paste output = %q err=%v", got, err)
	}
	if len(outputs) == 0 || outputs[len(outputs)-1] != "\x1b[200~line1\rline2\rline3\x1b[201~" {
		t.Fatalf("paste output events = %v", outputs)
	}
	if err := term.Write("\x1b[?2004l"); err != nil || term.BracketedPaste() {
		t.Fatalf("bracketed paste off: err=%v value=%v", err, term.BracketedPaste())
	}

	// Title, bell, OSC 52 clipboard and mode reporting.
	if err := term.Write("\x1b]2;My Title\x07"); err != nil {
		t.Fatalf("Write title: %v", err)
	}
	if term.Title() != "My Title" || len(titles) != 1 || titles[0] != "My Title" {
		t.Fatalf("title=%q events=%v", term.Title(), titles)
	}
	if err := term.Write("\x07"); err != nil {
		t.Fatalf("Write bell: %v", err)
	}
	if term.BellCount() != 1 || len(bells) != 1 || bells[0] != 1 {
		t.Fatalf("bell count=%d events=%v", term.BellCount(), bells)
	}
	if err := term.Write("\x1b]52;c;aGVsbG8=\x07"); err != nil {
		t.Fatalf("Write OSC52: %v", err)
	}
	if len(clipboards) != 1 || clipboards[0].text != "hello" || clipboards[0].mask != 1 {
		t.Fatalf("clipboard events = %+v", clipboards)
	}
	if err := term.Write("\x1b]11;rgb:10/20/30\x07"); err != nil {
		t.Fatalf("Write OSC11: %v", err)
	}
	if term.Background() != RGB(0x10, 0x20, 0x30) {
		t.Fatalf("OSC11 background = %v", term.Background())
	}
	if err := term.Write("\x1b[?1h\x1b[?1000h\x1b[?1004h"); err != nil {
		t.Fatalf("Write modes: %v", err)
	}
	if !term.ApplicationCursor() || term.MouseMode() != 1 || !term.FocusReporting() {
		t.Fatalf("modes cursor=%v mouse=%d focus=%v",
			term.ApplicationCursor(), term.MouseMode(), term.FocusReporting())
	}
	if err := term.Write("\x1b[?1l\x1b[?1000l\x1b[?1004l"); err != nil {
		t.Fatalf("Write modes off: %v", err)
	}

	// Search events fire for search, next/previous and clear.
	if err := term.Write("\x1b[2J\x1b[Halpha alpha"); err != nil {
		t.Fatalf("Write search text: %v", err)
	}
	if _, err := term.Search("alpha", 0); err != nil {
		t.Fatalf("Search: %v", err)
	}
	if len(searches) != 1 || searches[0] != 0 {
		t.Fatalf("search events = %v", searches)
	}
	if err := term.SearchNext(); err != nil {
		t.Fatalf("SearchNext: %v", err)
	}
	if len(searches) != 2 || searches[1] != 1 {
		t.Fatalf("search events after next = %v", searches)
	}
	if err := term.ClearSearch(); err != nil {
		t.Fatalf("ClearSearch: %v", err)
	}
	if len(searches) != 3 || searches[2] != -1 {
		t.Fatalf("search events after clear = %v", searches)
	}

	// Scrollback, scroll events and alternate screen.
	if err := term.Write("\x1b[2J\x1b[Hone\r\ntwo\r\nthree\r\nfour\r\nfive"); err != nil {
		t.Fatalf("Write scrollback: %v", err)
	}
	if term.ScrollbackRows() != 1 || term.BufferRows() != 5 {
		t.Fatalf("scrollback=%d buffer=%d", term.ScrollbackRows(), term.BufferRows())
	}
	if got, err := term.RowText(0); err != nil || got != "one" {
		t.Fatalf("RowText(0) = %q err=%v", got, err)
	}
	if got, err := term.RowText(4); err != nil || got != "five" {
		t.Fatalf("RowText(4) = %q err=%v", got, err)
	}
	var scrolls []float64
	scrollSub, err := term.OnScroll(func(v float64) { scrolls = append(scrolls, v) })
	if err != nil {
		t.Fatalf("OnScroll: %v", err)
	}
	defer scrollSub.Close()
	if err := term.ScrollToOffset(1); err != nil || term.ScrollOffset() != 1 {
		t.Fatalf("ScrollToOffset: err=%v offset=%d", err, term.ScrollOffset())
	}
	if len(scrolls) != 1 || scrolls[0] != 1 {
		t.Fatalf("scroll events = %v", scrolls)
	}
	if err := term.ScrollLines(-1); err != nil || term.ScrollOffset() != 0 {
		t.Fatalf("ScrollLines: err=%v offset=%d", err, term.ScrollOffset())
	}
	if err := term.ScrollToOffset(99); err != nil || term.ScrollOffset() != 1 {
		t.Fatalf("ScrollToOffset clamp: err=%v offset=%d", err, term.ScrollOffset())
	}
	if err := term.ScrollToBottom(); err != nil || term.ScrollOffset() != 0 {
		t.Fatalf("ScrollToBottom: err=%v offset=%d", err, term.ScrollOffset())
	}
	if err := term.ClearScrollback(); err != nil {
		t.Fatalf("ClearScrollback: %v", err)
	}
	if term.ScrollbackRows() != 0 || term.BufferRows() != 4 {
		t.Fatalf("after ClearScrollback scrollback=%d buffer=%d", term.ScrollbackRows(), term.BufferRows())
	}
	if err := term.Write("\x1b[?1049h"); err != nil || !term.AlternateScreen() {
		t.Fatalf("alt screen on: err=%v value=%v", err, term.AlternateScreen())
	}
	if term.BufferRows() != 4 {
		t.Fatalf("alt screen buffer rows = %d", term.BufferRows())
	}
	if err := term.Write("\x1b[2J\x1b[HALT"); err != nil {
		t.Fatalf("Write alt: %v", err)
	}
	if got, err := term.RowText(0); err != nil || got != "ALT" {
		t.Fatalf("alt RowText(0) = %q err=%v", got, err)
	}
	if err := term.Write("\x1b[?1049l"); err != nil || term.AlternateScreen() {
		t.Fatalf("alt screen off: err=%v value=%v", err, term.AlternateScreen())
	}

	// Reset clears screen state, selection, search, scrollback and title.
	if err := term.SetSelection(0, 0, 0, 3); err != nil {
		t.Fatalf("SetSelection before reset: %v", err)
	}
	_, _ = term.Search("ALT", 0)
	if err := term.Reset(); err != nil {
		t.Fatalf("Reset: %v", err)
	}
	if term.Title() != "" || term.ScrollbackRows() != 0 || term.ScrollOffset() != 0 ||
		term.SearchMatchCount() != 0 || term.ActiveSearchMatch() != -1 || term.AlternateScreen() {
		t.Fatalf("state after Reset title=%q scrollback=%d offset=%d search=%d active=%d alt=%v",
			term.Title(), term.ScrollbackRows(), term.ScrollOffset(), term.SearchMatchCount(),
			term.ActiveSearchMatch(), term.AlternateScreen())
	}
	if sel, err := term.Selection(); err != nil || sel.Flags&TermSelectionActive != 0 {
		t.Fatalf("selection after Reset = %+v err=%v", sel, err)
	}
	if err := term.RefreshA11y(); err != nil {
		t.Fatalf("RefreshA11y: %v", err)
	}

	// Resize event.
	resizes := make([][2]int, 0, 2)
	resizeSub, err := term.OnTermResize(func(cols, rows int) {
		resizes = append(resizes, [2]int{cols, rows})
	})
	if err != nil {
		t.Fatalf("OnTermResize: %v", err)
	}
	defer resizeSub.Close()
	if err := term.Resize(24, 5); err != nil {
		t.Fatalf("Resize: %v", err)
	}
	if len(resizes) != 1 || resizes[0] != [2]int{24, 5} {
		t.Fatalf("resize events = %v", resizes)
	}

	// Closing a subscription stops delivery.
	if err := outSub.Close(); err != nil {
		t.Fatalf("outSub.Close: %v", err)
	}
	before := len(outputs)
	if err := term.SendText("after"); err != nil {
		t.Fatalf("SendText after close: %v", err)
	}
	if len(outputs) != before {
		t.Fatalf("output events after Close = %v", outputs)
	}
	_, _ = term.TakeOutput()
}

func TestTermLocalExplicitState(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	termA := newTestTerm(t, root, 20, 4)
	termB := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	colors := []struct {
		name string
		set  func(*Element, Color) error
		get  func(*Element) Color
	}{
		{"background", (*Element).SetBackground, (*Element).Background},
		{"foreground", (*Element).SetForeground, (*Element).Foreground},
		{"cursor", (*Element).SetCursorColor, (*Element).CursorColor},
		{"cursor_text", (*Element).SetCursorTextColor, (*Element).CursorTextColor},
		{"selection", (*Element).SetSelectionColor, (*Element).SelectionColor},
		{"search", (*Element).SetSearchColor, (*Element).SearchColor},
		{"link", (*Element).SetLinkColor, (*Element).LinkColor},
		{"link_hover", (*Element).SetLinkHoverColor, (*Element).LinkHoverColor},
		{"link_hover_bg", (*Element).SetLinkHoverBackground, (*Element).LinkHoverBackground},
		{"scrollbar", (*Element).SetScrollbarThumbColor, (*Element).ScrollbarThumbColor},
	}
	defA := make([]Color, len(colors))
	defB := make([]Color, len(colors))
	for i, tc := range colors {
		defA[i] = tc.get(termA)
		defB[i] = tc.get(termB)
		if defA[i] != defB[i] {
			t.Fatalf("%s default mismatch: %v vs %v", tc.name, defA[i], defB[i])
		}
	}
	custom := RGBA(1, 2, 3, 128)
	for i, tc := range colors {
		if err := tc.set(termA, custom); err != nil {
			t.Fatalf("set %s: %v", tc.name, err)
		}
		if got := tc.get(termA); got != custom {
			t.Fatalf("%s = %v, want %v", tc.name, got, custom)
		}
		if got := tc.get(termB); got != defB[i] {
			t.Fatalf("%s leaked from termA to termB: %v", tc.name, got)
		}
	}
	for i, tc := range colors {
		if got := tc.get(termB); got != defB[i] {
			t.Fatalf("%s on termB = %v, want default %v", tc.name, got, defB[i])
		}
	}

	if err := termA.SetPaletteColor(2, RGB(9, 8, 7)); err != nil {
		t.Fatalf("termA SetPaletteColor: %v", err)
	}
	if got, err := termB.PaletteColor(2); err != nil || got != RGB(0, 205, 0) {
		t.Fatalf("termB palette[2] = %v err=%v", got, err)
	}
	if err := termA.Write("\x1b]2;A title\x07"); err != nil {
		t.Fatalf("termA title: %v", err)
	}
	if termA.Title() != "A title" || termB.Title() != "" {
		t.Fatalf("titles A=%q B=%q", termA.Title(), termB.Title())
	}
	if err := termA.Write("alpha"); err != nil {
		t.Fatalf("termA write: %v", err)
	}
	if got, err := termB.RowText(0); err != nil || got != "" {
		t.Fatalf("termB row0 = %q err=%v", got, err)
	}

	// A second App starts with the native defaults even after termA explicitly
	// customized its own local colors; there is no package-global state.
	app2 := newHeadlessTestApp(t)
	window2 := newHeadlessTestWindow(t, app2)
	termC := newTestTerm(t, window2.Root(), 20, 4)
	if got := termC.Background(); got != defA[0] {
		t.Fatalf("termC background = %v, want default %v", got, defA[0])
	}
	if got, err := termC.PaletteColor(2); err != nil || got != RGB(0, 205, 0) {
		t.Fatalf("termC palette[2] = %v err=%v", got, err)
	}
	if termC.Title() != "" || termA.Title() != "A title" {
		t.Fatalf("unexpected title isolation A=%q C=%q", termA.Title(), termC.Title())
	}
}

func TestTermInvalidAndStaleHandles(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	term := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// Invalid native arguments return structured statuses.
	if err := term.Resize(0, 0); err == nil {
		t.Fatal("Resize(0,0) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetCellSize(-1, 16); err == nil {
		t.Fatal("SetCellSize(-1,16) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetFontSize(0); err == nil {
		t.Fatal("SetFontSize(0) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetScrollbackLimit(-1); err == nil {
		t.Fatal("SetScrollbackLimit(-1) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.ScrollToOffset(-1); err == nil {
		t.Fatal("ScrollToOffset(-1) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetSelectionMode(2); err == nil {
		t.Fatal("SetSelectionMode(2) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.SetFont(Font(0xFFFF)); err == nil {
		t.Fatal("SetFont(invalid) expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.Search("x", -1); err == nil {
		t.Fatal("Search flags -1 expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := term.CopySelection(); err == nil {
		t.Fatal("CopySelection with no selection expected error")
	} else {
		requireStatus(t, err, StatusInvalidState)
	}

	// Nil receivers return structured invalid-handle errors or zero values.
	var nilTerm *Element
	if err := nilTerm.Write("x"); err == nil {
		t.Fatal("nil Write expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := nilTerm.Resize(10, 4); err == nil {
		t.Fatal("nil Resize expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.Search("x", 0); err == nil {
		t.Fatal("nil Search expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.CellAt(0, 0); err == nil {
		t.Fatal("nil CellAt expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.RowText(0); err == nil {
		t.Fatal("nil RowText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.TermMetrics(); err == nil {
		t.Fatal("nil TermMetrics expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.Selection(); err == nil {
		t.Fatal("nil Selection expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.SelectedText(); err == nil {
		t.Fatal("nil SelectedText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.SearchMatches(); err == nil {
		t.Fatal("nil SearchMatches expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.Links(); err == nil {
		t.Fatal("nil Links expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, _, err := nilTerm.LinkAt(0, 0); err == nil {
		t.Fatal("nil LinkAt expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.AccessibilityLines(); err == nil {
		t.Fatal("nil AccessibilityLines expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.AccessibilityCells(); err == nil {
		t.Fatal("nil AccessibilityCells expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.PaletteColor(0); err == nil {
		t.Fatal("nil PaletteColor expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.TakeOutput(); err == nil {
		t.Fatal("nil TakeOutput expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilTerm.OnTermOutput(func(string) {}); err == nil {
		t.Fatal("nil OnTermOutput expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	// Destroyed handles fail with StatusInvalidHandle.
	if err := term.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if term.Valid() {
		t.Fatal("destroyed term should not be valid")
	}
	if err := term.Write("x"); err == nil {
		t.Fatal("stale Write expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.SendText("x"); err == nil {
		t.Fatal("stale SendText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.Paste("x"); err == nil {
		t.Fatal("stale Paste expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.Resize(10, 4); err == nil {
		t.Fatal("stale Resize expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.ScrollToOffset(0); err == nil {
		t.Fatal("stale ScrollToOffset expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := term.SetBackground(RGB(1, 2, 3)); err == nil {
		t.Fatal("stale SetBackground expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.Search("x", 0); err == nil {
		t.Fatal("stale Search expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.CellAt(0, 0); err == nil {
		t.Fatal("stale CellAt expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.RowText(0); err == nil {
		t.Fatal("stale RowText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.TermMetrics(); err == nil {
		t.Fatal("stale TermMetrics expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.Selection(); err == nil {
		t.Fatal("stale Selection expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.SelectedText(); err == nil {
		t.Fatal("stale SelectedText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.SearchMatches(); err == nil {
		t.Fatal("stale SearchMatches expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.Links(); err == nil {
		t.Fatal("stale Links expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, _, err := term.LinkAt(0, 0); err == nil {
		t.Fatal("stale LinkAt expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.AccessibilityLines(); err == nil {
		t.Fatal("stale AccessibilityLines expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.AccessibilityCells(); err == nil {
		t.Fatal("stale AccessibilityCells expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.PaletteColor(0); err == nil {
		t.Fatal("stale PaletteColor expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.TakeOutput(); err == nil {
		t.Fatal("stale TakeOutput expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term.OnTermOutput(func(string) {}); err == nil {
		t.Fatal("stale OnTermOutput expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	// Property getters return zero values on stale wrappers.
	if term.Cols() != 0 || term.Rows() != 0 || term.Title() != "" || term.Background() != (Color{}) {
		t.Fatalf("stale getters returned values: cols=%d rows=%d title=%q bg=%v",
			term.Cols(), term.Rows(), term.Title(), term.Background())
	}

	// Closed window invalidates live wrappers.
	term2 := newTestTerm(t, root, 20, 4)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit 2: %v", err)
	}
	if err := window.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := term2.Write("x"); err == nil {
		t.Fatal("closed-window Write expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := term2.RowText(0); err == nil {
		t.Fatal("closed-window RowText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}
