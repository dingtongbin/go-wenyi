// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Event class indices (WY_EVENT_CLASS_*).
const (
	EventClassPointer    uint32 = cabi.EventClassInputPointer
	EventClassKey        uint32 = cabi.EventClassInputKey
	EventClassText       uint32 = cabi.EventClassInputText
	EventClassIME        uint32 = cabi.EventClassInputIME
	EventClassFocus      uint32 = cabi.EventClassFocus
	EventClassActivation uint32 = cabi.EventClassActivation
	EventClassValue      uint32 = cabi.EventClassValue
	EventClassSelection  uint32 = cabi.EventClassSelection
	EventClassScroll     uint32 = cabi.EventClassScroll
	EventClassDragDrop   uint32 = cabi.EventClassDragDrop
	EventClassGesture    uint32 = cabi.EventClassGesture
	EventClassA11y       uint32 = cabi.EventClassA11y
	EventClassStyle      uint32 = cabi.EventClassStyle
	EventClassLifecycle  uint32 = cabi.EventClassLifecycle
	EventClassData       uint32 = cabi.EventClassData
	EventClassDiagnostic uint32 = cabi.EventClassDiagnostic
	EventClass3D         uint32 = cabi.EventClass3D
	EventClassCustom     uint32 = cabi.EventClassCustom
	EventClassTerm       uint32 = cabi.EventClassTerm
	EventClassMedia      uint32 = cabi.EventClassMedia
)

// EventClassAll matches every event class (WY_EVENT_CLASS_ALL).
const EventClassAll = cabi.EventClassAll

// Event propagation phases carried by Event.Phase (wy_component_event.phase).
const (
	EventPhaseCapture uint32 = 0
	EventPhaseTarget  uint32 = 1
	EventPhaseBubble  uint32 = 2
)

