// SPDX-License-Identifier: Apache-2.0

package controller

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Focus is a thin composite/roving-focus/selection controller over a live
// native FocusScope component. It holds no active/selection cache and performs
// no key dispatch or focus management in Go; every query reads native
// WY_QUERY_COMPOSITE_* state and every action invokes the native composite
// mechanism, preserving native validation for disabled/hidden/out-of-range
// indices.
type Focus struct {
	*wenyi.Element
}

// NewFocus wraps scope as a focus/composite controller. scope must be a live
// component whose native type contract supports WY_QUERY_COMPOSITE_STATE
// (FocusScope); nil/stale/foreign wrappers return structured StatusInvalidHandle
// and non-composite components preserve native StatusUnsupported/StatusNotFound.
func NewFocus(scope *wenyi.Element) (*Focus, error) {
	const op = "controller.NewFocus"
	if scope == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "focus element is nil")
	}
	if _, err := scope.CompositeState(); err != nil {
		return nil, wrap(op, err)
	}
	return &Focus{Element: scope}, nil
}

func (f *Focus) require(op string) (*wenyi.Element, error) {
	if f == nil || f.Element == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "focus controller or element is nil")
	}
	return f.Element, nil
}

// CompositeState returns the live native WY_QUERY_COMPOSITE_STATE record.
func (f *Focus) CompositeState() (wenyi.CompositeState, error) {
	const op = "controller.Focus.CompositeState"
	el, err := f.require(op)
	if err != nil {
		return wenyi.CompositeState{}, err
	}
	state, err := el.CompositeState()
	if err != nil {
		return wenyi.CompositeState{}, wrap(op, err)
	}
	return state, nil
}

// CompositeItem returns the live native WY_QUERY_COMPOSITE_ITEM record for
// index. Negative indices return StatusInvalidArgument and out-of-range indices
// return native StatusNotFound.
func (f *Focus) CompositeItem(index int64) (wenyi.CompositeItem, error) {
	const op = "controller.Focus.CompositeItem"
	el, err := f.require(op)
	if err != nil {
		return wenyi.CompositeItem{}, err
	}
	item, err := el.CompositeItem(index)
	if err != nil {
		return wenyi.CompositeItem{}, wrap(op, err)
	}
	return item, nil
}

// SetOrientation sets WY_PROP_COMPOSITE_ORIENTATION.
func (f *Focus) SetOrientation(v wenyi.CompositeOrientation) error {
	const op = "controller.Focus.SetOrientation"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeOrientation(v))
}

// Orientation returns the live WY_PROP_COMPOSITE_ORIENTATION value.
func (f *Focus) Orientation() (wenyi.CompositeOrientation, error) {
	const op = "controller.Focus.Orientation"
	el, err := f.require(op)
	if err != nil {
		return wenyi.CompositeOrientationBoth, err
	}
	v, err := i64Prop(el, wenyi.PropCompositeOrientation, op)
	if err != nil {
		return wenyi.CompositeOrientationBoth, err
	}
	return wenyi.CompositeOrientation(v), nil
}

// SetLoop sets WY_PROP_COMPOSITE_LOOP.
func (f *Focus) SetLoop(v bool) error {
	const op = "controller.Focus.SetLoop"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeLoop(v))
}

// Loop returns the live WY_PROP_COMPOSITE_LOOP value.
func (f *Focus) Loop() (bool, error) {
	const op = "controller.Focus.Loop"
	el, err := f.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCompositeLoop, op)
}

// SetSelectionMode sets WY_PROP_COMPOSITE_SELECTION_MODE.
func (f *Focus) SetSelectionMode(v wenyi.CompositeSelectionMode) error {
	const op = "controller.Focus.SetSelectionMode"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeSelectionMode(v))
}

// SelectionMode returns the live WY_PROP_COMPOSITE_SELECTION_MODE value.
func (f *Focus) SelectionMode() (wenyi.CompositeSelectionMode, error) {
	const op = "controller.Focus.SelectionMode"
	el, err := f.require(op)
	if err != nil {
		return wenyi.CompositeSelectionNone, err
	}
	v, err := i64Prop(el, wenyi.PropCompositeSelectionMode, op)
	if err != nil {
		return wenyi.CompositeSelectionNone, err
	}
	return wenyi.CompositeSelectionMode(v), nil
}

// SetFollowFocus sets WY_PROP_COMPOSITE_FOLLOW_FOCUS.
func (f *Focus) SetFollowFocus(v bool) error {
	const op = "controller.Focus.SetFollowFocus"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeFollowFocus(v))
}

// FollowFocus returns the live WY_PROP_COMPOSITE_FOLLOW_FOCUS value.
func (f *Focus) FollowFocus() (bool, error) {
	const op = "controller.Focus.FollowFocus"
	el, err := f.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCompositeFollowFocus, op)
}

// SetFollowSelection sets WY_PROP_COMPOSITE_FOLLOW_SELECTION.
func (f *Focus) SetFollowSelection(v bool) error {
	const op = "controller.Focus.SetFollowSelection"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeFollowSelection(v))
}

// FollowSelection returns the live WY_PROP_COMPOSITE_FOLLOW_SELECTION value.
func (f *Focus) FollowSelection() (bool, error) {
	const op = "controller.Focus.FollowSelection"
	el, err := f.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCompositeFollowSelection, op)
}

// SetRTL sets WY_PROP_COMPOSITE_RTL.
func (f *Focus) SetRTL(v bool) error {
	const op = "controller.Focus.SetRTL"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeRTL(v))
}

// RTL returns the live WY_PROP_COMPOSITE_RTL value.
func (f *Focus) RTL() (bool, error) {
	const op = "controller.Focus.RTL"
	el, err := f.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCompositeRTL, op)
}

