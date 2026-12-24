// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"runtime"
	"sync"
	"time"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Debug overlay flag bits (WY_DEBUG_*). They are passed to SetDebugFlags and
// returned by DebugFlags; overlays are zero-overhead when cleared.
const (
	DebugLayout   uint32 = cabi.DebugLayout
	DebugPaint    uint32 = cabi.DebugPaint
	DebugTiles    uint32 = cabi.DebugTiles
	DebugEvents   uint32 = cabi.DebugEvents
	DebugOverdraw uint32 = cabi.DebugOverdraw
)

// DiagSchemaVersion is the versioned diagnostics data-plane schema version
// (WY_DIAGNOSTICS_SCHEMA_VERSION).
const DiagSchemaVersion uint32 = cabi.DiagnosticsSchemaVersion

// DiagCoreCategory selects one core snapshot category (wy_diag_core_category).
type DiagCoreCategory uint32

const (
	DiagCoreScene       DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreScene)
	DiagCoreStyle       DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreStyle)
	DiagCoreLayout      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreLayout)
	DiagCoreDisplay     DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreDisplay)
	DiagCoreFocus       DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreFocus)
	DiagCoreHover       DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreHover)
	DiagCoreScroll      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreScroll)
	DiagCoreHitTest     DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreHitTest)
	DiagCoreInput       DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreInput)
	DiagCoreA11y        DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreA11y)
	DiagCoreWindow      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreWindow)
	DiagCoreDPI         DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreDPI)
	DiagCorePresent     DiagCoreCategory = DiagCoreCategory(cabi.DiagCorePresent)
	DiagCorePerformance DiagCoreCategory = DiagCoreCategory(cabi.DiagCorePerformance)
	DiagCoreMemory      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreMemory)
	DiagCoreThreads     DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreThreads)
	DiagCoreErrors      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreErrors)
	DiagCoreAutomation  DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreAutomation)
	DiagCoreOverlay     DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreOverlay)
	DiagCoreMotion      DiagCoreCategory = DiagCoreCategory(cabi.DiagCoreMotion)
)

// DiagRuntimeCategory selects one application-runtime snapshot category
// (wy_diag_runtime_category).
type DiagRuntimeCategory uint32

const (
	DiagRuntimeStores     DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeStores)
	DiagRuntimeSelectors  DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeSelectors)
	DiagRuntimeBindings   DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeBindings)
	DiagRuntimeComponents DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeComponents)
	DiagRuntimePages      DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimePages)
	DiagRuntimeRouter     DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeRouter)
	DiagRuntimeWindows    DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeWindows)
	DiagRuntimeMessages   DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeMessages)
	DiagRuntimeTasks      DiagRuntimeCategory = DiagRuntimeCategory(cabi.DiagRuntimeTasks)
)

// DiagWaitCondition selects an owner-thread wait condition
// (wy_diag_wait_condition).
type DiagWaitCondition uint32

const (
	DiagWaitSettled     DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitSettled)
	DiagWaitLayout      DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitLayout)
	DiagWaitPaint       DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitPaint)
	DiagWaitTransaction DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitTransaction)
	DiagWaitRoute       DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitRoute)
	DiagWaitMessages    DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitMessages)
	DiagWaitTasks       DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitTasks)
	DiagWaitPredicate   DiagWaitCondition = DiagWaitCondition(cabi.DiagWaitPredicate)
)

// Snapshot and bundle flag bits.
const (
	DiagSnapshotStrictRedaction  uint32 = cabi.DiagSnapshotStrictRedaction
	DiagBundleIncludeStoreValues uint32 = cabi.DiagBundleIncludeStoreValues
	DiagBundleNoCapture          uint32 = cabi.DiagBundleNoCapture
	DiagBundleIncludeInputText   uint32 = cabi.DiagBundleIncludeInputText
	DiagBundleIncludeRecording   uint32 = cabi.DiagBundleIncludeRecording
	DiagBundleStrictRedaction    uint32 = cabi.DiagBundleStrictRedaction
)

// DiagRedactionMode is the live context-wide redaction mode
// (WY_DIAG_REDACTION_*).
type DiagRedactionMode uint32

const (
	DiagRedactionDefault DiagRedactionMode = DiagRedactionMode(cabi.DiagRedactionDefault)
	DiagRedactionStrict  DiagRedactionMode = DiagRedactionMode(cabi.DiagRedactionStrict)
)

