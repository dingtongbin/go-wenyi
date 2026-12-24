// SPDX-License-Identifier: Apache-2.0

package controller

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Presence is a thin non-owning lifecycle controller over a live native
// component's generic presence mechanism. It stores no phase, elapsed time or
// timer state; native presence owns enter/exit transitions and advances only
// through App.Frame/Window.Run/Commit. No Go timers, tickers or frame loops are
// created.
type Presence struct {
	*wenyi.Element
}

// NewPresence wraps el as a presence controller. el must be a live component
// whose type contract supports WY_QUERY_PRESENCE; nil/stale wrappers return
// StatusInvalidHandle and raw scene nodes preserve native StatusUnsupported.
func NewPresence(el *wenyi.Element) (*Presence, error) {
	const op = "controller.NewPresence"
	if el == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "presence element is nil")
	}
	if _, err := el.PresenceState(); err != nil {
		return nil, wrap(op, err)
	}
	return &Presence{Element: el}, nil
}

func (p *Presence) require(op string) (*wenyi.Element, error) {
	if p == nil || p.Element == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "presence controller or element is nil")
	}
	return p.Element, nil
}

// PresenceState returns the live native WY_QUERY_PRESENCE record.
func (p *Presence) PresenceState() (wenyi.PresenceState, error) {
	const op = "controller.Presence.PresenceState"
	el, err := p.require(op)
	if err != nil {
		return wenyi.PresenceState{}, err
	}
	state, err := el.PresenceState()
	if err != nil {
		return wenyi.PresenceState{}, wrap(op, err)
	}
	return state, nil
}

// PresencePhase returns the live native presence phase from PresenceState.
func (p *Presence) PresencePhase() (wenyi.PresencePhase, error) {
	state, err := p.PresenceState()
	if err != nil {
		return wenyi.PresencePhaseHidden, err
	}
	return state.Phase, nil
}

// Show invokes WY_ACTION_PRESENCE_SHOW. Timed enter transitions advance only
// through native App.Frame/Window.Run/Commit; the native phase/events are
// authoritative.
func (p *Presence) Show() error {
	const op = "controller.Presence.Show"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.PresenceShow())
}

// Hide invokes WY_ACTION_PRESENCE_HIDE. When hide-on-exit is enabled the
// native phase exits then hides visibility; otherwise the node remains visible
// after the hidden phase transition as configured natively.
func (p *Presence) Hide() error {
	const op = "controller.Presence.Hide"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.PresenceHide())
}

// SetEnterMS sets WY_PROP_PRESENCE_ENTER_MS (native accepts 0..UINT32_MAX
// milliseconds; any non-negative value is valid, 0 is immediate).
func (p *Presence) SetEnterMS(v int64) error {
	const op = "controller.Presence.SetEnterMS"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetPresenceEnterMS(v))
}

// SetExitMS sets WY_PROP_PRESENCE_EXIT_MS (native accepts 0..UINT32_MAX
// milliseconds; 0 is immediate).
func (p *Presence) SetExitMS(v int64) error {
	const op = "controller.Presence.SetExitMS"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetPresenceExitMS(v))
}

// SetHideOnExit sets WY_PROP_PRESENCE_HIDE_ON_EXIT.
func (p *Presence) SetHideOnExit(v bool) error {
	const op = "controller.Presence.SetHideOnExit"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetPresenceHideOnExit(v))
}

// Configure sets enter/exit durations and hide-on-exit in one atomic native
// component_set_many call. Native validation rejects negative or overflowing
// durations before applying any field.
func (p *Presence) Configure(enterMS, exitMS int64, hideOnExit bool) error {
	const op = "controller.Presence.Configure"
	el, err := p.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropPresenceEnterMS:    wenyi.IntValue(enterMS),
		wenyi.PropPresenceExitMS:     wenyi.IntValue(exitMS),
		wenyi.PropPresenceHideOnExit: wenyi.BoolValue(hideOnExit),
	}))
}

// EnterMS returns the live WY_PROP_PRESENCE_ENTER_MS value.
func (p *Presence) EnterMS() (int64, error) {
	const op = "controller.Presence.EnterMS"
	el, err := p.require(op)
	if err != nil {
		return 0, err
	}
	return i64Prop(el, wenyi.PropPresenceEnterMS, op)
}

// ExitMS returns the live WY_PROP_PRESENCE_EXIT_MS value.
func (p *Presence) ExitMS() (int64, error) {
	const op = "controller.Presence.ExitMS"
	el, err := p.require(op)
	if err != nil {
		return 0, err
	}
	return i64Prop(el, wenyi.PropPresenceExitMS, op)
}

// HideOnExit returns the live WY_PROP_PRESENCE_HIDE_ON_EXIT value.
func (p *Presence) HideOnExit() (bool, error) {
	const op = "controller.Presence.HideOnExit"
	el, err := p.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropPresenceHideOnExit, op)
}

// OnPhaseChanged subscribes to WY_EVENT_PRESENCE_PHASE_CHANGED and reports the
// new native phase. The returned subscription is caller-managed and Close is
// idempotent.
func (p *Presence) OnPhaseChanged(fn func(phase wenyi.PresencePhase)) (*wenyi.Subscription, error) {
	const op = "controller.Presence.OnPhaseChanged"
	el, err := p.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnPresencePhaseChanged(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnEnterCompleted subscribes to WY_EVENT_PRESENCE_ENTER_COMPLETED and reports
// the completed phase (Visible). The returned subscription is caller-managed.
func (p *Presence) OnEnterCompleted(fn func(phase wenyi.PresencePhase)) (*wenyi.Subscription, error) {
	const op = "controller.Presence.OnEnterCompleted"
	el, err := p.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnPresenceEnterCompleted(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnExitCompleted subscribes to WY_EVENT_PRESENCE_EXIT_COMPLETED and reports
// the completed phase (Hidden). The returned subscription is caller-managed.
func (p *Presence) OnExitCompleted(fn func(phase wenyi.PresencePhase)) (*wenyi.Subscription, error) {
	const op = "controller.Presence.OnExitCompleted"
	el, err := p.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnPresenceExitCompleted(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}
