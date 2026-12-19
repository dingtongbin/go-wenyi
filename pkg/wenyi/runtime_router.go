// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Route is a stable route table handle.
type Route uint64

// Page is a runtime-owned page handle.
type Page uint64

// PageLoad is a page loader attempt token.
type PageLoad uint64

// PageCachePolicy selects whether a route's page root is retained across
// deactivation.
type PageCachePolicy uint32

const (
	PageCacheNone   PageCachePolicy = PageCachePolicy(cabi.PageCacheNone)
	PageCacheRetain PageCachePolicy = PageCachePolicy(cabi.PageCacheRetain)
)

// RoutePresentation selects ordinary page or modal presentation.
type RoutePresentation uint32

const (
	RoutePage  RoutePresentation = RoutePresentation(cabi.RoutePage)
	RouteModal RoutePresentation = RoutePresentation(cabi.RouteModal)
)

// PageLoadState mirrors wy_app_page_load_state.
type PageLoadState uint32

const (
	PageLoadIdle     PageLoadState = PageLoadState(cabi.PageLoadIdle)
	PageLoadLoading  PageLoadState = PageLoadState(cabi.PageLoadLoading)
	PageLoadReady    PageLoadState = PageLoadState(cabi.PageLoadReady)
	PageLoadError    PageLoadState = PageLoadState(cabi.PageLoadError)
	PageLoadCanceled PageLoadState = PageLoadState(cabi.PageLoadCanceled)
)

// PageContext is passed to route page builders, lifecycle hooks, loaders and
// error boundaries. ParentElement is the page scene root parent.
type PageContext struct {
	Runtime      *Runtime
	App          *App
	Page         Page
	Route        Route
	Parent       uint64
	Params       []AppValue
	Window       AppWindow
	SceneContext unsafe.Pointer
}

// ParentElement returns a non-owning Element view over the page parent in the
// resolved page scene context.
func (c PageContext) ParentElement() *Element {
	if c.Runtime == nil || c.App == nil {
		return &Element{err: invalidHandleError("PageContext.ParentElement")}
	}
	return c.App.elementForContext(c.SceneContext, c.Parent)
}

// Param looks up one route/page parameter by key.
func (c PageContext) Param(key uint64) (Value, bool) {
	for _, param := range c.Params {
		if param.Key == key {
			return param.Value, true
		}
	}
	return Value{}, false
}

// RouteOps holds the coarse page lifecycle callbacks. Build runs on activation
// or cached rebuild, never per frame.
type RouteOps struct {
	Build    func(PageContext) (*Element, error)
	Enter    func(PageContext) error
	Leave    func(PageContext) error
	CanLeave func(PageContext) error
	Dispose  func(PageContext) error
}

// RouteDesc describes one route table entry.
type RouteDesc struct {
	ID           uint64
	Path         string
	Name         string
	Params       []FieldSpec
	Ops          RouteOps
	CachePolicy  PageCachePolicy
	Presentation RoutePresentation
}

// RouteEntry is one restored navigation-stack entry.
type RouteEntry struct {
	Route  Route
	Params []AppValue
}

// PageLoader configures async page loading for a route. Start returns nil to
// accept an async load and later CompleteLoad; Cancel runs on leave/retry/
// close; Complete observes terminal status and a borrowed value copy.
type PageLoader struct {
	Start    func(ctx PageContext, load PageLoad) error
	Cancel   func(ctx PageContext, load PageLoad)
	Complete func(ctx PageContext, load PageLoad, status Status, value *Value)
}

// PageFallbackFunc builds a fallback root for a failed page build.
type PageFallbackFunc func(ctx PageContext, status Status, message string) (*Element, error)

// PageLoadInfo is a snapshot of a page's loader state.
type PageLoadInfo struct {
	State    PageLoadState
	Load     PageLoad
	Attempts uint32
	Status   Status
	Value    *Value
}

// PageViewState is a snapshot of a page's captured focus/scroll view state.
type PageViewState struct {
	Captured       bool
	HasFocus       bool
	ScrollCount    uint32
	FocusComponent uint64
	FocusKey       uint64
}

