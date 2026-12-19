// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

// appCallbackRegistry maps small integer callback ids to Go closures. One
// process-wide purego thunk per callback signature dispatches through this
// table, so native callback slots are bounded by the ABI signature count rather
// than by subscription/instance counts.
type appCallbackRegistry struct {
	mu      sync.RWMutex
	next    uintptr
	entries map[uintptr]any
}

func newAppCallbackRegistry() *appCallbackRegistry {
	return &appCallbackRegistry{next: 1, entries: make(map[uintptr]any)}
}

func (r *appCallbackRegistry) add(entry any) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.entries[id] = entry
	return id
}

func (r *appCallbackRegistry) get(id uintptr) (any, bool) {
	r.mu.RLock()
	entry, ok := r.entries[id]
	r.mu.RUnlock()
	return entry, ok
}

func (r *appCallbackRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.entries, id)
	r.mu.Unlock()
}

// take atomically removes and returns a one-shot callback entry.
func (r *appCallbackRegistry) take(id uintptr) (any, bool) {
	if id == 0 {
		return nil, false
	}
	r.mu.Lock()
	entry, ok := r.entries[id]
	if ok {
		delete(r.entries, id)
	}
	r.mu.Unlock()
	return entry, ok
}

var appCallbacks = newAppCallbackRegistry()

type taskCallbackEntry struct{ fn func() }
type clockCallbackEntry struct{ fn func() uint64 }

type storeSubscriptionEntry struct{ fn func(StoreChange) }

type selectorComputeEntry struct {
	fn      func() (Value, error)
	scratch []byte
}

type selectorSubscriptionEntry struct{ fn func(Value) }

type componentBuildEntry struct {
	rt *Runtime
	fn func(ComponentBuildContext) (*Element, error)
}

type componentErrorEntry struct {
	fn func(ComponentInstance, Status, string)
}

type componentFallbackEntry struct {
	rt *Runtime
	fn ComponentFallbackFunc
}

type effectCallbackEntry struct {
	fn EffectFunc
}

type pageOpsEntry struct {
	rt       *Runtime
	build    func(PageContext) (*Element, error)
	enter    func(PageContext) error
	leave    func(PageContext) error
	canLeave func(PageContext) error
	dispose  func(PageContext) error
}

type pageLoaderEntry struct {
	rt       *Runtime
	start    func(PageContext, PageLoad) error
	cancel   func(PageContext, PageLoad)
	complete func(PageContext, PageLoad, Status, *Value)
}

type pageFallbackEntry struct {
	rt *Runtime
	fn PageFallbackFunc
}

type messageHandlerEntry struct{ fn MessageHandler }
type requestHandlerEntry struct{ fn RequestHandler }

type replyHandlerEntry struct {
	fn      ReplyHandler
	api     *MessagesAPI
	request Request
}

var (
	appCallbackOnce sync.Once

	taskCB               uintptr
	clockCB              uintptr
	storeChangeCB        uintptr
	selectorComputeCB    uintptr
	selectorChangeCB     uintptr
	componentBuildCB     uintptr
	componentErrorCB     uintptr
	componentFallbackCB  uintptr
	effectCB             uintptr
	pageBuildCB          uintptr
	pageEnterCB          uintptr
	pageLeaveCB          uintptr
	pageCanLeaveCB       uintptr
	pageDisposeCB        uintptr
	pageLoaderStartCB    uintptr
	pageLoaderCancelCB   uintptr
	pageLoaderCompleteCB uintptr
	pageFallbackCB       uintptr
	messageCB            uintptr
	messageRequestCB     uintptr
	messageReplyCB       uintptr
)

