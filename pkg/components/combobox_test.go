// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestComboboxValidationFilteringSelectionCleanupAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "combobox-other", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = otherWindow.Close() })
	otherRoot := otherWindow.Root()
	if root.Handle() != otherRoot.Handle() {
		t.Fatalf("headless root handles = %#x/%#x, want collision", root.Handle(), otherRoot.Handle())
	}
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
	cross, err := wenyi.NewButtonE(otherRoot, "Cross", wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross button: %v", err)
	}
	foreign := newForeignAppElement(t)
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale fallback")

	focusTarget, err := wenyi.NewButtonE(root, "Focus", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(300).Top(40).Width(90).Height(28), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("focus target: %v", err)
	}
	readErr := errors.New("combobox read failed")
	panicRead := errors.New("combobox read panic")
	beforeChildren := childCount(t, root)
	badStyle := stylePtr(wenyi.NewStyle().Width(float32(math.NaN())))
	invalidCases := []struct {
		name string
		opts ComboboxOptions
		want wenyi.Status
	}{
		{"base debug NUL", ComboboxOptions{BaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"base a11y role", ComboboxOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"root base", ComboboxOptions{RootBaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"overlay base", ComboboxOptions{OverlayBaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"list base", ComboboxOptions{ListBaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"placeholder NUL", ComboboxOptions{Placeholder: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"value utf8", ComboboxOptions{Value: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"text NUL", ComboboxOptions{Text: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"placement invalid", ComboboxOptions{Placement: wenyi.PopupPlacement(99)}, wenyi.StatusInvalidArgument},
		{"offset NaN", ComboboxOptions{OffsetY: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"collision negative", ComboboxOptions{CollisionPadding: -1}, wenyi.StatusInvalidArgument},
		{"arrow negative", ComboboxOptions{ArrowSize: -1}, wenyi.StatusInvalidArgument},
		{"list height negative", ComboboxOptions{ListHeight: -1}, wenyi.StatusInvalidArgument},
		{"item height NaN", ComboboxOptions{ItemHeight: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"option empty label", ComboboxOptions{Options: []ComboboxOption{{Label: ""}}}, wenyi.StatusInvalidArgument},
		{"option label NUL", ComboboxOptions{Options: []ComboboxOption{{Label: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"option value utf8", ComboboxOptions{Options: []ComboboxOption{{Label: "ok", Value: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"return focus cross", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocus: cross}, wenyi.StatusInvalidHandle},
		{"return focus foreign", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocus: foreign}, wenyi.StatusInvalidHandle},
		{"return focus stale", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocus: stale}, wenyi.StatusInvalidHandle},
		{"fallback cross", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocusFallback: cross}, wenyi.StatusInvalidHandle},
		{"fallback foreign", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocusFallback: foreign}, wenyi.StatusInvalidHandle},
		{"fallback stale", ComboboxOptions{Options: []ComboboxOption{{Label: "x"}}, ReturnFocusFallback: stale}, wenyi.StatusInvalidHandle},
		{"controlled missing read", ComboboxOptions{Controlled: &Binding[string]{Write: func(string) error { return nil }}}, wenyi.StatusInvalidState},
		{"controlled missing write", ComboboxOptions{Controlled: &Binding[string]{Read: func() (string, error) { return "x", nil }}}, wenyi.StatusInvalidState},
		{"controlled read panic", ComboboxOptions{Controlled: &Binding[string]{
			Read:  func() (string, error) { panic(panicRead) },
			Write: func(string) error { return nil },
		}}, wenyi.StatusInvalidState},
		{"invalid base style cleanup", ComboboxOptions{
			Options:     []ComboboxOption{{Label: "One"}},
			BaseOptions: BaseOptions{Style: badStyle},
		}, wenyi.StatusInvalidArgument},
	}
	if _, err := NewCombobox(nil, ComboboxOptions{}); err == nil {
		t.Fatal("NewCombobox(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewCombobox(root, ComboboxOptions{Controlled: &Binding[string]{
		Read:  func() (string, error) { return "", readErr },
		Write: func(string) error { return nil },
	}}); !errors.Is(err, readErr) {
		t.Fatalf("controlled read error = %v, want errors.Is(%v)", err, readErr)
	}
	for _, tc := range invalidCases {
		if _, err := NewCombobox(root, tc.opts); err == nil {
			t.Fatalf("NewCombobox %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewCombobox %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
	}

	inputBackground := wenyi.RGB(246, 248, 255)
	inputBase := wenyi.NewStyle().
		Width(220).
		Height(36).
		PaddingHV(6, 10).
		Radius(4).
		Background(inputBackground).
		Border(1, wenyi.RGB(120, 130, 160))
	inputRecipe := InputRecipe{Recipe: Recipe{
		Base: inputBase,
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 24, 40)).Wrap(false),
		States: StateStyles{
			Hover:    inputBase.Background(wenyi.RGB(238, 242, 252)),
			Focus:    inputBase.Border(2, wenyi.RGB(40, 90, 160)),
			Disabled: inputBase.Opacity(0.5),
			Error:    inputBase.Border(2, wenyi.RGB(180, 40, 40)),
		},
	}}
	listBackground := wenyi.RGB(250, 250, 255)
	listBase := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		Width(220).
		Height(180).
		Radius(4).
		Background(listBackground).
		Border(1, wenyi.RGB(130, 130, 150))
	listRecipe := Recipe{
		Base: listBase,
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(15, 15, 25)).Wrap(false),
	}
	rootStyle := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		Position(wenyi.PositionAbsolute).
		Left(40).Top(50).Width(220).Height(36)

	controlledValue := "alpha"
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
	combo, err := NewCombobox(root, ComboboxOptions{
		Options: []ComboboxOption{
			{Label: "Alpha", Value: "alpha"},
			{Label: "Falcon", Value: "falcon"},
			{Label: "Disabled Falcon", Value: "df", Disabled: true},
			{Label: "Fox"},
		},
		Value:               "ignored-by-controlled",
		Placeholder:         "Type bird",
		Placement:           wenyi.PopupPlacementBottomStart,
		OffsetX:             2,
		OffsetY:             4,
		CollisionPadding:    6,
		OverlayZ:            89,
		CloseOnEscape:       true,
		CloseOnBackdrop:     true,
		CloseOnFocusLoss:    true,
		ScrollLock:          true,
		ReturnFocus:         focusTarget,
		ReturnFocusFallback: focusTarget,
		ListHeight:          120,
		ItemHeight:          30,
		Recipe:              &inputRecipe,
		BaseOptions: BaseOptions{
			DebugName: "combobox-input",
			A11y: A11yOptions{
				Description: "Filter birds",
			},
		},
		RootBaseOptions: BaseOptions{
			DebugName: "combobox-root",
			Style:     &rootStyle,
		},
		OverlayBaseOptions: BaseOptions{DebugName: "combobox-popup"},
		ListBaseOptions: BaseOptions{
			DebugName: "combobox-list",
			Recipe:    &listRecipe,
		},
		Controlled: controlled,
		OnChange:   func(value string) { changes = append(changes, value) },
		OnError:    func(err error) { callbackErrors = append(callbackErrors, err) },
	})
	if err != nil {
		t.Fatalf("NewCombobox: %v", err)
	}
	if combo == nil || combo.Root == nil || combo.Input == nil ||
		combo.Popup == nil || combo.Overlay == nil || combo.List == nil {
		t.Fatalf("Combobox shape invalid: %+v", combo)
	}
	if readCount != 1 || writeCount != 0 || len(changes) != 0 || len(callbackErrors) != 0 {
		t.Fatalf("initial combobox controlled/callback state read=%d write=%d changes=%v errors=%v",
			readCount, writeCount, changes, callbackErrors)
	}
	if childCount(t, root) != beforeChildren+1 {
		t.Fatalf("NewCombobox root children = %d, want %d", childCount(t, root), beforeChildren+1)
	}
	if combo.Root.DebugName() != "combobox-root" ||
		combo.Input.DebugName() != "combobox-input" ||
		combo.Popup.Element.DebugName() != "combobox-popup" ||
		combo.List.DebugName() != "combobox-list" {
		t.Fatalf("combobox names root=%q input=%q popup=%q list=%q",
			combo.Root.DebugName(), combo.Input.DebugName(), combo.Popup.Element.DebugName(), combo.List.DebugName())
	}
	if combo.Root.TypeID() == buttonType || combo.Input.TypeID() == buttonType ||
		combo.Input.TypeID() == listType || combo.Input.TypeID() == wenyi.TypePopup ||
		combo.Input.TypeID() == wenyi.TypeContextMenu ||
		combo.List.TypeID() != listType || combo.Popup.Element.TypeID() != wenyi.TypePopup {
		t.Fatalf("Combobox child types root=%d input=%d popup=%d list=%d button=%d listType=%d",
			combo.Root.TypeID(), combo.Input.TypeID(), combo.Popup.Element.TypeID(), combo.List.TypeID(), buttonType, listType)
	}
	if combo.Input.Text() != "Alpha" || combo.Input.Placeholder() != "Type bird" || !combo.Input.Enabled() {
		t.Fatalf("initial Input text=%q placeholder=%q enabled=%v",
			combo.Input.Text(), combo.Input.Placeholder(), combo.Input.Enabled())
	}
	if combo.Input.Style() != inputRecipe.Base || combo.Input.TextStyle() != inputRecipe.Text ||
		combo.List.Style() != listRecipe.Base.Height(120) || combo.Root.Style() != rootStyle {
		t.Fatalf("combobox recipe mismatch inputStyle=%v inputText=%v list=%v root=%v",
			combo.Input.Style() == inputRecipe.Base, combo.Input.TextStyle() == inputRecipe.Text,
			combo.List.Style() == listRecipe.Base.Height(120), combo.Root.Style() == rootStyle)
	}
	requireStateStyleInstalled(t, combo.Input, wenyi.StateHover, true)
	requireStateStyleInstalled(t, combo.Input, wenyi.StateFocus, true)
	inputA11y, err := combo.Input.A11y()
	if err != nil || inputA11y.Role != wenyi.A11yRoleTextInput || inputA11y.Name != "Type bird" ||
		inputA11y.Description != "Filter birds" || !inputA11y.HasFlag(wenyi.A11yFlagHasPopup) ||
		inputA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("combobox input a11y = %+v err=%v", inputA11y, err)
	}
	relations, err := combo.Input.A11yRelations()
	if err != nil || relations.Controls != combo.Popup.Element.Handle() {
		t.Fatalf("combobox input relations = %+v err=%v, want controls %#x",
			relations, err, combo.Popup.Element.Handle())
	}
	if h, err := combo.Popup.TriggerHandle(); err != nil || h != combo.Input.Handle() {
		t.Fatalf("Combobox Popup.TriggerHandle = %#x err=%v, want %#x", h, err, combo.Input.Handle())
	}
	if h, err := combo.Popup.AnchorHandle(); err != nil || h != combo.Input.Handle() {
		t.Fatalf("Combobox Popup.AnchorHandle = %#x err=%v, want %#x", h, err, combo.Input.Handle())
	}
	if scroll, err := combo.Overlay.ScrollLock(); err != nil || !scroll {
		t.Fatalf("Combobox ScrollLock = %v err=%v", scroll, err)
	}
	if focusLoss, err := combo.Overlay.CloseOnFocusLoss(); err != nil || !focusLoss {
		t.Fatalf("Combobox CloseOnFocusLoss = %v err=%v", focusLoss, err)
	}
	if z, err := combo.Overlay.OverlayZ(); err != nil || z != 89 {
		t.Fatalf("Combobox OverlayZ = %d err=%v", z, err)
	}
	if handle, err := combo.Overlay.ReturnFocusHandle(); err != nil || handle != focusTarget.Handle() {
		t.Fatalf("Combobox ReturnFocusHandle = %#x err=%v, want %#x", handle, err, focusTarget.Handle())
	}
	if handle, err := combo.Overlay.ReturnFocusFallbackHandle(); err != nil || handle != focusTarget.Handle() {
		t.Fatalf("Combobox ReturnFocusFallbackHandle = %#x err=%v, want %#x", handle, err, focusTarget.Handle())
	}
	if len(combo.subscriptions) != 2 || !combo.subscriptions[0].Active() || !combo.subscriptions[1].Active() {
		t.Fatalf("Combobox helper subscriptions = %v", combo.subscriptions)
	}
	if value, err := combo.SelectedValue(); err != nil || value != "alpha" {
		t.Fatalf("initial SelectedValue = %q err=%v, want alpha", value, err)
	}
	if text, err := combo.Text(); err != nil || text != "Alpha" {
		t.Fatalf("initial Text = %q err=%v, want Alpha", text, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit initial Combobox: %v", err)
	}
	inputRect, err := combo.Input.Layout()
	if err != nil {
		t.Fatalf("input Layout: %v", err)
	}
	if abs32(inputRect.X-40) > 0.5 || abs32(inputRect.Y-50) > 0.5 ||
		abs32(inputRect.W-220) > 0.5 || abs32(inputRect.H-36) > 0.5 {
		t.Fatalf("input layout = %+v, want 40,50 220x36", inputRect)
	}

	// Clear native input text to expose all options, click Input trigger to open,
	// and verify placement/list geometry/pixel.
	requireOK(t, combo.Input.SetText(""), "clear input text")
	clickAt(t, window, inputRect.X+inputRect.W/2, inputRect.Y+inputRect.H/2)
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("Input click OpenState = %v err=%v", open, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit open Combobox: %v", err)
	}
	inputA11y, err = combo.Input.A11y()
	if err != nil || !inputA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("open Input a11y = %+v err=%v", inputA11y, err)
	}
	layer, err := combo.OverlayLayer()
	if err != nil || layer.Rank != 0 || layer.Component != combo.Popup.Element.Handle() ||
		layer.ScrollLockDepth != 1 || layer.ZIndex != 89 ||
		layer.Flags&wenyi.OverlayLayerFlagOpen == 0 {
		t.Fatalf("open Combobox layer = %+v err=%v", layer, err)
	}
	placement, err := combo.OverlayPlacement()
	if err != nil || placement.RequestedPlacement != wenyi.PopupPlacementBottomStart ||
		placement.Anchor != combo.Input.Handle() ||
		abs32(placement.AnchorRect.X-inputRect.X) > 0.5 ||
		abs32(placement.AnchorRect.Y-inputRect.Y) > 0.5 ||
		abs32(placement.Rect.X-inputRect.X-2) > 1.0 ||
		abs32(placement.Rect.Y-inputRect.Y-inputRect.H-4-placement.Gap) > 1.0 {
		t.Fatalf("Combobox placement = %+v err=%v input=%+v", placement, err, inputRect)
	}
	if combo.List.ItemCount() != 4 {
		t.Fatalf("empty query ItemCount = %d, want 4", combo.List.ItemCount())
	}
	for index, want := range []string{"Alpha", "Falcon", "Disabled Falcon", "Fox"} {
		if got, err := combo.List.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("empty query ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	listRect, err := combo.List.Layout()
	if err != nil {
		t.Fatalf("list Layout: %v", err)
	}
	if abs32(listRect.H-120) > 0.5 || abs32(listRect.W-220) > 0.5 {
		t.Fatalf("combobox list layout = %+v, want 220x120", listRect)
	}
	pixel := capturePixel(t, window, int(listRect.X)+int(listRect.W)-8, int(listRect.Y)+8)
	requireColorNear(t, pixel, listBackground, 1, "combobox list surface pixel")

	// Live Input text filters through the List DataProvider.
	if err := window.InjectText("fa"); err != nil {
		t.Fatalf("InjectText fa: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit filtered Combobox: %v", err)
	}
	if combo.Input.Text() != "fa" {
		t.Fatalf("Input.Text after InjectText = %q, want fa", combo.Input.Text())
	}
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("after matching filter OpenState = %v err=%v, want true", open, err)
	}
	if combo.List.ItemCount() != 2 {
		t.Fatalf("fa filter count = %d, want 2", combo.List.ItemCount())
	}
	if got, err := combo.List.ItemText(0); err != nil || got != "Falcon" {
		t.Fatalf("fa item 0 = %q err=%v, want Falcon", got, err)
	}
	if got, err := combo.List.ItemText(1); err != nil || got != "Disabled Falcon" {
		t.Fatalf("fa item 1 = %q err=%v, want Disabled Falcon", got, err)
	}
	if value, err := combo.SelectedValue(); err != nil || value != "fa" {
		t.Fatalf("free-form SelectedValue = %q err=%v, want fa", value, err)
	}

	// Disabled filtered row ignores clicks.
	disabledRect, err := combo.List.ItemRect(1)
	if err != nil {
		t.Fatalf("disabled filtered row rect: %v", err)
	}
	clickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2)
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("disabled filtered click OpenState = %v err=%v, want true", open, err)
	}
	if len(changes) != 0 || writeCount != 0 || combo.Input.Text() != "fa" {
		t.Fatalf("disabled filtered click mutated state changes=%v writes=%d text=%q",
			changes, writeCount, combo.Input.Text())
	}

	// Selecting an enabled filtered row updates native text, writes the
	// controlled value via Binding, calls OnChange and closes the Popup.
	falconRect, err := combo.List.ItemRect(0)
	if err != nil {
		t.Fatalf("Falcon row rect: %v", err)
	}
	clickAt(t, window, falconRect.X+falconRect.W/2, falconRect.Y+falconRect.H/2)
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Falcon selection OpenState = %v err=%v, want false", open, err)
	}
	if combo.Input.Text() != "Falcon" {
		t.Fatalf("Input.Text after Falcon selection = %q, want Falcon", combo.Input.Text())
	}
	if controlledValue != "falcon" || writeCount != 1 || len(changes) != 1 || changes[0] != "falcon" {
		t.Fatalf("Falcon selection controlled=%q writes=%d changes=%v", controlledValue, writeCount, changes)
	}
	if len(callbackErrors) != 0 {
		t.Fatalf("unexpected callback errors after Falcon selection: %v", callbackErrors)
	}
	if value, err := combo.SelectedValue(); err != nil || value != "falcon" {
		t.Fatalf("SelectedValue after Falcon = %q err=%v, want falcon", value, err)
	}
	if reason, err := combo.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("Falcon LastDismissReason = %v err=%v", reason, err)
	}
	inputA11y, err = combo.Input.A11y()
	if err != nil || inputA11y.HasFlag(wenyi.A11yFlagExpanded) || !inputA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("closed Input a11y = %+v err=%v", inputA11y, err)
	}

	// Reopen, replace native text with a zero-match query: List empties and
	// Popup hides; typing a matching query while closed reopens Popup.
	requireOK(t, combo.Show(), "Combobox Show for zero-match")
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit Show for zero-match: %v", err)
	}
	requireOK(t, combo.Input.Focus(), "focus Input for zero-match typing")
	requireOK(t, combo.Input.SetSelectionRange(0, int64(len("Falcon"))), "select all for replacement")
	if err := window.InjectText("zz"); err != nil {
		t.Fatalf("InjectText zz: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit zero-match: %v", err)
	}
	if combo.Input.Text() != "zz" {
		t.Fatalf("Input.Text after replacement = %q, want zz", combo.Input.Text())
	}
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("zero-match OpenState = %v err=%v, want false", open, err)
	}
	if combo.List.ItemCount() != 0 {
		t.Fatalf("zero-match ItemCount = %d, want 0", combo.List.ItemCount())
	}
	if value, err := combo.SelectedValue(); err != nil || value != "zz" {
		t.Fatalf("free-form SelectedValue after zz = %q err=%v", value, err)
	}
	if value, err := combo.Text(); err != nil || value != "zz" {
		t.Fatalf("Text after zz = %q err=%v", value, err)
	}
	if len(changes) != 1 || writeCount != 1 {
		t.Fatalf("free typing mutated binding changes=%v writes=%d", changes, writeCount)
	}
	requireOK(t, combo.Input.Focus(), "focus Input for matching typing")
	requireOK(t, combo.Input.SetSelectionRange(0, int64(len("zz"))), "select all zz")
	if err := window.InjectText("fo"); err != nil {
		t.Fatalf("InjectText fo: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit matching reopen: %v", err)
	}
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("matching typed OpenState = %v err=%v, want true", open, err)
	}
	if combo.List.ItemCount() != 1 {
		t.Fatalf("fo filter count = %d, want 1", combo.List.ItemCount())
	}
	if got, err := combo.List.ItemText(0); err != nil || got != "Fox" {
		t.Fatalf("fo item0 = %q err=%v, want Fox", got, err)
	}
	foxRect, err := combo.List.ItemRect(0)
	if err != nil {
		t.Fatalf("Fox row rect: %v", err)
	}
	clickAt(t, window, foxRect.X+foxRect.W/2, foxRect.Y+foxRect.H/2)
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Fox selection OpenState = %v err=%v, want false", open, err)
	}
	if combo.Input.Text() != "Fox" || controlledValue != "Fox" || len(changes) != 2 || changes[1] != "Fox" {
		t.Fatalf("Fox selection text=%q controlled=%q changes=%v",
			combo.Input.Text(), controlledValue, changes)
	}
	if value, err := combo.SelectedValue(); err != nil || value != "Fox" {
		t.Fatalf("SelectedValue after Fox = %q err=%v, want Fox", value, err)
	}

	// Programmatic SelectValue/SelectIndex use filtered native rows and reject
	// disabled/missing/out-of-range requests.
	requireOK(t, combo.SelectValue("alpha"), "SelectValue alpha")
	if combo.Input.Text() != "Alpha" || controlledValue != "alpha" ||
		len(changes) != 3 || changes[2] != "alpha" {
		t.Fatalf("SelectValue alpha text=%q controlled=%q changes=%v",
			combo.Input.Text(), controlledValue, changes)
	}
	requireStatus(t, combo.SelectValue("df"), wenyi.StatusInvalidState)
	requireStatus(t, combo.SelectValue("missing"), wenyi.StatusNotFound)
	requireStatus(t, combo.SelectIndex(99), wenyi.StatusInvalidArgument)
	requireStatus(t, combo.SelectIndex(-1), wenyi.StatusInvalidArgument)
	requireOK(t, combo.Input.SetText(""), "clear input for filtered SelectIndex")
	requireStatus(t, combo.SelectIndex(2), wenyi.StatusInvalidState)
	requireOK(t, combo.Input.SetText("fo"), "set input fo for filtered SelectIndex")
	requireOK(t, combo.SelectIndex(0), "filtered SelectIndex 0 Fox")
	if combo.Input.Text() != "Fox" || controlledValue != "Fox" || len(changes) != 4 || changes[3] != "Fox" {
		t.Fatalf("filtered SelectIndex result text=%q controlled=%q changes=%v",
			combo.Input.Text(), controlledValue, changes)
	}

	// Controlled write failures and OnChange panics route structured errors.
	writeFailure := errors.New("combobox write failed")
	controlled.Write = func(value string) error {
		writeCount++
		return writeFailure
	}
	requireOK(t, combo.SelectValue("falcon"), "SelectValue with write failure")
	if len(callbackErrors) != 1 || callbackErrors[0] == nil || !errors.Is(callbackErrors[0], writeFailure) {
		t.Fatalf("combobox write error callbacks = %v", callbackErrors)
	}
	if len(changes) != 5 || changes[4] != "falcon" {
		t.Fatalf("OnChange after write failure = %v", changes)
	}
	controlled.Write = func(value string) error {
		writeCount++
		controlledValue = value
		return nil
	}
	combo.onChange = func(string) { panic("combobox onchange panic") }
	requireOK(t, combo.SelectValue("alpha"), "SelectValue with OnChange panic")
	var panicErr *wenyi.Error
	if len(callbackErrors) != 2 || callbackErrors[1] == nil ||
		!errors.As(callbackErrors[1], &panicErr) || panicErr.Status != wenyi.StatusInvalidState {
		t.Fatalf("combobox OnChange panic callbacks = %v", callbackErrors)
	}
	if combo.Input.Text() != "Alpha" || controlledValue != "alpha" {
		t.Fatalf("after OnChange panic text=%q controlled=%q", combo.Input.Text(), controlledValue)
	}
	combo.onChange = func(value string) { changes = append(changes, value) }

	// Dismissal policies/wrappers: Escape, outside backdrop, veto, close/hide/dismiss.
	requireOK(t, combo.Show(), "Combobox Show Escape")
	pressKey(t, window, menuKeyEscape)
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Combobox Escape OpenState = %v err=%v, want false", open, err)
	}
	if reason, err := combo.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("Combobox Escape LastDismissReason = %v err=%v", reason, err)
	}
	requireOK(t, combo.Show(), "Combobox Show outside")
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit Show outside: %v", err)
	}
	clickAt(t, window, 700, 520)
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Combobox outside OpenState = %v err=%v, want false", open, err)
	}
	if reason, err := combo.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("Combobox outside LastDismissReason = %v err=%v", reason, err)
	}
	veto := true
	requestSub, err := combo.Overlay.OnDismissRequested(func(wenyi.OverlayDismissReason) bool { return veto })
	if err != nil {
		t.Fatalf("Combobox OnDismissRequested: %v", err)
	}
	requireOK(t, combo.Show(), "Combobox Show veto")
	requireOK(t, combo.DismissWithReason(wenyi.OverlayDismissReasonEscape), "vetoed Combobox dismiss")
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("vetoed Combobox OpenState = %v err=%v, want true", open, err)
	}
	requireStatus(t, combo.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	veto = false
	requireOK(t, combo.DismissWithReason(wenyi.OverlayDismissReasonEscape), "allowed Combobox dismiss")
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("allowed Combobox OpenState = %v err=%v, want false", open, err)
	}
	if err := requestSub.Close(); err != nil {
		t.Fatalf("combobox requestSub Close: %v", err)
	}
	requireOK(t, combo.Show(), "Combobox Show Close")
	requireOK(t, combo.Close(), "Combobox Close")
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Combobox Close OpenState = %v err=%v", open, err)
	}
	requireOK(t, combo.Show(), "Combobox Show Hide")
	requireOK(t, combo.Hide(), "Combobox Hide")
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Combobox Hide OpenState = %v err=%v", open, err)
	}
	requireOK(t, combo.Show(), "Combobox Show Dismiss")
	requireOK(t, combo.Dismiss(), "Combobox Dismiss")
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("Combobox Dismiss OpenState = %v err=%v", open, err)
	}

	// Trigger pointer toggles open/closed, independent disabled instance and default recipe.
	clickAt(t, window, inputRect.X+inputRect.W/2, inputRect.Y+inputRect.H/2)
	if open, err := combo.OpenState(); err != nil || !open {
		t.Fatalf("second trigger click open = %v err=%v, want true", open, err)
	}
	clickAt(t, window, inputRect.X+inputRect.W/2, inputRect.Y+inputRect.H/2)
	if open, err := combo.OpenState(); err != nil || open {
		t.Fatalf("toggle trigger click open = %v err=%v, want false", open, err)
	}
	disabledCombo, err := NewCombobox(root, ComboboxOptions{
		Options:     []ComboboxOption{{Label: "Alpha", Value: "alpha"}},
		Placeholder: "Locked",
		Disabled:    true,
		ListHeight:  60,
	})
	if err != nil {
		t.Fatalf("disabled NewCombobox: %v", err)
	}
	if disabledCombo.Input.Enabled() || disabledCombo.Input.Placeholder() != "Locked" ||
		disabledCombo.Input.Style() != PlainComboboxRecipe(activePalette(nil)).Base {
		t.Fatalf("disabled Combobox enabled=%v placeholder=%q or default recipe mismatch",
			disabledCombo.Input.Enabled(), disabledCombo.Input.Placeholder())
	}
	requireStateStyleInstalled(t, disabledCombo.Input, wenyi.StateFocus, true)
	requireStateStyleInstalled(t, disabledCombo.Input, wenyi.StateDisabled, true)
	if len(disabledCombo.subscriptions) != 2 {
		t.Fatalf("disabled Combobox subscriptions = %d, want 2", len(disabledCombo.subscriptions))
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled Combobox: %v", err)
	}
	disabledInputRect, err := disabledCombo.Input.Layout()
	if err != nil {
		t.Fatalf("disabled combobox input Layout: %v", err)
	}
	clickAt(t, window, disabledInputRect.X+disabledInputRect.W/2, disabledInputRect.Y+disabledInputRect.H/2)
	if open, err := disabledCombo.OpenState(); err != nil || open {
		t.Fatalf("disabled Combobox click OpenState = %v err=%v, want false", open, err)
	}
	if combo.Input.Text() != "Alpha" || disabledCombo.Input.Text() != "" {
		t.Fatalf("independent combobox text mutated first=%q second=%q",
			combo.Input.Text(), disabledCombo.Input.Text())
	}
	emptyCombo, err := NewCombobox(root, ComboboxOptions{Placeholder: "Empty", ListHeight: 60})
	if err != nil {
		t.Fatalf("empty NewCombobox: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit empty Combobox: %v", err)
	}
	emptyRect, err := emptyCombo.Input.Layout()
	if err != nil {
		t.Fatalf("empty Combobox Layout: %v", err)
	}
	clickAt(t, window, emptyRect.X+emptyRect.W/2, emptyRect.Y+emptyRect.H/2)
	if open, err := emptyCombo.OpenState(); err != nil || !open {
		t.Fatalf("empty Combobox trigger open = %v err=%v, want true", open, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit open empty Combobox: %v", err)
	}
	if emptyCombo.List.ItemCount() != 0 {
		t.Fatalf("empty Combobox ItemCount = %d, want 0", emptyCombo.List.ItemCount())
	}
	if err := window.InjectText("x"); err != nil {
		t.Fatalf("empty Combobox InjectText x: %v", err)
	}
	if open, err := emptyCombo.OpenState(); err != nil || open {
		t.Fatalf("empty Combobox after typing open = %v err=%v, want false", open, err)
	}
	if emptyCombo.Input.Text() != "x" || combo.Input.Text() != "Alpha" {
		t.Fatalf("empty combobox typing mutated text empty=%q first=%q",
			emptyCombo.Input.Text(), combo.Input.Text())
	}
	requireOK(t, emptyCombo.Destroy(), "empty Combobox Destroy")

	// Destroy releases both helper subscriptions and removes the native subtree.
	subs := append([]*wenyi.Subscription(nil), combo.subscriptions...)
	requireOK(t, combo.Destroy(), "Combobox Destroy")
	if combo.Root.Valid() || len(combo.subscriptions) != 0 {
		t.Fatalf("Combobox Destroy rootValid=%v subs=%d", combo.Root.Valid(), len(combo.subscriptions))
	}
	for i, sub := range subs {
		if sub.Active() {
			t.Fatalf("Combobox helper subscription %d still active after Destroy", i)
		}
	}
	requireOK(t, combo.Destroy(), "Combobox second Destroy")
	requireStatus(t, combo.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, combo.SelectIndex(0), wenyi.StatusInvalidHandle)
	if _, err := combo.Text(); err == nil {
		t.Fatal("Combobox.Text after Destroy should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireOK(t, disabledCombo.Destroy(), "disabled Combobox Destroy")
	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Combobox cleanup root children = %d, want %d", got, beforeChildren)
	}

	var nilCombo *Combobox
	for _, call := range []struct {
		name string
		fn   func() error
	}{
		{"Show", func() error { return nilCombo.Show() }},
		{"Open", func() error { return nilCombo.Open() }},
		{"Hide", func() error { return nilCombo.Hide() }},
		{"Close", func() error { return nilCombo.Close() }},
		{"Dismiss", func() error { return nilCombo.Dismiss() }},
		{"DismissWithReason", func() error {
			return nilCombo.DismissWithReason(wenyi.OverlayDismissReasonEscape)
		}},
		{"OpenState", func() error { _, err := nilCombo.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilCombo.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilCombo.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilCombo.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilCombo.OverlayInert(); return err }},
		{"Text", func() error { _, err := nilCombo.Text(); return err }},
		{"SelectedValue", func() error { _, err := nilCombo.SelectedValue(); return err }},
		{"SelectIndex", func() error { return nilCombo.SelectIndex(0) }},
		{"SelectValue", func() error { return nilCombo.SelectValue("x") }},
	} {
		if err := call.fn(); err == nil {
			t.Fatalf("nil Combobox.%s should fail", call.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	if err := nilCombo.Destroy(); err != nil {
		t.Fatalf("nil Combobox.Destroy = %v, want nil", err)
	}
}
