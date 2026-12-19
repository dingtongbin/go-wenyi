// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"strings"
	"testing"
	"time"
)

func TestRuntimeRouterLifecycleParamsAndGuards(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	router := rt.Router()
	pages := rt.Pages()

	const (
		idKey  = uint64(42)
		homeID = uint64(4001)
		detID  = uint64(4002)
		modID  = uint64(4003)
	)
	var events []string
	denyLeave := false
	builds := map[Route]int{}
	pageRoots := map[Page]*Element{}

	makeOps := func(name string, title func(PageContext) string) RouteOps {
		return RouteOps{
			Build: func(ctx PageContext) (*Element, error) {
				events = append(events, "build:"+name)
				parent := ctx.ParentElement()
				if !parent.Valid() {
					return nil, parent.Err()
				}
				col := NewColumn(parent, NewStyle().Width(300).Height(160).Gap(4))
				if col.Err() != nil {
					return nil, col.Err()
				}
				text := NewText(col, title(ctx), NewStyle().Width(280).Height(24), NewTextStyle().Size(15))
				if text.Err() != nil {
					return nil, text.Err()
				}
				pageRoots[ctx.Page] = col
				return col, nil
			},
			Enter: func(ctx PageContext) error {
				events = append(events, "enter:"+name)
				return nil
			},
			Leave: func(ctx PageContext) error {
				events = append(events, "leave:"+name)
				return nil
			},
			CanLeave: func(ctx PageContext) error {
				events = append(events, "canleave:"+name)
				if denyLeave && name == "home" {
					return &Error{Op: "guard", Status: StatusDenied, Message: "leave denied by guard"}
				}
				return nil
			},
			Dispose: func(ctx PageContext) error {
				events = append(events, "dispose:"+name)
				return nil
			},
		}
	}
	makeTracked := func(name string, title func(PageContext) string) RouteOps {
		ops := makeOps(name, title)
		build := ops.Build
		ops.Build = func(ctx PageContext) (*Element, error) {
			builds[ctx.Route]++
			return build(ctx)
		}
		return ops
	}
	homeRoute, err := router.Register(RouteDesc{
		ID: homeID, Path: "/home", Name: "home", CachePolicy: PageCacheRetain,
		Ops: makeTracked("home", func(PageContext) string { return "Home Page" }),
	})
	if err != nil {
		t.Fatalf("Register home: %v", err)
	}
	detailRoute, err := router.Register(RouteDesc{
		ID: detID, Path: "/detail/:id", Name: "detail", CachePolicy: PageCacheRetain,
		Params: []FieldSpec{{Key: idKey, Kind: KindInt64, Flags: StoreFieldRequired, Name: "id"}},
		Ops: makeTracked("detail", func(ctx PageContext) string {
			v, _ := ctx.Param(idKey)
			return fmt.Sprintf("Detail %d", v.Int64)
		}),
	})
	if err != nil {
		t.Fatalf("Register detail: %v", err)
	}
	modalRoute, err := router.Register(RouteDesc{
		ID: modID, Path: "/modal", Name: "modal", Presentation: RouteModal,
		Ops: makeTracked("modal", func(PageContext) string { return "Modal Page" }),
	})
	if err != nil {
		t.Fatalf("Register modal: %v", err)
	}
	if _, err := router.Register(RouteDesc{ID: modID, Path: "/other", Ops: makeOps("other", func(PageContext) string { return "x" })}); err == nil {
		t.Fatal("duplicate route ID must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}
	if _, err := router.Register(RouteDesc{ID: 4999, Path: "/home", Ops: makeOps("dup", func(PageContext) string { return "x" })}); err == nil {
		t.Fatal("duplicate route path must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}
	if _, _, err := router.Current(); err == nil {
		t.Fatal("Current on empty stack must fail")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	if err := router.Navigate(homeRoute); err != nil {
		t.Fatalf("Navigate home: %v", err)
	}
	if size, err := router.StackSize(); err != nil || size != 1 {
		t.Fatalf("StackSize = %d err=%v", size, err)
	}
	pageA, route, err := router.Current()
	if err != nil || route != homeRoute || pageA == 0 {
		t.Fatalf("Current = %d/%d err=%v", pageA, route, err)
	}
	if got, err := pages.GetRoute(pageA); err != nil || got != homeRoute {
		t.Fatalf("GetRoute = %d err=%v", got, err)
	}
	if root, err := pages.GetRoot(pageA); err != nil || root == 0 {
		t.Fatalf("GetRoot = %d err=%v", root, err)
	}
	if w, err := pages.GetWindow(pageA); err != nil || w != 0 {
		t.Fatalf("GetWindow = %d err=%v", w, err)
	}
	if _, err := pages.GetParam(pageA, idKey); err == nil {
		t.Fatal("GetParam on route without param must fail")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree, err := win.DumpTree()
	if err != nil || !strings.Contains(tree, "Home Page") {
		t.Fatalf("tree missing home page: err=%v tree=%.300s", err, tree)
	}
	if builds[homeRoute] != 1 {
		t.Fatalf("home builds = %d", builds[homeRoute])
	}

	if err := router.Navigate(detailRoute, AppValue{Key: idKey, Value: IntValue(7)}); err != nil {
		t.Fatalf("Navigate detail: %v", err)
	}
	if size, _ := router.StackSize(); size != 2 {
		t.Fatalf("StackSize after detail = %d", size)
	}
	pageB, route, err := router.Current()
	if err != nil || route != detailRoute || pageB == pageA {
		t.Fatalf("Current detail = %d/%d err=%v", pageB, route, err)
	}
	if v, err := pages.GetParam(pageB, idKey); err != nil || v.Kind != KindInt64 || v.Int64 != 7 {
		t.Fatalf("GetParam = %+v err=%v", v, err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	tree, _ = win.DumpTree()
	if !strings.Contains(tree, "Detail 7") {
		t.Fatalf("tree missing detail page: %.300s", tree)
	}

	// Back/Forward retain page identity and cached roots for RETAIN routes.
	if err := router.Back(); err != nil {
		t.Fatalf("Back: %v", err)
	}
	if cur, route, _ := router.Current(); cur != pageA || route != homeRoute {
		t.Fatalf("after Back current=%d/%d want %d/%d", cur, route, pageA, homeRoute)
	}
	if err := router.Forward(); err != nil {
		t.Fatalf("Forward: %v", err)
	}
	if cur, route, _ := router.Current(); cur != pageB || route != detailRoute {
		t.Fatalf("after Forward current=%d/%d want %d/%d", cur, route, pageB, detailRoute)
	}
	if builds[homeRoute] != 1 || builds[detailRoute] != 1 {
		t.Fatalf("retained pages rebuilt: home=%d detail=%d", builds[homeRoute], builds[detailRoute])
	}
	if _, routeAt0, err := router.StackAt(0); err != nil || routeAt0 != homeRoute {
		t.Fatalf("StackAt(0) route=%d err=%v", routeAt0, err)
	}

	// Guard denial leaves the current stack/page untouched.
	if err := router.Back(); err != nil {
		t.Fatal(err)
	}
	denyLeave = true
	denyErr := router.Forward()
	requireStatus(t, denyErr, StatusDenied)
	if cur, route, _ := router.Current(); cur != pageA || route != homeRoute {
		t.Fatalf("denied guard changed current: %d/%d", cur, route)
	}
	beforeDetailBuilds := builds[detailRoute]
	requireStatus(t, router.Navigate(detailRoute, AppValue{Key: idKey, Value: IntValue(8)}), StatusDenied)
	if builds[detailRoute] != beforeDetailBuilds {
		t.Fatal("denied guard navigated/built target page")
	}
	denyLeave = false
	if err := router.Forward(); err != nil {
		t.Fatalf("Forward after guard: %v", err)
	}

	// Navigate-path capture and explicit override, with forward branch disposal.
	if err := router.NavigatePath("/detail/42"); err != nil {
		t.Fatalf("NavigatePath: %v", err)
	}
	pagePath, route, _ := router.Current()
	if route != detailRoute {
		t.Fatalf("NavigatePath route = %d", route)
	}
	if v, err := pages.GetParam(pagePath, idKey); err != nil || v.Int64 != 42 {
		t.Fatalf("captured path param = %+v err=%v", v, err)
	}
	if err := router.NavigatePath("/detail/1", AppValue{Key: idKey, Value: IntValue(99)}); err != nil {
		t.Fatalf("NavigatePath override: %v", err)
	}
	pageOverride, _, _ := router.Current()
	if v, err := pages.GetParam(pageOverride, idKey); err != nil || v.Int64 != 99 {
		t.Fatalf("overridden path param = %+v err=%v", v, err)
	}
	if _, _, err := router.StackAt(99); err == nil {
		t.Fatal("StackAt out of range must fail")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	// Replace swaps the active entry and disposes the old page.
	if err := router.Replace(detailRoute, AppValue{Key: idKey, Value: IntValue(100)}); err != nil {
		t.Fatalf("Replace: %v", err)
	}
	pageReplaced, route, _ := router.Current()
	if route != detailRoute || pageReplaced == pageOverride {
		t.Fatalf("Replace current=%d/%d", pageReplaced, route)
	}
	if v, err := pages.GetParam(pageReplaced, idKey); err != nil || v.Int64 != 100 {
		t.Fatalf("replaced param = %+v err=%v", v, err)
	}
	if _, err := pages.GetRoute(pageOverride); err == nil {
		t.Fatal("replaced page handle must be stale")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	// Modal navigation requires RouteModal presentation and pops cleanly.
	requireStatus(t, router.PushModal(homeRoute), StatusInvalidArgument)
	if err := router.PushModal(modalRoute); err != nil {
		t.Fatalf("PushModal: %v", err)
	}
	pageModal, route, _ := router.Current()
	if route != modalRoute {
		t.Fatalf("modal route = %d", route)
	}
	if err := router.PopModal(); err != nil {
		t.Fatalf("PopModal: %v", err)
	}
	if cur, route, _ := router.Current(); cur != pageReplaced || route != detailRoute {
		t.Fatalf("after PopModal current=%d/%d", cur, route)
	}
	if root, err := pages.GetRoot(pageModal); err != nil || root != 0 {
		t.Fatalf("popped modal page root = %d err=%v, want 0 (cache NONE destroys root)", root, err)
	}
	if err := router.PopModal(); err == nil {
		t.Fatal("PopModal on non-modal page must fail")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	// Cannot unregister a route with live pages; a route with no pages unregisters cleanly.
	requireStatus(t, router.Unregister(detailRoute), StatusBusy)
	tempRoute, err := router.Register(RouteDesc{ID: 4004, Path: "/temp", Ops: makeOps("temp", func(PageContext) string { return "temp" })})
	if err != nil {
		t.Fatal(err)
	}
	if err := router.Unregister(tempRoute); err != nil {
		t.Fatalf("Unregister idle route: %v", err)
	}
	requireStatus(t, router.Unregister(tempRoute), StatusInvalidHandle)
	foundGuard := false
	for _, ev := range events {
		if ev == "canleave:home" {
			foundGuard = true
		}
	}
	if !foundGuard {
		t.Fatalf("guard callback not observed in events: %v", events)
	}
}

func TestRuntimeRouterRestoreAndWindowStacks(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	router := rt.Router()
	pages := rt.Pages()
	wins := rt.Windows()
	const nKey = uint64(1)

	builds := map[Route]int{}
	makeOps := func() RouteOps {
		return RouteOps{
			Build: func(ctx PageContext) (*Element, error) {
				builds[ctx.Route]++
				parent := ctx.ParentElement()
				if !parent.Valid() {
					return nil, parent.Err()
				}
				col := NewColumn(parent, NewStyle().Width(280).Height(120))
				if col.Err() != nil {
					return nil, col.Err()
				}
				text := NewText(col, fmt.Sprintf("route-%d", ctx.Route), NewStyle().Width(260).Height(24), NewTextStyle().Size(14))
				return col, text.Err()
			},
		}
	}
	r1, err := router.Register(RouteDesc{ID: 4101, Path: "/r1", Name: "r1", CachePolicy: PageCacheRetain, Ops: makeOps()})
	if err != nil {
		t.Fatal(err)
	}
	r2, err := router.Register(RouteDesc{
		ID: 4102, Path: "/r2/:n", Name: "r2", CachePolicy: PageCacheRetain,
		Params: []FieldSpec{{Key: nKey, Kind: KindInt64, Name: "n"}},
		Ops:    makeOps(),
	})
	if err != nil {
		t.Fatal(err)
	}
	rModal, err := router.Register(RouteDesc{
		ID: 4103, Path: "/rmodal", Name: "rmodal", Presentation: RouteModal, Ops: makeOps(),
	})
	if err != nil {
		t.Fatal(err)
	}

	// Restore builds only the active entry eagerly; Forward builds the next on demand.
	entries := []RouteEntry{
		{Route: r1},
		{Route: r2, Params: []AppValue{{Key: nKey, Value: IntValue(5)}}},
	}
	if err := router.Restore(entries, 0); err != nil {
		t.Fatalf("Restore: %v", err)
	}
	if size, err := router.StackSize(); err != nil || size != 2 {
		t.Fatalf("restored stack size = %d err=%v", size, err)
	}
	page1, route, err := router.Current()
	if err != nil || route != r1 {
		t.Fatalf("restored current = %d/%d err=%v", page1, route, err)
	}
	if builds[r1] != 1 || builds[r2] != 0 {
		t.Fatalf("eager builds r1=%d r2=%d", builds[r1], builds[r2])
	}
	page2At1, routeAt1, err := router.StackAt(1)
	if err != nil || routeAt1 != r2 || page2At1 == 0 {
		t.Fatalf("StackAt(1) = %d/%d err=%v", page2At1, routeAt1, err)
	}
	if err := router.Forward(); err != nil {
		t.Fatalf("Forward restored entry: %v", err)
	}
	if builds[r2] != 1 {
		t.Fatalf("r2 builds after forward = %d", builds[r2])
	}
	cur2, route2, _ := router.Current()
	if route2 != r2 || cur2 == page1 {
		t.Fatalf("after forward current=%d/%d", cur2, route2)
	}
	if v, err := pages.GetParam(cur2, nKey); err != nil || v.Int64 != 5 {
		t.Fatalf("restored param = %+v err=%v", v, err)
	}

	// Invalid restore active index rejects before touching the stack.
	requireStatus(t, router.Restore(entries, 2), StatusInvalidArgument)
	if size, _ := router.StackSize(); size != 2 {
		t.Fatalf("invalid restore changed stack size: %d", size)
	}
	// Restore with active index 1 activates the detail page directly.
	if err := router.Restore(entries, 1); err != nil {
		t.Fatalf("Restore active 1: %v", err)
	}
	cur, route, _ := router.Current()
	if route != r2 {
		t.Fatalf("restore active 1 route = %d", route)
	}
	if v, _ := pages.GetParam(cur, nKey); v.Int64 != 5 {
		t.Fatalf("restore active 1 param = %d", v.Int64)
	}

	// Per-window stacks are independent of each other and the app-level stack.
	w1, err := wins.Register(AppWindowDesc{ID: 5101, Name: "window-1"})
	if err != nil {
		t.Fatal(err)
	}
	w2, err := wins.Register(AppWindowDesc{ID: 5102, Name: "window-2"})
	if err != nil {
		t.Fatal(err)
	}
	router1 := rt.RouterFor(w1)
	router2 := rt.RouterFor(w2)
	if err := router1.Navigate(r1); err != nil {
		t.Fatalf("window1 Navigate: %v", err)
	}
	if size, err := router1.StackSize(); err != nil || size != 1 {
		t.Fatalf("window1 stack = %d err=%v", size, err)
	}
	wp1, wr1, _ := router1.Current()
	if wr1 != r1 {
		t.Fatalf("window1 route = %d", wr1)
	}
	if got, err := pages.GetWindow(wp1); err != nil || got != w1 {
		t.Fatalf("GetWindow = %d err=%v want %d", got, err, w1)
	}
	if size, err := router2.StackSize(); err != nil || size != 0 {
		t.Fatalf("window2 stack initially = %d err=%v", size, err)
	}
	appPageBefore, _, _ := router.Current()
	if err := router2.NavigatePath("/r2/77"); err != nil {
		t.Fatalf("window2 NavigatePath: %v", err)
	}
	wp2, wr2, _ := router2.Current()
	if wr2 != r2 {
		t.Fatalf("window2 route = %d", wr2)
	}
	if got, _ := pages.GetWindow(wp2); got != w2 {
		t.Fatalf("window2 page window = %d, want %d", got, w2)
	}
	if v, err := pages.GetParam(wp2, nKey); err != nil || v.Int64 != 77 {
		t.Fatalf("window2 param = %+v err=%v", v, err)
	}
	if cur1, _, _ := router1.Current(); cur1 != wp1 {
		t.Fatalf("window1 stack changed: %d", cur1)
	}
	if curApp, _, err := router.Current(); err != nil || curApp != appPageBefore {
		t.Fatalf("app-level stack changed by window navigation: %d err=%v", curApp, err)
	}
	// Window restore/navigation variants operate only on that window's stack.
	if err := router1.Restore([]RouteEntry{
		{Route: r1},
		{Route: r2, Params: []AppValue{{Key: nKey, Value: IntValue(12)}}},
	}, 0); err != nil {
		t.Fatalf("window1 Restore: %v", err)
	}
	wp1b, wr1b, _ := router1.Current()
	if wr1b != r1 {
		t.Fatalf("window1 restored route = %d", wr1b)
	}
	if err := router1.Forward(); err != nil {
		t.Fatalf("window1 Forward: %v", err)
	}
	cur2, route2, _ = router1.Current()
	if route2 != r2 {
		t.Fatalf("window1 forward route = %d", route2)
	}
	if v, _ := pages.GetParam(cur2, nKey); v.Int64 != 12 {
		t.Fatalf("window1 forward param = %d", v.Int64)
	}
	if _, atRoute, err := router1.StackAt(0); err != nil || atRoute != r1 {
		t.Fatalf("window1 StackAt(0) route=%d err=%v", atRoute, err)
	}
	if err := router1.Replace(r2, AppValue{Key: nKey, Value: IntValue(13)}); err != nil {
		t.Fatalf("window1 Replace: %v", err)
	}
	cur2, _, _ = router1.Current()
	if v, _ := pages.GetParam(cur2, nKey); v.Int64 != 13 {
		t.Fatalf("window1 replace param = %d", v.Int64)
	}
	if err := router1.Back(); err != nil {
		t.Fatalf("window1 Back: %v", err)
	}
	wp1b, wr1b, _ = router1.Current()
	if wr1b != r1 {
		t.Fatalf("window1 back route = %d", wr1b)
	}
	if err := router1.PushModal(rModal); err != nil {
		t.Fatalf("window1 PushModal: %v", err)
	}
	if _, modalRoute, _ := router1.Current(); modalRoute != rModal {
		t.Fatalf("window1 modal route = %d", modalRoute)
	}
	if err := router1.PopModal(); err != nil {
		t.Fatalf("window1 PopModal: %v", err)
	}
	if cur1, route1, _ := router1.Current(); cur1 != wp1b || route1 != r1 {
		t.Fatalf("window1 after pop modal current=%d/%d", cur1, route1)
	}
	requireStatus(t, router1.Back(), StatusNotFound)
	if builds[rModal] != 1 {
		t.Fatalf("window modal builds = %d", builds[rModal])
	}
	if cur2, _, _ := router2.Current(); cur2 != wp2 {
		t.Fatalf("window2 stack changed by window1 navigation: %d", cur2)
	}
	// Unregister disposes window pages.
	if err := wins.Unregister(w2); err != nil {
		t.Fatalf("Unregister w2: %v", err)
	}
	requireStatus(t, func() error { _, err := pages.GetRoute(wp2); return err }(), StatusInvalidHandle)
	if _, err := router2.StackSize(); err == nil {
		t.Fatal("nav on unregistered window must fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if size, _ := router1.StackSize(); size != 2 {
		t.Fatalf("window1 stack changed after w2 unregister: %d", size)
	}
	// Unregister w1 disposes its pages too; the native test window is unaffected.
	if err := wins.Unregister(w1); err != nil {
		t.Fatalf("Unregister w1: %v", err)
	}
	requireStatus(t, func() error { _, err := pages.GetRoute(wp1b); return err }(), StatusInvalidHandle)
	if !win.Root().Valid() {
		t.Fatal("native window should remain valid after runtime window unregister")
	}
}

func TestRuntimePageLoaderAndPageScopes(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	router := rt.Router()
	pages := rt.Pages()
	store := rt.Store()
	tasks := rt.Tasks()

	var startCalls int
	var starts []PageLoad
	var cancelCalls int
	var cancels []PageLoad
	var completeCalls int
	var lastCompleteStatus Status
	var lastCompleteValue *Value
	loader := PageLoader{
		Start: func(ctx PageContext, load PageLoad) error {
			startCalls++
			starts = append(starts, load)
			return nil
		},
		Cancel: func(ctx PageContext, load PageLoad) {
			cancelCalls++
			cancels = append(cancels, load)
		},
		Complete: func(ctx PageContext, load PageLoad, status Status, value *Value) {
			completeCalls++
			lastCompleteStatus = status
			lastCompleteValue = value
		},
	}
	routeLoader, err := router.Register(RouteDesc{
		ID: 4201, Path: "/loaded", Name: "loaded",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(260).Height(100))
			text := NewText(col, "Loaded Page", NewStyle().Width(240).Height(24), NewTextStyle().Size(14))
			return col, text.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pages.SetLoader(routeLoader, loader); err != nil {
		t.Fatalf("SetLoader: %v", err)
	}
	if err := router.Navigate(routeLoader); err != nil {
		t.Fatalf("Navigate loaded: %v", err)
	}
	pageLoaded, _, _ := router.Current()
	if startCalls != 1 || len(starts) != 1 || starts[0] == 0 {
		t.Fatalf("loader start calls=%d starts=%v", startCalls, starts)
	}
	// Loader config is immutable while a live page exists.
	requireStatus(t, pages.SetLoader(routeLoader, loader), StatusBusy)
	load1 := starts[0]
	info, err := pages.LoadState(pageLoaded)
	if err != nil {
		t.Fatalf("LoadState loading: %v", err)
	}
	if info.State != PageLoadLoading || info.Load != load1 || info.Attempts != 1 || info.Value != nil {
		t.Fatalf("unexpected loading state: %+v", info)
	}
	// Complete with value.
	val := StringValue("payload")
	if err := pages.CompleteLoad(load1, StatusOK, &val); err != nil {
		t.Fatalf("CompleteLoad ok: %v", err)
	}
	if completeCalls != 1 || lastCompleteStatus != StatusOK || lastCompleteValue == nil || lastCompleteValue.String != "payload" {
		t.Fatalf("complete callback calls=%d status=%s value=%v", completeCalls, lastCompleteStatus.Name(), lastCompleteValue)
	}
	info, err = pages.LoadState(pageLoaded)
	if err != nil {
		t.Fatal(err)
	}
	if info.State != PageLoadReady || info.Load != 0 || info.Attempts != 1 || info.Status != StatusOK || info.Value == nil || info.Value.String != "payload" {
		t.Fatalf("unexpected ready state: %+v value=%v", info, info.Value)
	}
	// Stale completion rejected.
	requireStatus(t, pages.CompleteLoad(load1, StatusOK, nil), StatusInvalidHandle)

	// Retry starts a new generation and rejects the old handle.
	load2, err := pages.RetryLoad(pageLoaded)
	if err != nil {
		t.Fatalf("RetryLoad: %v", err)
	}
	if load2 == 0 || load2 == load1 || startCalls != 2 || starts[1] != load2 {
		t.Fatalf("retry load=%d prev=%d starts=%v", load2, load1, starts)
	}
	info, _ = pages.LoadState(pageLoaded)
	if info.State != PageLoadLoading || info.Attempts != 2 || info.Load != load2 {
		t.Fatalf("retry loading state: %+v", info)
	}
	requireStatus(t, pages.CompleteLoad(load1, StatusOK, nil), StatusInvalidHandle)
	info, _ = pages.LoadState(pageLoaded)
	if info.State != PageLoadLoading {
		t.Fatalf("stale completion mutated state: %+v", info)
	}
	if err := pages.CompleteLoad(load2, StatusIO, nil); err != nil {
		t.Fatalf("CompleteLoad error: %v", err)
	}
	info, _ = pages.LoadState(pageLoaded)
	if info.State != PageLoadError || info.Status != StatusIO || info.Value != nil || completeCalls != 2 || lastCompleteStatus != StatusIO {
		t.Fatalf("error load state = %+v completeCalls=%d status=%v", info, completeCalls, lastCompleteStatus)
	}

	// Loader start failure records error state and invokes completion once.
	failRoute, err := router.Register(RouteDesc{
		ID: 4202, Path: "/loadfail", Name: "loadfail",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			el := NewText(ctx.ParentElement(), "Load Fail Page", NewStyle().Width(200).Height(24), NewTextStyle().Size(14))
			return el, el.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	completeCalls = 0
	if err := pages.SetLoader(failRoute, PageLoader{
		Start: func(ctx PageContext, load PageLoad) error {
			return &Error{Op: "loader.start", Status: StatusIO, Message: "load refused"}
		},
		Complete: func(ctx PageContext, load PageLoad, status Status, value *Value) {
			completeCalls++
			lastCompleteStatus = status
			lastCompleteValue = value
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(failRoute); err != nil {
		t.Fatalf("Navigate loadfail: %v", err)
	}
	failPage, _, _ := router.Current()
	info, err = pages.LoadState(failPage)
	if err != nil {
		t.Fatal(err)
	}
	if info.State != PageLoadError || info.Status != StatusIO || info.Attempts != 1 || info.Load != 0 || completeCalls != 1 ||
		lastCompleteStatus != StatusIO || lastCompleteValue != nil {
		t.Fatalf("start failure state = %+v completeCalls=%d status=%v", info, completeCalls, lastCompleteStatus)
	}

	// Cancel on leave makes late completion stale.
	var cancelLoad PageLoad
	cancelRoute, err := router.Register(RouteDesc{
		ID: 4203, Path: "/cancelpage", Name: "cancelpage",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			el := NewText(ctx.ParentElement(), "Cancel Page", NewStyle().Width(200).Height(24), NewTextStyle().Size(14))
			return el, el.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := pages.SetLoader(cancelRoute, PageLoader{
		Start: func(ctx PageContext, load PageLoad) error {
			cancelLoad = load
			return nil
		},
		Cancel: func(ctx PageContext, load PageLoad) {
			cancelCalls++
			cancels = append(cancels, load)
		},
	}); err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(cancelRoute); err != nil {
		t.Fatal(err)
	}
	cancelPage, _, _ := router.Current()
	if cancelLoad == 0 {
		t.Fatal("cancel route loader did not start")
	}
	if err := router.Back(); err != nil {
		t.Fatalf("Back from cancel route: %v", err)
	}
	if cancelCalls != 1 || len(cancels) != 1 || cancels[0] != cancelLoad {
		t.Fatalf("cancel calls=%d cancels=%v load=%d", cancelCalls, cancels, cancelLoad)
	}
	requireStatus(t, pages.CompleteLoad(cancelLoad, StatusOK, nil), StatusInvalidHandle)
	info, err = pages.LoadState(cancelPage)
	if err != nil {
		t.Fatalf("LoadState canceled page: %v", err)
	}
	if info.State != PageLoadCanceled || info.Load != 0 || info.Status != StatusCanceled {
		t.Fatalf("unexpected canceled load state: %+v", info)
	}

	// Page-scoped store slice and tasks are destroyed/canceled with the page.
	scopeRoute, err := router.Register(RouteDesc{
		ID: 4204, Path: "/scoped", Name: "scoped",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(220).Height(80))
			text := NewText(col, "Scoped Page", NewStyle().Width(200).Height(24), NewTextStyle().Size(14))
			return col, text.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(scopeRoute); err != nil {
		t.Fatal(err)
	}
	scopePage, _, _ := router.Current()
	pageSlice, err := store.CreateSlice(SliceDesc{
		ID: 4299, Scope: StoreScopePage, Owner: uint64(scopePage), Name: "page.scope",
		Fields: []FieldSpec{{Key: 1, Kind: KindString, Name: "value"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice page scope: %v", err)
	}
	if err := store.Set(pageSlice, 1, StringValue("page-local")); err != nil {
		t.Fatal(err)
	}
	ranPageTask := 0
	if _, err := tasks.PostForPage(scopePage, 0, func() { ranPageTask++ }); err != nil {
		t.Fatalf("PostForPage: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 1 || ranPageTask != 1 {
		t.Fatalf("page task pump ran=%d err=%v taskRuns=%d", ran, err, ranPageTask)
	}
	canceledPageTask := 0
	if _, err := tasks.PostForPage(scopePage, time.Second, func() { canceledPageTask++ }); err != nil {
		t.Fatalf("PostForPage delayed: %v", err)
	}
	if err := router.Back(); err != nil {
		t.Fatalf("Back from scoped page: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 0 || canceledPageTask != 0 {
		t.Fatalf("canceled page task ran=%d err=%v canceledRuns=%d", ran, err, canceledPageTask)
	}
	// The inactive page remains in forward history until a new navigation
	// destroys it; disposal destroys its page-scoped slice.
	if err := router.Navigate(scopeRoute); err != nil {
		t.Fatalf("Navigate to dispose forward page: %v", err)
	}
	if _, err := store.Get(pageSlice, 1); err == nil {
		t.Fatal("page-scoped slice survived page disposal")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if win == nil {
		t.Fatal("window unexpectedly nil")
	}
}

func TestRuntimePageErrorBoundaryAndViewState(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	router := rt.Router()
	pages := rt.Pages()
	const idKey = uint64(7)

	// Page error boundary fallback, retry and limit.
	failBuild := true
	fallbackCalls := 0
	fallbackMessage := ""
	buildCalls := 0
	routeErr, err := router.Register(RouteDesc{
		ID: 4300, Path: "/errpage", Name: "errpage",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			buildCalls++
			if failBuild {
				return nil, &Error{Op: "page.build", Status: StatusInvalidState, Message: "intentional page build failure"}
			}
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(240).Height(100))
			text := NewText(col, "Healthy Page", NewStyle().Width(220).Height(24), NewTextStyle().Size(14))
			return col, text.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	var pageFallbackValue *Element
	if err := pages.SetErrorBoundary(routeErr, 2, func(ctx PageContext, status Status, message string) (*Element, error) {
		fallbackCalls++
		fallbackMessage = message
		parent := ctx.ParentElement()
		if !parent.Valid() {
			return nil, parent.Err()
		}
		el := NewText(parent, "Page Fallback", NewStyle().Width(220).Height(24), NewTextStyle().Size(14))
		if el.Err() != nil {
			return nil, el.Err()
		}
		pageFallbackValue = el
		return el, nil
	}); err != nil {
		t.Fatalf("SetErrorBoundary: %v", err)
	}
	if err := router.Navigate(routeErr); err != nil {
		t.Fatalf("Navigate failing page with fallback: %v", err)
	}
	pageErr, route, _ := router.Current()
	if route != routeErr {
		t.Fatalf("error page route = %d", route)
	}
	if buildCalls != 1 || fallbackCalls != 1 || fallbackMessage == "" || pageFallbackValue == nil {
		t.Fatalf("builds=%d fallbackCalls=%d message=%q", buildCalls, fallbackCalls, fallbackMessage)
	}
	info, err := pages.BoundaryInfo(pageErr)
	if err != nil {
		t.Fatalf("BoundaryInfo: %v", err)
	}
	if !info.Configured || !info.FallbackActive || info.ErrorStatus != StatusInvalidState || info.FallbackBuilds != 1 || info.RetryCount != 0 {
		t.Fatalf("page boundary info = %+v", info)
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	tree, _ := win.DumpTree()
	if !strings.Contains(tree, "Page Fallback") {
		t.Fatalf("fallback root not visible in tree: %.300s", tree)
	}
	failBuild = false
	if err := pages.RetryPage(pageErr); err != nil {
		t.Fatalf("RetryPage recover: %v", err)
	}
	info, _ = pages.BoundaryInfo(pageErr)
	if info.RetryCount != 1 || info.FallbackActive || info.ErrorStatus != StatusOK {
		t.Fatalf("page boundary after retry = %+v", info)
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	tree, _ = win.DumpTree()
	if !strings.Contains(tree, "Healthy Page") {
		t.Fatalf("retried page root not visible: %.300s", tree)
	}

	// Retry cap.
	routeLimit, err := router.Register(RouteDesc{
		ID: 4301, Path: "/errlimit", Name: "errlimit",
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			if failBuild {
				return nil, &Error{Op: "page.build", Status: StatusInvalidState, Message: "still failing"}
			}
			el := NewText(ctx.ParentElement(), "ok", NewStyle().Width(100).Height(20), NewTextStyle().Size(12))
			return el, el.Err()
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	failBuild = true
	if err := pages.SetErrorBoundary(routeLimit, 1, func(ctx PageContext, _ Status, _ string) (*Element, error) {
		el := NewText(ctx.ParentElement(), "limit fallback", NewStyle().Width(200).Height(24), NewTextStyle().Size(14))
		return el, el.Err()
	}); err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(routeLimit); err != nil {
		t.Fatal(err)
	}
	limitPage, _, _ := router.Current()
	if err := pages.RetryPage(limitPage); err != nil {
		t.Fatalf("first retry: %v", err)
	}
	requireStatus(t, pages.RetryPage(limitPage), StatusLimit)

	// View state capture/restore with a scrollable base component.
	var areaByPage = map[Page]*Element{}
	var builtRoots = map[Page]*Element{}
	routeView, err := router.Register(RouteDesc{
		ID: 4400, Path: "/view/:id", Name: "view", CachePolicy: PageCacheRetain,
		Params: []FieldSpec{{Key: idKey, Kind: KindInt64, Name: "id"}},
		Ops: RouteOps{Build: func(ctx PageContext) (*Element, error) {
			parent := ctx.ParentElement()
			if !parent.Valid() {
				return nil, parent.Err()
			}
			col := NewColumn(parent, NewStyle().Width(300).Height(220).Gap(4))
			if col.Err() != nil {
				return nil, col.Err()
			}
			area := NewScrollArea(col, 120, true, NewStyle().Width(280).Height(100).Overflow(OverflowHidden))
			if area.Err() != nil {
				return nil, area.Err()
			}
			if err := area.SetDebugName("page.scroll"); err != nil {
				return nil, err
			}
			content := NewColumn(area, NewStyle().WidthPercent(100).FlexShrink(0).Gap(2))
			for i := 0; i < 12; i++ {
				row := NewText(content, fmt.Sprintf("scroll-row-%d", i),
					NewStyle().WidthPercent(100).Height(24).FlexShrink(0), NewTextStyle().Size(12))
				if row.Err() != nil {
					return nil, row.Err()
				}
			}
			areaByPage[ctx.Page] = area
			builtRoots[ctx.Page] = col
			return col, nil
		}},
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(routeView, AppValue{Key: idKey, Value: IntValue(1)}); err != nil {
		t.Fatalf("Navigate view: %v", err)
	}
	viewPage, _, _ := router.Current()
	area := areaByPage[viewPage]
	if area == nil {
		t.Fatal("view page builder did not capture scroll area")
	}
	if err := win.Commit(true); err != nil {
		t.Fatal(err)
	}
	if err := area.ScrollBy(40); err != nil {
		t.Fatalf("ScrollBy: %v", err)
	}
	if area.Offset() <= 0 {
		t.Fatalf("scroll offset did not move: %v (max %v)", area.Offset(), area.MaxOffset())
	}
	savedOffset := area.Offset()
	if err := pages.CaptureViewState(viewPage); err != nil {
		t.Fatalf("CaptureViewState: %v", err)
	}
	vs, err := pages.ViewState(viewPage)
	if err != nil {
		t.Fatalf("ViewState: %v", err)
	}
	if !vs.Captured || vs.ScrollCount == 0 {
		t.Fatalf("unexpected view state: %+v", vs)
	}
	ss, err := pages.ScrollState(viewPage, 0)
	if err != nil {
		t.Fatalf("ScrollState: %v", err)
	}
	if !ss.Resolved || ss.Name != "page.scroll" || ss.Offset != savedOffset || ss.Component == 0 {
		t.Fatalf("unexpected scroll state: %+v saved=%v", ss, savedOffset)
	}
	requireStatus(t, func() error { _, err := pages.ScrollState(viewPage, 99); return err }(), StatusNotFound)
	if err := area.ScrollTo(0); err != nil {
		t.Fatalf("ScrollTo: %v", err)
	}
	if err := pages.RestoreViewState(viewPage); err != nil {
		t.Fatalf("RestoreViewState: %v", err)
	}
	if got := area.Offset(); got != savedOffset {
		t.Fatalf("restored offset = %v want %v", got, savedOffset)
	}
	// Automatic capture on leave + restore on reactivation for retained pages.
	if err := area.ScrollTo(0); err != nil {
		t.Fatal(err)
	}
	if err := pages.RestoreViewState(viewPage); err != nil {
		t.Fatal(err)
	}
	if err := router.Navigate(routeErr); err != nil {
		t.Fatalf("Navigate away from view: %v", err)
	}
	if err := router.Back(); err != nil {
		t.Fatalf("Back to view: %v", err)
	}
	curView, _, _ := router.Current()
	if curView != viewPage {
		t.Fatalf("retained view page identity changed: %d want %d", curView, viewPage)
	}
	area = areaByPage[viewPage]
	if got := area.Offset(); got != savedOffset {
		t.Fatalf("automatic restored offset = %v want %v", got, savedOffset)
	}
}