// DiagSensitivityTarget selects the application-runtime value target annotated
// by Runtime.SetValueSensitivity (WY_DIAG_SENSITIVE_*).
type DiagSensitivityTarget uint32

const (
	DiagSensitiveStoreField       DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveStoreField)
	DiagSensitiveSelector         DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveSelector)
	DiagSensitiveBinding          DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveBinding)
	DiagSensitiveComponentProp    DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveComponentProp)
	DiagSensitiveComponentState   DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveComponentState)
	DiagSensitiveComponentContext DiagSensitivityTarget = DiagSensitivityTarget(cabi.DiagSensitiveComponentContext)
)

// AutomationQuery filters a semantic automation lookup. Empty fields and zero
// Limit are wildcards/limits resolved by the native runtime (Limit 0 uses the
// diagnostics item limit). Role matches case-insensitively against the
// normalized accessibility role or component type name; Name is an exact
// UTF-8 match.
type AutomationQuery struct {
	AutomationID string
	Role         string
	Name         string
	Limit        uint32
}

// CrashInfo describes one native crash-context document request. MaxFrames 0
// uses the native default (32, capped at 128).
type CrashInfo struct {
	Code      int32
	ThreadID  uint32
	Address   uint64
	MaxFrames uint32
}

// diagnosticResult copies and releases a wy_buffer pair returned by a
// diagnostics call. errFor converts a non-OK status into a structured error;
// nil uses a plain status error.
func diagnosticResult(api *cabi.API, op string, status int32, buffer unsafe.Pointer, errFor func(int32) error) (string, error) {
	if status != cabi.OK {
		if buffer != nil {
			api.BufferRelease(buffer)
		}
		if errFor != nil {
			return "", errFor(status)
		}
		return "", statusError(op, status)
	}
	if buffer == nil {
		return "", &Error{Op: op, Status: StatusInvalidState, Message: "diagnostic call produced no output buffer"}
	}
	var size uint32
	data := api.BufferData(buffer, &size)
	runtime.KeepAlive(&size)
	var result string
	if data != nil && size != 0 {
		result = cStringN(data, size)
	}
	api.BufferRelease(buffer)
	return result, nil
}

func contextDiagnosticError(ctx unsafe.Pointer, op string) func(int32) error {
	return func(status int32) error { return contextError(ctx, op, status) }
}

func cArgSize(op string, s string) (uint32, error) {
	if uint64(len(s)) > uint64(^uint32(0)) {
		return 0, &Error{Op: op, Status: StatusLimit, Message: "argument exceeds the C ABI uint32 size limit"}
	}
	return uint32(len(s)), nil
}

func timeoutMillis(op string, timeout time.Duration) (uint32, error) {
	if timeout < 0 {
		return 0, &Error{Op: op, Status: StatusInvalidArgument, Message: "timeout must not be negative"}
	}
	if timeout == 0 {
		return 0, nil
	}
	const maxMillis = time.Duration(^uint32(0)) * time.Millisecond
	if timeout >= maxMillis {
		return ^uint32(0), nil
	}
	ms := (timeout + time.Millisecond - 1) / time.Millisecond
	return uint32(ms), nil
}

func (a *App) diagnosticContext(op string) (*cabi.API, unsafe.Pointer, error) {
	if !a.alive() {
		return nil, nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, nil, err
	}
	return a.api, a.ctx, nil
}

func (w *Window) diagnosticContext(op string) (*cabi.API, unsafe.Pointer, error) {
	if !w.valid() {
		return nil, nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, nil, err
	}
	return w.api, w.ctx, nil
}

func dumpDiagnosticBuffer(api *cabi.API, ctx unsafe.Pointer, op string, call func(out *unsafe.Pointer) int32) (string, error) {
	var buffer unsafe.Pointer
	status := call(&buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, contextDiagnosticError(ctx, op))
}

func contextSnapshotJSON(api *cabi.API, ctx unsafe.Pointer, op string, category uint32, flags uint32) (string, error) {
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextSnapshotJSON(ctx, category, flags, out)
	})
}

func contextHitTestJSON(api *cabi.API, ctx unsafe.Pointer, op string, x, y float32) (string, error) {
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) || math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "hit-test coordinates must be finite"}
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextHitTestJSON(ctx, x, y, out)
	})
}

