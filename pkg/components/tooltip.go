// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TooltipOptions configures a plain native Tooltip (WY_TYPE_TOOLTIP)
// wrapper. Text is validated UTF-8 tooltip text. DelayMS is a non-negative
// native hover delay; zero leaves the native tooltip manual-open only (call
// Show) while a positive value lets the native timed hover path open it after
// the anchor is hovered. Anchor is an optional live element in the same scene;
// the native core follows its hover state, auto-opens after DelayMS, hides on
// leave and positions the tooltip around it (below, flipping above when
// needed). Tooltip type 19 has no placement property, so no Placement option
// is exposed. Recipe is an optional explicit Recipe (BaseOptions.Recipe is
// used when nil); BaseOptions.Style/TextStyle override its resolved Base/Text.
// BaseOptions supplies explicit debug/accessibility metadata; when its
// A11y.Name is empty Text is used as the explicit accessible name and the
// native Tooltip role is preserved unless an explicit role is supplied. No Go
// hover timer, trigger registry, timer loop or theme is created.
type TooltipOptions struct {
	Text    string
	DelayMS int64
	Anchor  *wenyi.Element
	Recipe  *Recipe
	BaseOptions
}

// Tooltip wraps one native Tooltip overlay. Show, Hide and Dismiss invoke
// native component actions; native code owns anchoring, hover timing,
// dismissal and lifecycle events. The embedded Element exposes native T1
// overlay helpers such as OnShown, OnHidden, OnDismissed,
// OnDismissedWithReason, LastDismissReason and OverlayLayer without adding a
// second overlay state machine in Go.
type Tooltip struct {
	*wenyi.Element
}

// PlainTooltipRecipe returns an explicit plain tooltip Recipe for p: a compact
// dark palette-derived surface with radius and light wrapping text. It is used
// only when neither TooltipOptions.Recipe nor BaseOptions.Recipe is set.
func PlainTooltipRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			PaddingHV(4, 8).
			Radius(4).
			Background(p.Text),
		Text: wenyi.NewTextStyle().Size(12).Color(p.Background).Wrap(true),
	}
}

func resolveTooltipRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainTooltipRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

// NewTooltip creates a plain native Tooltip under parent. All option strings,
// delay bounds, explicit base/recipe options and optional anchor ownership are
// validated before node creation; partial native nodes are destroyed on
// failure. The tooltip starts closed.
func NewTooltip(parent *wenyi.Element, opts TooltipOptions) (*Tooltip, error) {
	const op = "components.NewTooltip"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "tooltip text", opts.Text); err != nil {
		return nil, err
	}
	if opts.DelayMS < 0 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "tooltip delay must be non-negative")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if err := validateRelatedElement(op, "anchor", parent, opts.Anchor); err != nil {
		return nil, err
	}
	recipe := resolveTooltipRecipe(opts.Recipe, opts.BaseOptions)
	base := feedbackA11yBase(opts.BaseOptions, opts.Text)
	el := wenyi.NewTooltip(parent, opts.Text, recipe.Base, recipe.Text)
	el, err := checkCreated(el, op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.DelayMS > 0 {
		if err := el.SetDelayMS(opts.DelayMS); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	if opts.Anchor != nil {
		if err := el.SetAnchor(opts.Anchor); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return &Tooltip{Element: el}, nil
}

func (t *Tooltip) require(op string) error {
	if t == nil || t.Element == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "tooltip is nil or no longer valid")
	}
	return requireElement(t.Element, op)
}

// Show invokes the native Tooltip Show action (WY_ACTION_SHOW). Native code
// opens the overlay and dispatches Shown.
func (t *Tooltip) Show() error {
	const op = "components.Tooltip.Show"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Show()
}

// Hide invokes the native Tooltip Hide action (WY_ACTION_HIDE). Native code
// closes the overlay and dispatches Hidden.
func (t *Tooltip) Hide() error {
	const op = "components.Tooltip.Hide"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Hide()
}

// Dismiss invokes the native Tooltip Dismiss action (WY_ACTION_DISMISS).
// Native code requests a vetoable close and dispatches Dismissed and Hidden.
func (t *Tooltip) Dismiss() error {
	const op = "components.Tooltip.Dismiss"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Dismiss()
}
