// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"strings"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// CapturedImage owns a library-created wy_image handle returned by
// App.CaptureImage or Window.CaptureImage. The native capture is released by
// Close (wy_image_release); the Go wrapper is standalone and remains safe to
// inspect or close even after the originating App has closed. Data returns
// Go-owned copies of the RGBA8 pixels, so no borrowed native pointer escapes.
//
// The existing Image type in this package is the raw scene Image node; the
// captured frame type is named CapturedImage to avoid changing that public
// type.
type CapturedImage struct {
	mu     sync.Mutex
	api    *cabi.API
	handle unsafe.Pointer
	width  int
	height int
	stride int
}

// captureImage wraps one wy_image returned by a capture call. It validates the
// native geometry immediately so metadata getters remain consistent.
func captureImage(api *cabi.API, ctx unsafe.Pointer, op string, call func(out *unsafe.Pointer) int32) (*CapturedImage, error) {
	var native unsafe.Pointer
	status := call(&native)
	runtime.KeepAlive(&native)
	if status != cabi.OK || native == nil {
		if native != nil {
			api.ImageRelease(native)
		}
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(ctx, op, status)
	}
	var width, height, stride uint32
	data := api.ImageData(native, &width, &height, &stride)
	runtime.KeepAlive(&width)
	runtime.KeepAlive(&height)
	runtime.KeepAlive(&stride)
	if data == nil || width == 0 || height == 0 || uint64(stride) < uint64(width)*4 {
		api.ImageRelease(native)
		return nil, &Error{
			Op:      op,
			Status:  StatusInvalidState,
			Message: "capture returned an invalid image",
		}
	}
	return &CapturedImage{
		api:    api,
		handle: native,
		width:  int(width),
		height: int(height),
		stride: int(stride),
	}, nil
}

// CaptureImage captures the current context scene to a Go-owned wrapper over a
// native wy_image (wy_context_capture). It is owner-thread confined; closed or
// nil Apps return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread. The caller must Close the returned image to release the
// native capture buffer.
func (a *App) CaptureImage() (*CapturedImage, error) {
	const op = "App.CaptureImage"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	api := a.api
	ctx := a.ctx
	return captureImage(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.ContextCapture(ctx, out)
	})
}

// CaptureImage captures this window's current scene to a Go-owned wrapper over
// a native wy_image. Headless windows capture their shared context scene via
// wy_context_capture; native windows use wy_window_capture. Closed or nil
// windows return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread. The caller must Close the returned image to release the
// native capture buffer.
func (w *Window) CaptureImage() (*CapturedImage, error) {
	const op = "Window.CaptureImage"
	if !w.valid() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, err
	}
	api := w.api
	ctx := w.ctx
	if w.headless {
		return captureImage(api, ctx, op, func(out *unsafe.Pointer) int32 {
			return api.ContextCapture(ctx, out)
		})
	}
	native := w.native
	return captureImage(api, ctx, op, func(out *unsafe.Pointer) int32 {
		return api.WindowCapture(native, out)
	})
}

func (i *CapturedImage) liveLocked() bool {
	return i != nil && i.api != nil && i.handle != nil
}