func contextAutomationQueryJSON(api *cabi.API, ctx unsafe.Pointer, op string, query AutomationQuery) (string, error) {
	desc := cabi.AutomationQueryDesc{
		StructSize: cabi.SizeofAutomationQueryDesc,
		Limit:      query.Limit,
	}
	var idPtr *byte
	var idBuf []byte
	if query.AutomationID != "" {
		idPtr, idBuf = cstr(query.AutomationID)
		desc.AutomationID = idPtr
	}
	var rolePtr *byte
	var roleBuf []byte
	if query.Role != "" {
		rolePtr, roleBuf = cstr(query.Role)
		desc.Role = rolePtr
	}
	var namePtr *byte
	var nameBuf []byte
	if query.Name != "" {
		namePtr, nameBuf = cstr(query.Name)
		desc.Name = namePtr
	}
	var buffer unsafe.Pointer
	status := api.ContextAutomationQueryJSON(ctx, &desc, &buffer)
	runtime.KeepAlive(&desc)
	runtime.KeepAlive(&buffer)
	runtime.KeepAlive(idPtr)
	runtime.KeepAlive(idBuf)
	runtime.KeepAlive(rolePtr)
	runtime.KeepAlive(roleBuf)
	runtime.KeepAlive(namePtr)
	runtime.KeepAlive(nameBuf)
	return diagnosticResult(api, op, status, buffer, contextDiagnosticError(ctx, op))
}

func contextAutomationInvokeJSON(api *cabi.API, ctx unsafe.Pointer, op string, automationID string, action Action, value *Value) (string, error) {
	if automationID == "" {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "automation id must not be empty"}
	}
	idPtr, idBuf := cstr(automationID)
	var valuePtr *cabi.Value
	var encoded encodedValue
	if value != nil {
		encoded = encodeValue(*value)
		valuePtr = &encoded.raw
	}
	var buffer unsafe.Pointer
	status := api.ContextAutomationInvokeJSON(ctx, idPtr, uint32(action), valuePtr, &buffer)
	runtime.KeepAlive(idPtr)
	runtime.KeepAlive(idBuf)
	runtime.KeepAlive(&encoded)
	runtime.KeepAlive(encoded.keep)
	runtime.KeepAlive(valuePtr)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, contextDiagnosticError(ctx, op))
}

func contextDebugCommandJSON(api *cabi.API, ctx unsafe.Pointer, op string, command string) (string, error) {
	size, err := cArgSize(op, command)
	if err != nil {
		return "", err
	}
	ptr, buf := cstr(command)
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		status := api.ContextDebugCommandJSON(ctx, ptr, size, out)
		runtime.KeepAlive(ptr)
		runtime.KeepAlive(buf)
		return status
	})
}

func contextReplayJSONL(api *cabi.API, ctx unsafe.Pointer, op string, jsonl string) (string, error) {
	size, err := cArgSize(op, jsonl)
	if err != nil {
		return "", err
	}
	ptr, buf := cstr(jsonl)
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		status := api.ContextReplayJSONL(ctx, ptr, size, 0, out)
		runtime.KeepAlive(ptr)
		runtime.KeepAlive(buf)
		return status
	})
}

func contextWaitFor(api *cabi.API, ctx unsafe.Pointer, op string, condition DiagWaitCondition, timeout time.Duration) error {
	ms, err := timeoutMillis(op, timeout)
	if err != nil {
		return err
	}
	status := api.ContextWaitFor(ctx, uint32(condition), ms)
	return opError(ctx, op, status)
}

func appWaitFor(api *cabi.API, app unsafe.Pointer, op string, condition DiagWaitCondition, predicate uintptr, user uintptr, timeout time.Duration, errFor func(int32) error) error {
	ms, err := timeoutMillis(op, timeout)
	if err != nil {
		return err
	}
	status := api.AppWaitFor(app, uint32(condition), predicate, user, ms)
	if status == cabi.OK {
		return nil
	}
	if errFor != nil {
		return errFor(status)
	}
	return statusError(op, status)
}

// DumpDisplayListJSON returns the current scene display-list JSON for the app
// context. It does not mutate layout, paint or input state. Owner-thread only.
func (a *App) DumpDisplayListJSON() (string, error) {
	const op = "App.DumpDisplayListJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextDumpDisplayList(ctx, out)
	})
}

// DumpA11yJSON returns the accessibility tree JSON for the app context.
func (a *App) DumpA11yJSON() (string, error) {
	const op = "App.DumpA11yJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextDumpA11y(ctx, out)
	})
}

