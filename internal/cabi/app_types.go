// SPDX-License-Identifier: Apache-2.0

package cabi

import "unsafe"

// Application runtime constants from include/wenyi/wenyi_app.h.

// Store scopes (wy_store_scope).
const (
	StoreScopeApp       uint32 = 0
	StoreScopeWindow    uint32 = 1
	StoreScopePage      uint32 = 2
	StoreScopeComponent uint32 = 3
)

// Store field/slice flags.
const (
	StoreFieldReadOnly uint32 = 1 << 0
	StoreFieldRequired uint32 = 1 << 1
	StoreSliceReadOnly uint32 = 1 << 0
)

// Binding flags and sources.
const (
	BindingResetOnMissing uint32 = 1 << 0
	BindingSourceSlice    uint32 = 0
	BindingSourceSelector uint32 = 1
)

// Store subscription wildcard key (valid for subscription filters only).
const StoreKeyAny uint64 = ^uint64(0)

// Component update policies (wy_app_component_update_policy).
const (
	ComponentUpdateBindOnly uint32 = 0
	ComponentUpdateRebuild  uint32 = 1
	ComponentUpdateManual   uint32 = 2
)

// Effect phases (wy_app_effect_phase).
const (
	EffectPhaseRun     uint32 = 0
	EffectPhaseCleanup uint32 = 1
)

// Page cache policies (wy_app_page_cache_policy).
const (
	PageCacheNone   uint32 = 0
	PageCacheRetain uint32 = 1
)

// Route presentation modes (wy_app_route_presentation).
const (
	RoutePage  uint32 = 0
	RouteModal uint32 = 1
)

// Page load states (wy_app_page_load_state).
const (
	PageLoadIdle     uint32 = 0
	PageLoadLoading  uint32 = 1
	PageLoadReady    uint32 = 2
	PageLoadError    uint32 = 3
	PageLoadCanceled uint32 = 4
)

// Runtime window states (wy_app_window_state).
const (
	AppWindowStateOpen           uint32 = 0
	AppWindowStateCloseRequested uint32 = 1
)

// Message subscription wildcard; never a valid send ID.
const AppMessageAny uint64 = ^uint64(0)

// Application runtime feature bits (WY_APP_FEATURE_*).
const (
	AppFeatureStore                uint64 = 1 << 0
	AppFeatureTransactions         uint64 = 1 << 1
	AppFeatureSelectors            uint64 = 1 << 2
	AppFeatureBindings             uint64 = 1 << 3
	AppFeatureSubscriptions        uint64 = 1 << 4
	AppFeatureTasks                uint64 = 1 << 5
	AppFeatureComponents           uint64 = 1 << 6
	AppFeaturePages                uint64 = 1 << 7
	AppFeatureRouter               uint64 = 1 << 8
	AppFeatureWindows              uint64 = 1 << 9
	AppFeatureMessages             uint64 = 1 << 10
	AppFeatureWindowRouter         uint64 = 1 << 11
	AppFeatureContext              uint64 = 1 << 12
	AppFeatureKeyedChildren        uint64 = 1 << 13
	AppFeatureRouterRestore        uint64 = 1 << 14
	AppFeatureMessageRequests      uint64 = 1 << 15
	AppFeatureWindowTasks          uint64 = 1 << 16
	AppFeaturePageLoaders          uint64 = 1 << 17
	AppFeatureTimers               uint64 = 1 << 18
	AppFeaturePageScopes           uint64 = 1 << 19
	AppFeaturePageViewState        uint64 = 1 << 20
	AppFeatureErrorBoundaries      uint64 = 1 << 21
	AppFeatureSceneContextBuilders uint64 = 1 << 22
	AppFeatureNativeForwarding     uint64 = 1 << 23
	AppFeatureRuntimeHistory       uint64 = 1 << 24
)

// Value flags from wenyi_components.h.
const (
	ValueFlagReadOnly  uint32 = 1 << 0
	ValueFlagInherited uint32 = 1 << 1
	ValueFlagClamped   uint32 = 1 << 2
	ValueFlagOwned     uint32 = 1 << 3
	ValueFlagBorrowed  uint32 = 1 << 4
)