// Valid reports whether the image still owns a live native capture.
func (i *CapturedImage) Valid() bool {
	if i == nil {
		return false
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	return i.liveLocked()
}

// Width returns the captured image width in pixels, or 0 for nil or closed
// images.
func (i *CapturedImage) Width() int {
	if i == nil {
		return 0
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return 0
	}
	return i.width
}

// Height returns the captured image height in pixels, or 0 for nil or closed
// images.
func (i *CapturedImage) Height() int {
	if i == nil {
		return 0
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return 0
	}
	return i.height
}

// Stride returns the byte distance between adjacent rows in the captured RGBA8
// buffer, or 0 for nil or closed images.
func (i *CapturedImage) Stride() int {
	if i == nil {
		return 0
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return 0
	}
	return i.stride
}

// Data returns a fresh Go-owned copy of the captured row-major RGBA8 pixels
// together with the image width, height and row stride in bytes (stride is at
// least width*4). The returned slice never aliases native memory; mutating it
// or closing the image does not affect later Data calls or earlier copies.
// Nil and closed images return nil and zero dimensions.
func (i *CapturedImage) Data() (pixels []byte, width, height, stride int) {
	if i == nil {
		return nil, 0, 0, 0
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return nil, 0, 0, 0
	}
	var w, h, s uint32
	data := i.api.ImageData(i.handle, &w, &h, &s)
	runtime.KeepAlive(&w)
	runtime.KeepAlive(&h)
	runtime.KeepAlive(&s)
	if data == nil || w == 0 || h == 0 || uint64(s) < uint64(w)*4 {
		return nil, 0, 0, 0
	}
	total := uint64(s) * uint64(h)
	maxInt := uint64(^uint(0) >> 1)
	if total == 0 || total > maxInt {
		return nil, 0, 0, 0
	}
	out := make([]byte, int(total))
	copy(out, unsafe.Slice(data, int(total)))
	runtime.KeepAlive(i.handle)
	return out, int(w), int(h), int(s)
}

// SaveBMP writes the captured image as a 32-bit BMP file (wy_image_save_bmp).
// A nil or closed image returns StatusInvalidHandle; an empty or NUL-containing
// path returns StatusInvalidArgument without calling native code; write
// failures surface the native StatusIO error.
func (i *CapturedImage) SaveBMP(path string) error {
	const op = "CapturedImage.SaveBMP"
	if i == nil {
		return invalidHandleError(op)
	}
	if path == "" {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "BMP path must not be empty"}
	}
	if strings.IndexByte(path, 0) >= 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "BMP path must not contain a NUL byte"}
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return invalidHandleError(op)
	}
	ptr, buf := cstr(path)
	status := i.api.ImageSaveBMP(i.handle, ptr)
	runtime.KeepAlive(ptr)
	runtime.KeepAlive(buf)
	if status != cabi.OK {
		return statusError(op, status)
	}
	return nil
}

// Close releases the native wy_image (wy_image_release). It is idempotent,
// safe on nil receivers and safe after the originating App has closed. Later
// Data calls return zero values and SaveBMP returns StatusInvalidHandle.
func (i *CapturedImage) Close() error {
	if i == nil {
		return nil
	}
	i.mu.Lock()
	defer i.mu.Unlock()
	if !i.liveLocked() {
		return nil
	}
	api := i.api
	handle := i.handle
	i.handle = nil
	i.width = 0
	i.height = 0
	i.stride = 0
	api.ImageRelease(handle)
	return nil
}

// lockCapturedImages locks two images in a deterministic address order so
// concurrent Close calls cannot deadlock a diff.
func lockCapturedImages(a, b *CapturedImage) func() {
	if a == b {
		a.mu.Lock()
		return a.mu.Unlock
	}
	if uintptr(unsafe.Pointer(a)) < uintptr(unsafe.Pointer(b)) {
		a.mu.Lock()
		b.mu.Lock()
		return func() {
			b.mu.Unlock()
			a.mu.Unlock()
		}
	}
	b.mu.Lock()
	a.mu.Lock()
	return func() {
		a.mu.Unlock()
		b.mu.Unlock()
	}
}

// DiffImages compares two captured RGBA images with wy_image_diff_json and
// returns the schema-1 wenyi.image.diff JSON document. tolerance is the maximum
// per-channel absolute error counted as a large error (uint8 enforces 0..255).
// Size mismatches succeed with an available:false size-mismatch document.
// Nil, closed or foreign images return StatusInvalidArgument.
func DiffImages(before, after *CapturedImage, tolerance uint8) (string, error) {
	const op = "DiffImages"
	if before == nil || after == nil {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "images must not be nil"}
	}
	unlock := lockCapturedImages(before, after)
	defer unlock()
	if !before.liveLocked() || !after.liveLocked() {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "images must be live"}
	}
	if before.api != after.api {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "images belong to different libraries"}
	}
	api := before.api
	var buffer unsafe.Pointer
	status := api.ImageDiffJSON(before.handle, after.handle, uint32(tolerance), &buffer)
	runtime.KeepAlive(&buffer)
	return diagnosticResult(api, op, status, buffer, nil)
}
