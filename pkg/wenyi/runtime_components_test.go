// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"fmt"
	"testing"
)

func TestRuntimeComponentPropsStateEffectsSlots(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	comps := rt.Components()

	const (
		propLabel = uint64(1)
		propCount = uint64(2)
		stateMain = uint64(1)
		stateAux  = uint64(2)
		slotHead  = uint64(1)
	)

	var buildCalls int
	texts := make(map[ComponentInstance]*Element)
	var def ComponentDefID
	var err error
	def, err = comps.RegisterDefinition(ComponentDefDesc{
		ID: 300, Name: "counter.card",
		Props: []FieldSpec{
			{Key: propLabel, Kind: KindString, Name: "label"},
			{Key: propCount, Kind: KindInt64, Name: "count"},
		},
		State: []FieldSpec{
			{Key: stateMain, Kind: KindInt64, Name: "local"},
			{Key: stateAux, Kind: KindBool, Name: "open"},
		},
		Slots: []SlotSpec{{Key: slotHead, Name: "header"}},
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			buildCalls++
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(180).Height(60).Gap(2))
			if col.Err() != nil {
				return nil, col.Err()
			}
			text := NewText(col, "built", NewStyle().Width(180).Height(24), NewTextStyle().Size(14))
			if text.Err() != nil {
				return nil, text.Err()
			}
			texts[ctx.Instance] = text
			return col, nil
		},
	})
	if err != nil {
		t.Fatalf("RegisterDefinition: %v", err)
	}
	if _, err := comps.RegisterDefinition(ComponentDefDesc{ID: 300, Build: func(ComponentBuildContext) (*Element, error) { return nil, nil }}); err == nil {
		t.Fatal("duplicate definition ID must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}

	inst, err := comps.CreateOn(win.Root(), def, 0,
		AppValue{Key: propLabel, Value: StringValue("hello")},
		AppValue{Key: propCount, Value: IntValue(1)},
	)
	if err != nil {
		t.Fatalf("CreateOn: %v", err)
	}
	if buildCalls != 1 {
		t.Fatalf("buildCalls = %d, want 1", buildCalls)
	}
	if root, err := comps.GetRoot(inst); err != nil || root == 0 {
		t.Fatalf("GetRoot = %d err=%v", root, err)
	}
	props, err := comps.GetProps(inst)
	if err != nil {
		t.Fatalf("GetProps: %v", err)
	}
	if len(props) != 2 || props[0].Key != propLabel || props[0].Value.String != "hello" ||
		props[1].Key != propCount || props[1].Value.Int64 != 1 {
		t.Fatalf("unexpected props: %+v", props)
	}
	if v, err := comps.GetProp(inst, propLabel); err != nil || v.String != "hello" {
		t.Fatalf("GetProp label = %+v err=%v", v, err)
	}
	requireStatus(t, comps.SetProps(inst, []AppValue{
		{Key: propLabel, Value: StringValue("world")},
		{Key: propCount, Value: IntValue(2)},
	}), StatusOK)
	if buildCalls != 1 {
		t.Fatalf("BindOnly SetProps rebuilt component: buildCalls=%d", buildCalls)
	}
	if v, _ := comps.GetProp(inst, propLabel); v.String != "world" {
		t.Fatalf("updated label = %q", v.String)
	}
	requireStatus(t, comps.SetProps(inst, []AppValue{{Key: propLabel, Value: IntValue(5)}}), StatusInvalidArgument)

	if err := comps.SetKey(inst, 55); err != nil {
		t.Fatalf("SetKey: %v", err)
	}
	found, err := comps.FindChild(0, 55)
	if err != nil || found != inst {
		t.Fatalf("FindChild = %d err=%v, want %d", found, err, inst)
	}
	requireStatus(t, func() error { _, err := comps.FindChild(0, 56); return err }(), StatusNotFound)

	// Component-local state and dependency-tracked effects.
	var events []string
	eff, err := comps.AddEffect(inst, []uint64{stateMain}, func(instance ComponentInstance, phase EffectPhase, effect Effect) error {
		if instance != inst || effect == 0 {
			return &Error{Op: "effect", Status: StatusInvalidArgument, Message: "wrong effect args"}
		}
		name := "run"
		if phase == EffectPhaseCleanup {
			name = "cleanup"
		}
		events = append(events, name)
		return nil
	})
	if err != nil {
		t.Fatalf("AddEffect: %v", err)
	}
	if len(events) != 1 || events[0] != "run" {
		t.Fatalf("initial effect events = %v", events)
	}
	if err := comps.SetState(inst, stateMain, IntValue(4)); err != nil {
		t.Fatalf("SetState: %v", err)
	}
	if v, err := comps.GetState(inst, stateMain); err != nil || v.Int64 != 4 {
		t.Fatalf("GetState = %+v err=%v", v, err)
	}
	want := []string{"run", "cleanup", "run"}
	if fmt.Sprint(events) != fmt.Sprint(want) {
		t.Fatalf("effect events after SetState = %v, want %v", events, want)
	}
	if err := comps.SetState(inst, stateAux, BoolValue(true)); err != nil {
		t.Fatalf("SetState aux: %v", err)
	}
	if len(events) != 3 {
		t.Fatalf("unrelated state key ran effect: %v", events)
	}
	if ran, err := comps.RunEffects(inst); err != nil || ran != 0 {
		t.Fatalf("RunEffects clean = %d err=%v", ran, err)
	}
	if err := comps.RemoveEffect(inst, eff); err != nil {
		t.Fatalf("RemoveEffect: %v", err)
	}
	if events[len(events)-1] != "cleanup" {
		t.Fatalf("RemoveEffect did not run cleanup: %v", events)
	}
	if err := comps.SetState(inst, stateMain, IntValue(5)); err != nil {
		t.Fatal(err)
	}
	if len(events) != 4 {
		t.Fatalf("removed effect ran again: %v", events)
	}

	// Effect callback errors are reported through the component error path
	// while the effect handle stays removable.
	failEff, err := comps.AddEffect(inst, []uint64{stateMain}, func(ComponentInstance, EffectPhase, Effect) error {
		return errors.New("effect callback failed")
	})
	requireStatus(t, err, StatusInvalidState)
	if failEff == 0 {
		t.Fatal("failed effect must still return its handle")
	}
	errInfo, err := comps.GetError(inst)
	if err != nil || errInfo.Status != StatusInvalidState || errInfo.Message == "" {
		t.Fatalf("component error = %+v err=%v", errInfo, err)
	}
	if err := comps.RemoveEffect(inst, failEff); err != nil {
		t.Fatalf("RemoveEffect failed effect: %v", err)
	}

	// Slots attach/get/detach using ordinary public base component elements.
	badge := NewBadge(win.Root(), "slot-node", NewStyle().Height(22), NewTextStyle().Size(12))
	if badge.Err() != nil {
		t.Fatal(badge.Err())
	}
	requireStatus(t, comps.AttachSlot(inst, 99, badge.Handle()), StatusNotFound)
	requireStatus(t, comps.AttachSlot(inst, slotHead, badge.Handle()), StatusOK)
	if got, err := comps.GetSlot(inst, slotHead); err != nil || got != badge.Handle() {
		t.Fatalf("GetSlot = %d err=%v", got, err)
	}
	if err := comps.DetachSlot(inst, slotHead); err != nil {
		t.Fatalf("DetachSlot: %v", err)
	}
	requireStatus(t, func() error { _, err := comps.GetSlot(inst, slotHead); return err }(), StatusNotFound)

	if err := comps.DestroyInstance(inst); err != nil {
		t.Fatalf("DestroyInstance: %v", err)
	}
	requireStatus(t, func() error { _, err := comps.GetProp(inst, propLabel); return err }(), StatusInvalidHandle)
	if err := comps.UnregisterDefinition(def); err != nil {
		t.Fatalf("UnregisterDefinition: %v", err)
	}
}

func TestRuntimeComponentContextAndProvider(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	comps := rt.Components()
	const ctxKey = uint64(900)

	providerDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 310, Name: "context.provider",
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(160).Height(40))
			return col, col.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var consumerBuilds int
	var lastConsumerLocale string
	consumerTexts := make(map[ComponentInstance]*Element)
	consumerDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 311, Name: "context.consumer",
		UpdatePolicy: ComponentUpdateRebuild,
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			consumerBuilds++
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			val, err := comps.GetContext(ctx.Instance, ctxKey)
			if err != nil {
				return nil, err
			}
			lastConsumerLocale = val.String
			text := NewText(parent, "locale="+val.String, NewStyle().Width(160).Height(24), NewTextStyle().Size(14))
			if text.Err() != nil {
				return nil, text.Err()
			}
			consumerTexts[ctx.Instance] = text
			return text, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := comps.RequireContext(consumerDef, []FieldSpec{{Key: ctxKey, Kind: KindString, Name: "locale"}}); err != nil {
		t.Fatalf("RequireContext: %v", err)
	}

	provider, err := comps.CreateOn(win.Root(), providerDef, 0)
	if err != nil {
		t.Fatal(err)
	}
	if err := comps.SetContext(provider, ctxKey, StringValue("en-US")); err != nil {
		t.Fatalf("SetContext: %v", err)
	}
	if v, err := comps.GetContext(provider, ctxKey); err != nil || v.String != "en-US" {
		t.Fatalf("GetContext provider = %+v err=%v", v, err)
	}
	// Missing required context on an unrelated parent fails creation.
	_, err = comps.CreateInstance(ComponentInstanceDesc{Definition: consumerDef, SceneContext: win.Root().ctx})
	requireStatus(t, err, StatusNotFound)

	child, err := comps.CreateInstance(ComponentInstanceDesc{Definition: consumerDef, ParentInstance: provider})
	if err != nil {
		t.Fatalf("CreateInstance consumer: %v", err)
	}
	if consumerBuilds != 1 || lastConsumerLocale != "en-US" {
		t.Fatalf("consumer builds=%d locale=%q", consumerBuilds, lastConsumerLocale)
	}
	if v, err := comps.GetContext(child, ctxKey); err != nil || v.String != "en-US" {
		t.Fatalf("GetContext child = %+v err=%v", v, err)
	}
	// Updating the provider rebuilds only declaring REBUILD consumers.
	if err := comps.SetContext(provider, ctxKey, StringValue("fr-FR")); err != nil {
		t.Fatalf("SetContext update: %v", err)
	}
	if consumerBuilds != 2 || lastConsumerLocale != "fr-FR" {
		t.Fatalf("consumer rebuilds=%d locale=%q", consumerBuilds, lastConsumerLocale)
	}
	if text := consumerTexts[child]; text == nil || text.Text() != "locale=fr-FR" {
		t.Fatalf("rebuilt consumer text = %v", text)
	}
	// Wrong value kind for a declared consumer is rejected.
	requireStatus(t, comps.SetContext(provider, ctxKey, IntValue(1)), StatusInvalidArgument)
	// Context schema is immutable while an instance exists.
	requireStatus(t, comps.RequireContext(consumerDef, []FieldSpec{{Key: ctxKey, Kind: KindString, Name: "locale"}}), StatusBusy)
	if err := comps.DestroyInstance(child); err != nil {
		t.Fatal(err)
	}
	if err := comps.DestroyInstance(provider); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeComponentKeyedReconcile(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	comps := rt.Components()
	const stateKey = uint64(1)

	parentBuilds := 0
	parentDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 320, Name: "reconcile.parent",
		Props:        []FieldSpec{{Key: 1, Kind: KindString, Name: "title"}},
		UpdatePolicy: ComponentUpdateRebuild,
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			parentBuilds++
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(180).Height(80).Gap(2))
			if col.Err() != nil {
				return nil, col.Err()
			}
			title, _ := comps.GetProp(ctx.Instance, 1)
			text := NewText(col, title.String, NewStyle().Width(180).Height(22), NewTextStyle().Size(13))
			if text.Err() != nil {
				return nil, text.Err()
			}
			return col, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	childBuilds := 0
	childTexts := make(map[ComponentInstance]*Element)
	childDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 321, Name: "reconcile.child",
		Props: []FieldSpec{{Key: 1, Kind: KindString, Name: "text"}},
		State: []FieldSpec{{Key: stateKey, Kind: KindInt64, Name: "state"}},
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			childBuilds++
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			text, _ := comps.GetProp(ctx.Instance, 1)
			el := NewText(parent, text.String, NewStyle().Width(180).Height(22), NewTextStyle().Size(13))
			if el.Err() != nil {
				return nil, el.Err()
			}
			childTexts[ctx.Instance] = el
			return el, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	parent, err := comps.CreateOn(win.Root(), parentDef, 0, AppValue{Key: 1, Value: StringValue("parent")})
	if err != nil {
		t.Fatal(err)
	}
	if parentBuilds != 1 {
		t.Fatalf("parentBuilds = %d", parentBuilds)
	}

	children := []ComponentChild{
		{Definition: childDef, Key: 11, Props: []AppValue{{Key: 1, Value: StringValue("eleven")}}},
		{Definition: childDef, Key: 22, Props: []AppValue{{Key: 1, Value: StringValue("twentytwo")}}},
		{Definition: childDef, Key: 33, Props: []AppValue{{Key: 1, Value: StringValue("thirtythree")}}},
	}
	if err := comps.ReconcileChildren(parent, children); err != nil {
		t.Fatalf("ReconcileChildren create: %v", err)
	}
	if childBuilds != 3 {
		t.Fatalf("childBuilds = %d, want 3", childBuilds)
	}
	id11, err := comps.FindChild(parent, 11)
	if err != nil || id11 == 0 {
		t.Fatalf("FindChild 11 = %d err=%v", id11, err)
	}
	id22, _ := comps.FindChild(parent, 22)
	id33, _ := comps.FindChild(parent, 33)
	if id11 == id22 || id22 == id33 || id11 == id33 {
		t.Fatalf("child identities not unique: %d %d %d", id11, id22, id33)
	}
	if err := comps.SetState(id11, stateKey, IntValue(7)); err != nil {
		t.Fatalf("SetState child: %v", err)
	}

	// Parent rebuild preserves keyed child IDs, local state and rebuilds roots.
	if err := comps.SetProps(parent, []AppValue{{Key: 1, Value: StringValue("parent2")}}); err != nil {
		t.Fatalf("SetProps parent rebuild: %v", err)
	}
	if parentBuilds != 2 {
		t.Fatalf("parentBuilds after SetProps = %d", parentBuilds)
	}
	if childBuilds != 6 {
		t.Fatalf("childBuilds after parent rebuild = %d, want 6", childBuilds)
	}
	if got, err := comps.FindChild(parent, 11); err != nil || got != id11 {
		t.Fatalf("child 11 identity changed: %d err=%v", got, err)
	}
	if v, err := comps.GetState(id11, stateKey); err != nil || v.Int64 != 7 {
		t.Fatalf("child 11 state after rebuild = %+v err=%v", v, err)
	}

	// Duplicate keys and definition changes reject before mutation.
	dup := []ComponentChild{
		{Definition: childDef, Key: 11, Props: []AppValue{{Key: 1, Value: StringValue("a")}}},
		{Definition: childDef, Key: 11, Props: []AppValue{{Key: 1, Value: StringValue("b")}}},
	}
	requireStatus(t, comps.ReconcileChildren(parent, dup), StatusAlreadyExists)
	otherDef, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 322, Name: "reconcile.other",
		Props: []FieldSpec{{Key: 1, Kind: KindString, Name: "text"}},
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			el := NewText(ctx.ParentElement(), "other", NewStyle().Width(100).Height(20), NewTextStyle().Size(13))
			return el, el.Err()
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	requireStatus(t, comps.ReconcileChildren(parent, []ComponentChild{{Definition: otherDef, Key: 11}}), StatusInvalidArgument)
	if got, _ := comps.FindChild(parent, 11); got != id11 {
		t.Fatalf("rejected reconcile mutated child: got %d want %d", got, id11)
	}

	// Reorder, retain and add: retained IDs and state stay; absent child is removed.
	if err := comps.ReconcileChildren(parent, []ComponentChild{
		{Definition: childDef, Key: 33, Props: []AppValue{{Key: 1, Value: StringValue("thirtythree2")}}},
		{Definition: childDef, Key: 11, Props: []AppValue{{Key: 1, Value: StringValue("eleven2")}}},
		{Definition: childDef, Key: 44, Props: []AppValue{{Key: 1, Value: StringValue("fortyfour")}}},
	}); err != nil {
		t.Fatalf("ReconcileChildren reorder/add: %v", err)
	}
	if got, err := comps.FindChild(parent, 11); err != nil || got != id11 {
		t.Fatalf("child 11 after reconcile = %d err=%v", got, err)
	}
	if got, err := comps.FindChild(parent, 22); err == nil {
		t.Fatalf("removed child 22 still found: %d", got)
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	id44, err := comps.FindChild(parent, 44)
	if err != nil || id44 == 0 {
		t.Fatalf("new child 44 = %d err=%v", id44, err)
	}
	if v, err := comps.GetState(id11, stateKey); err != nil || v.Int64 != 7 {
		t.Fatalf("child 11 state after reorder = %+v err=%v", v, err)
	}
	if v, err := comps.GetProp(id11, 1); err != nil || v.String != "eleven2" {
		t.Fatalf("retained child prop after reconcile = %+v err=%v", v, err)
	}
	if text := childTexts[id11]; text == nil || text.Text() != "eleven" {
		t.Fatalf("BindOnly retained child root unexpectedly rebuilt: %v", text)
	}

	// Empty reconcile removes every keyed child.
	if err := comps.ReconcileChildren(parent, nil); err != nil {
		t.Fatalf("ReconcileChildren empty: %v", err)
	}
	for _, key := range []uint64{11, 33, 44} {
		requireStatus(t, func() error { _, err := comps.FindChild(parent, key); return err }(), StatusNotFound)
	}
	if err := comps.DestroyInstance(parent); err != nil {
		t.Fatal(err)
	}
}

func TestRuntimeComponentErrorBoundaryAndRetry(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	comps := rt.Components()

	failBuild := false
	var buildCount int
	def, err := comps.RegisterDefinition(ComponentDefDesc{
		ID: 330, Name: "boundary.card",
		Build: func(ctx ComponentBuildContext) (*Element, error) {
			buildCount++
			if failBuild {
				return nil, &Error{Op: "build", Status: StatusInvalidState, Message: "intentional build failure"}
			}
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			text := NewText(parent, "healthy", NewStyle().Width(180).Height(24), NewTextStyle().Size(14))
			if text.Err() != nil {
				return nil, text.Err()
			}
			return text, nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	inst, err := comps.CreateOn(win.Root(), def, 0)
	if err != nil {
		t.Fatal(err)
	}
	if buildCount != 1 {
		t.Fatalf("buildCount = %d", buildCount)
	}

	var handlerCalls []string
	if err := comps.SetErrorHandler(inst, func(instance ComponentInstance, status Status, message string) {
		if instance != inst {
			t.Errorf("handler instance = %d, want %d", instance, inst)
		}
		handlerCalls = append(handlerCalls, fmt.Sprintf("%s:%s", status.Name(), message))
	}); err != nil {
		t.Fatalf("SetErrorHandler: %v", err)
	}
	fallbackCalls := 0
	fallbackTexts := ""
	if err := comps.SetErrorBoundary(inst, 2, func(ctx ComponentBuildContext, status Status, message string) (*Element, error) {
		fallbackCalls++
		fallbackTexts = fmt.Sprintf("%s:%s", status.Name(), message)
		parent := ctx.ParentElement()
		if !parent.Valid() {
			return nil, parent.Err()
		}
		text := NewText(parent, "fallback", NewStyle().Width(180).Height(24), NewTextStyle().Size(14))
		if text.Err() != nil {
			return nil, text.Err()
		}
		return text, nil
	}); err != nil {
		t.Fatalf("SetErrorBoundary: %v", err)
	}

	failBuild = true
	if err := comps.RequestRebuild(inst); err != nil {
		t.Fatalf("RequestRebuild with fallback: %v", err)
	}
	if len(handlerCalls) != 1 || handlerCalls[0] == "" {
		t.Fatalf("error handler calls = %v", handlerCalls)
	}
	if fallbackCalls != 1 || fallbackTexts == "" {
		t.Fatalf("fallback calls=%d text=%q", fallbackCalls, fallbackTexts)
	}
	info, err := comps.GetBoundaryInfo(inst)
	if err != nil {
		t.Fatalf("GetBoundaryInfo: %v", err)
	}
	if !info.Configured || !info.FallbackActive || info.ErrorStatus != StatusInvalidState ||
		info.ErrorOrigin != uint64(inst) || info.FallbackBuilds != 1 || info.RetryCount != 0 {
		t.Fatalf("unexpected boundary info: %+v", info)
	}
	errInfo, err := comps.GetError(inst)
	if err != nil || errInfo.Status != StatusInvalidState || errInfo.Message == "" {
		t.Fatalf("component error = %+v err=%v", errInfo, err)
	}

	// Retry while still failing: fallback catches again and retry count grows.
	if err := comps.RetryComponent(inst); err != nil {
		t.Fatalf("RetryComponent failing: %v", err)
	}
	info, _ = comps.GetBoundaryInfo(inst)
	if info.RetryCount != 1 || !info.FallbackActive || info.FallbackBuilds != 2 {
		t.Fatalf("boundary after failed retry: %+v", info)
	}
	// Recover on the next explicit retry.
	failBuild = false
	if err := comps.RetryComponent(inst); err != nil {
		t.Fatalf("RetryComponent recover: %v", err)
	}
	info, _ = comps.GetBoundaryInfo(inst)
	if info.RetryCount != 2 || info.FallbackActive || info.ErrorStatus != StatusOK {
		t.Fatalf("boundary after recovery: %+v", info)
	}

	// A separate boundary with max_retries=1 caps further retries with LIMIT.
	inst2, err := comps.CreateOn(win.Root(), def, 1)
	if err != nil {
		t.Fatal(err)
	}
	if err := comps.SetErrorBoundary(inst2, 1, func(ctx ComponentBuildContext, _ Status, _ string) (*Element, error) {
		el := NewText(ctx.ParentElement(), "fallback-2", NewStyle().Width(180).Height(24), NewTextStyle().Size(14))
		return el, el.Err()
	}); err != nil {
		t.Fatal(err)
	}
	failBuild = true
	if err := comps.RequestRebuild(inst2); err != nil {
		t.Fatal(err)
	}
	if err := comps.RetryComponent(inst2); err != nil {
		t.Fatalf("first capped retry: %v", err)
	}
	requireStatus(t, comps.RetryComponent(inst2), StatusLimit)

	// Clearing the error handler is accepted and leaves boundary state intact.
	if err := comps.SetErrorHandler(inst2, nil); err != nil {
		t.Fatalf("clear error handler: %v", err)
	}
	if err := comps.DestroyInstance(inst); err != nil {
		t.Fatal(err)
	}
	if err := comps.DestroyInstance(inst2); err != nil {
		t.Fatal(err)
	}
}