// PageScrollState is one captured scrollable entry.
type PageScrollState struct {
	Resolved  bool
	Component uint64
	Offset    float64
	MaxOffset float64
	Key       uint64
	Name      string
}

// RouterAPI is a navigator over the app-level stack (window 0) or one runtime
// window's independent stack. Route registration is shared across all views.
type RouterAPI struct {
	rt     *Runtime
	window AppWindow
}

// PagesAPI is the Go facade over route loaders, page queries, retries, error
// boundaries and view-state capture/restore.
type PagesAPI struct {
	rt *Runtime

	mu         sync.Mutex
	opsCB      map[Route]uintptr
	loaderCB   map[Route]uintptr
	fallbackCB map[Route]uintptr
}

func newPagesAPI(rt *Runtime) *PagesAPI {
	return &PagesAPI{
		rt:         rt,
		opsCB:      make(map[Route]uintptr),
		loaderCB:   make(map[Route]uintptr),
		fallbackCB: make(map[Route]uintptr),
	}
}

func pageOpsCB(ops RouteOps) (cabi.AppPageOps, *pageOpsEntry) {
	raw := cabi.AppPageOps{StructSize: cabi.SizeofAppPageOps}
	entry := &pageOpsEntry{
		build:    ops.Build,
		enter:    ops.Enter,
		leave:    ops.Leave,
		canLeave: ops.CanLeave,
		dispose:  ops.Dispose,
	}
	if ops.Build != nil {
		raw.Build = pageBuildCB
	}
	if ops.Enter != nil {
		raw.Enter = pageEnterCB
	}
	if ops.Leave != nil {
		raw.Leave = pageLeaveCB
	}
	if ops.CanLeave != nil {
		raw.CanLeave = pageCanLeaveCB
	}
	if ops.Dispose != nil {
		raw.Dispose = pageDisposeCB
	}
	return raw, entry
}

// Register registers one route and its page lifecycle operations.
func (r *RouterAPI) Register(desc RouteDesc) (Route, error) {
	if r == nil || r.rt == nil {
		return 0, runtimeInvalidError("Router.Register")
	}
	if err := r.rt.valid("Router.Register"); err != nil {
		return 0, err
	}
	if desc.Ops.Build == nil {
		return 0, &Error{Op: "Router.Register", Status: StatusInvalidArgument, Message: "route build callback is nil"}
	}
	pathStr, keepPath := cStr(desc.Path)
	nameStr, keepName := cStr(desc.Name)
	params, keepParams := encodeFieldSpecs(desc.Params)
	if r.rt.pagesAPI == nil {
		return 0, runtimeInvalidError("Router.Register")
	}
	rawOps, opsEntry := pageOpsCB(desc.Ops)
	opsEntry.rt = r.rt
	cbID := r.rt.addCallback(opsEntry)
	rawOps.User = cbID
	raw := cabi.AppRouteDesc{
		StructSize:   cabi.SizeofAppRouteDesc,
		ID:           desc.ID,
		Path:         pathStr,
		Name:         nameStr,
		Params:       fieldDescPtr(params),
		ParamCount:   uint32(len(params)),
		Ops:          &rawOps,
		CachePolicy:  uint32(desc.CachePolicy),
		Presentation: uint32(desc.Presentation),
	}
	var out uint64
	status := r.rt.app.api.AppRouteRegister(r.rt.app.runtime, &raw, &out)
	runtime.KeepAlive(rawOps)
	runtime.KeepAlive(keepPath)
	runtime.KeepAlive(keepName)
	runtime.KeepAlive(keepParams)
	runtime.KeepAlive(params)
	if status != cabi.OK {
		r.rt.removeCallback(cbID)
		return 0, r.rt.appOpError("Router.Register", status)
	}
	route := Route(out)
	r.rt.pagesAPI.mu.Lock()
	r.rt.pagesAPI.opsCB[route] = cbID
	r.rt.pagesAPI.mu.Unlock()
	return route, nil
}

