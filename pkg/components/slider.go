// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// SliderRecipe is the explicit local styling recipe for a native Range-based
// slider. Embedded Recipe supplies base/text/state styles. Non-zero color
// fields map to native track/thumb color properties; size fields map to native
// control geometry properties (zero keeps native defaults).
type SliderRecipe struct {
	Recipe
	TrackColor       wenyi.Color
	TrackActiveColor wenyi.Color
	ThumbColor       wenyi.Color
	ControlSize      int64
	TrackSize        float32
	ThumbSize        float32
}

// SliderOptions configures a plain native Range (WY_TYPE_RANGE) slider.
// Value, Min, Max and Step are finite numbers; Min must be less than Max and
// Step must be non-negative (native core clamps Value into [Min, Max] and uses
// a 0.01 increment fallback when Step is zero). Vertical is accepted in the
// option value for API completeness but the current public Range contract has
// no vertical-orientation property, so NewSlider rejects Vertical=true with
// structured StatusUnsupported instead of emulating a private slider state.
// Controlled, when non-nil, supplies the initial value through one Read and
// writes native committed value changes through Binding.Set; errors/panics are
// routed to OnError. Native slider state remains authoritative. NewSlider
// returns a *ControlledElement with deterministic Close/Destroy teardown.
type SliderOptions struct {
	Value      float64
	Min        float64
	Max        float64
	Step       float64
	Vertical   bool
	Disabled   bool
	Controlled *Binding[float64]
	OnError    func(error)
	Recipe     *SliderRecipe
	BaseOptions
}

// PlainSliderRecipe returns an explicit browser-like plain SliderRecipe for p
// using horizontal default geometry (override Style for custom sizing).
func PlainSliderRecipe(p Palette) SliderRecipe {
	return plainSliderRecipe(p)
}

func plainSliderRecipe(p Palette) SliderRecipe {
	base := wenyi.NewStyle().
		PaddingHV(2, 2).
		Radius(4).
		Width(160).
		Height(28)
	recipe := PlainRecipe(p)
	recipe.Base = base
	recipe.Text = recipe.Text.Size(14).Wrap(false)
	recipe.States = StateStyles{
		Hover:    base.Background(p.Surface),
		Focus:    base.Background(p.Accent).Border(1, p.FocusRing),
		Disabled: base.Opacity(0.5),
		Error:    base.Border(1, p.Danger),
	}
	return SliderRecipe{
		Recipe:           recipe,
		TrackColor:       p.Border,
		TrackActiveColor: p.Primary,
		ThumbColor:       p.PrimaryText,
		ControlSize:      wenyi.ControlSizeDefault,
	}
}

func validateSliderRecipe(op string, recipe SliderRecipe) error {
	switch recipe.ControlSize {
	case wenyi.ControlSizeDefault, wenyi.ControlSizeSmall, wenyi.ControlSizeMedium, wenyi.ControlSizeLarge:
	default:
		return errorf(op, wenyi.StatusInvalidArgument, "slider control size is invalid")
	}
	if !validFiniteNonNegative(recipe.TrackSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "slider track size must be finite and non-negative")
	}
	if !validFiniteNonNegative(recipe.ThumbSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "slider thumb size must be finite and non-negative")
	}
	return nil
}

func resolveSliderRecipe(op string, explicit *SliderRecipe, base BaseOptions) (SliderRecipe, BaseOptions, error) {
	var recipe SliderRecipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = SliderRecipe{Recipe: *base.Recipe}
	default:
		recipe = plainSliderRecipe(activePalette(base.Palette))
	}
	if err := validateSliderRecipe(op, recipe); err != nil {
		return SliderRecipe{}, BaseOptions{}, err
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe, base, nil
}

func validateSliderRange(op string, value, minimum, maximum, step float64, allowRangeClamp bool) error {
	if !validFiniteFloat64(minimum) || !validFiniteFloat64(maximum) || !validFiniteFloat64(step) {
		return errorf(op, wenyi.StatusInvalidArgument, "slider bounds and step must be finite")
	}
	if !validFiniteFloat64(value) {
		return errorf(op, wenyi.StatusInvalidArgument, "slider value must be finite")
	}
	if minimum >= maximum {
		return errorf(op, wenyi.StatusInvalidArgument, "slider minimum must be less than maximum")
	}
	if step < 0 {
		return errorf(op, wenyi.StatusInvalidArgument, "slider step must be non-negative")
	}
	if !allowRangeClamp && (value < minimum || value > maximum) {
		return errorf(op, wenyi.StatusInvalidArgument, "slider value is out of range")
	}
	return nil
}

func applySliderStyleProps(el *wenyi.Element, recipe SliderRecipe) error {
	props := make(map[wenyi.Property]wenyi.Value, 6)
	addColor := func(prop wenyi.Property, c wenyi.Color) {
		if c != (wenyi.Color{}) {
			props[prop] = wenyi.ColorValue(c)
		}
	}
	addColor(wenyi.PropTrackColor, recipe.TrackColor)
	addColor(wenyi.PropTrackActiveColor, recipe.TrackActiveColor)
	addColor(wenyi.PropThumbColor, recipe.ThumbColor)
	if recipe.ControlSize != 0 {
		props[wenyi.PropControlSize] = wenyi.IntValue(recipe.ControlSize)
	}
	if recipe.TrackSize > 0 {
		props[wenyi.PropTrackSize] = wenyi.FloatValue(float64(recipe.TrackSize))
	}
	if recipe.ThumbSize > 0 {
		props[wenyi.PropThumbSize] = wenyi.FloatValue(float64(recipe.ThumbSize))
	}
	if len(props) == 0 {
		return nil
	}
	return el.SetMany(props)
}

// NewSlider creates a plain native Range slider with explicit recipe styling,
// bounds/step/vertical/disabled state, native Slider role and an optional
// controlled float binding. All options and the controlled initial read are
// validated before node creation; failures clean up partial nodes. The returned
// *ControlledElement embeds *wenyi.Element and provides idempotent
// Close/Destroy subscription/node teardown.
func NewSlider(parent *wenyi.Element, opts SliderOptions) (*ControlledElement, error) {
	const op = "components.NewSlider"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if err := validateSliderRange(op, opts.Value, opts.Min, opts.Max, opts.Step, true); err != nil {
		return nil, err
	}
	if opts.Vertical {
		return nil, errorf(op, wenyi.StatusUnsupported, "native Range does not expose vertical orientation")
	}
	recipe, base, err := resolveSliderRecipe(op, opts.Recipe, opts.BaseOptions)
	if err != nil {
		return nil, err
	}
	initial := opts.Value
	if opts.Controlled != nil {
		value, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		if !validFiniteFloat64(value) {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "controlled slider initial value must be finite")
		}
		initial = value
	}
	el, err := checkCreated(wenyi.NewRange(parent, initial, opts.Min, opts.Max, opts.Step, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe.Recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if err := applySliderStyleProps(el, recipe); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	var sub *wenyi.Subscription
	if opts.Controlled != nil {
		var subErr error
		sub, subErr = el.OnValueChange(func(value float64) {
			writeControlledValue(opts.Controlled, value, opts.OnError)
		})
		if subErr != nil {
			destroyAfterError(el)
			return nil, subErr
		}
	}
	return newControlledElement(el, sub), nil
}
