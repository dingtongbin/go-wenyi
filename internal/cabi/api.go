// SPDX-License-Identifier: Apache-2.0

package cabi

import (
	"fmt"
	"unsafe"

	"github.com/ebitengine/purego"
)

// API holds typed purego bindings for the public wenyi C ABI symbols used by
// the Go binding. Only public headers are referenced; no private symbol is
// resolved.
type API struct {
	AppRuntimeAPI
	DiagnosticsAPI

	// Core version/ABI/status and content registry.
	Version         func() uint32
	StatusName      func(status int32, out *Str) int32
	ErrorDomainName func(domain int32, out *Str) int32
	ABIQuery        func(out *ABIIdentity) int32
	ABICheck        func(request *ABIRequest, out *ABIReport) int32
	ABISupports     func(featureBit uint64) int32
	ABIBuildID      func(out *Str) int32
	ABILockHash     func(out *Str) int32
	RegistryCount   func(kind, owner uint32, outCount *uint32) int32
	RegistryAt      func(kind, owner, index uint32, out *Metadata) int32
	RegistryGet     func(kind, owner, id uint32, out *Metadata) int32

	// Context lifecycle and frame control.
	ContextCreateEx           func(config *Config, out *unsafe.Pointer) int32
	ContextDestroy            func(ctx unsafe.Pointer)
	ContextGetError           func(ctx unsafe.Pointer, out *Error) int32
	ContextLastError          func(ctx unsafe.Pointer) *byte
	ContextClearError         func(ctx unsafe.Pointer) int32
	ContextCommit             func(ctx unsafe.Pointer, flags uint32) uint64
	ContextFrame              func(ctx unsafe.Pointer, dt float64) int32
	ContextRequestFrame       func(ctx unsafe.Pointer)
	ContextRequestQuit        func(ctx unsafe.Pointer)
	ContextShouldQuit         func(ctx unsafe.Pointer) uint8
	ContextPollEvents         func(ctx unsafe.Pointer) int32
	ContextWaitIdle           func(ctx unsafe.Pointer, timeoutMS uint32) int32
	ContextRoot               func(ctx unsafe.Pointer) uint64
	ContextIsOwnerThread      func(ctx unsafe.Pointer) int32
	ContextPresent            func(ctx unsafe.Pointer) int32
	ContextCaptureBMP         func(ctx unsafe.Pointer, path *byte) int32
	ContextDumpTree           func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	ContextGetScaleInfo       func(ctx unsafe.Pointer, out *ScaleInfo) int32
	ContextGetInfo            func(ctx unsafe.Pointer, out *Info) int32
	ContextGetSystemTheme     func(ctx unsafe.Pointer, out *SystemTheme) int32
	ContextSetIMEArea         func(ctx unsafe.Pointer, rect Rect, caretX float32) int32
	ContextResize             func(ctx unsafe.Pointer, logicalWidth, logicalHeight, pixelWidth, pixelHeight int32, contentScale float32) int32
	ContextGetPageZoom        func(ctx unsafe.Pointer) float32
	ContextSetPageZoom        func(ctx unsafe.Pointer, zoom float32) int32
	ContextGetPinchZoom       func(ctx unsafe.Pointer) float32
	ContextSetPinchZoom       func(ctx unsafe.Pointer, zoom float32) int32
	ContextGetDisplayCount    func(ctx unsafe.Pointer) uint32
	ContextGetDisplayInfo     func(ctx unsafe.Pointer, index uint32, out *DisplayInfo) int32
	ContextGetFrameStats      func(ctx unsafe.Pointer, out *FrameStats) int32
	ContextGetPresentStats    func(ctx unsafe.Pointer, out *PresentStats) int32
	ContextGetDamageRects     func(ctx unsafe.Pointer, out *Rect, capacity uint32) uint32
	ContextGetWindowCount     func(ctx unsafe.Pointer) uint32
	ContextGetWindow          func(ctx unsafe.Pointer, index uint32) unsafe.Pointer
	ContextClipboardReadText  func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	ContextClipboardWriteText func(ctx unsafe.Pointer, utf8 *byte, length uint32) int32
	ContextHitTest            func(ctx unsafe.Pointer, x, y float32) uint64
	ContextFocusNext          func(ctx unsafe.Pointer, direction int32) int32
	ContextA11yAction         func(ctx unsafe.Pointer, node uint64, action int32, value float32) int32

	// Standalone presentation surfaces (public wenyi.h tier).
	SurfaceDescInit         func(desc *SurfaceDesc)
	SurfaceCreate           func(ctx unsafe.Pointer, desc *SurfaceDesc) unsafe.Pointer
	SurfaceCreateEx         func(ctx unsafe.Pointer, desc *SurfaceDesc, out *unsafe.Pointer) int32
	SurfaceDestroy          func(surface unsafe.Pointer)
	SurfaceResize           func(surface unsafe.Pointer, width, height int32) int32
	SurfaceGetPresentMode   func(surface unsafe.Pointer, outMode *int32) int32
	SurfaceQueryPresentMode func(surface unsafe.Pointer, mode int32, outSupported *uint8) int32
	Present                 func(ctx unsafe.Pointer, surface unsafe.Pointer) int32

	// Diagnostics input injection (public wenyi_diagnostics.h tier).
	ContextInjectPointer   func(ctx unsafe.Pointer, eventType int32, x, y float32, button uint32) int32
	ContextInjectPointerEx func(ctx unsafe.Pointer, eventType int32, x, y float32, button uint32, pointerType, pointerID int32, pressure float32) int32
	ContextInjectKey       func(ctx unsafe.Pointer, eventType int32, key int32, modifiers uint32) int32
	ContextInjectText      func(ctx unsafe.Pointer, utf8 *byte, length uint32) int32
	ContextInjectWheel     func(ctx unsafe.Pointer, x, y, dx, dy float32, modifiers uint32) int32
	ContextInjectFileDrop  func(ctx unsafe.Pointer, paths **byte, pathCount uint32, utf8 *byte, utf8Len uint32, x, y float32) int32

	// Buffer helpers.
	BufferData    func(buffer unsafe.Pointer, size *uint32) *byte
	BufferRelease func(buffer unsafe.Pointer)

	// Windows.
	WindowDescInit          func(desc *WindowDesc)
	WindowCreate            func(ctx unsafe.Pointer, desc *WindowDesc, out *unsafe.Pointer) int32
	WindowDestroy           func(window unsafe.Pointer)
	WindowShow              func(window unsafe.Pointer, show uint8) int32
	WindowSetTitle          func(window unsafe.Pointer, title *byte) int32
	WindowPumpEvents        func(window unsafe.Pointer, fn uintptr, user uintptr) int32
	WindowContext           func(window unsafe.Pointer) unsafe.Pointer
	WindowRoot              func(window unsafe.Pointer) uint64
	WindowCommit            func(window unsafe.Pointer, flags uint32) uint64
	WindowFrame             func(window unsafe.Pointer, dt float64) int32
	WindowRequestFrame      func(window unsafe.Pointer)
	WindowNeedsFrame        func(window unsafe.Pointer) uint8
	WindowPresent           func(window unsafe.Pointer) int32
	WindowCaptureBMP        func(window unsafe.Pointer, path *byte) int32
	WindowDumpTree          func(window unsafe.Pointer, out *unsafe.Pointer) int32
	WindowRequestClose      func(window unsafe.Pointer) int32
	WindowGetMetrics        func(window unsafe.Pointer, out *WindowMetrics) int32
	WindowMinimize          func(window unsafe.Pointer) int32
	WindowRestore           func(window unsafe.Pointer) int32
	WindowMaximize          func(window unsafe.Pointer) int32
	WindowResize            func(window unsafe.Pointer, width, height int32) int32
	WindowFocus             func(window unsafe.Pointer) int32
	WindowRaise             func(window unsafe.Pointer) int32
	WindowSetCursor         func(window unsafe.Pointer, shape int32) int32
	WindowSetPointerCapture func(window unsafe.Pointer, enabled uint8) int32
	WindowSetA11yEnabled    func(window unsafe.Pointer, enabled uint8) int32
	WindowSetParent         func(window unsafe.Pointer, parent unsafe.Pointer) int32
	WindowSetModal          func(window unsafe.Pointer, modal uint8) int32
	WindowSetPageZoom       func(window unsafe.Pointer, zoom float32) int32
	WindowSetPinchZoom      func(window unsafe.Pointer, zoom float32) int32
	WindowGetDisplay        func(window unsafe.Pointer, out *DisplayInfo) int32
	WindowGetScaleInfo      func(window unsafe.Pointer, out *ScaleInfo) int32
	WindowGetFrameStats     func(window unsafe.Pointer, out *FrameStats) int32
	WindowGetPresentStats   func(window unsafe.Pointer, out *PresentStats) int32
	WindowGetDamageRects    func(window unsafe.Pointer, out *Rect, capacity uint32) uint32
	WindowQueryPresentMode  func(window unsafe.Pointer, mode int32, outSupported *uint8) int32
	WindowGetPresentMode    func(window unsafe.Pointer, outMode *int32) int32
	WindowSetFullscreen     func(window unsafe.Pointer, fullscreen uint8) int32
	WindowSetCustomChrome   func(window unsafe.Pointer, enabled uint8) int32
	WindowGetCustomChrome   func(window unsafe.Pointer) uint8
	WindowChromeMetricsInit func(metrics *WindowChromeMetrics)
	WindowSetChromeMetrics  func(window unsafe.Pointer, metrics *WindowChromeMetrics) int32
	WindowHitTestChrome     func(window unsafe.Pointer, x, y float32, outRegion *int32) int32
	WindowBeginDrag         func(window unsafe.Pointer) int32
	WindowShowSystemMenu    func(window unsafe.Pointer, x, y int32) int32
	WindowOpenFileDialog    func(window unsafe.Pointer, desc *FileDialogDesc, fn uintptr, user uintptr) int32
	WindowSaveFileDialog    func(window unsafe.Pointer, desc *FileDialogDesc, fn uintptr, user uintptr) int32
	WindowShowMessageDialog func(window unsafe.Pointer, desc *MessageDialogDesc, outButton *int32) int32

	// Text layout measurement and caret geometry.
	TextMeasure  func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *TextStyle, maxWidth float32, wrap int32, out *TextMetrics) int32
	TextOffsetAt func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *TextStyle, maxWidth float32, wrap int32, x, y float32, outByteOffset *int32) int32
	TextCaretAt  func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *TextStyle, maxWidth float32, wrap int32, byteOffset int32, out *TextCaret) int32

	// Fonts.
	FontDefault func(ctx unsafe.Pointer) uint64
	FontLoad    func(ctx unsafe.Pointer, data unsafe.Pointer, size uint64) uint64
	FontRelease func(ctx unsafe.Pointer, font uint64)

	// Application runtime (used for owner-thread tasks/messages in the loop).
	AppCreate       func(config *AppConfig, out *unsafe.Pointer) int32
	AppDestroy      func(app unsafe.Pointer)
	AppPumpTasks    func(app unsafe.Pointer, maxTasks uint32, outRan *uint32) int32
	AppPumpMessages func(app unsafe.Pointer, maxMessages uint32, outDelivered *uint32) int32

	// Generic component runtime.
	ComponentCreate          func(ctx unsafe.Pointer, desc *ComponentDesc, out *uint64) int32
	ComponentDestroy         func(ctx unsafe.Pointer, component uint64) int32
	ComponentIsValid         func(ctx unsafe.Pointer, component uint64) int32
	ComponentGetInfo         func(ctx unsafe.Pointer, component uint64, out *ComponentInfo) int32
	ComponentSet             func(ctx unsafe.Pointer, component uint64, prop uint32, value *Value) int32
	ComponentGet             func(ctx unsafe.Pointer, component uint64, prop uint32, out *Value) int32
	ComponentSetMany         func(ctx unsafe.Pointer, component uint64, props *Prop, count uint32) int32
	ComponentGetMany         func(ctx unsafe.Pointer, component uint64, props *Prop, count uint32) int32
	ComponentReset           func(ctx unsafe.Pointer, component uint64, prop uint32) int32
	ComponentSubscribe       func(ctx unsafe.Pointer, component uint64, classMask uint64, eventID uint32, fn uintptr, user uintptr, out *uint64) int32
	ComponentUnsubscribe     func(ctx unsafe.Pointer, subscription uint64) int32
	ComponentInvoke          func(ctx unsafe.Pointer, component uint64, action uint32, args *Value, argc uint32, result *Value) int32
	ComponentQuery           func(ctx unsafe.Pointer, component uint64, query uint32, args *Value, argc uint32, fn uintptr, user uintptr) int32
	ComponentSetStyle        func(ctx unsafe.Pointer, component uint64, style *Style) int32
	ComponentGetStyle        func(ctx unsafe.Pointer, component uint64, out *Style) int32
	ComponentSetStateStyle   func(ctx unsafe.Pointer, component uint64, state uint32, style *Style) int32
	ComponentGetStateStyle   func(ctx unsafe.Pointer, component uint64, state uint32, out *Style) int32
	ComponentClearStateStyle func(ctx unsafe.Pointer, component uint64, state uint32) int32
	ComponentSetTextStyle    func(ctx unsafe.Pointer, component uint64, style *TextStyle) int32
	ComponentGetTextStyle    func(ctx unsafe.Pointer, component uint64, out *TextStyle) int32
	ComponentSetA11y         func(ctx unsafe.Pointer, component uint64, info *A11yInfo) int32
	ComponentGetA11y         func(ctx unsafe.Pointer, component uint64, out *A11yInfo) int32
	ComponentSetParent       func(ctx unsafe.Pointer, component uint64, parent uint64, index uint32) int32
	ComponentSetDataProvider func(ctx unsafe.Pointer, component uint64, provider *DataProvider) int32
	ComponentGetDataProvider func(ctx unsafe.Pointer, component uint64, out *DataProvider) int32
	ComponentNotifyData      func(ctx unsafe.Pointer, component uint64, start uint32, count uint32) int32

	// 2D property animation.
	AnimationCreate  func(ctx unsafe.Pointer, desc *AnimationDesc, out *uint64) int32
	AnimationDestroy func(ctx unsafe.Pointer, animation uint64) int32
	AnimationPlay    func(ctx unsafe.Pointer, animation uint64) int32
	AnimationPause   func(ctx unsafe.Pointer, animation uint64) int32
	AnimationStop    func(ctx unsafe.Pointer, animation uint64) int32
	AnimationSeek    func(ctx unsafe.Pointer, animation uint64, timeMS uint32) int32
	AnimationGetInfo func(ctx unsafe.Pointer, animation uint64, out *AnimationInfo) int32

	// 3D resource tier (public wenyi_3d.h).
	View3DVersion              func() uint32
	View3DCapabilities         func() uint64
	View3DCameraInit           func(camera *Camera)
	View3DMeshDescInit         func(desc *MeshDesc)
	View3DMaterialDescInit     func(desc *MaterialDesc)
	View3DInstanceDescInit     func(desc *InstanceDesc)
	View3DView3DDescInit       func(desc *View3DDesc)
	View3DMeshCreate           func(ctx unsafe.Pointer, desc *MeshDesc, out *uint64) int32
	View3DMeshDestroy          func(ctx unsafe.Pointer, mesh uint64) int32
	View3DMeshValidate         func(ctx unsafe.Pointer, mesh uint64) int32
	View3DMaterialCreate       func(ctx unsafe.Pointer, desc *MaterialDesc, out *uint64) int32
	View3DMaterialDestroy      func(ctx unsafe.Pointer, material uint64) int32
	View3DMaterialValidate     func(ctx unsafe.Pointer, material uint64) int32
	View3DInstanceCreate       func(ctx unsafe.Pointer, desc *InstanceDesc, out *uint64) int32
	View3DInstanceDestroy      func(ctx unsafe.Pointer, instance uint64) int32
	View3DInstanceValidate     func(ctx unsafe.Pointer, instance uint64) int32
	View3DInstanceSetTransform func(ctx unsafe.Pointer, instance uint64, transform *float32) int32
	View3DInstanceGetTransform func(ctx unsafe.Pointer, instance uint64, outTransform *float32) int32

	// Textures and image nodes.
	TextureCreate   func(ctx unsafe.Pointer, desc *TextureDesc) uint64
	TextureRelease  func(ctx unsafe.Pointer, texture uint64)
	ImageNodeCreate func(ctx unsafe.Pointer, parent uint64, texture uint64, src Rect, fit uint8) uint64
	NodeSetStyle    func(ctx unsafe.Pointer, node uint64, style *Style) int32
	NodeDestroy     func(ctx unsafe.Pointer, node uint64)

	// Canvas and raw scene node helpers.
	CanvasCreate          func(ctx unsafe.Pointer, parent uint64, desc *CanvasDesc) uint64
	NodeSetVisible        func(ctx unsafe.Pointer, node uint64, visible uint8) int32
	CanvasBegin           func(ctx unsafe.Pointer, node uint64) unsafe.Pointer
	CanvasEnd             func(canvas unsafe.Pointer) int32
	CanvasSave            func(canvas unsafe.Pointer) int32
	CanvasRestore         func(canvas unsafe.Pointer) int32
	CanvasSetTransform    func(canvas unsafe.Pointer, transform *float32)
	CanvasConcatTransform func(canvas unsafe.Pointer, transform *float32)
	CanvasTranslate       func(canvas unsafe.Pointer, x, y float32)
	CanvasScale           func(canvas unsafe.Pointer, sx, sy float32)
	CanvasRotate          func(canvas unsafe.Pointer, radians float32)
	CanvasSetOpacity      func(canvas unsafe.Pointer, opacity float32)
	CanvasSetBlend        func(canvas unsafe.Pointer, mode int32)
	CanvasSetBlur         func(canvas unsafe.Pointer, radius float32)
	CanvasSetShadow       func(canvas unsafe.Pointer, offsetX, offsetY, blur float32, color Color)
	CanvasBeginPath       func(canvas unsafe.Pointer)
	CanvasMoveTo          func(canvas unsafe.Pointer, x, y float32)
	CanvasLineTo          func(canvas unsafe.Pointer, x, y float32)
	CanvasQuadTo          func(canvas unsafe.Pointer, cx, cy, x, y float32)
	CanvasCubicTo         func(canvas unsafe.Pointer, c1x, c1y, c2x, c2y, x, y float32)
	CanvasClose           func(canvas unsafe.Pointer)
	CanvasRect            func(canvas unsafe.Pointer, rect Rect, rx, ry float32)
	CanvasCircle          func(canvas unsafe.Pointer, cx, cy, r float32)
	CanvasEllipse         func(canvas unsafe.Pointer, cx, cy, rx, ry float32)
	CanvasFill            func(canvas unsafe.Pointer, color Color, rule int32)
	CanvasFillGradient    func(canvas unsafe.Pointer, gradient *Gradient, rule int32)
	CanvasStroke          func(canvas unsafe.Pointer, stroke *Stroke)
	CanvasClip            func(canvas unsafe.Pointer, rule int32)
	CanvasDrawImage       func(canvas unsafe.Pointer, texture uint64, dst Rect, src Rect, tint Color, filter int32)
	CanvasDrawImageNine   func(canvas unsafe.Pointer, texture uint64, dst Rect, src Rect, insets Insets, tint Color, filter int32)
	CanvasDrawText        func(canvas unsafe.Pointer, utf8 *byte, length uint32, pos Point, style *TextStyle)
}