// Unregister removes one route that has no live pages, releasing its callbacks.
func (r *RouterAPI) Unregister(route Route) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Unregister")
	}
	if err := r.rt.valid("Router.Unregister"); err != nil {
		return err
	}
	status := r.rt.app.api.AppRouteUnregister(r.rt.app.runtime, uint64(route))
	if status != cabi.OK {
		return r.rt.appOpError("Router.Unregister", status)
	}
	pages := r.rt.pagesAPI
	pages.mu.Lock()
	var ids []uintptr
	for _, m := range []map[Route]uintptr{pages.opsCB, pages.loaderCB, pages.fallbackCB} {
		if id := m[route]; id != 0 {
			ids = append(ids, id)
			delete(m, route)
		}
	}
	pages.mu.Unlock()
	for _, id := range ids {
		r.rt.removeCallback(id)
	}
	return nil
}

func encodeParams(params []AppValue) encodedValues {
	return encodeAppValues(params)
}

// Navigate pushes a route onto this navigator's stack.
func (r *RouterAPI) Navigate(route Route, params ...AppValue) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Navigate")
	}
	if err := r.rt.valid("Router.Navigate"); err != nil {
		return err
	}
	enc := encodeParams(params)
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterNavigate(r.rt.app.runtime, uint64(route), enc.ptr(), uint32(len(enc.raw)))
	} else {
		status = r.rt.app.api.AppWindowRouterNavigate(r.rt.app.runtime, uint64(r.window), uint64(route), enc.ptr(), uint32(len(enc.raw)))
	}
	runtime.KeepAlive(enc)
	return r.rt.appOpError("Router.Navigate", status)
}

// NavigatePath resolves the route table by path pattern and navigates.
func (r *RouterAPI) NavigatePath(path string, params ...AppValue) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.NavigatePath")
	}
	if err := r.rt.valid("Router.NavigatePath"); err != nil {
		return err
	}
	enc := encodeParams(params)
	pathStr, keepPath := cStr(path)
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterNavigatePath(r.rt.app.runtime, pathStr, enc.ptr(), uint32(len(enc.raw)))
	} else {
		status = r.rt.app.api.AppWindowRouterNavigatePath(r.rt.app.runtime, uint64(r.window), pathStr, enc.ptr(), uint32(len(enc.raw)))
	}
	runtime.KeepAlive(enc)
	runtime.KeepAlive(keepPath)
	return r.rt.appOpError("Router.NavigatePath", status)
}

// Replace replaces the active stack entry with route.
func (r *RouterAPI) Replace(route Route, params ...AppValue) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Replace")
	}
	if err := r.rt.valid("Router.Replace"); err != nil {
		return err
	}
	enc := encodeParams(params)
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterReplace(r.rt.app.runtime, uint64(route), enc.ptr(), uint32(len(enc.raw)))
	} else {
		status = r.rt.app.api.AppWindowRouterReplace(r.rt.app.runtime, uint64(r.window), uint64(route), enc.ptr(), uint32(len(enc.raw)))
	}
	runtime.KeepAlive(enc)
	return r.rt.appOpError("Router.Replace", status)
}

// PushModal pushes a route registered with RouteModal presentation.
func (r *RouterAPI) PushModal(route Route, params ...AppValue) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.PushModal")
	}
	if err := r.rt.valid("Router.PushModal"); err != nil {
		return err
	}
	enc := encodeParams(params)
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterPushModal(r.rt.app.runtime, uint64(route), enc.ptr(), uint32(len(enc.raw)))
	} else {
		status = r.rt.app.api.AppWindowRouterPushModal(r.rt.app.runtime, uint64(r.window), uint64(route), enc.ptr(), uint32(len(enc.raw)))
	}
	runtime.KeepAlive(enc)
	return r.rt.appOpError("Router.PushModal", status)
}

// PopModal pops the top modal page.
func (r *RouterAPI) PopModal() error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.PopModal")
	}
	if err := r.rt.valid("Router.PopModal"); err != nil {
		return err
	}
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterPopModal(r.rt.app.runtime)
	} else {
		status = r.rt.app.api.AppWindowRouterPopModal(r.rt.app.runtime, uint64(r.window))
	}
	return r.rt.appOpError("Router.PopModal", status)
}

