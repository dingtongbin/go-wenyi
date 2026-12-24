// SPDX-License-Identifier: Apache-2.0

package cabi

import "unsafe"

// Diagnostics constants from include/wenyi/wenyi.h and
// include/wenyi/wenyi_diagnostics.h.
const (
	DebugLayout   uint32 = 1 << 0
	DebugPaint    uint32 = 1 << 1
	DebugTiles    uint32 = 1 << 2
	DebugEvents   uint32 = 1 << 3
	DebugOverdraw uint32 = 1 << 4

	DiagnosticsSchemaVersion uint32 = 1
	DebugProtocolVersion     uint32 = 1

	// Extended tree dump flags (WY_TREE_DUMP_*).
	TreeDumpPretty  uint32 = 1 << 0
	TreeDumpSummary uint32 = 1 << 1
)

// Node kind values (wy_node_kind) used by wy_tree_dump_desc.kind_mask.
const (
	NodeKindBox    uint32 = 0
	NodeKindText   uint32 = 1
	NodeKindCanvas uint32 = 2
	NodeKindImage  uint32 = 3
	NodeKindView3D uint32 = 4
)

// Core diagnostics snapshot categories (wy_diag_core_category).
const (
	DiagCoreScene       uint32 = 0
	DiagCoreStyle       uint32 = 1
	DiagCoreLayout      uint32 = 2
	DiagCoreDisplay     uint32 = 3
	DiagCoreFocus       uint32 = 4
	DiagCoreHover       uint32 = 5
	DiagCoreScroll      uint32 = 6
	DiagCoreHitTest     uint32 = 7
	DiagCoreInput       uint32 = 8
	DiagCoreA11y        uint32 = 9
	DiagCoreWindow      uint32 = 10
	DiagCoreDPI         uint32 = 11
	DiagCorePresent     uint32 = 12
	DiagCorePerformance uint32 = 13
	DiagCoreMemory      uint32 = 14
	DiagCoreThreads     uint32 = 15
	DiagCoreErrors      uint32 = 16
	DiagCoreAutomation  uint32 = 17
	// Overlay layer stack, open/z order, placement, focus restore and dismissal.
	DiagCoreOverlay uint32 = 18
	// Frame-need reasons, active time-based motion and reduced motion.
	DiagCoreMotion uint32 = 19
)

// Runtime diagnostics snapshot categories (wy_diag_runtime_category).
const (
	DiagRuntimeStores     uint32 = 0
	DiagRuntimeSelectors  uint32 = 1
	DiagRuntimeBindings   uint32 = 2
	DiagRuntimeComponents uint32 = 3
	DiagRuntimePages      uint32 = 4
	DiagRuntimeRouter     uint32 = 5
	DiagRuntimeWindows    uint32 = 6
	DiagRuntimeMessages   uint32 = 7
	DiagRuntimeTasks      uint32 = 8
)

// Diagnostics wait conditions (wy_diag_wait_condition).
const (
	DiagWaitSettled     uint32 = 0
	DiagWaitLayout      uint32 = 1
	DiagWaitPaint       uint32 = 2
	DiagWaitTransaction uint32 = 3
	DiagWaitRoute       uint32 = 4
	DiagWaitMessages    uint32 = 5
	DiagWaitTasks       uint32 = 6
	DiagWaitPredicate   uint32 = 7
)

// Bundle flags and snapshot flags (WY_DIAG_BUNDLE_* / WY_DIAG_SNAPSHOT_*).
const (
	DiagBundleIncludeStoreValues uint32 = 1 << 0
	DiagBundleNoCapture          uint32 = 1 << 1
	DiagBundleIncludeInputText   uint32 = 1 << 2
	DiagBundleIncludeRecording   uint32 = 1 << 3
	DiagBundleStrictRedaction    uint32 = 1 << 4
	DiagSnapshotStrictRedaction  uint32 = 1 << 0
)

