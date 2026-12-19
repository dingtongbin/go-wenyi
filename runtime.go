// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"fmt"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// AppFeature is one stable WY_APP_FEATURE_* capability bit.
type AppFeature uint64

const (
	AppFeatureStore                AppFeature = AppFeature(cabi.AppFeatureStore)
	AppFeatureTransactions         AppFeature = AppFeature(cabi.AppFeatureTransactions)
	AppFeatureSelectors            AppFeature = AppFeature(cabi.AppFeatureSelectors)
	AppFeatureBindings             AppFeature = AppFeature(cabi.AppFeatureBindings)
	AppFeatureSubscriptions        AppFeature = AppFeature(cabi.AppFeatureSubscriptions)
	AppFeatureTasks                AppFeature = AppFeature(cabi.AppFeatureTasks)
	AppFeatureComponents           AppFeature = AppFeature(cabi.AppFeatureComponents)
	AppFeaturePages                AppFeature = AppFeature(cabi.AppFeaturePages)
	AppFeatureRouter               AppFeature = AppFeature(cabi.AppFeatureRouter)
	AppFeatureWindows              AppFeature = AppFeature(cabi.AppFeatureWindows)
	AppFeatureMessages             AppFeature = AppFeature(cabi.AppFeatureMessages)
	AppFeatureWindowRouter         AppFeature = AppFeature(cabi.AppFeatureWindowRouter)
	AppFeatureContext              AppFeature = AppFeature(cabi.AppFeatureContext)
	AppFeatureKeyedChildren        AppFeature = AppFeature(cabi.AppFeatureKeyedChildren)
	AppFeatureRouterRestore        AppFeature = AppFeature(cabi.AppFeatureRouterRestore)
	AppFeatureMessageRequests      AppFeature = AppFeature(cabi.AppFeatureMessageRequests)
	AppFeatureWindowTasks          AppFeature = AppFeature(cabi.AppFeatureWindowTasks)
	AppFeaturePageLoaders          AppFeature = AppFeature(cabi.AppFeaturePageLoaders)
	AppFeatureTimers               AppFeature = AppFeature(cabi.AppFeatureTimers)
	AppFeaturePageScopes           AppFeature = AppFeature(cabi.AppFeaturePageScopes)
	AppFeaturePageViewState        AppFeature = AppFeature(cabi.AppFeaturePageViewState)
	AppFeatureErrorBoundaries      AppFeature = AppFeature(cabi.AppFeatureErrorBoundaries)
	AppFeatureSceneContextBuilders AppFeature = AppFeature(cabi.AppFeatureSceneContextBuilders)
	AppFeatureNativeForwarding     AppFeature = AppFeature(cabi.AppFeatureNativeForwarding)
	AppFeatureRuntimeHistory       AppFeature = AppFeature(cabi.AppFeatureRuntimeHistory)
)

// AppInfo is a snapshot of the attached application runtime, from wy_app_get_info.
type AppInfo struct {
	ABIMajor                 uint32
	ABIMinor                 uint32
	ABIRevision              uint32
	FeatureLevel             uint32
	FeatureBits              uint64
	SliceCount               uint32
	SelectorCount            uint32
	BindingCount             uint32
	SubscriptionCount        uint32
	ComponentDefCount        uint32
	ComponentInstanceCount   uint32
	WindowCount              uint32
	MessageSubscriptionCount uint32
	QueuedMessageCount       uint32
	PendingRequestCount      uint32
}

// Supports reports whether FeatureBits includes feature.
func (i AppInfo) Supports(feature AppFeature) bool {
	return i.FeatureBits&uint64(feature) != 0
}

// RuntimeError is the structured status snapshot returned by
// wy_app_get_error and wy_app_component_get_error.
type RuntimeError struct {
	Status    Status
	Domain    int32
	Code      int32
	Severity  int32
	Message   string
	Operation string
	Detail    uint64
}

