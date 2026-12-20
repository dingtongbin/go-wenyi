// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func animationNear(a, b float64) bool {
	return math.Abs(a-b) <= 1e-4
}

func animationPropFloat(t *testing.T, element *Element, prop Property) float64 {
	t.Helper()
	values, err := element.GetMany([]Property{prop})
	if err != nil {
		t.Fatalf("GetMany(0x%x): %v", uint32(prop), err)
	}
	if len(values) != 1 || values[0].Kind != KindFloat64 {
		t.Fatalf("GetMany(0x%x) = %+v, want one float64", uint32(prop), values)
	}
	return values[0].Float64
}

func animationPropColor(t *testing.T, element *Element, prop Property) Color {
	t.Helper()
	values, err := element.GetMany([]Property{prop})
	if err != nil {
		t.Fatalf("GetMany(0x%x): %v", uint32(prop), err)
	}
	if len(values) != 1 || values[0].Kind != KindColor {
		t.Fatalf("GetMany(0x%x) = %+v, want one color", uint32(prop), values)
	}
	return values[0].Color
}

func TestAnimationConstantsAndABILayout(t *testing.T) {
	if int32(EasingLinear) != 0 || int32(EasingEaseIn) != 1 || int32(EasingEaseOut) != 2 ||
		int32(EasingEaseInOut) != 3 || int32(EasingStep) != 4 {
		t.Fatalf("Easing constants = %d/%d/%d/%d/%d, want 0/1/2/3/4",
			EasingLinear, EasingEaseIn, EasingEaseOut, EasingEaseInOut, EasingStep)
	}
	if int32(AnimationStateIdle) != 0 || int32(AnimationStatePlaying) != 1 ||
		int32(AnimationStatePaused) != 2 || int32(AnimationStateCompleted) != 3 ||
		int32(AnimationStateStopped) != 4 {
		t.Fatalf("AnimationState constants = %d/%d/%d/%d/%d, want 0/1/2/3/4",
			AnimationStateIdle, AnimationStatePlaying, AnimationStatePaused,
			AnimationStateCompleted, AnimationStateStopped)
	}
	if int32(AnimationDirectionNormal) != 0 || int32(AnimationDirectionReverse) != 1 ||
		int32(AnimationDirectionAlternate) != 2 || int32(AnimationDirectionAlternateReverse) != 3 {
		t.Fatalf("AnimationDirection constants = %d/%d/%d/%d, want 0/1/2/3",
			AnimationDirectionNormal, AnimationDirectionReverse,
			AnimationDirectionAlternate, AnimationDirectionAlternateReverse)
	}
	if int32(AnimationFillNone) != 0 || int32(AnimationFillForwards) != 1 ||
		int32(AnimationFillBackwards) != 2 || int32(AnimationFillBoth) != 3 {
		t.Fatalf("AnimationFill constants = %d/%d/%d/%d, want 0/1/2/3",
			AnimationFillNone, AnimationFillForwards, AnimationFillBackwards, AnimationFillBoth)
	}

	if cabi.EasingLinear != 0 || cabi.EasingEaseIn != 1 || cabi.EasingEaseOut != 2 ||
		cabi.EasingEaseInOut != 3 || cabi.EasingStep != 4 {
		t.Fatal("cabi easing constants do not match WY_EASING_*")
	}
	if cabi.AnimationStateIdle != 0 || cabi.AnimationStatePlaying != 1 ||
		cabi.AnimationStatePaused != 2 || cabi.AnimationStateCompleted != 3 ||
		cabi.AnimationStateStopped != 4 {
		t.Fatal("cabi animation state constants do not match WY_ANIMATION_STATE_*")
	}
	if cabi.AnimationDirectionNormal != 0 || cabi.AnimationDirectionReverse != 1 ||
		cabi.AnimationDirectionAlternate != 2 || cabi.AnimationDirectionAlternateReverse != 3 {
		t.Fatal("cabi animation direction constants do not match WY_ANIMATION_DIRECTION_*")
	}
	if cabi.AnimationFillNone != 0 || cabi.AnimationFillForwards != 1 ||
		cabi.AnimationFillBackwards != 2 || cabi.AnimationFillBoth != 3 {
		t.Fatal("cabi animation fill constants do not match WY_ANIMATION_FILL_*")
	}

	if cabi.SizeofAnimationKey != 168 || cabi.SizeofAnimationDesc != 88 || cabi.SizeofAnimationInfo != 40 {
		t.Fatalf("animation record sizes = %d/%d/%d, want 168/88/40",
			cabi.SizeofAnimationKey, cabi.SizeofAnimationDesc, cabi.SizeofAnimationInfo)
	}
	if cabi.AnimationKeyMinSize != 168 || cabi.AnimationDescMinSize != 88 || cabi.AnimationInfoMinSize != 40 {
		t.Fatalf("animation min sizes = %d/%d/%d, want 168/88/40",
			cabi.AnimationKeyMinSize, cabi.AnimationDescMinSize, cabi.AnimationInfoMinSize)
	}
	if unsafe.Sizeof(cabi.AnimationKey{}) != 168 || unsafe.Sizeof(cabi.AnimationDesc{}) != 88 ||
		unsafe.Sizeof(cabi.AnimationInfo{}) != 40 {
		t.Fatal("animation record unsafe sizes do not match the public header")
	}
}

