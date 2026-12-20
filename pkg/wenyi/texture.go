// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

const maxTextureDimension = 8192

// TextureFormat mirrors wy_texture_format.
type TextureFormat int32

const (
	// TextureFormatRGBA8UNORM stores 8-bit RGBA channels without gamma
	// conversion (WY_TEXTURE_RGBA8_UNORM, the zero value).
	TextureFormatRGBA8UNORM TextureFormat = TextureFormat(cabi.TextureFormatRGBA8UNORM)
	// TextureFormatRGBA8SRGB stores 8-bit sRGB-encoded RGBA channels
	// (WY_TEXTURE_RGBA8_SRGB).
	TextureFormatRGBA8SRGB TextureFormat = TextureFormat(cabi.TextureFormatRGBA8SRGB)
)

// TextureDesc describes an RGBA8 texture upload. Pixels is row-major RGBA8
// data; Stride is the byte distance between rows and 0 selects Width*4. The
// core copies min(Stride, ...) rows during NewTexture, so the caller may reuse
// Pixels immediately after NewTexture returns. Width and Height must be in
// 1..8192, Stride must be at least Width*4, and len(Pixels) must cover
// Stride*Height bytes.
type TextureDesc struct {
	Width  int
	Height int
	Stride int
	Format TextureFormat
	Pixels []byte
}

// Texture is an opaque RGBA8 texture owned by an App context's shared resource
// store. It remains valid until Release or App.Close. Textures are
// owner-thread confined: create, use and release them on the goroutine that
// created the App.
type Texture struct {
	app    *App
	handle uint64
	width  int
	height int
	format TextureFormat
}

// NewTexture uploads RGBA8 pixels into a context-owned texture (wy_texture_create)
// and returns its handle wrapper. It must be called on the app owner thread;
// off-owner-thread calls return a structured *Error with StatusWrongThread.
// Invalid dimensions, formats, strides or pixel lengths return
// StatusInvalidArgument without touching native memory. The core copies the
// pixel bytes, so the Go slice can be modified or released after this call.
func (a *App) NewTexture(desc TextureDesc) (*Texture, error) {
	const op = "App.NewTexture"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	if desc.Width <= 0 || desc.Width > maxTextureDimension || desc.Height <= 0 || desc.Height > maxTextureDimension {
		return nil, &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "texture width and height must be between 1 and 8192",
		}
	}
	if desc.Format != TextureFormatRGBA8UNORM && desc.Format != TextureFormatRGBA8SRGB {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture format must be RGBA8 UNORM or sRGB"}
	}
	rowBytes := desc.Width * 4
	stride := desc.Stride
	if stride == 0 {
		stride = rowBytes
	}
	if stride < rowBytes {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture stride is smaller than width*4"}
	}
	if uint64(stride) > uint64(^uint32(0)) {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture stride exceeds the C ABI uint32 range"}
	}
	if len(desc.Pixels) == 0 || desc.Height > len(desc.Pixels)/stride {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture pixels are shorter than stride*height"}
	}
	raw := cabi.TextureDesc{
		StructSize: cabi.SizeofTextureDesc,
		Pixels:     unsafe.Pointer(&desc.Pixels[0]),
		Width:      uint32(desc.Width),
		Height:     uint32(desc.Height),
		Stride:     uint32(stride),
		Format:     int32(desc.Format),
	}
	handle := a.api.TextureCreate(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	runtime.KeepAlive(desc.Pixels)
	if handle == 0 {
		return nil, contextError(a.ctx, "wy_texture_create", cabi.ErrInvalidArgument)
	}
	return &Texture{
		app:    a,
		handle: handle,
		width:  desc.Width,
		height: desc.Height,
		format: desc.Format,
	}, nil
}

// Valid reports whether the texture handle is still live and its App has not
// been closed.
func (t *Texture) Valid() bool {
	return t != nil && t.app != nil && t.app.alive() && t.handle != 0
}

// Handle returns the raw wy_texture handle, or 0 for nil or released textures.
func (t *Texture) Handle() uint64 {
	if t == nil {
		return 0
	}
	return t.handle
}

// Width returns the texture width in pixels.
func (t *Texture) Width() int {
	if t == nil {
		return 0
	}
	return t.width
}

// Height returns the texture height in pixels.
func (t *Texture) Height() int {
	if t == nil {
		return 0
	}
	return t.height
}

// Format returns the texture format supplied at creation.
func (t *Texture) Format() TextureFormat {
	if t == nil {
		return 0
	}
	return t.format
}

// Release destroys the native texture (wy_texture_release). It is idempotent
// and safe to call after App.Close (a no-op once the context is gone). Release
// must run on the app owner thread while the app is alive; a call from another
// goroutine returns a structured *Error with StatusWrongThread and leaves the
// texture live. Image nodes referencing a released texture simply stop
// painting until they are destroyed or restyled; they do not resurrect it.
func (t *Texture) Release() error {
	const op = "Texture.Release"
	if t == nil || t.app == nil || t.handle == 0 {
		return nil
	}
	if t.app.closed.Load() {
		t.handle = 0
		return nil
	}
	if err := requireOwnerThread(t.app, t.app.ctx, op); err != nil {
		return err
	}
	handle := t.handle
	t.app.api.TextureRelease(t.app.ctx, handle)
	t.handle = 0
	return nil
}

// requireOwnerThread rejects calls from a goroutine other than the App owner
// thread before they reach context mutation.
func requireOwnerThread(a *App, ctx unsafe.Pointer, op string) error {
	if a == nil || ctx == nil {
		return invalidHandleError(op)
	}
	if a.api.ContextIsOwnerThread(ctx) == 0 {
		return &Error{
			Op:      op,
			Status:  StatusWrongThread,
			Message: "operation must run on the app owner thread",
		}
	}
	return nil
}
