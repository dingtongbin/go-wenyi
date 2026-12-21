// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestStyleBuilderCoversPublicFields(t *testing.T) {
	s := NewStyle().
		Display(DisplayRow).
		Position(PositionAbsolute).
		Width(120.5).
		Height(44).
		MinWidth(60).
		MaxWidth(300).
		MinHeight(20).
		MaxHeight(200).
		Left(3).
		Top(4).
		Right(5).
		Bottom(6).
		MarginHV(2, 3).
		PaddingTRBL(1, 2, 3, 4).
		Gap(7).
		Background(RGB(10, 20, 30)).
		Border(2, RGB(40, 50, 60)).
		BorderColorTop(RGB(250, 1, 2)).
		BorderColorRight(RGB(3, 251, 4)).
		BorderColorBottom(RGB(5, 6, 252)).
		BorderColorLeft(RGB(7, 8, 9)).
		RadiusCorners(1, 2, 3, 4).
		FlexGrow(1.5).
		FlexShrink(0.5).
		FlexBasis(33).
		AlignItems(AlignCenter).
		AlignSelf(AlignEnd).
		JustifyContent(JustifySpaceBetween).
		Overflow(OverflowHidden).
		Opacity(0.75).
		ZIndex(9).
		Shadow(RGBA(0, 0, 0, 80), 1, 2, 3).
		ShadowAmbient(RGBA(5, 6, 7, 90), -1, 2, 4).
		Cursor(CursorHand).
		Blur(2.5).
		Transform(1, 0.1, 0.2, 1, 4, 5)

	c := s.toC()
	if c.StructSize != cabi.SizeofStyle {
		t.Fatalf("struct size = %d", c.StructSize)
	}
	if c.Display != int32(DisplayRow) || c.Position != int32(PositionAbsolute) {
		t.Fatalf("display/position = %d/%d", c.Display, c.Position)
	}
	if c.Width != (cabi.Length{Kind: cabi.LengthPx, Value: 120.5}) || c.Height.Value != 44 {
		t.Fatalf("width/height = %+v/%+v", c.Width, c.Height)
	}
	if c.MinWidth.Value != 60 || c.MaxWidth.Value != 300 || c.MinHeight.Value != 20 || c.MaxHeight.Value != 200 {
		t.Fatalf("min/max mismatch: %+v", c)
	}
	if c.Left.Value != 3 || c.Top.Value != 4 || c.Right.Value != 5 || c.Bottom.Value != 6 {
		t.Fatalf("offsets mismatch: %+v", c)
	}
	if c.Margin != [4]float32{2, 3, 2, 3} || c.Padding != [4]float32{1, 2, 3, 4} {
		t.Fatalf("box spacing mismatch margin=%v padding=%v", c.Margin, c.Padding)
	}
	if c.Gap != 7 || c.Background != (cabi.Color{R: 10, G: 20, B: 30, A: 255}) {
		t.Fatalf("gap/background mismatch: %+v", c)
	}
	if c.BorderWidth != [4]float32{2, 2, 2, 2} || c.BorderColor != (cabi.Color{R: 40, G: 50, B: 60, A: 255}) {
		t.Fatalf("border mismatch: %+v", c)
	}
	wantBorderColors := [4]cabi.Color{
		{R: 250, G: 1, B: 2, A: 255},
		{R: 3, G: 251, B: 4, A: 255},
		{R: 5, G: 6, B: 252, A: 255},
		{R: 7, G: 8, B: 9, A: 255},
	}
	if c.BorderColors != wantBorderColors {
		t.Fatalf("border colors = %v, want %v", c.BorderColors, wantBorderColors)
	}
	if c.BorderRadius != [4]float32{1, 2, 3, 4} {
		t.Fatalf("radius mismatch: %v", c.BorderRadius)
	}
	if c.FlexGrow != 1.5 || c.FlexShrink != 0.5 || c.FlexBasis != (cabi.Length{Kind: cabi.LengthPx, Value: 33}) {
		t.Fatalf("flex mismatch: %+v", c)
	}
	if c.AlignItems != int32(AlignCenter) || c.AlignSelf != int32(AlignEnd) || c.JustifyContent != int32(JustifySpaceBetween) {
		t.Fatalf("alignment mismatch: %+v", c)
	}
	if c.OverflowX != int32(OverflowHidden) || c.OverflowY != int32(OverflowHidden) {
		t.Fatalf("overflow mismatch: %+v", c)
	}
	if c.Opacity != 0.75 || c.ZIndex != 9 || c.Cursor != int32(CursorHand) || c.BlurRadius != 2.5 {
		t.Fatalf("opacity/z/cursor/blur mismatch: %+v", c)
	}
	if c.ShadowColor != (cabi.Color{A: 80}) || c.ShadowOffsetX != 1 || c.ShadowOffsetY != 2 || c.ShadowBlur != 3 {
		t.Fatalf("shadow mismatch: %+v", c)
	}
	if c.ShadowAmbientColor != (cabi.Color{R: 5, G: 6, B: 7, A: 90}) || c.ShadowAmbientOffsetX != -1 ||
		c.ShadowAmbientOffsetY != 2 || c.ShadowAmbientBlur != 4 {
		t.Fatalf("ambient shadow mismatch: color=%+v offsets=%v/%v blur=%v",
			c.ShadowAmbientColor, c.ShadowAmbientOffsetX, c.ShadowAmbientOffsetY, c.ShadowAmbientBlur)
	}
	if c.Transform != [6]float32{1, 0.1, 0.2, 1, 4, 5} {
		t.Fatalf("transform = %v", c.Transform)
	}

	// Per-side colors are optional: unset sides stay zero so the core falls
	// back to BorderColor.
	fb := NewStyle().BorderColor(RGB(1, 2, 3)).BorderColorBottom(RGB(4, 5, 6)).toC()
	if fb.BorderColor != (cabi.Color{R: 1, G: 2, B: 3, A: 255}) ||
		fb.BorderColors != [4]cabi.Color{{}, {}, {R: 4, G: 5, B: 6, A: 255}, {}} {
		t.Fatalf("border color fallback style = %+v", fb)
	}

	// Other convenience builders.
	p := NewStyle().WidthPercent(50).HeightPercent(25).Margin(4).Padding(6).BorderWidthTRBL(1, 2, 3, 4).BorderColor(RGB(1, 2, 3)).Radius(5).Absolute().FillWidth().FillHeight().Clip().Translate(8, 9)
	pc := p.toC()
	if pc.Width != (cabi.Length{Kind: cabi.LengthPercent, Value: 100}) || pc.Height != (cabi.Length{Kind: cabi.LengthPercent, Value: 100}) {
		t.Fatalf("fill builders = %+v/%+v", pc.Width, pc.Height)
	}
	if pc.Margin != [4]float32{4, 4, 4, 4} || pc.Padding != [4]float32{6, 6, 6, 6} {
		t.Fatalf("all-spacing builders = %v/%v", pc.Margin, pc.Padding)
	}
	if pc.BorderWidth != [4]float32{1, 2, 3, 4} || pc.BorderRadius != [4]float32{5, 5, 5, 5} {
		t.Fatalf("border/radius builders = %v/%v", pc.BorderWidth, pc.BorderRadius)
	}
	if pc.OverflowX != int32(OverflowHidden) || pc.OverflowY != int32(OverflowHidden) {
		t.Fatalf("Clip did not set hidden overflow")
	}
	if pc.Transform != [6]float32{1, 0, 0, 1, 8, 9} {
		t.Fatalf("Translate = %v", pc.Transform)
	}

	// Relative, MarginTRBL, PaddingHV.
	q := NewStyle().Relative().MarginTRBL(1, 2, 3, 4).PaddingHV(5, 6).OverflowXY(OverflowVisible, OverflowScroll)
	qc := q.toC()
	if qc.Position != int32(PositionRelative) || qc.Margin != [4]float32{1, 2, 3, 4} || qc.Padding != [4]float32{5, 6, 5, 6} {
		t.Fatalf("relative/margin/padding mismatch: %+v", qc)
	}
	if qc.OverflowX != int32(OverflowVisible) || qc.OverflowY != int32(OverflowScroll) {
		t.Fatalf("overflow per-axis mismatch: %+v", qc)
	}
}

