// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func runOffThread(call func() error) error {
	ch := make(chan error, 1)
	go func() { ch <- call() }()
	return <-ch
}

func TestControllersRejectOffOwnerThreadCalls(t *testing.T) {
	_, window, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(10).Top(10).Width(80).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("anchor: %v", err)
	}
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("popup: %v", err)
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}
	trigger, err := NewTrigger(overlay, anchor)
	if err != nil {
		t.Fatalf("NewTrigger: %v", err)
	}
	scope := wenyi.NewFocusScope(root, wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(10).Top(50).Width(200).Height(30))
	if scope.Err() != nil {
		t.Fatalf("focus scope: %v", scope.Err())
	}
	scopeItem, err := wenyi.NewButtonE(scope, "Item", wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("scope item: %v", err)
	}
	focus, err := NewFocus(scope)
	if err != nil {
		t.Fatalf("NewFocus: %v", err)
	}
	presenceEl, err := wenyi.NewButtonE(root, "Presence", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(10).Top(100).Width(100).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("presence element: %v", err)
	}
	presence, err := NewPresence(presenceEl)
	if err != nil {
		t.Fatalf("NewPresence: %v", err)
	}
	requireOK(t, window.Commit(true), "Commit fixtures")

	requireStatus(t, runOffThread(func() error {
		_, err := NewOverlay(popup)
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(overlay.Show), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error { return overlay.SetCloseOnEscape(true) }), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := overlay.OpenState()
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := NewTrigger(overlay, anchor)
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(trigger.Attach), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := NewFocus(scope)
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(focus.Home), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := focus.CompositeState()
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error { return focus.SetItemKey(scopeItem, 7) }), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := NewPresence(presenceEl)
		return err
	}), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(presence.Show), wenyi.StatusWrongThread)
	requireStatus(t, runOffThread(func() error {
		_, err := presence.PresenceState()
		return err
	}), wenyi.StatusWrongThread)

	// Ensure the rejected calls left native state untouched.
	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("off-thread Show changed overlay open state: %v err=%v", open, err)
	}
	if v, err := overlay.CloseOnEscape(); err != nil || v {
		t.Fatalf("off-thread SetCloseOnEscape changed value: %v err=%v", v, err)
	}
	if state, err := focus.CompositeState(); err != nil || state.ActiveIndex != -1 {
		t.Fatalf("off-thread focus actions changed state: %+v err=%v", state, err)
	}
	if phase, err := presence.PresencePhase(); err != nil || phase != wenyi.PresencePhaseVisible {
		t.Fatalf("off-thread presence actions changed phase: %v err=%v", phase, err)
	}
}
