// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// DialogFilter describes one native file-dialog filter row. Patterns use the
// platform wildcard syntax, for example "*.txt" or "*.png;*.jpg". Both strings
// are UTF-8 and copied by the core when the dialog request is submitted.
type DialogFilter struct {
	Name    string
	Pattern string
}

// FileDialogOptions describes a native open-file or save-file dialog request.
// DefaultLocation is a UTF-8 directory for open dialogs or a full suggested
// file path for save dialogs. AllowMultiple is valid only for open dialogs and
// is rejected by SaveFileDialog. An empty Title uses the native default title
// "wenyi".
type FileDialogOptions struct {
	Title           string
	DefaultLocation string
	Filters         []DialogFilter
	AllowMultiple   bool
}

// FileDialogCallback receives a completed file-dialog request on the owner
// thread from the window event pump. Paths are copied UTF-8 strings. A user
// cancellation completes with an empty path list and a nil error; native or
// core failures complete with a structured *Error and no paths.
type FileDialogCallback func(paths []string, err error)

// DialogButtonNone disables the default or cancel button binding of a message
// dialog.
const DialogButtonNone = -1

// MessageDialogFlags mirrors the WY_MESSAGE_DIALOG_* severity bits.
type MessageDialogFlags uint32

const (
	MessageDialogError       MessageDialogFlags = MessageDialogFlags(cabi.MessageDialogError)
	MessageDialogWarning     MessageDialogFlags = MessageDialogFlags(cabi.MessageDialogWarning)
	MessageDialogInformation MessageDialogFlags = MessageDialogFlags(cabi.MessageDialogInformation)
)

// MessageDialogOptions describes a native message dialog. Buttons holds UTF-8
// button labels; when it is empty the native dialog shows a single "OK"
// button. DefaultButton and CancelButton are indices into Buttons, or -1
// (DialogButtonNone) for none; their zero value selects button 0. An empty
// Title uses the native default title "wenyi".
type MessageDialogOptions struct {
	Title         string
	Message       string
	Buttons       []string
	DefaultButton int
	CancelButton  int
	Flags         MessageDialogFlags
}

const (
	minInt32Value = -1 << 31
	maxInt32Value = 1<<31 - 1
)

// OpenFileDialog requests a native open-file dialog owned by the window.
// It returns immediately after the core copies the descriptor and its strings;
// callback runs later on the owner thread when the window event pump (for
// example Window.Run) delivers the native completion. Only one file dialog may
// be pending per window; a second request returns StatusInvalidState. Headless
// windows and adapters without the native dialog route return
// StatusUnsupported. A nil callback returns StatusInvalidArgument.
func (w *Window) OpenFileDialog(opts FileDialogOptions, callback FileDialogCallback) error {
	return w.requestFileDialog("Window.OpenFileDialog", false, opts, callback)
}

// SaveFileDialog requests a native save-file dialog owned by the window; the
// async completion contract matches OpenFileDialog. AllowMultiple is rejected
// with StatusInvalidArgument for save dialogs. Headless windows and adapters
// without the native dialog route return StatusUnsupported.
func (w *Window) SaveFileDialog(opts FileDialogOptions, callback FileDialogCallback) error {
	return w.requestFileDialog("Window.SaveFileDialog", true, opts, callback)
}