func ensureAppCallbacks() {
	appCallbackOnce.Do(func() {
		taskCB = purego.NewCallback(taskThunk)
		clockCB = purego.NewCallback(clockThunk)
		storeChangeCB = purego.NewCallback(storeChangeThunk)
		selectorComputeCB = purego.NewCallback(selectorComputeThunk)
		selectorChangeCB = purego.NewCallback(selectorChangeThunk)
		componentBuildCB = purego.NewCallback(componentBuildThunk)
		componentErrorCB = purego.NewCallback(componentErrorThunk)
		componentFallbackCB = purego.NewCallback(componentFallbackThunk)
		effectCB = purego.NewCallback(effectThunk)
		pageBuildCB = purego.NewCallback(pageBuildThunk)
		pageEnterCB = purego.NewCallback(pageEnterThunk)
		pageLeaveCB = purego.NewCallback(pageLeaveThunk)
		pageCanLeaveCB = purego.NewCallback(pageCanLeaveThunk)
		pageDisposeCB = purego.NewCallback(pageDisposeThunk)
		pageLoaderStartCB = purego.NewCallback(pageLoaderStartThunk)
		pageLoaderCancelCB = purego.NewCallback(pageLoaderCancelThunk)
		pageLoaderCompleteCB = purego.NewCallback(pageLoaderCompleteThunk)
		pageFallbackCB = purego.NewCallback(pageFallbackThunk)
		messageCB = purego.NewCallback(messageThunk)
		messageRequestCB = purego.NewCallback(messageRequestThunk)
		messageReplyCB = purego.NewCallback(messageReplyThunk)
	})
}

func statusResult(status int32) uintptr {
	return uintptr(uint32(status))
}

func taskThunk(user uintptr) (result uintptr) {
	entry, ok := appCallbacks.take(user)
	if !ok {
		return 0
	}
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	if e, ok := entry.(*taskCallbackEntry); ok && e.fn != nil {
		e.fn()
	}
	return 0
}

func clockThunk(user uintptr) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	if e, ok := entry.(*clockCallbackEntry); ok && e.fn != nil {
		return uintptr(e.fn())
	}
	return 0
}

func storeChangeThunk(user uintptr, slice uint64, key uint64, oldValue *cabi.Value, newValue *cabi.Value) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*storeSubscriptionEntry)
	if !ok || e.fn == nil {
		return 0
	}
	change := StoreChange{Slice: StoreSlice(slice), Key: key}
	if oldValue != nil {
		v := decodeCValue(*oldValue)
		change.Old = &v
	}
	if newValue != nil {
		v := decodeCValue(*newValue)
		change.New = &v
	}
	e.fn(change)
	return 0
}

func selectorComputeThunk(user uintptr, out *cabi.Value) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*selectorComputeEntry)
	if !ok || e.fn == nil {
		return result
	}
	if out == nil {
		return statusResult(cabi.ErrInvalidArgument)
	}
	value, err := e.fn()
	if err != nil {
		return statusResult(statusFromError(err))
	}
	encoded := encodeValue(value)
	*out = encoded.raw
	e.scratch = encoded.keep
	return 0
}

func selectorChangeThunk(user uintptr, selector uint64, value *cabi.Value) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*selectorSubscriptionEntry)
	if !ok || e.fn == nil {
		return 0
	}
	if value != nil {
		e.fn(decodeCValue(*value))
	} else {
		e.fn(NoneValue())
	}
	return 0
}

func componentBuildThunk(user uintptr, ctx *cabi.AppComponentBuildContext, outRoot *uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*componentBuildEntry)
	if !ok || e.fn == nil || e.rt == nil {
		return result
	}
	if ctx == nil || outRoot == nil {
		return statusResult(cabi.ErrInvalidArgument)
	}
	*outRoot = 0
	elem, err := e.fn(decodeComponentBuildContext(e.rt, ctx))
	if err != nil {
		return statusResult(statusFromError(err))
	}
	if elem == nil {
		return 0
	}
	if elem.Err() != nil {
		return statusResult(statusFromError(elem.Err()))
	}
	if elem.app != e.rt.app {
		return statusResult(cabi.ErrInvalidArgument)
	}
	if elem.Handle() == 0 || !elem.Valid() {
		return statusResult(cabi.ErrInvalidHandle)
	}
	*outRoot = elem.Handle()
	return 0
}