// Live redaction modes (WY_DIAG_REDACTION_*).
const (
	DiagRedactionDefault uint32 = 0
	DiagRedactionStrict  uint32 = 1
)

// Value sensitivity targets (WY_DIAG_SENSITIVE_*).
const (
	DiagSensitiveStoreField       uint32 = 0
	DiagSensitiveSelector         uint32 = 1
	DiagSensitiveBinding          uint32 = 2
	DiagSensitiveComponentProp    uint32 = 3
	DiagSensitiveComponentState   uint32 = 4
	DiagSensitiveComponentContext uint32 = 5
)

// AutomationQueryDesc is wy_automation_query_desc.
type AutomationQueryDesc struct {
	StructSize   uint32
	Flags        uint32
	AutomationID *byte
	Role         *byte
	Name         *byte
	Limit        uint32
	Reserved     uint32
}

// DiffDesc is wy_diff_desc.
type DiffDesc struct {
	StructSize  uint32
	Flags       uint32
	BeforeJSON  *byte
	BeforeSize  uint32
	AfterJSON   *byte
	AfterSize   uint32
	IgnorePaths **byte
	IgnoreCount uint32
	Reserved    uint32
}

// CrashInfo is wy_diag_crash_info.
type CrashInfo struct {
	StructSize uint32
	Flags      uint32
	Code       int32
	ThreadID   uint32
	Address    uint64
	MaxFrames  uint32
	Reserved   uint32
}

// TreeDumpDesc is wy_tree_dump_desc (48 bytes). All fields mirror the public
// C record; zero values select the compact full-tree dump.
type TreeDumpDesc struct {
	StructSize      uint32
	Flags           uint32
	Node            uint64
	DebugName       *byte
	DebugNamePrefix *byte
	KindMask        uint32
	Indent          uint32
	Reserved        uint32
}

// TreeDumpDescMinSize mirrors WY_TREE_DUMP_DESC_MIN_SIZE.
const TreeDumpDescMinSize uint32 = 48

// Sizes of diagnostics public C records, computed from the Go definitions.
var (
	SizeofAutomationQueryDesc = uint32(unsafe.Sizeof(AutomationQueryDesc{}))
	SizeofDiffDesc            = uint32(unsafe.Sizeof(DiffDesc{}))
	SizeofCrashInfo           = uint32(unsafe.Sizeof(CrashInfo{}))
	SizeofTreeDumpDesc        = uint32(unsafe.Sizeof(TreeDumpDesc{}))
)

