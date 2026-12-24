// SPDX-License-Identifier: Apache-2.0

package components

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func requireTargetUnchanged(t *testing.T, target *wenyi.Element, a11y wenyi.A11yInfo, relations wenyi.A11yRelations) {
	t.Helper()
	afterA11y, err := target.A11y()
	if err != nil || afterA11y != a11y {
		t.Fatalf("target a11y mutated: before=%+v after=%+v err=%v", a11y, afterA11y, err)
	}
	afterRelations, err := target.A11yRelations()
	if err != nil || afterRelations != relations {
		t.Fatalf("target relations mutated: before=%+v after=%+v err=%v", relations, afterRelations, err)
	}
}

func TestRelatedElementRejectsMultiWindowSameAppTargets(t *testing.T) {
	app, _, root1 := newTestWindow(t)
	secondWindow, err := app.NewWindow(wenyi.WindowOptions{Title: "second-headless", Show: false})
	if err != nil {
		t.Fatalf("second headless NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = secondWindow.Close() })
	root2 := secondWindow.Root()

	// Headless windows share the native context/root, so their root wrappers
	// collide numerically while belonging to distinct Window scene identities.
	if root1.Handle() != root2.Handle() {
		t.Fatalf("headless root handles = %#x/%#x, expected colliding shared-context root",
			root1.Handle(), root2.Handle())
	}
	resolved, err := root1.Wrap(root2.Handle())
	if err != nil || resolved == nil || resolved.Handle() != root2.Handle() {
		t.Fatalf("root1.Wrap(colliding root handle) = %v err=%v; want live node", resolved, err)
	}

	secondButton, err := NewButton(root2, ButtonOptions{Label: "second window button"})
	if err != nil {
		t.Fatalf("second window NewButton: %v", err)
	}
	resolvedButton, err := root1.Wrap(secondButton.Handle())
	if err != nil || resolvedButton == nil || resolvedButton.Handle() != secondButton.Handle() {
		t.Fatalf("root1.Wrap(second-window handle) = %v err=%v; want live node", resolvedButton, err)
	}
	buttonA11y, err := secondButton.A11y()
	if err != nil {
		t.Fatalf("second button A11y: %v", err)
	}
	buttonRelations, err := secondButton.A11yRelations()
	if err != nil {
		t.Fatalf("second button A11yRelations: %v", err)
	}

	before := rootChildCount(t, root1)
	for _, target := range []*wenyi.Element{root2, secondButton} {
		if _, err := NewToast(root1, ToastOptions{Title: "cross-window", Trigger: target}); err == nil {
			t.Fatal("NewToast accepted a second-window Trigger on the same App")
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
		if _, err := NewTooltip(root1, TooltipOptions{Text: "cross-window", Anchor: target}); err == nil {
			t.Fatal("NewTooltip accepted a second-window Anchor on the same App")
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
		if after := rootChildCount(t, root1); after != before {
			t.Fatalf("rejected cross-window related element leaked nodes: %d -> %d", before, after)
		}
	}
	requireTargetUnchanged(t, secondButton, buttonA11y, buttonRelations)

	// Valid same-scene trigger/anchor targets still succeed and wire normally.
	trigger, err := NewButton(root1, ButtonOptions{Label: "same-scene trigger"})
	if err != nil {
		t.Fatalf("same-scene trigger: %v", err)
	}
	toast, err := NewToast(root1, ToastOptions{Title: "same-scene toast", Trigger: trigger})
	if err != nil {
		t.Fatalf("NewToast with same-scene Trigger: %v", err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != toast.Handle() {
		t.Fatalf("same-scene trigger relations = %+v err=%v, want controls=%#x",
			triggerRelations, err, toast.Handle())
	}
	anchor, err := NewBox(root1, BaseOptions{})
	if err != nil {
		t.Fatalf("same-scene anchor: %v", err)
	}
	tooltip, err := NewTooltip(root1, TooltipOptions{Text: "same-scene tip", Anchor: anchor})
	if err != nil {
		t.Fatalf("NewTooltip with same-scene Anchor: %v", err)
	}
	anchorValues, err := tooltip.GetMany([]wenyi.Property{wenyi.PropAnchor})
	if err != nil || len(anchorValues) != 1 || anchorValues[0].Kind != wenyi.KindHandle ||
		anchorValues[0].Handle != anchor.Handle() {
		t.Fatalf("same-scene tooltip anchor = %+v err=%v, want %#x",
			anchorValues, err, anchor.Handle())
	}
}

func TestRelatedElementRejectsNativeSecondWindowSameAppTargets(t *testing.T) {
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

	target, err := NewButton(root2, ButtonOptions{Label: "native second window button"})
	if err != nil {
		t.Fatalf("native second window NewButton: %v", err)
	}
	// The target belongs to the same App and its handle resolves through the
	// shared native node store even from the parent's scene context. Only exact
	// same-scene identity distinguishes the two native window scenes.
	if target.App() != root1.App() {
		t.Fatal("native second-window target should belong to the same App")
	}
	resolved, err := root1.Wrap(target.Handle())
	if err != nil || resolved == nil || resolved.Handle() != target.Handle() {
		t.Fatalf("root1.Wrap(native second-window handle) = %v err=%v; want live node", resolved, err)
	}
	a11y, err := target.A11y()
	if err != nil {
		t.Fatalf("native target A11y: %v", err)
	}
	relations, err := target.A11yRelations()
	if err != nil {
		t.Fatalf("native target A11yRelations: %v", err)
	}
	before1 := rootChildCount(t, root1)
	before2 := rootChildCount(t, root2)

	if _, err := NewToast(root1, ToastOptions{Title: "native cross-window", Trigger: target}); err == nil {
		t.Fatal("NewToast accepted a native second-window Trigger on the same App")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := NewTooltip(root1, TooltipOptions{Text: "native cross-window", Anchor: target}); err == nil {
		t.Fatal("NewTooltip accepted a native second-window Anchor on the same App")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if after := rootChildCount(t, root1); after != before1 {
		t.Fatalf("rejected native cross-window target leaked parent nodes: %d -> %d", before1, after)
	}
	if after := rootChildCount(t, root2); after != before2 {
		t.Fatalf("rejected native cross-window target leaked target window nodes: %d -> %d", before2, after)
	}
	requireTargetUnchanged(t, target, a11y, relations)

	trigger, err := NewButton(root1, ButtonOptions{Label: "native same-scene trigger"})
	if err != nil {
		t.Fatalf("native same-scene trigger: %v", err)
	}
	toast, err := NewToast(root1, ToastOptions{Title: "native toast", Trigger: trigger})
	if err != nil {
		t.Fatalf("native NewToast same-scene Trigger: %v", err)
	}
	triggerRelations, err := trigger.A11yRelations()
	if err != nil || triggerRelations.Controls != toast.Handle() {
		t.Fatalf("native same-scene trigger relations = %+v err=%v", triggerRelations, err)
	}
	anchor, err := NewBox(root1, BaseOptions{})
	if err != nil {
		t.Fatalf("native same-scene anchor: %v", err)
	}
	tooltip, err := NewTooltip(root1, TooltipOptions{Text: "native tip", Anchor: anchor})
	if err != nil {
		t.Fatalf("native NewTooltip same-scene Anchor: %v", err)
	}
	anchorValues, err := tooltip.GetMany([]wenyi.Property{wenyi.PropAnchor})
	if err != nil || len(anchorValues) != 1 || anchorValues[0].Kind != wenyi.KindHandle ||
		anchorValues[0].Handle != anchor.Handle() {
		t.Fatalf("native tooltip anchor = %+v err=%v, want %#x",
			anchorValues, err, anchor.Handle())
	}
}
