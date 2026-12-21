// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"os"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func loadDistinctSystemFont(t *testing.T) ([]byte, string) {
	t.Helper()
	candidates := []struct {
		path   string
		family string
	}{
		{`C:\Windows\Fonts\segoeui.ttf`, "Segoe UI"},
		{"/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf", "DejaVu Sans"},
		{`C:\Windows\Fonts\arial.ttf`, "Arial"},
	}
	for _, candidate := range candidates {
		if data, err := os.ReadFile(candidate.path); err == nil && len(data) != 0 {
			return data, candidate.family
		}
	}
	t.Skip("no known distinct system font available for font metadata check")
	return nil, ""
}

func TestTextStyleFontMetadataNative(t *testing.T) {
	data, family := loadDistinctSystemFont(t)
	app := newHeadlessTestApp(t)
	font, err := app.LoadFontBytes(data)
	if err != nil || font == 0 {
		t.Fatalf("LoadFontBytes(%s): font=%d err=%v", family, font, err)
	}

	explicitStyle := NewTextStyle().Font(font).Size(24).Wrap(false)
	familyStyle := NewTextStyle().
		FontFamily(family).
		FontWeight(400).
		FontStyle(FontStyleNormal).
		Size(24).
		Wrap(false)
	explicitMetrics, err := app.MeasureText("Wenyi", explicitStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText explicit: %v", err)
	}
	familyMetrics, err := app.MeasureText("Wenyi", familyStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText family metadata: %v", err)
	}
	if familyMetrics != explicitMetrics {
		t.Fatalf("family-selected metrics = %+v, want explicit %s metrics %+v",
			familyMetrics, family, explicitMetrics)
	}
	weightedMetrics, err := app.MeasureText("Wenyi", NewTextStyle().
		FontFamily(family).FontWeight(700).FontStyle(FontStyleItalic).
		Size(24).Wrap(false), 0, WrapNone)
	if err != nil || weightedMetrics.Width <= 0 || weightedMetrics.LineCount != 1 {
		t.Fatalf("weighted/slanted metadata metrics = %+v err=%v", weightedMetrics, err)
	}

	// An explicit font handle is authoritative over conflicting metadata.
	precedenceStyle := NewTextStyle().
		Font(font).
		FontFamily("Missing Family").
		FontWeight(700).
		FontStyle(FontStyleItalic).
		Size(24).
		Wrap(false)
	precedenceMetrics, err := app.MeasureText("Wenyi", precedenceStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText explicit precedence: %v", err)
	}
	if precedenceMetrics != explicitMetrics {
		t.Fatalf("explicit font precedence metrics = %+v, want %+v", precedenceMetrics, explicitMetrics)
	}

	// A missing family degrades to the default face.
	defaultStyle := NewTextStyle().Size(24).Wrap(false)
	missingStyle := NewTextStyle().
		FontFamily("Missing Family 0x57").
		FontWeight(700).
		FontStyle(FontStyleNormal).
		Size(24).
		Wrap(false)
	defaultMetrics, err := app.MeasureText("Missing face", defaultStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText default: %v", err)
	}
	missingMetrics, err := app.MeasureText("Missing face", missingStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText missing family: %v", err)
	}
	if missingMetrics != defaultMetrics {
		t.Fatalf("missing-family metrics = %+v, want default %+v", missingMetrics, defaultMetrics)
	}

	// Invalid weight and slant metadata are rejected by the native validator
	// when applied to a retained element.
	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "Wenyi", NewStyle().Width(180).Height(40), familyStyle)
	if text.Err() != nil {
		t.Fatalf("NewText metadata: %v", text.Err())
	}
	requireErrorStatusOp(t, text.SetTextStyle(NewTextStyle().Size(16).FontWeight(1001)),
		StatusInvalidArgument, "Element.SetTextStyle")
	requireErrorStatusOp(t, text.SetTextStyle(NewTextStyle().Size(16).FontWeight(-1)),
		StatusInvalidArgument, "Element.SetTextStyle")
	requireErrorStatusOp(t, text.SetTextStyle(NewTextStyle().Size(16).FontStyle(FontStyle(3))),
		StatusInvalidArgument, "Element.SetTextStyle")

	// Metadata works through retained elements and renders ink.
	if err := text.SetTextStyle(familyStyle); err != nil {
		t.Fatalf("SetTextStyle metadata: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit metadata text: %v", err)
	}
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer img.Close()
	pixels, width, height, stride := img.Data()
	background := capturedRGBAAt(pixels, stride, width-1, height-1)
	ink := 0
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if capturedRGBAAt(pixels, stride, x, y) != background {
				ink++
			}
		}
	}
	if ink == 0 {
		t.Fatal("metadata-styled text rendered no ink")
	}
}