// Error implements error.
func (e RuntimeError) Error() string {
	if e.Message != "" {
		return fmt.Sprintf("wenyi: %s: %s", e.Status.Name(), e.Message)
	}
	return "wenyi: " + e.Status.Name()
}

// PumpResult reports how many runtime records one batched pump processed.
type PumpResult struct {
	TasksRan          int
	MessagesDelivered int
}

// Runtime is the Go facade over one wy_app application runtime tier. It owns
// no state graph, router, message bus or scheduler of its own: every method
// marshals one coarse request to the native runtime and returns handles/values.
//
// All methods are owner-thread confined like the underlying ABI. The zero value
// is invalid; obtain it from App.Runtime.
type Runtime struct {
	app   *App
	store unsafe.Pointer

	storeAPI      *StoreAPI
	componentsAPI *ComponentsAPI
	pagesAPI      *PagesAPI
	windowsAPI    *WindowsAPI
	messagesAPI   *MessagesAPI
	tasksAPI      *TasksAPI

	cbMu        sync.Mutex
	callbackIDs map[uintptr]struct{}
}

func newRuntime(app *App) *Runtime {
	ensureAppCallbacks()
	rt := &Runtime{
		app:         app,
		callbackIDs: make(map[uintptr]struct{}),
	}
	if app.api != nil && app.runtime != nil {
		rt.store = app.api.AppStore(app.runtime)
	}
	rt.storeAPI = newStoreAPI(rt)
	rt.componentsAPI = newComponentsAPI(rt)
	rt.pagesAPI = newPagesAPI(rt)
	rt.windowsAPI = newWindowsAPI(rt)
	rt.messagesAPI = newMessagesAPI(rt)
	rt.tasksAPI = newTasksAPI(rt)
	return rt
}

// Runtime returns the application runtime facade attached to this App.
func (a *App) Runtime() *Runtime {
	if a == nil {
		return nil
	}
	return a.rt
}

// Store returns the AppStore, selector, binding and subscription API group.
func (r *Runtime) Store() *StoreAPI {
	if r == nil {
		return nil
	}
	return r.storeAPI
}

// Components returns the application component definition/instance API group.
func (r *Runtime) Components() *ComponentsAPI {
	if r == nil {
		return nil
	}
	return r.componentsAPI
}

// Pages returns the page loader, boundary, view-state and query API group.
func (r *Runtime) Pages() *PagesAPI {
	if r == nil {
		return nil
	}
	return r.pagesAPI
}

// Router returns the app-level route table and navigation API.
func (r *Runtime) Router() *RouterAPI {
	return r.RouterFor(0)
}

// RouterFor returns a navigator bound to one runtime window. A zero window
// targets the legacy app-level navigation stack.
func (r *Runtime) RouterFor(window AppWindow) *RouterAPI {
	if r == nil {
		return nil
	}
	return &RouterAPI{rt: r, window: window}
}

// Windows returns the runtime window registry API group.
func (r *Runtime) Windows() *WindowsAPI {
	if r == nil {
		return nil
	}
	return r.windowsAPI
}

// Messages returns the typed message bus and request/reply API group.
func (r *Runtime) Messages() *MessagesAPI {
	if r == nil {
		return nil
	}
	return r.messagesAPI
}

// Tasks returns the owner-thread task, timer and clock API group.
func (r *Runtime) Tasks() *TasksAPI {
	if r == nil {
		return nil
	}
	return r.tasksAPI
}

func runtimeInvalidError(op string) error {
	return &Error{Op: op, Status: StatusInvalidHandle, Message: "application runtime is not live"}
}

func (r *Runtime) valid(op string) error {
	if r == nil || r.app == nil || !r.app.alive() || r.app.runtime == nil || r.store == nil {
		return runtimeInvalidError(op)
	}
	return nil
}

