// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestDataProviderThunks(t *testing.T) {
	ensureCallbacks()

	// Static item list path (SetDataItems).
	itemState := &dataProviderState{
		hasItems: true,
		items: []DataItem{
			{
				Text:     "α-row",
				A11yName: "row one",
				Flags:    DataItemFlagDisabled | DataItemFlagSeparator,
				Height:   27,
				A11yRole: A11yRoleMenuItem,
			},
		},
	}
	itemID := dataProviders.add(itemState)
	defer dataProviders.remove(itemID)

	var count uint32
	if got := dataCountThunk(itemID, &count); got != int(cabi.OK) || count != 1 {
		t.Fatalf("dataCountThunk = %d count=%d, want OK/1", got, count)
	}
	var raw cabi.DataItem
	if got := dataItemThunk(itemID, 0, &raw); got != int(cabi.OK) {
		t.Fatalf("dataItemThunk = %d, want OK", got)
	}
	if raw.StructSize != cabi.SizeofDataItem || raw.Flags != DataItemFlagDisabled|DataItemFlagSeparator ||
		raw.Height != 27 || raw.A11yRole != int32(A11yRoleMenuItem) || raw.Reserved0 != 0 ||
		raw.Reserved != [2]uint64{} {
		t.Fatalf("dataItemThunk raw = %+v", raw)
	}
	if raw.Text.Len != uint32(len("α-row")) || cStringN(raw.Text.Data, raw.Text.Len) != "α-row" {
		t.Fatalf("dataItemThunk text = len %d data %q", raw.Text.Len, cStringN(raw.Text.Data, raw.Text.Len))
	}
	if raw.A11yName.Len != uint32(len("row one")) || cStringN(raw.A11yName.Data, raw.A11yName.Len) != "row one" {
		t.Fatalf("dataItemThunk a11y = len %d data %q", raw.A11yName.Len, cStringN(raw.A11yName.Data, raw.A11yName.Len))
	}
	if itemState.textScratch == nil || itemState.nameScratch == nil {
		t.Fatal("dataItemThunk did not pin callback string buffers in state")
	}
	var str cabi.Str
	if got := dataTextThunk(itemID, 0, &str); got != int(cabi.OK) || str.Len != uint32(len("α-row")) ||
		cStringN(str.Data, str.Len) != "α-row" {
		t.Fatalf("dataTextThunk = %d str=%q", got, cStringN(str.Data, str.Len))
	}
	if itemState.providerTextScratch == nil {
		t.Fatal("dataTextThunk did not pin callback string buffer in state")
	}
	if got := dataItemThunk(itemID, 1, &raw); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("out-of-range dataItemThunk = %d, want invalid argument", got)
	}
	if got := dataItemThunk(itemID, 0, nil); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("nil output dataItemThunk = %d, want invalid argument", got)
	}
	if got := dataCountThunk(itemID, nil); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("nil output dataCountThunk = %d, want invalid argument", got)
	}
	if got := dataTextThunk(itemID, 0, nil); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("nil output dataTextThunk = %d, want invalid argument", got)
	}
	if got := dataCountThunk(0xdeadbeef, &count); got != int(cabi.ErrInvalidState) {
		t.Fatalf("missing state dataCountThunk = %d, want invalid state", got)
	}
	if got := dataItemThunk(0xdeadbeef, 0, &raw); got != int(cabi.ErrInvalidState) {
		t.Fatalf("missing state dataItemThunk = %d, want invalid state", got)
	}
	if got := dataTextThunk(0xdeadbeef, 0, &str); got != int(cabi.ErrInvalidState) {
		t.Fatalf("missing state dataTextThunk = %d, want invalid state", got)
	}

	// Callback-only provider states, including validation and panic recovery.
	badCountState := &dataProviderState{count: func() int { return -1 }}
	badCountID := dataProviders.add(badCountState)
	defer dataProviders.remove(badCountID)
	if got := dataCountThunk(badCountID, &count); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("negative count = %d, want invalid argument", got)
	}
	badCountState.count = func() int { return int(^uint32(0)) + 1 }
	if got := dataCountThunk(badCountID, &count); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("oversized count = %d, want invalid argument", got)
	}
	badCountState.count = func() int { panic("count boom") }
	if got := dataCountThunk(badCountID, &count); got != int(cabi.ErrInvalidState) {
		t.Fatalf("panicking count = %d, want invalid state", got)
	}

	panicState := &dataProviderState{
		count: func() int { return 1 },
		item:  func(int) DataItem { panic("item boom") },
		text:  func(int) string { panic("text boom") },
	}
	panicID := dataProviders.add(panicState)
	defer dataProviders.remove(panicID)
	if got := dataItemThunk(panicID, 0, &raw); got != int(cabi.ErrInvalidState) {
		t.Fatalf("panicking item = %d, want invalid state", got)
	}
	if got := dataTextThunk(panicID, 0, &str); got != int(cabi.ErrInvalidState) {
		t.Fatalf("panicking text = %d, want invalid state", got)
	}

	textOnlyState := &dataProviderState{
		count: func() int { return 2 },
		text:  func(index int) string { return fmt.Sprintf("text-only-%d", index) },
	}
	textOnlyID := dataProviders.add(textOnlyState)
	defer dataProviders.remove(textOnlyID)
	if got := dataCountThunk(textOnlyID, &count); got != int(cabi.OK) || count != 2 {
		t.Fatalf("text-only count = %d/%d", got, count)
	}
	if got := dataTextThunk(textOnlyID, 1, &str); got != int(cabi.OK) ||
		cStringN(str.Data, str.Len) != "text-only-1" {
		t.Fatalf("text-only text = %d/%q", got, cStringN(str.Data, str.Len))
	}
	if got := dataItemThunk(textOnlyID, 0, &raw); got != int(cabi.ErrInvalidArgument) {
		t.Fatalf("text-only item = %d, want invalid argument", got)
	}

	emptyTextState := &dataProviderState{
		count: func() int { return 1 },
		text:  func(int) string { return "" },
	}
	emptyTextID := dataProviders.add(emptyTextState)
	defer dataProviders.remove(emptyTextID)
	str = cabi.Str{Data: nil, Len: 99, Flags: 0}
	if got := dataTextThunk(emptyTextID, 0, &str); got != int(cabi.OK) || str.Len != 0 || str.Data != nil {
		t.Fatalf("empty text = %d %+v", got, str)
	}
}

