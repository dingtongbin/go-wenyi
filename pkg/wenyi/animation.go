// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Easing selects the timeline interpolation curve for an AnimationKey
// (WY_EASING_*). The easing on a key applies to the segment ending at that
// key.
type Easing int32

const (
	EasingLinear    Easing = Easing(cabi.EasingLinear)
	EasingEaseIn    Easing = Easing(cabi.EasingEaseIn)
	EasingEaseOut   Easing = Easing(cabi.EasingEaseOut)
	EasingEaseInOut Easing = Easing(cabi.EasingEaseInOut)
	EasingStep      Easing = Easing(cabi.EasingStep)
)

// AnimationState is the native lifecycle state reported by Animation.Info
// (WY_ANIMATION_STATE_*).
type AnimationState int32

const (
	AnimationStateIdle      AnimationState = AnimationState(cabi.AnimationStateIdle)
	AnimationStatePlaying   AnimationState = AnimationState(cabi.AnimationStatePlaying)
	AnimationStatePaused    AnimationState = AnimationState(cabi.AnimationStatePaused)
	AnimationStateCompleted AnimationState = AnimationState(cabi.AnimationStateCompleted)
	AnimationStateStopped   AnimationState = AnimationState(cabi.AnimationStateStopped)
)

// AnimationDirection selects forward, reverse or alternating playback
// (WY_ANIMATION_DIRECTION_*).
type AnimationDirection int32

const (
	AnimationDirectionNormal           AnimationDirection = AnimationDirection(cabi.AnimationDirectionNormal)
	AnimationDirectionReverse          AnimationDirection = AnimationDirection(cabi.AnimationDirectionReverse)
	AnimationDirectionAlternate        AnimationDirection = AnimationDirection(cabi.AnimationDirectionAlternate)
	AnimationDirectionAlternateReverse AnimationDirection = AnimationDirection(cabi.AnimationDirectionAlternateReverse)
)

// AnimationFill selects the value held before/after the active duration
// (WY_ANIMATION_FILL_*).
type AnimationFill int32

const (
	AnimationFillNone      AnimationFill = AnimationFill(cabi.AnimationFillNone)
	AnimationFillForwards  AnimationFill = AnimationFill(cabi.AnimationFillForwards)
	AnimationFillBackwards AnimationFill = AnimationFill(cabi.AnimationFillBackwards)
	AnimationFillBoth      AnimationFill = AnimationFill(cabi.AnimationFillBoth)
)

// AnimationKey is one keyframe for a component property in an AnimationDesc.
// Prop is a WY_PROP_* property ID that is animatable on the target component
// type; Easing is the easing curve for the segment ending at this key; Time is
// the normalized timeline position in [0, 1]; Value is the value at that time
// (normally FloatValue, ColorValue, RectValue or another supported property
// value). Keys are copied by the native core when the animation is created, so
// the Go slice and values may be reused immediately.
type AnimationKey struct {
	Prop   Property
	Easing Easing
	Time   float64
	Value  Value
}

// AnimationDesc describes a 2D property animation created by App.NewAnimation.
// Target must be a live public component element owned by the same App. Keys
// holds at least one keyframe (the native core accepts up to 4096) and
// DurationMS must be positive. DelayMS delays the active timeline; zero
// IterationCount plays forever; one plays once. Direction and FillMode select
// playback direction and pre/post fill behavior. The native core sorts and
// copies keys during creation and owns the timeline; Go stores no keyframe
// state.
type AnimationDesc struct {
	Target         *Element
	Keys           []AnimationKey
	DurationMS     uint32
	DelayMS        uint32
	IterationCount uint32
	Direction      AnimationDirection
	FillMode       AnimationFill
}

// AnimationInfo is a decoded snapshot returned by Animation.Info. State is the
// native lifecycle state, CurrentTimeMS is the active timeline position in
// milliseconds, DurationMS is the configured duration, Iteration is the
// zero-based finished/current iteration and Flags carries reserved native flags.
type AnimationInfo struct {
	State         AnimationState
	CurrentTimeMS uint32
	DurationMS    uint32
	Iteration     uint32
	Flags         uint32
}