// SetTypeahead sets WY_PROP_COMPOSITE_TYPEAHEAD (native typeahead enabled).
func (f *Focus) SetTypeahead(v bool) error {
	const op = "controller.Focus.SetTypeahead"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeTypeahead(v))
}

// TypeaheadEnabled returns the live WY_PROP_COMPOSITE_TYPEAHEAD value.
func (f *Focus) TypeaheadEnabled() (bool, error) {
	const op = "controller.Focus.TypeaheadEnabled"
	el, err := f.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCompositeTypeahead, op)
}

// SetPageStride sets WY_PROP_COMPOSITE_PAGE_STRIDE (native requires >= 1).
func (f *Focus) SetPageStride(v int64) error {
	const op = "controller.Focus.SetPageStride"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositePageStride(v))
}

// PageStride returns the live WY_PROP_COMPOSITE_PAGE_STRIDE value.
func (f *Focus) PageStride() (int64, error) {
	const op = "controller.Focus.PageStride"
	el, err := f.require(op)
	if err != nil {
		return 0, err
	}
	return i64Prop(el, wenyi.PropCompositePageStride, op)
}

// SetActiveIndex sets WY_PROP_COMPOSITE_ACTIVE_INDEX. Native validation
// preserves StatusInvalidArgument for out-of-range values and
// StatusInvalidState for disabled or hidden item indices; -1 clears active.
func (f *Focus) SetActiveIndex(index int64) error {
	const op = "controller.Focus.SetActiveIndex"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCompositeActiveIndex(index))
}

// ActiveIndex returns the live WY_PROP_COMPOSITE_ACTIVE_INDEX value (-1 when
// none).
func (f *Focus) ActiveIndex() (int64, error) {
	const op = "controller.Focus.ActiveIndex"
	el, err := f.require(op)
	if err != nil {
		return 0, err
	}
	return i64Prop(el, wenyi.PropCompositeActiveIndex, op)
}

// SetActive invokes WY_ACTION_COMPOSITE_SET_ACTIVE with an optional focus flag
// (default true), preserving native index/state validation.
func (f *Focus) SetActive(index int64, focus ...bool) error {
	const op = "controller.Focus.SetActive"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeSetActive(index, focus...))
}

// Home invokes WY_ACTION_COMPOSITE_HOME.
func (f *Focus) Home() error {
	const op = "controller.Focus.Home"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeHome())
}

// End invokes WY_ACTION_COMPOSITE_END.
func (f *Focus) End() error {
	const op = "controller.Focus.End"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeEnd())
}

// PageUp invokes WY_ACTION_COMPOSITE_PAGE_UP.
func (f *Focus) PageUp() error {
	const op = "controller.Focus.PageUp"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositePageUp())
}

// PageDown invokes WY_ACTION_COMPOSITE_PAGE_DOWN.
func (f *Focus) PageDown() error {
	const op = "controller.Focus.PageDown"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositePageDown())
}

// Typeahead invokes WY_ACTION_COMPOSITE_TYPEAHEAD with text. Native focus/
// composite mechanism owns matching; no Go keyboard buffer is kept.
func (f *Focus) Typeahead(text string) error {
	const op = "controller.Focus.Typeahead"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeTypeahead(text))
}

// Select invokes WY_ACTION_COMPOSITE_SELECT with index and an optional mode
// (default 0 replace; 1 toggle; 2 extend range). Native validation rejects
// disabled/hidden/out-of-range selections.
func (f *Focus) Select(index int64, mode ...int64) error {
	const op = "controller.Focus.Select"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeSelect(index, mode...))
}

// SelectAll invokes WY_ACTION_COMPOSITE_SELECT_ALL.
func (f *Focus) SelectAll() error {
	const op = "controller.Focus.SelectAll"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeSelectAll())
}

// ClearSelection invokes WY_ACTION_CLEAR_SELECTION.
func (f *Focus) ClearSelection() error {
	const op = "controller.Focus.ClearSelection"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.CompositeClearSelection())
}

// SetItemKey sets WY_PROP_COMPOSITE_ITEM_KEY on a live item in the same scene
// as the composite. A key of 0 falls back to the item's native stable id.
func (f *Focus) SetItemKey(item *wenyi.Element, key uint64) error {
	const op = "controller.Focus.SetItemKey"
	el, err := f.require(op)
	if err != nil {
		return err
	}
	// Query composite state first so stale/non-composite and wrong-thread
	// errors keep their native structured status before related validation.
	if _, err := el.CompositeState(); err != nil {
		return wrap(op, err)
	}
	if item == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "composite item is nil")
	}
	if err := requireRelated(op, el, item, "composite item"); err != nil {
		return err
	}
	return wrap(op, item.SetCompositeItemKey(key))
}

// OnActiveChanged subscribes to WY_EVENT_COMPOSITE_ACTIVE_CHANGED and reports
// the new active index (-1 for none) and previous index. The returned
// subscription is caller-managed and Close is idempotent.
func (f *Focus) OnActiveChanged(fn func(index int64, previous int32)) (*wenyi.Subscription, error) {
	const op = "controller.Focus.OnActiveChanged"
	el, err := f.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnCompositeActiveChanged(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnSelectionChanged subscribes to WY_EVENT_COMPOSITE_SELECTION_CHANGED and
// reports the new selected count and changed index (-1 for bulk/none changes).
// The returned subscription is caller-managed and Close is idempotent.
func (f *Focus) OnSelectionChanged(fn func(selectedCount int64, changedIndex int32)) (*wenyi.Subscription, error) {
	const op = "controller.Focus.OnSelectionChanged"
	el, err := f.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnCompositeSelectionChanged(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}
