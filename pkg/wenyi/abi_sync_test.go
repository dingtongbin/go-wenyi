// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestPerSideBorderColorsRenderingAndFallback(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	fill := RGB(14, 165, 233)
	fallback := RGB(255, 255, 255)
	top := RGB(255, 0, 0)
	right := RGB(0, 255, 0)
	bottom := RGB(255, 255, 0)
	left := RGB(0, 255, 255)

	box := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(8).Top(8).Width(64).Height(48))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	perSide := NewStyle().
		Position(PositionAbsolute).Left(8).Top(8).Width(64).Height(48).
		Background(fill).
		BorderWidth(8).
		BorderColor(fallback).
		BorderColorTop(top).
		BorderColorRight(right).
		BorderColorBottom(bottom).
		BorderColorLeft(left)
	if err := box.SetStyle(perSide); err != nil {
		t.Fatalf("SetStyle with per-side border colors: %v", err)
	}

	fallbackBox := NewContainer(root, NewStyle().
		Position(PositionAbsolute).Left(8).Top(72).Width(64).Height(32).
		Background(fill).
		BorderWidth(4).
		BorderColor(fallback).
		BorderColorTop(RGBA(0, 0, 0, 0)).
		BorderColorBottom(bottom))
	if fallbackBox.Err() != nil {
		t.Fatalf("NewContainer fallback: %v", fallbackBox.Err())
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	boxRect, err := box.Layout()
	if err != nil {
		t.Fatalf("box.Layout: %v", err)
	}
	fallbackRect, err := fallbackBox.Layout()
	if err != nil {
		t.Fatalf("fallbackBox.Layout: %v", err)
	}
	computed, err := box.ComputedStyle()
	if err != nil {
		t.Fatalf("box.ComputedStyle: %v", err)
	}
	if computed.BorderColor != fallback || computed.BorderColors != [4]Color{top, right, bottom, left} {
		t.Fatalf("computed border colors = %v / %v", computed.BorderColor, computed.BorderColors)
	}

	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer img.Close()
	pixels, width, height, stride := img.Data()
	if width != 800 || height != 600 || len(pixels) != stride*height {
		t.Fatalf("capture = %dx%d len %d stride %d", width, height, len(pixels), stride)
	}
	pixel := func(rect Rect, dx, dy int) Color {
		return capturedRGBAAt(pixels, stride, int(rect.X)+dx, int(rect.Y)+dy)
	}
	checks := []struct {
		name string
		got  Color
		want Color
	}{
		{"top", pixel(boxRect, 32, 4), top},
		{"right", pixel(boxRect, 60, 24), right},
		{"bottom", pixel(boxRect, 32, 44), bottom},
		{"left", pixel(boxRect, 4, 24), left},
		{"interior", pixel(boxRect, 32, 24), fill},
		{"fallback top alpha 0", pixel(fallbackRect, 32, 2), fallback},
		{"fallback right", pixel(fallbackRect, 62, 16), fallback},
		{"fallback bottom override", pixel(fallbackRect, 32, 30), bottom},
		{"fallback left", pixel(fallbackRect, 2, 16), fallback},
		{"fallback interior", pixel(fallbackRect, 32, 16), fill},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Fatalf("%s pixel = %v, want %v", check.name, check.got, check.want)
		}
	}
}

