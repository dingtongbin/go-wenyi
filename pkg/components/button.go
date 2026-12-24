// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ButtonVariant selects one of the plain local button surface recipes. It is a
// value passed to PlainButtonRecipe/ButtonOptions and never ambient state.
type ButtonVariant int

const (
	ButtonDefault ButtonVariant = iota
	ButtonOutline
	ButtonGhost
	ButtonDanger
)

// ButtonSize selects the plain local button geometry/text metrics.
type ButtonSize int

const (
	ButtonSizeDefault ButtonSize = iota
	ButtonSizeSmall
	ButtonSizeLarge
	ButtonSizeIcon
)

// ButtonRecipe is the explicit local recipe for a plain Button/IconButton.
// Embedded Recipe supplies base/text/state styles; Radius and DisabledOpacity
// are plain recipe knobs that NewButton/NewIconButton apply to the resolved
// recipe when non-zero. PlainButtonRecipe materializes all values explicitly.
type ButtonRecipe struct {
	Recipe
	Radius          float32
	DisabledOpacity float32
}

// ButtonOptions configures plain native Button and IconButton creation. Label
// is the visible Button text or the IconButton accessible name. Glyph is the
// IconButton glyph text fallback; Texture is an optional IconButton texture
// (PropIcon) displayed instead of the glyph. Variant/Size select plain recipes
// only when no explicit Recipe is supplied. Recipe takes precedence over
// BaseOptions.Recipe; Style/TextStyle still override its Base/Text.
type ButtonOptions struct {
	Label    string
	Glyph    string
	Texture  *wenyi.Texture
	Variant  ButtonVariant
	Size     ButtonSize
	Disabled bool
	Recipe   *ButtonRecipe
	BaseOptions
}

type buttonMetrics struct {
	height       float32
	paddingV     float32
	paddingH     float32
	extent       float32
	fontSize     float32
	radius       float32
	disabledFade float32
}

func buttonSizeMetrics(size ButtonSize) buttonMetrics {
	switch size {
	case ButtonSizeSmall:
		return buttonMetrics{height: 28, paddingV: 4, paddingH: 10, extent: 28, fontSize: 13, radius: 4, disabledFade: 0.5}
	case ButtonSizeLarge:
		return buttonMetrics{height: 44, paddingV: 10, paddingH: 18, extent: 44, fontSize: 15, radius: 6, disabledFade: 0.5}
	case ButtonSizeIcon:
		return buttonMetrics{height: 36, extent: 36, fontSize: 16, radius: 4, disabledFade: 0.5}
	default:
		return buttonMetrics{height: 36, paddingV: 7, paddingH: 14, extent: 36, fontSize: 14, radius: 4, disabledFade: 0.5}
	}
}

func normalizedButtonVariant(v ButtonVariant) ButtonVariant {
	switch v {
	case ButtonDefault, ButtonOutline, ButtonGhost, ButtonDanger:
		return v
	default:
		return ButtonDefault
	}
}

func normalizedButtonSize(s ButtonSize) ButtonSize {
	switch s {
	case ButtonSizeDefault, ButtonSizeSmall, ButtonSizeLarge, ButtonSizeIcon:
		return s
	default:
		return ButtonSizeDefault
	}
}

func validButtonVariant(v ButtonVariant) bool {
	return v == ButtonDefault || v == ButtonOutline || v == ButtonGhost || v == ButtonDanger
}

func validButtonSize(s ButtonSize) bool {
	return s == ButtonSizeDefault || s == ButtonSizeSmall || s == ButtonSizeLarge || s == ButtonSizeIcon
}

// PlainButtonRecipe returns an explicit browser-like plain ButtonRecipe for
// variant, size and palette p. Every returned style is fully materialized so
// native state styles replace the base without dropping geometry. Invalid
// enum values fall back to Default; constructors reject invalid values.
func PlainButtonRecipe(variant ButtonVariant, size ButtonSize, p Palette) ButtonRecipe {
	return plainButtonRecipe(variant, size, p, false)
}

func plainIconButtonRecipe(variant ButtonVariant, size ButtonSize, p Palette) ButtonRecipe {
	return plainButtonRecipe(variant, size, p, true)
}

