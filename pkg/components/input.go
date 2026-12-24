// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// InputRecipe is the explicit local styling recipe for Input and TextArea.
// Embedded Recipe supplies base/text/state styles. BorderColor,
// FocusBorderColor and InvalidBorderColor are non-zero recipe border colors
// applied to the base/focus/error styles; BaseOptions.Style and TextStyle still
// override the resolved base/text styles. No palette or theme is consulted when
// an explicit recipe is supplied.
type InputRecipe struct {
	Recipe
	BorderColor        wenyi.Color
	FocusBorderColor   wenyi.Color
	InvalidBorderColor wenyi.Color
}

// InputOptions configures a plain native Input (WY_TYPE_INPUT) component.
// Placeholder and Value are UTF-8 text; Value is overridden by the initial
// Controlled read when Controlled is non-nil. ReadOnly, Secure, MaxLength
// (0 = unset) and Multiline map to native input properties; native contract
// accepts accept-tab only on TextArea, and editable is not in the Input or
// TextArea type contract and is not exposed here. Controlled writes the
// component's committed native string value through Binding.Set on semantic
// text changes; binding errors/panics are routed to OnError when non-nil.
// Native text editing remains authoritative and no cached copy or refresh loop
// is created. NewInput returns a *ControlledElement whose Close/Destroy release
// helper subscriptions deterministically; without Close, subscriptions live
// until App/scene close.
type InputOptions struct {
	Placeholder string
	Value       string
	ReadOnly    bool
	Secure      bool
	MaxLength   int64
	Multiline   bool
	Controlled  *Binding[string]
	OnError     func(error)
	Recipe      *InputRecipe
	BaseOptions
}

// TextAreaOptions configures a plain native TextArea (WY_TYPE_TEXT_AREA)
// component. It is multiline by default; Placeholder, Value, ReadOnly, Secure,
// MaxLength, AcceptTab, Controlled, OnError, Recipe and BaseOptions follow
// InputOptions semantics. Controlled reads once at construction and writes
// committed native text values through Binding.Set with errors/panics routed
// to OnError. NewTextArea returns a *ControlledElement with deterministic
// Close/Destroy subscription cleanup.
type TextAreaOptions struct {
	Placeholder string
	Value       string
	ReadOnly    bool
	Secure      bool
	MaxLength   int64
	AcceptTab   bool
	Controlled  *Binding[string]
	OnError     func(error)
	Recipe      *InputRecipe
	BaseOptions
}

// PlainInputRecipe returns an explicit browser-like plain InputRecipe for p:
// white field surface, neutral border/radius/padding, palette text color, and
// explicit focus/disabled/error state styles. Colors are copied values; there
// is no package-global palette.
func PlainInputRecipe(p Palette) InputRecipe {
	base := wenyi.NewStyle().
		Width(200).
		Height(36).
		PaddingHV(6, 10).
		Radius(4).
		Background(p.Background).
		Border(1, p.Border)
	text := wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false)
	return InputRecipe{
		Recipe: Recipe{
			Base: base,
			Text: text,
			States: StateStyles{
				Focus:    base.Border(2, p.FocusRing),
				Error:    base.Border(2, p.Danger),
				Disabled: base.Opacity(0.5),
			},
		},
		BorderColor:        p.Border,
		FocusBorderColor:   p.FocusRing,
		InvalidBorderColor: p.Danger,
	}
}

// PlainTextAreaRecipe returns an explicit browser-like plain InputRecipe for a
// native TextArea: white field surface, neutral border/radius/padding, taller
// default height, wrapping palette text, and explicit focus/disabled/error
// state styles.
func PlainTextAreaRecipe(p Palette) InputRecipe {
	base := wenyi.NewStyle().
		Width(220).
		Height(96).
		Padding(8).
		Radius(4).
		Background(p.Background).
		Border(1, p.Border)
	text := wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true)
	return InputRecipe{
		Recipe: Recipe{
			Base: base,
			Text: text,
			States: StateStyles{
				Focus:    base.Border(2, p.FocusRing),
				Error:    base.Border(2, p.Danger),
				Disabled: base.Opacity(0.5),
			},
		},
		BorderColor:        p.Border,
		FocusBorderColor:   p.FocusRing,
		InvalidBorderColor: p.Danger,
	}
}

func resolveInputRecipe(op string, explicit *InputRecipe, base BaseOptions, textArea bool) InputRecipe {
	var recipe InputRecipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = InputRecipe{Recipe: *base.Recipe}
	default:
		palette := activePalette(base.Palette)
		if textArea {
			recipe = PlainTextAreaRecipe(palette)
		} else {
			recipe = PlainInputRecipe(palette)
		}
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	if recipe.BorderColor != (wenyi.Color{}) && base.Style == nil {
		recipe.Base = recipe.Base.BorderColor(recipe.BorderColor)
	}
	if recipe.FocusBorderColor != (wenyi.Color{}) {
		if styleInstalled(recipe.States.Focus) {
			recipe.States.Focus = recipe.States.Focus.BorderColor(recipe.FocusBorderColor)
		} else {
			recipe.States.Focus = recipe.Base.BorderColor(recipe.FocusBorderColor)
		}
	}
	if recipe.InvalidBorderColor != (wenyi.Color{}) {
		if styleInstalled(recipe.States.Error) {
			recipe.States.Error = recipe.States.Error.BorderColor(recipe.InvalidBorderColor)
		} else {
			recipe.States.Error = recipe.Base.BorderColor(recipe.InvalidBorderColor)
		}
	}
	return recipe
}

