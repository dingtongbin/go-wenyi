// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func textFloatNear(a, b float32) bool {
	return math.Abs(float64(a-b)) <= 1e-3
}

func TestTextConstantsAndRecordSizes(t *testing.T) {
	if WrapNone != 0 || WrapWord != 1 || WrapCharacter != 2 {
		t.Fatalf("WrapMode constants = %d/%d/%d, want 0/1/2", WrapNone, WrapWord, WrapCharacter)
	}
	if int32(WrapNone) != cabi.WrapNone || int32(WrapWord) != cabi.WrapWord ||
		int32(WrapCharacter) != cabi.WrapCharacter {
		t.Fatal("public WrapMode constants do not match internal/cabi")
	}
	if cabi.SizeofTextMetrics != 36 || cabi.SizeofTextCaret != 24 {
		t.Fatalf("text record sizes = %d/%d, want 36/24", cabi.SizeofTextMetrics, cabi.SizeofTextCaret)
	}
	if cabi.TextMetricsMinSize != cabi.SizeofTextMetrics || cabi.TextMetricsMinSize != 36 {
		t.Fatalf("WY_TEXT_METRICS_MIN_SIZE = %d, want 36", cabi.TextMetricsMinSize)
	}
	if uint32(unsafe.Sizeof(cabi.TextMetrics{})) != 36 || uint32(unsafe.Sizeof(cabi.TextCaret{})) != 24 {
		t.Fatal("text record unsafe sizes do not match public header")
	}
}

