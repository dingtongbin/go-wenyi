// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// TypeMediaView is the public WY_TYPE_MEDIA_VIEW component type id (29).
const TypeMediaView uint32 = cabi.TypeMediaView

// MediaState is the View3D MediaView playback state (WY_MEDIA_STATE_*).
type MediaState int32

const (
	MediaStateIdle    MediaState = MediaState(cabi.MediaStateIdle)
	MediaStateLoading MediaState = MediaState(cabi.MediaStateLoading)
	MediaStatePlaying MediaState = MediaState(cabi.MediaStatePlaying)
	MediaStatePaused  MediaState = MediaState(cabi.MediaStatePaused)
	MediaStateStopped MediaState = MediaState(cabi.MediaStateStopped)
	MediaStateEnded   MediaState = MediaState(cabi.MediaStateEnded)
	MediaStateError   MediaState = MediaState(cabi.MediaStateError)
)

// String returns the stable MediaView state name.
func (s MediaState) String() string {
	switch s {
	case MediaStateIdle:
		return "idle"
	case MediaStateLoading:
		return "loading"
	case MediaStatePlaying:
		return "playing"
	case MediaStatePaused:
		return "paused"
	case MediaStateStopped:
		return "stopped"
	case MediaStateEnded:
		return "ended"
	case MediaStateError:
		return "error"
	default:
		return "media_state"
	}
}

// MediaBackendInfo mirrors the decoded wy_component_media_backend record
// returned by WY_QUERY_MEDIA_BACKEND. BackendName and Error are copied into Go
// memory before returning.
type MediaBackendInfo struct {
	Available    bool
	State        MediaState
	Buffering    bool
	PositionMS   int64
	DurationMS   int64
	VideoWidth   int
	VideoHeight  int
	HasAudio     bool
	HasVideo     bool
	Muted        bool
	Loop         bool
	Volume       float64
	PlaybackRate float64
	BackendName  string
	Error        string
}

// MediaView query IDs mirrored from WY_QUERY_MEDIA_*.
const (
	QueryMediaState    uint32 = cabi.QueryMediaState
	QueryMediaPosition uint32 = cabi.QueryMediaPosition
	QueryMediaDuration uint32 = cabi.QueryMediaDuration
	QueryMediaBackend  uint32 = cabi.QueryMediaBackend
)

func mediaBackendFromC(raw cabi.ComponentMediaBackend) MediaBackendInfo {
	return MediaBackendInfo{
		Available:    raw.Available != 0,
		State:        MediaState(raw.State),
		Buffering:    raw.Buffering != 0,
		PositionMS:   raw.PositionMS,
		DurationMS:   raw.DurationMS,
		VideoWidth:   int(raw.VideoWidth),
		VideoHeight:  int(raw.VideoHeight),
		HasAudio:     raw.HasAudio != 0,
		HasVideo:     raw.HasVideo != 0,
		Muted:        raw.Muted != 0,
		Loop:         raw.Loop != 0,
		Volume:       raw.Volume,
		PlaybackRate: raw.PlaybackRate,
		BackendName:  decodeCStr(raw.BackendName),
		Error:        decodeCStr(raw.Error),
	}
}

// NewMediaView creates a MediaView component (WY_TYPE_MEDIA_VIEW, type 29)
// under parent. The native core owns the self-drawn video canvas, transport
// controls, input handling, accessibility, layout and frame-driven playback;
// codecs/audio devices live only in an optional external media-core shared
// library loaded by libwenyi through WENYI_MEDIA_CORE or platform default
// discovery. When no core is available the component still creates and reports
// MediaStateError with a structured MediaError and backend-unavailable event
// instead of crashing. Construction errors are recorded on Element.Err.
func NewMediaView(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeMediaView, style, TextStyle{})
}

// NewMediaViewE is the explicit error-returning variant of NewMediaView.
func NewMediaViewE(parent *Element, style Style) (*Element, error) {
	return newElement(parent, cabi.TypeMediaView, style, TextStyle{})
}

// ----- MediaView properties ------------------------------------------------

// MediaSource returns WY_PROP_MEDIA_SOURCE.
func (e *Element) MediaSource() (string, error) {
	return e.getCheckedString(cabi.PropMediaSource, "Element.MediaSource")
}

// SetMediaSource sets WY_PROP_MEDIA_SOURCE. Setting an empty source resets
// metadata/state; setting a source while no media core is available succeeds
// and leaves the component in MediaStateError with MediaError populated.
func (e *Element) SetMediaSource(source string) error {
	const op = "Element.SetMediaSource"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setStringProp(cabi.PropMediaSource, source, op)
}