// Back moves the stack back one entry (running guards and lifecycle hooks).
func (r *RouterAPI) Back() error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Back")
	}
	if err := r.rt.valid("Router.Back"); err != nil {
		return err
	}
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterBack(r.rt.app.runtime)
	} else {
		status = r.rt.app.api.AppWindowRouterBack(r.rt.app.runtime, uint64(r.window))
	}
	return r.rt.appOpError("Router.Back", status)
}

// Forward moves the stack forward one entry.
func (r *RouterAPI) Forward() error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Forward")
	}
	if err := r.rt.valid("Router.Forward"); err != nil {
		return err
	}
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterForward(r.rt.app.runtime)
	} else {
		status = r.rt.app.api.AppWindowRouterForward(r.rt.app.runtime, uint64(r.window))
	}
	return r.rt.appOpError("Router.Forward", status)
}

// Current returns the active page and route handles.
func (r *RouterAPI) Current() (Page, Route, error) {
	if r == nil || r.rt == nil {
		return 0, 0, runtimeInvalidError("Router.Current")
	}
	if err := r.rt.valid("Router.Current"); err != nil {
		return 0, 0, err
	}
	var page, route uint64
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterCurrent(r.rt.app.runtime, &page, &route)
	} else {
		status = r.rt.app.api.AppWindowRouterCurrent(r.rt.app.runtime, uint64(r.window), &page, &route)
	}
	if status != cabi.OK {
		return 0, 0, r.rt.appOpError("Router.Current", status)
	}
	return Page(page), Route(route), nil
}

// StackSize returns the number of entries in this navigator's stack.
func (r *RouterAPI) StackSize() (int, error) {
	if r == nil || r.rt == nil {
		return 0, runtimeInvalidError("Router.StackSize")
	}
	if err := r.rt.valid("Router.StackSize"); err != nil {
		return 0, err
	}
	var size uint32
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterStackSize(r.rt.app.runtime, &size)
	} else {
		status = r.rt.app.api.AppWindowRouterStackSize(r.rt.app.runtime, uint64(r.window), &size)
	}
	if status != cabi.OK {
		return 0, r.rt.appOpError("Router.StackSize", status)
	}
	return int(size), nil
}

// StackAt returns one page/route pair by stack index.
func (r *RouterAPI) StackAt(index uint32) (Page, Route, error) {
	if r == nil || r.rt == nil {
		return 0, 0, runtimeInvalidError("Router.StackAt")
	}
	if err := r.rt.valid("Router.StackAt"); err != nil {
		return 0, 0, err
	}
	var page, route uint64
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterStackAt(r.rt.app.runtime, index, &page, &route)
	} else {
		status = r.rt.app.api.AppWindowRouterStackAt(r.rt.app.runtime, uint64(r.window), index, &page, &route)
	}
	if status != cabi.OK {
		return 0, 0, r.rt.appOpError("Router.StackAt", status)
	}
	return Page(page), Route(route), nil
}

// Restore replaces this navigator's stack with explicit entries and an active
// index. Only the active entry builds eagerly; inactive entries build on demand.
func (r *RouterAPI) Restore(entries []RouteEntry, activeIndex uint32) error {
	if r == nil || r.rt == nil {
		return runtimeInvalidError("Router.Restore")
	}
	if err := r.rt.valid("Router.Restore"); err != nil {
		return err
	}
	var raw []cabi.AppRouteEntry
	var encoded []encodedValues
	if len(entries) != 0 {
		raw = make([]cabi.AppRouteEntry, len(entries))
		encoded = make([]encodedValues, len(entries))
		for i, entry := range entries {
			encoded[i] = encodeAppValues(entry.Params)
			raw[i] = cabi.AppRouteEntry{
				StructSize: cabi.SizeofAppRouteEntry,
				Route:      uint64(entry.Route),
				Params:     encoded[i].ptr(),
				ParamCount: uint32(len(encoded[i].raw)),
			}
		}
	}
	var ptr *cabi.AppRouteEntry
	if len(raw) != 0 {
		ptr = &raw[0]
	}
	var status int32
	if r.window == 0 {
		status = r.rt.app.api.AppRouterRestore(r.rt.app.runtime, ptr, uint32(len(raw)), activeIndex)
	} else {
		status = r.rt.app.api.AppWindowRouterRestore(r.rt.app.runtime, uint64(r.window), ptr, uint32(len(raw)), activeIndex)
	}
	runtime.KeepAlive(encoded)
	runtime.KeepAlive(raw)
	return r.rt.appOpError("Router.Restore", status)
}

