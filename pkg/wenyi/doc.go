// SPDX-License-Identifier: Apache-2.0

// Package wenyi is a thin Go binding and component composition host over the
// public wenyi C ABI, loaded dynamically with purego. Desktop builds use no
// cgo; Android builds require CGO_ENABLED=1 with an Android NDK clang as CC
// because purego v0.11.3's Android dlopen path uses cgo. The binding source
// itself contains no cgo.
//
// The package wraps only the public headers include/wenyi/wenyi.h,
// wenyi_components.h, wenyi_app.h and the public diagnostics tier
// wenyi_diagnostics.h. It does not implement a second scene/layout/render/input
// or state/runtime layer: every component, style, event, Canvas command, frame
// commit, AppStore transaction, selector, binding, component instance, page,
// router transition, window record, message and task is executed by the native
// wenyi library.
//
// # ABI introspection, content registry and error domains
//
// QueryABIInfo remains the canonical wy_abi_query identity snapshot, while
// CheckABI, SupportsABI, ABIBuildID and ABILockHash wrap wy_abi_check,
// wy_abi_supports, wy_abi_build_id and wy_abi_lock_hash with ABIRequest,
// ABIReport and ABIFeature constants mirroring wy_abi_request, wy_abi_report
// and WY_FEATURE_*. On an ABI mismatch CheckABI returns the populated report
// (library version, feature level and MissingFeatures) plus a structured
// *Error carrying StatusABITooOld or StatusABIFeatureMissing. RegistryCount,
// RegistryAt and RegistryGet wrap wy_registry_count/at/get over the native
// content registry and return RegistryMetadata descriptors mirroring
// wy_metadata; RegistryKind mirrors WY_REGISTRY_*, MetaFlag* mirrors
// WY_META_FLAG_*, and borrowed Name/Description strings are copied into Go
// memory. The native content registry is distinct from the per-App kit/
// component registry and adds no package-global Go state. ErrorDomainName
// wraps wy_error_domain_name with Domain* constants mirroring WY_DOMAIN_*;
// unknown domains return "unknown" with a nil error. Build IDs, lock hashes,
// registry strings and domain names are copied before returning.
//
// # Owner thread
//
// The wenyi context and application runtime are owner-thread confined. NewApp
// calls runtime.LockOSThread so the calling goroutine stays on its OS thread;
// App.Close calls runtime.UnlockOSThread. Use an App, its Runtime, windows,
// elements, canvases and subscriptions from the goroutine that created the App.
//
// # Fonts
//
// App.LoadFontFile(path) and App.LoadFontBytes(data) wrap wy_font_load for
// files and in-memory TTF/OTF assets. The native core copies the font bytes
// during the call, so the Go slice may be modified or released immediately
// after LoadFontBytes returns. Loaded fonts are owned by the App and released
// by App.Close; text using a released font falls back to the embedded default
// face. LoadFontBytes is owner-thread confined and returns structured errors
// for empty/invalid data, closed/nil Apps and off-owner-thread calls.
//
// # Application runtime
//
// App.Runtime() exposes the full wenyi_app.h tier through coarse-grained API
// groups: Store (slices, transactions, selectors, subscriptions, property
// bindings), Components (definitions, instances, props, state, slots, context,
// effects, keyed children, error boundaries), Router/Pages (routes, page
// stacks, per-window stacks, loaders, view state), Windows, Messages
// (send/broadcast/request-reply) and Tasks (tasks, timers, injectable clock).
// Go holds only handles, copied values and callback registrations; native
// runtime state remains authoritative. Batch operations are preferred:
// Store.Transaction rolls back on error/panic and coalesces notifications,
// SetProps and ReconcileChildren are single batch calls, Restore replaces a
// whole stack, Pump drains queued work in batches, and property bindings apply
// updates inside native commits without per-property Go callbacks.
//
// # Component tree queries
//
// Element exposes Children, Parent, Bounds, ComputedStyle, StyleState,
// StateStyle, State, A11y, Slots, Term cell/row/metrics/selection/search/link
// queries and Wrap over the public wy_component_query surface and raw
// component getters, and Window exposes Wrap plus TreeSnapshot, a typed tree
// built from those queries with FindByID, FindByDebugName, FindByPath and
// PrettyJSON helpers. Queries are read-only and owner-thread confined.
//
// # Style ABI and component event sync
//
// Style mirrors the public wy_style record including the appended
// BorderColors[4] top/right/bottom/left fields (at offset 268), the optional
// secondary ambient shadow fields ShadowAmbientColor (284),
// ShadowAmbientOffsetX (288), ShadowAmbientOffsetY (292) and
// ShadowAmbientBlur (296), and the optional style-state transition fields
// TransitionDurationMS (300), TransitionDelayMS (304), TransitionEasing
// (308), TransitionProperties (312) and TransitionFlags (316), for a 320-byte
// struct. DefaultStyle and DefaultCanvasDesc build current 320/328-byte
// initializer semantics explicitly; the exported wy_style_init/
// wy_canvas_desc_init symbols remain legacy-safe (268/276 bytes), and the
// public header macros use current-size fallbacks while preserving explicit
// legacy buffers. BorderColorTop/Right/Bottom/Left set per-side colors; a side with
// alpha 0 falls back to BorderColor so single-color callers are unchanged.
// ShadowAmbient(color, offsetX, offsetY, blur) sets the secondary ambient
// outer shadow rendered beneath Shadow; alpha 0 disables it and preserves
// single-shadow rendering, while native validation rejects non-finite
// offsets/blur and negative blur. Transition(properties, durationMS, easing),
// TransitionDelay(delayMS) and TransitionIgnoreReducedMotion(ignore) configure
// deterministic state/property transitions (StyleTransition* mask and
// StyleTransitionFlagIgnoreReducedMotion); Opacity(v) sets
// StyleFlagOpacityExplicit so state styles distinguish explicit 1.0 from
// unset opacity. ComputedStyle and TreeSnapshot expose BorderColors,
// ShadowAmbient* and Transition* fields through StyleSnapshot. DefaultStyle
// uses the native negative-zero gap sentinel. CanvasDesc and View3DDesc embed
// Style and mirror the shifted 328/396-byte layouts. EventIndeterminateChanged
// (0x011A, value class) is exposed through Element.OnIndeterminateChange for
// Checkbox/ProgressBar boolean changes with only actual changes emitted;
// EventFlagFocusVisible (1u << 3) and Event.FocusVisible() decode the
// focus-visible flag carried by raw WY_EVENT_FOCUS_CHANGED events. The
// wenyi_backend.h paint-state/layer records also gained matching ambient
// fields but are not wrapped in Go.
//
// # Text style font metadata and component styling properties
//
// TextStyle mirrors the 112-byte wy_text_style record including the appended
// FontFamily[64] (offset 40), FontWeight (104) and FontStyle (108) fields.
// FontFamilyMax is 64; FontFamily truncates to 63 UTF-8 bytes and NUL
// terminates. FontWeight and FontStyle select an OpenType face when Font is 0
// (weight 0 means default 400; style is FontStyleNormal/Italic/Oblique); an
// explicit Font handle is authoritative. wy_info defaults use weight 400.
//
// Component styling helpers wrap the additive properties: ScrollArea/ScrollBar
// expose ScrollbarTrackColor, ScrollbarThumbColor (Term shares the name and
// dispatches to its own property), ScrollbarThumbHoverColor,
// ScrollbarThumbPressedColor and ScrollbarRadius; Checkbox/Radio/Toggle/Range
// expose ControlSize presets, IndicatorSize/TrackSize/ThumbSize and
// Indicator/Border/Background/Mark/Track/TrackActive/Thumb colors. All use the
// generic component property path and return structured errors.
//
// WY_EVENT_LAYOUT_CHANGED (0x011B, lifecycle class) is exposed as
// EventLayoutChanged and Element.OnLayoutChanged(func(Rect)); it reports the
// new committed layout rect only when it changes. ComponentStateFocusVisible
// (1u << 11) and Element.FocusVisible() report focus-visible state.
//
// # Window backdrops, List row builders and Popup overlays
//
// wy_window_backdrop_desc (28 bytes) and wy_window_backdrop_state (28 bytes)
// are mirrored as WindowBackdropDesc and WindowBackdropState with
// WindowBackdropBlur/Tint/Noise/Desaturate field bits and
// PlatformCapabilityWindowBackdrop (1<<26). WindowOptions.Backdrop requests a
// generic backdrop; DefaultWindowBackdropDesc returns the disabled opaque-black
// request; PlatformInfo.WindowBackdropCapabilities reports native support; and
// Window.Metrics().Backdrop decodes supported/requested/active flags, native
// vs deterministic opaque fallback activation, high-contrast suppression and
// the resolved fallback color. Native validation rejects unknown flags and
// out-of-range/non-finite fields. Entering high contrast disables a previously
// applied native backdrop and reports the fallback state; leaving high
// contrast reapplies the supported requested fields. Size-aware compatibility
// accepts legacy/current wy_window_desc 72/96 (zero struct_size defaults to
// legacy 72; legacy ignores backdrop), wy_window_metrics 36/64 and wy_info
// 104/112 outputs with trailing bytes untouched; App.PlatformInfo and
// Window.Metrics use current sizes, DefaultWindowDesc builds current 96-byte
// fields explicitly, and the exported wy_window_desc_init symbol initializes
// legacy 72 bytes. Zero/392-byte legacy platform adapters normalize appended
// backdrop callbacks to null; current 408-byte descriptors are required when
// advertising PlatformCapabilityWindowBackdrop.
//
// DataProvider.RowBuilder (wy_data_row_fn) creates arbitrary child components
// under a native-owned List Box row host; the host is passed as a non-owning
// Element wrapper on the owner thread, children are cleared before recycling
// and panics are contained. DataProviderInfo reports RowBuilder alongside
// Count/Item/Text, and wy_data_provider is 64 bytes with row_builder at offset
// 56. Element.SetRowStateStyles/RowStateStyles wrap PropRowStateStyles
// (0x0507): false (default) applies List state styles to the host, true opts
// into per-row state recipes while keeping the host base style.
//
// TypePopup (WY_TYPE_POPUP = 30) with NewPopup/NewPopupE exposes the generic
// anchor-positioned overlay host; SetPlacement/Placement, SetOffsetX/OffsetX
// and SetOffsetY/OffsetY wrap PropPlacement/PropOffsetX/PropOffsetY
// (PopupPlacementBottomStart..Center), while existing anchor/open/close/
// dismiss/modal/focus-trap/return-focus helpers and OnOpened/OnClosed/OnShown/
// OnHidden/OnDismissed lifecycle subscriptions cover overlay behavior.
//
// # T1 overlay, composite, presence, slots and a11y relations
//
// OverlayPlacement, OverlayLayer and OverlayDismissReason decode and configure
// the overlay layer stack, Popup placement, trigger attachment, dismiss reason
// and vetoable dismissal events via Element.OverlayPlacement, OverlayLayer
// (non-Popup placement and non-overlay layer queries return StatusNotFound),
// SetTrigger/
// AttachTrigger/DetachTrigger, DismissWithReason,
// OnDismissRequested and SubscribeResult (EventContinue/EventStop).
// CompositeState, CompositeItem, CompositeOrientation, CompositeSelectionMode
// and CompositeItem* expose FocusScope composite/roving-focus/selection
// queries, properties, actions and active/selection events. PresenceState and
// PresencePhase wrap the generic component presence lifecycle, and
// PresenceShow/PresenceHide with App.Frame(dt) drive timed transitions.
// Element.SlotAttach/SlotDetach/SlotClear with OnSlotChanged wrap dynamic slot
// composition; Slots reports a nil Child for a valid empty slot and still
// returns an invalid-handle error for nonzero invalid/stale child handles.
// A11yRelations
// plus SetA11yLabelledBy, SetA11yDescribedBy, SetA11yControls, SetA11yOwns,
// SetA11yActiveDescendant, SetInvalid/Invalid, SetRequired/Required,
// SetA11yFlags/A11yFlags, OnInvalidChanged and A11yInfo.HasFlag cover generic
// relation/validation state.
// DiagCoreOverlay (18) and DiagCoreMotion (19) select the new snapshot
// categories, and Query* exposes the synced raw query ID constants. All state
// remains native in the existing overlay, FocusScope, presence, slot and a11y
// mechanisms; no theme, Go runtime or second state graph is introduced.
//
// # Batch properties, state styles and data providers
//
// Element.SetMany and GetMany wrap wy_component_set_many and
// wy_component_get_many with sorted wy_prop records, copied values and
// structured native errors; GetMany re-reads string properties safely when a
// batch contains more than one string. ResetProperty wraps wy_component_reset
// (Property(0) resets the whole component). StateStyle(state) wraps the raw
// wy_component_get_state_style getter, while StyleState() remains the applied
// state query. SetDataProvider/SetDataProviderFuncs install lazy Count/Item/
// Text/RowBuilder Go callbacks on List or ContextMenu over
// wy_component_set_data_provider; GetDataProvider/HasDataProvider wrap
// wy_component_get_data_provider; NotifyDataChanged/NotifyData/NotifyDataRange
// wrap wy_component_notify_data; ClearDataProvider detaches. Callbacks run on
// the owner thread, borrowed callback strings are pinned and copied by the
// native component, row builder hosts are validated non-owning Element
// wrappers, panics are contained, and provider closures are released on
// replacement, clear, Element.Destroy, Window.Close and App.Close. No theme or
// package-global component state is added.
//
// # 2D property animation
//
// App.NewAnimation wraps wy_animation_create with AnimationDesc,
// AnimationKey and typed Easing/AnimationState/AnimationDirection/AnimationFill
// enums mirroring wenyi_components.h. The native core copies and sorts keys.
// Animation exposes Play, Pause, Stop, Seek(timeMS), Info, Handle, Valid and
// idempotent Close over wy_animation_play/pause/stop/seek/get_info/destroy;
// handles are owner-thread confined and become invalid after Close, target
// destruction or App.Close. Window.Run advances active animations each frame
// (headless runs use wy_context_frame), App.Frame(dt) provides deterministic
// explicit stepping and Animation.Seek applies an exact timeline position.
// Completion is delivered to target-component subscriptions as
// WY_COMPONENT_EVENT_ANIMATION_COMPLETED with the wy_animation handle payload;
// Element.OnAnimationCompleted is the typed wrapper. Creating or destroying an
// animation from inside a component callback returns StatusReentrant, and the
// public headers define no InitializeAnimation/PendingAnimation hooks. No
// theme or package-global animation state is involved.
//
// # Terminal component (type 27)
//
// NewTerm creates the built-in Term component. Element exposes typed terminal
// actions (Write, SendText, Paste, Resize, Fit, SetCellSize, scrolling,
// selection, search, links, palette, reset and output draining), typed
// property accessors (WY_PROP_TERM_* including explicit local colors) and
// event subscriptions (OnTermOutput, OnTermTitleChanged, OnTermBell,
// OnTermClipboard, OnTermResize, OnTermLinkActivated, OnTermSearchChanged).
// All query and event data is copied out of borrowed callback-scoped memory.
// Terminal state is per-element; no theme or package-global state exists.
//
// # View3D component (type 26) and 3D resource tier
//
// NewView3D/NewView3DE and NewView3DWithDesc create the built-in View3D
// component. DefaultView3DDesc explicitly builds the current 396-byte Go
// descriptor defaults, while the exported legacy-safe wy3d_view3d_desc_init
// symbol initializes only the historical 376-byte layout (never reading
// struct_size or writing past byte 376); the public header's size-aware macro
// covers 344/360/376/396 C callers. The separately versioned wenyi_3d.h tier
// is bound through purego (wy3d_version, wy3d_capabilities, descriptor
// initializers and mesh/material/instance create/destroy/validate/transform).
// App.NewMesh, App.NewMaterial and
// App.NewInstance return owning Mesh, Material and Instance wrappers with
// Valid/Handle/Validate/Destroy; Instance adds SetTransform/Transform. Camera,
// Color, MSAA, depth, picking, render scale, continuous mode, instance
// add/remove/clear/count, repaint, pick/query helpers and camera/transform/
// picked event subscriptions are exposed as typed Element methods. Resource
// validation and stale/foreign/off-thread errors remain structured. Borrowed
// query records are copied before returning. No theme or package-global state
// exists.
//
// # MediaView component (type 29)
//
// NewMediaView/NewMediaViewE create the built-in MediaView; typed property,
// action, query and event helpers mirror WY_PROP_MEDIA_*, WY_ACTION_MEDIA_*,
// WY_QUERY_MEDIA_* and WY_COMPONENT_EVENT_MEDIA_* with copied backend/title/
// error strings and MediaState/MediaBackendInfo values. No codec, audio backend
// or media-core plugin export is bound or shipped: libwenyi loads an optional
// external core (WENYI_MEDIA_CORE or default discovery) itself, and missing/
// mismatched cores leave the component in MediaStateError with structured
// StatusUnsupported action errors and backend-unavailable events. Explicit
// local color/geometry helpers involve no theme; all state is per-element.
//
// # Text selection and ContextMenu (type 28)
//
// SetSelectable opts a Text element into the native read-only selection mode
// (focusable, drag selection, Ctrl+A/C and the framework default Copy/Select
// All context menu); plain Text stays non-selectable. Copy, SelectionStart,
// SelectionEnd and SetSelectionRange wrap the public selection actions/props.
// NewContextMenu/NewContextMenuE create the plain ContextMenu component;
// SetContextMenu/AttachTo attach it to any component and OpenAt opens it at an
// explicit point. SetDataItems installs a static Go data provider with
// disabled and separator flags, per-item height and accessibility names;
// SetDataProvider installs a lazy Count/Item/Text/RowBuilder callback provider;
// NotifyData/NotifyDataChanged update rows and ClearDataProvider detaches.
// GetDataProvider reports the native provider snapshot; ItemText, ItemRect and
// ItemHandle query rows. All state is per-element; no theme or package-global
// component state exists.
//
// # Advanced Canvas drawing
//
// NewCanvas creates a retained Canvas node and Canvas.Update records commands
// through CanvasDraw. Beyond path, solid fill, stroke, text and DrawImage,
// CanvasDraw exposes SetTransform/ConcatTransform (column-major [6]float32
// affine matrices), SetBlend (BlendMode), SetBlur, SetShadow, FillGradient
// (Gradient with GradientType/GradientSpread/GradientStop and FillRule) and
// DrawImageNine (source-relative top/right/bottom/left [4]float32 insets).
// Point, BlendMode, FillRule, GradientType, GradientSpread, GradientStop and
// Gradient mirror the public C value/enum records. Invalid or non-finite
// arguments, invalid gradients/rules/insets, nil, released or foreign-app
// textures and bad filters record a structured StatusInvalidArgument *Error
// returned by Canvas.Update while skipping the native call; the native core
// owns all paint behavior and adds no theme or package-global state.
//
// # Text measurement and caret geometry
//
// App.MeasureText, App.TextCaretAt and App.TextOffsetAt wrap the public
// wy_text_measure, wy_text_caret_at and wy_text_offset_at calls with explicit
// UTF-8 byte lengths. TextMetrics and TextCaret mirror wy_text_metrics and
// wy_text_caret; WrapMode mirrors the explicit wrap argument (WrapNone = 0,
// WrapWord = 1, WrapCharacter = 2) and overrides the TextStyle wrap field.
// maxWidth == 0 is unconstrained; positive widths constrain wrapped lines.
// The zero TextStyle selects the native default 16px style. Calls are
// owner-thread confined; non-finite/negative widths, unknown wrap modes and
// non-finite coordinates return structured StatusInvalidArgument errors before
// native code is called, closed/nil Apps return StatusInvalidHandle and
// off-owner-thread calls return StatusWrongThread. No theme or package-global
// state is involved.
//
// # Standalone surface presentation
//
// App.NewSurface wraps wy_surface_desc_init and wy_surface_create_ex to create
// a standalone wy_surface over an opaque platform-native window handle and an
// optional display handle. SurfaceDesc mirrors wy_surface_desc (NativeWindow,
// NativeDisplay, Width, Height, PresentMode); NativeWindow is required and
// must outlive the surface, and dimensions must be positive. Surface exposes
// Resize (wy_surface_resize), Present (wy_present), PresentMode
// (wy_surface_get_present_mode), QueryPresentMode
// (wy_surface_query_present_mode), Valid and idempotent Close
// (wy_surface_destroy). Surfaces are owner-thread confined and attached to the
// App; App.Close destroys remaining surfaces before context teardown. Headless
// Apps and adapters without software presentation return StatusUnsupported
// from NewSurface; valid unsupported present modes report (false, nil) from
// QueryPresentMode; closed, stale or nil handles return StatusInvalidHandle
// and off-owner-thread calls return StatusWrongThread. No theme or
// package-global surface state is involved.
//
// # Context observability, clipboard and raw hit-testing
//
// App and Window expose FrameStats, PresentStats and DamageRects over the
// public wy_frame_stats/wy_present_stats records and the two-call damage-rect
// query; TimingCap* constants mirror WY_TIMING_CAP_* and returned slices/values
// are Go copies. App exposes WindowCount/Windows (context-side native window
// enumeration mapped to existing NewWindow wrappers, or live headless scene
// wrappers for headless Apps), and ClipboardReadText/ClipboardWriteText
// (copied UTF-8 text; returned wy_buffer storage is released before returning;
// empty clipboard succeeds; adapters without the clipboard route return
// StatusUnsupported). Window.HitTest runs the raw wy_context_hit_test query
// and returns a validated non-owning *Element or nil on a miss. All new methods
// are owner-thread confined; error-returning methods report structured *Error
// values for stale handles, wrong-thread calls and native failures.
//
// # Diagnostics
//
// App, Window and Runtime expose the public diagnostics tier as coarse
// owner-thread methods: dumps (display list, a11y, events, font provider),
// debug overlay flags, core/runtime snapshots, hit-test, semantic automation
// query/invoke, debug control commands, JSONL replay, condition waits,
// redaction controls, diff/stack/error context, diagnostic bundles and crash
// context/handler helpers. Package-level helpers load the library on demand.
// All calls return structured *Error values for invalid handles, wrong-thread
// use and native status failures.
//
// # In-memory capture and extended tree dumps
//
// App.CaptureImage and Window.CaptureImage wrap wy_context_capture and
// wy_window_capture and return a CapturedImage owning the library-created
// wy_image. CapturedImage (named to avoid colliding with the existing Image
// scene node) exposes Valid/Width/Height/Stride, Data (fresh Go-owned
// row-major RGBA8 bytes plus dimensions and stride; no borrowed pointer
// escapes), SaveBMP (wy_image_save_bmp) and idempotent Close
// (wy_image_release); closed/nil receivers are safe. DiffImages wraps
// wy_image_diff_json and returns the schema-1 image diff JSON document.
// App.DumpTreeEx and Window.DumpTreeEx wrap wy_context_dump_tree_ex and
// wy_window_dump_tree_ex with TreeDumpOptions mirroring wy_tree_dump_desc
// (TreeDumpPretty, TreeDumpSummary, subtree Node, exact DebugName, debug-name
// prefix, KindMask using NodeKind* bits, and Indent). Invalid option bits or
// filters are rejected with structured StatusInvalidArgument errors; queries
// are read-only, owner-thread confined and add no theme or package-global
// state.
//
// # Deterministic input injection
//
// Window exposes InjectText, InjectWheel, InjectTextEditing,
// InjectTextCandidates, InjectFileDrop, InjectPointer, InjectPointerEvent and
// InjectKey over the public diagnostics tier. Injection is owner-thread
// confined and synchronous: callbacks run and events are recorded in call
// order before the call returns. Text/IME/key events target the focused node
// (focus and commit first); pointer/wheel/drop coordinates are hit-tested
// against committed layout. The current public C ABI injects mouse pointers
// only with pointer ID 0 and pressure 0; InjectPointerEvent returns
// StatusUnsupported for touch/pen, multi-pointer ID and pressure fields.
//
// # Custom chrome (self-drawn titlebar)
//
// WindowOptions.CustomChrome opts a native window into frameless custom chrome.
// Window exposes SetCustomChrome, CustomChrome, SetChromeMetrics,
// HitTestChrome, BeginDrag and ShowSystemMenu over the public wy_window_*
// custom-chrome ABI. ChromeMetrics mirrors wy_window_chrome_metrics;
// NewChromeMetrics returns the native defaults (36 px titlebar, 46 px caption
// buttons, minimize/maximize/close, 6 px resize border). HitTestChrome returns
// ChromeRegion values covering client content, drag, caption buttons
// (TitlebarButton* mask) and resize edges. Unsupported platform adapters surface
// the native WY_ERR_UNSUPPORTED status as structured errors; headless windows
// return StatusUnsupported and closed/nil handles return StatusInvalidHandle.
// All chrome state is per-window; no theme or package-global state exists.
//
// # Native dialogs and file drops
//
// Window.OpenFileDialog and Window.SaveFileDialog wrap the public async
// wy_window_open_file_dialog/wy_window_save_file_dialog calls; completion
// callbacks run on the owner thread from the window event pump with copied
// UTF-8 paths. Window.ShowMessageDialog wraps the synchronous native message
// dialog. Window.OnFileDrop subscribes the window root to WY_EVENT_FILE_DROP
// and reports copied dropped file paths.
//
// # Native window controls, zoom, displays and presentation
//
// Window exposes Minimize, Maximize, Restore, Resize, Focus, Raise, SetCursor,
// SetPointerCapture, SetA11yEnabled, SetParent(parent, modal) and SetModal over
// the public wy_window_* control ABI. App.Resize wraps wy_context_resize.
// App and Window expose page/pinch zoom accessors and setters; page zoom
// reflows layout and pinch zoom is transform-only. DisplayInfo and ScaleInfo
// mirror wy_display_info/wy_scale_info; App.DisplayCount/DisplayInfo and
// Window.DisplayInfo/ScaleInfo report monitors and scale state. PresentMode
// mirrors wy_present_mode; Window.PresentMode and QueryPresentMode wrap
// wy_window_get_present_mode/wy_window_query_present_mode, and
// AppOptions.PresentMode/WindowOptions.PresentMode select the requested mode.
// Headless windows return StatusUnsupported for native window routes; closed
// or nil handles return StatusInvalidHandle; native validation and
// WY_ERR_UNSUPPORTED statuses are preserved as structured errors.
//
// # System theme query
//
// App.SystemTheme wraps wy_context_get_system_theme to refresh and return the
// selected platform adapter's current OS appearance snapshot: ColorScheme
// (ColorSchemeUnknown/Light/Dark), Flags (SystemThemeHighContrast,
// SystemThemeReducedMotion, SystemThemeSystemColors) and Accent/Background/
// Surface/Text colors. PlatformInfo().SystemTheme is only the last observed
// snapshot stored in wy_info; a fresh query updates that snapshot too. Headless
// or unsupported adapters return structured StatusUnsupported errors, closed or
// nil Apps return StatusInvalidHandle, and off-owner-thread calls return
// StatusWrongThread. The values are platform appearance information, not a
// design theme.
//
// # Context focus traversal and accessibility actions
//
// App.FocusNext(direction) wraps wy_context_focus_next: positive direction
// moves focus to the next focusable accessibility node and negative direction
// to the previous one; zero is rejected with StatusInvalidArgument before
// native dispatch. App.A11yAction(node, action, value) wraps
// wy_context_a11y_action in the node's own scene context with A11yAction values
// (Focus, Activate, Increment, Decrement, SetValue) and an optional nil or
// finite numeric value converted to the C float payload. Actions dispatch
// synchronously and record WY_EVENT_A11Y_ACTION; invalid arguments return
// structured errors, nil/foreign/stale handles and closed/nil Apps return
// StatusInvalidHandle, and off-owner-thread calls return StatusWrongThread.
// Existing element-level FocusNext/FocusPrev action helpers remain unchanged.
//
// # Component registry
//
// Each App owns an independent namespaced component registry (Use,
// RegisterComponent, CreateComponent). There is no package-global component
// registry and no theme.
package wenyi
