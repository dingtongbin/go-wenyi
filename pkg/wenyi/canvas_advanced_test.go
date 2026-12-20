// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestCanvasAdvancedConstants(t *testing.T) {
	if cabi.SizeofGradientStop != 8 || cabi.SizeofGradient != 56 {
		t.Fatalf("gradient sizes = %d/%d, want 8/56", cabi.SizeofGradientStop, cabi.SizeofGradient)
	}
	if BlendSrcOver != 0 || BlendPlus != 1 || BlendMultiply != 2 || BlendScreen != 3 || BlendOverlay != 4 {
		t.Fatalf("blend constants = %d/%d/%d/%d/%d", BlendSrcOver, BlendPlus, BlendMultiply, BlendScreen, BlendOverlay)
	}
	if FillNonZero != 0 || FillEvenOdd != 1 {
		t.Fatalf("fill rule constants = %d/%d", FillNonZero, FillEvenOdd)
	}
	if GradientLinear != 0 || GradientRadial != 1 || GradientConic != 2 {
		t.Fatalf("gradient type constants = %d/%d/%d", GradientLinear, GradientRadial, GradientConic)
	}
	if GradientPad != 0 || GradientRepeat != 1 || GradientReflect != 2 {
		t.Fatalf("gradient spread constants = %d/%d/%d", GradientPad, GradientRepeat, GradientReflect)
	}
	if int32(BlendOverlay) != cabi.BlendOverlay || int32(FillEvenOdd) != cabi.FillEvenOdd ||
		int32(GradientConic) != cabi.GradientConic || int32(GradientReflect) != cabi.GradientReflect {
		t.Fatal("public Canvas constants do not match internal/cabi")
	}
}

