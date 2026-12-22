// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"bytes"
	"math"
	"testing"
)

func TestAmbientShadowStyleComputedAndRendered(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	background := RGB(0, 0, 0)
	fill := RGB(255, 255, 255)
	primary := RGB(255, 0, 0)
	ambient := RGB(0, 255, 0)
	if err := root.SetStyle(NewStyle().Background(background)); err != nil {
		t.Fatalf("root.SetStyle: %v", err)
	}

	const top = float32(20)
	makeStyle := func(left float32, withPrimary bool, ambientMode int) Style {
		style := NewStyle().
			Position(PositionAbsolute).Left(left).Top(top).Width(24).Height(20).
			Background(fill)
		if withPrimary {
			style = style.Shadow(primary, 12, 0, 0)
		}
		switch ambientMode {
		case 1:
			style = style.ShadowAmbient(ambient, -12, 0, 0)
		case 2:
			// Alpha 0 disables rendering while preserving metadata.
			style = style.ShadowAmbient(RGBA(0, 255, 0, 0), -12, 3, 4)
		}
		return style
	}
	newBox := func(name string, style Style) *Element {
		left := style.toC().Left.Value
		box := NewContainer(root, NewStyle().
			Position(PositionAbsolute).Left(left).Top(top).Width(24).Height(20))
		if box.Err() != nil {
			t.Fatalf("NewContainer(%s): %v", name, box.Err())
		}
		if err := box.SetDebugName(name); err != nil {
			t.Fatalf("SetDebugName(%s): %v", name, err)
		}
		// Applying through SetStyle exercises the 320-byte wy_style layout
		// against the native core.
		if err := box.SetStyle(style); err != nil {
			t.Fatalf("%s.SetStyle: %v", name, err)
		}
		return box
	}

	primaryOnly := newBox("primary-only", makeStyle(80, true, 0))
	disabledMetadata := newBox("disabled-metadata", makeStyle(250, true, 2))
	ambientOnly := newBox("ambient-only", makeStyle(420, false, 1))
	both := newBox("both", makeStyle(590, true, 1))

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	checkComputed := func(element *Element, wantAmbient Color, wantX, wantY, wantBlur float32, wantHasPrimary bool) Rect {
		t.Helper()
		computed, err := element.ComputedStyle()
		if err != nil {
			t.Fatalf("ComputedStyle: %v", err)
		}
		if computed.ShadowAmbientColor != wantAmbient ||
			computed.ShadowAmbientOffsetX != wantX ||
			computed.ShadowAmbientOffsetY != wantY ||
			computed.ShadowAmbientBlur != wantBlur {
			t.Fatalf("computed ambient shadow = %+v/%v/%v/%v, want %+v/%v/%v/%v",
				computed.ShadowAmbientColor, computed.ShadowAmbientOffsetX,
				computed.ShadowAmbientOffsetY, computed.ShadowAmbientBlur,
				wantAmbient, wantX, wantY, wantBlur)
		}
		if wantHasPrimary {
			if computed.ShadowColor != primary || computed.ShadowOffsetX != 12 ||
				computed.ShadowOffsetY != 0 || computed.ShadowBlur != 0 {
				t.Fatalf("computed primary shadow = %+v/%v/%v/%v",
					computed.ShadowColor, computed.ShadowOffsetX,
					computed.ShadowOffsetY, computed.ShadowBlur)
			}
		} else if computed.ShadowColor != (Color{}) || computed.ShadowOffsetX != 0 ||
			computed.ShadowOffsetY != 0 || computed.ShadowBlur != 0 {
			t.Fatalf("computed primary shadow should be disabled: %+v/%v/%v/%v",
				computed.ShadowColor, computed.ShadowOffsetX,
				computed.ShadowOffsetY, computed.ShadowBlur)
		}
		rect, err := element.Layout()
		if err != nil {
			t.Fatalf("Layout: %v", err)
		}
		return rect
	}
	rectPrimary := checkComputed(primaryOnly, Color{}, 0, 0, 0, true)
	rectDisabled := checkComputed(disabledMetadata, RGBA(0, 255, 0, 0), -12, 3, 4, true)
	rectAmbient := checkComputed(ambientOnly, ambient, -12, 0, 0, false)
	rectBoth := checkComputed(both, ambient, -12, 0, 0, true)

	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer img.Close()
	pixels, width, height, stride := img.Data()
	if width != 800 || height != 600 || len(pixels) != stride*height {
		t.Fatalf("capture = %dx%d stride %d len %d", width, height, stride, len(pixels))
	}
	at := func(rect Rect, dx, dy int) Color {
		x := int(rect.X) + dx
		y := int(rect.Y) + dy
		if x < 0 || y < 0 || x >= width || y >= height {
			t.Fatalf("sample (%d,%d) outside %dx%d capture", x, y, width, height)
		}
		return capturedRGBAAt(pixels, stride, x, y)
	}
	assertNear := func(label string, got, want Color) {
		t.Helper()
		if colorDistance(got, want) > 2 {
			t.Fatalf("%s pixel = %v, want %v", label, got, want)
		}
	}

	assertNear("primary-only fill", at(rectPrimary, 12, 10), fill)
	assertNear("primary-only primary shadow", at(rectPrimary, 28, 10), primary)
	assertNear("primary-only ambient side", at(rectPrimary, -7, 10), background)

	assertNear("disabled-metadata primary shadow", at(rectDisabled, 28, 10), primary)
	assertNear("disabled-metadata ambient side", at(rectDisabled, -7, 10), background)

	assertNear("ambient-only fill", at(rectAmbient, 12, 10), fill)
	assertNear("ambient-only ambient shadow", at(rectAmbient, -7, 10), ambient)
	assertNear("ambient-only primary side", at(rectAmbient, 28, 10), background)

	assertNear("both fill", at(rectBoth, 12, 10), fill)
	assertNear("both ambient shadow", at(rectBoth, -7, 10), ambient)
	assertNear("both primary shadow", at(rectBoth, 28, 10), primary)

	// Alpha 0 ambient metadata must preserve the original single-shadow pixels.
	region := func(rect Rect) []byte {
		x0, y0 := int(rect.X)-14, int(rect.Y)-3
		const regionWidth, regionHeight = 52, 26
		out := make([]byte, 0, regionWidth*regionHeight*4)
		for y := y0; y < y0+regionHeight; y++ {
			row := pixels[y*stride+x0*4 : y*stride+(x0+regionWidth)*4]
			out = append(out, row...)
		}
		return out
	}
	if !bytes.Equal(region(rectPrimary), region(rectDisabled)) {
		t.Fatal("alpha-0 ambient metadata changed single-shadow pixels")
	}
}