// DumpEventsJSON returns the recorded deterministic input-event trace JSON.
func (a *App) DumpEventsJSON() (string, error) {
	const op = "App.DumpEventsJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextDumpEvents(ctx, out)
	})
}

// DumpFontProviderJSON returns the active font-provider diagnostic JSON.
func (a *App) DumpFontProviderJSON() (string, error) {
	const op = "App.DumpFontProviderJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextDumpFontProvider(ctx, out)
	})
}

// ClearEvents clears the recorded deterministic input-event trace.
func (a *App) ClearEvents() error {
	const op = "App.ClearEvents"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return err
	}
	api.ContextClearEvents(ctx)
	return nil
}

// SetDebugFlags sets the native debug overlay flags (DebugLayout, DebugPaint,
// DebugTiles, DebugEvents, DebugOverdraw).
func (a *App) SetDebugFlags(flags uint32) error {
	const op = "App.SetDebugFlags"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return err
	}
	api.ContextSetDebugFlags(ctx, flags)
	return nil
}

// DebugFlags returns the native debug overlay flags.
func (a *App) DebugFlags() (uint32, error) {
	const op = "App.DebugFlags"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return 0, err
	}
	return api.ContextGetDebugFlags(ctx), nil
}

// SnapshotJSON returns one schema-1 core snapshot category as a JSON document.
// flags may be 0 or DiagSnapshotStrictRedaction; the query is read-only and
// does not commit, lay out or paint. Owner-thread only.
func (a *App) SnapshotJSON(category DiagCoreCategory, flags uint32) (string, error) {
	const op = "App.SnapshotJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextSnapshotJSON(api, ctx, op, uint32(category), flags)
}

// HitTestJSON runs an explicit read-only hit test at logical coordinates (x, y)
// without changing hover, focus, input recording or paint state.
func (a *App) HitTestJSON(x, y float32) (string, error) {
	const op = "App.HitTestJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextHitTestJSON(api, ctx, op, x, y)
}

// AutomationQueryJSON performs a semantic automation lookup on the app context.
// The result is a schema-1 wenyi.automation.query JSON document; matches are
// ordered by node ID.
func (a *App) AutomationQueryJSON(query AutomationQuery) (string, error) {
	const op = "App.AutomationQueryJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextAutomationQueryJSON(api, ctx, op, query)
}

// AutomationInvokeJSON invokes an action on the component identified by its
// automation ID (the element debug name) through the normal component action
// and event path. value may be nil when the action takes no argument. A missing
// automation ID or failed action returns a structured error.
func (a *App) AutomationInvokeJSON(automationID string, action Action, value *Value) (string, error) {
	const op = "App.AutomationInvokeJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextAutomationInvokeJSON(api, ctx, op, automationID, action, value)
}

// DebugCommandJSON sends one JSON debug-control command to the app context and
// returns the single JSON response document. Runtime commands require the
// attached application runtime.
func (a *App) DebugCommandJSON(command string) (string, error) {
	const op = "App.DebugCommandJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextDebugCommandJSON(api, ctx, op, command)
}

// ReplayJSONL deterministically replays a JSONL event/command stream on the
// app context and returns the schema-1 wenyi.replay.result document.
func (a *App) ReplayJSONL(jsonl string) (string, error) {
	const op = "App.ReplayJSONL"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextReplayJSONL(api, ctx, op, jsonl)
}

// ReplayEvents deterministically replays the JSONL event file at path.
func (a *App) ReplayEvents(path string) error {
	const op = "App.ReplayEvents"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return err
	}
	ptr, buf := cstr(path)
	status := api.ContextReplayEvents(ctx, ptr)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	return opError(ctx, op, status)
}

// WaitFor drives commit/layout/paint work until the core wait condition is
// satisfied or timeout expires. timeout 0 checks once; a negative timeout is
// rejected with StatusInvalidArgument. Runtime-only conditions return
// StatusUnsupported; timeouts return StatusTimeout.
func (a *App) WaitFor(condition DiagWaitCondition, timeout time.Duration) error {
	const op = "App.WaitFor"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return err
	}
	return contextWaitFor(api, ctx, op, condition, timeout)
}

// ErrorContextJSON returns the structured error-context document linking the
// last core/runtime error to environment and native stack information.
func (a *App) ErrorContextJSON() (string, error) {
	const op = "App.ErrorContextJSON"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	var buffer unsafe.Pointer
	status := api.DiagnosticsErrorContextJSON(ctx, a.runtime, &buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, contextDiagnosticError(ctx, op))
}

