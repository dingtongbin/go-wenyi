// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func newOverlayFixture(t *testing.T) (*wenyi.App, *wenyi.Window, *wenyi.Element, *wenyi.Element, *wenyi.Element, *Overlay) {
	t.Helper()
	app, window, root := newTestWindow(t)
	anchor, err := wenyi.NewButtonE(root, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(20).Top(20).Width(80).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("anchor NewButtonE: %v", err)
	}
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	content := wenyi.NewContainer(popup, wenyi.NewStyle().Width(100).Height(40))
	if content.Err() != nil {
		t.Fatalf("popup content: %v", content.Err())
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}
	return app, window, root, anchor, popup, overlay
}

func TestOverlayValidationAndProperties(t *testing.T) {
	_, _, _, anchor, popup, overlay := newOverlayFixture(t)

	if _, err := NewOverlay(nil); err == nil {
		t.Fatal("NewOverlay(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	nonOverlay, err := wenyi.NewButtonE(popup, "Not an overlay", wenyi.NewStyle().Width(40).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("non-overlay button: %v", err)
	}
	if _, err := NewOverlay(nonOverlay); err == nil {
		t.Fatal("NewOverlay(non-overlay) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusNotFound)
	}
	stalePopup, err := wenyi.NewPopupE(popup, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("stale popup: %v", err)
	}
	requireOK(t, stalePopup.Destroy(), "destroy stale popup")
	if _, err := NewOverlay(stalePopup); err == nil {
		t.Fatal("NewOverlay(stale) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	var nilController *Overlay
	if err := nilController.Show(); err == nil {
		t.Fatal("nil overlay controller Show should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := nilController.OpenState(); err == nil {
		t.Fatal("nil overlay controller OpenState should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("initial OpenState = %v err=%v, want false", open, err)
	}
	layer, err := overlay.OverlayLayer()
	if err != nil || layer.Rank != -1 || layer.LastDismissReason != wenyi.OverlayDismissReasonNone ||
		layer.Flags&wenyi.OverlayLayerFlagOpen != 0 {
		t.Fatalf("initial OverlayLayer = %+v err=%v", layer, err)
	}
	if reason, err := overlay.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonNone {
		t.Fatalf("initial LastDismissReason = %v err=%v, want none", reason, err)
	}
	if inert, err := overlay.OverlayInert(); err != nil || inert {
		t.Fatalf("initial OverlayInert = %v err=%v, want false", inert, err)
	}

	// Native validation stays authoritative for invalid property values.
	requireStatus(t, overlay.SetPlacement(wenyi.PopupPlacement(99)), wenyi.StatusInvalidArgument)
	requireStatus(t, overlay.SetCollisionPadding(-1), wenyi.StatusInvalidArgument)
	requireStatus(t, overlay.SetArrowSize(float32(math.NaN())), wenyi.StatusInvalidArgument)
	requireStatus(t, overlay.SetOffset(math.NaN(), 9), wenyi.StatusInvalidArgument)
	if err := overlay.SetOffset(5, 7); err != nil {
		t.Fatalf("SetOffset: %v", err)
	}
	if x, err := overlay.OffsetX(); err != nil || math.Abs(x-5) > 1e-6 {
		t.Fatalf("OffsetX = %v err=%v, want 5", x, err)
	}
	if y, err := overlay.OffsetY(); err != nil || math.Abs(y-7) > 1e-6 {
		t.Fatalf("OffsetY = %v err=%v, want 7", y, err)
	}
	if err := overlay.SetOffset(math.NaN(), 11); err == nil {
		t.Fatal("SetOffset(NaN) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if x, err := overlay.OffsetX(); err != nil || math.Abs(x-5) > 1e-6 {
		t.Fatalf("failed SetOffset mutated OffsetX = %v err=%v, want 5", x, err)
	}
	if y, err := overlay.OffsetY(); err != nil || math.Abs(y-7) > 1e-6 {
		t.Fatalf("failed SetOffset mutated OffsetY = %v err=%v, want 7", y, err)
	}
	requireOK(t, overlay.SetOffsetX(9), "SetOffsetX")
	requireOK(t, overlay.SetOffsetY(13), "SetOffsetY")
	if x, err := overlay.OffsetX(); err != nil || math.Abs(x-9) > 1e-6 {
		t.Fatalf("OffsetX after SetOffsetX = %v err=%v, want 9", x, err)
	}
	if y, err := overlay.OffsetY(); err != nil || math.Abs(y-13) > 1e-6 {
		t.Fatalf("OffsetY after SetOffsetY = %v err=%v, want 13", y, err)
	}
	requireStatus(t, overlay.SetOffsetX(math.Inf(1)), wenyi.StatusInvalidArgument)
	requireStatus(t, overlay.SetOffsetY(math.Inf(-1)), wenyi.StatusInvalidArgument)

	// Valid setters/getters cover every exposed overlay property.
	checks := []struct {
		name  string
		set   func() error
		check func() error
	}{
		{"SetAnchor", func() error { return overlay.SetAnchor(anchor) }, func() error {
			h, err := overlay.AnchorHandle()
			if err != nil || h != anchor.Handle() {
				return errorf("check", wenyi.StatusInvalidState, "anchor handle mismatch")
			}
			return nil
		}},
		{"SetPlacement", func() error { return overlay.SetPlacement(wenyi.PopupPlacementTopStart) }, func() error {
			v, err := overlay.PlacementPreference()
			if err != nil || v != wenyi.PopupPlacementTopStart {
				return errorf("check", wenyi.StatusInvalidState, "placement mismatch")
			}
			return nil
		}},
		{"SetOffset", func() error { return overlay.SetOffset(8, 12) }, func() error {
			x, errX := overlay.OffsetX()
			y, errY := overlay.OffsetY()
			if errX != nil || errY != nil || math.Abs(x-8) > 1e-6 || math.Abs(y-12) > 1e-6 {
				return errorf("check", wenyi.StatusInvalidState, "offset mismatch")
			}
			return nil
		}},
		{"SetCollisionPadding", func() error { return overlay.SetCollisionPadding(5) }, func() error {
			v, err := overlay.CollisionPadding()
			if err != nil || math.Abs(float64(v-5)) > 1e-6 {
				return errorf("check", wenyi.StatusInvalidState, "collision padding mismatch")
			}
			return nil
		}},
		{"SetArrowSize", func() error { return overlay.SetArrowSize(6) }, func() error {
			v, err := overlay.ArrowSize()
			if err != nil || math.Abs(float64(v-6)) > 1e-6 {
				return errorf("check", wenyi.StatusInvalidState, "arrow size mismatch")
			}
			return nil
		}},
		{"SetMatchAnchorWidth", func() error { return overlay.SetMatchAnchorWidth(true) }, func() error {
			v, err := overlay.MatchAnchorWidth()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "match width mismatch")
			}
			return nil
		}},
		{"SetOverlayRTL", func() error { return overlay.SetOverlayRTL(true) }, func() error {
			v, err := overlay.OverlayRTL()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "rtl mismatch")
			}
			return nil
		}},
		{"SetOverlayZ", func() error { return overlay.SetOverlayZ(120) }, func() error {
			v, err := overlay.OverlayZ()
			if err != nil || v != 120 {
				return errorf("check", wenyi.StatusInvalidState, "z mismatch")
			}
			return nil
		}},
		{"SetCloseOnEscape", func() error { return overlay.SetCloseOnEscape(true) }, func() error {
			v, err := overlay.CloseOnEscape()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "close on escape mismatch")
			}
			return nil
		}},
		{"SetCloseOnBackdrop", func() error { return overlay.SetCloseOnBackdrop(true) }, func() error {
			v, err := overlay.CloseOnBackdrop()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "close on backdrop mismatch")
			}
			return nil
		}},
		{"SetCloseOnFocusLoss", func() error { return overlay.SetCloseOnFocusLoss(true) }, func() error {
			v, err := overlay.CloseOnFocusLoss()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "close on focus loss mismatch")
			}
			return nil
		}},
		{"SetScrollLock", func() error { return overlay.SetScrollLock(true) }, func() error {
			v, err := overlay.ScrollLock()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "scroll lock mismatch")
			}
			return nil
		}},
		{"SetModal", func() error { return overlay.SetModal(true) }, func() error {
			v, err := overlay.Modal()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "modal mismatch")
			}
			return nil
		}},
		{"SetFocusTrap", func() error { return overlay.SetFocusTrap(true) }, func() error {
			v, err := overlay.FocusTrap()
			if err != nil || !v {
				return errorf("check", wenyi.StatusInvalidState, "focus trap mismatch")
			}
			return nil
		}},
		{"SetReturnFocus", func() error { return overlay.SetReturnFocus(anchor) }, func() error {
			h, err := overlay.ReturnFocusHandle()
			if err != nil || h != anchor.Handle() {
				return errorf("check", wenyi.StatusInvalidState, "return focus handle mismatch")
			}
			return nil
		}},
		{"SetReturnFocusFallback", func() error { return overlay.SetReturnFocusFallback(anchor) }, func() error {
			h, err := overlay.ReturnFocusFallbackHandle()
			if err != nil || h != anchor.Handle() {
				return errorf("check", wenyi.StatusInvalidState, "return focus fallback handle mismatch")
			}
			return nil
		}},
	}
	for _, tc := range checks {
		if err := tc.set(); err != nil {
			t.Fatalf("%s: %v", tc.name, err)
		}
		if err := tc.check(); err != nil {
			t.Fatalf("%s getter: %v", tc.name, err)
		}
	}

	// Nil clears handle relations and SetTrigger clears the trigger property.
	if err := overlay.SetAnchor(nil); err != nil {
		t.Fatalf("SetAnchor(nil): %v", err)
	}
	if h, err := overlay.AnchorHandle(); err != nil || h != 0 {
		t.Fatalf("AnchorHandle after clear = %#x err=%v, want 0", h, err)
	}
	if err := overlay.SetReturnFocus(nil); err != nil {
		t.Fatalf("SetReturnFocus(nil): %v", err)
	}
	if h, err := overlay.ReturnFocusHandle(); err != nil || h != 0 {
		t.Fatalf("ReturnFocusHandle after clear = %#x err=%v, want 0", h, err)
	}
	if err := overlay.SetReturnFocusFallback(nil); err != nil {
		t.Fatalf("SetReturnFocusFallback(nil): %v", err)
	}
	if h, err := overlay.ReturnFocusFallbackHandle(); err != nil || h != 0 {
		t.Fatalf("ReturnFocusFallbackHandle after clear = %#x err=%v, want 0", h, err)
	}
	if err := overlay.SetTrigger(anchor); err != nil {
		t.Fatalf("SetTrigger(anchor): %v", err)
	}
	if h, err := overlay.TriggerHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("TriggerHandle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
	if err := overlay.SetTrigger(nil); err != nil {
		t.Fatalf("SetTrigger(nil): %v", err)
	}
	if h, err := overlay.TriggerHandle(); err != nil || h != 0 {
		t.Fatalf("TriggerHandle after clear = %#x err=%v, want 0", h, err)
	}
}

