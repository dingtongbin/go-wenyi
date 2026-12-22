// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"strconv"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Color is an RGBA color with 8-bit channels.
type Color struct {
	R, G, B, A uint8
}

// RGB builds an opaque color.
func RGB(r, g, b uint8) Color { return Color{R: r, G: g, B: b, A: 255} }

// RGBA builds a color with explicit alpha.
func RGBA(r, g, b, a uint8) Color { return Color{R: r, G: g, B: b, A: a} }

// HexColor parses "#RRGGBB" or "#RRGGBBAA". Any invalid input returns the zero
// Color.
func HexColor(value string) Color {
	if len(value) != 7 && len(value) != 9 {
		return Color{}
	}
	if value[0] != '#' {
		return Color{}
	}
	hex := value[1:]
	for i := 0; i < len(hex); i++ {
		c := hex[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return Color{}
		}
	}
	parse := func(s string) uint8 {
		v, err := strconv.ParseUint(s, 16, 8)
		if err != nil {
			return 0
		}
		return uint8(v)
	}
	out := Color{R: parse(hex[0:2]), G: parse(hex[2:4]), B: parse(hex[4:6]), A: 255}
	if len(hex) == 8 {
		out.A = parse(hex[6:8])
	}
	return out
}

func (c Color) toC() cabi.Color { return cabi.Color{R: c.R, G: c.G, B: c.B, A: c.A} }

func colorFromC(c cabi.Color) Color { return Color{R: c.R, G: c.G, B: c.B, A: c.A} }

func borderColorsFromC(raw [4]cabi.Color) [4]Color {
	var out [4]Color
	for i := range raw {
		out[i] = colorFromC(raw[i])
	}
	return out
}

// WithAlpha returns a copy with a replaced alpha channel.
func (c Color) WithAlpha(a uint8) Color {
	c.A = a
	return c
}

// String formats the color as #RRGGBBAA.
func (c Color) String() string {
	const digits = "0123456789abcdef"
	buf := []byte{'#', 0, 0, 0, 0, 0, 0, 0, 0}
	vals := [4]uint8{c.R, c.G, c.B, c.A}
	for i, v := range vals {
		buf[1+i*2] = digits[v>>4]
		buf[2+i*2] = digits[v&0x0f]
	}
	return string(buf)
}

// Display selects the native layout display mode (wy_display).
type Display int32

const (
	DisplayBlock  Display = Display(cabi.DisplayBlock)
	DisplayRow    Display = Display(cabi.DisplayRow)
	DisplayColumn Display = Display(cabi.DisplayColumn)
	DisplayNone   Display = Display(cabi.DisplayNone)
)

// Position selects relative or absolute positioning (wy_position).
type Position int32

const (
	PositionRelative Position = Position(cabi.PositionRelative)
	PositionAbsolute Position = Position(cabi.PositionAbsolute)
)

// Align selects cross-axis alignment (wy_align).
type Align int32

const (
	AlignStart   Align = Align(cabi.AlignStart)
	AlignCenter  Align = Align(cabi.AlignCenter)
	AlignEnd     Align = Align(cabi.AlignEnd)
	AlignStretch Align = Align(cabi.AlignStretch)
	AlignAuto    Align = Align(cabi.AlignAuto)
)

// Justify selects main-axis distribution (wy_justify).
type Justify int32

const (
	JustifyStart        Justify = Justify(cabi.JustifyStart)
	JustifyCenter       Justify = Justify(cabi.JustifyCenter)
	JustifyEnd          Justify = Justify(cabi.JustifyEnd)
	JustifySpaceBetween Justify = Justify(cabi.JustifySpaceBetween)
	JustifySpaceAround  Justify = Justify(cabi.JustifySpaceAround)
)

// Overflow selects clipping/scrolling behavior (wy_overflow).
type Overflow int32

const (
	OverflowVisible Overflow = Overflow(cabi.OverflowVisible)
	OverflowHidden  Overflow = Overflow(cabi.OverflowHidden)
	OverflowScroll  Overflow = Overflow(cabi.OverflowScroll)
)

// Cursor selects the pointer cursor shape (wy_cursor_shape).
type Cursor int32

