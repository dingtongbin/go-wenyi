// SPDX-License-Identifier: Apache-2.0

package cabi

import "unsafe"

// AppRuntimeAPI holds purego bindings for the additive wenyi_app.h tier plus
// the value release helper from wenyi_components.h. It is embedded in API so
// callers use api.AppSupports, api.StoreSet, and so on.
type AppRuntimeAPI struct {
	// App metadata, error and lifecycle helpers. Create/destroy/pump entry
	// points live on API because the base binding already used them.
	AppSupports     func(featureBit uint64) int32
	AppConfigInit   func(config *AppConfig)
	AppContext      func(app unsafe.Pointer) unsafe.Pointer
	AppStore        func(app unsafe.Pointer) unsafe.Pointer
	AppGetInfo      func(app unsafe.Pointer, out *AppInfo) int32
	AppGetError     func(app unsafe.Pointer, out *Error) int32
	AppClearError   func(app unsafe.Pointer) int32
	AppRequestFrame func(app unsafe.Pointer)

	// Owner-thread tasks, timers and clock.
	AppPostTask          func(app unsafe.Pointer, callback uintptr, user uintptr, outTask *uint64) int32
	AppPostTaskForWindow func(app unsafe.Pointer, window uint64, callback uintptr, user uintptr, outTask *uint64) int32
	AppCancelTask        func(app unsafe.Pointer, task uint64) int32
	AppNowNS             func(app unsafe.Pointer) uint64
	AppSetClock          func(app unsafe.Pointer, now uintptr, user uintptr) int32
	AppPostTaskAfter     func(app unsafe.Pointer, window uint64, delayNS uint64, callback uintptr, user uintptr, outTask *uint64) int32
	AppPostTaskForPage   func(app unsafe.Pointer, page uint64, delayNS uint64, callback uintptr, user uintptr, outTask *uint64) int32

	// Runtime window registry.
	AppWindowRegister     func(app unsafe.Pointer, desc *AppWindowDesc, outWindow *uint64) int32
	AppWindowUnregister   func(app unsafe.Pointer, window uint64) int32
	AppWindowGetInfo      func(app unsafe.Pointer, window uint64, out *AppWindowInfo) int32
	AppWindowCount        func(app unsafe.Pointer, outCount *uint32) int32
	AppWindowAt           func(app unsafe.Pointer, index uint32, outWindow *uint64) int32
	AppWindowSetNative    func(app unsafe.Pointer, window uint64, native unsafe.Pointer) int32
	AppWindowSetParent    func(app unsafe.Pointer, window uint64, parent uint64, modal uint32) int32
	AppWindowRequestFocus func(app unsafe.Pointer, window uint64) int32
	AppWindowRequestClose func(app unsafe.Pointer, window uint64) int32
	AppWindowCancelClose  func(app unsafe.Pointer, window uint64) int32
	AppWindowSyncNative   func(app unsafe.Pointer, window uint64) int32

	// Typed in-process message bus and request/reply.
	AppMessageSend              func(app unsafe.Pointer, sender uint64, target uint64, message uint64, payload *Value) int32
	AppMessageBroadcast         func(app unsafe.Pointer, sender uint64, message uint64, payload *Value) int32
	AppMessageSubscribe         func(app unsafe.Pointer, desc *AppMessageSubscriptionDesc, outSub *uint64) int32
	AppMessageUnsubscribe       func(app unsafe.Pointer, subscription uint64) int32
	AppMessageRequest           func(app unsafe.Pointer, desc *AppMessageRequestDesc, outRequest *uint64) int32
	AppMessageReply             func(app unsafe.Pointer, request uint64, status int32, payload *Value) int32
	AppMessageCancelRequest     func(app unsafe.Pointer, request uint64) int32
	AppMessageSubscribeRequests func(app unsafe.Pointer, desc *AppMessageRequestSubscriptionDesc, outSub *uint64) int32

	// AppStore slices, transactions, selectors, subscriptions and bindings.
	StoreSliceCreate         func(store unsafe.Pointer, desc *StoreSliceDesc, outSlice *uint64) int32
	StoreSliceDestroy        func(store unsafe.Pointer, slice uint64) int32
	StoreSet                 func(store unsafe.Pointer, slice uint64, key uint64, value *Value) int32
	StoreRemove              func(store unsafe.Pointer, slice uint64, key uint64) int32
	StoreGet                 func(store unsafe.Pointer, slice uint64, key uint64, out *Value) int32
	StoreContains            func(store unsafe.Pointer, slice uint64, key uint64, outContains *uint8) int32
	StoreTransactionBegin    func(store unsafe.Pointer, outTransaction *uint64) int32
	StoreTransactionCommit   func(store unsafe.Pointer, transaction uint64) int32
	StoreTransactionRollback func(store unsafe.Pointer, transaction uint64) int32
	StoreSubscribe           func(store unsafe.Pointer, slice uint64, key uint64, callback uintptr, user uintptr, outSub *uint64) int32
	StoreUnsubscribe         func(store unsafe.Pointer, subscription uint64) int32
	SelectorCreate           func(store unsafe.Pointer, desc *SelectorDesc, outSelector *uint64) int32
	SelectorDestroy          func(store unsafe.Pointer, selector uint64) int32
	SelectorGet              func(store unsafe.Pointer, selector uint64, out *Value) int32
	SelectorSubscribe        func(store unsafe.Pointer, selector uint64, callback uintptr, user uintptr, outSub *uint64) int32
	SelectorUnsubscribe      func(store unsafe.Pointer, subscription uint64) int32
	StoreBind                func(store unsafe.Pointer, desc *StoreBindingDesc, outBinding *uint64) int32
	StoreUnbind              func(store unsafe.Pointer, binding uint64) int32

	// Application component definitions, instances, effects and keyed children.
	AppComponentDefRegister       func(app unsafe.Pointer, desc *AppComponentDefDesc, outDef *uint64) int32
	AppComponentDefUnregister     func(app unsafe.Pointer, definition uint64) int32
	AppComponentCreate            func(app unsafe.Pointer, desc *AppComponentInstanceDesc, outInstance *uint64) int32
	AppComponentDestroy           func(app unsafe.Pointer, instance uint64) int32
	AppComponentSetProps          func(app unsafe.Pointer, instance uint64, props *AppValue, propCount uint32) int32
	AppComponentGetProp           func(app unsafe.Pointer, instance uint64, key uint64, out *Value) int32
	AppComponentGetProps          func(app unsafe.Pointer, instance uint64, out *AppValue, capacity uint32, outCount *uint32) int32
	AppComponentSetKey            func(app unsafe.Pointer, instance uint64, key uint64) int32
	AppComponentFind              func(app unsafe.Pointer, parent uint64, key uint64, outInstance *uint64) int32
	AppComponentGetState          func(app unsafe.Pointer, instance uint64, key uint64, out *Value) int32
	AppComponentSetState          func(app unsafe.Pointer, instance uint64, key uint64, value *Value) int32
	AppComponentRequestRebuild    func(app unsafe.Pointer, instance uint64) int32
	AppComponentGetRoot           func(app unsafe.Pointer, instance uint64, outRoot *uint64) int32
	AppComponentSlotAttach        func(app unsafe.Pointer, instance uint64, slotKey uint64, nativeComponent uint64) int32
	AppComponentSlotGet           func(app unsafe.Pointer, instance uint64, slotKey uint64, outNative *uint64) int32
	AppComponentSlotDetach        func(app unsafe.Pointer, instance uint64, slotKey uint64) int32
	AppComponentEffectAdd         func(app unsafe.Pointer, instance uint64, desc *AppEffectDesc, outEffect *uint64) int32
	AppComponentEffectRemove      func(app unsafe.Pointer, instance uint64, effect uint64) int32
	AppComponentRunEffects        func(app unsafe.Pointer, instance uint64, outRan *uint32) int32
	AppComponentSetErrorHandler   func(app unsafe.Pointer, instance uint64, callback uintptr, user uintptr) int32
	AppComponentGetError          func(app unsafe.Pointer, instance uint64, out *Error) int32
	AppComponentSetErrorBoundary  func(app unsafe.Pointer, instance uint64, desc *AppComponentErrorBoundaryDesc) int32
	AppComponentRetry             func(app unsafe.Pointer, instance uint64) int32
	AppComponentGetBoundaryInfo   func(app unsafe.Pointer, instance uint64, out *AppBoundaryInfo) int32
	AppComponentDefRequireContext func(app unsafe.Pointer, definition uint64, context *StoreFieldDesc, count uint32) int32
	AppComponentSetContext        func(app unsafe.Pointer, instance uint64, key uint64, value *Value) int32
	AppComponentGetContext        func(app unsafe.Pointer, instance uint64, key uint64, out *Value) int32
	AppComponentReconcileChildren func(app unsafe.Pointer, parent uint64, children *AppComponentChildDesc, childCount uint32) int32

	// Routes, router stacks (app-level and per-window), pages, loaders, view state.
	AppRouteRegister            func(app unsafe.Pointer, desc *AppRouteDesc, outRoute *uint64) int32
	AppRouteUnregister          func(app unsafe.Pointer, route uint64) int32
	AppRouterNavigate           func(app unsafe.Pointer, route uint64, params *AppValue, paramCount uint32) int32
	AppRouterNavigatePath       func(app unsafe.Pointer, path Str, params *AppValue, paramCount uint32) int32
	AppRouterReplace            func(app unsafe.Pointer, route uint64, params *AppValue, paramCount uint32) int32
	AppRouterPushModal          func(app unsafe.Pointer, route uint64, params *AppValue, paramCount uint32) int32
	AppRouterPopModal           func(app unsafe.Pointer) int32
	AppRouterBack               func(app unsafe.Pointer) int32
	AppRouterForward            func(app unsafe.Pointer) int32
	AppRouterCurrent            func(app unsafe.Pointer, outPage *uint64, outRoute *uint64) int32
	AppRouterStackSize          func(app unsafe.Pointer, outSize *uint32) int32
	AppRouterStackAt            func(app unsafe.Pointer, index uint32, outPage *uint64, outRoute *uint64) int32
	AppWindowRouterNavigate     func(app unsafe.Pointer, window uint64, route uint64, params *AppValue, paramCount uint32) int32
	AppWindowRouterNavigatePath func(app unsafe.Pointer, window uint64, path Str, params *AppValue, paramCount uint32) int32
	AppWindowRouterReplace      func(app unsafe.Pointer, window uint64, route uint64, params *AppValue, paramCount uint32) int32
	AppWindowRouterPushModal    func(app unsafe.Pointer, window uint64, route uint64, params *AppValue, paramCount uint32) int32
	AppWindowRouterPopModal     func(app unsafe.Pointer, window uint64) int32
	AppWindowRouterBack         func(app unsafe.Pointer, window uint64) int32
	AppWindowRouterForward      func(app unsafe.Pointer, window uint64) int32
	AppWindowRouterCurrent      func(app unsafe.Pointer, window uint64, outPage *uint64, outRoute *uint64) int32
	AppWindowRouterStackSize    func(app unsafe.Pointer, window uint64, outSize *uint32) int32
	AppWindowRouterStackAt      func(app unsafe.Pointer, window uint64, index uint32, outPage *uint64, outRoute *uint64) int32
	AppRouterRestore            func(app unsafe.Pointer, entries *AppRouteEntry, count uint32, activeIndex uint32) int32
	AppWindowRouterRestore      func(app unsafe.Pointer, window uint64, entries *AppRouteEntry, count uint32, activeIndex uint32) int32
	AppPageGetRoot              func(app unsafe.Pointer, page uint64, outRoot *uint64) int32
	AppPageGetRoute             func(app unsafe.Pointer, page uint64, outRoute *uint64) int32
	AppPageGetParam             func(app unsafe.Pointer, page uint64, key uint64, out *Value) int32
	AppPageGetWindow            func(app unsafe.Pointer, page uint64, outWindow *uint64) int32
	AppRouteSetLoader           func(app unsafe.Pointer, route uint64, desc *AppPageLoaderDesc) int32
	AppPageLoadComplete         func(app unsafe.Pointer, load uint64, status int32, value *Value) int32
	AppPageLoadRetry            func(app unsafe.Pointer, page uint64, outLoad *uint64) int32
	AppPageGetLoadState         func(app unsafe.Pointer, page uint64, out *AppPageLoadInfo) int32
	AppRouteSetErrorBoundary    func(app unsafe.Pointer, route uint64, desc *AppPageErrorBoundaryDesc) int32
	AppPageRetry                func(app unsafe.Pointer, page uint64) int32
	AppPageGetBoundaryInfo      func(app unsafe.Pointer, page uint64, out *AppBoundaryInfo) int32
	AppPageCaptureViewState     func(app unsafe.Pointer, page uint64) int32
	AppPageRestoreViewState     func(app unsafe.Pointer, page uint64) int32
	AppPageGetViewState         func(app unsafe.Pointer, page uint64, out *AppPageViewState) int32
	AppPageGetScrollState       func(app unsafe.Pointer, page uint64, index uint32, out *AppPageScrollState) int32

	// Value ownership helper.
	ValueRelease func(value *Value) int32
}