// Animation is an opaque handle to one native 2D property animation created by
// App.NewAnimation (wy_animation). Animations are owned by the App context and
// are advanced only by native frame updates: Window.Run advances them
// automatically, App.Frame(dt) steps them explicitly, and Animation.Seek
// applies an exact timeline position without advancing time.
//
// Animations are owner-thread confined: create, use and close them on the
// goroutine that created the App. Close releases the native animation
// (wy_animation_destroy) and is idempotent and safe on nil receivers, after a
// repeated close, or after App.Close; a stale handle returns structured
// StatusInvalidHandle errors from Play/Pause/Stop/Seek/Info. Native reentrancy
// rules apply: creating or destroying an animation from inside a component
// event callback returns StatusReentrant.
//
// Animations are advanced only by native frame updates (Window.Run, App.Frame
// or Animation.Seek). Completion is delivered to target-component subscriptions
// as WY_COMPONENT_EVENT_ANIMATION_COMPLETED with the wy_animation handle payload
// (see Element.OnAnimationCompleted). Destroying the target component
// invalidates the animation.
type Animation struct {
	mu     sync.Mutex
	app    *App
	handle uint64
	closed bool
}

func validateAnimationDesc(op string, desc *AnimationDesc) error {
	if len(desc.Keys) == 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation requires at least one key"}
	}
	if len(desc.Keys) > 4096 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation key count must not exceed 4096"}
	}
	if desc.DurationMS == 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation duration must be positive"}
	}
	switch desc.Direction {
	case AnimationDirectionNormal, AnimationDirectionReverse, AnimationDirectionAlternate, AnimationDirectionAlternateReverse:
	default:
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation direction is invalid"}
	}
	switch desc.FillMode {
	case AnimationFillNone, AnimationFillForwards, AnimationFillBackwards, AnimationFillBoth:
	default:
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation fill mode is invalid"}
	}
	for i := range desc.Keys {
		key := &desc.Keys[i]
		if math.IsNaN(key.Time) || math.IsInf(key.Time, 0) || key.Time < 0 || key.Time > 1 {
			return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation key time must be finite and in [0, 1]"}
		}
		switch key.Easing {
		case EasingLinear, EasingEaseIn, EasingEaseOut, EasingEaseInOut, EasingStep:
		default:
			return &Error{Op: op, Status: StatusInvalidArgument, Message: "animation easing is invalid"}
		}
	}
	return nil
}

// NewAnimation creates a native 2D property animation targeting desc.Target
// (wy_animation_create). The native core copies and sorts the keyframes, so
// the Go descriptor may be reused or discarded after this call. Invalid
// descriptor fields, non-finite/out-of-range key times, unknown easing or
// direction/fill values and empty/oversized key lists return structured
// StatusInvalidArgument errors before native code is called; nil, stale or
// foreign-App targets return StatusInvalidHandle; off-owner-thread calls
// return StatusWrongThread; property/type/value validation errors from the
// native core keep their structured status (for example StatusNotFound for a
// property outside the target type contract, StatusReadOnly for a
// non-animatable property or StatusInvalidArgument for a mismatched value
// kind). The returned Animation starts in AnimationStateIdle; call Play to
// start it.
func (a *App) NewAnimation(desc AnimationDesc) (*Animation, error) {
	const op = "App.NewAnimation"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	if desc.Target == nil || desc.Target.app != a {
		return nil, invalidHandleError(op)
	}
	if err := desc.Target.requireOwned(op); err != nil {
		return nil, err
	}
	if err := validateAnimationDesc(op, &desc); err != nil {
		return nil, err
	}

	entries := make([]cabi.AnimationKey, len(desc.Keys))
	keep := make([][]byte, 0, len(desc.Keys))
	for i := range desc.Keys {
		key := &desc.Keys[i]
		encoded := encodeValue(key.Value)
		entries[i] = cabi.AnimationKey{
			StructSize: cabi.SizeofAnimationKey,
			Prop:       uint32(key.Prop),
			Easing:     uint32(key.Easing),
			Time:       key.Time,
			Value:      encoded.raw,
		}
		if encoded.keep != nil {
			keep = append(keep, encoded.keep)
		}
	}
	raw := cabi.AnimationDesc{
		StructSize:     cabi.SizeofAnimationDesc,
		Target:         desc.Target.handle,
		KeyCount:       uint32(len(entries)),
		Keys:           &entries[0],
		DurationMS:     desc.DurationMS,
		DelayMS:        desc.DelayMS,
		IterationCount: desc.IterationCount,
		Direction:      uint32(desc.Direction),
		FillMode:       uint32(desc.FillMode),
	}
	var handle uint64
	status := a.api.AnimationCreate(a.ctx, &raw, &handle)
	runtime.KeepAlive(&raw)
	runtime.KeepAlive(entries)
	runtime.KeepAlive(keep)
	runtime.KeepAlive(desc.Target)
	runtime.KeepAlive(&handle)
	if status != cabi.OK || handle == 0 {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, op, status)
	}
	return &Animation{app: a, handle: handle}, nil
}

