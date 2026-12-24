// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"strconv"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	tableTestTypeList uint32 = 12
	tableTestTypeRow  uint32 = 23
)

func clickAt(t *testing.T, window *wenyi.Window, x, y float32) {
	t.Helper()
	if err := window.InjectPointer(wenyi.PointerMove, x, y, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerDown, x, y, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerUp, x, y, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
}

func TestTableConstructorsRecipesLayoutAndRows(t *testing.T) {
	_, window, root := newTestWindow(t)

	p := PlainPalette()
	p.Background = wenyi.RGB(250, 250, 250)
	p.Surface = wenyi.RGB(228, 233, 238)
	p.Text = wenyi.RGB(20, 25, 30)
	p.Border = wenyi.RGB(180, 185, 190)
	headerNoteStyle := wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(70, 80, 90))
	columns := []TableColumn{
		{Title: "Name", Width: 120, Align: wenyi.TextAlignLeft},
		{Title: "Qty", Width: 60, Align: wenyi.TextAlignRight},
		{Title: "Note", Width: 0, Align: wenyi.TextAlignCenter, TextStyle: headerNoteStyle},
	}
	rows := []TableRow{
		{Cells: []string{"Alpha", "2", "ok"}},
		{Cells: []string{"Beta", "7", ""}},
		{Cells: []string{"Gamma", "9", "disabled"}, Disabled: true, A11yName: "Gamma disabled row"},
	}
	recipe := Recipe{
		Base: wenyi.NewStyle().
			Position(wenyi.PositionAbsolute).
			Left(20).
			Top(20).
			Width(320).
			Background(p.Background),
		Text: wenyi.NewTextStyle().Size(13).Color(p.Text).Wrap(false),
	}
	table, err := NewTable(root, TableOptions{
		Columns:   columns,
		Rows:      rows,
		RowHeight: 28,
		Height:    84,
		Recipe:    &recipe,
		BaseOptions: BaseOptions{
			Palette:   &p,
			DebugName: "orders-table",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGroup,
				Name:        "Orders table",
				Description: "Order summary rows",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewTable: %v", err)
	}
	if table == nil || table.Root == nil || table.Header == nil || table.Body == nil {
		t.Fatalf("NewTable returned incomplete parts: %+v", table)
	}
	requireAlive(t, table.Root, testTypeColumn, root, "NewTable root")
	requireAlive(t, table.Header, tableTestTypeRow, table.Root, "NewTable header")
	requireAlive(t, table.Body, tableTestTypeList, table.Root, "NewTable body")
	if table.Root.DebugName() != "orders-table" {
		t.Fatalf("table root DebugName = %q", table.Root.DebugName())
	}
	rootA11y, err := table.Root.A11y()
	if err != nil || rootA11y.Role != wenyi.A11yRoleGroup || rootA11y.Name != "Orders table" ||
		rootA11y.Description != "Order summary rows" {
		t.Fatalf("table root a11y = %+v err=%v", rootA11y, err)
	}
	if table.Body.RowStateStyles() {
		t.Fatal("table body RowStateStyles unexpectedly enabled with no row recipes")
	}
	if table.Body.ItemCount() != int64(len(rows)) {
		t.Fatalf("initial ItemCount = %d, want %d", table.Body.ItemCount(), len(rows))
	}
	if info, err := table.Body.GetDataProvider(); err != nil || !info.Installed ||
		info.Count == 0 || info.Item == 0 || info.RowBuilder == 0 {
		t.Fatalf("table provider info = %+v err=%v", info, err)
	}
	for index, want := range []string{"Alpha\t2\tok", "Beta\t7\t", "Gamma\t9\tdisabled"} {
		got, err := table.Body.ItemText(int64(index))
		if err != nil || got != want {
			t.Fatalf("ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}

	headerCells, err := table.Header.Children()
	if err != nil || len(headerCells) != len(columns) {
		t.Fatalf("header cell children = %d err=%v, want %d", len(headerCells), err, len(columns))
	}
	for index, cell := range headerCells {
		requireAlive(t, cell, testTypeText, table.Header, "header cell")
		if cell.Text() != columns[index].Title {
			t.Fatalf("header cell %d text = %q, want %q", index, cell.Text(), columns[index].Title)
		}
		cellA11y, err := cell.A11y()
		if err != nil || cellA11y.Role != wenyi.A11yRoleLabel || cellA11y.Name != columns[index].Title {
			t.Fatalf("header cell %d a11y = %+v err=%v", index, cellA11y, err)
		}
	}
	if headerCells[1].TextStyle() != recipe.Text.Align(wenyi.TextAlignRight) {
		t.Fatalf("header Qty TextStyle = %+v, want right-aligned recipe text", headerCells[1].TextStyle())
	}
	if headerCells[2].TextStyle() != headerNoteStyle.Align(wenyi.TextAlignCenter) {
		t.Fatalf("header Note TextStyle = %+v, want explicit column style centered", headerCells[2].TextStyle())
	}
	bodyA11y, err := table.Body.A11y()
	if err != nil || bodyA11y.Role != wenyi.A11yRoleList {
		t.Fatalf("table body a11y = %+v err=%v", bodyA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit table: %v", err)
	}
	rootComputed, err := table.Root.ComputedStyle()
	if err != nil {
		t.Fatalf("table root computed style: %v", err)
	}
	if rootComputed.Display != wenyi.DisplayColumn || rootComputed.Background != p.Background {
		t.Fatalf("table root computed style display/background = %v/%v", rootComputed.Display, rootComputed.Background)
	}
	rootRect, err := table.Root.Layout()
	if err != nil {
		t.Fatalf("table root layout: %v", err)
	}
	headerRect, err := table.Header.Layout()
	if err != nil {
		t.Fatalf("table header layout: %v", err)
	}
	bodyRect, err := table.Body.Layout()
	if err != nil {
		t.Fatalf("table body layout: %v", err)
	}
	requireNear(t, rootRect.X, 20, "table root X")
	requireNear(t, rootRect.Y, 20, "table root Y")
	requireNear(t, rootRect.W, 320, "table root width")
	requireNear(t, rootRect.H, 112, "table root height")
	requireNear(t, headerRect.X, 20, "header X")
	requireNear(t, headerRect.Y, 20, "header Y")
	requireNear(t, headerRect.W, 320, "header width")
	requireNear(t, headerRect.H, 28, "header height")
	requireNear(t, bodyRect.X, 20, "body X")
	requireNear(t, bodyRect.Y, 48, "body Y")
	requireNear(t, bodyRect.W, 320, "body width")
	requireNear(t, bodyRect.H, 84, "body height")
	headerComputed, err := table.Header.ComputedStyle()
	if err != nil {
		t.Fatalf("header computed style: %v", err)
	}
	if headerComputed.Background != p.Surface || headerComputed.Padding != [4]float32{0, 8, 0, 8} {
		t.Fatalf("header computed background/padding = %v/%v", headerComputed.Background, headerComputed.Padding)
	}
	cell0Rect, err := headerCells[0].Layout()
	if err != nil {
		t.Fatalf("first header cell layout: %v", err)
	}
	cell1Rect, err := headerCells[1].Layout()
	if err != nil {
		t.Fatalf("second header cell layout: %v", err)
	}
	cell2Rect, err := headerCells[2].Layout()
	if err != nil {
		t.Fatalf("third header cell layout: %v", err)
	}
	requireNear(t, cell0Rect.W, 120, "first column width")
	requireNear(t, cell1Rect.W, 60, "second column width")
	requireNear(t, cell2Rect.W, 124, "flexible third column width")
	requireNear(t, cell0Rect.X, 28, "first column content X")
	requireNear(t, cell2Rect.X+cell2Rect.W, 332, "last flexible column right edge")

	rowHandle, err := table.Body.ItemHandle(0)
	if err != nil || rowHandle == 0 {
		t.Fatalf("ItemHandle(0) = %#x err=%v", rowHandle, err)
	}
	rowElement, err := window.Wrap(rowHandle)
	if err != nil {
		t.Fatalf("Wrap row 0: %v", err)
	}
	rowA11y, err := rowElement.A11y()
	if err != nil || rowA11y.Role != wenyi.A11yRoleListItem || rowA11y.Name != "Alpha 2 ok" {
		t.Fatalf("row 0 a11y = %+v err=%v", rowA11y, err)
	}
	rowCells, err := rowElement.Children()
	if err != nil || len(rowCells) != len(columns) {
		t.Fatalf("row 0 children = %d err=%v, want %d", len(rowCells), err, len(columns))
	}
	for index, want := range rows[0].Cells {
		if rowCells[index].Text() != want {
			t.Fatalf("row 0 cell %d = %q, want %q", index, rowCells[index].Text(), want)
		}
	}
	disabledHandle, err := table.Body.ItemHandle(2)
	if err != nil || disabledHandle == 0 {
		t.Fatalf("ItemHandle(2) = %#x err=%v", disabledHandle, err)
	}
	disabledRow, err := window.Wrap(disabledHandle)
	if err != nil {
		t.Fatalf("Wrap row 2: %v", err)
	}
	disabledA11y, err := disabledRow.A11y()
	if err != nil || disabledA11y.Role != wenyi.A11yRoleListItem || disabledA11y.Name != "Gamma disabled row" {
		t.Fatalf("disabled row a11y = %+v err=%v", disabledA11y, err)
	}
}

func TestTableRowStylesAndRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)

	p := PlainPalette()
	p.Background = wenyi.RGB(245, 245, 245)
	p.Surface = wenyi.RGB(200, 210, 220)
	p.Text = wenyi.RGB(20, 25, 30)
	p.Border = wenyi.RGB(170, 175, 180)
	headerBackground := wenyi.RGB(36, 98, 160)
	rowBackground := wenyi.RGB(30, 40, 50)
	disabledBackground := wenyi.RGB(120, 60, 60)
	hoverBackground := wenyi.RGB(190, 35, 35)
	selectedBackground := wenyi.RGB(35, 150, 70)
	cellBackground := wenyi.RGB(12, 190, 210)

	columns := []TableColumn{
		{
			Title: "Code", Width: 100,
			Style: wenyi.NewStyle().Width(100).Height(24).Background(cellBackground).FlexShrink(0),
		},
		{Title: "Value", Width: 0},
	}
	rows := []TableRow{
		{Cells: []string{"A1", "Ready"}},
		{Cells: []string{"B2", "Disabled"}, Disabled: true},
		{Cells: []string{"C3", "Selected"}},
	}
	headerStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		WidthPercent(100).
		Height(28).
		PaddingHV(0, 8).
		Background(headerBackground)
	table, err := NewTable(root, TableOptions{
		Columns:     columns,
		Rows:        rows,
		RowHeight:   30,
		Height:      90,
		HeaderStyle: headerStyle,
		RowStyle:    wenyi.NewStyle().Background(rowBackground),
		RowStates: StateStyles{
			Hover:    wenyi.NewStyle().Background(hoverBackground),
			Selected: wenyi.NewStyle().Background(selectedBackground),
			Disabled: wenyi.NewStyle().Background(disabledBackground),
		},
		BaseOptions: BaseOptions{
			Palette: &p,
			Recipe: &Recipe{
				Base: wenyi.NewStyle().
					Position(wenyi.PositionAbsolute).
					Left(20).
					Top(20).
					Width(320).
					Background(p.Background),
				Text: wenyi.NewTextStyle().Size(13).Color(p.Text).Wrap(false),
			},
		},
	})
	if err != nil {
		t.Fatalf("styled NewTable: %v", err)
	}
	if !table.Body.RowStateStyles() {
		t.Fatal("table body RowStateStyles = false with row recipes installed")
	}
	for _, state := range []wenyi.State{
		wenyi.StateNormal, wenyi.StateHover, wenyi.StateSelected, wenyi.StateDisabled,
	} {
		requireStateStyleInstalled(t, table.Body, state, true)
	}
	for _, state := range []wenyi.State{
		wenyi.StatePressed, wenyi.StateFocus, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, table.Body, state, false)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit styled table: %v", err)
	}
	bodyRect, err := table.Body.Layout()
	if err != nil {
		t.Fatalf("styled body layout: %v", err)
	}
	headerRect, err := table.Header.Layout()
	if err != nil {
		t.Fatalf("styled header layout: %v", err)
	}
	headerPixel := capturePixel(t, window, int(headerRect.X)+4, int(headerRect.Y)+4)
	requireColorNear(t, headerPixel, headerBackground, 1, "table header background pixel")
	row0Y := int(bodyRect.Y) + 15
	row0Pixel := capturePixel(t, window, int(bodyRect.X)+int(bodyRect.W)-4, row0Y)
	requireColorNear(t, row0Pixel, rowBackground, 1, "table row 0 background pixel")
	cellPixel := capturePixel(t, window, int(bodyRect.X)+90, row0Y)
	requireColorNear(t, cellPixel, cellBackground, 1, "table cell background pixel")

	// Text pixels must be rendered over the first row background.
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage table: %v", err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			t.Errorf("CapturedImage.Close: %v", err)
		}
	}()
	pixels, width, height, stride := img.Data()
	textPixels := 0
	for y := int(bodyRect.Y) + 3; y < int(bodyRect.Y)+27 && y < height; y++ {
		for x := int(bodyRect.X) + 105; x < int(bodyRect.X)+260 && x < width; x++ {
			offset := y*stride + x*4
			if pixels[offset+0] != rowBackground.R || pixels[offset+1] != rowBackground.G ||
				pixels[offset+2] != rowBackground.B {
				textPixels++
			}
		}
	}
	if textPixels == 0 {
		t.Fatal("table row text did not render any differing pixels")
	}

	rowHandle, err := table.Body.ItemHandle(1)
	if err != nil {
		t.Fatalf("ItemHandle(1): %v", err)
	}
	row1, err := window.Wrap(rowHandle)
	if err != nil {
		t.Fatalf("Wrap row 1: %v", err)
	}
	row1Style, err := row1.ComputedStyle()
	if err != nil || row1Style.Background != disabledBackground {
		t.Fatalf("disabled row background = %v err=%v, want %v", row1Style.Background, err, disabledBackground)
	}
	if err := window.InjectPointer(wenyi.PointerMove, bodyRect.X+bodyRect.W-6, float32(row0Y), 0); err != nil {
		t.Fatalf("hover row 0: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit hover table: %v", err)
	}
	row0, err := window.Wrap(mustItemHandle(t, table.Body, 0))
	if err != nil {
		t.Fatalf("Wrap row 0: %v", err)
	}
	row0Style, err := row0.ComputedStyle()
	if err != nil || row0Style.Background != hoverBackground {
		t.Fatalf("hover row background = %v err=%v, want %v", row0Style.Background, err, hoverBackground)
	}
	if err := window.InjectPointer(wenyi.PointerMove, 10, 10, 0); err != nil {
		t.Fatalf("leave row 0: %v", err)
	}
	if err := table.Body.Select(2); err != nil {
		t.Fatalf("Body.Select(2): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit selected table: %v", err)
	}
	row2, err := window.Wrap(mustItemHandle(t, table.Body, 2))
	if err != nil {
		t.Fatalf("Wrap row 2: %v", err)
	}
	row2Style, err := row2.ComputedStyle()
	if err != nil || row2Style.Background != selectedBackground {
		t.Fatalf("selected row background = %v err=%v, want %v", row2Style.Background, err, selectedBackground)
	}
	row1After, err := window.Wrap(mustItemHandle(t, table.Body, 1))
	if err != nil {
		t.Fatalf("Wrap disabled row again: %v", err)
	}
	row1AfterStyle, err := row1After.ComputedStyle()
	if err != nil || row1AfterStyle.Background != disabledBackground {
		t.Fatalf("disabled row after selection = %v err=%v", row1AfterStyle.Background, err)
	}
}

func mustItemHandle(t *testing.T, list *wenyi.Element, index int64) uint64 {
	t.Helper()
	handle, err := list.ItemHandle(index)
	if err != nil || handle == 0 {
		t.Fatalf("ItemHandle(%d) = %#x err=%v", index, handle, err)
	}
	return handle
}

func TestTableSetRowsProviderAndActivation(t *testing.T) {
	_, window, root := newTestWindow(t)
	p := PlainPalette()
	columns := []TableColumn{
		{Title: "Key", Width: 80},
		{Title: "Label", Width: 160},
	}
	table, err := NewTable(root, TableOptions{
		Columns:   columns,
		Rows:      []TableRow{{Cells: []string{"a", "One"}}, {Cells: []string{"b", "Two"}}},
		RowHeight: 24,
		Height:    72,
		BaseOptions: BaseOptions{
			Palette: &p,
			Recipe: &Recipe{
				Base: wenyi.NewStyle().Position(wenyi.PositionAbsolute).Width(280),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewTable: %v", err)
	}

	activated := make([]int, 0, 4)
	sub, err := table.OnRowActivated(func(index int) { activated = append(activated, index) })
	if err != nil {
		t.Fatalf("OnRowActivated: %v", err)
	}
	requireStatus(t, func() error {
		_, err := table.OnRowActivated(nil)
		return err
	}(), wenyi.StatusInvalidArgument)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit initial table: %v", err)
	}
	rect0, err := table.Body.ItemRect(0)
	if err != nil {
		t.Fatalf("ItemRect(0): %v", err)
	}
	clickAt(t, window, rect0.X+rect0.W/2, rect0.Y+rect0.H/2)
	if len(activated) != 1 || activated[0] != 0 {
		t.Fatalf("pointer row activation = %v, want [0]", activated)
	}
	if table.Body.SelectedIndex() != 0 {
		t.Fatalf("SelectedIndex after row click = %d, want 0", table.Body.SelectedIndex())
	}
	if err := table.Body.Select(1); err != nil {
		t.Fatalf("Body.Select(1): %v", err)
	}
	if len(activated) != 2 || activated[1] != 1 {
		t.Fatalf("programmatic row activation = %v, want second index 1", activated)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("OnRowActivated sub.Close: %v", err)
	}
	if err := table.Body.Select(0); err != nil {
		t.Fatalf("Body.Select(0): %v", err)
	}
	if len(activated) != 2 {
		t.Fatalf("closed activation subscription fired: %v", activated)
	}
	sub2, err := table.OnRowActivated(func(index int) { activated = append(activated, index+10) })
	if err != nil {
		t.Fatalf("second OnRowActivated: %v", err)
	}
	defer sub2.Close()

	// SetRows validates and copies rows atomically.
	if err := table.SetRows([]TableRow{{Cells: []string{"missing"}}}); err == nil {
		t.Fatal("SetRows with missing cell expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := table.SetRows([]TableRow{{Cells: []string{"bad\x00", "Value"}}}); err == nil {
		t.Fatal("SetRows with NUL cell expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if table.Body.ItemCount() != 2 {
		t.Fatalf("ItemCount after invalid SetRows = %d, want 2", table.Body.ItemCount())
	}
	updated := []TableRow{
		{Cells: []string{"x", "Xray"}},
		{Cells: []string{"y", "Yankee"}, Disabled: true},
		{Cells: []string{"z", "Zulu"}},
	}
	if err := table.SetRows(updated); err != nil {
		t.Fatalf("SetRows valid: %v", err)
	}
	updated[0].Cells[1] = "mutated-after-set"
	if table.Body.ItemCount() != 3 {
		t.Fatalf("ItemCount after valid SetRows = %d, want 3", table.Body.ItemCount())
	}
	if text, err := table.Body.ItemText(0); err != nil || text != "x\tXray" {
		t.Fatalf("ItemText(0) after SetRows = %q err=%v, want copied x\\tXray", text, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit updated rows: %v", err)
	}
	// Disabled row clicks do not activate the List or call the helper.
	disabledRect, err := table.Body.ItemRect(1)
	if err != nil {
		t.Fatalf("ItemRect(1): %v", err)
	}
	activatedBeforeDisabled := len(activated)
	clickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2)
	if len(activated) != activatedBeforeDisabled || table.Body.SelectedIndex() != 0 {
		t.Fatalf("disabled row click activated=%v (before=%d) selected=%d, want unchanged/0",
			activated, activatedBeforeDisabled, table.Body.SelectedIndex())
	}

	// SetProvider delegates custom rich rows and RowBuilder to the caller, with
	// native lazy materialization and recycling on scroll.
	customCalls := make([]int, 0, 8)
	provider := wenyi.DataProvider{
		Count: func() int { return 4 },
		RowBuilder: func(index int, host *wenyi.Element) {
			customCalls = append(customCalls, index)
			if _, err := wenyi.NewTextE(host, "Custom "+strconv.Itoa(index),
				wenyi.NewStyle().Width(200), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(10, 20, 30))); err != nil {
				return
			}
		},
	}
	if err := table.SetProvider(provider); err != nil {
		t.Fatalf("SetProvider: %v", err)
	}
	if table.Body.ItemCount() != 4 {
		t.Fatalf("custom provider ItemCount = %d, want 4", table.Body.ItemCount())
	}
	if info, err := table.Body.GetDataProvider(); err != nil || !info.Installed || info.RowBuilder == 0 {
		t.Fatalf("custom provider info = %+v err=%v", info, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit custom provider: %v", err)
	}
	if len(customCalls) == 0 {
		t.Fatal("custom RowBuilder was not invoked by native materialization")
	}
	row0, err := window.Wrap(mustItemHandle(t, table.Body, 0))
	if err != nil {
		t.Fatalf("Wrap custom row 0: %v", err)
	}
	row0Children, err := row0.Children()
	if err != nil || len(row0Children) != 1 || row0Children[0].Text() != "Custom 0" {
		t.Fatalf("custom row 0 children = %v err=%v", row0Children, err)
	}
	beforeScrollCalls := len(customCalls)
	if err := table.Body.SetOffset(48); err != nil {
		t.Fatalf("custom provider SetOffset: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit scrolled custom provider: %v", err)
	}
	if len(customCalls) <= beforeScrollCalls {
		t.Fatalf("custom RowBuilder calls after scroll = %v (before %d)", customCalls, beforeScrollCalls)
	}
	scrolledSeen := map[int]bool{}
	for _, index := range customCalls[beforeScrollCalls:] {
		scrolledSeen[index] = true
	}
	if !scrolledSeen[2] || !scrolledSeen[3] {
		t.Fatalf("custom RowBuilder scroll calls = %v, want rows 2 and 3", customCalls[beforeScrollCalls:])
	}
	if err := table.SetRows([]TableRow{{Cells: []string{"again", "Again"}}}); err != nil {
		t.Fatalf("SetRows after custom provider: %v", err)
	}
	if table.Body.ItemCount() != 1 {
		t.Fatalf("ItemCount after switching back from provider = %d, want 1", table.Body.ItemCount())
	}
	if text, err := table.Body.ItemText(0); err != nil || text != "again\tAgain" {
		t.Fatalf("ItemText(0) after provider switch back = %q err=%v", text, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit switched back rows: %v", err)
	}
	againRow, err := window.Wrap(mustItemHandle(t, table.Body, 0))
	if err != nil {
		t.Fatalf("Wrap table row after provider switch: %v", err)
	}
	againCells, err := againRow.Children()
	if err != nil || len(againCells) != 2 || againCells[0].Text() != "again" || againCells[1].Text() != "Again" {
		t.Fatalf("switched-back row cells = %v err=%v", againCells, err)
	}
	if err := table.SetProvider(wenyi.DataProvider{Count: func() int { return 1 }}); err == nil {
		t.Fatal("SetProvider Count-only expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if table.Body.ItemCount() != 1 {
		t.Fatalf("invalid SetProvider disturbed count: %d", table.Body.ItemCount())
	}

	// Independent tables keep independent sources and destroy cleanup.
	other, err := NewTable(root, TableOptions{
		Columns: columns,
		Rows:    []TableRow{{Cells: []string{"other", "Other"}}},
		Height:  48,
	})
	if err != nil {
		t.Fatalf("second NewTable: %v", err)
	}
	if err := table.SetRows(nil); err != nil {
		t.Fatalf("SetRows empty: %v", err)
	}
	if table.Body.ItemCount() != 0 || other.Body.ItemCount() != 1 {
		t.Fatalf("independent counts = table:%d other:%d, want 0/1", table.Body.ItemCount(), other.Body.ItemCount())
	}
	if !sub2.Active() {
		t.Fatal("OnRowActivated subscription should be active before table destruction")
	}
	if err := table.Root.Destroy(); err != nil {
		t.Fatalf("table Root.Destroy: %v", err)
	}
	if !sub2.Active() {
		t.Fatal("native target destruction must not clear Go subscription active state")
	}
	if err := sub2.Close(); err != nil {
		t.Fatalf("sub2.Close after table Destroy: %v", err)
	}
	if sub2.Active() {
		t.Fatal("sub2 should be released by Subscription.Close")
	}
	if err := table.SetRows([]TableRow{{Cells: []string{"x", "X"}}}); err == nil {
		t.Fatal("SetRows on destroyed table expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if err := table.SetProvider(provider); err == nil {
		t.Fatal("SetProvider on destroyed table expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := table.OnRowActivated(func(int) {}); err == nil {
		t.Fatal("OnRowActivated on destroyed table expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if other.Body.ItemCount() != 1 {
		t.Fatalf("destroying first table changed other table count: %d", other.Body.ItemCount())
	}
}

func TestTableValidationAndCleanup(t *testing.T) {
	_, window, root := newTestWindow(t)
	before := rootChildCount(t, root)

	if _, err := NewTable(nil, TableOptions{}); err == nil {
		t.Fatal("NewTable(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	staleParent, err := NewBox(root, BaseOptions{})
	if err != nil {
		t.Fatalf("stale parent NewBox: %v", err)
	}
	if err := staleParent.Destroy(); err != nil {
		t.Fatalf("destroy stale parent: %v", err)
	}
	if _, err := NewTable(staleParent, TableOptions{}); err == nil {
		t.Fatal("NewTable(stale parent) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	goodColumn := TableColumn{Title: "Name", Width: 100}
	badStyle := wenyi.NewStyle().Width(float32(math.NaN()))
	badTextStyle := wenyi.NewTextStyle().Size(float32(math.NaN()))
	invalidOptions := []struct {
		name string
		opts TableOptions
		want wenyi.Status
	}{
		{"no columns", TableOptions{}, wenyi.StatusInvalidArgument},
		{"column title NUL", TableOptions{Columns: []TableColumn{{Title: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"column title UTF8", TableOptions{Columns: []TableColumn{{Title: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"column width negative", TableOptions{Columns: []TableColumn{{Title: "x", Width: -1}}}, wenyi.StatusInvalidArgument},
		{"column width NaN", TableOptions{Columns: []TableColumn{{Title: "x", Width: float32(math.NaN())}}}, wenyi.StatusInvalidArgument},
		{"column width Inf", TableOptions{Columns: []TableColumn{{Title: "x", Width: float32(math.Inf(1))}}}, wenyi.StatusInvalidArgument},
		{"column align invalid", TableOptions{Columns: []TableColumn{{Title: "x", Align: wenyi.TextAlign(99)}}}, wenyi.StatusInvalidArgument},
		{"row height negative", TableOptions{Columns: []TableColumn{goodColumn}, RowHeight: -1}, wenyi.StatusInvalidArgument},
		{"row height NaN", TableOptions{Columns: []TableColumn{goodColumn}, RowHeight: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"height negative", TableOptions{Columns: []TableColumn{goodColumn}, Height: -1}, wenyi.StatusInvalidArgument},
		{"height Inf", TableOptions{Columns: []TableColumn{goodColumn}, Height: float32(math.Inf(1))}, wenyi.StatusInvalidArgument},
		{"row cell count", TableOptions{Columns: []TableColumn{goodColumn}, Rows: []TableRow{{Cells: []string{"a", "b"}}}}, wenyi.StatusInvalidArgument},
		{"row cell NUL", TableOptions{Columns: []TableColumn{goodColumn}, Rows: []TableRow{{Cells: []string{"bad\x00"}}}}, wenyi.StatusInvalidArgument},
		{"row cell UTF8", TableOptions{Columns: []TableColumn{goodColumn}, Rows: []TableRow{{Cells: []string{string([]byte{0xff})}}}}, wenyi.StatusInvalidArgument},
		{"row a11y NUL", TableOptions{Columns: []TableColumn{goodColumn}, Rows: []TableRow{{Cells: []string{"x"}, A11yName: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"base a11y role invalid", TableOptions{Columns: []TableColumn{goodColumn}, BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"base debug NUL", TableOptions{Columns: []TableColumn{goodColumn}, BaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"base a11y name UTF8", TableOptions{Columns: []TableColumn{goodColumn}, BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"column style invalid", TableOptions{Columns: []TableColumn{{Title: "x", Style: badStyle}}}, wenyi.StatusInvalidArgument},
		{"column text style invalid", TableOptions{Columns: []TableColumn{{Title: "x", TextStyle: badTextStyle}}}, wenyi.StatusInvalidArgument},
		{"recipe state style invalid", TableOptions{Columns: []TableColumn{goodColumn}, Recipe: &Recipe{States: StateStyles{Hover: badStyle}}}, wenyi.StatusInvalidArgument},
		{"row style invalid", TableOptions{Columns: []TableColumn{goodColumn}, RowStyle: badStyle}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidOptions {
		if _, err := NewTable(root, tc.opts); err == nil {
			t.Fatalf("NewTable %s expected error", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if after := rootChildCount(t, root); after != before {
			t.Fatalf("invalid NewTable %s leaked nodes: %d -> %d", tc.name, before, after)
		}
	}

	table, err := NewTable(root, TableOptions{
		Columns: []TableColumn{goodColumn},
		Rows:    []TableRow{{Cells: []string{"Initial"}}},
		Height:  56,
	})
	if err != nil {
		t.Fatalf("valid NewTable after invalid cases: %v", err)
	}
	if err := table.SetRows([]TableRow{{Cells: []string{"bad\x00"}}}); err == nil {
		t.Fatal("invalid SetRows expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if table.Body.ItemCount() != 1 {
		t.Fatalf("invalid SetRows changed count: %d", table.Body.ItemCount())
	}
	if err := table.SetProvider(wenyi.DataProvider{}); err == nil {
		t.Fatal("empty SetProvider expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit validation table: %v", err)
	}
	if err := table.Root.Destroy(); err != nil {
		t.Fatalf("validation table Destroy: %v", err)
	}
	var nilTable *Table
	if err := nilTable.SetRows(nil); err == nil {
		t.Fatal("nil Table.SetRows expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if err := nilTable.SetProvider(wenyi.DataProvider{}); err == nil {
		t.Fatal("nil Table.SetProvider expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := nilTable.OnRowActivated(func(int) {}); err == nil {
		t.Fatal("nil Table.OnRowActivated expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