// bindAppRuntime resolves every public wenyi_app.h symbol and wy_value_release.
func bindAppRuntime(api *API, bindFn func(name string, ptr any)) {
	bindFn("wy_app_supports", &api.AppSupports)
	bindFn("wy_app_config_init", &api.AppConfigInit)
	bindFn("wy_app_context", &api.AppContext)
	bindFn("wy_app_store", &api.AppStore)
	bindFn("wy_app_get_info", &api.AppGetInfo)
	bindFn("wy_app_get_error", &api.AppGetError)
	bindFn("wy_app_clear_error", &api.AppClearError)
	bindFn("wy_app_request_frame", &api.AppRequestFrame)

	bindFn("wy_app_post_task", &api.AppPostTask)
	bindFn("wy_app_post_task_for_window", &api.AppPostTaskForWindow)
	bindFn("wy_app_cancel_task", &api.AppCancelTask)
	bindFn("wy_app_now_ns", &api.AppNowNS)
	bindFn("wy_app_set_clock", &api.AppSetClock)
	bindFn("wy_app_post_task_after", &api.AppPostTaskAfter)
	bindFn("wy_app_post_task_for_page", &api.AppPostTaskForPage)

	bindFn("wy_app_window_register", &api.AppWindowRegister)
	bindFn("wy_app_window_unregister", &api.AppWindowUnregister)
	bindFn("wy_app_window_get_info", &api.AppWindowGetInfo)
	bindFn("wy_app_window_count", &api.AppWindowCount)
	bindFn("wy_app_window_at", &api.AppWindowAt)
	bindFn("wy_app_window_set_native", &api.AppWindowSetNative)
	bindFn("wy_app_window_set_parent", &api.AppWindowSetParent)
	bindFn("wy_app_window_request_focus", &api.AppWindowRequestFocus)
	bindFn("wy_app_window_request_close", &api.AppWindowRequestClose)
	bindFn("wy_app_window_cancel_close", &api.AppWindowCancelClose)
	bindFn("wy_app_window_sync_native", &api.AppWindowSyncNative)

	bindFn("wy_app_message_send", &api.AppMessageSend)
	bindFn("wy_app_message_broadcast", &api.AppMessageBroadcast)
	bindFn("wy_app_message_subscribe", &api.AppMessageSubscribe)
	bindFn("wy_app_message_unsubscribe", &api.AppMessageUnsubscribe)
	bindFn("wy_app_message_request", &api.AppMessageRequest)
	bindFn("wy_app_message_reply", &api.AppMessageReply)
	bindFn("wy_app_message_cancel_request", &api.AppMessageCancelRequest)
	bindFn("wy_app_message_subscribe_requests", &api.AppMessageSubscribeRequests)

	bindFn("wy_store_slice_create", &api.StoreSliceCreate)
	bindFn("wy_store_slice_destroy", &api.StoreSliceDestroy)
	bindFn("wy_store_set", &api.StoreSet)
	bindFn("wy_store_remove", &api.StoreRemove)
	bindFn("wy_store_get", &api.StoreGet)
	bindFn("wy_store_contains", &api.StoreContains)
	bindFn("wy_store_transaction_begin", &api.StoreTransactionBegin)
	bindFn("wy_store_transaction_commit", &api.StoreTransactionCommit)
	bindFn("wy_store_transaction_rollback", &api.StoreTransactionRollback)
	bindFn("wy_store_subscribe", &api.StoreSubscribe)
	bindFn("wy_store_unsubscribe", &api.StoreUnsubscribe)
	bindFn("wy_selector_create", &api.SelectorCreate)
	bindFn("wy_selector_destroy", &api.SelectorDestroy)
	bindFn("wy_selector_get", &api.SelectorGet)
	bindFn("wy_selector_subscribe", &api.SelectorSubscribe)
	bindFn("wy_selector_unsubscribe", &api.SelectorUnsubscribe)
	bindFn("wy_store_bind", &api.StoreBind)
	bindFn("wy_store_unbind", &api.StoreUnbind)

	bindFn("wy_app_component_def_register", &api.AppComponentDefRegister)
	bindFn("wy_app_component_def_unregister", &api.AppComponentDefUnregister)
	bindFn("wy_app_component_create", &api.AppComponentCreate)
	bindFn("wy_app_component_destroy", &api.AppComponentDestroy)
	bindFn("wy_app_component_set_props", &api.AppComponentSetProps)
	bindFn("wy_app_component_get_prop", &api.AppComponentGetProp)
	bindFn("wy_app_component_get_props", &api.AppComponentGetProps)
	bindFn("wy_app_component_set_key", &api.AppComponentSetKey)
	bindFn("wy_app_component_find", &api.AppComponentFind)
	bindFn("wy_app_component_get_state", &api.AppComponentGetState)
	bindFn("wy_app_component_set_state", &api.AppComponentSetState)
	bindFn("wy_app_component_request_rebuild", &api.AppComponentRequestRebuild)
	bindFn("wy_app_component_get_root", &api.AppComponentGetRoot)
	bindFn("wy_app_component_slot_attach", &api.AppComponentSlotAttach)
	bindFn("wy_app_component_slot_get", &api.AppComponentSlotGet)
	bindFn("wy_app_component_slot_detach", &api.AppComponentSlotDetach)
	bindFn("wy_app_component_effect_add", &api.AppComponentEffectAdd)
	bindFn("wy_app_component_effect_remove", &api.AppComponentEffectRemove)
	bindFn("wy_app_component_run_effects", &api.AppComponentRunEffects)
	bindFn("wy_app_component_set_error_handler", &api.AppComponentSetErrorHandler)
	bindFn("wy_app_component_get_error", &api.AppComponentGetError)
	bindFn("wy_app_component_set_error_boundary", &api.AppComponentSetErrorBoundary)
	bindFn("wy_app_component_retry", &api.AppComponentRetry)
	bindFn("wy_app_component_get_boundary_info", &api.AppComponentGetBoundaryInfo)
	bindFn("wy_app_component_def_require_context", &api.AppComponentDefRequireContext)
	bindFn("wy_app_component_set_context", &api.AppComponentSetContext)
	bindFn("wy_app_component_get_context", &api.AppComponentGetContext)
	bindFn("wy_app_component_reconcile_children", &api.AppComponentReconcileChildren)

	bindFn("wy_app_route_register", &api.AppRouteRegister)
	bindFn("wy_app_route_unregister", &api.AppRouteUnregister)
	bindFn("wy_app_router_navigate", &api.AppRouterNavigate)
	bindFn("wy_app_router_navigate_path", &api.AppRouterNavigatePath)
	bindFn("wy_app_router_replace", &api.AppRouterReplace)
	bindFn("wy_app_router_push_modal", &api.AppRouterPushModal)
	bindFn("wy_app_router_pop_modal", &api.AppRouterPopModal)
	bindFn("wy_app_router_back", &api.AppRouterBack)
	bindFn("wy_app_router_forward", &api.AppRouterForward)
	bindFn("wy_app_router_current", &api.AppRouterCurrent)
	bindFn("wy_app_router_stack_size", &api.AppRouterStackSize)
	bindFn("wy_app_router_stack_at", &api.AppRouterStackAt)
	bindFn("wy_app_window_router_navigate", &api.AppWindowRouterNavigate)
	bindFn("wy_app_window_router_navigate_path", &api.AppWindowRouterNavigatePath)
	bindFn("wy_app_window_router_replace", &api.AppWindowRouterReplace)
	bindFn("wy_app_window_router_push_modal", &api.AppWindowRouterPushModal)
	bindFn("wy_app_window_router_pop_modal", &api.AppWindowRouterPopModal)
	bindFn("wy_app_window_router_back", &api.AppWindowRouterBack)
	bindFn("wy_app_window_router_forward", &api.AppWindowRouterForward)
	bindFn("wy_app_window_router_current", &api.AppWindowRouterCurrent)
	bindFn("wy_app_window_router_stack_size", &api.AppWindowRouterStackSize)
	bindFn("wy_app_window_router_stack_at", &api.AppWindowRouterStackAt)
	bindFn("wy_app_router_restore", &api.AppRouterRestore)
	bindFn("wy_app_window_router_restore", &api.AppWindowRouterRestore)
	bindFn("wy_app_page_get_root", &api.AppPageGetRoot)
	bindFn("wy_app_page_get_route", &api.AppPageGetRoute)
	bindFn("wy_app_page_get_param", &api.AppPageGetParam)
	bindFn("wy_app_page_get_window", &api.AppPageGetWindow)
	bindFn("wy_app_route_set_loader", &api.AppRouteSetLoader)
	bindFn("wy_app_page_load_complete", &api.AppPageLoadComplete)
	bindFn("wy_app_page_load_retry", &api.AppPageLoadRetry)
	bindFn("wy_app_page_get_load_state", &api.AppPageGetLoadState)
	bindFn("wy_app_route_set_error_boundary", &api.AppRouteSetErrorBoundary)
	bindFn("wy_app_page_retry", &api.AppPageRetry)
	bindFn("wy_app_page_get_boundary_info", &api.AppPageGetBoundaryInfo)
	bindFn("wy_app_page_capture_view_state", &api.AppPageCaptureViewState)
	bindFn("wy_app_page_restore_view_state", &api.AppPageRestoreViewState)
	bindFn("wy_app_page_get_view_state", &api.AppPageGetViewState)
	bindFn("wy_app_page_get_scroll_state", &api.AppPageGetScrollState)

	bindFn("wy_value_release", &api.ValueRelease)
}