// animationContext validates the receiver, App liveness and owner-thread
// confinement and returns the native call target. It does not hold the wrapper
// mutex across native calls because Play may dispatch completion callbacks
// synchronously on the owner thread.
func (an *Animation) animationContext(op string) (*App, *cabi.API, unsafe.Pointer, uint64, error) {
	if an == nil {
		return nil, nil, nil, 0, invalidHandleError(op)
	}
	an.mu.Lock()
	app, handle, closed := an.app, an.handle, an.closed
	an.mu.Unlock()
	if closed || handle == 0 || app == nil || !app.alive() {
		return nil, nil, nil, 0, invalidHandleError(op)
	}
	if err := requireOwnerThread(app, app.ctx, op); err != nil {
		return nil, nil, nil, 0, err
	}
	return app, app.api, app.ctx, handle, nil
}

func (an *Animation) invoke(op string, call func(api *cabi.API, ctx unsafe.Pointer, handle uint64) int32) error {
	_, api, ctx, handle, err := an.animationContext(op)
	if err != nil {
		return err
	}
	status := call(api, ctx, handle)
	return opError(ctx, op, status)
}

// Play starts or resumes the animation (wy_animation_play). Starting from
// Idle, Stopped or Completed resets elapsed time and iteration to the
// beginning; starting from Paused resumes at the current position. The native
// core applies the starting value at once (respecting delay and backward fill)
// and validates that the target component is still live. Off-owner-thread,
// nil, closed or stale animations return structured errors.
func (an *Animation) Play() error {
	const op = "Animation.Play"
	return an.invoke(op, func(api *cabi.API, ctx unsafe.Pointer, handle uint64) int32 {
		return api.AnimationPlay(ctx, handle)
	})
}

// Pause pauses a playing animation (wy_animation_pause). Pausing a non-playing
// animation succeeds without changing its state. Off-owner-thread, nil, closed
// or stale animations return structured errors.
func (an *Animation) Pause() error {
	const op = "Animation.Pause"
	return an.invoke(op, func(api *cabi.API, ctx unsafe.Pointer, handle uint64) int32 {
		return api.AnimationPause(ctx, handle)
	})
}

// Stop stops the animation and resets elapsed time and iteration to the start
// value (wy_animation_stop). Off-owner-thread, nil, closed or stale animations
// return structured errors.
func (an *Animation) Stop() error {
	const op = "Animation.Stop"
	return an.invoke(op, func(api *cabi.API, ctx unsafe.Pointer, handle uint64) int32 {
		return api.AnimationStop(ctx, handle)
	})
}

// Seek moves the animation to timeMS milliseconds, clamped by the native core
// to the configured duration, and applies the property values at that timeline
// position (wy_animation_seek). Seeking a non-playing animation pauses it at
// the requested time; seeking a playing animation keeps it playing. Off-owner-
// thread, nil, closed or stale animations return structured errors.
func (an *Animation) Seek(timeMS uint32) error {
	const op = "Animation.Seek"
	return an.invoke(op, func(api *cabi.API, ctx unsafe.Pointer, handle uint64) int32 {
		return api.AnimationSeek(ctx, handle, timeMS)
	})
}

// Info returns the native animation state snapshot (wy_animation_get_info).
// Off-owner-thread, nil, closed or stale animations return structured errors.
func (an *Animation) Info() (AnimationInfo, error) {
	const op = "Animation.Info"
	_, api, ctx, handle, err := an.animationContext(op)
	if err != nil {
		return AnimationInfo{}, err
	}
	raw := cabi.AnimationInfo{StructSize: cabi.SizeofAnimationInfo}
	status := api.AnimationGetInfo(ctx, handle, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return AnimationInfo{}, contextError(ctx, op, status)
	}
	return AnimationInfo{
		State:         AnimationState(raw.State),
		CurrentTimeMS: raw.CurrentTimeMS,
		DurationMS:    raw.DurationMS,
		Iteration:     raw.Iteration,
		Flags:         raw.Flags,
	}, nil
}

