// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDialogValidationCompositionA11yEventsAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)

	trigger, err := wenyi.NewButtonE(root, "Open dialog", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(30).Top(30).Width(120).Height(34).
		Background(wenyi.RGB(220, 225, 230)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("trigger: %v", err)
	}
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "dialog-other", Show: false})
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

	if _, err := NewDialog(nil, DialogOptions{Title: "x"}); err == nil {
		t.Fatal("NewDialog(nil parent) should fail")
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
		opts DialogOptions
		want wenyi.Status
	}{
		{"title NUL", DialogOptions{Title: "bad\x00title"}, wenyi.StatusInvalidArgument},
		{"title utf8", DialogOptions{Title: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"description NUL", DialogOptions{Description: "bad\x00desc"}, wenyi.StatusInvalidArgument},
		{"overlay role", DialogOptions{OverlayBaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"overlay debug", DialogOptions{OverlayBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"content debug", DialogOptions{BaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"header role", DialogOptions{HeaderBaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"body debug", DialogOptions{BodyBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"footer name utf8", DialogOptions{FooterBaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"title role", DialogOptions{TitleBaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"description debug", DialogOptions{DescriptionBaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"trigger cross", DialogOptions{Trigger: cross}, wenyi.StatusInvalidHandle},
		{"trigger foreign", DialogOptions{Trigger: foreign}, wenyi.StatusInvalidHandle},
		{"trigger stale", DialogOptions{Trigger: stale}, wenyi.StatusInvalidHandle},
		{"anchor cross", DialogOptions{Anchor: cross}, wenyi.StatusInvalidHandle},
		{"return focus cross", DialogOptions{ReturnFocus: cross}, wenyi.StatusInvalidHandle},
		{"fallback foreign", DialogOptions{ReturnFocusFallback: foreign}, wenyi.StatusInvalidHandle},
		{"invalid title style cleanup with attached trigger", DialogOptions{
			Trigger: trigger,
			TitleBaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			},
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCases {
		if _, err := NewDialog(root, tc.opts); err == nil {
			t.Fatalf("NewDialog %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewDialog %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
	}
	triggerA11yAfter, err := trigger.A11y()
	if err != nil || triggerA11yAfter != triggerA11yBefore {
		t.Fatalf("failed NewDialog mutated trigger a11y: before=%+v after=%+v err=%v", triggerA11yBefore, triggerA11yAfter, err)
	}
	triggerRelationsAfter, err := trigger.A11yRelations()
	if err != nil || triggerRelationsAfter != triggerRelationsBefore {
		t.Fatalf("failed NewDialog mutated trigger relations: before=%+v after=%+v err=%v",
			triggerRelationsBefore, triggerRelationsAfter, err)
	}

	contentBase := wenyi.RGB(248, 249, 250)
	contentRecipe := Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(320).
			Padding(14).
			Gap(10).
			Radius(6).
			Background(contentBase).
			Border(1, wenyi.RGB(180, 185, 190)),
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(24, 24, 27)).Wrap(true),
		States: StateStyles{
			Hover: wenyi.NewStyle().Background(wenyi.RGB(240, 242, 245)),
		},
	}
	titleStyle := wenyi.NewStyle().WidthPercent(100).Margin(0)
	titleTextStyle := wenyi.NewTextStyle().Size(20).FontWeight(700).Color(wenyi.RGB(15, 23, 42))
	descriptionStyle := wenyi.NewStyle().WidthPercent(100)
	descriptionTextStyle := wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(100, 116, 139))
	headerStyle := wenyi.NewStyle().Display(wenyi.DisplayColumn).WidthPercent(100).Gap(4)

	dialog, err := NewDialog(root, DialogOptions{
		Title:            "Delete project",
		Description:      "This action cannot be undone.",
		Trigger:          trigger,
		Modal:            true,
		CloseOnEscape:    true,
		CloseOnBackdrop:  true,
		CloseOnFocusLoss: true,
		ScrollLock:       true,
		FocusTrap:        true,
		Recipe:           &contentRecipe,
		OverlayBaseOptions: BaseOptions{
			DebugName: "dialog-overlay",
		},
		HeaderBaseOptions: BaseOptions{
			DebugName: "dialog-header",
			Style:     &headerStyle,
		},
		BodyBaseOptions: BaseOptions{
			DebugName: "dialog-body",
		},
		FooterBaseOptions: BaseOptions{
			DebugName: "dialog-footer",
		},
		TitleBaseOptions: BaseOptions{
			DebugName: "dialog-title",
			Style:     &titleStyle,
			TextStyle: &titleTextStyle,
		},
		DescriptionBaseOptions: BaseOptions{
			DebugName: "dialog-description",
			Style:     &descriptionStyle,
			TextStyle: &descriptionTextStyle,
		},
	})
	if err != nil {
		t.Fatalf("NewDialog valid: %v", err)
	}
	if dialog == nil || dialog.Root == nil || dialog.Overlay == nil || dialog.Popup == nil ||
		dialog.Content == nil || dialog.Header == nil || dialog.Body == nil ||
		dialog.Footer == nil || dialog.Title == nil || dialog.Description == nil {
		t.Fatalf("Dialog fields incomplete: %+v", dialog)
	}
	if dialog.Root != dialog.Popup.Element || dialog.Overlay != dialog.Popup.Overlay {
		t.Fatal("Dialog root/overlay aliases do not match embedded Popup")
	}
	requireAlive(t, dialog.Root, wenyi.TypePopup, root, "Dialog.Root")
	requireAlive(t, dialog.Content, testTypeContainer, dialog.Root, "Dialog.Content")
	requireAlive(t, dialog.Header, testTypeColumn, dialog.Content, "Dialog.Header")
	requireAlive(t, dialog.Body, testTypeContainer, dialog.Content, "Dialog.Body")
	requireAlive(t, dialog.Footer, testTypeRow, dialog.Content, "Dialog.Footer")
	requireAlive(t, dialog.Title, testTypeText, dialog.Header, "Dialog.Title")
	requireAlive(t, dialog.Description, testTypeText, dialog.Header, "Dialog.Description")
	if dialog.Content.Style() != contentRecipe.Base || dialog.Title.Style() != titleStyle ||
		dialog.Title.TextStyle() != titleTextStyle || dialog.Description.Style() != descriptionStyle ||
		dialog.Description.TextStyle() != descriptionTextStyle || dialog.Header.Style() != headerStyle {
		t.Fatal("Dialog part recipes/overrides were not applied")
	}
	if dialog.Root.DebugName() != "dialog-overlay" || dialog.Header.DebugName() != "dialog-header" ||
		dialog.Body.DebugName() != "dialog-body" || dialog.Footer.DebugName() != "dialog-footer" ||
		dialog.Title.DebugName() != "dialog-title" || dialog.Description.DebugName() != "dialog-description" {
		t.Fatal("Dialog part debug names were not applied")
	}
	if dialog.Title.Text() != "Delete project" || dialog.Description.Text() != "This action cannot be undone." ||
		!dialog.Title.Visible() || !dialog.Description.Visible() {
		t.Fatalf("Dialog title/description = %q/%q visible=%v/%v",
			dialog.Title.Text(), dialog.Description.Text(), dialog.Title.Visible(), dialog.Description.Visible())
	}
	requireStateStyleInstalled(t, dialog.Content, wenyi.StateHover, true)
	rootA11y, err := dialog.Root.A11y()
	if err != nil {
		t.Fatalf("root A11y: %v", err)
	}
	if rootA11y.Role != wenyi.A11yRoleDialog || rootA11y.Name != "Delete project" ||
		rootA11y.Description != "This action cannot be undone." ||
		!rootA11y.HasFlag(wenyi.A11yFlagModal) {
		t.Fatalf("dialog root a11y = %+v", rootA11y)
	}
	relations, err := dialog.Root.A11yRelations()
	if err != nil || relations.LabelledBy != dialog.Title.Handle() ||
		relations.DescribedBy != dialog.Description.Handle() {
		t.Fatalf("dialog root relations = %+v err=%v", relations, err)
	}
	titleA11y, err := dialog.Title.A11y()
	if err != nil || titleA11y.Role != wenyi.A11yRoleLabel || titleA11y.Name != "Delete project" {
		t.Fatalf("dialog title a11y = %+v err=%v", titleA11y, err)
	}
	triggerA11y, err := trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("dialog trigger a11y = %+v err=%v", triggerA11y, err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != dialog.Root.Handle() {
		t.Fatalf("dialog trigger relations = %+v err=%v", triggerRelations, err)
	}

	var activated int
	bodyChild, err := NewButton(dialog.Body, ButtonOptions{
		Label: "Confirm",
		Recipe: &ButtonRecipe{Recipe: Recipe{
			Base: wenyi.NewStyle().Width(110).Height(32).Background(wenyi.RGB(80, 120, 180)).Radius(4),
			Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(255, 255, 255)),
		}},
	})
	if err != nil {
		t.Fatalf("body child NewButton: %v", err)
	}
	childSub, err := bodyChild.OnActivate(func(wenyi.Event) { activated++ })
	if err != nil {
		t.Fatalf("body child OnActivate: %v", err)
	}
	defer func() { _ = childSub.Close() }()
	requireAlive(t, bodyChild, testTypeButton, dialog.Body, "Dialog.Body child")

	var opened, closed, shown, hidden int
	openedSub, err := dialog.OnOpened(func() { opened++ })
	if err != nil {
		t.Fatalf("Dialog.OnOpened: %v", err)
	}
	closedSub, err := dialog.OnClosed(func() { closed++ })
	if err != nil {
		t.Fatalf("Dialog.OnClosed: %v", err)
	}
	shownSub, err := dialog.OnShown(func() { shown++ })
	if err != nil {
		t.Fatalf("Dialog.OnShown: %v", err)
	}
	hiddenSub, err := dialog.OnHidden(func() { hidden++ })
	if err != nil {
		t.Fatalf("Dialog.OnHidden: %v", err)
	}
	veto := true
	var requests []wenyi.OverlayDismissReason
	requestSub, err := dialog.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
		requests = append(requests, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("Dialog.OnDismissRequested: %v", err)
	}
	var dismissed []wenyi.OverlayDismissReason
	dismissedSub, err := dialog.OnDismissed(func(reason wenyi.OverlayDismissReason) {
		dismissed = append(dismissed, reason)
	})
	if err != nil {
		t.Fatalf("Dialog.OnDismissed: %v", err)
	}
	if _, err := dialog.OnDismissRequested(nil); err == nil {
		t.Fatal("Dialog.OnDismissRequested(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	requireOK(t, dialog.Show(), "Dialog.Show")
	requireOK(t, window.Commit(true), "Commit dialog")
	if open, err := dialog.OpenState(); err != nil || !open {
		t.Fatalf("Dialog.OpenState = %v err=%v", open, err)
	}
	if opened != 1 || shown != 1 || closed != 0 || hidden != 0 {
		t.Fatalf("dialog show events opened=%d shown=%d closed=%d hidden=%d", opened, shown, closed, hidden)
	}
	layer, err := dialog.OverlayLayer()
	if err != nil {
		t.Fatalf("dialog OverlayLayer: %v", err)
	}
	requiredLayerFlags := wenyi.OverlayLayerFlagOpen | wenyi.OverlayLayerFlagModal |
		wenyi.OverlayLayerFlagFocusTrap | wenyi.OverlayLayerFlagScrollLock |
		wenyi.OverlayLayerFlagTopmost | wenyi.OverlayLayerFlagTopScrollLock
	if layer.Flags&requiredLayerFlags != requiredLayerFlags || layer.Component != dialog.Root.Handle() ||
		layer.Anchor != root.Handle() || layer.Rank < 0 {
		t.Fatalf("dialog layer = %+v", layer)
	}
	placement, err := dialog.OverlayPlacement()
	if err != nil {
		t.Fatalf("dialog OverlayPlacement: %v", err)
	}
	if placement.Anchor != root.Handle() || placement.RequestedPlacement != wenyi.PopupPlacementCenter ||
		placement.Generation == 0 {
		t.Fatalf("dialog placement = %+v", placement)
	}
	contentRect, err := dialog.Content.Layout()
	if err != nil {
		t.Fatalf("dialog content Layout: %v", err)
	}
	if math.Abs(float64(contentRect.W-320)) > 0.05 || contentRect.H <= 0 {
		t.Fatalf("dialog content layout = %+v", contentRect)
	}
	popupRect, err := dialog.Root.Layout()
	if err != nil {
		t.Fatalf("dialog root Layout: %v", err)
	}
	requireFloatNear(t, float64(popupRect.X+popupRect.W/2), 400, "dialog horizontal center")
	requireFloatNear(t, float64(popupRect.Y+popupRect.H/2), 300, "dialog vertical center")
	requireFloatNear(t, float64(popupRect.W), 320, "dialog root width")
	childRect, err := bodyChild.Layout()
	if err != nil || childRect.W != 110 || childRect.H != 32 {
		t.Fatalf("dialog body child layout = %+v err=%v", childRect, err)
	}
	pixel := capturePixel(t, window, int(contentRect.X)+3, int(contentRect.Y)+3)
	requireColorNear(t, pixel, contentBase, 1, "dialog content pixel")
	clickAt(t, window, childRect.X+childRect.W/2, childRect.Y+childRect.H/2)
	if activated != 1 {
		t.Fatalf("dialog body child activation = %d, want 1", activated)
	}
	requireOK(t, window.Commit(true), "Commit after dialog child click")

	// Veto retains the dialog, then explicit Escape close dismisses it.
	requireOK(t, dialog.DismissWithReason(wenyi.OverlayDismissReasonEscape), "vetoed dialog dismissal")
	if open, err := dialog.OpenState(); err != nil || !open {
		t.Fatalf("vetoed dialog open state = %v err=%v", open, err)
	}
	if len(requests) != 1 || requests[0] != wenyi.OverlayDismissReasonEscape || len(dismissed) != 0 {
		t.Fatalf("dialog veto requests=%v dismissed=%v", requests, dismissed)
	}
	veto = false
	requireOK(t, dialog.DismissWithReason(wenyi.OverlayDismissReasonEscape), "dialog Escape dismissal")
	requireOK(t, window.Commit(true), "Commit dismissed dialog")
	if open, err := dialog.OpenState(); err != nil || open {
		t.Fatalf("dismissed dialog open state = %v err=%v", open, err)
	}
	if len(requests) != 2 || len(dismissed) != 1 || dismissed[0] != wenyi.OverlayDismissReasonEscape ||
		closed != 1 || hidden != 1 {
		t.Fatalf("dialog dismissal requests=%v dismissed=%v closed=%d hidden=%d",
			requests, dismissed, closed, hidden)
	}
	if reason, err := dialog.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("dialog LastDismissReason = %v err=%v", reason, err)
	}
	if triggerA11y, err := trigger.A11y(); err != nil || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("closed dialog trigger a11y = %+v err=%v", triggerA11y, err)
	}

	requireOK(t, dialog.Show(), "Dialog.Show again")
	requireOK(t, window.Commit(true), "Commit dialog shown again")
	requireOK(t, dialog.Hide(), "Dialog.Hide")
	requireOK(t, window.Commit(true), "Commit hidden dialog")
	if open, err := dialog.OpenState(); err != nil || open {
		t.Fatalf("hidden dialog open state = %v err=%v", open, err)
	}
	if opened != 2 || shown != 2 || closed != 2 || hidden != 2 || len(dismissed) != 1 {
		t.Fatalf("dialog hide events opened=%d shown=%d closed=%d hidden=%d dismissed=%v",
			opened, shown, closed, hidden, dismissed)
	}

	for i, sub := range []*wenyi.Subscription{
		openedSub, closedSub, shownSub, hiddenSub, requestSub, dismissedSub,
	} {
		if err := sub.Close(); err != nil {
			t.Fatalf("dialog subscription %d Close: %v", i, err)
		}
		if sub.Active() || sub.Handle() != 0 || sub.Target() != 0 {
			t.Fatalf("dialog subscription %d still active", i)
		}
		if err := sub.Close(); err != nil {
			t.Fatalf("dialog subscription %d second Close: %v", i, err)
		}
	}
	openedCount, shownCount := opened, shown
	requireOK(t, dialog.Show(), "post-close dialog Show")
	requireOK(t, dialog.Hide(), "post-close dialog Hide")
	if opened != openedCount || shown != shownCount {
		t.Fatalf("closed dialog subscriptions fired: opened=%d shown=%d", opened, shown)
	}

	var nilDialog *Dialog
	nilChecks := []struct {
		name string
		call func() error
	}{
		{"Show", nilDialog.Show},
		{"Hide", nilDialog.Hide},
		{"Dismiss", nilDialog.Dismiss},
		{"DismissWithReason", func() error {
			return nilDialog.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic)
		}},
		{"OpenState", func() error { _, err := nilDialog.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilDialog.OverlayLayer(); return err }},
		{"OverlayPlacement", func() error { _, err := nilDialog.OverlayPlacement(); return err }},
		{"LastDismissReason", func() error { _, err := nilDialog.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilDialog.OverlayInert(); return err }},
		{"SetAnchor", func() error { return nilDialog.SetAnchor(trigger) }},
		{"AnchorHandle", func() error { _, err := nilDialog.AnchorHandle(); return err }},
		{"AttachTrigger", func() error { return nilDialog.AttachTrigger(trigger) }},
		{"DetachTrigger", nilDialog.DetachTrigger},
		{"TriggerHandle", func() error { _, err := nilDialog.TriggerHandle(); return err }},
		{"OnOpened", func() error { _, err := nilDialog.OnOpened(func() {}); return err }},
		{"OnClosed", func() error { _, err := nilDialog.OnClosed(func() {}); return err }},
		{"OnShown", func() error { _, err := nilDialog.OnShown(func() {}); return err }},
		{"OnHidden", func() error { _, err := nilDialog.OnHidden(func() {}); return err }},
		{"OnDismissed", func() error {
			_, err := nilDialog.OnDismissed(func(wenyi.OverlayDismissReason) {})
			return err
		}},
		{"OnDismissRequested", func() error {
			_, err := nilDialog.OnDismissRequested(func(wenyi.OverlayDismissReason) bool { return false })
			return err
		}},
	}
	for _, tc := range nilChecks {
		if err := tc.call(); err == nil {
			t.Fatalf("nil Dialog.%s should fail", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}

	requireOK(t, window.Close(), "window Close")
	if err := dialog.Show(); err == nil {
		t.Fatal("Dialog.Show after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := dialog.OpenState(); err == nil {
		t.Fatal("Dialog.OpenState after window close should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestDialogEmptyMetadataAndIndependentState(t *testing.T) {
	_, window, root := newTestWindow(t)

	customRecipe := wenyi.NewStyle().
		Display(wenyi.DisplayColumn).
		Width(280).
		Padding(12).
		Background(wenyi.RGB(250, 246, 240))
	dialogA, err := NewDialog(root, DialogOptions{
		Recipe: &Recipe{
			Base: customRecipe,
			Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(40, 30, 20)),
		},
		OverlayBaseOptions: BaseOptions{
			DebugName: "dialog-empty",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleDialog,
				Name:        "Custom name",
				Description: "Custom description",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewDialog empty metadata: %v", err)
	}
	if dialogA.Title.Visible() || dialogA.Description.Visible() || dialogA.Title.Text() != "" ||
		dialogA.Description.Text() != "" {
		t.Fatalf("empty dialog title/description visibility = %v/%v text=%q/%q",
			dialogA.Title.Visible(), dialogA.Description.Visible(), dialogA.Title.Text(), dialogA.Description.Text())
	}
	rootA11y, err := dialogA.Root.A11y()
	if err != nil || rootA11y.Role != wenyi.A11yRoleDialog || rootA11y.Name != "Custom name" ||
		rootA11y.Description != "Custom description" {
		t.Fatalf("empty dialog root a11y = %+v err=%v", rootA11y, err)
	}
	relations, err := dialogA.Root.A11yRelations()
	if err != nil || relations.LabelledBy != 0 || relations.DescribedBy != 0 {
		t.Fatalf("empty dialog relations = %+v err=%v, want no label/description relation", relations, err)
	}

	dialogB, err := NewDialog(root, DialogOptions{
		Title:         "Second dialog",
		Description:   "Independent state",
		Modal:         true,
		CloseOnEscape: true,
	})
	if err != nil {
		t.Fatalf("NewDialog second: %v", err)
	}
	if dialogB.Root.Handle() == dialogA.Root.Handle() || dialogB.Content.Handle() == dialogA.Content.Handle() {
		t.Fatal("independent Dialogs share handles")
	}
	requireOK(t, window.Commit(true), "Commit both dialogs")
	requireOK(t, dialogA.Show(), "Show dialog A")
	requireOK(t, window.Commit(true), "Commit dialog A open")
	if open, err := dialogA.OpenState(); err != nil || !open {
		t.Fatalf("dialog A open = %v err=%v", open, err)
	}
	if open, err := dialogB.OpenState(); err != nil || open {
		t.Fatalf("dialog B open = %v err=%v, want false", open, err)
	}
	contentA, err := dialogA.Content.Layout()
	if err != nil || math.Abs(float64(contentA.W-280)) > 0.05 {
		t.Fatalf("dialog A content layout = %+v err=%v", contentA, err)
	}
	requireOK(t, dialogA.Hide(), "Hide dialog A")
	requireOK(t, dialogB.Show(), "Show dialog B")
	requireOK(t, window.Commit(true), "Commit dialog B open")
	if open, err := dialogA.OpenState(); err != nil || open {
		t.Fatalf("dialog A open after hide = %v err=%v", open, err)
	}
	if open, err := dialogB.OpenState(); err != nil || !open {
		t.Fatalf("dialog B open after show = %v err=%v", open, err)
	}
	contentB, err := dialogB.Content.Layout()
	if err != nil || math.Abs(float64(contentB.W-360)) > 0.05 {
		t.Fatalf("dialog B default content layout = %+v err=%v, want width 360", contentB, err)
	}
	requireOK(t, dialogB.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic), "Dismiss dialog B")
	if open, err := dialogB.OpenState(); err != nil || open {
		t.Fatalf("dialog B open after dismiss = %v err=%v", open, err)
	}
	requireOK(t, dialogA.Show(), "Show dialog A again")
	if open, err := dialogA.OpenState(); err != nil || !open {
		t.Fatalf("dialog A open after re-show = %v err=%v", open, err)
	}
}
