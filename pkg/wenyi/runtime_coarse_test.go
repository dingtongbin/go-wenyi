// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestRuntimeCoarseABIBatching(t *testing.T) {
	app, rt, win := newRuntimeTestApp(t)
	store := rt.Store()
	comps := rt.Components()

	const (
		propText  = uint64(1)
		stateText = uint64(2)
		stateNum  = uint64(3)
	)
	slice, err := store.CreateSlice(SliceDesc{
		ID: 9600, Scope: StoreScopeApp, Name: "coarse.state",
		Fields: []FieldSpec{{Key: 1, Kind: KindString, Name: "label"}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Set(slice, 1, StringValue("init")); err != nil {
		t.Fatal(err)
	}
	label := NewText(win.Root(), "placeholder", NewStyle().Width(200).Height(24), NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatal(label.Err())
	}

	def, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 9601, Name: "coarse.card",
		Props: []FieldSpec{
			{Key: propText, Kind: KindString, Name: "text"},
			{Key: stateText, Kind: KindString, Name: "extra"},
			{Key: stateNum, Kind: KindInt64, Name: "num"},
		},
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			col := NewColumn(ctx.ParentElement(), NewStyle().Width(200).Height(50))
			if col.Err() != nil {
				return nil, col.Err()
			}
			return col, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	inst, err := comps.CreateOn(win.Root(), def, 0)
	if err != nil {
		t.Fatal(err)
	}

	parentDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 9602, Name: "coarse.parent",
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			col := NewColumn(ctx.ParentElement(), NewStyle().Width(200).Height(80))
			return col, col.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	childDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 9603, Name: "coarse.child",
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			el := NewText(ctx.ParentElement(), "child", NewStyle().Width(180).Height(22), NewTextStyle().Size(13))
			return el, el.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	parentInst, err := comps.CreateOn(win.Root(), parentDef, 0)
	if err != nil {
		t.Fatal(err)
	}

	var storeEvents int
	if _, err := store.Subscribe(slice, 1, func(StoreChange) { storeEvents++ }); err != nil {
		t.Fatal(err)
	}
	w, err := rt.Windows().Register(AppWindowDesc{ID: 9604, Name: "coarse-window"})
	if err != nil {
		t.Fatal(err)
	}
	var messageEvents int
	if _, err := rt.Messages().Subscribe(w, 9605, func(AppWindow, AppWindow, Message, *Value) {
		messageEvents++
	}); err != nil {
		t.Fatal(err)
	}

	// Replace the app API table with counting wrappers to observe the exact
	// ABI boundary used by coarse Go calls.
	origAPI := app.api
	cloned := *origAPI
	hits := make(map[string]int)
	reset := func() {
		for k := range hits {
			delete(hits, k)
		}
	}
	cloned.ComponentSet = func(ctx unsafe.Pointer, component uint64, prop uint32, value *cabi.Value) int32 {
		hits["ComponentSet"]++
		return origAPI.ComponentSet(ctx, component, prop, value)
	}
	cloned.StoreBind = func(storePtr unsafe.Pointer, desc *cabi.StoreBindingDesc, out *uint64) int32 {
		hits["StoreBind"]++
		return origAPI.StoreBind(storePtr, desc, out)
	}
	cloned.StoreTransactionBegin = func(storePtr unsafe.Pointer, out *uint64) int32 {
		hits["StoreTransactionBegin"]++
		return origAPI.StoreTransactionBegin(storePtr, out)
	}
	cloned.StoreTransactionCommit = func(storePtr unsafe.Pointer, tx uint64) int32 {
		hits["StoreTransactionCommit"]++
		return origAPI.StoreTransactionCommit(storePtr, tx)
	}
	cloned.StoreSet = func(storePtr unsafe.Pointer, sliceID uint64, key uint64, value *cabi.Value) int32 {
		hits["StoreSet"]++
		return origAPI.StoreSet(storePtr, sliceID, key, value)
	}
	cloned.AppComponentSetProps = func(appPtr unsafe.Pointer, instance uint64, props *cabi.AppValue, count uint32) int32 {
		hits["AppComponentSetProps"]++
		return origAPI.AppComponentSetProps(appPtr, instance, props, count)
	}
	cloned.AppComponentReconcileChildren = func(appPtr unsafe.Pointer, parent uint64, children *cabi.AppComponentChildDesc, count uint32) int32 {
		hits["AppComponentReconcileChildren"]++
		return origAPI.AppComponentReconcileChildren(appPtr, parent, children, count)
	}
	cloned.AppPumpTasks = func(appPtr unsafe.Pointer, maxTasks uint32, outRan *uint32) int32 {
		hits["AppPumpTasks"]++
		return origAPI.AppPumpTasks(appPtr, maxTasks, outRan)
	}
	cloned.AppPumpMessages = func(appPtr unsafe.Pointer, maxMessages uint32, outDelivered *uint32) int32 {
		hits["AppPumpMessages"]++
		return origAPI.AppPumpMessages(appPtr, maxMessages, outDelivered)
	}
	app.api = &cloned
	win.api = &cloned
	defer func() {
		app.api = origAPI
		win.api = origAPI
	}()

	// One bind call applies natively; no Go-level ComponentSet is issued.
	reset()
	if _, err := store.BindSlice(label, PropText, slice, 1, 0); err != nil {
		t.Fatalf("BindSlice: %v", err)
	}
	if hits["StoreBind"] != 1 || hits["ComponentSet"] != 0 {
		t.Fatalf("binding ABI calls = %v, want one StoreBind and zero ComponentSet", hits)
	}
	if label.Text() != "init" {
		t.Fatalf("initial bound text = %q", label.Text())
	}

	// Five writes in one transaction: one begin, five sets, one commit, one
	// coalesced store notification, and the bound property updates inside the
	// native commit with zero Go ComponentSet calls.
	reset()
	if err := store.Transaction(func(tx *StoreTx) error {
		for i := 1; i <= 5; i++ {
			if err := tx.Set(slice, 1, StringValue(fmt.Sprintf("v%d", i))); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		t.Fatalf("Transaction: %v", err)
	}
	if hits["StoreTransactionBegin"] != 1 || hits["StoreTransactionCommit"] != 1 ||
		hits["StoreSet"] != 5 || hits["ComponentSet"] != 0 {
		t.Fatalf("transaction ABI calls = %v", hits)
	}
	if storeEvents != 1 || label.Text() != "v5" {
		t.Fatalf("coalesced subscription events=%d bound text=%q", storeEvents, label.Text())
	}

	// Batch props use one ABI call for three props.
	reset()
	if err := comps.SetProps(inst, []AppValue{
		{Key: propText, Value: StringValue("a")},
		{Key: stateText, Value: StringValue("b")},
		{Key: stateNum, Value: IntValue(3)},
	}); err != nil {
		t.Fatalf("SetProps: %v", err)
	}
	if hits["AppComponentSetProps"] != 1 {
		t.Fatalf("SetProps ABI calls = %v, want 1", hits)
	}

	// Keyed reconcile uses one batch ABI call for three children.
	reset()
	if err := comps.ReconcileChildren(parentInst, []ComponentChild{
		{Definition: childDef, Key: 1},
		{Definition: childDef, Key: 2},
		{Definition: childDef, Key: 3},
	}); err != nil {
		t.Fatalf("ReconcileChildren: %v", err)
	}
	if hits["AppComponentReconcileChildren"] != 1 {
		t.Fatalf("ReconcileChildren ABI calls = %v, want 1", hits)
	}

	// One task, one message, one batched Runtime.Pump -> one pump call each.
	reset()
	if _, err := rt.Tasks().Post(func() {}); err != nil {
		t.Fatal(err)
	}
	if err := rt.Messages().Send(w, w, 9605, nil); err != nil {
		t.Fatal(err)
	}
	result, err := rt.Pump(16)
	if err != nil {
		t.Fatalf("Runtime.Pump: %v", err)
	}
	if result.TasksRan != 1 || result.MessagesDelivered != 1 || hits["AppPumpTasks"] != 1 || hits["AppPumpMessages"] != 1 {
		t.Fatalf("pump result=%+v ABI calls=%v", result, hits)
	}
	if messageEvents != 1 {
		t.Fatalf("message events = %d", messageEvents)
	}
}