// Bind resolves every required public symbol from handle and registers typed
// purego callables into a fresh API.
func Bind(handle uintptr) (*API, error) {
	api := &API{}
	var firstErr error
	bindFn := func(name string, ptr any) {
		if firstErr != nil {
			return
		}
		addr, err := LoadSymbol(handle, name)
		if err != nil {
			firstErr = fmt.Errorf("resolve %s: %w", name, err)
			return
		}
		purego.RegisterFunc(ptr, addr)
	}

	bindFn("wy_version", &api.Version)
	bindFn("wy_status_name", &api.StatusName)
	bindFn("wy_error_domain_name", &api.ErrorDomainName)
	bindFn("wy_abi_query", &api.ABIQuery)
	bindFn("wy_abi_check", &api.ABICheck)
	bindFn("wy_abi_supports", &api.ABISupports)
	bindFn("wy_abi_build_id", &api.ABIBuildID)
	bindFn("wy_abi_lock_hash", &api.ABILockHash)
	bindFn("wy_registry_count", &api.RegistryCount)
	bindFn("wy_registry_at", &api.RegistryAt)
	bindFn("wy_registry_get", &api.RegistryGet)

	bindFn("wy_context_create_ex", &api.ContextCreateEx)
	bindFn("wy_context_destroy", &api.ContextDestroy)
	bindFn("wy_context_get_error", &api.ContextGetError)
	bindFn("wy_context_last_error", &api.ContextLastError)
	bindFn("wy_context_clear_error", &api.ContextClearError)
	bindFn("wy_context_commit", &api.ContextCommit)
	bindFn("wy_context_frame", &api.ContextFrame)
	bindFn("wy_context_request_frame", &api.ContextRequestFrame)
	bindFn("wy_context_request_quit", &api.ContextRequestQuit)
	bindFn("wy_context_should_quit", &api.ContextShouldQuit)
	bindFn("wy_context_poll_events", &api.ContextPollEvents)
	bindFn("wy_context_wait_idle", &api.ContextWaitIdle)
	bindFn("wy_context_root", &api.ContextRoot)
	bindFn("wy_context_is_owner_thread", &api.ContextIsOwnerThread)
	bindFn("wy_context_present", &api.ContextPresent)
	bindFn("wy_context_capture_bmp", &api.ContextCaptureBMP)
	bindFn("wy_context_dump_tree", &api.ContextDumpTree)
	bindFn("wy_context_get_scale_info", &api.ContextGetScaleInfo)
	bindFn("wy_context_get_info", &api.ContextGetInfo)
	bindFn("wy_context_get_system_theme", &api.ContextGetSystemTheme)
	bindFn("wy_context_set_ime_area", &api.ContextSetIMEArea)
	bindFn("wy_context_resize", &api.ContextResize)
	bindFn("wy_context_get_page_zoom", &api.ContextGetPageZoom)
	bindFn("wy_context_set_page_zoom", &api.ContextSetPageZoom)
	bindFn("wy_context_get_pinch_zoom", &api.ContextGetPinchZoom)
	bindFn("wy_context_set_pinch_zoom", &api.ContextSetPinchZoom)
	bindFn("wy_context_get_display_count", &api.ContextGetDisplayCount)
	bindFn("wy_context_get_display_info", &api.ContextGetDisplayInfo)
	bindFn("wy_context_get_frame_stats", &api.ContextGetFrameStats)
	bindFn("wy_context_get_present_stats", &api.ContextGetPresentStats)
	bindFn("wy_context_get_damage_rects", &api.ContextGetDamageRects)
	bindFn("wy_context_get_window_count", &api.ContextGetWindowCount)
	bindFn("wy_context_get_window", &api.ContextGetWindow)
	bindFn("wy_context_clipboard_read_text", &api.ContextClipboardReadText)
	bindFn("wy_context_clipboard_write_text", &api.ContextClipboardWriteText)
	bindFn("wy_context_hit_test", &api.ContextHitTest)
	bindFn("wy_context_focus_next", &api.ContextFocusNext)
	bindFn("wy_context_a11y_action", &api.ContextA11yAction)

	bindFn("wy_surface_desc_init", &api.SurfaceDescInit)
	bindFn("wy_surface_create", &api.SurfaceCreate)
	bindFn("wy_surface_create_ex", &api.SurfaceCreateEx)
	bindFn("wy_surface_destroy", &api.SurfaceDestroy)
	bindFn("wy_surface_resize", &api.SurfaceResize)
	bindFn("wy_surface_get_present_mode", &api.SurfaceGetPresentMode)
	bindFn("wy_surface_query_present_mode", &api.SurfaceQueryPresentMode)
	bindFn("wy_present", &api.Present)

	bindFn("wy_context_inject_pointer", &api.ContextInjectPointer)
	bindFn("wy_context_inject_pointer_ex", &api.ContextInjectPointerEx)
	bindFn("wy_context_inject_key", &api.ContextInjectKey)
	bindFn("wy_context_inject_text", &api.ContextInjectText)
	bindFn("wy_context_inject_wheel", &api.ContextInjectWheel)
	bindFn("wy_context_inject_file_drop", &api.ContextInjectFileDrop)

	bindFn("wy_buffer_data", &api.BufferData)
	bindFn("wy_buffer_release", &api.BufferRelease)

	bindFn("wy_window_desc_init", &api.WindowDescInit)
	bindFn("wy_window_create", &api.WindowCreate)
	bindFn("wy_window_destroy", &api.WindowDestroy)
	bindFn("wy_window_show", &api.WindowShow)
	bindFn("wy_window_set_title", &api.WindowSetTitle)
	bindFn("wy_window_pump_events", &api.WindowPumpEvents)
	bindFn("wy_window_context", &api.WindowContext)
	bindFn("wy_window_root", &api.WindowRoot)
	bindFn("wy_window_commit", &api.WindowCommit)
	bindFn("wy_window_frame", &api.WindowFrame)
	bindFn("wy_window_request_frame", &api.WindowRequestFrame)
	bindFn("wy_window_needs_frame", &api.WindowNeedsFrame)
	bindFn("wy_window_present", &api.WindowPresent)
	bindFn("wy_window_capture_bmp", &api.WindowCaptureBMP)
	bindFn("wy_window_dump_tree", &api.WindowDumpTree)
	bindFn("wy_window_request_close", &api.WindowRequestClose)
	bindFn("wy_window_get_metrics", &api.WindowGetMetrics)
	bindFn("wy_window_minimize", &api.WindowMinimize)
	bindFn("wy_window_restore", &api.WindowRestore)
	bindFn("wy_window_maximize", &api.WindowMaximize)
	bindFn("wy_window_resize", &api.WindowResize)
	bindFn("wy_window_focus", &api.WindowFocus)
	bindFn("wy_window_raise", &api.WindowRaise)
	bindFn("wy_window_set_cursor", &api.WindowSetCursor)
	bindFn("wy_window_set_pointer_capture", &api.WindowSetPointerCapture)
	bindFn("wy_window_set_a11y_enabled", &api.WindowSetA11yEnabled)
	bindFn("wy_window_set_parent", &api.WindowSetParent)
	bindFn("wy_window_set_modal", &api.WindowSetModal)
	bindFn("wy_window_set_page_zoom", &api.WindowSetPageZoom)
	bindFn("wy_window_set_pinch_zoom", &api.WindowSetPinchZoom)
	bindFn("wy_window_get_display", &api.WindowGetDisplay)
	bindFn("wy_window_get_scale_info", &api.WindowGetScaleInfo)
	bindFn("wy_window_get_frame_stats", &api.WindowGetFrameStats)
	bindFn("wy_window_get_present_stats", &api.WindowGetPresentStats)
	bindFn("wy_window_get_damage_rects", &api.WindowGetDamageRects)
	bindFn("wy_window_query_present_mode", &api.WindowQueryPresentMode)
	bindFn("wy_window_get_present_mode", &api.WindowGetPresentMode)
	bindFn("wy_window_set_fullscreen", &api.WindowSetFullscreen)
	bindFn("wy_window_set_custom_chrome", &api.WindowSetCustomChrome)
	bindFn("wy_window_get_custom_chrome", &api.WindowGetCustomChrome)
	bindFn("wy_window_chrome_metrics_init", &api.WindowChromeMetricsInit)
	bindFn("wy_window_set_chrome_metrics", &api.WindowSetChromeMetrics)
	bindFn("wy_window_hit_test_chrome", &api.WindowHitTestChrome)
	bindFn("wy_window_begin_drag", &api.WindowBeginDrag)
	bindFn("wy_window_show_system_menu", &api.WindowShowSystemMenu)
	bindFn("wy_window_open_file_dialog", &api.WindowOpenFileDialog)
	bindFn("wy_window_save_file_dialog", &api.WindowSaveFileDialog)
	bindFn("wy_window_show_message_dialog", &api.WindowShowMessageDialog)

	bindFn("wy_text_measure", &api.TextMeasure)
	bindFn("wy_text_offset_at", &api.TextOffsetAt)
	bindFn("wy_text_caret_at", &api.TextCaretAt)

	bindFn("wy_font_default", &api.FontDefault)
	bindFn("wy_font_load", &api.FontLoad)
	bindFn("wy_font_release", &api.FontRelease)

	bindFn("wy_app_create", &api.AppCreate)
	bindFn("wy_app_destroy", &api.AppDestroy)
	bindFn("wy_app_pump_tasks", &api.AppPumpTasks)
	bindFn("wy_app_pump_messages", &api.AppPumpMessages)

	bindFn("wy_component_create", &api.ComponentCreate)
	bindFn("wy_component_destroy", &api.ComponentDestroy)
	bindFn("wy_component_is_valid", &api.ComponentIsValid)
	bindFn("wy_component_get_info", &api.ComponentGetInfo)
	bindFn("wy_component_set", &api.ComponentSet)
	bindFn("wy_component_get", &api.ComponentGet)
	bindFn("wy_component_set_many", &api.ComponentSetMany)
	bindFn("wy_component_get_many", &api.ComponentGetMany)
	bindFn("wy_component_reset", &api.ComponentReset)
	bindFn("wy_component_subscribe", &api.ComponentSubscribe)
	bindFn("wy_component_unsubscribe", &api.ComponentUnsubscribe)
	bindFn("wy_component_invoke", &api.ComponentInvoke)
	bindFn("wy_component_query", &api.ComponentQuery)
	bindFn("wy_component_set_style", &api.ComponentSetStyle)
	bindFn("wy_component_get_style", &api.ComponentGetStyle)
	bindFn("wy_component_set_state_style", &api.ComponentSetStateStyle)
	bindFn("wy_component_get_state_style", &api.ComponentGetStateStyle)
	bindFn("wy_component_clear_state_style", &api.ComponentClearStateStyle)
	bindFn("wy_component_set_text_style", &api.ComponentSetTextStyle)
	bindFn("wy_component_get_text_style", &api.ComponentGetTextStyle)
	bindFn("wy_component_set_a11y", &api.ComponentSetA11y)
	bindFn("wy_component_get_a11y", &api.ComponentGetA11y)
	bindFn("wy_component_set_parent", &api.ComponentSetParent)
	bindFn("wy_component_set_data_provider", &api.ComponentSetDataProvider)
	bindFn("wy_component_get_data_provider", &api.ComponentGetDataProvider)
	bindFn("wy_component_notify_data", &api.ComponentNotifyData)

	bindFn("wy_animation_create", &api.AnimationCreate)
	bindFn("wy_animation_destroy", &api.AnimationDestroy)
	bindFn("wy_animation_play", &api.AnimationPlay)
	bindFn("wy_animation_pause", &api.AnimationPause)
	bindFn("wy_animation_stop", &api.AnimationStop)
	bindFn("wy_animation_seek", &api.AnimationSeek)
	bindFn("wy_animation_get_info", &api.AnimationGetInfo)

	bindFn("wy3d_version", &api.View3DVersion)
	bindFn("wy3d_capabilities", &api.View3DCapabilities)
	bindFn("wy3d_camera_init", &api.View3DCameraInit)
	bindFn("wy3d_mesh_desc_init", &api.View3DMeshDescInit)
	bindFn("wy3d_material_desc_init", &api.View3DMaterialDescInit)
	bindFn("wy3d_instance_desc_init", &api.View3DInstanceDescInit)
	bindFn("wy3d_view3d_desc_init", &api.View3DView3DDescInit)
	bindFn("wy3d_mesh_create", &api.View3DMeshCreate)
	bindFn("wy3d_mesh_destroy", &api.View3DMeshDestroy)
	bindFn("wy3d_mesh_validate", &api.View3DMeshValidate)
	bindFn("wy3d_material_create", &api.View3DMaterialCreate)
	bindFn("wy3d_material_destroy", &api.View3DMaterialDestroy)
	bindFn("wy3d_material_validate", &api.View3DMaterialValidate)
	bindFn("wy3d_instance_create", &api.View3DInstanceCreate)
	bindFn("wy3d_instance_destroy", &api.View3DInstanceDestroy)
	bindFn("wy3d_instance_validate", &api.View3DInstanceValidate)
	bindFn("wy3d_instance_set_transform", &api.View3DInstanceSetTransform)
	bindFn("wy3d_instance_get_transform", &api.View3DInstanceGetTransform)

	bindFn("wy_texture_create", &api.TextureCreate)
	bindFn("wy_texture_release", &api.TextureRelease)
	bindFn("wy_image_node_create", &api.ImageNodeCreate)
	bindFn("wy_node_set_style", &api.NodeSetStyle)
	bindFn("wy_node_destroy", &api.NodeDestroy)

	bindFn("wy_canvas_create", &api.CanvasCreate)
	bindFn("wy_node_set_visible", &api.NodeSetVisible)
	bindFn("wy_canvas_begin", &api.CanvasBegin)
	bindFn("wy_canvas_end", &api.CanvasEnd)
	bindFn("wy_canvas_save", &api.CanvasSave)
	bindFn("wy_canvas_restore", &api.CanvasRestore)
	bindFn("wy_canvas_set_transform", &api.CanvasSetTransform)
	bindFn("wy_canvas_concat_transform", &api.CanvasConcatTransform)
	bindFn("wy_canvas_translate", &api.CanvasTranslate)
	bindFn("wy_canvas_scale", &api.CanvasScale)
	bindFn("wy_canvas_rotate", &api.CanvasRotate)
	bindFn("wy_canvas_set_opacity", &api.CanvasSetOpacity)
	bindFn("wy_canvas_set_blend", &api.CanvasSetBlend)
	bindFn("wy_canvas_set_blur", &api.CanvasSetBlur)
	bindFn("wy_canvas_set_shadow", &api.CanvasSetShadow)
	bindFn("wy_canvas_begin_path", &api.CanvasBeginPath)
	bindFn("wy_canvas_move_to", &api.CanvasMoveTo)
	bindFn("wy_canvas_line_to", &api.CanvasLineTo)
	bindFn("wy_canvas_quad_to", &api.CanvasQuadTo)
	bindFn("wy_canvas_cubic_to", &api.CanvasCubicTo)
	bindFn("wy_canvas_close", &api.CanvasClose)
	bindFn("wy_canvas_rect", &api.CanvasRect)
	bindFn("wy_canvas_circle", &api.CanvasCircle)
	bindFn("wy_canvas_ellipse", &api.CanvasEllipse)
	bindFn("wy_canvas_fill", &api.CanvasFill)
	bindFn("wy_canvas_fill_gradient", &api.CanvasFillGradient)
	bindFn("wy_canvas_stroke", &api.CanvasStroke)
	bindFn("wy_canvas_clip", &api.CanvasClip)
	bindFn("wy_canvas_draw_image", &api.CanvasDrawImage)
	bindFn("wy_canvas_draw_image_nine", &api.CanvasDrawImageNine)
	bindFn("wy_canvas_draw_text", &api.CanvasDrawText)

	bindAppRuntime(api, bindFn)
	bindDiagnostics(api, bindFn)

	if firstErr != nil {
		return nil, firstErr
	}
	return api, nil
}
