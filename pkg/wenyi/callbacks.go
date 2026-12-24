// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

// Event is the decoded component event delivered to subscriptions. Pointers
// and strings are copied before the callback returns, so callbacks may retain
// the Event value safely.
type Event struct {
	ID      uint32
	Class   uint32
	Phase   uint32
	Flags   uint32
	Bool    bool
	Int64   int64
	Float64 float64
	Text    string

	PointerX float32
	PointerY float32
	DeltaX   float32
	DeltaY   float32
	Pressure float32
	// PointerID/PointerType identify touch, pen and mouse pointers. Mobile
	// multi-touch events carry a distinct PointerID per active contact.
	PointerID   int32
	PointerType PointerType

	Gesture      GestureKind
	GestureScale float32

	Key    int32
	Repeat bool
	Button int32

	Modifiers uint64

	SelectionStart int32
	SelectionEnd   int32

	// IME composition byte offsets and candidate metadata.
	CompositionStart  int32
	CompositionEnd    int32
	CandidateCount    int32
	SelectedCandidate int32
	Candidates        []string

	// Paths holds copied dropped file paths for WY_EVENT_FILE_DROP callbacks.
	// DroppedText holds copied dropped UTF-8 text when a drop carries text
	// instead of files; Text also carries the generic text payload.
	Paths       []string
	DroppedText string

	// Additional decoded context (additive to the shared contract).
	Target        uint64
	CurrentTarget uint64
	PayloadKind   uint32
	// PayloadHandle carries wy_value.handle for WY_VALUE_HANDLE payloads
	// (for example a picked View3D instance handle). Index carries
	// wy_component_event.index (the zero-based picked instance slot, -1 on a
	// miss, or the active terminal search match).
	PayloadHandle uint64
	Index         int32
	Color         Color
	Rect          Rect
}

func decodeEvent(raw *cabi.ComponentEvent) Event {
	ev := Event{
		ID:                raw.EventID,
		Class:             raw.EventClass,
		Phase:             raw.Phase,
		Flags:             raw.Flags,
		PointerX:          raw.PointerX,
		PointerY:          raw.PointerY,
		DeltaX:            raw.DeltaX,
		DeltaY:            raw.DeltaY,
		Pressure:          raw.Pressure,
		PointerID:         raw.PointerID,
		PointerType:       PointerType(raw.PointerType),
		Gesture:           GestureKind(raw.Gesture),
		GestureScale:      raw.GestureScale,
		Key:               raw.Key,
		Repeat:            raw.Repeat != 0,
		Button:            raw.Button,
		Modifiers:         raw.Modifiers,
		SelectionStart:    raw.SelectionStart,
		SelectionEnd:      raw.SelectionEnd,
		CompositionStart:  raw.CompositionStart,
		CompositionEnd:    raw.CompositionEnd,
		CandidateCount:    raw.CandidateCount,
		SelectedCandidate: raw.SelectedCandidate,
		Target:            raw.Target,
		CurrentTarget:     raw.CurrentTarget,
		PayloadKind:       raw.Payload.Kind,
		Index:             raw.Index,
	}
	switch raw.Payload.Kind {
	case cabi.ValueBool:
		ev.Bool = raw.Payload.U64 != 0
	case cabi.ValueU64:
		ev.Int64 = int64(raw.Payload.U64)
		ev.Bool = raw.Payload.U64 != 0
	case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
		ev.Int64 = raw.Payload.I64
		if raw.Payload.Kind == cabi.ValueI64 {
			ev.Bool = raw.Payload.I64 != 0
		}
	case cabi.ValueF64:
		ev.Float64 = raw.Payload.F64
	case cabi.ValueHandle:
		ev.Int64 = int64(raw.Payload.Handle)
		ev.PayloadHandle = raw.Payload.Handle
	case cabi.ValueStr:
		if raw.Payload.Str.Data != nil && raw.Payload.Str.Len != 0 {
			ev.Text = cStringN(raw.Payload.Str.Data, raw.Payload.Str.Len)
		}
	case cabi.ValueColor:
		ev.Color = colorFromC(raw.Payload.Color)
	case cabi.ValueRect:
		ev.Rect = rectFromC(raw.Payload.Rect)
	}
	if raw.Text.Data != nil && raw.Text.Len != 0 {
		ev.Text = cStringN(raw.Text.Data, raw.Text.Len)
	}
	if raw.Strings != nil && raw.StringCount > 0 {
		n := raw.StringCount
		const maxStrings = 4096
		if n > maxStrings {
			n = maxStrings
		}
		values := unsafe.Slice(raw.Strings, int(n))
		decoded := make([]string, 0, len(values))
		for i := range values {
			if values[i].Data != nil && values[i].Len != 0 {
				decoded = append(decoded, cStringN(values[i].Data, values[i].Len))
			} else {
				decoded = append(decoded, "")
			}
		}
		// Preserve the historical candidates decode for every strings payload.
		ev.Candidates = decoded
		if raw.EventID == cabi.ComponentEventFileDrop || raw.EventClass == cabi.EventClassDragDrop {
			ev.Paths = append([]string(nil), decoded...)
		}
	}
	if raw.EventID == cabi.ComponentEventFileDrop && ev.Text != "" {
		ev.DroppedText = ev.Text
	}
	return ev
}