func TestCanvasAdvancedArgumentsAndCallPaths(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	canvas, err := NewCanvas(window.Root(), NewStyle().Width(140).Height(100).Background(RGB(255, 255, 255)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	tex, err := app.NewTexture(TextureDesc{Width: 20, Height: 20, Pixels: make([]byte, 20*20*4)})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}

	var (
		transformCalls int
		gotTransform   [6]float32
		concatCalls    int
		gotConcat      [6]float32
		blendCalls     int
		gotBlend       int32
		blurCalls      int
		gotBlur        float32
		shadowCalls    int
		gotShadowX     float32
		gotShadowY     float32
		gotShadowBlur  float32
		gotShadowColor cabi.Color
		gradientCalls  int
		gotGradient    cabi.Gradient
		gotStops       []cabi.GradientStop
		gotRule        int32
		nineCalls      int
		gotNineTexture uint64
		gotNineDst     cabi.Rect
		gotNineSrc     cabi.Rect
		gotNineInsets  cabi.Insets
		gotNineTint    cabi.Color
		gotNineFilter  int32
	)
	saved := app.api
	spy := *saved
	spy.CanvasSetTransform = func(c unsafe.Pointer, transform *float32) {
		transformCalls++
		copy(gotTransform[:], unsafe.Slice(transform, 6))
		saved.CanvasSetTransform(c, transform)
	}
	spy.CanvasConcatTransform = func(c unsafe.Pointer, transform *float32) {
		concatCalls++
		copy(gotConcat[:], unsafe.Slice(transform, 6))
		saved.CanvasConcatTransform(c, transform)
	}
	spy.CanvasSetBlend = func(c unsafe.Pointer, mode int32) {
		blendCalls++
		gotBlend = mode
		saved.CanvasSetBlend(c, mode)
	}
	spy.CanvasSetBlur = func(c unsafe.Pointer, radius float32) {
		blurCalls++
		gotBlur = radius
		saved.CanvasSetBlur(c, radius)
	}
	spy.CanvasSetShadow = func(c unsafe.Pointer, offsetX, offsetY, blur float32, color cabi.Color) {
		shadowCalls++
		gotShadowX = offsetX
		gotShadowY = offsetY
		gotShadowBlur = blur
		gotShadowColor = color
		saved.CanvasSetShadow(c, offsetX, offsetY, blur, color)
	}
	spy.CanvasFillGradient = func(c unsafe.Pointer, gradient *cabi.Gradient, rule int32) {
		gradientCalls++
		gotGradient = *gradient
		gotStops = append([]cabi.GradientStop(nil), unsafe.Slice(gradient.Stops, int(gradient.StopCount))...)
		gotRule = rule
		saved.CanvasFillGradient(c, gradient, rule)
	}
	spy.CanvasDrawImageNine = func(c unsafe.Pointer, texture uint64, dst, src cabi.Rect, insets cabi.Insets, tint cabi.Color, filter int32) {
		nineCalls++
		gotNineTexture = texture
		gotNineDst = dst
		gotNineSrc = src
		gotNineInsets = insets
		gotNineTint = tint
		gotNineFilter = filter
		saved.CanvasDrawImageNine(c, texture, dst, src, insets, tint, filter)
	}
	app.api = &spy
	defer func() { app.api = saved }()

	transform := [6]float32{1, 2, 3, 4, 5, 6}
	concat := [6]float32{0.5, 0, 0, 0.25, 10, 20}
	gradient := Gradient{
		Type:   GradientRadial,
		Spread: GradientReflect,
		Start:  Point{X: 1, Y: 2},
		End:    Point{X: 3, Y: 4},
		Radius: 15,
		Angle:  0.75,
		Stops: []GradientStop{
			{Offset: 0, Color: RGB(1, 2, 3)},
			{Offset: 0.25, Color: RGBA(4, 5, 6, 7)},
			{Offset: 1, Color: RGB(8, 9, 10)},
		},
	}
	dst := Rect{X: 10, Y: 10, W: 100, H: 60}
	insets := [4]float32{5, 6, 7, 8}
	if err := canvas.Update(func(d *CanvasDraw) {
		d.SetTransform(transform)
		d.ConcatTransform(concat)
		d.SetBlend(BlendMultiply)
		d.SetBlur(3.5)
		d.SetShadow(4, 5, 6, RGBA(10, 20, 30, 40))
		d.FillGradient(gradient, FillEvenOdd)
		d.DrawImageNine(tex, dst, Rect{}, insets, RGBA(200, 150, 100, 50), ImageFilterLinear)
	}); err != nil {
		t.Fatalf("Canvas.Update: %v", err)
	}

	if transformCalls != 1 || gotTransform != transform {
		t.Fatalf("SetTransform calls=%d values=%v, want 1/%v", transformCalls, gotTransform, transform)
	}
	if concatCalls != 1 || gotConcat != concat {
		t.Fatalf("ConcatTransform calls=%d values=%v, want 1/%v", concatCalls, gotConcat, concat)
	}
	if blendCalls != 1 || gotBlend != cabi.BlendMultiply {
		t.Fatalf("SetBlend calls=%d mode=%d, want 1/%d", blendCalls, gotBlend, cabi.BlendMultiply)
	}
	if blurCalls != 1 || gotBlur != 3.5 {
		t.Fatalf("SetBlur calls=%d radius=%v, want 1/3.5", blurCalls, gotBlur)
	}
	if shadowCalls != 1 || gotShadowX != 4 || gotShadowY != 5 || gotShadowBlur != 6 ||
		gotShadowColor != (cabi.Color{R: 10, G: 20, B: 30, A: 40}) {
		t.Fatalf("SetShadow calls=%d args=(%v,%v,%v,%+v)", shadowCalls, gotShadowX, gotShadowY, gotShadowBlur, gotShadowColor)
	}
	if gradientCalls != 1 || gotRule != cabi.FillEvenOdd || gotGradient.StructSize != cabi.SizeofGradient {
		t.Fatalf("FillGradient calls=%d rule=%d struct_size=%d", gradientCalls, gotRule, gotGradient.StructSize)
	}
	if gotGradient.Type != cabi.GradientRadial || gotGradient.Spread != cabi.GradientReflect ||
		gotGradient.Start != (cabi.Point{X: 1, Y: 2}) || gotGradient.End != (cabi.Point{X: 3, Y: 4}) ||
		gotGradient.Radius != 15 || gotGradient.Angle != 0.75 || gotGradient.StopCount != 3 {
		t.Fatalf("gradient struct = %+v", gotGradient)
	}
	wantStops := []cabi.GradientStop{
		{Offset: 0, Color: cabi.Color{R: 1, G: 2, B: 3, A: 255}},
		{Offset: 0.25, Color: cabi.Color{R: 4, G: 5, B: 6, A: 7}},
		{Offset: 1, Color: cabi.Color{R: 8, G: 9, B: 10, A: 255}},
	}
	if len(gotStops) != len(wantStops) {
		t.Fatalf("gradient stops len = %d, want %d", len(gotStops), len(wantStops))
	}
	for i := range wantStops {
		if gotStops[i] != wantStops[i] {
			t.Fatalf("gradient stop %d = %+v, want %+v", i, gotStops[i], wantStops[i])
		}
	}
	if nineCalls != 1 || gotNineTexture != tex.Handle() || gotNineDst != dst.toC() ||
		gotNineSrc != (cabi.Rect{}) || gotNineInsets != (cabi.Insets{Top: 5, Right: 6, Bottom: 7, Left: 8}) ||
		gotNineTint != (cabi.Color{R: 200, G: 150, B: 100, A: 50}) || gotNineFilter != cabi.ImageFilterLinear {
		t.Fatalf("DrawImageNine calls=%d tex=%d dst=%+v src=%+v insets=%+v tint=%+v filter=%d",
			nineCalls, gotNineTexture, gotNineDst, gotNineSrc, gotNineInsets, gotNineTint, gotNineFilter)
	}
}

func TestCanvasAdvancedValidation(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	canvas, err := NewCanvas(window.Root(), NewStyle().Width(140).Height(100).Background(RGB(255, 255, 255)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	tex, err := app.NewTexture(TextureDesc{Width: 20, Height: 20, Pixels: make([]byte, 20*20*4)})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	otherApp := newHeadlessTestApp(t)
	foreign, err := otherApp.NewTexture(TextureDesc{Width: 20, Height: 20, Pixels: make([]byte, 20*20*4)})
	if err != nil {
		t.Fatalf("foreign NewTexture: %v", err)
	}

	saved := app.api
	spy := *saved
	nativeCalls := 0
	spy.CanvasSetTransform = func(c unsafe.Pointer, transform *float32) {
		nativeCalls++
		saved.CanvasSetTransform(c, transform)
	}
	spy.CanvasConcatTransform = func(c unsafe.Pointer, transform *float32) {
		nativeCalls++
		saved.CanvasConcatTransform(c, transform)
	}
	spy.CanvasSetBlend = func(c unsafe.Pointer, mode int32) {
		nativeCalls++
		saved.CanvasSetBlend(c, mode)
	}
	spy.CanvasSetBlur = func(c unsafe.Pointer, radius float32) {
		nativeCalls++
		saved.CanvasSetBlur(c, radius)
	}
	spy.CanvasSetShadow = func(c unsafe.Pointer, offsetX, offsetY, blur float32, color cabi.Color) {
		nativeCalls++
		saved.CanvasSetShadow(c, offsetX, offsetY, blur, color)
	}
	spy.CanvasFillGradient = func(c unsafe.Pointer, gradient *cabi.Gradient, rule int32) {
		nativeCalls++
		saved.CanvasFillGradient(c, gradient, rule)
	}
	spy.CanvasDrawImageNine = func(c unsafe.Pointer, texture uint64, dst, src cabi.Rect, insets cabi.Insets, tint cabi.Color, filter int32) {
		nativeCalls++
		saved.CanvasDrawImageNine(c, texture, dst, src, insets, tint, filter)
	}
	app.api = &spy
	defer func() { app.api = saved }()

	validStops := []GradientStop{
		{Offset: 0, Color: RGB(255, 0, 0)},
		{Offset: 1, Color: RGB(0, 0, 255)},
	}
	validGradient := Gradient{
		Type:   GradientLinear,
		Spread: GradientPad,
		Start:  Point{X: 0, Y: 0},
		End:    Point{X: 10, Y: 0},
		Stops:  validStops,
	}
	validDst := Rect{X: 0, Y: 0, W: 60, H: 40}
	validInsets := [4]float32{2, 2, 2, 2}
	tooManyStops := make([]GradientStop, 4097)
	for i := range tooManyStops {
		tooManyStops[i] = GradientStop{Offset: 0, Color: RGB(1, 1, 1)}
	}

	cases := []struct {
		name string
		op   string
		draw func(*CanvasDraw)
	}{
		{"set transform nan", "CanvasDraw.SetTransform", func(d *CanvasDraw) {
			d.SetTransform([6]float32{1, 0, 0, 1, float32(math.NaN()), 0})
		}},
		{"set transform inf", "CanvasDraw.SetTransform", func(d *CanvasDraw) {
			d.SetTransform([6]float32{1, 0, float32(math.Inf(1)), 1, 0, 0})
		}},
		{"concat transform nan", "CanvasDraw.ConcatTransform", func(d *CanvasDraw) {
			d.ConcatTransform([6]float32{float32(math.NaN()), 0, 0, 1, 0, 0})
		}},
		{"blend too large", "CanvasDraw.SetBlend", func(d *CanvasDraw) {
			d.SetBlend(BlendMode(5))
		}},
		{"blend negative", "CanvasDraw.SetBlend", func(d *CanvasDraw) {
			d.SetBlend(BlendMode(-1))
		}},
		{"blur negative", "CanvasDraw.SetBlur", func(d *CanvasDraw) {
			d.SetBlur(-0.25)
		}},
		{"blur nan", "CanvasDraw.SetBlur", func(d *CanvasDraw) {
			d.SetBlur(float32(math.NaN()))
		}},
		{"blur inf", "CanvasDraw.SetBlur", func(d *CanvasDraw) {
			d.SetBlur(float32(math.Inf(1)))
		}},
		{"shadow nan x", "CanvasDraw.SetShadow", func(d *CanvasDraw) {
			d.SetShadow(float32(math.NaN()), 0, 0, RGB(0, 0, 0))
		}},
		{"shadow inf y", "CanvasDraw.SetShadow", func(d *CanvasDraw) {
			d.SetShadow(0, float32(math.Inf(-1)), 0, RGB(0, 0, 0))
		}},
		{"shadow negative blur", "CanvasDraw.SetShadow", func(d *CanvasDraw) {
			d.SetShadow(0, 0, -1, RGB(0, 0, 0))
		}},
		{"shadow nan blur", "CanvasDraw.SetShadow", func(d *CanvasDraw) {
			d.SetShadow(0, 0, float32(math.NaN()), RGB(0, 0, 0))
		}},
		{"gradient invalid rule", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			d.FillGradient(validGradient, FillRule(2))
		}},
		{"gradient invalid type", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Type = GradientType(3)
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient invalid spread", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Spread = GradientSpread(3)
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient too few stops", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = []GradientStop{{Offset: 0, Color: RGB(1, 2, 3)}}
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient too many stops", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = tooManyStops
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient nil stops", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = nil
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient nan start", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Start.X = float32(math.NaN())
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient inf end", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.End.Y = float32(math.Inf(1))
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient nan radius", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Radius = float32(math.NaN())
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient inf angle", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Angle = float32(math.Inf(1))
			d.FillGradient(g, FillNonZero)
		}},
		{"radial zero radius", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Type = GradientRadial
			g.Radius = 0
			d.FillGradient(g, FillNonZero)
		}},
		{"radial negative radius", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Type = GradientRadial
			g.Radius = -1
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient stop below zero", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = []GradientStop{{Offset: -0.01, Color: RGB(1, 2, 3)}, {Offset: 1, Color: RGB(4, 5, 6)}}
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient stop above one", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = []GradientStop{{Offset: 0, Color: RGB(1, 2, 3)}, {Offset: 1.01, Color: RGB(4, 5, 6)}}
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient stop nan", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = []GradientStop{
				{Offset: 0, Color: RGB(1, 2, 3)},
				{Offset: float32(math.NaN()), Color: RGB(4, 5, 6)},
			}
			d.FillGradient(g, FillNonZero)
		}},
		{"gradient stops decrease", "CanvasDraw.FillGradient", func(d *CanvasDraw) {
			g := validGradient
			g.Stops = []GradientStop{
				{Offset: 0.5, Color: RGB(1, 2, 3)},
				{Offset: 0.25, Color: RGB(4, 5, 6)},
			}
			d.FillGradient(g, FillNonZero)
		}},
		{"image nine nil texture", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(nil, validDst, Rect{}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine foreign texture", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(foreign, validDst, Rect{}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine bad filter", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, validInsets, RGB(255, 255, 255), ImageFilter(7))
		}},
		{"image nine nan dst", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, Rect{X: float32(math.NaN()), W: 60, H: 40}, Rect{}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine inf src", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{W: float32(math.Inf(1)), H: 20}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine negative dst", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, Rect{W: -1, H: 40}, Rect{}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine negative src", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{W: 20, H: -1}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine nan inset", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, [4]float32{float32(math.NaN()), 2, 2, 2}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine inf inset", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, [4]float32{2, float32(math.Inf(1)), 2, 2}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine negative inset", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, [4]float32{2, 2, -1, 2}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine insets source width", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, [4]float32{0, 10, 0, 10}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine insets source height", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{}, [4]float32{10, 0, 10, 0}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine insets dst width", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, Rect{W: 10, H: 40}, Rect{}, [4]float32{0, 5, 0, 5}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine insets dst height", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, Rect{W: 60, H: 10}, Rect{}, [4]float32{5, 0, 5, 0}, RGB(255, 255, 255), ImageFilterNearest)
		}},
		{"image nine source rect too small", "CanvasDraw.DrawImageNine", func(d *CanvasDraw) {
			d.DrawImageNine(tex, validDst, Rect{W: 4, H: 20}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
		}},
	}
	for _, tc := range cases {
		nativeCalls = 0
		err := canvas.Update(func(d *CanvasDraw) {
			tc.draw(d)
			// A later valid call must not replace the first recorded error.
			d.SetBlend(BlendSrcOver)
		})
		requireErrorStatusOp(t, err, StatusInvalidArgument, tc.op)
		if nativeCalls != 0 {
			t.Fatalf("%s: native canvas call count = %d, want 0", tc.name, nativeCalls)
		}
	}

	if err := tex.Release(); err != nil {
		t.Fatalf("Release: %v", err)
	}
	nativeCalls = 0
	err = canvas.Update(func(d *CanvasDraw) {
		d.DrawImageNine(tex, validDst, Rect{}, validInsets, RGB(255, 255, 255), ImageFilterNearest)
	})
	requireErrorStatusOp(t, err, StatusInvalidArgument, "CanvasDraw.DrawImageNine")
	if nativeCalls != 0 {
		t.Fatalf("released texture: native canvas call count = %d, want 0", nativeCalls)
	}

	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	err = canvas.Update(func(d *CanvasDraw) {
		d.SetTransform([6]float32{1, 0, 0, 1, 0, 0})
	})
	requireErrorStatusOp(t, err, StatusInvalidHandle, "Canvas.Update")
}

