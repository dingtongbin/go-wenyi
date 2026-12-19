// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"testing"
)

func newRuntimeTestApp(t *testing.T) (*App, *Runtime, *Window) {
	t.Helper()
	app, err := NewApp(AppOptions{Width: 800, Height: 600, Headless: true, Renderer: RendererSoftware})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	win, err := app.NewWindow(WindowOptions{Title: "runtime-test", Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	return app, app.Runtime(), win
}

func requireStatus(t *testing.T, err error, want Status) {
	t.Helper()
	if want == StatusOK {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected status %s, got nil", want.Name())
	}
	var structured *Error
	if errors.As(err, &structured) {
		if structured.Status != want {
			t.Fatalf("status = %s, want %s (err: %v)", structured.Status.Name(), want.Name(), err)
		}
		return
	}
	var runtimeErr RuntimeError
	if errors.As(err, &runtimeErr) {
		if runtimeErr.Status != want {
			t.Fatalf("status = %s, want %s (err: %v)", runtimeErr.Status.Name(), want.Name(), err)
		}
		return
	}
	t.Fatalf("error %v is not structured, want status %s", err, want.Name())
}