// MediaState returns WY_PROP_MEDIA_STATE.
func (e *Element) MediaState() (MediaState, error) {
	v, err := e.getCheckedI64(cabi.PropMediaState, "Element.MediaState")
	return MediaState(v), err
}

// MediaPositionMS returns WY_PROP_MEDIA_POSITION_MS.
func (e *Element) MediaPositionMS() (int64, error) {
	return e.getCheckedI64(cabi.PropMediaPositionMS, "Element.MediaPositionMS")
}

// MediaDurationMS returns WY_PROP_MEDIA_DURATION_MS.
func (e *Element) MediaDurationMS() (int64, error) {
	return e.getCheckedI64(cabi.PropMediaDurationMS, "Element.MediaDurationMS")
}

// MediaVolume returns WY_PROP_MEDIA_VOLUME in [0, 1].
func (e *Element) MediaVolume() (float64, error) {
	return e.getCheckedF64(cabi.PropMediaVolume, "Element.MediaVolume")
}

// SetMediaVolume sets WY_PROP_MEDIA_VOLUME; values outside [0, 1] or non-finite
// values return StatusInvalidArgument.
func (e *Element) SetMediaVolume(volume float64) error {
	const op = "Element.SetMediaVolume"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setF64Prop(cabi.PropMediaVolume, volume, op)
}

// MediaMuted returns WY_PROP_MEDIA_MUTED.
func (e *Element) MediaMuted() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaMuted, "Element.MediaMuted")
}

// SetMediaMuted sets WY_PROP_MEDIA_MUTED.
func (e *Element) SetMediaMuted(muted bool) error {
	const op = "Element.SetMediaMuted"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropMediaMuted, muted, op)
}

// MediaLoop returns WY_PROP_MEDIA_LOOP.
func (e *Element) MediaLoop() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaLoop, "Element.MediaLoop")
}

// SetMediaLoop sets WY_PROP_MEDIA_LOOP.
func (e *Element) SetMediaLoop(loop bool) error {
	const op = "Element.SetMediaLoop"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropMediaLoop, loop, op)
}

// MediaAutoplay returns WY_PROP_MEDIA_AUTOPLAY.
func (e *Element) MediaAutoplay() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaAutoplay, "Element.MediaAutoplay")
}

// SetMediaAutoplay sets WY_PROP_MEDIA_AUTOPLAY.
func (e *Element) SetMediaAutoplay(autoplay bool) error {
	const op = "Element.SetMediaAutoplay"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropMediaAutoplay, autoplay, op)
}

// MediaPlaybackRate returns WY_PROP_MEDIA_PLAYBACK_RATE in [0.25, 4.0].
func (e *Element) MediaPlaybackRate() (float64, error) {
	return e.getCheckedF64(cabi.PropMediaPlaybackRate, "Element.MediaPlaybackRate")
}

// SetMediaPlaybackRate sets WY_PROP_MEDIA_PLAYBACK_RATE; values outside
// [0.25, 4.0] or non-finite values return StatusInvalidArgument.
func (e *Element) SetMediaPlaybackRate(rate float64) error {
	const op = "Element.SetMediaPlaybackRate"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setF64Prop(cabi.PropMediaPlaybackRate, rate, op)
}

// MediaControlsVisible returns WY_PROP_MEDIA_CONTROLS_VISIBLE.
func (e *Element) MediaControlsVisible() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaControlsVisible, "Element.MediaControlsVisible")
}

// SetMediaControlsVisible sets WY_PROP_MEDIA_CONTROLS_VISIBLE; hiding controls
// also disables pointer transport hit regions.
func (e *Element) SetMediaControlsVisible(visible bool) error {
	const op = "Element.SetMediaControlsVisible"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropMediaControlsVisible, visible, op)
}

// MediaHasAudio returns WY_PROP_MEDIA_HAS_AUDIO.
func (e *Element) MediaHasAudio() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaHasAudio, "Element.MediaHasAudio")
}

// MediaHasVideo returns WY_PROP_MEDIA_HAS_VIDEO.
func (e *Element) MediaHasVideo() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaHasVideo, "Element.MediaHasVideo")
}