// WriteDiagnosticsBundle writes a bounded, redacted diagnostic bundle to
// directory and returns the manifest JSON. Artifact names are generated by the
// core, never by the caller. flags is a combination of DiagBundle* constants.
func (a *App) WriteDiagnosticsBundle(directory string, flags uint32) (string, error) {
	const op = "App.WriteDiagnosticsBundle"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	ptr, buf := cstr(directory)
	var buffer unsafe.Pointer
	status := api.DiagnosticsBundleWrite(ctx, a.runtime, ptr, flags, &buffer)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, contextDiagnosticError(ctx, op))
}

// SetRedactionMode sets the live context-wide diagnostics redaction mode.
func (a *App) SetRedactionMode(mode DiagRedactionMode) error {
	const op = "App.SetRedactionMode"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return err
	}
	status := api.DiagnosticsSetRedactionMode(ctx, uint32(mode))
	return opError(ctx, op, status)
}

// RedactionMode returns the live context-wide diagnostics redaction mode.
func (a *App) RedactionMode() (DiagRedactionMode, error) {
	const op = "App.RedactionMode"
	api, ctx, err := a.diagnosticContext(op)
	if err != nil {
		return 0, err
	}
	var mode uint32
	status := api.DiagnosticsGetRedactionMode(ctx, &mode)
	runtime.KeepAlive(&mode)
	if status != cabi.OK {
		return 0, contextError(ctx, op, status)
	}
	return DiagRedactionMode(mode), nil
}

// Window scoped diagnostics. Headless windows use the shared app scene
// context; framework windows use their native window scene context.

// DumpDisplayListJSON returns the display-list JSON for this window's scene.
func (w *Window) DumpDisplayListJSON() (string, error) {
	const op = "Window.DumpDisplayListJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		if w.headless {
			return api.ContextDumpDisplayList(ctx, out)
		}
		return api.WindowDumpDisplayList(w.native, out)
	})
}

// DumpA11yJSON returns the accessibility tree JSON for this window's scene.
func (w *Window) DumpA11yJSON() (string, error) {
	const op = "Window.DumpA11yJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		if w.headless {
			return api.ContextDumpA11y(ctx, out)
		}
		return api.WindowDumpA11y(w.native, out)
	})
}

// DumpEventsJSON returns the recorded deterministic input-event trace JSON.
func (w *Window) DumpEventsJSON() (string, error) {
	const op = "Window.DumpEventsJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return dumpDiagnosticBuffer(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextDumpEvents(ctx, out)
	})
}

// ClearEvents clears the recorded input-event trace for this window's scene.
func (w *Window) ClearEvents() error {
	const op = "Window.ClearEvents"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return err
	}
	api.ContextClearEvents(ctx)
	return nil
}

// SetDebugFlags sets the native debug overlay flags for this window's scene.
func (w *Window) SetDebugFlags(flags uint32) error {
	const op = "Window.SetDebugFlags"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return err
	}
	api.ContextSetDebugFlags(ctx, flags)
	return nil
}

// DebugFlags returns the native debug overlay flags for this window's scene.
func (w *Window) DebugFlags() (uint32, error) {
	const op = "Window.DebugFlags"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return 0, err
	}
	return api.ContextGetDebugFlags(ctx), nil
}

// SnapshotJSON returns one schema-1 core snapshot category for this window's
// scene. flags may be 0 or DiagSnapshotStrictRedaction.
func (w *Window) SnapshotJSON(category DiagCoreCategory, flags uint32) (string, error) {
	const op = "Window.SnapshotJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextSnapshotJSON(api, ctx, op, uint32(category), flags)
}

// HitTestJSON runs an explicit read-only hit test on this window's scene.
func (w *Window) HitTestJSON(x, y float32) (string, error) {
	const op = "Window.HitTestJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextHitTestJSON(api, ctx, op, x, y)
}

// AutomationQueryJSON performs a semantic automation lookup on this window's
// scene.
func (w *Window) AutomationQueryJSON(query AutomationQuery) (string, error) {
	const op = "Window.AutomationQueryJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextAutomationQueryJSON(api, ctx, op, query)
}