func TestTextMeasureMetricsAndWrapping(t *testing.T) {
	app := newHeadlessTestApp(t)
	style := NewTextStyle().Size(20)

	metrics, err := app.MeasureText("Hello", style, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText Hello: %v", err)
	}
	if metrics.LineCount != 1 {
		t.Fatalf("Hello LineCount = %d, want 1", metrics.LineCount)
	}
	if metrics.Width <= 0 || metrics.Height <= 0 {
		t.Fatalf("Hello extents = %vx%v, want positive", metrics.Width, metrics.Height)
	}
	if !textFloatNear(metrics.LineHeight, 24) || !textFloatNear(metrics.Height, metrics.LineHeight) {
		t.Fatalf("Hello line metrics = %+v, want line_height 24 and height == line_height", metrics)
	}
	if metrics.Ascent <= 0 || metrics.Descent < 0 {
		t.Fatalf("Hello face metrics = ascent %v descent %v", metrics.Ascent, metrics.Descent)
	}
	wantBaseline := (metrics.LineHeight-(metrics.Ascent+metrics.Descent))*0.5 + metrics.Ascent
	if !textFloatNear(metrics.Baseline, wantBaseline) {
		t.Fatalf("Hello baseline = %v, want %v", metrics.Baseline, wantBaseline)
	}

	// Explicit line height drives line boxes and first-line baseline.
	explicitHeightStyle := style.LineHeight(30)
	explicitHeight, err := app.MeasureText("Hello", explicitHeightStyle, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText explicit line height: %v", err)
	}
	if !textFloatNear(explicitHeight.LineHeight, 30) || !textFloatNear(explicitHeight.Height, 30) {
		t.Fatalf("explicit line height metrics = %+v", explicitHeight)
	}
	wantExplicitBaseline := (explicitHeight.LineHeight-(explicitHeight.Ascent+explicitHeight.Descent))*0.5 +
		explicitHeight.Ascent
	if !textFloatNear(explicitHeight.Baseline, wantExplicitBaseline) {
		t.Fatalf("explicit line height baseline = %v, want %v", explicitHeight.Baseline, wantExplicitBaseline)
	}

	// The zero TextStyle normalizes to the native 16px default; NewTextStyle
	// matches it.
	defaultMetrics, err := app.MeasureText("Hello", TextStyle{}, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText zero TextStyle: %v", err)
	}
	if !textFloatNear(defaultMetrics.LineHeight, 19.2) || defaultMetrics.LineCount != 1 || defaultMetrics.Width <= 0 {
		t.Fatalf("zero TextStyle metrics = %+v, want default 16px style", defaultMetrics)
	}
	newStyleMetrics, err := app.MeasureText("Hello", NewTextStyle(), 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText NewTextStyle: %v", err)
	}
	if newStyleMetrics != defaultMetrics {
		t.Fatalf("NewTextStyle metrics = %+v, want zero-style %+v", newStyleMetrics, defaultMetrics)
	}

	// Empty text reports no lines/extents but still resolved line and face
	// metrics.
	empty, err := app.MeasureText("", style, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText empty: %v", err)
	}
	if empty.LineCount != 0 || empty.Width != 0 || empty.Height != 0 || empty.Baseline != 0 {
		t.Fatalf("empty metrics = %+v, want zero lines/extents/baseline", empty)
	}
	if !textFloatNear(empty.LineHeight, 24) || empty.Ascent <= 0 {
		t.Fatalf("empty line/face metrics = %+v", empty)
	}

	lines, err := app.MeasureText("a\nb", style, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText multiline: %v", err)
	}
	if lines.LineCount != 2 || lines.Width <= 0 || !textFloatNear(lines.Height, 48) {
		t.Fatalf("multiline metrics = %+v, want 2 lines and height 48", lines)
	}

	const longText = "Hello world example text"
	wrappedStyle := NewTextStyle().Size(20).LineHeight(20)
	wrapped, err := app.MeasureText(longText, wrappedStyle, 80, WrapWord)
	if err != nil {
		t.Fatalf("MeasureText WrapWord: %v", err)
	}
	if wrapped.LineCount < 2 || wrapped.Width > 80.5 {
		t.Fatalf("WrapWord metrics = %+v, want >=2 lines and width <= 80.5", wrapped)
	}
	if !textFloatNear(wrapped.Height, float32(wrapped.LineCount)*20) {
		t.Fatalf("WrapWord height = %v, want %d*20", wrapped.Height, wrapped.LineCount)
	}

	unwrapped, err := app.MeasureText(longText, wrappedStyle, 80, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText WrapNone: %v", err)
	}
	if unwrapped.LineCount != 1 || unwrapped.Width <= 80 || !textFloatNear(unwrapped.Height, 20) {
		t.Fatalf("WrapNone metrics = %+v, want one natural-width line", unwrapped)
	}

	// maxWidth == 0 is unconstrained even with an explicit wrap mode.
	unconstrained, err := app.MeasureText(longText, wrappedStyle, 0, WrapWord)
	if err != nil {
		t.Fatalf("MeasureText unconstrained: %v", err)
	}
	if unconstrained.LineCount != 1 || unconstrained.Width <= 80 {
		t.Fatalf("unconstrained metrics = %+v, want one natural-width line", unconstrained)
	}

	chars, err := app.MeasureText("abcdefgh", wrappedStyle, 25, WrapCharacter)
	if err != nil {
		t.Fatalf("MeasureText WrapCharacter: %v", err)
	}
	if chars.LineCount < 2 || chars.Width > 25.5 {
		t.Fatalf("WrapCharacter metrics = %+v, want >=2 lines and width <= 25.5", chars)
	}

	// The explicit wrap argument overrides the TextStyle wrap field in both
	// directions.
	styleWrapOff := NewTextStyle().Size(20).LineHeight(20).Wrap(false)
	explicitWord, err := app.MeasureText(longText, styleWrapOff, 80, WrapWord)
	if err != nil {
		t.Fatalf("MeasureText explicit WrapWord: %v", err)
	}
	if explicitWord.LineCount < 2 {
		t.Fatalf("explicit WrapWord with style.wrap=false = %+v, want wrapped lines", explicitWord)
	}
	styleWrapOn := NewTextStyle().Size(20).LineHeight(20).Wrap(true)
	explicitNone, err := app.MeasureText(longText, styleWrapOn, 80, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText explicit WrapNone: %v", err)
	}
	if explicitNone.LineCount != 1 || explicitNone.Width <= 80 {
		t.Fatalf("explicit WrapNone with style.wrap=true = %+v, want one natural line", explicitNone)
	}
}

