// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPlainPaletteAndRecipeDefaults(t *testing.T) {
	p := PlainPalette()
	if p.Background != wenyi.RGB(255, 255, 255) ||
		p.Surface != wenyi.RGB(245, 245, 245) ||
		p.Text != wenyi.RGB(24, 24, 27) ||
		p.MutedText != wenyi.RGB(113, 113, 122) ||
		p.Border != wenyi.RGB(212, 212, 216) ||
		p.Primary != wenyi.RGB(37, 99, 235) ||
		p.PrimaryText != wenyi.RGB(255, 255, 255) ||
		p.Accent != wenyi.RGB(239, 246, 255) ||
		p.AccentText != wenyi.RGB(30, 64, 175) ||
		p.Danger != wenyi.RGB(220, 38, 38) ||
		p.DangerText != wenyi.RGB(255, 255, 255) ||
		p.FocusRing != wenyi.RGB(37, 99, 235) ||
		p.Scrim != wenyi.RGBA(0, 0, 0, 128) {
		t.Fatalf("PlainPalette = %+v", p)
	}

	// Returned values are copies: mutating one must not affect later calls.
	p.Background = wenyi.RGB(1, 2, 3)
	p.Primary = wenyi.RGB(4, 5, 6)
	again := PlainPalette()
	if again.Background != wenyi.RGB(255, 255, 255) || again.Primary != wenyi.RGB(37, 99, 235) {
		t.Fatalf("PlainPalette leaked mutation: %+v", again)
	}

	recipe := PlainRecipe(again)
	if recipe.Base != wenyi.NewStyle() {
		t.Fatal("PlainRecipe base is not the explicit native default style")
	}
	if recipe.Text != wenyi.NewTextStyle().Color(again.Text) {
		t.Fatal("PlainRecipe text is not the explicit palette text style")
	}
	if recipe.States != (StateStyles{}) {
		t.Fatal("PlainRecipe unexpectedly installs state styles")
	}
}