// AutomationInvokeJSON invokes an action on an automated component in this
// window's scene through the normal component action/event path.
func (w *Window) AutomationInvokeJSON(automationID string, action Action, value *Value) (string, error) {
	const op = "Window.AutomationInvokeJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextAutomationInvokeJSON(api, ctx, op, automationID, action, value)
}

// DebugCommandJSON sends one JSON debug-control command to this window's scene
// context and returns the single JSON response document.
func (w *Window) DebugCommandJSON(command string) (string, error) {
	const op = "Window.DebugCommandJSON"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextDebugCommandJSON(api, ctx, op, command)
}

// ReplayJSONL deterministically replays a JSONL event/command stream on this
// window's scene and returns the replay result document.
func (w *Window) ReplayJSONL(jsonl string) (string, error) {
	const op = "Window.ReplayJSONL"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return "", err
	}
	return contextReplayJSONL(api, ctx, op, jsonl)
}

// ReplayEvents deterministically replays the JSONL event file at path on this
// window's scene.
func (w *Window) ReplayEvents(path string) error {
	const op = "Window.ReplayEvents"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return err
	}
	ptr, buf := cstr(path)
	status := api.ContextReplayEvents(ctx, ptr)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	return opError(ctx, op, status)
}

// WaitFor drives commit/layout/paint work until the core wait condition is
// satisfied or timeout expires.
func (w *Window) WaitFor(condition DiagWaitCondition, timeout time.Duration) error {
	const op = "Window.WaitFor"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return err
	}
	return contextWaitFor(api, ctx, op, condition, timeout)
}

// SetRedactionMode sets the live redaction mode for this window's scene
// context.
func (w *Window) SetRedactionMode(mode DiagRedactionMode) error {
	const op = "Window.SetRedactionMode"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return err
	}
	status := api.DiagnosticsSetRedactionMode(ctx, uint32(mode))
	return opError(ctx, op, status)
}

// RedactionMode returns the live redaction mode for this window's scene
// context.
func (w *Window) RedactionMode() (DiagRedactionMode, error) {
	const op = "Window.RedactionMode"
	api, ctx, err := w.diagnosticContext(op)
	if err != nil {
		return 0, err
	}
	var mode uint32
	status := api.DiagnosticsGetRedactionMode(ctx, &mode)
	runtime.KeepAlive(&mode)
	if status != cabi.OK {
		return 0, contextError(ctx, op, status)
	}
	return DiagRedactionMode(mode), nil
}

// SnapshotJSON returns one schema-1 application-runtime snapshot category.
// flags may be 0 or DiagSnapshotStrictRedaction; the query is read-only and
// does not evaluate selectors, apply bindings or mutate routing/store state.
func (r *Runtime) SnapshotJSON(category DiagRuntimeCategory, flags uint32) (string, error) {
	const op = "Runtime.SnapshotJSON"
	if err := r.valid(op); err != nil {
		return "", err
	}
	if err := requireOwnerThread(r.app, r.app.ctx, op); err != nil {
		return "", err
	}
	var buffer unsafe.Pointer
	status := r.app.api.AppSnapshotJSONEx(r.app.runtime, uint32(category), flags, &buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(r.app.api, op, status, buffer, func(st int32) error {
		return r.appOpError(op, st)
	})
}

// DebugCommandJSON sends one JSON debug-control command rooted at the
// application runtime and returns the single JSON response document.
func (r *Runtime) DebugCommandJSON(command string) (string, error) {
	const op = "Runtime.DebugCommandJSON"
	if err := r.valid(op); err != nil {
		return "", err
	}
	if err := requireOwnerThread(r.app, r.app.ctx, op); err != nil {
		return "", err
	}
	size, err := cArgSize(op, command)
	if err != nil {
		return "", err
	}
	ptr, buf := cstr(command)
	var buffer unsafe.Pointer
	status := r.app.api.AppDebugCommandJSON(r.app.runtime, ptr, size, &buffer)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(r.app.api, op, status, buffer, func(st int32) error {
		return r.appOpError(op, st)
	})
}

// WaitFor drives runtime pump work until condition is satisfied or timeout
// expires. timeout 0 checks once; negative timeouts return
// StatusInvalidArgument.
func (r *Runtime) WaitFor(condition DiagWaitCondition, timeout time.Duration) error {
	const op = "Runtime.WaitFor"
	if err := r.valid(op); err != nil {
		return err
	}
	if err := requireOwnerThread(r.app, r.app.ctx, op); err != nil {
		return err
	}
	return appWaitFor(r.app.api, r.app.runtime, op, condition, 0, 0, timeout, func(st int32) error {
		return r.appOpError(op, st)
	})
}

// waitPredicateRegistry maps integer callback ids to Go predicate closures. A
// single purego thunk dispatches each id.
type waitPredicateRegistry struct {
	mu    sync.RWMutex
	next  uintptr
	funcs map[uintptr]func() bool
}

var waitPredicates = &waitPredicateRegistry{next: 1, funcs: make(map[uintptr]func() bool)}

func (r *waitPredicateRegistry) add(fn func() bool) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.funcs[id] = fn
	return id
}

