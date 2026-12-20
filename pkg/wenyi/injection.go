// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"strings"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Input event types for Window.InjectPointer, Window.InjectPointerEvent and
// Window.InjectKey (WY_EVENT_*). They are diagnostics/testing helpers over the
// public C ABI.
const (
	PointerDown   int32 = cabi.EventPointerDown
	PointerUp     int32 = cabi.EventPointerUp
	PointerMove   int32 = cabi.EventPointerMove
	PointerEnter  int32 = cabi.EventPointerEnter
	PointerLeave  int32 = cabi.EventPointerLeave
	PointerCancel int32 = cabi.EventPointerCancel
	KeyDown       int32 = cabi.EventKeyDown
	KeyUp         int32 = cabi.EventKeyUp
)

// Common key codes for Window.InjectKey (WY_KEY_*).
const (
	KeyTab   int32 = 9
	KeyEnter int32 = 13
)

// PointerInjection describes a deterministic pointer event for
// Window.InjectPointerEvent. The current public wenyi_diagnostics.h injection
// entry point only accepts an event type, coordinates and a raw button value
// (wy_context_inject_pointer); it does not carry pointer type, pointer ID or
// pressure. PointerType must therefore be PointerTypeMouse (the zero value) or
// PointerTypeUnknown, PointerID must be 0 and Pressure must be 0. Other values
// return StatusUnsupported instead of being silently dropped. Button is
// forwarded unchanged to Event.Button; 1 is the primary button, and non-primary
// button values (for example 2 or 3) are forwarded to Event.Button as given.
type PointerInjection struct {
	EventType   int32
	X, Y        float32
	Button      uint32
	PointerType PointerType
	PointerID   int32
	Pressure    float32
}

func (w *Window) injectionContext(op string) (*cabi.API, unsafe.Pointer, error) {
	if !w.valid() {
		return nil, nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, nil, err
	}
	return w.api, w.ctx, nil
}

func injectionTextLength(op, text string) (uint32, error) {
	if uint64(len(text)) > uint64(^uint32(0)) {
		return 0, &Error{Op: op, Status: StatusLimit, Message: "text exceeds the C ABI uint32 length limit"}
	}
	return uint32(len(text)), nil
}

func rejectNUL(op, field, value string) error {
	if strings.IndexByte(value, 0) >= 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: field + " must not contain a NUL byte"}
	}
	return nil
}

// InjectPointer injects a raw pointer event through the public C ABI for
// deterministic input tests and diagnostics. It is owner-thread confined and
// returns structured errors for closed windows, wrong-thread calls, invalid
// event types or non-finite coordinates. eventType uses PointerDown, PointerUp,
// PointerMove, PointerEnter, PointerLeave or PointerCancel; coordinates are
// logical window coordinates and are hit-tested against the committed layout.
// Call Window.Commit after changing layout before computing coordinates.
// button is forwarded unchanged to Event.Button (1 is the primary button; other
// values such as 2 or 3 are passed through). Pointer down focuses the hit
// target before dispatch. The public ABI always injects a mouse pointer with
// pointer ID 0 and pressure 0; see PointerInjection/InjectPointerEvent.
func (w *Window) InjectPointer(eventType int32, x, y float32, button uint32) error {
	const op = "Window.InjectPointer"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	status := api.ContextInjectPointer(ctx, eventType, x, y, button)
	return opError(ctx, op, status)
}

