// SPDX-License-Identifier: Apache-2.0

package controller

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// TriggerState is a live snapshot of an overlay/trigger pair queried from
// native properties, layer, accessibility flags and accessibility relations.
// It is returned by value and is never cached by Trigger.
type TriggerState struct {
	OverlayHandle   uint64
	OverlayOpen     bool
	OverlayFlags    uint32
	TriggerHandle   uint64
	Attached        bool
	TriggerLive     bool
	TriggerHasPopup bool
	TriggerExpanded bool
	TriggerControls uint64
}

// Trigger is a thin lifecycle controller pairing one live overlay with one
// live trigger element in the same App scene. It stores only those wrapper
// references and delegates attach/detach, property reads and change events to
// the native overlay trigger mechanism; it keeps no click/keyboard registry and
// no cached trigger state.
type Trigger struct {
	overlay *Overlay
	trigger *wenyi.Element
}

// NewTrigger pairs overlay with a live trigger element from the same App and
// window scene. The constructor does not mutate native trigger attachment;
// call Attach to attach through the native trigger action. Nil, stale,
// foreign-App/cross-window targets and the overlay itself are rejected with
// structured errors.
func NewTrigger(overlay *Overlay, trigger *wenyi.Element) (*Trigger, error) {
	const op = "controller.NewTrigger"
	if overlay == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "overlay controller is nil")
	}
	el, err := overlay.require(op)
	if err != nil {
		return nil, err
	}
	if trigger == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "trigger element is nil")
	}
	if err := requireRelated(op, el, trigger, "trigger"); err != nil {
		return nil, err
	}
	if el.Handle() == trigger.Handle() {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "trigger must differ from the overlay element")
	}
	return &Trigger{overlay: overlay, trigger: trigger}, nil
}

// Overlay returns the paired overlay controller (nil for a zero Trigger).
func (t *Trigger) Overlay() *Overlay {
	if t == nil {
		return nil
	}
	return t.overlay
}

// Element returns the paired trigger element (nil for a zero Trigger).
func (t *Trigger) Element() *wenyi.Element {
	if t == nil {
		return nil
	}
	return t.trigger
}

func (t *Trigger) requireOverlay(op string) (*wenyi.Element, error) {
	if t == nil || t.overlay == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "trigger controller or overlay is nil")
	}
	return t.overlay.require(op)
}

func (t *Trigger) requirePair(op string) (*wenyi.Element, error) {
	el, err := t.requireOverlay(op)
	if err != nil {
		return nil, err
	}
	if t.trigger == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "trigger element is nil")
	}
	if err := requireRelated(op, el, t.trigger, "trigger"); err != nil {
		return nil, err
	}
	if el.Handle() == t.trigger.Handle() {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "trigger must differ from the overlay element")
	}
	return el, nil
}

// Attach attaches the paired trigger through WY_ACTION_ATTACH_TRIGGER after
// revalidating live same-scene identity. Native validation errors (for example
// self-attachment) are preserved.
func (t *Trigger) Attach() error {
	const op = "controller.Trigger.Attach"
	el, err := t.requirePair(op)
	if err != nil {
		return err
	}
	return wrap(op, el.AttachTrigger(t.trigger))
}

// Detach invokes WY_ACTION_DETACH_TRIGGER for the paired overlay. It only
// requires a live overlay; a stale paired trigger can still be detached.
func (t *Trigger) Detach() error {
	const op = "controller.Trigger.Detach"
	el, err := t.requireOverlay(op)
	if err != nil {
		return err
	}
	return wrap(op, el.DetachTrigger())
}

// Handle returns the overlay's live native trigger handle (0 when detached).
func (t *Trigger) Handle() (uint64, error) {
	const op = "controller.Trigger.Handle"
	el, err := t.requireOverlay(op)
	if err != nil {
		return 0, err
	}
	return handleProp(el, wenyi.PropTrigger, op)
}

// Attached reports whether the overlay's live trigger handle equals the paired
// trigger's handle.
func (t *Trigger) Attached() (bool, error) {
	const op = "controller.Trigger.Attached"
	if t == nil || t.trigger == nil {
		return false, errorf(op, wenyi.StatusInvalidHandle, "trigger controller or element is nil")
	}
	h, err := t.Handle()
	if err != nil {
		return false, err
	}
	return h != 0 && h == t.trigger.Handle(), nil
}

// State reads the live overlay layer/open state, native trigger property and
// trigger accessibility metadata/relations. No values are cached.
func (t *Trigger) State() (TriggerState, error) {
	const op = "controller.Trigger.State"
	if t == nil || t.overlay == nil || t.trigger == nil {
		return TriggerState{}, errorf(op, wenyi.StatusInvalidHandle, "trigger controller, overlay or element is nil")
	}
	layer, err := t.overlay.OverlayLayer()
	if err != nil {
		return TriggerState{}, wrap(op, err)
	}
	handle, err := t.Handle()
	if err != nil {
		return TriggerState{}, err
	}
	out := TriggerState{
		OverlayHandle: layer.Component,
		OverlayOpen:   layer.Flags&wenyi.OverlayLayerFlagOpen != 0,
		OverlayFlags:  layer.Flags,
		TriggerHandle: handle,
		Attached:      handle != 0 && handle == t.trigger.Handle(),
		TriggerLive:   t.trigger.Valid(),
	}
	if out.TriggerLive {
		a11y, err := t.trigger.A11y()
		if err != nil {
			return TriggerState{}, wrap(op, err)
		}
		relations, err := t.trigger.A11yRelations()
		if err != nil {
			return TriggerState{}, wrap(op, err)
		}
		out.TriggerHasPopup = a11y.HasFlag(wenyi.A11yFlagHasPopup)
		out.TriggerExpanded = a11y.HasFlag(wenyi.A11yFlagExpanded)
		out.TriggerControls = relations.Controls
	}
	return out, nil
}

// OnTriggerChanged subscribes to the native WY_EVENT_TRIGGER_CHANGED event and
// reports the new trigger handle (0 when detached or destroyed). The returned
// subscription is caller-managed; Close is idempotent.
func (t *Trigger) OnTriggerChanged(fn func(trigger uint64)) (*wenyi.Subscription, error) {
	const op = "controller.Trigger.OnTriggerChanged"
	el, err := t.requireOverlay(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnTriggerChanged(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}
