// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPopoverValidationCompositionBehaviorAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)

	trigger, err := wenyi.NewButtonE(root, "Open popover", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(120).Top(80).Width(120).Height(32).
		Background(wenyi.RGB(222, 228, 234)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "popover-other", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = otherWindow.Close() })
	cross, err := wenyi.NewButtonE(otherWindow.Root(), "Cross", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross button: %v", err)
	}
	foreign := newForeignAppElement(t)
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale target")

	if _, err := NewPopover(nil, PopoverOptions{}); err == nil {
		t.Fatal("NewPopover(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	beforeChildren := childCount(t, root)
	triggerA11yBefore, err := trigger.A11y()
	if err != nil {
		t.Fatalf("trigger A11y before: %v", err)
	}
	triggerRelationsBefore, err := trigger.A11yRelations()
	if err != nil {
		t.Fatalf("trigger relations before: %v", err)
	}
	invalidCases := []struct {
		name string
		opts PopoverOptions
		want wenyi.Status
	}{
		{"placement", PopoverOptions{Placement: wenyi.PopupPlacement(99)}, wenyi.StatusInvalidArgument},
		{"offset X NaN", PopoverOptions{OffsetX: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"offset Y Inf", PopoverOptions{OffsetY: float32(math.Inf(1))}, wenyi.StatusInvalidArgument},
		{"collision negative", PopoverOptions{CollisionPadding: -1}, wenyi.StatusInvalidArgument},
		{"arrow negative", PopoverOptions{ArrowSize: -1}, wenyi.StatusInvalidArgument},
		{"overlay debug NUL", PopoverOptions{OverlayBaseOptions: BaseOptions{DebugName: "bad\x00overlay"}}, wenyi.StatusInvalidArgument},
		{"overlay a11y role", PopoverOptions{OverlayBaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"content debug NUL", PopoverOptions{BaseOptions: BaseOptions{DebugName: "bad\x00content"}}, wenyi.StatusInvalidArgument},
		{"content a11y utf8", PopoverOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"trigger cross", PopoverOptions{Trigger: cross}, wenyi.StatusInvalidHandle},
		{"trigger foreign", PopoverOptions{Trigger: foreign}, wenyi.StatusInvalidHandle},
		{"trigger stale", PopoverOptions{Trigger: stale}, wenyi.StatusInvalidHandle},
		{"anchor cross", PopoverOptions{Anchor: cross}, wenyi.StatusInvalidHandle},
		{"return focus foreign", PopoverOptions{ReturnFocus: foreign}, wenyi.StatusInvalidHandle},
		{"fallback stale", PopoverOptions{ReturnFocusFallback: stale}, wenyi.StatusInvalidHandle},
		{"invalid content style cleanup with attached trigger", PopoverOptions{
			Trigger: trigger,
			BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			},
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCases {
		if _, err := NewPopover(root, tc.opts); err == nil {
			t.Fatalf("NewPopover %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewPopover %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
	}
	triggerA11yAfter, err := trigger.A11y()
	if err != nil || triggerA11yAfter != triggerA11yBefore {
		t.Fatalf("failed NewPopover mutated trigger a11y: before=%+v after=%+v err=%v", triggerA11yBefore, triggerA11yAfter, err)
	}
	triggerRelationsAfter, err := trigger.A11yRelations()
	if err != nil || triggerRelationsAfter != triggerRelationsBefore {
		t.Fatalf("failed NewPopover mutated trigger relations: before=%+v after=%+v err=%v",
			triggerRelationsBefore, triggerRelationsAfter, err)
	}

	contentBg := wenyi.RGB(247, 244, 239)
	contentRecipe := Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(220).
			Padding(12).
			Gap(8).
			Radius(6).
			Background(contentBg).
			Border(1, wenyi.RGB(180, 175, 168)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(35, 30, 25)).Wrap(true),
		States: StateStyles{
			Focus: wenyi.NewStyle().Background(wenyi.RGB(242, 237, 230)),
		},
	}
	popover, err := NewPopover(root, PopoverOptions{
		Trigger:          trigger,
		Placement:        wenyi.PopupPlacementBottomStart,
		OffsetX:          2,
		OffsetY:          4,
		CollisionPadding: 4,
		ArrowSize:        5,
		MatchAnchorWidth: true,
		OverlayRTL:       true,
		OverlayZ:         90,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		ScrollLock:       true,
		Modal:            false,
		FocusTrap:        false,
		Recipe:           &contentRecipe,
		BaseOptions: BaseOptions{
			DebugName: "popover-content",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGroup,
				Name:        "Popover content",
				Description: "More options",
			},
		},
		OverlayBaseOptions: BaseOptions{
			DebugName: "popover-overlay",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGroup,
				Name:        "Popover host",
				Description: "Anchored popover host",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPopover: %v", err)
	}
	if popover == nil || popover.Popup == nil || popover.Root == nil || popover.Content == nil ||
		popover.Overlay == nil || popover.Root != popover.Popup.Element || popover.Root != popover.Element {
		t.Fatalf("popover fields incomplete: %+v", popover)
	}
	requireAlive(t, popover.Root, wenyi.TypePopup, root, "Popover.Root")
	requireAlive(t, popover.Content, testTypeContainer, popover.Root, "Popover.Content")
	if popover.Content.Style() != contentRecipe.Base || popover.Content.TextStyle() != contentRecipe.Text {
		t.Fatal("Popover content recipe not applied")
	}
	requireStateStyleInstalled(t, popover.Content, wenyi.StateFocus, true)
	if popover.Root.DebugName() != "popover-overlay" || popover.Content.DebugName() != "popover-content" {
		t.Fatalf("popover debug names = %q/%q", popover.Root.DebugName(), popover.Content.DebugName())
	}
	rootA11y, err := popover.Root.A11y()
	if err != nil || rootA11y.Role != wenyi.A11yRoleGroup || rootA11y.Name != "Popover host" ||
		rootA11y.Description != "Anchored popover host" {
		t.Fatalf("popover root a11y = %+v err=%v", rootA11y, err)
	}
	contentA11y, err := popover.Content.A11y()
	if err != nil || contentA11y.Role != wenyi.A11yRoleGroup || contentA11y.Name != "Popover content" ||
		contentA11y.Description != "More options" {
		t.Fatalf("popover content a11y = %+v err=%v", contentA11y, err)
	}
	triggerA11y, err := trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("popover trigger a11y = %+v err=%v", triggerA11y, err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != popover.Root.Handle() {
		t.Fatalf("popover trigger relations = %+v err=%v", triggerRelations, err)
	}
	if h, err := popover.TriggerHandle(); err != nil || h != trigger.Handle() {
		t.Fatalf("Popover.TriggerHandle = %#x err=%v, want %#x", h, err, trigger.Handle())
	}

	var activated int
	inner, err := NewButton(popover.Content, ButtonOptions{
		Label: "Inner action",
		Recipe: &ButtonRecipe{Recipe: Recipe{
			Base: wenyi.NewStyle().Width(110).Height(30).Background(wenyi.RGB(100, 130, 170)).Radius(4),
			Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(255, 255, 255)),
		}},
	})
	if err != nil {
		t.Fatalf("popover inner button: %v", err)
	}
	innerSub, err := inner.OnActivate(func(wenyi.Event) { activated++ })
	if err != nil {
		t.Fatalf("inner OnActivate: %v", err)
	}
	defer func() { _ = innerSub.Close() }()
	requireAlive(t, inner, testTypeButton, popover.Content, "Popover inner child")

	if err := window.Commit(true); err != nil {
		t.Fatalf("initial Commit: %v", err)
	}
	var opened, closed, shown, hidden int
	openedSub, err := popover.OnOpened(func() { opened++ })
	if err != nil {
		t.Fatalf("Popover.OnOpened: %v", err)
	}
	closedSub, err := popover.OnClosed(func() { closed++ })
	if err != nil {
		t.Fatalf("Popover.OnClosed: %v", err)
	}
	shownSub, err := popover.OnShown(func() { shown++ })
	if err != nil {
		t.Fatalf("Popover.OnShown: %v", err)
	}
	hiddenSub, err := popover.OnHidden(func() { hidden++ })
	if err != nil {
		t.Fatalf("Popover.OnHidden: %v", err)
	}
	veto := true
	var requests []wenyi.OverlayDismissReason
	requestSub, err := popover.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
		requests = append(requests, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("Popover.OnDismissRequested: %v", err)
	}
	var dismissed []wenyi.OverlayDismissReason
	dismissedSub, err := popover.OnDismissed(func(reason wenyi.OverlayDismissReason) {
		dismissed = append(dismissed, reason)
	})
	if err != nil {
		t.Fatalf("Popover.OnDismissed: %v", err)
	}
	if _, err := popover.OnDismissRequested(nil); err == nil {
		t.Fatal("Popover.OnDismissRequested(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	triggerRect, err := trigger.Layout()
	if err != nil {
		t.Fatalf("trigger Layout: %v", err)
	}
	triggerX, triggerY := triggerRect.X+triggerRect.W/2, triggerRect.Y+triggerRect.H/2
	clickAt(t, window, triggerX, triggerY)
	if open, err := popover.OpenState(); err != nil || !open {
		t.Fatalf("trigger click OpenState = %v err=%v, want true", open, err)
	}
	requireOK(t, window.Commit(true), "Commit opened popover")
	if opened != 1 || shown != 1 || closed != 0 || hidden != 0 {
		t.Fatalf("popover open events opened=%d shown=%d closed=%d hidden=%d", opened, shown, closed, hidden)
	}
	layer, err := popover.OverlayLayer()
	if err != nil {
		t.Fatalf("popover OverlayLayer: %v", err)
	}
	requiredFlags := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if layer.Flags&requiredFlags != requiredFlags ||
		layer.Flags&(wenyi.OverlayLayerFlagModal|wenyi.OverlayLayerFlagFocusTrap) != 0 ||
		layer.Component != popover.Root.Handle() || layer.ZIndex != 90 ||
		layer.ScrollLockDepth != 1 || layer.Rank < 0 || layer.Anchor != trigger.Handle() {
		t.Fatalf("open popover layer = %+v", layer)
	}
	if _, err := popover.AnchorHandle(); err != nil {
		t.Fatalf("popover AnchorHandle: %v", err)
	}
	placement, err := popover.OverlayPlacement()
	if err != nil {
		t.Fatalf("popover OverlayPlacement: %v", err)
	}
	if placement.Anchor != trigger.Handle() ||
		placement.RequestedPlacement != wenyi.PopupPlacementBottomStart ||
		placement.Generation == 0 {
		t.Fatalf("popover placement = %+v", placement)
	}
	requiredPlacementFlags := wenyi.OverlayPlacementFlagRTL |
		wenyi.OverlayPlacementFlagMatchWidth | wenyi.OverlayPlacementFlagArrow
	if placement.Flags&requiredPlacementFlags != requiredPlacementFlags {
		t.Fatalf("popover placement flags = %#x, want %#x", placement.Flags, requiredPlacementFlags)
	}
	requireNear(t, placement.Rect.W, triggerRect.W, "popover match-anchor width")
	requireNear(t, placement.ArrowRect.W, 5, "popover arrow width")
	requireNear(t, placement.CollisionPadding, 4, "popover collision padding")
	contentRect, err := popover.Content.Layout()
	if err != nil || math.Abs(float64(contentRect.W-220)) > 0.05 || contentRect.H <= 0 {
		t.Fatalf("popover content layout = %+v err=%v", contentRect, err)
	}
	pixel := capturePixel(t, window, int(contentRect.X)+3, int(contentRect.Y)+3)
	requireColorNear(t, pixel, contentBg, 1, "popover content pixel")
	innerRect, err := inner.Layout()
	if err != nil || innerRect.W != 110 || innerRect.H != 30 {
		t.Fatalf("popover inner layout = %+v err=%v", innerRect, err)
	}
	clickAt(t, window, innerRect.X+innerRect.W/2, innerRect.Y+innerRect.H/2)
	if activated != 1 {
		t.Fatalf("popover inner activation = %d, want 1", activated)
	}
	if open, err := popover.OpenState(); err != nil || !open {
		t.Fatalf("inner click closed popover: open=%v err=%v", open, err)
	}
	requireOK(t, window.Commit(true), "Commit after inner click")

	requireOK(t, popover.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic), "vetoed popover dismissal")
	if open, err := popover.OpenState(); err != nil || !open {
		t.Fatalf("vetoed popover open = %v err=%v", open, err)
	}
	if len(requests) != 1 || requests[0] != wenyi.OverlayDismissReasonProgrammatic ||
		len(dismissed) != 0 || closed != 0 || hidden != 0 {
		t.Fatalf("popover veto requests=%v dismissed=%v closed=%d hidden=%d",
			requests, dismissed, closed, hidden)
	}
	requireStatus(t, popover.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	veto = false
	requireOK(t, popover.DismissWithReason(wenyi.OverlayDismissReasonOutsidePointer), "popover outside dismissal")
	requireOK(t, window.Commit(true), "Commit dismissed popover")
	if open, err := popover.OpenState(); err != nil || open {
		t.Fatalf("dismissed popover open = %v err=%v", open, err)
	}
	if len(requests) != 2 || requests[1] != wenyi.OverlayDismissReasonOutsidePointer ||
		len(dismissed) != 1 || dismissed[0] != wenyi.OverlayDismissReasonOutsidePointer ||
		closed != 1 || hidden != 1 {
		t.Fatalf("popover dismissal requests=%v dismissed=%v closed=%d hidden=%d",
			requests, dismissed, closed, hidden)
	}

	clickAt(t, window, triggerX, triggerY)
	if open, err := popover.OpenState(); err != nil || !open {
		t.Fatalf("second trigger click OpenState = %v err=%v, want true", open, err)
	}
	requireOK(t, window.Commit(true), "Commit opened again")
	clickAt(t, window, triggerX, triggerY)
	if open, err := popover.OpenState(); err != nil || open {
		t.Fatalf("trigger close OpenState = %v err=%v, want false", open, err)
	}
	requireOK(t, window.Commit(true), "Commit trigger closed")
	if len(dismissed) != 2 || dismissed[1] != wenyi.OverlayDismissReasonTriggerToggle ||
		requests[len(requests)-1] != wenyi.OverlayDismissReasonTriggerToggle ||
		closed != 2 || hidden != 2 || opened != 2 || shown != 2 {
		t.Fatalf("popover trigger toggle requests=%v dismissed=%v opened=%d shown=%d closed=%d hidden=%d",
			requests, dismissed, opened, shown, closed, hidden)
	}
	if reason, err := popover.LastDismissReason(); err != nil ||
		reason != wenyi.OverlayDismissReasonTriggerToggle {
		t.Fatalf("popover trigger dismissal reason = %v err=%v", reason, err)
	}
	if triggerA11y, err := trigger.A11y(); err != nil || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) ||
		!triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("closed popover trigger a11y = %+v err=%v", triggerA11y, err)
	}

	requireOK(t, popover.Show(), "popover Show")
	requireOK(t, window.Commit(true), "Commit popover Show")
	requireOK(t, popover.Hide(), "popover Hide")
	requireOK(t, window.Commit(true), "Commit popover Hide")
	if opened != 3 || shown != 3 || closed != 3 || hidden != 3 || len(dismissed) != 2 {
		t.Fatalf("popover Hide events opened=%d shown=%d closed=%d hidden=%d dismissed=%v",
			opened, shown, closed, hidden, dismissed)
	}

	requireStatus(t, popover.SetAnchor(cross), wenyi.StatusInvalidHandle)
	if h, err := popover.TriggerHandle(); err != nil || h != trigger.Handle() {
		t.Fatalf("failed SetAnchor changed trigger handle: %#x err=%v", h, err)
	}
	requireOK(t, popover.SetAnchor(trigger), "SetAnchor(trigger)")
	if h, err := popover.AnchorHandle(); err != nil || h != trigger.Handle() {
		t.Fatalf("popover AnchorHandle = %#x err=%v, want %#x", h, err, trigger.Handle())
	}
	requireOK(t, popover.DetachTrigger(), "DetachTrigger")
	if triggerA11y, err := trigger.A11y(); err != nil || triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("detached popover trigger a11y = %+v err=%v", triggerA11y, err)
	}
	if relations, err := trigger.A11yRelations(); err != nil || relations.Controls != 0 {
		t.Fatalf("detached popover trigger relations = %+v err=%v", relations, err)
	}

	for i, sub := range []*wenyi.Subscription{
		openedSub, closedSub, shownSub, hiddenSub, requestSub, dismissedSub,
	} {
		if err := sub.Close(); err != nil {
			t.Fatalf("popover subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("popover subscription %d still active", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("popover subscription %d second Close: %v", i, err)
		}
	}
	openedCount, shownCount := opened, shown
	requireOK(t, popover.Show(), "post-close Show")
	requireOK(t, popover.Hide(), "post-close Hide")
	if opened != openedCount || shown != shownCount {
		t.Fatalf("closed popover subscriptions fired: opened=%d shown=%d", opened, shown)
	}

	var nilPopover *Popover
	nilChecks := []struct {
		name string
		call func() error
	}{
		{"Show", nilPopover.Show},
		{"Hide", nilPopover.Hide},
		{"Dismiss", nilPopover.Dismiss},
		{"DismissWithReason", func() error {
			return nilPopover.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic)
		}},
		{"OpenState", func() error { _, err := nilPopover.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilPopover.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilPopover.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilPopover.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilPopover.OverlayInert(); return err }},
		{"AttachTrigger", func() error { return nilPopover.AttachTrigger(trigger) }},
		{"DetachTrigger", nilPopover.DetachTrigger},
		{"AnchorHandle", func() error { _, err := nilPopover.AnchorHandle(); return err }},
		{"TriggerHandle", func() error { _, err := nilPopover.TriggerHandle(); return err }},
		{"OnOpened", func() error { _, err := nilPopover.OnOpened(func() {}); return err }},
		{"OnDismissed", func() error {
			_, err := nilPopover.OnDismissed(func(wenyi.OverlayDismissReason) {})
			return err
		}},
	}
	for _, tc := range nilChecks {
		if err := tc.call(); err == nil {
			t.Fatalf("nil Popover.%s should fail", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}

	requireOK(t, window.Close(), "window Close")
	if err := popover.Show(); err == nil {
		t.Fatal("Popover.Show after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := popover.OpenState(); err == nil {
		t.Fatal("Popover.OpenState after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
