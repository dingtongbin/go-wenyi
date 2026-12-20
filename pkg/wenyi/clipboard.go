// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ClipboardReadText reads the system clipboard text through the selected
// platform adapter (wy_context_clipboard_read_text). Returned UTF-8 bytes are
// copied from the library-owned wy_buffer before it is released; the caller
// receives a Go string and no borrowed memory escapes. An empty clipboard
// succeeds with an empty string. Adapters without the clipboard route (for
// example the headless adapter) return StatusUnsupported; closed or nil Apps
// return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread.
func (a *App) ClipboardReadText() (string, error) {
	const op = "App.ClipboardReadText"
	if !a.alive() {
		return "", invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return "", err
	}
	var buffer unsafe.Pointer
	status := a.api.ContextClipboardReadText(a.ctx, &buffer)
	runtime.KeepAlive(&buffer)
	if status != cabi.OK {
		if buffer != nil {
			a.api.BufferRelease(buffer)
		}
		return "", contextError(a.ctx, op, status)
	}
	if buffer == nil {
		return "", &Error{Op: op, Status: StatusInvalidState, Message: "clipboard read produced no output buffer"}
	}
	var size uint32
	data := a.api.BufferData(buffer, &size)
	runtime.KeepAlive(&size)
	var text string
	if data != nil && size != 0 {
		text = cStringN(data, size)
	}
	a.api.BufferRelease(buffer)
	return text, nil
}

// ClipboardWriteText replaces the system clipboard with UTF-8 text through the
// selected platform adapter (wy_context_clipboard_write_text). The byte length
// is passed explicitly and the core copies the input before returning. Text
// containing a NUL byte, oversized input and closed/nil Apps return structured
// errors; adapters without the clipboard route (for example the headless
// adapter) return StatusUnsupported and off-owner-thread calls return
// StatusWrongThread.
func (a *App) ClipboardWriteText(text string) error {
	const op = "App.ClipboardWriteText"
	if !a.alive() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return err
	}
	size, err := cArgSize(op, text)
	if err != nil {
		return err
	}
	ptr := cBytes(text)
	status := a.api.ContextClipboardWriteText(a.ctx, ptr, size)
	runtime.KeepAlive(text)
	return opError(a.ctx, op, status)
}
