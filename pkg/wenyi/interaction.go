// SPDX-License-Identifier: Apache-2.0

package wenyi

// FocusNext moves focus to the next (direction > 0) or previous (direction < 0)
// focusable accessibility node through wy_context_focus_next. Focusable nodes
// are enabled, visible nodes with WY_A11Y_FOCUSABLE; if nothing is focused,
// positive direction starts at the first focusable node and negative direction
// starts at the last. The call operates on the App context scene (the shared
// headless scene or primary framework window context). A zero direction
// returns a structured StatusInvalidArgument error before native dispatch;
// closed or nil Apps return StatusInvalidHandle and off-owner-thread calls
// return StatusWrongThread. Element-level FocusNext/FocusPrev action helpers
// remain unchanged.
func (a *App) FocusNext(direction int32) error {
	const op = "App.FocusNext"
	if !a.alive() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return err
	}
	if direction == 0 {
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "focus direction must be non-zero",
		}
	}
	status := a.api.ContextFocusNext(a.ctx, direction)
	return opError(a.ctx, op, status)
}

// a11yActionValue converts the optional Go accessibility action payload to the
// C float argument. nil selects 0; numeric values must convert to a finite
// float32.
func a11yActionValue(value any) (float32, bool) {
	switch v := value.(type) {
	case nil:
		return 0, true
	case float32:
		return v, finiteFloat32(v)
	case float64:
		converted := float32(v)
		return converted, finiteFloat32(converted)
	case int:
		return float32(v), true
	case int8:
		return float32(v), true
	case int16:
		return float32(v), true
	case int32:
		return float32(v), true
	case int64:
		return float32(v), true
	case uint:
		return float32(v), true
	case uint8:
		return float32(v), true
	case uint16:
		return float32(v), true
	case uint32:
		return float32(v), true
	case uint64:
		return float32(v), true
	default:
		return 0, false
	}
}

// A11yAction invokes an accessibility action on node through
// wy_context_a11y_action. action must be one of A11yActionFocus,
// A11yActionActivate, A11yActionIncrement, A11yActionDecrement or
// A11yActionSetValue. value is an optional numeric action argument: nil means
// 0 and integer or float values are converted to the C float32 payload;
// non-numeric, non-finite or out-of-range values return structured
// StatusInvalidArgument errors before native dispatch. The action runs in the
// node's own scene context so headless scenes and native window scenes share
// the same path, dispatches synchronously (for example activation callbacks and
// range value updates run before return), and records a WY_EVENT_A11Y_ACTION
// event. Closed or nil Apps, nil/foreign/stale node handles return
// StatusInvalidHandle; off-owner-thread calls return StatusWrongThread; native
// validation failures keep their status and context message.
func (a *App) A11yAction(node *Element, action A11yAction, value any) error {
	const op = "App.A11yAction"
	if !a.alive() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return err
	}
	if action < A11yActionFocus || action > A11yActionSetValue {
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "unknown accessibility action",
		}
	}
	payload, ok := a11yActionValue(value)
	if !ok {
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "accessibility action value must be a finite number or nil",
		}
	}
	if node == nil || node.app != a || node.scene == nil || node.ctx == nil || node.handle == 0 {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(a, node.ctx, op); err != nil {
		return err
	}
	if !node.Valid() {
		return invalidHandleError(op)
	}
	status := a.api.ContextA11yAction(node.ctx, node.handle, int32(action), payload)
	return opError(node.ctx, op, status)
}