func TestListDataProviderCallbacks(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	list := NewList(root, 220, 24, NewStyle().Width(260), TextStyle{})
	if list.Err() != nil {
		t.Fatalf("NewList: %v", list.Err())
	}

	// Before installing a provider the native snapshot reports no provider.
	if info, err := list.GetDataProvider(); err != nil || info.Installed || info.User != 0 || info.Count != 0 {
		t.Fatalf("initial GetDataProvider = %+v err=%v", info, err)
	}
	if has, err := list.HasDataProvider(); err != nil || has {
		t.Fatalf("initial HasDataProvider = %v err=%v", has, err)
	}

	const rowCount = 5
	var countCalls, itemCalls, textCalls int
	provider := DataProvider{
		Count: func() int {
			countCalls++
			return rowCount
		},
		Item: func(index int) DataItem {
			itemCalls++
			if index < 0 || index >= rowCount {
				return DataItem{}
			}
			return DataItem{
				Text:     fmt.Sprintf("item-%d", index),
				A11yName: fmt.Sprintf("Row %d", index),
				Height:   30,
				Flags:    DataItemFlagDisabled,
			}
		},
		Text: func(index int) string {
			textCalls++
			if index < 0 || index >= rowCount {
				return ""
			}
			return fmt.Sprintf("text-%d-行", index)
		},
	}
	if err := list.SetDataProvider(provider); err != nil {
		t.Fatalf("SetDataProvider: %v", err)
	}
	if countCalls == 0 {
		t.Fatal("count callback was not invoked")
	}
	if list.ItemCount() != rowCount {
		t.Fatalf("ItemCount = %d, want %d", list.ItemCount(), rowCount)
	}
	info, err := list.GetDataProvider()
	if err != nil {
		t.Fatalf("GetDataProvider: %v", err)
	}
	if !info.Installed || info.User == 0 || info.Count == 0 || info.Item == 0 || info.Text == 0 || info.Flags != 0 {
		t.Fatalf("GetDataProvider = %+v", info)
	}
	for index := 0; index < rowCount; index++ {
		want := fmt.Sprintf("text-%d-行", index)
		if got, err := list.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	if itemCalls == 0 || textCalls == 0 {
		t.Fatalf("callback calls = count:%d item:%d text:%d", countCalls, itemCalls, textCalls)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	row0, err := list.ItemRect(0)
	if err != nil {
		t.Fatalf("ItemRect(0): %v", err)
	}
	row1, err := list.ItemRect(1)
	if err != nil {
		t.Fatalf("ItemRect(1): %v", err)
	}
	if abs32(row0.H-30) > 0.5 || abs32(row1.Y-row0.Y-30) > 0.5 {
		t.Fatalf("provider item heights row0=%+v row1=%+v, want height 30", row0, row1)
	}

	// Replacing the provider swaps closures and releases the old registry entry.
	oldID := list.dataProviderID
	if oldID == 0 || dataProviders.get(oldID) == nil {
		t.Fatalf("provider registry entry missing: id=%d", oldID)
	}
	replacementCount := 2
	if err := list.SetDataProvider(DataProvider{
		Count: func() int { return replacementCount },
		Item:  func(index int) DataItem { return DataItem{Text: fmt.Sprintf("replacement-%d", index)} },
	}); err != nil {
		t.Fatalf("replace SetDataProvider: %v", err)
	}
	if dataProviders.get(oldID) != nil || list.dataProviderID == 0 || list.dataProviderID == oldID {
		t.Fatalf("old provider entry was not released: old=%d new=%d", oldID, list.dataProviderID)
	}
	if list.ItemCount() != int64(replacementCount) {
		t.Fatalf("replacement ItemCount = %d, want %d", list.ItemCount(), replacementCount)
	}
	if got, err := list.ItemText(1); err != nil || got != "replacement-1" {
		t.Fatalf("replacement ItemText(1) = %q err=%v", got, err)
	}
	info, err = list.GetDataProvider()
	if err != nil || !info.Installed || info.Item == 0 || info.Text != 0 {
		t.Fatalf("replacement GetDataProvider = %+v err=%v", info, err)
	}

	// Text-only provider (no Item callback) is accepted and uses Text.
	if err := list.SetDataProvider(DataProvider{
		Count: func() int { return 3 },
		Text:  func(index int) string { return fmt.Sprintf("only-text-%d", index) },
	}); err != nil {
		t.Fatalf("text-only SetDataProvider: %v", err)
	}
	if list.ItemCount() != 3 {
		t.Fatalf("text-only ItemCount = %d", list.ItemCount())
	}
	if got, err := list.ItemText(2); err != nil || got != "only-text-2" {
		t.Fatalf("text-only ItemText(2) = %q err=%v", got, err)
	}
	info, err = list.GetDataProvider()
	if err != nil || !info.Installed || info.Count == 0 || info.Item != 0 || info.Text == 0 {
		t.Fatalf("text-only GetDataProvider = %+v err=%v", info, err)
	}

	// Dynamic closure updates are picked up after NotifyDataChanged / NotifyDataRange.
	rows := []DataItem{{Text: "one"}, {Text: "two"}}
	if err := list.SetDataProvider(DataProvider{
		Count: func() int { return len(rows) },
		Item:  func(index int) DataItem { return rows[index] },
	}); err != nil {
		t.Fatalf("dynamic SetDataProvider: %v", err)
	}
	if list.ItemCount() != 2 {
		t.Fatalf("dynamic ItemCount = %d", list.ItemCount())
	}
	rows = append(rows, DataItem{Text: "three"})
	if err := list.NotifyDataChanged(); err != nil {
		t.Fatalf("NotifyDataChanged: %v", err)
	}
	if list.ItemCount() != 3 {
		t.Fatalf("ItemCount after NotifyDataChanged = %d", list.ItemCount())
	}
	if got, err := list.ItemText(2); err != nil || got != "three" {
		t.Fatalf("ItemText(2) after NotifyDataChanged = %q err=%v", got, err)
	}
	rows[0].Text = "ONE"
	if err := list.NotifyDataRange(0, 1); err != nil {
		t.Fatalf("NotifyDataRange: %v", err)
	}
	if got, err := list.ItemText(0); err != nil || got != "ONE" {
		t.Fatalf("ItemText(0) after NotifyDataRange = %q err=%v", got, err)
	}
	if err := list.NotifyData(); err != nil {
		t.Fatalf("NotifyData: %v", err)
	}
	requireStatus(t, list.NotifyDataRange(99, 1), StatusInvalidArgument)

	// Independent lists and ContextMenu keep independent provider state.
	otherList := NewList(root, 120, 24, NewStyle().Width(200), TextStyle{})
	if otherList.Err() != nil {
		t.Fatalf("NewList other: %v", otherList.Err())
	}
	if err := otherList.SetDataProvider(DataProvider{
		Count: func() int { return 1 },
		Text:  func(int) string { return "other-row" },
	}); err != nil {
		t.Fatalf("other list SetDataProvider: %v", err)
	}
	menu := NewContextMenu(root, NewStyle())
	if menu.Err() != nil {
		t.Fatalf("NewContextMenu: %v", menu.Err())
	}
	if err := menu.SetDataProvider(DataProvider{
		Count: func() int { return 2 },
		Item:  func(index int) DataItem { return DataItem{Text: fmt.Sprintf("menu-%d", index)} },
	}); err != nil {
		t.Fatalf("menu SetDataProvider: %v", err)
	}
	if list.ItemCount() != 3 || otherList.ItemCount() != 1 || menu.ItemCount() != 2 {
		t.Fatalf("independent provider counts = list:%d other:%d menu:%d",
			list.ItemCount(), otherList.ItemCount(), menu.ItemCount())
	}
	if got, err := otherList.ItemText(0); err != nil || got != "other-row" {
		t.Fatalf("other list ItemText(0) = %q err=%v", got, err)
	}
	if got, err := menu.ItemText(1); err != nil || got != "menu-1" {
		t.Fatalf("menu ItemText(1) = %q err=%v", got, err)
	}
	if err := otherList.ClearDataProvider(); err != nil {
		t.Fatalf("other list ClearDataProvider: %v", err)
	}
	if list.ItemCount() != 3 || otherList.ItemCount() != 0 || menu.ItemCount() != 2 {
		t.Fatalf("counts after clearing other = list:%d other:%d menu:%d",
			list.ItemCount(), otherList.ItemCount(), menu.ItemCount())
	}
	if got, err := list.ItemText(0); err != nil || got != "ONE" {
		t.Fatalf("list ItemText(0) after clearing other = %q err=%v", got, err)
	}
	if err := menu.ClearDataProvider(); err != nil {
		t.Fatalf("menu ClearDataProvider: %v", err)
	}

	// Static SetDataItems replaces a callback provider and clears Text.
	if err := list.SetDataItems([]DataItem{{Text: "static-0"}, {Text: "static-1"}}); err != nil {
		t.Fatalf("SetDataItems: %v", err)
	}
	if list.ItemCount() != 2 {
		t.Fatalf("SetDataItems ItemCount = %d", list.ItemCount())
	}
	if got, err := list.ItemText(1); err != nil || got != "static-1" {
		t.Fatalf("SetDataItems ItemText(1) = %q err=%v", got, err)
	}
	info, err = list.GetDataProvider()
	if err != nil || !info.Installed || info.Item == 0 || info.Text != 0 {
		t.Fatalf("SetDataItems GetDataProvider = %+v err=%v", info, err)
	}

	// Invalid providers are rejected without disturbing the installed provider.
	requireStatus(t, list.SetDataProvider(DataProvider{}), StatusInvalidArgument)
	requireStatus(t, list.SetDataProvider(DataProvider{Count: func() int { return 1 }}), StatusInvalidArgument)
	if list.ItemCount() != 2 {
		t.Fatalf("invalid provider disturbed ItemCount: %d", list.ItemCount())
	}
	if got, err := list.ItemText(1); err != nil || got != "static-1" {
		t.Fatalf("invalid provider disturbed ItemText(1): %q err=%v", got, err)
	}

	// ClearDataProvider detaches and releases Go state.
	clearedID := list.dataProviderID
	if err := list.ClearDataProvider(); err != nil {
		t.Fatalf("ClearDataProvider: %v", err)
	}
	if dataProviders.get(clearedID) != nil || list.dataProviderID != 0 {
		t.Fatalf("ClearDataProvider left registry entry: id=%d new=%d", clearedID, list.dataProviderID)
	}
	if list.ItemCount() != 0 {
		t.Fatalf("ItemCount after ClearDataProvider = %d", list.ItemCount())
	}
	if info, err := list.GetDataProvider(); err != nil || info.Installed || info.Count != 0 || info.Item != 0 || info.Text != 0 {
		t.Fatalf("GetDataProvider after clear = %+v err=%v", info, err)
	}
	requireStatus(t, list.NotifyDataChanged(), StatusInvalidState)
	requireStatus(t, list.NotifyData(), StatusInvalidState)

	// Panicking callbacks are contained and never cross the C boundary.
	if err := list.SetDataProvider(DataProvider{
		Count: func() int { panic("count panic") },
		Text:  func(int) string { panic("text panic") },
	}); err != nil {
		t.Fatalf("panicking provider SetDataProvider: %v", err)
	}
	if list.ItemCount() != 0 {
		t.Fatalf("panicking provider ItemCount = %d, want 0", list.ItemCount())
	}
	if err := list.ClearDataProvider(); err != nil {
		t.Fatalf("clear panicking provider: %v", err)
	}

	// Non-List components report structured unsupported/invalid-state errors.
	text := NewText(root, "not a list", NewStyle().Width(100).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	requireStatus(t, text.SetDataProvider(DataProvider{Count: func() int { return 1 }, Text: func(int) string { return "x" }}), StatusUnsupported)
	if _, err := text.GetDataProvider(); err == nil {
		t.Fatal("Text GetDataProvider expected error")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	requireStatus(t, text.ClearDataProvider(), StatusUnsupported)
	requireStatus(t, text.NotifyDataChanged(), StatusInvalidState)

	// Wrong-thread, stale and nil handles return structured errors.
	errCh := make(chan error, 1)
	go func() {
		_, err := list.GetDataProvider()
		errCh <- err
	}()
	if err := <-errCh; err == nil {
		t.Fatal("off-thread GetDataProvider expected error")
	} else {
		requireStatus(t, err, StatusWrongThread)
	}
	if err := list.Destroy(); err != nil {
		t.Fatalf("Destroy list: %v", err)
	}
	requireStatus(t, list.SetDataProvider(provider), StatusInvalidHandle)
	requireStatus(t, list.ClearDataProvider(), StatusInvalidHandle)
	requireStatus(t, list.NotifyDataChanged(), StatusInvalidHandle)
	if _, err := list.GetDataProvider(); err == nil {
		t.Fatal("stale GetDataProvider expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	var nilElem *Element
	requireStatus(t, nilElem.SetDataProvider(provider), StatusInvalidHandle)
	if _, err := nilElem.GetDataProvider(); err == nil {
		t.Fatal("nil GetDataProvider expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestDataProviderLifetimeAndCleanup(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	list := NewList(root, 160, 24, NewStyle().Width(200), TextStyle{})
	if list.Err() != nil {
		t.Fatalf("NewList: %v", list.Err())
	}
	provider := DataProvider{Count: func() int { return 1 }, Text: func(int) string { return "row" }}
	if err := list.SetDataProvider(provider); err != nil {
		t.Fatalf("SetDataProvider: %v", err)
	}
	id := list.dataProviderID
	if id == 0 || dataProviders.get(id) == nil {
		t.Fatalf("registry entry missing: id=%d", id)
	}
	if err := list.ClearDataProvider(); err != nil {
		t.Fatalf("ClearDataProvider: %v", err)
	}
	if dataProviders.get(id) != nil {
		t.Fatalf("ClearDataProvider did not release id=%d", id)
	}

	// Destroy releases the provider state.
	if err := list.SetDataProvider(provider); err != nil {
		t.Fatalf("SetDataProvider after clear: %v", err)
	}
	destroyID := list.dataProviderID
	if err := list.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if dataProviders.get(destroyID) != nil || list.dataProviderID != 0 {
		t.Fatalf("Destroy did not release provider id=%d", destroyID)
	}

	// Wrapping the same component and clearing via the wrapper releases state
	// installed through the original wrapper.
	list2 := NewList(root, 160, 24, NewStyle().Width(200), TextStyle{})
	if list2.Err() != nil {
		t.Fatalf("NewList 2: %v", list2.Err())
	}
	if err := list2.SetDataProvider(provider); err != nil {
		t.Fatalf("list2 SetDataProvider: %v", err)
	}
	wrappedID := list2.dataProviderID
	wrapped, err := window.Wrap(list2.Handle())
	if err != nil {
		t.Fatalf("Window.Wrap: %v", err)
	}
	if err := wrapped.ClearDataProvider(); err != nil {
		t.Fatalf("wrapped ClearDataProvider: %v", err)
	}
	if dataProviders.get(wrappedID) != nil {
		t.Fatalf("wrapped ClearDataProvider did not release id=%d", wrappedID)
	}

	// Window.Close releases provider state belonging to that scene.
	list3 := NewList(root, 160, 24, NewStyle().Width(200), TextStyle{})
	if list3.Err() != nil {
		t.Fatalf("NewList 3: %v", list3.Err())
	}
	if err := list3.SetDataProvider(provider); err != nil {
		t.Fatalf("list3 SetDataProvider: %v", err)
	}
	windowID := list3.dataProviderID
	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if dataProviders.get(windowID) != nil {
		t.Fatalf("Window.Close did not release provider id=%d", windowID)
	}
	requireStatus(t, list3.NotifyDataChanged(), StatusInvalidHandle)

	// App.Close releases any remaining provider state.
	app2, err := NewApp(AppOptions{Width: 400, Height: 300, Headless: true, Renderer: RendererSoftware})
	if err != nil {
		t.Fatalf("NewApp 2: %v", err)
	}
	window2, err := app2.NewWindow(WindowOptions{Title: "cleanup", Show: false})
	if err != nil {
		app2.Close()
		t.Fatalf("NewWindow 2: %v", err)
	}
	list4 := NewList(window2.Root(), 160, 24, NewStyle().Width(200), TextStyle{})
	if list4.Err() != nil {
		app2.Close()
		t.Fatalf("NewList 4: %v", list4.Err())
	}
	if err := list4.SetDataProvider(provider); err != nil {
		app2.Close()
		t.Fatalf("list4 SetDataProvider: %v", err)
	}
	appID := list4.dataProviderID
	app2.Close()
	if dataProviders.get(appID) != nil {
		t.Fatalf("App.Close did not release provider id=%d", appID)
	}
	requireStatus(t, list4.NotifyDataChanged(), StatusInvalidHandle)
}