func TestTextCaretOffsetUTF8AndRoundTrip(t *testing.T) {
	app := newHeadlessTestApp(t)
	style := NewTextStyle().Size(20)
	const text = "A中B" // UTF-8 bytes: A(0), 中(1..3), B(4), end(5).
	const textLen = int32(5)

	metrics, err := app.MeasureText(text, style, 0, WrapNone)
	if err != nil {
		t.Fatalf("MeasureText: %v", err)
	}
	if metrics.LineCount != 1 {
		t.Fatalf("LineCount = %d, want 1", metrics.LineCount)
	}

	offsets := []int32{0, 1, 4, 5}
	carets := make([]TextCaret, len(offsets))
	for i, offset := range offsets {
		caret, err := app.TextCaretAt(text, style, 0, WrapNone, offset)
		if err != nil {
			t.Fatalf("TextCaretAt(%d): %v", offset, err)
		}
		carets[i] = caret
		if caret.ByteOffset != offset {
			t.Fatalf("TextCaretAt(%d).ByteOffset = %d, want %d", offset, caret.ByteOffset, offset)
		}
		if caret.LineIndex != 0 || caret.Y != 0 {
			t.Fatalf("TextCaretAt(%d) line/y = %d/%v, want 0/0", offset, caret.LineIndex, caret.Y)
		}
		if !textFloatNear(caret.Height, metrics.LineHeight) {
			t.Fatalf("TextCaretAt(%d).Height = %v, want %v", offset, caret.Height, metrics.LineHeight)
		}
		roundTrip, err := app.TextOffsetAt(text, style, 0, WrapNone, caret.X, caret.Y)
		if err != nil {
			t.Fatalf("TextOffsetAt caret %d: %v", offset, err)
		}
		if roundTrip != offset {
			t.Fatalf("TextOffsetAt(caret %d at %v,%v) = %d, want %d",
				offset, caret.X, caret.Y, roundTrip, offset)
		}
	}
	if carets[0].X != 0 {
		t.Fatalf("caret 0 x = %v, want 0", carets[0].X)
	}
	if !(carets[0].X < carets[1].X && carets[1].X < carets[2].X && carets[2].X < carets[3].X) {
		t.Fatalf("UTF-8 caret x positions not increasing: %+v", carets)
	}
	if !textFloatNear(carets[3].X, metrics.Width) {
		t.Fatalf("end caret x = %v, want width %v", carets[3].X, metrics.Width)
	}

	// Byte offsets clamp to [0, len] and continuation bytes snap back to the
	// start of the containing UTF-8 code point.
	negative, err := app.TextCaretAt(text, style, 0, WrapNone, -7)
	if err != nil {
		t.Fatalf("TextCaretAt negative: %v", err)
	}
	if negative.ByteOffset != 0 || negative.X != carets[0].X || negative.LineIndex != 0 {
		t.Fatalf("negative-offset caret = %+v, want offset 0", negative)
	}
	pastEnd, err := app.TextCaretAt(text, style, 0, WrapNone, 999)
	if err != nil {
		t.Fatalf("TextCaretAt past end: %v", err)
	}
	if pastEnd.ByteOffset != textLen || !textFloatNear(pastEnd.X, carets[3].X) {
		t.Fatalf("past-end caret = %+v, want clamped to %d", pastEnd, textLen)
	}
	for _, inside := range []int32{2, 3} {
		snapped, err := app.TextCaretAt(text, style, 0, WrapNone, inside)
		if err != nil {
			t.Fatalf("TextCaretAt(%d): %v", inside, err)
		}
		if snapped.ByteOffset != 1 || !textFloatNear(snapped.X, carets[1].X) {
			t.Fatalf("continuation byte offset %d snapped to %+v, want offset 1 at x=%v",
				inside, snapped, carets[1].X)
		}
	}

	// Pointer hit testing clamps far left/right points to text boundaries.
	first, err := app.TextOffsetAt(text, style, 0, WrapNone, -50, 0)
	if err != nil || first != 0 {
		t.Fatalf("TextOffsetAt far left = %d, err=%v; want 0", first, err)
	}
	last, err := app.TextOffsetAt(text, style, 0, WrapNone, carets[3].X+50, 0)
	if err != nil || last != textLen {
		t.Fatalf("TextOffsetAt far right = %d, err=%v; want %d", last, err, textLen)
	}

	// Empty text yields zero coordinates and offset 0 while retaining line
	// height.
	emptyCaret, err := app.TextCaretAt("", style, 0, WrapNone, 2)
	if err != nil {
		t.Fatalf("TextCaretAt empty: %v", err)
	}
	if emptyCaret.X != 0 || emptyCaret.Y != 0 || emptyCaret.LineIndex != 0 || emptyCaret.ByteOffset != 0 {
		t.Fatalf("empty caret = %+v, want zero position/offset", emptyCaret)
	}
	if !textFloatNear(emptyCaret.Height, metrics.LineHeight) {
		t.Fatalf("empty caret height = %v, want %v", emptyCaret.Height, metrics.LineHeight)
	}
	emptyOffset, err := app.TextOffsetAt("", style, 0, WrapNone, 10, 10)
	if err != nil || emptyOffset != 0 {
		t.Fatalf("TextOffsetAt empty = %d, err=%v; want 0", emptyOffset, err)
	}
}