// addCallback registers a Go callback entry and tracks its id for teardown
// after wy_app_destroy. Callbacks stay valid through native destruction.
func (r *Runtime) addCallback(entry any) uintptr {
	id := appCallbacks.add(entry)
	r.cbMu.Lock()
	if r.callbackIDs == nil {
		r.callbackIDs = make(map[uintptr]struct{})
	}
	r.callbackIDs[id] = struct{}{}
	r.cbMu.Unlock()
	return id
}

func (r *Runtime) removeCallback(id uintptr) {
	if id == 0 {
		return
	}
	appCallbacks.remove(id)
	r.cbMu.Lock()
	delete(r.callbackIDs, id)
	r.cbMu.Unlock()
}

// destroy tears down the native runtime while Go callback closures are still
// available for cleanup/dispose/effect callbacks, then releases every tracked
// callback id. Called only by App.Close on the owner thread.
func (r *Runtime) destroy() {
	if r == nil || r.app == nil {
		return
	}
	a := r.app
	if a.api != nil && a.runtime != nil {
		a.api.AppDestroy(a.runtime)
		a.runtime = nil
	}
	r.cbMu.Lock()
	ids := make([]uintptr, 0, len(r.callbackIDs))
	for id := range r.callbackIDs {
		ids = append(ids, id)
	}
	r.callbackIDs = make(map[uintptr]struct{})
	r.cbMu.Unlock()
	for _, id := range ids {
		appCallbacks.remove(id)
	}
}

// appOpError converts a non-OK status into a structured *Error carrying the
// native runtime's last error record when available.
func (r *Runtime) appOpError(op string, status int32) error {
	if status == cabi.OK {
		return nil
	}
	e := &Error{Op: op, Status: Status(status)}
	if r == nil || r.app == nil || r.app.api == nil || r.app.runtime == nil || status == cabi.ErrWrongThread {
		return e
	}
	raw := cabi.Error{StructSize: cabi.SizeofError}
	if r.app.api.AppGetError(r.app.runtime, &raw) == cabi.OK && raw.Status == status {
		e.Domain = raw.Domain
		e.Code = raw.Code
		e.Severity = raw.Severity
		if msg := decodeCStr(raw.Message); msg != "" {
			e.Message = msg
		}
		if opText := decodeCStr(raw.Operation); opText != "" {
			e.ContextOperation = opText
		}
	}
	return e
}

func statusFromError(err error) int32 {
	if err == nil {
		return cabi.OK
	}
	var structured *Error
	if errors.As(err, &structured) && structured.Status != StatusOK {
		return int32(structured.Status)
	}
	var runtimeErr RuntimeError
	if errors.As(err, &runtimeErr) && runtimeErr.Status != StatusOK {
		return int32(runtimeErr.Status)
	}
	return cabi.ErrInvalidState
}

// Info snapshots runtime ABI identity, feature bits and object counts.
func (r *Runtime) Info() (AppInfo, error) {
	if err := r.valid("Runtime.Info"); err != nil {
		return AppInfo{}, err
	}
	raw := cabi.AppInfo{StructSize: cabi.SizeofAppInfo}
	status := r.app.api.AppGetInfo(r.app.runtime, &raw)
	if status != cabi.OK {
		return AppInfo{}, r.appOpError("Runtime.Info", status)
	}
	return AppInfo{
		ABIMajor:                 raw.ABIMajor,
		ABIMinor:                 raw.ABIMinor,
		ABIRevision:              raw.ABIRevision,
		FeatureLevel:             raw.FeatureLevel,
		FeatureBits:              raw.FeatureBits,
		SliceCount:               raw.SliceCount,
		SelectorCount:            raw.SelectorCount,
		BindingCount:             raw.BindingCount,
		SubscriptionCount:        raw.SubscriptionCount,
		ComponentDefCount:        raw.ComponentDefCount,
		ComponentInstanceCount:   raw.ComponentInstanceCount,
		WindowCount:              raw.WindowCount,
		MessageSubscriptionCount: raw.MessageSubscriptionCount,
		QueuedMessageCount:       raw.QueuedMessageCount,
		PendingRequestCount:      raw.PendingRequestCount,
	}, nil
}