func (w *Window) requestFileDialog(op string, save bool, opts FileDialogOptions, callback FileDialogCallback) error {
	if !w.valid() {
		return invalidHandleError(op)
	}
	if w.headless {
		return &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native file dialog route"}
	}
	if callback == nil {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	ensureCallbacks()
	entry := &fileDialogEntry{window: w, op: op, callback: callback}
	id := fileDialogCallbacks.add(entry)
	w.dialogMu.Lock()
	if w.pendingDialogID != 0 {
		w.dialogMu.Unlock()
		fileDialogCallbacks.remove(id)
		return &Error{Op: op, Status: StatusInvalidState, Message: "a file dialog is already pending for this window"}
	}
	w.pendingDialogID = id
	w.dialogMu.Unlock()

	marshal := marshalFileDialogOptions(opts)
	var status int32
	if save {
		status = w.api.WindowSaveFileDialog(w.native, &marshal.desc, fileDialogCB, id)
	} else {
		status = w.api.WindowOpenFileDialog(w.native, &marshal.desc, fileDialogCB, id)
	}
	runtime.KeepAlive(&marshal)
	if status != cabi.OK {
		w.clearPendingDialog(id)
		fileDialogCallbacks.remove(id)
		return contextError(w.ctx, op, status)
	}
	return nil
}

// ShowMessageDialog shows a native message dialog owned by the window. It
// blocks the calling owner thread until the user dismisses the dialog and
// returns the selected zero-based button index. With no Buttons the core shows
// a single "OK" button. Headless windows and adapters without the native
// dialog route return -1 with StatusUnsupported; other failures return -1 with
// a structured *Error.
func (w *Window) ShowMessageDialog(opts MessageDialogOptions) (int, error) {
	const op = "Window.ShowMessageDialog"
	if !w.valid() {
		return -1, invalidHandleError(op)
	}
	if w.headless {
		return -1, &Error{Op: op, Status: StatusUnsupported, Message: "headless window has no native message dialog route"}
	}
	if opts.DefaultButton < minInt32Value || opts.DefaultButton > maxInt32Value ||
		opts.CancelButton < minInt32Value || opts.CancelButton > maxInt32Value {
		return -1, &Error{Op: op, Status: StatusInvalidArgument, Message: "message dialog button index is out of range"}
	}
	marshal := marshalMessageDialogOptions(opts)
	outButton := int32(-1)
	status := w.api.WindowShowMessageDialog(w.native, &marshal.desc, &outButton)
	runtime.KeepAlive(&marshal)
	runtime.KeepAlive(&outButton)
	if status != cabi.OK {
		return -1, contextError(w.ctx, op, status)
	}
	return int(outButton), nil
}

type fileDialogMarshal struct {
	desc    cabi.FileDialogDesc
	filters []cabi.DialogFilter
	buffers [][]byte
}

func marshalFileDialogOptions(opts FileDialogOptions) fileDialogMarshal {
	m := fileDialogMarshal{desc: cabi.DefaultFileDialogDesc()}
	title := opts.Title
	if title == "" {
		title = "wenyi"
	}
	titlePtr, titleBuf := cstr(title)
	locationPtr, locationBuf := cstr(opts.DefaultLocation)
	m.desc.Title = titlePtr
	m.desc.DefaultLocation = locationPtr
	if titleBuf != nil {
		m.buffers = append(m.buffers, titleBuf)
	}
	if locationBuf != nil {
		m.buffers = append(m.buffers, locationBuf)
	}
	if len(opts.Filters) != 0 {
		m.filters = make([]cabi.DialogFilter, len(opts.Filters))
		for i, filter := range opts.Filters {
			namePtr, nameBuf := cstr(filter.Name)
			patternPtr, patternBuf := cstr(filter.Pattern)
			m.filters[i] = cabi.DialogFilter{
				StructSize: cabi.SizeofDialogFilter,
				Name:       namePtr,
				Pattern:    patternPtr,
			}
			if nameBuf != nil {
				m.buffers = append(m.buffers, nameBuf)
			}
			if patternBuf != nil {
				m.buffers = append(m.buffers, patternBuf)
			}
		}
		m.desc.Filters = &m.filters[0]
		m.desc.FilterCount = uint32(len(m.filters))
	}
	m.desc.AllowMultiple = boolToU8(opts.AllowMultiple)
	return m
}

type messageDialogMarshal struct {
	desc       cabi.MessageDialogDesc
	buttonPtrs []*byte
	buffers    [][]byte
}

func marshalMessageDialogOptions(opts MessageDialogOptions) messageDialogMarshal {
	m := messageDialogMarshal{desc: cabi.DefaultMessageDialogDesc()}
	title := opts.Title
	if title == "" {
		title = "wenyi"
	}
	titlePtr, titleBuf := cstr(title)
	messagePtr, messageBuf := cstr(opts.Message)
	m.desc.Title = titlePtr
	m.desc.Message = messagePtr
	if titleBuf != nil {
		m.buffers = append(m.buffers, titleBuf)
	}
	if messageBuf != nil {
		m.buffers = append(m.buffers, messageBuf)
	}
	if len(opts.Buttons) != 0 {
		m.buttonPtrs = make([]*byte, len(opts.Buttons))
		for i, label := range opts.Buttons {
			ptr, buf := cstr(label)
			m.buttonPtrs[i] = ptr
			if buf != nil {
				m.buffers = append(m.buffers, buf)
			}
		}
		m.desc.Buttons = &m.buttonPtrs[0]
		m.desc.ButtonCount = uint32(len(m.buttonPtrs))
	}
	m.desc.DefaultButton = int32(opts.DefaultButton)
	m.desc.CancelButton = int32(opts.CancelButton)
	m.desc.Flags = uint32(opts.Flags)
	return m
}

// fileDialogEntry is one pending native file-dialog request. The registry
// entry is removed before the Go callback runs, so completion is one-shot and
// reentrant calls from the callback can start a fresh dialog.
type fileDialogEntry struct {
	window   *Window
	op       string
	callback FileDialogCallback
}

type fileDialogCallbackRegistry struct {
	mu      sync.RWMutex
	next    uintptr
	entries map[uintptr]*fileDialogEntry
}

var fileDialogCallbacks = &fileDialogCallbackRegistry{next: 1, entries: make(map[uintptr]*fileDialogEntry)}

func (r *fileDialogCallbackRegistry) add(entry *fileDialogEntry) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.entries[id] = entry
	return id
}