// MediaVideoWidth returns WY_PROP_MEDIA_VIDEO_WIDTH in pixels.
func (e *Element) MediaVideoWidth() (int, error) {
	v, err := e.getCheckedI64(cabi.PropMediaVideoWidth, "Element.MediaVideoWidth")
	return int(v), err
}

// MediaVideoHeight returns WY_PROP_MEDIA_VIDEO_HEIGHT in pixels.
func (e *Element) MediaVideoHeight() (int, error) {
	v, err := e.getCheckedI64(cabi.PropMediaVideoHeight, "Element.MediaVideoHeight")
	return int(v), err
}

// MediaTitle returns WY_PROP_MEDIA_TITLE.
func (e *Element) MediaTitle() (string, error) {
	return e.getCheckedString(cabi.PropMediaTitle, "Element.MediaTitle")
}

// MediaError returns WY_PROP_MEDIA_ERROR (read-only diagnostic text).
func (e *Element) MediaError() (string, error) {
	return e.getCheckedString(cabi.PropMediaError, "Element.MediaError")
}

// MediaBuffering returns WY_PROP_MEDIA_BUFFERING.
func (e *Element) MediaBuffering() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaBuffering, "Element.MediaBuffering")
}

// MediaAudioOnly returns WY_PROP_MEDIA_AUDIO_ONLY.
func (e *Element) MediaAudioOnly() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaAudioOnly, "Element.MediaAudioOnly")
}

// SetMediaAudioOnly sets WY_PROP_MEDIA_AUDIO_ONLY; video frames are not drawn
// while enabled.
func (e *Element) SetMediaAudioOnly(audioOnly bool) error {
	const op = "Element.SetMediaAudioOnly"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropMediaAudioOnly, audioOnly, op)
}

// MediaBackendAvailable returns WY_PROP_MEDIA_BACKEND_AVAILABLE.
func (e *Element) MediaBackendAvailable() (bool, error) {
	return e.getCheckedBool(cabi.PropMediaBackendAvailable, "Element.MediaBackendAvailable")
}

// MediaBackendName returns WY_PROP_MEDIA_BACKEND_NAME (empty when unavailable).
func (e *Element) MediaBackendName() (string, error) {
	return e.getCheckedString(cabi.PropMediaBackendName, "Element.MediaBackendName")
}

// MediaBackgroundColor returns WY_PROP_MEDIA_BACKGROUND_COLOR.
func (e *Element) MediaBackgroundColor() (Color, error) {
	return e.getCheckedColor(cabi.PropMediaBackgroundColor, "Element.MediaBackgroundColor")
}

// SetMediaBackgroundColor sets the explicit local media background color.
func (e *Element) SetMediaBackgroundColor(color Color) error {
	const op = "Element.SetMediaBackgroundColor"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setColorProp(cabi.PropMediaBackgroundColor, color, op)
}

// MediaControlColor returns WY_PROP_MEDIA_CONTROL_COLOR.
func (e *Element) MediaControlColor() (Color, error) {
	return e.getCheckedColor(cabi.PropMediaControlColor, "Element.MediaControlColor")
}

// SetMediaControlColor sets the explicit local control icon/time color.
func (e *Element) SetMediaControlColor(color Color) error {
	const op = "Element.SetMediaControlColor"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setColorProp(cabi.PropMediaControlColor, color, op)
}

// MediaTrackColor returns WY_PROP_MEDIA_TRACK_COLOR.
func (e *Element) MediaTrackColor() (Color, error) {
	return e.getCheckedColor(cabi.PropMediaTrackColor, "Element.MediaTrackColor")
}

// SetMediaTrackColor sets the explicit local track/duration color.
func (e *Element) SetMediaTrackColor(color Color) error {
	const op = "Element.SetMediaTrackColor"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setColorProp(cabi.PropMediaTrackColor, color, op)
}

// MediaAccentColor returns WY_PROP_MEDIA_ACCENT_COLOR.
func (e *Element) MediaAccentColor() (Color, error) {
	return e.getCheckedColor(cabi.PropMediaAccentColor, "Element.MediaAccentColor")
}

// SetMediaAccentColor sets the explicit local accent/playback progress color.
func (e *Element) SetMediaAccentColor(color Color) error {
	const op = "Element.SetMediaAccentColor"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setColorProp(cabi.PropMediaAccentColor, color, op)
}

// MediaControlHeight returns WY_PROP_MEDIA_CONTROL_HEIGHT.
func (e *Element) MediaControlHeight() (float32, error) {
	v, err := e.getCheckedF64(cabi.PropMediaControlHeight, "Element.MediaControlHeight")
	return float32(v), err
}