// Handle returns the raw wy_animation handle, or 0 for nil or closed
// animations. Completion events on the target component carry this handle.
func (an *Animation) Handle() uint64 {
	if an == nil {
		return 0
	}
	an.mu.Lock()
	defer an.mu.Unlock()
	if an.closed {
		return 0
	}
	return an.handle
}

// Valid reports whether the wrapper still refers to a live animation of a live
// App. Destroying the target component invalidates the native animation; use
// Info or another call to observe that status.
func (an *Animation) Valid() bool {
	if an == nil {
		return false
	}
	an.mu.Lock()
	app, handle, closed := an.app, an.handle, an.closed
	an.mu.Unlock()
	return !closed && handle != 0 && app != nil && app.alive()
}

// Close destroys the native animation (wy_animation_destroy). It is idempotent
// and safe on nil receivers, repeated calls, stale animations invalidated by a
// destroyed target, and after App.Close. Off-owner-thread calls while the App
// is live return StatusWrongThread and leave the animation live; destroying an
// animation from inside a component callback returns StatusReentrant (native
// reentrancy rule) and also leaves it live. After Close, Play/Pause/Stop/Seek
// and Info return StatusInvalidHandle, Valid reports false and Handle is 0.
func (an *Animation) Close() error {
	const op = "Animation.Close"
	if an == nil {
		return nil
	}
	an.mu.Lock()
	if an.closed || an.handle == 0 {
		an.closed = true
		an.handle = 0
		an.mu.Unlock()
		return nil
	}
	app := an.app
	handle := an.handle
	if app == nil || app.closed.Load() || app.ctx == nil {
		an.app = nil
		an.handle = 0
		an.closed = true
		an.mu.Unlock()
		return nil
	}
	if err := requireOwnerThread(app, app.ctx, op); err != nil {
		an.mu.Unlock()
		return err
	}
	status := app.api.AnimationDestroy(app.ctx, handle)
	if status != cabi.OK && status != cabi.ErrInvalidHandle && status != cabi.ErrNotFound {
		an.mu.Unlock()
		return contextError(app.ctx, op, status)
	}
	an.app = nil
	an.handle = 0
	an.closed = true
	an.mu.Unlock()
	return nil
}

// Frame advances core time-based 2D motion and active 2D property animations
// by dt seconds and commits a frame snapshot through wy_context_frame. It is
// owner-thread confined. Non-finite or negative dt returns StatusInvalidArgument
// before native code is called; closed or nil Apps return StatusInvalidHandle;
// off-owner-thread calls return StatusWrongThread; native failures keep their
// status and context message. Window.Run already advances frames
// automatically; Frame is the deterministic stepping hook for headless runs
// and tests.
func (a *App) Frame(dt float64) error {
	const op = "App.Frame"
	if !a.alive() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return err
	}
	if math.IsNaN(dt) || math.IsInf(dt, 0) || dt < 0 {
		return &Error{Op: op, Status: StatusInvalidArgument, Message: "frame dt must be finite and non-negative"}
	}
	status := a.api.ContextFrame(a.ctx, dt)
	return opError(a.ctx, op, status)
}

// OnAnimationCompleted subscribes to WY_COMPONENT_EVENT_ANIMATION_COMPLETED on
// this component (lifecycle event class). The callback runs on the owner
// thread with the completed animation's wy_animation handle (matching
// Animation.Handle) whenever an animation targeting this component reaches
// completion during frame advancement or the native reduced-motion fast path.
// A nil callback returns StatusInvalidArgument; subscriptions are released by
// Subscription.Close, Window.Close and App.Close. Destroying the animation
// inside the callback returns StatusReentrant.
func (e *Element) OnAnimationCompleted(fn func(animation uint64)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: "Element.OnAnimationCompleted", Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.ComponentEventAnimationCompleted, func(ev Event) {
		fn(uint64(ev.Int64))
	})
}