// PointerType identifies the raw pointer source for pointer events.
type PointerType int32

const (
	PointerTypeUnknown PointerType = PointerType(cabi.PointerTypeUnknown)
	PointerTypeMouse   PointerType = PointerType(cabi.PointerTypeMouse)
	PointerTypeTouch   PointerType = PointerType(cabi.PointerTypeTouch)
	PointerTypePen     PointerType = PointerType(cabi.PointerTypePen)
)

// String returns the stable pointer type name.
func (p PointerType) String() string {
	switch p {
	case PointerTypeUnknown:
		return "unknown"
	case PointerTypeMouse:
		return "mouse"
	case PointerTypeTouch:
		return "touch"
	case PointerTypePen:
		return "pen"
	default:
		return "pointer"
	}
}

// GestureKind mirrors wy_gesture_kind for WY_EVENT_GESTURE payloads.
type GestureKind int32

const (
	GesturePinch GestureKind = GestureKind(cabi.GesturePinch)
	GesturePan   GestureKind = GestureKind(cabi.GesturePan)
)

// String returns the stable gesture kind name.
func (g GestureKind) String() string {
	switch g {
	case GesturePinch:
		return "pinch"
	case GesturePan:
		return "pan"
	default:
		return "gesture"
	}
}

// IsTouch reports whether the event came from a touch pointer.
func (e Event) IsTouch() bool { return e.PointerType == PointerTypeTouch }

// FocusVisible reports whether a focus-changed event targets a focus-visible
// element (WY_COMPONENT_EVENT_FLAG_FOCUS_VISIBLE): keyboard/Tab traversal,
// programmatic focus or text-input focus. Pointer focus on non-text controls
// leaves the flag clear.
func (e Event) FocusVisible() bool {
	return e.Flags&EventFlagFocusVisible != 0
}

// IsPen reports whether the event came from a pen/stylus pointer.
func (e Event) IsPen() bool { return e.PointerType == PointerTypePen }

// componentCallbackRegistry maps small integer callback ids to Go closures. A
// single process-wide purego callback thunk dispatches through this table, so
// the fixed Windows callback slot table is never exhausted by subscriptions.
type componentCallback struct {
	handle func(Event)
	decide func(Event) EventResult
}

type componentCallbackRegistry struct {
	mu    sync.RWMutex
	next  uintptr
	funcs map[uintptr]componentCallback
}

var componentCallbacks = &componentCallbackRegistry{next: 1, funcs: make(map[uintptr]componentCallback)}

func (r *componentCallbackRegistry) add(fn func(Event)) uintptr {
	return r.addCallback(componentCallback{handle: fn})
}

func (r *componentCallbackRegistry) addResult(fn func(Event) EventResult) uintptr {
	return r.addCallback(componentCallback{decide: fn})
}

func (r *componentCallbackRegistry) addCallback(cb componentCallback) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.funcs[id] = cb
	return id
}

func (r *componentCallbackRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.funcs, id)
	r.mu.Unlock()
}

func (r *componentCallbackRegistry) get(id uintptr) (componentCallback, bool) {
	r.mu.RLock()
	cb, ok := r.funcs[id]
	r.mu.RUnlock()
	return cb, ok
}

