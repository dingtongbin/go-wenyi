// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func choiceTestRecipe() ChoiceRecipe {
	baseStyle := wenyi.NewStyle().
		Width(180).
		Height(30).
		PaddingHV(2, 2).
		Radius(4).
		Background(wenyi.RGB(255, 255, 255))
	textStyle := wenyi.NewTextStyle().Size(15).Color(wenyi.RGB(20, 20, 20))
	return ChoiceRecipe{
		Recipe: Recipe{
			Base: baseStyle,
			Text: textStyle,
			States: StateStyles{
				Hover:    baseStyle.Background(wenyi.RGB(242, 242, 242)),
				Focus:    baseStyle.Background(wenyi.RGB(230, 240, 255)),
				Selected: baseStyle.Background(wenyi.RGB(235, 245, 255)),
				Disabled: baseStyle.Opacity(0.4),
				Error:    baseStyle.Border(1, wenyi.RGB(200, 30, 30)),
			},
		},
		IndicatorColor:           wenyi.RGB(10, 110, 210),
		IndicatorBorderColor:     wenyi.RGB(20, 30, 40),
		IndicatorBackgroundColor: wenyi.RGB(250, 250, 250),
		MarkColor:                wenyi.RGB(255, 255, 255),
		TrackColor:               wenyi.RGB(80, 90, 100),
		TrackActiveColor:         wenyi.RGB(10, 120, 220),
		ThumbColor:               wenyi.RGB(240, 240, 240),
		ControlSize:              wenyi.ControlSizeMedium,
		IndicatorSize:            18,
		TrackSize:                20,
		ThumbSize:                14,
	}
}