func TestAmbientShadowValidation(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	box := NewContainer(root, NewStyle().Width(40).Height(20).Background(RGB(10, 20, 30)))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	badStyles := []struct {
		name  string
		style Style
	}{
		{"negative blur", NewStyle().Width(40).Height(20).ShadowAmbient(RGB(0, 0, 0), 0, 0, -1)},
		{"nan offset x", NewStyle().Width(40).Height(20).ShadowAmbient(RGB(0, 0, 0), float32(math.NaN()), 0, 0)},
		{"inf offset y", NewStyle().Width(40).Height(20).ShadowAmbient(RGB(0, 0, 0), 0, float32(math.Inf(1)), 0)},
		{"nan blur", NewStyle().Width(40).Height(20).ShadowAmbient(RGB(0, 0, 0), 0, 0, float32(math.NaN()))},
		{"disabled negative blur", NewStyle().Width(40).Height(20).ShadowAmbient(RGBA(0, 0, 0, 0), 0, 0, -1)},
	}
	for _, tc := range badStyles {
		if err := box.SetStyle(tc.style); err == nil {
			t.Fatalf("%s: SetStyle unexpectedly succeeded", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.SetStyle")
		}
	}
	computed, err := box.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle after rejected styles: %v", err)
	}
	if computed.Background != RGB(10, 20, 30) || computed.ShadowAmbientColor != (Color{}) {
		t.Fatalf("rejected ambient styles mutated element: %+v", computed)
	}
}