// ForWindow returns a navigator bound to another runtime window.
func (r *RouterAPI) ForWindow(window AppWindow) *RouterAPI {
	if r == nil {
		return nil
	}
	return &RouterAPI{rt: r.rt, window: window}
}

// SetLoader configures async loading for a route with no live pages.
func (p *PagesAPI) SetLoader(route Route, loader PageLoader) error {
	if p == nil {
		return runtimeInvalidError("Pages.SetLoader")
	}
	if err := p.rt.valid("Pages.SetLoader"); err != nil {
		return err
	}
	if loader.Start == nil {
		return &Error{Op: "Pages.SetLoader", Status: StatusInvalidArgument, Message: "page loader start callback is nil"}
	}
	entry := &pageLoaderEntry{rt: p.rt, start: loader.Start, cancel: loader.Cancel, complete: loader.Complete}
	cbID := p.rt.addCallback(entry)
	raw := cabi.AppPageLoaderDesc{
		StructSize: cabi.SizeofAppPageLoaderDesc,
		Start:      pageLoaderStartCB,
		User:       cbID,
	}
	if loader.Cancel != nil {
		raw.Cancel = pageLoaderCancelCB
	}
	if loader.Complete != nil {
		raw.Complete = pageLoaderCompleteCB
	}
	status := p.rt.app.api.AppRouteSetLoader(p.rt.app.runtime, uint64(route), &raw)
	if status != cabi.OK {
		p.rt.removeCallback(cbID)
		return p.rt.appOpError("Pages.SetLoader", status)
	}
	p.mu.Lock()
	oldID := p.loaderCB[route]
	p.loaderCB[route] = cbID
	p.mu.Unlock()
	p.rt.removeCallback(oldID)
	return nil
}

// CompleteLoad completes one active page load attempt with status and an
// optional value. Stale or canceled handles are rejected by the runtime.
func (p *PagesAPI) CompleteLoad(load PageLoad, status Status, value *Value) error {
	if p == nil {
		return runtimeInvalidError("Pages.CompleteLoad")
	}
	if err := p.rt.valid("Pages.CompleteLoad"); err != nil {
		return err
	}
	var encoded encodedValue
	var ptr *cabi.Value
	if value != nil {
		encoded = encodeValue(*value)
		ptr = &encoded.raw
	}
	callStatus := p.rt.app.api.AppPageLoadComplete(p.rt.app.runtime, uint64(load), int32(status), ptr)
	runtime.KeepAlive(encoded)
	return p.rt.appOpError("Pages.CompleteLoad", callStatus)
}

// RetryLoad cancels any active load and starts a fresh generation.
func (p *PagesAPI) RetryLoad(page Page) (PageLoad, error) {
	if p == nil {
		return 0, runtimeInvalidError("Pages.RetryLoad")
	}
	if err := p.rt.valid("Pages.RetryLoad"); err != nil {
		return 0, err
	}
	var out uint64
	status := p.rt.app.api.AppPageLoadRetry(p.rt.app.runtime, uint64(page), &out)
	if status != cabi.OK {
		return 0, p.rt.appOpError("Pages.RetryLoad", status)
	}
	return PageLoad(out), nil
}

// LoadState snapshots a page's loader state and terminal value.
func (p *PagesAPI) LoadState(page Page) (PageLoadInfo, error) {
	if p == nil {
		return PageLoadInfo{}, runtimeInvalidError("Pages.LoadState")
	}
	if err := p.rt.valid("Pages.LoadState"); err != nil {
		return PageLoadInfo{}, err
	}
	raw := cabi.AppPageLoadInfo{StructSize: cabi.SizeofAppPageLoadInfo}
	status := p.rt.app.api.AppPageGetLoadState(p.rt.app.runtime, uint64(page), &raw)
	if status != cabi.OK {
		return PageLoadInfo{}, p.rt.appOpError("Pages.LoadState", status)
	}
	info := PageLoadInfo{
		State:    PageLoadState(raw.State),
		Load:     PageLoad(raw.Load),
		Attempts: raw.Attempts,
		Status:   Status(raw.Status),
	}
	if raw.Value.Kind != cabi.ValueNone {
		v := decodeOwnedCValue(p.rt.app.api, &raw.Value)
		info.Value = &v
	}
	return info, nil
}

