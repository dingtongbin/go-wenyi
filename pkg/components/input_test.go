// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestInputAndTextAreaConstructorsAndStateStyles(t *testing.T) {
	_, window, root := newTestWindow(t)

	border := wenyi.RGB(90, 100, 110)
	focusBorder := wenyi.RGB(15, 75, 210)
	invalidBorder := wenyi.RGB(200, 30, 30)
	baseStyle := wenyi.NewStyle().
		Width(240).
		Height(38).
		Background(wenyi.RGB(250, 250, 250)).
		Border(1, border).
		Radius(6)
	textStyle := wenyi.NewTextStyle().Size(16).Color(wenyi.RGB(25, 35, 45)).Wrap(false)
	focusStyle := baseStyle.Border(2, focusBorder)
	errorStyle := baseStyle.Border(2, invalidBorder)
	disabledStyle := baseStyle.Opacity(0.4)
	recipe := InputRecipe{
		Recipe: Recipe{
			Base: baseStyle,
			Text: textStyle,
			States: StateStyles{
				Focus:    focusStyle,
				Error:    errorStyle,
				Disabled: disabledStyle,
			},
		},
		BorderColor:        border,
		FocusBorderColor:   focusBorder,
		InvalidBorderColor: invalidBorder,
	}

	input, err := NewInput(root, InputOptions{
		Placeholder: "Email",
		Value:       "user@example.com",
		ReadOnly:    true,
		Secure:      true,
		MaxLength:   64,
		Multiline:   true,
		Recipe:      &recipe,
		BaseOptions: BaseOptions{
			DebugName: "email-input",
			A11y: A11yOptions{
				Name:        "Email address",
				Description: "Primary email",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewInput: %v", err)
	}
	requireAlive(t, input, testTypeInput, root, "NewInput")
	if input.Text() != "user@example.com" || input.Placeholder() != "Email" {
		t.Fatalf("input text/placeholder = %q/%q", input.Text(), input.Placeholder())
	}
	if !input.ReadOnly() || !input.Secure() || input.DebugName() != "email-input" {
		t.Fatalf("input flags = readonly:%v secure:%v debug:%q",
			input.ReadOnly(), input.Secure(), input.DebugName())
	}
	stateValues, err := input.GetMany([]wenyi.Property{
		wenyi.PropMaxLength,
		wenyi.PropMultiline,
	})
	if err != nil || len(stateValues) != 2 {
		t.Fatalf("input GetMany: values=%+v err=%v", stateValues, err)
	}
	if stateValues[0].Int64 != 64 || !stateValues[1].Bool {
		t.Fatalf("input properties = %+v, want max=64 multiline=true", stateValues)
	}
	if input.Style() != baseStyle || input.TextStyle() != textStyle {
		t.Fatal("NewInput did not retain explicit base/text recipe styles")
	}
	for _, state := range []wenyi.State{
		wenyi.StateHover, wenyi.StatePressed, wenyi.StateFocus,
		wenyi.StateSelected, wenyi.StateDisabled, wenyi.StateError,
	} {
		want := state == wenyi.StateFocus || state == wenyi.StateDisabled || state == wenyi.StateError
		requireStateStyleInstalled(t, input, state, want)
	}
	inputA11y, err := input.A11y()
	if err != nil {
		t.Fatalf("input A11y: %v", err)
	}
	if inputA11y.Role != wenyi.A11yRoleTextInput || inputA11y.Name != "Email address" ||
		inputA11y.Description != "Primary email" || !inputA11y.HasFlag(wenyi.A11yFlagSecure) ||
		!inputA11y.HasFlag(wenyi.A11yFlagFocusable) {
		t.Fatalf("input a11y = %+v", inputA11y)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit input: %v", err)
	}
	computed, err := input.ComputedStyle()
	if err != nil {
		t.Fatalf("input ComputedStyle: %v", err)
	}
	if computed.Width.Kind != wenyi.LengthPx || computed.Width.Value != 240 ||
		computed.Height.Kind != wenyi.LengthPx || computed.Height.Value != 38 ||
		computed.Background != wenyi.RGB(250, 250, 250) || computed.BorderColor != border ||
		computed.BorderWidth != [4]float32{1, 1, 1, 1} ||
		computed.BorderRadius != [4]float32{6, 6, 6, 6} {
		t.Fatalf("input computed style = %+v", computed)
	}

	// Focus state uses the explicit focus border.
	if err := input.Focus(); err != nil {
		t.Fatalf("input Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused input: %v", err)
	}
	state, err := input.StyleState()
	if err != nil || state != wenyi.StateFocus {
		t.Fatalf("focused StyleState = %v err=%v, want focus", state, err)
	}
	computed, err = input.ComputedStyle()
	if err != nil || computed.BorderColor != focusBorder ||
		computed.BorderWidth != [4]float32{2, 2, 2, 2} {
		t.Fatalf("focused input computed style = %+v err=%v", computed, err)
	}

	// Invalid state uses the explicit error border and native a11y flag.
	if err := input.Blur(); err != nil {
		t.Fatalf("input Blur: %v", err)
	}
	if err := input.SetInvalid(true); err != nil {
		t.Fatalf("input SetInvalid: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit invalid input: %v", err)
	}
	state, err = input.StyleState()
	if err != nil || state != wenyi.StateError {
		t.Fatalf("invalid StyleState = %v err=%v, want error", state, err)
	}
	computed, err = input.ComputedStyle()
	if err != nil || computed.BorderColor != invalidBorder ||
		computed.BorderWidth != [4]float32{2, 2, 2, 2} {
		t.Fatalf("invalid input computed style = %+v err=%v", computed, err)
	}
	inputA11y, err = input.A11y()
	if err != nil || !inputA11y.HasFlag(wenyi.A11yFlagInvalid) {
		t.Fatalf("invalid input a11y = %+v err=%v", inputA11y, err)
	}
	if err := input.SetInvalid(false); err != nil {
		t.Fatalf("input clear invalid: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit cleared input: %v", err)
	}
	computed, err = input.ComputedStyle()
	if err != nil || computed.BorderColor != border || computed.BorderWidth != [4]float32{1, 1, 1, 1} {
		t.Fatalf("cleared input computed style = %+v err=%v", computed, err)
	}

	// Disabled state uses the explicit disabled style.
	if err := input.SetEnabled(false); err != nil {
		t.Fatalf("input SetEnabled(false): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled input: %v", err)
	}
	state, err = input.StyleState()
	if err != nil || state != wenyi.StateDisabled {
		t.Fatalf("disabled StyleState = %v err=%v, want disabled", state, err)
	}
	computed, err = input.ComputedStyle()
	if err != nil {
		t.Fatalf("disabled input ComputedStyle: %v", err)
	}
	requireNear(t, computed.Opacity, 0.4, "disabled input opacity")

	// TextArea uses the explicit plain defaults derived from the supplied palette.
	p := PlainPalette()
	p.Background = wenyi.RGB(252, 250, 245)
	p.Border = wenyi.RGB(180, 160, 140)
	p.Text = wenyi.RGB(30, 20, 10)
	p.FocusRing = wenyi.RGB(10, 120, 200)
	p.Danger = wenyi.RGB(190, 30, 40)
	area, err := NewTextArea(root, TextAreaOptions{
		Placeholder: "Bio",
		Value:       "Line one\nLine two",
		ReadOnly:    true,
		Secure:      true,
		MaxLength:   120,
		AcceptTab:   true,
		BaseOptions: BaseOptions{
			DebugName: "bio-textarea",
			A11y: A11yOptions{
				Name:        "Biography",
				Description: "Short biography",
			},
			Palette: &p,
		},
	})
	if err != nil {
		t.Fatalf("NewTextArea: %v", err)
	}
	requireAlive(t, area, testTypeTextArea, root, "NewTextArea")
	areaRecipe := PlainTextAreaRecipe(p)
	if area.Style() != areaRecipe.Base || area.TextStyle() != areaRecipe.Text {
		t.Fatal("NewTextArea did not apply plain textarea recipe for palette")
	}
	if area.Text() != "Line one\nLine two" || area.Placeholder() != "Bio" ||
		!area.ReadOnly() || !area.Secure() || area.DebugName() != "bio-textarea" {
		t.Fatalf("textarea state = text:%q placeholder:%q readonly:%v secure:%v debug:%q",
			area.Text(), area.Placeholder(), area.ReadOnly(), area.Secure(), area.DebugName())
	}
	areaValues, err := area.GetMany([]wenyi.Property{
		wenyi.PropMaxLength,
		wenyi.PropMultiline,
		wenyi.PropAcceptTab,
	})
	if err != nil || len(areaValues) != 3 {
		t.Fatalf("textarea GetMany: values=%+v err=%v", areaValues, err)
	}
	if areaValues[0].Int64 != 120 || !areaValues[1].Bool || !areaValues[2].Bool {
		t.Fatalf("textarea properties = %+v, want max=120 multiline=true acceptTab=true", areaValues)
	}
	for _, state := range []wenyi.State{wenyi.StateFocus, wenyi.StateDisabled, wenyi.StateError} {
		requireStateStyleInstalled(t, area, state, true)
	}
	requireStateStyleInstalled(t, area, wenyi.StateHover, false)
	areaA11y, err := area.A11y()
	if err != nil || areaA11y.Role != wenyi.A11yRoleTextInput || areaA11y.Name != "Biography" ||
		areaA11y.Description != "Short biography" || !areaA11y.HasFlag(wenyi.A11yFlagSecure) {
		t.Fatalf("textarea a11y = %+v err=%v", areaA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit textarea: %v", err)
	}
	areaComputed, err := area.ComputedStyle()
	if err != nil {
		t.Fatalf("textarea ComputedStyle: %v", err)
	}
	if areaComputed.Width.Value != 220 || areaComputed.Height.Value != 96 ||
		areaComputed.Background != p.Background || areaComputed.BorderColor != p.Border ||
		areaComputed.BorderRadius != [4]float32{4, 4, 4, 4} {
		t.Fatalf("textarea computed style = %+v", areaComputed)
	}

	// Explicit BaseOptions.Style/TextStyle override default recipes and a11y role override applies.
	overrideStyle := wenyi.NewStyle().Width(150).Height(32).Background(wenyi.RGB(20, 30, 40))
	overrideText := wenyi.NewTextStyle().Size(15).Color(wenyi.RGB(230, 220, 210))
	overridden, err := NewInput(root, InputOptions{
		Value: "override",
		BaseOptions: BaseOptions{
			Style:     &overrideStyle,
			TextStyle: &overrideText,
			Palette:   &p,
			A11y: A11yOptions{
				Role: wenyi.A11yRoleGeneric,
				Name: "Generic input",
			},
		},
	})
	if err != nil {
		t.Fatalf("overridden NewInput: %v", err)
	}
	if overridden.Style() != overrideStyle || overridden.TextStyle() != overrideText {
		t.Fatal("BaseOptions Style/TextStyle did not override input recipe")
	}
	overriddenA11y, err := overridden.A11y()
	if err != nil || overriddenA11y.Role != wenyi.A11yRoleGeneric || overriddenA11y.Name != "Generic input" {
		t.Fatalf("overridden input a11y = %+v err=%v", overriddenA11y, err)
	}
}

func TestInputAndTextAreaControlledBindings(t *testing.T) {
	_, window, root := newTestWindow(t)

	state := "seed"
	reads, writes := 0, 0
	var writeErr error
	var routed []error
	sentinel := errors.New("write failed")
	binding := Binding[string]{
		Read: func() (string, error) {
			reads++
			return state, nil
		},
		Write: func(v string) error {
			writes++
			if writeErr != nil {
				return writeErr
			}
			state = v
			return nil
		},
	}
	input, err := NewInput(root, InputOptions{
		Value:      "ignored",
		Controlled: &binding,
		OnError: func(err error) {
			routed = append(routed, err)
		},
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(200).Height(36).Background(wenyi.RGB(255, 255, 255))),
		},
	})
	if err != nil {
		t.Fatalf("controlled NewInput: %v", err)
	}
	if reads != 1 || writes != 0 || input.Text() != "seed" {
		t.Fatalf("initial controlled input = reads:%d writes:%d text:%q", reads, writes, input.Text())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit controlled input: %v", err)
	}
	if err := input.Focus(); err != nil {
		t.Fatalf("controlled input Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused controlled input: %v", err)
	}
	if err := window.InjectText("X"); err != nil {
		t.Fatalf("InjectText X: %v", err)
	}
	firstValue := input.Text()
	if !strings.Contains(firstValue, "X") || !strings.Contains(firstValue, "seed") || firstValue == "seed" {
		t.Fatalf("controlled input text after injection = %q", firstValue)
	}
	if reads != 1 || writes != 1 || state != firstValue || len(routed) != 0 {
		t.Fatalf("controlled write = reads:%d writes:%d state:%q routed:%v", reads, writes, state, routed)
	}

	// Binding write errors route to OnError while native text state remains authoritative.
	writeErr = sentinel
	if err := window.InjectText("Y"); err != nil {
		t.Fatalf("InjectText Y: %v", err)
	}
	secondValue := input.Text()
	if secondValue == firstValue || !strings.Contains(secondValue, "Y") {
		t.Fatalf("controlled input text after second injection = %q", secondValue)
	}
	if reads != 1 || writes != 2 || state != firstValue || len(routed) != 1 ||
		!errors.Is(routed[0], sentinel) {
		t.Fatalf("controlled write error = reads:%d writes:%d state:%q routed:%v",
			reads, writes, state, routed)
	}

	// Programmatic native mutation does not write the binding or re-read it.
	writeErr = nil
	if err := input.SetText("programmatic"); err != nil {
		t.Fatalf("controlled input SetText: %v", err)
	}
	if input.Text() != "programmatic" || reads != 1 || writes != 2 || state != firstValue {
		t.Fatalf("no-feedback check = text:%q reads:%d writes:%d state:%q",
			input.Text(), reads, writes, state)
	}

	// Validation errors in Binding.Set are routed without calling Write.
	validatedWrites := 0
	var validatedRouted []error
	validationErr := errors.New("validation rejected")
	validated := Binding[string]{
		Read: func() (string, error) { return "", nil },
		Write: func(string) error {
			validatedWrites++
			return nil
		},
		Validate: func(v string) error {
			if strings.Contains(v, "!") {
				return validationErr
			}
			return nil
		},
	}
	validatedInput, err := NewInput(root, InputOptions{
		Controlled: &validated,
		OnError:    func(err error) { validatedRouted = append(validatedRouted, err) },
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(200).Height(36)),
		},
	})
	if err != nil {
		t.Fatalf("validated controlled NewInput: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit validated input: %v", err)
	}
	if err := validatedInput.Focus(); err != nil {
		t.Fatalf("validated input Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused validated input: %v", err)
	}
	if err := window.InjectText("ok"); err != nil {
		t.Fatalf("InjectText ok: %v", err)
	}
	if validatedWrites != 1 || len(validatedRouted) != 0 {
		t.Fatalf("validated write ok = writes:%d routed:%v", validatedWrites, validatedRouted)
	}
	if err := window.InjectText("!"); err != nil {
		t.Fatalf("InjectText !: %v", err)
	}
	if validatedWrites != 1 || len(validatedRouted) != 1 ||
		!errors.Is(validatedRouted[0], validationErr) {
		t.Fatalf("validated rejection = writes:%d routed:%v", validatedWrites, validatedRouted)
	}

	// TextArea controlled path also reads once and writes committed text.
	areaState := "area"
	areaReads, areaWrites := 0, 0
	areaBinding := Binding[string]{
		Read: func() (string, error) {
			areaReads++
			return areaState, nil
		},
		Write: func(v string) error {
			areaWrites++
			areaState = v
			return nil
		},
	}
	area, err := NewTextArea(root, TextAreaOptions{
		Controlled: &areaBinding,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(220).Height(96)),
		},
	})
	if err != nil {
		t.Fatalf("controlled NewTextArea: %v", err)
	}
	if areaReads != 1 || areaWrites != 0 || area.Text() != "area" {
		t.Fatalf("initial controlled textarea = reads:%d writes:%d text:%q",
			areaReads, areaWrites, area.Text())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit controlled textarea: %v", err)
	}
	if err := area.Focus(); err != nil {
		t.Fatalf("controlled textarea Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused controlled textarea: %v", err)
	}
	if err := window.InjectText("Z"); err != nil {
		t.Fatalf("InjectText textarea: %v", err)
	}
	areaValue := area.Text()
	if !strings.Contains(areaValue, "Z") || !strings.Contains(areaValue, "area") {
		t.Fatalf("controlled textarea value = %q", areaValue)
	}
	if areaReads != 1 || areaWrites != 1 || areaState != areaValue {
		t.Fatalf("controlled textarea write = reads:%d writes:%d state:%q",
			areaReads, areaWrites, areaState)
	}
}