func TestApplyRecipeStateStylesAndOverrides(t *testing.T) {
	_, window, root := newTestWindow(t)

	customBase := wenyi.NewStyle().
		Width(140).Height(48).
		Background(wenyi.RGB(10, 20, 30)).
		Border(1, wenyi.RGB(40, 50, 60)).
		Radius(5)
	customText := wenyi.NewTextStyle().Size(17).Color(wenyi.RGB(230, 240, 250))
	hover := wenyi.NewStyle().
		Width(140).Height(48).
		Background(wenyi.RGB(20, 30, 40)).
		Border(1, wenyi.RGB(50, 60, 70)).
		Radius(5)
	focus := wenyi.NewStyle().
		Width(140).Height(48).
		Background(wenyi.RGB(10, 20, 30)).
		Border(2, wenyi.RGB(70, 80, 90)).
		Radius(5)
	recipe := Recipe{
		Base: customBase,
		Text: customText,
		States: StateStyles{
			Hover: hover,
			Focus: focus,
		},
	}
	box, err := NewBox(root, BaseOptions{
		DebugName: "foundation-box",
		A11y: A11yOptions{
			Role:        wenyi.A11yRoleGeneric,
			Name:        "Box name",
			Description: "Box description",
		},
		Recipe: &recipe,
	})
	if err != nil {
		t.Fatalf("NewBox: %v", err)
	}
	requireAlive(t, box, testTypeContainer, root, "NewBox")
	if box.Style() != customBase || box.TextStyle() != customText {
		t.Fatal("NewBox did not retain explicit recipe base/text styles")
	}
	if box.DebugName() != "foundation-box" {
		t.Fatalf("DebugName = %q", box.DebugName())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	computed, err := box.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle: %v", err)
	}
	if computed.Width.Kind != wenyi.LengthPx || computed.Width.Value != 140 ||
		computed.Height.Kind != wenyi.LengthPx || computed.Height.Value != 48 {
		t.Fatalf("computed size = %+v x %+v", computed.Width, computed.Height)
	}
	if computed.Background != wenyi.RGB(10, 20, 30) ||
		computed.BorderColor != wenyi.RGB(40, 50, 60) ||
		computed.BorderRadius != [4]float32{5, 5, 5, 5} {
		t.Fatalf("computed style = bg %v border %v radius %v",
			computed.Background, computed.BorderColor, computed.BorderRadius)
	}
	a11y, err := box.A11y()
	if err != nil {
		t.Fatalf("A11y: %v", err)
	}
	if a11y.Role != wenyi.A11yRoleGeneric || a11y.Name != "Box name" ||
		a11y.Description != "Box description" {
		t.Fatalf("A11y = %+v", a11y)
	}
	requireStateStyleInstalled(t, box, wenyi.StateHover, true)
	requireStateStyleInstalled(t, box, wenyi.StateFocus, true)
	for _, state := range []wenyi.State{
		wenyi.StatePressed, wenyi.StateSelected, wenyi.StateDisabled, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, box, state, false)
	}

	// Explicit Style/TextStyle override a Recipe and Palette keeps recipe
	// precedence over palette-only defaults.
	overrideBase := wenyi.NewStyle().Width(120).Height(44).Background(wenyi.RGB(90, 100, 110))
	overrideText := wenyi.NewTextStyle().Size(15).Color(wenyi.RGB(200, 210, 220))
	existing, err := NewBox(root, BaseOptions{Style: stylePtr(wenyi.NewStyle().Width(80).Height(24))})
	if err != nil {
		t.Fatalf("existing NewBox: %v", err)
	}
	p := PlainPalette()
	p.Text = wenyi.RGB(1, 2, 3)
	if err := Apply(existing, BaseOptions{
		DebugName: "re-applied",
		A11y:      A11yOptions{Name: "Applied name"},
		Recipe:    &recipe,
		Palette:   &p,
		Style:     &overrideBase,
		TextStyle: &overrideText,
	}); err != nil {
		t.Fatalf("Apply existing: %v", err)
	}
	if existing.Style() != overrideBase || existing.TextStyle() != overrideText {
		t.Fatal("Apply did not apply explicit Style/TextStyle overrides")
	}
	if existing.DebugName() != "re-applied" {
		t.Fatalf("Apply DebugName = %q", existing.DebugName())
	}
	existingA11y, err := existing.A11y()
	if err != nil {
		t.Fatalf("existing A11y: %v", err)
	}
	if existingA11y.Name != "Applied name" || existingA11y.Role == 0 {
		t.Fatalf("Apply preserved-role a11y = %+v", existingA11y)
	}

	// Zero state styles install nothing; explicit NewStyle installs a state.
	zeroBox, err := NewBox(root, BaseOptions{Recipe: &Recipe{}})
	if err != nil {
		t.Fatalf("zero recipe NewBox: %v", err)
	}
	if zeroBox.Style() != wenyi.NewStyle() || zeroBox.TextStyle() != wenyi.NewTextStyle() {
		t.Fatal("zero Recipe base/text did not normalize to explicit native defaults")
	}
	for _, state := range []wenyi.State{
		wenyi.StateHover, wenyi.StatePressed, wenyi.StateFocus,
		wenyi.StateSelected, wenyi.StateDisabled, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, zeroBox, state, false)
	}
	explicitState, err := NewBox(root, BaseOptions{Recipe: &Recipe{
		Base:   wenyi.NewStyle().Width(60).Height(20),
		States: StateStyles{Hover: wenyi.NewStyle()},
	}})
	if err != nil {
		t.Fatalf("explicit state NewBox: %v", err)
	}
	requireStateStyleInstalled(t, explicitState, wenyi.StateHover, true)
	requireStateStyleInstalled(t, explicitState, wenyi.StatePressed, false)

	// Palette without Recipe feeds the generic plain text style.
	plainWithPalette, err := NewBox(root, BaseOptions{Palette: &p})
	if err != nil {
		t.Fatalf("palette NewBox: %v", err)
	}
	if plainWithPalette.Style() != wenyi.NewStyle() ||
		plainWithPalette.TextStyle() != wenyi.NewTextStyle().Color(p.Text) {
		t.Fatal("palette-only plain recipe did not apply explicit local values")
	}

	// Apply validation errors are structured and do not panic.
	requireStatus(t, Apply(nil, BaseOptions{}), wenyi.StatusInvalidHandle)
	requireStatus(t, Apply(&wenyi.Element{}, BaseOptions{}), wenyi.StatusInvalidHandle)
	temp, err := NewBox(root, BaseOptions{})
	if err != nil {
		t.Fatalf("temp NewBox: %v", err)
	}
	if err := temp.Destroy(); err != nil {
		t.Fatalf("temp Destroy: %v", err)
	}
	requireStatus(t, Apply(temp, BaseOptions{}), wenyi.StatusInvalidHandle)
	requireStatus(t, Apply(box, BaseOptions{
		A11y: A11yOptions{Role: wenyi.A11yRole(999), Name: "bad"},
	}), wenyi.StatusInvalidArgument)
	badStyle := wenyi.NewStyle().Width(float32(math.NaN()))
	requireStatus(t, Apply(box, BaseOptions{Style: &badStyle}), wenyi.StatusInvalidArgument)
}

