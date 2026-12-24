// SPDX-License-Identifier: Apache-2.0

package components

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestComboboxDuplicateOptionValues(t *testing.T) {
	_, window, root := newTestWindow(t)
	beforeChildren := childCount(t, root)

	disabledFirst := []ComboboxOption{
		{Label: "Old", Value: "v", Disabled: true},
		{Label: "New", Value: "v"},
	}
	enabledFirst := []ComboboxOption{
		{Label: "First", Value: "v"},
		{Label: "Second", Value: "v", Disabled: true},
	}
	allDisabled := []ComboboxOption{
		{Label: "Old", Value: "v", Disabled: true},
		{Label: "Old2", Value: "v", Disabled: true},
	}

	// Disabled-first duplicate: initial Value and Controlled read choose the
	// enabled duplicate Label and SelectedValue.
	initial, err := NewCombobox(root, ComboboxOptions{
		Options:     disabledFirst,
		Value:       "v",
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("disabled-first initial Value: %v", err)
	}
	if initial.Input.Text() != "New" {
		t.Fatalf("disabled-first initial Input.Text = %q, want New", initial.Input.Text())
	}
	if value, err := initial.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("disabled-first initial SelectedValue = %q err=%v, want v", value, err)
	}
	requireOK(t, initial.Destroy(), "disabled-first initial Destroy")

	reads, writes := 0, 0
	controlledInitial, err := NewCombobox(root, ComboboxOptions{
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
	if controlledInitial.Input.Text() != "New" {
		t.Fatalf("disabled-first Controlled Input.Text = %q, want New", controlledInitial.Input.Text())
	}
	if value, err := controlledInitial.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("disabled-first Controlled SelectedValue = %q err=%v, want v", value, err)
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("disabled-first Controlled initial read/write = %d/%d, want 1/0", reads, writes)
	}
	requireOK(t, controlledInitial.Destroy(), "disabled-first Controlled initial Destroy")

	// Enabled-first duplicate: initial Value and Controlled read choose the
	// first enabled match even though a disabled duplicate follows.
	initialFirst, err := NewCombobox(root, ComboboxOptions{
		Options:     enabledFirst,
		Value:       "v",
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("enabled-first initial Value: %v", err)
	}
	if initialFirst.Input.Text() != "First" {
		t.Fatalf("enabled-first initial Input.Text = %q, want First", initialFirst.Input.Text())
	}
	if value, err := initialFirst.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("enabled-first initial SelectedValue = %q err=%v, want v", value, err)
	}
	requireOK(t, initialFirst.Destroy(), "enabled-first initial Destroy")

	reads, writes = 0, 0
	controlledFirst, err := NewCombobox(root, ComboboxOptions{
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
	if controlledFirst.Input.Text() != "First" {
		t.Fatalf("enabled-first Controlled Input.Text = %q, want First", controlledFirst.Input.Text())
	}
	if reads != 1 || writes != 0 {
		t.Fatalf("enabled-first Controlled initial read/write = %d/%d, want 1/0", reads, writes)
	}
	requireOK(t, controlledFirst.Destroy(), "enabled-first Controlled initial Destroy")

	// SelectValue skips disabled duplicates in both effective-value shapes.
	state := ""
	writeCount := 0
	var changes []string
	byValue, err := NewCombobox(root, ComboboxOptions{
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
	requireOK(t, byValue.SelectValue("v"), "disabled-first SelectValue")
	if byValue.Input.Text() != "New" || state != "v" || writeCount != 1 ||
		len(changes) != 1 || changes[0] != "v" {
		t.Fatalf("disabled-first SelectValue text=%q controlled=%q writes=%d changes=%v",
			byValue.Input.Text(), state, writeCount, changes)
	}
	if value, err := byValue.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("disabled-first SelectValue SelectedValue = %q err=%v, want v", value, err)
	}
	requireStatus(t, byValue.SelectValue("missing"), wenyi.StatusNotFound)
	if byValue.Input.Text() != "New" || writeCount != 1 || len(changes) != 1 {
		t.Fatalf("missing SelectValue mutated text=%q writes=%d changes=%v",
			byValue.Input.Text(), writeCount, changes)
	}
	requireOK(t, byValue.Destroy(), "disabled-first SelectValue Destroy")

	state = ""
	writeCount = 0
	changes = nil
	byValueFirst, err := NewCombobox(root, ComboboxOptions{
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
	requireOK(t, byValueFirst.SelectValue("v"), "enabled-first SelectValue")
	if byValueFirst.Input.Text() != "First" || state != "v" || writeCount != 1 ||
		len(changes) != 1 || changes[0] != "v" {
		t.Fatalf("enabled-first SelectValue text=%q controlled=%q writes=%d changes=%v",
			byValueFirst.Input.Text(), state, writeCount, changes)
	}
	requireOK(t, byValueFirst.Destroy(), "enabled-first SelectValue Destroy")

	// Mixed Label-fallback and explicit-Value duplicates choose the first
	// enabled match for initial display and SelectedValue.
	for _, tc := range []struct {
		name    string
		options []ComboboxOption
	}{
		{
			name: "disabled Label fallback then enabled explicit Value",
			options: []ComboboxOption{
				{Label: "Same", Disabled: true},
				{Label: "Enabled", Value: "Same"},
			},
		},
		{
			name: "disabled explicit Value then enabled Label fallback",
			options: []ComboboxOption{
				{Label: "Old", Value: "Same", Disabled: true},
				{Label: "Same"},
			},
		},
		{
			name: "disabled duplicate Label then enabled duplicate Label",
			options: []ComboboxOption{
				{Label: "Same", Disabled: true},
				{Label: "Same"},
			},
		},
	} {
		combo, err := NewCombobox(root, ComboboxOptions{
			Options:     tc.options,
			Value:       "Same",
			Placeholder: "Pick",
			ListHeight:  90,
		})
		if err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if combo.Input.Text() != tc.options[1].Label {
			t.Fatalf("%s Input.Text = %q, want %q", tc.name, combo.Input.Text(), tc.options[1].Label)
		}
		if value, err := combo.SelectedValue(); err != nil || value != "Same" {
			t.Fatalf("%s SelectedValue = %q err=%v, want Same", tc.name, value, err)
		}
		requireOK(t, combo.Destroy(), tc.name+" Destroy")
	}

	// All-disabled duplicate values: initial Value/Controlled read fail with
	// StatusInvalidState without node leaks; on an unselected instance,
	// SelectedValue/SelectValue/SelectIndex report StatusInvalidState, while
	// missing SelectValue still reports StatusNotFound.
	if _, err := NewCombobox(root, ComboboxOptions{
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
	if _, err := NewCombobox(root, ComboboxOptions{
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
	allCombo, err := NewCombobox(root, ComboboxOptions{
		Options:     allDisabled,
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("all-disabled unselected NewCombobox: %v", err)
	}
	if allCombo.Input.Text() != "" {
		t.Fatalf("all-disabled unselected Input.Text = %q, want empty", allCombo.Input.Text())
	}
	if value, err := allCombo.SelectedValue(); err != nil || value != "" {
		t.Fatalf("all-disabled empty SelectedValue = %q err=%v, want empty nil", value, err)
	}
	requireOK(t, allCombo.Input.SetText("Old"), "all-disabled set disabled label")
	if _, err := allCombo.SelectedValue(); err == nil {
		t.Fatal("SelectedValue for disabled-only label should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidState)
	}
	requireStatus(t, allCombo.SelectValue("v"), wenyi.StatusInvalidState)
	requireStatus(t, allCombo.SelectValue("missing"), wenyi.StatusNotFound)
	requireStatus(t, allCombo.SelectIndex(0), wenyi.StatusInvalidState)
	if allCombo.Input.Text() != "Old" {
		t.Fatalf("all-disabled rejected selection changed Input.Text to %q", allCombo.Input.Text())
	}
	requireOK(t, allCombo.Destroy(), "all-disabled unselected Destroy")

	// Unmatched initial Value remains allowed free-form display.
	free, err := NewCombobox(root, ComboboxOptions{
		Options:     disabledFirst,
		Value:       "free",
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("free-form initial Value: %v", err)
	}
	if free.Input.Text() != "free" {
		t.Fatalf("free-form initial Input.Text = %q, want free", free.Input.Text())
	}
	if value, err := free.SelectedValue(); err != nil || value != "free" {
		t.Fatalf("free-form initial SelectedValue = %q err=%v, want free", value, err)
	}
	requireOK(t, free.Destroy(), "free-form initial Destroy")

	// Typing filters by effective Value even when Labels differ; disabled-first
	// duplicates remain visible/disabled, SelectIndex(0) rejects the disabled
	// row, and clicking the enabled duplicate selects it.
	var typedChanges []string
	typed, err := NewCombobox(root, ComboboxOptions{
		Options:     disabledFirst,
		Placeholder: "Pick",
		ListHeight:  90,
		OnChange:    func(value string) { typedChanges = append(typedChanges, value) },
	})
	if err != nil {
		t.Fatalf("typed duplicate fixture: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit typed duplicate fixture")
	typedRect, err := typed.Input.Layout()
	if err != nil {
		t.Fatalf("typed duplicate input Layout: %v", err)
	}
	clickAt(t, window, typedRect.X+typedRect.W/2, typedRect.Y+typedRect.H/2)
	requireOK(t, window.Commit(true), "Commit typed duplicate open")
	if err := window.InjectText("v"); err != nil {
		t.Fatalf("typed duplicate InjectText v: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit typed duplicate filter")
	if typed.Input.Text() != "v" || typed.List.ItemCount() != 2 {
		t.Fatalf("typed duplicate text/count = %q/%d, want v/2", typed.Input.Text(), typed.List.ItemCount())
	}
	for index, want := range []string{"Old", "New"} {
		if got, err := typed.List.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("typed duplicate ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	requireStatus(t, typed.SelectIndex(0), wenyi.StatusInvalidState)
	if open, err := typed.OpenState(); err != nil || !open {
		t.Fatalf("typed duplicate after disabled SelectIndex open = %v err=%v, want true", open, err)
	}
	requireOK(t, window.Commit(true), "Commit typed duplicate after SelectIndex")
	disabledRect, err := typed.List.ItemRect(0)
	if err != nil {
		t.Fatalf("typed duplicate disabled row rect: %v", err)
	}
	clickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2)
	if open, err := typed.OpenState(); err != nil || !open {
		t.Fatalf("typed duplicate disabled click open = %v err=%v, want true", open, err)
	}
	if len(typedChanges) != 0 {
		t.Fatalf("typed duplicate disabled click changes = %v", typedChanges)
	}
	enabledRect, err := typed.List.ItemRect(1)
	if err != nil {
		t.Fatalf("typed duplicate enabled row rect: %v", err)
	}
	clickAt(t, window, enabledRect.X+enabledRect.W/2, enabledRect.Y+enabledRect.H/2)
	if open, err := typed.OpenState(); err != nil || open {
		t.Fatalf("typed duplicate enabled click open = %v err=%v, want false", open, err)
	}
	if typed.Input.Text() != "New" || len(typedChanges) != 1 || typedChanges[0] != "v" {
		t.Fatalf("typed duplicate selection text=%q changes=%v, want New/[v]",
			typed.Input.Text(), typedChanges)
	}
	if value, err := typed.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("typed duplicate SelectedValue = %q err=%v, want v", value, err)
	}
	requireOK(t, typed.Destroy(), "typed duplicate Destroy")

	byIndex, err := NewCombobox(root, ComboboxOptions{
		Options:     disabledFirst,
		Placeholder: "Pick",
		ListHeight:  90,
	})
	if err != nil {
		t.Fatalf("disabled-first SelectIndex fixture: %v", err)
	}
	requireStatus(t, byIndex.SelectIndex(0), wenyi.StatusInvalidState)
	requireOK(t, byIndex.SelectIndex(1), "disabled-first enabled duplicate SelectIndex")
	if byIndex.Input.Text() != "New" {
		t.Fatalf("disabled-first SelectIndex(1) Input.Text = %q, want New", byIndex.Input.Text())
	}
	if value, err := byIndex.SelectedValue(); err != nil || value != "v" {
		t.Fatalf("disabled-first SelectIndex(1) SelectedValue = %q err=%v, want v", value, err)
	}
	requireOK(t, byIndex.Destroy(), "disabled-first SelectIndex Destroy")

	// Enabled-first duplicate typing and filtered SelectIndex choose the first
	// enabled row and reject the later disabled duplicate.
	var firstChanges []string
	firstCombo, err := NewCombobox(root, ComboboxOptions{
		Options:     enabledFirst,
		Placeholder: "Pick",
		ListHeight:  90,
		OnChange:    func(value string) { firstChanges = append(firstChanges, value) },
	})
	if err != nil {
		t.Fatalf("enabled-first typed fixture: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit enabled-first typed fixture")
	firstRect, err := firstCombo.Input.Layout()
	if err != nil {
		t.Fatalf("enabled-first input Layout: %v", err)
	}
	clickAt(t, window, firstRect.X+firstRect.W/2, firstRect.Y+firstRect.H/2)
	requireOK(t, window.Commit(true), "Commit enabled-first open")
	if err := window.InjectText("v"); err != nil {
		t.Fatalf("enabled-first InjectText v: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit enabled-first filter")
	if firstCombo.List.ItemCount() != 2 {
		t.Fatalf("enabled-first ItemCount = %d, want 2", firstCombo.List.ItemCount())
	}
	requireOK(t, firstCombo.SelectIndex(0), "enabled-first SelectIndex 0")
	if firstCombo.Input.Text() != "First" || len(firstChanges) != 1 || firstChanges[0] != "v" {
		t.Fatalf("enabled-first selection text=%q changes=%v, want First/[v]",
			firstCombo.Input.Text(), firstChanges)
	}
	requireOK(t, firstCombo.Destroy(), "enabled-first typed Destroy")

	// Label fallback duplicates: typing matches both rows, filtering keeps the
	// disabled duplicate skipped, and the enabled duplicate selects its Label.
	var labelChanges []string
	labelDuplicates := []ComboboxOption{
		{Label: "Same", Disabled: true},
		{Label: "Same"},
	}
	labelCombo, err := NewCombobox(root, ComboboxOptions{
		Options:     labelDuplicates,
		Placeholder: "Pick",
		ListHeight:  90,
		OnChange:    func(value string) { labelChanges = append(labelChanges, value) },
	})
	if err != nil {
		t.Fatalf("label duplicate fixture: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit label duplicate fixture")
	labelRect, err := labelCombo.Input.Layout()
	if err != nil {
		t.Fatalf("label duplicate input Layout: %v", err)
	}
	clickAt(t, window, labelRect.X+labelRect.W/2, labelRect.Y+labelRect.H/2)
	requireOK(t, window.Commit(true), "Commit label duplicate open")
	if err := window.InjectText("same"); err != nil {
		t.Fatalf("label duplicate InjectText same: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit label duplicate filter")
	if labelCombo.List.ItemCount() != 2 {
		t.Fatalf("label duplicate ItemCount = %d, want 2", labelCombo.List.ItemCount())
	}
	labelDisabledRect, err := labelCombo.List.ItemRect(0)
	if err != nil {
		t.Fatalf("label duplicate disabled rect: %v", err)
	}
	clickAt(t, window, labelDisabledRect.X+labelDisabledRect.W/2, labelDisabledRect.Y+labelDisabledRect.H/2)
	if len(labelChanges) != 0 {
		t.Fatalf("label duplicate disabled click changes = %v", labelChanges)
	}
	labelEnabledRect, err := labelCombo.List.ItemRect(1)
	if err != nil {
		t.Fatalf("label duplicate enabled rect: %v", err)
	}
	clickAt(t, window, labelEnabledRect.X+labelEnabledRect.W/2, labelEnabledRect.Y+labelEnabledRect.H/2)
	if labelCombo.Input.Text() != "Same" || len(labelChanges) != 1 || labelChanges[0] != "Same" {
		t.Fatalf("label duplicate selection text=%q changes=%v, want Same/[Same]",
			labelCombo.Input.Text(), labelChanges)
	}
	if value, err := labelCombo.SelectedValue(); err != nil || value != "Same" {
		t.Fatalf("label duplicate SelectedValue = %q err=%v, want Same", value, err)
	}
	requireOK(t, labelCombo.Destroy(), "label duplicate Destroy")

	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Combobox duplicate fixtures leaked root children: %d, want %d", got, beforeChildren)
	}
}

func TestComboboxModalFocusTrapLayerFlags(t *testing.T) {
	_, window, root := newTestWindow(t)
	beforeChildren := childCount(t, root)

	defaultCombo, err := NewCombobox(root, ComboboxOptions{
		Options:          []ComboboxOption{{Label: "One", Value: "one"}},
		ScrollLock:       true,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		ListHeight:       60,
	})
	if err != nil {
		t.Fatalf("default NewCombobox: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit default Combobox")
	requireOK(t, defaultCombo.Show(), "default Combobox Show")
	requireOK(t, window.Commit(true), "Commit default Combobox open")
	if modal, err := defaultCombo.Overlay.Modal(); err != nil || modal {
		t.Fatalf("default Combobox Modal = %v err=%v, want false", modal, err)
	}
	if trap, err := defaultCombo.Overlay.FocusTrap(); err != nil || trap {
		t.Fatalf("default Combobox FocusTrap = %v err=%v, want false", trap, err)
	}
	defaultLayer, err := defaultCombo.OverlayLayer()
	if err != nil {
		t.Fatalf("default Combobox OverlayLayer: %v", err)
	}
	requiredDefault := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if defaultLayer.Flags&requiredDefault != requiredDefault ||
		defaultLayer.Flags&(wenyi.OverlayLayerFlagModal|wenyi.OverlayLayerFlagFocusTrap) != 0 ||
		defaultLayer.Component != defaultCombo.Popup.Element.Handle() ||
		defaultLayer.TypeID != wenyi.TypePopup || defaultLayer.Anchor != defaultCombo.Input.Handle() ||
		defaultLayer.Rank != 0 || defaultLayer.ScrollLockDepth != 1 {
		t.Fatalf("default Combobox layer = %+v", defaultLayer)
	}
	requiredPolicy := wenyi.OverlayDismissPolicyEscape | wenyi.OverlayDismissPolicyOutsidePointer |
		wenyi.OverlayDismissPolicyFocusLoss
	if defaultLayer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("default Combobox dismiss policy = %#x, want %#x", defaultLayer.DismissPolicy, requiredPolicy)
	}
	requireOK(t, defaultCombo.Close(), "default Combobox Close")
	requireOK(t, defaultCombo.Destroy(), "default Combobox Destroy")

	modalCombo, err := NewCombobox(root, ComboboxOptions{
		Options:          []ComboboxOption{{Label: "One", Value: "one"}},
		Modal:            true,
		FocusTrap:        true,
		ScrollLock:       true,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		OverlayZ:         78,
		ListHeight:       60,
	})
	if err != nil {
		t.Fatalf("modal NewCombobox: %v", err)
	}
	if modal, err := modalCombo.Overlay.Modal(); err != nil || !modal {
		t.Fatalf("modal Combobox Modal = %v err=%v, want true", modal, err)
	}
	if trap, err := modalCombo.Overlay.FocusTrap(); err != nil || !trap {
		t.Fatalf("modal Combobox FocusTrap = %v err=%v, want true", trap, err)
	}
	requireOK(t, window.Commit(true), "Commit modal Combobox")
	requireOK(t, modalCombo.Show(), "modal Combobox Show")
	requireOK(t, window.Commit(true), "Commit modal Combobox open")
	modalLayer, err := modalCombo.OverlayLayer()
	if err != nil {
		t.Fatalf("modal Combobox OverlayLayer: %v", err)
	}
	requiredModal := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
		wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if modalLayer.Flags&requiredModal != requiredModal ||
		modalLayer.Component != modalCombo.Popup.Element.Handle() ||
		modalLayer.TypeID != wenyi.TypePopup || modalLayer.Anchor != modalCombo.Input.Handle() ||
		modalLayer.Rank != 0 || modalLayer.ScrollLockDepth != 1 || modalLayer.ZIndex != 78 {
		t.Fatalf("modal Combobox layer = %+v", modalLayer)
	}
	if modalLayer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("modal Combobox dismiss policy = %#x, want #%x", modalLayer.DismissPolicy, requiredPolicy)
	}
	if inert, err := modalCombo.OverlayInert(); err != nil || inert {
		t.Fatalf("topmost modal Combobox OverlayInert = %v err=%v, want false", inert, err)
	}
	popupA11y, err := modalCombo.Popup.Element.A11y()
	if err != nil || !popupA11y.HasFlag(wenyi.A11yFlagModal) {
		t.Fatalf("modal Combobox Popup a11y = %+v err=%v, want modal flag", popupA11y, err)
	}
	requireOK(t, modalCombo.Close(), "modal Combobox Close")
	requireOK(t, modalCombo.Destroy(), "modal Combobox Destroy")

	if got := childCount(t, root); got != beforeChildren {
		t.Fatalf("Combobox modal fixtures leaked root children: %d, want %d", got, beforeChildren)
	}
}