const (
	CursorAuto             Cursor = Cursor(cabi.CursorAuto)
	CursorArrow            Cursor = Cursor(cabi.CursorArrow)
	CursorIBeam            Cursor = Cursor(cabi.CursorIBeam)
	CursorHand             Cursor = Cursor(cabi.CursorHand)
	CursorCrosshair        Cursor = Cursor(cabi.CursorCrosshair)
	CursorResizeHorizontal Cursor = Cursor(cabi.CursorResizeHorizontal)
	CursorResizeVertical   Cursor = Cursor(cabi.CursorResizeVertical)
	CursorMove             Cursor = Cursor(cabi.CursorMove)
	CursorNotAllowed       Cursor = Cursor(cabi.CursorNotAllowed)
	CursorHidden           Cursor = Cursor(cabi.CursorHidden)
)

// TextAlign selects horizontal text alignment.
type TextAlign int32

const (
	TextAlignLeft   TextAlign = TextAlign(cabi.TextAlignLeft)
	TextAlignCenter TextAlign = TextAlign(cabi.TextAlignCenter)
	TextAlignRight  TextAlign = TextAlign(cabi.TextAlignRight)
)

// FontFamilyMax is the maximum UTF-8 byte length of TextStyle.FontFamily
// including the terminating NUL byte (WY_FONT_FAMILY_MAX).
const FontFamilyMax = cabi.FontFamilyMax

// FontStyle selects the optional text face slant metadata (wy_font_style).
type FontStyle int32

const (
	FontStyleNormal  FontStyle = FontStyle(cabi.FontStyleNormal)
	FontStyleItalic  FontStyle = FontStyle(cabi.FontStyleItalic)
	FontStyleOblique FontStyle = FontStyle(cabi.FontStyleOblique)
)

// StyleTransition selects style-state transition properties
// (WY_STYLE_TRANSITION_* bits in wy_style.transition_properties).
type StyleTransition uint32

const (
	StyleTransitionBackground StyleTransition = StyleTransition(cabi.StyleTransitionBackground)
	StyleTransitionBorder     StyleTransition = StyleTransition(cabi.StyleTransitionBorder)
	StyleTransitionOpacity    StyleTransition = StyleTransition(cabi.StyleTransitionOpacity)
	StyleTransitionTransform  StyleTransition = StyleTransition(cabi.StyleTransitionTransform)
	StyleTransitionGeometry   StyleTransition = StyleTransition(cabi.StyleTransitionGeometry)
	StyleTransitionAll        StyleTransition = StyleTransition(cabi.StyleTransitionAll)
)

// Style transition flags carried by wy_style.transition_flags.
const (
	StyleTransitionFlagIgnoreReducedMotion uint32 = cabi.StyleTransitionFlagIgnoreReducedMotion
	StyleFlagOpacityExplicit               uint32 = cabi.StyleFlagOpacityExplicit
)

// BlendMode mirrors wy_blend_mode for Canvas compositing and styles.
type BlendMode int32

const (
	BlendSrcOver  BlendMode = BlendMode(cabi.BlendSrcOver)
	BlendPlus     BlendMode = BlendMode(cabi.BlendPlus)
	BlendMultiply BlendMode = BlendMode(cabi.BlendMultiply)
	BlendScreen   BlendMode = BlendMode(cabi.BlendScreen)
	BlendOverlay  BlendMode = BlendMode(cabi.BlendOverlay)
)

// FillRule mirrors wy_fill_rule and selects the nonzero or even-odd path rule.
type FillRule int32

const (
	FillNonZero FillRule = FillRule(cabi.FillNonZero)
	FillEvenOdd FillRule = FillRule(cabi.FillEvenOdd)
)

// State identifies a component style state (WY_STYLE_STATE_*).
type State int32

const (
	StateNormal   State = 1
	StateHover    State = 2
	StatePressed  State = 3
	StateDisabled State = 4
	StateFocus    State = 5
	StateSelected State = 6
	StateError    State = 7
)

// Font is a font handle owned by the App/context. 0 selects the default font.
type Font uint64

// Point is a 2D point in canvas or layout units.
type Point struct {
	X, Y float32
}

func (p Point) toC() cabi.Point { return cabi.Point{X: p.X, Y: p.Y} }

