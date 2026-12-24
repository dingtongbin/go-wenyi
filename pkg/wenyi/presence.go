// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// PresencePhase is a generic component presence lifecycle phase
// (WY_PRESENCE_PHASE_*).
type PresencePhase int32

const (
	PresencePhaseHidden   PresencePhase = PresencePhase(cabi.PresencePhaseHidden)
	PresencePhaseEntering PresencePhase = PresencePhase(cabi.PresencePhaseEntering)
	PresencePhaseVisible  PresencePhase = PresencePhase(cabi.PresencePhaseVisible)
	PresencePhaseExiting  PresencePhase = PresencePhase(cabi.PresencePhaseExiting)
)

// String returns the public presence phase name.
func (p PresencePhase) String() string {
	switch p {
	case PresencePhaseHidden:
		return "hidden"
	case PresencePhaseEntering:
		return "entering"
	case PresencePhaseVisible:
		return "visible"
	case PresencePhaseExiting:
		return "exiting"
	default:
		return "unknown"
	}
}

// PresenceState is the decoded wy_presence_state record returned by
// Element.PresenceState. It reports the generic presence lifecycle available
// on component nodes (not raw scene nodes).
type PresenceState struct {
	Flags         uint32
	Phase         PresencePhase
	ReducedMotion bool
	ElapsedMS     float64
	EnterMS       uint32
	ExitMS        uint32
	HideOnExit    bool
	Component     uint64
}

func presenceStateFromC(raw cabi.PresenceState) PresenceState {
	return PresenceState{
		Flags:         raw.Flags,
		Phase:         PresencePhase(int32(raw.Phase)),
		ReducedMotion: raw.ReducedMotion != 0,
		ElapsedMS:     raw.ElapsedMS,
		EnterMS:       raw.EnterMS,
		ExitMS:        raw.ExitMS,
		HideOnExit:    raw.HideOnExit != 0,
		Component:     raw.Component,
	}
}

// PresenceState returns the component's live presence record through
// WY_QUERY_PRESENCE.
func (e *Element) PresenceState() (PresenceState, error) {
	const op = "Element.PresenceState"
	var out PresenceState
	found := false
	err := e.queryOwned(op, cabi.QueryPresence, nil, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryPresence && item.Data != nil &&
			item.DataSize >= uint64(cabi.PresenceStateMinSize) {
			out = presenceStateFromC(*(*cabi.PresenceState)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return PresenceState{}, err
	}
	if !found {
		return PresenceState{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no presence state record"}
	}
	return out, nil
}

// PresencePhase returns WY_PROP_PRESENCE_PHASE (read-only).
func (e *Element) PresencePhase() PresencePhase {
	v, _ := e.getI64Prop(cabi.PropPresencePhase, "Element.PresencePhase")
	return PresencePhase(v)
}

// SetPresenceEnterMS sets WY_PROP_PRESENCE_ENTER_MS (non-negative 32-bit
// millisecond duration; 0 is immediate).
func (e *Element) SetPresenceEnterMS(v int64) error {
	return e.setOwnedI64Prop(cabi.PropPresenceEnterMS, v, "Element.SetPresenceEnterMS")
}

// PresenceEnterMS returns WY_PROP_PRESENCE_ENTER_MS.
func (e *Element) PresenceEnterMS() int64 {
	v, _ := e.getI64Prop(cabi.PropPresenceEnterMS, "Element.PresenceEnterMS")
	return v
}

// SetPresenceExitMS sets WY_PROP_PRESENCE_EXIT_MS (non-negative 32-bit
// millisecond duration; 0 is immediate).
func (e *Element) SetPresenceExitMS(v int64) error {
	return e.setOwnedI64Prop(cabi.PropPresenceExitMS, v, "Element.SetPresenceExitMS")
}

// PresenceExitMS returns WY_PROP_PRESENCE_EXIT_MS.
func (e *Element) PresenceExitMS() int64 {
	v, _ := e.getI64Prop(cabi.PropPresenceExitMS, "Element.PresenceExitMS")
	return v
}

// SetPresenceHideOnExit sets WY_PROP_PRESENCE_HIDE_ON_EXIT (default true).
func (e *Element) SetPresenceHideOnExit(v bool) error {
	return e.setOwnedBoolProp(cabi.PropPresenceHideOnExit, v, "Element.SetPresenceHideOnExit")
}

// PresenceHideOnExit returns WY_PROP_PRESENCE_HIDE_ON_EXIT.
func (e *Element) PresenceHideOnExit() bool {
	v, err := e.getBoolProp(cabi.PropPresenceHideOnExit, "Element.PresenceHideOnExit")
	return err == nil && v
}

// PresenceShow invokes WY_ACTION_PRESENCE_SHOW.
func (e *Element) PresenceShow() error {
	return e.invokeOwnedNoArgs("Element.PresenceShow", cabi.ActionPresenceShow)
}

// PresenceHide invokes WY_ACTION_PRESENCE_HIDE.
func (e *Element) PresenceHide() error {
	return e.invokeOwnedNoArgs("Element.PresenceHide", cabi.ActionPresenceHide)
}

// OnPresencePhaseChanged subscribes to WY_EVENT_PRESENCE_PHASE_CHANGED
// (lifecycle event class) and passes the new phase.
func (e *Element) OnPresencePhaseChanged(fn func(phase PresencePhase)) (*Subscription, error) {
	const op = "Element.OnPresencePhaseChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventPresencePhaseChanged, func(ev Event) {
		fn(PresencePhase(ev.Int64))
	})
}

// OnPresenceEnterCompleted subscribes to WY_EVENT_PRESENCE_ENTER_COMPLETED
// (lifecycle event class) and passes the reported phase (Visible).
func (e *Element) OnPresenceEnterCompleted(fn func(phase PresencePhase)) (*Subscription, error) {
	const op = "Element.OnPresenceEnterCompleted"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventPresenceEnterCompleted, func(ev Event) {
		fn(PresencePhase(ev.Int64))
	})
}

// OnPresenceExitCompleted subscribes to WY_EVENT_PRESENCE_EXIT_COMPLETED
// (lifecycle event class) and passes the reported phase (Hidden).
func (e *Element) OnPresenceExitCompleted(fn func(phase PresencePhase)) (*Subscription, error) {
	const op = "Element.OnPresenceExitCompleted"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventPresenceExitCompleted, func(ev Event) {
		fn(PresencePhase(ev.Int64))
	})
}