// SetMediaControlHeight sets WY_PROP_MEDIA_CONTROL_HEIGHT in the native
// [20, 120] range.
func (e *Element) SetMediaControlHeight(height float32) error {
	const op = "Element.SetMediaControlHeight"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setF64Prop(cabi.PropMediaControlHeight, float64(height), op)
}

// ----- MediaView actions ---------------------------------------------------

// MediaPlay invokes WY_ACTION_MEDIA_PLAY. Missing or mismatched media cores
// preserve the structured StatusUnsupported error from the native component.
func (e *Element) MediaPlay() error {
	_, err := e.invokeWithOp("Element.MediaPlay", cabi.ActionMediaPlay)
	return err
}

// MediaPause invokes WY_ACTION_MEDIA_PAUSE.
func (e *Element) MediaPause() error {
	_, err := e.invokeWithOp("Element.MediaPause", cabi.ActionMediaPause)
	return err
}

// MediaStop invokes WY_ACTION_MEDIA_STOP.
func (e *Element) MediaStop() error {
	_, err := e.invokeWithOp("Element.MediaStop", cabi.ActionMediaStop)
	return err
}

// MediaToggle invokes WY_ACTION_MEDIA_TOGGLE (pause when playing, otherwise
// play).
func (e *Element) MediaToggle() error {
	_, err := e.invokeWithOp("Element.MediaToggle", cabi.ActionMediaToggle)
	return err
}

// MediaSeek invokes WY_ACTION_MEDIA_SEEK with an absolute millisecond
// position. Negative values return StatusInvalidArgument.
func (e *Element) MediaSeek(positionMS int64) error {
	_, err := e.invokeWithOp("Element.MediaSeek", cabi.ActionMediaSeek, cabi.MakeI64(positionMS))
	return err
}

// MediaSeekRelative invokes WY_ACTION_MEDIA_SEEK_RELATIVE with a signed
// millisecond delta (clamped to [0, duration] by the native component).
func (e *Element) MediaSeekRelative(deltaMS int64) error {
	_, err := e.invokeWithOp("Element.MediaSeekRelative", cabi.ActionMediaSeekRelative, cabi.MakeI64(deltaMS))
	return err
}

// MediaSetVolume invokes WY_ACTION_MEDIA_SET_VOLUME with a volume in [0, 1].
func (e *Element) MediaSetVolume(volume float64) error {
	_, err := e.invokeWithOp("Element.MediaSetVolume", cabi.ActionMediaSetVolume, cabi.MakeF64(volume))
	return err
}

// MediaMute invokes WY_ACTION_MEDIA_MUTE with an explicit bool argument.
func (e *Element) MediaMute(muted bool) error {
	_, err := e.invokeWithOp("Element.MediaMute", cabi.ActionMediaMute, cabi.MakeBool(muted))
	return err
}

// MediaToggleMute invokes WY_ACTION_MEDIA_MUTE with no argument, toggling the
// muted state.
func (e *Element) MediaToggleMute() error {
	_, err := e.invokeWithOp("Element.MediaToggleMute", cabi.ActionMediaMute)
	return err
}

// MediaReload invokes WY_ACTION_MEDIA_RELOAD, destroying/recreating the active
// player and reopening the current source. Missing media cores return the
// structured StatusUnsupported error and emit the backend-unavailable event.
func (e *Element) MediaReload() error {
	_, err := e.invokeWithOp("Element.MediaReload", cabi.ActionMediaReload)
	return err
}

// ----- MediaView queries ---------------------------------------------------

func (e *Element) queryMediaInt64(queryID uint32, op string) (int64, error) {
	if err := e.requireOwned(op); err != nil {
		return 0, err
	}
	var out int64
	found := false
	err := e.queryOp(op, queryID, nil, func(item *cabi.QueryItem) int {
		found = true
		switch item.Value.Kind {
		case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
			out = item.Value.I64
		case cabi.ValueU64:
			out = int64(item.Value.U64)
		}
		return cabi.QueryStop
	})
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "media query returned no record"}
	}
	return out, nil
}

// MediaQueryState returns WY_QUERY_MEDIA_STATE.
func (e *Element) MediaQueryState() (MediaState, error) {
	v, err := e.queryMediaInt64(cabi.QueryMediaState, "Element.MediaQueryState")
	return MediaState(v), err
}