func TestA11yHelpersAndRelations(t *testing.T) {
	_, window, root := newTestWindow(t)

	owner, err := NewButton(root, ButtonOptions{Label: "Trigger"})
	if err != nil {
		t.Fatalf("NewButton: %v", err)
	}
	label, err := NewText(root, TextOptions{Text: "Label text"})
	if err != nil {
		t.Fatalf("NewText label: %v", err)
	}
	description, err := NewText(root, TextOptions{Text: "Description text"})
	if err != nil {
		t.Fatalf("NewText description: %v", err)
	}
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle().Width(120).Height(40))
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	if err := SetA11y(owner, wenyi.A11yRoleButton, "Run", "Runs the action"); err != nil {
		t.Fatalf("SetA11y: %v", err)
	}
	info, err := owner.A11y()
	if err != nil {
		t.Fatalf("owner.A11y: %v", err)
	}
	if info.Role != wenyi.A11yRoleButton || info.Name != "Run" || info.Description != "Runs the action" {
		t.Fatalf("A11y after SetA11y = %+v", info)
	}
	requireStatus(t, SetA11y(nil, wenyi.A11yRoleButton, "x", "y"), wenyi.StatusInvalidHandle)

	if err := SetLabelledBy(owner, label); err != nil {
		t.Fatalf("SetLabelledBy: %v", err)
	}
	relations, err := owner.A11yRelations()
	if err != nil || relations.LabelledBy != label.Handle() {
		t.Fatalf("relations labelled_by = %+v err=%v", relations, err)
	}
	if err := SetDescribedBy(owner, description); err != nil {
		t.Fatalf("SetDescribedBy: %v", err)
	}
	relations, err = owner.A11yRelations()
	if err != nil || relations.DescribedBy != description.Handle() {
		t.Fatalf("relations described_by = %+v err=%v", relations, err)
	}
	if err := SetLabelledBy(owner, nil); err != nil {
		t.Fatalf("clear SetLabelledBy: %v", err)
	}
	if err := SetDescribedBy(owner, nil); err != nil {
		t.Fatalf("clear SetDescribedBy: %v", err)
	}
	relations, _ = owner.A11yRelations()
	if relations.LabelledBy != 0 || relations.DescribedBy != 0 {
		t.Fatalf("cleared relations = %+v", relations)
	}
	requireStatus(t, SetLabelledBy(nil, label), wenyi.StatusInvalidHandle)
	requireStatus(t, SetLabelledBy(owner, &wenyi.Element{}), wenyi.StatusInvalidHandle)
	requireStatus(t, SetDescribedBy(nil, description), wenyi.StatusInvalidHandle)
	requireStatus(t, SetDescribedBy(owner, &wenyi.Element{}), wenyi.StatusInvalidHandle)

	if err := SetHasPopup(owner, popup); err != nil {
		t.Fatalf("SetHasPopup: %v", err)
	}
	info, err = owner.A11y()
	if err != nil || !info.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("SetHasPopup flags = %#x err=%v", info.Flags, err)
	}
	if !info.HasFlag(wenyi.A11yFlagFocusable) {
		t.Fatalf("SetHasPopup clobbered focusable flag: %#x", info.Flags)
	}
	relations, err = owner.A11yRelations()
	if err != nil || relations.Controls != popup.Handle() {
		t.Fatalf("SetHasPopup controls = %+v err=%v", relations, err)
	}
	requireStatus(t, SetHasPopup(owner, nil), wenyi.StatusInvalidHandle)
	requireStatus(t, SetHasPopup(nil, popup), wenyi.StatusInvalidHandle)
	stalePopup, err := wenyi.NewPopupE(root, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("second popup: %v", err)
	}
	staleHandle := stalePopup.Handle()
	if err := stalePopup.Destroy(); err != nil {
		t.Fatalf("destroy popup: %v", err)
	}
	if staleHandle == 0 {
		t.Fatal("popup handle was zero")
	}
	requireStatus(t, SetHasPopup(owner, stalePopup), wenyi.StatusInvalidHandle)
	staleOwner, err := NewButton(root, ButtonOptions{Label: "Stale"})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	if err := staleOwner.Destroy(); err != nil {
		t.Fatalf("destroy button: %v", err)
	}
	requireStatus(t, SetHasPopup(staleOwner, popup), wenyi.StatusInvalidHandle)
}

