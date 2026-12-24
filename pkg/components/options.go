// SPDX-License-Identifier: Apache-2.0

package components

import (
	"strings"
	"unicode/utf8"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// A11yOptions is explicit accessibility metadata for a plain component. Role
// zero means preserve the component's native default role when name or
// description is supplied; when all fields are zero Apply leaves accessibility
// metadata untouched.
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

// Apply validates el and applies explicit styling, state styles, text style,
// debug name and accessibility metadata from base. It returns structured
// *wenyi.Error values for invalid elements and native failures and never
// panics. Zero state styles install nothing; Base/Text follow the Recipe and
// override rules documented on BaseOptions.
func Apply(el *wenyi.Element, base BaseOptions) error {
	const op = "components.Apply"
	if err := requireElement(el, op); err != nil {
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
	if opts.Role == 0 && opts.Name == "" && opts.Description == "" {
		return nil
	}
	role := opts.Role
	if role == 0 {
		info, err := el.A11y()
		if err != nil {
			return err
		}
		role = info.Role
	}
	return el.SetA11y(role, opts.Name, opts.Description)
}

func applyResolvedRecipe(el *wenyi.Element, recipe Recipe, base BaseOptions) error {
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
