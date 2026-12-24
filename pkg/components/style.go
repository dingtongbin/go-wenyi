// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Palette is an explicit local color set for plain recipes. It is never
// consulted implicitly: constructors use PlainPalette only when no Palette and
// no explicit Recipe are supplied. There is no global palette, theme switch,
// token registry or CSS variable layer.
type Palette struct {
	Background  wenyi.Color
	Surface     wenyi.Color
	Text        wenyi.Color
	MutedText   wenyi.Color
	Border      wenyi.Color
	Primary     wenyi.Color
	PrimaryText wenyi.Color
	Accent      wenyi.Color
	AccentText  wenyi.Color
	Danger      wenyi.Color
	DangerText  wenyi.Color
	FocusRing   wenyi.Color
	Scrim       wenyi.Color
}

// PlainPalette returns a fresh browser-like neutral palette as an explicit
// value. Each call returns the same documented local defaults without reading
// or mutating any package-global state.
func PlainPalette() Palette {
	return Palette{
		Background:  wenyi.RGB(255, 255, 255),
		Surface:     wenyi.RGB(245, 245, 245),
		Text:        wenyi.RGB(24, 24, 27),
		MutedText:   wenyi.RGB(113, 113, 122),
		Border:      wenyi.RGB(212, 212, 216),
		Primary:     wenyi.RGB(37, 99, 235),
		PrimaryText: wenyi.RGB(255, 255, 255),
		Accent:      wenyi.RGB(239, 246, 255),
		AccentText:  wenyi.RGB(30, 64, 175),
		Danger:      wenyi.RGB(220, 38, 38),
		DangerText:  wenyi.RGB(255, 255, 255),
		FocusRing:   wenyi.RGB(37, 99, 235),
		Scrim:       wenyi.RGBA(0, 0, 0, 128),
	}
}

// StateStyles holds explicit native style-state recipes. A zero wenyi.Style
// means "do not install this state style"; use wenyi.NewStyle() (optionally
// modified with its builders) to install an explicit native-default style.
type StateStyles struct {
	Hover    wenyi.Style
	Pressed  wenyi.Style
	Focus    wenyi.Style
	Selected wenyi.Style
	Disabled wenyi.Style
	Error    wenyi.Style
}

// Recipe is the local explicit style set for one component instance. Base is
// applied with Element.SetStyle, Text with Element.SetTextStyle and each
// non-zero States entry with Element.SetStateStyle on its matching native state.
type Recipe struct {
	Base   wenyi.Style
	Text   wenyi.TextStyle
	States StateStyles
}

// PlainRecipe returns the generic plain base recipe for p: an explicit native
// default base style with the palette text color. Layout constructors add their
// own native style fields; button recipes add their explicit surface recipe.
func PlainRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle(),
		Text: wenyi.NewTextStyle().Color(p.Text),
	}
}

// darkenColor returns an explicit local shade of c for plain hover/pressed
// recipe values. It reads only its arguments and modifies no shared state.
func darkenColor(c wenyi.Color, amount float32) wenyi.Color {
	scale := 1 - amount
	if scale < 0 {
		scale = 0
	}
	return wenyi.RGBA(
		uint8(float32(c.R)*scale+0.5),
		uint8(float32(c.G)*scale+0.5),
		uint8(float32(c.B)*scale+0.5),
		c.A,
	)
}
