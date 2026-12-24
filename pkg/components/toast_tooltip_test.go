// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	feedbackTestTypeTooltip      uint32 = 19
	feedbackTestTypeNotification uint32 = 21
)

func intProp(t *testing.T, el *wenyi.Element, prop wenyi.Property) int64 {
	t.Helper()
	values, err := el.GetMany([]wenyi.Property{prop})
	if err != nil {
		t.Fatalf("GetMany(0x%x): %v", uint32(prop), err)
	}
	if len(values) != 1 {
		t.Fatalf("GetMany(0x%x) len = %d, want 1", uint32(prop), len(values))
	}
	value := values[0]
	if value.Kind != wenyi.KindInt64 && value.Kind != wenyi.KindDurationMS {
		t.Fatalf("GetMany(0x%x) kind = %v, want integer/duration", uint32(prop), value.Kind)
	}
	return value.Int64
}

func TestToastConstructorActionsAndNativeTiming(t *testing.T) {
	app, _, root := newTestWindow(t)

	p := PlainPalette()
	recipe := Recipe{
		Base: wenyi.NewStyle().
			Width(260).
			PaddingHV(8, 12).
			Radius(6).
			Background(wenyi.RGB(30, 60, 90)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(245, 248, 250)).Wrap(true),
		States: StateStyles{
			Hover: wenyi.NewStyle().Background(wenyi.RGB(40, 70, 100)),
		},
	}
	toast, err := NewToast(root, ToastOptions{
		Title:      "Saved",
		Message:    "All changes stored",
		DurationMS: 100,
		QueueMax:   5,
		Recipe:     &recipe,
		BaseOptions: BaseOptions{
			Palette:   &p,
			DebugName: "save-toast",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleStatus,
				Name:        "Saved toast",
				Description: "Save completed",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewToast: %v", err)
	}
	if toast == nil || toast.Element == nil {
		t.Fatal("NewToast returned nil wrapper")
	}
	requireAlive(t, toast.Element, feedbackTestTypeNotification, root, "NewToast")
	if toast.Title() != "Saved" || toast.Message() != "All changes stored" {
		t.Fatalf("toast title/message = %q/%q", toast.Title(), toast.Message())
	}
	if toast.Open() {
		t.Fatal("new toast should start closed")
	}
	if toast.Style() != recipe.Base || toast.TextStyle() != recipe.Text {
		t.Fatal("NewToast did not retain explicit recipe base/text styles")
	}
	if toast.DebugName() != "save-toast" {
		t.Fatalf("toast DebugName = %q", toast.DebugName())
	}
	requireStateStyleInstalled(t, toast.Element, wenyi.StateHover, true)
	for _, state := range []wenyi.State{
		wenyi.StatePressed, wenyi.StateFocus, wenyi.StateSelected,
		wenyi.StateDisabled, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, toast.Element, state, false)
	}
	a11y, err := toast.A11y()
	if err != nil || a11y.Role != wenyi.A11yRoleStatus || a11y.Name != "Saved toast" ||
		a11y.Description != "Save completed" {
		t.Fatalf("toast a11y = %+v err=%v", a11y, err)
	}
	if duration := intProp(t, toast.Element, wenyi.PropDurationMS); duration != 100 {
		t.Fatalf("PropDurationMS = %d, want 100", duration)
	}
	if queueMax := intProp(t, toast.Element, wenyi.PropQueueMax); queueMax != 5 {
		t.Fatalf("PropQueueMax = %d, want 5", queueMax)
	}
	if remaining := intProp(t, toast.Element, wenyi.PropRemainingMS); remaining != 0 {
		t.Fatalf("initial PropRemainingMS = %d, want 0", remaining)
	}
	if queueCount := intProp(t, toast.Element, wenyi.PropQueueCount); queueCount != 0 {
		t.Fatalf("initial PropQueueCount = %d, want 0", queueCount)
	}
	messageValues, err := toast.GetMany([]wenyi.Property{wenyi.PropMessage})
	if err != nil || len(messageValues) != 1 || messageValues[0].Kind != wenyi.KindString ||
		messageValues[0].String != "Saved\nAll changes stored" {
		t.Fatalf("native notification message = %+v err=%v", messageValues, err)
	}

	shown, dismissed, closed := 0, 0, 0
	shownSub, err := toast.OnShown(func() { shown++ })
	if err != nil {
		t.Fatalf("OnShown: %v", err)
	}
	defer shownSub.Close()
	dismissedSub, err := toast.OnDismissed(func() { dismissed++ })
	if err != nil {
		t.Fatalf("OnDismissed: %v", err)
	}
	defer dismissedSub.Close()
	closedSub, err := toast.OnClosed(func() { closed++ })
	if err != nil {
		t.Fatalf("OnClosed: %v", err)
	}
	defer closedSub.Close()
	if _, err := toast.OnShown(nil); err == nil {
		t.Fatal("OnShown(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := toast.OnDismissed(nil); err == nil {
		t.Fatal("OnDismissed(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := toast.OnClosed(nil); err == nil {
		t.Fatal("OnClosed(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}

	if err := toast.Show(); err != nil || !toast.Open() || shown != 1 {
		t.Fatalf("toast Show err=%v open=%v shown=%d", err, toast.Open(), shown)
	}
	layer, err := toast.OverlayLayer()
	if err != nil || layer.Flags&wenyi.OverlayLayerFlagOpen == 0 || layer.TypeID != feedbackTestTypeNotification ||
		layer.Rank < 0 {
		t.Fatalf("shown toast overlay layer = %+v err=%v", layer, err)
	}
	if remaining := intProp(t, toast.Element, wenyi.PropRemainingMS); remaining != 100 {
		t.Fatalf("shown PropRemainingMS = %d, want 100", remaining)
	}
	if queueCount := intProp(t, toast.Element, wenyi.PropQueueCount); queueCount != 1 {
		t.Fatalf("shown PropQueueCount = %d, want 1", queueCount)
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("app.Frame(0.04): %v", err)
	}
	if !toast.Open() || dismissed != 0 || closed != 0 {
		t.Fatalf("toast mid-timeout open=%v dismissed=%d closed=%d", toast.Open(), dismissed, closed)
	}
	if remaining := intProp(t, toast.Element, wenyi.PropRemainingMS); remaining <= 0 || remaining >= 100 {
		t.Fatalf("mid-timeout PropRemainingMS = %d, want between 0 and 100", remaining)
	}
	if err := app.Frame(0.08); err != nil {
		t.Fatalf("app.Frame(0.08): %v", err)
	}
	if toast.Open() || dismissed != 1 || closed != 1 {
		t.Fatalf("toast after timeout open=%v dismissed=%d closed=%d", toast.Open(), dismissed, closed)
	}
	if remaining := intProp(t, toast.Element, wenyi.PropRemainingMS); remaining != 0 {
		t.Fatalf("timed-out PropRemainingMS = %d, want 0", remaining)
	}
	if queueCount := intProp(t, toast.Element, wenyi.PropQueueCount); queueCount != 0 {
		t.Fatalf("timed-out PropQueueCount = %d, want 0", queueCount)
	}
	layer, err = toast.OverlayLayer()
	if err != nil || layer.Flags&wenyi.OverlayLayerFlagOpen != 0 || layer.Rank != -1 {
		t.Fatalf("closed toast overlay layer = %+v err=%v", layer, err)
	}

	if err := toast.Show(); err != nil {
		t.Fatalf("second Show: %v", err)
	}
	if err := toast.Hide(); err != nil || toast.Open() || closed != 2 || dismissed != 1 {
		t.Fatalf("toast Hide err=%v open=%v closed=%d dismissed=%d", err, toast.Open(), closed, dismissed)
	}
	if err := toast.Show(); err != nil {
		t.Fatalf("third Show: %v", err)
	}
	if err := toast.Dismiss(); err != nil || toast.Open() || dismissed != 2 || closed != 3 {
		t.Fatalf("toast Dismiss err=%v open=%v dismissed=%d closed=%d", err, toast.Open(), dismissed, closed)
	}
	if toast.LastDismissReason() != wenyi.OverlayDismissReasonProgrammatic {
		t.Fatalf("toast dismiss reason = %v, want programmatic", toast.LastDismissReason())
	}
	if err := toast.Show(); err != nil {
		t.Fatalf("fourth Show: %v", err)
	}
	if err := toast.DismissWithReason(wenyi.OverlayDismissReasonEscape); err != nil || toast.Open() ||
		dismissed != 3 || closed != 4 {
		t.Fatalf("DismissWithReason err=%v open=%v dismissed=%d closed=%d",
			err, toast.Open(), dismissed, closed)
	}
	if toast.LastDismissReason() != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("toast escape dismiss reason = %v", toast.LastDismissReason())
	}
	if err := dismissedSub.Close(); err != nil {
		t.Fatalf("dismissedSub.Close: %v", err)
	}
	if err := toast.Show(); err != nil {
		t.Fatalf("final Show: %v", err)
	}
	if err := toast.Dismiss(); err != nil || dismissed != 3 {
		t.Fatalf("dismissed subscription fired after Close: err=%v dismissed=%d", err, dismissed)
	}

	// Destroying the native element makes wrapper operations return structured
	// errors; nil receivers are also safe.
	if err := toast.Element.Destroy(); err != nil {
		t.Fatalf("toast Destroy: %v", err)
	}
	requireStatus(t, toast.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, toast.Hide(), wenyi.StatusInvalidHandle)
	requireStatus(t, toast.Dismiss(), wenyi.StatusInvalidHandle)
	if _, err := toast.OnShown(func() {}); err == nil {
		t.Fatal("stale OnShown expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := toast.OnDismissed(func() {}); err == nil {
		t.Fatal("stale OnDismissed expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := toast.OnClosed(func() {}); err == nil {
		t.Fatal("stale OnClosed expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	var nilToast *Toast
	requireStatus(t, nilToast.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilToast.Hide(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilToast.Dismiss(), wenyi.StatusInvalidHandle)
	if _, err := nilToast.OnDismissed(func() {}); err == nil {
		t.Fatal("nil OnDismissed expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestToastTriggerStackAndRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)

	buttonStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).Top(20).Width(120).Height(36).
		Background(wenyi.RGB(230, 230, 230))
	trigger, err := NewButton(root, ButtonOptions{
		Label: "Notify",
		Recipe: &ButtonRecipe{
			Recipe: Recipe{Base: buttonStyle},
		},
	})
	if err != nil {
		t.Fatalf("trigger NewButton: %v", err)
	}
	recipe := Recipe{
		Base: wenyi.NewStyle().
			Width(220).
			Padding(12).
			Radius(4).
			Background(wenyi.RGB(25, 110, 200)),
		Text: wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(245, 245, 245)).Wrap(true),
	}
	toast, err := NewToast(root, ToastOptions{
		Title:   "Hello",
		Message: "Triggered toast",
		Trigger: trigger,
		Recipe:  &recipe,
	})
	if err != nil {
		t.Fatalf("triggered NewToast: %v", err)
	}
	triggerA11y, err := trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagHasPopup) {
		t.Fatalf("trigger a11y = %+v err=%v, want has-popup", triggerA11y, err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != toast.Handle() {
		t.Fatalf("trigger relations = %+v err=%v, want controls=%#x", triggerRelations, err, toast.Handle())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit trigger toast: %v", err)
	}
	triggerRect, err := trigger.Layout()
	if err != nil {
		t.Fatalf("trigger Layout: %v", err)
	}
	clickAt(t, window, triggerRect.X+triggerRect.W/2, triggerRect.Y+triggerRect.H/2)
	if !toast.Open() {
		t.Fatal("trigger click did not open toast")
	}
	triggerA11y, err = trigger.A11y()
	if err != nil || !triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("open trigger a11y = %+v err=%v, want expanded", triggerA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit open toast: %v", err)
	}
	toastRect, err := toast.Layout()
	if err != nil {
		t.Fatalf("toast Layout: %v", err)
	}
	requireNear(t, toastRect.X+toastRect.W, 784, "toast right edge")
	requireNear(t, toastRect.Y, 16, "toast top edge")
	pixel := capturePixel(t, window, int(toastRect.X)+4, int(toastRect.Y)+4)
	requireColorNear(t, pixel, wenyi.RGB(25, 110, 200), 1, "toast background pixel")
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage toast: %v", err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			t.Errorf("CapturedImage.Close: %v", err)
		}
	}()
	pixels, width, height, stride := img.Data()
	textPixels := 0
	for y := int(toastRect.Y) + 6; y < int(toastRect.Y+toastRect.H)-6 && y < height; y++ {
		for x := int(toastRect.X) + 6; x < int(toastRect.X+toastRect.W)-6 && x < width; x++ {
			offset := y*stride + x*4
			if pixels[offset+0] != 25 || pixels[offset+1] != 110 || pixels[offset+2] != 200 {
				textPixels++
			}
		}
	}
	if textPixels == 0 {
		t.Fatal("toast text did not render any differing pixels")
	}

	// A second open toast stacks below the first at the native top-right area;
	// both remain open with independent native QueueCount state.
	secondRecipe := recipe
	secondRecipe.Base = recipe.Base.Background(wenyi.RGB(180, 90, 20))
	secondToast, err := NewToast(root, ToastOptions{
		Title:   "Second",
		Message: "Stacked toast",
		Recipe:  &secondRecipe,
	})
	if err != nil {
		t.Fatalf("second NewToast: %v", err)
	}
	if err := secondToast.Show(); err != nil {
		t.Fatalf("second toast Show: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit stacked toasts: %v", err)
	}
	if !toast.Open() || !secondToast.Open() {
		t.Fatalf("stacked toast open states = first:%v second:%v, want true/true",
			toast.Open(), secondToast.Open())
	}
	if firstQueue := intProp(t, toast.Element, wenyi.PropQueueCount); firstQueue != 1 {
		t.Fatalf("first open toast QueueCount = %d, want 1", firstQueue)
	}
	if secondQueue := intProp(t, secondToast.Element, wenyi.PropQueueCount); secondQueue != 1 {
		t.Fatalf("second open toast QueueCount = %d, want 1", secondQueue)
	}
	firstRect, err := toast.Layout()
	if err != nil {
		t.Fatalf("first toast Layout: %v", err)
	}
	secondRect, err := secondToast.Layout()
	if err != nil {
		t.Fatalf("second toast Layout: %v", err)
	}
	requireNear(t, firstRect.X+firstRect.W, 784, "first toast right edge")
	requireNear(t, secondRect.X+secondRect.W, 784, "second toast right edge")
	requireNear(t, secondRect.Y, firstRect.Y+firstRect.H+8, "second toast stacked Y")
	secondPixel := capturePixel(t, window, int(secondRect.X)+4, int(secondRect.Y)+4)
	requireColorNear(t, secondPixel, wenyi.RGB(180, 90, 20), 1, "second toast background pixel")
	if err := secondToast.Hide(); err != nil {
		t.Fatalf("second toast Hide: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit hidden second toast: %v", err)
	}
	if !toast.Open() || secondToast.Open() {
		t.Fatalf("after hiding second toast open states = first:%v second:%v, want true/false",
			toast.Open(), secondToast.Open())
	}

	clickAt(t, window, triggerRect.X+triggerRect.W/2, triggerRect.Y+triggerRect.H/2)
	if toast.Open() {
		t.Fatal("second trigger click did not close toast")
	}
	if toast.LastDismissReason() != wenyi.OverlayDismissReasonTriggerToggle {
		t.Fatalf("trigger toggle dismiss reason = %v", toast.LastDismissReason())
	}
	triggerA11y, err = trigger.A11y()
	if err != nil || triggerA11y.HasFlag(wenyi.A11yFlagExpanded) {
		t.Fatalf("closed trigger a11y = %+v err=%v, want not expanded", triggerA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit closed toast: %v", err)
	}
	cleared := capturePixel(t, window, int(toastRect.X)+4, int(toastRect.Y)+4)
	requireColorNear(t, cleared, wenyi.RGB(255, 255, 255), 1, "toast hidden pixel")
}

func TestTooltipConstructorActionsAndOverlayProperties(t *testing.T) {
	_, window, root := newTestWindow(t)

	p := PlainPalette()
	recipe := Recipe{
		Base: wenyi.NewStyle().
			PaddingHV(5, 9).
			Radius(4).
			Background(wenyi.RGB(35, 45, 55)),
		Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(240, 244, 248)).Wrap(true),
		States: StateStyles{
			Hover: wenyi.NewStyle().Background(wenyi.RGB(45, 55, 65)),
		},
	}
	tooltip, err := NewTooltip(root, TooltipOptions{
		Text:    "Helpful tip",
		DelayMS: 50,
		Recipe:  &recipe,
		BaseOptions: BaseOptions{
			Palette:   &p,
			DebugName: "help-tip",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleTooltip,
				Name:        "Custom tip name",
				Description: "Explains the control",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewTooltip: %v", err)
	}
	if tooltip == nil || tooltip.Element == nil {
		t.Fatal("NewTooltip returned nil wrapper")
	}
	requireAlive(t, tooltip.Element, feedbackTestTypeTooltip, root, "NewTooltip")
	if tooltip.Text() != "Helpful tip" || tooltip.Open() {
		t.Fatalf("tooltip text/open = %q/%v", tooltip.Text(), tooltip.Open())
	}
	if tooltip.Style() != recipe.Base || tooltip.TextStyle() != recipe.Text {
		t.Fatal("NewTooltip did not retain explicit recipe styles")
	}
	requireStateStyleInstalled(t, tooltip.Element, wenyi.StateHover, true)
	for _, state := range []wenyi.State{
		wenyi.StatePressed, wenyi.StateFocus, wenyi.StateSelected,
		wenyi.StateDisabled, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, tooltip.Element, state, false)
	}
	if tooltip.DebugName() != "help-tip" {
		t.Fatalf("tooltip DebugName = %q", tooltip.DebugName())
	}
	if delay := intProp(t, tooltip.Element, wenyi.PropDelayMS); delay != 50 {
		t.Fatalf("PropDelayMS = %d, want 50", delay)
	}
	a11y, err := tooltip.A11y()
	if err != nil || a11y.Role != wenyi.A11yRoleTooltip || a11y.Name != "Custom tip name" ||
		a11y.Description != "Explains the control" {
		t.Fatalf("tooltip a11y = %+v err=%v", a11y, err)
	}

	shown, hidden, dismissed := 0, 0, 0
	shownSub, err := tooltip.OnShown(func(wenyi.Event) { shown++ })
	if err != nil {
		t.Fatalf("tooltip OnShown: %v", err)
	}
	defer shownSub.Close()
	hiddenSub, err := tooltip.OnHidden(func(wenyi.Event) { hidden++ })
	if err != nil {
		t.Fatalf("tooltip OnHidden: %v", err)
	}
	defer hiddenSub.Close()
	dismissedSub, err := tooltip.OnDismissed(func(wenyi.Event) { dismissed++ })
	if err != nil {
		t.Fatalf("tooltip OnDismissed: %v", err)
	}
	defer dismissedSub.Close()

	if err := tooltip.Show(); err != nil || !tooltip.Open() || shown != 1 {
		t.Fatalf("tooltip Show err=%v open=%v shown=%d", err, tooltip.Open(), shown)
	}
	layer, err := tooltip.OverlayLayer()
	if err != nil || layer.Flags&wenyi.OverlayLayerFlagOpen == 0 ||
		layer.TypeID != feedbackTestTypeTooltip || layer.Rank < 0 || layer.Anchor != 0 {
		t.Fatalf("shown tooltip overlay layer = %+v err=%v", layer, err)
	}
	if err := tooltip.Hide(); err != nil || tooltip.Open() || hidden != 1 || dismissed != 0 {
		t.Fatalf("tooltip Hide err=%v open=%v hidden=%d dismissed=%d",
			err, tooltip.Open(), hidden, dismissed)
	}
	if err := tooltip.Show(); err != nil {
		t.Fatalf("tooltip Show 2: %v", err)
	}
	if err := tooltip.Dismiss(); err != nil || tooltip.Open() || dismissed != 1 || hidden != 2 {
		t.Fatalf("tooltip Dismiss err=%v open=%v dismissed=%d hidden=%d",
			err, tooltip.Open(), dismissed, hidden)
	}
	if err := tooltip.Show(); err != nil {
		t.Fatalf("tooltip Show 3: %v", err)
	}
	if err := tooltip.DismissWithReason(wenyi.OverlayDismissReasonEscape); err != nil || tooltip.Open() ||
		dismissed != 2 || hidden != 3 {
		t.Fatalf("tooltip DismissWithReason err=%v open=%v dismissed=%d hidden=%d",
			err, tooltip.Open(), dismissed, hidden)
	}
	if tooltip.LastDismissReason() != wenyi.OverlayDismissReasonEscape {
		t.Fatalf("tooltip dismiss reason = %v, want escape", tooltip.LastDismissReason())
	}
	if _, err := window.DumpTree(); err != nil {
		t.Fatalf("DumpTree tooltip: %v", err)
	}
}

func TestTooltipAnchorDelayAndNativeHoverLifecycle(t *testing.T) {
	app, window, root := newTestWindow(t)

	anchorStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(160).Top(120).Width(120).Height(36).
		Background(wenyi.RGB(225, 232, 240))
	anchor, err := NewButton(root, ButtonOptions{
		Label: "Hover target",
		Recipe: &ButtonRecipe{
			Recipe: Recipe{Base: anchorStyle},
		},
	})
	if err != nil {
		t.Fatalf("anchor NewButton: %v", err)
	}
	tooltip, err := NewTooltip(root, TooltipOptions{
		Text:    "Anchored delayed tip",
		DelayMS: 50,
		Anchor:  anchor,
		BaseOptions: BaseOptions{
			Recipe: &Recipe{
				Base: wenyi.NewStyle().PaddingHV(4, 8).Background(wenyi.RGB(40, 50, 60)),
				Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(240, 240, 240)).Wrap(true),
			},
		},
	})
	if err != nil {
		t.Fatalf("anchored NewTooltip: %v", err)
	}
	manual, err := NewTooltip(root, TooltipOptions{
		Text:    "Manual zero-delay tip",
		Anchor:  anchor,
		DelayMS: 0,
	})
	if err != nil {
		t.Fatalf("manual NewTooltip: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit tooltip anchor: %v", err)
	}
	anchorRect, err := anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout: %v", err)
	}
	shown, hidden := 0, 0
	shownSub, err := tooltip.OnShown(func(wenyi.Event) { shown++ })
	if err != nil {
		t.Fatalf("tooltip OnShown: %v", err)
	}
	defer shownSub.Close()
	hiddenSub, err := tooltip.OnHidden(func(wenyi.Event) { hidden++ })
	if err != nil {
		t.Fatalf("tooltip OnHidden: %v", err)
	}
	defer hiddenSub.Close()

	cx, cy := anchorRect.X+anchorRect.W/2, anchorRect.Y+anchorRect.H/2
	if err := window.InjectPointer(wenyi.PointerMove, cx, cy, 0); err != nil {
		t.Fatalf("hover anchor pointer: %v", err)
	}
	if err := app.Frame(0.02); err != nil {
		t.Fatalf("app.Frame(0.02): %v", err)
	}
	if tooltip.Open() || shown != 0 {
		t.Fatalf("tooltip opened before delay: open=%v shown=%d", tooltip.Open(), shown)
	}
	if manual.Open() {
		t.Fatal("zero-delay tooltip opened through native hover timing")
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("app.Frame(0.04): %v", err)
	}
	if !tooltip.Open() || shown != 1 {
		t.Fatalf("tooltip did not open after delay: open=%v shown=%d", tooltip.Open(), shown)
	}
	if manual.Open() {
		t.Fatal("zero-delay anchored tooltip opened without manual Show")
	}
	if err := manual.Show(); err != nil || !manual.Open() {
		t.Fatalf("manual.Show err=%v open=%v", err, manual.Open())
	}
	if err := manual.Hide(); err != nil || manual.Open() {
		t.Fatalf("manual.Hide err=%v open=%v", err, manual.Open())
	}
	layer, err := tooltip.OverlayLayer()
	if err != nil || layer.Flags&wenyi.OverlayLayerFlagOpen == 0 ||
		layer.TypeID != feedbackTestTypeTooltip || layer.Anchor != anchor.Handle() || layer.Rank < 0 {
		t.Fatalf("anchored tooltip overlay layer = %+v err=%v", layer, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit shown tooltip: %v", err)
	}
	anchorRect, err = anchor.Layout()
	if err != nil {
		t.Fatalf("anchor Layout after show: %v", err)
	}
	tooltipRect, err := tooltip.Layout()
	if err != nil {
		t.Fatalf("tooltip Layout: %v", err)
	}
	requireNear(t, tooltipRect.Y, anchorRect.Y+anchorRect.H+4, "anchored tooltip Y")
	requireNear(t, tooltipRect.X+tooltipRect.W/2, anchorRect.X+anchorRect.W/2, "anchored tooltip center X")
	if tooltipRect.X < 0 || tooltipRect.Y < 0 ||
		tooltipRect.X+tooltipRect.W > 800.5 || tooltipRect.Y+tooltipRect.H > 600.5 {
		t.Fatalf("anchored tooltip outside viewport: %+v", tooltipRect)
	}

	if err := window.InjectPointer(wenyi.PointerMove, 10, 10, 0); err != nil {
		t.Fatalf("leave anchor pointer: %v", err)
	}
	if err := app.Frame(0.016); err != nil {
		t.Fatalf("app.Frame(0.016) hide: %v", err)
	}
	if tooltip.Open() || hidden != 1 {
		t.Fatalf("tooltip after anchor leave open=%v hidden=%d, want false/1", tooltip.Open(), hidden)
	}
	layer, err = tooltip.OverlayLayer()
	if err != nil || layer.Flags&wenyi.OverlayLayerFlagOpen != 0 || layer.Rank != -1 {
		t.Fatalf("hidden anchored tooltip layer = %+v err=%v", layer, err)
	}
	// Show/Hide remain explicit controls independent of the anchor hover timer.
	if err := tooltip.Show(); err != nil || !tooltip.Open() {
		t.Fatalf("explicit anchored Show err=%v open=%v", err, tooltip.Open())
	}
	if err := tooltip.Dismiss(); err != nil || tooltip.Open() {
		t.Fatalf("explicit anchored Dismiss err=%v open=%v", err, tooltip.Open())
	}
}

func TestTooltipRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)
	tooltip, err := NewTooltip(root, TooltipOptions{
		Text: "Pixel tip text",
		BaseOptions: BaseOptions{
			Recipe: &Recipe{
				Base: wenyi.NewStyle().
					Width(180).
					Padding(10).
					Background(wenyi.RGB(40, 80, 120)),
				Text: wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(250, 250, 250)).Wrap(true),
			},
		},
	})
	if err != nil {
		t.Fatalf("NewTooltip pixel: %v", err)
	}
	if err := tooltip.Show(); err != nil {
		t.Fatalf("tooltip Show pixel: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit tooltip pixel: %v", err)
	}
	rect, err := tooltip.Layout()
	if err != nil {
		t.Fatalf("tooltip Layout pixel: %v", err)
	}
	if rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("tooltip pixel rect = %+v", rect)
	}
	pixel := capturePixel(t, window, int(rect.X)+4, int(rect.Y)+4)
	requireColorNear(t, pixel, wenyi.RGB(40, 80, 120), 1, "tooltip background pixel")
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage tooltip: %v", err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			t.Errorf("CapturedImage.Close: %v", err)
		}
	}()
	pixels, width, height, stride := img.Data()
	textPixels := 0
	for y := int(rect.Y) + 4; y < int(rect.Y+rect.H)-4 && y < height; y++ {
		for x := int(rect.X) + 4; x < int(rect.X+rect.W)-4 && x < width; x++ {
			offset := y*stride + x*4
			if pixels[offset+0] != 40 || pixels[offset+1] != 80 || pixels[offset+2] != 120 {
				textPixels++
			}
		}
	}
	if textPixels == 0 {
		t.Fatal("tooltip text did not render any differing pixels")
	}
	if err := tooltip.Hide(); err != nil {
		t.Fatalf("tooltip Hide pixel: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit hidden tooltip: %v", err)
	}
	cleared := capturePixel(t, window, int(rect.X)+4, int(rect.Y)+4)
	requireColorNear(t, cleared, wenyi.RGB(255, 255, 255), 1, "hidden tooltip pixel")
}

func TestToastTooltipValidationDefaultsAndCleanup(t *testing.T) {
	_, window, root := newTestWindow(t)

	defaultToast, err := NewToast(root, ToastOptions{Title: "Default toast", Message: "Body"})
	if err != nil {
		t.Fatalf("default NewToast: %v", err)
	}
	defaultToastRecipe := PlainToastRecipe(PlainPalette())
	if defaultToast.Style() != defaultToastRecipe.Base || defaultToast.TextStyle() != defaultToastRecipe.Text {
		t.Fatal("default NewToast did not use PlainToastRecipe")
	}
	defaultToastA11y, err := defaultToast.A11y()
	if err != nil || defaultToastA11y.Role != wenyi.A11yRoleAlert || defaultToastA11y.Name != "Default toast" {
		t.Fatalf("default toast a11y = %+v err=%v", defaultToastA11y, err)
	}
	emptyTitleToast, err := NewToast(root, ToastOptions{Message: "Only message"})
	if err != nil {
		t.Fatalf("empty-title NewToast: %v", err)
	}
	emptyTitleA11y, err := emptyTitleToast.A11y()
	if err != nil || emptyTitleA11y.Name != "Only message" {
		t.Fatalf("empty-title toast a11y = %+v err=%v", emptyTitleA11y, err)
	}
	defaultTooltip, err := NewTooltip(root, TooltipOptions{Text: "Default tip"})
	if err != nil {
		t.Fatalf("default NewTooltip: %v", err)
	}
	defaultTooltipRecipe := PlainTooltipRecipe(PlainPalette())
	if defaultTooltip.Style() != defaultTooltipRecipe.Base ||
		defaultTooltip.TextStyle() != defaultTooltipRecipe.Text {
		t.Fatal("default NewTooltip did not use PlainTooltipRecipe")
	}
	defaultTooltipA11y, err := defaultTooltip.A11y()
	if err != nil || defaultTooltipA11y.Role != wenyi.A11yRoleTooltip || defaultTooltipA11y.Name != "Default tip" {
		t.Fatalf("default tooltip a11y = %+v err=%v", defaultTooltipA11y, err)
	}

	if _, err := NewToast(root, ToastOptions{Title: "only-title"}); err != nil {
		t.Fatalf("title-only NewToast: %v", err)
	}
	if err := defaultToast.Element.Destroy(); err != nil {
		t.Fatalf("defaultToast Destroy: %v", err)
	}
	if err := defaultTooltip.Element.Destroy(); err != nil {
		t.Fatalf("defaultTooltip Destroy: %v", err)
	}

	_, _, foreignRoot := newTestWindow(t)
	foreignButton, err := NewButton(foreignRoot, ButtonOptions{Label: "Foreign trigger"})
	if err != nil {
		t.Fatalf("foreign NewButton: %v", err)
	}
	staleButton, err := NewButton(root, ButtonOptions{Label: "Stale trigger"})
	if err != nil {
		t.Fatalf("stale NewButton: %v", err)
	}
	if err := staleButton.Destroy(); err != nil {
		t.Fatalf("stale NewButton Destroy: %v", err)
	}
	beforeInvalid := rootChildCount(t, root)

	badStyle := wenyi.NewStyle().Width(float32(math.NaN()))

	invalidToasts := []struct {
		name string
		opts ToastOptions
		want wenyi.Status
	}{
		{"title NUL", ToastOptions{Title: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"title UTF8", ToastOptions{Title: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"message NUL", ToastOptions{Message: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"message UTF8", ToastOptions{Message: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"negative duration", ToastOptions{Title: "x", DurationMS: -1}, wenyi.StatusInvalidArgument},
		{"negative queue", ToastOptions{Title: "x", QueueMax: -1}, wenyi.StatusInvalidArgument},
		{"invalid role", ToastOptions{Title: "x", BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"a11y name NUL", ToastOptions{Title: "x", BaseOptions: BaseOptions{A11y: A11yOptions{Name: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"debug UTF8", ToastOptions{Title: "x", BaseOptions: BaseOptions{DebugName: string([]byte{0xff})}}, wenyi.StatusInvalidArgument},
		{"base style NaN", ToastOptions{Title: "x", BaseOptions: BaseOptions{Style: &badStyle}}, wenyi.StatusInvalidArgument},
		{"recipe state style NaN", ToastOptions{Title: "x", Recipe: &Recipe{States: StateStyles{Hover: badStyle}}}, wenyi.StatusInvalidArgument},
		{"foreign trigger", ToastOptions{Title: "x", Trigger: foreignButton}, wenyi.StatusInvalidHandle},
		{"stale trigger", ToastOptions{Title: "x", Trigger: staleButton}, wenyi.StatusInvalidHandle},
	}
	for _, tc := range invalidToasts {
		if _, err := NewToast(root, tc.opts); err == nil {
			t.Fatalf("NewToast %s expected error", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if after := rootChildCount(t, root); after != beforeInvalid {
			t.Fatalf("NewToast %s leaked nodes: %d -> %d", tc.name, beforeInvalid, after)
		}
	}
	invalidTooltips := []struct {
		name string
		opts TooltipOptions
		want wenyi.Status
	}{
		{"text NUL", TooltipOptions{Text: "bad\x00"}, wenyi.StatusInvalidArgument},
		{"text UTF8", TooltipOptions{Text: string([]byte{0xff})}, wenyi.StatusInvalidArgument},
		{"negative delay", TooltipOptions{Text: "x", DelayMS: -1}, wenyi.StatusInvalidArgument},
		{"invalid role", TooltipOptions{Text: "x", BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}}}, wenyi.StatusInvalidArgument},
		{"a11y description NUL", TooltipOptions{Text: "x", BaseOptions: BaseOptions{A11y: A11yOptions{Description: "bad\x00"}}}, wenyi.StatusInvalidArgument},
		{"debug NUL", TooltipOptions{Text: "x", BaseOptions: BaseOptions{DebugName: "bad\x00"}}, wenyi.StatusInvalidArgument},
		{"base style NaN", TooltipOptions{Text: "x", BaseOptions: BaseOptions{Style: &badStyle}}, wenyi.StatusInvalidArgument},
		{"recipe state style NaN", TooltipOptions{Text: "x", Recipe: &Recipe{States: StateStyles{Focus: badStyle}}}, wenyi.StatusInvalidArgument},
		{"foreign anchor", TooltipOptions{Text: "x", Anchor: foreignButton}, wenyi.StatusInvalidHandle},
		{"stale anchor", TooltipOptions{Text: "x", Anchor: staleButton}, wenyi.StatusInvalidHandle},
	}
	for _, tc := range invalidTooltips {
		if _, err := NewTooltip(root, tc.opts); err == nil {
			t.Fatalf("NewTooltip %s expected error", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
		if after := rootChildCount(t, root); after != beforeInvalid {
			t.Fatalf("NewTooltip %s leaked nodes: %d -> %d", tc.name, beforeInvalid, after)
		}
	}
	if _, err := NewToast(nil, ToastOptions{Title: "x"}); err == nil {
		t.Fatal("NewToast(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewTooltip(nil, TooltipOptions{Text: "x"}); err == nil {
		t.Fatal("NewTooltip(nil) expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if after := rootChildCount(t, root); after != beforeInvalid {
		t.Fatalf("invalid nil-parent constructors leaked nodes: %d -> %d", beforeInvalid, after)
	}

	var nilTooltip *Tooltip
	requireStatus(t, nilTooltip.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilTooltip.Hide(), wenyi.StatusInvalidHandle)
	requireStatus(t, nilTooltip.Dismiss(), wenyi.StatusInvalidHandle)
	survivor, err := NewTooltip(root, TooltipOptions{Text: "survivor"})
	if err != nil {
		t.Fatalf("survivor NewTooltip: %v", err)
	}
	if err := survivor.Element.Destroy(); err != nil {
		t.Fatalf("survivor Destroy: %v", err)
	}
	requireStatus(t, survivor.Show(), wenyi.StatusInvalidHandle)
	requireStatus(t, survivor.Hide(), wenyi.StatusInvalidHandle)
	requireStatus(t, survivor.Dismiss(), wenyi.StatusInvalidHandle)
	if _, err := survivor.OnShown(func(wenyi.Event) {}); err == nil {
		t.Fatal("stale tooltip OnShown expected error")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit validation test: %v", err)
	}
}

func TestDataFeedbackInstancesKeepIndependentState(t *testing.T) {
	_, window, root := newTestWindow(t)

	toastA, err := NewToast(root, ToastOptions{
		Title: "Toast A", Message: "First",
		Recipe: &Recipe{
			Base: wenyi.NewStyle().Width(200).Background(wenyi.RGB(10, 60, 120)),
		},
	})
	if err != nil {
		t.Fatalf("toast A: %v", err)
	}
	toastB, err := NewToast(root, ToastOptions{
		Title: "Toast B", Message: "Second",
		Recipe: &Recipe{
			Base: wenyi.NewStyle().Width(240).Background(wenyi.RGB(120, 60, 10)),
		},
	})
	if err != nil {
		t.Fatalf("toast B: %v", err)
	}
	if err := toastA.Show(); err != nil {
		t.Fatalf("toast A Show: %v", err)
	}
	if !toastA.Open() || toastB.Open() {
		t.Fatalf("independent toast open states = A:%v B:%v", toastA.Open(), toastB.Open())
	}
	if toastA.Title() != "Toast A" || toastB.Title() != "Toast B" ||
		toastA.Style() == toastB.Style() {
		t.Fatal("toast instances share title or style state")
	}
	if err := toastA.Hide(); err != nil {
		t.Fatalf("toast A Hide: %v", err)
	}

	tipA, err := NewTooltip(root, TooltipOptions{Text: "Tip A", DelayMS: 10})
	if err != nil {
		t.Fatalf("tip A: %v", err)
	}
	tipB, err := NewTooltip(root, TooltipOptions{Text: "Tip B", DelayMS: 20})
	if err != nil {
		t.Fatalf("tip B: %v", err)
	}
	if err := tipA.Show(); err != nil {
		t.Fatalf("tip A Show: %v", err)
	}
	if !tipA.Open() || tipB.Open() {
		t.Fatalf("independent tooltip open states = A:%v B:%v", tipA.Open(), tipB.Open())
	}
	if tipA.Text() != "Tip A" || tipB.Text() != "Tip B" ||
		intProp(t, tipA.Element, wenyi.PropDelayMS) != 10 ||
		intProp(t, tipB.Element, wenyi.PropDelayMS) != 20 {
		t.Fatal("tooltip instances share text or delay state")
	}
	if err := tipA.Element.Destroy(); err != nil {
		t.Fatalf("tip A Destroy: %v", err)
	}
	if err := tipB.Show(); err != nil || !tipB.Open() {
		t.Fatalf("tip B after tip A destroy err=%v open=%v", err, tipB.Open())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit independent instances: %v", err)
	}
}