func (r *fileDialogCallbackRegistry) take(id uintptr) (*fileDialogEntry, bool) {
	if id == 0 {
		return nil, false
	}
	r.mu.Lock()
	entry, ok := r.entries[id]
	if ok {
		delete(r.entries, id)
	}
	r.mu.Unlock()
	return entry, ok
}

func (r *fileDialogCallbackRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.entries, id)
	r.mu.Unlock()
}

func (r *fileDialogCallbackRegistry) count() int {
	r.mu.RLock()
	n := len(r.entries)
	r.mu.RUnlock()
	return n
}

func (w *Window) clearPendingDialog(id uintptr) {
	if w == nil {
		return
	}
	w.dialogMu.Lock()
	if w.pendingDialogID == id {
		w.pendingDialogID = 0
	}
	w.dialogMu.Unlock()
}

func (w *Window) releasePendingDialog() {
	if w == nil {
		return
	}
	w.dialogMu.Lock()
	id := w.pendingDialogID
	w.pendingDialogID = 0
	w.dialogMu.Unlock()
	if id != 0 {
		fileDialogCallbacks.remove(id)
	}
}

// fileDialogThunk is the process-wide wy_file_dialog_fn callback. It returns a
// pointer-sized result because the Go runtime's Windows callback bridge
// requires one. Panics are contained so they never cross the C boundary.
func fileDialogThunk(user uintptr, status int32, paths **byte, pathCount uint32) (result uintptr) {
	defer func() {
		if recover() != nil {
			result = 0
		}
	}()
	entry, ok := fileDialogCallbacks.take(user)
	if !ok || entry == nil {
		return 0
	}
	if entry.window != nil {
		entry.window.clearPendingDialog(user)
	}
	if entry.window != nil && !entry.window.valid() {
		return 0
	}
	callback := entry.callback
	if callback == nil {
		return 0
	}
	if status != cabi.OK {
		callback(nil, &Error{Op: entry.op, Status: Status(status), Message: "native file dialog failed"})
		return 0
	}
	var picked []string
	if paths != nil && pathCount > 0 {
		raw := unsafe.Slice(paths, int(pathCount))
		picked = make([]string, len(raw))
		for i := range raw {
			picked[i] = cGoString(raw[i])
		}
	}
	callback(picked, nil)
	return 0
}
