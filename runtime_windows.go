// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// AppWindow is a stable runtime window registry handle (wy_app_window).
type AppWindow uint64

// AppWindowState mirrors wy_app_window_state.
type AppWindowState uint32

const (
	AppWindowStateOpen           AppWindowState = AppWindowState(cabi.AppWindowStateOpen)
	AppWindowStateCloseRequested AppWindowState = AppWindowState(cabi.AppWindowStateCloseRequested)
)

// AppWindowDesc registers one runtime window. NativeWindow optionally
// associates an application-owned framework Window; the runtime never creates
// or destroys it and the Window must outlive the runtime record.
type AppWindowDesc struct {
	ID           uint64
	Parent       AppWindow
	Modal        bool
	NativeWindow *Window
	Name         string
}

// AppWindowInfo is a snapshot of one runtime window registry record.
type AppWindowInfo struct {
	State                AppWindowState
	Window               AppWindow
	Parent               AppWindow
	Modal                bool
	Focused              bool
	NativeAttached       bool
	PageStackSize        uint32
	PageStackIndex       uint32
	FocusRequests        uint64
	CloseRequests        uint64
	NativeParentForwards uint64
	NativeModalForwards  uint64
}

// WindowsAPI is the Go facade over the runtime window registry. It keeps no
// parallel window table; relationships, focus/close metadata and page stacks
// stay in the native runtime.
type WindowsAPI struct {
	rt *Runtime
}

func newWindowsAPI(rt *Runtime) *WindowsAPI {
	return &WindowsAPI{rt: rt}
}

// Register registers one runtime window. ID 0 asks the runtime to allocate a
// stable nonzero ID.
func (w *WindowsAPI) Register(desc AppWindowDesc) (AppWindow, error) {
	if w == nil {
		return 0, runtimeInvalidError("Windows.Register")
	}
	if err := w.rt.valid("Windows.Register"); err != nil {
		return 0, err
	}
	var native unsafe.Pointer
	if desc.NativeWindow != nil {
		if !desc.NativeWindow.valid() || desc.NativeWindow.native == nil {
			return 0, &Error{Op: "Windows.Register", Status: StatusInvalidArgument, Message: "native window must be a live framework window"}
		}
		native = desc.NativeWindow.native
	}
	var modal uint32
	if desc.Modal {
		modal = 1
	}
	name, keepName := cStr(desc.Name)
	raw := cabi.AppWindowDesc{
		StructSize:   cabi.SizeofAppWindowDesc,
		ID:           desc.ID,
		Parent:       uint64(desc.Parent),
		Modal:        modal,
		NativeWindow: native,
		Name:         name,
	}
	var out uint64
	status := w.rt.app.api.AppWindowRegister(w.rt.app.runtime, &raw, &out)
	runtime.KeepAlive(keepName)
	if status != cabi.OK {
		return 0, w.rt.appOpError("Windows.Register", status)
	}
	return AppWindow(out), nil
}

// Unregister removes one runtime window, disposing its pages, canceling its
// queued tasks, destroying its window-scoped store slices and removing its
// message/request subscriptions. The associated native window is not destroyed.
func (w *WindowsAPI) Unregister(window AppWindow) error {
	if w == nil {
		return runtimeInvalidError("Windows.Unregister")
	}
	if err := w.rt.valid("Windows.Unregister"); err != nil {
		return err
	}
	status := w.rt.app.api.AppWindowUnregister(w.rt.app.runtime, uint64(window))
	if status != cabi.OK {
		return w.rt.appOpError("Windows.Unregister", status)
	}
	if w.rt.messagesAPI != nil {
		w.rt.messagesAPI.cleanupWindow(window)
	}
	return nil
}

// Info snapshots one runtime window record.
func (w *WindowsAPI) Info(window AppWindow) (AppWindowInfo, error) {
	if w == nil {
		return AppWindowInfo{}, runtimeInvalidError("Windows.Info")
	}
	if err := w.rt.valid("Windows.Info"); err != nil {
		return AppWindowInfo{}, err
	}
	raw := cabi.AppWindowInfo{StructSize: cabi.SizeofAppWindowInfo}
	status := w.rt.app.api.AppWindowGetInfo(w.rt.app.runtime, uint64(window), &raw)
	if status != cabi.OK {
		return AppWindowInfo{}, w.rt.appOpError("Windows.Info", status)
	}
	return AppWindowInfo{
		State:                AppWindowState(raw.State),
		Window:               AppWindow(raw.Window),
		Parent:               AppWindow(raw.Parent),
		Modal:                raw.Modal != 0,
		Focused:              raw.Focused != 0,
		NativeAttached:       raw.NativeAttached != 0,
		PageStackSize:        raw.PageStackSize,
		PageStackIndex:       raw.PageStackIndex,
		FocusRequests:        raw.FocusRequests,
		CloseRequests:        raw.CloseRequests,
		NativeParentForwards: raw.NativeParentForwards,
		NativeModalForwards:  raw.NativeModalForwards,
	}, nil
}

