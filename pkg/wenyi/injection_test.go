// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"errors"
	"math"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func injectionQueryString(t *testing.T, e *Element, query uint32) string {
	t.Helper()
	var out string
	err := e.query(query, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueStr && item.Value.Str.Data != nil {
			out = cStringN(item.Value.Str.Data, item.Value.Str.Len)
		}
		return cabi.QueryStop
	})
	if err != nil {
		t.Fatalf("query 0x%x: %v", query, err)
	}
	return out
}

func injectionQueryStrings(t *testing.T, e *Element, query uint32) []string {
	t.Helper()
	var out []string
	err := e.query(query, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueStr && item.Value.Str.Data != nil {
			out = append(out, cStringN(item.Value.Str.Data, item.Value.Str.Len))
		} else {
			out = append(out, "")
		}
		return cabi.QueryContinue
	})
	if err != nil {
		t.Fatalf("query 0x%x: %v", query, err)
	}
	return out
}

type injectedTraceEvent struct {
	Type        int32   `json:"type"`
	Button      int32   `json:"button"`
	PointerID   int32   `json:"pointer_id"`
	PointerType int32   `json:"pointer_type"`
	Pressure    float32 `json:"pressure"`
}

func injectedTraceTypes(t *testing.T, window *Window) []int32 {
	t.Helper()
	doc, err := window.DumpEventsJSON()
	if err != nil {
		t.Fatalf("DumpEventsJSON: %v", err)
	}
	var trace struct {
		Events []injectedTraceEvent `json:"events"`
	}
	if err := json.Unmarshal([]byte(doc), &trace); err != nil {
		t.Fatalf("decode event trace: %v (%s)", err, doc)
	}
	types := make([]int32, len(trace.Events))
	for i, ev := range trace.Events {
		types[i] = ev.Type
	}
	return types
}