// InjectPointerEvent is the structured pointer-injection variant. It validates
// the fields that the public wenyi diagnostics ABI cannot transmit and returns
// StatusUnsupported for touch/pen pointer types, non-zero pointer IDs
// (multi-pointer) and non-zero pressure. Supported mouse fields are delegated
// to InjectPointer, preserving its hit-test, focus and event-order semantics.
// Button values are forwarded unchanged to Event.Button.
func (w *Window) InjectPointerEvent(event PointerInjection) error {
	const op = "Window.InjectPointerEvent"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	switch event.PointerType {
	case PointerTypeMouse, PointerTypeUnknown:
	default:
		return &Error{
			Op:      op,
			Status:  StatusUnsupported,
			Message: "public wenyi diagnostics ABI injects mouse pointers only; touch/pen pointer_type injection is unavailable",
		}
	}
	if event.PointerID != 0 {
		return &Error{
			Op:      op,
			Status:  StatusUnsupported,
			Message: "public wenyi diagnostics ABI has no pointer_id parameter for multi-pointer injection",
		}
	}
	if event.Pressure != 0 {
		return &Error{
			Op:      op,
			Status:  StatusUnsupported,
			Message: "public wenyi diagnostics ABI has no pressure parameter for pointer injection",
		}
	}
	status := api.ContextInjectPointer(ctx, event.EventType, event.X, event.Y, event.Button)
	return opError(ctx, op, status)
}

// InjectKey injects a raw key event through the public C ABI for deterministic
// input tests and diagnostics. It is owner-thread confined and targets the
// currently focused node; focus an element first (Element.Focus plus a commit)
// for deterministic key delivery. eventType uses KeyDown or KeyUp; key is a
// WY_KEY_* code such as KeyTab or KeyEnter. The event is delivered and recorded
// synchronously before this call returns.
func (w *Window) InjectKey(eventType int32, key int32, modifiers uint32) error {
	const op = "Window.InjectKey"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	status := api.ContextInjectKey(ctx, eventType, key, modifiers)
	return opError(ctx, op, status)
}

// InjectText injects UTF-8 text as WY_EVENT_TEXT_INPUT for deterministic tests.
// The event targets the currently focused node: focus a text input first with
// Element.Focus and commit the layout/state so the input owns focus. Text
// events are delivered synchronously on the owner thread in call order and
// recorded in the event trace (Window.DumpEventsJSON). It is owner-thread
// confined and returns structured errors for closed windows, wrong-thread calls
// and native validation failures.
func (w *Window) InjectText(text string) error {
	const op = "Window.InjectText"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	size, err := injectionTextLength(op, text)
	if err != nil {
		return err
	}
	ptr := cBytes(text)
	status := api.ContextInjectText(ctx, ptr, size)
	runtime.KeepAlive(text)
	return opError(ctx, op, status)
}

// InjectWheel injects a deterministic wheel event at logical coordinates
// (x, y). dx/dy use the browser-compatible convention: positive dx scrolls
// right and positive dy scrolls down. The event is hit-tested against the
// committed layout and delivered synchronously to the deepest scrollable target
// (TextArea, List or ScrollArea) at that point, so commit after layout changes
// before injecting. modifiers carries WY_MOD_* bits. It is owner-thread
// confined and returns structured errors for closed windows, wrong-thread calls
// and non-finite coordinates or deltas.
func (w *Window) InjectWheel(x, y, dx, dy float32, modifiers uint32) error {
	const op = "Window.InjectWheel"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	status := api.ContextInjectWheel(ctx, x, y, dx, dy, modifiers)
	return opError(ctx, op, status)
}

// InjectTextEditing injects an IME composition/edit update as
// WY_EVENT_TEXT_EDITING. The event targets the currently focused text input;
// focus the input first with Element.Focus and commit. selectionStart,
// selectionEnd, compositionStart and compositionEnd are UTF-8 byte offsets into
// text. The native core clamps offsets to the text length and updates the
// composition display; secure text inputs suppress the event. The call is
// owner-thread confined, delivers synchronously before returning and records
// the event in call order (Window.DumpEventsJSON).
func (w *Window) InjectTextEditing(text string, selectionStart, selectionEnd, compositionStart, compositionEnd int32) error {
	const op = "Window.InjectTextEditing"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	size, err := injectionTextLength(op, text)
	if err != nil {
		return err
	}
	ptr := cBytes(text)
	status := api.ContextInjectTextEditing(ctx, ptr, size, selectionStart, selectionEnd, compositionStart, compositionEnd)
	runtime.KeepAlive(text)
	return opError(ctx, op, status)
}