func (r *waitPredicateRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.funcs, id)
	r.mu.Unlock()
}

func (r *waitPredicateRegistry) get(id uintptr) (func() bool, bool) {
	r.mu.RLock()
	fn, ok := r.funcs[id]
	r.mu.RUnlock()
	return fn, ok
}

// waitPredicateThunk is invoked by wy_app_wait_for on the owner thread. It
// returns 1 when the predicate is satisfied and 0 otherwise; panics are
// contained so they never cross the C boundary.
func waitPredicateThunk(user uintptr) (result int) {
	fn, ok := waitPredicates.get(user)
	if !ok {
		return 0
	}
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	if fn() {
		return 1
	}
	return 0
}

// WaitForPredicate drives runtime work until predicate returns true or timeout
// expires. Use DiagWaitPredicate (the native condition that consults the
// predicate) and a nil predicate returns StatusInvalidArgument. The predicate
// runs on the owner thread between bounded pump iterations; panics are treated
// as false and contained.
func (r *Runtime) WaitForPredicate(condition DiagWaitCondition, predicate func() bool, timeout time.Duration) error {
	const op = "Runtime.WaitForPredicate"
	if err := r.valid(op); err != nil {
		return err
	}
	if predicate == nil {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "predicate must not be nil"}
	}
	if err := requireOwnerThread(r.app, r.app.ctx, op); err != nil {
		return err
	}
	ensureCallbacks()
	id := waitPredicates.add(predicate)
	defer waitPredicates.remove(id)
	return appWaitFor(r.app.api, r.app.runtime, op, condition, waitPredicateCB, id, timeout, func(st int32) error {
		return r.appOpError(op, st)
	})
}

// SetValueSensitivity annotates one runtime value as secret (or clears the
// annotation when secret is false). Annotated values are redacted in snapshots,
// bundles and tooling responses, and refused by checkpoint restore.
func (r *Runtime) SetValueSensitivity(target DiagSensitivityTarget, id, key uint64, secret bool) error {
	const op = "Runtime.SetValueSensitivity"
	if err := r.valid(op); err != nil {
		return err
	}
	if err := requireOwnerThread(r.app, r.app.ctx, op); err != nil {
		return err
	}
	secretValue := uint32(0)
	if secret {
		secretValue = 1
	}
	status := r.app.api.DiagnosticsSetValueSensitivity(r.app.runtime, uint32(target), id, key, secretValue)
	if status == cabi.OK {
		return nil
	}
	return r.appOpError(op, status)
}

// DiagnosticsSchemaVersion returns wy_diagnostics_schema_version.
func DiagnosticsSchemaVersion() (uint32, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return 0, err
	}
	return api.DiagnosticsSchemaVersion(), nil
}

// DiagnosticsInfoJSON returns the diagnostics capability/category/limits
// document from wy_diagnostics_info_json.
func DiagnosticsInfoJSON() (string, error) {
	const op = "DiagnosticsInfoJSON"
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	var buffer unsafe.Pointer
	status := api.DiagnosticsInfoJSON(&buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, nil)
}

