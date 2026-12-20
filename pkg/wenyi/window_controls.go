// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// requireNativeWindow rejects stale/nil window wrappers with
// StatusInvalidHandle and headless scene windows with StatusUnsupported before
// a window-scoped native call.
func (w *Window) requireNativeWindow(op string) error {
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless || w.native == nil {
		return &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native window"}
	}
	return nil
}

// Minimize minimizes the native window. Headless windows return
// StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) Minimize() error {
	const op = "Window.Minimize"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowMinimize(w.native))
}

// Maximize maximizes the native window. Headless windows return
// StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) Maximize() error {
	const op = "Window.Maximize"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowMaximize(w.native))
}

// Restore restores the native window from minimized/maximized state. Headless
// windows return StatusUnsupported; closed or nil windows return
// StatusInvalidHandle.
func (w *Window) Restore() error {
	const op = "Window.Restore"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowRestore(w.native))
}

// Resize requests a new logical client size for the native window
// (wy_window_resize). Non-positive or oversized dimensions fail with the
// native StatusInvalidArgument error; unsupported adapters return
// StatusUnsupported. Headless windows return StatusUnsupported; closed or nil
// windows return StatusInvalidHandle.
func (w *Window) Resize(width, height int32) error {
	const op = "Window.Resize"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	status := w.api.WindowResize(w.native, width, height)
	if status == cabi.OK {
		w.width = int(width)
		w.height = int(height)
	}
	return opError(w.ctx, op, status)
}

// Focus raises and focuses the native window (wy_window_focus). Adapters
// without a focus route return the native StatusUnsupported error. Headless
// windows return StatusUnsupported; closed or nil windows return
// StatusInvalidHandle.
func (w *Window) Focus() error {
	const op = "Window.Focus"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowFocus(w.native))
}

// Raise raises the native window in the native z-order without changing focus
// (wy_window_raise). Adapters without a raise route return the native
// StatusUnsupported error. Headless windows return StatusUnsupported; closed or
// nil windows return StatusInvalidHandle.
func (w *Window) Raise() error {
	const op = "Window.Raise"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowRaise(w.native))
}

// SetCursor sets the native window cursor shape (wy_cursor_shape). Adapters
// without a cursor route return the native StatusUnsupported error; invalid
// shapes fail with the native StatusInvalidArgument error. Headless windows
// return StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) SetCursor(shape Cursor) error {
	const op = "Window.SetCursor"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowSetCursor(w.native, int32(shape)))
}

// SetPointerCapture enables or disables pointer capture for the native window
// (wy_window_set_pointer_capture). Adapters without a capture route return the
// native StatusUnsupported error. Headless windows return StatusUnsupported;
// closed or nil windows return StatusInvalidHandle.
func (w *Window) SetPointerCapture(enabled bool) error {
	const op = "Window.SetPointerCapture"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowSetPointerCapture(w.native, boolToU8(enabled)))
}

// SetA11yEnabled opts the native window into or out of the platform native
// accessibility bridge (wy_window_set_a11y_enabled). Disabling succeeds for
// native windows; enabling returns the native StatusUnsupported error when the
// selected platform adapter has no native bridge. Headless windows return
// StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) SetA11yEnabled(enabled bool) error {
	const op = "Window.SetA11yEnabled"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowSetA11yEnabled(w.native, boolToU8(enabled)))
}

// SetParent sets or clears the native owner window. A nil parent detaches the
// window and clears modal state, so modal must be false when parent is nil.
// The parent must be a live native window owned by the same App. When a parent
// is supplied, the requested modal state is applied through
// wy_window_set_modal. Unsupported adapters surface the native
// StatusUnsupported error; headless windows return StatusUnsupported; closed or
// nil windows return StatusInvalidHandle.
func (w *Window) SetParent(parent *Window, modal bool) error {
	const op = "Window.SetParent"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	if parent == nil {
		if modal {
			return &Error{Op: op, Status: StatusInvalidArgument, Message: "modal window requires a parent"}
		}
		return opError(w.ctx, op, w.api.WindowSetParent(w.native, nil))
	}
	if !parent.valid() || parent.app != w.app || parent.native == nil {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "parent must be a live native window of the same App"}
	}
	status := w.api.WindowSetParent(w.native, parent.native)
	if status != cabi.OK {
		return contextError(w.ctx, op, status)
	}
	status = w.api.WindowSetModal(w.native, boolToU8(modal))
	if status != cabi.OK {
		return contextError(w.ctx, op, status)
	}
	return nil
}

// SetModal sets native modal state for the window (wy_window_set_modal). A
// modal window requires a parent set with SetParent; otherwise the native
// StatusInvalidState error is returned. Adapters without a modal route return
// the native StatusUnsupported error. Headless windows return
// StatusUnsupported; closed or nil windows return StatusInvalidHandle.
func (w *Window) SetModal(modal bool) error {
	const op = "Window.SetModal"
	if err := w.requireNativeWindow(op); err != nil {
		return err
	}
	return opError(w.ctx, op, w.api.WindowSetModal(w.native, boolToU8(modal)))
}