func TestFocusVisibleEventFlag(t *testing.T) {
	if EventIndeterminateChanged != 0x011A || cabi.EventIndeterminateChanged != 0x011A {
		t.Fatalf("EventIndeterminateChanged = %#x, want 0x011A", EventIndeterminateChanged)
	}
	if EventFlagFocusVisible != 1<<3 || cabi.ComponentEventFlagFocusVisible != 1<<3 {
		t.Fatalf("EventFlagFocusVisible = %#x, want 1<<3", EventFlagFocusVisible)
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	first := NewButton(root, "First", NewStyle().Width(160).Height(40), TextStyle{})
	second := NewButton(root, "Second", NewStyle().Width(160).Height(40), TextStyle{})
	if first.Err() != nil || second.Err() != nil {
		t.Fatalf("buttons: first=%v second=%v", first.Err(), second.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	type focusRecord struct {
		value   bool
		flags   uint32
		visible bool
		id      uint32
	}
	var firstEvents, secondEvents []focusRecord
	firstSub, err := first.Subscribe(EventClassMask(EventClassFocus), EventFocusChanged, func(ev Event) {
		firstEvents = append(firstEvents, focusRecord{ev.Bool, ev.Flags, ev.FocusVisible(), ev.ID})
	})
	if err != nil {
		t.Fatalf("first focus subscribe: %v", err)
	}
	defer firstSub.Close()
	secondSub, err := second.Subscribe(EventClassMask(EventClassFocus), EventFocusChanged, func(ev Event) {
		secondEvents = append(secondEvents, focusRecord{ev.Bool, ev.Flags, ev.FocusVisible(), ev.ID})
	})
	if err != nil {
		t.Fatalf("second focus subscribe: %v", err)
	}
	defer secondSub.Close()

	// Programmatic focus reports focus-visible.
	if err := first.Focus(); err != nil {
		t.Fatalf("first.Focus: %v", err)
	}
	if len(firstEvents) != 1 || !firstEvents[0].value || !firstEvents[0].visible ||
		firstEvents[0].flags&EventFlagFocusVisible == 0 || firstEvents[0].id != EventFocusChanged {
		t.Fatalf("programmatic focus events = %+v", firstEvents)
	}

	// Pointer focus on a non-text control reports focus without the flag.
	rect, err := second.Layout()
	if err != nil {
		t.Fatalf("second.Layout: %v", err)
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
	for _, step := range []struct {
		kind   int32
		button uint32
	}{
		{PointerMove, 0},
		{PointerDown, 1},
		{PointerUp, 1},
	} {
		if err := window.InjectPointer(step.kind, cx, cy, step.button); err != nil {
			t.Fatalf("InjectPointer(%d): %v", step.kind, err)
		}
	}
	if len(secondEvents) != 1 || !secondEvents[0].value || secondEvents[0].visible ||
		secondEvents[0].flags&EventFlagFocusVisible != 0 {
		t.Fatalf("pointer focus events = %+v", secondEvents)
	}
	if len(firstEvents) != 2 || firstEvents[1].value || firstEvents[1].visible ||
		firstEvents[1].flags&EventFlagFocusVisible != 0 {
		t.Fatalf("pointer focus-out events = %+v", firstEvents)
	}

	// Programmatic focus on the pointer-focused node reports the modality
	// change with both the true payload and the focus-visible flag.
	if err := second.Focus(); err != nil {
		t.Fatalf("second.Focus: %v", err)
	}
	if len(secondEvents) != 2 || !secondEvents[1].value || !secondEvents[1].visible ||
		secondEvents[1].flags&EventFlagFocusVisible == 0 {
		t.Fatalf("modality change events = %+v", secondEvents)
	}

	// Keyboard Tab traversal moves focus with the focus-visible flag set.
	if err := window.InjectKey(KeyDown, KeyTab, 0); err != nil {
		t.Fatalf("InjectKey Tab: %v", err)
	}
	if len(firstEvents) != 3 || !firstEvents[2].value || !firstEvents[2].visible ||
		firstEvents[2].flags&EventFlagFocusVisible == 0 {
		t.Fatalf("Tab focus-in events = %+v", firstEvents)
	}
	if len(secondEvents) != 3 || secondEvents[2].value || secondEvents[2].visible ||
		secondEvents[2].flags&EventFlagFocusVisible != 0 {
		t.Fatalf("Tab focus-out events = %+v", secondEvents)
	}
}

func TestIndeterminateChangedEvent(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	checkbox := NewCheckbox(root, "Mixed", false, NewStyle().Width(160).Height(28), TextStyle{})
	if checkbox.Err() != nil {
		t.Fatalf("NewCheckbox: %v", checkbox.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if checkbox.Indeterminate() {
		t.Fatal("new Checkbox is indeterminate")
	}
	if _, err := checkbox.OnIndeterminateChange(nil); err == nil {
		t.Fatal("nil OnIndeterminateChange callback should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	var changes []bool
	sub, err := checkbox.OnIndeterminateChange(func(v bool) { changes = append(changes, v) })
	if err != nil {
		t.Fatalf("OnIndeterminateChange: %v", err)
	}
	defer sub.Close()
	var raw []Event
	rawSub, err := checkbox.Subscribe(EventClassMask(EventClassValue), EventIndeterminateChanged, func(ev Event) {
		raw = append(raw, ev)
	})
	if err != nil {
		t.Fatalf("Subscribe indeterminate: %v", err)
	}
	defer rawSub.Close()

	if err := checkbox.SetIndeterminate(true); err != nil {
		t.Fatalf("SetIndeterminate(true): %v", err)
	}
	if len(changes) != 1 || !changes[0] {
		t.Fatalf("indeterminate changes = %v, want [true]", changes)
	}
	if len(raw) != 1 || raw[0].ID != EventIndeterminateChanged || raw[0].Class != EventClassValue ||
		raw[0].PayloadKind != cabi.ValueBool || !raw[0].Bool {
		t.Fatalf("raw indeterminate event = %+v", raw)
	}
	if a11y, err := checkbox.A11y(); err != nil || a11y.ValueNow != 0.5 {
		t.Fatalf("indeterminate checkbox A11y = %+v err=%v, want ValueNow 0.5", a11y, err)
	}

	// Repeating the same value emits nothing.
	if err := checkbox.SetIndeterminate(true); err != nil {
		t.Fatalf("SetIndeterminate(true) repeat: %v", err)
	}
	if len(changes) != 1 || len(raw) != 1 {
		t.Fatalf("repeated indeterminate emitted changes=%v raw=%d", changes, len(raw))
	}

	if err := checkbox.SetIndeterminate(false); err != nil {
		t.Fatalf("SetIndeterminate(false): %v", err)
	}
	if len(changes) != 2 || changes[1] || len(raw) != 2 || raw[1].Bool {
		t.Fatalf("cleared indeterminate changes=%v raw=%+v", changes, raw)
	}
	if a11y, err := checkbox.A11y(); err != nil || a11y.ValueNow != 0 {
		t.Fatalf("cleared checkbox A11y = %+v err=%v, want ValueNow 0", a11y, err)
	}
	if err := checkbox.SetIndeterminate(false); err != nil {
		t.Fatalf("SetIndeterminate(false) repeat: %v", err)
	}
	if len(changes) != 2 || len(raw) != 2 {
		t.Fatalf("repeated clear emitted changes=%v raw=%d", changes, len(raw))
	}

	// ProgressBar shares the same indeterminate-changed event.
	bar := NewProgressBar(root, 0.25, false, NewStyle().Width(160).Height(12))
	if bar.Err() != nil {
		t.Fatalf("NewProgressBar: %v", bar.Err())
	}
	var barChanges []bool
	barSub, err := bar.OnIndeterminateChange(func(v bool) { barChanges = append(barChanges, v) })
	if err != nil {
		t.Fatalf("ProgressBar OnIndeterminateChange: %v", err)
	}
	defer barSub.Close()
	if err := bar.SetIndeterminate(true); err != nil {
		t.Fatalf("ProgressBar SetIndeterminate(true): %v", err)
	}
	if err := bar.SetIndeterminate(true); err != nil {
		t.Fatalf("ProgressBar SetIndeterminate(true) repeat: %v", err)
	}
	if err := bar.SetIndeterminate(false); err != nil {
		t.Fatalf("ProgressBar SetIndeterminate(false): %v", err)
	}
	if len(barChanges) != 2 || !barChanges[0] || barChanges[1] {
		t.Fatalf("ProgressBar indeterminate changes = %v, want [true false]", barChanges)
	}
}