func TestTextWrappedCaretAndOffsetRoundTrip(t *testing.T) {
	app := newHeadlessTestApp(t)
	style := NewTextStyle().Size(20).LineHeight(20)
	const text = "Hello world example text"

	metrics, err := app.MeasureText(text, style, 80, WrapWord)
	if err != nil {
		t.Fatalf("MeasureText: %v", err)
	}
	if metrics.LineCount < 2 {
		t.Fatalf("LineCount = %d, want wrapped lines", metrics.LineCount)
	}

	var (
		found      bool
		secondOff  int32
		secondCare TextCaret
	)
	for offset := int32(0); offset <= int32(len(text)); offset++ {
		caret, err := app.TextCaretAt(text, style, 80, WrapWord, offset)
		if err != nil {
			t.Fatalf("TextCaretAt(%d): %v", offset, err)
		}
		if caret.ByteOffset != offset {
			t.Fatalf("TextCaretAt(%d).ByteOffset = %d", offset, caret.ByteOffset)
		}
		if !textFloatNear(caret.Height, 20) {
			t.Fatalf("caret height at %d = %v, want 20", offset, caret.Height)
		}
		if !found && caret.LineIndex > 0 {
			found = true
			secondOff = offset
			secondCare = caret
		}
	}
	if !found {
		t.Fatal("wrapped text had no caret on a later line")
	}
	if !textFloatNear(secondCare.Y, float32(secondCare.LineIndex)*20) {
		t.Fatalf("second-line caret y = %v, want %d*20", secondCare.Y, secondCare.LineIndex)
	}
	roundTrip, err := app.TextOffsetAt(text, style, 80, WrapWord, secondCare.X, secondCare.Y)
	if err != nil {
		t.Fatalf("TextOffsetAt second line: %v", err)
	}
	if roundTrip != secondOff {
		t.Fatalf("wrapped offset round-trip = %d, want %d (caret %+v)", roundTrip, secondOff, secondCare)
	}

	endCaret, err := app.TextCaretAt(text, style, 80, WrapWord, int32(len(text)))
	if err != nil {
		t.Fatalf("TextCaretAt end: %v", err)
	}
	if endCaret.LineIndex != metrics.LineCount-1 {
		t.Fatalf("end caret line = %d, want %d", endCaret.LineIndex, metrics.LineCount-1)
	}
	if !textFloatNear(endCaret.Y, float32(metrics.LineCount-1)*20) {
		t.Fatalf("end caret y = %v, want %d*20", endCaret.Y, (metrics.LineCount-1)*20)
	}

	// Explicit newlines advance lines and offset coordinates consistently.
	const newlineText = "a\nb"
	nl, err := app.TextCaretAt(newlineText, style, 0, WrapNone, 2)
	if err != nil {
		t.Fatalf("TextCaretAt newline: %v", err)
	}
	if nl.LineIndex != 1 || nl.ByteOffset != 2 || !textFloatNear(nl.Y, 20) {
		t.Fatalf("newline caret = %+v, want line 1 offset 2 y 20", nl)
	}
	nlHit, err := app.TextOffsetAt(newlineText, style, 0, WrapNone, nl.X, nl.Y)
	if err != nil || nlHit != 2 {
		t.Fatalf("TextOffsetAt newline = %d, err=%v; want 2", nlHit, err)
	}
}

func TestTextValidationAndHandleErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	saved := app.api
	spy := *saved
	nativeCalls := 0
	spy.TextMeasure = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, out *cabi.TextMetrics) int32 {
		nativeCalls++
		return saved.TextMeasure(ctx, utf8, length, style, maxWidth, wrap, out)
	}
	spy.TextCaretAt = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, byteOffset int32, out *cabi.TextCaret) int32 {
		nativeCalls++
		return saved.TextCaretAt(ctx, utf8, length, style, maxWidth, wrap, byteOffset, out)
	}
	spy.TextOffsetAt = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, x, y float32, out *int32) int32 {
		nativeCalls++
		return saved.TextOffsetAt(ctx, utf8, length, style, maxWidth, wrap, x, y, out)
	}
	app.api = &spy
	style := NewTextStyle().Size(16)

	badArguments := []struct {
		name string
		op   string
		call func() error
	}{
		{"measure NaN width", "App.MeasureText", func() error {
			_, err := app.MeasureText("x", style, float32(math.NaN()), WrapNone)
			return err
		}},
		{"measure +Inf width", "App.MeasureText", func() error {
			_, err := app.MeasureText("x", style, float32(math.Inf(1)), WrapNone)
			return err
		}},
		{"measure negative width", "App.MeasureText", func() error {
			_, err := app.MeasureText("x", style, -1, WrapNone)
			return err
		}},
		{"measure invalid wrap negative", "App.MeasureText", func() error {
			_, err := app.MeasureText("x", style, 0, WrapMode(-1))
			return err
		}},
		{"measure invalid wrap large", "App.MeasureText", func() error {
			_, err := app.MeasureText("x", style, 0, WrapMode(3))
			return err
		}},
		{"caret -Inf width", "App.TextCaretAt", func() error {
			_, err := app.TextCaretAt("x", style, float32(math.Inf(-1)), WrapNone, 0)
			return err
		}},
		{"caret negative width", "App.TextCaretAt", func() error {
			_, err := app.TextCaretAt("x", style, -0.5, WrapNone, 0)
			return err
		}},
		{"caret invalid wrap", "App.TextCaretAt", func() error {
			_, err := app.TextCaretAt("x", style, 0, WrapMode(5), 0)
			return err
		}},
		{"offset NaN width", "App.TextOffsetAt", func() error {
			_, err := app.TextOffsetAt("x", style, float32(math.NaN()), WrapNone, 0, 0)
			return err
		}},
		{"offset invalid wrap", "App.TextOffsetAt", func() error {
			_, err := app.TextOffsetAt("x", style, 0, WrapMode(3), 0, 0)
			return err
		}},
		{"offset NaN x", "App.TextOffsetAt", func() error {
			_, err := app.TextOffsetAt("x", style, 0, WrapNone, float32(math.NaN()), 0)
			return err
		}},
		{"offset +Inf y", "App.TextOffsetAt", func() error {
			_, err := app.TextOffsetAt("x", style, 0, WrapNone, 0, float32(math.Inf(1)))
			return err
		}},
		{"offset -Inf x", "App.TextOffsetAt", func() error {
			_, err := app.TextOffsetAt("x", style, 0, WrapNone, float32(math.Inf(-1)), 0)
			return err
		}},
	}
	for _, tc := range badArguments {
		if err := tc.call(); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidArgument, tc.op)
		}
	}
	if nativeCalls != 0 {
		t.Fatalf("rejected text arguments reached native code %d times", nativeCalls)
	}

	// Invalid TextStyle values are rejected by the native core with a
	// structured StatusInvalidArgument error.
	badStyles := []TextStyle{
		NewTextStyle().Size(0),
		NewTextStyle().Size(float32(math.NaN())),
		NewTextStyle().LineHeight(-1),
		NewTextStyle().LetterSpacing(float32(math.Inf(1))),
	}
	for _, badStyle := range badStyles {
		_, err := app.MeasureText("x", badStyle, 0, WrapNone)
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.MeasureText")
	}
	if nativeCalls != len(badStyles) {
		t.Fatalf("invalid TextStyle native calls = %d, want %d", nativeCalls, len(badStyles))
	}
	_, err := app.TextCaretAt("x", NewTextStyle().Size(0), 0, WrapNone, 0)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "App.TextCaretAt")
	_, err = app.TextOffsetAt("x", NewTextStyle().Size(0), 0, WrapNone, 0, 0)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "App.TextOffsetAt")

	// Wrong-thread calls fail before touching native code.
	wrongThread := []struct {
		op   string
		call func() error
	}{
		{"App.MeasureText", func() error { _, err := app.MeasureText("x", style, 0, WrapNone); return err }},
		{"App.TextCaretAt", func() error { _, err := app.TextCaretAt("x", style, 0, WrapNone, 0); return err }},
		{"App.TextOffsetAt", func() error { _, err := app.TextOffsetAt("x", style, 0, WrapNone, 0, 0); return err }},
	}
	callsBeforeWrongThread := nativeCalls
	for _, tc := range wrongThread {
		ch := make(chan error, 1)
		go func(fn func() error) { ch <- fn() }(tc.call)
		if err := <-ch; err == nil {
			t.Fatalf("%s off-owner-thread should fail", tc.op)
		} else {
			requireErrorStatusOp(t, err, StatusWrongThread, tc.op)
		}
	}
	if nativeCalls != callsBeforeWrongThread {
		t.Fatalf("wrong-thread calls reached native code: %d -> %d", callsBeforeWrongThread, nativeCalls)
	}

	app.api = saved
	app.Close()
	closedAndNil := []struct {
		op   string
		call func() error
	}{
		{"App.MeasureText", func() error { _, err := app.MeasureText("x", style, 0, WrapNone); return err }},
		{"App.TextCaretAt", func() error { _, err := app.TextCaretAt("x", style, 0, WrapNone, 0); return err }},
		{"App.TextOffsetAt", func() error { _, err := app.TextOffsetAt("x", style, 0, WrapNone, 0, 0); return err }},
	}
	for _, tc := range closedAndNil {
		requireErrorStatusOp(t, tc.call(), StatusInvalidHandle, tc.op)
	}
	var nilApp *App
	requireErrorStatusOp(t, func() error {
		_, err := nilApp.MeasureText("x", style, 0, WrapNone)
		return err
	}(), StatusInvalidHandle, "App.MeasureText")
	requireErrorStatusOp(t, func() error {
		_, err := nilApp.TextCaretAt("x", style, 0, WrapNone, 0)
		return err
	}(), StatusInvalidHandle, "App.TextCaretAt")
	requireErrorStatusOp(t, func() error {
		_, err := nilApp.TextOffsetAt("x", style, 0, WrapNone, 0, 0)
		return err
	}(), StatusInvalidHandle, "App.TextOffsetAt")
}

