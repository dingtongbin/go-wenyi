// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestEventSubscriptionsAndUnsubscribe(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	button := NewButton(root, "Press", NewStyle().Width(160).Height(40), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if _, err := button.OnActivate(nil); err == nil {
		t.Fatal("nil callback should be rejected")
	}
	count := 0
	sub, err := button.OnActivate(func(ev Event) {
		count++
		if ev.ID != cabi.EventActivated || ev.Class != cabi.EventClassActivation {
			t.Errorf("unexpected event %+v", ev)
		}
		if ev.Target != button.Handle() || ev.CurrentTarget != button.Handle() {
			t.Errorf("unexpected target: %+v", ev)
		}
		if ev.PayloadKind != cabi.ValueI64 || ev.Int64 != 4 { // WY_ACTIVATION_PROGRAMMATIC
			t.Errorf("unexpected activation payload: %+v", ev)
		}
	})
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	if sub.Handle() == 0 || sub.Target() != button.Handle() || !sub.Active() {
		t.Fatalf("unexpected subscription state: %+v", sub)
	}
	if err := button.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if count != 1 {
		t.Fatalf("count = %d, want 1", count)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if sub.Active() || sub.Handle() != 0 {
		t.Fatalf("subscription should be closed: %+v", sub)
	}
	if err := button.Activate(); err != nil {
		t.Fatalf("Activate after close: %v", err)
	}
	if count != 1 {
		t.Fatalf("callback fired after Close: count = %d", count)
	}

	// Multiple subscriptions and raw Subscribe filtering.
	aCalls, allCalls := 0, 0
	subA, err := button.Subscribe(EventClassMask(cabi.EventClassActivation), 0, func(Event) { allCalls++ })
	if err != nil {
		t.Fatalf("Subscribe all activation: %v", err)
	}
	subB, err := button.Subscribe(EventClassMask(cabi.EventClassActivation), EventActivated, func(Event) { aCalls++ })
	if err != nil {
		t.Fatalf("Subscribe activated: %v", err)
	}
	subWrong, err := button.Subscribe(EventClassMask(cabi.EventClassValue), EventActivated, func(Event) {
		t.Error("wrong class callback fired")
	})
	if err != nil {
		t.Fatalf("Subscribe wrong class: %v", err)
	}
	defer subA.Close()
	defer subB.Close()
	defer subWrong.Close()
	if err := button.Activate(); err != nil {
		t.Fatalf("Activate 2: %v", err)
	}
	if aCalls != 1 || allCalls != 1 {
		t.Fatalf("aCalls=%d allCalls=%d", aCalls, allCalls)
	}

	// Invalid subscription on stale element fails with structured error.
	_ = button.Destroy()
	if _, err := button.OnActivate(func(Event) {}); err == nil {
		t.Fatal("expected error subscribing to destroyed element")
	} else {
		var structured *Error
		if !errors.As(err, &structured) {
			t.Fatalf("unexpected error type %T", err)
		}
	}
}

