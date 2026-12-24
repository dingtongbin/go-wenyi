// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestTriggerAttachDetachStateAndEvents(t *testing.T) {
	_, window, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Toggle", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(20).Top(20).Width(120).Height(32), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("anchor NewButtonE: %v", err)
	}
	secondTrigger, err := wenyi.NewButtonE(root, "Second", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(160).Top(20).Width(120).Height(32), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("second trigger NewButtonE: %v", err)
	}
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	content := wenyi.NewContainer(popup, wenyi.NewStyle().Width(90).Height(32))
	if content.Err() != nil {
		t.Fatalf("popup content: %v", content.Err())
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}

	if _, err := NewTrigger(nil, anchor); err == nil {
		t.Fatal("NewTrigger(nil overlay) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewTrigger(overlay, nil); err == nil {
		t.Fatal("NewTrigger(nil trigger) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewTrigger(overlay, popup); err == nil {
		t.Fatal("NewTrigger(self overlay) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	var nilTrigger *Trigger
	requireStatus(t, nilTrigger.Attach(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilTrigger.Detach(), wenyi.StatusInvalidHandle)
	if _, err := nilTrigger.Handle(); err == nil {
		t.Fatal("nil Trigger.Handle should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := nilTrigger.State(); err == nil {
		t.Fatal("nil Trigger.State should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	trigger, err := NewTrigger(overlay, anchor)
	if err != nil {
		t.Fatalf("NewTrigger: %v", err)
	}
	if trigger.Overlay() != overlay || trigger.Element() != anchor {
		t.Fatal("Trigger pair accessors do not return the paired wrappers")
	}
	// Construction only pairs; it does not mutate native attachment.
	if h, err := trigger.Handle(); err != nil || h != 0 {
		t.Fatalf("initial Trigger.Handle = %#x err=%v, want 0", h, err)
	}
	if attached, err := trigger.Attached(); err != nil || attached {
		t.Fatalf("initial Attached = %v err=%v, want false", attached, err)
	}
	initial, err := trigger.State()
	if err != nil {
		t.Fatalf("initial Trigger.State: %v", err)
	}
	if initial.OverlayHandle != popup.Handle() || initial.OverlayOpen ||
		initial.OverlayFlags&wenyi.OverlayLayerFlagOpen != 0 ||
		initial.TriggerHandle != 0 || initial.Attached || !initial.TriggerLive ||
		initial.TriggerHasPopup || initial.TriggerExpanded || initial.TriggerControls != 0 {
		t.Fatalf("initial Trigger.State = %+v", initial)
	}

	var events []uint64
	sub, err := trigger.OnTriggerChanged(func(handle uint64) { events = append(events, handle) })
	if err != nil {
		t.Fatalf("OnTriggerChanged: %v", err)
	}
	if _, err := trigger.OnTriggerChanged(nil); err == nil {
		t.Fatal("OnTriggerChanged(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	requireOK(t, window.Commit(true), "initial Commit")
	requireOK(t, trigger.Attach(), "Attach")
	requireOK(t, window.Commit(true), "Commit attached")
	if h, err := trigger.Handle(); err != nil || h != anchor.Handle() {
		t.Fatalf("Trigger.Handle after Attach = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
	if attached, err := trigger.Attached(); err != nil || !attached {
		t.Fatalf("Attached after Attach = %v err=%v, want true", attached, err)
	}
	if len(events) != 1 || events[0] != anchor.Handle() {
		t.Fatalf("trigger changed events after Attach = %#x, want [%#x]", events, anchor.Handle())
	}
	attachedState, err := trigger.State()
	if err != nil {
		t.Fatalf("attached Trigger.State: %v", err)
	}
	if attachedState.TriggerHandle != anchor.Handle() || !attachedState.Attached ||
		!attachedState.TriggerLive || !attachedState.TriggerHasPopup ||
		attachedState.TriggerExpanded || attachedState.TriggerControls != popup.Handle() {
		t.Fatalf("attached Trigger.State = %+v", attachedState)
	}
	if anchorA11y, err := anchor.A11y(); err != nil ||
		!anchorA11y.HasFlag(wenyi.A11yFlagHasPopup) || anchorA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("attached anchor a11y = %+v err=%v", anchorA11y, err)
	}
	if relations, err := anchor.A11yRelations(); err != nil || relations.Controls != popup.Handle() {
		t.Fatalf("attached anchor relations = %+v err=%v, want controls=%#x", relations, err, popup.Handle())
	}

	// Real pointer activation toggles the overlay through the native trigger
	// mechanism; no Go click registry or focus logic participates.
	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	clickAt(t, window, anchorRect.X+anchorRect.W/2, anchorRect.Y+anchorRect.H/2)
	if open, err := overlay.OpenState(); err != nil || !open {
		t.Fatalf("trigger first click OpenState = %v err=%v, want true", open, err)
	}
	requireOK(t, window.Commit(true), "Commit trigger opened")
	openedState, err := trigger.State()
	if err != nil {
		t.Fatalf("opened Trigger.State: %v", err)
	}
	if !openedState.OverlayOpen || openedState.OverlayFlags&wenyi.OverlayLayerFlagOpen == 0 ||
		!openedState.TriggerHasPopup || !openedState.TriggerExpanded ||
		openedState.TriggerControls != popup.Handle() {
		t.Fatalf("opened Trigger.State = %+v", openedState)
	}

	clickAt(t, window, anchorRect.X+anchorRect.W/2, anchorRect.Y+anchorRect.H/2)
	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("trigger second click OpenState = %v err=%v, want false", open, err)
	}
	requireOK(t, window.Commit(true), "Commit trigger closed")
	if reason, err := overlay.LastDismissReason(); err != nil ||
		reason != wenyi.OverlayDismissReasonTriggerToggle {
		t.Fatalf("trigger toggle dismiss reason = %v err=%v, want trigger-toggle", reason, err)
	}
	closedState, err := trigger.State()
	if err != nil {
		t.Fatalf("closed Trigger.State: %v", err)
	}
	if closedState.OverlayOpen || closedState.TriggerExpanded ||
		!closedState.TriggerHasPopup || !closedState.Attached ||
		closedState.TriggerControls != popup.Handle() {
		t.Fatalf("closed Trigger.State = %+v", closedState)
	}

	// Last attach wins natively; replacing the trigger clears the old trigger's
	// accessibility relations and records the new native handle.
	second, err := NewTrigger(overlay, secondTrigger)
	if err != nil {
		t.Fatalf("second NewTrigger: %v", err)
	}
	requireOK(t, second.Attach(), "second Attach")
	requireOK(t, window.Commit(true), "Commit second trigger")
	if len(events) != 2 || events[1] != secondTrigger.Handle() {
		t.Fatalf("events after replacing trigger = %#x, want second %#x", events, secondTrigger.Handle())
	}
	if attached, err := trigger.Attached(); err != nil || attached {
		t.Fatalf("old Trigger.Attached = %v err=%v, want false", attached, err)
	}
	if attached, err := second.Attached(); err != nil || !attached {
		t.Fatalf("second Trigger.Attached = %v err=%v, want true", attached, err)
	}
	if a11y, err := anchor.A11y(); err != nil || a11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("replaced old trigger a11y = %+v err=%v, want no popup flag", a11y, err)
	}
	if relations, err := anchor.A11yRelations(); err != nil || relations.Controls != 0 {
		t.Fatalf("replaced old trigger relations = %+v err=%v, want controls 0", relations, err)
	}
	if a11y, err := secondTrigger.A11y(); err != nil || !a11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("new trigger a11y = %+v err=%v, want has-popup", a11y, err)
	}
	if relations, err := secondTrigger.A11yRelations(); err != nil || relations.Controls != popup.Handle() {
		t.Fatalf("new trigger relations = %+v err=%v, want controls=%#x", relations, err, popup.Handle())
	}

	requireOK(t, second.Detach(), "second Detach")
	requireOK(t, window.Commit(true), "Commit detached")
	if h, err := second.Handle(); err != nil || h != 0 {
		t.Fatalf("Handle after Detach = %#x err=%v, want 0", h, err)
	}
	if len(events) != 3 || events[2] != 0 {
		t.Fatalf("events after Detach = %#x, want final 0", events)
	}
	// Detach is natively idempotent and emits no duplicate zero event.
	requireOK(t, second.Detach(), "second Detach again")
	if len(events) != 3 {
		t.Fatalf("idempotent Detach emitted events: %#x", events)
	}

	// Destroying an attached trigger natively unbinds it and reports handle 0.
	requireOK(t, second.Attach(), "second re-Attach")
	if len(events) != 4 || events[3] != secondTrigger.Handle() {
		t.Fatalf("events after re-Attach = %#x", events)
	}
	requireOK(t, secondTrigger.Destroy(), "destroy attached trigger")
	requireOK(t, window.Commit(true), "Commit destroyed trigger")
	if len(events) != 5 || events[4] != 0 {
		t.Fatalf("events after trigger destroy = %#x, want final 0", events)
	}
	staleState, err := second.State()
	if err != nil {
		t.Fatalf("stale Trigger.State: %v", err)
	}
	if staleState.TriggerLive || staleState.Attached || staleState.TriggerHandle != 0 ||
		staleState.OverlayHandle != popup.Handle() || staleState.TriggerHasPopup {
		t.Fatalf("stale Trigger.State = %+v", staleState)
	}
	requireStatus(t, second.Attach(), wenyi.StatusInvalidHandle)
	requireOK(t, second.Detach(), "Detach with stale paired trigger")

	// Subscription cleanup is deterministic and idempotent.
	if err := sub.Close(); err != nil {
		t.Fatalf("subscription Close: %v", err)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("subscription second Close: %v", err)
	}
	requireOK(t, second.Detach(), "post-close Detach")
	requireOK(t, overlay.Show(), "post-close Show")
	requireOK(t, overlay.Hide(), "post-close Hide")
	if len(events) != 5 {
		t.Fatalf("closed trigger subscription still fired: %#x", events)
	}
}

func TestTriggerRejectsCrossWindowSameAppTargets(t *testing.T) {
	app, _, root1 := newTestWindow(t)
	popup, err := wenyi.NewPopupE(root1, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}
	anchor, err := wenyi.NewButtonE(root1, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(10).Top(10).Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("anchor button: %v", err)
	}

	window2, err := app.NewWindow(wenyi.WindowOptions{Title: "second", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = window2.Close() })
	root2 := window2.Root()
	if root1.Handle() != root2.Handle() {
		t.Fatalf("headless root handles = %#x/%#x, want colliding handles", root1.Handle(), root2.Handle())
	}
	cross, err := wenyi.NewButtonE(root2, "Cross", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross button: %v", err)
	}
	if wrapped, err := root1.Wrap(cross.Handle()); err != nil || wrapped == nil ||
		wrapped.Handle() != cross.Handle() {
		t.Fatalf("root1.Wrap(cross handle) = %v err=%v, expected live handle collision resolution", wrapped, err)
	}

	for _, target := range []*wenyi.Element{root2, cross} {
		if _, err := NewTrigger(overlay, target); err == nil {
			t.Fatal("NewTrigger accepted cross-window same-App trigger")
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
		requireStatus(t, overlay.AttachTrigger(target), wenyi.StatusInvalidHandle)
		requireStatus(t, overlay.SetAnchor(target), wenyi.StatusInvalidHandle)
	}
	if h, err := overlay.TriggerHandle(); err != nil || h != 0 {
		t.Fatalf("rejected cross-window AttachTrigger mutated handle: %#x err=%v", h, err)
	}

	foreignApp := newTestApp(t)
	foreignWindow, err := foreignApp.NewWindow(wenyi.WindowOptions{Title: "foreign", Show: false})
	if err != nil {
		t.Fatalf("foreign window: %v", err)
	}
	t.Cleanup(func() { _ = foreignWindow.Close() })
	foreign, err := wenyi.NewButtonE(foreignWindow.Root(), "Foreign", wenyi.NewStyle().Width(40).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("foreign button: %v", err)
	}
	if _, err := NewTrigger(overlay, foreign); err == nil {
		t.Fatal("NewTrigger accepted foreign-App trigger")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	// Valid same-scene target continues to work.
	valid, err := NewTrigger(overlay, anchor)
	if err != nil {
		t.Fatalf("valid NewTrigger: %v", err)
	}
	requireOK(t, valid.Attach(), "valid Attach")
	if h, err := valid.Handle(); err != nil || h != anchor.Handle() {
		t.Fatalf("valid Trigger.Handle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
}

func TestTriggerRejectsNativeSecondWindowScene(t *testing.T) {
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:    320,
		Height:   200,
		Headless: false,
		Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("native NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	window1, err := app.NewWindow(wenyi.WindowOptions{Title: "scene-1", Width: 320, Height: 200, Show: false})
	if err != nil {
		t.Fatalf("native window 1: %v", err)
	}
	t.Cleanup(func() { _ = window1.Close() })
	window2, err := app.NewWindow(wenyi.WindowOptions{Title: "scene-2", Width: 320, Height: 200, Show: false})
	if err != nil {
		t.Fatalf("native window 2: %v", err)
	}
	t.Cleanup(func() { _ = window2.Close() })
	root1 := window1.Root()
	root2 := window2.Root()

	popup, err := wenyi.NewPopupE(root1, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("native popup: %v", err)
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("native NewOverlay: %v", err)
	}
	cross, err := wenyi.NewButtonE(root2, "Second window", wenyi.NewStyle().Width(80).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("native cross trigger: %v", err)
	}
	if wrapped, err := root1.Wrap(cross.Handle()); err != nil || wrapped == nil {
		t.Fatalf("root1.Wrap(native cross handle) = %v err=%v, want live native store resolution", wrapped, err)
	}
	if _, err := NewTrigger(overlay, cross); err == nil {
		t.Fatal("NewTrigger accepted trigger from native second scene")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, overlay.SetAnchor(cross), wenyi.StatusInvalidHandle)
	requireStatus(t, overlay.AttachTrigger(cross), wenyi.StatusInvalidHandle)

	sameScene, err := wenyi.NewButtonE(root1, "Same scene", wenyi.NewStyle().Width(80).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("same-scene trigger: %v", err)
	}
	trigger, err := NewTrigger(overlay, sameScene)
	if err != nil {
		t.Fatalf("same-scene NewTrigger: %v", err)
	}
	requireOK(t, trigger.Attach(), "same-scene Attach")
	if h, err := trigger.Handle(); err != nil || h != sameScene.Handle() {
		t.Fatalf("same-scene Trigger.Handle = %#x err=%v, want %#x", h, err, sameScene.Handle())
	}
}