func TestBindingAndBindNative(t *testing.T) {
	state := "one"
	reads, writes := 0, 0
	var writeErr error
	validate := func(v string) error {
		if v == "invalid" {
			return errors.New("validation rejected")
		}
		return nil
	}
	binding := Binding[string]{
		Read: func() (string, error) { reads++; return state, nil },
		Write: func(v string) error {
			writes++
			if writeErr != nil {
				return writeErr
			}
			state = v
			return nil
		},
		Validate: validate,
	}
	got, err := binding.Value()
	if err != nil || got != "one" || reads != 1 {
		t.Fatalf("Binding.Value = %q err=%v reads=%d", got, err, reads)
	}
	state = "two"
	got, err = binding.Value()
	if err != nil || got != "two" || reads != 2 {
		t.Fatalf("Binding.Value after external update = %q err=%v reads=%d", got, err, reads)
	}
	if err := binding.Set("invalid"); err == nil || err.Error() != "validation rejected" || writes != 0 {
		t.Fatalf("Binding.Set invalid err=%v writes=%d", err, writes)
	}
	if err := binding.Set("three"); err != nil || state != "three" || writes != 1 {
		t.Fatalf("Binding.Set valid state=%q err=%v writes=%d", state, err, writes)
	}
	sentinel := errors.New("write failure")
	writeErr = sentinel
	if err := binding.Set("four"); !errors.Is(err, sentinel) || writes != 2 {
		t.Fatalf("Binding.Set write error = %v writes=%d", err, writes)
	}
	readErr := errors.New("read failure")
	failingRead := Binding[string]{Read: func() (string, error) { return "", readErr }}
	if _, err := failingRead.Value(); !errors.Is(err, readErr) {
		t.Fatalf("Binding.Value read error = %v", err)
	}
	var zero Binding[int]
	requireStatus(t, func() error { _, err := zero.Value(); return err }(), wenyi.StatusInvalidState)
	requireStatus(t, zero.Set(1), wenyi.StatusInvalidState)

	_, window, root := newTestWindow(t)
	text, err := NewText(root, TextOptions{Text: "initial"})
	if err != nil {
		t.Fatalf("NewText: %v", err)
	}
	textBinding := BindNative[string](
		text,
		wenyi.PropText,
		func(v string) wenyi.Value { return wenyi.StringValue(v) },
		func(v wenyi.Value) (string, error) {
			if v.Kind != wenyi.KindString {
				return "", errors.New("property is not a string")
			}
			return v.String, nil
		},
	)
	if got, err := textBinding.Value(); err != nil || got != "initial" {
		t.Fatalf("text binding initial = %q err=%v", got, err)
	}
	if err := textBinding.Set("updated"); err != nil || text.Text() != "updated" {
		t.Fatalf("text binding Set = text %q err=%v", text.Text(), err)
	}
	if err := text.SetText("native-change"); err != nil {
		t.Fatalf("text.SetText: %v", err)
	}
	if got, err := textBinding.Value(); err != nil || got != "native-change" {
		t.Fatalf("text binding after native change = %q err=%v", got, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	button, err := NewButton(root, ButtonOptions{Label: "Flag"})
	if err != nil {
		t.Fatalf("NewButton: %v", err)
	}
	enabled := BindNative[bool](
		button,
		wenyi.PropEnabled,
		wenyi.BoolValue,
		func(v wenyi.Value) (bool, error) {
			if v.Kind != wenyi.KindBool {
				return false, errors.New("property is not a bool")
			}
			return v.Bool, nil
		},
	)
	if got, err := enabled.Value(); err != nil || !got {
		t.Fatalf("enabled initial = %v err=%v", got, err)
	}
	if err := enabled.Set(false); err != nil || button.Enabled() {
		t.Fatalf("enabled.Set(false) = enabled %v err=%v", button.Enabled(), err)
	}
	if err := button.SetEnabled(true); err != nil {
		t.Fatalf("button.SetEnabled: %v", err)
	}
	if got, err := enabled.Value(); err != nil || !got {
		t.Fatalf("enabled after native update = %v err=%v", got, err)
	}

	var nilElement *wenyi.Element
	nilBinding := BindNative[string](
		nilElement,
		wenyi.PropText,
		func(v string) wenyi.Value { return wenyi.StringValue(v) },
		func(v wenyi.Value) (string, error) { return v.String, nil },
	)
	requireStatus(t, func() error { _, err := nilBinding.Value(); return err }(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilBinding.Set("x"), wenyi.StatusInvalidHandle)
	noEncode := BindNative[string](
		text,
		wenyi.PropText,
		nil,
		func(v wenyi.Value) (string, error) { return v.String, nil },
	)
	requireStatus(t, noEncode.Set("x"), wenyi.StatusInvalidArgument)
	noDecode := BindNative[string](
		text,
		wenyi.PropText,
		func(v string) wenyi.Value { return wenyi.StringValue(v) },
		nil,
	)
	requireStatus(t, func() error { _, err := noDecode.Value(); return err }(), wenyi.StatusInvalidArgument)
	decodeErr := errors.New("decode failure")
	failingDecode := BindNative[string](
		text,
		wenyi.PropText,
		func(v string) wenyi.Value { return wenyi.StringValue(v) },
		func(v wenyi.Value) (string, error) { return "", decodeErr },
	)
	if _, err := failingDecode.Value(); !errors.Is(err, decodeErr) {
		t.Fatalf("BindNative decode error = %v", err)
	}
}