// Supports asks the native runtime whether one feature bit is implemented.
func (r *Runtime) Supports(feature AppFeature) bool {
	if r == nil || r.app == nil || r.app.api == nil {
		return false
	}
	return r.app.api.AppSupports(uint64(feature)) != 0
}

// LastError returns the native runtime's structured last-error record.
func (r *Runtime) LastError() (RuntimeError, error) {
	if err := r.valid("Runtime.LastError"); err != nil {
		return RuntimeError{}, err
	}
	raw := cabi.Error{StructSize: cabi.SizeofError}
	status := r.app.api.AppGetError(r.app.runtime, &raw)
	if status != cabi.OK {
		return RuntimeError{}, r.appOpError("Runtime.LastError", status)
	}
	return RuntimeError{
		Status:    Status(raw.Status),
		Domain:    raw.Domain,
		Code:      raw.Code,
		Severity:  raw.Severity,
		Message:   decodeCStr(raw.Message),
		Operation: decodeCStr(raw.Operation),
		Detail:    raw.Detail,
	}, nil
}

// ClearError clears the native runtime's last error record.
func (r *Runtime) ClearError() error {
	if err := r.valid("Runtime.ClearError"); err != nil {
		return err
	}
	status := r.app.api.AppClearError(r.app.runtime)
	return r.appOpError("Runtime.ClearError", status)
}

// Context returns the borrowed wy_context pointer attached to the runtime.
func (r *Runtime) Context() unsafe.Pointer {
	if err := r.valid("Runtime.Context"); err != nil {
		return nil
	}
	return r.app.api.AppContext(r.app.runtime)
}

// RequestFrame asks the attached context for a frame opportunity.
func (r *Runtime) RequestFrame() {
	if r.valid("Runtime.RequestFrame") != nil {
		return
	}
	r.app.api.AppRequestFrame(r.app.runtime)
}

// Pump drains up to max queued tasks and max queued messages in one call pair.
// max <= 0 uses 64. Tasks run before messages, matching Window.Run.
func (r *Runtime) Pump(max int) (PumpResult, error) {
	if err := r.valid("Runtime.Pump"); err != nil {
		return PumpResult{}, err
	}
	if max <= 0 {
		max = 64
	}
	ran, err := r.Tasks().Pump(max)
	if err != nil {
		return PumpResult{TasksRan: ran}, err
	}
	delivered, err := r.Messages().Pump(max)
	result := PumpResult{TasksRan: ran, MessagesDelivered: delivered}
	if err != nil {
		return result, err
	}
	return result, nil
}

// appComponentSceneForContext maps a native scene context pointer back to the
// owning live window/app scene wrapper without creating a second scene model.
func (a *App) sceneForContext(ctx unsafe.Pointer) *sceneRef {
	if a == nil || ctx == nil {
		return nil
	}
	if ctx == a.ctx {
		return a.scene
	}
	for _, w := range a.windows {
		if w != nil && w.ctx == ctx && w.scene != nil && w.scene.alive.Load() {
			return w.scene
		}
	}
	return nil
}

// elementForContext builds a non-owning Element view over a native component
// handle in the given scene context. Used by runtime component/page builders.
func (a *App) elementForContext(ctx unsafe.Pointer, handle uint64) *Element {
	if a == nil || !a.alive() {
		return &Element{err: invalidHandleError("component parent")}
	}
	scene := a.sceneForContext(ctx)
	if scene == nil || handle == 0 {
		return &Element{app: a, ctx: ctx, handle: handle, err: invalidHandleError("component parent")}
	}
	return &Element{
		app:       a,
		scene:     scene,
		ctx:       ctx,
		handle:    handle,
		style:     NewStyle(),
		hasStyle:  true,
		textStyle: NewTextStyle(),
	}
}
