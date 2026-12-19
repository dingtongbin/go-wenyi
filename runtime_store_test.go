// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestRuntimeInfoAndErrorState(t *testing.T) {
	app, rt, _ := newRuntimeTestApp(t)
	if rt == nil || rt.Store() == nil || rt.Components() == nil || rt.Router() == nil ||
		rt.Pages() == nil || rt.Windows() == nil || rt.Messages() == nil || rt.Tasks() == nil {
		t.Fatal("runtime API group accessor returned nil")
	}
	if app.Runtime() != rt {
		t.Fatal("App.Runtime did not return the same runtime")
	}
	if rt.Context() == nil {
		t.Fatal("Runtime.Context is nil")
	}
	info, err := rt.Info()
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.ABIMajor != 0 || info.FeatureLevel != 1 {
		t.Fatalf("unexpected ABI identity: %+v", info)
	}
	for _, feature := range []AppFeature{
		AppFeatureStore, AppFeatureTransactions, AppFeatureSelectors, AppFeatureBindings,
		AppFeatureSubscriptions, AppFeatureTasks, AppFeatureComponents, AppFeaturePages,
		AppFeatureRouter, AppFeatureWindows, AppFeatureMessages, AppFeatureWindowRouter,
		AppFeatureContext, AppFeatureKeyedChildren, AppFeatureRouterRestore,
		AppFeatureMessageRequests, AppFeatureWindowTasks, AppFeaturePageLoaders,
		AppFeatureTimers, AppFeaturePageScopes, AppFeaturePageViewState,
		AppFeatureErrorBoundaries, AppFeatureSceneContextBuilders,
		AppFeatureNativeForwarding, AppFeatureRuntimeHistory,
	} {
		if !rt.Supports(feature) || !info.Supports(feature) {
			t.Errorf("feature bit %#x not reported as supported", uint64(feature))
		}
	}
	if rt.Supports(AppFeature(1 << 40)) {
		t.Fatal("unknown feature bit must be unsupported")
	}
	rt.RequestFrame()

	svc := rt.Store()
	slice, err := svc.CreateSlice(SliceDesc{
		ID: 7, Scope: StoreScopeApp, Name: "test.slice",
		Fields: []FieldSpec{{Key: 1, Kind: KindInt64, Name: "count"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	requireStatus(t, svc.Set(slice, 1, StringValue("wrong kind")), StatusInvalidArgument)

	last, err := rt.LastError()
	if err != nil {
		t.Fatalf("LastError: %v", err)
	}
	if last.Status != StatusInvalidArgument || last.Operation != "store.set" || last.Message == "" {
		t.Fatalf("unexpected last error: %+v", last)
	}
	if err := rt.ClearError(); err != nil {
		t.Fatalf("ClearError: %v", err)
	}
	cleared, err := rt.LastError()
	if err != nil || cleared.Status != StatusOK {
		t.Fatalf("error not cleared: %+v err=%v", cleared, err)
	}
}

func TestRuntimeStoreTransactionsAndSubscriptions(t *testing.T) {
	_, rt, _ := newRuntimeTestApp(t)
	svc := rt.Store()

	slice, err := svc.CreateSlice(SliceDesc{
		ID: 101, Scope: StoreScopeApp, Name: "app.counter",
		Fields: []FieldSpec{
			{Key: 1, Kind: KindInt64, Name: "count"},
			{Key: 2, Kind: KindString, Name: "label"},
			{Key: 3, Kind: KindBool, Flags: StoreFieldReadOnly, Name: "readonly"},
		},
	})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	if _, err := svc.CreateSlice(SliceDesc{ID: 101, Scope: StoreScopeApp, Name: "dup"}); err == nil {
		t.Fatal("duplicate slice ID must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}
	requireStatus(t, svc.Set(slice, 1, IntValue(1)), StatusOK)
	requireStatus(t, svc.Set(slice, 2, StringValue("start")), StatusOK)
	requireStatus(t, svc.Set(slice, 3, BoolValue(true)), StatusReadOnly)
	requireStatus(t, svc.Set(slice, 99, IntValue(1)), StatusNotFound)
	requireStatus(t, svc.Set(slice, StoreKeyAny, IntValue(1)), StatusInvalidArgument)

	if got, err := svc.Get(slice, 1); err != nil || got.Kind != KindInt64 || got.Int64 != 1 {
		t.Fatalf("Get count = %+v err=%v", got, err)
	}
	if ok, err := svc.Contains(slice, 2); err != nil || !ok {
		t.Fatalf("Contains label = %v err=%v", ok, err)
	}
	if ok, err := svc.Contains(slice, 99); err != nil || ok {
		t.Fatalf("Contains missing = %v err=%v", ok, err)
	}
	requireStatus(t, func() error { _, err := svc.Get(slice, 99); return err }(), StatusNotFound)

	var anyEvents []StoreChange
	anySub, err := svc.Subscribe(slice, StoreKeyAny, func(change StoreChange) {
		stored := change
		if change.Old != nil {
			v := *change.Old
			stored.Old = &v
		}
		if change.New != nil {
			v := *change.New
			stored.New = &v
		}
		anyEvents = append(anyEvents, stored)
		// Mutating the copied callback values must not affect the store.
		if change.New != nil && change.New.Kind == KindString {
			change.New.String = "mutated-in-callback"
		}
	})
	if err != nil {
		t.Fatalf("Subscribe any: %v", err)
	}
	var countEvents []StoreChange
	countSub, err := svc.Subscribe(slice, 1, func(change StoreChange) {
		countEvents = append(countEvents, change)
	})
	if err != nil {
		t.Fatalf("Subscribe key: %v", err)
	}
	defer func() {
		_ = svc.Unsubscribe(anySub)
		_ = svc.Unsubscribe(countSub)
	}()

	// Transaction: read-your-writes inside, coalesced dispatch once at commit.
	sawTentative := int64(0)
	callbacksDuringTx := 0
	err = svc.Transaction(func(tx *StoreTx) error {
		if err := tx.Set(slice, 1, IntValue(2)); err != nil {
			return err
		}
		if err := tx.Set(slice, 2, StringValue("two")); err != nil {
			return err
		}
		if err := tx.Set(slice, 1, IntValue(3)); err != nil {
			return err
		}
		got, err := svc.Get(slice, 1)
		if err != nil {
			return err
		}
		sawTentative = got.Int64
		callbacksDuringTx = len(anyEvents)
		if labelVal, err := svc.Get(slice, 2); err != nil || labelVal.String != "two" {
			t.Fatalf("tentative label = %+v err=%v", labelVal, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Transaction commit: %v", err)
	}
	if sawTentative != 3 || callbacksDuringTx != 0 {
		t.Fatalf("read-your-writes=%d callbacksDuringTx=%d", sawTentative, callbacksDuringTx)
	}
	if len(anyEvents) != 2 {
		t.Fatalf("any store subscription events = %d, want 2 coalesced changes: %+v", len(anyEvents), anyEvents)
	}
	if len(countEvents) != 1 {
		t.Fatalf("key subscription events = %d, want 1", len(countEvents))
	}
	second := anyEvents[1]
	if second.Key != 2 || second.Old == nil || second.Old.String != "start" || second.New == nil || second.New.String != "two" {
		t.Fatalf("unexpected second change: %+v", second)
	}
	if got, _ := svc.Get(slice, 2); got.String != "two" {
		t.Fatalf("callback mutation leaked into store: %q", got.String)
	}
	if first := anyEvents[0]; first.Key != 1 || first.Old == nil || first.Old.Int64 != 1 || first.New == nil || first.New.Int64 != 3 {
		t.Fatalf("unexpected first change: %+v", first)
	}

	// Rollback on returned error restores all prior values and dispatches nothing.
	rollbackErr := errors.New("abort transaction")
	beforeEvents := len(anyEvents)
	err = svc.Transaction(func(tx *StoreTx) error {
		if err := tx.Set(slice, 1, IntValue(99)); err != nil {
			return err
		}
		if err := tx.Remove(slice, 2); err != nil {
			return err
		}
		if got, _ := svc.Get(slice, 1); got.Int64 != 99 {
			t.Fatalf("read-your-writes inside rollback tx = %d", got.Int64)
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("rollback error = %v, want %v", err, rollbackErr)
	}
	if got, _ := svc.Get(slice, 1); got.Int64 != 3 {
		t.Fatalf("count after rollback = %d", got.Int64)
	}
	if got, err := svc.Get(slice, 2); err != nil || got.String != "two" {
		t.Fatalf("label after rollback = %+v err=%v", got, err)
	}
	if len(anyEvents) != beforeEvents {
		t.Fatalf("rollback dispatched %d callbacks", len(anyEvents)-beforeEvents)
	}

	// Panic rolls back too and surfaces as an error.
	err = svc.Transaction(func(tx *StoreTx) error {
		if err := tx.Set(slice, 1, IntValue(123)); err != nil {
			return err
		}
		panic("boom")
	})
	if err == nil || !strings.Contains(err.Error(), "panicked") {
		t.Fatalf("panic transaction err = %v", err)
	}
	if got, _ := svc.Get(slice, 1); got.Int64 != 3 {
		t.Fatalf("count after panic rollback = %d", got.Int64)
	}

	// Explicit begin/rollback and commit forms.
	tx, err := svc.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction: %v", err)
	}
	if err := tx.Set(slice, 1, IntValue(4)); err != nil {
		t.Fatalf("tx.Set: %v", err)
	}
	if err := tx.Rollback(); err != nil {
		t.Fatalf("tx.Rollback: %v", err)
	}
	if err := tx.Set(slice, 1, IntValue(5)); err == nil {
		t.Fatal("inactive transaction must reject Set")
	}
	if got, _ := svc.Get(slice, 1); got.Int64 != 3 {
		t.Fatalf("count after explicit rollback = %d", got.Int64)
	}
	tx, err = svc.BeginTransaction()
	if err != nil {
		t.Fatalf("BeginTransaction 2: %v", err)
	}
	if err := tx.SetMany(slice, []AppValue{{Key: 1, Value: IntValue(6)}, {Key: 2, Value: StringValue("six")}}); err != nil {
		t.Fatalf("tx.SetMany: %v", err)
	}
	if err := tx.Commit(); err != nil {
		t.Fatalf("tx.Commit: %v", err)
	}
	if got, _ := svc.Get(slice, 1); got.Int64 != 6 {
		t.Fatalf("count after explicit commit = %d", got.Int64)
	}

	// Unsubscribe releases the callback; further changes are not observed.
	if err := svc.Unsubscribe(anySub); err != nil {
		t.Fatalf("Unsubscribe: %v", err)
	}
	if err := svc.Unsubscribe(countSub); err != nil {
		t.Fatalf("Unsubscribe key: %v", err)
	}
	before := len(anyEvents)
	if err := svc.Set(slice, 1, IntValue(7)); err != nil {
		t.Fatalf("Set after unsubscribe: %v", err)
	}
	if len(anyEvents) != before {
		t.Fatal("unsubscribed callback still fired")
	}
	if err := svc.DestroySlice(slice); err != nil {
		t.Fatalf("DestroySlice: %v", err)
	}
	if _, err := svc.Get(slice, 1); err == nil {
		t.Fatal("Get on destroyed slice must fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestRuntimeSelectorsAndBindings(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	svc := rt.Store()

	slice, err := svc.CreateSlice(SliceDesc{
		ID: 201, Scope: StoreScopeApp, Name: "app.state",
		Fields: []FieldSpec{
			{Key: 1, Kind: KindInt64, Name: "count"},
			{Key: 2, Kind: KindString, Name: "label"},
			{Key: 3, Kind: KindString, Name: "optional"},
		},
	})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	if err := svc.Set(slice, 1, IntValue(2)); err != nil {
		t.Fatal(err)
	}
	if err := svc.Set(slice, 2, StringValue("initial")); err != nil {
		t.Fatal(err)
	}

	computeCalls := 0
	double, err := svc.CreateSelector(SelectorDesc{
		ID: 202, Name: "double",
		Dependencies: []SelectorDep{{Slice: slice, Key: 1}},
		Compute: func() (Value, error) {
			computeCalls++
			v, err := svc.Get(slice, 1)
			if err != nil {
				return Value{}, err
			}
			return IntValue(v.Int64 * 2), nil
		},
	})
	if err != nil {
		t.Fatalf("CreateSelector: %v", err)
	}
	if _, err := svc.CreateSelector(SelectorDesc{
		ID: 202, Dependencies: []SelectorDep{{Slice: slice, Key: 1}},
		Compute: func() (Value, error) { return IntValue(0), nil },
	}); err == nil {
		t.Fatal("duplicate selector ID must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}

	v, err := svc.SelectorGet(double)
	if err != nil || v.Kind != KindInt64 || v.Int64 != 4 {
		t.Fatalf("SelectorGet = %+v err=%v", v, err)
	}
	if computeCalls != 1 {
		t.Fatalf("computeCalls = %d, want 1", computeCalls)
	}
	if _, err := svc.SelectorGet(double); err != nil {
		t.Fatal(err)
	}
	if computeCalls != 1 {
		t.Fatalf("cached selector recomputed: calls=%d", computeCalls)
	}

	var selectorValues []int64
	selSub, err := svc.SubscribeSelector(double, func(value Value) {
		selectorValues = append(selectorValues, value.Int64)
	})
	if err != nil {
		t.Fatalf("SubscribeSelector: %v", err)
	}
	defer func() { _ = svc.UnsubscribeSelector(selSub) }()

	// Unrelated key does not dirty or notify the selector.
	if err := svc.Set(slice, 2, StringValue("changed")); err != nil {
		t.Fatal(err)
	}
	if len(selectorValues) != 0 {
		t.Fatalf("unrelated key notified selector: %v", selectorValues)
	}
	// Dependent key notifies once with computed value after transaction commit.
	if err := svc.Transaction(func(tx *StoreTx) error {
		if err := tx.Set(slice, 1, IntValue(5)); err != nil {
			return err
		}
		return tx.Set(slice, 1, IntValue(6))
	}); err != nil {
		t.Fatal(err)
	}
	if len(selectorValues) != 1 || selectorValues[0] != 12 {
		t.Fatalf("selector notifications = %v, want [12]", selectorValues)
	}
	if got, _ := svc.SelectorGet(double); got.Int64 != 12 {
		t.Fatalf("SelectorGet after updates = %d", got.Int64)
	}
	if err := svc.UnsubscribeSelector(selSub); err != nil {
		t.Fatalf("UnsubscribeSelector: %v", err)
	}
	if err := svc.Set(slice, 1, IntValue(7)); err != nil {
		t.Fatal(err)
	}
	if len(selectorValues) != 1 {
		t.Fatal("unsubscribed selector callback fired")
	}

	// Native property binding: slice -> Text property.
	label := NewText(win.Root(), "replaced-by-binding",
		NewStyle().Width(160).Height(24), NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatalf("NewText: %v", label.Err())
	}
	binding, err := svc.BindSlice(label, PropText, slice, 2, 0)
	if err != nil {
		t.Fatalf("BindSlice: %v", err)
	}
	if got := label.Text(); got != "changed" {
		t.Fatalf("initial bound text = %q, want changed", got)
	}
	if err := svc.Transaction(func(tx *StoreTx) error {
		if err := tx.Set(slice, 2, StringValue("bound-value")); err != nil {
			return err
		}
		return tx.Set(slice, 1, IntValue(8))
	}); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "bound-value" {
		t.Fatalf("bound text after commit = %q", got)
	}
	if got, _ := svc.SelectorGet(double); got.Int64 != 16 {
		t.Fatalf("SelectorGet after binding tx = %d, want 16", got.Int64)
	}
	if err := svc.Unbind(binding); err != nil {
		t.Fatalf("Unbind: %v", err)
	}
	if err := svc.Set(slice, 2, StringValue("after-unbind")); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "bound-value" {
		t.Fatalf("unbound text changed to %q", got)
	}

	// Reset-on-missing clears the bound property when the key is absent.
	if err := svc.Set(slice, 3, StringValue("present")); err != nil {
		t.Fatal(err)
	}
	resetLabel := NewText(win.Root(), "keep", NewStyle().Width(160).Height(24), NewTextStyle().Size(14))
	if resetLabel.Err() != nil {
		t.Fatal(resetLabel.Err())
	}
	resetBinding, err := svc.BindSlice(resetLabel, PropText, slice, 3, BindingResetOnMissing)
	if err != nil {
		t.Fatalf("BindSlice reset: %v", err)
	}
	if got := resetLabel.Text(); got != "present" {
		t.Fatalf("reset binding initial text = %q", got)
	}
	if err := svc.Remove(slice, 3); err != nil {
		t.Fatal(err)
	}
	if got := resetLabel.Text(); got != "" {
		t.Fatalf("reset-on-missing text = %q, want empty default", got)
	}
	if err := svc.Unbind(resetBinding); err != nil {
		t.Fatal(err)
	}

	// Selector binding to another text property; compute returns string.
	titleSel, err := svc.CreateSelector(SelectorDesc{
		ID: 203, Name: "title",
		Dependencies: []SelectorDep{{Slice: slice, Key: 1}},
		Compute: func() (Value, error) {
			v, err := svc.Get(slice, 1)
			if err != nil {
				return Value{}, err
			}
			return StringValue(fmt.Sprintf("title-%d", v.Int64)), nil
		},
	})
	if err != nil {
		t.Fatalf("CreateSelector title: %v", err)
	}
	title := NewText(win.Root(), "none", NewStyle().Width(160).Height(24), NewTextStyle().Size(14))
	if title.Err() != nil {
		t.Fatal(title.Err())
	}
	selBinding, err := svc.BindSelector(title, PropText, titleSel, 0)
	if err != nil {
		t.Fatalf("BindSelector: %v", err)
	}
	if got := title.Text(); got != "title-8" {
		t.Fatalf("selector-bound text = %q", got)
	}
	if err := svc.Set(slice, 1, IntValue(9)); err != nil {
		t.Fatal(err)
	}
	if got := title.Text(); got != "title-9" {
		t.Fatalf("selector-bound text after update = %q", got)
	}
	if err := svc.Unbind(selBinding); err != nil {
		t.Fatal(err)
	}
	if err := svc.DestroySelector(titleSel); err != nil {
		t.Fatalf("DestroySelector: %v", err)
	}
	if _, err := svc.SelectorGet(titleSel); err == nil {
		t.Fatal("SelectorGet on destroyed selector must fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := svc.DestroySelector(double); err != nil {
		t.Fatalf("DestroySelector double: %v", err)
	}
	// Destroying a bound selector removes its bindings automatically.
	if _, err := svc.SelectorGet(double); err == nil {
		t.Fatal("SelectorGet on destroyed double must fail")
	}
}