func TestOverlayRelatedElementsRejectForeignAndCrossScene(t *testing.T) {
	app, _, root, anchor, _, overlay := newOverlayFixture(t)

	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "other", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = otherWindow.Close() })
	otherRoot := otherWindow.Root()
	cross, err := wenyi.NewButtonE(otherRoot, "Cross window", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross-window button: %v", err)
	}
	if root.Handle() != otherRoot.Handle() {
		t.Fatalf("headless window roots = %#x/%#x, want colliding handles", root.Handle(), otherRoot.Handle())
	}

	foreignApp := newTestApp(t)
	foreignWindow, err := foreignApp.NewWindow(wenyi.WindowOptions{Title: "foreign", Show: false})
	if err != nil {
		t.Fatalf("foreign window: %v", err)
	}
	t.Cleanup(func() { _ = foreignWindow.Close() })
	foreign, err := wenyi.NewButtonE(foreignWindow.Root(), "Foreign", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("foreign button: %v", err)
	}
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale target")

	rejected := []*wenyi.Element{otherRoot, cross, foreign, stale}
	for _, target := range rejected {
		requireStatus(t, overlay.SetAnchor(target), wenyi.StatusInvalidHandle)
		requireStatus(t, overlay.AttachTrigger(target), wenyi.StatusInvalidHandle)
		requireStatus(t, overlay.SetTrigger(target), wenyi.StatusInvalidHandle)
		requireStatus(t, overlay.SetReturnFocus(target), wenyi.StatusInvalidHandle)
		requireStatus(t, overlay.SetReturnFocusFallback(target), wenyi.StatusInvalidHandle)
	}
	requireStatus(t, overlay.AttachTrigger(nil), wenyi.StatusInvalidHandle)
	if h, err := overlay.AnchorHandle(); err != nil || h != 0 {
		t.Fatalf("rejected anchors mutated handle: %#x err=%v", h, err)
	}
	if h, err := overlay.TriggerHandle(); err != nil || h != 0 {
		t.Fatalf("rejected trigger mutated handle: %#x err=%v", h, err)
	}
	if h, err := overlay.ReturnFocusHandle(); err != nil || h != 0 {
		t.Fatalf("rejected return focus mutated handle: %#x err=%v", h, err)
	}
	if h, err := overlay.ReturnFocusFallbackHandle(); err != nil || h != 0 {
		t.Fatalf("rejected fallback mutated handle: %#x err=%v", h, err)
	}

	if err := overlay.SetAnchor(anchor); err != nil {
		t.Fatalf("valid SetAnchor: %v", err)
	}
	if err := overlay.AttachTrigger(anchor); err != nil {
		t.Fatalf("valid AttachTrigger: %v", err)
	}
	if h, err := overlay.TriggerHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("valid TriggerHandle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
}

