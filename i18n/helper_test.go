// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func newTestApp(t *testing.T) *wenyi.App {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width: 640, Height: 480, Headless: true, Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("wenyi.NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newTestWindow(t *testing.T, app *wenyi.App) *wenyi.Window {
	t.Helper()
	window, err := app.NewWindow(wenyi.WindowOptions{Title: "i18n-test", Show: false})
	if err != nil {
		t.Fatalf("App.NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = window.Close() })
	return window
}

func requireStatus(t *testing.T, err error, want wenyi.Status) {
	t.Helper()
	if want == wenyi.StatusOK {
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		return
	}
	if err == nil {
		t.Fatalf("expected status %s, got nil", want.Name())
	}
	var structured *wenyi.Error
	if errors.As(err, &structured) {
		if structured.Status != want {
			t.Fatalf("status = %s, want %s (err: %v)", structured.Status.Name(), want.Name(), err)
		}
		return
	}
	var runtimeErr wenyi.RuntimeError
	if errors.As(err, &runtimeErr) {
		if runtimeErr.Status != want {
			t.Fatalf("status = %s, want %s (err: %v)", runtimeErr.Status.Name(), want.Name(), err)
		}
		return
	}
	t.Fatalf("error %v is not structured, want status %s", err, want.Name())
}