func TestChoiceConstructorsRecipesAndInteraction(t *testing.T) {
	_, window, root := newTestWindow(t)
	recipe := choiceTestRecipe()

	checkbox, err := NewCheckbox(root, CheckboxOptions{
		Label:         "Accept terms",
		Checked:       false,
		Indeterminate: true,
		Recipe:        &recipe,
		BaseOptions: BaseOptions{
			DebugName: "terms-checkbox",
			A11y: A11yOptions{
				Name:        "Terms accepted",
				Description: "Terms checkbox",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewCheckbox: %v", err)
	}
	requireAlive(t, checkbox, testTypeCheckbox, root, "NewCheckbox")
	if checkbox.Label() != "Accept terms" || checkbox.Checked() || !checkbox.Indeterminate() ||
		!checkbox.Enabled() || checkbox.DebugName() != "terms-checkbox" {
		t.Fatalf("checkbox state = label:%q checked:%v indeterminate:%v enabled:%v debug:%q",
			checkbox.Label(), checkbox.Checked(), checkbox.Indeterminate(),
			checkbox.Enabled(), checkbox.DebugName())
	}
	if checkbox.Style() != recipe.Base || checkbox.TextStyle() != recipe.Text {
		t.Fatal("NewCheckbox did not retain explicit base/text recipe styles")
	}
	if checkbox.IndicatorColor() != recipe.IndicatorColor ||
		checkbox.IndicatorBorderColor() != recipe.IndicatorBorderColor ||
		checkbox.IndicatorBackgroundColor() != recipe.IndicatorBackgroundColor ||
		checkbox.MarkColor() != recipe.MarkColor ||
		checkbox.ControlSize() != wenyi.ControlSizeMedium ||
		checkbox.IndicatorSize() != recipe.IndicatorSize {
		t.Fatalf("checkbox style props = indicator:%v border:%v background:%v mark:%v size:%d/%v",
			checkbox.IndicatorColor(), checkbox.IndicatorBorderColor(),
			checkbox.IndicatorBackgroundColor(), checkbox.MarkColor(),
			checkbox.ControlSize(), checkbox.IndicatorSize())
	}
	for _, state := range []wenyi.State{
		wenyi.StateHover, wenyi.StateFocus, wenyi.StateSelected,
		wenyi.StateDisabled, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, checkbox, state, true)
	}
	requireStateStyleInstalled(t, checkbox, wenyi.StatePressed, false)
	checkboxA11y, err := checkbox.A11y()
	if err != nil {
		t.Fatalf("checkbox A11y: %v", err)
	}
	if checkboxA11y.Role != wenyi.A11yRoleCheckbox || checkboxA11y.Name != "Terms accepted" ||
		checkboxA11y.Description != "Terms checkbox" ||
		!checkboxA11y.HasFlag(wenyi.A11yFlagFocusable) {
		t.Fatalf("checkbox a11y = %+v", checkboxA11y)
	}
	requireNear(t, checkboxA11y.ValueNow, 0.5, "indeterminate checkbox a11y value")
	if err := checkbox.SetIndeterminate(false); err != nil {
		t.Fatalf("checkbox clear indeterminate: %v", err)
	}
	if err := checkbox.SetChecked(true); err != nil {
		t.Fatalf("checkbox SetChecked(true): %v", err)
	}
	checkboxA11y, err = checkbox.A11y()
	if err != nil || checkboxA11y.ValueNow != 1 || checkbox.Indeterminate() {
		t.Fatalf("checked checkbox a11y = %+v err=%v", checkboxA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit checkbox: %v", err)
	}
	checkboxComputed, err := checkbox.ComputedStyle()
	if err != nil {
		t.Fatalf("checkbox ComputedStyle: %v", err)
	}
	if checkboxComputed.Width.Value != 180 || checkboxComputed.Height.Value != 30 ||
		checkboxComputed.Background != wenyi.RGB(255, 255, 255) ||
		checkboxComputed.BorderRadius != [4]float32{4, 4, 4, 4} {
		t.Fatalf("checkbox computed style = %+v", checkboxComputed)
	}

	toggle, err := NewToggle(root, ToggleOptions{
		Label:   "Notifications",
		Checked: false,
		Recipe:  &recipe,
		BaseOptions: BaseOptions{
			DebugName: "notification-toggle",
		},
	})
	if err != nil {
		t.Fatalf("NewToggle: %v", err)
	}
	requireAlive(t, toggle, testTypeToggle, root, "NewToggle")
	if toggle.Label() != "Notifications" || toggle.Checked() || !toggle.Enabled() {
		t.Fatalf("toggle initial state = label:%q checked:%v enabled:%v",
			toggle.Label(), toggle.Checked(), toggle.Enabled())
	}
	if toggle.TrackColor() != recipe.TrackColor ||
		toggle.TrackActiveColor() != recipe.TrackActiveColor ||
		toggle.ThumbColor() != recipe.ThumbColor ||
		toggle.IndicatorColor() != recipe.IndicatorColor ||
		toggle.ControlSize() != wenyi.ControlSizeMedium ||
		toggle.TrackSize() != recipe.TrackSize ||
		toggle.ThumbSize() != recipe.ThumbSize {
		t.Fatalf("toggle style props = track:%v active:%v thumb:%v indicator:%v size:%d/%v/%v",
			toggle.TrackColor(), toggle.TrackActiveColor(), toggle.ThumbColor(),
			toggle.IndicatorColor(), toggle.ControlSize(), toggle.TrackSize(), toggle.ThumbSize())
	}
	toggleA11y, err := toggle.A11y()
	if err != nil || toggleA11y.Role != wenyi.A11yRoleSwitch || toggleA11y.Name != "Notifications" {
		t.Fatalf("toggle a11y = %+v err=%v", toggleA11y, err)
	}
	var toggles []bool
	toggleSub, err := toggle.OnToggle(func(v bool) { toggles = append(toggles, v) })
	if err != nil {
		t.Fatalf("toggle OnToggle: %v", err)
	}
	defer toggleSub.Close()
	if err := toggle.Toggle(); err != nil {
		t.Fatalf("toggle Toggle: %v", err)
	}
	if err := toggle.SetChecked(false); err != nil {
		t.Fatalf("toggle SetChecked(false): %v", err)
	}
	if len(toggles) != 2 || !toggles[0] || toggles[1] {
		t.Fatalf("toggle events = %v, want [true false]", toggles)
	}

	disabledToggle, err := NewToggle(root, ToggleOptions{
		Label:    "Disabled toggle",
		Disabled: true,
		Recipe:   &recipe,
	})
	if err != nil {
		t.Fatalf("disabled NewToggle: %v", err)
	}
	if disabledToggle.Enabled() {
		t.Fatal("disabled toggle is enabled")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled toggle: %v", err)
	}
	state, err := disabledToggle.StyleState()
	if err != nil || state != wenyi.StateDisabled {
		t.Fatalf("disabled toggle StyleState = %v err=%v", state, err)
	}
	disabledComputed, err := disabledToggle.ComputedStyle()
	if err != nil {
		t.Fatalf("disabled toggle ComputedStyle: %v", err)
	}
	requireNear(t, disabledComputed.Opacity, 0.4, "disabled toggle opacity")

	radioA, err := NewRadio(root, RadioOptions{
		Label:   "Option A",
		Checked: true,
		Group:   42,
		Recipe:  &recipe,
	})
	if err != nil {
		t.Fatalf("NewRadio A: %v", err)
	}
	requireAlive(t, radioA, testTypeRadio, root, "NewRadio A")
	radioB, err := NewRadio(root, RadioOptions{
		Label:   "Option B",
		Checked: false,
		Group:   42,
		Recipe:  &recipe,
	})
	if err != nil {
		t.Fatalf("NewRadio B: %v", err)
	}
	requireAlive(t, radioB, testTypeRadio, root, "NewRadio B")
	if radioA.Group() != 42 || radioB.Group() != 42 || !radioA.Checked() || radioB.Checked() {
		t.Fatalf("radio initial state = groups:%d/%d checked:%v/%v",
			radioA.Group(), radioB.Group(), radioA.Checked(), radioB.Checked())
	}
	if radioA.IndicatorColor() != recipe.IndicatorColor ||
		radioA.IndicatorBorderColor() != recipe.IndicatorBorderColor ||
		radioA.IndicatorBackgroundColor() != recipe.IndicatorBackgroundColor ||
		radioA.MarkColor() != recipe.MarkColor ||
		radioA.ControlSize() != wenyi.ControlSizeMedium ||
		radioA.IndicatorSize() != recipe.IndicatorSize {
		t.Fatalf("radio style props = indicator:%v border:%v background:%v mark:%v size:%d/%v",
			radioA.IndicatorColor(), radioA.IndicatorBorderColor(),
			radioA.IndicatorBackgroundColor(), radioA.MarkColor(),
			radioA.ControlSize(), radioA.IndicatorSize())
	}
	radioA11y, err := radioA.A11y()
	if err != nil || radioA11y.Role != wenyi.A11yRoleRadio || radioA11y.Name != "Option A" {
		t.Fatalf("radio A a11y = %+v err=%v", radioA11y, err)
	}
	if err := radioB.Select(); err != nil {
		t.Fatalf("radio B Select: %v", err)
	}
	if radioA.Checked() || !radioB.Checked() {
		t.Fatalf("native radio exclusivity failed: A=%v B=%v", radioA.Checked(), radioB.Checked())
	}
	if err := radioA.Select(); err != nil {
		t.Fatalf("radio A Select: %v", err)
	}
	if !radioA.Checked() || radioB.Checked() {
		t.Fatalf("native radio re-select failed: A=%v B=%v", radioA.Checked(), radioB.Checked())
	}
	disabledRadio, err := NewRadio(root, RadioOptions{
		Label:    "Disabled radio",
		Group:    42,
		Disabled: true,
		Recipe:   &recipe,
	})
	if err != nil {
		t.Fatalf("disabled NewRadio: %v", err)
	}
	if disabledRadio.Enabled() {
		t.Fatal("disabled radio is enabled")
	}
}

func TestRadioGroupAndControlledChoiceBindings(t *testing.T) {
	_, window, root := newTestWindow(t)
	recipe := choiceTestRecipe()

	groupStyle := wenyi.NewStyle().Width(240).Height(140).Background(wenyi.RGB(250, 250, 250))

	group, err := NewRadioGroup(root, RadioGroupOptions{
		Value: 77,
		Gap:   6,
		Options: []RadioItem{
			{Label: "Alpha", Recipe: &recipe},
			{Label: "Beta", Checked: true, Recipe: &recipe},
			{Label: "Gamma", Recipe: &recipe},
		},
		BaseOptions: BaseOptions{
			DebugName: "choice-radio-group",
			Style:     &groupStyle,
			A11y:      A11yOptions{Name: "Choice group"},
		},
	})
	if err != nil {
		t.Fatalf("NewRadioGroup: %v", err)
	}
	requireAlive(t, group.Root, testTypeContainer, root, "NewRadioGroup root")
	if len(group.Radios) != 3 || group.Root.DebugName() != "choice-radio-group" {
		t.Fatalf("radio group shape = radios:%d debug:%q", len(group.Radios), group.Root.DebugName())
	}
	for index, radio := range group.Radios {
		requireAlive(t, radio, testTypeRadio, group.Root, "radio group item")
		if radio.Group() != 77 {
			t.Fatalf("radio %d group = %d, want 77", index, radio.Group())
		}
		expectedChecked := index == 1
		if radio.Checked() != expectedChecked {
			t.Fatalf("radio %d checked = %v, want %v", index, radio.Checked(), expectedChecked)
		}
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit radio group: %v", err)
	}
	rootComputed, err := group.Root.ComputedStyle()
	if err != nil {
		t.Fatalf("radio group root ComputedStyle: %v", err)
	}
	if rootComputed.Width.Value != 240 || rootComputed.Height.Value != 140 ||
		rootComputed.Background != wenyi.RGB(250, 250, 250) {
		t.Fatalf("radio group computed style = %+v", rootComputed)
	}
	if rootComputed.Gap < 5.9 || rootComputed.Gap > 6.1 {
		t.Fatalf("radio group gap = %v, want 6", rootComputed.Gap)
	}
	rects := make([]wenyi.Rect, len(group.Radios))
	for index, radio := range group.Radios {
		rect, err := radio.Layout()
		if err != nil || rect.W <= 0 || rect.H <= 0 {
			t.Fatalf("radio %d layout = %+v err=%v", index, rect, err)
		}
		rects[index] = rect
	}
	for index := 1; index < len(rects); index++ {
		gap := rects[index].Y - (rects[index-1].Y + rects[index-1].H)
		if gap < 5.9 || gap > 6.1 {
			t.Fatalf("radio layout gap %d = %v, rects = %+v", index, gap, rects)
		}
	}
	groupA11y, err := group.Root.A11y()
	if err != nil || groupA11y.Name != "Choice group" {
		t.Fatalf("radio group root A11y = %+v err=%v", groupA11y, err)
	}
	if err := group.Radios[2].Select(); err != nil {
		t.Fatalf("radio group select Gamma: %v", err)
	}
	if group.Radios[0].Checked() || group.Radios[1].Checked() || !group.Radios[2].Checked() {
		t.Fatalf("radio group native exclusivity = %v/%v/%v",
			group.Radios[0].Checked(), group.Radios[1].Checked(), group.Radios[2].Checked())
	}
	if err := group.Radios[0].Select(); err != nil {
		t.Fatalf("radio group select Alpha: %v", err)
	}
	if !group.Radios[0].Checked() || group.Radios[1].Checked() || group.Radios[2].Checked() {
		t.Fatalf("radio group native re-select = %v/%v/%v",
			group.Radios[0].Checked(), group.Radios[1].Checked(), group.Radios[2].Checked())
	}

	// Controlled Checkbox: initial read once, writes on native toggles only.
	checkboxState := true
	checkboxReads, checkboxWrites := 0, 0
	checkboxBinding := Binding[bool]{
		Read: func() (bool, error) {
			checkboxReads++
			return checkboxState, nil
		},
		Write: func(v bool) error {
			checkboxWrites++
			checkboxState = v
			return nil
		},
	}
	controlledCheckbox, err := NewCheckbox(root, CheckboxOptions{
		Label:      "Controlled checkbox",
		Checked:    false,
		Controlled: &checkboxBinding,
	})
	if err != nil {
		t.Fatalf("controlled NewCheckbox: %v", err)
	}
	if checkboxReads != 1 || checkboxWrites != 0 || !controlledCheckbox.Checked() {
		t.Fatalf("controlled checkbox initial = reads:%d writes:%d checked:%v",
			checkboxReads, checkboxWrites, controlledCheckbox.Checked())
	}
	if err := controlledCheckbox.SetChecked(false); err != nil {
		t.Fatalf("controlled checkbox SetChecked(false): %v", err)
	}
	if err := controlledCheckbox.Toggle(); err != nil {
		t.Fatalf("controlled checkbox Toggle: %v", err)
	}
	if checkboxReads != 1 || checkboxWrites != 2 || !checkboxState || !controlledCheckbox.Checked() {
		t.Fatalf("controlled checkbox writes = reads:%d writes:%d state:%v checked:%v",
			checkboxReads, checkboxWrites, checkboxState, controlledCheckbox.Checked())
	}

	writeErr := errors.New("checkbox write failed")
	var routed []error
	failingCheckboxBinding := Binding[bool]{
		Read:  func() (bool, error) { return false, nil },
		Write: func(bool) error { return writeErr },
	}
	failingCheckbox, err := NewCheckbox(root, CheckboxOptions{
		Label:      "Failing checkbox",
		Controlled: &failingCheckboxBinding,
		OnError:    func(err error) { routed = append(routed, err) },
	})
	if err != nil {
		t.Fatalf("failing controlled NewCheckbox: %v", err)
	}
	if err := failingCheckbox.Toggle(); err != nil {
		t.Fatalf("failing checkbox Toggle: %v", err)
	}
	if !failingCheckbox.Checked() || len(routed) != 1 || !errors.Is(routed[0], writeErr) {
		t.Fatalf("failing checkbox = checked:%v routed:%v", failingCheckbox.Checked(), routed)
	}

	// Controlled Toggle: initial read + write on toggle.
	toggleState := false
	toggleReads, toggleWrites := 0, 0
	toggleBinding := Binding[bool]{
		Read: func() (bool, error) {
			toggleReads++
			return toggleState, nil
		},
		Write: func(v bool) error {
			toggleWrites++
			toggleState = v
			return nil
		},
	}
	controlledToggle, err := NewToggle(root, ToggleOptions{
		Label:      "Controlled toggle",
		Checked:    true,
		Controlled: &toggleBinding,
	})
	if err != nil {
		t.Fatalf("controlled NewToggle: %v", err)
	}
	if toggleReads != 1 || toggleWrites != 0 || controlledToggle.Checked() {
		t.Fatalf("controlled toggle initial = reads:%d writes:%d checked:%v",
			toggleReads, toggleWrites, controlledToggle.Checked())
	}
	if err := controlledToggle.Toggle(); err != nil {
		t.Fatalf("controlled toggle Toggle: %v", err)
	}
	if toggleReads != 1 || toggleWrites != 1 || !toggleState || !controlledToggle.Checked() {
		t.Fatalf("controlled toggle writes = reads:%d writes:%d state:%v checked:%v",
			toggleReads, toggleWrites, toggleState, controlledToggle.Checked())
	}

	validationErr := errors.New("toggle validation rejected")
	var validatedWrites int
	var validatedRouted []error
	validatedToggleBinding := Binding[bool]{
		Read:  func() (bool, error) { return false, nil },
		Write: func(bool) error { validatedWrites++; return nil },
		Validate: func(v bool) error {
			if v {
				return validationErr
			}
			return nil
		},
	}
	validatedToggle, err := NewToggle(root, ToggleOptions{
		Label:      "Validated toggle",
		Controlled: &validatedToggleBinding,
		OnError:    func(err error) { validatedRouted = append(validatedRouted, err) },
	})
	if err != nil {
		t.Fatalf("validated controlled NewToggle: %v", err)
	}
	if err := validatedToggle.Toggle(); err != nil {
		t.Fatalf("validated toggle Toggle: %v", err)
	}
	if !validatedToggle.Checked() || validatedWrites != 0 || len(validatedRouted) != 1 ||
		!errors.Is(validatedRouted[0], validationErr) {
		t.Fatalf("validated toggle = checked:%v writes:%d routed:%v",
			validatedToggle.Checked(), validatedWrites, validatedRouted)
	}

	// Controlled RadioGroup: selected item index written exactly once per new selection.
	selected := int64(1)
	radioReads, radioWrites := 0, 0
	radioBinding := Binding[int64]{
		Read: func() (int64, error) {
			radioReads++
			return selected, nil
		},
		Write: func(v int64) error {
			radioWrites++
			selected = v
			return nil
		},
	}
	controlledGroup, err := NewRadioGroup(root, RadioGroupOptions{
		Value:      88,
		Controlled: &radioBinding,
		Options: []RadioItem{
			{Label: "One", Checked: true},
			{Label: "Two"},
			{Label: "Three"},
		},
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(220).Height(110)),
		},
	})
	if err != nil {
		t.Fatalf("controlled NewRadioGroup: %v", err)
	}
	if radioReads != 1 || radioWrites != 0 || len(controlledGroup.Radios) != 3 {
		t.Fatalf("controlled radio group initial = reads:%d writes:%d radios:%d",
			radioReads, radioWrites, len(controlledGroup.Radios))
	}
	if controlledGroup.Radios[0].Checked() || !controlledGroup.Radios[1].Checked() ||
		controlledGroup.Radios[2].Checked() {
		t.Fatalf("controlled radio group initial selection = %v/%v/%v",
			controlledGroup.Radios[0].Checked(), controlledGroup.Radios[1].Checked(),
			controlledGroup.Radios[2].Checked())
	}
	if err := controlledGroup.Radios[2].Select(); err != nil {
		t.Fatalf("controlled radio group select 2: %v", err)
	}
	if radioReads != 1 || radioWrites != 1 || selected != 2 ||
		!controlledGroup.Radios[2].Checked() || controlledGroup.Radios[1].Checked() {
		t.Fatalf("controlled radio group select = reads:%d writes:%d selected:%d checked:%v/%v/%v",
			radioReads, radioWrites, selected, controlledGroup.Radios[0].Checked(),
			controlledGroup.Radios[1].Checked(), controlledGroup.Radios[2].Checked())
	}

	// Controlled RadioGroup validation error routes without writing.
	rejectedWrites := 0
	var rejectedRouted []error
	rejectedBinding := Binding[int64]{
		Read: func() (int64, error) { return 0, nil },
		Write: func(int64) error {
			rejectedWrites++
			return nil
		},
		Validate: func(v int64) error {
			if v == 1 {
				return validationErr
			}
			return nil
		},
	}
	rejectedGroup, err := NewRadioGroup(root, RadioGroupOptions{
		Value:      89,
		Controlled: &rejectedBinding,
		OnError:    func(err error) { rejectedRouted = append(rejectedRouted, err) },
		Options: []RadioItem{
			{Label: "First"},
			{Label: "Second"},
		},
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(220).Height(80)),
		},
	})
	if err != nil {
		t.Fatalf("rejected controlled NewRadioGroup: %v", err)
	}
	if err := rejectedGroup.Radios[1].Select(); err != nil {
		t.Fatalf("rejected group select second: %v", err)
	}
	if rejectedWrites != 0 || len(rejectedRouted) != 1 ||
		!errors.Is(rejectedRouted[0], validationErr) || !rejectedGroup.Radios[1].Checked() {
		t.Fatalf("rejected group = writes:%d routed:%v checked:%v",
			rejectedWrites, rejectedRouted, rejectedGroup.Radios[1].Checked())
	}
}

