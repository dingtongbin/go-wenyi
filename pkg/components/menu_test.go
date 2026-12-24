// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	menuKeyArrowDown int32 = 40
	menuKeyArrowUp   int32 = 38
	menuKeyEnter     int32 = 13
	menuKeyEscape    int32 = 27
)

func TestMenuValidationEventsKeyboardDismissAndPixel(t *testing.T) {
	app, window, root := newTestWindow(t)

	anchor, err := wenyi.NewButtonE(root, "Anchor", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(100).Top(120).Width(120).Height(36).
		Background(wenyi.RGB(225, 230, 235)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("anchor: %v", err)
	}
	target, err := wenyi.NewButtonE(root, "Target", wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).Left(300).Top(70).Width(140).Height(36).
		Background(wenyi.RGB(225, 230, 235)), wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
	if err != nil {
		t.Fatalf("target: %v", err)
	}
	otherWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "menu-other", Show: false})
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
	stale, err := wenyi.NewButtonE(root, "Stale", wenyi.NewStyle().Width(50).Height(20), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("stale button: %v", err)
	}
	requireOK(t, stale.Destroy(), "destroy stale target")

	if _, err := NewMenu(nil, MenuOptions{}); err == nil {
		t.Fatal("NewMenu(nil parent) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	beforeChildren := childCount(t, root)
	targetA11yBefore, err := target.A11y()
	if err != nil {
		t.Fatalf("target A11y before: %v", err)
	}
	tooMany := make([]MenuItem, maxMenuItems+1)
	for index := range tooMany {
		tooMany[index] = MenuItem{Label: "x"}
	}
	badStyle := stylePtr(wenyi.NewStyle().Width(float32(math.NaN())))
	invalidCases := []struct {
		name string
		opts MenuOptions
		want wenyi.Status
	}{
		{"base debug NUL", MenuOptions{BaseOptions: BaseOptions{DebugName: "bad\x00name"}}, wenyi.StatusInvalidArgument},
		{"base a11y role", MenuOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"base a11y utf8", MenuOptions{BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"offset X NaN", MenuOptions{OffsetX: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"offset Y Inf", MenuOptions{OffsetY: float32(math.Inf(1))}, wenyi.StatusInvalidArgument},
		{"item height negative", MenuOptions{ItemHeight: -1}, wenyi.StatusInvalidArgument},
		{"item height NaN", MenuOptions{ItemHeight: float32(math.NaN())}, wenyi.StatusInvalidArgument},
		{"empty label", MenuOptions{Items: []MenuItem{{Label: ""}}}, wenyi.StatusInvalidArgument},
		{"label NUL", MenuOptions{Items: []MenuItem{{Label: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"label utf8", MenuOptions{Items: []MenuItem{{Label: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"value utf8", MenuOptions{Items: []MenuItem{{Label: "ok", Value: string([]byte{0xff})}}}, wenyi.StatusInvalidArgument},
		{"too many items", MenuOptions{Items: tooMany}, wenyi.StatusLimit},
		{"trigger cross", MenuOptions{Items: []MenuItem{{Label: "x"}}, Trigger: cross}, wenyi.StatusInvalidHandle},
		{"trigger colliding root", MenuOptions{Items: []MenuItem{{Label: "x"}}, Trigger: otherRoot}, wenyi.StatusInvalidHandle},
		{"trigger foreign", MenuOptions{Items: []MenuItem{{Label: "x"}}, Trigger: foreign}, wenyi.StatusInvalidHandle},
		{"trigger stale", MenuOptions{Items: []MenuItem{{Label: "x"}}, Trigger: stale}, wenyi.StatusInvalidHandle},
		{"anchor cross", MenuOptions{Items: []MenuItem{{Label: "x"}}, Anchor: cross}, wenyi.StatusInvalidHandle},
		{"anchor foreign", MenuOptions{Items: []MenuItem{{Label: "x"}}, Anchor: foreign}, wenyi.StatusInvalidHandle},
		{"fallback stale", MenuOptions{Items: []MenuItem{{Label: "x"}}, ReturnFocusFallback: stale}, wenyi.StatusInvalidHandle},
		{"invalid style cleanup", MenuOptions{
			Items:       []MenuItem{{Label: "x"}},
			Trigger:     target,
			BaseOptions: BaseOptions{Style: badStyle},
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCases {
		if _, err := NewMenu(root, tc.opts); err == nil {
			t.Fatalf("NewMenu %s should fail", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if got := childCount(t, root); got != beforeChildren {
			t.Fatalf("failed NewMenu %s leaked parent nodes: %d -> %d", tc.name, beforeChildren, got)
		}
		if target.ContextMenuHandle() != 0 {
			t.Fatalf("failed NewMenu %s attached context menu handle: %#x", tc.name, target.ContextMenuHandle())
		}
	}
	targetA11yAfter, err := target.A11y()
	if err != nil || targetA11yAfter != targetA11yBefore {
		t.Fatalf("failed NewMenu mutated target a11y: before=%+v after=%+v err=%v", targetA11yBefore, targetA11yAfter, err)
	}
	requireOK(t, window.Commit(true), "Commit fixture")

	menuBackground := wenyi.RGB(250, 250, 250)
	menuBase := wenyi.NewStyle().
		Padding(4).
		Radius(4).
		Background(menuBackground).
		Border(1, wenyi.RGB(150, 150, 150))
	recipe := Recipe{
		Base: menuBase,
		Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 20, 20)).Wrap(false),
		States: StateStyles{
			Hover: menuBase.BorderColor(wenyi.RGB(190, 195, 200)),
		},
	}
	items := []MenuItem{
		{Label: "Open", Value: "open"},
		{Label: "Busy", Value: "busy", Disabled: true},
		{Separator: true},
		{Label: "Extract"},
	}
	var selected []string
	menu, err := NewMenu(root, MenuOptions{
		Items:               items,
		Trigger:             target,
		Anchor:              anchor,
		OffsetX:             2,
		OffsetY:             4,
		ScrollLock:          true,
		CloseOnFocusLoss:    true,
		OverlayZ:            85,
		ReturnFocusFallback: anchor,
		ItemHeight:          24,
		Recipe:              &recipe,
		BaseOptions: BaseOptions{
			DebugName: "menu-main",
			A11y: A11yOptions{
				Name:        "Action menu",
				Description: "Target actions",
			},
		},
		OnSelect: func(value string) { selected = append(selected, value) },
	})
	if err != nil {
		t.Fatalf("NewMenu: %v", err)
	}
	if menu == nil || menu.Root == nil || menu.Overlay == nil ||
		menu.Root.TypeID() != wenyi.TypeContextMenu || menu.Root.Handle() != menu.Overlay.Handle() {
		t.Fatalf("Menu shape invalid: %+v", menu)
	}
	requireAlive(t, menu.Root, wenyi.TypeContextMenu, root, "NewMenu")
	if menu.Root.Style() != recipe.Base || menu.Root.TextStyle() != recipe.Text {
		t.Fatal("NewMenu did not apply explicit recipe styles")
	}
	requireStateStyleInstalled(t, menu.Root, wenyi.StateHover, true)
	if menu.Root.DebugName() != "menu-main" {
		t.Fatalf("menu DebugName = %q", menu.Root.DebugName())
	}
	menuA11y, err := menu.Root.A11y()
	if err != nil || menuA11y.Role != wenyi.A11yRoleMenu || menuA11y.Name != "Action menu" ||
		menuA11y.Description != "Target actions" {
		t.Fatalf("menu a11y = %+v err=%v", menuA11y, err)
	}
	if count := menu.Root.ItemCount(); count != 4 {
		t.Fatalf("menu ItemCount = %d, want 4", count)
	}
	for index, want := range []string{"Open", "Busy", "", "Extract"} {
		if got, err := menu.Root.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("menu ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	if scroll, err := menu.Overlay.ScrollLock(); err != nil || !scroll {
		t.Fatalf("menu ScrollLock = %v err=%v", scroll, err)
	}
	if focusLoss, err := menu.Overlay.CloseOnFocusLoss(); err != nil || !focusLoss {
		t.Fatalf("menu CloseOnFocusLoss = %v err=%v", focusLoss, err)
	}
	if z, err := menu.Overlay.OverlayZ(); err != nil || z != 85 {
		t.Fatalf("menu OverlayZ = %d err=%v", z, err)
	}
	if h, err := menu.Overlay.ReturnFocusFallbackHandle(); err != nil || h != anchor.Handle() {
		t.Fatalf("menu ReturnFocusFallbackHandle = %#x err=%v, want %#x", h, err, anchor.Handle())
	}
	if target.ContextMenuHandle() != menu.Root.Handle() {
		t.Fatalf("target ContextMenuHandle = %#x, want %#x", target.ContextMenuHandle(), menu.Root.Handle())
	}
	if attached := target.ContextMenu(); attached == nil || attached.Handle() != menu.Root.Handle() {
		t.Fatalf("target ContextMenu = %v, want %#x", attached, menu.Root.Handle())
	}
	if len(menu.subscriptions) != 1 || !menu.subscriptions[0].Active() {
		t.Fatalf("menu helper subscriptions = %v", menu.subscriptions)
	}

	var extra []string
	extraSub, err := menu.OnSelect(func(value string) { extra = append(extra, value) })
	if err != nil {
		t.Fatalf("Menu.OnSelect: %v", err)
	}
	if _, err := menu.OnSelect(nil); err == nil {
		t.Fatal("Menu.OnSelect(nil) should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	var opened, dismissed int
	openedSub, err := menu.Root.OnOpened(func(wenyi.Event) { opened++ })
	if err != nil {
		t.Fatalf("root OnOpened: %v", err)
	}
	dismissedSub, err := menu.Root.OnDismissed(func(wenyi.Event) { dismissed++ })
	if err != nil {
		t.Fatalf("root OnDismissed: %v", err)
	}

	targetRect, err := target.Layout()
	if err != nil {
		t.Fatalf("target Layout: %v", err)
	}
	clickX, clickY := targetRect.X+targetRect.W/2, targetRect.Y+targetRect.H/2
	rightClickAt(t, window, clickX, clickY)
	if open, err := menu.OpenState(); err != nil || !open {
		t.Fatalf("right-click target OpenState = %v err=%v", open, err)
	}
	requireOK(t, window.Commit(true), "Commit right-click menu")
	menuRect, err := menu.Root.Layout()
	if err != nil {
		t.Fatalf("menu Layout: %v", err)
	}
	requireNear(t, menuRect.X, clickX, "right-click menu X")
	requireNear(t, menuRect.Y, clickY, "right-click menu Y")
	if opened != 1 {
		t.Fatalf("menu opened events = %d, want 1", opened)
	}

	// Keyboard navigation skips disabled and separator rows; Enter activates.
	pressKey(t, window, menuKeyArrowDown)
	if index, err := menu.SelectedIndex(); err != nil || index != 0 {
		t.Fatalf("menu first Down selected = %d err=%v, want 0", index, err)
	}
	pressKey(t, window, menuKeyArrowDown)
	if index, err := menu.SelectedIndex(); err != nil || index != 3 {
		t.Fatalf("menu second Down selected = %d err=%v, want 3", index, err)
	}
	pressKey(t, window, menuKeyArrowUp)
	if index, err := menu.SelectedIndex(); err != nil || index != 0 {
		t.Fatalf("menu Up selected = %d err=%v, want 0", index, err)
	}
	requireOK(t, window.Commit(true), "Commit menu keyboard selection")
	if len(selected) != 0 {
		t.Fatalf("menu activated before Enter: %v", selected)
	}
	requireOK(t, menu.Close(), "menu Close before keyboard reopen")
	rightClickAt(t, window, clickX, clickY)
	requireOK(t, window.Commit(true), "Commit re-open menu for keyboard")
	pressKey(t, window, menuKeyArrowDown)
	pressKey(t, window, menuKeyArrowDown)
	pressKey(t, window, menuKeyEnter)
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("menu after Enter OpenState = %v err=%v, want false", open, err)
	}
	if len(selected) != 1 || selected[0] != "Extract" ||
		len(extra) != 1 || extra[0] != "Extract" {
		t.Fatalf("menu keyboard activation selected=%v extra=%v, want [Extract]", selected, extra)
	}
	if dismissed != 0 {
		t.Fatalf("keyboard activation emitted dismissed=%d", dismissed)
	}

	// Anchor-based programmatic Show opens below anchor with offsets and native clamp.
	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	requireOK(t, menu.Show(), "menu Show anchored")
	requireOK(t, window.Commit(true), "Commit anchored menu")
	if open, err := menu.OpenState(); err != nil || !open {
		t.Fatalf("anchored Show OpenState = %v err=%v", open, err)
	}
	menuRect, err = menu.Root.Layout()
	if err != nil {
		t.Fatalf("anchored menu Layout: %v", err)
	}
	requireNear(t, menuRect.X, anchorRect.X+2, "anchored menu X")
	requireNear(t, menuRect.Y, anchorRect.Y+anchorRect.H+4, "anchored menu Y")
	pixel := capturePixel(t, window, int(menuRect.X)+8, int(menuRect.Y)+8)
	requireColorNear(t, pixel, menuBackground, 1, "menu surface pixel")

	// Disabled and separator rows ignore pointer activation.
	openRect, err := menu.Root.ItemRect(0)
	if err != nil {
		t.Fatalf("open row rect: %v", err)
	}
	disabledRect, err := menu.Root.ItemRect(1)
	if err != nil {
		t.Fatalf("disabled row rect: %v", err)
	}
	separatorRect, err := menu.Root.ItemRect(2)
	if err != nil {
		t.Fatalf("separator row rect: %v", err)
	}
	if abs32(openRect.H-24) > 0.5 || abs32(disabledRect.H-24) > 0.5 ||
		abs32(separatorRect.H-9) > 0.5 || openRect.Y >= disabledRect.Y ||
		disabledRect.Y >= separatorRect.Y {
		t.Fatalf("menu row rects open=%+v disabled=%+v separator=%+v", openRect, disabledRect, separatorRect)
	}
	clickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2)
	clickAt(t, window, separatorRect.X+separatorRect.W/2, separatorRect.Y+separatorRect.H/2)
	if open, err := menu.OpenState(); err != nil || !open {
		t.Fatalf("disabled/separator click closed menu: open=%v err=%v", open, err)
	}
	if len(selected) != 1 || len(extra) != 1 {
		t.Fatalf("disabled/separator click activated rows: selected=%v extra=%v", selected, extra)
	}
	// Now openRect was computed before disabled/separator click; reuse it for
	// the enabled row activation.
	clickAt(t, window, openRect.X+openRect.W/2, openRect.Y+openRect.H/2)
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("enabled row click OpenState = %v err=%v, want false", open, err)
	}
	if len(selected) != 2 || selected[1] != "open" || len(extra) != 2 || extra[1] != "open" {
		t.Fatalf("enabled row activation selected=%v extra=%v, want [Extract open]", selected, extra)
	}

	// Veto and native dismiss-reason validation.
	veto := true
	var requests, dismissedReasons []wenyi.OverlayDismissReason
	requestSub, err := menu.Overlay.OnDismissRequested(func(reason wenyi.OverlayDismissReason) bool {
		requests = append(requests, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("menu OnDismissRequested: %v", err)
	}
	dismissedReasonSub, err := menu.Overlay.OnDismissed(func(reason wenyi.OverlayDismissReason) {
		dismissedReasons = append(dismissedReasons, reason)
	})
	if err != nil {
		t.Fatalf("menu OnDismissed: %v", err)
	}
	requireOK(t, menu.Show(), "menu Show for veto")
	requireOK(t, window.Commit(true), "Commit menu veto open")
	requireOK(t, menu.DismissWithReason(wenyi.OverlayDismissReasonEscape), "vetoed menu DismissWithReason")
	if open, err := menu.OpenState(); err != nil || !open {
		t.Fatalf("vetoed menu open = %v err=%v", open, err)
	}
	if len(requests) != 1 || requests[0] != wenyi.OverlayDismissReasonEscape || len(dismissedReasons) != 0 {
		t.Fatalf("menu veto requests=%v dismissed=%v", requests, dismissedReasons)
	}
	requireStatus(t, menu.DismissWithReason(wenyi.OverlayDismissReasonNone), wenyi.StatusInvalidArgument)
	veto = false
	requireOK(t, menu.DismissWithReason(wenyi.OverlayDismissReasonEscape), "allowed menu DismissWithReason")
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("dismissed menu open = %v err=%v", open, err)
	}
	if len(requests) != 2 || len(dismissedReasons) != 1 || dismissedReasons[0] != wenyi.OverlayDismissReasonEscape ||
		dismissed != 1 {
		t.Fatalf("menu dismissal requests=%v dismissedReasons=%v dismissed=%d", requests, dismissedReasons, dismissed)
	}
	if reason, err := menu.LastDismissReason(); err != nil || reason != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("menu LastDismissReason = %v err=%v", reason, err)
	}
	layer, err := menu.OverlayLayer()
	if err != nil || layer.Rank != -1 || layer.Flags&wenyi.OverlayLayerFlagOpen != 0 {
		t.Fatalf("closed menu layer = %+v err=%v", layer, err)
	}

	// Close/Hide close without Dismissed; Dismiss emits Dismissed.
	dismissedBefore := len(dismissedReasons)
	requireOK(t, menu.Show(), "menu Show before Close")
	requireOK(t, menu.Close(), "menu Close")
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("menu Close open = %v err=%v", open, err)
	}
	if len(dismissedReasons) != dismissedBefore {
		t.Fatalf("menu Close emitted dismissed: %v", dismissedReasons)
	}
	requireOK(t, menu.Show(), "menu Show before Hide")
	requireOK(t, menu.Hide(), "menu Hide")
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("menu Hide open = %v err=%v", open, err)
	}
	if len(dismissedReasons) != dismissedBefore {
		t.Fatalf("menu Hide emitted dismissed: %v", dismissedReasons)
	}
	requireOK(t, menu.Show(), "menu Show before Dismiss")
	requireOK(t, menu.Dismiss(), "menu Dismiss")
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("menu Dismiss open = %v err=%v", open, err)
	}
	if len(dismissedReasons) != dismissedBefore+1 ||
		dismissedReasons[len(dismissedReasons)-1] != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("menu Dismiss dismissed reasons = %v", dismissedReasons)
	}

	// SetItems validates atomically and updates provider/callback mapping.
	if err := menu.SetItems([]MenuItem{{Label: "bad\x00"}}); err == nil {
		t.Fatal("SetItems with NUL should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if menu.Root.ItemCount() != 4 {
		t.Fatalf("failed SetItems changed item count to %d", menu.Root.ItemCount())
	}
	updated := []MenuItem{
		{Label: "Rename", Value: "rename"},
		{Separator: true},
		{Label: "Delete", Value: "delete", Disabled: true},
	}
	if err := menu.SetItems(updated); err != nil {
		t.Fatalf("menu SetItems updated: %v", err)
	}
	if menu.Root.ItemCount() != 3 {
		t.Fatalf("updated menu ItemCount = %d, want 3", menu.Root.ItemCount())
	}
	if text, err := menu.Root.ItemText(0); err != nil || text != "Rename" {
		t.Fatalf("updated item0 = %q err=%v", text, err)
	}
	requireOK(t, menu.Show(), "menu Show updated")
	requireOK(t, window.Commit(true), "Commit updated menu")
	renameRect, err := menu.Root.ItemRect(0)
	if err != nil {
		t.Fatalf("updated Rename rect: %v", err)
	}
	clickAt(t, window, renameRect.X+renameRect.W/2, renameRect.Y+renameRect.H/2)
	if open, err := menu.OpenState(); err != nil || open {
		t.Fatalf("updated menu activation open = %v err=%v", open, err)
	}
	if len(selected) != 3 || selected[2] != "rename" || len(extra) != 3 || extra[2] != "rename" {
		t.Fatalf("updated menu selection selected=%v extra=%v", selected, extra)
	}
	if err := menu.SetItems(tooMany); err == nil {
		t.Fatal("SetItems too many should fail")
	} else {
		requireStatus(t, err, wenyi.StatusLimit)
	}
	if menu.Root.ItemCount() != 3 {
		t.Fatalf("failed SetItems changed item count to %d, want 3", menu.Root.ItemCount())
	}

	// Independent menu keeps its own provider/content and default recipe/a11y.
	second, err := NewMenu(root, MenuOptions{Items: []MenuItem{{Label: "Only", Value: "only"}}})
	if err != nil {
		t.Fatalf("second NewMenu: %v", err)
	}
	if second.Root.ItemCount() != 1 || menu.Root.ItemCount() != 3 {
		t.Fatalf("independent menu counts second=%d first=%d", second.Root.ItemCount(), menu.Root.ItemCount())
	}
	if second.Root.Style() != PlainMenuRecipe(activePalette(nil)).Base ||
		second.Root.TextStyle() != PlainMenuRecipe(activePalette(nil)).Text {
		t.Fatal("default PlainMenuRecipe mismatch")
	}
	secondA11y, err := second.Root.A11y()
	if err != nil || secondA11y.Role != wenyi.A11yRoleMenu {
		t.Fatalf("default second menu a11y = %+v err=%v", secondA11y, err)
	}
	if err := second.Destroy(); err != nil {
		t.Fatalf("second Destroy: %v", err)
	}

	// Caller-managed subscriptions and helper cleanup.
	if err := extraSub.Close(); err != nil {
		t.Fatalf("extraSub Close: %v", err)
	}
	if err := extraSub.Close(); err != nil {
		t.Fatalf("extraSub second Close: %v", err)
	}
	if extraSub.Active() {
		t.Fatal("extraSub still active")
	}
	helperSub := menu.subscriptions[0]
	if err := menu.Destroy(); err != nil {
		t.Fatalf("menu Destroy: %v", err)
	}
	if menu.Root.Valid() || helperSub.Active() || len(menu.subscriptions) != 0 {
		t.Fatalf("menu Destroy state rootValid=%v helperActive=%v subs=%d",
			menu.Root.Valid(), helperSub.Active(), len(menu.subscriptions))
	}
	if err := menu.Destroy(); err != nil {
		t.Fatalf("menu second Destroy: %v", err)
	}
	if err := menu.Show(); err == nil {
		t.Fatal("menu Show after Destroy should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	requireStatus(t, menu.SetItems(nil), wenyi.StatusInvalidHandle)
	if _, err := menu.OnSelect(func(string) {}); err == nil {
		t.Fatal("menu OnSelect after Destroy should fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if got := childCount(t, root); got != beforeChildren {
		// anchor + target are root children; beforeChildren included both, so
		// destroyed menus must leave no extra nodes.
		t.Fatalf("menu cleanup left unexpected root children: got=%d want=%d", got, beforeChildren)
	}

	for i, sub := range []*wenyi.Subscription{openedSub, dismissedSub, requestSub, dismissedReasonSub} {
		if err := sub.Close(); err != nil {
			t.Fatalf("menu subscription %d Close: %v", i, err)
		}
	}
	var nilMenu *Menu
	for _, call := range []struct {
		name string
		fn   func() error
	}{
		{"Show", func() error { return nilMenu.Show() }},
		{"Open", func() error { return nilMenu.Open() }},
		{"OpenAt", func() error { return nilMenu.OpenAt(1, 2) }},
		{"Hide", func() error { return nilMenu.Hide() }},
		{"Close", func() error { return nilMenu.Close() }},
		{"Dismiss", func() error { return nilMenu.Dismiss() }},
		{"DismissWithReason", func() error {
			return nilMenu.DismissWithReason(wenyi.OverlayDismissReasonEscape)
		}},
		{"OpenState", func() error { _, err := nilMenu.OpenState(); return err }},
		{"OverlayLayer", func() error { _, err := nilMenu.OverlayLayer(); return err }},
		{"LastDismissReason", func() error { _, err := nilMenu.LastDismissReason(); return err }},
		{"OverlayInert", func() error { _, err := nilMenu.OverlayInert(); return err }},
		{"SelectedIndex", func() error { _, err := nilMenu.SelectedIndex(); return err }},
		{"SetItems", func() error { return nilMenu.SetItems([]MenuItem{{Label: "x"}}) }},
		{"OnSelect", func() error { _, err := nilMenu.OnSelect(func(string) {}); return err }},
	} {
		if err := call.fn(); err == nil {
			t.Fatalf("nil Menu.%s should fail", call.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	if err := nilMenu.Destroy(); err != nil {
		t.Fatalf("nil Menu.Destroy = %v, want nil", err)
	}
}
