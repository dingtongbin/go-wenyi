// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// SurfaceDesc mirrors wy_surface_desc and configures a standalone presentation
// surface created by App.NewSurface. NativeWindow and NativeDisplay are opaque
// platform-native handles (for example an OS window and display pointer) that
// are passed unchanged to the selected platform adapter and never dereferenced
// by Go or the native core. NativeWindow is required and must stay valid until
// the returned Surface is closed; NativeDisplay is optional. Width and Height
// are positive surface dimensions in physical pixels. PresentMode selects the
// requested wy_present_mode; PresentModeDefault inherits the App context's
// configured default present mode. Explicit unsupported modes fail creation
// with StatusUnsupported instead of silently falling back.
type SurfaceDesc struct {
	NativeWindow  unsafe.Pointer
	NativeDisplay unsafe.Pointer
	Width         int32
	Height        int32
	PresentMode   PresentMode
}

// Surface owns one standalone native presentation surface created by
// App.NewSurface (wy_surface*) and attached to the App context. Surface
// operations are owner-thread confined: create, resize, present, query and
// close it on the goroutine that created the App. Off-owner-thread calls
// return structured StatusWrongThread errors and leave the surface live.
//
// Close detaches and destroys the native presentation surface
// (wy_surface_destroy) and is idempotent and safe on nil receivers, repeated
// calls and after App.Close. App.Close destroys any remaining surfaces before
// the context is destroyed. After Close or App.Close, Resize, Present,
// PresentMode and QueryPresentMode return structured StatusInvalidHandle
// errors and Valid reports false. Closing a surface never closes its owning
// App, and no theme or package-global state is involved.
type Surface struct {
	mu     sync.Mutex
	app    *App
	api    *cabi.API
	ctx    unsafe.Pointer
	handle unsafe.Pointer
	closed bool
}

func validPresentMode(mode PresentMode) bool {
	switch mode {
	case PresentModeDefault, PresentModeVSync, PresentModeMailbox, PresentModeImmediate:
		return true
	default:
		return false
	}
}

// NewSurface creates a standalone presentation surface over desc.NativeWindow
// (wy_surface_create_ex) and returns its owning wrapper. The context is
// owner-thread confined; closed or nil Apps return StatusInvalidHandle and
// off-owner-thread calls return StatusWrongThread before native code is
// called. A nil NativeWindow, non-positive Width/Height or invalid PresentMode
// returns StatusInvalidArgument before native code is called. Platform/backend
// failures such as a missing software-present route or an unsupported explicit
// present mode return the native status (normally StatusUnsupported). The
// returned Surface is attached to this App and destroyed by Close or App.Close.
func (a *App) NewSurface(desc SurfaceDesc) (*Surface, error) {
	const op = "App.NewSurface"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	if desc.NativeWindow == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "surface native window must not be nil"}
	}
	if desc.Width <= 0 || desc.Height <= 0 {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "surface width and height must be positive"}
	}
	if !validPresentMode(desc.PresentMode) {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "surface present mode is invalid"}
	}
	raw := cabi.SurfaceDesc{}
	a.api.SurfaceDescInit(&raw)
	raw.NativeWindow = desc.NativeWindow
	raw.NativeDisplay = desc.NativeDisplay
	raw.Width = desc.Width
	raw.Height = desc.Height
	raw.PresentMode = int32(desc.PresentMode)
	var native unsafe.Pointer
	status := a.api.SurfaceCreateEx(a.ctx, &raw, &native)
	runtime.KeepAlive(&raw)
	if status != cabi.OK || native == nil {
		if native != nil {
			a.api.SurfaceDestroy(native)
		}
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, op, status)
	}
	s := &Surface{app: a, api: a.api, ctx: a.ctx, handle: native}
	a.addSurface(s)
	return s, nil
}

func (a *App) addSurface(s *Surface) {
	a.surfacesMu.Lock()
	a.surfaces = append(a.surfaces, s)
	a.surfacesMu.Unlock()
}

func (a *App) removeSurface(s *Surface) {
	a.surfacesMu.Lock()
	for i, candidate := range a.surfaces {
		if candidate == s {
			a.surfaces = append(a.surfaces[:i], a.surfaces[i+1:]...)
			break
		}
	}
	a.surfacesMu.Unlock()
}

// closeSurfaces destroys every remaining standalone surface and invalidates
// their wrappers. It is called by App.Close before wy_context_destroy so
// surface teardown always precedes context teardown.
func (a *App) closeSurfaces() {
	a.surfacesMu.Lock()
	surfaces := a.surfaces
	a.surfaces = nil
	a.surfacesMu.Unlock()
	for _, s := range surfaces {
		if s == nil {
			continue
		}
		s.mu.Lock()
		handle := s.handle
		api := s.api
		s.app = nil
		s.api = nil
		s.ctx = nil
		s.handle = nil
		s.closed = true
		s.mu.Unlock()
		if handle != nil && api != nil {
			api.SurfaceDestroy(handle)
		}
	}
}

func (s *Surface) liveLocked() bool {
	return s != nil && !s.closed && s.handle != nil && s.app != nil && s.app.alive() && s.api != nil && s.ctx != nil
}

