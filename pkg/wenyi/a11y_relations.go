// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// A11yRelations is the decoded wy_a11y_relations record returned by
// Element.A11yRelations through WY_QUERY_A11Y_RELATIONS. Handle fields carry
// live component handles (0 when unset); Required and Invalid mirror the
// corresponding WY_A11Y_* convenience flags.
type A11yRelations struct {
	Flags            uint32
	LabelledBy       uint64
	DescribedBy      uint64
	Controls         uint64
	Owns             uint64
	ActiveDescendant uint64
	Required         bool
	Invalid          bool
}

func a11yRelationsFromC(raw cabi.A11yRelations) A11yRelations {
	return A11yRelations{
		Flags:            raw.Flags,
		LabelledBy:       raw.LabelledBy,
		DescribedBy:      raw.DescribedBy,
		Controls:         raw.Controls,
		Owns:             raw.Owns,
		ActiveDescendant: raw.ActiveDescendant,
		Required:         raw.Required != 0,
		Invalid:          raw.Invalid != 0,
	}
}

// A11yRelations returns the component's live accessibility relations and
// validation flags through WY_QUERY_A11Y_RELATIONS.
func (e *Element) A11yRelations() (A11yRelations, error) {
	const op = "Element.A11yRelations"
	var out A11yRelations
	found := false
	err := e.queryOwned(op, cabi.QueryA11yRelations, nil, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryA11yRelations && item.Data != nil &&
			item.DataSize >= uint64(cabi.A11yRelationsMinSize) {
			out = a11yRelationsFromC(*(*cabi.A11yRelations)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return A11yRelations{}, err
	}
	if !found {
		return A11yRelations{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no a11y relations record"}
	}
	return out, nil
}

func (e *Element) setA11yRelation(prop uint32, target *Element, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	var handle uint64
	if target != nil {
		if !target.Valid() {
			return invalidHandleError(op)
		}
		handle = target.handle
	}
	return e.setHandleProp(prop, handle, op)
}

// SetA11yLabelledBy sets WY_PROP_A11Y_LABELLED_BY; nil clears it. Targeting
// the element itself is rejected by native validation.
func (e *Element) SetA11yLabelledBy(target *Element) error {
	return e.setA11yRelation(cabi.PropA11yLabelledBy, target, "Element.SetA11yLabelledBy")
}

// SetA11yDescribedBy sets WY_PROP_A11Y_DESCRIBED_BY; nil clears it.
func (e *Element) SetA11yDescribedBy(target *Element) error {
	return e.setA11yRelation(cabi.PropA11yDescribedBy, target, "Element.SetA11yDescribedBy")
}

// SetA11yControls sets WY_PROP_A11Y_CONTROLS; nil clears it.
func (e *Element) SetA11yControls(target *Element) error {
	return e.setA11yRelation(cabi.PropA11yControls, target, "Element.SetA11yControls")
}

// SetA11yOwns sets WY_PROP_A11Y_OWNS; nil clears it.
func (e *Element) SetA11yOwns(target *Element) error {
	return e.setA11yRelation(cabi.PropA11yOwns, target, "Element.SetA11yOwns")
}

// SetA11yActiveDescendant sets WY_PROP_A11Y_ACTIVE_DESCENDANT; nil clears it.
// The target must be a live descendant of the owner.
func (e *Element) SetA11yActiveDescendant(target *Element) error {
	return e.setA11yRelation(cabi.PropA11yActiveDescendant, target, "Element.SetA11yActiveDescendant")
}

// SetInvalid sets WY_PROP_INVALID. Changing the state updates the
// WY_A11Y_INVALID flag, applies the error state style and emits
// WY_EVENT_INVALID_CHANGED.
func (e *Element) SetInvalid(v bool) error {
	return e.setOwnedBoolProp(cabi.PropInvalid, v, "Element.SetInvalid")
}

// Invalid returns WY_PROP_INVALID.
func (e *Element) Invalid() bool {
	v, err := e.getBoolProp(cabi.PropInvalid, "Element.Invalid")
	return err == nil && v
}

// SetRequired sets WY_PROP_REQUIRED and synchronizes WY_A11Y_REQUIRED.
func (e *Element) SetRequired(v bool) error {
	return e.setOwnedBoolProp(cabi.PropRequired, v, "Element.SetRequired")
}

// Required returns WY_PROP_REQUIRED.
func (e *Element) Required() bool {
	v, err := e.getBoolProp(cabi.PropRequired, "Element.Required")
	return err == nil && v
}

// SetA11yFlags sets WY_PROP_A11Y_FLAGS (WY_A11Y_* bits). It is additive to
// SetInvalid/SetRequired, which keep the matching WY_A11Y_* bits in sync.
func (e *Element) SetA11yFlags(flags uint32) error {
	return e.setOwnedI64Prop(cabi.PropA11yFlags, int64(flags), "Element.SetA11yFlags")
}

// A11yFlags returns WY_PROP_A11Y_FLAGS.
func (e *Element) A11yFlags() uint32 {
	v, _ := e.getU64Prop(cabi.PropA11yFlags, "Element.A11yFlags")
	return uint32(v)
}

// OnInvalidChanged subscribes to WY_EVENT_INVALID_CHANGED (value event class)
// and passes the new invalid boolean.
func (e *Element) OnInvalidChanged(fn func(bool)) (*Subscription, error) {
	const op = "Element.OnInvalidChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeBool(cabi.EventClassValue, cabi.EventInvalidChanged, fn)
}

// HasFlag reports whether the decoded accessibility snapshot carries flag
// (one of the A11yFlag* constants).
func (a A11yInfo) HasFlag(flag uint32) bool {
	return a.Flags&flag != 0
}