// DiagnosticsDiffJSON compares two JSON documents and returns a deterministic
// schema-1 diff document. ignorePaths are JSON-pointer paths; a path ending in
// "/**" ignores that subtree.
func DiagnosticsDiffJSON(before, after string, ignorePaths []string) (string, error) {
	const op = "DiagnosticsDiffJSON"
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	if len(ignorePaths) > 64 {
		return "", &Error{Op: op, Status: StatusLimit, Message: "at most 64 ignore paths are supported"}
	}
	beforeSize, err := cArgSize(op, before)
	if err != nil {
		return "", err
	}
	afterSize, err := cArgSize(op, after)
	if err != nil {
		return "", err
	}
	beforePtr, beforeBuf := cstr(before)
	afterPtr, afterBuf := cstr(after)
	desc := cabi.DiffDesc{
		StructSize: cabi.SizeofDiffDesc,
		BeforeJSON: beforePtr,
		BeforeSize: beforeSize,
		AfterJSON:  afterPtr,
		AfterSize:  afterSize,
	}
	var pathPtrs []*byte
	var pathBufs [][]byte
	if len(ignorePaths) != 0 {
		pathPtrs = make([]*byte, len(ignorePaths))
		pathBufs = make([][]byte, len(ignorePaths))
		for i, path := range ignorePaths {
			pathPtrs[i], pathBufs[i] = cstr(path)
		}
		desc.IgnorePaths = &pathPtrs[0]
		desc.IgnoreCount = uint32(len(ignorePaths))
	}
	var buffer unsafe.Pointer
	status := api.DiagnosticsDiffJSON(&desc, &buffer)
	runtime.KeepAlive(&desc)
	runtime.KeepAlive(&buffer)
	runtime.KeepAlive(beforePtr)
	runtime.KeepAlive(beforeBuf)
	runtime.KeepAlive(afterPtr)
	runtime.KeepAlive(afterBuf)
	runtime.KeepAlive(pathPtrs)
	runtime.KeepAlive(pathBufs)
	return diagnosticResult(api, op, status, buffer, nil)
}

// DiagnosticsBMPDiffJSON compares two BMP capture files and returns the
// schema-1 image diff document. tolerance is the maximum per-channel absolute
// error counted as equal (0..255).
func DiagnosticsBMPDiffJSON(beforePath, afterPath string, tolerance uint32) (string, error) {
	const op = "DiagnosticsBMPDiffJSON"
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	beforePtr, beforeBuf := cstr(beforePath)
	afterPtr, afterBuf := cstr(afterPath)
	var buffer unsafe.Pointer
	status := api.DiagnosticsBMPDiffJSON(beforePtr, afterPtr, tolerance, &buffer)
	runtime.KeepAlive(beforePtr)
	runtime.KeepAlive(beforeBuf)
	runtime.KeepAlive(afterPtr)
	runtime.KeepAlive(afterBuf)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, nil)
}

// DiagnosticsStackJSON returns the calling thread's module-relative native
// stack context (no raw pointers or full module paths).
func DiagnosticsStackJSON(maxFrames uint32) (string, error) {
	const op = "DiagnosticsStackJSON"
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	var buffer unsafe.Pointer
	status := api.DiagnosticsStackJSON(maxFrames, &buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, nil)
}

// DiagnosticsCrashContextJSON formats a redacted crash-context document for
// the supplied crash record.
func DiagnosticsCrashContextJSON(info CrashInfo) (string, error) {
	const op = "DiagnosticsCrashContextJSON"
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	raw := cabi.CrashInfo{
		StructSize: cabi.SizeofCrashInfo,
		Code:       info.Code,
		ThreadID:   info.ThreadID,
		Address:    info.Address,
		MaxFrames:  info.MaxFrames,
	}
	var buffer unsafe.Pointer
	status := api.DiagnosticsCrashContextJSON(&raw, &buffer)
	runtime.KeepAlive(&raw)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, nil)
}

// DiagnosticsInstallCrashHandler installs the opt-in process-wide native
// unhandled-exception handler writing crash.json into directory. flags is
// reserved and must be zero. Non-Windows builds return StatusUnsupported; an
// empty directory or non-zero flags return StatusInvalidArgument.
func DiagnosticsInstallCrashHandler(directory string, flags uint32) error {
	const op = "DiagnosticsInstallCrashHandler"
	api, err := ensureLoaded("")
	if err != nil {
		return err
	}
	ptr, buf := cstr(directory)
	status := api.DiagnosticsInstallCrashHandler(ptr, flags)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	if status == cabi.OK {
		return nil
	}
	return statusError(op, status)
}

// DiagnosticsUninstallCrashHandler removes the process-wide crash handler
// installed by DiagnosticsInstallCrashHandler. Non-Windows builds return
// StatusUnsupported.
func DiagnosticsUninstallCrashHandler() error {
	const op = "DiagnosticsUninstallCrashHandler"
	api, err := ensureLoaded("")
	if err != nil {
		return err
	}
	status := api.DiagnosticsUninstallCrashHandler()
	if status == cabi.OK {
		return nil
	}
	return statusError(op, status)
}