// ValueOpaqueMaxBytes is the maximum byte length of one opaque payload.
const ValueOpaqueMaxBytes uint64 = 16 * 1024 * 1024

// AppInfo mirrors wy_app_info.
type AppInfo struct {
	StructSize               uint32
	ABIMajor                 uint32
	ABIMinor                 uint32
	ABIRevision              uint32
	FeatureLevel             uint32
	Reserved                 uint32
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
	Reserved2                uint32
	PendingRequestCount      uint32
	Reserved3                uint32
}

// StoreFieldDesc mirrors wy_store_field_desc.
type StoreFieldDesc struct {
	StructSize uint32
	ValueKind  uint32
	Flags      uint32
	Reserved   uint32
	Key        uint64
	Name       Str
}

// StoreSliceDesc mirrors wy_store_slice_desc.
type StoreSliceDesc struct {
	StructSize uint32
	Scope      uint32
	Flags      uint32
	Reserved   uint32
	ID         uint64
	Owner      uint64
	Name       Str
	Fields     *StoreFieldDesc
	FieldCount uint32
	Reserved2  uint32
}

// SelectorDep mirrors wy_selector_dep.
type SelectorDep struct {
	StructSize uint32
	Reserved   uint32
	Slice      uint64
	Key        uint64
}

// SelectorDesc mirrors wy_selector_desc.
type SelectorDesc struct {
	StructSize      uint32
	Flags           uint32
	ID              uint64
	Name            Str
	Dependencies    *SelectorDep
	DependencyCount uint32
	Reserved        uint32
	Compute         uintptr
	User            uintptr
}

// StoreBindingDesc mirrors wy_store_binding_desc.
type StoreBindingDesc struct {
	StructSize uint32
	SourceKind uint32
	Flags      uint32
	Property   uint32
	Slice      uint64
	Key        uint64
	Selector   uint64
	Context    unsafe.Pointer
	Component  uint64
}

// AppValue mirrors wy_app_value.
type AppValue struct {
	Key   uint64
	Value Value
}

// AppSlotDef mirrors wy_app_slot_def.
type AppSlotDef struct {
	StructSize uint32
	Flags      uint32
	Key        uint64
	Name       Str
	Required   uint32
	Reserved   uint32
}

// AppComponentBuildContext mirrors wy_app_component_build_context.
type AppComponentBuildContext struct {
	StructSize   uint32
	Flags        uint32
	App          unsafe.Pointer
	Instance     uint64
	Parent       uint64
	SceneContext unsafe.Pointer
	Reserved2    uint32
	Reserved3    uint32
}

// AppComponentDefDesc mirrors wy_app_component_def_desc.
type AppComponentDefDesc struct {
	StructSize   uint32
	Flags        uint32
	ID           uint64
	Name         Str
	Props        *StoreFieldDesc
	PropCount    uint32
	Reserved     uint32
	State        *StoreFieldDesc
	StateCount   uint32
	Reserved2    uint32
	Slots        *AppSlotDef
	SlotCount    uint32
	Reserved3    uint32
	Build        uintptr
	User         uintptr
	UpdatePolicy uint32
	Reserved4    uint32
}

// AppComponentInstanceDesc mirrors wy_app_component_instance_desc.
type AppComponentInstanceDesc struct {
	StructSize     uint32
	Flags          uint32
	Definition     uint64
	Parent         uint64
	Key            uint64
	Owner          uint64
	Props          *AppValue
	PropCount      uint32
	Reserved       uint32
	ParentInstance uint64
	Reserved2      uint32
	Reserved3      uint32
	SceneContext   unsafe.Pointer
	Reserved4      uint64
}

// AppEffectDesc mirrors wy_app_effect_desc.
type AppEffectDesc struct {
	StructSize      uint32
	Flags           uint32
	Dependencies    *uint64
	DependencyCount uint32
	Reserved        uint32
	Callback        uintptr
	User            uintptr
}

// AppComponentChildDesc mirrors wy_app_component_child_desc.
type AppComponentChildDesc struct {
	StructSize uint32
	Flags      uint32
	Definition uint64
	Key        uint64
	Props      *AppValue
	PropCount  uint32
	Reserved   uint32
}