// MediaQueryPosition returns WY_QUERY_MEDIA_POSITION in milliseconds.
func (e *Element) MediaQueryPosition() (int64, error) {
	return e.queryMediaInt64(cabi.QueryMediaPosition, "Element.MediaQueryPosition")
}

// MediaQueryDuration returns WY_QUERY_MEDIA_DURATION in milliseconds.
func (e *Element) MediaQueryDuration() (int64, error) {
	return e.queryMediaInt64(cabi.QueryMediaDuration, "Element.MediaQueryDuration")
}

// MediaBackend returns the decoded WY_QUERY_MEDIA_BACKEND snapshot, including
// availability, state, buffering, timing, stream flags, volume/rate and copied
// backend name/error strings.
func (e *Element) MediaBackend() (MediaBackendInfo, error) {
	const op = "Element.MediaBackend"
	if err := e.requireOwned(op); err != nil {
		return MediaBackendInfo{}, err
	}
	var out MediaBackendInfo
	found := false
	err := e.queryOp(op, cabi.QueryMediaBackend, nil, func(item *cabi.QueryItem) int {
		if item.Data != nil && item.DataSize >= uint64(cabi.SizeofComponentMediaBackend) {
			raw := *(*cabi.ComponentMediaBackend)(item.Data)
			out = mediaBackendFromC(raw)
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return MediaBackendInfo{}, err
	}
	if !found {
		return MediaBackendInfo{}, &Error{Op: op, Status: StatusInvalidState, Message: "media backend query returned no record"}
	}
	return out, nil
}

// ----- MediaView event subscriptions ---------------------------------------

func (e *Element) subscribeMediaEvent(eventID uint32, op string, fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassMedia), eventID, fn)
}

// OnMediaStateChanged subscribes to WY_COMPONENT_EVENT_MEDIA_STATE_CHANGED; the
// callback receives the new MediaState payload.
func (e *Element) OnMediaStateChanged(fn func(MediaState)) (*Subscription, error) {
	const op = "Element.OnMediaStateChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaStateChanged, op, func(ev Event) {
		fn(MediaState(ev.Int64))
	})
}

// OnMediaMetadataChanged subscribes to WY_COMPONENT_EVENT_MEDIA_METADATA_CHANGED;
// the callback receives the copied title text.
func (e *Element) OnMediaMetadataChanged(fn func(title string)) (*Subscription, error) {
	const op = "Element.OnMediaMetadataChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaMetadataChanged, op, func(ev Event) {
		fn(ev.Text)
	})
}

// OnMediaPositionChanged subscribes to WY_COMPONENT_EVENT_MEDIA_POSITION_CHANGED;
// the callback receives the throttled position in milliseconds.
func (e *Element) OnMediaPositionChanged(fn func(positionMS int64)) (*Subscription, error) {
	const op = "Element.OnMediaPositionChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaPositionChanged, op, func(ev Event) {
		fn(ev.Int64)
	})
}

// OnMediaEnded subscribes to WY_COMPONENT_EVENT_MEDIA_ENDED.
func (e *Element) OnMediaEnded(fn func()) (*Subscription, error) {
	const op = "Element.OnMediaEnded"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaEnded, op, func(Event) { fn() })
}

// OnMediaError subscribes to WY_COMPONENT_EVENT_MEDIA_ERROR; the callback
// receives the negative wy_status payload and copied error message.
func (e *Element) OnMediaError(fn func(status Status, message string)) (*Subscription, error) {
	const op = "Element.OnMediaError"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaError, op, func(ev Event) {
		fn(Status(ev.Int64), ev.Text)
	})
}

// OnMediaBuffering subscribes to WY_COMPONENT_EVENT_MEDIA_BUFFERING; the
// callback receives the buffering boolean payload.
func (e *Element) OnMediaBuffering(fn func(buffering bool)) (*Subscription, error) {
	const op = "Element.OnMediaBuffering"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaBuffering, op, func(ev Event) {
		fn(ev.Int64 != 0)
	})
}

// OnMediaBackendUnavailable subscribes to
// WY_COMPONENT_EVENT_MEDIA_BACKEND_UNAVAILABLE; the callback receives the
// negative wy_status payload and copied reason text.
func (e *Element) OnMediaBackendUnavailable(fn func(status Status, message string)) (*Subscription, error) {
	const op = "Element.OnMediaBackendUnavailable"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeMediaEvent(cabi.ComponentEventMediaBackendUnavailable, op, func(ev Event) {
		fn(Status(ev.Int64), ev.Text)
	})
}
