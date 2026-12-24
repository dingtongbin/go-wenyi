// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPresenceLifecycleTimedAndConfigure(t *testing.T) {
	app, window, root := newTestWindow(t)

	button, err := wenyi.NewButtonE(root, "Presence", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(20).Top(20).Width(120).Height(30), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("NewButtonE: %v", err)
	}
	requireOK(t, window.Commit(true), "initial Commit")

	if _, err := NewPresence(nil); err == nil {
		t.Fatal("NewPresence(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	staleButton, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale NewButtonE: %v", err)
	}
	requireOK(t, staleButton.Destroy(), "destroy stale presence element")
	if _, err := NewPresence(staleButton); err == nil {
		t.Fatal("NewPresence(stale) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	presence, err := NewPresence(button)
	if err != nil {
		t.Fatalf("NewPresence: %v", err)
	}
	var nilPresence *Presence
	if _, err := nilPresence.PresenceState(); err == nil {
		t.Fatal("nil Presence.PresenceState should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, nilPresence.Show(), wenyi.StatusInvalidHandle)

	state, err := presence.PresenceState()
	if err != nil {
		t.Fatalf("initial PresenceState: %v", err)
	}
	if state.Phase != wenyi.PresencePhaseVisible || state.Component != button.Handle() ||
		state.EnterMS != 0 || state.ExitMS != 0 || !state.HideOnExit || state.ElapsedMS != 0 {
		t.Fatalf("initial PresenceState = %+v", state)
	}
	if phase, err := presence.PresencePhase(); err != nil || phase != wenyi.PresencePhaseVisible {
		t.Fatalf("initial PresencePhase = %v err=%v, want visible", phase, err)
	}
	if v, err := presence.EnterMS(); err != nil || v != 0 {
		t.Fatalf("initial EnterMS = %d err=%v, want 0", v, err)
	}
	if v, err := presence.ExitMS(); err != nil || v != 0 {
		t.Fatalf("initial ExitMS = %d err=%v, want 0", v, err)
	}
	if v, err := presence.HideOnExit(); err != nil || !v {
		t.Fatalf("initial HideOnExit = %v err=%v, want true", v, err)
	}

	requireOK(t, presence.SetEnterMS(100), "SetEnterMS")
	requireOK(t, presence.SetExitMS(80), "SetExitMS")
	requireOK(t, presence.SetHideOnExit(true), "SetHideOnExit")
	if v, err := presence.EnterMS(); err != nil || v != 100 {
		t.Fatalf("EnterMS = %d err=%v, want 100", v, err)
	}
	if v, err := presence.ExitMS(); err != nil || v != 80 {
		t.Fatalf("ExitMS = %d err=%v, want 80", v, err)
	}
	requireStatus(t, presence.SetEnterMS(-1), wenyi.StatusInvalidArgument)
	requireStatus(t, presence.SetExitMS(1<<32), wenyi.StatusInvalidArgument)
	requireStatus(t, presence.SetEnterMS(math.MaxInt64), wenyi.StatusInvalidArgument)
	if v, err := presence.EnterMS(); err != nil || v != 100 {
		t.Fatalf("invalid SetEnterMS mutated value: %d err=%v", v, err)
	}
	if v, err := presence.ExitMS(); err != nil || v != 80 {
		t.Fatalf("invalid SetExitMS mutated value: %d err=%v", v, err)
	}

	requireOK(t, presence.Configure(120, 60, false), "Configure")
	state, err = presence.PresenceState()
	if err != nil || state.EnterMS != 120 || state.ExitMS != 60 || state.HideOnExit {
		t.Fatalf("PresenceState after Configure = %+v err=%v", state, err)
	}
	if v, err := presence.EnterMS(); err != nil || v != 120 {
		t.Fatalf("EnterMS after Configure = %d err=%v, want 120", v, err)
	}
	if v, err := presence.ExitMS(); err != nil || v != 60 {
		t.Fatalf("ExitMS after Configure = %d err=%v, want 60", v, err)
	}
	if v, err := presence.HideOnExit(); err != nil || v {
		t.Fatalf("HideOnExit after Configure = %v err=%v, want false", v, err)
	}
	// Configure validates atomically through component_set_many: a later
	// invalid field does not mutate earlier valid fields.
	requireStatus(t, presence.Configure(20, -5, true), wenyi.StatusInvalidArgument)
	if v, err := presence.EnterMS(); err != nil || v != 120 {
		t.Fatalf("failed Configure mutated EnterMS = %d err=%v, want 120", v, err)
	}
	if v, err := presence.ExitMS(); err != nil || v != 60 {
		t.Fatalf("failed Configure mutated ExitMS = %d err=%v, want 60", v, err)
	}
	if v, err := presence.HideOnExit(); err != nil || v {
		t.Fatalf("failed Configure mutated HideOnExit = %v err=%v, want false", v, err)
	}
	requireOK(t, presence.Configure(100, 80, true), "Configure timed")

	var phases []wenyi.PresencePhase
	var enters []wenyi.PresencePhase
	var exits []wenyi.PresencePhase
	phaseSub, err := presence.OnPhaseChanged(func(phase wenyi.PresencePhase) {
		phases = append(phases, phase)
	})
	if err != nil {
		t.Fatalf("OnPhaseChanged: %v", err)
	}
	enterSub, err := presence.OnEnterCompleted(func(phase wenyi.PresencePhase) {
		enters = append(enters, phase)
	})
	if err != nil {
		t.Fatalf("OnEnterCompleted: %v", err)
	}
	exitSub, err := presence.OnExitCompleted(func(phase wenyi.PresencePhase) {
		exits = append(exits, phase)
	})
	if err != nil {
		t.Fatalf("OnExitCompleted: %v", err)
	}
	if _, err := presence.OnPhaseChanged(nil); err == nil {
		t.Fatal("OnPhaseChanged(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := presence.OnEnterCompleted(nil); err == nil {
		t.Fatal("OnEnterCompleted(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := presence.OnExitCompleted(nil); err == nil {
		t.Fatal("OnExitCompleted(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	// Timed exit advances only through deterministic App.Frame steps.
	requireOK(t, presence.Hide(), "timed Hide")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseExiting || state.ElapsedMS != 0 ||
		state.EnterMS != 100 || state.ExitMS != 80 || !state.HideOnExit ||
		len(phases) != 1 || phases[0] != wenyi.PresencePhaseExiting || len(exits) != 0 {
		t.Fatalf("exiting state=%+v phases=%v enters=%v exits=%v err=%v", state, phases, enters, exits, err)
	}
	if !button.Visible() {
		t.Fatal("exiting button became invisible before exit duration elapsed")
	}
	requireOK(t, app.Frame(0.04), "Frame exit progress")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseExiting || math.Abs(state.ElapsedMS-40) > 0.01 {
		t.Fatalf("mid-exit state=%+v err=%v, want exiting 40ms", state, err)
	}
	if len(phases) != 1 || len(exits) != 0 {
		t.Fatalf("mid-exit emitted events phases=%v exits=%v", phases, exits)
	}
	requireOK(t, app.Frame(0.06), "Frame exit completion")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseHidden || math.Abs(state.ElapsedMS-80) > 0.01 {
		t.Fatalf("hidden state=%+v err=%v, want hidden 80ms", state, err)
	}
	if len(phases) != 2 || phases[1] != wenyi.PresencePhaseHidden ||
		len(exits) != 1 || exits[0] != wenyi.PresencePhaseHidden || len(enters) != 0 {
		t.Fatalf("exit events phases=%v enters=%v exits=%v", phases, enters, exits)
	}
	if button.Visible() {
		t.Fatal("hidden presence node is still visible")
	}

	// Timed enter completes with Visible phase/events.
	requireOK(t, presence.Show(), "timed Show")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseEntering || state.ElapsedMS != 0 {
		t.Fatalf("entering state=%+v err=%v", state, err)
	}
	if len(phases) != 3 || phases[2] != wenyi.PresencePhaseEntering || len(enters) != 0 {
		t.Fatalf("entering events phases=%v enters=%v", phases, enters)
	}
	if !button.Visible() {
		t.Fatal("entering button is not visible")
	}
	requireOK(t, app.Frame(0.04), "Frame enter progress")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseEntering || math.Abs(state.ElapsedMS-40) > 0.01 {
		t.Fatalf("mid-enter state=%+v err=%v, want entering 40ms", state, err)
	}
	requireOK(t, app.Frame(0.07), "Frame enter completion")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseVisible || math.Abs(state.ElapsedMS-100) > 0.01 {
		t.Fatalf("visible state=%+v err=%v, want visible 100ms", state, err)
	}
	if len(phases) != 4 || phases[3] != wenyi.PresencePhaseVisible ||
		len(enters) != 1 || enters[0] != wenyi.PresencePhaseVisible {
		t.Fatalf("enter completion events phases=%v enters=%v exits=%v", phases, enters, exits)
	}
	requireOK(t, presence.Show(), "idempotent Show")
	if len(phases) != 4 || len(enters) != 1 || len(exits) != 1 {
		t.Fatalf("idempotent Show emitted events phases=%v enters=%v exits=%v", phases, enters, exits)
	}

	// Immediate exit (duration 0) completes synchronously.
	requireOK(t, presence.SetExitMS(0), "SetExitMS(0)")
	requireOK(t, presence.Hide(), "immediate Hide")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseHidden || state.ElapsedMS != 0 {
		t.Fatalf("immediate hidden state=%+v err=%v", state, err)
	}
	if len(phases) != 5 || phases[4] != wenyi.PresencePhaseHidden ||
		len(exits) != 2 || exits[1] != wenyi.PresencePhaseHidden {
		t.Fatalf("immediate hide events phases=%v exits=%v", phases, exits)
	}

	// hide-on-exit=false keeps node visibility while phase transitions to
	// hidden after the configured exit duration.
	requireOK(t, presence.Configure(0, 50, false), "Configure hide-on-exit false")
	requireOK(t, presence.Show(), "immediate Show with enter 0")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseVisible || !button.Visible() ||
		state.HideOnExit {
		t.Fatalf("visible state after configure false = %+v visible=%v err=%v", state, button.Visible(), err)
	}
	phasesBeforeHide := len(phases)
	entersBeforeHide := len(enters)
	requireOK(t, presence.Hide(), "Hide hide-on-exit false")
	requireOK(t, app.Frame(0.06), "Frame hide-on-exit false completion")
	state, err = presence.PresenceState()
	if err != nil || state.Phase != wenyi.PresencePhaseHidden || state.ElapsedMS < 50 ||
		state.HideOnExit {
		t.Fatalf("hidden state with hide-on-exit false = %+v err=%v", state, err)
	}
	if !button.Visible() {
		t.Fatal("HideOnExit=false hid the element visibility")
	}
	if len(phases) != phasesBeforeHide+2 || phases[len(phases)-2] != wenyi.PresencePhaseExiting ||
		phases[len(phases)-1] != wenyi.PresencePhaseHidden {
		t.Fatalf("hide-on-exit false phases = %v", phases)
	}
	if len(enters) != entersBeforeHide {
		t.Fatalf("hide-on-exit false hide emitted enter events = %v, want count %d", enters, entersBeforeHide)
	}

	// Caller-managed subscriptions close idempotently and stop events.
	for i, sub := range []*wenyi.Subscription{phaseSub, enterSub, exitSub} {
		if sub == nil || !sub.Active() {
			t.Fatalf("presence subscription %d not active", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("presence subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("presence subscription %d still active after Close", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("presence subscription %d second Close: %v", i, err)
		}
	}
	phaseCount, enterCount, exitCount := len(phases), len(enters), len(exits)
	requireOK(t, presence.Configure(0, 0, true), "post-close Configure")
	requireOK(t, presence.Show(), "post-close Show")
	requireOK(t, presence.Hide(), "post-close Hide")
	if len(phases) != phaseCount || len(enters) != enterCount || len(exits) != exitCount {
		t.Fatalf("closed presence subscriptions fired: phases %d->%d enters %d->%d exits %d->%d",
			phaseCount, len(phases), enterCount, len(enters), exitCount, len(exits))
	}

	// Closed window/stale wrapper errors remain structured.
	requireOK(t, window.Close(), "window Close")
	if _, err := presence.PresenceState(); err == nil {
		t.Fatal("PresenceState after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, presence.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, presence.Configure(10, 10, true), wenyi.StatusInvalidHandle)
	if _, err := presence.OnPhaseChanged(func(wenyi.PresencePhase) {}); err == nil {
		t.Fatal("OnPhaseChanged after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
