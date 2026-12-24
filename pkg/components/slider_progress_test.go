// SPDX-License-Identifier: Apache-2.0

package components

import (
	"errors"
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSliderRecipeStatesAndValidation(t *testing.T) {
	_, window, root := newTestWindow(t)

	baseStyle := wenyi.NewStyle().
		Width(240).
		Height(32).
		PaddingHV(2, 2).
		Radius(4).
		Background(wenyi.RGB(250, 250, 250))
	textStyle := wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(25, 25, 25))
	recipe := SliderRecipe{
		Recipe: Recipe{
			Base: baseStyle,
			Text: textStyle,
			States: StateStyles{
				Hover:    baseStyle.Background(wenyi.RGB(240, 240, 240)),
				Focus:    baseStyle.Background(wenyi.RGB(230, 240, 255)),
				Disabled: baseStyle.Opacity(0.4),
			},
		},
		TrackColor:       wenyi.RGB(50, 60, 70),
		TrackActiveColor: wenyi.RGB(10, 120, 220),
		ThumbColor:       wenyi.RGB(245, 245, 245),
		ControlSize:      wenyi.ControlSizeMedium,
		TrackSize:        6,
		ThumbSize:        16,
	}
	slider, err := NewSlider(root, SliderOptions{
		Value:  25,
		Min:    0,
		Max:    100,
		Step:   5,
		Recipe: &recipe,
		BaseOptions: BaseOptions{
			DebugName: "volume-slider",
			A11y: A11yOptions{
				Name:        "Volume",
				Description: "Output volume",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewSlider: %v", err)
	}
	requireAlive(t, slider, testTypeRange, root, "NewSlider")
	if slider.FloatValue() != 25 || slider.Minimum() != 0 || slider.Maximum() != 100 ||
		slider.Step() != 5 || slider.Vertical() || !slider.Enabled() ||
		slider.DebugName() != "volume-slider" {
		t.Fatalf("slider state = value:%v min:%v max:%v step:%v vertical:%v enabled:%v debug:%q",
			slider.FloatValue(), slider.Minimum(), slider.Maximum(), slider.Step(),
			slider.Vertical(), slider.Enabled(), slider.DebugName())
	}
	if slider.Style() != recipe.Base || slider.TextStyle() != recipe.Text {
		t.Fatal("NewSlider did not retain explicit base/text recipe styles")
	}
	if slider.TrackColor() != recipe.TrackColor ||
		slider.TrackActiveColor() != recipe.TrackActiveColor ||
		slider.ThumbColor() != recipe.ThumbColor ||
		slider.ControlSize() != wenyi.ControlSizeMedium ||
		slider.TrackSize() != recipe.TrackSize ||
		slider.ThumbSize() != recipe.ThumbSize {
		t.Fatalf("slider style props = track:%v active:%v thumb:%v size:%d/%v/%v",
			slider.TrackColor(), slider.TrackActiveColor(), slider.ThumbColor(),
			slider.ControlSize(), slider.TrackSize(), slider.ThumbSize())
	}
	for _, state := range []wenyi.State{
		wenyi.StateHover, wenyi.StateFocus, wenyi.StateDisabled,
	} {
		requireStateStyleInstalled(t, slider, state, true)
	}
	for _, state := range []wenyi.State{
		wenyi.StatePressed, wenyi.StateSelected, wenyi.StateError,
	} {
		requireStateStyleInstalled(t, slider, state, false)
	}
	a11y, err := slider.A11y()
	if err != nil {
		t.Fatalf("slider A11y: %v", err)
	}
	if a11y.Role != wenyi.A11yRoleSlider || a11y.Name != "Volume" ||
		a11y.Description != "Output volume" || !a11y.HasFlag(wenyi.A11yFlagFocusable) {
		t.Fatalf("slider a11y = %+v", a11y)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit slider: %v", err)
	}
	computed, err := slider.ComputedStyle()
	if err != nil {
		t.Fatalf("slider ComputedStyle: %v", err)
	}
	if computed.Width.Value != 240 || computed.Height.Value != 32 ||
		computed.Background != wenyi.RGB(250, 250, 250) {
		t.Fatalf("slider computed style = %+v", computed)
	}

	// Value outside bounds is clamped by native core on construction.
	clampedHigh, err := NewSlider(root, SliderOptions{Value: 150, Min: 0, Max: 10, Step: 1})
	if err != nil {
		t.Fatalf("clamped high NewSlider: %v", err)
	}
	if clampedHigh.FloatValue() != 10 {
		t.Fatalf("high clamped slider value = %v, want 10", clampedHigh.FloatValue())
	}
	clampedLow, err := NewSlider(root, SliderOptions{Value: -5, Min: 0, Max: 10, Step: 1})
	if err != nil {
		t.Fatalf("clamped low NewSlider: %v", err)
	}
	if clampedLow.FloatValue() != 0 {
		t.Fatalf("low clamped slider value = %v, want 0", clampedLow.FloatValue())
	}

	// Disabled slider uses explicit disabled state.
	disabled, err := NewSlider(root, SliderOptions{
		Value:    5,
		Min:      0,
		Max:      10,
		Step:     1,
		Disabled: true,
		Recipe:   &recipe,
	})
	if err != nil {
		t.Fatalf("disabled NewSlider: %v", err)
	}
	if disabled.Enabled() {
		t.Fatal("disabled slider is enabled")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled slider: %v", err)
	}
	state, err := disabled.StyleState()
	if err != nil || state != wenyi.StateDisabled {
		t.Fatalf("disabled slider StyleState = %v err=%v", state, err)
	}
	disabledComputed, err := disabled.ComputedStyle()
	if err != nil {
		t.Fatalf("disabled slider ComputedStyle: %v", err)
	}
	requireNear(t, disabledComputed.Opacity, 0.4, "disabled slider opacity")

	// Native Range has no vertical orientation property; reject instead of faking it.
	beforeVertical := rootChildCount(t, root)
	vertical, err := NewSlider(root, SliderOptions{
		Value:    0.5,
		Min:      0,
		Max:      1,
		Step:     0.1,
		Vertical: true,
	})
	if vertical != nil {
		t.Fatal("vertical NewSlider returned element instead of error")
	}
	requireStatus(t, err, wenyi.StatusUnsupported)
	if after := rootChildCount(t, root); after != beforeVertical {
		t.Fatalf("vertical slider leaked nodes: %d -> %d", beforeVertical, after)
	}
}

func TestSliderControlledBindingAndCleanup(t *testing.T) {
	_, _, root := newTestWindow(t)

	state := 10.0
	reads, writes := 0, 0
	var writeErr error
	var routed []error
	sentinel := errors.New("slider write failed")
	binding := Binding[float64]{
		Read: func() (float64, error) {
			reads++
			return state, nil
		},
		Write: func(v float64) error {
			writes++
			if writeErr != nil {
				return writeErr
			}
			state = v
			return nil
		},
	}
	slider, err := NewSlider(root, SliderOptions{
		Value:      99,
		Min:        0,
		Max:        100,
		Step:       5,
		Controlled: &binding,
		OnError:    func(err error) { routed = append(routed, err) },
	})
	if err != nil {
		t.Fatalf("controlled NewSlider: %v", err)
	}
	if reads != 1 || writes != 0 || slider.FloatValue() != 10 {
		t.Fatalf("controlled slider initial = reads:%d writes:%d value:%v",
			reads, writes, slider.FloatValue())
	}
	if err := slider.SetValue(35.0); err != nil {
		t.Fatalf("controlled slider SetValue: %v", err)
	}
	if err := slider.Increment(); err != nil {
		t.Fatalf("controlled slider Increment: %v", err)
	}
	if reads != 1 || writes != 2 || state != 40 || slider.FloatValue() != 40 {
		t.Fatalf("controlled slider writes = reads:%d writes:%d state:%v value:%v",
			reads, writes, state, slider.FloatValue())
	}
	writeErr = sentinel
	if err := slider.SetValue(65.0); err != nil {
		t.Fatalf("controlled slider SetValue failing write: %v", err)
	}
	if reads != 1 || writes != 3 || state != 40 || slider.FloatValue() != 65 ||
		len(routed) != 1 || !errors.Is(routed[0], sentinel) {
		t.Fatalf("controlled slider error = reads:%d writes:%d state:%v value:%v routed:%v",
			reads, writes, state, slider.FloatValue(), routed)
	}

	// Validation rejection is routed and skips Write; native state remains updated.
	validationErr := errors.New("slider validation rejected")
	var validationWrites int
	var validationRouted []error
	validatedBinding := Binding[float64]{
		Read:  func() (float64, error) { return 0, nil },
		Write: func(float64) error { validationWrites++; return nil },
		Validate: func(v float64) error {
			if v == 80 {
				return validationErr
			}
			return nil
		},
	}
	validatedSlider, err := NewSlider(root, SliderOptions{
		Value:      0,
		Min:        0,
		Max:        100,
		Step:       5,
		Controlled: &validatedBinding,
		OnError:    func(err error) { validationRouted = append(validationRouted, err) },
	})
	if err != nil {
		t.Fatalf("validated NewSlider: %v", err)
	}
	if err := validatedSlider.SetValue(80); err != nil {
		t.Fatalf("validated slider SetValue: %v", err)
	}
	if validationWrites != 0 || len(validationRouted) != 1 ||
		!errors.Is(validationRouted[0], validationErr) || validatedSlider.FloatValue() != 80 {
		t.Fatalf("validated slider = writes:%d routed:%v value:%v",
			validationWrites, validationRouted, validatedSlider.FloatValue())
	}

	before := rootChildCount(t, root)
	badRecipe := SliderRecipe{ControlSize: 99}
	badTrack := SliderRecipe{TrackSize: float32(math.NaN())}
	badThumb := SliderRecipe{ThumbSize: -1}
	readErr := errors.New("slider read failed")
	invalid := []struct {
		name     string
		call     func() (*wenyi.Element, error)
		status   wenyi.Status
		matchErr error
	}{
		{"nil parent", func() (*wenyi.Element, error) {
			return NewSlider(nil, SliderOptions{Min: 0, Max: 1})
		}, wenyi.StatusInvalidHandle, nil},
		{"debug NUL", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{
				Min: 0, Max: 1, BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"a11y name invalid UTF-8", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{
				Min: 0, Max: 1, BaseOptions: BaseOptions{
					A11y: A11yOptions{Name: string([]byte{0xff})},
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"value NaN", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Value: math.NaN(), Min: 0, Max: 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"value inf", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Value: math.Inf(1), Min: 0, Max: 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"min NaN", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: math.NaN(), Max: 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"max inf", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: math.Inf(-1)})
		}, wenyi.StatusInvalidArgument, nil},
		{"step NaN", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Step: math.NaN()})
		}, wenyi.StatusInvalidArgument, nil},
		{"step inf", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Step: math.Inf(1)})
		}, wenyi.StatusInvalidArgument, nil},
		{"step negative", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Step: -1})
		}, wenyi.StatusInvalidArgument, nil},
		{"min equal max", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 1, Max: 1, Step: 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"min greater than max", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 2, Max: 1, Step: 1})
		}, wenyi.StatusInvalidArgument, nil},
		{"control size", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Recipe: &badRecipe})
		}, wenyi.StatusInvalidArgument, nil},
		{"track size", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Recipe: &badTrack})
		}, wenyi.StatusInvalidArgument, nil},
		{"thumb size", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Recipe: &badThumb})
		}, wenyi.StatusInvalidArgument, nil},
		{"invalid style", func() (*wenyi.Element, error) {
			return NewSlider(root, SliderOptions{
				Min: 0, Max: 1, BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
		}, wenyi.StatusInvalidArgument, nil},
		{"controlled write nil", func() (*wenyi.Element, error) {
			binding := Binding[float64]{Read: func() (float64, error) { return 0, nil }}
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"controlled read nil", func() (*wenyi.Element, error) {
			binding := Binding[float64]{Write: func(float64) error { return nil }}
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Controlled: &binding})
		}, wenyi.StatusInvalidState, nil},
		{"controlled read error", func() (*wenyi.Element, error) {
			binding := Binding[float64]{
				Read:  func() (float64, error) { return 0, readErr },
				Write: func(float64) error { return nil },
			}
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Controlled: &binding})
		}, 0, readErr},
		{"controlled initial NaN", func() (*wenyi.Element, error) {
			binding := Binding[float64]{
				Read:  func() (float64, error) { return math.NaN(), nil },
				Write: func(float64) error { return nil },
			}
			return NewSlider(root, SliderOptions{Min: 0, Max: 1, Controlled: &binding})
		}, wenyi.StatusInvalidArgument, nil},
	}
	for _, tc := range invalid {
		el, err := tc.call()
		if el != nil {
			t.Fatalf("%s returned element %v on error", tc.name, el)
		}
		if err == nil {
			t.Fatalf("%s expected error", tc.name)
		}
		if tc.matchErr != nil {
			if !errors.Is(err, tc.matchErr) {
				t.Fatalf("%s error = %v, want %v", tc.name, err, tc.matchErr)
			}
		} else {
			requireStatus(t, err, tc.status)
		}
		if after := rootChildCount(t, root); after != before {
			t.Fatalf("%s leaked child nodes: %d -> %d", tc.name, before, after)
		}
	}
}