func TestChoiceValidationAndCleanup(t *testing.T) {
	_, _, root := newTestWindow(t)
	before := rootChildCount(t, root)
	sentinel := errors.New("choice read failed")

	badRecipe := choiceTestRecipe()
	badRecipe.ControlSize = 99
	badIndicatorSize := choiceTestRecipe()
	badIndicatorSize.IndicatorSize = float32(math.NaN())
	badTrackSize := choiceTestRecipe()
	badTrackSize.TrackSize = -1
	badThumbSize := choiceTestRecipe()
	badThumbSize.ThumbSize = float32(math.Inf(1))

	invalid := []struct {
		name     string
		call     func() (*wenyi.Element, error)
		status   wenyi.Status
		matchErr error
	}{
		{"checkbox nil parent", func() (*wenyi.Element, error) {
			return NewCheckbox(nil, CheckboxOptions{Label: "x"})
		}, wenyi.StatusInvalidHandle, nil},
		{"checkbox label NUL", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: "bad\x00label"})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox label invalid UTF-8", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: string([]byte{0xff})})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox debug NUL", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{
				Label: "x", BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox a11y invalid UTF-8", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{
				Label: "x", BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox control size", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: "x", Recipe: &badRecipe})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox indicator size", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: "x", Recipe: &badIndicatorSize})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox track size", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: "x", Recipe: &badTrackSize})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox thumb size", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{Label: "x", Recipe: &badThumbSize})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox invalid style", func() (*wenyi.Element, error) {
			return NewCheckbox(root, CheckboxOptions{
				Label: "x", BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"checkbox controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[bool]{Read: func() (bool, error) { return false, nil }}
			return NewCheckbox(root, CheckboxOptions{Label: "x", Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"checkbox controlled read nil", func() (*wenyi.Element, error) {
			binding := Binding[bool]{Write: func(bool) error { return nil }}
			return NewCheckbox(root, CheckboxOptions{Label: "x", Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"checkbox controlled read error", func() (*wenyi.Element, error) {
			binding := Binding[bool]{
				Read:  func() (bool, error) { return false, sentinel },
				Write: func(bool) error { return nil },
			}
			return NewCheckbox(root, CheckboxOptions{Label: "x", Controlled: &binding})
		}, 0, sentinel},
		{"toggle nil parent", func() (*wenyi.Element, error) {
			return NewToggle(nil, ToggleOptions{Label: "x"})
		}, wenyi.StatusInvalidHandle, nil},
		{"toggle label NUL", func() (*wenyi.Element, error) {
			return NewToggle(root, ToggleOptions{Label: "bad\x00label"})
		}, wenyi.StatusInvalidArgument, nil},
		{"toggle debug NUL", func() (*wenyi.Element, error) {
			return NewToggle(root, ToggleOptions{
				Label: "x", BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"toggle recipe invalid", func() (*wenyi.Element, error) {
			return NewToggle(root, ToggleOptions{Label: "x", Recipe: &badThumbSize})
		}, wenyi.StatusInvalidArgument, nil},
		{"toggle invalid style", func() (*wenyi.Element, error) {
			return NewToggle(root, ToggleOptions{
				Label: "x", BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Height(float32(math.Inf(1)))),
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"toggle controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[bool]{Read: func() (bool, error) { return false, nil }}
			return NewToggle(root, ToggleOptions{Label: "x", Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"toggle controlled read error", func() (*wenyi.Element, error) {
			binding := Binding[bool]{
				Read:  func() (bool, error) { return false, sentinel },
				Write: func(bool) error { return nil },
			}
			return NewToggle(root, ToggleOptions{Label: "x", Controlled: &binding})
		}, 0, sentinel},
		{"radio nil parent", func() (*wenyi.Element, error) {
			return NewRadio(nil, RadioOptions{Label: "x"})
		}, wenyi.StatusInvalidHandle, nil},
		{"radio label NUL", func() (*wenyi.Element, error) {
			return NewRadio(root, RadioOptions{Label: "bad\x00label"})
		}, wenyi.StatusInvalidArgument, nil},
		{"radio a11y description invalid UTF-8", func() (*wenyi.Element, error) {
			return NewRadio(root, RadioOptions{
				Label: "x", BaseOptions: BaseOptions{
					A11y: A11yOptions{Description: string([]byte{0xff})},
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"radio recipe invalid", func() (*wenyi.Element, error) {
			return NewRadio(root, RadioOptions{Label: "x", Recipe: &badRecipe})
		}, wenyi.StatusInvalidArgument, nil},
		{"radio invalid style", func() (*wenyi.Element, error) {
			return NewRadio(root, RadioOptions{
				Label: "x", BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.Inf(-1)))),
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group nil parent", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(nil, RadioGroupOptions{Options: []RadioItem{{Label: "x"}}})
			return nil, err
		}, wenyi.StatusInvalidHandle, nil},
		{"radio group empty", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group gap negative", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Gap: -1, Options: []RadioItem{{Label: "x"}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group gap NaN", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Gap: float32(math.NaN()), Options: []RadioItem{{Label: "x"}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group debug NUL", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options:     []RadioItem{{Label: "x"}},
				BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group item label NUL", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "bad\x00label"}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group item base invalid", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{
					Label: "x", BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
				}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group item recipe invalid", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x", Recipe: &badIndicatorSize}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group invalid root style", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x"}},
				BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group item invalid style cleanup", func() (*wenyi.Element, error) {
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{
					Label: "x",
					BaseOptions: BaseOptions{
						Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
					},
				}},
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[int64]{Read: func() (int64, error) { return 0, nil }}
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x"}}, Controlled: &binding,
			})
			return nil, err
		}, wenyi.StatusInvalidState, nil},
		{"radio group controlled read error", func() (*wenyi.Element, error) {
			binding := Binding[int64]{
				Read:  func() (int64, error) { return 0, sentinel },
				Write: func(int64) error { return nil },
			}
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x"}}, Controlled: &binding,
			})
			return nil, err
		}, 0, sentinel},
		{"radio group controlled index high", func() (*wenyi.Element, error) {
			binding := Binding[int64]{
				Read:  func() (int64, error) { return 2, nil },
				Write: func(int64) error { return nil },
			}
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x"}, {Label: "y"}}, Controlled: &binding,
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
		{"radio group controlled index low", func() (*wenyi.Element, error) {
			binding := Binding[int64]{
				Read:  func() (int64, error) { return -2, nil },
				Write: func(int64) error { return nil },
			}
			_, err := NewRadioGroup(root, RadioGroupOptions{
				Options: []RadioItem{{Label: "x"}}, Controlled: &binding,
			})
			return nil, err
		}, wenyi.StatusInvalidArgument, nil},
	}
	for _, tc := range invalid {
		el, err := tc.call()
		if el != nil {
			t.Fatalf("%s returned element %v on error", tc.name, el)
		}
		if err == nil {
			t.Fatalf("%s expected error", tc.name)
		}
		if tc.matchErr != nil {
			if !errors.Is(err, tc.matchErr) {
				t.Fatalf("%s error = %v, want %v", tc.name, err, tc.matchErr)
			}
		} else {
			requireStatus(t, err, tc.status)
		}
		if after := rootChildCount(t, root); after != before {
			t.Fatalf("%s leaked child nodes: %d -> %d", tc.name, before, after)
		}
	}
}

func TestChoiceRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)
	p := PlainPalette()
	p.Primary = wenyi.RGB(10, 200, 30)
	p.PrimaryText = wenyi.RGB(255, 255, 255)
	p.Background = wenyi.RGB(250, 250, 250)
	p.Border = wenyi.RGB(100, 110, 120)
	p.Accent = wenyi.RGB(235, 250, 240)
	recipe := PlainChoiceRecipe(p)
	recipe.Recipe.Base = wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(20).
		Width(120).
		Height(32).
		PaddingHV(2, 2).
		Radius(4).
		Background(p.Background)
	recipe.IndicatorSize = 16
	recipe.ControlSize = wenyi.ControlSizeDefault
	checkbox, err := NewCheckbox(root, CheckboxOptions{
		Label:   "A",
		Checked: true,
		Recipe:  &recipe,
		BaseOptions: BaseOptions{
			Palette: &p,
		},
	})
	if err != nil {
		t.Fatalf("smoke NewCheckbox: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit checkbox smoke: %v", err)
	}
	rect, err := checkbox.Layout()
	if err != nil || rect != (wenyi.Rect{X: 20, Y: 20, W: 120, H: 32}) {
		t.Fatalf("checkbox smoke layout = %+v err=%v", rect, err)
	}
	requireColorNear(t, capturePixel(t, window, 30, 36), p.Primary, 2, "checkbox indicator pixel")
}