type queryCallbackRegistry struct {
	mu    sync.RWMutex
	next  uintptr
	funcs map[uintptr]func(*cabi.QueryItem) int
}

var queryCallbacks = &queryCallbackRegistry{next: 1, funcs: make(map[uintptr]func(*cabi.QueryItem) int)}

func (r *queryCallbackRegistry) add(fn func(*cabi.QueryItem) int) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.funcs[id] = fn
	return id
}

func (r *queryCallbackRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.funcs, id)
	r.mu.Unlock()
}

func (r *queryCallbackRegistry) get(id uintptr) (func(*cabi.QueryItem) int, bool) {
	r.mu.RLock()
	fn, ok := r.funcs[id]
	r.mu.RUnlock()
	return fn, ok
}

type windowEventCallbackRegistry struct {
	mu    sync.RWMutex
	next  uintptr
	funcs map[uintptr]func(WindowEvent) bool
}

var windowEventCallbacks = &windowEventCallbackRegistry{next: 1, funcs: make(map[uintptr]func(WindowEvent) bool)}

func (r *windowEventCallbackRegistry) add(fn func(WindowEvent) bool) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.funcs[id] = fn
	return id
}

func (r *windowEventCallbackRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.funcs, id)
	r.mu.Unlock()
}

func (r *windowEventCallbackRegistry) get(id uintptr) (func(WindowEvent) bool, bool) {
	r.mu.RLock()
	fn, ok := r.funcs[id]
	r.mu.RUnlock()
	return fn, ok
}

var (
	callbackOnce     sync.Once
	componentEventCB uintptr
	queryEventCB     uintptr
	windowEventCB    uintptr
	fileDialogCB     uintptr
	waitPredicateCB  uintptr
	dataCountCB      uintptr
	dataItemCB       uintptr
	dataTextCB       uintptr
	dataRowCB        uintptr
)

func ensureCallbacks() {
	callbackOnce.Do(func() {
		componentEventCB = purego.NewCallback(componentEventThunk)
		queryEventCB = purego.NewCallback(queryThunk)
		windowEventCB = purego.NewCallback(windowEventThunk)
		fileDialogCB = purego.NewCallback(fileDialogThunk)
		waitPredicateCB = purego.NewCallback(waitPredicateThunk)
		dataCountCB = purego.NewCallback(dataCountThunk)
		dataItemCB = purego.NewCallback(dataItemThunk)
		dataTextCB = purego.NewCallback(dataTextThunk)
		dataRowCB = purego.NewCallback(dataRowThunk)
	})
}

// componentEventThunk is invoked by the wenyi C ABI. It returns 0 (continue) or
// 1 (stop). Panics are contained so they never cross the C boundary.
func componentEventThunk(user uintptr, raw *cabi.ComponentEvent) (result int) {
	if raw == nil {
		return cabi.EventStop
	}
	cb, ok := componentCallbacks.get(user)
	if !ok {
		return cabi.EventStop
	}
	result = cabi.EventContinue
	defer func() {
		if recover() != nil {
			result = cabi.EventStop
		}
	}()
	ev := decodeEvent(raw)
	if cb.decide != nil {
		return int(cb.decide(ev))
	}
	if cb.handle != nil {
		cb.handle(ev)
	}
	return result
}

func queryThunk(user uintptr, item *cabi.QueryItem) (result int) {
	if item == nil {
		return cabi.QueryStop
	}
	fn, ok := queryCallbacks.get(user)
	if !ok {
		return cabi.QueryStop
	}
	result = cabi.QueryContinue
	defer func() {
		if recover() != nil {
			result = cabi.QueryStop
		}
	}()
	return fn(item)
}

func windowEventThunk(user uintptr, raw *cabi.WindowEvent) (result int) {
	if raw == nil {
		return 1
	}
	fn, ok := windowEventCallbacks.get(user)
	if !ok {
		return 1
	}
	result = 0
	defer func() {
		if recover() != nil {
			result = 1
		}
	}()
	ev := WindowEvent{
		Type:      WindowEventType(raw.Type),
		Width:     raw.Width,
		Height:    raw.Height,
		Scale:     raw.Scale,
		Timestamp: raw.Timestamp,
	}
	if fn(ev) {
		return 1
	}
	return 0
}