func TestInputValidationAndCleanup(t *testing.T) {
	_, _, root := newTestWindow(t)
	before := rootChildCount(t, root)
	sentinel := errors.New("read failed")

	invalid := []struct {
		name     string
		call     func() (*wenyi.Element, error)
		status   wenyi.Status
		matchErr error
	}{
		{"input nil parent", func() (*wenyi.Element, error) {
			return NewInput(nil, InputOptions{})
		}, wenyi.StatusInvalidHandle, nil},
		{"input placeholder NUL", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{Placeholder: "bad\x00hint"})
		}, wenyi.StatusInvalidArgument, nil},
		{"input placeholder invalid UTF-8", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{Placeholder: string([]byte{0xff})})
		}, wenyi.StatusInvalidArgument, nil},
		{"input value NUL", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{Value: "bad\x00value"})
		}, wenyi.StatusInvalidArgument, nil},
		{"input value invalid UTF-8", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{Value: string([]byte{0xff})})
		}, wenyi.StatusInvalidArgument, nil},
		{"input max length negative", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{MaxLength: -1})
		}, wenyi.StatusInvalidArgument, nil},
		{"input max length too large", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{MaxLength: maxComponentStringBytes + 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"input debug NUL", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{BaseOptions: BaseOptions{DebugName: "bad\x00debug"}})
		}, wenyi.StatusInvalidArgument, nil},
		{"input a11y name invalid UTF-8", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{BaseOptions: BaseOptions{
				A11y: A11yOptions{Name: string([]byte{0xff})},
			}})
		}, wenyi.StatusInvalidArgument, nil},
		{"input a11y description NUL", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{BaseOptions: BaseOptions{
				A11y: A11yOptions{Description: "bad\x00description"},
			}})
		}, wenyi.StatusInvalidArgument, nil},
		{"input invalid style", func() (*wenyi.Element, error) {
			return NewInput(root, InputOptions{BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			}})
		}, wenyi.StatusInvalidArgument, nil},
		{"input controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[string]{Read: func() (string, error) { return "", nil }}
			return NewInput(root, InputOptions{Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"input controlled read nil", func() (*wenyi.Element, error) {
			binding := Binding[string]{Write: func(string) error { return nil }}
			return NewInput(root, InputOptions{Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"input controlled read error", func() (*wenyi.Element, error) {
			binding := Binding[string]{
				Read:  func() (string, error) { return "", sentinel },
				Write: func(string) error { return nil },
			}
			return NewInput(root, InputOptions{Controlled: &binding})
		}, 0, sentinel},
		{"input controlled initial NUL", func() (*wenyi.Element, error) {
			binding := Binding[string]{
				Read:  func() (string, error) { return "bad\x00initial", nil },
				Write: func(string) error { return nil },
			}
			return NewInput(root, InputOptions{Controlled: &binding})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea placeholder NUL", func() (*wenyi.Element, error) {
			return NewTextArea(root, TextAreaOptions{Placeholder: "bad\x00hint"})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea value invalid UTF-8", func() (*wenyi.Element, error) {
			return NewTextArea(root, TextAreaOptions{Value: string([]byte{0xff})})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea max length too large", func() (*wenyi.Element, error) {
			return NewTextArea(root, TextAreaOptions{MaxLength: maxComponentStringBytes + 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea debug NUL", func() (*wenyi.Element, error) {
			return NewTextArea(root, TextAreaOptions{BaseOptions: BaseOptions{DebugName: "bad\x00debug"}})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea invalid style", func() (*wenyi.Element, error) {
			return NewTextArea(root, TextAreaOptions{BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Height(float32(math.Inf(1)))),
			}})
		}, wenyi.StatusInvalidArgument, nil},
		{"textarea controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[string]{Read: func() (string, error) { return "", nil }}
			return NewTextArea(root, TextAreaOptions{Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"textarea controlled initial invalid UTF-8", func() (*wenyi.Element, error) {
			binding := Binding[string]{
				Read:  func() (string, error) { return string([]byte{0xff}), nil },
				Write: func(string) error { return nil },
			}
			return NewTextArea(root, TextAreaOptions{Controlled: &binding})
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

func TestInputTextAreaRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)
	inputStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(20).
		Width(200).
		Height(40).
		Background(wenyi.RGB(240, 245, 250)).
		Border(1, wenyi.RGB(20, 40, 60)).
		Radius(4)
	areaStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(90).
		Width(220).
		Height(80).
		Background(wenyi.RGB(250, 240, 240)).
		Border(1, wenyi.RGB(80, 40, 40)).
		Radius(4)
	input, err := NewInput(root, InputOptions{
		Placeholder: "Search",
		Value:       "Text",
		BaseOptions: BaseOptions{Style: &inputStyle},
	})
	if err != nil {
		t.Fatalf("render NewInput: %v", err)
	}
	area, err := NewTextArea(root, TextAreaOptions{
		Placeholder: "Body",
		Value:       "Line",
		BaseOptions: BaseOptions{Style: &areaStyle},
	})
	if err != nil {
		t.Fatalf("render NewTextArea: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit inputs: %v", err)
	}
	inputRect, err := input.Layout()
	if err != nil || inputRect != (wenyi.Rect{X: 20, Y: 20, W: 200, H: 40}) {
		t.Fatalf("input layout = %+v err=%v", inputRect, err)
	}
	areaRect, err := area.Layout()
	if err != nil || areaRect != (wenyi.Rect{X: 20, Y: 90, W: 220, H: 80}) {
		t.Fatalf("textarea layout = %+v err=%v", areaRect, err)
	}
	requireColorNear(t, capturePixel(t, window, 210, 50), wenyi.RGB(240, 245, 250), 2, "input background pixel")
	requireColorNear(t, capturePixel(t, window, 210, 150), wenyi.RGB(250, 240, 240), 2, "textarea background pixel")
}
