// SPDX-License-Identifier: Apache-2.0

package wenyi

// RequestClose queues WY_WINDOW_EVENT_CLOSE_REQUESTED for the window without
// destroying native state. It is safe to call from window event, component and
// menu callbacks while Window.Run is pumping events: the next pump delivers
// the request, Window.Run observes WindowEvent.Quit and returns normally, and
// the caller closes the window or app after Run returns. Do not call
// Window.Close inside a callback while Run is active.
//
// Headless windows have no native event queue and return StatusUnsupported.
// Closed, nil or otherwise invalid windows return a structured *Error with
// StatusInvalidHandle.
func (w *Window) RequestClose() error {
	const op = "Window.RequestClose"
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless || w.native == nil {
		return &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native close-request queue"}
	}
	status := w.api.WindowRequestClose(w.native)
	return opError(w.ctx, op, status)
}

// RequestQuit asks the application runtime to quit through
// wy_context_request_quit. The next Window.Run iteration observes the shared
// quit flag and returns normally. It is safe to call from any callback,
// including a File -> Exit menu action; close the window or app after
// Window.Run returns rather than destroying the window inside the callback.
//
// Calling RequestQuit on a closed or nil App returns a structured *Error with
// StatusInvalidHandle.
func (a *App) RequestQuit() error {
	const op = "App.RequestQuit"
	if !a.alive() {
		return invalidHandleError(op)
	}
	a.api.ContextRequestQuit(a.ctx)
	return nil
}

// ShouldQuit reports whether the application runtime has a pending quit
// request (for example from App.RequestQuit or the platform).
func (a *App) ShouldQuit() bool {
	if !a.alive() {
		return false
	}
	return a.api.ContextShouldQuit(a.ctx) != 0
}