// Rect is an axis-aligned rectangle in layout units.
type Rect struct {
	X, Y, W, H float32
}

func rectFromC(r cabi.Rect) Rect { return Rect{X: r.X, Y: r.Y, W: r.W, H: r.H} }
func (r Rect) toC() cabi.Rect    { return cabi.Rect{X: r.X, Y: r.Y, W: r.W, H: r.H} }

// Style is an immutable-style value builder matching the public wy_style
// record. The zero Style is valid and means the native default style.
type Style struct {
	raw cabi.Style
	set bool
}

// NewStyle returns a Style initialized with the public core defaults.
func NewStyle() Style {
	return Style{raw: cabi.DefaultStyle(), set: true}
}

func (s Style) normalized() Style {
	if !s.set || s.raw.StructSize == 0 {
		s.raw = cabi.DefaultStyle()
		s.set = true
	}
	s.raw.StructSize = cabi.SizeofStyle
	return s
}

func (s Style) toC() cabi.Style { return s.normalized().raw }

// Display sets the display mode.
func (s Style) Display(v Display) Style {
	s = s.normalized()
	s.raw.Display = int32(v)
	return s
}

// Position sets the positioning mode.
func (s Style) Position(v Position) Style {
	s = s.normalized()
	s.raw.Position = int32(v)
	return s
}

// Absolute selects absolute positioning.
func (s Style) Absolute() Style { return s.Position(PositionAbsolute) }

// Relative selects relative positioning.
func (s Style) Relative() Style { return s.Position(PositionRelative) }

func px(v float32) cabi.Length {
	return cabi.Length{Kind: cabi.LengthPx, Value: v}
}

func percent(v float32) cabi.Length {
	return cabi.Length{Kind: cabi.LengthPercent, Value: v}
}

// Width sets a pixel width.
func (s Style) Width(v float32) Style {
	s = s.normalized()
	s.raw.Width = px(v)
	return s
}

// Height sets a pixel height.
func (s Style) Height(v float32) Style {
	s = s.normalized()
	s.raw.Height = px(v)
	return s
}

// WidthPercent sets a percentage width.
func (s Style) WidthPercent(v float32) Style {
	s = s.normalized()
	s.raw.Width = percent(v)
	return s
}

// HeightPercent sets a percentage height.
func (s Style) HeightPercent(v float32) Style {
	s = s.normalized()
	s.raw.Height = percent(v)
	return s
}

// MinWidth sets the minimum pixel width.
func (s Style) MinWidth(v float32) Style {
	s = s.normalized()
	s.raw.MinWidth = px(v)
	return s
}

// MaxWidth sets the maximum pixel width.
func (s Style) MaxWidth(v float32) Style {
	s = s.normalized()
	s.raw.MaxWidth = px(v)
	return s
}

// MinHeight sets the minimum pixel height.
func (s Style) MinHeight(v float32) Style {
	s = s.normalized()
	s.raw.MinHeight = px(v)
	return s
}

// MaxHeight sets the maximum pixel height.
func (s Style) MaxHeight(v float32) Style {
	s = s.normalized()
	s.raw.MaxHeight = px(v)
	return s
}

// Left sets the absolute left offset in pixels.
func (s Style) Left(v float32) Style {
	s = s.normalized()
	s.raw.Left = px(v)
	return s
}

// Top sets the absolute top offset in pixels.
func (s Style) Top(v float32) Style {
	s = s.normalized()
	s.raw.Top = px(v)
	return s
}

// Right sets the absolute right offset in pixels.
func (s Style) Right(v float32) Style {
	s = s.normalized()
	s.raw.Right = px(v)
	return s
}

// Bottom sets the absolute bottom offset in pixels.
func (s Style) Bottom(v float32) Style {
	s = s.normalized()
	s.raw.Bottom = px(v)
	return s
}

// Margin sets all four margins.
func (s Style) Margin(v float32) Style {
	s = s.normalized()
	s.raw.Margin = [4]float32{v, v, v, v}
	return s
}

// MarginHV sets vertical and horizontal margins.
func (s Style) MarginHV(vertical, horizontal float32) Style {
	s = s.normalized()
	s.raw.Margin = [4]float32{vertical, horizontal, vertical, horizontal}
	return s
}

