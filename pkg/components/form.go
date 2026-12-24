// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// FormOptions configures a plain form column. Gap is applied to the root
// column in logical pixels; BaseOptions supplies explicit root styling,
// debug name and accessibility metadata.
type FormOptions struct {
	Gap float32
	BaseOptions
}

// Form is a plain column root with ordered Field views. It owns no validation
// rules, submit state machine or second runtime; fields remain explicit
// application-composed views.
type Form struct {
	Root   *wenyi.Element
	Fields []*Field
}

// NewForm creates a plain column Container form root with explicit recipe
// styling and gap. Validation happens before node creation and any partial node
// is destroyed on failure.
func NewForm(parent *wenyi.Element, opts FormOptions) (*Form, error) {
	const op = "components.NewForm"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validFiniteNonNegative(opts.Gap) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "form gap must be finite and non-negative")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts.BaseOptions)
	recipe.Base = recipe.Base.Display(wenyi.DisplayColumn).Gap(opts.Gap)
	root, err := checkCreated(wenyi.NewContainer(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(root, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	return &Form{Root: root}, nil
}

// AddField composes a new Field under the form root and appends it to Fields.
// On failure no field is appended and NewField cleans up partial nodes.
func (f *Form) AddField(opts FieldOptions) (*Field, error) {
	const op = "components.Form.AddField"
	if f == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "form is nil")
	}
	if err := requireElement(f.Root, op); err != nil {
		return nil, err
	}
	field, err := NewField(f.Root, opts)
	if err != nil {
		return nil, err
	}
	f.Fields = append(f.Fields, field)
	return field, nil
}
