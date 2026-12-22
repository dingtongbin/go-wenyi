// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestSyncedComponentMirrorConstants(t *testing.T) {
	props := []struct {
		name string
		got  Property
		want uint32
		cabi uint32
	}{
		{"PropCompositionStart", PropCompositionStart, 0x0119, cabi.PropCompositionStart},
		{"PropCompositionEnd", PropCompositionEnd, 0x011A, cabi.PropCompositionEnd},
		{"PropMultiline", PropMultiline, 0x011B, cabi.PropMultiline},
		{"PropAcceptTab", PropAcceptTab, 0x011C, cabi.PropAcceptTab},
		{"PropMaterializedCount", PropMaterializedCount, 0x0215, cabi.PropMaterializedCount},
		{"PropFirstMaterialized", PropFirstMaterialized, 0x0216, cabi.PropFirstMaterialized},
		{"PropLastMaterialized", PropLastMaterialized, 0x0217, cabi.PropLastMaterialized},
		{"PropOrientation", PropOrientation, 0x0218, cabi.PropOrientation},
		{"PropRemainingMS", PropRemainingMS, 0x0219, cabi.PropRemainingMS},
		{"PropQueueCount", PropQueueCount, 0x021A, cabi.PropQueueCount},
		{"PropCanUndo", PropCanUndo, 0x030E, cabi.PropCanUndo},
		{"PropCanRedo", PropCanRedo, 0x030F, cabi.PropCanRedo},
		{"PropEditable", PropEditable, 0x0311, cabi.PropEditable},
		{"PropCaretRect", PropCaretRect, 0x0701, cabi.PropCaretRect},
		{"PropIMEArea", PropIMEArea, 0x0702, cabi.PropIMEArea},
		{"PropCompositionText", PropCompositionText, 0x0703, cabi.PropCompositionText},
		{"PropCandidateCount", PropCandidateCount, 0x0704, cabi.PropCandidateCount},
		{"PropIMEActive", PropIMEActive, 0x0706, cabi.PropIMEActive},
	}
	for _, tc := range props {
		if uint32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Errorf("%s = %#x/%#x, want %#x", tc.name, uint32(tc.got), tc.cabi, tc.want)
		}
	}

	queries := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"QueryTextCaretAt", cabi.QueryTextCaretAt, 0x0101},
		{"QueryTextOffsetAt", cabi.QueryTextOffsetAt, 0x0102},
		{"QueryCaretRect", cabi.QueryCaretRect, 0x0103},
		{"QuerySelectionRects", cabi.QuerySelectionRects, 0x0104},
		{"QueryLineCount", cabi.QueryLineCount, 0x0105},
		{"QueryLineMetrics", cabi.QueryLineMetrics, 0x0106},
		{"QueryTextMetrics", cabi.QueryTextMetrics, 0x0107},
	}
	for _, tc := range queries {
		if tc.got != tc.want {
			t.Errorf("%s = %#x, want %#x", tc.name, tc.got, tc.want)
		}
	}

	roles := []struct {
		name string
		got  A11yRole
		want int32
		cabi int32
	}{
		{"A11yRoleGroup", A11yRoleGroup, 14, cabi.A11yRoleGroup},
		{"A11yRoleTooltip", A11yRoleTooltip, 15, cabi.A11yRoleTooltip},
		{"A11yRoleStatus", A11yRoleStatus, 16, cabi.A11yRoleStatus},
		{"A11yRoleAlert", A11yRoleAlert, 17, cabi.A11yRoleAlert},
		{"A11yRoleMenu", A11yRoleMenu, 18, cabi.A11yRoleMenu},
		{"A11yRoleMenuItem", A11yRoleMenuItem, 19, cabi.A11yRoleMenuItem},
	}
	for _, tc := range roles {
		if int32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Errorf("%s = %d/%d, want %d", tc.name, int32(tc.got), tc.cabi, tc.want)
		}
	}

	records := []struct {
		name string
		size uint32
		min  uint32
		want uint32
	}{
		{"wy_scroll_metrics", cabi.SizeofScrollMetrics, cabi.ScrollMetricsMinSize, 80},
		{"wy_visible_range", cabi.SizeofVisibleRange, cabi.VisibleRangeMinSize, 40},
		{"wy_text_input_state", cabi.SizeofTextInputState, cabi.TextInputStateMinSize, 64},
		{"wy_line_metrics", cabi.SizeofLineMetrics, cabi.LineMetricsMinSize, 48},
	}
	for _, tc := range records {
		if tc.size != tc.want || tc.min != tc.want {
			t.Errorf("%s size/min = %d/%d, want %d/%d", tc.name, tc.size, tc.min, tc.want, tc.want)
		}
	}
}