// Count returns the number of registered runtime windows.
func (w *WindowsAPI) Count() (int, error) {
	if w == nil {
		return 0, runtimeInvalidError("Windows.Count")
	}
	if err := w.rt.valid("Windows.Count"); err != nil {
		return 0, err
	}
	var count uint32
	status := w.rt.app.api.AppWindowCount(w.rt.app.runtime, &count)
	if status != cabi.OK {
		return 0, w.rt.appOpError("Windows.Count", status)
	}
	return int(count), nil
}

// At returns the window handle at a registry index.
func (w *WindowsAPI) At(index uint32) (AppWindow, error) {
	if w == nil {
		return 0, runtimeInvalidError("Windows.At")
	}
	if err := w.rt.valid("Windows.At"); err != nil {
		return 0, err
	}
	var out uint64
	status := w.rt.app.api.AppWindowAt(w.rt.app.runtime, index, &out)
	if status != cabi.OK {
		return 0, w.rt.appOpError("Windows.At", status)
	}
	return AppWindow(out), nil
}

// All lists every registered runtime window in registration order.
func (w *WindowsAPI) All() ([]AppWindow, error) {
	count, err := w.Count()
	if err != nil {
		return nil, err
	}
	out := make([]AppWindow, count)
	for i := 0; i < count; i++ {
		window, err := w.At(uint32(i))
		if err != nil {
			return nil, err
		}
		out[i] = window
	}
	return out, nil
}

// SetNative attaches or detaches (native == nil) the application-owned native
// window. Changing association while pages exist is rejected with BUSY.
func (w *WindowsAPI) SetNative(window AppWindow, native *Window) error {
	if w == nil {
		return runtimeInvalidError("Windows.SetNative")
	}
	if err := w.rt.valid("Windows.SetNative"); err != nil {
		return err
	}
	var ptr unsafe.Pointer
	if native != nil {
		if !native.valid() || native.native == nil {
			return &Error{Op: "Windows.SetNative", Status: StatusInvalidArgument, Message: "native window must be a live framework window"}
		}
		ptr = native.native
	}
	status := w.rt.app.api.AppWindowSetNative(w.rt.app.runtime, uint64(window), ptr)
	return w.rt.appOpError("Windows.SetNative", status)
}

// SetParent reparents a runtime window and optionally makes it modal.
func (w *WindowsAPI) SetParent(window AppWindow, parent AppWindow, modal bool) error {
	if w == nil {
		return runtimeInvalidError("Windows.SetParent")
	}
	if err := w.rt.valid("Windows.SetParent"); err != nil {
		return err
	}
	var modalFlag uint32
	if modal {
		modalFlag = 1
	}
	status := w.rt.app.api.AppWindowSetParent(w.rt.app.runtime, uint64(window), uint64(parent), modalFlag)
	return w.rt.appOpError("Windows.SetParent", status)
}

// RequestFocus forwards focus (when a native window is attached) and updates
// native runtime focus metadata.
func (w *WindowsAPI) RequestFocus(window AppWindow) error {
	if w == nil {
		return runtimeInvalidError("Windows.RequestFocus")
	}
	if err := w.rt.valid("Windows.RequestFocus"); err != nil {
		return err
	}
	status := w.rt.app.api.AppWindowRequestFocus(w.rt.app.runtime, uint64(window))
	return w.rt.appOpError("Windows.RequestFocus", status)
}

// RequestClose requests close metadata/forwarding without unregistering.
func (w *WindowsAPI) RequestClose(window AppWindow) error {
	if w == nil {
		return runtimeInvalidError("Windows.RequestClose")
	}
	if err := w.rt.valid("Windows.RequestClose"); err != nil {
		return err
	}
	status := w.rt.app.api.AppWindowRequestClose(w.rt.app.runtime, uint64(window))
	return w.rt.appOpError("Windows.RequestClose", status)
}

// CancelClose cancels a pending close request and restores the open state.
func (w *WindowsAPI) CancelClose(window AppWindow) error {
	if w == nil {
		return runtimeInvalidError("Windows.CancelClose")
	}
	if err := w.rt.valid("Windows.CancelClose"); err != nil {
		return err
	}
	status := w.rt.app.api.AppWindowCancelClose(w.rt.app.runtime, uint64(window))
	return w.rt.appOpError("Windows.CancelClose", status)
}

// SyncNative explicitly re-applies parent/modal metadata to the associated
// native window; it is an idempotent no-op when metadata is already applied.
func (w *WindowsAPI) SyncNative(window AppWindow) error {
	if w == nil {
		return runtimeInvalidError("Windows.SyncNative")
	}
	if err := w.rt.valid("Windows.SyncNative"); err != nil {
		return err
	}
	status := w.rt.app.api.AppWindowSyncNative(w.rt.app.runtime, uint64(window))
	return w.rt.appOpError("Windows.SyncNative", status)
}