// Key component event IDs (wenyi_components.h).
const (
	EventPointerDown               uint32 = cabi.ComponentEventPointerDown
	EventPointerUp                 uint32 = cabi.ComponentEventPointerUp
	EventPointerMove               uint32 = cabi.ComponentEventPointerMove
	EventPointerEnter              uint32 = cabi.ComponentEventPointerEnter
	EventPointerLeave              uint32 = cabi.ComponentEventPointerLeave
	EventPointerCancel             uint32 = cabi.ComponentEventPointerCancel
	EventWheel                     uint32 = cabi.ComponentEventWheel
	EventGesture                   uint32 = cabi.ComponentEventGesture
	EventKeyDown                   uint32 = cabi.ComponentEventKeyDown
	EventKeyUp                     uint32 = cabi.ComponentEventKeyUp
	EventTextInput                 uint32 = cabi.ComponentEventTextInput
	EventTextEditing               uint32 = cabi.ComponentEventTextEditing
	EventTextCandidates            uint32 = cabi.ComponentEventTextCandidates
	EventFileDrop                  uint32 = cabi.ComponentEventFileDrop
	EventDragEnter                 uint32 = cabi.ComponentEventDragEnter
	EventDragOver                  uint32 = cabi.ComponentEventDragOver
	EventDragLeave                 uint32 = cabi.ComponentEventDragLeave
	EventTermOutput                uint32 = cabi.ComponentEventTermOutput
	EventTermTitleChanged          uint32 = cabi.ComponentEventTermTitleChanged
	EventTermBell                  uint32 = cabi.ComponentEventTermBell
	EventTermClipboard             uint32 = cabi.ComponentEventTermClipboard
	EventTermResize                uint32 = cabi.ComponentEventTermResize
	EventTermLinkActivated         uint32 = cabi.ComponentEventTermLinkActivated
	EventTermSearchChanged         uint32 = cabi.ComponentEventTermSearchChanged
	EventCameraChanged             uint32 = cabi.ComponentEventCameraChanged
	EventTransformChanged          uint32 = cabi.ComponentEventTransformChanged
	EventPicked                    uint32 = cabi.ComponentEventPicked
	EventView3DCameraChanged       uint32 = cabi.ComponentEventCameraChanged
	EventView3DTransformChanged    uint32 = cabi.ComponentEventTransformChanged
	EventView3DPicked              uint32 = cabi.ComponentEventPicked
	EventMediaStateChanged         uint32 = cabi.ComponentEventMediaStateChanged
	EventMediaMetadataChanged      uint32 = cabi.ComponentEventMediaMetadataChanged
	EventMediaPositionChanged      uint32 = cabi.ComponentEventMediaPositionChanged
	EventMediaEnded                uint32 = cabi.ComponentEventMediaEnded
	EventMediaError                uint32 = cabi.ComponentEventMediaError
	EventMediaBuffering            uint32 = cabi.ComponentEventMediaBuffering
	EventMediaBackendUnavailable   uint32 = cabi.ComponentEventMediaBackendUnavailable
	EventActivated                 uint32 = cabi.EventActivated
	EventToggled                   uint32 = cabi.EventToggled
	EventValueChanged              uint32 = cabi.EventValueChanged
	EventSelectionChanged          uint32 = cabi.EventSelectionChanged
	EventCheckedChanged            uint32 = cabi.EventCheckedChanged
	EventOpened                    uint32 = cabi.EventOpened
	EventClosed                    uint32 = cabi.EventClosed
	EventDismissed                 uint32 = cabi.EventDismissed
	EventSubmitted                 uint32 = cabi.EventSubmitted
	EventHoverChanged              uint32 = cabi.EventHoverChanged
	EventPressedChanged            uint32 = cabi.EventPressedChanged
	EventFocusChanged              uint32 = cabi.EventFocusChanged
	EventScrolled                  uint32 = cabi.EventScrolled
	EventItemActivated             uint32 = cabi.EventItemActivated
	EventItemSelected              uint32 = cabi.EventItemSelected
	EventDataChanged               uint32 = cabi.EventDataChanged
	EventVisibilityChanged         uint32 = cabi.EventVisibilityChanged
	EventEnabledChanged            uint32 = cabi.EventEnabledChanged
	EventA11yAction                uint32 = cabi.ComponentEventA11yAction
	EventConfirmed                 uint32 = cabi.EventConfirmed
	EventCanceled                  uint32 = cabi.EventCanceled
	EventShown                     uint32 = cabi.EventShown
	EventHidden                    uint32 = cabi.EventHidden
	EventAnimationCompleted        uint32 = cabi.ComponentEventAnimationCompleted
	EventExpandedChanged           uint32 = cabi.EventExpandedChanged
	EventIndeterminateChanged      uint32 = cabi.EventIndeterminateChanged
	EventLayoutChanged             uint32 = cabi.EventLayoutChanged
	EventDismissRequested          uint32 = cabi.EventDismissRequested
	EventTriggerChanged            uint32 = cabi.EventTriggerChanged
	EventCompositeActiveChanged    uint32 = cabi.EventCompositeActiveChanged
	EventCompositeSelectionChanged uint32 = cabi.EventCompositeSelectionChanged
	EventPresencePhaseChanged      uint32 = cabi.EventPresencePhaseChanged
	EventPresenceEnterCompleted    uint32 = cabi.EventPresenceEnterCompleted
	EventPresenceExitCompleted     uint32 = cabi.EventPresenceExitCompleted
	EventSlotChanged               uint32 = cabi.EventSlotChanged
	EventInvalidChanged            uint32 = cabi.EventInvalidChanged
)

// EventResult is a component event callback decision. Callbacks return
// EventStop to prevent the default action (for example to veto an overlay
// dismissal) or stop propagation; EventContinue allows normal handling.
type EventResult int32

const (
	EventContinue EventResult = EventResult(cabi.EventContinue)
	EventStop     EventResult = EventResult(cabi.EventStop)
)

// Component event flags (WY_COMPONENT_EVENT_FLAG_*).
const (
	EventFlagRepeat       uint32 = cabi.ComponentEventFlagRepeat
	EventFlagSecure       uint32 = cabi.ComponentEventFlagSecure
	EventFlagRawInput     uint32 = cabi.ComponentEventFlagRawInput
	EventFlagFocusVisible uint32 = cabi.ComponentEventFlagFocusVisible
)

