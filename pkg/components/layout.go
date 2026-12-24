// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// StackDirection selects the native main axis used by NewStack.
type StackDirection int

const (
	StackVertical StackDirection = iota
	StackHorizontal
)

// StackOptions configures a native flex stack. Stack is a plain native
// Row/Column style; no Go layout engine is involved. Padding is in
// top, right, bottom, left order and is applied only when at least one value
// is non-zero. Gap is always applied explicitly (including zero). Align and
// Justify default to their zero native-start values.
type StackOptions struct {
	Direction StackDirection
	Gap       float32
	Padding   [4]float32
	Align     wenyi.Align
	Justify   wenyi.Justify
	Clip      bool
	BaseOptions
}

func validFiniteNonNegative(v float32) bool {
	f := float64(v)
	return !math.IsNaN(f) && !math.IsInf(f, 0) && v >= 0
}

func validAlign(a wenyi.Align) bool {
	switch a {
	case wenyi.AlignStart, wenyi.AlignCenter, wenyi.AlignEnd, wenyi.AlignStretch, wenyi.AlignAuto:
		return true
	default:
		return false
	}
}

func validJustify(j wenyi.Justify) bool {
	switch j {
	case wenyi.JustifyStart, wenyi.JustifyCenter, wenyi.JustifyEnd,
		wenyi.JustifySpaceBetween, wenyi.JustifySpaceAround:
		return true
	default:
		return false
	}
}

// NewStack creates a native Column (vertical) or Row (horizontal) configured
// with explicit native Style fields for display, gap, optional padding,
// alignment, justification and overflow. The returned *wenyi.Element and any
// error come from the public binding; a partially created node is destroyed on
// option application failure.
func NewStack(parent *wenyi.Element, opts StackOptions) (*wenyi.Element, error) {
	const op = "components.NewStack"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if opts.Direction != StackVertical && opts.Direction != StackHorizontal {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "stack direction must be vertical or horizontal")
	}
	if !validFiniteNonNegative(opts.Gap) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "stack gap must be finite and non-negative")
	}
	for _, value := range opts.Padding {
		if !validFiniteNonNegative(value) {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "stack padding must be finite and non-negative")
		}
	}
	if !validAlign(opts.Align) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "stack alignment is invalid")
	}
	if !validJustify(opts.Justify) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "stack justification is invalid")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}

	recipe := resolveBaseRecipe(opts.BaseOptions)
	style := recipe.Base
	if opts.Direction == StackHorizontal {
		style = style.Display(wenyi.DisplayRow)
	} else {
		style = style.Display(wenyi.DisplayColumn)
	}
	style = style.Gap(opts.Gap).AlignItems(opts.Align).JustifyContent(opts.Justify)
	if opts.Padding != ([4]float32{}) {
		style = style.PaddingTRBL(opts.Padding[0], opts.Padding[1], opts.Padding[2], opts.Padding[3])
	}
	if opts.Clip {
		style = style.Clip()
	} else {
		style = style.Overflow(wenyi.OverflowVisible)
	}
	recipe.Base = style

	var el *wenyi.Element
	if opts.Direction == StackHorizontal {
		el = wenyi.NewRow(parent, style)
	} else {
		el = wenyi.NewColumn(parent, style)
	}
	el, err := checkCreated(el, op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewBox creates a plain native Container (WY_TYPE_CONTAINER) with the
// resolved base recipe/options.
func NewBox(parent *wenyi.Element, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewBox"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewContainer(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewRow creates a native Row with the resolved base recipe/options and
// explicit row display.
func NewRow(parent *wenyi.Element, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewRow"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	recipe.Base = recipe.Base.Display(wenyi.DisplayRow)
	el, err := checkCreated(wenyi.NewRow(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewColumn creates a native Column with the resolved base recipe/options and
// explicit column display.
func NewColumn(parent *wenyi.Element, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewColumn"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	recipe.Base = recipe.Base.Display(wenyi.DisplayColumn)
	el, err := checkCreated(wenyi.NewColumn(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewSpacer creates a native Spacer using the resolved base recipe/options.
// size must be finite and non-negative; zero leaves the native default size.
func NewSpacer(parent *wenyi.Element, size float32, vertical bool, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewSpacer"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validFiniteNonNegative(size) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "spacer size must be finite and non-negative")
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewSpacer(parent, size, vertical, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewDivider creates a native Divider using the resolved base recipe/options.
// thickness must be finite and non-negative; zero leaves native defaults. A
// non-zero color sets the native divider color after recipe styling so it is
// not cleared by the base style application.
func NewDivider(parent *wenyi.Element, vertical bool, thickness float32, color wenyi.Color, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewDivider"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validFiniteNonNegative(thickness) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "divider thickness must be finite and non-negative")
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewDivider(parent, vertical, thickness, color, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if color != (wenyi.Color{}) {
		if err := el.SetColor(color); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// NewScrollArea creates a native ScrollArea using the resolved base
// recipe/options and the native vertical flag.
func NewScrollArea(parent *wenyi.Element, vertical bool, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewScrollArea"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewScrollArea(parent, 0, vertical, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}

// NewScrollBar creates a native ScrollBar using the resolved base
// recipe/options and the native vertical flag. Native default range/thickness
// values remain in effect unless configured separately through the element.
func NewScrollBar(parent *wenyi.Element, vertical bool, opts BaseOptions) (*wenyi.Element, error) {
	const op = "components.NewScrollBar"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts); err != nil {
		return nil, err
	}
	recipe := resolveBaseRecipe(opts)
	el, err := checkCreated(wenyi.NewScrollBar(parent, vertical, 0, 0, 1, 0, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return el, nil
}