// DiagnosticsAPI holds purego bindings for the public wenyi_diagnostics.h
// tier. It is embedded in API so callers use api.ContextSnapshotJSON and so on.
type DiagnosticsAPI struct {
	// Deterministic input injection additions (text/IME/file-drop/pointer
	// helpers already bound on API).
	ContextInjectTextEditing    func(ctx unsafe.Pointer, utf8 *byte, length uint32, selectionStart int32, selectionEnd int32, compositionStart int32, compositionEnd int32) int32
	ContextInjectTextCandidates func(ctx unsafe.Pointer, candidates **byte, candidateCount uint32, selectedCandidate int32) int32

	// Synchronous in-memory capture, image access/diff and extended tree dumps.
	ContextCapture    func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	WindowCapture     func(window unsafe.Pointer, out *unsafe.Pointer) int32
	ImageData         func(image unsafe.Pointer, width, height, stride *uint32) *byte
	ImageSaveBMP      func(image unsafe.Pointer, path *byte) int32
	ImageRelease      func(image unsafe.Pointer)
	ImageDiffJSON     func(before, after unsafe.Pointer, tolerance uint32, out *unsafe.Pointer) int32
	ContextDumpTreeEx func(ctx unsafe.Pointer, desc *TreeDumpDesc, out *unsafe.Pointer) int32
	WindowDumpTreeEx  func(window unsafe.Pointer, desc *TreeDumpDesc, out *unsafe.Pointer) int32

	// Tree/a11y/display-list/font-provider/event dumps.
	ContextDumpFontProvider func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	ContextDumpDisplayList  func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	ContextDumpA11y         func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	ContextDumpEvents       func(ctx unsafe.Pointer, out *unsafe.Pointer) int32
	WindowDumpDisplayList   func(window unsafe.Pointer, out *unsafe.Pointer) int32
	WindowDumpA11y          func(window unsafe.Pointer, out *unsafe.Pointer) int32
	ContextClearEvents      func(ctx unsafe.Pointer)
	ContextSetDebugFlags    func(ctx unsafe.Pointer, flags uint32)
	ContextGetDebugFlags    func(ctx unsafe.Pointer) uint32

	// Deterministic replay.
	ContextReplayEvents func(ctx unsafe.Pointer, path *byte) int32
	ContextReplayJSONL  func(ctx unsafe.Pointer, jsonl *byte, size uint32, flags uint32, out *unsafe.Pointer) int32

	// Versioned diagnostics data plane.
	DiagnosticsSchemaVersion func() uint32
	DiagnosticsInfoJSON      func(out *unsafe.Pointer) int32
	ContextSnapshotJSON      func(ctx unsafe.Pointer, category uint32, flags uint32, out *unsafe.Pointer) int32
	ContextHitTestJSON       func(ctx unsafe.Pointer, x, y float32, out *unsafe.Pointer) int32
	AppSnapshotJSON          func(app unsafe.Pointer, category uint32, out *unsafe.Pointer) int32
	AppSnapshotJSONEx        func(app unsafe.Pointer, category uint32, flags uint32, out *unsafe.Pointer) int32

	// Semantic automation.
	ContextAutomationQueryJSON  func(ctx unsafe.Pointer, query *AutomationQueryDesc, out *unsafe.Pointer) int32
	ContextAutomationInvokeJSON func(ctx unsafe.Pointer, automationID *byte, action uint32, value *Value, out *unsafe.Pointer) int32

	// Condition-based waits.
	ContextWaitFor func(ctx unsafe.Pointer, condition uint32, timeoutMS uint32) int32
	AppWaitFor     func(app unsafe.Pointer, condition uint32, predicate uintptr, user uintptr, timeoutMS uint32) int32

	// Debug control protocol and JSONL replay.
	ContextDebugCommandJSON func(ctx unsafe.Pointer, commandJSON *byte, size uint32, out *unsafe.Pointer) int32
	AppDebugCommandJSON     func(app unsafe.Pointer, commandJSON *byte, size uint32, out *unsafe.Pointer) int32

	// Diff, stack, error context, bundles, redaction and crash helpers.
	DiagnosticsDiffJSON              func(desc *DiffDesc, out *unsafe.Pointer) int32
	DiagnosticsBMPDiffJSON           func(beforePath *byte, afterPath *byte, tolerance uint32, out *unsafe.Pointer) int32
	DiagnosticsStackJSON             func(maxFrames uint32, out *unsafe.Pointer) int32
	DiagnosticsErrorContextJSON      func(ctx unsafe.Pointer, app unsafe.Pointer, out *unsafe.Pointer) int32
	DiagnosticsBundleWrite           func(ctx unsafe.Pointer, app unsafe.Pointer, directory *byte, flags uint32, out *unsafe.Pointer) int32
	DiagnosticsSetRedactionMode      func(ctx unsafe.Pointer, mode uint32) int32
	DiagnosticsGetRedactionMode      func(ctx unsafe.Pointer, outMode *uint32) int32
	DiagnosticsSetValueSensitivity   func(app unsafe.Pointer, target uint32, id uint64, key uint64, secret uint32) int32
	DiagnosticsInstallCrashHandler   func(directory *byte, flags uint32) int32
	DiagnosticsUninstallCrashHandler func() int32
	DiagnosticsCrashContextJSON      func(info *CrashInfo, out *unsafe.Pointer) int32
}

