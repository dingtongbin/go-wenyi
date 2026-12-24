// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// FieldOptions configures a plain composed field view. Label, Description and
// ErrorText are validated UTF-8 strings. Required and Invalid map to native
// semantic flags/relations on the field root and attached control; they do not
// implement any validation rule engine. ErrorText is displayed in the Error
// text node when non-empty. Gap is applied to the root column in logical pixels.
// LabelStyle, DescriptionStyle and ErrorStyle are explicit native style
// overrides for those text nodes. BaseOptions applies to the field root.
type FieldOptions struct {
	Label            string
	Description      string
	ErrorText        string
	Required         bool
	Invalid          bool
	Gap              float32
	LabelStyle       wenyi.Style
	DescriptionStyle wenyi.Style
	ErrorStyle       wenyi.Style
	BaseOptions
}

// Field is the plain composed view tree of one field: a column root containing
// a header row with a label, a control host container, a description text and
// an error text. Control is set by AttachControl. No form/validation runtime or
// rule state is stored beyond native component properties and layout nodes.
type Field struct {
	Root        *wenyi.Element
	Header      *wenyi.Element
	Label       *wenyi.Element
	ControlHost *wenyi.Element
	Description *wenyi.Element
	Error       *wenyi.Element
	Control     *wenyi.Element
}

func fieldTextBase(styleOverride wenyi.Style, palette Palette, textStyle wenyi.TextStyle) BaseOptions {
	base := BaseOptions{
		Palette:   &palette,
		TextStyle: &textStyle,
	}
	if styleInstalled(styleOverride) {
		style := styleOverride
		base.Style = &style
	} else {
		style := wenyi.NewStyle().WidthPercent(100)
		base.Style = &style
	}
	return base
}

// NewField creates a plain composed field view under parent. All strings, gap
// and base options are validated before native mutation; partial nodes are
// destroyed on failure. Description and Error text nodes remain available on
// the returned Field even when initially empty (hidden until non-empty).
func NewField(parent *wenyi.Element, opts FieldOptions) (*Field, error) {
	const op = "components.NewField"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "description", opts.Description); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "error text", opts.ErrorText); err != nil {
		return nil, err
	}
	if !validFiniteNonNegative(opts.Gap) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "field gap must be finite and non-negative")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}

	rootRecipe := resolveBaseRecipe(opts.BaseOptions)
	rootRecipe.Base = rootRecipe.Base.Display(wenyi.DisplayColumn).Gap(opts.Gap)
	root, err := checkCreated(wenyi.NewContainer(parent, rootRecipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(root, rootRecipe, opts.BaseOptions); err != nil {
		destroyAfterError(root)
		return nil, err
	}

	headerStyle := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		WidthPercent(100).
		Gap(4)
	header, err := checkCreated(wenyi.NewRow(root, headerStyle), op)
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}

	palette := activePalette(opts.BaseOptions.Palette)
	labelTextStyle := wenyi.NewTextStyle().Color(palette.Text).Size(14).Wrap(true)
	label, err := NewLabel(header, TextOptions{
		Text:        opts.Label,
		BaseOptions: fieldTextBase(opts.LabelStyle, palette, labelTextStyle),
	})
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if opts.Label == "" {
		if err := header.SetVisible(false); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}

	hostStyle := wenyi.NewStyle().WidthPercent(100)
	controlHost, err := checkCreated(wenyi.NewContainer(root, hostStyle), op)
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}

	descriptionTextStyle := wenyi.NewTextStyle().Color(palette.MutedText).Size(12).Wrap(true)
	description, err := NewText(root, TextOptions{
		Text:        opts.Description,
		BaseOptions: fieldTextBase(opts.DescriptionStyle, palette, descriptionTextStyle),
	})
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if opts.Description == "" {
		if err := description.SetVisible(false); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}

	errorTextStyle := wenyi.NewTextStyle().Color(palette.Danger).Size(12).Wrap(true)
	errorNode, err := NewText(root, TextOptions{
		Text:        opts.ErrorText,
		BaseOptions: fieldTextBase(opts.ErrorStyle, palette, errorTextStyle),
	})
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if opts.ErrorText == "" {
		if err := errorNode.SetVisible(false); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}

	if opts.Required {
		if err := root.SetRequired(true); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}
	if opts.Invalid {
		if err := root.SetInvalid(true); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}
	return &Field{
		Root:        root,
		Header:      header,
		Label:       label,
		ControlHost: controlHost,
		Description: description,
		Error:       errorNode,
	}, nil
}