func TestProgressSpinnerBadgeConstructorsAndValidation(t *testing.T) {
	_, window, root := newTestWindow(t)
	style := wenyi.NewStyle().Width(200).Height(12).Background(wenyi.RGB(232, 232, 232))
	textStyle := wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(20, 20, 20))
	progress, err := NewProgress(root, ProgressOptions{
		Value: 0.25,
		BaseOptions: BaseOptions{
			DebugName: "load-progress",
			Style:     &style,
			TextStyle: &textStyle,
			A11y: A11yOptions{
				Name:        "Loading",
				Description: "Loading progress",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewProgress: %v", err)
	}
	requireAlive(t, progress, testTypeProgress, root, "NewProgress")
	if progress.Progress() != 0.25 || progress.Vertical() || progress.Indeterminate() ||
		progress.DebugName() != "load-progress" {
		t.Fatalf("progress state = value:%v vertical:%v indeterminate:%v debug:%q",
			progress.Progress(), progress.Vertical(), progress.Indeterminate(), progress.DebugName())
	}
	if progress.Style() != style || progress.TextStyle() != textStyle {
		t.Fatal("NewProgress did not apply explicit style/text style")
	}
	progressA11y, err := progress.A11y()
	if err != nil || progressA11y.Role != wenyi.A11yRoleProgress || progressA11y.Name != "Loading" ||
		progressA11y.Description != "Loading progress" {
		t.Fatalf("progress a11y = %+v err=%v", progressA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit progress: %v", err)
	}
	computed, err := progress.ComputedStyle()
	if err != nil {
		t.Fatalf("progress ComputedStyle: %v", err)
	}
	if computed.Width.Value != 200 || computed.Height.Value != 12 ||
		computed.Background != wenyi.RGB(232, 232, 232) {
		t.Fatalf("progress computed style = %+v", computed)
	}
	invalidHigh, err := NewProgress(root, ProgressOptions{Value: 1.5})
	if invalidHigh != nil {
		t.Fatal("progress high value returned element")
	}
	requireStatus(t, err, wenyi.StatusInvalidArgument)
	invalidLow, err := NewProgress(root, ProgressOptions{Value: -0.2})
	if invalidLow != nil {
		t.Fatal("progress low value returned element")
	}
	requireStatus(t, err, wenyi.StatusInvalidArgument)
	indeterminate, err := NewProgress(root, ProgressOptions{Value: 0.5, Indeterminate: true})
	if err != nil || !indeterminate.Indeterminate() || indeterminate.Progress() != 0.5 {
		t.Fatalf("indeterminate progress = %+v err=%v", indeterminate, err)
	}
	if err := indeterminate.SetIndeterminate(false); err != nil || indeterminate.Indeterminate() {
		t.Fatalf("progress clear indeterminate err=%v value=%v", err, indeterminate.Indeterminate())
	}
	verticalProgress, err := NewProgress(root, ProgressOptions{
		Value:    0.5,
		Vertical: true,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(12).Height(120)),
		},
	})
	if err != nil || !verticalProgress.Vertical() {
		t.Fatalf("vertical progress err=%v vertical=%v", err, verticalProgress.Vertical())
	}

	spinner, err := NewSpinner(root, 0, BaseOptions{
		DebugName: "busy-spinner",
		A11y: A11yOptions{
			Name:        "Busy",
			Description: "Loading indicator",
		},
	})
	if err != nil {
		t.Fatalf("NewSpinner default: %v", err)
	}
	requireAlive(t, spinner, testTypeSpinner, root, "NewSpinner")
	if spinner.Size() != 28 || spinner.DebugName() != "busy-spinner" {
		t.Fatalf("spinner state = size:%v debug:%q", spinner.Size(), spinner.DebugName())
	}
	spinnerA11y, err := spinner.A11y()
	if err != nil || spinnerA11y.Role != wenyi.A11yRoleProgress || spinnerA11y.Name != "Busy" ||
		spinnerA11y.Description != "Loading indicator" {
		t.Fatalf("spinner a11y = %+v err=%v", spinnerA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit spinner: %v", err)
	}
	spinnerComputed, err := spinner.ComputedStyle()
	if err != nil || spinnerComputed.Width.Value != 28 || spinnerComputed.Height.Value != 28 {
		t.Fatalf("spinner default geometry = %+v err=%v", spinnerComputed, err)
	}
	sizedSpinner, err := NewSpinner(root, 36, BaseOptions{
		Style: stylePtr(wenyi.NewStyle().Width(36).Height(36).Background(wenyi.RGB(30, 40, 50))),
	})
	if err != nil || sizedSpinner.Size() != 36 {
		t.Fatalf("sized spinner = %v err=%v", sizedSpinner, err)
	}

	badgeStyle := wenyi.NewStyle().Width(72).Height(22).Background(wenyi.RGB(20, 130, 80)).Radius(11)
	badgeTextStyle := wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(255, 255, 255))
	badge, err := NewBadge(root, "New", BaseOptions{
		DebugName: "new-badge",
		Style:     &badgeStyle,
		TextStyle: &badgeTextStyle,
		A11y: A11yOptions{
			Description: "Unread items",
		},
	})
	if err != nil {
		t.Fatalf("NewBadge: %v", err)
	}
	requireAlive(t, badge, testTypeBadge, root, "NewBadge")
	if badge.Text() != "New" || badge.DebugName() != "new-badge" ||
		badge.Style() != badgeStyle || badge.TextStyle() != badgeTextStyle {
		t.Fatalf("badge state = text:%q debug:%q", badge.Text(), badge.DebugName())
	}
	badgeA11y, err := badge.A11y()
	if err != nil || badgeA11y.Role != wenyi.A11yRoleLabel || badgeA11y.Name != "New" ||
		badgeA11y.Description != "Unread items" {
		t.Fatalf("badge a11y = %+v err=%v", badgeA11y, err)
	}
	overrideBadge, err := NewBadge(root, "Other", BaseOptions{
		A11y: A11yOptions{Name: "Custom badge", Description: "Custom description"},
	})
	if err != nil {
		t.Fatalf("override NewBadge: %v", err)
	}
	overrideBadgeA11y, err := overrideBadge.A11y()
	if err != nil || overrideBadgeA11y.Role != wenyi.A11yRoleLabel ||
		overrideBadgeA11y.Name != "Custom badge" || overrideBadgeA11y.Description != "Custom description" {
		t.Fatalf("override badge a11y = %+v err=%v", overrideBadgeA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit badge: %v", err)
	}
	badgeComputed, err := badge.ComputedStyle()
	if err != nil || badgeComputed.Width.Value != 72 || badgeComputed.Height.Value != 22 ||
		badgeComputed.Background != wenyi.RGB(20, 130, 80) {
		t.Fatalf("badge computed style = %+v err=%v", badgeComputed, err)
	}

	before := rootChildCount(t, root)
	invalid := []struct {
		name   string
		call   func() (*wenyi.Element, error)
		status wenyi.Status
	}{
		{"progress nil parent", func() (*wenyi.Element, error) {
			return NewProgress(nil, ProgressOptions{Value: 0.5})
		}, wenyi.StatusInvalidHandle},
		{"progress value NaN", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{Value: math.NaN()})
		}, wenyi.StatusInvalidArgument},
		{"progress value inf", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{Value: math.Inf(1)})
		}, wenyi.StatusInvalidArgument},
		{"progress value high", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{Value: 1.5})
		}, wenyi.StatusInvalidArgument},
		{"progress value low", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{Value: -0.2})
		}, wenyi.StatusInvalidArgument},
		{"progress debug NUL", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{
				Value: 0.5, BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}, wenyi.StatusInvalidArgument},
		{"progress a11y invalid UTF-8", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{
				Value: 0.5, BaseOptions: BaseOptions{
					A11y: A11yOptions{Name: string([]byte{0xff})},
				},
			})
		}, wenyi.StatusInvalidArgument},
		{"progress invalid style", func() (*wenyi.Element, error) {
			return NewProgress(root, ProgressOptions{
				Value: 0.5, BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
		}, wenyi.StatusInvalidArgument},
		{"spinner nil parent", func() (*wenyi.Element, error) {
			return NewSpinner(nil, 24, BaseOptions{})
		}, wenyi.StatusInvalidHandle},
		{"spinner size NaN", func() (*wenyi.Element, error) {
			return NewSpinner(root, float32(math.NaN()), BaseOptions{})
		}, wenyi.StatusInvalidArgument},
		{"spinner size inf", func() (*wenyi.Element, error) {
			return NewSpinner(root, float32(math.Inf(1)), BaseOptions{})
		}, wenyi.StatusInvalidArgument},
		{"spinner size negative", func() (*wenyi.Element, error) {
			return NewSpinner(root, -1, BaseOptions{})
		}, wenyi.StatusInvalidArgument},
		{"spinner debug NUL", func() (*wenyi.Element, error) {
			return NewSpinner(root, 24, BaseOptions{DebugName: "bad\x00debug"})
		}, wenyi.StatusInvalidArgument},
		{"spinner invalid style", func() (*wenyi.Element, error) {
			return NewSpinner(root, 24, BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			})
		}, wenyi.StatusInvalidArgument},
		{"badge nil parent", func() (*wenyi.Element, error) {
			return NewBadge(nil, "x", BaseOptions{})
		}, wenyi.StatusInvalidHandle},
		{"badge text NUL", func() (*wenyi.Element, error) {
			return NewBadge(root, "bad\x00text", BaseOptions{})
		}, wenyi.StatusInvalidArgument},
		{"badge text invalid UTF-8", func() (*wenyi.Element, error) {
			return NewBadge(root, string([]byte{0xff}), BaseOptions{})
		}, wenyi.StatusInvalidArgument},
		{"badge debug NUL", func() (*wenyi.Element, error) {
			return NewBadge(root, "x", BaseOptions{DebugName: "bad\x00debug"})
		}, wenyi.StatusInvalidArgument},
		{"badge a11y invalid UTF-8", func() (*wenyi.Element, error) {
			return NewBadge(root, "x", BaseOptions{
				A11y: A11yOptions{Description: string([]byte{0xff})},
			})
		}, wenyi.StatusInvalidArgument},
		{"badge invalid style", func() (*wenyi.Element, error) {
			return NewBadge(root, "x", BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Height(float32(math.NaN()))),
			})
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalid {
		el, err := tc.call()
		if el != nil {
			t.Fatalf("%s returned element %v on error", tc.name, el)
		}
		requireStatus(t, err, tc.status)
		if after := rootChildCount(t, root); after != before {
			t.Fatalf("%s leaked child nodes: %d -> %d", tc.name, before, after)
		}
	}
}