func TestNewPropConstantsAndStylingHelpers(t *testing.T) {
	if EventLayoutChanged != 0x011B || cabi.EventLayoutChanged != 0x011B {
		t.Fatalf("EventLayoutChanged = %#x, want 0x011B", EventLayoutChanged)
	}
	if ComponentStateFocusVisible != 1<<11 || cabi.ComponentStateFocusVisible != 1<<11 {
		t.Fatalf("ComponentStateFocusVisible = %#x, want 1<<11", ComponentStateFocusVisible)
	}
	props := []struct {
		name string
		got  Property
		want uint32
		cabi uint32
	}{
		{"PropScrollbarTrackColor", PropScrollbarTrackColor, 0x021B, cabi.PropScrollbarTrackColor},
		{"PropScrollbarThumbColor", PropScrollbarThumbColor, 0x021C, cabi.PropScrollbarThumbColor},
		{"PropScrollbarThumbHoverColor", PropScrollbarThumbHoverColor, 0x021D, cabi.PropScrollbarThumbHoverColor},
		{"PropScrollbarThumbPressedColor", PropScrollbarThumbPressedColor, 0x021E, cabi.PropScrollbarThumbPressedColor},
		{"PropScrollbarRadius", PropScrollbarRadius, 0x021F, cabi.PropScrollbarRadius},
		{"PropControlSize", PropControlSize, 0x0220, cabi.PropControlSize},
		{"PropIndicatorSize", PropIndicatorSize, 0x0221, cabi.PropIndicatorSize},
		{"PropIndicatorColor", PropIndicatorColor, 0x0222, cabi.PropIndicatorColor},
		{"PropIndicatorBorderColor", PropIndicatorBorderColor, 0x0223, cabi.PropIndicatorBorderColor},
		{"PropIndicatorBackgroundColor", PropIndicatorBackgroundColor, 0x0224, cabi.PropIndicatorBackgroundColor},
		{"PropMarkColor", PropMarkColor, 0x0225, cabi.PropMarkColor},
		{"PropTrackColor", PropTrackColor, 0x0226, cabi.PropTrackColor},
		{"PropTrackActiveColor", PropTrackActiveColor, 0x0227, cabi.PropTrackActiveColor},
		{"PropThumbColor", PropThumbColor, 0x0228, cabi.PropThumbColor},
		{"PropTrackSize", PropTrackSize, 0x0229, cabi.PropTrackSize},
		{"PropThumbSize", PropThumbSize, 0x022A, cabi.PropThumbSize},
	}
	for _, tc := range props {
		if uint32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Fatalf("%s = %#x/%#x, want %#x", tc.name, uint32(tc.got), tc.cabi, tc.want)
		}
	}
	if ControlSizeDefault != 0 || ControlSizeSmall != 1 || ControlSizeMedium != 2 || ControlSizeLarge != 3 {
		t.Fatal("ControlSize constants mismatch")
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	area := NewScrollArea(root, 120, true, NewStyle().Width(180))
	bar := NewScrollBar(root, true, 0.25, 0, 1, 12, NewStyle().Width(12).Height(120))
	checkbox := NewCheckbox(root, "Check", false, NewStyle().Width(140).Height(28), TextStyle{})
	radio := NewRadio(root, "Choice", false, 1, NewStyle().Width(140).Height(28), TextStyle{})
	toggle := NewToggle(root, "Toggle", false, NewStyle().Width(140).Height(28), TextStyle{})
	rangeEl := NewRange(root, 5, 0, 10, 1, NewStyle().Width(160).Height(28))
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	for _, el := range []*Element{area, bar, checkbox, radio, toggle, rangeEl} {
		if el == nil || el.Err() != nil {
			t.Fatalf("constructor failed: %v", el.Err())
		}
	}

	defaultThumb := RGB(0x9E, 0x9E, 0x9E)
	track := RGBA(10, 20, 30, 200)
	thumb := RGBA(200, 30, 10, 255)
	hover := RGB(20, 200, 30)
	pressed := RGB(30, 10, 200)
	for _, el := range []*Element{area, bar} {
		if el.ScrollbarTrackColor() != (Color{}) || el.ScrollbarThumbColor() != defaultThumb ||
			el.ScrollbarThumbHoverColor() != defaultThumb ||
			el.ScrollbarThumbPressedColor() != defaultThumb || el.ScrollbarRadius() != -1 {
			t.Fatalf("default scrollbar styling = track %v thumb %v hover %v pressed %v radius %v",
				el.ScrollbarTrackColor(), el.ScrollbarThumbColor(),
				el.ScrollbarThumbHoverColor(), el.ScrollbarThumbPressedColor(),
				el.ScrollbarRadius())
		}
		if err := el.SetScrollbarTrackColor(track); err != nil {
			t.Fatalf("SetScrollbarTrackColor: %v", err)
		}
		if err := el.SetScrollbarThumbColor(thumb); err != nil {
			t.Fatalf("SetScrollbarThumbColor: %v", err)
		}
		if err := el.SetScrollbarThumbHoverColor(hover); err != nil {
			t.Fatalf("SetScrollbarThumbHoverColor: %v", err)
		}
		if err := el.SetScrollbarThumbPressedColor(pressed); err != nil {
			t.Fatalf("SetScrollbarThumbPressedColor: %v", err)
		}
		if err := el.SetScrollbarRadius(3.5); err != nil {
			t.Fatalf("SetScrollbarRadius: %v", err)
		}
		if el.ScrollbarTrackColor() != track || el.ScrollbarThumbColor() != thumb ||
			el.ScrollbarThumbHoverColor() != hover || el.ScrollbarThumbPressedColor() != pressed ||
			el.ScrollbarRadius() != 3.5 {
			t.Fatalf("scrollbar styling round-trip failed: track %v thumb %v hover %v pressed %v radius %v",
				el.ScrollbarTrackColor(), el.ScrollbarThumbColor(),
				el.ScrollbarThumbHoverColor(), el.ScrollbarThumbPressedColor(),
				el.ScrollbarRadius())
		}
		requireErrorStatusOp(t, el.SetScrollbarRadius(-2), StatusInvalidArgument, "Element.SetScrollbarRadius")
		requireErrorStatusOp(t, el.SetScrollbarRadius(float32(math.NaN())), StatusInvalidArgument, "Element.SetScrollbarRadius")
	}

	indicatorColor := RGB(0x12, 0x34, 0x56)
	borderColor := RGB(0x44, 0x55, 0x66)
	faceColor := RGB(0xEE, 0xDD, 0xCC)
	markColor := RGB(0xFA, 0xFB, 0xFC)
	if err := checkbox.SetControlSize(ControlSizeLarge); err != nil {
		t.Fatalf("checkbox SetControlSize: %v", err)
	}
	if checkbox.ControlSize() != ControlSizeLarge {
		t.Fatalf("checkbox ControlSize = %d", checkbox.ControlSize())
	}
	requireErrorStatusOp(t, checkbox.SetControlSize(4), StatusInvalidArgument, "Element.SetControlSize")
	if err := checkbox.SetIndicatorSize(20); err != nil {
		t.Fatalf("checkbox SetIndicatorSize: %v", err)
	}
	if checkbox.IndicatorSize() != 20 {
		t.Fatalf("checkbox IndicatorSize = %v", checkbox.IndicatorSize())
	}
	requireErrorStatusOp(t, checkbox.SetIndicatorSize(-1), StatusInvalidArgument, "Element.SetIndicatorSize")
	for _, set := range []struct {
		name string
		call func(Color) error
		get  func() Color
		want Color
	}{
		{"indicator", checkbox.SetIndicatorColor, checkbox.IndicatorColor, indicatorColor},
		{"border", checkbox.SetIndicatorBorderColor, checkbox.IndicatorBorderColor, borderColor},
		{"background", checkbox.SetIndicatorBackgroundColor, checkbox.IndicatorBackgroundColor, faceColor},
		{"mark", checkbox.SetMarkColor, checkbox.MarkColor, markColor},
	} {
		if err := set.call(set.want); err != nil || set.get() != set.want {
			t.Fatalf("checkbox %s color = %v err=%v, want %v", set.name, set.get(), err, set.want)
		}
	}

	if err := radio.SetControlSize(ControlSizeMedium); err != nil || radio.ControlSize() != ControlSizeMedium {
		t.Fatalf("radio ControlSize = %d err=%v", radio.ControlSize(), err)
	}
	if err := radio.SetIndicatorColor(indicatorColor); err != nil || radio.IndicatorColor() != indicatorColor {
		t.Fatalf("radio IndicatorColor = %v err=%v", radio.IndicatorColor(), err)
	}
	if err := radio.SetIndicatorBorderColor(borderColor); err != nil || radio.IndicatorBorderColor() != borderColor {
		t.Fatalf("radio IndicatorBorderColor = %v err=%v", radio.IndicatorBorderColor(), err)
	}
	if err := radio.SetIndicatorBackgroundColor(faceColor); err != nil || radio.IndicatorBackgroundColor() != faceColor {
		t.Fatalf("radio IndicatorBackgroundColor = %v err=%v", radio.IndicatorBackgroundColor(), err)
	}
	if err := radio.SetMarkColor(markColor); err != nil || radio.MarkColor() != markColor {
		t.Fatalf("radio MarkColor = %v err=%v", radio.MarkColor(), err)
	}

	offTrack := RGB(0x30, 0x40, 0x50)
	onTrack := RGB(0x60, 0x70, 0x80)
	sliderThumb := RGB(0x90, 0xA0, 0xB0)
	if err := toggle.SetControlSize(ControlSizeMedium); err != nil || toggle.ControlSize() != ControlSizeMedium {
		t.Fatalf("toggle ControlSize = %d err=%v", toggle.ControlSize(), err)
	}
	if err := toggle.SetTrackColor(offTrack); err != nil || toggle.TrackColor() != offTrack {
		t.Fatalf("toggle TrackColor = %v err=%v", toggle.TrackColor(), err)
	}
	if err := toggle.SetTrackActiveColor(onTrack); err != nil || toggle.TrackActiveColor() != onTrack {
		t.Fatalf("toggle TrackActiveColor = %v err=%v", toggle.TrackActiveColor(), err)
	}
	if err := toggle.SetThumbColor(sliderThumb); err != nil || toggle.ThumbColor() != sliderThumb {
		t.Fatalf("toggle ThumbColor = %v err=%v", toggle.ThumbColor(), err)
	}
	if err := toggle.SetIndicatorColor(indicatorColor); err != nil || toggle.IndicatorColor() != indicatorColor {
		t.Fatalf("toggle IndicatorColor = %v err=%v", toggle.IndicatorColor(), err)
	}
	if err := toggle.SetTrackSize(20); err != nil || toggle.TrackSize() != 20 {
		t.Fatalf("toggle TrackSize = %v err=%v", toggle.TrackSize(), err)
	}
	if err := toggle.SetThumbSize(18); err != nil || toggle.ThumbSize() != 18 {
		t.Fatalf("toggle ThumbSize = %v err=%v", toggle.ThumbSize(), err)
	}
	requireErrorStatusOp(t, toggle.SetTrackSize(-1), StatusInvalidArgument, "Element.SetTrackSize")
	requireErrorStatusOp(t, toggle.SetThumbSize(float32(math.Inf(1))), StatusInvalidArgument, "Element.SetThumbSize")

	if err := rangeEl.SetTrackColor(offTrack); err != nil || rangeEl.TrackColor() != offTrack {
		t.Fatalf("range TrackColor = %v err=%v", rangeEl.TrackColor(), err)
	}
	if err := rangeEl.SetTrackActiveColor(onTrack); err != nil || rangeEl.TrackActiveColor() != onTrack {
		t.Fatalf("range TrackActiveColor = %v err=%v", rangeEl.TrackActiveColor(), err)
	}
	if err := rangeEl.SetThumbColor(sliderThumb); err != nil || rangeEl.ThumbColor() != sliderThumb {
		t.Fatalf("range ThumbColor = %v err=%v", rangeEl.ThumbColor(), err)
	}
	if err := rangeEl.SetIndicatorColor(indicatorColor); err != nil || rangeEl.IndicatorColor() != indicatorColor {
		t.Fatalf("range IndicatorColor = %v err=%v", rangeEl.IndicatorColor(), err)
	}
	if err := rangeEl.SetTrackSize(8); err != nil || rangeEl.TrackSize() != 8 {
		t.Fatalf("range TrackSize = %v err=%v", rangeEl.TrackSize(), err)
	}
	if err := rangeEl.SetThumbSize(22); err != nil || rangeEl.ThumbSize() != 22 {
		t.Fatalf("range ThumbSize = %v err=%v", rangeEl.ThumbSize(), err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit styled controls: %v", err)
	}
}

func TestLayoutChangedEvent(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	target := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(10).Top(10).Width(80).Height(30))
	sibling := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(120).Top(10).Width(40).Height(30))
	percent := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(0).Top(60).WidthPercent(50).Height(10))
	if target.Err() != nil || sibling.Err() != nil || percent.Err() != nil {
		t.Fatalf("constructors: target=%v sibling=%v percent=%v", target.Err(), sibling.Err(), percent.Err())
	}
	if _, err := target.OnLayoutChanged(nil); err == nil {
		t.Fatal("nil OnLayoutChanged callback should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnLayoutChanged")
	}
	var rects []Rect
	sub, err := target.OnLayoutChanged(func(r Rect) { rects = append(rects, r) })
	if err != nil {
		t.Fatalf("OnLayoutChanged: %v", err)
	}
	defer sub.Close()
	var percentRects []Rect
	percentSub, err := percent.OnLayoutChanged(func(r Rect) { percentRects = append(percentRects, r) })
	if err != nil {
		t.Fatalf("OnLayoutChanged percent: %v", err)
	}
	defer percentSub.Close()

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if len(rects) != 1 || rects[0] != (Rect{X: 10, Y: 10, W: 80, H: 30}) {
		t.Fatalf("initial layout events = %v", rects)
	}
	if layout, err := target.Layout(); err != nil || layout != rects[len(rects)-1] {
		t.Fatalf("target layout = %+v err=%v, event = %+v", layout, err, rects[len(rects)-1])
	}
	if len(percentRects) != 1 || percentRects[0] != (Rect{X: 0, Y: 60, W: 400, H: 10}) {
		t.Fatalf("initial percent layout events = %v", percentRects)
	}

	// Forced commits and sibling-only changes do not re-emit for unchanged
	// target rects.
	if err := window.Commit(true); err != nil {
		t.Fatalf("second Commit: %v", err)
	}
	if len(rects) != 1 {
		t.Fatalf("unchanged commit emitted layout events: %v", rects)
	}
	if err := sibling.SetStyle(NewStyle().Position(PositionAbsolute).Left(120).Top(10).Width(70).Height(30)); err != nil {
		t.Fatalf("sibling SetStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("sibling Commit: %v", err)
	}
	if len(rects) != 1 {
		t.Fatalf("sibling-only layout emitted target events: %v", rects)
	}

	if err := target.SetStyle(NewStyle().Position(PositionAbsolute).Left(10).Top(10).Width(100).Height(30)); err != nil {
		t.Fatalf("target SetStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("target Commit: %v", err)
	}
	if len(rects) != 2 || rects[1].W != 100 {
		t.Fatalf("changed target layout events = %v", rects)
	}

	if err := app.Resize(320, 600, 320, 600, 1); err != nil {
		t.Fatalf("App.Resize: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("resize Commit: %v", err)
	}
	if len(percentRects) != 2 || percentRects[1].W != 160 {
		t.Fatalf("resize percent layout events = %v", percentRects)
	}
}

func TestFocusVisibleStateHelperForCheckbox(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	checkbox := NewCheckbox(window.Root(), "Check", false, NewStyle().Position(PositionAbsolute).Left(20).Top(20).Width(140).Height(30), TextStyle{})
	if checkbox.Err() != nil {
		t.Fatalf("NewCheckbox: %v", checkbox.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := checkbox.Focus(); err != nil {
		t.Fatalf("checkbox.Focus: %v", err)
	}
	info, err := checkbox.Info()
	if err != nil {
		t.Fatalf("checkbox.Info: %v", err)
	}
	if info.State&ComponentStateFocused == 0 || info.State&ComponentStateFocusVisible == 0 ||
		!checkbox.Focused() || !checkbox.FocusVisible() {
		t.Fatalf("programmatic checkbox focus state = %#x focused=%v visible=%v",
			info.State, checkbox.Focused(), checkbox.FocusVisible())
	}
	rect, err := checkbox.Layout()
	if err != nil {
		t.Fatalf("checkbox.Layout: %v", err)
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
	for _, step := range []struct {
		kind   int32
		button uint32
	}{
		{PointerMove, 0},
		{PointerDown, 1},
		{PointerUp, 1},
	} {
		if err := window.InjectPointer(step.kind, cx, cy, step.button); err != nil {
			t.Fatalf("InjectPointer(%d): %v", step.kind, err)
		}
	}
	if !checkbox.Focused() || checkbox.FocusVisible() {
		t.Fatalf("pointer-focused checkbox = focused:%v visible:%v, want focused without focus-visible",
			checkbox.Focused(), checkbox.FocusVisible())
	}
}
