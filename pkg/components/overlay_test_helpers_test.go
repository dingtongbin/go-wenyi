// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func requireOK(t *testing.T, err error, context string) {
	t.Helper()
	if err != nil {
		t.Fatalf("%s: %v", context, err)
	}
}

func childCount(t *testing.T, parent *wenyi.Element) int {
	t.Helper()
	children, err := parent.Children()
	if err != nil {
		t.Fatalf("Children: %v", err)
	}
	return len(children)
}

func newForeignAppElement(t *testing.T) *wenyi.Element {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:    200,
		Height:   160,
		Headless: true,
		Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("foreign NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	window, err := app.NewWindow(wenyi.WindowOptions{Title: "foreign", Show: false})
	if err != nil {
		t.Fatalf("foreign NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = window.Close() })
	button, err := wenyi.NewButtonE(window.Root(), "Foreign", wenyi.NewStyle().Width(60).Height(24), wenyi.TextStyle{})
	if err != nil {
		t.Fatalf("foreign button: %v", err)
	}
	return button
}

func requireFloatNear(t *testing.T, got, want float64, label string) {
	t.Helper()
	if math.IsNaN(got) || math.IsInf(got, 0) || math.Abs(got-want) > 0.05 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func rightClickAt(t *testing.T, window *wenyi.Window, x, y float32) {
	t.Helper()
	if err := window.InjectPointer(wenyi.PointerMove, x, y, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerDown, x, y, wenyi.PointerButtonRight); err != nil {
		t.Fatalf("InjectPointer right down: %v", err)
	}
	if err := window.InjectPointer(wenyi.PointerUp, x, y, wenyi.PointerButtonRight); err != nil {
		t.Fatalf("InjectPointer right up: %v", err)
	}
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}

func pressKey(t *testing.T, window *wenyi.Window, key int32) {
	t.Helper()
	if err := window.InjectKey(wenyi.KeyDown, key, 0); err != nil {
		t.Fatalf("InjectKey key %d: %v", key, err)
	}
}
