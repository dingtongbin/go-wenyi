// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSheetValidationSidesGeometryEventsAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Sheet anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(300).Top(250).Width(100).Height(40).
		Background(wenyi.RGB(220, 225, 230)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("anchor: %v", err)
	}
	trigger, err := wenyi.NewButtonE(root, "Open sheet", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(20).Top(20).Width(110).Height(32).
		Background(wenyi.RGB(230, 225, 220)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "sheet-other", Show: false})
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

	if _, err := NewSheet(nil, SheetOptions{}); err == nil {
		t.Fatal("NewSheet(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	baseChildren := childCount(t, root)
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
		opts SheetOptions
		want wenyi.Status
	}{
		{"side", SheetOptions{Side: SheetSide(99)}, wenyi.StatusInvalidArgument},
		{"width negative", SheetOptions{Width: -1}, wenyi.StatusInvalidArgument},
		{"width NaN", SheetOptions{Width: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"height Inf", SheetOptions{Height: float32(math.Inf(1))}, wenyi.StatusInvalidArgument},
		{"offset NaN", SheetOptions{OffsetX: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"offset Inf", SheetOptions{OffsetY: float32(math.Inf(-1))}, wenyi.StatusInvalidArgument},
		{"title NUL", SheetOptions{Title: "bad\x00title"}, wenyi.StatusInvalidArgument},
		{"title utf8", SheetOptions{Title: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"description NUL", SheetOptions{Description: "bad\x00desc"}, wenyi.StatusInvalidArgument},
		{"overlay debug", SheetOptions{OverlayBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"content role", SheetOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"header debug", SheetOptions{HeaderBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"body role", SheetOptions{BodyBaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"footer debug", SheetOptions{FooterBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"title name utf8", SheetOptions{TitleBaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"description debug", SheetOptions{DescriptionBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"trigger cross", SheetOptions{Trigger: cross}, wenyi.StatusInvalidHandle},
		{"trigger foreign", SheetOptions{Trigger: foreign}, wenyi.StatusInvalidHandle},
		{"trigger stale", SheetOptions{Trigger: stale}, wenyi.StatusInvalidHandle},
		{"anchor cross", SheetOptions{Anchor: cross}, wenyi.StatusInvalidHandle},
		{"anchor foreign", SheetOptions{Anchor: foreign}, wenyi.StatusInvalidHandle},
		{"return focus cross", SheetOptions{ReturnFocus: cross}, wenyi.StatusInvalidHandle},
		{"fallback foreign", SheetOptions{ReturnFocusFallback: foreign}, wenyi.StatusInvalidHandle},
		{"invalid header style cleanup with attached trigger", SheetOptions{
			Trigger: trigger,
			HeaderBaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			},
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCases {
		if _, err := NewSheet(root, tc.opts); err == nil {
			t.Fatalf("NewSheet %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != baseChildren {
			t.Fatalf("failed NewSheet %s leaked parent nodes: %d -> %d", tc.name, baseChildren, got)
		}
	}
	triggerA11yAfter, err := trigger.A11y()
	if err != nil || triggerA11yAfter != triggerA11yBefore {
		t.Fatalf("failed NewSheet mutated trigger a11y: before=%+v after=%+v err=%v", triggerA11yBefore, triggerA11yAfter, err)
	}
	triggerRelationsAfter, err := trigger.A11yRelations()
	if err != nil || triggerRelationsAfter != triggerRelationsBefore {
		t.Fatalf("failed NewSheet mutated trigger relations: before=%+v after=%+v err=%v",
			triggerRelationsBefore, triggerRelationsAfter, err)
	}

	requireOK(t, window.Commit(true), "Commit anchor/trigger")
	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	requireNear(t, anchorRect.X, 300, "anchor X")
	requireNear(t, anchorRect.Y, 250, "anchor Y")
	requireNear(t, anchorRect.W, 100, "anchor W")
	requireNear(t, anchorRect.H, 40, "anchor H")

	sheetBg := wenyi.RGB(246, 247, 249)
	sheetRecipe := Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(240).
			Height(160).
			Padding(12).
			Gap(8).
			Background(sheetBg).
			Border(1, wenyi.RGB(180, 185, 190)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(24, 24, 27)).Wrap(true),
		States: StateStyles{
			Hover: wenyi.NewStyle().Background(wenyi.RGB(238, 240, 244)),
		},
	}
	cases := []struct {
		name      string
		side      SheetSide
		placement wenyi.PopupPlacement
		wantX     float32
		wantY     float32
		how       string
		reason    wenyi.OverlayDismissReason
	}{
		{"top", SheetTop, wenyi.PopupPlacementTopStart, anchorRect.X, anchorRect.Y - 4 - 180, "hide", wenyi.OverlayDismissReasonProgrammatic},
		{"right", SheetRight, wenyi.PopupPlacementRightStart, anchorRect.X + anchorRect.W + 4, anchorRect.Y, "dismiss", wenyi.OverlayDismissReasonEscape},
		{"bottom", SheetBottom, wenyi.PopupPlacementBottomStart, anchorRect.X, anchorRect.Y + anchorRect.H + 4, "dismiss", wenyi.OverlayDismissReasonOutsidePointer},
		{"left", SheetLeft, wenyi.PopupPlacementLeftStart, anchorRect.X - 4 - 280, anchorRect.Y, "dismiss", wenyi.OverlayDismissReasonProgrammatic},
	}
	for _, tc := range cases {
		opts := SheetOptions{
			Title:            "Sheet " + tc.name,
			Description:      "Sheet description " + tc.name,
			Side:             tc.side,
			Width:            280,
			Height:           180,
			Anchor:           anchor,
			Modal:            true,
			CloseOnEscape:    true,
			CloseOnBackdrop:  true,
			CloseOnFocusLoss: true,
			ScrollLock:       true,
			FocusTrap:        true,
			Recipe:           &sheetRecipe,
			OverlayBaseOptions: BaseOptions{
				DebugName: "sheet-overlay-" + tc.name,
			},
			HeaderBaseOptions: BaseOptions{
				DebugName: "sheet-header-" + tc.name,
			},
			BodyBaseOptions: BaseOptions{
				DebugName: "sheet-body-" + tc.name,
			},
			FooterBaseOptions: BaseOptions{
				DebugName: "sheet-footer-" + tc.name,
			},
			TitleBaseOptions: BaseOptions{
				DebugName: "sheet-title-" + tc.name,
			},
			DescriptionBaseOptions: BaseOptions{
				DebugName: "sheet-description-" + tc.name,
			},
		}
		if tc.side == SheetRight {
			opts.Trigger = trigger
		}
		sheet, err := NewSheet(root, opts)
		if err != nil {
			t.Fatalf("NewSheet %s: %v", tc.name, err)
		}
		if sheet == nil || sheet.Dialog == nil || sheet.Side != tc.side || sheet.Root == nil ||
			sheet.Overlay == nil || sheet.Popup == nil || sheet.Content == nil || sheet.Header == nil ||
			sheet.Body == nil || sheet.Footer == nil || sheet.Title == nil || sheet.Description == nil {
			t.Fatalf("Sheet %s fields incomplete: %+v", tc.name, sheet)
		}
		if sheet.Root != sheet.Popup.Element || sheet.Overlay != sheet.Popup.Overlay {
			t.Fatalf("Sheet %s aliases mismatch", tc.name)
		}
		requireAlive(t, sheet.Root, wenyi.TypePopup, root, "Sheet.Root")
		requireAlive(t, sheet.Content, testTypeContainer, sheet.Root, "Sheet.Content")
		requireAlive(t, sheet.Header, testTypeColumn, sheet.Content, "Sheet.Header")
		requireAlive(t, sheet.Body, testTypeContainer, sheet.Content, "Sheet.Body")
		requireAlive(t, sheet.Footer, testTypeRow, sheet.Content, "Sheet.Footer")
		requireAlive(t, sheet.Title, testTypeText, sheet.Header, "Sheet.Title")
		requireAlive(t, sheet.Description, testTypeText, sheet.Header, "Sheet.Description")
		if sheet.Root.DebugName() != "sheet-overlay-"+tc.name ||
			sheet.Header.DebugName() != "sheet-header-"+tc.name ||
			sheet.Body.DebugName() != "sheet-body-"+tc.name ||
			sheet.Footer.DebugName() != "sheet-footer-"+tc.name ||
			sheet.Title.DebugName() != "sheet-title-"+tc.name ||
			sheet.Description.DebugName() != "sheet-description-"+tc.name {
			t.Fatalf("Sheet %s debug names not applied", tc.name)
		}
		if sheet.Title.Text() != opts.Title || sheet.Description.Text() != opts.Description ||
			!sheet.Title.Visible() || !sheet.Description.Visible() {
			t.Fatalf("Sheet %s title/description mismatch", tc.name)
		}
		requireStateStyleInstalled(t, sheet.Content, wenyi.StateHover, true)

		rootA11y, err := sheet.Root.A11y()
		if err != nil || rootA11y.Role != wenyi.A11yRoleDialog || rootA11y.Name != opts.Title ||
			rootA11y.Description != opts.Description || !rootA11y.HasFlag(wenyi.A11yFlagModal) {
			t.Fatalf("Sheet %s root a11y = %+v err=%v", tc.name, rootA11y, err)
		}
		relations, err := sheet.Root.A11yRelations()
		if err != nil || relations.LabelledBy != sheet.Title.Handle() ||
			relations.DescribedBy != sheet.Description.Handle() {
			t.Fatalf("Sheet %s root relations = %+v err=%v", tc.name, relations, err)
		}
		if h, err := sheet.AnchorHandle(); err != nil || h != anchor.Handle() {
			t.Fatalf("Sheet %s AnchorHandle = %#x err=%v, want %#x", tc.name, h, err, anchor.Handle())
		}
		if tc.side == SheetRight {
			triggerA11y, err := trigger.A11y()
			if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) ||
				triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
				t.Fatalf("Sheet trigger a11y = %+v err=%v", triggerA11y, err)
			}
			triggerRelations, err := trigger.A11yRelations()
			if err != nil || triggerRelations.Controls != sheet.Root.Handle() {
				t.Fatalf("Sheet trigger relations = %+v err=%v", triggerRelations, err)
			}
			if h, err := sheet.TriggerHandle(); err != nil || h != trigger.Handle() {
				t.Fatalf("Sheet TriggerHandle = %#x err=%v, want %#x", h, err, trigger.Handle())
			}
		}

		var opened, closed, shown, hidden int
		var requests, dismissed []wenyi.OverlayDismissReason
		openedSub, err := sheet.OnOpened(func() { opened++ })
		if err != nil {
			t.Fatalf("Sheet %s OnOpened: %v", tc.name, err)
		}
		closedSub, err := sheet.OnClosed(func() { closed++ })
		if err != nil {
			t.Fatalf("Sheet %s OnClosed: %v", tc.name, err)
		}
		shownSub, err := sheet.OnShown(func() { shown++ })
		if err != nil {
			t.Fatalf("Sheet %s OnShown: %v", tc.name, err)
		}
		hiddenSub, err := sheet.OnHidden(func() { hidden++ })
		if err != nil {
			t.Fatalf("Sheet %s OnHidden: %v", tc.name, err)
		}
		requestSub, err := sheet.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
			requests = append(requests, reason)
			return false
		})
		if err != nil {
			t.Fatalf("Sheet %s OnDismissRequested: %v", tc.name, err)
		}
		dismissedSub, err := sheet.OnDismissed(func(reason wenyi.OverlayDismissReason) {
			dismissed = append(dismissed, reason)
		})
		if err != nil {
			t.Fatalf("Sheet %s OnDismissed: %v", tc.name, err)
		}

		bodyChild, err := NewButton(sheet.Body, ButtonOptions{
			Label: "Sheet action",
			Recipe: &ButtonRecipe{Recipe: Recipe{
				Base: wenyi.NewStyle().Width(120).Height(28).Background(wenyi.RGB(90, 120, 160)).Radius(4),
				Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(255, 255, 255)),
			}},
		})
		if err != nil {
			t.Fatalf("Sheet %s body child: %v", tc.name, err)
		}
		requireAlive(t, bodyChild, testTypeButton, sheet.Body, "Sheet.Body child")

		if tc.side == SheetRight {
			requireOK(t, window.Commit(true), "Commit Sheet trigger fixture")
			triggerRect, err := trigger.Layout()
			if err != nil {
				t.Fatalf("Sheet trigger Layout: %v", err)
			}
			clickAt(t, window, triggerRect.X+triggerRect.W/2, triggerRect.Y+triggerRect.H/2)
			if open, err := sheet.OpenState(); err != nil || !open {
				t.Fatalf("Sheet %s trigger click OpenState = %v err=%v", tc.name, open, err)
			}
		} else {
			requireOK(t, sheet.Show(), "Sheet "+tc.name+" Show")
		}
		requireOK(t, window.Commit(true), "Commit Sheet "+tc.name)
		if open, err := sheet.OpenState(); err != nil || !open {
			t.Fatalf("Sheet %s OpenState = %v err=%v", tc.name, open, err)
		}
		if opened != 1 || shown != 1 || closed != 0 || hidden != 0 {
			t.Fatalf("Sheet %s open events opened=%d shown=%d closed=%d hidden=%d",
				tc.name, opened, shown, closed, hidden)
		}
		layer, err := sheet.OverlayLayer()
		if err != nil {
			t.Fatalf("Sheet %s OverlayLayer: %v", tc.name, err)
		}
		requiredFlags := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
			wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
			wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
		if layer.Flags&requiredFlags != requiredFlags || layer.Component != sheet.Root.Handle() ||
			layer.Anchor != anchor.Handle() || layer.Rank < 0 || layer.ScrollLockDepth != 1 {
			t.Fatalf("Sheet %s open layer = %+v", tc.name, layer)
		}
		placement, err := sheet.OverlayPlacement()
		if err != nil {
			t.Fatalf("Sheet %s OverlayPlacement: %v", tc.name, err)
		}
		if placement.Anchor != anchor.Handle() || placement.RequestedPlacement != tc.placement ||
			placement.Generation == 0 {
			t.Fatalf("Sheet %s placement = %+v", tc.name, placement)
		}
		requireNear(t, placement.Rect.X, tc.wantX, "Sheet "+tc.name+" placement X")
		requireNear(t, placement.Rect.Y, tc.wantY, "Sheet "+tc.name+" placement Y")
		requireNear(t, placement.Rect.W, 280, "Sheet "+tc.name+" placement W")
		requireNear(t, placement.Rect.H, 180, "Sheet "+tc.name+" placement H")
		contentRect, err := sheet.Content.Layout()
		if err != nil {
			t.Fatalf("Sheet %s content Layout: %v", tc.name, err)
		}
		requireNear(t, contentRect.W, 280, "Sheet "+tc.name+" content W")
		requireNear(t, contentRect.H, 180, "Sheet "+tc.name+" content H")
		pixel := capturePixel(t, window, int(contentRect.X)+3, int(contentRect.Y)+3)
		requireColorNear(t, pixel, sheetBg, 1, "Sheet "+tc.name+" content pixel")
		childRect, err := bodyChild.Layout()
		if err != nil || childRect.W != 120 || childRect.H != 28 {
			t.Fatalf("Sheet %s body child layout = %+v err=%v", tc.name, childRect, err)
		}

		if tc.how == "hide" {
			requireOK(t, sheet.Hide(), "Sheet "+tc.name+" Hide")
		} else {
			requireOK(t, sheet.DismissWithReason(tc.reason), "Sheet "+tc.name+" DismissWithReason")
		}
		requireOK(t, window.Commit(true), "Commit closed Sheet "+tc.name)
		if open, err := sheet.OpenState(); err != nil || open {
			t.Fatalf("Sheet %s OpenState after close = %v err=%v", tc.name, open, err)
		}
		if opened != 1 || shown != 1 || closed != 1 || hidden != 1 {
			t.Fatalf("Sheet %s close events opened=%d shown=%d closed=%d hidden=%d",
				tc.name, opened, shown, closed, hidden)
		}
		if len(requests) != 1 || requests[0] != tc.reason {
			t.Fatalf("Sheet %s requests = %v, want [%v]", tc.name, requests, tc.reason)
		}
		if tc.how == "hide" {
			if len(dismissed) != 0 {
				t.Fatalf("Sheet %s Hide emitted dismissed = %v", tc.name, dismissed)
			}
		} else if len(dismissed) != 1 || dismissed[0] != tc.reason {
			t.Fatalf("Sheet %s dismissed = %v, want [%v]", tc.name, dismissed, tc.reason)
		}
		if reason, err := sheet.LastDismissReason(); err != nil || reason != tc.reason {
			t.Fatalf("Sheet %s LastDismissReason = %v err=%v, want %v", tc.name, reason, err, tc.reason)
		}
		closedLayer, err := sheet.OverlayLayer()
		if err != nil || closedLayer.Rank != -1 || closedLayer.ScrollLockDepth != 0 ||
			closedLayer.Flags&wenyi.OverlayLayerFlagOpen != 0 {
			t.Fatalf("Sheet %s closed layer = %+v err=%v", tc.name, closedLayer, err)
		}

		for i, sub := range []*wenyi.Subscription{
			openedSub, closedSub, shownSub, hiddenSub, requestSub, dismissedSub,
		} {
			if err := sub.Close(); err != nil {
				t.Fatalf("Sheet %s subscription %d Close: %v", tc.name, i, err)
			}
			if sub.Active() {
				t.Fatalf("Sheet %s subscription %d still active", tc.name, i)
			}
		}
		requireOK(t, sheet.Root.Destroy(), "destroy Sheet "+tc.name)
		if sheet.Root.Valid() {
			t.Fatalf("Sheet %s root still valid after Destroy", tc.name)
		}
		if err := sheet.Show(); err == nil {
			t.Fatalf("Sheet %s Show after destroy should fail", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
		if got := childCount(t, root); got != baseChildren {
			t.Fatalf("Sheet %s destroy leaked nodes: %d -> %d", tc.name, baseChildren, got)
		}
		if tc.side == SheetRight {
			triggerA11y, err := trigger.A11y()
			if err != nil || triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
				t.Fatalf("destroyed Sheet did not clear trigger a11y: %+v err=%v", triggerA11y, err)
			}
			if relations, err := trigger.A11yRelations(); err != nil || relations.Controls != 0 {
				t.Fatalf("destroyed Sheet did not clear trigger controls: %+v err=%v", relations, err)
			}
		}
	}
}

func TestSheetDefaultsAnchorNilAndNilWrapper(t *testing.T) {
	_, window, root := newTestWindow(t)

	sheet, err := NewSheet(root, SheetOptions{
		Title: "Default right sheet",
		Side:  SheetRight,
	})
	if err != nil {
		t.Fatalf("NewSheet default: %v", err)
	}
	if sheet.Side != SheetRight || sheet.Description.Visible() {
		t.Fatalf("default sheet side/description visibility = %v/%v", sheet.Side, sheet.Description.Visible())
	}
	if h, err := sheet.AnchorHandle(); err != nil || h != root.Handle() {
		t.Fatalf("default Sheet AnchorHandle = %#x err=%v, want parent %#x", h, err, root.Handle())
	}
	rootA11y, err := sheet.Root.A11y()
	if err != nil || rootA11y.Role != wenyi.A11yRoleDialog || rootA11y.Name != "Default right sheet" {
		t.Fatalf("default sheet root a11y = %+v err=%v", rootA11y, err)
	}
	relations, err := sheet.Root.A11yRelations()
	if err != nil || relations.LabelledBy != sheet.Title.Handle() || relations.DescribedBy != 0 {
		t.Fatalf("default sheet relations = %+v err=%v", relations, err)
	}
	requireOK(t, sheet.Show(), "default Sheet Show")
	requireOK(t, window.Commit(true), "Commit default Sheet")
	placement, err := sheet.OverlayPlacement()
	if err != nil {
		t.Fatalf("default Sheet OverlayPlacement: %v", err)
	}
	if placement.Anchor != root.Handle() || placement.RequestedPlacement != wenyi.PopupPlacementRightStart {
		t.Fatalf("default Sheet placement = %+v", placement)
	}
	contentRect, err := sheet.Content.Layout()
	if err != nil {
		t.Fatalf("default Sheet content Layout: %v", err)
	}
	requireNear(t, contentRect.W, 320, "default right sheet width")
	requireNear(t, contentRect.H, 360, "default right sheet height")
	requireFloatNear(t, float64(placement.Rect.X+placement.Rect.W), 800, "default right sheet right edge")
	requireFloatNear(t, float64(placement.Rect.Y), 0, "default right sheet top edge")
	requireOK(t, sheet.DismissWithReason(wenyi.OverlayDismissReasonEscape), "default Sheet dismiss")

	var nilSheet *Sheet
	nilChecks := []struct {
		name string
		call func() error
	}{
		{"Show", nilSheet.Show},
		{"Hide", nilSheet.Hide},
		{"Dismiss", nilSheet.Dismiss},
		{"DismissWithReason", func() error {
			return nilSheet.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic)
		}},
		{"OpenState", func() error { _, err := nilSheet.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilSheet.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilSheet.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilSheet.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilSheet.OverlayInert(); return err }},
		{"SetAnchor", func() error { return nilSheet.SetAnchor(root) }},
		{"AnchorHandle", func() error { _, err := nilSheet.AnchorHandle(); return err }},
		{"AttachTrigger", func() error { return nilSheet.AttachTrigger(root) }},
		{"DetachTrigger", nilSheet.DetachTrigger},
		{"TriggerHandle", func() error { _, err := nilSheet.TriggerHandle(); return err }},
		{"OnOpened", func() error { _, err := nilSheet.OnOpened(func() {}); return err }},
		{"OnClosed", func() error { _, err := nilSheet.OnClosed(func() {}); return err }},
		{"OnShown", func() error { _, err := nilSheet.OnShown(func() {}); return err }},
		{"OnHidden", func() error { _, err := nilSheet.OnHidden(func() {}); return err }},
		{"OnDismissed", func() error {
			_, err := nilSheet.OnDismissed(func(wenyi.OverlayDismissReason) {})
			return err
		}},
		{"OnDismissRequested", func() error {
			_, err := nilSheet.OnDismissRequested(func(wenyi.OverlayDismissReason) bool { return false })
			return err
		}},
	}
	for _, tc := range nilChecks {
		if err := tc.call(); err == nil {
			t.Fatalf("nil Sheet.%s should fail", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	zero := &Sheet{}
	if err := zero.Show(); err == nil {
		t.Fatal("zero Sheet.Show should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireOK(t, window.Close(), "window Close")
	if err := sheet.Show(); err == nil {
		t.Fatal("Sheet.Show after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