func TestTextStyleBuilder(t *testing.T) {
	ts := NewTextStyle().
		Font(Font(42)).
		FontFamily("Segoe UI").
		FontWeight(600).
		FontStyle(FontStyleItalic).
		Size(18.5).
		LineHeight(24).
		Color(RGBA(1, 2, 3, 200)).
		Align(TextAlignCenter).
		Wrap(false).
		LetterSpacing(0.5)
	c := ts.toC()
	if c.StructSize != cabi.SizeofTextStyle {
		t.Fatalf("struct size = %d", c.StructSize)
	}
	if c.Font != 42 || c.Size != 18.5 || c.LineHeight != 24 {
		t.Fatalf("font/size/line-height mismatch: %+v", c)
	}
	if got := cStringN(&c.FontFamily[0], uint32(len("Segoe UI"))); got != "Segoe UI" ||
		c.FontFamily[len("Segoe UI")] != 0 {
		t.Fatalf("font family = %q, want NUL-terminated Segoe UI", got)
	}
	if c.FontWeight != 600 || c.FontStyle != int32(FontStyleItalic) {
		t.Fatalf("font metadata = weight %d style %d", c.FontWeight, c.FontStyle)
	}
	if c.Color != (cabi.Color{R: 1, G: 2, B: 3, A: 200}) || c.Align != int32(TextAlignCenter) || c.Wrap != 0 || c.LetterSpacing != 0.5 {
		t.Fatalf("text style mismatch: %+v", c)
	}
	wrap := ts.Wrap(true).toC()
	if wrap.Wrap != 1 {
		t.Fatalf("Wrap(true) = %d", wrap.Wrap)
	}
	if math.Abs(float64(ts.toC().LetterSpacing-0.5)) > 1e-6 {
		t.Fatal("letter spacing mismatch")
	}

	// Long family names are truncated to FontFamilyMax-1 bytes and always
	// NUL-terminated; empty family clears back to the default family.
	longFamily := "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ-extra"
	lc := NewTextStyle().FontFamily(longFamily).FontWeight(0).FontStyle(FontStyleOblique).toC()
	if lc.FontFamily[FontFamilyMax-1] != 0 ||
		string(lc.FontFamily[:FontFamilyMax-1]) != longFamily[:FontFamilyMax-1] {
		t.Fatalf("long font family = %q", string(lc.FontFamily[:]))
	}
	if lc.FontWeight != 0 || lc.FontStyle != int32(FontStyleOblique) {
		t.Fatalf("long family metadata = weight %d style %d", lc.FontWeight, lc.FontStyle)
	}
	ec := NewTextStyle().FontFamily("X").FontFamily("").toC()
	if ec.FontFamily != [cabi.FontFamilyMax]byte{} {
		t.Fatalf("cleared font family = %v", ec.FontFamily)
	}
	if FontFamilyMax != 64 || FontStyleNormal != 0 || FontStyleItalic != 1 || FontStyleOblique != 2 {
		t.Fatal("font style constants do not mirror wy_text_style/wy_font_style")
	}
}