func fieldControlIsLayoutNode(f *Field, control *wenyi.Element) bool {
	if control == nil {
		return false
	}
	for _, node := range []*wenyi.Element{
		f.Root, f.Header, f.Label, f.ControlHost, f.Description, f.Error,
	} {
		if node != nil && node.Handle() != 0 && node.Handle() == control.Handle() {
			return true
		}
	}
	return false
}

// AttachControl reparents one live control into the field's ControlHost
// through the public wenyi.Element.Add API, then wires native semantics:
// Required/Invalid flags mirror the field root, the non-empty Label becomes
// the native labelled_by relation and the non-empty Description becomes the
// native described_by relation. Reattaching the same control is a no-op;
// replacing an existing control with a different one returns
// StatusInvalidState before mutation. Foreign-app/self/layout-node targets are
// rejected before reparenting.
func (f *Field) AttachControl(control *wenyi.Element) error {
	const op = "components.Field.AttachControl"
	if f == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "field is nil")
	}
	if err := requireElement(f.Root, op); err != nil {
		return err
	}
	if err := requireElement(control, op); err != nil {
		return err
	}
	if f.ControlHost == nil || !f.ControlHost.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "field control host is no longer valid")
	}
	if f.Root.App() == nil || control.App() == nil || f.Root.App() != control.App() {
		return errorf(op, wenyi.StatusInvalidHandle, "control is not a live component in the field's scene")
	}
	if fieldControlIsLayoutNode(f, control) {
		return errorf(op, wenyi.StatusInvalidArgument, "control cannot be part of the field layout")
	}
	if f.Control != nil && f.Control.Valid() {
		if f.Control.Handle() == control.Handle() {
			return nil
		}
		return errorf(op, wenyi.StatusInvalidState, "field already has a control")
	}
	if err := f.ControlHost.Add(control); err != nil {
		return err
	}
	f.Control = control

	required := f.Root.Required()
	invalid := f.Root.Invalid()
	if err := control.SetRequired(required); err != nil {
		return err
	}
	if err := control.SetInvalid(invalid); err != nil {
		return err
	}
	if f.Label != nil && f.Label.Valid() && f.Label.Text() != "" {
		if err := SetLabelledBy(control, f.Label); err != nil {
			return err
		}
	}
	if f.Description != nil && f.Description.Valid() && f.Description.Text() != "" {
		if err := SetDescribedBy(control, f.Description); err != nil {
			return err
		}
	}
	return nil
}

// SetInvalid updates the explicit field and attached-control native invalid
// flags and sets the Error text node to message (hiding it when message is
// empty). It stores no validation rule state and performs no rule evaluation.
func (f *Field) SetInvalid(invalid bool, message string) error {
	const op = "components.Field.SetInvalid"
	if f == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "field is nil")
	}
	if err := validateComponentString(op, "error message", message); err != nil {
		return err
	}
	if err := requireElement(f.Root, op); err != nil {
		return err
	}
	if f.Error == nil || !f.Error.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "field error node is no longer valid")
	}
	if f.Control != nil && !f.Control.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "field control is no longer valid")
	}
	if err := f.Root.SetInvalid(invalid); err != nil {
		return err
	}
	if f.Control != nil {
		if err := f.Control.SetInvalid(invalid); err != nil {
			return err
		}
	}
	if err := f.Error.SetText(message); err != nil {
		return err
	}
	return f.Error.SetVisible(message != "")
}