// AppComponentErrorBoundaryDesc mirrors wy_app_component_error_boundary_desc.
type AppComponentErrorBoundaryDesc struct {
	StructSize uint32
	Flags      uint32
	Fallback   uintptr
	User       uintptr
	MaxRetries uint32
	Reserved   uint32
}

// AppBoundaryInfo mirrors wy_app_boundary_info.
type AppBoundaryInfo struct {
	StructSize     uint32
	Configured     uint32
	FallbackActive uint32
	RetryCount     uint32
	ErrorStatus    int32
	Reserved       uint32
	ErrorOrigin    uint64
	FallbackBuilds uint64
}

// AppPageContext mirrors wy_app_page_context.
type AppPageContext struct {
	StructSize   uint32
	Flags        uint32
	App          unsafe.Pointer
	Page         uint64
	Route        uint64
	Parent       uint64
	Params       *AppValue
	ParamCount   uint32
	Reserved     uint32
	Window       uint64
	SceneContext unsafe.Pointer
	Reserved2    uint32
	Reserved3    uint32
}

// AppPageOps mirrors wy_app_page_ops.
type AppPageOps struct {
	StructSize uint32
	Flags      uint32
	Build      uintptr
	Enter      uintptr
	Leave      uintptr
	CanLeave   uintptr
	Dispose    uintptr
	User       uintptr
}

// AppRouteDesc mirrors wy_app_route_desc.
type AppRouteDesc struct {
	StructSize   uint32
	Flags        uint32
	ID           uint64
	Path         Str
	Name         Str
	Params       *StoreFieldDesc
	ParamCount   uint32
	Reserved     uint32
	Ops          *AppPageOps
	CachePolicy  uint32
	Presentation uint32
}

// AppPageLoaderDesc mirrors wy_app_page_loader_desc.
type AppPageLoaderDesc struct {
	StructSize uint32
	Flags      uint32
	Start      uintptr
	Cancel     uintptr
	Complete   uintptr
	User       uintptr
	Reserved   uint64
}

// AppPageLoadInfo mirrors wy_app_page_load_info.
type AppPageLoadInfo struct {
	StructSize uint32
	State      uint32
	Load       uint64
	Attempts   uint32
	Reserved   uint32
	Status     int32
	Reserved2  uint32
	Value      Value
}

// AppPageErrorBoundaryDesc mirrors wy_app_page_error_boundary_desc.
type AppPageErrorBoundaryDesc struct {
	StructSize uint32
	Flags      uint32
	Fallback   uintptr
	User       uintptr
	MaxRetries uint32
	Reserved   uint32
}

// AppPageScrollState mirrors wy_app_page_scroll_state.
type AppPageScrollState struct {
	StructSize uint32
	Resolved   uint32
	Component  uint64
	Offset     float64
	MaxOffset  float64
	Key        uint64
	Name       Str
	Reserved   uint32
	Reserved2  uint32
}

// AppPageViewState mirrors wy_app_page_view_state.
type AppPageViewState struct {
	StructSize     uint32
	Captured       uint32
	HasFocus       uint32
	ScrollCount    uint32
	FocusComponent uint64
	FocusKey       uint64
}

// AppRouteEntry mirrors wy_app_route_entry.
type AppRouteEntry struct {
	StructSize uint32
	Flags      uint32
	Route      uint64
	Params     *AppValue
	ParamCount uint32
	Reserved   uint32
}

// AppWindowDesc mirrors wy_app_window_desc.
type AppWindowDesc struct {
	StructSize   uint32
	Flags        uint32
	ID           uint64
	Parent       uint64
	Modal        uint32
	Reserved     uint32
	NativeWindow unsafe.Pointer
	Name         Str
	Reserved2    [2]uint64
}

// AppWindowInfo mirrors wy_app_window_info.
type AppWindowInfo struct {
	StructSize           uint32
	State                uint32
	Window               uint64
	Parent               uint64
	Modal                uint32
	Focused              uint32
	NativeAttached       uint32
	Reserved             uint32
	PageStackSize        uint32
	PageStackIndex       uint32
	FocusRequests        uint64
	CloseRequests        uint64
	NativeParentForwards uint64
	NativeModalForwards  uint64
}

