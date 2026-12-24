// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestPopupValidationAndConfiguration(t *testing.T) {
	app, _, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(40).Top(40).Width(120).Height(32).
		Background(wenyi.RGB(220, 225, 230)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("anchor: %v", err)
	}
	trigger, err := wenyi.NewButtonE(root, "Trigger", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(180).Top(40).Width(100).Height(32), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale target")

	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "other-popup", Show: false})
	if err != nil {
		t.Fatalf("second window: %v", err)
	}
	t.Cleanup(func() { _ = otherWindow.Close() })
	otherRoot := otherWindow.Root()
	if root.Handle() != otherRoot.Handle() {
		t.Fatalf("headless root handles = %#x/%#x, want collision", root.Handle(), otherRoot.Handle())
	}
	cross, err := wenyi.NewButtonE(otherRoot, "Cross", wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("cross button: %v", err)
	}
	foreign := newForeignAppElement(t)

	if _, err := NewPopup(nil, PopupOptions{}); err == nil {
		t.Fatal("NewPopup(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	staleParent := wenyi.NewContainer(root, wenyi.NewStyle().Width(20).Height(20))
	if staleParent.Err() != nil {
		t.Fatalf("stale parent: %v", staleParent.Err())
	}
	requireOK(t, staleParent.Destroy(), "destroy stale parent")
	if _, err := NewPopup(staleParent, PopupOptions{}); err == nil {
		t.Fatal("NewPopup(stale parent) should fail")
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
		opts PopupOptions
		want wenyi.Status
	}{
		{"placement", PopupOptions{Placement: wenyi.PopupPlacement(99)}, wenyi.StatusInvalidArgument},
		{"offset X NaN", PopupOptions{OffsetX: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"offset Y Inf", PopupOptions{OffsetY: float32(math.Inf(1))}, wenyi.StatusInvalidArgument},
		{"collision negative", PopupOptions{CollisionPadding: -1}, wenyi.StatusInvalidArgument},
		{"collision NaN", PopupOptions{CollisionPadding: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"arrow negative", PopupOptions{ArrowSize: -1}, wenyi.StatusInvalidArgument},
		{"arrow Inf", PopupOptions{ArrowSize: float32(math.Inf(-1))}, wenyi.StatusInvalidArgument},
		{"debug NUL", PopupOptions{BaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"a11y role", PopupOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"a11y invalid utf8", PopupOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"anchor cross scene", PopupOptions{Anchor: cross}, wenyi.StatusInvalidHandle},
		{"anchor colliding root", PopupOptions{Anchor: otherRoot}, wenyi.StatusInvalidHandle},
		{"anchor foreign", PopupOptions{Anchor: foreign}, wenyi.StatusInvalidHandle},
		{"anchor stale", PopupOptions{Anchor: stale}, wenyi.StatusInvalidHandle},
		{"trigger cross scene", PopupOptions{Trigger: cross}, wenyi.StatusInvalidHandle},
		{"trigger foreign", PopupOptions{Trigger: foreign}, wenyi.StatusInvalidHandle},
		{"trigger stale", PopupOptions{Trigger: stale}, wenyi.StatusInvalidHandle},
		{"return focus cross", PopupOptions{ReturnFocus: cross}, wenyi.StatusInvalidHandle},
		{"return focus fallback foreign", PopupOptions{ReturnFocusFallback: foreign}, wenyi.StatusInvalidHandle},
		{"invalid style cleanup", PopupOptions{
			Trigger: trigger,
			BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			},
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCases {
		if _, err := NewPopup(root, tc.opts); err == nil {
			t.Fatalf("NewPopup %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewPopup %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
	}
	triggerA11yAfter, err := trigger.A11y()
	if err != nil || triggerA11yAfter != triggerA11yBefore {
		t.Fatalf("failed NewPopup mutated trigger a11y: before=%+v after=%+v err=%v", triggerA11yBefore, triggerA11yAfter, err)
	}
	triggerRelationsAfter, err := trigger.A11yRelations()
	if err != nil || triggerRelationsAfter != triggerRelationsBefore {
		t.Fatalf("failed NewPopup mutated trigger relations: before=%+v after=%+v err=%v",
			triggerRelationsBefore, triggerRelationsAfter, err)
	}

	recipe := Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(260).
			Padding(10).
			Gap(6).
			Radius(4).
			Background(wenyi.RGB(245, 246, 247)).
			Border(1, wenyi.RGB(180, 185, 190)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 30, 40)).Wrap(true),
		States: StateStyles{
			Hover: wenyi.NewStyle().Background(wenyi.RGB(235, 238, 242)),
		},
	}
	popup, err := NewPopup(root, PopupOptions{
		Anchor:              anchor,
		Trigger:             trigger,
		Placement:           wenyi.PopupPlacementBottomStart,
		OffsetX:             4,
		OffsetY:             6,
		CollisionPadding:    5,
		ArrowSize:           6,
		MatchAnchorWidth:    true,
		OverlayRTL:          true,
		OverlayZ:            120,
		CloseOnEscape:       true,
		CloseOnBackdrop:     true,
		CloseOnFocusLoss:    true,
		ScrollLock:          true,
		Modal:               true,
		FocusTrap:           true,
		ReturnFocus:         anchor,
		ReturnFocusFallback: trigger,
		Recipe:              &recipe,
		BaseOptions: BaseOptions{
			DebugName: "popup-main",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGroup,
				Name:        "Filters",
				Description: "Filter options",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPopup valid: %v", err)
	}
	if popup.Element == nil || !popup.Valid() || popup.Overlay == nil ||
		popup.Element.TypeID() != wenyi.TypePopup || popup.Handle() != popup.Overlay.Handle() {
		t.Fatalf("popup shape invalid: element=%v overlay=%v", popup.Element, popup.Overlay)
	}
	requireAlive(t, popup.Element, wenyi.TypePopup, root, "NewPopup")
	if popup.Style() != recipe.Base || popup.TextStyle() != recipe.Text {
		t.Fatal("NewPopup did not apply explicit recipe styles")
	}
	requireStateStyleInstalled(t, popup.Element, wenyi.StateHover, true)
	if popup.DebugName() != "popup-main" {
		t.Fatalf("popup DebugName = %q", popup.DebugName())
	}
	popupA11y, err := popup.A11y()
	if err != nil {
		t.Fatalf("popup A11y: %v", err)
	}
	if popupA11y.Role != wenyi.A11yRoleGroup || popupA11y.Name != "Filters" ||
		popupA11y.Description != "Filter options" || !popupA11y.HasFlag(wenyi.A11yFlagFocusable) ||
		!popupA11y.HasFlag(wenyi.A11yFlagModal) {
		t.Fatalf("configured modal popup a11y = %+v", popupA11y)
	}
	if v, err := popup.Overlay.PlacementPreference(); err != nil || v != wenyi.PopupPlacementBottomStart {
		t.Fatalf("PlacementPreference = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.OffsetX(); err != nil || math.Abs(v-4) > 1e-6 {
		t.Fatalf("OffsetX = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.OffsetY(); err != nil || math.Abs(v-6) > 1e-6 {
		t.Fatalf("OffsetY = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.CollisionPadding(); err != nil || math.Abs(float64(v-5)) > 1e-6 {
		t.Fatalf("CollisionPadding = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.ArrowSize(); err != nil || math.Abs(float64(v-6)) > 1e-6 {
		t.Fatalf("ArrowSize = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.MatchAnchorWidth(); err != nil || !v {
		t.Fatalf("MatchAnchorWidth = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.OverlayRTL(); err != nil || !v {
		t.Fatalf("OverlayRTL = %v err=%v", v, err)
	}
	if v, err := popup.Overlay.OverlayZ(); err != nil || v != 120 {
		t.Fatalf("OverlayZ = %d err=%v", v, err)
	}
	for _, get := range []struct {
		name string
		call func() (bool, error)
	}{
		{"CloseOnEscape", popup.Overlay.CloseOnEscape},
		{"CloseOnBackdrop", popup.Overlay.CloseOnBackdrop},
		{"CloseOnFocusLoss", popup.Overlay.CloseOnFocusLoss},
		{"ScrollLock", popup.Overlay.ScrollLock},
		{"Modal", popup.Overlay.Modal},
		{"FocusTrap", popup.Overlay.FocusTrap},
	} {
		if v, err := get.call(); err != nil || !v {
			t.Fatalf("%s = %v err=%v, want true", get.name, v, err)
		}
	}
	if h, err := popup.AnchorHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("AnchorHandle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
	if h, err := popup.TriggerHandle(); err != nil || h != trigger.Handle() {
		t.Fatalf("TriggerHandle = %#x err=%v, want %#x", h, err, trigger.Handle())
	}
	if h, err := popup.Overlay.ReturnFocusHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("ReturnFocusHandle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
	if h, err := popup.Overlay.ReturnFocusFallbackHandle(); err != nil || h != trigger.Handle() {
		t.Fatalf("ReturnFocusFallbackHandle = %#x err=%v, want %#x", h, err, trigger.Handle())
	}
	triggerA11y, err := trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("attached trigger a11y = %+v err=%v", triggerA11y, err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != popup.Handle() {
		t.Fatalf("attached trigger relations = %+v err=%v, want controls=%#x", triggerRelations, err, popup.Handle())
	}

	// Runtime trigger/anchor wrappers revalidate through the controller.
	requireOK(t, popup.DetachTrigger(), "DetachTrigger")
	triggerA11y, err = trigger.A11y()
	if err != nil || triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("detached trigger a11y = %+v err=%v", triggerA11y, err)
	}
	triggerRelations, err = trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != 0 {
		t.Fatalf("detached trigger relations = %+v err=%v", triggerRelations, err)
	}
	requireStatus(t, popup.SetAnchor(cross), wenyi.StatusInvalidHandle)
	if h, err := popup.AnchorHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("failed SetAnchor mutated handle: %#x err=%v", h, err)
	}
	requireOK(t, popup.SetAnchor(nil), "SetAnchor(nil)")
	if h, err := popup.AnchorHandle(); err != nil || h != 0 {
		t.Fatalf("AnchorHandle after clear = %#x err=%v", h, err)
	}
	requireOK(t, popup.SetAnchor(anchor), "SetAnchor(anchor)")

	var nilPopup *Popup
	nilChecks := []struct {
		name string
		call func() error
	}{
		{"Show", nilPopup.Show},
		{"Hide", nilPopup.Hide},
		{"Dismiss", nilPopup.Dismiss},
		{"DismissWithReason", func() error {
			return nilPopup.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic)
		}},
		{"OpenState", func() error { _, err := nilPopup.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilPopup.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilPopup.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilPopup.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilPopup.OverlayInert(); return err }},
		{"SetAnchor", func() error { return nilPopup.SetAnchor(anchor) }},
		{"AnchorHandle", func() error { _, err := nilPopup.AnchorHandle(); return err }},
		{"AttachTrigger", func() error { return nilPopup.AttachTrigger(trigger) }},
		{"DetachTrigger", nilPopup.DetachTrigger},
		{"TriggerHandle", func() error { _, err := nilPopup.TriggerHandle(); return err }},
		{"OnDismissRequested", func() error {
			_, err := nilPopup.OnDismissRequested(func(wenyi.OverlayDismissReason) bool { return false })
			return err
		}},
		{"OnDismissed", func() error {
			_, err := nilPopup.OnDismissed(func(wenyi.OverlayDismissReason) {})
			return err
		}},
		{"OnTriggerChanged", func() error {
			_, err := nilPopup.OnTriggerChanged(func(uint64) {})
			return err
		}},
		{"OnOpened", func() error { _, err := nilPopup.OnOpened(func() {}); return err }},
		{"OnClosed", func() error { _, err := nilPopup.OnClosed(func() {}); return err }},
		{"OnShown", func() error { _, err := nilPopup.OnShown(func() {}); return err }},
		{"OnHidden", func() error { _, err := nilPopup.OnHidden(func() {}); return err }},
	}
	for _, tc := range nilChecks {
		if err := tc.call(); err == nil {
			t.Fatalf("nil Popup.%s should fail", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
}

func TestOverlayPlainRecipeDefaults(t *testing.T) {
	_, window, root := newTestWindow(t)
	p := PlainPalette()

	palette := p
	popup, err := NewPopup(root, PopupOptions{BaseOptions: BaseOptions{Palette: &palette}})
	if err != nil {
		t.Fatalf("default NewPopup: %v", err)
	}
	if popup.Style() != PlainPopupRecipe(p).Base || popup.TextStyle() != PlainPopupRecipe(p).Text {
		t.Fatal("default Popup did not use PlainPopupRecipe")
	}
	popupA11y, err := popup.A11y()
	if err != nil || popupA11y.Role != wenyi.A11yRoleGroup || popupA11y.Name != "" {
		t.Fatalf("default popup a11y = %+v err=%v", popupA11y, err)
	}
	requireOK(t, popup.Show(), "default Popup Show")
	requireOK(t, window.Commit(true), "Commit default Popup")
	popupComputed, err := popup.ComputedStyle()
	if err != nil || popupComputed.Background != p.Background ||
		popupComputed.BorderRadius != [4]float32{6, 6, 6, 6} ||
		popupComputed.Padding != [4]float32{12, 12, 12, 12} {
		t.Fatalf("default Popup computed style = %+v err=%v", popupComputed, err)
	}
	requireOK(t, popup.Hide(), "default Popup Hide")

	popover, err := NewPopover(root, PopoverOptions{BaseOptions: BaseOptions{Palette: &palette}})
	if err != nil {
		t.Fatalf("default NewPopover: %v", err)
	}
	if popover.Content.Style() != PlainPopoverRecipe(p).Base ||
		popover.Content.TextStyle() != PlainPopoverRecipe(p).Text {
		t.Fatal("default Popover content did not use PlainPopoverRecipe")
	}
	requireOK(t, popover.Show(), "default Popover Show")
	requireOK(t, window.Commit(true), "Commit default Popover")
	contentRect, err := popover.Content.Layout()
	if err != nil {
		t.Fatalf("default Popover content Layout: %v", err)
	}
	requireNear(t, contentRect.W, 220, "default Popover content width")
	pixel := capturePixel(t, window, int(contentRect.X)+3, int(contentRect.Y)+3)
	requireColorNear(t, pixel, p.Background, 1, "default Popover content pixel")
	requireOK(t, popover.Hide(), "default Popover Hide")
}

func TestPopupOverlayBehaviorEventsAndPixel(t *testing.T) {
	_, window, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(40).Top(40).Width(120).Height(32).
		Background(wenyi.RGB(220, 225, 230)), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("anchor: %v", err)
	}
	trigger, err := wenyi.NewButtonE(root, "Trigger", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(180).Top(40).Width(100).Height(32), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	popupBackground := wenyi.RGB(245, 246, 247)
	recipe := Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(240).
			Padding(10).
			Gap(6).
			Radius(4).
			Background(popupBackground).
			Border(1, wenyi.RGB(180, 185, 190)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 30, 40)).Wrap(true),
	}
	popup, err := NewPopup(root, PopupOptions{
		Anchor:              anchor,
		Trigger:             trigger,
		Placement:           wenyi.PopupPlacementBottomStart,
		OffsetX:             4,
		OffsetY:             6,
		CollisionPadding:    5,
		ArrowSize:           6,
		MatchAnchorWidth:    true,
		OverlayRTL:          true,
		OverlayZ:            120,
		CloseOnEscape:       true,
		CloseOnBackdrop:     true,
		CloseOnFocusLoss:    true,
		ScrollLock:          true,
		Modal:               true,
		FocusTrap:           true,
		ReturnFocus:         anchor,
		ReturnFocusFallback: trigger,
		Recipe:              &recipe,
		BaseOptions: BaseOptions{
			DebugName: "popup-behavior",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGroup,
				Name:        "Actions",
				Description: "Action list",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewPopup: %v", err)
	}

	var activated int
	child, err := NewButton(popup.Element, ButtonOptions{
		Label: "Apply",
		Recipe: &ButtonRecipe{Recipe: Recipe{
			Base: wenyi.NewStyle().Width(110).Height(30).Background(wenyi.RGB(80, 120, 180)).Radius(4),
			Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(255, 255, 255)),
		}},
	})
	if err != nil {
		t.Fatalf("popup child: %v", err)
	}
	childSub, err := child.OnActivate(func(wenyi.Event) { activated++ })
	if err != nil {
		t.Fatalf("child OnActivate: %v", err)
	}
	defer func() { _ = childSub.Close() }()

	if err := window.Commit(true); err != nil {
		t.Fatalf("initial Commit: %v", err)
	}
	if open, err := popup.OpenState(); err != nil || open {
		t.Fatalf("initial OpenState = %v err=%v, want false", open, err)
	}
	if layer, err := popup.OverlayLayer(); err != nil || layer.Rank != -1 ||
		layer.Flags&wenyi.OverlayLayerFlagOpen != 0 {
		t.Fatalf("initial OverlayLayer = %+v err=%v, want closed rank -1", layer, err)
	}

	var opened, closed, shown, hidden int
	openedSub, err := popup.OnOpened(func() { opened++ })
	if err != nil {
		t.Fatalf("OnOpened: %v", err)
	}
	closedSub, err := popup.OnClosed(func() { closed++ })
	if err != nil {
		t.Fatalf("OnClosed: %v", err)
	}
	shownSub, err := popup.OnShown(func() { shown++ })
	if err != nil {
		t.Fatalf("OnShown: %v", err)
	}
	hiddenSub, err := popup.OnHidden(func() { hidden++ })
	if err != nil {
		t.Fatalf("OnHidden: %v", err)
	}
	veto := true
	var requests []wenyi.OverlayDismissReason
	requestSub, err := popup.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
		requests = append(requests, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("OnDismissRequested: %v", err)
	}
	var dismissed []wenyi.OverlayDismissReason
	dismissedSub, err := popup.OnDismissed(func(reason wenyi.OverlayDismissReason) {
		dismissed = append(dismissed, reason)
	})
	if err != nil {
		t.Fatalf("OnDismissed: %v", err)
	}
	var triggerEvents []uint64
	triggerSub, err := popup.OnTriggerChanged(func(handle uint64) { triggerEvents = append(triggerEvents, handle) })
	if err != nil {
		t.Fatalf("OnTriggerChanged: %v", err)
	}
	if _, err := popup.OnDismissRequested(nil); err == nil {
		t.Fatal("OnDismissRequested(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	requireOK(t, popup.Show(), "popup Show")
	requireOK(t, window.Commit(true), "Commit shown popup")
	if open, err := popup.OpenState(); err != nil || !open {
		t.Fatalf("OpenState after Show = %v err=%v", open, err)
	}
	if opened != 1 || shown != 1 || closed != 0 || hidden != 0 {
		t.Fatalf("Show events opened=%d shown=%d closed=%d hidden=%d", opened, shown, closed, hidden)
	}
	popupA11y, err := popup.A11y()
	if err != nil || !popupA11y.HasFlag(wenyi.A11yFlagModal) {
		t.Fatalf("open modal popup a11y = %+v err=%v, want modal flag", popupA11y, err)
	}
	layer, err := popup.OverlayLayer()
	if err != nil {
		t.Fatalf("OverlayLayer: %v", err)
	}
	requiredLayerFlags := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
		wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if layer.Flags&requiredLayerFlags != requiredLayerFlags || layer.Component != popup.Handle() ||
		layer.TypeID != wenyi.TypePopup || layer.Anchor != anchor.Handle() ||
		layer.ReturnFocus != anchor.Handle() || layer.ReturnFocusFallback != trigger.Handle() ||
		layer.ZIndex != 120 || layer.Rank < 0 || layer.ScrollLockDepth != 1 ||
		layer.LastDismissReason != wenyi.OverlayDismissReasonNone {
		t.Fatalf("open popup layer = %+v", layer)
	}
	requiredPolicy := wenyi.OverlayDismissPolicyEscape | wenyi.OverlayDismissPolicyOutsidePointer |
		wenyi.OverlayDismissPolicyFocusLoss
	if layer.DismissPolicy&requiredPolicy != requiredPolicy {
		t.Fatalf("popup dismiss policy = %#x, want %#x", layer.DismissPolicy, requiredPolicy)
	}
	if inert, err := popup.OverlayInert(); err != nil || inert {
		t.Fatalf("topmost popup OverlayInert = %v err=%v, want false", inert, err)
	}
	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	placement, err := popup.OverlayPlacement()
	if err != nil {
		t.Fatalf("OverlayPlacement: %v", err)
	}
	if placement.Anchor != anchor.Handle() ||
		placement.RequestedPlacement != wenyi.PopupPlacementBottomStart ||
		placement.Generation == 0 {
		t.Fatalf("popup placement = %+v", placement)
	}
	requiredPlacementFlags := wenyi.OverlayPlacementFlagRTL |
		wenyi.OverlayPlacementFlagMatchWidth | wenyi.OverlayPlacementFlagArrow
	if placement.Flags&requiredPlacementFlags != requiredPlacementFlags {
		t.Fatalf("popup placement flags = %#x, want %#x", placement.Flags, requiredPlacementFlags)
	}
	requireNear(t, placement.Rect.W, anchorRect.W, "popup match-anchor width")
	requireNear(t, placement.ArrowRect.W, 6, "popup arrow width")
	requireNear(t, placement.CollisionPadding, 5, "popup collision padding")
	requireNear(t, placement.ArrowSize, 6, "popup arrow size")
	popupRect, err := popup.Layout()
	if err != nil || popupRect.W <= 0 || popupRect.H <= 0 {
		t.Fatalf("popup layout = %+v err=%v", popupRect, err)
	}
	childRect, err := child.Layout()
	if err != nil || childRect.W != 110 || childRect.H != 30 {
		t.Fatalf("popup child layout = %+v err=%v", childRect, err)
	}
	pixel := capturePixel(t, window, int(popupRect.X)+4, int(popupRect.Y)+4)
	requireColorNear(t, pixel, popupBackground, 1, "popup surface pixel")
	clickAt(t, window, childRect.X+childRect.W/2, childRect.Y+childRect.H/2)
	if activated != 1 {
		t.Fatalf("popup child activation count = %d, want 1", activated)
	}
	requireOK(t, window.Commit(true), "Commit after child click")

	if err := popup.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic); err != nil {
		t.Fatalf("vetoed DismissWithReason: %v", err)
	}
	if open, err := popup.OpenState(); err != nil || !open {
		t.Fatalf("vetoed dismissal changed open = %v err=%v", open, err)
	}
	if len(requests) != 1 || requests[0] != wenyi.OverlayDismissReasonProgrammatic ||
		len(dismissed) != 0 || closed != 0 || hidden != 0 {
		t.Fatalf("veto state requests=%v dismissed=%v closed=%d hidden=%d", requests, dismissed, closed, hidden)
	}
	requireStatus(t, popup.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	requireStatus(t, popup.DismissWithReason(wenyi.OverlayDismissReasonAncestorClose), wenyi.StatusInvalidArgument)
	if len(requests) != 1 {
		t.Fatalf("invalid reason reached request event: %v", requests)
	}
	veto = false
	requireOK(t, popup.DismissWithReason(wenyi.OverlayDismissReasonOutsidePointer), "allowed DismissWithReason")
	requireOK(t, window.Commit(true), "Commit dismissed popup")
	if open, err := popup.OpenState(); err != nil || open {
		t.Fatalf("OpenState after dismissal = %v err=%v", open, err)
	}
	if len(requests) != 2 || requests[1] != wenyi.OverlayDismissReasonOutsidePointer ||
		len(dismissed) != 1 || dismissed[0] != wenyi.OverlayDismissReasonOutsidePointer ||
		closed != 1 || hidden != 1 {
		t.Fatalf("dismiss state requests=%v dismissed=%v closed=%d hidden=%d", requests, dismissed, closed, hidden)
	}
	if reason, err := popup.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("LastDismissReason = %v err=%v", reason, err)
	}
	if triggerA11y, err := trigger.A11y(); err != nil || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("closed trigger a11y = %+v err=%v, want not expanded", triggerA11y, err)
	}
	if layer, err := popup.OverlayLayer(); err != nil || layer.Rank != -1 ||
		layer.ScrollLockDepth != 0 || layer.Flags&wenyi.OverlayLayerFlagOpen != 0 ||
		layer.LastDismissReason != wenyi.OverlayDismissReasonOutsidePointer {
		t.Fatalf("closed popup layer = %+v err=%v", layer, err)
	}

	requireOK(t, popup.Show(), "popup Show again")
	requireOK(t, window.Commit(true), "Commit shown again")
	requireOK(t, popup.Hide(), "popup Hide")
	requireOK(t, window.Commit(true), "Commit hidden")
	if open, err := popup.OpenState(); err != nil || open {
		t.Fatalf("OpenState after Hide = %v err=%v", open, err)
	}
	if opened != 2 || shown != 2 || closed != 2 || hidden != 2 || len(dismissed) != 1 {
		t.Fatalf("Hide events opened=%d shown=%d closed=%d hidden=%d dismissed=%v",
			opened, shown, closed, hidden, dismissed)
	}
	if len(requests) != 3 || requests[2] != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("Hide request reasons = %v, want third programmatic", requests)
	}

	requireOK(t, popup.Show(), "popup Show for Dismiss")
	requireOK(t, popup.Dismiss(), "popup Dismiss")
	if open, err := popup.OpenState(); err != nil || open {
		t.Fatalf("OpenState after Dismiss = %v err=%v", open, err)
	}
	if len(dismissed) != 2 || dismissed[1] != wenyi.OverlayDismissReasonProgrammatic ||
		opened != 3 || shown != 3 || closed != 3 || hidden != 3 {
		t.Fatalf("Dismiss state opened=%d shown=%d closed=%d hidden=%d dismissed=%v",
			opened, shown, closed, hidden, dismissed)
	}

	requireOK(t, popup.DetachTrigger(), "DetachTrigger")
	if len(triggerEvents) != 1 || triggerEvents[0] != 0 {
		t.Fatalf("trigger detach events = %#x, want [0]", triggerEvents)
	}

	for i, sub := range []*wenyi.Subscription{
		openedSub, closedSub, shownSub, hiddenSub, requestSub, dismissedSub, triggerSub,
	} {
		if sub == nil || !sub.Active() {
			t.Fatalf("popup subscription %d inactive before Close", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("popup subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("popup subscription %d still active", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("popup subscription %d second Close: %v", i, err)
		}
	}
	openedCount, shownCount := opened, shown
	requireOK(t, popup.Show(), "post-close Show")
	requireOK(t, popup.Hide(), "post-close Hide")
	if opened != openedCount || shown != shownCount {
		t.Fatalf("closed popup subscriptions fired: opened=%d shown=%d", opened, shown)
	}

	requireOK(t, window.Close(), "window Close")
	if err := popup.Show(); err == nil {
		t.Fatal("popup.Show after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := popup.OpenState(); err == nil {
		t.Fatal("popup.OpenState after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := popup.OnOpened(func() {}); err == nil {
		t.Fatal("popup.OnOpened after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
