// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// SlotAttach invokes WY_ACTION_SLOT_ATTACH to attach or update a dynamic child
// slot. slotID must be a positive 32-bit integer; child may be nil for an
// empty placeholder; name is the optional slot name.
func (e *Element) SlotAttach(slotID int64, child *Element, name string) error {
	const op = "Element.SlotAttach"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	var childHandle uint64
	if child != nil {
		if !child.Valid() {
			return invalidHandleError(op)
		}
		childHandle = child.handle
	}
	ptr, buf := cstr(name)
	nameValue := cabi.MakeStr(ptr, uint32(len(name)))
	_, err := e.invoke(cabi.ActionSlotAttach, cabi.MakeI64(slotID), cabi.MakeHandle(childHandle), nameValue)
	runtime.KeepAlive(buf)
	return err
}

// SlotDetach invokes WY_ACTION_SLOT_DETACH for slotID.
func (e *Element) SlotDetach(slotID int64) error {
	return e.invokeOwnedI64("Element.SlotDetach", cabi.ActionSlotDetach, slotID)
}

// SlotClear invokes WY_ACTION_SLOT_CLEAR, removing every dynamic slot.
func (e *Element) SlotClear() error {
	return e.invokeOwnedNoArgs("Element.SlotClear", cabi.ActionSlotClear)
}

// OnSlotChanged subscribes to WY_EVENT_SLOT_CHANGED (lifecycle event class).
// slotID is the changed/cleared slot id (0 when all slots were cleared) and
// index is the resulting slot index (-1 when detached or cleared).
func (e *Element) OnSlotChanged(fn func(slotID uint32, index int32)) (*Subscription, error) {
	const op = "Element.OnSlotChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventSlotChanged, func(ev Event) {
		fn(uint32(ev.Int64), ev.Index)
	})
}