func TestSliderProgressSpinnerBadgeRenderSmoke(t *testing.T) {
	_, window, root := newTestWindow(t)

	sliderStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(20).
		Width(200).
		Height(32).
		Background(wenyi.RGB(250, 250, 250))
	sliderRecipe := SliderRecipe{
		Recipe: Recipe{
			Base: sliderStyle,
			Text: wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 20, 20)),
		},
		TrackColor:       wenyi.RGB(40, 50, 60),
		TrackActiveColor: wenyi.RGB(10, 120, 220),
		ThumbColor:       wenyi.RGB(240, 240, 240),
		TrackSize:        6,
		ThumbSize:        16,
	}
	slider, err := NewSlider(root, SliderOptions{
		Value:  0,
		Min:    0,
		Max:    100,
		Step:   10,
		Recipe: &sliderRecipe,
	})
	if err != nil {
		t.Fatalf("smoke NewSlider: %v", err)
	}
	progressStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(70).
		Width(200).
		Height(12).
		Background(wenyi.RGB(235, 235, 235))
	progress, err := NewProgress(root, ProgressOptions{
		Value:       0.5,
		BaseOptions: BaseOptions{Style: &progressStyle},
	})
	if err != nil {
		t.Fatalf("smoke NewProgress: %v", err)
	}
	spinnerStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(100).
		Width(40).
		Height(40).
		Background(wenyi.RGB(30, 40, 50))
	spinner, err := NewSpinner(root, 40, BaseOptions{Style: &spinnerStyle})
	if err != nil {
		t.Fatalf("smoke NewSpinner: %v", err)
	}
	badgeStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(160).
		Width(72).
		Height(22).
		Background(wenyi.RGB(20, 130, 80)).
		Radius(11)
	badge, err := NewBadge(root, "New", BaseOptions{Style: &badgeStyle})
	if err != nil {
		t.Fatalf("smoke NewBadge: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit smoke controls: %v", err)
	}
	for name, check := range map[string]struct {
		el   *wenyi.Element
		want wenyi.Rect
	}{
		"slider":   {slider, wenyi.Rect{X: 20, Y: 20, W: 200, H: 32}},
		"progress": {progress, wenyi.Rect{X: 20, Y: 70, W: 200, H: 12}},
		"spinner":  {spinner, wenyi.Rect{X: 20, Y: 100, W: 40, H: 40}},
		"badge":    {badge, wenyi.Rect{X: 20, Y: 160, W: 72, H: 22}},
	} {
		rect, err := check.el.Layout()
		if err != nil || rect != check.want {
			t.Fatalf("%s layout = %+v err=%v, want %+v", name, rect, err, check.want)
		}
	}
	requireColorNear(t, capturePixel(t, window, 120, 36), sliderRecipe.TrackColor, 2, "slider track pixel")
	requireColorNear(t, capturePixel(t, window, 50, 76), wenyi.RGB(118, 118, 118), 3, "progress fill pixel")
	requireColorNear(t, capturePixel(t, window, 200, 76), wenyi.RGB(235, 235, 235), 2, "progress track pixel")
	requireColorNear(t, capturePixel(t, window, 22, 102), wenyi.RGB(30, 40, 50), 2, "spinner background pixel")
	requireColorNear(t, capturePixel(t, window, 26, 171), wenyi.RGB(20, 130, 80), 2, "badge background pixel")
}
