// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	testTypeButton     uint32 = 2
	testTypeIconButton uint32 = 3
	testTypeCheckbox   uint32 = 4
	testTypeRadio      uint32 = 5
	testTypeToggle     uint32 = 6
	testTypeRange      uint32 = 7
	testTypeInput      uint32 = 8
	testTypeTextArea   uint32 = 9
	testTypeScrollArea uint32 = 10
	testTypeScrollBar  uint32 = 11
	testTypeText       uint32 = 13
	testTypeProgress   uint32 = 14
	testTypeSpinner    uint32 = 15
	testTypeBadge      uint32 = 16
	testTypeDivider    uint32 = 17
	testTypeSpacer     uint32 = 18
	testTypeRow        uint32 = 23
	testTypeColumn     uint32 = 24
	testTypeContainer  uint32 = 25
)

func newTestWindow(t *testing.T) (*wenyi.App, *wenyi.Window, *wenyi.Element) {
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
	window, err := app.NewWindow(wenyi.WindowOptions{Title: "components-test", Show: false})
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

func requireNear(t *testing.T, got, want float32, label string) {
	t.Helper()
	if math.IsNaN(float64(got)) || math.IsInf(float64(got), 0) {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
	if delta := got - want; delta < -0.05 || delta > 0.05 {
		t.Fatalf("%s = %v, want %v", label, got, want)
	}
}

func requireColorNear(t *testing.T, got, want wenyi.Color, tolerance int, label string) {
	t.Helper()
	diff := func(a, b uint8) int {
		if a > b {
			return int(a - b)
		}
		return int(b - a)
	}
	if diff(got.R, want.R) > tolerance || diff(got.G, want.G) > tolerance ||
		diff(got.B, want.B) > tolerance || diff(got.A, want.A) > tolerance {
		t.Fatalf("%s = %v, want %v (tolerance %d)", label, got, want, tolerance)
	}
}

func capturePixel(t *testing.T, window *wenyi.Window, x, y int) wenyi.Color {
	t.Helper()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit before capture: %v", err)
	}
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			t.Fatalf("CapturedImage.Close: %v", err)
		}
	}()
	pixels, width, height, stride := img.Data()
	if x < 0 || y < 0 || x >= width || y >= height || len(pixels) < stride*height {
		t.Fatalf("sample (%d,%d) outside %dx%d capture stride %d", x, y, width, height, stride)
	}
	offset := y*stride + x*4
	return wenyi.RGBA(pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3])
}

func testTexture(t *testing.T, app *wenyi.App, width, height int, pixels []byte) *wenyi.Texture {
	t.Helper()
	texture, err := app.NewTexture(wenyi.TextureDesc{Width: width, Height: height, Pixels: pixels})
	if err != nil {
		t.Fatalf("App.NewTexture(%dx%d): %v", width, height, err)
	}
	t.Cleanup(func() { _ = texture.Release() })
	return texture
}

func unwrapTestElement(t *testing.T, value any) *wenyi.Element {
	t.Helper()
	switch v := value.(type) {
	case *wenyi.Element:
		return v
	case *ControlledElement:
		if v == nil {
			return nil
		}
		return v.Element
	default:
		t.Fatalf("unexpected element value %T", value)
		return nil
	}
}

func requireNilResult(t *testing.T, value any) {
	t.Helper()
	switch v := value.(type) {
	case nil:
		return
	case *wenyi.Element:
		if v == nil {
			return
		}
	case *ControlledElement:
		if v == nil {
			return
		}
	case *RadioGroup:
		if v == nil {
			return
		}
	}
	t.Fatalf("expected nil result, got %v (%T)", value, value)
}

func requireAlive(t *testing.T, value any, wantType uint32, parent *wenyi.Element, op string) {
	t.Helper()
	el := unwrapTestElement(t, value)
	if el == nil {
		t.Fatalf("%s returned nil element", op)
	}
	if err := el.Err(); err != nil {
		t.Fatalf("%s recorded error: %v", op, err)
	}
	if !el.Valid() || el.Handle() == 0 {
		t.Fatalf("%s returned invalid element", op)
	}
	if el.TypeID() != wantType {
		t.Fatalf("%s TypeID = %d, want %d", op, el.TypeID(), wantType)
	}
	if parent != nil {
		got, ok, err := el.Parent()
		if err != nil || !ok || got == nil || got.Handle() != parent.Handle() {
			t.Fatalf("%s parent = %v/%v/%v, want %#x", op, got, ok, err, parent.Handle())
		}
	}
	info, err := el.Info()
	if err != nil {
		t.Fatalf("%s Info: %v", op, err)
	}
	if info.TypeID != wantType {
		t.Fatalf("%s Info.TypeID = %d, want %d", op, info.TypeID, wantType)
	}
}

func requireStateStyleInstalled(t *testing.T, value any, state wenyi.State, want bool) {
	t.Helper()
	el := unwrapTestElement(t, value)
	if el == nil {
		t.Fatal("StateStyle check received nil element")
	}
	_, err := el.StateStyle(state)
	if want {
		if err != nil {
			t.Fatalf("StateStyle(%v) expected installed, got %v", state, err)
		}
		return
	}
	if err == nil {
		t.Fatalf("StateStyle(%v) unexpectedly installed", state)
	}
	requireStatus(t, err, wenyi.StatusNotFound)
}

func stylePtr(s wenyi.Style) *wenyi.Style {
	return &s
}