// MarginTRBL sets margins in top, right, bottom, left order.
func (s Style) MarginTRBL(top, right, bottom, left float32) Style {
	s = s.normalized()
	s.raw.Margin = [4]float32{top, right, bottom, left}
	return s
}

// Padding sets all four paddings.
func (s Style) Padding(v float32) Style {
	s = s.normalized()
	s.raw.Padding = [4]float32{v, v, v, v}
	return s
}

// PaddingHV sets vertical and horizontal paddings.
func (s Style) PaddingHV(vertical, horizontal float32) Style {
	s = s.normalized()
	s.raw.Padding = [4]float32{vertical, horizontal, vertical, horizontal}
	return s
}

// PaddingTRBL sets paddings in top, right, bottom, left order.
func (s Style) PaddingTRBL(top, right, bottom, left float32) Style {
	s = s.normalized()
	s.raw.Padding = [4]float32{top, right, bottom, left}
	return s
}

// Gap sets the flex gap.
func (s Style) Gap(v float32) Style {
	s = s.normalized()
	s.raw.Gap = v
	return s
}

// Background sets the background color.
func (s Style) Background(c Color) Style {
	s = s.normalized()
	s.raw.Background = c.toC()
	return s
}

// Border sets a uniform border width and color.
func (s Style) Border(width float32, c Color) Style {
	s = s.normalized()
	s.raw.BorderWidth = [4]float32{width, width, width, width}
	s.raw.BorderColor = c.toC()
	return s
}

// BorderWidth sets a uniform border width.
func (s Style) BorderWidth(v float32) Style {
	s = s.normalized()
	s.raw.BorderWidth = [4]float32{v, v, v, v}
	return s
}

// BorderWidthTRBL sets border widths in top, right, bottom, left order.
func (s Style) BorderWidthTRBL(top, right, bottom, left float32) Style {
	s = s.normalized()
	s.raw.BorderWidth = [4]float32{top, right, bottom, left}
	return s
}

// BorderColor sets the fallback border color for sides without an explicit
// per-side color (a side color with alpha 0 also falls back to this value).
func (s Style) BorderColor(c Color) Style {
	s = s.normalized()
	s.raw.BorderColor = c.toC()
	return s
}

// BorderColorTop sets the top border color (wy_style.border_colors[0]). Alpha
// 0 falls back to BorderColor.
func (s Style) BorderColorTop(c Color) Style {
	s = s.normalized()
	s.raw.BorderColors[0] = c.toC()
	return s
}

// BorderColorRight sets the right border color (wy_style.border_colors[1]).
// Alpha 0 falls back to BorderColor.
func (s Style) BorderColorRight(c Color) Style {
	s = s.normalized()
	s.raw.BorderColors[1] = c.toC()
	return s
}

// BorderColorBottom sets the bottom border color
// (wy_style.border_colors[2]). Alpha 0 falls back to BorderColor.
func (s Style) BorderColorBottom(c Color) Style {
	s = s.normalized()
	s.raw.BorderColors[2] = c.toC()
	return s
}

// BorderColorLeft sets the left border color (wy_style.border_colors[3]).
// Alpha 0 falls back to BorderColor.
func (s Style) BorderColorLeft(c Color) Style {
	s = s.normalized()
	s.raw.BorderColors[3] = c.toC()
	return s
}

// Radius sets all four corner radii.
func (s Style) Radius(v float32) Style {
	s = s.normalized()
	s.raw.BorderRadius = [4]float32{v, v, v, v}
	return s
}

// RadiusCorners sets corner radii in top-left, top-right, bottom-right,
// bottom-left order.
func (s Style) RadiusCorners(tl, tr, br, bl float32) Style {
	s = s.normalized()
	s.raw.BorderRadius = [4]float32{tl, tr, br, bl}
	return s
}

// FlexGrow sets the flex grow factor.
func (s Style) FlexGrow(v float32) Style {
	s = s.normalized()
	s.raw.FlexGrow = v
	return s
}

// FlexShrink sets the flex shrink factor.
func (s Style) FlexShrink(v float32) Style {
	s = s.normalized()
	s.raw.FlexShrink = v
	return s
}

