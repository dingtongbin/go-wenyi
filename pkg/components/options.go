// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"strings"
	"unicode/utf8"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// A11yOptions is explicit accessibility metadata for a plain component. Role
// zero means preserve the component's native default role when name or
// description is supplied; when all fields are zero Apply leaves accessibility
// metadata untouched. Empty Name or Description values leave the existing
// native value (including text-name fallback) untouched; non-empty values are
// set through public properties after UTF-8/NUL validation.
type A11yOptions struct {
	Role        wenyi.A11yRole
	Name        string
	Description string
}

// BaseOptions carries the explicit style, text style, recipe, palette,
// debug-name and accessibility options shared by plain components.
//
// Precedence: Recipe is authoritative when non-nil; otherwise PlainRecipe is
// derived from Palette (or PlainPalette when Palette is nil). Style overrides
// the resolved recipe Base, and TextStyle overrides the resolved recipe Text.
type BaseOptions struct {
	DebugName string
	A11y      A11yOptions
	Style     *wenyi.Style
	TextStyle *wenyi.TextStyle
	Recipe    *Recipe
	Palette   *Palette
}

func validateA11yRole(op string, role wenyi.A11yRole) error {
	if role < 0 || role > wenyi.A11yRoleMenuItem {
		return errorf(op, wenyi.StatusInvalidArgument, "accessibility role is invalid")
	}
	return nil
}

func validateA11yOptions(op string, opts A11yOptions) error {
	if err := validateA11yRole(op, opts.Role); err != nil {
		return err
	}
	if err := validateComponentString(op, "accessibility name", opts.Name); err != nil {
		return err
	}
	return validateComponentString(op, "accessibility description", opts.Description)
}

func validateBaseOptions(op string, base BaseOptions) error {
	if err := validateComponentString(op, "debug name", base.DebugName); err != nil {
		return err
	}
	return validateA11yOptions(op, base.A11y)
}

// Apply validates el and applies explicit styling, state styles, text style,
// debug name and accessibility metadata from base. It returns structured
// *wenyi.Error values for invalid elements and native failures and never
// panics. Zero state styles install nothing; Base/Text follow the Recipe and
// override rules documented on BaseOptions. All option strings and roles are
// validated before native state is mutated.
func Apply(el *wenyi.Element, base BaseOptions) error {
	const op = "components.Apply"
	if err := requireElement(el, op); err != nil {
		return err
	}
	if err := validateBaseOptions(op, base); err != nil {
		return err
	}
	recipe := resolveBaseRecipe(base)
	return applyResolvedRecipe(el, recipe, base)
}

func errorf(op string, status wenyi.Status, message string) error {
	return &wenyi.Error{Op: op, Status: status, Message: message}
}

func requireElement(el *wenyi.Element, op string) error {
	if el == nil || !el.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "element is nil or no longer valid")
	}
	return nil
}

const maxComponentStringBytes = 64 << 20

func validFiniteFloat64(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func validFiniteNonNegativeFloat64(v float64) bool {
	return validFiniteFloat64(v) && v >= 0
}

func validateComponentString(op, field, value string) error {
	if len(value) > maxComponentStringBytes || strings.IndexByte(value, 0) >= 0 || !utf8.ValidString(value) {
		return errorf(op, wenyi.StatusInvalidArgument, field+" must be valid UTF-8 without NUL bytes")
	}
	return nil
}

func requireParent(parent *wenyi.Element, op string) error {
	if parent == nil || !parent.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "parent is nil or no longer valid")
	}
	return nil
}

func activePalette(p *Palette) Palette {
	if p != nil {
		return *p
	}
	return PlainPalette()
}

func resolveBaseRecipe(base BaseOptions) Recipe {
	recipe := PlainRecipe(activePalette(base.Palette))
	if base.Recipe != nil {
		recipe = *base.Recipe
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

func styleInstalled(s wenyi.Style) bool {
	return s != (wenyi.Style{})
}

func applyStateStyles(el *wenyi.Element, states StateStyles) error {
	entries := []struct {
		state wenyi.State
		style wenyi.Style
	}{
		{wenyi.StateHover, states.Hover},
		{wenyi.StatePressed, states.Pressed},
		{wenyi.StateFocus, states.Focus},
		{wenyi.StateSelected, states.Selected},
		{wenyi.StateDisabled, states.Disabled},
		{wenyi.StateError, states.Error},
	}
	for _, entry := range entries {
		if !styleInstalled(entry.style) {
			continue
		}
		if err := el.SetStateStyle(entry.state, entry.style); err != nil {
			return err
		}
	}
	return nil
}

func applyA11yOptions(el *wenyi.Element, opts A11yOptions) error {
	if err := validateA11yOptions("components.Apply", opts); err != nil {
		return err
	}
	props := make(map[wenyi.Property]wenyi.Value, 3)
	if opts.Role != 0 {
		props[wenyi.PropA11yRole] = wenyi.IntValue(int64(opts.Role))
	}
	if opts.Name != "" {
		props[wenyi.PropA11yName] = wenyi.StringValue(opts.Name)
	}
	if opts.Description != "" {
		props[wenyi.PropA11yDescription] = wenyi.StringValue(opts.Description)
	}
	if len(props) == 0 {
		return nil
	}
	return el.SetMany(props)
}

func applyResolvedRecipe(el *wenyi.Element, recipe Recipe, base BaseOptions) error {
	if err := validateBaseOptions("components.Apply", base); err != nil {
		return err
	}
	if err := el.SetStyle(recipe.Base); err != nil {
		return err
	}
	if err := el.SetTextStyle(recipe.Text); err != nil {
		return err
	}
	if err := applyStateStyles(el, recipe.States); err != nil {
		return err
	}
	if base.DebugName != "" {
		if err := el.SetDebugName(base.DebugName); err != nil {
			return err
		}
	}
	return applyA11yOptions(el, base.A11y)
}

func checkCreated(el *wenyi.Element, op string) (*wenyi.Element, error) {
	if el == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "constructor returned nil")
	}
	if err := el.Err(); err != nil {
		return nil, err
	}
	return el, nil
}

func destroyAfterError(el *wenyi.Element) {
	if el != nil {
		_ = el.Destroy()
	}
}