func TestTextArgumentMarshaling(t *testing.T) {
	app := newHeadlessTestApp(t)
	saved := app.api
	spy := *saved

	var (
		measureCalls       int
		measureCtx         unsafe.Pointer
		measureText        string
		measurePtrNil      bool
		measureLength      uint32
		measureStyle       cabi.TextStyle
		measureMaxWidth    float32
		measureWrap        int32
		measureInitialSize uint32
		measureRaw         cabi.TextMetrics
		caretCalls         int
		caretCtx           unsafe.Pointer
		caretText          string
		caretLength        uint32
		caretStyle         cabi.TextStyle
		caretMaxWidth      float32
		caretWrap          int32
		caretByteOffset    int32
		caretInitialSize   uint32
		caretRaw           cabi.TextCaret
		offsetCalls        int
		offsetCtx          unsafe.Pointer
		offsetText         string
		offsetLength       uint32
		offsetStyle        cabi.TextStyle
		offsetMaxWidth     float32
		offsetWrap         int32
		offsetX            float32
		offsetY            float32
		offsetInitial      int32
		offsetRaw          int32
	)
	spy.TextMeasure = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, out *cabi.TextMetrics) int32 {
		measureCalls++
		measureCtx = ctx
		measurePtrNil = utf8 == nil
		measureLength = length
		if utf8 != nil && length != 0 {
			measureText = string(unsafe.Slice(utf8, int(length)))
		}
		measureStyle = *style
		measureMaxWidth = maxWidth
		measureWrap = wrap
		measureInitialSize = out.StructSize
		status := saved.TextMeasure(ctx, utf8, length, style, maxWidth, wrap, out)
		measureRaw = *out
		return status
	}
	spy.TextCaretAt = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, byteOffset int32, out *cabi.TextCaret) int32 {
		caretCalls++
		caretCtx = ctx
		caretLength = length
		if utf8 != nil && length != 0 {
			caretText = string(unsafe.Slice(utf8, int(length)))
		}
		caretStyle = *style
		caretMaxWidth = maxWidth
		caretWrap = wrap
		caretByteOffset = byteOffset
		caretInitialSize = out.StructSize
		status := saved.TextCaretAt(ctx, utf8, length, style, maxWidth, wrap, byteOffset, out)
		caretRaw = *out
		return status
	}
	spy.TextOffsetAt = func(ctx unsafe.Pointer, utf8 *byte, length uint32, style *cabi.TextStyle,
		maxWidth float32, wrap int32, x, y float32, out *int32) int32 {
		offsetCalls++
		offsetCtx = ctx
		offsetLength = length
		if utf8 != nil && length != 0 {
			offsetText = string(unsafe.Slice(utf8, int(length)))
		}
		offsetStyle = *style
		offsetMaxWidth = maxWidth
		offsetWrap = wrap
		offsetX = x
		offsetY = y
		offsetInitial = *out
		status := saved.TextOffsetAt(ctx, utf8, length, style, maxWidth, wrap, x, y, out)
		offsetRaw = *out
		return status
	}
	app.api = &spy
	defer func() { app.api = saved }()

	style := NewTextStyle().
		Font(Font(0)).
		Size(18.5).
		LineHeight(24).
		Color(RGBA(1, 2, 3, 4)).
		Align(TextAlignCenter).
		Wrap(false).
		LetterSpacing(0.5)
	const text = "A中B"

	metrics, err := app.MeasureText(text, style, 123.5, WrapWord)
	if err != nil {
		t.Fatalf("MeasureText: %v", err)
	}
	if measureCalls != 1 || measureCtx != app.ctx || measurePtrNil || measureText != text ||
		measureLength != uint32(len(text)) {
		t.Fatalf("TextMeasure args calls=%d ctxMatch=%v ptrNil=%v text=%q len=%d",
			measureCalls, measureCtx == app.ctx, measurePtrNil, measureText, measureLength)
	}
	if measureStyle.StructSize != cabi.SizeofTextStyle || measureStyle.Font != 0 ||
		measureStyle.Size != 18.5 || measureStyle.LineHeight != 24 ||
		measureStyle.Color != (cabi.Color{R: 1, G: 2, B: 3, A: 4}) ||
		measureStyle.Align != cabi.TextAlignCenter || measureStyle.Wrap != 0 ||
		measureStyle.LetterSpacing != 0.5 {
		t.Fatalf("TextMeasure style = %+v", measureStyle)
	}
	if measureMaxWidth != 123.5 || measureWrap != cabi.WrapWord {
		t.Fatalf("TextMeasure maxWidth/wrap = %v/%d", measureMaxWidth, measureWrap)
	}
	if measureInitialSize != cabi.SizeofTextMetrics || measureInitialSize != 36 {
		t.Fatalf("TextMeasure initial out.struct_size = %d, want 36", measureInitialSize)
	}
	if metrics != textMetricsFromC(measureRaw) {
		t.Fatalf("MeasureText result = %+v, want conversion of %+v", metrics, measureRaw)
	}

	caret, err := app.TextCaretAt(text, style, 123.5, WrapCharacter, 4)
	if err != nil {
		t.Fatalf("TextCaretAt: %v", err)
	}
	if caretCalls != 1 || caretCtx != app.ctx || caretText != text ||
		caretLength != uint32(len(text)) || caretMaxWidth != 123.5 ||
		caretWrap != cabi.WrapCharacter || caretByteOffset != 4 {
		t.Fatalf("TextCaretAt args calls=%d ctxMatch=%v text=%q len=%d width=%v wrap=%d offset=%d",
			caretCalls, caretCtx == app.ctx, caretText, caretLength, caretMaxWidth, caretWrap, caretByteOffset)
	}
	if caretStyle.StructSize != cabi.SizeofTextStyle || caretStyle.Size != 18.5 ||
		caretStyle.LineHeight != 24 || caretStyle.Wrap != 0 {
		t.Fatalf("TextCaretAt style = %+v", caretStyle)
	}
	if caretInitialSize != cabi.SizeofTextCaret || caretInitialSize != 24 {
		t.Fatalf("TextCaretAt initial out.struct_size = %d, want 24", caretInitialSize)
	}
	if caret != textCaretFromC(caretRaw) {
		t.Fatalf("TextCaretAt result = %+v, want conversion of %+v", caret, caretRaw)
	}

	offset, err := app.TextOffsetAt(text, style, 123.5, WrapNone, 12.25, 4.5)
	if err != nil {
		t.Fatalf("TextOffsetAt: %v", err)
	}
	if offsetCalls != 1 || offsetCtx != app.ctx || offsetText != text ||
		offsetLength != uint32(len(text)) || offsetMaxWidth != 123.5 ||
		offsetWrap != cabi.WrapNone || offsetX != 12.25 || offsetY != 4.5 {
		t.Fatalf("TextOffsetAt args calls=%d ctxMatch=%v text=%q len=%d width=%v wrap=%d xy=%v,%v",
			offsetCalls, offsetCtx == app.ctx, offsetText, offsetLength, offsetMaxWidth, offsetWrap, offsetX, offsetY)
	}
	if offsetStyle.StructSize != cabi.SizeofTextStyle || offsetStyle.Size != 18.5 ||
		offsetStyle.LineHeight != 24 || offsetStyle.Wrap != 0 {
		t.Fatalf("TextOffsetAt style = %+v", offsetStyle)
	}
	if offsetInitial != 0 {
		t.Fatalf("TextOffsetAt initial output = %d, want 0", offsetInitial)
	}
	if offset != offsetRaw {
		t.Fatalf("TextOffsetAt result = %d, want native output %d", offset, offsetRaw)
	}

	// Empty text passes an explicit zero length and a nil byte pointer.
	if _, err := app.MeasureText("", style, 0, WrapNone); err != nil {
		t.Fatalf("MeasureText empty: %v", err)
	}
	if measureCalls != 2 || measureLength != 0 || !measurePtrNil {
		t.Fatalf("empty TextMeasure args calls=%d len=%d ptrNil=%v, want len 0 nil pointer",
			measureCalls, measureLength, measurePtrNil)
	}
}

