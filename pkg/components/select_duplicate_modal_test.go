// SPDX-License-Identifier: Apache-2.0

package components

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSelectDuplicateOptionValues(t *testing.T) {
	_, _, root := newTestWindow(t)
	beforeChildren := childCount(t, root)

	disabledFirst := []SelectOption{
		{Label: "Old", Value: "v", Disabled: true},
		{Label: "New", Value: "v"},
	}
	enabledFirst := []SelectOption{
		{Label: "First", Value: "v"},
		{Label: "Second", Value: "v", Disabled: true},
	}
	checkState := func(name string, selection *Select, wantLabel string, wantIndex int, wantValue string) {
		t.Helper()
		if selection.Trigger.Label() != wantLabel || selection.List.SelectedIndex() != int64(wantIndex) {
			t.Fatalf("%s label/index = %q/%d, want %q/%d",
				name, selection.Trigger.Label(), selection.List.SelectedIndex(), wantLabel, wantIndex)
		}
		value, err := selection.SelectedValue()
		if err != nil || value != wantValue {
			t.Fatalf("%s SelectedValue = %q err=%v, want %q", name, value, err, wantValue)
		}
	}

	// Disabled-first duplicate: initial Value picks the later enabled match.
	initial, err := NewSelect(root, SelectOptions{
		Options:     disabledFirst,
		Value:       "v",
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("disabled-first initial Value: %v", err)
	}
	checkState("disabled-first initial Value", initial, "New", 1, "v")
	requireOK(t, initial.Destroy(), "disabled-first initial Destroy")

	// Disabled-first duplicate: Controlled initial read picks enabled match.
	reads, writes := 0, 0
	controlledInitial, err := NewSelect(root, SelectOptions{
		Options: disabledFirst,
		Controlled: &Binding[string]{
			Read: func() (string, error) {
				reads++
				return "v", nil
			},
			Write: func(string) error {
				writes++
				return nil
			},
		},
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("disabled-first Controlled initial: %v", err)
	}
	checkState("disabled-first Controlled initial", controlledInitial, "New", 1, "v")
	if reads != 1 || writes != 0 {
		t.Fatalf("disabled-first Controlled initial read/write = %d/%d, want 1/0", reads, writes)
	}
	requireOK(t, controlledInitial.Destroy(), "disabled-first Controlled initial Destroy")

	// SelectValue skips the disabled duplicate, writes the enabled duplicate,
	// and rejects direct disabled index / missing value without mutation.
	state := ""
	writeCount := 0
	var changes []string
	byValue, err := NewSelect(root, SelectOptions{
		Options: disabledFirst,
		Controlled: &Binding[string]{
			Read: func() (string, error) { return state, nil },
			Write: func(value string) error {
				writeCount++
				state = value
				return nil
			},
		},
		OnChange:    func(value string) { changes = append(changes, value) },
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("disabled-first SelectValue fixture: %v", err)
	}
	checkState("disabled-first unselected", byValue, "Pick", -1, "")
	requireOK(t, byValue.SelectValue("v"), "disabled-first SelectValue")
	checkState("disabled-first SelectValue", byValue, "New", 1, "v")
	if state != "v" || writeCount != 1 || len(changes) != 1 || changes[0] != "v" {
		t.Fatalf("disabled-first SelectValue controlled=%q writes=%d changes=%v",
			state, writeCount, changes)
	}
	requireStatus(t, byValue.SelectIndex(0), wenyi.StatusInvalidState)
	requireStatus(t, byValue.SelectValue("missing"), wenyi.StatusNotFound)
	checkState("disabled-first rejected mutations", byValue, "New", 1, "v")
	if state != "v" || writeCount != 1 || len(changes) != 1 {
		t.Fatalf("rejected mutations changed controlled=%q writes=%d changes=%v",
			state, writeCount, changes)
	}
	requireOK(t, byValue.SelectIndex(1), "disabled-first enabled duplicate index")
	checkState("disabled-first enabled duplicate index", byValue, "New", 1, "v")
	if state != "v" || writeCount != 2 || len(changes) != 2 || changes[1] != "v" {
		t.Fatalf("enabled duplicate index controlled=%q writes=%d changes=%v",
			state, writeCount, changes)
	}
	requireOK(t, byValue.Destroy(), "disabled-first SelectValue Destroy")

	// Enabled-first duplicate: initial Value, Controlled read and SelectValue
	// choose the first enabled match even when a disabled duplicate follows.
	enabledInitial, err := NewSelect(root, SelectOptions{
		Options:     enabledFirst,
		Value:       "v",
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("enabled-first initial Value: %v", err)
	}
	checkState("enabled-first initial Value", enabledInitial, "First", 0, "v")
	requireOK(t, enabledInitial.Destroy(), "enabled-first initial Destroy")

	reads, writes = 0, 0
	enabledControlled, err := NewSelect(root, SelectOptions{
		Options: enabledFirst,
		Controlled: &Binding[string]{
			Read: func() (string, error) {
				reads++
				return "v", nil
			},
			Write: func(string) error {
				writes++
				return nil
			},
		},
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("enabled-first Controlled initial: %v", err)
	}
	checkState("enabled-first Controlled initial", enabledControlled, "First", 0, "v")
	if reads != 1 || writes != 0 {
		t.Fatalf("enabled-first Controlled initial read/write = %d/%d, want 1/0", reads, writes)
	}
	requireOK(t, enabledControlled.Destroy(), "enabled-first Controlled initial Destroy")

	state = ""
	writeCount = 0
	changes = nil
	enabledByValue, err := NewSelect(root, SelectOptions{
		Options: enabledFirst,
		Controlled: &Binding[string]{
			Read: func() (string, error) { return state, nil },
			Write: func(value string) error {
				writeCount++
				state = value
				return nil
			},
		},
		OnChange:    func(value string) { changes = append(changes, value) },
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("enabled-first SelectValue fixture: %v", err)
	}
	requireOK(t, enabledByValue.SelectValue("v"), "enabled-first SelectValue")
	checkState("enabled-first SelectValue", enabledByValue, "First", 0, "v")
	if state != "v" || writeCount != 1 || len(changes) != 1 || changes[0] != "v" {
		t.Fatalf("enabled-first SelectValue controlled=%q writes=%d changes=%v",
			state, writeCount, changes)
	}
	requireStatus(t, enabledByValue.SelectIndex(1), wenyi.StatusInvalidState)
	checkState("enabled-first disabled index", enabledByValue, "First", 0, "v")
	requireOK(t, enabledByValue.SelectIndex(0), "enabled-first enabled index")
	if state != "v" || writeCount != 2 || len(changes) != 2 || changes[1] != "v" {
		t.Fatalf("enabled-first SelectIndex controlled=%q writes=%d changes=%v",
			state, writeCount, changes)
	}
	requireOK(t, enabledByValue.Destroy(), "enabled-first SelectValue Destroy")

	// Mixed Label-fallback and explicit-Value duplicates prefer the first
	// enabled match for both value shapes.
	for _, tc := range []struct {
		name    string
		options []SelectOption
		value   string
	}{
		{
			name: "disabled Label fallback then enabled explicit Value",
			options: []SelectOption{
				{Label: "v", Disabled: true},
				{Label: "Enabled", Value: "v"},
			},
			value: "v",
		},
		{
			name: "disabled explicit Value then enabled Label fallback",
			options: []SelectOption{
				{Label: "Old", Value: "v", Disabled: true},
				{Label: "v"},
			},
			value: "v",
		},
		{
			name: "disabled duplicate Label then enabled duplicate Label",
			options: []SelectOption{
				{Label: "Same", Disabled: true},
				{Label: "Same"},
			},
			value: "Same",
		},
	} {
		selection, err := NewSelect(root, SelectOptions{
			Options:     tc.options,
			Value:       tc.value,
			Placeholder: "Pick",
			ListHeight:  90,
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if selection.Trigger.Label() != tc.options[1].Label || selection.List.SelectedIndex() != 1 {
			t.Fatalf("%s label/index = %q/%d, want %q/1",
				tc.name, selection.Trigger.Label(), selection.List.SelectedIndex(), tc.options[1].Label)
		}
		if value, err := selection.SelectedValue(); err != nil || value != tc.value {
			t.Fatalf("%s SelectedValue = %q err=%v, want %q", tc.name, value, err, tc.value)
		}
		requireOK(t, selection.Destroy(), tc.name+" Destroy")
	}

	// All-disabled duplicates: initial Value, Controlled initial read,
	// SelectValue and SelectIndex report StatusInvalidState; missing SelectValue
	// still reports StatusNotFound; failed constructors leak no nodes.
	allDisabled := []SelectOption{
		{Label: "Old", Value: "v", Disabled: true},
		{Label: "Old2", Value: "v", Disabled: true},
	}
	if _, err := NewSelect(root, SelectOptions{
		Options:     allDisabled,
		Value:       "v",
		Placeholder: "Pick",
	}); err == nil {
		t.Fatal("all-disabled initial Value should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidState)
	}
	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("all-disabled initial Value leaked nodes: %d -> %d", beforeChildren, got)
	}
	reads, writes = 0, 0
	if _, err := NewSelect(root, SelectOptions{
		Options: allDisabled,
		Controlled: &Binding[string]{
			Read: func() (string, error) {
				reads++
				return "v", nil
			},
			Write: func(string) error {
				writes++
				return nil
			},
		},
		Placeholder: "Pick",
	}); err == nil {
		t.Fatal("all-disabled Controlled initial should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidState)
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("all-disabled Controlled initial read/write = %d/%d, want 1/0", reads, writes)
	}
	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("all-disabled Controlled initial leaked nodes: %d -> %d", beforeChildren, got)
	}
	allSelection, err := NewSelect(root, SelectOptions{
		Options:     allDisabled,
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("all-disabled unselected NewSelect: %v", err)
	}
	checkState("all-disabled unselected", allSelection, "Pick", -1, "")
	requireStatus(t, allSelection.SelectValue("v"), wenyi.StatusInvalidState)
	requireStatus(t, allSelection.SelectValue("missing"), wenyi.StatusNotFound)
	requireStatus(t, allSelection.SelectIndex(0), wenyi.StatusInvalidState)
	requireStatus(t, allSelection.SelectIndex(1), wenyi.StatusInvalidState)
	checkState("all-disabled rejected mutations", allSelection, "Pick", -1, "")
	requireOK(t, allSelection.Destroy(), "all-disabled unselected Destroy")

	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Select duplicate fixtures leaked root children: %d, want %d", got, beforeChildren)
	}
}

func TestSelectModalFocusTrapLayerFlags(t *testing.T) {
	_, window, root := newTestWindow(t)
	beforeChildren := childCount(t, root)

	// Default Select (Modal/FocusTrap false) still maps close/scroll policies.
	defaultSelect, err := NewSelect(root, SelectOptions{
		Options:          []SelectOption{{Label: "One", Value: "one"}},
		Value:            "one",
		ScrollLock:       true,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		ListHeight:       60,
	})
	if err != nil {
		t.Fatalf("default NewSelect: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit default Select")
	requireOK(t, defaultSelect.Show(), "default Select Show")
	requireOK(t, window.Commit(true), "Commit default Select open")
	if modal, err := defaultSelect.Overlay.Modal(); err != nil || modal {
		t.Fatalf("default Select Modal = %v err=%v, want false", modal, err)
	}
	if trap, err := defaultSelect.Overlay.FocusTrap(); err != nil || trap {
		t.Fatalf("default Select FocusTrap = %v err=%v, want false", trap, err)
	}
	defaultLayer, err := defaultSelect.OverlayLayer()
	if err != nil {
		t.Fatalf("default Select OverlayLayer: %v", err)
	}
	requiredDefault := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if defaultLayer.Flags&requiredDefault != requiredDefault ||
		defaultLayer.Flags&(wenyi.OverlayLayerFlagModal|wenyi.OverlayLayerFlagFocusTrap) != 0 ||
		defaultLayer.Component != defaultSelect.Popup.Element.Handle() ||
		defaultLayer.TypeID != wenyi.TypePopup || defaultLayer.Anchor != defaultSelect.Trigger.Handle() ||
		defaultLayer.Rank != 0 || defaultLayer.ScrollLockDepth != 1 {
		t.Fatalf("default Select layer = %+v", defaultLayer)
	}
	requiredPolicy := wenyi.OverlayDismissPolicyEscape | wenyi.OverlayDismissPolicyOutsidePointer |
		wenyi.OverlayDismissPolicyFocusLoss
	if defaultLayer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("default Select dismiss policy = %#x, want %#x", defaultLayer.DismissPolicy, requiredPolicy)
	}
	requireOK(t, defaultSelect.Close(), "default Select Close")
	requireOK(t, defaultSelect.Destroy(), "default Select Destroy")

	// Modal/FocusTrap true Select maps both fields to native Popup and reports
	// Modal/FocusTrap layer flags plus scroll/topmost policy flags.
	modalSelect, err := NewSelect(root, SelectOptions{
		Options:          []SelectOption{{Label: "One", Value: "one"}},
		Value:            "one",
		Modal:            true,
		FocusTrap:        true,
		ScrollLock:       true,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		OverlayZ:         77,
		ListHeight:       60,
	})
	if err != nil {
		t.Fatalf("modal NewSelect: %v", err)
	}
	if modal, err := modalSelect.Overlay.Modal(); err != nil || !modal {
		t.Fatalf("modal Select Modal = %v err=%v, want true", modal, err)
	}
	if trap, err := modalSelect.Overlay.FocusTrap(); err != nil || !trap {
		t.Fatalf("modal Select FocusTrap = %v err=%v, want true", trap, err)
	}
	requireOK(t, window.Commit(true), "Commit modal Select")
	requireOK(t, modalSelect.Show(), "modal Select Show")
	requireOK(t, window.Commit(true), "Commit modal Select open")
	modalLayer, err := modalSelect.OverlayLayer()
	if err != nil {
		t.Fatalf("modal Select OverlayLayer: %v", err)
	}
	requiredModal := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
		wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if modalLayer.Flags&requiredModal != requiredModal ||
		modalLayer.Component != modalSelect.Popup.Element.Handle() ||
		modalLayer.TypeID != wenyi.TypePopup || modalLayer.Anchor != modalSelect.Trigger.Handle() ||
		modalLayer.Rank != 0 || modalLayer.ScrollLockDepth != 1 || modalLayer.ZIndex != 77 {
		t.Fatalf("modal Select layer = %+v", modalLayer)
	}
	if modalLayer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("modal Select dismiss policy = %#x, want %#x", modalLayer.DismissPolicy, requiredPolicy)
	}
	if inert, err := modalSelect.OverlayInert(); err != nil || inert {
		t.Fatalf("topmost modal Select OverlayInert = %v err=%v, want false", inert, err)
	}
	popupA11y, err := modalSelect.Popup.Element.A11y()
	if err != nil || !popupA11y.HasFlag(wenyi.A11yFlagModal) {
		t.Fatalf("modal Select Popup a11y = %+v err=%v, want modal flag", popupA11y, err)
	}
	requireOK(t, modalSelect.Close(), "modal Select Close")
	requireOK(t, modalSelect.Destroy(), "modal Select Destroy")

	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Select modal fixtures leaked root children: %d, want %d", got, beforeChildren)
	}
}