// FlexBasis sets the flex basis in pixels.
func (s Style) FlexBasis(v float32) Style {
	s = s.normalized()
	s.raw.FlexBasis = px(v)
	return s
}

// AlignItems sets cross-axis alignment of children.
func (s Style) AlignItems(a Align) Style {
	s = s.normalized()
	s.raw.AlignItems = int32(a)
	return s
}

// AlignSelf sets this element's cross-axis alignment.
func (s Style) AlignSelf(a Align) Style {
	s = s.normalized()
	s.raw.AlignSelf = int32(a)
	return s
}

// JustifyContent sets main-axis distribution.
func (s Style) JustifyContent(j Justify) Style {
	s = s.normalized()
	s.raw.JustifyContent = int32(j)
	return s
}

// Overflow sets both overflow axes.
func (s Style) Overflow(o Overflow) Style {
	s = s.normalized()
	s.raw.OverflowX = int32(o)
	s.raw.OverflowY = int32(o)
	return s
}

// OverflowXY sets overflow per axis.
func (s Style) OverflowXY(x, y Overflow) Style {
	s = s.normalized()
	s.raw.OverflowX = int32(x)
	s.raw.OverflowY = int32(y)
	return s
}

// Clip sets overflow hidden on both axes.
func (s Style) Clip() Style { return s.Overflow(OverflowHidden) }

// Opacity sets the element opacity (0..1) and marks it explicitly present so
// a state style can override the base style even with opacity 1.0
// (WY_STYLE_FLAG_OPACITY_EXPLICIT).
func (s Style) Opacity(v float32) Style {
	s = s.normalized()
	s.raw.Opacity = v
	s.raw.TransitionFlags |= cabi.StyleFlagOpacityExplicit
	return s
}

// ZIndex sets the paint order index.
func (s Style) ZIndex(v int32) Style {
	s = s.normalized()
	s.raw.ZIndex = v
	return s
}

// Shadow sets the drop shadow.
func (s Style) Shadow(c Color, offsetX, offsetY, blur float32) Style {
	s = s.normalized()
	s.raw.ShadowColor = c.toC()
	s.raw.ShadowOffsetX = offsetX
	s.raw.ShadowOffsetY = offsetY
	s.raw.ShadowBlur = blur
	return s
}

// ShadowAmbient sets the optional secondary ambient outer shadow rendered
// beneath the primary Shadow. A color with alpha 0 disables it and preserves
// single-shadow rendering.
func (s Style) ShadowAmbient(c Color, offsetX, offsetY, blur float32) Style {
	s = s.normalized()
	s.raw.ShadowAmbientColor = c.toC()
	s.raw.ShadowAmbientOffsetX = offsetX
	s.raw.ShadowAmbientOffsetY = offsetY
	s.raw.ShadowAmbientBlur = blur
	return s
}

// Transition sets the optional style-state transition. A nonempty properties
// mask with nonzero durationMS animates matching style-state and property
// changes; zero duration or an empty mask keeps instant behavior. easing uses
// the Easing* values. Out-of-range or non-finite values are rejected by the
// native core when the style is applied.
func (s Style) Transition(properties StyleTransition, durationMS uint32, easing Easing) Style {
	s = s.normalized()
	s.raw.TransitionProperties = uint32(properties)
	s.raw.TransitionDurationMS = durationMS
	s.raw.TransitionEasing = int32(easing)
	return s
}

// TransitionDelay sets the transition delay in milliseconds.
func (s Style) TransitionDelay(delayMS uint32) Style {
	s = s.normalized()
	s.raw.TransitionDelayMS = delayMS
	return s
}

// TransitionIgnoreReducedMotion controls whether declared transitions run when
// the OS reduced-motion preference is active. By default they snap directly to
// the target; setting ignore true sets
// WY_STYLE_TRANSITION_FLAG_IGNORE_REDUCED_MOTION.
func (s Style) TransitionIgnoreReducedMotion(ignore bool) Style {
	s = s.normalized()
	if ignore {
		s.raw.TransitionFlags |= cabi.StyleTransitionFlagIgnoreReducedMotion
	} else {
		s.raw.TransitionFlags &^= cabi.StyleTransitionFlagIgnoreReducedMotion
	}
	return s
}