func validateInputOptions(op, placeholder, value string, maxLength int64, base BaseOptions) error {
	if err := validateComponentString(op, "placeholder", placeholder); err != nil {
		return err
	}
	if err := validateComponentString(op, "value", value); err != nil {
		return err
	}
	if maxLength < 0 || maxLength > maxComponentStringBytes {
		return errorf(op, wenyi.StatusInvalidArgument, "input max length is out of range")
	}
	return validateBaseOptions(op, base)
}

func resolveInputValue(op, value string, controlled *Binding[string]) (string, error) {
	if controlled == nil {
		return value, nil
	}
	initial, provided, err := readControlledInitial(op, controlled)
	if err != nil {
		return "", err
	}
	if !provided {
		return value, nil
	}
	if err := validateComponentString(op, "controlled initial value", initial); err != nil {
		return "", err
	}
	return initial, nil
}

func applyInputFlags(el *wenyi.Element, readOnly, secure bool, maxLength int64, multiline, acceptTab bool) error {
	props := make(map[wenyi.Property]wenyi.Value, 5)
	if maxLength != 0 {
		props[wenyi.PropMaxLength] = wenyi.IntValue(maxLength)
	}
	if readOnly {
		props[wenyi.PropReadOnly] = wenyi.BoolValue(true)
	}
	if secure {
		props[wenyi.PropSecure] = wenyi.BoolValue(true)
	}
	if multiline {
		props[wenyi.PropMultiline] = wenyi.BoolValue(true)
	}
	if acceptTab {
		props[wenyi.PropAcceptTab] = wenyi.BoolValue(true)
	}
	if len(props) == 0 {
		return nil
	}
	return el.SetMany(props)
}

// subscribeControlledString writes committed native text input through
// controlled and returns the helper-owned *wenyi.Subscription for deterministic
// cleanup by ControlledElement.Close/Destroy. The App also tracks the
// subscription and releases it on App/scene close; native target destruction
// deactivates it. No package-global registry or cached value is added.
func subscribeControlledString(el *wenyi.Element, controlled *Binding[string], onError func(error)) (*wenyi.Subscription, error) {
	if controlled == nil {
		return nil, nil
	}
	return el.OnTextInput(func(string) {
		writeControlledValue(controlled, el.Text(), onError)
	})
}

// NewInput creates a plain native Input with explicit resolved recipe styling,
// placeholder/value/flags, accessibility metadata and optional controlled text
// binding. All option strings, MaxLength, base options and the controlled
// initial read are validated before node creation; failures clean up any
// partially created node. The returned *ControlledElement embeds *wenyi.Element
// and provides idempotent Close/Destroy that close helper subscriptions and
// destroy the native element deterministically.
func NewInput(parent *wenyi.Element, opts InputOptions) (*ControlledElement, error) {
	const op = "components.NewInput"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateInputOptions(op, opts.Placeholder, opts.Value, opts.MaxLength, opts.BaseOptions); err != nil {
		return nil, err
	}
	initial, err := resolveInputValue(op, opts.Value, opts.Controlled)
	if err != nil {
		return nil, err
	}
	recipe := resolveInputRecipe(op, opts.Recipe, opts.BaseOptions, false)
	el, err := wenyi.NewInputE(parent, opts.Placeholder, initial, recipe.Base, recipe.Text)
	if err != nil {
		return nil, err
	}
	if el, err = checkCreated(el, op); err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe.Recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if err := applyInputFlags(el, opts.ReadOnly, opts.Secure, opts.MaxLength, opts.Multiline, false); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	sub, err := subscribeControlledString(el, opts.Controlled, opts.OnError)
	if err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return newControlledElement(el, sub), nil
}

// NewTextArea creates a plain native TextArea with explicit resolved recipe
// styling, placeholder/value/flags, accessibility metadata and optional
// controlled text binding. Validation and cleanup follow NewInput; the returned
// *ControlledElement provides deterministic Close/Destroy teardown.
func NewTextArea(parent *wenyi.Element, opts TextAreaOptions) (*ControlledElement, error) {
	const op = "components.NewTextArea"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateInputOptions(op, opts.Placeholder, opts.Value, opts.MaxLength, opts.BaseOptions); err != nil {
		return nil, err
	}
	initial, err := resolveInputValue(op, opts.Value, opts.Controlled)
	if err != nil {
		return nil, err
	}
	recipe := resolveInputRecipe(op, opts.Recipe, opts.BaseOptions, true)
	el, err := checkCreated(wenyi.NewTextArea(parent, opts.Placeholder, initial, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe.Recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if err := applyInputFlags(el, opts.ReadOnly, opts.Secure, opts.MaxLength, false, opts.AcceptTab); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	sub, err := subscribeControlledString(el, opts.Controlled, opts.OnError)
	if err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return newControlledElement(el, sub), nil
}