// AppMessageSubscriptionDesc mirrors wy_app_message_subscription_desc.
type AppMessageSubscriptionDesc struct {
	StructSize uint32
	Flags      uint32
	Window     uint64
	Message    uint64
	Callback   uintptr
	User       uintptr
}

// AppMessageRequestDesc mirrors wy_app_message_request_desc.
type AppMessageRequestDesc struct {
	StructSize uint32
	Flags      uint32
	Sender     uint64
	Target     uint64
	Message    uint64
	Payload    *Value
	Reply      uintptr
	User       uintptr
	Reserved   uint64
}

// AppMessageRequestSubscriptionDesc mirrors wy_app_message_request_subscription_desc.
type AppMessageRequestSubscriptionDesc struct {
	StructSize uint32
	Flags      uint32
	Window     uint64
	Message    uint64
	Callback   uintptr
	User       uintptr
}

// Sizes of public application-runtime C records.
var (
	SizeofAppInfo                       = uint32(unsafe.Sizeof(AppInfo{}))
	SizeofStoreFieldDesc                = uint32(unsafe.Sizeof(StoreFieldDesc{}))
	SizeofStoreSliceDesc                = uint32(unsafe.Sizeof(StoreSliceDesc{}))
	SizeofSelectorDep                   = uint32(unsafe.Sizeof(SelectorDep{}))
	SizeofSelectorDesc                  = uint32(unsafe.Sizeof(SelectorDesc{}))
	SizeofStoreBindingDesc              = uint32(unsafe.Sizeof(StoreBindingDesc{}))
	SizeofAppValue                      = uint32(unsafe.Sizeof(AppValue{}))
	SizeofAppSlotDef                    = uint32(unsafe.Sizeof(AppSlotDef{}))
	SizeofAppComponentBuildContext      = uint32(unsafe.Sizeof(AppComponentBuildContext{}))
	SizeofAppComponentDefDesc           = uint32(unsafe.Sizeof(AppComponentDefDesc{}))
	SizeofAppComponentInstanceDesc      = uint32(unsafe.Sizeof(AppComponentInstanceDesc{}))
	SizeofAppEffectDesc                 = uint32(unsafe.Sizeof(AppEffectDesc{}))
	SizeofAppComponentChildDesc         = uint32(unsafe.Sizeof(AppComponentChildDesc{}))
	SizeofAppComponentErrorBoundaryDesc = uint32(unsafe.Sizeof(AppComponentErrorBoundaryDesc{}))
	SizeofAppBoundaryInfo               = uint32(unsafe.Sizeof(AppBoundaryInfo{}))
	SizeofAppPageContext                = uint32(unsafe.Sizeof(AppPageContext{}))
	SizeofAppPageOps                    = uint32(unsafe.Sizeof(AppPageOps{}))
	SizeofAppRouteDesc                  = uint32(unsafe.Sizeof(AppRouteDesc{}))
	SizeofAppPageLoaderDesc             = uint32(unsafe.Sizeof(AppPageLoaderDesc{}))
	SizeofAppPageLoadInfo               = uint32(unsafe.Sizeof(AppPageLoadInfo{}))
	SizeofAppPageErrorBoundaryDesc      = uint32(unsafe.Sizeof(AppPageErrorBoundaryDesc{}))
	SizeofAppPageScrollState            = uint32(unsafe.Sizeof(AppPageScrollState{}))
	SizeofAppPageViewState              = uint32(unsafe.Sizeof(AppPageViewState{}))
	SizeofAppRouteEntry                 = uint32(unsafe.Sizeof(AppRouteEntry{}))
	SizeofAppWindowDesc                 = uint32(unsafe.Sizeof(AppWindowDesc{}))
	SizeofAppWindowInfo                 = uint32(unsafe.Sizeof(AppWindowInfo{}))
	SizeofAppMessageSubscriptionDesc    = uint32(unsafe.Sizeof(AppMessageSubscriptionDesc{}))
	SizeofAppMessageRequestDesc         = uint32(unsafe.Sizeof(AppMessageRequestDesc{}))
	SizeofAppMessageRequestSubDesc      = uint32(unsafe.Sizeof(AppMessageRequestSubscriptionDesc{}))
)