func TestInputInjectionTextWheelIMEAndOrdering(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	input := NewInput(root, "Name", "", NewStyle().Width(200).Height(32), TextStyle{})
	if input.Err() != nil {
		t.Fatalf("NewInput: %v", input.Err())
	}
	area := NewScrollArea(root, 100, true, NewStyle().Width(200).Height(100))
	if area.Err() != nil {
		t.Fatalf("NewScrollArea: %v", area.Err())
	}
	if err := area.SetMaxOffset(200); err != nil {
		t.Fatalf("SetMaxOffset: %v", err)
	}
	button := NewButton(root, "Target", NewStyle().Width(120).Height(36), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}

	var textEvents []string
	textSub, err := input.OnTextInput(func(text string) { textEvents = append(textEvents, text) })
	if err != nil {
		t.Fatalf("OnTextInput: %v", err)
	}
	defer textSub.Close()
	var editing []Event
	editSub, err := input.Subscribe(EventClassMask(EventClassText), EventTextEditing, func(ev Event) {
		editing = append(editing, ev)
	})
	if err != nil {
		t.Fatalf("subscribe text editing: %v", err)
	}
	defer editSub.Close()
	var candidates []Event
	candSub, err := input.Subscribe(EventClassMask(EventClassText), EventTextCandidates, func(ev Event) {
		candidates = append(candidates, ev)
	})
	if err != nil {
		t.Fatalf("subscribe text candidates: %v", err)
	}
	defer candSub.Close()
	var scrolls []float64
	scrollSub, err := area.OnScroll(func(value float64) { scrolls = append(scrolls, value) })
	if err != nil {
		t.Fatalf("OnScroll: %v", err)
	}
	defer scrollSub.Close()

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	// Text injection without focus is delivered/recorded but edits nothing.
	if err := window.InjectText("ignored"); err != nil {
		t.Fatalf("InjectText without focus: %v", err)
	}
	if got := input.StringValue(); got != "" {
		t.Fatalf("unfocused text changed input to %q", got)
	}
	if len(textEvents) != 0 {
		t.Fatalf("unfocused text events = %v", textEvents)
	}

	if err := input.Focus(); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit after focus: %v", err)
	}
	if err := window.InjectText("abc"); err != nil {
		t.Fatalf("InjectText: %v", err)
	}
	if got := input.StringValue(); got != "abc" {
		t.Fatalf("input value after InjectText = %q", got)
	}
	if len(textEvents) != 1 || textEvents[0] != "abc" {
		t.Fatalf("text events = %v", textEvents)
	}

	if err := window.InjectTextEditing("ni", 2, 2, 0, 2); err != nil {
		t.Fatalf("InjectTextEditing: %v", err)
	}
	if got := injectionQueryString(t, input, cabi.QueryComposition); got != "ni" {
		t.Fatalf("composition after InjectTextEditing = %q", got)
	}
	if len(editing) != 1 {
		t.Fatalf("text editing events = %+v", editing)
	}
	ev := editing[0]
	if ev.ID != EventTextEditing || ev.Text != "ni" ||
		ev.SelectionStart != 2 || ev.SelectionEnd != 2 ||
		ev.CompositionStart != 0 || ev.CompositionEnd != 2 ||
		ev.Flags&cabi.ComponentEventFlagRawInput == 0 {
		t.Fatalf("text editing event = %+v", ev)
	}
	if got := input.StringValue(); got != "abc" {
		t.Fatalf("composition changed committed text to %q", got)
	}

	wantCandidates := []string{"甲", "乙", "丙"}
	if err := window.InjectTextCandidates(wantCandidates, 1); err != nil {
		t.Fatalf("InjectTextCandidates: %v", err)
	}
	gotCandidates := injectionQueryStrings(t, input, cabi.QueryCandidates)
	if len(gotCandidates) != 3 || gotCandidates[0] != "甲" || gotCandidates[1] != "乙" || gotCandidates[2] != "丙" {
		t.Fatalf("candidate query = %q", gotCandidates)
	}
	if len(candidates) != 1 {
		t.Fatalf("text candidate events = %+v", candidates)
	}
	cev := candidates[0]
	if cev.ID != EventTextCandidates || cev.SelectedCandidate != 1 || cev.CandidateCount != 3 ||
		cev.Text != "乙" || len(cev.Candidates) != 3 || cev.Candidates[1] != "乙" {
		t.Fatalf("text candidate event = %+v", cev)
	}
	if err := window.InjectTextCandidates(nil, -1); err != nil {
		t.Fatalf("InjectTextCandidates clear: %v", err)
	}
	if got := injectionQueryStrings(t, input, cabi.QueryCandidates); len(got) != 0 {
		t.Fatalf("candidates after clear = %q", got)
	}
	if err := window.InjectTextCandidates([]string{"bad\x00value"}, 0); err == nil {
		t.Fatal("expected NUL candidate error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	rect, err := area.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("area Layout = %+v, err=%v", rect, err)
	}
	if err := window.InjectWheel(rect.X+rect.W/2, rect.Y+rect.H/2, 0, 24, 0); err != nil {
		t.Fatalf("InjectWheel: %v", err)
	}
	if got := area.Offset(); got != 24 {
		t.Fatalf("scroll area offset after wheel = %v, want 24", got)
	}
	if len(scrolls) != 1 || scrolls[0] != 24 {
		t.Fatalf("scroll events = %v", scrolls)
	}
	if err := window.InjectWheel(float32(math.NaN()), 0, 0, 24, 0); err == nil {
		t.Fatal("expected non-finite wheel error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	// Injection delivers synchronously and the event trace preserves call order.
	if err := window.ClearEvents(); err != nil {
		t.Fatalf("ClearEvents: %v", err)
	}
	buttonRect, err := button.Layout()
	if err != nil || buttonRect.W <= 0 || buttonRect.H <= 0 {
		t.Fatalf("button Layout = %+v, err=%v", buttonRect, err)
	}
	bx, by := buttonRect.X+buttonRect.W/2, buttonRect.Y+buttonRect.H/2
	if err := window.InjectPointer(PointerMove, bx, by, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	if err := window.InjectPointer(PointerDown, bx, by, 1); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	if err := window.InjectPointer(PointerUp, bx, by, 1); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
	if err := window.InjectText("xyz"); err != nil {
		t.Fatalf("InjectText after pointer: %v", err)
	}
	types := injectedTraceTypes(t, window)
	// Pointer move/down synthesize enter before the down/up/text sequence.
	order := []int32{3, 2, 0, 1, 8}
	pos := 0
	for _, typ := range types {
		if pos < len(order) && typ == order[pos] {
			pos++
		}
	}
	if pos != len(order) {
		t.Fatalf("event trace order = %v, want subsequence %v", types, order)
	}

	// Pointer injection is mouse-only with zero pressure/id in the current
	// public ABI; non-primary button values are still forwarded unchanged.
	var pointerDowns []Event
	pointerSub, err := button.Subscribe(EventClassMask(EventClassPointer), EventPointerDown, func(ev Event) {
		if ev.Phase == EventPhaseCapture {
			return
		}
		pointerDowns = append(pointerDowns, ev)
	})
	if err != nil {
		t.Fatalf("subscribe pointer down: %v", err)
	}
	defer pointerSub.Close()
	if err := window.InjectPointer(PointerDown, bx, by, 3); err != nil {
		t.Fatalf("InjectPointer non-primary: %v", err)
	}
	if err := window.InjectPointer(PointerUp, bx, by, 3); err != nil {
		t.Fatalf("InjectPointer non-primary up: %v", err)
	}
	if len(pointerDowns) != 1 {
		t.Fatalf("pointer down events = %+v", pointerDowns)
	}
	if pd := pointerDowns[0]; pd.Button != 3 || pd.PointerType != PointerTypeMouse ||
		pd.PointerID != 0 || pd.Pressure != 0 {
		t.Fatalf("non-primary pointer event = %+v", pd)
	}
	if err := window.InjectPointer(PointerCancel, bx, by, 0); err != nil {
		t.Fatalf("InjectPointer cancel: %v", err)
	}
	before := len(pointerDowns)
	for _, tc := range []struct {
		name        string
		pointerType PointerType
		pointerID   int32
		pressure    float32
	}{
		{"touch", PointerTypeTouch, 7, 0.5},
		{"pen", PointerTypePen, 9, 0.75},
	} {
		if err := window.InjectPointerEvent(PointerInjection{
			EventType: PointerDown, X: bx, Y: by, Button: 1,
			PointerType: tc.pointerType, PointerID: tc.pointerID, Pressure: tc.pressure,
		}); err != nil {
			t.Fatalf("InjectPointerEvent(%s): %v", tc.name, err)
		}
		if err := window.InjectPointerEvent(PointerInjection{
			EventType: PointerUp, X: bx, Y: by, Button: 1,
			PointerType: tc.pointerType, PointerID: tc.pointerID,
		}); err != nil {
			t.Fatalf("InjectPointerEvent(%s up): %v", tc.name, err)
		}
		if len(pointerDowns) != before+1 {
			t.Fatalf("InjectPointerEvent(%s) down events = %+v", tc.name, pointerDowns)
		}
		pd := pointerDowns[len(pointerDowns)-1]
		if pd.PointerType != tc.pointerType || pd.PointerID != tc.pointerID ||
			pd.Pressure != tc.pressure || pd.Button != 1 {
			t.Fatalf("InjectPointerEvent(%s) event = %+v", tc.name, pd)
		}
		before = len(pointerDowns)
	}
	if err := window.InjectPointerEvent(PointerInjection{
		EventType: PointerDown, X: bx, Y: by, PointerType: PointerTypeTouch, PointerID: -1,
	}); err == nil {
		t.Fatal("negative pointer ID should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := window.InjectPointerEvent(PointerInjection{
		EventType: PointerDown, X: bx, Y: by, PointerType: PointerTypeTouch, Pressure: 1.5,
	}); err == nil {
		t.Fatal("out-of-range pressure should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if len(pointerDowns) != before {
		t.Fatalf("rejected pointer variants delivered events: %+v", pointerDowns)
	}
	if err := window.InjectPointerEvent(PointerInjection{
		EventType: PointerDown, X: bx, Y: by, Button: 2, PointerType: PointerTypeMouse,
	}); err != nil {
		t.Fatalf("InjectPointerEvent mouse: %v", err)
	}
	if err := window.InjectPointerEvent(PointerInjection{EventType: PointerUp, X: bx, Y: by, Button: 2}); err != nil {
		t.Fatalf("InjectPointerEvent mouse up: %v", err)
	}
	if len(pointerDowns) != before+1 || pointerDowns[len(pointerDowns)-1].Button != 2 {
		t.Fatalf("InjectPointerEvent pointer down = %+v", pointerDowns)
	}
}

func TestInputInjectionFileDropPublic(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	button := NewButton(window.Root(), "Drop", NewStyle().Width(180).Height(80), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := button.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("Layout = %+v, err=%v", rect, err)
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2

	var drops [][]string
	sub, err := window.OnFileDrop(func(paths []string) { drops = append(drops, paths) })
	if err != nil {
		t.Fatalf("OnFileDrop: %v", err)
	}
	defer sub.Close()

	paths := []string{`C:\archive\a.zip`, `D:\files\b 7z.7z`}
	if err := window.InjectFileDrop(paths, "", cx, cy); err != nil {
		t.Fatalf("InjectFileDrop paths: %v", err)
	}
	if len(drops) != 1 || len(drops[0]) != 2 || drops[0][0] != paths[0] || drops[0][1] != paths[1] {
		t.Fatalf("dropped paths = %q", drops)
	}
	if err := window.InjectFileDrop(nil, "hello drop", cx, cy); err != nil {
		t.Fatalf("InjectFileDrop text: %v", err)
	}
	if len(drops) != 2 || len(drops[1]) != 0 {
		t.Fatalf("text drop callbacks = %q", drops)
	}
	if err := window.InjectFileDrop(nil, "", cx, cy); err == nil {
		t.Fatal("expected empty drop error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := window.InjectFileDrop(paths, "both", cx, cy); err == nil {
		t.Fatal("expected mixed drop error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := window.InjectFileDrop([]string{"bad\x00path"}, "", cx, cy); err == nil {
		t.Fatal("expected NUL path error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := window.InjectFileDrop(paths, "", float32(math.NaN()), cy); err == nil {
		t.Fatal("expected non-finite drop error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if len(drops) != 2 {
		t.Fatalf("failed drops delivered callbacks: %q", drops)
	}
}

type injectionMarshalingState struct {
	textPtrNil bool
	text       string
	textLength uint32

	editingText      string
	editingLength    uint32
	editingSelStart  int32
	editingSelEnd    int32
	editingCompStart int32
	editingCompEnd   int32

	candidatePtrNil   bool
	candidates        []string
	candidateCount    uint32
	selectedCandidate int32

	dropPathsPtrNil bool
	dropPaths       []string
	dropTextPtrNil  bool
	dropText        string
	dropTextLength  uint32
	dropX           float32
	dropY           float32

	wheelX, wheelY, wheelDX, wheelDY float32
	wheelModifiers                   uint32

	pointerEventType   int32
	pointerX, pointerY float32
	pointerButton      uint32
	pointerType        int32
	pointerID          int32
	pointerPressure    float32
	pointerCalls       int

	textStatus       int32
	editingStatus    int32
	candidatesStatus int32
	fileDropStatus   int32
	wheelStatus      int32
	pointerStatus    int32
}

func TestInputInjectionMarshalingAndErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	state := &injectionMarshalingState{
		textStatus: cabi.OK, editingStatus: cabi.ErrInvalidArgument, candidatesStatus: cabi.OK,
		fileDropStatus: cabi.ErrIO, wheelStatus: cabi.OK, pointerStatus: cabi.OK,
	}
	cloned := *app.api
	cloned.ContextInjectText = func(_ unsafe.Pointer, utf8 *byte, length uint32) int32 {
		state.textPtrNil = utf8 == nil
		state.textLength = length
		if utf8 != nil && length != 0 {
			state.text = cStringN(utf8, length)
		} else {
			state.text = ""
		}
		return state.textStatus
	}
	cloned.ContextInjectTextEditing = func(_ unsafe.Pointer, utf8 *byte, length uint32, selectionStart, selectionEnd, compositionStart, compositionEnd int32) int32 {
		state.editingText = ""
		if utf8 != nil && length != 0 {
			state.editingText = cStringN(utf8, length)
		}
		state.editingLength = length
		state.editingSelStart = selectionStart
		state.editingSelEnd = selectionEnd
		state.editingCompStart = compositionStart
		state.editingCompEnd = compositionEnd
		return state.editingStatus
	}
	cloned.ContextInjectTextCandidates = func(_ unsafe.Pointer, candidates **byte, candidateCount uint32, selectedCandidate int32) int32 {
		state.candidatePtrNil = candidates == nil
		state.candidateCount = candidateCount
		state.selectedCandidate = selectedCandidate
		state.candidates = nil
		if candidates != nil {
			raw := unsafe.Slice(candidates, int(candidateCount))
			for _, item := range raw {
				state.candidates = append(state.candidates, cGoString(item))
			}
		}
		return state.candidatesStatus
	}
	cloned.ContextInjectFileDrop = func(_ unsafe.Pointer, paths **byte, pathCount uint32, utf8 *byte, utf8Len uint32, x, y float32) int32 {
		state.dropPathsPtrNil = paths == nil
		state.dropPaths = nil
		if paths != nil {
			raw := unsafe.Slice(paths, int(pathCount))
			for _, item := range raw {
				state.dropPaths = append(state.dropPaths, cGoString(item))
			}
		}
		state.dropTextPtrNil = utf8 == nil
		state.dropTextLength = utf8Len
		if utf8 != nil && utf8Len != 0 {
			state.dropText = cStringN(utf8, utf8Len)
		} else {
			state.dropText = ""
		}
		state.dropX = x
		state.dropY = y
		return state.fileDropStatus
	}
	cloned.ContextInjectWheel = func(_ unsafe.Pointer, x, y, dx, dy float32, modifiers uint32) int32 {
		state.wheelX, state.wheelY, state.wheelDX, state.wheelDY, state.wheelModifiers = x, y, dx, dy, modifiers
		return state.wheelStatus
	}
	cloned.ContextInjectPointer = func(_ unsafe.Pointer, eventType int32, x, y float32, button uint32) int32 {
		state.pointerCalls++
		state.pointerEventType = eventType
		state.pointerX, state.pointerY = x, y
		state.pointerButton = button
		state.pointerType = int32(PointerTypeMouse)
		state.pointerID = 0
		state.pointerPressure = 0
		return state.pointerStatus
	}
	cloned.ContextInjectPointerEx = func(_ unsafe.Pointer, eventType int32, x, y float32, button uint32, pointerType, pointerID int32, pressure float32) int32 {
		state.pointerCalls++
		state.pointerEventType = eventType
		state.pointerX, state.pointerY = x, y
		state.pointerButton = button
		state.pointerType = pointerType
		state.pointerID = pointerID
		state.pointerPressure = pressure
		return state.pointerStatus
	}
	win.api = &cloned

	if err := win.InjectText("héllo"); err != nil {
		t.Fatalf("InjectText: %v", err)
	}
	if state.text != "héllo" || state.textLength != uint32(len("héllo")) || state.textPtrNil {
		t.Fatalf("InjectText marshal = %+v", state)
	}
	if err := win.InjectText(""); err != nil {
		t.Fatalf("InjectText empty: %v", err)
	}
	if state.text != "" || state.textLength != 0 || !state.textPtrNil {
		t.Fatalf("InjectText empty marshal nil=%v len=%d text=%q", state.textPtrNil, state.textLength, state.text)
	}
	state.textStatus = cabi.ErrOutOfMemory
	if err := win.InjectText("x"); err == nil {
		t.Fatal("expected InjectText status error")
	} else {
		requireStatus(t, err, StatusOutOfMemory)
	}
	state.textStatus = cabi.OK

	if err := win.InjectTextEditing("ni", 2, 1, 0, 2); err == nil {
		t.Fatal("expected editing status error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if state.editingText != "ni" || state.editingLength != 2 ||
		state.editingSelStart != 2 || state.editingSelEnd != 1 ||
		state.editingCompStart != 0 || state.editingCompEnd != 2 {
		t.Fatalf("InjectTextEditing marshal = %+v", state)
	}
	state.editingStatus = cabi.OK
	if err := win.InjectTextEditing("", 0, 0, 0, 0); err != nil {
		t.Fatalf("InjectTextEditing empty: %v", err)
	}
	if state.editingLength != 0 || state.editingText != "" || state.editingSelStart != 0 || state.editingCompEnd != 0 {
		t.Fatalf("InjectTextEditing empty marshal = %+v", state)
	}

	if err := win.InjectTextCandidates([]string{"甲", "乙", ""}, 1); err != nil {
		t.Fatalf("InjectTextCandidates: %v", err)
	}
	if state.candidatePtrNil || state.candidateCount != 3 || state.selectedCandidate != 1 ||
		len(state.candidates) != 3 || state.candidates[0] != "甲" || state.candidates[1] != "乙" || state.candidates[2] != "" {
		t.Fatalf("InjectTextCandidates marshal = %+v", state)
	}
	if err := win.InjectTextCandidates(nil, -1); err != nil {
		t.Fatalf("InjectTextCandidates nil: %v", err)
	}
	if !state.candidatePtrNil || state.candidateCount != 0 || state.selectedCandidate != -1 {
		t.Fatalf("InjectTextCandidates nil marshal = %+v", state)
	}
	state.candidatesStatus = cabi.ErrLimit
	if err := win.InjectTextCandidates([]string{"a"}, 0); err == nil {
		t.Fatal("expected candidate status error")
	} else {
		requireStatus(t, err, StatusLimit)
	}
	state.candidatesStatus = cabi.OK

	paths := []string{`C:\one.zip`, `D:\two files.zip`}
	if err := win.InjectFileDrop(paths, "", 12.5, 22.5); err == nil {
		t.Fatal("expected file-drop status error")
	} else {
		requireStatus(t, err, StatusIO)
	}
	if state.dropPathsPtrNil || len(state.dropPaths) != 2 || state.dropPaths[0] != paths[0] || state.dropPaths[1] != paths[1] ||
		!state.dropTextPtrNil || state.dropTextLength != 0 || state.dropX != 12.5 || state.dropY != 22.5 {
		t.Fatalf("InjectFileDrop paths marshal = %+v", state)
	}
	state.fileDropStatus = cabi.OK
	if err := win.InjectFileDrop(nil, "héllo drop", -1, 2); err != nil {
		t.Fatalf("InjectFileDrop text: %v", err)
	}
	if !state.dropPathsPtrNil || len(state.dropPaths) != 0 || state.dropTextPtrNil ||
		state.dropText != "héllo drop" || state.dropTextLength != uint32(len("héllo drop")) ||
		state.dropX != -1 || state.dropY != 2 {
		t.Fatalf("InjectFileDrop text marshal = %+v", state)
	}

	state.wheelStatus = cabi.ErrInvalidArgument
	if err := win.InjectWheel(1, 2, 3, 4, 5); err == nil {
		t.Fatal("expected wheel status error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if state.wheelX != 1 || state.wheelY != 2 || state.wheelDX != 3 || state.wheelDY != 4 || state.wheelModifiers != 5 {
		t.Fatalf("InjectWheel marshal = %+v", state)
	}
	state.wheelStatus = cabi.OK

	calls := state.pointerCalls
	if err := win.InjectPointerEvent(PointerInjection{
		EventType: PointerDown, X: 1, Y: 2, Button: 1,
		PointerType: PointerTypeTouch, PointerID: 7, Pressure: 0.5,
	}); err != nil {
		t.Fatalf("InjectPointerEvent touch: %v", err)
	}
	if state.pointerCalls != calls+1 || state.pointerEventType != PointerDown ||
		state.pointerX != 1 || state.pointerY != 2 || state.pointerButton != 1 ||
		state.pointerType != int32(PointerTypeTouch) || state.pointerID != 7 ||
		state.pointerPressure != 0.5 {
		t.Fatalf("InjectPointerEvent touch marshal = %+v", state)
	}
	state.pointerStatus = cabi.ErrBusy
	if err := win.InjectPointerEvent(PointerInjection{
		EventType: PointerMove, X: 3, Y: 4, Button: 3,
		PointerType: PointerTypePen, PointerID: 9, Pressure: 0.75,
	}); err == nil {
		t.Fatal("expected pointer status error")
	} else {
		requireStatus(t, err, StatusBusy)
	}
	if state.pointerCalls != calls+2 || state.pointerEventType != PointerMove ||
		state.pointerX != 3 || state.pointerY != 4 || state.pointerButton != 3 ||
		state.pointerType != int32(PointerTypePen) || state.pointerID != 9 ||
		state.pointerPressure != 0.75 {
		t.Fatalf("InjectPointerEvent pen marshal = %+v", state)
	}
	state.pointerStatus = cabi.OK
	beforeInvalid := state.pointerCalls
	for name, event := range map[string]PointerInjection{
		"pointer type":  {EventType: PointerDown, X: 1, Y: 2, PointerType: PointerType(99)},
		"negative ID":   {EventType: PointerDown, X: 1, Y: 2, PointerType: PointerTypeTouch, PointerID: -1},
		"low pressure":  {EventType: PointerDown, X: 1, Y: 2, PointerType: PointerTypePen, Pressure: -0.1},
		"high pressure": {EventType: PointerDown, X: 1, Y: 2, PointerType: PointerTypePen, Pressure: 1.1},
		"NaN pressure":  {EventType: PointerDown, X: 1, Y: 2, PointerType: PointerTypePen, Pressure: float32(math.NaN())},
	} {
		if err := win.InjectPointerEvent(event); err == nil {
			t.Fatalf("InjectPointerEvent(%s) succeeded", name)
		} else {
			requireStatus(t, err, StatusInvalidArgument)
		}
	}
	if state.pointerCalls != beforeInvalid {
		t.Fatal("invalid pointer fields reached native call")
	}

	// Closed window and wrong-thread calls fail before reaching native code.
	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := win.InjectText("x"); err == nil {
		t.Fatal("expected closed-window text error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := win.InjectWheel(0, 0, 0, 1, 0); err == nil {
		t.Fatal("expected closed-window wheel error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := win.InjectFileDrop(paths, "", 0, 0); err == nil {
		t.Fatal("expected closed-window drop error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	// Use a fresh real headless window for the owner-thread rejection check.
	win2 := newHeadlessTestWindow(t, app)
	errCh := make(chan error, 1)
	go func() {
		errCh <- win2.InjectText("off-thread")
	}()
	err := <-errCh
	if err == nil {
		t.Fatal("expected wrong-thread text error")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusWrongThread {
			t.Fatalf("wrong-thread error = %v, want StatusWrongThread", err)
		}
	}
}

func TestInputInjectionConstants(t *testing.T) {
	if PointerDown != 0 || PointerUp != 1 || PointerMove != 2 || PointerEnter != 3 ||
		PointerLeave != 4 || PointerCancel != 21 || KeyDown != 6 || KeyUp != 7 ||
		KeyTab != 9 || KeyEnter != 13 {
		t.Fatal("unexpected input injection event/key constants")
	}
}