// Cursor sets the pointer cursor shape.
func (s Style) Cursor(c Cursor) Style {
	s = s.normalized()
	s.raw.Cursor = int32(c)
	return s
}

// Blur sets the layer blur radius (0 disables).
func (s Style) Blur(radius float32) Style {
	s = s.normalized()
	s.raw.BlurRadius = radius
	return s
}

// Transform sets the 6-value column-major affine transform.
func (s Style) Transform(a, b, c, d, e, f float32) Style {
	s = s.normalized()
	s.raw.Transform = [6]float32{a, b, c, d, e, f}
	return s
}

// Translate sets a translation transform.
func (s Style) Translate(x, y float32) Style {
	return s.Transform(1, 0, 0, 1, x, y)
}

// FillWidth sets width to 100%.
func (s Style) FillWidth() Style { return s.WidthPercent(100) }

// FillHeight sets height to 100%.
func (s Style) FillHeight() Style { return s.HeightPercent(100) }

// TextStyle is a text style builder matching the public wy_text_style record.
// The zero TextStyle is valid and means the native default text style.
type TextStyle struct {
	raw cabi.TextStyle
	set bool
}

// NewTextStyle returns a TextStyle initialized with the public core defaults.
func NewTextStyle() TextStyle {
	return TextStyle{raw: cabi.DefaultTextStyle(), set: true}
}

func (t TextStyle) normalized() TextStyle {
	if !t.set || t.raw.StructSize == 0 {
		t.raw = cabi.DefaultTextStyle()
		t.set = true
	}
	t.raw.StructSize = cabi.SizeofTextStyle
	return t
}

func (t TextStyle) toC() cabi.TextStyle { return t.normalized().raw }

// Font selects a loaded font handle. An explicit handle is authoritative and
// takes precedence over FontFamily, FontWeight and FontStyle metadata.
func (t TextStyle) Font(f Font) TextStyle {
	t = t.normalized()
	t.raw.Font = uint64(f)
	return t
}

// FontFamily sets the optional OpenType family name used for face selection
// when Font is 0. The UTF-8 name is truncated to FontFamilyMax-1 bytes and
// NUL-terminated; an empty name uses the default face's family.
func (t TextStyle) FontFamily(family string) TextStyle {
	t = t.normalized()
	var buf [cabi.FontFamilyMax]byte
	copy(buf[:cabi.FontFamilyMax-1], family)
	t.raw.FontFamily = buf
	return t
}

// FontWeight sets the optional OS/2 usWeightClass (1..1000; 0 means the native
// default 400) used for face selection when Font is 0. Out-of-range values are
// rejected by the native core when the style is applied.
func (t TextStyle) FontWeight(weight int32) TextStyle {
	t = t.normalized()
	t.raw.FontWeight = weight
	return t
}

// FontStyle sets the optional face slant (FontStyleNormal/Italic/Oblique) used
// for face selection when Font is 0. Invalid values are rejected by the native
// core when the style is applied.
func (t TextStyle) FontStyle(style FontStyle) TextStyle {
	t = t.normalized()
	t.raw.FontStyle = int32(style)
	return t
}

// Size sets the font size in logical units.
func (t TextStyle) Size(v float32) TextStyle {
	t = t.normalized()
	t.raw.Size = v
	return t
}

// LineHeight sets the line height.
func (t TextStyle) LineHeight(v float32) TextStyle {
	t = t.normalized()
	t.raw.LineHeight = v
	return t
}

// Color sets the text color.
func (t TextStyle) Color(c Color) TextStyle {
	t = t.normalized()
	t.raw.Color = c.toC()
	return t
}

// Align sets horizontal alignment.
func (t TextStyle) Align(a TextAlign) TextStyle {
	t = t.normalized()
	t.raw.Align = int32(a)
	return t
}

// Wrap enables or disables wrapping.
func (t TextStyle) Wrap(v bool) TextStyle {
	t = t.normalized()
	if v {
		t.raw.Wrap = 1
	} else {
		t.raw.Wrap = 0
	}
	return t
}

// LetterSpacing sets extra letter spacing.
func (t TextStyle) LetterSpacing(v float32) TextStyle {
	t = t.normalized()
	t.raw.LetterSpacing = v
	return t
}
