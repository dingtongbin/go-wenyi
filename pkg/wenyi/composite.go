// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// CompositeOrientation selects which FocusScope navigation axes participate
// in composite/roving focus (WY_COMPOSITE_ORIENTATION_*).
type CompositeOrientation int32

const (
	CompositeOrientationBoth       CompositeOrientation = CompositeOrientation(cabi.CompositeOrientationBoth)
	CompositeOrientationHorizontal CompositeOrientation = CompositeOrientation(cabi.CompositeOrientationHorizontal)
	CompositeOrientationVertical   CompositeOrientation = CompositeOrientation(cabi.CompositeOrientationVertical)
)

// String returns the public orientation name.
func (o CompositeOrientation) String() string {
	switch o {
	case CompositeOrientationBoth:
		return "both"
	case CompositeOrientationHorizontal:
		return "horizontal"
	case CompositeOrientationVertical:
		return "vertical"
	default:
		return "unknown"
	}
}

// CompositeSelectionMode configures FocusScope item selection
// (WY_COMPOSITE_SELECTION_*).
type CompositeSelectionMode int32

const (
	CompositeSelectionNone     CompositeSelectionMode = CompositeSelectionMode(cabi.CompositeSelectionNone)
	CompositeSelectionSingle   CompositeSelectionMode = CompositeSelectionMode(cabi.CompositeSelectionSingle)
	CompositeSelectionMultiple CompositeSelectionMode = CompositeSelectionMode(cabi.CompositeSelectionMultiple)
	CompositeSelectionRange    CompositeSelectionMode = CompositeSelectionMode(cabi.CompositeSelectionRange)
)

// String returns the public selection mode name.
func (m CompositeSelectionMode) String() string {
	switch m {
	case CompositeSelectionNone:
		return "none"
	case CompositeSelectionSingle:
		return "single"
	case CompositeSelectionMultiple:
		return "multiple"
	case CompositeSelectionRange:
		return "range"
	default:
		return "unknown"
	}
}

// Composite item flags reported by CompositeItem.Flags (WY_COMPOSITE_ITEM_*).
const (
	CompositeItemFocused     uint32 = cabi.CompositeItemFocused
	CompositeItemActive      uint32 = cabi.CompositeItemActive
	CompositeItemSelected    uint32 = cabi.CompositeItemSelected
	CompositeItemDisabled    uint32 = cabi.CompositeItemDisabled
	CompositeItemHidden      uint32 = cabi.CompositeItemHidden
	CompositeItemRangeAnchor uint32 = cabi.CompositeItemRangeAnchor
)

// CompositeState is the decoded wy_composite_state record returned by
// Element.CompositeState for a FocusScope.
type CompositeState struct {
	Flags           uint32
	Orientation     CompositeOrientation
	SelectionMode   CompositeSelectionMode
	ActiveIndex     int64
	FocusIndex      int64
	ItemCount       int64
	SelectedCount   int64
	AnchorIndex     int64
	ActiveComponent uint64
	ActiveKey       uint64
}

// CompositeItem is the decoded wy_composite_item record returned by
// Element.CompositeItem for one ordered FocusScope candidate item.
type CompositeItem struct {
	Flags     uint32
	Index     int32
	Component uint64
	Key       uint64
}

func compositeStateFromC(raw cabi.CompositeState) CompositeState {
	return CompositeState{
		Flags:           raw.Flags,
		Orientation:     CompositeOrientation(raw.Orientation),
		SelectionMode:   CompositeSelectionMode(raw.SelectionMode),
		ActiveIndex:     raw.ActiveIndex,
		FocusIndex:      raw.FocusIndex,
		ItemCount:       raw.ItemCount,
		SelectedCount:   raw.SelectedCount,
		AnchorIndex:     raw.AnchorIndex,
		ActiveComponent: raw.ActiveComponent,
		ActiveKey:       raw.ActiveKey,
	}
}

