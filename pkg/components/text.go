// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TextOptions configures a plain native Text or Label component. Text is the
// visible UTF-8 content; Selectable opts into native read-only selection/copy.
// BaseOptions supplies explicit style, text style, state styles, debug name,
// accessibility metadata, recipe and palette values.
type TextOptions struct {
	Text       string
	Selectable bool
	BaseOptions
}

// NewText creates a plain native Text component with the resolved recipe and
// options. No typography scale or heading abstraction is added; text style is
// the explicit native TextStyle from BaseOptions/Recipe.
func NewText(parent *wenyi.Element, opts TextOptions) (*wenyi.Element, error) {
	return newPlainText(parent, opts, false)
}

// NewLabel creates a plain native Text component with the native Label
// accessibility role unless A11yOptions.Role overrides it. The label text is
// the native accessible-name fallback; Selectable and BaseOptions apply as for
// NewText. Association with a control uses SetLabelledBy.
func NewLabel(parent *wenyi.Element, opts TextOptions) (*wenyi.Element, error) {
	return newPlainText(parent, opts, true)
}

func newPlainText(parent *wenyi.Element, opts TextOptions, label bool) (*wenyi.Element, error) {
	op := "components.NewText"
	if label {
		op = "components.NewLabel"
	}
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "text", opts.Text); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if label && opts.BaseOptions.A11y.Role == 0 {
		opts.BaseOptions.A11y.Role = wenyi.A11yRoleLabel
	}
	recipe := resolveBaseRecipe(opts.BaseOptions)
	el, err := wenyi.NewTextE(parent, opts.Text, recipe.Base, recipe.Text)
	if err != nil {
		return nil, err
	}
	if opts.Selectable {
		if err := el.SetSelectable(true); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	if err := applyResolvedRecipe(el, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}
