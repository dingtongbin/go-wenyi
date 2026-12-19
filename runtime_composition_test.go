// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"strings"
	"testing"
)

// TestHeadlessRuntimeComposition builds one small composition using the
// native runtime end to end: a page builder creates ordinary base components
// and an application component instance, a store selector is bound to a text
// property, a button action mutates store state in a transaction, the bound
// text updates inside the native commit, component state/effects and page task
// scopes run, and the result is committed and dumped.
func TestHeadlessRuntimeComposition(t *testing.T) {
	app, rt, win := newRuntimeTestApp(t)
	store := rt.Store()
	comps := rt.Components()
	router := rt.Router()
	tasks := rt.Tasks()

	const (
		stateCountKey  = uint64(1)
		stateStatusKey = uint64(2)
		badgePropLabel = uint64(1)
		badgeStateKey  = uint64(1)
		badgeDefID     = uint64(9701)
		routeID        = uint64(9702)
	)
	slice, err := store.CreateSlice(SliceDesc{
		ID: 9700, Scope: StoreScopeApp, Name: "composition.state",
		Fields: []FieldSpec{
			{Key: stateCountKey, Kind: KindInt64, Name: "count"},
			{Key: stateStatusKey, Kind: KindString, Name: "status"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set(slice, stateCountKey, IntValue(1)); err != nil {
		t.Fatal(err)
	}
	if err := store.Set(slice, stateStatusKey, StringValue("idle")); err != nil {
		t.Fatal(err)
	}
	summary, err := store.CreateSelector(SelectorDesc{
		ID: 9703, Name: "composition.summary",
		Dependencies: []SelectorDep{{Slice: slice, Key: stateCountKey}},
		Compute: func() (Value, error) {
			v, err := store.Get(slice, stateCountKey)
			if err != nil {
				return Value{}, err
			}
			return StringValue(fmt.Sprintf("Count: %d", v.Int64)), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	badgeTexts := make(map[ComponentInstance]*Element)
	badgeEffectEvents := 0
	badgeDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: badgeDefID, Name: "composition.badge",
		Props:        []FieldSpec{{Key: badgePropLabel, Kind: KindString, Name: "label"}},
		State:        []FieldSpec{{Key: badgeStateKey, Kind: KindInt64, Name: "clicks"}},
		UpdatePolicy: ComponentUpdateRebuild,
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			label, _ := comps.GetProp(ctx.Instance, badgePropLabel)
			row := NewRow(parent, NewStyle().Width(220).Height(28).AlignItems(AlignCenter))
			if row.Err() != nil {
				return nil, row.Err()
			}
			text := NewText(row, label.String, NewStyle().Width(200).Height(22), NewTextStyle().Size(13))
			if text.Err() != nil {
				return nil, text.Err()
			}
			badgeTexts[ctx.Instance] = text
			return row, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}

	var pageSummary *Element
	var pageButton *Element
	var pageBadge ComponentInstance
	route, err := router.Register(RouteDesc{
		ID: routeID, Path: "/dashboard", Name: "dashboard",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(320).Height(180).Gap(6).Padding(8))
			if col.Err() != nil {
				return nil, col.Err()
			}
			heading := NewText(col, "Dashboard", NewStyle().Width(300).Height(26), NewTextStyle().Size(18))
			if heading.Err() != nil {
				return nil, heading.Err()
			}
			pageSummary = NewText(col, "stale", NewStyle().Width(300).Height(22), NewTextStyle().Size(14))
			if pageSummary.Err() != nil {
				return nil, pageSummary.Err()
			}
			pageButton = NewButton(col, "Add", NewStyle().Width(90).Height(30).PaddingHV(4, 10), NewTextStyle().Size(13))
			if pageButton.Err() != nil {
				return nil, pageButton.Err()
			}
			badge, err := comps.CreateOn(col, badgeDef, 100, AppValue{Key: badgePropLabel, Value: StringValue("Badge ready")})
			if err != nil {
				return nil, err
			}
			pageBadge = badge
			text := badgeTexts[badge]
			if text == nil || text.Text() != "Badge ready" {
				return nil, fmt.Errorf("badge builder did not compose expected text")
			}
			return col, nil
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(route); err != nil {
		t.Fatalf("Navigate: %v", err)
	}
	page, _, err := router.Current()
	if err != nil {
		t.Fatal(err)
	}
	if pageSummary == nil || pageButton == nil || pageBadge == 0 {
		t.Fatal("page builder did not capture components")
	}
	if _, err := store.BindSelector(pageSummary, PropText, summary, 0); err != nil {
		t.Fatalf("BindSelector: %v", err)
	}
	if pageSummary.Text() != "Count: 1" {
		t.Fatalf("initial bound summary = %q", pageSummary.Text())
	}
	if err := comps.SetState(pageBadge, badgeStateKey, IntValue(2)); err != nil {
		t.Fatalf("SetState badge: %v", err)
	}
	effect, err := comps.AddEffect(pageBadge, []uint64{badgeStateKey}, func(ComponentInstance, EffectPhase, Effect) error {
		badgeEffectEvents++
		return nil
	})
	if err != nil {
		t.Fatalf("AddEffect badge: %v", err)
	}
	defer func() { _ = comps.RemoveEffect(pageBadge, effect) }()
	if badgeEffectEvents != 1 {
		t.Fatalf("initial badge effect runs = %d", badgeEffectEvents)
	}

	activationSub, err := pageButton.OnActivate(func(Event) {
		if err := store.Transaction(func(tx *StoreTx) error {
			current, err := store.Get(slice, stateCountKey)
			if err != nil {
				return err
			}
			if err := tx.Set(slice, stateCountKey, IntValue(current.Int64+1)); err != nil {
				return err
			}
			return tx.Set(slice, stateStatusKey, StringValue("active"))
		}); err != nil {
			t.Errorf("activation transaction: %v", err)
		}
	})
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	defer activationSub.Close()

	for i := 0; i < 3; i++ {
		if err := pageButton.Activate(); err != nil {
			t.Fatalf("Activate %d: %v", i, err)
		}
	}
	if got, _ := store.Get(slice, stateCountKey); got.Int64 != 4 {
		t.Fatalf("store count = %d, want 4", got.Int64)
	}
	if got, _ := store.Get(slice, stateStatusKey); got.String != "active" {
		t.Fatalf("store status = %q", got.String)
	}
	if got := pageSummary.Text(); got != "Count: 4" {
		t.Fatalf("bound summary after actions = %q", got)
	}
	if err := comps.SetProps(pageBadge, []AppValue{{Key: badgePropLabel, Value: StringValue("Badge updated")}}); err != nil {
		t.Fatalf("SetProps badge: %v", err)
	}
	badgeText := badgeTexts[pageBadge]
	if badgeText == nil || badgeText.Text() != "Badge updated" {
		t.Fatalf("rebuilt badge text = %v", badgeText)
	}
	if err := comps.SetState(pageBadge, badgeStateKey, IntValue(3)); err != nil {
		t.Fatal(err)
	}
	if badgeEffectEvents != 3 {
		t.Fatalf("badge effect runs after state update = %d, want 3", badgeEffectEvents)
	}

	pageTaskRuns := 0
	if _, err := tasks.PostForPage(page, 0, func() { pageTaskRuns++ }); err != nil {
		t.Fatalf("PostForPage: %v", err)
	}
	if ran, err := tasks.Pump(8); err != nil || ran != 1 || pageTaskRuns != 1 {
		t.Fatalf("page task pump ran=%d runs=%d err=%v", ran, pageTaskRuns, err)
	}

	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree, err := win.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	for _, want := range []string{"Dashboard", "Count: 4", "Badge updated"} {
		if !strings.Contains(tree, want) {
			t.Fatalf("tree missing %q: %.400s", want, tree)
		}
	}
	app.Close()
	if rt.Context() != nil {
		t.Fatal("runtime context still reports live after App.Close")
	}
	requireStatus(t, store.Set(slice, stateCountKey, IntValue(99)), StatusInvalidHandle)
}