func compositeItemFromC(raw cabi.CompositeItem) CompositeItem {
	return CompositeItem{
		Flags:     raw.Flags,
		Index:     raw.Index,
		Component: raw.Component,
		Key:       raw.Key,
	}
}

func (e *Element) getU64Prop(prop uint32, op string) (uint64, error) {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return 0, err
	}
	switch value.Kind {
	case cabi.ValueU64, cabi.ValueBool:
		return value.U64, nil
	case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
		return uint64(value.I64), nil
	case cabi.ValueHandle:
		return value.Handle, nil
	default:
		return 0, &Error{Op: op, Status: StatusInvalidArgument, Message: "property is not an unsigned integer"}
	}
}

// CompositeState returns the FocusScope's live composite state through
// WY_QUERY_COMPOSITE_STATE. It is supported only on FocusScope components.
func (e *Element) CompositeState() (CompositeState, error) {
	const op = "Element.CompositeState"
	var out CompositeState
	found := false
	err := e.queryOwned(op, cabi.QueryCompositeState, nil, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryCompositeState && item.Data != nil &&
			item.DataSize >= uint64(cabi.CompositeStateMinSize) {
			out = compositeStateFromC(*(*cabi.CompositeState)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return CompositeState{}, err
	}
	if !found {
		return CompositeState{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no composite state record"}
	}
	return out, nil
}

// CompositeItem returns one candidate item record through
// WY_QUERY_COMPOSITE_ITEM. index must be non-negative and within ItemCount;
// native validation reports StatusInvalidArgument for a negative index and
// StatusNotFound when out of range.
func (e *Element) CompositeItem(index int64) (CompositeItem, error) {
	const op = "Element.CompositeItem"
	arg := cabi.MakeI64(index)
	var out CompositeItem
	found := false
	err := e.queryOwned(op, cabi.QueryCompositeItem, []cabi.Value{arg}, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryCompositeItem && item.Data != nil &&
			item.DataSize >= uint64(cabi.CompositeItemMinSize) {
			out = compositeItemFromC(*(*cabi.CompositeItem)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return CompositeItem{}, err
	}
	if !found {
		return CompositeItem{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no composite item record"}
	}
	return out, nil
}

// SetCompositeOrientation sets WY_PROP_COMPOSITE_ORIENTATION.
func (e *Element) SetCompositeOrientation(v CompositeOrientation) error {
	return e.setOwnedI64Prop(cabi.PropCompositeOrientation, int64(v), "Element.SetCompositeOrientation")
}

// CompositeOrientation returns WY_PROP_COMPOSITE_ORIENTATION.
func (e *Element) CompositeOrientation() CompositeOrientation {
	v, _ := e.getI64Prop(cabi.PropCompositeOrientation, "Element.CompositeOrientation")
	return CompositeOrientation(v)
}

// SetCompositeLoop sets WY_PROP_COMPOSITE_LOOP.
func (e *Element) SetCompositeLoop(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCompositeLoop, v, "Element.SetCompositeLoop")
}

// CompositeLoop returns WY_PROP_COMPOSITE_LOOP.
func (e *Element) CompositeLoop() bool {
	v, err := e.getBoolProp(cabi.PropCompositeLoop, "Element.CompositeLoop")
	return err == nil && v
}

// SetCompositeSelectionMode sets WY_PROP_COMPOSITE_SELECTION_MODE.
func (e *Element) SetCompositeSelectionMode(v CompositeSelectionMode) error {
	return e.setOwnedI64Prop(cabi.PropCompositeSelectionMode, int64(v), "Element.SetCompositeSelectionMode")
}

// CompositeSelectionMode returns WY_PROP_COMPOSITE_SELECTION_MODE.
func (e *Element) CompositeSelectionMode() CompositeSelectionMode {
	v, _ := e.getI64Prop(cabi.PropCompositeSelectionMode, "Element.CompositeSelectionMode")
	return CompositeSelectionMode(v)
}

// SetCompositeFollowFocus sets WY_PROP_COMPOSITE_FOLLOW_FOCUS.
func (e *Element) SetCompositeFollowFocus(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCompositeFollowFocus, v, "Element.SetCompositeFollowFocus")
}

// CompositeFollowFocus returns WY_PROP_COMPOSITE_FOLLOW_FOCUS.
func (e *Element) CompositeFollowFocus() bool {
	v, err := e.getBoolProp(cabi.PropCompositeFollowFocus, "Element.CompositeFollowFocus")
	return err == nil && v
}

// SetCompositeFollowSelection sets WY_PROP_COMPOSITE_FOLLOW_SELECTION.
func (e *Element) SetCompositeFollowSelection(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCompositeFollowSelection, v, "Element.SetCompositeFollowSelection")
}

// CompositeFollowSelection returns WY_PROP_COMPOSITE_FOLLOW_SELECTION.
func (e *Element) CompositeFollowSelection() bool {
	v, err := e.getBoolProp(cabi.PropCompositeFollowSelection, "Element.CompositeFollowSelection")
	return err == nil && v
}

// SetCompositeRTL sets WY_PROP_COMPOSITE_RTL.
func (e *Element) SetCompositeRTL(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCompositeRTL, v, "Element.SetCompositeRTL")
}

// CompositeRTL returns WY_PROP_COMPOSITE_RTL.
func (e *Element) CompositeRTL() bool {
	v, err := e.getBoolProp(cabi.PropCompositeRTL, "Element.CompositeRTL")
	return err == nil && v
}

// SetCompositeTypeahead sets WY_PROP_COMPOSITE_TYPEAHEAD.
func (e *Element) SetCompositeTypeahead(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCompositeTypeahead, v, "Element.SetCompositeTypeahead")
}

// CompositeTypeaheadEnabled returns WY_PROP_COMPOSITE_TYPEAHEAD.
func (e *Element) CompositeTypeaheadEnabled() bool {
	v, err := e.getBoolProp(cabi.PropCompositeTypeahead, "Element.CompositeTypeaheadEnabled")
	return err == nil && v
}

// SetCompositePageStride sets WY_PROP_COMPOSITE_PAGE_STRIDE (must be >= 1).
func (e *Element) SetCompositePageStride(v int64) error {
	return e.setOwnedI64Prop(cabi.PropCompositePageStride, v, "Element.SetCompositePageStride")
}

// CompositePageStride returns WY_PROP_COMPOSITE_PAGE_STRIDE.
func (e *Element) CompositePageStride() int64 {
	v, _ := e.getI64Prop(cabi.PropCompositePageStride, "Element.CompositePageStride")
	return v
}

// SetCompositeActiveIndex sets WY_PROP_COMPOSITE_ACTIVE_INDEX. The value -1
// clears the active item ("none"); a live enabled, visible item index sets it
// active. Other negative or out-of-range values are rejected by native
// validation with StatusInvalidArgument; disabled or hidden item indices return
// StatusInvalidState.
func (e *Element) SetCompositeActiveIndex(v int64) error {
	return e.setOwnedI64Prop(cabi.PropCompositeActiveIndex, v, "Element.SetCompositeActiveIndex")
}

// CompositeActiveIndex returns WY_PROP_COMPOSITE_ACTIVE_INDEX.
func (e *Element) CompositeActiveIndex() int64 {
	v, _ := e.getI64Prop(cabi.PropCompositeActiveIndex, "Element.CompositeActiveIndex")
	return v
}

// SetCompositeItemKey sets WY_PROP_COMPOSITE_ITEM_KEY (u64; 0 falls back to
// the component stable id).
func (e *Element) SetCompositeItemKey(v uint64) error {
	return e.setOwnedU64Prop(cabi.PropCompositeItemKey, v, "Element.SetCompositeItemKey")
}

// CompositeItemKey returns WY_PROP_COMPOSITE_ITEM_KEY.
func (e *Element) CompositeItemKey() uint64 {
	v, _ := e.getU64Prop(cabi.PropCompositeItemKey, "Element.CompositeItemKey")
	return v
}

// CompositeSetActive invokes WY_ACTION_COMPOSITE_SET_ACTIVE with index and an
// optional focus flag (default true).
func (e *Element) CompositeSetActive(index int64, focus ...bool) error {
	const op = "Element.CompositeSetActive"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if len(focus) > 1 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "at most one focus flag is accepted"}
	}
	doFocus := true
	if len(focus) == 1 {
		doFocus = focus[0]
	}
	_, err := e.invoke(cabi.ActionCompositeSetActive, cabi.MakeI64(index), cabi.MakeBool(doFocus))
	return err
}