// bindDiagnostics resolves every public wenyi_diagnostics.h symbol used by the
// Go binding.
func bindDiagnostics(api *API, bindFn func(name string, ptr any)) {
	bindFn("wy_context_inject_text_editing", &api.ContextInjectTextEditing)
	bindFn("wy_context_inject_text_candidates", &api.ContextInjectTextCandidates)
	bindFn("wy_context_capture", &api.ContextCapture)
	bindFn("wy_window_capture", &api.WindowCapture)
	bindFn("wy_image_data", &api.ImageData)
	bindFn("wy_image_save_bmp", &api.ImageSaveBMP)
	bindFn("wy_image_release", &api.ImageRelease)
	bindFn("wy_image_diff_json", &api.ImageDiffJSON)
	bindFn("wy_context_dump_tree_ex", &api.ContextDumpTreeEx)
	bindFn("wy_window_dump_tree_ex", &api.WindowDumpTreeEx)
	bindFn("wy_context_dump_font_provider", &api.ContextDumpFontProvider)
	bindFn("wy_context_dump_display_list", &api.ContextDumpDisplayList)
	bindFn("wy_context_dump_a11y", &api.ContextDumpA11y)
	bindFn("wy_context_dump_events", &api.ContextDumpEvents)
	bindFn("wy_window_dump_display_list", &api.WindowDumpDisplayList)
	bindFn("wy_window_dump_a11y", &api.WindowDumpA11y)
	bindFn("wy_context_clear_events", &api.ContextClearEvents)
	bindFn("wy_context_set_debug_flags", &api.ContextSetDebugFlags)
	bindFn("wy_context_get_debug_flags", &api.ContextGetDebugFlags)

	bindFn("wy_context_replay_events", &api.ContextReplayEvents)
	bindFn("wy_context_replay_jsonl", &api.ContextReplayJSONL)

	bindFn("wy_diagnostics_schema_version", &api.DiagnosticsSchemaVersion)
	bindFn("wy_diagnostics_info_json", &api.DiagnosticsInfoJSON)
	bindFn("wy_context_snapshot_json", &api.ContextSnapshotJSON)
	bindFn("wy_context_hit_test_json", &api.ContextHitTestJSON)
	bindFn("wy_app_snapshot_json", &api.AppSnapshotJSON)
	bindFn("wy_app_snapshot_json_ex", &api.AppSnapshotJSONEx)

	bindFn("wy_context_automation_query_json", &api.ContextAutomationQueryJSON)
	bindFn("wy_context_automation_invoke_json", &api.ContextAutomationInvokeJSON)

	bindFn("wy_context_wait_for", &api.ContextWaitFor)
	bindFn("wy_app_wait_for", &api.AppWaitFor)

	bindFn("wy_context_debug_command_json", &api.ContextDebugCommandJSON)
	bindFn("wy_app_debug_command_json", &api.AppDebugCommandJSON)

	bindFn("wy_diagnostics_diff_json", &api.DiagnosticsDiffJSON)
	bindFn("wy_diagnostics_bmp_diff_json", &api.DiagnosticsBMPDiffJSON)
	bindFn("wy_diagnostics_stack_json", &api.DiagnosticsStackJSON)
	bindFn("wy_diagnostics_error_context_json", &api.DiagnosticsErrorContextJSON)
	bindFn("wy_diagnostics_bundle_write", &api.DiagnosticsBundleWrite)
	bindFn("wy_diagnostics_set_redaction_mode", &api.DiagnosticsSetRedactionMode)
	bindFn("wy_diagnostics_get_redaction_mode", &api.DiagnosticsGetRedactionMode)
	bindFn("wy_diagnostics_set_value_sensitivity", &api.DiagnosticsSetValueSensitivity)
	bindFn("wy_diagnostics_install_crash_handler", &api.DiagnosticsInstallCrashHandler)
	bindFn("wy_diagnostics_uninstall_crash_handler", &api.DiagnosticsUninstallCrashHandler)
	bindFn("wy_diagnostics_crash_context_json", &api.DiagnosticsCrashContextJSON)
}