func plainButtonRecipe(variant ButtonVariant, size ButtonSize, p Palette, iconOnly bool) ButtonRecipe {
	variant = normalizedButtonVariant(variant)
	size = normalizedButtonSize(size)
	metrics := buttonSizeMetrics(size)
	geometry := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Radius(metrics.radius)
	if iconOnly || size == ButtonSizeIcon {
		geometry = geometry.Width(metrics.extent).Height(metrics.extent).Padding(0)
	} else {
		geometry = geometry.Height(metrics.height).PaddingHV(metrics.paddingV, metrics.paddingH)
	}

	var base, hover, pressed, focus, selected, disabled, errorStyle wenyi.Style
	var foreground wenyi.Color
	switch variant {
	case ButtonOutline:
		base = geometry.Background(p.Background).Border(1, p.Border)
		hover = base.Background(p.Surface)
		pressed = base.Background(p.Border)
		focus = base.Border(2, p.FocusRing)
		selected = base.Background(p.Accent).Border(1, p.Primary)
		disabled = base.Opacity(metrics.disabledFade)
		errorStyle = base.Border(2, p.Danger)
		foreground = p.Text
	case ButtonGhost:
		transparent := wenyi.RGBA(0, 0, 0, 0)
		// A transparent 1px border avoids the native button default border
		// while keeping state geometry consistent with bordered variants.
		base = geometry.Background(transparent).Border(1, transparent)
		hover = base.Background(p.Surface)
		pressed = base.Background(p.Border)
		focus = base.Border(1, p.FocusRing)
		selected = base.Background(p.Accent)
		disabled = base.Opacity(metrics.disabledFade)
		errorStyle = base.Border(2, p.Danger)
		foreground = p.Text
	case ButtonDanger:
		base = geometry.Background(p.Danger).Border(1, p.Danger)
		hover = base.Background(darkenColor(p.Danger, 0.12))
		pressed = base.Background(darkenColor(p.Danger, 0.24))
		focus = base.Border(2, p.FocusRing)
		selected = base.Background(darkenColor(p.Danger, 0.16))
		disabled = base.Opacity(metrics.disabledFade)
		errorStyle = base.Border(2, p.DangerText)
		foreground = p.DangerText
	default:
		base = geometry.Background(p.Primary).Border(1, p.Primary)
		hover = base.Background(darkenColor(p.Primary, 0.12))
		pressed = base.Background(darkenColor(p.Primary, 0.24))
		focus = base.Border(2, p.FocusRing)
		selected = base.Background(darkenColor(p.Primary, 0.16))
		disabled = base.Opacity(metrics.disabledFade)
		errorStyle = base.Border(2, p.Danger)
		foreground = p.PrimaryText
	}

	text := wenyi.NewTextStyle().
		Size(metrics.fontSize).
		Color(foreground).
		Align(wenyi.TextAlignCenter).
		Wrap(false)
	return ButtonRecipe{
		Recipe: Recipe{
			Base: base,
			Text: text,
			States: StateStyles{
				Hover:    hover,
				Pressed:  pressed,
				Focus:    focus,
				Selected: selected,
				Disabled: disabled,
				Error:    errorStyle,
			},
		},
		Radius:          metrics.radius,
		DisabledOpacity: metrics.disabledFade,
	}
}

func validateButtonRecipe(op string, recipe ButtonRecipe) error {
	if math.IsNaN(float64(recipe.Radius)) || math.IsInf(float64(recipe.Radius), 0) || recipe.Radius < 0 {
		return errorf(op, wenyi.StatusInvalidArgument, "button recipe radius must be finite and non-negative")
	}
	opacity := recipe.DisabledOpacity
	if math.IsNaN(float64(opacity)) || math.IsInf(float64(opacity), 0) || opacity < 0 || opacity > 1 {
		return errorf(op, wenyi.StatusInvalidArgument, "button recipe disabled opacity must be between 0 and 1")
	}
	return nil
}

func applyButtonRecipeMetrics(recipe ButtonRecipe) ButtonRecipe {
	if recipe.Radius > 0 {
		radius := recipe.Radius
		recipe.Base = recipe.Base.Radius(radius)
		if styleInstalled(recipe.States.Hover) {
			recipe.States.Hover = recipe.States.Hover.Radius(radius)
		}
		if styleInstalled(recipe.States.Pressed) {
			recipe.States.Pressed = recipe.States.Pressed.Radius(radius)
		}
		if styleInstalled(recipe.States.Focus) {
			recipe.States.Focus = recipe.States.Focus.Radius(radius)
		}
		if styleInstalled(recipe.States.Selected) {
			recipe.States.Selected = recipe.States.Selected.Radius(radius)
		}
		if styleInstalled(recipe.States.Disabled) {
			recipe.States.Disabled = recipe.States.Disabled.Radius(radius)
		}
		if styleInstalled(recipe.States.Error) {
			recipe.States.Error = recipe.States.Error.Radius(radius)
		}
	}
	if recipe.DisabledOpacity > 0 {
		if styleInstalled(recipe.States.Disabled) {
			recipe.States.Disabled = recipe.States.Disabled.Opacity(recipe.DisabledOpacity)
		} else {
			recipe.States.Disabled = recipe.Base.Opacity(recipe.DisabledOpacity)
		}
	}
	return recipe
}