// CompositeHome invokes WY_ACTION_COMPOSITE_HOME.
func (e *Element) CompositeHome() error {
	return e.invokeOwnedNoArgs("Element.CompositeHome", cabi.ActionCompositeHome)
}

// CompositeEnd invokes WY_ACTION_COMPOSITE_END.
func (e *Element) CompositeEnd() error {
	return e.invokeOwnedNoArgs("Element.CompositeEnd", cabi.ActionCompositeEnd)
}

// CompositePageUp invokes WY_ACTION_COMPOSITE_PAGE_UP.
func (e *Element) CompositePageUp() error {
	return e.invokeOwnedNoArgs("Element.CompositePageUp", cabi.ActionCompositePageUp)
}

// CompositePageDown invokes WY_ACTION_COMPOSITE_PAGE_DOWN.
func (e *Element) CompositePageDown() error {
	return e.invokeOwnedNoArgs("Element.CompositePageDown", cabi.ActionCompositePageDown)
}

// CompositeTypeahead invokes WY_ACTION_COMPOSITE_TYPEAHEAD with text.
func (e *Element) CompositeTypeahead(text string) error {
	return e.invokeOwnedStr("Element.CompositeTypeahead", cabi.ActionCompositeTypeahead, text)
}

// CompositeSelect invokes WY_ACTION_COMPOSITE_SELECT with index and an
// optional mode (default 0: replace; 1: toggle; 2: extend range).
func (e *Element) CompositeSelect(index int64, mode ...int64) error {
	const op = "Element.CompositeSelect"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if len(mode) > 1 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "at most one selection mode is accepted"}
	}
	selectMode := int64(0)
	if len(mode) == 1 {
		selectMode = mode[0]
	}
	_, err := e.invoke(cabi.ActionCompositeSelect, cabi.MakeI64(index), cabi.MakeI64(selectMode))
	return err
}