// SetErrorBoundary configures a page build error boundary and fallback tree.
func (p *PagesAPI) SetErrorBoundary(route Route, maxRetries uint32, fallback PageFallbackFunc) error {
	if p == nil {
		return runtimeInvalidError("Pages.SetErrorBoundary")
	}
	if err := p.rt.valid("Pages.SetErrorBoundary"); err != nil {
		return err
	}
	if fallback == nil {
		return &Error{Op: "Pages.SetErrorBoundary", Status: StatusInvalidArgument, Message: "page fallback callback is nil"}
	}
	cbID := p.rt.addCallback(&pageFallbackEntry{rt: p.rt, fn: fallback})
	raw := cabi.AppPageErrorBoundaryDesc{
		StructSize: cabi.SizeofAppPageErrorBoundaryDesc,
		Fallback:   pageFallbackCB,
		User:       cbID,
		MaxRetries: maxRetries,
	}
	status := p.rt.app.api.AppRouteSetErrorBoundary(p.rt.app.runtime, uint64(route), &raw)
	if status != cabi.OK {
		p.rt.removeCallback(cbID)
		return p.rt.appOpError("Pages.SetErrorBoundary", status)
	}
	p.mu.Lock()
	oldID := p.fallbackCB[route]
	p.fallbackCB[route] = cbID
	p.mu.Unlock()
	p.rt.removeCallback(oldID)
	return nil
}

// RetryPage re-attempts the original failed page build.
func (p *PagesAPI) RetryPage(page Page) error {
	if p == nil {
		return runtimeInvalidError("Pages.RetryPage")
	}
	if err := p.rt.valid("Pages.RetryPage"); err != nil {
		return err
	}
	status := p.rt.app.api.AppPageRetry(p.rt.app.runtime, uint64(page))
	return p.rt.appOpError("Pages.RetryPage", status)
}

// BoundaryInfo snapshots page error-boundary state.
func (p *PagesAPI) BoundaryInfo(page Page) (BoundaryInfo, error) {
	if p == nil {
		return BoundaryInfo{}, runtimeInvalidError("Pages.BoundaryInfo")
	}
	if err := p.rt.valid("Pages.BoundaryInfo"); err != nil {
		return BoundaryInfo{}, err
	}
	raw := cabi.AppBoundaryInfo{StructSize: cabi.SizeofAppBoundaryInfo}
	status := p.rt.app.api.AppPageGetBoundaryInfo(p.rt.app.runtime, uint64(page), &raw)
	if status != cabi.OK {
		return BoundaryInfo{}, p.rt.appOpError("Pages.BoundaryInfo", status)
	}
	return boundaryInfoFromC(raw), nil
}

// CaptureViewState explicitly captures the page's focus and scroll state.
func (p *PagesAPI) CaptureViewState(page Page) error {
	if p == nil {
		return runtimeInvalidError("Pages.CaptureViewState")
	}
	if err := p.rt.valid("Pages.CaptureViewState"); err != nil {
		return err
	}
	status := p.rt.app.api.AppPageCaptureViewState(p.rt.app.runtime, uint64(page))
	return p.rt.appOpError("Pages.CaptureViewState", status)
}

// RestoreViewState explicitly restores the page's captured view state.
func (p *PagesAPI) RestoreViewState(page Page) error {
	if p == nil {
		return runtimeInvalidError("Pages.RestoreViewState")
	}
	if err := p.rt.valid("Pages.RestoreViewState"); err != nil {
		return err
	}
	status := p.rt.app.api.AppPageRestoreViewState(p.rt.app.runtime, uint64(page))
	return p.rt.appOpError("Pages.RestoreViewState", status)
}