// EventClassMask returns the bit mask for an event class index (0..63).
func EventClassMask(classIndex uint32) uint64 {
	return cabi.EventClassMask(classIndex)
}

// Subscription is an active component event subscription. Close releases the
// C subscription and the Go callback closure. It is safe to call Close more
// than once and safe to let App.Close release it.
type Subscription struct {
	app    *App
	scene  *sceneRef
	ctx    unsafe.Pointer
	target uint64
	subID  uint64
	cbID   uintptr

	mu     sync.Mutex
	closed bool
}

// Close releases the subscription. It must be called on the owner goroutine.
func (s *Subscription) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return nil
	}
	s.closed = true
	app := s.app
	scene := s.scene
	ctx := s.ctx
	target := s.target
	subID := s.subID
	cbID := s.cbID
	s.app = nil
	s.scene = nil
	s.ctx = nil
	s.target = 0
	s.subID = 0
	s.cbID = 0
	s.mu.Unlock()

	var err error
	if app != nil {
		app.untrackSubscription(s)
		if !app.closed.Load() && ctx != nil && scene != nil && scene.alive.Load() {
			// Mirror the C++ wrapper: only unsubscribe a still-live target.
			if app.api.ComponentIsValid(ctx, target) != 0 {
				if status := app.api.ComponentUnsubscribe(ctx, subID); status != cabi.OK {
					if status != cabi.ErrInvalidHandle && status != cabi.ErrNotFound {
						err = contextError(ctx, "wy_component_unsubscribe", status)
					}
				}
			}
		}
	}
	componentCallbacks.remove(cbID)
	return err
}

// releaseGoOnly drops the Go closure and marks the subscription closed without
// calling into a context that is being torn down.
func (s *Subscription) releaseGoOnly() {
	if s == nil {
		return
	}
	s.mu.Lock()
	if s.closed {
		s.mu.Unlock()
		return
	}
	s.closed = true
	app := s.app
	cbID := s.cbID
	s.app = nil
	s.scene = nil
	s.ctx = nil
	s.target = 0
	s.subID = 0
	s.cbID = 0
	s.mu.Unlock()
	if app != nil {
		app.untrackSubscription(s)
	}
	componentCallbacks.remove(cbID)
}

// Handle returns the native subscription handle, or 0 after Close.
func (s *Subscription) Handle() uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.subID
}

// Target returns the subscribed component handle, or 0 after Close.
func (s *Subscription) Target() uint64 {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.target
}

// Active reports whether the subscription has not been closed.
func (s *Subscription) Active() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return !s.closed
}

func (a *App) trackSubscription(s *Subscription) {
	a.subsMu.Lock()
	a.subscriptions[s] = struct{}{}
	a.subsMu.Unlock()
}

func (a *App) untrackSubscription(s *Subscription) {
	a.subsMu.Lock()
	delete(a.subscriptions, s)
	a.subsMu.Unlock()
}

func (a *App) releaseSubscriptionsForScene(scene *sceneRef) {
	if a == nil || scene == nil {
		return
	}
	a.subsMu.Lock()
	var matched []*Subscription
	for s := range a.subscriptions {
		s.mu.Lock()
		same := s.scene == scene
		s.mu.Unlock()
		if same {
			matched = append(matched, s)
		}
	}
	a.subsMu.Unlock()
	for _, s := range matched {
		s.releaseGoOnly()
	}
}

// Subscribe registers a raw component event subscription. A class mask of 0
// matches nothing; eventID 0 matches every event in the selected classes.
func (e *Element) Subscribe(classMask uint64, eventID uint32, fn func(Event)) (*Subscription, error) {
	return e.subscribeRaw(classMask, eventID, fn, nil, "Element.Subscribe")
}

// SubscribeResult registers a raw component event subscription whose callback
// returns EventStop to prevent the default action/stop propagation or
// EventContinue to continue normal handling.
func (e *Element) SubscribeResult(classMask uint64, eventID uint32, fn func(Event) EventResult) (*Subscription, error) {
	const op = "Element.SubscribeResult"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	return e.subscribeRaw(classMask, eventID, nil, fn, op)
}