func (s *Surface) surfaceContext(op string) (*App, *cabi.API, unsafe.Pointer, unsafe.Pointer, error) {
	if s == nil {
		return nil, nil, nil, nil, invalidHandleError(op)
	}
	s.mu.Lock()
	app, api, ctx, handle, closed := s.app, s.api, s.ctx, s.handle, s.closed
	s.mu.Unlock()
	if closed || handle == nil || app == nil || !app.alive() || api == nil || ctx == nil {
		return nil, nil, nil, nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(app, ctx, op); err != nil {
		return nil, nil, nil, nil, err
	}
	return app, api, ctx, handle, nil
}

// Valid reports whether the surface wrapper still refers to a live native
// presentation surface of a live App. Closed, nil or post-App.Close surfaces
// report false.
func (s *Surface) Valid() bool {
	if s == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.liveLocked()
}

// Resize updates the surface dimensions and resizes the attached context's
// layout viewport and render target (wy_surface_resize). Width and Height must
// be positive; invalid sizes return StatusInvalidArgument before native code
// is called and leave the surface unchanged. Closed, stale or nil surfaces
// return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread.
func (s *Surface) Resize(width, height int32) error {
	const op = "Surface.Resize"
	_, api, ctx, handle, err := s.surfaceContext(op)
	if err != nil {
		return err
	}
	if width <= 0 || height <= 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "surface width and height must be positive"}
	}
	status := api.SurfaceResize(handle, width, height)
	return opError(ctx, op, status)
}

// Present presents the last committed frame to the surface without
// synchronous readback (wy_present). It commits a frame when none is current.
// Closed, stale or nil surfaces return StatusInvalidHandle and off-owner-thread
// calls return StatusWrongThread; adapter/backend failures keep their native
// status (for example StatusUnsupported when software presentation fails).
func (s *Surface) Present() error {
	const op = "Surface.Present"
	_, api, ctx, handle, err := s.surfaceContext(op)
	if err != nil {
		return err
	}
	status := api.Present(ctx, handle)
	return opError(ctx, op, status)
}

// PresentMode reports the negotiated present mode of the attached surface
// (wy_surface_get_present_mode). Closed, stale or nil surfaces return
// StatusInvalidHandle and off-owner-thread calls return StatusWrongThread.
func (s *Surface) PresentMode() (PresentMode, error) {
	const op = "Surface.PresentMode"
	_, api, ctx, handle, err := s.surfaceContext(op)
	if err != nil {
		return PresentModeDefault, err
	}
	var mode int32
	status := api.SurfaceGetPresentMode(handle, &mode)
	runtime.KeepAlive(&mode)
	if status != cabi.OK {
		return PresentModeDefault, contextError(ctx, op, status)
	}
	return PresentMode(mode), nil
}

// QueryPresentMode reports whether the attached surface can honor mode without
// changing the active mode (wy_surface_query_present_mode). Unsupported modes
// report (false, nil) per the public header contract; an invalid mode value
// returns StatusInvalidArgument before native code is called. Closed, stale or
// nil surfaces return StatusInvalidHandle and off-owner-thread calls return
// StatusWrongThread.
func (s *Surface) QueryPresentMode(mode PresentMode) (bool, error) {
	const op = "Surface.QueryPresentMode"
	_, api, ctx, handle, err := s.surfaceContext(op)
	if err != nil {
		return false, err
	}
	if !validPresentMode(mode) {
		return false, &Error{Op: op, Status: StatusInvalidArgument, Message: "present mode is invalid"}
	}
	var supported uint8
	status := api.SurfaceQueryPresentMode(handle, int32(mode), &supported)
	runtime.KeepAlive(&supported)
	if status != cabi.OK {
		return false, contextError(ctx, op, status)
	}
	return supported != 0, nil
}

// Close detaches and destroys the native surface (wy_surface_destroy). It is
// idempotent and safe on nil receivers, repeated calls and after App.Close.
// Off-owner-thread calls while the App is live return StatusWrongThread and
// leave the surface live. Closed, nil or post-App.Close surfaces report
// Valid() == false and every other method returns StatusInvalidHandle.
func (s *Surface) Close() error {
	const op = "Surface.Close"
	if s == nil {
		return nil
	}
	s.mu.Lock()
	if s.closed || s.handle == nil {
		s.closed = true
		s.handle = nil
		s.mu.Unlock()
		return nil
	}
	app := s.app
	if app == nil || app.closed.Load() || app.ctx == nil {
		s.app = nil
		s.api = nil
		s.ctx = nil
		s.handle = nil
		s.closed = true
		s.mu.Unlock()
		return nil
	}
	if err := requireOwnerThread(app, app.ctx, op); err != nil {
		s.mu.Unlock()
		return err
	}
	api := s.api
	handle := s.handle
	s.app = nil
	s.api = nil
	s.ctx = nil
	s.handle = nil
	s.closed = true
	s.mu.Unlock()
	api.SurfaceDestroy(handle)
	app.removeSurface(s)
	return nil
}