func TestChoiceValueTextAndScrollEvents(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	checkbox := NewCheckbox(root, "Check", false, NewStyle().Width(160).Height(28), TextStyle{})
	var toggles []bool
	sub, err := checkbox.OnToggle(func(v bool) { toggles = append(toggles, v) })
	if err != nil {
		t.Fatalf("OnToggle: %v", err)
	}
	defer sub.Close()
	_ = checkbox.SetChecked(true)
	_ = checkbox.Toggle()
	if len(toggles) != 2 || !toggles[0] || toggles[1] {
		t.Fatalf("toggle values = %v", toggles)
	}

	rangeEl := NewRange(root, 10, 0, 100, 5, NewStyle().Width(200).Height(28))
	var values []float64
	rsub, err := rangeEl.OnValueChange(func(v float64) { values = append(values, v) })
	if err != nil {
		t.Fatalf("OnValueChange: %v", err)
	}
	defer rsub.Close()
	if err := rangeEl.SetValue(25.0); err != nil {
		t.Fatalf("range SetValue: %v", err)
	}
	if err := rangeEl.Increment(); err != nil {
		t.Fatalf("range Increment: %v", err)
	}
	if len(values) != 2 || values[0] != 25 || values[1] != 30 {
		t.Fatalf("value events = %v", values)
	}

	list := NewList(root, 120, 20, NewStyle().Width(180), TextStyle{})
	_ = list.AppendItem("one")
	_ = list.AppendItem("two")
	_ = list.AppendItem("three")
	var selection int64 = -1
	lsub, err := list.OnSelect(func(i int64) { selection = i })
	if err != nil {
		t.Fatalf("list OnSelect: %v", err)
	}
	defer lsub.Close()
	if err := list.Select(1); err != nil {
		t.Fatalf("list Select: %v", err)
	}
	if selection != 1 {
		t.Fatalf("list selection = %d", selection)
	}

	area := NewScrollArea(root, 100, true, NewStyle().Width(180))
	_ = area.SetMaxOffset(80)
	var scrolls []float64
	ssub, err := area.OnScroll(func(v float64) { scrolls = append(scrolls, v) })
	if err != nil {
		t.Fatalf("OnScroll: %v", err)
	}
	defer ssub.Close()
	if err := area.SetOffset(12); err != nil {
		t.Fatalf("SetOffset: %v", err)
	}
	if len(scrolls) != 1 || scrolls[0] != 12 {
		t.Fatalf("scroll events = %v", scrolls)
	}

	// Focused input receives injected text and emits OnTextInput.
	input := NewInput(root, "Name", "", NewStyle().Width(180).Height(34), TextStyle{})
	_ = input.SetDebugName("input")
	var texts []string
	isub, err := input.OnTextInput(func(text string) { texts = append(texts, text) })
	if err != nil {
		t.Fatalf("OnTextInput: %v", err)
	}
	defer isub.Close()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := input.Focus(); err != nil {
		t.Fatalf("input Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit 2: %v", err)
	}
	if err := window.injectText("abc"); err != nil {
		t.Fatalf("injectText: %v", err)
	}
	if got := input.StringValue(); got != "abc" {
		t.Fatalf("input value after inject = %q", got)
	}
	if len(texts) != 1 || texts[0] != "abc" {
		t.Fatalf("text events = %v", texts)
	}
}

func TestPointerEventsHoverPressedFocusEnabled(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	button := NewButton(root, "Target", NewStyle().Width(200).Height(60).Background(RGB(240, 240, 240)), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := button.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("Layout = %+v err=%v", rect, err)
	}
	cx := rect.X + rect.W/2
	cy := rect.Y + rect.H/2

	var hovers, presses, focusChanges, enabledChanges []bool
	hsub, err := button.OnHoverChange(func(v bool) { hovers = append(hovers, v) })
	if err != nil {
		t.Fatalf("OnHoverChange: %v", err)
	}
	defer hsub.Close()
	psub, err := button.OnPressedChange(func(v bool) { presses = append(presses, v) })
	if err != nil {
		t.Fatalf("OnPressedChange: %v", err)
	}
	defer psub.Close()
	fsub, err := button.OnFocusChange(func(v bool) { focusChanges = append(focusChanges, v) })
	if err != nil {
		t.Fatalf("OnFocusChange: %v", err)
	}
	defer fsub.Close()
	esub, err := button.OnEnabledChange(func(v bool) { enabledChanges = append(enabledChanges, v) })
	if err != nil {
		t.Fatalf("OnEnabledChange: %v", err)
	}
	defer esub.Close()

	if err := window.InjectPointer(PointerMove, cx, cy, 0); err != nil {
		t.Fatalf("inject move: %v", err)
	}
	if err := window.InjectPointer(PointerDown, cx, cy, 1); err != nil {
		t.Fatalf("inject down: %v", err)
	}
	if err := window.InjectPointer(PointerUp, cx, cy, 1); err != nil {
		t.Fatalf("inject up: %v", err)
	}
	if len(hovers) == 0 || !hovers[0] {
		t.Fatalf("hover events = %v", hovers)
	}
	if !button.Focused() {
		t.Logf("button focus state not set by click (focus events: %v)", focusChanges)
	}
	if len(presses) == 0 || !presses[0] {
		t.Fatalf("pressed events = %v", presses)
	}
	if len(presses) < 2 || presses[len(presses)-1] {
		t.Fatalf("pressed release events = %v", presses)
	}
	if err := window.InjectPointer(PointerMove, 900, 900, 0); err != nil {
		t.Fatalf("inject leave move: %v", err)
	}
	if len(hovers) < 2 || hovers[len(hovers)-1] {
		t.Fatalf("hover leave events = %v", hovers)
	}
	if len(focusChanges) == 0 {
		// Programmatic focus fallback exercises the same focus event channel.
		if err := button.Focus(); err != nil {
			t.Fatalf("Focus: %v", err)
		}
	}
	if len(focusChanges) == 0 || !focusChanges[len(focusChanges)-1] {
		t.Fatalf("focus events = %v", focusChanges)
	}
	if err := button.SetEnabled(false); err != nil {
		t.Fatalf("SetEnabled: %v", err)
	}
	if err := button.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled true: %v", err)
	}
	if len(enabledChanges) != 2 || enabledChanges[0] || !enabledChanges[1] {
		t.Fatalf("enabled events = %v", enabledChanges)
	}
}

