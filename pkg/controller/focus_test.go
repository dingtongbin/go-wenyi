// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestFocusCompositeNavigationSelectionAndEvents(t *testing.T) {
	app, window, root := newTestWindow(t)

	scope := wenyi.NewFocusScope(root, wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(10).Top(10).Width(420).Height(40))
	if scope.Err() != nil {
		t.Fatalf("NewFocusScope: %v", scope.Err())
	}
	labels := []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot"}
	items := make([]*wenyi.Element, len(labels))
	for i, label := range labels {
		item, err := wenyi.NewButtonE(scope, label, wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
		if err != nil {
			t.Fatalf("item %q: %v", label, err)
		}
		items[i] = item
	}
	requireOK(t, items[1].SetEnabled(false), "disable Bravo")
	requireOK(t, items[2].SetVisible(false), "hide Charlie")

	if _, err := NewFocus(nil); err == nil {
		t.Fatal("NewFocus(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewFocus(items[0]); err == nil {
		t.Fatal("NewFocus(button) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusUnsupported)
	}
	tempScope := wenyi.NewFocusScope(root, wenyi.NewStyle().Width(80).Height(30))
	if tempScope.Err() != nil {
		t.Fatalf("temp focus scope: %v", tempScope.Err())
	}
	tempFocus, err := NewFocus(tempScope)
	if err != nil {
		t.Fatalf("temp NewFocus: %v", err)
	}
	requireOK(t, tempScope.Destroy(), "destroy temp scope")
	if _, err := tempFocus.CompositeState(); err == nil {
		t.Fatal("stale Focus.CompositeState should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	focus, err := NewFocus(scope)
	if err != nil {
		t.Fatalf("NewFocus: %v", err)
	}
	requireOK(t, focus.SetItemKey(items[3], 201), "SetItemKey Delta")
	if key := items[3].CompositeItemKey(); key != 201 {
		t.Fatalf("CompositeItemKey = %d, want 201", key)
	}
	requireOK(t, window.Commit(true), "Commit composite fixture")

	// Initial live state and item flags come from native queries.
	state, err := focus.CompositeState()
	if err != nil {
		t.Fatalf("CompositeState: %v", err)
	}
	if state.Orientation != wenyi.CompositeOrientationBoth ||
		state.SelectionMode != wenyi.CompositeSelectionNone ||
		state.ActiveIndex != -1 || state.FocusIndex != -1 ||
		state.ItemCount != int64(len(items)) || state.SelectedCount != 0 ||
		state.AnchorIndex != -1 || state.ActiveComponent != 0 || state.ActiveKey != 0 {
		t.Fatalf("initial CompositeState = %+v", state)
	}
	item0, err := focus.CompositeItem(0)
	if err != nil || item0.Index != 0 || item0.Component != items[0].Handle() || item0.Flags != 0 {
		t.Fatalf("CompositeItem(0) = %+v err=%v", item0, err)
	}
	item1, err := focus.CompositeItem(1)
	if err != nil || item1.Flags&wenyi.CompositeItemDisabled == 0 {
		t.Fatalf("CompositeItem(1) = %+v err=%v, want disabled", item1, err)
	}
	item2, err := focus.CompositeItem(2)
	if err != nil || item2.Flags&wenyi.CompositeItemHidden == 0 {
		t.Fatalf("CompositeItem(2) = %+v err=%v, want hidden", item2, err)
	}
	item3, err := focus.CompositeItem(3)
	if err != nil || item3.Component != items[3].Handle() || item3.Key != 201 {
		t.Fatalf("CompositeItem(3) = %+v err=%v, want key 201", item3, err)
	}

	if v, err := focus.Orientation(); err != nil || v != wenyi.CompositeOrientationBoth {
		t.Fatalf("initial Orientation = %v err=%v", v, err)
	}
	if v, err := focus.Loop(); err != nil || !v {
		t.Fatalf("initial Loop = %v err=%v, want true", v, err)
	}
	if v, err := focus.SelectionMode(); err != nil || v != wenyi.CompositeSelectionNone {
		t.Fatalf("initial SelectionMode = %v err=%v", v, err)
	}
	if v, err := focus.FollowFocus(); err != nil || v {
		t.Fatalf("initial FollowFocus = %v err=%v, want false", v, err)
	}
	if v, err := focus.FollowSelection(); err != nil || v {
		t.Fatalf("initial FollowSelection = %v err=%v, want false", v, err)
	}
	if v, err := focus.RTL(); err != nil || v {
		t.Fatalf("initial RTL = %v err=%v, want false", v, err)
	}
	if v, err := focus.TypeaheadEnabled(); err != nil || !v {
		t.Fatalf("initial TypeaheadEnabled = %v err=%v, want true", v, err)
	}
	if v, err := focus.PageStride(); err != nil || v != 1 {
		t.Fatalf("initial PageStride = %d err=%v, want 1", v, err)
	}
	if v, err := focus.ActiveIndex(); err != nil || v != -1 {
		t.Fatalf("initial ActiveIndex = %d err=%v, want -1", v, err)
	}

	// Native validation errors remain structured.
	_, err = focus.CompositeItem(-1)
	requireStatus(t, err, wenyi.StatusInvalidArgument)
	_, err = focus.CompositeItem(int64(len(items)))
	requireStatus(t, err, wenyi.StatusNotFound)
	requireStatus(t, focus.SetOrientation(wenyi.CompositeOrientation(9)), wenyi.StatusInvalidArgument)
	requireStatus(t, focus.SetSelectionMode(wenyi.CompositeSelectionMode(9)), wenyi.StatusInvalidArgument)
	requireStatus(t, focus.SetPageStride(0), wenyi.StatusInvalidArgument)
	requireStatus(t, focus.SetActiveIndex(-2), wenyi.StatusInvalidArgument)
	requireStatus(t, focus.SetActiveIndex(int64(len(items))), wenyi.StatusInvalidArgument)
	requireStatus(t, focus.SetActiveIndex(1), wenyi.StatusInvalidState)
	requireStatus(t, focus.SetActiveIndex(2), wenyi.StatusInvalidState)
	requireStatus(t, focus.Select(0), wenyi.StatusUnsupported)
	requireStatus(t, focus.SelectAll(), wenyi.StatusUnsupported)

	// Configuration getters/setters delegate to native properties.
	requireOK(t, focus.SetOrientation(wenyi.CompositeOrientationHorizontal), "SetOrientation")
	if v, err := focus.Orientation(); err != nil || v != wenyi.CompositeOrientationHorizontal {
		t.Fatalf("Orientation after set = %v err=%v", v, err)
	}
	requireOK(t, focus.SetLoop(false), "SetLoop false")
	if v, err := focus.Loop(); err != nil || v {
		t.Fatalf("Loop after false = %v err=%v", v, err)
	}
	requireOK(t, focus.SetLoop(true), "SetLoop true")
	requireOK(t, focus.SetSelectionMode(wenyi.CompositeSelectionMultiple), "SetSelectionMode")
	if v, err := focus.SelectionMode(); err != nil || v != wenyi.CompositeSelectionMultiple {
		t.Fatalf("SelectionMode after set = %v err=%v", v, err)
	}
	requireOK(t, focus.SetFollowFocus(true), "SetFollowFocus true")
	if v, err := focus.FollowFocus(); err != nil || !v {
		t.Fatalf("FollowFocus after true = %v err=%v", v, err)
	}
	requireOK(t, focus.SetFollowFocus(false), "SetFollowFocus false")
	requireOK(t, focus.SetFollowSelection(true), "SetFollowSelection true")
	if v, err := focus.FollowSelection(); err != nil || !v {
		t.Fatalf("FollowSelection after true = %v err=%v", v, err)
	}
	requireOK(t, focus.SetFollowSelection(false), "SetFollowSelection false")
	requireOK(t, focus.SetRTL(true), "SetRTL")
	if v, err := focus.RTL(); err != nil || !v {
		t.Fatalf("RTL after set = %v err=%v", v, err)
	}
	requireOK(t, focus.SetTypeahead(false), "SetTypeahead false")
	if v, err := focus.TypeaheadEnabled(); err != nil || v {
		t.Fatalf("TypeaheadEnabled after false = %v err=%v", v, err)
	}
	requireOK(t, focus.SetTypeahead(true), "SetTypeahead true")
	requireOK(t, focus.SetPageStride(2), "SetPageStride")
	if v, err := focus.PageStride(); err != nil || v != 2 {
		t.Fatalf("PageStride after set = %d err=%v", v, err)
	}

	type activeEvent struct {
		index    int64
		previous int32
	}
	type selectionEvent struct {
		count   int64
		changed int32
	}
	var activeEvents []activeEvent
	var selectionEvents []selectionEvent
	activeSub, err := focus.OnActiveChanged(func(index int64, previous int32) {
		activeEvents = append(activeEvents, activeEvent{index, previous})
	})
	if err != nil {
		t.Fatalf("OnActiveChanged: %v", err)
	}
	selectionSub, err := focus.OnSelectionChanged(func(count int64, changed int32) {
		selectionEvents = append(selectionEvents, selectionEvent{count, changed})
	})
	if err != nil {
		t.Fatalf("OnSelectionChanged: %v", err)
	}
	if _, err := focus.OnActiveChanged(nil); err == nil {
		t.Fatal("OnActiveChanged(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := focus.OnSelectionChanged(nil); err == nil {
		t.Fatal("OnSelectionChanged(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	requireOK(t, focus.Home(), "Home")
	state, err = focus.CompositeState()
	if err != nil || state.ActiveIndex != 0 || state.ActiveComponent != items[0].Handle() ||
		state.ActiveKey == 0 || state.FocusIndex != 0 || state.Orientation != wenyi.CompositeOrientationHorizontal ||
		state.SelectionMode != wenyi.CompositeSelectionMultiple {
		t.Fatalf("state after Home = %+v err=%v", state, err)
	}
	if !items[0].Focused() {
		t.Fatal("Home did not focus active item 0")
	}
	if len(activeEvents) != 1 || activeEvents[0].index != 0 || activeEvents[0].previous != -1 {
		t.Fatalf("active events after Home = %+v", activeEvents)
	}

	requireOK(t, focus.End(), "End")
	if v, err := focus.ActiveIndex(); err != nil || v != int64(len(items)-1) {
		t.Fatalf("ActiveIndex after End = %d err=%v", v, err)
	}
	if len(activeEvents) != 2 || activeEvents[1].index != int64(len(items)-1) ||
		activeEvents[1].previous != 0 {
		t.Fatalf("active events after End = %+v", activeEvents)
	}
	requireOK(t, focus.PageUp(), "PageUp")
	if v, err := focus.ActiveIndex(); err != nil || v != 3 {
		t.Fatalf("ActiveIndex after PageUp = %d err=%v, want 3", v, err)
	}
	requireOK(t, focus.PageDown(), "PageDown")
	if v, err := focus.ActiveIndex(); err != nil || v != int64(len(items)-1) {
		t.Fatalf("ActiveIndex after PageDown = %d err=%v", v, err)
	}
	requireOK(t, focus.Home(), "Home again")
	requireOK(t, focus.Typeahead("de"), "Typeahead")
	if v, err := focus.ActiveIndex(); err != nil || v != 3 {
		t.Fatalf("ActiveIndex after typeahead = %d err=%v, want 3", v, err)
	}
	requireOK(t, focus.SetActive(4, false), "SetActive(4,false)")
	if v, err := focus.ActiveIndex(); err != nil || v != 4 {
		t.Fatalf("ActiveIndex after SetActive = %d err=%v, want 4", v, err)
	}
	requireStatus(t, focus.SetActive(1), wenyi.StatusInvalidState)
	requireStatus(t, focus.SetActive(2), wenyi.StatusInvalidState)
	requireStatus(t, focus.SetActive(0, true, false), wenyi.StatusInvalidArgument)

	requireOK(t, focus.SetActiveIndex(-1), "clear active via SetActiveIndex(-1)")
	if v, err := focus.ActiveIndex(); err != nil || v != -1 {
		t.Fatalf("ActiveIndex after clear = %d err=%v, want -1", v, err)
	}
	state, err = focus.CompositeState()
	if err != nil || state.ActiveIndex != -1 || state.ActiveComponent != 0 || state.ActiveKey != 0 {
		t.Fatalf("state after clearing active = %+v err=%v", state, err)
	}
	if len(activeEvents) == 0 || activeEvents[len(activeEvents)-1].index != -1 ||
		activeEvents[len(activeEvents)-1].previous != 4 {
		t.Fatalf("last active event after clearing = %+v", activeEvents)
	}
	requireOK(t, focus.SetActiveIndex(0), "SetActiveIndex(0)")

	// Selection actions respect disabled/hidden items and emit native events.
	requireOK(t, focus.Select(0), "Select(0)")
	state, err = focus.CompositeState()
	if err != nil || state.SelectedCount != 1 {
		t.Fatalf("state after Select(0) = %+v err=%v", state, err)
	}
	if item, err := focus.CompositeItem(0); err != nil || item.Flags&wenyi.CompositeItemSelected == 0 {
		t.Fatalf("item0 after select = %+v err=%v", item, err)
	}
	requireStatus(t, focus.Select(1), wenyi.StatusInvalidState)
	requireStatus(t, focus.Select(2), wenyi.StatusInvalidState)
	requireStatus(t, focus.Select(0, 1, 2), wenyi.StatusInvalidArgument)
	requireOK(t, focus.Select(3, 1), "Select(3,toggle)")
	if state, err = focus.CompositeState(); err != nil || state.SelectedCount != 2 {
		t.Fatalf("state after toggle select 3 = %+v err=%v", state, err)
	}
	requireOK(t, focus.Select(3, 1), "Select(3,toggle off)")
	if state, err = focus.CompositeState(); err != nil || state.SelectedCount != 1 {
		t.Fatalf("state after toggle deselect 3 = %+v err=%v", state, err)
	}
	requireOK(t, focus.SelectAll(), "SelectAll")
	if state, err = focus.CompositeState(); err != nil || state.SelectedCount != 4 {
		t.Fatalf("state after SelectAll = %+v err=%v, want 4 selected", state, err)
	}
	for _, index := range []int64{1, 2} {
		if item, err := focus.CompositeItem(index); err != nil || item.Flags&wenyi.CompositeItemSelected != 0 {
			t.Fatalf("item %d after SelectAll = %+v err=%v, want unselected disabled/hidden", index, item, err)
		}
	}
	for _, index := range []int64{0, 3, 4, 5} {
		if item, err := focus.CompositeItem(index); err != nil || item.Flags&wenyi.CompositeItemSelected == 0 {
			t.Fatalf("item %d after SelectAll = %+v err=%v, want selected", index, item, err)
		}
	}
	requireOK(t, focus.ClearSelection(), "ClearSelection")
	if state, err = focus.CompositeState(); err != nil || state.SelectedCount != 0 {
		t.Fatalf("state after ClearSelection = %+v err=%v", state, err)
	}
	if len(selectionEvents) == 0 {
		t.Fatal("selection changes emitted no events")
	}
	lastSelection := selectionEvents[len(selectionEvents)-1]
	if lastSelection.count != 0 || lastSelection.changed != -1 {
		t.Fatalf("last selection event = %+v, want count 0 changed -1", lastSelection)
	}
	sawSelectedOne := false
	for _, ev := range selectionEvents {
		if ev.count == 1 && ev.changed == 0 {
			sawSelectedOne = true
			break
		}
	}
	if !sawSelectedOne {
		t.Fatalf("selection events never reported selecting index 0: %+v", selectionEvents)
	}

	// SetItemKey validates same-scene ownership and supports updating keys.
	window2, err := app.NewWindow(wenyi.WindowOptions{Title: "focus-other", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = window2.Close() })
	cross, err := wenyi.NewButtonE(window2.Root(), "Cross", wenyi.NewStyle().Width(40).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross item: %v", err)
	}
	requireStatus(t, focus.SetItemKey(cross, 99), wenyi.StatusInvalidHandle)
	requireStatus(t, focus.SetItemKey(nil, 99), wenyi.StatusInvalidHandle)
	if _, err := focus.CompositeItem(3); err != nil {
		t.Fatalf("CompositeItem after rejected key changes: %v", err)
	}
	requireOK(t, focus.SetItemKey(items[4], 305), "SetItemKey Echo")
	if item, err := focus.CompositeItem(4); err != nil || item.Key != 305 {
		t.Fatalf("item4 after key update = %+v err=%v, want key 305", item, err)
	}

	// Caller-managed subscriptions close idempotently and stop events.
	activeCount, selectionCount := len(activeEvents), len(selectionEvents)
	for i, sub := range []*wenyi.Subscription{activeSub, selectionSub} {
		if err := sub.Close(); err != nil {
			t.Fatalf("subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("subscription %d still active after Close", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("subscription %d second Close: %v", i, err)
		}
	}
	requireOK(t, focus.Home(), "post-close Home")
	requireOK(t, focus.Select(0), "post-close Select")
	if len(activeEvents) != activeCount || len(selectionEvents) != selectionCount {
		t.Fatalf("closed subscriptions fired: active %d->%d selection %d->%d",
			activeCount, len(activeEvents), selectionCount, len(selectionEvents))
	}

	// Closed window/stale wrapper and nil controller report structured errors.
	requireOK(t, window.Close(), "window Close")
	if _, err := focus.CompositeState(); err == nil {
		t.Fatal("Focus.CompositeState after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, focus.Home(), wenyi.StatusInvalidHandle)
	if _, err := focus.OnActiveChanged(func(int64, int32) {}); err == nil {
		t.Fatal("Focus.OnActiveChanged after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	var nilFocus *Focus
	if _, err := nilFocus.CompositeState(); err == nil {
		t.Fatal("nil Focus.CompositeState should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, nilFocus.Home(), wenyi.StatusInvalidHandle)
}
