// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ProgressOptions configures a plain native ProgressBar (WY_TYPE_PROGRESS_BAR).
// NewProgress strictly requires Value to be finite and within [0, 1] and rejects
// out-of-range finite values with StatusInvalidArgument; this wrapper policy is
// stricter than the native feedback value handling, which clamps finite values
// in its progress setter. Indeterminate selects the core's deterministic
// indeterminate segment and Vertical selects the native vertical axis.
// BaseOptions supplies explicit styling, debug name and accessibility metadata;
// no Go timer, ticker or frame loop is created.
type ProgressOptions struct {
	Value         float64
	Indeterminate bool
	Vertical      bool
	BaseOptions
}

// NewProgress creates a plain native ProgressBar with explicit recipe styling,
// finite progress value, optional indeterminate/vertical state and native
// Progress role.
func NewProgress(parent *wenyi.Element, opts ProgressOptions) (*wenyi.Element, error) {
	const op = "components.NewProgress"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if !validFiniteFloat64(opts.Value) || opts.Value < 0 || opts.Value > 1 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "progress value must be finite and between 0 and 1")
	}
	recipe := resolveBaseRecipe(opts.BaseOptions)
	el, err := checkCreated(wenyi.NewProgressBar(parent, opts.Value, opts.Vertical, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Indeterminate {
		if err := el.SetIndeterminate(true); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// NewSpinner creates a plain native Spinner (WY_TYPE_SPINNER) with the given
// finite non-negative size (0 selects the native default 28) and explicit
// recipe options. The component exposes the native Progress role; this helper
// creates no Go timer, ticker or frame loop and never calls Tick.
func NewSpinner(parent *wenyi.Element, size float32, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewSpinner"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	if !validFiniteNonNegative(size) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "spinner size must be finite and non-negative")
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewSpinner(parent, size, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewBadge creates a plain native Badge (WY_TYPE_BADGE) with validated UTF-8
// text, explicit recipe styling and native Label role. When no explicit
// accessibility name is supplied, the badge text is the accessible-name
// fallback so an empty root Label is not exposed.
func NewBadge(parent *wenyi.Element, text string, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewBadge"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "text", text); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	base := opts
	if base.A11y.Name == "" && text != "" {
		base.A11y.Name = text
	}
	el, err := checkCreated(wenyi.NewBadge(parent, text, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}