func animationTestDesc(target *Element) AnimationDesc {
	return AnimationDesc{
		Target: target,
		Keys: []AnimationKey{
			{Prop: PropOpacity, Easing: EasingLinear, Time: 0, Value: FloatValue(1)},
			{Prop: PropOpacity, Easing: EasingLinear, Time: 1, Value: FloatValue(0.25)},
		},
		DurationMS:     100,
		FillMode:       AnimationFillForwards,
		Direction:      AnimationDirectionNormal,
		IterationCount: 1,
	}
}

func TestAnimationLifecyclePlayPauseStopSeekInfoClose(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "animated", NewStyle().Width(120).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}

	anim, err := app.NewAnimation(animationTestDesc(text))
	if err != nil {
		t.Fatalf("NewAnimation: %v", err)
	}
	if anim == nil || anim.Handle() == 0 || !anim.Valid() {
		t.Fatalf("new animation = %+v, want live handle", anim)
	}
	info, err := anim.Info()
	if err != nil {
		t.Fatalf("Info idle: %v", err)
	}
	if info.State != AnimationStateIdle || info.CurrentTimeMS != 0 || info.DurationMS != 100 ||
		info.Iteration != 0 || info.Flags != 0 {
		t.Fatalf("idle Info = %+v", info)
	}

	if err := anim.Play(); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePlaying {
		t.Fatalf("playing Info = %+v err=%v", info, err)
	}
	if err := anim.Pause(); err != nil {
		t.Fatalf("Pause: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePaused {
		t.Fatalf("paused Info = %+v err=%v", info, err)
	}
	if err := anim.Pause(); err != nil {
		t.Fatalf("second Pause: %v", err)
	}

	// Paused animations do not advance on frame steps.
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("App.Frame while paused: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.CurrentTimeMS != 0 || info.State != AnimationStatePaused {
		t.Fatalf("paused frame Info = %+v err=%v", info, err)
	}

	// Seek applies exact timeline values and keeps a non-playing animation
	// paused; seeking past the end clamps to the duration.
	if err := anim.Seek(25); err != nil {
		t.Fatalf("Seek(25): %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePaused ||
		info.CurrentTimeMS != 25 || info.DurationMS != 100 {
		t.Fatalf("Seek(25) Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.8125) {
		t.Fatalf("opacity at 25ms = %v, want 0.8125", got)
	}
	if err := anim.Seek(5000); err != nil {
		t.Fatalf("Seek(5000): %v", err)
	}
	if info, err = anim.Info(); err != nil || info.CurrentTimeMS != 100 || info.State != AnimationStatePaused {
		t.Fatalf("Seek(5000) Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.25) {
		t.Fatalf("opacity at clamped end = %v, want 0.25", got)
	}

	if err := anim.Stop(); err != nil {
		t.Fatalf("Stop: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStateStopped ||
		info.CurrentTimeMS != 0 || info.Iteration != 0 {
		t.Fatalf("stopped Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 1.0) {
		t.Fatalf("opacity after Stop = %v, want 1.0", got)
	}
	if err := anim.Stop(); err != nil {
		t.Fatalf("second Stop: %v", err)
	}

	// Seek while playing keeps the playing state and applies the new time.
	if err := anim.Play(); err != nil {
		t.Fatalf("Play restart: %v", err)
	}
	if err := anim.Seek(50); err != nil {
		t.Fatalf("Seek(50) while playing: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePlaying || info.CurrentTimeMS != 50 {
		t.Fatalf("playing Seek Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.625) {
		t.Fatalf("opacity at 50ms = %v, want 0.625", got)
	}
	if err := anim.Pause(); err != nil {
		t.Fatalf("Pause before close: %v", err)
	}

	handle := anim.Handle()
	if handle == 0 {
		t.Fatal("Handle = 0 before close")
	}
	if err := anim.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := anim.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if anim.Valid() || anim.Handle() != 0 {
		t.Fatalf("closed animation = valid %v handle %d", anim.Valid(), anim.Handle())
	}
	requireErrorStatusOp(t, anim.Play(), StatusInvalidHandle, "Animation.Play")
	requireErrorStatusOp(t, anim.Pause(), StatusInvalidHandle, "Animation.Pause")
	requireErrorStatusOp(t, anim.Stop(), StatusInvalidHandle, "Animation.Stop")
	requireErrorStatusOp(t, anim.Seek(1), StatusInvalidHandle, "Animation.Seek")
	if info, err := anim.Info(); err == nil {
		t.Fatalf("closed Info succeeded: %+v", info)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Animation.Info")
	}

	var nilAnim *Animation
	if err := nilAnim.Close(); err != nil {
		t.Fatalf("nil Close: %v", err)
	}
	if nilAnim.Valid() || nilAnim.Handle() != 0 {
		t.Fatalf("nil animation = valid %v handle %d", nilAnim.Valid(), nilAnim.Handle())
	}
	requireErrorStatusOp(t, nilAnim.Play(), StatusInvalidHandle, "Animation.Play")
	requireErrorStatusOp(t, nilAnim.Pause(), StatusInvalidHandle, "Animation.Pause")
	requireErrorStatusOp(t, nilAnim.Stop(), StatusInvalidHandle, "Animation.Stop")
	requireErrorStatusOp(t, nilAnim.Seek(1), StatusInvalidHandle, "Animation.Seek")
	if info, err := nilAnim.Info(); err == nil {
		t.Fatalf("nil Info succeeded: %+v", info)
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Animation.Info")
	}
}

func TestAnimationFrameAdvanceCompletionAndRestart(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "fade", NewStyle().Width(120).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}

	var completed []uint64
	sub, err := text.OnAnimationCompleted(func(animation uint64) {
		completed = append(completed, animation)
	})
	if err != nil {
		t.Fatalf("OnAnimationCompleted: %v", err)
	}
	defer sub.Close()
	if _, err := text.OnAnimationCompleted(nil); err == nil {
		t.Fatal("OnAnimationCompleted(nil) expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnAnimationCompleted")
	}
	var rawEvents []Event
	rawSub, err := text.Subscribe(EventClassMask(EventClassLifecycle), EventAnimationCompleted, func(ev Event) {
		rawEvents = append(rawEvents, ev)
	})
	if err != nil {
		t.Fatalf("Subscribe animation completed: %v", err)
	}
	defer rawSub.Close()

	anim, err := app.NewAnimation(animationTestDesc(text))
	if err != nil {
		t.Fatalf("NewAnimation: %v", err)
	}
	defer anim.Close()
	handle := anim.Handle()

	if err := anim.Play(); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("Frame(0.04): %v", err)
	}
	info, err := anim.Info()
	if err != nil {
		t.Fatalf("Info at 40ms: %v", err)
	}
	if info.State != AnimationStatePlaying || info.CurrentTimeMS != 40 || info.DurationMS != 100 ||
		info.Iteration != 0 {
		t.Fatalf("Info at 40ms = %+v", info)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.7) {
		t.Fatalf("opacity at 40ms = %v, want 0.7", got)
	}
	if len(completed) != 0 || len(rawEvents) != 0 {
		t.Fatalf("completion fired early: completed=%v events=%d", completed, len(rawEvents))
	}

	if err := app.Frame(0.20); err != nil {
		t.Fatalf("Frame(0.20): %v", err)
	}
	info, err = anim.Info()
	if err != nil {
		t.Fatalf("Info completed: %v", err)
	}
	if info.State != AnimationStateCompleted || info.CurrentTimeMS != 100 || info.Iteration != 0 {
		t.Fatalf("completed Info = %+v", info)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.25) {
		t.Fatalf("opacity at completion = %v, want 0.25", got)
	}
	if len(completed) != 1 || completed[0] != handle {
		t.Fatalf("completed handles = %v, want [%d]", completed, handle)
	}
	if len(rawEvents) != 1 {
		t.Fatalf("raw completion events = %d, want 1", len(rawEvents))
	}
	event := rawEvents[0]
	if event.ID != EventAnimationCompleted || event.Class != EventClassLifecycle ||
		event.Target != text.Handle() || event.CurrentTarget != text.Handle() ||
		event.PayloadKind != cabi.ValueU64 || uint64(event.Int64) != handle {
		t.Fatalf("completion event = %+v, want animation handle %d", event, handle)
	}

	// Further frames do not re-deliver completion.
	if err := app.Frame(0.20); err != nil {
		t.Fatalf("Frame after completion: %v", err)
	}
	if len(completed) != 1 || len(rawEvents) != 1 {
		t.Fatalf("completion redelivered: completed=%v raw=%d", completed, len(rawEvents))
	}

	// Playing a completed animation restarts it from the beginning.
	if err := anim.Play(); err != nil {
		t.Fatalf("restart Play: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePlaying ||
		info.CurrentTimeMS != 0 || info.Iteration != 0 {
		t.Fatalf("restart Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 1.0) {
		t.Fatalf("opacity after restart Play = %v, want 1.0", got)
	}
	if err := app.Frame(0.02); err != nil {
		t.Fatalf("Frame(0.02) after restart: %v", err)
	}
	if info, err = anim.Info(); err != nil || info.State != AnimationStatePlaying ||
		info.CurrentTimeMS != 20 {
		t.Fatalf("restarted Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.85) {
		t.Fatalf("opacity at 20ms after restart = %v, want 0.85", got)
	}
}

func TestHeadlessWindowRunAdvancesAnimation(t *testing.T) {
	app := newHeadlessTestApp(t)
	saved := app.api
	spy := *saved
	frameCalls := 0
	spy.ContextFrame = func(ctx unsafe.Pointer, dt float64) int32 {
		frameCalls++
		return saved.ContextFrame(ctx, 0.05)
	}
	app.api = &spy
	defer func() { app.api = saved }()

	window, err := app.NewWindow(WindowOptions{Title: "run-animation", Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	defer window.Close()
	text := NewText(window.Root(), "run", NewStyle().Width(120).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	anim, err := app.NewAnimation(animationTestDesc(text))
	if err != nil {
		t.Fatalf("NewAnimation: %v", err)
	}
	defer anim.Close()
	if err := anim.Play(); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if err := window.Run(RunOptions{MaxFrames: 1}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if frameCalls != 1 {
		t.Fatalf("ContextFrame calls = %d, want 1", frameCalls)
	}
	info, err := anim.Info()
	if err != nil {
		t.Fatalf("Info after Run: %v", err)
	}
	if info.State != AnimationStatePlaying || info.CurrentTimeMS != 50 {
		t.Fatalf("Info after Run = %+v, want playing at 50ms", info)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.625) {
		t.Fatalf("opacity after Run = %v, want 0.625", got)
	}
}

func TestAnimationTimelineDelayDirectionEasingColor(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "timeline", NewStyle().Width(120).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}

	// Delay with backward fill holds the first key until the delay elapses.
	delayed, err := app.NewAnimation(AnimationDesc{
		Target: text,
		Keys: []AnimationKey{
			{Prop: PropOpacity, Time: 0, Value: FloatValue(1)},
			{Prop: PropOpacity, Time: 1, Value: FloatValue(0)},
		},
		DurationMS:     100,
		DelayMS:        50,
		IterationCount: 1,
		FillMode:       AnimationFillBoth,
	})
	if err != nil {
		t.Fatalf("NewAnimation delayed: %v", err)
	}
	if err := delayed.Play(); err != nil {
		t.Fatalf("delayed Play: %v", err)
	}
	if err := app.Frame(0.02); err != nil {
		t.Fatalf("delayed Frame 1: %v", err)
	}
	if info, err := delayed.Info(); err != nil || info.State != AnimationStatePlaying || info.CurrentTimeMS != 0 {
		t.Fatalf("delayed pre-start Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 1.0) {
		t.Fatalf("delayed pre-start opacity = %v, want 1.0", got)
	}
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("delayed Frame 2: %v", err)
	}
	if info, err := delayed.Info(); err != nil || info.State != AnimationStatePlaying || info.CurrentTimeMS != 20 {
		t.Fatalf("delayed active Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.8) {
		t.Fatalf("delayed active opacity = %v, want 0.8", got)
	}
	if err := app.Frame(0.10); err != nil {
		t.Fatalf("delayed Frame 3: %v", err)
	}
	if info, err := delayed.Info(); err != nil || info.State != AnimationStateCompleted || info.CurrentTimeMS != 100 {
		t.Fatalf("delayed completed Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.0) {
		t.Fatalf("delayed completed opacity = %v, want 0.0", got)
	}
	if err := delayed.Close(); err != nil {
		t.Fatalf("delayed Close: %v", err)
	}

	// Two alternating iterations reverse the second iteration and end on the
	// first key's value while reporting iteration 1.
	alternate, err := app.NewAnimation(AnimationDesc{
		Target: text,
		Keys: []AnimationKey{
			{Prop: PropOpacity, Time: 0, Value: FloatValue(1)},
			{Prop: PropOpacity, Time: 1, Value: FloatValue(0)},
		},
		DurationMS:     100,
		IterationCount: 2,
		Direction:      AnimationDirectionAlternate,
		FillMode:       AnimationFillForwards,
	})
	if err != nil {
		t.Fatalf("NewAnimation alternate: %v", err)
	}
	if err := alternate.Play(); err != nil {
		t.Fatalf("alternate Play: %v", err)
	}
	if err := app.Frame(0.15); err != nil {
		t.Fatalf("alternate Frame 1: %v", err)
	}
	if info, err := alternate.Info(); err != nil || info.State != AnimationStatePlaying || info.Iteration != 1 {
		t.Fatalf("alternate mid Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.5) {
		t.Fatalf("alternate mid opacity = %v, want 0.5", got)
	}
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("alternate Frame 2: %v", err)
	}
	if info, err := alternate.Info(); err != nil || info.State != AnimationStateCompleted ||
		info.CurrentTimeMS != 100 || info.Iteration != 1 {
		t.Fatalf("alternate completed Info = %+v err=%v", info, err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 1.0) {
		t.Fatalf("alternate completed opacity = %v, want 1.0", got)
	}
	if err := alternate.Close(); err != nil {
		t.Fatalf("alternate Close: %v", err)
	}

	// Easing on a key applies to the segment ending at that key.
	eased, err := app.NewAnimation(AnimationDesc{
		Target: text,
		Keys: []AnimationKey{
			{Prop: PropOpacity, Easing: EasingLinear, Time: 0, Value: FloatValue(0)},
			{Prop: PropOpacity, Easing: EasingEaseIn, Time: 1, Value: FloatValue(1)},
		},
		DurationMS: 100,
		FillMode:   AnimationFillForwards,
	})
	if err != nil {
		t.Fatalf("NewAnimation eased: %v", err)
	}
	if err := eased.Play(); err != nil {
		t.Fatalf("eased Play: %v", err)
	}
	if err := app.Frame(0.05); err != nil {
		t.Fatalf("eased Frame: %v", err)
	}
	if got := animationPropFloat(t, text, PropOpacity); !animationNear(got, 0.25) {
		t.Fatalf("eased opacity at half = %v, want 0.25", got)
	}
	if err := eased.Stop(); err != nil {
		t.Fatalf("eased Stop: %v", err)
	}
	if err := eased.Close(); err != nil {
		t.Fatalf("eased Close: %v", err)
	}

	// Color keyframes interpolate rgba channels through Seek.
	colorAnim, err := app.NewAnimation(AnimationDesc{
		Target: text,
		Keys: []AnimationKey{
			{Prop: PropTextColor, Easing: EasingLinear, Time: 0, Value: ColorValue(RGBA(0, 0, 0, 255))},
			{Prop: PropTextColor, Easing: EasingLinear, Time: 1, Value: ColorValue(RGBA(200, 100, 50, 255))},
		},
		DurationMS: 100,
		FillMode:   AnimationFillForwards,
	})
	if err != nil {
		t.Fatalf("NewAnimation color: %v", err)
	}
	if err := colorAnim.Seek(50); err != nil {
		t.Fatalf("color Seek(50): %v", err)
	}
	if got := animationPropColor(t, text, PropTextColor); got != RGBA(100, 50, 25, 255) {
		t.Fatalf("color at 50ms = %+v, want rgba(100,50,25,255)", got)
	}
	if err := colorAnim.Close(); err != nil {
		t.Fatalf("color Close: %v", err)
	}
}

func TestAnimationValidationHandleAndThreadErrors(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	text := NewText(root, "target", NewStyle().Width(80).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	row := NewRow(root, NewStyle().Width(80).Height(24))
	if row.Err() != nil {
		t.Fatalf("NewRow: %v", row.Err())
	}

	saved := app.api
	spy := *saved
	createCalls := 0
	frameCalls := 0
	spy.AnimationCreate = func(ctx unsafe.Pointer, desc *cabi.AnimationDesc, out *uint64) int32 {
		createCalls++
		return saved.AnimationCreate(ctx, desc, out)
	}
	spy.ContextFrame = func(ctx unsafe.Pointer, dt float64) int32 {
		frameCalls++
		return saved.ContextFrame(ctx, dt)
	}
	app.api = &spy
	defer func() { app.api = saved }()

	base := animationTestDesc(text)
	badTargetDesc := func(target *Element) AnimationDesc {
		desc := base
		desc.Target = target
		return desc
	}
	if _, err := app.NewAnimation(badTargetDesc(nil)); err == nil {
		t.Fatal("nil target expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewAnimation")
	}
	dead := NewText(root, "dead", NewStyle().Width(80).Height(24), TextStyle{})
	deadInDesc := badTargetDesc(dead)
	if err := dead.Destroy(); err != nil {
		t.Fatalf("Destroy dead target: %v", err)
	}
	if _, err := app.NewAnimation(deadInDesc); err == nil {
		t.Fatal("destroyed target expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewAnimation")
	}
	otherApp := newHeadlessTestApp(t)
	otherWindow := newHeadlessTestWindow(t, otherApp)
	otherText := NewText(otherWindow.Root(), "other", NewStyle().Width(80).Height(24), TextStyle{})
	if otherText.Err() != nil {
		t.Fatalf("NewText other app: %v", otherText.Err())
	}
	if _, err := app.NewAnimation(badTargetDesc(otherText)); err == nil {
		t.Fatal("foreign target expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewAnimation")
	}

	badDescriptors := []struct {
		name   string
		mutate func(*AnimationDesc)
	}{
		{"empty keys", func(d *AnimationDesc) { d.Keys = nil }},
		{"zero duration", func(d *AnimationDesc) { d.DurationMS = 0 }},
		{"invalid direction high", func(d *AnimationDesc) { d.Direction = AnimationDirection(4) }},
		{"invalid direction low", func(d *AnimationDesc) { d.Direction = AnimationDirection(-1) }},
		{"invalid fill high", func(d *AnimationDesc) { d.FillMode = AnimationFill(4) }},
		{"invalid fill low", func(d *AnimationDesc) { d.FillMode = AnimationFill(-1) }},
		{"NaN key time", func(d *AnimationDesc) { d.Keys[0].Time = math.NaN() }},
		{"Inf key time", func(d *AnimationDesc) { d.Keys[1].Time = math.Inf(1) }},
		{"negative key time", func(d *AnimationDesc) { d.Keys[0].Time = -0.1 }},
		{"key time above one", func(d *AnimationDesc) { d.Keys[1].Time = 1.1 }},
		{"invalid easing high", func(d *AnimationDesc) { d.Keys[0].Easing = Easing(5) }},
		{"invalid easing low", func(d *AnimationDesc) { d.Keys[0].Easing = Easing(-1) }},
		{"oversized keys", func(d *AnimationDesc) {
			d.Keys = make([]AnimationKey, 4097)
			for i := range d.Keys {
				d.Keys[i] = AnimationKey{Prop: PropOpacity, Time: 0, Value: FloatValue(1)}
			}
		}},
	}
	for _, tc := range badDescriptors {
		desc := base
		desc.Keys = append([]AnimationKey(nil), base.Keys...)
		tc.mutate(&desc)
		if _, err := app.NewAnimation(desc); err == nil {
			t.Fatalf("%s: expected error", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewAnimation")
		}
	}
	if createCalls != 0 {
		t.Fatalf("rejected animation descriptors reached native create %d times", createCalls)
	}

	// Native descriptor validation preserves the native statuses. A raw
	// Canvas scene node is a valid handle but not a public component target.
	canvas, err := NewCanvas(root, NewStyle().Width(40).Height(24))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	canvasElem, err := window.Wrap(canvas.Handle())
	if err != nil {
		t.Fatalf("Window.Wrap canvas: %v", err)
	}
	rawTargetDesc := animationTestDesc(canvasElem)
	if _, err := app.NewAnimation(rawTargetDesc); err == nil {
		t.Fatal("raw Canvas target expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewAnimation")
	}
	badValue := animationTestDesc(text)
	badValue.Keys[1].Value = StringValue("bad")
	if _, err := app.NewAnimation(badValue); err == nil {
		t.Fatal("mismatched value kind expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewAnimation")
	}
	readOnlyKeys := animationTestDesc(row)
	readOnlyKeys.Keys = []AnimationKey{
		{Prop: PropGap, Time: 0, Value: FloatValue(0)},
		{Prop: PropGap, Time: 1, Value: FloatValue(10)},
	}
	if _, err := app.NewAnimation(readOnlyKeys); err == nil {
		t.Fatal("non-animatable property expected error")
	} else {
		requireErrorStatusOp(t, err, StatusReadOnly, "App.NewAnimation")
	}
	notFoundKeys := animationTestDesc(row)
	notFoundKeys.Keys = []AnimationKey{
		{Prop: PropLabel, Time: 0, Value: FloatValue(0)},
	}
	if _, err := app.NewAnimation(notFoundKeys); err == nil {
		t.Fatal("unknown property expected error")
	} else {
		requireErrorStatusOp(t, err, StatusNotFound, "App.NewAnimation")
	}
	if createCalls != 4 {
		t.Fatalf("native animation create calls = %d, want 4", createCalls)
	}

	// Wrong-thread calls fail before native code.
	errCh := make(chan error, 1)
	go func() {
		_, err := app.NewAnimation(base)
		errCh <- err
	}()
	requireErrorStatusOp(t, <-errCh, StatusWrongThread, "App.NewAnimation")
	if createCalls != 4 {
		t.Fatalf("wrong-thread create reached native code: %d", createCalls)
	}

	anim, err := app.NewAnimation(animationTestDesc(row))
	if err != nil {
		t.Fatalf("NewAnimation row: %v", err)
	}
	if createCalls != 5 {
		t.Fatalf("valid native create calls = %d, want 5", createCalls)
	}
	handle := anim.Handle()
	if handle == 0 {
		t.Fatal("valid animation handle = 0")
	}
	wrongThreadCalls := []struct {
		op   string
		call func() error
	}{
		{"Animation.Play", anim.Play},
		{"Animation.Pause", anim.Pause},
		{"Animation.Stop", anim.Stop},
		{"Animation.Seek", func() error { return anim.Seek(10) }},
		{"Animation.Info", func() error { _, err := anim.Info(); return err }},
		{"Animation.Close", anim.Close},
	}
	for _, tc := range wrongThreadCalls {
		ch := make(chan error, 1)
		go func(fn func() error) { ch <- fn() }(tc.call)
		requireErrorStatusOp(t, <-ch, StatusWrongThread, tc.op)
	}
	if !anim.Valid() || anim.Handle() != handle {
		t.Fatalf("wrong-thread Close disturbed animation: valid=%v handle=%d", anim.Valid(), anim.Handle())
	}

	// App.Frame argument validation and wrong-thread behavior.
	beforeFrames := frameCalls
	for _, dt := range []float64{math.NaN(), math.Inf(1), math.Inf(-1), -0.1} {
		err := app.Frame(dt)
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.Frame")
	}
	ch := make(chan error, 1)
	go func() { ch <- app.Frame(0.1) }()
	requireErrorStatusOp(t, <-ch, StatusWrongThread, "App.Frame")
	if frameCalls != beforeFrames {
		t.Fatalf("rejected App.Frame reached native code: %d -> %d", beforeFrames, frameCalls)
	}

	// Destroying the target invalidates the native animation; wrapper calls
	// report the native invalid-handle status and Close clears the wrapper.
	if err := row.Destroy(); err != nil {
		t.Fatalf("Destroy row target: %v", err)
	}
	requireErrorStatusOp(t, anim.Play(), StatusInvalidHandle, "Animation.Play")
	requireErrorStatusOp(t, anim.Pause(), StatusInvalidHandle, "Animation.Pause")
	requireErrorStatusOp(t, anim.Stop(), StatusInvalidHandle, "Animation.Stop")
	requireErrorStatusOp(t, anim.Seek(5), StatusInvalidHandle, "Animation.Seek")
	if _, err := anim.Info(); err == nil {
		t.Fatal("stale Info expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Animation.Info")
	}
	if err := anim.Close(); err != nil {
		t.Fatalf("Close stale animation: %v", err)
	}
	if anim.Valid() || anim.Handle() != 0 {
		t.Fatalf("stale Close left wrapper live: valid=%v handle=%d", anim.Valid(), anim.Handle())
	}

	// App.Close invalidates live animations and App.Frame/NewAnimation.
	live, err := app.NewAnimation(animationTestDesc(text))
	if err != nil {
		t.Fatalf("NewAnimation before close: %v", err)
	}
	app.Close()
	requireErrorStatusOp(t, live.Play(), StatusInvalidHandle, "Animation.Play")
	requireErrorStatusOp(t, live.Pause(), StatusInvalidHandle, "Animation.Pause")
	requireErrorStatusOp(t, live.Stop(), StatusInvalidHandle, "Animation.Stop")
	requireErrorStatusOp(t, live.Seek(1), StatusInvalidHandle, "Animation.Seek")
	if _, err := live.Info(); err == nil {
		t.Fatal("Info after App.Close expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Animation.Info")
	}
	if err := live.Close(); err != nil {
		t.Fatalf("Close after App.Close: %v", err)
	}
	if live.Valid() || live.Handle() != 0 {
		t.Fatalf("Close after App.Close left wrapper live: valid=%v handle=%d", live.Valid(), live.Handle())
	}
	requireErrorStatusOp(t, app.Frame(0.1), StatusInvalidHandle, "App.Frame")
	if _, err := app.NewAnimation(animationTestDesc(text)); err == nil {
		t.Fatal("NewAnimation after App.Close expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewAnimation")
	}
	var nilApp *App
	requireErrorStatusOp(t, nilApp.Frame(0.1), StatusInvalidHandle, "App.Frame")
}

func TestAnimationCompletionCallbackReentrancy(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	text := NewText(window.Root(), "reentrant", NewStyle().Width(120).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}

	var (
		anim          *Animation
		reentrantErr  error
		callbackCalls int
	)
	sub, err := text.OnAnimationCompleted(func(animation uint64) {
		callbackCalls++
		if animation != anim.Handle() {
			t.Errorf("callback animation = %d, want %d", animation, anim.Handle())
		}
		reentrantErr = anim.Close()
	})
	if err != nil {
		t.Fatalf("OnAnimationCompleted: %v", err)
	}
	defer sub.Close()
	anim, err = app.NewAnimation(animationTestDesc(text))
	if err != nil {
		t.Fatalf("NewAnimation: %v", err)
	}
	if err := anim.Play(); err != nil {
		t.Fatalf("Play: %v", err)
	}
	if err := app.Frame(0.20); err != nil {
		t.Fatalf("Frame completion: %v", err)
	}
	if callbackCalls != 1 {
		t.Fatalf("callback calls = %d, want 1", callbackCalls)
	}
	requireErrorStatusOp(t, reentrantErr, StatusReentrant, "Animation.Close")
	if !anim.Valid() || anim.Handle() == 0 {
		t.Fatalf("reentrant Close disturbed animation: valid=%v handle=%d", anim.Valid(), anim.Handle())
	}
	if err := anim.Close(); err != nil {
		t.Fatalf("Close after callback: %v", err)
	}
	if anim.Valid() || anim.Handle() != 0 {
		t.Fatalf("Close after callback left wrapper live: valid=%v handle=%d", anim.Valid(), anim.Handle())
	}
}