// ViewState snapshots captured page focus/scroll metadata.
func (p *PagesAPI) ViewState(page Page) (PageViewState, error) {
	if p == nil {
		return PageViewState{}, runtimeInvalidError("Pages.ViewState")
	}
	if err := p.rt.valid("Pages.ViewState"); err != nil {
		return PageViewState{}, err
	}
	raw := cabi.AppPageViewState{StructSize: cabi.SizeofAppPageViewState}
	status := p.rt.app.api.AppPageGetViewState(p.rt.app.runtime, uint64(page), &raw)
	if status != cabi.OK {
		return PageViewState{}, p.rt.appOpError("Pages.ViewState", status)
	}
	return PageViewState{
		Captured:       raw.Captured != 0,
		HasFocus:       raw.HasFocus != 0,
		ScrollCount:    raw.ScrollCount,
		FocusComponent: raw.FocusComponent,
		FocusKey:       raw.FocusKey,
	}, nil
}

// ScrollState returns one captured scrollable state entry.
func (p *PagesAPI) ScrollState(page Page, index uint32) (PageScrollState, error) {
	if p == nil {
		return PageScrollState{}, runtimeInvalidError("Pages.ScrollState")
	}
	if err := p.rt.valid("Pages.ScrollState"); err != nil {
		return PageScrollState{}, err
	}
	raw := cabi.AppPageScrollState{StructSize: cabi.SizeofAppPageScrollState}
	status := p.rt.app.api.AppPageGetScrollState(p.rt.app.runtime, uint64(page), index, &raw)
	if status != cabi.OK {
		return PageScrollState{}, p.rt.appOpError("Pages.ScrollState", status)
	}
	return PageScrollState{
		Resolved:  raw.Resolved != 0,
		Component: raw.Component,
		Offset:    raw.Offset,
		MaxOffset: raw.MaxOffset,
		Key:       raw.Key,
		Name:      decodeCStr(raw.Name),
	}, nil
}

// GetRoot returns the native root handle of a live page.
func (p *PagesAPI) GetRoot(page Page) (uint64, error) {
	if p == nil {
		return 0, runtimeInvalidError("Pages.GetRoot")
	}
	if err := p.rt.valid("Pages.GetRoot"); err != nil {
		return 0, err
	}
	var out uint64
	status := p.rt.app.api.AppPageGetRoot(p.rt.app.runtime, uint64(page), &out)
	if status != cabi.OK {
		return 0, p.rt.appOpError("Pages.GetRoot", status)
	}
	return out, nil
}

// GetRoute returns the route handle associated with a page.
func (p *PagesAPI) GetRoute(page Page) (Route, error) {
	if p == nil {
		return 0, runtimeInvalidError("Pages.GetRoute")
	}
	if err := p.rt.valid("Pages.GetRoute"); err != nil {
		return 0, err
	}
	var out uint64
	status := p.rt.app.api.AppPageGetRoute(p.rt.app.runtime, uint64(page), &out)
	if status != cabi.OK {
		return 0, p.rt.appOpError("Pages.GetRoute", status)
	}
	return Route(out), nil
}

// GetParam reads one page parameter by key.
func (p *PagesAPI) GetParam(page Page, key uint64) (Value, error) {
	if p == nil {
		return Value{}, runtimeInvalidError("Pages.GetParam")
	}
	if err := p.rt.valid("Pages.GetParam"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := p.rt.app.api.AppPageGetParam(p.rt.app.runtime, uint64(page), key, &raw)
	if status != cabi.OK {
		return Value{}, p.rt.appOpError("Pages.GetParam", status)
	}
	return decodeOwnedCValue(p.rt.app.api, &raw), nil
}

// GetWindow returns the runtime window owning a page (0 for app-level).
func (p *PagesAPI) GetWindow(page Page) (AppWindow, error) {
	if p == nil {
		return 0, runtimeInvalidError("Pages.GetWindow")
	}
	if err := p.rt.valid("Pages.GetWindow"); err != nil {
		return 0, err
	}
	var out uint64
	status := p.rt.app.api.AppPageGetWindow(p.rt.app.runtime, uint64(page), &out)
	if status != cabi.OK {
		return 0, p.rt.appOpError("Pages.GetWindow", status)
	}
	return AppWindow(out), nil
}