func componentErrorThunk(user uintptr, instance uint64, status int32, message *cabi.Str) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*componentErrorEntry)
	if !ok || e.fn == nil {
		return 0
	}
	msg := ""
	if message != nil {
		msg = decodeCStr(*message)
	}
	e.fn(ComponentInstance(instance), Status(status), msg)
	return 0
}

func componentFallbackThunk(user uintptr, ctx *cabi.AppComponentBuildContext, status int32, message *cabi.Str, outRoot *uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*componentFallbackEntry)
	if !ok || e.fn == nil || e.rt == nil {
		return result
	}
	if ctx == nil || outRoot == nil {
		return statusResult(cabi.ErrInvalidArgument)
	}
	*outRoot = 0
	msg := ""
	if message != nil {
		msg = decodeCStr(*message)
	}
	elem, err := e.fn(decodeComponentBuildContext(e.rt, ctx), Status(status), msg)
	if err != nil {
		return statusResult(statusFromError(err))
	}
	if elem == nil {
		return 0
	}
	if elem.Err() != nil {
		return statusResult(statusFromError(elem.Err()))
	}
	if elem.app != e.rt.app || elem.Handle() == 0 || !elem.Valid() {
		return statusResult(cabi.ErrInvalidHandle)
	}
	*outRoot = elem.Handle()
	return 0
}

func effectThunk(user uintptr, instance uint64, phase uint32, effect uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*effectCallbackEntry)
	if !ok || e.fn == nil {
		return result
	}
	err := e.fn(ComponentInstance(instance), EffectPhase(phase), Effect(effect))
	if err != nil {
		return statusResult(statusFromError(err))
	}
	return 0
}

func decodePageContext(rt *Runtime, raw *cabi.AppPageContext) PageContext {
	ctx := PageContext{
		Runtime:      rt,
		App:          rt.app,
		Page:         Page(raw.Page),
		Route:        Route(raw.Route),
		Parent:       raw.Parent,
		Window:       AppWindow(raw.Window),
		SceneContext: raw.SceneContext,
	}
	if raw.Params != nil && raw.ParamCount != 0 {
		params := unsafeSliceAppValues(raw.Params, int(raw.ParamCount))
		ctx.Params = make([]AppValue, len(params))
		for i := range params {
			ctx.Params[i] = AppValue{Key: params[i].Key, Value: decodeCValue(params[i].Value)}
		}
	}
	return ctx
}

func pageBuildThunk(user uintptr, raw *cabi.AppPageContext, outRoot *uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*pageOpsEntry)
	if !ok || e.build == nil || e.rt == nil {
		return result
	}
	if raw == nil || outRoot == nil {
		return statusResult(cabi.ErrInvalidArgument)
	}
	*outRoot = 0
	elem, err := e.build(decodePageContext(e.rt, raw))
	if err != nil {
		return statusResult(statusFromError(err))
	}
	if elem == nil {
		return 0
	}
	if elem.Err() != nil {
		return statusResult(statusFromError(elem.Err()))
	}
	if elem.app != e.rt.app || elem.Handle() == 0 || !elem.Valid() {
		return statusResult(cabi.ErrInvalidHandle)
	}
	*outRoot = elem.Handle()
	return 0
}

func pageLifecycleCall(user uintptr, raw *cabi.AppPageContext, pick func(*pageOpsEntry) func(PageContext) error) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*pageOpsEntry)
	if !ok || e.rt == nil || raw == nil {
		return result
	}
	fn := pick(e)
	if fn == nil {
		return 0
	}
	if err := fn(decodePageContext(e.rt, raw)); err != nil {
		return statusResult(statusFromError(err))
	}
	return 0
}

func pageEnterThunk(user uintptr, raw *cabi.AppPageContext) uintptr {
	return pageLifecycleCall(user, raw, func(e *pageOpsEntry) func(PageContext) error { return e.enter })
}

func pageLeaveThunk(user uintptr, raw *cabi.AppPageContext) uintptr {
	return pageLifecycleCall(user, raw, func(e *pageOpsEntry) func(PageContext) error { return e.leave })
}

func pageCanLeaveThunk(user uintptr, raw *cabi.AppPageContext) uintptr {
	return pageLifecycleCall(user, raw, func(e *pageOpsEntry) func(PageContext) error { return e.canLeave })
}

