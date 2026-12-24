// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func newTestApp(t *testing.T) *wenyi.App {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:    800,
		Height:   600,
		Headless: true,
		Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	return app
}

func newTestWindow(t *testing.T) (*wenyi.App, *wenyi.Window, *wenyi.Element) {
	t.Helper()
	app := newTestApp(t)
	window, err := app.NewWindow(wenyi.WindowOptions{Title: "controller-test", Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = window.Close() })
	root := window.Root()
	if root == nil || !root.Valid() {
		t.Fatalf("window root is invalid: %v", root.Err())
	}
	return app, window, root
}

func requireStatus(t *testing.T, err error, want wenyi.Status) *wenyi.Error {
	t.Helper()
	if err == nil {
		t.Fatalf("expected %s error, got nil", want.Name())
	}
	var structured *wenyi.Error
	if !errors.As(err, &structured) {
		t.Fatalf("error %v (%T) is not structured *wenyi.Error", err, err)
	}
	if structured.Status != want {
		t.Fatalf("status = %s, want %s (error: %v)", structured.Status.Name(), want.Name(), err)
	}
	return structured
}

func requireOK(t *testing.T, err error, context string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", context, err)
	}
}

func requireNear(t *testing.T, got, want float32, label string) {
	t.Helper()
	if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	if delta := got - want; delta < -0.05 || delta > 0.05 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func clickAt(t *testing.T, window *wenyi.Window, x, y float32) {
	t.Helper()
	if err := window.InjectPointer(wenyi.PointerMove, x, y, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerDown, x, y, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerUp, x, y, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
}
