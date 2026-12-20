// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestRequestCloseHeadlessInvalidAndErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	requireStatus(t, win.RequestClose(), StatusUnsupported)

	var nilWin *Window
	requireStatus(t, nilWin.RequestClose(), StatusInvalidHandle)

	cloned := *app.api
	cloned.WindowDestroy = func(unsafe.Pointer) {}
	var dummy byte
	win.api = &cloned
	win.native = unsafe.Pointer(&dummy)
	win.headless = false

	calls := 0
	cloned.WindowRequestClose = func(window unsafe.Pointer) int32 {
		if window != win.native {
			t.Errorf("RequestClose native = %p, want %p", window, win.native)
		}
		calls++
		return cabi.OK
	}
	if err := win.RequestClose(); err != nil {
		t.Fatalf("RequestClose: %v", err)
	}
	if calls != 1 {
		t.Fatalf("WindowRequestClose calls = %d, want 1", calls)
	}

	cloned.WindowRequestClose = func(unsafe.Pointer) int32 {
		calls++
		return cabi.ErrInvalidState
	}
	err := win.RequestClose()
	requireStatus(t, err, StatusInvalidState)
	if calls != 2 {
		t.Fatalf("WindowRequestClose calls = %d, want 2", calls)
	}

	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	requireStatus(t, win.RequestClose(), StatusInvalidHandle)
}

func TestRequestCloseStopsRunViaEventQueue(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	cloned := *app.api
	cloned.WindowDestroy = func(unsafe.Pointer) {}
	var dummy byte
	win.api = &cloned
	win.native = unsafe.Pointer(&dummy)
	win.headless = false

	closeCalls := 0
	deliverClose := false
	cloned.WindowRequestClose = func(unsafe.Pointer) int32 {
		closeCalls++
		deliverClose = true
		return cabi.OK
	}
	cloned.WindowNeedsFrame = func(unsafe.Pointer) uint8 { return 0 }
	cloned.WindowPumpEvents = func(_ unsafe.Pointer, fn uintptr, user uintptr) int32 {
		if fn != windowEventCB {
			t.Errorf("WindowPumpEvents fn = %#x, want %#x", fn, windowEventCB)
		}
		if deliverClose {
			deliverClose = false
			ev := cabi.WindowEvent{
				StructSize: cabi.SizeofWindowEvent,
				Type:       cabi.WindowEventCloseRequested,
			}
			if windowEventThunk(user, &ev) == 0 {
				t.Error("close-requested event should stop the pump")
			}
		}
		return cabi.OK
	}

	frames := 0
	events := 0
	err := win.Run(RunOptions{
		MaxFrames: 10,
		OnFrame: func(float64) {
			frames++
			if frames == 1 {
				if err := win.RequestClose(); err != nil {
					t.Errorf("RequestClose from OnFrame: %v", err)
				}
			}
		},
		OnEvent: func(WindowEvent) {
			events++
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if closeCalls != 1 || frames != 1 || events != 0 {
		t.Fatalf("Run close result: calls=%d frames=%d events=%d", closeCalls, frames, events)
	}
}

func TestRequestQuitStopsHeadlessRun(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	if app.ShouldQuit() {
		t.Fatal("fresh app ShouldQuit = true")
	}

	frames := 0
	err := win.Run(RunOptions{
		MaxFrames: 10,
		OnFrame: func(float64) {
			frames++
			if frames == 1 {
				if err := app.RequestQuit(); err != nil {
					t.Errorf("RequestQuit: %v", err)
				}
			}
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if frames != 1 {
		t.Fatalf("Run frames = %d, want 1", frames)
	}
	if !app.ShouldQuit() {
		t.Fatal("ShouldQuit after RequestQuit = false")
	}

	var nilApp *App
	requireStatus(t, nilApp.RequestQuit(), StatusInvalidHandle)
	if nilApp.ShouldQuit() {
		t.Fatal("nil app ShouldQuit = true")
	}
	app.Close()
	requireStatus(t, app.RequestQuit(), StatusInvalidHandle)
	if app.ShouldQuit() {
		t.Fatal("closed app ShouldQuit = true")
	}
}
