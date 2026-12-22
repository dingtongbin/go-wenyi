// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// TypePopup is the public WY_TYPE_POPUP component type id (type 30): the
// generic anchor-positioned overlay host for arbitrary child content.
const TypePopup uint32 = cabi.TypePopup

// PopupPlacement selects the preferred placement side for a Popup relative to
// its anchor (WY_POPUP_PLACEMENT_*). Native layout flips and clamps within the
// window viewport as needed.
type PopupPlacement int32

const (
	PopupPlacementBottomStart PopupPlacement = PopupPlacement(cabi.PopupPlacementBottomStart)
	PopupPlacementBottomEnd   PopupPlacement = PopupPlacement(cabi.PopupPlacementBottomEnd)
	PopupPlacementTopStart    PopupPlacement = PopupPlacement(cabi.PopupPlacementTopStart)
	PopupPlacementTopEnd      PopupPlacement = PopupPlacement(cabi.PopupPlacementTopEnd)
	PopupPlacementRightStart  PopupPlacement = PopupPlacement(cabi.PopupPlacementRightStart)
	PopupPlacementRightEnd    PopupPlacement = PopupPlacement(cabi.PopupPlacementRightEnd)
	PopupPlacementLeftStart   PopupPlacement = PopupPlacement(cabi.PopupPlacementLeftStart)
	PopupPlacementLeftEnd     PopupPlacement = PopupPlacement(cabi.PopupPlacementLeftEnd)
	PopupPlacementCenter      PopupPlacement = PopupPlacement(cabi.PopupPlacementCenter)
)

// NewPopup creates the generic Popup overlay host (WY_TYPE_POPUP, type 30)
// under parent. The native component owns anchor placement flipping/clamping,
// outside-click/Escape dismissal, focus trap/return and accessibility role;
// callers add arbitrary child components under the Popup. Construction errors
// are recorded on Element.Err.
func NewPopup(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypePopup, style, TextStyle{})
}

// NewPopupE is the explicit error-returning variant of NewPopup.
func NewPopupE(parent *Element, style Style) (*Element, error) {
	return newElement(parent, cabi.TypePopup, style, TextStyle{})
}

// SetPlacement sets WY_PROP_PLACEMENT on a Popup (or anchored overlay). Values
// outside PopupPlacementBottomStart..PopupPlacementCenter are rejected by the
// native core with StatusInvalidArgument.
func (e *Element) SetPlacement(v PopupPlacement) error {
	return e.setI64Prop(cabi.PropPlacement, int64(v), "Element.SetPlacement")
}

// Placement returns WY_PROP_PLACEMENT.
func (e *Element) Placement() PopupPlacement {
	v, _ := e.getI64Prop(cabi.PropPlacement, "Element.Placement")
	return PopupPlacement(v)
}

// SetOffsetX sets WY_PROP_OFFSET_X (horizontal anchor offset or screen point x
// when no anchor is set).
func (e *Element) SetOffsetX(v float64) error {
	return e.setF64Prop(cabi.PropOffsetX, v, "Element.SetOffsetX")
}

// OffsetX returns WY_PROP_OFFSET_X.
func (e *Element) OffsetX() float64 {
	v, _ := e.getF64Prop(cabi.PropOffsetX, "Element.OffsetX")
	return v
}

// SetOffsetY sets WY_PROP_OFFSET_Y (vertical anchor offset or screen point y
// when no anchor is set).
func (e *Element) SetOffsetY(v float64) error {
	return e.setF64Prop(cabi.PropOffsetY, v, "Element.SetOffsetY")
}

// OffsetY returns WY_PROP_OFFSET_Y.
func (e *Element) OffsetY() float64 {
	v, _ := e.getF64Prop(cabi.PropOffsetY, "Element.OffsetY")
	return v
}