// CompositeSelectAll invokes WY_ACTION_COMPOSITE_SELECT_ALL.
func (e *Element) CompositeSelectAll() error {
	return e.invokeOwnedNoArgs("Element.CompositeSelectAll", cabi.ActionCompositeSelectAll)
}

// CompositeClearSelection invokes WY_ACTION_CLEAR_SELECTION for a FocusScope.
func (e *Element) CompositeClearSelection() error {
	return e.invokeOwnedNoArgs("Element.CompositeClearSelection", cabi.ActionClearSelection)
}

// OnCompositeActiveChanged subscribes to WY_EVENT_COMPOSITE_ACTIVE_CHANGED
// (focus event class). index is the new active candidate index (-1 for none)
// and previous is the prior active index carried by event.Index.
func (e *Element) OnCompositeActiveChanged(fn func(index int64, previous int32)) (*Subscription, error) {
	const op = "Element.OnCompositeActiveChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassFocus), cabi.EventCompositeActiveChanged, func(ev Event) {
		fn(ev.Int64, ev.Index)
	})
}

// OnCompositeSelectionChanged subscribes to
// WY_EVENT_COMPOSITE_SELECTION_CHANGED (selection event class). selectedCount
// is the new selected item count and changedIndex is the item whose selected
// state changed (-1 when the change was bulk/none).
func (e *Element) OnCompositeSelectionChanged(fn func(selectedCount int64, changedIndex int32)) (*Subscription, error) {
	const op = "Element.OnCompositeSelectionChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassSelection), cabi.EventCompositeSelectionChanged, func(ev Event) {
		fn(ev.Int64, ev.Index)
	})
}
