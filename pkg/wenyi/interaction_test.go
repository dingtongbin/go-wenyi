// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"testing"
)

func TestA11yActionConstants(t *testing.T) {
	if A11yActionFocus != 0 || A11yActionActivate != 1 || A11yActionIncrement != 2 ||
		A11yActionDecrement != 3 || A11yActionSetValue != 4 {
		t.Fatal("A11yAction constants do not mirror wy_a11y_action")
	}
}

func TestContextFocusTraversalAndA11yAction(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	first := NewButton(root, "First", NewStyle().Width(140).Height(32), TextStyle{})
	second := NewButton(root, "Second", NewStyle().Width(140).Height(32), TextStyle{})
	rangeEl := NewRange(root, 5, 0, 10, 1, NewStyle().Width(140).Height(28))
	if first.Err() != nil || second.Err() != nil || rangeEl.Err() != nil {
		t.Fatalf("construct elements: first=%v second=%v range=%v",
			first.Err(), second.Err(), rangeEl.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	activations := 0
	var activation Event
	sub, err := second.OnActivate(func(ev Event) {
		activations++
		activation = ev
	})
	if err != nil {
		t.Fatalf("second.OnActivate: %v", err)
	}
	defer sub.Close()

	runOffThread := func(call func() error) error {
		ch := make(chan error, 1)
		go func() { ch <- call() }()
		return <-ch
	}
	// Off-owner-thread calls fail before touching focus or activation state.
	requireErrorStatusOp(t, runOffThread(func() error { return app.FocusNext(1) }),
		StatusWrongThread, "App.FocusNext")
	requireErrorStatusOp(t, runOffThread(func() error {
		return app.A11yAction(second, A11yActionActivate, nil)
	}), StatusWrongThread, "App.A11yAction")
	if first.Focused() || second.Focused() || activations != 0 {
		t.Fatalf("wrong-thread calls changed state: focused=%v/%v activations=%d",
			first.Focused(), second.Focused(), activations)
	}

	// Context-wide focus traversal follows native a11y order and wraps both
	// directions.
	if err := app.FocusNext(1); err != nil {
		t.Fatalf("App.FocusNext(1): %v", err)
	}
	if !first.Focused() || second.Focused() {
		t.Fatalf("after first FocusNext: first=%v second=%v, want first focused",
			first.Focused(), second.Focused())
	}
	if err := app.FocusNext(1); err != nil {
		t.Fatalf("App.FocusNext(1) second: %v", err)
	}
	if !second.Focused() || first.Focused() {
		t.Fatalf("after second FocusNext: first=%v second=%v, want second focused",
			first.Focused(), second.Focused())
	}
	if err := app.FocusNext(-1); err != nil {
		t.Fatalf("App.FocusNext(-1): %v", err)
	}
	if !first.Focused() || second.Focused() {
		t.Fatalf("after FocusNext(-1): first=%v second=%v, want first focused",
			first.Focused(), second.Focused())
	}

	// Zero direction is rejected before native dispatch and leaves focus alone.
	requireErrorStatusOp(t, app.FocusNext(0), StatusInvalidArgument, "App.FocusNext")
	if !first.Focused() || second.Focused() {
		t.Fatalf("invalid direction changed focus: first=%v second=%v",
			first.Focused(), second.Focused())
	}

	// Accessibility focus action targets an explicit node.
	if err := app.A11yAction(second, A11yActionFocus, nil); err != nil {
		t.Fatalf("A11yAction focus: %v", err)
	}
	if !second.Focused() || first.Focused() {
		t.Fatalf("after A11yAction focus: first=%v second=%v, want second focused",
			first.Focused(), second.Focused())
	}

	// Activation dispatches synchronously with the accessibility source.
	if err := app.A11yAction(second, A11yActionActivate, nil); err != nil {
		t.Fatalf("A11yAction activate: %v", err)
	}
	if activations != 1 {
		t.Fatalf("activations = %d, want 1", activations)
	}
	if activation.ID != EventActivated {
		t.Fatalf("activation event ID = %#x, want EventActivated", activation.ID)
	}
	if activation.Int64 != 3 { // WY_ACTIVATION_A11Y
		t.Fatalf("activation source = %d, want WY_ACTIVATION_A11Y (3)", activation.Int64)
	}

	// Increment, decrement and set-value route to the native range actions;
	// value accepts nil for increment/decrement and numeric Go types for set.
	if err := app.A11yAction(rangeEl, A11yActionIncrement, nil); err != nil {
		t.Fatalf("A11yAction increment: %v", err)
	}
	if got := rangeEl.FloatValue(); got != 6 {
		t.Fatalf("range after increment = %v, want 6", got)
	}
	if err := app.A11yAction(rangeEl, A11yActionDecrement, nil); err != nil {
		t.Fatalf("A11yAction decrement: %v", err)
	}
	if got := rangeEl.FloatValue(); got != 5 {
		t.Fatalf("range after decrement = %v, want 5", got)
	}
	for _, tc := range []struct {
		value any
		want  float64
	}{
		{float64(7), 7},
		{float32(8.5), 8.5},
		{int(3), 3},
	} {
		if err := app.A11yAction(rangeEl, A11yActionSetValue, tc.value); err != nil {
			t.Fatalf("A11yAction set value %T(%v): %v", tc.value, tc.value, err)
		}
		if got := rangeEl.FloatValue(); got != tc.want {
			t.Fatalf("range after set %T(%v) = %v, want %v", tc.value, tc.value, got, tc.want)
		}
	}

	// Invalid actions and values return structured errors before native
	// dispatch and leave the range unchanged.
	before := rangeEl.FloatValue()
	requireErrorStatusOp(t, app.A11yAction(rangeEl, A11yAction(-1), 0),
		StatusInvalidArgument, "App.A11yAction")
	requireErrorStatusOp(t, app.A11yAction(rangeEl, A11yAction(5), 0),
		StatusInvalidArgument, "App.A11yAction")
	for _, bad := range []any{"7", true, math.NaN(), math.Inf(1), math.Inf(-1), math.MaxFloat64} {
		requireErrorStatusOp(t, app.A11yAction(rangeEl, A11yActionSetValue, bad),
			StatusInvalidArgument, "App.A11yAction")
	}
	if got := rangeEl.FloatValue(); got != before {
		t.Fatalf("invalid a11y actions changed range from %v to %v", before, got)
	}

	// Nil, stale and foreign-App node handles return structured errors.
	var nilElement *Element
	requireErrorStatusOp(t, app.A11yAction(nilElement, A11yActionActivate, nil),
		StatusInvalidHandle, "App.A11yAction")
	staleParent := NewContainer(root, NewStyle().Width(100).Height(40))
	staleChild := NewButton(staleParent, "Stale", NewStyle().Width(80).Height(28), TextStyle{})
	if staleParent.Err() != nil || staleChild.Err() != nil {
		t.Fatalf("build stale subtree: parent=%v child=%v", staleParent.Err(), staleChild.Err())
	}
	if err := staleParent.Destroy(); err != nil {
		t.Fatalf("Destroy stale parent: %v", err)
	}
	requireErrorStatusOp(t, app.A11yAction(staleChild, A11yActionActivate, nil),
		StatusInvalidHandle, "App.A11yAction")

	otherApp := newHeadlessTestApp(t)
	otherWindow := newHeadlessTestWindow(t, otherApp)
	foreign := NewButton(otherWindow.Root(), "Foreign", NewStyle().Width(80).Height(28), TextStyle{})
	if foreign.Err() != nil {
		t.Fatalf("foreign button: %v", foreign.Err())
	}
	requireErrorStatusOp(t, app.A11yAction(foreign, A11yActionActivate, nil),
		StatusInvalidHandle, "App.A11yAction")

	// Closed and nil Apps return invalid-handle errors for both methods.
	app.Close()
	requireErrorStatusOp(t, app.FocusNext(1), StatusInvalidHandle, "App.FocusNext")
	requireErrorStatusOp(t, app.A11yAction(second, A11yActionActivate, nil),
		StatusInvalidHandle, "App.A11yAction")
	var nilApp *App
	requireErrorStatusOp(t, nilApp.FocusNext(1), StatusInvalidHandle, "App.FocusNext")
	requireErrorStatusOp(t, nilApp.A11yAction(second, A11yActionActivate, nil),
		StatusInvalidHandle, "App.A11yAction")
}