func TestOverlayDismissLayerPlacementAndSubscriptions(t *testing.T) {
	_, window, _, anchor, popup, overlay := newOverlayFixture(t)

	requireOK(t, overlay.SetAnchor(anchor), "SetAnchor")
	requireOK(t, overlay.SetPlacement(wenyi.PopupPlacementBottomStart), "SetPlacement")
	requireOK(t, overlay.SetOffset(4, 6), "SetOffset")
	requireOK(t, overlay.SetCollisionPadding(5), "SetCollisionPadding")
	requireOK(t, overlay.SetArrowSize(6), "SetArrowSize")
	requireOK(t, overlay.SetMatchAnchorWidth(true), "SetMatchAnchorWidth")
	requireOK(t, overlay.SetOverlayRTL(true), "SetOverlayRTL")
	requireOK(t, overlay.SetOverlayZ(120), "SetOverlayZ")
	requireOK(t, overlay.SetCloseOnEscape(true), "SetCloseOnEscape")
	requireOK(t, overlay.SetCloseOnBackdrop(true), "SetCloseOnBackdrop")
	requireOK(t, overlay.SetCloseOnFocusLoss(true), "SetCloseOnFocusLoss")
	requireOK(t, overlay.SetScrollLock(true), "SetScrollLock")
	requireOK(t, overlay.SetModal(true), "SetModal")
	requireOK(t, overlay.SetFocusTrap(true), "SetFocusTrap")
	requireOK(t, overlay.SetReturnFocus(anchor), "SetReturnFocus")
	requireOK(t, overlay.SetReturnFocusFallback(anchor), "SetReturnFocusFallback")
	requireOK(t, window.Commit(true), "Commit fixture")

	var opened, closed, shown, hidden int
	openedSub, err := overlay.OnOpened(func() { opened++ })
	if err != nil {
		t.Fatalf("OnOpened: %v", err)
	}
	closedSub, err := overlay.OnClosed(func() { closed++ })
	if err != nil {
		t.Fatalf("OnClosed: %v", err)
	}
	shownSub, err := overlay.OnShown(func() { shown++ })
	if err != nil {
		t.Fatalf("OnShown: %v", err)
	}
	hiddenSub, err := overlay.OnHidden(func() { hidden++ })
	if err != nil {
		t.Fatalf("OnHidden: %v", err)
	}
	veto := true
	var requests []wenyi.OverlayDismissReason
	requestSub, err := overlay.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
		requests = append(requests, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("OnDismissRequested: %v", err)
	}
	var dismissed []wenyi.OverlayDismissReason
	dismissedSub, err := overlay.OnDismissed(func(reason wenyi.OverlayDismissReason) {
		dismissed = append(dismissed, reason)
	})
	if err != nil {
		t.Fatalf("OnDismissed: %v", err)
	}
	var triggerEvents []uint64
	triggerSub, err := overlay.OnTriggerChanged(func(handle uint64) {
		triggerEvents = append(triggerEvents, handle)
	})
	if err != nil {
		t.Fatalf("OnTriggerChanged: %v", err)
	}

	if _, err := overlay.OnDismissRequested(nil); err == nil {
		t.Fatal("OnDismissRequested(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := overlay.OnDismissed(nil); err == nil {
		t.Fatal("OnDismissed(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := overlay.OnTriggerChanged(nil); err == nil {
		t.Fatal("OnTriggerChanged(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	if err := overlay.AttachTrigger(anchor); err != nil {
		t.Fatalf("AttachTrigger: %v", err)
	}
	if len(triggerEvents) != 1 || triggerEvents[0] != anchor.Handle() {
		t.Fatalf("trigger changed events = %#x, want [%#x]", triggerEvents, anchor.Handle())
	}
	anchorA11y, err := anchor.A11y()
	if err != nil || !anchorA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("attached trigger a11y = %+v err=%v, want has-popup", anchorA11y, err)
	}
	anchorRelations, err := anchor.A11yRelations()
	if err != nil || anchorRelations.Controls != popup.Handle() {
		t.Fatalf("attached trigger relations = %+v err=%v, want controls=%#x", anchorRelations, err, popup.Handle())
	}

	requireOK(t, overlay.Show(), "overlay Show")
	requireOK(t, window.Commit(true), "Commit shown overlay")
	if open, err := overlay.OpenState(); err != nil || !open {
		t.Fatalf("OpenState after Show = %v err=%v, want true", open, err)
	}
	if opened != 1 || shown != 1 || closed != 0 || hidden != 0 {
		t.Fatalf("events after Show: opened=%d shown=%d closed=%d hidden=%d", opened, shown, closed, hidden)
	}

	layer, err := overlay.OverlayLayer()
	if err != nil {
		t.Fatalf("OverlayLayer open: %v", err)
	}
	requiredFlags := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
		wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if layer.Flags&requiredFlags != requiredFlags {
		t.Fatalf("open layer flags = %#x, want flags %#x", layer.Flags, requiredFlags)
	}
	if layer.Component != popup.Handle() || layer.TypeID != wenyi.TypePopup ||
		layer.Anchor != anchor.Handle() || layer.ReturnFocus != anchor.Handle() ||
		layer.ReturnFocusFallback != anchor.Handle() || layer.ZIndex != 120 ||
		layer.ScrollLockDepth != 1 || layer.Rank < 0 ||
		layer.LastDismissReason != wenyi.OverlayDismissReasonNone {
		t.Fatalf("open overlay layer record = %+v", layer)
	}
	requiredPolicy := wenyi.OverlayDismissPolicyEscape | wenyi.OverlayDismissPolicyOutsidePointer |
		wenyi.OverlayDismissPolicyFocusLoss
	if layer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("open layer dismiss policy = %#x, want bits %#x", layer.DismissPolicy, requiredPolicy)
	}
	if inert, err := overlay.OverlayInert(); err != nil || inert {
		t.Fatalf("topmost popup OverlayInert = %v err=%v, want false", inert, err)
	}

	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	placement, err := overlay.OverlayPlacement()
	if err != nil {
		t.Fatalf("OverlayPlacement: %v", err)
	}
	if placement.Anchor != anchor.Handle() ||
		placement.RequestedPlacement != wenyi.PopupPlacementBottomStart ||
		placement.Generation == 0 {
		t.Fatalf("placement anchor/requested/generation = %#x/%v/%d",
			placement.Anchor, placement.RequestedPlacement, placement.Generation)
	}
	requiredPlacementFlags := wenyi.OverlayPlacementFlagRTL |
		wenyi.OverlayPlacementFlagMatchWidth | wenyi.OverlayPlacementFlagArrow
	if placement.Flags&requiredPlacementFlags != requiredPlacementFlags {
		t.Fatalf("placement flags = %#x, want flags %#x", placement.Flags, requiredPlacementFlags)
	}
	requireNear(t, placement.AnchorRect.X, anchorRect.X, "placement anchor X")
	requireNear(t, placement.AnchorRect.Y, anchorRect.Y, "placement anchor Y")
	requireNear(t, placement.AnchorRect.W, anchorRect.W, "placement anchor W")
	requireNear(t, placement.AnchorRect.H, anchorRect.H, "placement anchor H")
	requireNear(t, placement.Rect.W, anchorRect.W, "match-anchor width")
	requireNear(t, placement.ArrowRect.W, 6, "arrow width")
	requireNear(t, placement.CollisionPadding, 5, "collision padding")
	requireNear(t, placement.ArrowSize, 6, "arrow size")
	if placement.Viewport.W <= 0 || placement.Viewport.H <= 0 ||
		placement.Rect.X < placement.Viewport.X-0.05 ||
		placement.Rect.Y < placement.Viewport.Y-0.05 ||
		placement.Rect.X+placement.Rect.W > placement.Viewport.X+placement.Viewport.W+0.05 ||
		placement.Rect.Y+placement.Rect.H > placement.Viewport.Y+placement.Viewport.H+0.05 {
		t.Fatalf("placement outside viewport: rect=%+v viewport=%+v", placement.Rect, placement.Viewport)
	}

	// Veto retains the open overlay and records only the request.
	requireOK(t, overlay.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic), "vetoed DismissWithReason")
	if open, err := overlay.OpenState(); err != nil || !open {
		t.Fatalf("vetoed dismissal changed open = %v err=%v", open, err)
	}
	if len(requests) != 1 || requests[0] != wenyi.OverlayDismissReasonProgrammatic ||
		len(dismissed) != 0 || closed != 0 || hidden != 0 {
		t.Fatalf("veto state requests=%v dismissed=%v closed=%d hidden=%d",
			requests, dismissed, closed, hidden)
	}
	// Native reason validation rejects private/none reasons before the event.
	requireStatus(t, overlay.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	requireStatus(t, overlay.DismissWithReason(wenyi.OverlayDismissReasonAncestorClose), wenyi.StatusInvalidArgument)
	if len(requests) != 1 {
		t.Fatalf("invalid reason reached request event: %v", requests)
	}

	veto = false
	requireOK(t, overlay.DismissWithReason(wenyi.OverlayDismissReasonOutsidePointer), "allowed DismissWithReason")
	requireOK(t, window.Commit(true), "Commit dismissed overlay")
	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("allowed dismissal left open = %v err=%v", open, err)
	}
	if len(requests) != 2 || requests[1] != wenyi.OverlayDismissReasonOutsidePointer ||
		len(dismissed) != 1 || dismissed[0] != wenyi.OverlayDismissReasonOutsidePointer ||
		closed != 1 || hidden != 1 {
		t.Fatalf("dismiss state requests=%v dismissed=%v closed=%d hidden=%d",
			requests, dismissed, closed, hidden)
	}
	if reason, err := overlay.LastDismissReason(); err != nil ||
		reason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("LastDismissReason = %v err=%v, want outside-pointer", reason, err)
	}
	layer, err = overlay.OverlayLayer()
	if err != nil || layer.Rank != -1 || layer.ScrollLockDepth != 0 ||
		layer.Flags&wenyi.OverlayLayerFlagOpen != 0 ||
		layer.LastDismissReason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("closed overlay layer = %+v err=%v", layer, err)
	}
	anchorA11y, err = anchor.A11y()
	if err != nil || anchorA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("closed trigger a11y = %+v err=%v, want not expanded", anchorA11y, err)
	}

	// Hide closes with lifecycle events but no dismissed event.
	requireOK(t, overlay.Show(), "overlay Show again")
	requireOK(t, window.Commit(true), "Commit shown again")
	requireOK(t, overlay.Hide(), "overlay Hide")
	requireOK(t, window.Commit(true), "Commit hidden")
	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("OpenState after Hide = %v err=%v, want false", open, err)
	}
	if opened != 2 || shown != 2 || closed != 2 || hidden != 2 || len(dismissed) != 1 {
		t.Fatalf("Hide state opened=%d shown=%d closed=%d hidden=%d dismissed=%v",
			opened, shown, closed, hidden, dismissed)
	}

	// Dismiss invokes the native programmatic dismiss action and is vetoable.
	requireOK(t, overlay.Show(), "overlay Show before Dismiss")
	requireOK(t, window.Commit(true), "Commit shown before Dismiss")
	requireOK(t, overlay.Dismiss(), "overlay Dismiss")
	requireOK(t, window.Commit(true), "Commit Dismiss")
	if open, err := overlay.OpenState(); err != nil || open {
		t.Fatalf("OpenState after Dismiss = %v err=%v, want false", open, err)
	}
	if opened != 3 || shown != 3 || closed != 3 || hidden != 3 ||
		len(requests) != 4 ||
		requests[2] != wenyi.OverlayDismissReasonProgrammatic ||
		requests[3] != wenyi.OverlayDismissReasonProgrammatic ||
		len(dismissed) != 2 || dismissed[1] != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("Dismiss state opened=%d shown=%d closed=%d hidden=%d requests=%v dismissed=%v",
			opened, shown, closed, hidden, requests, dismissed)
	}
	if reason, err := overlay.LastDismissReason(); err != nil ||
		reason != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("LastDismissReason after Dismiss = %v err=%v, want programmatic", reason, err)
	}

	// DetachTrigger emits trigger changed with 0 and clears trigger a11y.
	requireOK(t, overlay.DetachTrigger(), "DetachTrigger")
	if len(triggerEvents) != 2 || triggerEvents[1] != 0 {
		t.Fatalf("detach trigger events = %#x, want second 0", triggerEvents)
	}
	anchorA11y, err = anchor.A11y()
	if err != nil || anchorA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("detached trigger a11y = %+v err=%v, want no has-popup", anchorA11y, err)
	}
	anchorRelations, err = anchor.A11yRelations()
	if err != nil || anchorRelations.Controls != 0 {
		t.Fatalf("detached trigger relations = %+v err=%v, want controls 0", anchorRelations, err)
	}

	// Caller-managed subscriptions close idempotently and stop delivering.
	subs := []*wenyi.Subscription{
		openedSub, closedSub, shownSub, hiddenSub, requestSub, dismissedSub, triggerSub,
	}
	for i, sub := range subs {
		if sub == nil || !sub.Active() {
			t.Fatalf("subscription %d not active before Close", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("subscription %d still active after Close", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("subscription %d second Close: %v", i, err)
		}
	}
	requestsBefore, dismissedBefore := len(requests), len(dismissed)
	if err := overlay.Show(); err != nil {
		t.Fatalf("post-close Show: %v", err)
	}
	if err := overlay.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic); err != nil {
		t.Fatalf("post-close DismissWithReason: %v", err)
	}
	if opened != 3 || shown != 3 || closed != 3 || hidden != 3 ||
		len(requests) != requestsBefore || len(dismissed) != dismissedBefore {
		t.Fatalf("closed subscriptions still fired: opened=%d shown=%d closed=%d hidden=%d requests=%v dismissed=%v",
			opened, shown, closed, hidden, requests, dismissed)
	}
}

func TestOverlayStaleAndClosedWindowErrors(t *testing.T) {
	_, window, root := newTestWindow(t)
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	overlay, err := NewOverlay(popup)
	if err != nil {
		t.Fatalf("NewOverlay: %v", err)
	}
	requireOK(t, window.Close(), "window Close")
	requireStatus(t, overlay.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, overlay.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic), wenyi.StatusInvalidHandle)
	_, err = overlay.OverlayLayer()
	requireStatus(t, err, wenyi.StatusInvalidHandle)
	_, err = overlay.OverlayPlacement()
	requireStatus(t, err, wenyi.StatusInvalidHandle)
	_, err = overlay.OpenState()
	requireStatus(t, err, wenyi.StatusInvalidHandle)
	_, err = overlay.OnDismissRequested(func(wenyi.OverlayDismissReason) bool { return false })
	requireStatus(t, err, wenyi.StatusInvalidHandle)
}