func TestTextNativeErrorMapping(t *testing.T) {
	app := newHeadlessTestApp(t)
	saved := app.api
	spy := *saved
	spy.TextMeasure = func(unsafe.Pointer, *byte, uint32, *cabi.TextStyle, float32, int32, *cabi.TextMetrics) int32 {
		return cabi.ErrIO
	}
	spy.TextCaretAt = func(_ unsafe.Pointer, _ *byte, _ uint32, _ *cabi.TextStyle,
		_ float32, _ int32, _ int32, out *cabi.TextCaret) int32 {
		*out = cabi.TextCaret{X: 99, Y: 99, Height: 99, LineIndex: 7, ByteOffset: 7}
		return cabi.ErrBusy
	}
	spy.TextOffsetAt = func(_ unsafe.Pointer, _ *byte, _ uint32, _ *cabi.TextStyle,
		_ float32, _ int32, _, _ float32, out *int32) int32 {
		*out = 42
		return cabi.ErrTimeout
	}
	app.api = &spy
	defer func() { app.api = saved }()

	style := NewTextStyle().Size(16)
	if metrics, err := app.MeasureText("x", style, 0, WrapNone); err == nil || metrics != (TextMetrics{}) {
		t.Fatalf("MeasureText native error = %+v, err=%v; want zero value + error", metrics, err)
	} else {
		requireErrorStatusOp(t, err, StatusIO, "App.MeasureText")
	}
	if caret, err := app.TextCaretAt("x", style, 0, WrapNone, 0); err == nil || caret != (TextCaret{}) {
		t.Fatalf("TextCaretAt native error = %+v, err=%v; want zero value + error", caret, err)
	} else {
		requireErrorStatusOp(t, err, StatusBusy, "App.TextCaretAt")
	}
	if offset, err := app.TextOffsetAt("x", style, 0, WrapNone, 0, 0); err == nil || offset != 0 {
		t.Fatalf("TextOffsetAt native error = %d, err=%v; want 0 + error", offset, err)
	} else {
		requireErrorStatusOp(t, err, StatusTimeout, "App.TextOffsetAt")
	}
}