// InjectTextCandidates injects an IME candidate list as
// WY_EVENT_TEXT_CANDIDATES. The event targets the currently focused text input;
// focus the input first with Element.Focus and commit. Candidates are copied by
// the native core as UTF-8 C strings; selected is the zero-based selected
// candidate index (-1 for none) and is clamped by the core. An empty or nil
// list clears the candidate display. Secure text inputs suppress the event.
// The call is owner-thread confined, delivers synchronously before returning
// and records the event in call order (Window.DumpEventsJSON).
func (w *Window) InjectTextCandidates(candidates []string, selected int32) error {
	const op = "Window.InjectTextCandidates"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	if uint64(len(candidates)) > uint64(^uint32(0)) {
		return &Error{Op: op, Status: StatusLimit, Message: "candidate list exceeds the C ABI uint32 count limit"}
	}
	for _, candidate := range candidates {
		if err := rejectNUL(op, "IME candidate", candidate); err != nil {
			return err
		}
	}
	var candidatePtrs []*byte
	var candidateBufs [][]byte
	var rawCandidates **byte
	if len(candidates) != 0 {
		candidatePtrs = make([]*byte, len(candidates))
		candidateBufs = make([][]byte, len(candidates))
		for i, candidate := range candidates {
			candidatePtrs[i], candidateBufs[i] = cstr(candidate)
		}
		rawCandidates = &candidatePtrs[0]
	}
	status := api.ContextInjectTextCandidates(ctx, rawCandidates, uint32(len(candidates)), selected)
	runtime.KeepAlive(candidatePtrs)
	runtime.KeepAlive(candidateBufs)
	runtime.KeepAlive(rawCandidates)
	return opError(ctx, op, status)
}

// InjectFileDrop injects a deterministic file drop at logical coordinates
// (x, y). A drop carries either file paths or dropped text, not both: pass
// non-empty paths with an empty text, or nil/empty paths with non-empty text.
// The event is hit-tested against the committed layout; the target and its
// ancestors (including the window root) receive the drop synchronously in
// capture/target/bubble order, and Window.OnFileDrop callbacks run on the owner
// thread before this call returns. Events are recorded in call order and
// appear in Window.DumpEventsJSON. It is owner-thread confined and returns
// structured errors for closed windows, wrong-thread calls, invalid payload
// combinations, NUL bytes in paths and non-finite coordinates.
func (w *Window) InjectFileDrop(paths []string, text string, x, y float32) error {
	const op = "Window.InjectFileDrop"
	api, ctx, err := w.injectionContext(op)
	if err != nil {
		return err
	}
	if uint64(len(paths)) > uint64(^uint32(0)) {
		return &Error{Op: op, Status: StatusLimit, Message: "drop path list exceeds the C ABI uint32 count limit"}
	}
	textSize, err := injectionTextLength(op, text)
	if err != nil {
		return err
	}
	for _, path := range paths {
		if err := rejectNUL(op, "dropped path", path); err != nil {
			return err
		}
	}
	var pathPtrs []*byte
	var pathBufs [][]byte
	var rawPaths **byte
	if len(paths) != 0 {
		pathPtrs = make([]*byte, len(paths))
		pathBufs = make([][]byte, len(paths))
		for i, path := range paths {
			pathPtrs[i], pathBufs[i] = cstr(path)
		}
		rawPaths = &pathPtrs[0]
	}
	textPtr := cBytes(text)
	status := api.ContextInjectFileDrop(ctx, rawPaths, uint32(len(paths)), textPtr, textSize, x, y)
	runtime.KeepAlive(pathPtrs)
	runtime.KeepAlive(pathBufs)
	runtime.KeepAlive(rawPaths)
	runtime.KeepAlive(text)
	runtime.KeepAlive(textPtr)
	return opError(ctx, op, status)
}