func (e *Element) subscribeRaw(classMask uint64, eventID uint32, handle func(Event), decide func(Event) EventResult, op string) (*Subscription, error) {
	if e == nil || !e.Valid() {
		return nil, invalidHandleError(op)
	}
	if handle == nil && decide == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	ensureCallbacks()
	var callbackID uintptr
	if decide != nil {
		callbackID = componentCallbacks.addResult(decide)
	} else {
		callbackID = componentCallbacks.add(handle)
	}
	var subID uint64
	status := e.app.api.ComponentSubscribe(e.ctx, e.handle, classMask, eventID, componentEventCB, callbackID, &subID)
	runtime.KeepAlive(&subID)
	if status != cabi.OK || subID == 0 {
		componentCallbacks.remove(callbackID)
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(e.ctx, op, status)
	}
	sub := &Subscription{
		app:    e.app,
		scene:  e.scene,
		ctx:    e.ctx,
		target: e.handle,
		subID:  subID,
		cbID:   callbackID,
	}
	e.app.trackSubscription(sub)
	return sub, nil
}

func (e *Element) subscribeBool(classIndex, eventID uint32, fn func(bool)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.Subscribe", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(classIndex), eventID, func(ev Event) { fn(ev.Bool) })
}

func (e *Element) subscribeFloat(classIndex, eventID uint32, fn func(float64)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.Subscribe", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(classIndex), eventID, func(ev Event) { fn(ev.Float64) })
}

func (e *Element) subscribeInt(classIndex, eventID uint32, fn func(int64)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.Subscribe", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(classIndex), eventID, func(ev Event) { fn(ev.Int64) })
}

// OnActivate subscribes to WY_EVENT_ACTIVATED.
func (e *Element) OnActivate(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnActivate", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassActivation), cabi.EventActivated, fn)
}

// OnToggle subscribes to WY_EVENT_TOGGLED (checkbox/toggle checked state).
func (e *Element) OnToggle(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassValue, cabi.EventToggled, fn)
}

// OnValueChange subscribes to WY_EVENT_VALUE_CHANGED.
func (e *Element) OnValueChange(fn func(float64)) (*Subscription, error) {
	return e.subscribeFloat(cabi.EventClassValue, cabi.EventValueChanged, fn)
}

// OnIndeterminateChange subscribes to WY_EVENT_INDETERMINATE_CHANGED (value
// event class) on Checkbox and ProgressBar components. The callback receives
// the new WY_PROP_INDETERMINATE boolean and fires only when the value actually
// changes. Checkbox also reports the mixed accessibility value (0.5) while
// unchecked and indeterminate.
func (e *Element) OnIndeterminateChange(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassValue, cabi.EventIndeterminateChanged, fn)
}

// OnLayoutChanged subscribes to WY_EVENT_LAYOUT_CHANGED (lifecycle event class)
// and reports the node's new committed layout rect. The event fires after
// layout when the rect differs from the last reported rect; forced commits or
// sibling-only changes with an unchanged rect emit nothing.
func (e *Element) OnLayoutChanged(fn func(Rect)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnLayoutChanged", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventLayoutChanged, func(ev Event) {
		fn(ev.Rect)
	})
}

// OnSelect subscribes to the selection-changed value: WY_EVENT_SELECTION_CHANGED
// for controls such as Radio, or WY_EVENT_ITEM_SELECTED for List.
func (e *Element) OnSelect(fn func(int64)) (*Subscription, error) {
	if e != nil && e.typeID == cabi.TypeList {
		return e.subscribeInt(cabi.EventClassSelection, cabi.EventItemSelected, fn)
	}
	return e.subscribeInt(cabi.EventClassSelection, cabi.EventSelectionChanged, fn)
}

// OnTextInput subscribes to the committed text input event. The raw input
// phase that precedes the semantic text event is filtered so the callback runs
// once per committed text change.
func (e *Element) OnTextInput(fn func(string)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnTextInput", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassInputText), cabi.ComponentEventTextInput, func(ev Event) {
		if ev.Flags&cabi.ComponentEventFlagRawInput != 0 {
			return
		}
		fn(ev.Text)
	})
}