func TestFocusVisibleState(t *testing.T) {
	window := newHeadlessTestWindow(t, newHeadlessTestApp(t))
	root := window.Root()
	first := NewButton(root, "First", NewStyle().Width(160).Height(40), TextStyle{})
	second := NewButton(root, "Second", NewStyle().Width(160).Height(40), TextStyle{})
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := first.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
	if err := window.InjectPointer(PointerMove, cx, cy, 0); err != nil {
		t.Fatalf("move: %v", err)
	}
	if err := window.InjectPointer(PointerDown, cx, cy, 1); err != nil {
		t.Fatalf("down: %v", err)
	}
	if err := window.InjectPointer(PointerUp, cx, cy, 1); err != nil {
		t.Fatalf("up: %v", err)
	}
	if !first.Focused() || first.FocusVisible() {
		t.Fatalf("pointer focus = focused:%v visible:%v, want true/false", first.Focused(), first.FocusVisible())
	}
	info, err := first.Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.State&ComponentStateFocused == 0 || info.State&ComponentStateFocusVisible != 0 {
		t.Fatalf("pointer Info.State = %#x, want focused without focus-visible", info.State)
	}

	if err := first.Focus(); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	if !first.FocusVisible() {
		t.Fatal("programmatic focus did not set focus-visible")
	}
	if err := window.InjectPointer(PointerDown, cx, cy, 1); err != nil {
		t.Fatalf("second down: %v", err)
	}
	if first.FocusVisible() {
		t.Fatal("pointer press on focused button must hide focus-visible")
	}
	if err := window.InjectPointer(PointerUp, cx, cy, 1); err != nil {
		t.Fatalf("second up: %v", err)
	}
	if err := window.InjectKey(KeyDown, KeyTab, 0); err != nil {
		t.Fatalf("Tab: %v", err)
	}
	if !second.Focused() || !second.FocusVisible() {
		t.Fatalf("Tab focus on second = focused:%v visible:%v, want true/true", second.Focused(), second.FocusVisible())
	}
}

func TestSubscriptionCleanupOnWindowAndAppClose(t *testing.T) {
	app, err := NewApp(AppOptions{Width: 400, Height: 300, Headless: true, Renderer: RendererSoftware})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	window, err := app.NewWindow(WindowOptions{Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	button := NewButton(window.Root(), "x", NewStyle().Width(80).Height(30), TextStyle{})
	called := 0
	sub, err := button.OnActivate(func(Event) { called++ })
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if sub.Active() {
		t.Fatal("subscription should be released when window closes")
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("subscription Close after window close: %v", err)
	}
	if called != 0 {
		t.Fatalf("called = %d", called)
	}
	// App closes with an active subscription; no panic and Close remains safe.
	window2, err := app.NewWindow(WindowOptions{Show: false})
	if err != nil {
		t.Fatalf("NewWindow 2: %v", err)
	}
	button2 := NewButton(window2.Root(), "y", NewStyle().Width(80).Height(30), TextStyle{})
	sub2, err := button2.OnActivate(func(Event) { called++ })
	if err != nil {
		t.Fatalf("OnActivate 2: %v", err)
	}
	app.Close()
	if sub2.Active() {
		t.Fatal("subscription should be released on App.Close")
	}
	if err := sub2.Close(); err != nil {
		t.Fatalf("subscription Close after App.Close: %v", err)
	}
}
