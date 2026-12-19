// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"
	"time"
)

func TestRuntimeWindowRegistryAndWindowScopes(t *testing.T) {
	_, rt, win := newRuntimeTestApp(t)
	wins := rt.Windows()
	store := rt.Store()
	tasks := rt.Tasks()

	w1, err := wins.Register(AppWindowDesc{ID: 601, Name: "main"})
	if err != nil {
		t.Fatalf("Register explicit: %v", err)
	}
	if w1 != 601 {
		t.Fatalf("explicit window ID = %d", w1)
	}
	w2, err := wins.Register(AppWindowDesc{Name: "child"})
	if err != nil {
		t.Fatalf("Register auto: %v", err)
	}
	if w2 == 0 || w2 == w1 {
		t.Fatalf("auto window ID = %d", w2)
	}
	if _, err := wins.Register(AppWindowDesc{ID: 601, Name: "dup"}); err == nil {
		t.Fatal("duplicate window ID must fail")
	} else {
		requireStatus(t, err, StatusAlreadyExists)
	}
	if _, err := wins.Register(AppWindowDesc{Name: "bad-modal", Modal: true}); err == nil {
		t.Fatal("modal without parent must fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := wins.Register(AppWindowDesc{Name: "missing-parent", Parent: 99999}); err == nil {
		t.Fatal("missing parent must fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if count, err := wins.Count(); err != nil || count < 2 {
		t.Fatalf("Count = %d err=%v", count, err)
	}
	all, err := wins.All()
	if err != nil || len(all) < 2 {
		t.Fatalf("All = %v err=%v", all, err)
	}
	if at1, err := wins.At(1); err != nil || at1 != w2 {
		t.Fatalf("At(1) = %d err=%v", at1, err)
	}
	if _, err := wins.At(9999); err == nil {
		t.Fatal("At out of range must fail")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	info, err := wins.Info(w1)
	if err != nil {
		t.Fatalf("Info: %v", err)
	}
	if info.Window != w1 || info.State != AppWindowStateOpen || info.Parent != 0 || info.Modal || info.Focused ||
		info.NativeAttached || info.PageStackSize != 0 {
		t.Fatalf("unexpected window info: %+v", info)
	}
	requireStatus(t, wins.RequestFocus(w1), StatusOK)
	info, _ = wins.Info(w1)
	if !info.Focused || info.FocusRequests != 1 {
		t.Fatalf("focus info: %+v", info)
	}
	if err := wins.RequestFocus(w2); err != nil {
		t.Fatal(err)
	}
	info1, _ := wins.Info(w1)
	info2, _ := wins.Info(w2)
	if info1.Focused || !info2.Focused || info2.FocusRequests != 1 {
		t.Fatalf("focus swap failed: %+v %+v", info1, info2)
	}
	if err := wins.RequestClose(w2); err != nil {
		t.Fatal(err)
	}
	info2, _ = wins.Info(w2)
	if info2.State != AppWindowStateCloseRequested || info2.CloseRequests != 1 {
		t.Fatalf("close info: %+v", info2)
	}
	if err := wins.CancelClose(w2); err != nil {
		t.Fatal(err)
	}
	info2, _ = wins.Info(w2)
	if info2.State != AppWindowStateOpen {
		t.Fatalf("cancel close info: %+v", info2)
	}
	requireStatus(t, wins.SyncNative(w1), StatusInvalidState)
	requireStatus(t, wins.SetNative(w1, win), StatusInvalidArgument)

	if err := wins.SetParent(w2, w1, true); err != nil {
		t.Fatalf("SetParent: %v", err)
	}
	info2, _ = wins.Info(w2)
	if info2.Parent != w1 || !info2.Modal {
		t.Fatalf("parent info: %+v", info2)
	}
	if err := wins.SetParent(w1, w2, false); err == nil {
		t.Fatal("parent cycle must fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	requireStatus(t, wins.SetParent(w2, 0, true), StatusInvalidArgument)
	if err := wins.SetParent(w2, 0, false); err != nil {
		t.Fatalf("clear parent: %v", err)
	}
	info2, _ = wins.Info(w2)
	if info2.Parent != 0 || info2.Modal {
		t.Fatalf("cleared parent info: %+v", info2)
	}

	// Child windows block parent unregister.
	if err := wins.SetParent(w2, w1, false); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, wins.Unregister(w1), StatusBusy)
	if err := wins.Unregister(w2); err != nil {
		t.Fatalf("Unregister child: %v", err)
	}
	if err := wins.Unregister(w1); err != nil {
		t.Fatalf("Unregister parent: %v", err)
	}
	if _, err := wins.Info(w1); err == nil {
		t.Fatal("Info on unregistered window must fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	requireStatus(t, wins.Unregister(w1), StatusInvalidHandle)

	// Window-scoped store slices and queued tasks are torn down with the window.
	w3, err := wins.Register(AppWindowDesc{ID: 603, Name: "scoped"})
	if err != nil {
		t.Fatal(err)
	}
	winSlice, err := store.CreateSlice(SliceDesc{
		ID: 6100, Scope: StoreScopeWindow, Owner: uint64(w3), Name: "window.scope",
		Fields: []FieldSpec{{Key: 1, Kind: KindString, Name: "value"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice window scope: %v", err)
	}
	if err := store.Set(winSlice, 1, StringValue("window-local")); err != nil {
		t.Fatal(err)
	}
	ranWindowTask := 0
	if _, err := tasks.PostForWindow(w3, func() { ranWindowTask++ }); err != nil {
		t.Fatalf("PostForWindow: %v", err)
	}
	if err := wins.Unregister(w3); err != nil {
		t.Fatalf("Unregister w3: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 0 || ranWindowTask != 0 {
		t.Fatalf("window task ran after unregister: ran=%d taskRuns=%d err=%v", ran, ranWindowTask, err)
	}
	if _, err := store.Get(winSlice, 1); err == nil {
		t.Fatal("window-scoped slice survived window unregister")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	// A running window task blocks unregister with BUSY until it returns.
	w4, err := wins.Register(AppWindowDesc{ID: 604, Name: "running-task"})
	if err != nil {
		t.Fatal(err)
	}
	var insideUnregister error
	if _, err := tasks.PostForWindow(w4, func() {
		insideUnregister = wins.Unregister(w4)
	}); err != nil {
		t.Fatal(err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 1 {
		t.Fatalf("pump running window task ran=%d err=%v", ran, err)
	}
	requireStatus(t, insideUnregister, StatusBusy)
	if err := wins.Unregister(w4); err != nil {
		t.Fatalf("Unregister after task completion: %v", err)
	}
}

func TestRuntimeMessagesAndRequestReply(t *testing.T) {
	_, rt, _ := newRuntimeTestApp(t)
	wins := rt.Windows()
	msgs := rt.Messages()

	w1, err := wins.Register(AppWindowDesc{ID: 701, Name: "w1"})
	if err != nil {
		t.Fatal(err)
	}
	w2, err := wins.Register(AppWindowDesc{ID: 702, Name: "w2"})
	if err != nil {
		t.Fatal(err)
	}

	var appExact, appAny, w1Exact, w2Exact, w2Other []string
	subAppExact, err := msgs.Subscribe(0, 100, func(sender, target AppWindow, message Message, payload *Value) {
		text := ""
		if payload != nil {
			text = payload.String
		}
		appExact = append(appExact, text)
	})
	if err != nil {
		t.Fatal(err)
	}
	subAppAny, err := msgs.Subscribe(0, MessageAny, func(sender, target AppWindow, message Message, payload *Value) {
		text := ""
		if payload != nil {
			text = payload.String
		}
		appAny = append(appAny, text)
	})
	if err != nil {
		t.Fatal(err)
	}
	subW1, err := msgs.Subscribe(w1, 100, func(sender, target AppWindow, message Message, payload *Value) {
		text := ""
		if payload != nil {
			text = payload.String
		}
		w1Exact = append(w1Exact, text)
	})
	if err != nil {
		t.Fatal(err)
	}
	subW2, err := msgs.Subscribe(w2, 100, func(sender, target AppWindow, message Message, payload *Value) {
		text := ""
		if payload != nil {
			text = payload.String
		}
		w2Exact = append(w2Exact, text)
	})
	if err != nil {
		t.Fatal(err)
	}
	subOther, err := msgs.Subscribe(w2, 200, func(sender, target AppWindow, message Message, payload *Value) {
		w2Other = append(w2Other, "got")
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		_ = msgs.Unsubscribe(subAppExact)
		_ = msgs.Unsubscribe(subAppAny)
		_ = msgs.Unsubscribe(subW1)
		_ = msgs.Unsubscribe(subW2)
		_ = msgs.Unsubscribe(subOther)
	}()

	// Targeted send: only target-window subscriptions observe it.
	payload := StringValue("to-w1")
	if err := msgs.Send(w1, w1, 100, &payload); err != nil {
		t.Fatalf("Send targeted: %v", err)
	}
	payload.String = "mutated-after-send"
	if len(w1Exact) != 0 {
		t.Fatal("message delivered before pump")
	}
	if delivered, err := msgs.Pump(1); err != nil || delivered != 1 {
		t.Fatalf("Pump targeted delivered=%d err=%v", delivered, err)
	}
	if len(w1Exact) != 1 || w1Exact[0] != "to-w1" {
		t.Fatalf("w1 targeted = %v", w1Exact)
	}
	if len(appExact) != 0 || len(appAny) != 0 || len(w2Exact) != 0 || len(w2Other) != 0 {
		t.Fatalf("targeted send leaked: appExact=%v appAny=%v w2Exact=%v w2Other=%v", appExact, appAny, w2Exact, w2Other)
	}

	// App-targeted send reaches app-level subscriptions only.
	if err := msgs.Send(w1, 0, 100, valuePtr(StringValue("to-app"))); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(4); err != nil || delivered != 1 {
		t.Fatalf("Pump app-target delivered=%d err=%v", delivered, err)
	}
	if len(appExact) != 1 || appExact[0] != "to-app" || len(appAny) != 1 || appAny[0] != "to-app" {
		t.Fatalf("app subscriptions appExact=%v appAny=%v", appExact, appAny)
	}
	if len(w1Exact) != 1 || len(w2Exact) != 0 {
		t.Fatalf("app-targeted leaked to windows: w1=%v w2=%v", w1Exact, w2Exact)
	}

	// Broadcast reaches every live matching normal subscription exactly once.
	if err := msgs.Broadcast(w1, 100, valuePtr(StringValue("all"))); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(4); err != nil || delivered != 1 {
		t.Fatalf("Pump broadcast delivered=%d err=%v", delivered, err)
	}
	if len(appExact) != 2 || len(appAny) != 2 || len(w1Exact) != 2 || len(w2Exact) != 1 {
		t.Fatalf("broadcast counts appExact=%v appAny=%v w1=%v w2=%v", appExact, appAny, w1Exact, w2Exact)
	}
	if w2Exact[0] != "all" {
		t.Fatalf("broadcast payload = %q", w2Exact[0])
	}
	if err := msgs.Broadcast(w1, 200, nil); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(4); err != nil || delivered != 1 {
		t.Fatalf("Pump broadcast 200 delivered=%d err=%v", delivered, err)
	}
	if len(w2Other) != 1 || len(appAny) != 3 {
		t.Fatalf("wildcard/exact broadcast mismatch w2Other=%v appAny=%v", w2Other, appAny)
	}
	// Invalid sends/payload kinds rejected.
	requireStatus(t, msgs.Send(w1, w1, 0, nil), StatusInvalidArgument)
	requireStatus(t, msgs.Send(w1, w1, MessageAny, nil), StatusInvalidArgument)
	requireStatus(t, msgs.Send(w1, w1, 100, valuePtr(HandleValue(1))), StatusUnsupported)
	requireStatus(t, msgs.Broadcast(w1, 100, valuePtr(PointerValue(nil))), StatusUnsupported)

	// Unsubscribe stops delivery.
	if err := msgs.Unsubscribe(subW1); err != nil {
		t.Fatal(err)
	}
	if err := msgs.Send(w1, w1, 100, nil); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(4); err != nil || delivered != 1 {
		t.Fatalf("Pump after unsubscribe delivered=%d err=%v", delivered, err)
	}
	if len(w1Exact) != 2 {
		t.Fatalf("unsubscribed handler fired: %v", w1Exact)
	}
	requireStatus(t, msgs.Unsubscribe(subW1), StatusInvalidHandle)

	// Window unregister removes its subscriptions and drops queued targeted sends.
	_, err = msgs.Subscribe(w2, 300, func(AppWindow, AppWindow, Message, *Value) {
		t.Error("subscription on unregistered window must not fire")
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := wins.Unregister(w2); err != nil {
		t.Fatalf("Unregister w2: %v", err)
	}
	if err := msgs.Broadcast(w1, 300, nil); err != nil {
		t.Fatal(err)
	}
	if _, err := msgs.Pump(4); err != nil {
		t.Fatal(err)
	}
	// w2 no longer exists -> cannot send to it.
	requireStatus(t, msgs.Send(w1, w2, 300, nil), StatusInvalidHandle)

	// Request/reply with immediate queued reply.
	w2b, err := wins.Register(AppWindowDesc{ID: 703, Name: "w2b"})
	if err != nil {
		t.Fatal(err)
	}
	var normalOnRequest int
	if _, err := msgs.Subscribe(w1, 500, func(AppWindow, AppWindow, Message, *Value) {
		normalOnRequest++
	}); err != nil {
		t.Fatal(err)
	}
	var handlerPayload, handlerRequest, replyPayload string
	var replyRequest Request
	var replyStatus Status
	handledRequests := 0
	var handlerSub MessageSubscription
	handlerSub, err = msgs.SubscribeRequests(w1, 500, func(sender, target AppWindow, message Message, request Request, payload *Value) {
		handledRequests++
		handlerRequest = "set"
		if payload != nil {
			handlerPayload = payload.String
		}
		if err := msgs.Reply(request, StatusOK, valuePtr(StringValue("pong"))); err != nil {
			t.Errorf("Reply from handler: %v", err)
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = msgs.Unsubscribe(handlerSub) }()
	req, err := msgs.Request(MessageRequest{
		Sender: w2b, Target: w1, Message: 500, Payload: valuePtr(StringValue("ping")),
		Reply: func(request Request, status Status, payload *Value) {
			replyRequest = request
			replyStatus = status
			if payload != nil {
				replyPayload = payload.String
			}
		},
	})
	if err != nil {
		t.Fatalf("Request: %v", err)
	}
	if req == 0 {
		t.Fatal("Request returned zero handle")
	}
	if handledRequests != 0 || replyStatus != 0 {
		t.Fatal("request callbacks ran before pump")
	}
	if delivered, err := msgs.Pump(2); err != nil || delivered != 2 {
		t.Fatalf("Pump request/reply delivered=%d err=%v", delivered, err)
	}
	if handledRequests != 1 || handlerRequest != "set" || handlerPayload != "ping" {
		t.Fatalf("handler calls=%d payload=%q", handledRequests, handlerPayload)
	}
	if replyRequest != req || replyStatus != StatusOK || replyPayload != "pong" {
		t.Fatalf("reply request=%d status=%s payload=%q", replyRequest, replyStatus.Name(), replyPayload)
	}
	if normalOnRequest != 0 {
		t.Fatalf("normal subscription observed request %d times", normalOnRequest)
	}

	// Deferred reply, duplicate reply rejection, and cancel after delivery.
	var deferred Request
	deferredCalls := 0
	handlerDeferred, err := msgs.SubscribeRequests(w1, 600, func(sender, target AppWindow, message Message, request Request, payload *Value) {
		deferred = request
		deferredCalls++
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = msgs.Unsubscribe(handlerDeferred) }()
	var deferredReplyStatus Status
	var deferredReplyPayload string
	deferredReplyCalls := 0
	req2, err := msgs.Request(MessageRequest{
		Sender: w2b, Target: w1, Message: 600,
		Reply: func(request Request, status Status, payload *Value) {
			deferredReplyCalls++
			deferredReplyStatus = status
			if payload != nil {
				deferredReplyPayload = payload.String
			}
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(1); err != nil || delivered != 1 || deferredCalls != 1 || deferred == 0 {
		t.Fatalf("Pump deferred request delivered=%d err=%v calls=%d", delivered, err, deferredCalls)
	}
	if deferredReplyCalls != 0 {
		t.Fatal("deferred reply delivered before Reply")
	}
	if err := msgs.Reply(deferred, StatusOK, valuePtr(StringValue("later"))); err != nil {
		t.Fatalf("Reply later: %v", err)
	}
	requireStatus(t, msgs.Reply(deferred, StatusOK, nil), StatusInvalidState)
	if delivered, err := msgs.Pump(1); err != nil || delivered != 1 {
		t.Fatalf("Pump deferred reply delivered=%d err=%v", delivered, err)
	}
	if deferredReplyCalls != 1 || deferredReplyStatus != StatusOK || deferredReplyPayload != "later" {
		t.Fatalf("deferred reply calls=%d status=%s payload=%q", deferredReplyCalls, deferredReplyStatus.Name(), deferredReplyPayload)
	}
	if deferredRequestDummy := req2; deferredRequestDummy == 0 {
		t.Fatal("request 2 handle zero")
	}

	// No handler completes with NotFound.
	var notFoundStatus Status
	notFoundCalls := 0
	if _, err := msgs.Request(MessageRequest{
		Sender: w2b, Target: w1, Message: 700,
		Reply: func(request Request, status Status, payload *Value) {
			notFoundCalls++
			notFoundStatus = status
			if payload != nil {
				t.Errorf("not-found reply payload = %v", payload)
			}
		},
	}); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(2); err != nil || delivered != 2 {
		t.Fatalf("Pump not-found delivered=%d err=%v", delivered, err)
	}
	if notFoundCalls != 1 || notFoundStatus != StatusNotFound {
		t.Fatalf("not-found reply calls=%d status=%s", notFoundCalls, notFoundStatus.Name())
	}

	// Cancel before delivery removes the queued request without callbacks.
	cancelCalls := 0
	reqCancel, err := msgs.Request(MessageRequest{
		Sender: w2b, Target: w1, Message: 600,
		Reply: func(Request, Status, *Value) { cancelCalls++ },
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := msgs.CancelRequest(reqCancel); err != nil {
		t.Fatalf("CancelRequest pending: %v", err)
	}
	if delivered, err := msgs.Pump(2); err != nil || delivered != 0 || cancelCalls != 0 {
		t.Fatalf("canceled request delivered=%d err=%v calls=%d", delivered, err, cancelCalls)
	}
	requireStatus(t, msgs.CancelRequest(reqCancel), StatusInvalidHandle)

	// Target window close completes pending request with CANCELED reply.
	var targetCloseStatus Status
	targetCloseCalls := 0
	var heldRequest Request
	handlerTarget, err := msgs.SubscribeRequests(w2b, 800, func(sender, target AppWindow, message Message, request Request, payload *Value) {
		heldRequest = request
	})
	if err != nil {
		t.Fatal(err)
	}
	_ = handlerTarget
	if _, err := msgs.Request(MessageRequest{
		Sender: w1, Target: w2b, Message: 800,
		Reply: func(request Request, status Status, payload *Value) {
			targetCloseCalls++
			targetCloseStatus = status
		},
	}); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(1); err != nil || delivered != 1 || heldRequest == 0 {
		t.Fatalf("Pump target-close setup delivered=%d held=%d err=%v", delivered, heldRequest, err)
	}
	if err := wins.Unregister(w2b); err != nil {
		t.Fatalf("Unregister target window: %v", err)
	}
	if delivered, err := msgs.Pump(2); err != nil || delivered != 1 {
		t.Fatalf("Pump canceled reply delivered=%d err=%v", delivered, err)
	}
	if targetCloseCalls != 1 || targetCloseStatus != StatusCanceled {
		t.Fatalf("target close reply calls=%d status=%s", targetCloseCalls, targetCloseStatus.Name())
	}

	// Requester window close cancels without invoking the reply callback.
	wReq, err := wins.Register(AppWindowDesc{ID: 704, Name: "requester"})
	if err != nil {
		t.Fatal(err)
	}
	handlerHold, err := msgs.SubscribeRequests(w1, 900, func(sender, target AppWindow, message Message, request Request, payload *Value) {
		heldRequest = request
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = msgs.Unsubscribe(handlerHold) }()
	requesterCloseCalls := 0
	heldRequest = 0
	if _, err := msgs.Request(MessageRequest{
		Sender: wReq, Target: w1, Message: 900,
		Reply: func(Request, Status, *Value) { requesterCloseCalls++ },
	}); err != nil {
		t.Fatal(err)
	}
	if delivered, err := msgs.Pump(1); err != nil || delivered != 1 || heldRequest == 0 {
		t.Fatalf("Pump requester-close setup delivered=%d held=%d err=%v", delivered, heldRequest, err)
	}
	if err := wins.Unregister(wReq); err != nil {
		t.Fatalf("Unregister requester: %v", err)
	}
	if delivered, err := msgs.Pump(2); err != nil || delivered != 0 || requesterCloseCalls != 0 {
		t.Fatalf("requester close delivered=%d err=%v calls=%d", delivered, err, requesterCloseCalls)
	}
	requireStatus(t, msgs.Reply(heldRequest, StatusOK, nil), StatusInvalidHandle)
}

func valuePtr(v Value) *Value { return &v }

func TestRuntimeTasksTimersAndCoarsePump(t *testing.T) {
	_, rt, _ := newRuntimeTestApp(t)
	tasks := rt.Tasks()
	wins := rt.Windows()
	msgs := rt.Messages()

	fakeNow := uint64(2_000_000_000)
	if err := tasks.SetClock(func() uint64 { return fakeNow }); err != nil {
		t.Fatalf("SetClock: %v", err)
	}
	if got := tasks.Now(); got != fakeNow {
		t.Fatalf("Now = %d want %d", got, fakeNow)
	}
	fakeNow += 1234
	if got := tasks.Now(); got != fakeNow {
		t.Fatalf("Now after advance = %d want %d", got, fakeNow)
	}

	// FIFO app tasks and batched pump limits.
	var order []int
	t1, err := tasks.Post(func() { order = append(order, 1) })
	if err != nil || t1 == 0 {
		t.Fatalf("Post 1: t=%d err=%v", t1, err)
	}
	if _, err := tasks.Post(func() { order = append(order, 2) }); err != nil {
		t.Fatal(err)
	}
	if ran, err := tasks.Pump(0); err != nil || ran != 0 {
		t.Fatalf("Pump(0) ran=%d err=%v", ran, err)
	}
	if ran, err := tasks.Pump(1); err != nil || ran != 1 || len(order) != 1 || order[0] != 1 {
		t.Fatalf("Pump(1) ran=%d order=%v err=%v", ran, order, err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 1 || len(order) != 2 || order[1] != 2 {
		t.Fatalf("Pump(10) ran=%d order=%v err=%v", ran, order, err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 0 {
		t.Fatalf("Pump empty ran=%d err=%v", ran, err)
	}

	// Cancellation is idempotent while queued and stale after the task is gone.
	canceledRan := 0
	ct, err := tasks.Post(func() { canceledRan++ })
	if err != nil {
		t.Fatal(err)
	}
	if err := tasks.Cancel(ct); err != nil {
		t.Fatalf("Cancel queued: %v", err)
	}
	if err := tasks.Cancel(ct); err != nil {
		t.Fatalf("Cancel queued idempotent: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 0 || canceledRan != 0 {
		t.Fatalf("canceled task ran=%d err=%v", ran, err)
	}
	requireStatus(t, tasks.Cancel(ct), StatusInvalidHandle)

	// Deterministic delayed task ordering; pump never sleeps.
	var timerOrder []string
	if _, err := tasks.PostAfter(0, 10*time.Millisecond, func() { timerOrder = append(timerOrder, "ten") }); err != nil {
		t.Fatalf("PostAfter 10ms: %v", err)
	}
	if _, err := tasks.PostAfter(0, 5*time.Millisecond, func() { timerOrder = append(timerOrder, "five") }); err != nil {
		t.Fatalf("PostAfter 5ms: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 0 {
		t.Fatalf("future timers ran=%d err=%v", ran, err)
	}
	// Changing the clock while timed tasks are pending is rejected.
	requireStatus(t, tasks.SetClock(func() uint64 { return 1 }), StatusBusy)
	fakeNow += uint64(5 * time.Millisecond)
	if ran, err := tasks.Pump(10); err != nil || ran != 1 || len(timerOrder) != 1 || timerOrder[0] != "five" {
		t.Fatalf("5ms timer ran=%d order=%v err=%v", ran, timerOrder, err)
	}
	fakeNow += uint64(5 * time.Millisecond)
	if ran, err := tasks.Pump(10); err != nil || ran != 1 || len(timerOrder) != 2 || timerOrder[1] != "ten" {
		t.Fatalf("10ms timer ran=%d order=%v err=%v", ran, timerOrder, err)
	}
	if err := tasks.ClearClock(); err != nil {
		t.Fatalf("ClearClock: %v", err)
	}
	if tasks.Now() == 0 {
		t.Fatal("steady clock returned 0")
	}

	// Window task posting and app task + message coarse Runtime.Pump batch.
	w1, err := wins.Register(AppWindowDesc{ID: 801, Name: "tasks"})
	if err != nil {
		t.Fatal(err)
	}
	windowRan := 0
	if _, err := tasks.PostForWindow(w1, func() { windowRan++ }); err != nil {
		t.Fatalf("PostForWindow: %v", err)
	}
	if ran, err := tasks.Pump(10); err != nil || ran != 1 || windowRan != 1 {
		t.Fatalf("window task ran=%d windowRan=%d err=%v", ran, windowRan, err)
	}
	messageRan := 0
	if _, err := msgs.Subscribe(w1, 42, func(AppWindow, AppWindow, Message, *Value) { messageRan++ }); err != nil {
		t.Fatal(err)
	}
	if err := msgs.Send(w1, w1, 42, nil); err != nil {
		t.Fatal(err)
	}
	combinedTask := 0
	if _, err := tasks.Post(func() { combinedTask++ }); err != nil {
		t.Fatal(err)
	}
	result, err := rt.Pump(16)
	if err != nil || result.TasksRan != 1 || result.MessagesDelivered != 1 || combinedTask != 1 || messageRan != 1 {
		t.Fatalf("Runtime.Pump result=%+v err=%v task=%d msg=%d", result, err, combinedTask, messageRan)
	}
}