func resolveButtonRecipe(op string, opts ButtonOptions, iconOnly bool) (ButtonRecipe, BaseOptions, error) {
	var recipe ButtonRecipe
	switch {
	case opts.Recipe != nil:
		recipe = *opts.Recipe
	case opts.BaseOptions.Recipe != nil:
		recipe = ButtonRecipe{Recipe: *opts.BaseOptions.Recipe}
	default:
		palette := activePalette(opts.Palette)
		if iconOnly {
			recipe = plainIconButtonRecipe(opts.Variant, opts.Size, palette)
		} else {
			recipe = PlainButtonRecipe(opts.Variant, opts.Size, palette)
		}
	}
	if err := validateButtonRecipe(op, recipe); err != nil {
		return ButtonRecipe{}, BaseOptions{}, err
	}
	recipe = applyButtonRecipeMetrics(recipe)
	base := opts.BaseOptions
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe, base, nil
}

// NewButton creates a native Button (WY_TYPE_BUTTON) with the resolved plain
// recipe, label, enabled/disabled state, state styles, debug name and
// accessibility metadata. Glyph and Texture are rejected because they belong to
// NewIconButton.
func NewButton(parent *wenyi.Element, opts ButtonOptions) (*wenyi.Element, error) {
	const op = "components.NewButton"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validButtonVariant(opts.Variant) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "button variant is invalid")
	}
	if !validButtonSize(opts.Size) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "button size is invalid")
	}
	if opts.Texture != nil || opts.Glyph != "" {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "Glyph and Texture are only supported by NewIconButton")
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	recipe, base, err := resolveButtonRecipe(op, opts, false)
	if err != nil {
		return nil, err
	}
	if base.A11y.Role == 0 {
		base.A11y.Role = wenyi.A11yRoleButton
	}
	if base.A11y.Name == "" {
		base.A11y.Name = opts.Label
	}
	el, err := wenyi.NewButtonE(parent, opts.Label, recipe.Base, recipe.Text)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe.Recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// NewIconButton creates a native IconButton (WY_TYPE_ICON_BUTTON) with the
// resolved plain icon-button recipe. Glyph is the visible text glyph unless a
// live Texture is provided; when Texture is non-nil it replaces visible glyph
// rendering and Glyph is retained only as the accessible-name fallback when
// Label is empty. Label is the accessible name (falling back to Glyph).
// Texture is applied through WY_PROP_ICON and is validated by the native core.
// On the texture path the wrapper's empty glyph child is removed through public
// tree APIs so it cannot appear as an empty Label node in accessibility
// snapshots; the native texture icon rendering and layout remain intact.
func NewIconButton(parent *wenyi.Element, opts ButtonOptions) (*wenyi.Element, error) {
	const op = "components.NewIconButton"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validButtonVariant(opts.Variant) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "button variant is invalid")
	}
	if !validButtonSize(opts.Size) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "button size is invalid")
	}
	if opts.Texture != nil && !opts.Texture.Valid() {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "icon button texture is released or belongs to a closed app")
	}
	if opts.Texture == nil && opts.Label == "" && opts.Glyph == "" {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "icon button requires a label, glyph or texture")
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "glyph", opts.Glyph); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	renderGlyph := opts.Glyph
	if opts.Texture != nil {
		renderGlyph = ""
	} else if renderGlyph == "" {
		renderGlyph = opts.Label
	}

	recipe, base, err := resolveButtonRecipe(op, opts, true)
	if err != nil {
		return nil, err
	}
	if base.A11y.Role == 0 {
		base.A11y.Role = wenyi.A11yRoleButton
	}
	if base.A11y.Name == "" {
		base.A11y.Name = opts.Label
		if base.A11y.Name == "" {
			base.A11y.Name = opts.Glyph
		}
	}

	el, err := checkCreated(wenyi.NewIconButton(parent, renderGlyph, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe.Recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Texture != nil {
		if err := el.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropIcon: wenyi.HandleValue(opts.Texture.Handle()),
		}); err != nil {
			destroyAfterError(el)
			return nil, err
		}
		if err := dropIconButtonGlyphChild(el); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// dropIconButtonGlyphChild removes the empty child Text component that the
// public wenyi.NewIconButton wrapper always creates for a rendered glyph. The
// texture path does not paint a glyph; leaving the empty Text child would
// expose an empty role=Label node in accessibility snapshots. Removing it
// through public tree APIs preserves the native texture icon rendering and
// layout, while the wrapper's Label/SetLabel helpers tolerate an invalidated
// glyph child.
func dropIconButtonGlyphChild(el *wenyi.Element) error {
	children, err := el.Children()
	if err != nil {
		return err
	}
	for _, child := range children {
		if child == nil {
			continue
		}
		info, err := child.Info()
		if err != nil {
			return err
		}
		if info.NodeKind != wenyi.NodeKindText {
			continue
		}
		if err := child.Destroy(); err != nil {
			return err
		}
	}
	return nil
}