func pageDisposeThunk(user uintptr, raw *cabi.AppPageContext) uintptr {
	return pageLifecycleCall(user, raw, func(e *pageOpsEntry) func(PageContext) error { return e.dispose })
}

func pageLoaderStartThunk(user uintptr, raw *cabi.AppPageContext, load uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*pageLoaderEntry)
	if !ok || e.rt == nil || e.start == nil || raw == nil {
		return result
	}
	if err := e.start(decodePageContext(e.rt, raw), PageLoad(load)); err != nil {
		return statusResult(statusFromError(err))
	}
	return 0
}

func pageLoaderCancelThunk(user uintptr, raw *cabi.AppPageContext, load uint64) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*pageLoaderEntry)
	if !ok || e.rt == nil || e.cancel == nil || raw == nil {
		return 0
	}
	e.cancel(decodePageContext(e.rt, raw), PageLoad(load))
	return 0
}

func pageLoaderCompleteThunk(user uintptr, raw *cabi.AppPageContext, load uint64, status int32, value *cabi.Value) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*pageLoaderEntry)
	if !ok || e.rt == nil || e.complete == nil || raw == nil {
		return 0
	}
	var decoded *Value
	if value != nil {
		v := decodeCValue(*value)
		decoded = &v
	}
	e.complete(decodePageContext(e.rt, raw), PageLoad(load), Status(status), decoded)
	return 0
}

func pageFallbackThunk(user uintptr, raw *cabi.AppPageContext, status int32, message *cabi.Str, outRoot *uint64) (result uintptr) {
	result = statusResult(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = statusResult(cabi.ErrInvalidState)
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return result
	}
	e, ok := entry.(*pageFallbackEntry)
	if !ok || e.fn == nil || e.rt == nil {
		return result
	}
	if raw == nil || outRoot == nil {
		return statusResult(cabi.ErrInvalidArgument)
	}
	*outRoot = 0
	msg := ""
	if message != nil {
		msg = decodeCStr(*message)
	}
	elem, err := e.fn(decodePageContext(e.rt, raw), Status(status), msg)
	if err != nil {
		return statusResult(statusFromError(err))
	}
	if elem == nil {
		return 0
	}
	if elem.Err() != nil {
		return statusResult(statusFromError(elem.Err()))
	}
	if elem.app != e.rt.app || elem.Handle() == 0 || !elem.Valid() {
		return statusResult(cabi.ErrInvalidHandle)
	}
	*outRoot = elem.Handle()
	return 0
}

func messageThunk(user uintptr, sender uint64, target uint64, message uint64, payload *cabi.Value) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*messageHandlerEntry)
	if !ok || e.fn == nil {
		return 0
	}
	var decoded *Value
	if payload != nil {
		v := decodeCValue(*payload)
		decoded = &v
	}
	e.fn(AppWindow(sender), AppWindow(target), Message(message), decoded)
	return 0
}

func messageRequestThunk(user uintptr, sender uint64, target uint64, message uint64, request uint64, payload *cabi.Value) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := appCallbacks.get(user)
	if !ok {
		return 0
	}
	e, ok := entry.(*requestHandlerEntry)
	if !ok || e.fn == nil {
		return 0
	}
	var decoded *Value
	if payload != nil {
		v := decodeCValue(*payload)
		decoded = &v
	}
	e.fn(AppWindow(sender), AppWindow(target), Message(message), Request(request), decoded)
	return 0
}

func messageReplyThunk(user uintptr, request uint64, status int32, payload *cabi.Value) (result uintptr) {
	entry, ok := appCallbacks.take(user)
	if !ok {
		return 0
	}
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	e, ok := entry.(*replyHandlerEntry)
	if !ok || e.fn == nil {
		return 0
	}
	var decoded *Value
	if payload != nil {
		v := decodeCValue(*payload)
		decoded = &v
	}
	e.fn(Request(request), Status(status), decoded)
	if e.api != nil {
		e.api.forgetRequest(e.request)
	}
	return 0
}