func TestCanvasAdvancedRendering(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	canvas, err := NewCanvas(window.Root(), NewStyle().Width(160).Height(130).FlexShrink(0).Background(RGB(255, 255, 255)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}

	pixels := make([]byte, 9*9*4)
	for y := 0; y < 9; y++ {
		for x := 0; x < 9; x++ {
			offset := (y*9 + x) * 4
			if x >= 3 && x < 6 && y >= 3 && y < 6 {
				pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3] = 0, 0, 255, 255
			} else {
				pixels[offset], pixels[offset+1], pixels[offset+2], pixels[offset+3] = 255, 0, 0, 255
			}
		}
	}
	tex, err := app.NewTexture(TextureDesc{Width: 9, Height: 9, Pixels: pixels})
	if err != nil {
		t.Fatalf("NewTexture: %v", err)
	}
	gradient := Gradient{
		Type:   GradientLinear,
		Spread: GradientPad,
		Start:  Point{X: 5, Y: 22.5},
		End:    Point{X: 65, Y: 22.5},
		Stops: []GradientStop{
			{Offset: 0, Color: RGB(255, 0, 0)},
			{Offset: 1, Color: RGB(0, 0, 255)},
		},
	}
	if err := canvas.Update(func(d *CanvasDraw) {
		d.Save()
		d.BeginPath()
		d.Rect(5, 5, 60, 35, 0, 0)
		d.FillGradient(gradient, FillNonZero)
		d.Restore()

		d.Save()
		d.SetTransform([6]float32{1, 0, 0, 1, 80, 10})
		d.BeginPath()
		d.Rect(0, 0, 20, 20, 0, 0)
		d.Fill(RGB(0, 255, 0))
		d.Restore()

		d.Save()
		d.SetTransform([6]float32{1, 0, 0, 1, 0, 0})
		d.ConcatTransform([6]float32{1, 0, 0, 1, 120, 10})
		d.BeginPath()
		d.Rect(0, 0, 20, 20, 0, 0)
		d.Fill(RGB(255, 255, 0))
		d.Restore()

		d.Save()
		d.SetBlend(BlendSrcOver)
		d.SetBlur(1)
		d.SetShadow(2, 2, 3, RGBA(0, 0, 0, 128))
		d.BeginPath()
		d.Rect(5, 45, 40, 15, 0, 0)
		d.Fill(RGB(0, 128, 255))
		d.Restore()

		d.DrawImageNine(tex, Rect{X: 10, Y: 70, W: 90, H: 40}, Rect{}, [4]float32{3, 3, 3, 3},
			RGB(255, 255, 255), ImageFilterNearest)
	}); err != nil {
		t.Fatalf("Canvas.Update: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := canvas.rectFromNode()
	if err != nil {
		t.Fatalf("canvas layout: %v", err)
	}
	bmp := filepath.Join(t.TempDir(), "canvas-advanced.bmp")
	if err := window.CaptureBMP(bmp); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	x0, y0 := int(rect.X), int(rect.Y)

	r, g, b := readBMPPixel(t, bmp, x0+10, y0+22)
	if r < 180 || b > 80 || g > 20 {
		t.Fatalf("gradient left pixel = rgb(%d,%d,%d), want red-dominant", r, g, b)
	}
	r, g, b = readBMPPixel(t, bmp, x0+60, y0+22)
	if b < 180 || r > 80 || g > 20 {
		t.Fatalf("gradient right pixel = rgb(%d,%d,%d), want blue-dominant", r, g, b)
	}
	assertPixelNear(t, bmp, x0+90, y0+20, 0, 255, 0, "set transform rect")
	assertPixelNear(t, bmp, x0+130, y0+20, 255, 255, 0, "concat transform rect")
	assertPixelNear(t, bmp, x0+2, y0+2, 255, 255, 255, "untouched canvas background")
	r, g, b = readBMPPixel(t, bmp, x0+25, y0+52)
	if b < 150 {
		t.Fatalf("blur/shadow/blend rect pixel = rgb(%d,%d,%d), want blue retained", r, g, b)
	}
	assertPixelNear(t, bmp, x0+11, y0+71, 255, 0, 0, "nine-patch top-left corner")
	assertPixelNear(t, bmp, x0+98, y0+108, 255, 0, 0, "nine-patch bottom-right corner")
	assertPixelNear(t, bmp, x0+50, y0+90, 0, 0, 255, "nine-patch center")
}