// OnHoverChange subscribes to WY_EVENT_HOVER_CHANGED (pointer input class).
func (e *Element) OnHoverChange(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassInputPointer, cabi.EventHoverChanged, fn)
}

// OnPressedChange subscribes to WY_EVENT_PRESSED_CHANGED (pointer input class).
func (e *Element) OnPressedChange(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassInputPointer, cabi.EventPressedChanged, fn)
}

// OnFocusChange subscribes to WY_EVENT_FOCUS_CHANGED.
func (e *Element) OnFocusChange(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassFocus, cabi.EventFocusChanged, fn)
}

// OnEnabledChange subscribes to WY_EVENT_ENABLED_CHANGED.
func (e *Element) OnEnabledChange(fn func(bool)) (*Subscription, error) {
	return e.subscribeBool(cabi.EventClassLifecycle, cabi.EventEnabledChanged, fn)
}

// OnScroll subscribes to WY_EVENT_SCROLLED (scroll areas and lists).
func (e *Element) OnScroll(fn func(float64)) (*Subscription, error) {
	return e.subscribeFloat(cabi.EventClassScroll, cabi.EventScrolled, fn)
}

// OnSelectionChanged is an alias for OnSelect.
func (e *Element) OnSelectionChanged(fn func(int64)) (*Subscription, error) {
	return e.OnSelect(fn)
}

// OnItemActivated subscribes to WY_EVENT_ITEM_ACTIVATED.
func (e *Element) OnItemActivated(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnItemActivated", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassActivation), cabi.EventItemActivated, fn)
}

// OnItemSelected subscribes to WY_EVENT_ITEM_SELECTED.
func (e *Element) OnItemSelected(fn func(int64)) (*Subscription, error) {
	return e.subscribeInt(cabi.EventClassSelection, cabi.EventItemSelected, fn)
}

// OnDismissed subscribes to WY_EVENT_DISMISSED.
func (e *Element) OnDismissed(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnDismissed", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventDismissed, fn)
}

// OnOpened subscribes to WY_EVENT_OPENED (Modal/Popup overlay lifecycle).
func (e *Element) OnOpened(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnOpened", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventOpened, fn)
}

// OnClosed subscribes to WY_EVENT_CLOSED (Modal/Popup overlay lifecycle).
func (e *Element) OnClosed(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnClosed", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventClosed, fn)
}

// OnShown subscribes to WY_EVENT_SHOWN (overlay/notification shown lifecycle).
func (e *Element) OnShown(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnShown", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventShown, fn)
}

// OnHidden subscribes to WY_EVENT_HIDDEN (overlay/notification hidden lifecycle).
func (e *Element) OnHidden(fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnHidden", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventHidden, fn)
}

// OnFileDrop subscribes the window root to WY_EVENT_FILE_DROP and delivers
// copied dropped file paths once per drop on the owner thread. Drops over any
// descendant bubble to the root subscription; the root's capture-phase copy
// of the same event is ignored so callbacks do not fire twice. Text drops
// carry no paths; use Window.Root().Subscribe(EventClassMask(
// EventClassDragDrop), EventFileDrop, fn) to inspect Event.DroppedText and
// Event.Paths (raw subscriptions see capture, target and bubble phases). The
// returned subscription is released by Subscription.Close, Window.Close and
// App.Close.
func (w *Window) OnFileDrop(fn func([]string)) (*Subscription, error) {
	if w == nil || !w.valid() || w.root == nil {
		return nil, invalidHandleError("Window.OnFileDrop")
	}
	if fn == nil {
		return nil, &Error{Op: "Window.OnFileDrop", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return w.root.Subscribe(EventClassMask(cabi.EventClassDragDrop), cabi.ComponentEventFileDrop, func(ev Event) {
		if ev.Phase == EventPhaseCapture {
			return
		}
		fn(ev.Paths)
	})
}
