// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSelectValidationEventsControlledCleanupAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "select-other", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = otherWindow.Close() })
	otherRoot := otherWindow.Root()
	if root.Handle() != otherRoot.Handle() {
		t.Fatalf("headless root handles = %#x/%#x, want collision", root.Handle(), otherRoot.Handle())
	}
	cross, err := wenyi.NewButtonE(otherRoot, "Cross", wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross button: %v", err)
	}
	foreign := newForeignAppElement(t)
	buttonTypeProbe, err := wenyi.NewButtonE(otherRoot, "TypeProbe", wenyi.NewStyle().Width(30).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("button type probe: %v", err)
	}
	buttonType := buttonTypeProbe.TypeID()
	requireOK(t, buttonTypeProbe.Destroy(), "destroy button probe")
	listTypeProbe := wenyi.NewList(otherRoot, 40, 20, wenyi.NewStyle().Width(40), wenyi.TextStyle{})
	if listTypeProbe.Err() != nil {
		t.Fatalf("list type probe: %v", listTypeProbe.Err())
	}
	listType := listTypeProbe.TypeID()
	requireOK(t, listTypeProbe.Destroy(), "destroy list probe")
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale fallback")

	readErr := errors.New("read failed")
	panicRead := errors.New("read panic")
	focusTarget, err := wenyi.NewButtonE(root, "Focus", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(300).Top(40).Width(90).Height(28), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("focus target: %v", err)
	}
	beforeChildren := childCount(t, root)
	badStyle := stylePtr(wenyi.NewStyle().Width(float32(math.NaN())))
	badIndexHigh, badIndexNegative, badIndexDisabled := 2, -1, 1
	invalidCases := []struct {
		name string
		opts SelectOptions
		want wenyi.Status
	}{
		{"base debug NUL", SelectOptions{BaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"base a11y role", SelectOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"root base", SelectOptions{RootBaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"overlay base", SelectOptions{OverlayBaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"list base", SelectOptions{ListBaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"placeholder NUL", SelectOptions{Placeholder: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"value utf8", SelectOptions{Value: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"placement invalid", SelectOptions{Placement: wenyi.PopupPlacement(99)}, wenyi.StatusInvalidArgument},
		{"offset NaN", SelectOptions{OffsetX: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"collision negative", SelectOptions{CollisionPadding: -1}, wenyi.StatusInvalidArgument},
		{"arrow NaN", SelectOptions{ArrowSize: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"list height negative", SelectOptions{ListHeight: -1}, wenyi.StatusInvalidArgument},
		{"list height NaN", SelectOptions{ListHeight: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"item height zero explicit negative", SelectOptions{ItemHeight: -2}, wenyi.StatusInvalidArgument},
		{"option empty label", SelectOptions{Options: []SelectOption{{Label: ""}}}, wenyi.StatusInvalidArgument},
		{"option label NUL", SelectOptions{Options: []SelectOption{{Label: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"option value utf8", SelectOptions{Options: []SelectOption{{Label: "ok", Value: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"selected index high", SelectOptions{Options: []SelectOption{{Label: "x"}}, SelectedIndex: &badIndexHigh}, wenyi.StatusInvalidArgument},
		{"selected index negative", SelectOptions{Options: []SelectOption{{Label: "x"}}, SelectedIndex: &badIndexNegative}, wenyi.StatusInvalidArgument},
		{"selected index disabled", SelectOptions{
			Options:       []SelectOption{{Label: "enabled"}, {Label: "disabled", Disabled: true}},
			SelectedIndex: &badIndexDisabled,
		}, wenyi.StatusInvalidState},
		{"return focus cross", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocus: cross}, wenyi.StatusInvalidHandle},
		{"return focus foreign", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocus: foreign}, wenyi.StatusInvalidHandle},
		{"return focus stale", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocus: stale}, wenyi.StatusInvalidHandle},
		{"fallback cross", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocusFallback: cross}, wenyi.StatusInvalidHandle},
		{"fallback foreign", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocusFallback: foreign}, wenyi.StatusInvalidHandle},
		{"fallback stale", SelectOptions{Options: []SelectOption{{Label: "x"}}, ReturnFocusFallback: stale}, wenyi.StatusInvalidHandle},
		{"controlled missing read", SelectOptions{Controlled: &Binding[string]{Write: func(string) error { return nil }}}, wenyi.StatusInvalidState},
		{"controlled missing write", SelectOptions{Controlled: &Binding[string]{Read: func() (string, error) { return "x", nil }}}, wenyi.StatusInvalidState},
		{"controlled read panic", SelectOptions{Controlled: &Binding[string]{
			Read:  func() (string, error) { panic(panicRead) },
			Write: func(string) error { return nil },
		}}, wenyi.StatusInvalidState},
		{"initial missing value", SelectOptions{Options: []SelectOption{{Label: "One", Value: "one"}}, Value: "missing"}, wenyi.StatusInvalidArgument},
		{"initial disabled value", SelectOptions{
			Options: []SelectOption{{Label: "One", Value: "one", Disabled: true}},
			Value:   "one",
		}, wenyi.StatusInvalidState},
		{"invalid root style cleanup", SelectOptions{
			Options:         []SelectOption{{Label: "One", Value: "one"}},
			RootBaseOptions: BaseOptions{Style: badStyle},
		}, wenyi.StatusInvalidArgument},
	}
	if _, err := NewSelect(nil, SelectOptions{}); err == nil {
		t.Fatal("NewSelect(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewSelect(root, SelectOptions{Controlled: &Binding[string]{
		Read:  func() (string, error) { return "", readErr },
		Write: func(string) error { return nil },
	}}); !errors.Is(err, readErr) {
		t.Fatalf("controlled read error = %v, want errors.Is(%v)", err, readErr)
	}
	if childCount(t, root) != beforeChildren {
		t.Fatalf("controlled read error leaked parent nodes: %d, want %d", childCount(t, root), beforeChildren)
	}
	for _, tc := range invalidCases {
		if _, err := NewSelect(root, tc.opts); err == nil {
			t.Fatalf("NewSelect %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewSelect %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
	}

	triggerBackground := wenyi.RGB(244, 249, 244)
	triggerBase := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Width(220).
		Height(36).
		PaddingHV(6, 10).
		Radius(4).
		Background(triggerBackground).
		Border(1, wenyi.RGB(120, 140, 120))
	triggerRecipe := Recipe{
		Base: triggerBase,
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 30, 20)).Wrap(false),
		States: StateStyles{
			Hover:    triggerBase.Background(wenyi.RGB(236, 244, 236)),
			Focus:    triggerBase.Border(2, wenyi.RGB(40, 90, 160)),
			Disabled: triggerBase.Opacity(0.5),
			Error:    triggerBase.Border(2, wenyi.RGB(180, 40, 40)),
		},
	}
	listBackground := wenyi.RGB(248, 248, 252)
	listBase := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(220).
		Height(180).
		Radius(4).
		Background(listBackground).
		Border(1, wenyi.RGB(130, 130, 145))
	listRecipe := Recipe{
		Base: listBase,
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(15, 15, 25)).Wrap(false),
	}
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		Position(wenyi.PositionAbsolute).
		Left(40).Top(50).Width(220).Height(36)

	controlledValue := "one"
	readCount, writeCount := 0, 0
	controlled := &Binding[string]{
		Read: func() (string, error) {
			readCount++
			return controlledValue, nil
		},
		Write: func(value string) error {
			writeCount++
			controlledValue = value
			return nil
		},
	}
	var changes []string
	var callbackErrors []error
	selection, err := NewSelect(root, SelectOptions{
		Options: []SelectOption{
			{Label: "One", Value: "one"},
			{Label: "Two", Value: "two", Disabled: true},
			{Label: "Three"},
			{Label: "Four", Value: "four"},
		},
		Value:            "ignored-by-controlled",
		Placeholder:      "Pick one",
		Placement:        wenyi.PopupPlacementBottomStart,
		OffsetX:          2,
		OffsetY:          4,
		CollisionPadding: 6,
		ListHeight:       120,
		ItemHeight:       30,
		OverlayZ:         88,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		ScrollLock:       true,
		ReturnFocus:      focusTarget,
		Recipe:           &triggerRecipe,
		BaseOptions: BaseOptions{
			DebugName: "select-trigger",
			A11y: A11yOptions{
				Description: "Choose one value",
			},
		},
		RootBaseOptions: BaseOptions{
			DebugName: "select-root",
			Style:     &rootStyle,
		},
		OverlayBaseOptions: BaseOptions{DebugName: "select-popup"},
		ListBaseOptions: BaseOptions{
			DebugName: "select-list",
			Recipe:    &listRecipe,
		},
		Controlled: controlled,
		OnChange:   func(value string) { changes = append(changes, value) },
		OnError:    func(err error) { callbackErrors = append(callbackErrors, err) },
	})
	if err != nil {
		t.Fatalf("NewSelect: %v", err)
	}
	if selection == nil || selection.Root == nil || selection.Trigger == nil ||
		selection.Popup == nil || selection.Overlay == nil || selection.List == nil {
		t.Fatalf("Select shape invalid: %+v", selection)
	}
	if readCount != 1 || writeCount != 0 || len(changes) != 0 || len(callbackErrors) != 0 {
		t.Fatalf("initial controlled/callback state read=%d write=%d changes=%v errors=%v",
			readCount, writeCount, changes, callbackErrors)
	}
	if childCount(t, root) != beforeChildren+1 {
		t.Fatalf("NewSelect root children = %d, want %d", childCount(t, root), beforeChildren+1)
	}
	if selection.Root.DebugName() != "select-root" || selection.Root.TypeID() == 0 {
		t.Fatalf("Select.Root = %q type=%d", selection.Root.DebugName(), selection.Root.TypeID())
	}
	if selection.Trigger.TypeID() != buttonType || selection.Popup.Element.TypeID() != wenyi.TypePopup ||
		selection.List.TypeID() != listType || selection.Root.TypeID() == buttonType {
		t.Fatalf("Select child types root=%d trigger=%d popup=%d list=%d",
			selection.Root.TypeID(), selection.Trigger.TypeID(), selection.Popup.Element.TypeID(), selection.List.TypeID())
	}
	if selection.Trigger.Label() != "One" || selection.Trigger.DebugName() != "select-trigger" ||
		!selection.Trigger.Enabled() || selection.List.DebugName() != "select-list" ||
		selection.Popup.Element.DebugName() != "select-popup" {
		t.Fatalf("Select labels/names trigger=%q/%q enabled=%v list=%q popup=%q",
			selection.Trigger.Label(), selection.Trigger.DebugName(), selection.Trigger.Enabled(),
			selection.List.DebugName(), selection.Popup.Element.DebugName())
	}
	if selection.Trigger.Style() != triggerRecipe.Base || selection.Trigger.TextStyle() != triggerRecipe.Text ||
		selection.List.Style() != listRecipe.Base.Height(120) ||
		selection.Root.Style() != rootStyle {
		t.Fatalf("Select recipes/styles mismatch trigger=%v/%v listMatch=%v rootMatch=%v",
			selection.Trigger.Style() == triggerRecipe.Base,
			selection.Trigger.TextStyle() == triggerRecipe.Text,
			selection.List.Style() == listRecipe.Base.Height(120),
			selection.Root.Style() == rootStyle)
	}
	requireStateStyleInstalled(t, selection.Trigger, wenyi.StateHover, true)
	requireStateStyleInstalled(t, selection.Trigger, wenyi.StateFocus, true)
	triggerA11y, err := selection.Trigger.A11y()
	if err != nil || triggerA11y.Role != wenyi.A11yRoleButton || triggerA11y.Name != "One" ||
		triggerA11y.Description != "Choose one value" || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) ||
		triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("trigger a11y = %+v err=%v", triggerA11y, err)
	}
	relations, err := selection.Trigger.A11yRelations()
	if err != nil || relations.Controls != selection.Popup.Element.Handle() {
		t.Fatalf("trigger relations = %+v err=%v, want controls %#x", relations, err, selection.Popup.Element.Handle())
	}
	if h, err := selection.Popup.TriggerHandle(); err != nil || h != selection.Trigger.Handle() {
		t.Fatalf("Popup.TriggerHandle = %#x err=%v, want %#x", h, err, selection.Trigger.Handle())
	}
	if h, err := selection.Popup.AnchorHandle(); err != nil || h != selection.Trigger.Handle() {
		t.Fatalf("Popup.AnchorHandle = %#x err=%v, want %#x", h, err, selection.Trigger.Handle())
	}
	if selection.List.ItemCount() != 4 || selection.List.SelectedIndex() != 0 {
		t.Fatalf("initial List count/index = %d/%d, want 4/0", selection.List.ItemCount(), selection.List.SelectedIndex())
	}
	if index, err := selection.SelectedIndex(); err != nil || index != 0 {
		t.Fatalf("SelectedIndex = %d err=%v, want 0", index, err)
	}
	if value, err := selection.SelectedValue(); err != nil || value != "one" {
		t.Fatalf("SelectedValue = %q err=%v, want one", value, err)
	}
	if scroll, err := selection.Overlay.ScrollLock(); err != nil || !scroll {
		t.Fatalf("Select ScrollLock = %v err=%v", scroll, err)
	}
	if focusLoss, err := selection.Overlay.CloseOnFocusLoss(); err != nil || !focusLoss {
		t.Fatalf("Select CloseOnFocusLoss = %v err=%v", focusLoss, err)
	}
	if z, err := selection.Overlay.OverlayZ(); err != nil || z != 88 {
		t.Fatalf("Select OverlayZ = %d err=%v", z, err)
	}
	if handle, err := selection.Overlay.ReturnFocusHandle(); err != nil || handle != focusTarget.Handle() {
		t.Fatalf("Select ReturnFocusHandle = %#x err=%v, want %#x", handle, err, focusTarget.Handle())
	}
	if len(selection.subscriptions) != 1 || !selection.subscriptions[0].Active() {
		t.Fatalf("Select helper subscriptions = %v", selection.subscriptions)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit initial Select: %v", err)
	}
	triggerRect, err := selection.Trigger.Layout()
	if err != nil {
		t.Fatalf("trigger Layout: %v", err)
	}
	if abs32(triggerRect.X-40) > 0.5 || abs32(triggerRect.Y-50) > 0.5 ||
		abs32(triggerRect.W-220) > 0.5 || abs32(triggerRect.H-36) > 0.5 {
		t.Fatalf("trigger layout = %+v, want 40,50 220x36", triggerRect)
	}

	// Pointer trigger opens; placement follows anchor, list opens in popup.
	clickAt(t, window, triggerRect.X+triggerRect.W/2, triggerRect.Y+triggerRect.H/2)
	if open, err := selection.OpenState(); err != nil || !open {
		t.Fatalf("trigger click OpenState = %v err=%v", open, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit open Select: %v", err)
	}
	triggerA11y, err = selection.Trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("open trigger a11y = %+v err=%v", triggerA11y, err)
	}
	layer, err := selection.OverlayLayer()
	if err != nil || layer.Rank != 0 || layer.Component != selection.Popup.Element.Handle() ||
		layer.ScrollLockDepth != 1 || layer.ZIndex != 88 ||
		layer.Flags&wenyi.OverlayLayerFlagOpen == 0 {
		t.Fatalf("open Select layer = %+v err=%v", layer, err)
	}
	placement, err := selection.OverlayPlacement()
	if err != nil || placement.RequestedPlacement != wenyi.PopupPlacementBottomStart ||
		placement.Anchor != selection.Trigger.Handle() ||
		abs32(placement.AnchorRect.X-triggerRect.X) > 0.5 ||
		abs32(placement.AnchorRect.Y-triggerRect.Y) > 0.5 ||
		abs32(placement.Rect.X-triggerRect.X-2) > 1.0 ||
		abs32(placement.Rect.Y-triggerRect.Y-triggerRect.H-4-placement.Gap) > 1.0 ||
		abs32(placement.Gap-4) > 0.5 {
		t.Fatalf("Select placement = %+v err=%v trigger=%+v", placement, err, triggerRect)
	}
	listRect, err := selection.List.Layout()
	if err != nil {
		t.Fatalf("list Layout: %v", err)
	}
	if abs32(listRect.H-120) > 0.5 || abs32(listRect.W-220) > 0.5 {
		t.Fatalf("list layout = %+v, want 220x120", listRect)
	}
	pixel := capturePixel(t, window, int(listRect.X)+int(listRect.W)-8, int(listRect.Y)+8)
	requireColorNear(t, pixel, listBackground, 1, "select list surface pixel")

	// Disabled row click is ignored by native List and leaves the popup open.
	disabledRect, err := selection.List.ItemRect(1)
	if err != nil {
		t.Fatalf("disabled row rect: %v", err)
	}
	clickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2)
	if open, err := selection.OpenState(); err != nil || !open {
		t.Fatalf("disabled click OpenState = %v err=%v, want true", open, err)
	}
	if len(changes) != 0 || writeCount != 0 || selection.Trigger.Label() != "One" {
		t.Fatalf("disabled click mutated selection changes=%v write=%d label=%q",
			changes, writeCount, selection.Trigger.Label())
	}

	// Selecting an enabled row updates native label/index, controlled store,
	// callbacks, and dismisses with the programmatic reason.
	fourRect, err := selection.List.ItemRect(3)
	if err != nil {
		t.Fatalf("four row rect: %v", err)
	}
	clickAt(t, window, fourRect.X+fourRect.W/2, fourRect.Y+fourRect.H/2)
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("selection row click OpenState = %v err=%v, want false", open, err)
	}
	if selection.Trigger.Label() != "Four" || selection.List.SelectedIndex() != 3 {
		t.Fatalf("after select label=%q index=%d, want Four/3", selection.Trigger.Label(), selection.List.SelectedIndex())
	}
	if value, err := selection.SelectedValue(); err != nil || value != "four" {
		t.Fatalf("after select SelectedValue = %q err=%v, want four", value, err)
	}
	if controlledValue != "four" || writeCount != 1 || len(changes) != 1 || changes[0] != "four" {
		t.Fatalf("after select controlled=%q write=%d changes=%v", controlledValue, writeCount, changes)
	}
	if len(callbackErrors) != 0 {
		t.Fatalf("unexpected callback errors after select: %v", callbackErrors)
	}
	triggerA11y, err = selection.Trigger.A11y()
	if err != nil || triggerA11y.Name != "Four" || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("after select trigger a11y = %+v err=%v", triggerA11y, err)
	}
	if reason, err := selection.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("after select LastDismissReason = %v err=%v", reason, err)
	}
	layer, err = selection.OverlayLayer()
	if err != nil || layer.Rank != -1 || layer.ScrollLockDepth != 0 || layer.Flags&wenyi.OverlayLayerFlagOpen != 0 {
		t.Fatalf("closed Select layer = %+v err=%v", layer, err)
	}

	// Outside pointer click closes with OutsidePointer because CloseOnBackdrop.
	requireOK(t, selection.Show(), "Select Show")
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit Show: %v", err)
	}
	clickAt(t, window, 700, 520)
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("outside click OpenState = %v err=%v, want false", open, err)
	}
	if reason, err := selection.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("outside LastDismissReason = %v err=%v", reason, err)
	}

	// Escape closes because CloseOnEscape.
	requireOK(t, selection.Show(), "Select Show for Escape")
	pressKey(t, window, menuKeyEscape)
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("Escape OpenState = %v err=%v, want false", open, err)
	}
	if reason, err := selection.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("Escape LastDismissReason = %v err=%v", reason, err)
	}

	// Wrapper dismissal delegates to native veto/reason validation.
	veto := true
	requestSub, err := selection.Popup.Overlay.OnDismissRequested(func(wenyi.OverlayDismissReason) bool {
		return veto
	})
	if err != nil {
		t.Fatalf("Select OnDismissRequested: %v", err)
	}
	requireOK(t, selection.Show(), "Select Show veto")
	requireOK(t, selection.DismissWithReason(wenyi.OverlayDismissReasonEscape), "vetoed Select dismiss")
	if open, err := selection.OpenState(); err != nil || !open {
		t.Fatalf("vetoed Select OpenState = %v err=%v, want true", open, err)
	}
	requireStatus(t, selection.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	veto = false
	requireOK(t, selection.DismissWithReason(wenyi.OverlayDismissReasonEscape), "allowed Select dismiss")
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("allowed Select OpenState = %v err=%v, want false", open, err)
	}
	if reason, err := selection.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("allowed Select LastDismissReason = %v err=%v", reason, err)
	}
	if err := requestSub.Close(); err != nil {
		t.Fatalf("requestSub Close: %v", err)
	}
	requireOK(t, selection.Show(), "Select Show Close")
	requireOK(t, selection.Close(), "Select Close")
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("Select Close OpenState = %v err=%v", open, err)
	}
	requireOK(t, selection.Show(), "Select Show Hide")
	requireOK(t, selection.Hide(), "Select Hide")
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("Select Hide OpenState = %v err=%v", open, err)
	}
	requireOK(t, selection.Show(), "Select Show Dismiss")
	requireOK(t, selection.Dismiss(), "Select Dismiss")
	if open, err := selection.OpenState(); err != nil || open {
		t.Fatalf("Select Dismiss OpenState = %v err=%v", open, err)
	}

	// Programmatic selection rejects disabled/out-of-range/missing values and
	// maps value fallback Label to the native event path.
	if err := selection.SelectIndex(1); err == nil {
		t.Fatal("SelectIndex(disabled) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidState)
	}
	requireStatus(t, selection.SelectIndex(9), wenyi.StatusInvalidArgument)
	requireStatus(t, selection.SelectIndex(-1), wenyi.StatusInvalidArgument)
	requireStatus(t, selection.SelectValue("missing"), wenyi.StatusNotFound)
	requireStatus(t, selection.SelectValue("two"), wenyi.StatusInvalidState)
	if selection.Trigger.Label() != "Four" || len(changes) != 1 {
		t.Fatalf("failed programmatic selection mutated label=%q changes=%v", selection.Trigger.Label(), changes)
	}
	requireOK(t, selection.SelectValue("Three"), "SelectValue Label fallback")
	if selection.Trigger.Label() != "Three" || controlledValue != "Three" ||
		len(changes) != 2 || changes[1] != "Three" || selection.List.SelectedIndex() != 2 {
		t.Fatalf("SelectValue fallback label=%q controlled=%q changes=%v index=%d",
			selection.Trigger.Label(), controlledValue, changes, selection.List.SelectedIndex())
	}

	// Controlled write errors and OnChange panics route structured errors.
	writeFailure := errors.New("write failed")
	controlled.Write = func(value string) error {
		writeCount++
		return writeFailure
	}
	requireOK(t, selection.SelectIndex(0), "SelectIndex with write error")
	if len(callbackErrors) != 1 || callbackErrors[0] == nil ||
		!errors.Is(callbackErrors[0], writeFailure) {
		t.Fatalf("write error callbacks = %v", callbackErrors)
	}
	if len(changes) != 3 || changes[2] != "one" {
		t.Fatalf("OnChange after write error = %v", changes)
	}
	controlled.Write = func(value string) error {
		writeCount++
		controlledValue = value
		return nil
	}
	selection.onChange = func(string) { panic("onchange panic") }
	requireOK(t, selection.SelectIndex(3), "SelectIndex with OnChange panic")
	var panicErr *wenyi.Error
	if len(callbackErrors) != 2 || callbackErrors[1] == nil ||
		!errors.As(callbackErrors[1], &panicErr) || panicErr.Status != wenyi.StatusInvalidState {
		t.Fatalf("OnChange panic callbacks = %v", callbackErrors)
	}
	if selection.Trigger.Label() != "Four" || controlledValue != "four" {
		t.Fatalf("after OnChange panic label=%q controlled=%q", selection.Trigger.Label(), controlledValue)
	}
	selection.onChange = func(value string) { changes = append(changes, value) }

	// Disabled Select ignores trigger clicks; defaults and independent instance work.
	disabledSelect, err := NewSelect(root, SelectOptions{
		Options:     []SelectOption{{Label: "Alpha", Value: "alpha"}},
		Placeholder: "Locked",
		Disabled:    true,
		Placement:   wenyi.PopupPlacementBottomEnd,
		ListHeight:  60,
	})
	if err != nil {
		t.Fatalf("disabled NewSelect: %v", err)
	}
	if disabledSelect.Trigger.Enabled() || disabledSelect.Trigger.Label() != "Locked" {
		t.Fatalf("disabled Select enabled=%v label=%q", disabledSelect.Trigger.Enabled(), disabledSelect.Trigger.Label())
	}
	if disabledSelect.Trigger.Style() != PlainSelectRecipe(activePalette(nil)).Base {
		t.Fatal("disabled Select default recipe Base mismatch")
	}
	requireStateStyleInstalled(t, disabledSelect.Trigger, wenyi.StateHover, true)
	if len(disabledSelect.subscriptions) != 1 {
		t.Fatalf("disabled Select subscriptions = %d", len(disabledSelect.subscriptions))
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled Select: %v", err)
	}
	disabledRect2, err := disabledSelect.Trigger.Layout()
	if err != nil {
		t.Fatalf("disabled trigger Layout: %v", err)
	}
	clickAt(t, window, disabledRect2.X+disabledRect2.W/2, disabledRect2.Y+disabledRect2.H/2)
	if open, err := disabledSelect.OpenState(); err != nil || open {
		t.Fatalf("disabled trigger click OpenState = %v err=%v, want false", open, err)
	}
	if selection.Trigger.Label() != "Four" || disabledSelect.List.ItemCount() != 1 {
		t.Fatalf("independent selections mutated: first label=%q second count=%d",
			selection.Trigger.Label(), disabledSelect.List.ItemCount())
	}
	indexOne := 1
	indexSelection, err := NewSelect(root, SelectOptions{
		Options: []SelectOption{
			{Label: "Zero", Value: "zero"},
			{Label: "One", Value: "one", Disabled: false},
			{Label: "Two", Value: "two"},
		},
		SelectedIndex: &indexOne,
		Placeholder:   "Pick",
		ListHeight:    90,
	})
	if err != nil {
		t.Fatalf("index-selected NewSelect: %v", err)
	}
	if indexSelection.Trigger.Label() != "One" || indexSelection.List.SelectedIndex() != 1 {
		t.Fatalf("SelectedIndex selection label=%q index=%d, want One/1",
			indexSelection.Trigger.Label(), indexSelection.List.SelectedIndex())
	}
	if value, err := indexSelection.SelectedValue(); err != nil || value != "one" {
		t.Fatalf("index-selected value = %q err=%v, want one", value, err)
	}
	requireOK(t, indexSelection.Destroy(), "index-selected Select Destroy")

	// Destroy closes helper subscriptions and removes the whole native subtree.
	helperSub := selection.subscriptions[0]
	requireOK(t, selection.Destroy(), "Select Destroy")
	if selection.Root.Valid() || helperSub.Active() || len(selection.subscriptions) != 0 {
		t.Fatalf("Select Destroy rootValid=%v helperActive=%v subs=%d",
			selection.Root.Valid(), helperSub.Active(), len(selection.subscriptions))
	}
	requireOK(t, selection.Destroy(), "Select second Destroy")
	requireStatus(t, selection.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, selection.SelectIndex(0), wenyi.StatusInvalidHandle)
	if _, err := selection.SelectedValue(); err == nil {
		t.Fatal("Select.SelectedValue after Destroy should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireOK(t, disabledSelect.Destroy(), "disabled Select Destroy")
	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Select cleanup root children = %d, want %d", got, beforeChildren)
	}

	var nilSelect *Select
	for _, call := range []struct {
		name string
		fn   func() error
	}{
		{"Show", func() error { return nilSelect.Show() }},
		{"Open", func() error { return nilSelect.Open() }},
		{"Hide", func() error { return nilSelect.Hide() }},
		{"Close", func() error { return nilSelect.Close() }},
		{"Dismiss", func() error { return nilSelect.Dismiss() }},
		{"DismissWithReason", func() error {
			return nilSelect.DismissWithReason(wenyi.OverlayDismissReasonEscape)
		}},
		{"OpenState", func() error { _, err := nilSelect.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilSelect.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilSelect.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilSelect.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilSelect.OverlayInert(); return err }},
		{"SelectedIndex", func() error { _, err := nilSelect.SelectedIndex(); return err }},
		{"SelectedValue", func() error { _, err := nilSelect.SelectedValue(); return err }},
		{"SelectIndex", func() error { return nilSelect.SelectIndex(0) }},
		{"SelectValue", func() error { return nilSelect.SelectValue("x") }},
	} {
		if err := call.fn(); err == nil {
			t.Fatalf("nil Select.%s should fail", call.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	if err := nilSelect.Destroy(); err != nil {
		t.Fatalf("nil Select.Destroy = %v, want nil", err)
	}
}