func TestSyncedTextInputAndListProperties(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	input := NewTextArea(root, "hint", "abcd", NewStyle().Width(160).Height(48), TextStyle{})
	if input.Err() != nil {
		t.Fatalf("NewTextArea: %v", input.Err())
	}
	if err := input.SetMany(map[Property]Value{
		PropMultiline: BoolValue(true),
		PropAcceptTab: BoolValue(true),
	}); err != nil {
		t.Fatalf("SetMany text flags: %v", err)
	}
	// Apply composition end before start so the native range clamp preserves
	// both endpoints instead of swapping the initial start=0/end=0 range.
	if err := input.SetMany(map[Property]Value{PropCompositionEnd: IntValue(3)}); err != nil {
		t.Fatalf("SetMany composition end: %v", err)
	}
	if err := input.SetMany(map[Property]Value{PropCompositionStart: IntValue(1)}); err != nil {
		t.Fatalf("SetMany composition start: %v", err)
	}
	values, err := input.GetMany([]Property{
		PropMultiline,
		PropAcceptTab,
		PropCompositionStart,
		PropCompositionEnd,
	})
	if err != nil {
		t.Fatalf("GetMany text flags/composition: %v", err)
	}
	if len(values) != 4 {
		t.Fatalf("GetMany text flags/composition len = %d, want 4", len(values))
	}
	if !values[0].Bool || !values[1].Bool {
		t.Fatalf("multiline/accept-tab = %v/%v, want true/true", values[0].Bool, values[1].Bool)
	}
	if values[2].Int64 != 1 || values[3].Int64 != 3 {
		t.Fatalf("composition range = %d..%d, want 1..3", values[2].Int64, values[3].Int64)
	}

	readOnlyProps := []Property{
		PropCanUndo,
		PropCanRedo,
		PropCaretRect,
		PropIMEArea,
		PropCompositionText,
		PropCandidateCount,
		PropIMEActive,
	}
	values, err = input.GetMany(readOnlyProps)
	if err != nil {
		t.Fatalf("GetMany input state properties: %v", err)
	}
	if len(values) != len(readOnlyProps) {
		t.Fatalf("GetMany input state len = %d, want %d", len(values), len(readOnlyProps))
	}
	for i, value := range values {
		switch readOnlyProps[i] {
		case PropCanUndo, PropCanRedo, PropIMEActive:
			if value.Kind != KindBool {
				t.Errorf("%v kind = %d, want bool", readOnlyProps[i], value.Kind)
			}
		case PropCaretRect, PropIMEArea:
			if value.Kind != KindRect {
				t.Errorf("%v kind = %d, want rect", readOnlyProps[i], value.Kind)
			}
		case PropCompositionText:
			if value.Kind != KindString {
				t.Errorf("%v kind = %d, want string", readOnlyProps[i], value.Kind)
			}
		case PropCandidateCount:
			if value.Kind != KindInt64 {
				t.Errorf("%v kind = %d, want int64", readOnlyProps[i], value.Kind)
			}
		}
	}

	list := NewList(root, 120, 24, NewStyle().Width(180), TextStyle{})
	if list.Err() != nil {
		t.Fatalf("NewList: %v", list.Err())
	}
	if err := list.SetDataItems([]DataItem{{Text: "one"}, {Text: "two"}, {Text: "three"}}); err != nil {
		t.Fatalf("SetDataItems: %v", err)
	}
	notification := NewNotification(root, "Title", "Message", NewStyle().Width(200).Height(40), TextStyle{})
	if notification.Err() != nil {
		t.Fatalf("NewNotification: %v", notification.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	listValues, err := list.GetMany([]Property{
		PropMaterializedCount,
		PropFirstMaterialized,
		PropLastMaterialized,
	})
	if err != nil {
		t.Fatalf("GetMany list properties: %v", err)
	}
	if len(listValues) != 3 {
		t.Fatalf("GetMany list len = %d, want 3", len(listValues))
	}
	if listValues[0].Kind != KindInt64 || listValues[1].Kind != KindInt64 ||
		listValues[2].Kind != KindInt64 {
		t.Fatalf("list property kinds = %d/%d/%d, want int64",
			listValues[0].Kind, listValues[1].Kind, listValues[2].Kind)
	}
	if listValues[0].Int64 < 1 || listValues[0].Int64 > 3 {
		t.Fatalf("materialized count = %d, want 1..3", listValues[0].Int64)
	}
	if listValues[1].Int64 < 0 || listValues[2].Int64 > 2 || listValues[1].Int64 > listValues[2].Int64 {
		t.Fatalf("materialized range = %d..%d, want ordered within 0..2",
			listValues[1].Int64, listValues[2].Int64)
	}

	notificationValues, err := notification.GetMany([]Property{PropRemainingMS, PropQueueCount})
	if err != nil {
		t.Fatalf("GetMany notification properties: %v", err)
	}
	for i, value := range notificationValues {
		if value.Kind != KindInt64 {
			t.Errorf("notification property[%d] kind = %d, want int64", i, value.Kind)
		}
	}
}

func TestSyncedTextQueryIDs(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	text := NewText(root, "ab\ncd", NewStyle().Width(200).Height(60),
		NewTextStyle().Size(16).LineHeight(20))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	textArea := NewTextArea(root, "hint", "ab\ncd", NewStyle().Width(200).Height(60),
		NewTextStyle().Size(16).LineHeight(20))
	if textArea.Err() != nil {
		t.Fatalf("NewTextArea: %v", textArea.Err())
	}
	if err := textArea.SetMany(map[Property]Value{
		PropSelectionStart: IntValue(0),
		PropSelectionEnd:   IntValue(2),
	}); err != nil {
		t.Fatalf("SetMany selection: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	var textRect Rect
	found := false
	if err := text.queryOp("test QueryTextMetrics", cabi.QueryTextMetrics, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueRect {
			textRect = rectFromC(item.Value.Rect)
			found = true
		}
		return cabi.QueryStop
	}); err != nil {
		t.Fatalf("QueryTextMetrics: %v", err)
	}
	if !found || textRect.W <= 0 || textRect.H <= 0 {
		t.Fatalf("QueryTextMetrics rect = %+v found=%v", textRect, found)
	}

	var lineCount int64 = -1
	if err := textArea.queryOp("test QueryLineCount", cabi.QueryLineCount, nil, func(item *cabi.QueryItem) int {
		lineCount = item.Value.I64
		return cabi.QueryStop
	}); err != nil {
		t.Fatalf("QueryLineCount: %v", err)
	}
	if lineCount != 2 {
		t.Fatalf("QueryLineCount = %d, want 2", lineCount)
	}

	type lineRecord struct {
		start, end int32
		index      uint32
	}
	var lines []lineRecord
	if err := textArea.queryOp("test QueryLineMetrics", cabi.QueryLineMetrics, nil, func(item *cabi.QueryItem) int {
		if item.Data == nil || item.DataSize != uint64(cabi.SizeofLineMetrics) {
			t.Errorf("line metrics data = %v size = %d, want %d bytes",
				item.Data, item.DataSize, cabi.SizeofLineMetrics)
			return cabi.QueryStop
		}
		metrics := *(*cabi.LineMetrics)(item.Data)
		lines = append(lines, lineRecord{start: metrics.ByteStart, end: metrics.ByteEnd, index: metrics.LineIndex})
		return cabi.QueryContinue
	}); err != nil {
		t.Fatalf("QueryLineMetrics: %v", err)
	}
	if len(lines) != 2 {
		t.Fatalf("QueryLineMetrics count = %d, want 2", len(lines))
	}
	if lines[0].start != 0 || lines[0].end != 2 || lines[0].index != 0 ||
		lines[1].start != 3 || lines[1].end != 5 || lines[1].index != 1 {
		t.Fatalf("line metrics = %+v", lines)
	}

	var resolvedOffset int64 = -1
	if err := textArea.queryOp("test QueryTextCaretAt", cabi.QueryTextCaretAt,
		[]cabi.Value{cabi.MakeI64(99)}, func(item *cabi.QueryItem) int {
			resolvedOffset = item.Value.I64
			return cabi.QueryStop
		}); err != nil {
		t.Fatalf("QueryTextCaretAt: %v", err)
	}
	if resolvedOffset != 5 {
		t.Fatalf("QueryTextCaretAt = %d, want clamped 5", resolvedOffset)
	}

	var caretFound bool
	var caretRect Rect
	if err := textArea.queryOp("test QueryCaretRect", cabi.QueryCaretRect,
		[]cabi.Value{cabi.MakeI64(1)}, func(item *cabi.QueryItem) int {
			if item.Value.Kind == cabi.ValueRect {
				caretRect = rectFromC(item.Value.Rect)
				caretFound = true
			}
			return cabi.QueryStop
		}); err != nil {
		t.Fatalf("QueryCaretRect: %v", err)
	}
	if !caretFound || caretRect.W <= 0 || caretRect.H <= 0 {
		t.Fatalf("QueryCaretRect = %+v found=%v", caretRect, caretFound)
	}

	var offsetAt int64 = -1
	layoutRect, err := textArea.Layout()
	if err != nil {
		t.Fatalf("textArea.Layout: %v", err)
	}
	point := cabi.Value{
		StructSize: cabi.SizeofValue,
		Kind:       cabi.ValueRect,
		Rect:       cabi.Rect{X: layoutRect.X + 1, Y: layoutRect.Y + 1},
	}
	if err := textArea.queryOp("test QueryTextOffsetAt", cabi.QueryTextOffsetAt,
		[]cabi.Value{point}, func(item *cabi.QueryItem) int {
			offsetAt = item.Value.I64
			return cabi.QueryStop
		}); err != nil {
		t.Fatalf("QueryTextOffsetAt: %v", err)
	}
	if offsetAt < 0 || offsetAt > 5 {
		t.Fatalf("QueryTextOffsetAt = %d, want 0..5", offsetAt)
	}

	var selectionRects int
	if err := textArea.queryOp("test QuerySelectionRects", cabi.QuerySelectionRects, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueRect && item.Value.Rect.W > 0 && item.Value.Rect.H > 0 {
			selectionRects++
		}
		return cabi.QueryContinue
	}); err != nil {
		t.Fatalf("QuerySelectionRects: %v", err)
	}
	if selectionRects == 0 {
		t.Fatal("QuerySelectionRects returned no positive rect")
	}
}
