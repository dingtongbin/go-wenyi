// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestMediaViewConstants(t *testing.T) {
	if TypeMediaView != 29 || cabi.TypeMediaView != 29 {
		t.Fatalf("MediaView type = %d/%d, want 29", TypeMediaView, cabi.TypeMediaView)
	}
	states := []struct {
		got  MediaState
		want int32
		name string
	}{
		{MediaStateIdle, 0, "idle"},
		{MediaStateLoading, 1, "loading"},
		{MediaStatePlaying, 2, "playing"},
		{MediaStatePaused, 3, "paused"},
		{MediaStateStopped, 4, "stopped"},
		{MediaStateEnded, 5, "ended"},
		{MediaStateError, 6, "error"},
	}
	for _, tc := range states {
		if int32(tc.got) != tc.want || tc.got.String() != tc.name {
			t.Errorf("MediaState %d = %s, want %d/%s", tc.got, tc.got.String(), tc.want, tc.name)
		}
	}
	if MediaState(99).String() != "media_state" {
		t.Fatalf("unknown MediaState.String() = %q", MediaState(99).String())
	}
	props := []struct {
		got  Property
		want uint32
	}{
		{PropMediaSource, 0x0E01}, {PropMediaState, 0x0E02}, {PropMediaPositionMS, 0x0E03},
		{PropMediaDurationMS, 0x0E04}, {PropMediaVolume, 0x0E05}, {PropMediaMuted, 0x0E06},
		{PropMediaLoop, 0x0E07}, {PropMediaAutoplay, 0x0E08}, {PropMediaPlaybackRate, 0x0E09},
		{PropMediaControlsVisible, 0x0E0A}, {PropMediaHasAudio, 0x0E0B}, {PropMediaHasVideo, 0x0E0C},
		{PropMediaVideoWidth, 0x0E0D}, {PropMediaVideoHeight, 0x0E0E}, {PropMediaTitle, 0x0E0F},
		{PropMediaError, 0x0E10}, {PropMediaBuffering, 0x0E11}, {PropMediaAudioOnly, 0x0E12},
		{PropMediaBackendAvailable, 0x0E13}, {PropMediaBackendName, 0x0E14},
		{PropMediaBackgroundColor, 0x0E15}, {PropMediaControlColor, 0x0E16},
		{PropMediaTrackColor, 0x0E17}, {PropMediaAccentColor, 0x0E18},
		{PropMediaControlHeight, 0x0E19},
	}
	for _, tc := range props {
		if uint32(tc.got) != tc.want {
			t.Errorf("media property = 0x%x, want 0x%x", uint32(tc.got), tc.want)
		}
	}
	actions := []struct {
		got  Action
		want uint32
	}{
		{ActionMediaPlay, 0x0501}, {ActionMediaPause, 0x0502}, {ActionMediaStop, 0x0503},
		{ActionMediaToggle, 0x0504}, {ActionMediaSeek, 0x0505}, {ActionMediaSeekRelative, 0x0506},
		{ActionMediaSetVolume, 0x0507}, {ActionMediaMute, 0x0508}, {ActionMediaReload, 0x0509},
	}
	for _, tc := range actions {
		if uint32(tc.got) != tc.want {
			t.Errorf("media action = 0x%x, want 0x%x", uint32(tc.got), tc.want)
		}
	}
	if QueryMediaState != 0x0901 || QueryMediaPosition != 0x0902 ||
		QueryMediaDuration != 0x0903 || QueryMediaBackend != 0x0904 {
		t.Fatalf("media query IDs = %#x/%#x/%#x/%#x", QueryMediaState,
			QueryMediaPosition, QueryMediaDuration, QueryMediaBackend)
	}
	if EventClassMedia != 19 {
		t.Fatalf("EventClassMedia = %d, want 19", EventClassMedia)
	}
}

func TestMediaViewUnavailableCoreFallback(t *testing.T) {
	t.Setenv("WENYI_MEDIA_CORE", "wenyi_media_core_missing_does_not_exist.dll")
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	view, err := NewMediaViewE(root, NewStyle().Absolute().Left(0).Top(0).Width(320).Height(200))
	if err != nil {
		t.Fatalf("NewMediaViewE: %v", err)
	}
	if view.TypeID() != cabi.TypeMediaView || view.TypeID() != 29 {
		t.Fatalf("MediaView type id = %d, want 29", view.TypeID())
	}
	if bad := NewMediaView(nil, NewStyle()); bad == nil || bad.Err() == nil {
		t.Fatal("NewMediaView(nil) should record an error")
	} else {
		requireStatus(t, bad.Err(), StatusInvalidHandle)
	}
	if bad, err := NewMediaViewE(nil, NewStyle()); err == nil || bad != nil {
		t.Fatal("NewMediaViewE(nil) should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	if available, err := view.MediaBackendAvailable(); err != nil || available {
		t.Fatalf("MediaBackendAvailable = %v, %v, want false", available, err)
	}
	if name, err := view.MediaBackendName(); err != nil || name != "" {
		t.Fatalf("MediaBackendName = %q, %v, want empty", name, err)
	}
	if state, err := view.MediaState(); err != nil || state != MediaStateError {
		t.Fatalf("MediaState = %v, %v, want error", state, err)
	}
	mediaErr, err := view.MediaError()
	if err != nil || !strings.Contains(mediaErr, "media core") {
		t.Fatalf("MediaError = %q, %v, want media core diagnostic", mediaErr, err)
	}
	if source, err := view.MediaSource(); err != nil || source != "" {
		t.Fatalf("MediaSource = %q, %v", source, err)
	}
	if position, err := view.MediaPositionMS(); err != nil || position != 0 {
		t.Fatalf("MediaPositionMS = %d, %v", position, err)
	}
	if duration, err := view.MediaDurationMS(); err != nil || duration != 0 {
		t.Fatalf("MediaDurationMS = %d, %v", duration, err)
	}
	if volume, err := view.MediaVolume(); err != nil || volume != 1 {
		t.Fatalf("MediaVolume = %v, %v", volume, err)
	}
	if rate, err := view.MediaPlaybackRate(); err != nil || rate != 1 {
		t.Fatalf("MediaPlaybackRate = %v, %v", rate, err)
	}
	for _, tc := range []struct {
		name string
		call func() (bool, error)
		want bool
	}{
		{"MediaMuted", view.MediaMuted, false},
		{"MediaLoop", view.MediaLoop, false},
		{"MediaAutoplay", view.MediaAutoplay, false},
		{"MediaControlsVisible", view.MediaControlsVisible, true},
		{"MediaHasAudio", view.MediaHasAudio, false},
		{"MediaHasVideo", view.MediaHasVideo, false},
		{"MediaBuffering", view.MediaBuffering, false},
		{"MediaAudioOnly", view.MediaAudioOnly, false},
	} {
		got, err := tc.call()
		if err != nil || got != tc.want {
			t.Errorf("%s = %v, %v, want %v", tc.name, got, err, tc.want)
		}
	}
	if width, err := view.MediaVideoWidth(); err != nil || width != 0 {
		t.Fatalf("MediaVideoWidth = %d, %v", width, err)
	}
	if height, err := view.MediaVideoHeight(); err != nil || height != 0 {
		t.Fatalf("MediaVideoHeight = %d, %v", height, err)
	}
	if title, err := view.MediaTitle(); err != nil || title != "" {
		t.Fatalf("MediaTitle = %q, %v", title, err)
	}
	if bg, err := view.MediaBackgroundColor(); err != nil || bg != RGB(20, 20, 24) {
		t.Fatalf("MediaBackgroundColor = %v, %v", bg, err)
	}
	if control, err := view.MediaControlColor(); err != nil || control != RGB(235, 235, 235) {
		t.Fatalf("MediaControlColor = %v, %v", control, err)
	}
	if track, err := view.MediaTrackColor(); err != nil || track != RGB(90, 90, 96) {
		t.Fatalf("MediaTrackColor = %v, %v", track, err)
	}
	if accent, err := view.MediaAccentColor(); err != nil || accent != RGB(64, 140, 255) {
		t.Fatalf("MediaAccentColor = %v, %v", accent, err)
	}
	if height, err := view.MediaControlHeight(); err != nil || height != 36 {
		t.Fatalf("MediaControlHeight = %v, %v", height, err)
	}

	// Backend query and int64 queries preserve the unavailable state.
	backend, err := view.MediaBackend()
	if err != nil {
		t.Fatalf("MediaBackend: %v", err)
	}
	if backend.Available || backend.State != MediaStateError || backend.BackendName != "" ||
		!strings.Contains(backend.Error, "media core") || backend.Volume != 1 ||
		backend.PlaybackRate != 1 || backend.HasAudio || backend.HasVideo ||
		backend.VideoWidth != 0 || backend.VideoHeight != 0 {
		t.Fatalf("unavailable MediaBackend = %+v", backend)
	}
	if state, err := view.MediaQueryState(); err != nil || state != MediaStateError {
		t.Fatalf("MediaQueryState = %v, %v", state, err)
	}
	if pos, err := view.MediaQueryPosition(); err != nil || pos != 0 {
		t.Fatalf("MediaQueryPosition = %d, %v", pos, err)
	}
	if dur, err := view.MediaQueryDuration(); err != nil || dur != 0 {
		t.Fatalf("MediaQueryDuration = %d, %v", dur, err)
	}

	// Typed event subscriptions report the backend-unavailable transition.
	unavailableEvents := 0
	var lastStatus Status
	var lastMessage string
	stateEvents := 0
	sub, err := view.OnMediaBackendUnavailable(func(status Status, message string) {
		unavailableEvents++
		lastStatus = status
		lastMessage = message
	})
	if err != nil {
		t.Fatalf("OnMediaBackendUnavailable: %v", err)
	}
	defer sub.Close()
	stateSub, err := view.OnMediaStateChanged(func(MediaState) { stateEvents++ })
	if err != nil {
		t.Fatalf("OnMediaStateChanged: %v", err)
	}
	defer stateSub.Close()
	for _, bad := range []struct {
		op   string
		call func() error
	}{
		{"Element.OnMediaStateChanged", func() error { _, err := view.OnMediaStateChanged(nil); return err }},
		{"Element.OnMediaMetadataChanged", func() error { _, err := view.OnMediaMetadataChanged(nil); return err }},
		{"Element.OnMediaPositionChanged", func() error { _, err := view.OnMediaPositionChanged(nil); return err }},
		{"Element.OnMediaEnded", func() error { _, err := view.OnMediaEnded(nil); return err }},
		{"Element.OnMediaError", func() error { _, err := view.OnMediaError(nil); return err }},
		{"Element.OnMediaBuffering", func() error { _, err := view.OnMediaBuffering(nil); return err }},
		{"Element.OnMediaBackendUnavailable", func() error {
			_, err := view.OnMediaBackendUnavailable(nil)
			return err
		}},
	} {
		requireErrorStatusOp(t, bad.call(), StatusInvalidArgument, bad.op)
	}

	if err := view.SetMediaSource("test:video"); err != nil {
		t.Fatalf("SetMediaSource unavailable: %v", err)
	}
	if unavailableEvents != 1 || lastStatus != StatusUnsupported ||
		!strings.Contains(lastMessage, "media core") {
		t.Fatalf("backend unavailable event = count %d status %s message %q",
			unavailableEvents, lastStatus.Name(), lastMessage)
	}
	if source, err := view.MediaSource(); err != nil || source != "test:video" {
		t.Fatalf("MediaSource after set = %q, %v", source, err)
	}
	if state, err := view.MediaState(); err != nil || state != MediaStateError {
		t.Fatalf("MediaState after source = %v, %v", state, err)
	}
	if text, err := view.MediaError(); err != nil || text == "" {
		t.Fatalf("MediaError after source = %q, %v", text, err)
	}
	if stateEvents != 0 {
		t.Fatalf("unavailable source unexpectedly emitted %d state events", stateEvents)
	}

	// Actions preserve structured StatusUnsupported/InvalidState errors and
	// domain/code detail from the native component.
	if err := view.MediaPlay(); err == nil {
		t.Fatal("MediaPlay without core should fail")
	} else {
		structured := requireErrorStatusOp(t, err, StatusUnsupported, "Element.MediaPlay")
		if structured.Domain != DomainComponent || structured.Code != 202 || structured.Message == "" {
			t.Fatalf("MediaPlay structured error = %+v", structured)
		}
	}
	if err := view.MediaPause(); err == nil {
		t.Fatal("MediaPause without player should fail")
	} else {
		structured := requireErrorStatusOp(t, err, StatusInvalidState, "Element.MediaPause")
		if structured.Domain != DomainComponent || structured.Code != 201 {
			t.Fatalf("MediaPause structured error = %+v", structured)
		}
	}
	requireErrorStatusOp(t, view.MediaStop(), StatusInvalidState, "Element.MediaStop")
	requireErrorStatusOp(t, view.MediaToggle(), StatusUnsupported, "Element.MediaToggle")
	requireErrorStatusOp(t, view.MediaSeek(10), StatusUnsupported, "Element.MediaSeek")
	requireErrorStatusOp(t, view.MediaSeek(-1), StatusInvalidArgument, "Element.MediaSeek")
	requireErrorStatusOp(t, view.MediaSeekRelative(10), StatusUnsupported, "Element.MediaSeekRelative")
	requireErrorStatusOp(t, view.MediaReload(), StatusUnsupported, "Element.MediaReload")
	if unavailableEvents != 2 {
		t.Fatalf("reload backend unavailable events = %d, want 2", unavailableEvents)
	}
	if err := view.MediaSetVolume(0.5); err != nil {
		t.Fatalf("MediaSetVolume without player: %v", err)
	}
	if volume, _ := view.MediaVolume(); volume != 0.5 {
		t.Fatalf("MediaVolume after action = %v, want 0.5", volume)
	}
	requireErrorStatusOp(t, view.MediaSetVolume(2), StatusInvalidArgument, "Element.MediaSetVolume")
	requireErrorStatusOp(t, view.MediaSetVolume(math.NaN()), StatusInvalidArgument, "Element.MediaSetVolume")
	if err := view.MediaMute(true); err != nil {
		t.Fatalf("MediaMute(true): %v", err)
	}
	if muted, _ := view.MediaMuted(); !muted {
		t.Fatal("MediaMuted after MediaMute(true) = false")
	}
	if err := view.MediaToggleMute(); err != nil {
		t.Fatalf("MediaToggleMute: %v", err)
	}
	if muted, _ := view.MediaMuted(); muted {
		t.Fatal("MediaMuted after toggle = true")
	}
	if err := view.MediaMute(false); err != nil {
		t.Fatalf("MediaMute(false): %v", err)
	}

	// Explicit local controls/styles validate and reset to native defaults.
	requireErrorStatusOp(t, view.SetMediaVolume(1.5), StatusInvalidArgument, "Element.SetMediaVolume")
	requireErrorStatusOp(t, view.SetMediaPlaybackRate(0.1), StatusInvalidArgument, "Element.SetMediaPlaybackRate")
	requireErrorStatusOp(t, view.SetMediaControlHeight(10), StatusInvalidArgument, "Element.SetMediaControlHeight")
	if err := view.SetMediaPlaybackRate(2); err != nil {
		t.Fatalf("SetMediaPlaybackRate: %v", err)
	}
	if rate, _ := view.MediaPlaybackRate(); rate != 2 {
		t.Fatalf("MediaPlaybackRate = %v, want 2", rate)
	}
	if err := view.SetMediaLoop(true); err != nil {
		t.Fatalf("SetMediaLoop: %v", err)
	}
	if err := view.SetMediaAutoplay(true); err != nil {
		t.Fatalf("SetMediaAutoplay: %v", err)
	}
	if err := view.SetMediaControlsVisible(false); err != nil {
		t.Fatalf("SetMediaControlsVisible: %v", err)
	}
	if err := view.SetMediaAudioOnly(true); err != nil {
		t.Fatalf("SetMediaAudioOnly: %v", err)
	}
	if err := view.SetMediaBackgroundColor(RGB(11, 22, 33)); err != nil {
		t.Fatalf("SetMediaBackgroundColor: %v", err)
	}
	if err := view.SetMediaControlColor(RGB(44, 55, 66)); err != nil {
		t.Fatalf("SetMediaControlColor: %v", err)
	}
	if err := view.SetMediaTrackColor(RGB(77, 88, 99)); err != nil {
		t.Fatalf("SetMediaTrackColor: %v", err)
	}
	if err := view.SetMediaAccentColor(RGB(111, 122, 133)); err != nil {
		t.Fatalf("SetMediaAccentColor: %v", err)
	}
	if err := view.SetMediaControlHeight(24); err != nil {
		t.Fatalf("SetMediaControlHeight: %v", err)
	}
	if control, _ := view.MediaControlColor(); control != RGB(44, 55, 66) {
		t.Fatalf("MediaControlColor = %v", control)
	}
	if !func() bool { v, _ := view.MediaLoop(); return v }() ||
		!func() bool { v, _ := view.MediaAutoplay(); return v }() ||
		func() bool { v, _ := view.MediaControlsVisible(); return v }() ||
		!func() bool { v, _ := view.MediaAudioOnly(); return v }() {
		t.Fatal("local media flags did not round-trip")
	}
	if height, _ := view.MediaControlHeight(); height != 24 {
		t.Fatalf("MediaControlHeight = %v, want 24", height)
	}
	requireStatus(t, view.ResetProperty(PropMediaBackgroundColor), StatusOK)
	if bg, _ := view.MediaBackgroundColor(); bg != RGB(20, 20, 24) {
		t.Fatalf("reset MediaBackgroundColor = %v", bg)
	}
	requireStatus(t, view.ResetProperty(PropMediaControlHeight), StatusOK)
	if height, _ := view.MediaControlHeight(); height != 36 {
		t.Fatalf("reset MediaControlHeight = %v, want 36", height)
	}
	requireStatus(t, view.ResetProperty(PropMediaVolume), StatusOK)
	if volume, _ := view.MediaVolume(); volume != 1 {
		t.Fatalf("reset MediaVolume = %v", volume)
	}
	requireStatus(t, view.ResetProperty(PropMediaMuted), StatusOK)
	requireStatus(t, view.ResetProperty(PropMediaControlsVisible), StatusOK)
	if visible, _ := view.MediaControlsVisible(); !visible {
		t.Fatal("reset MediaControlsVisible = false, want true")
	}
	requireErrorStatusOp(t, view.ResetProperty(PropMediaState), StatusReadOnly, "Element.ResetProperty")
	if err := view.SetMany(map[Property]Value{PropMediaState: IntValue(2)}); err == nil {
		t.Fatal("SetMany on read-only media state should fail")
	} else {
		requireErrorStatusOp(t, err, StatusReadOnly, "Element.SetMany")
	}

	// Source reset and state query remain available without a backend.
	if err := view.SetMediaSource(""); err != nil {
		t.Fatalf("SetMediaSource empty: %v", err)
	}
	if source, _ := view.MediaSource(); source != "" {
		t.Fatalf("MediaSource after empty = %q", source)
	}

	// Tree snapshot/registry kind and wrong-thread/nil/stale handles.
	if err := view.SetDebugName("media.view"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("media.view")
	if node == nil || node.Kind != "media_view" || node.TypeID != cabi.TypeMediaView {
		t.Fatalf("MediaView tree node = %+v", node)
	}
	if tree, err := window.DumpTree(); err != nil || !strings.Contains(tree, `"kind":"canvas"`) {
		t.Fatalf("MediaView DumpTree err=%v tree=%s", err, tree)
	}

	runOffThread := func(call func() error) error {
		ch := make(chan error, 1)
		go func() { ch <- call() }()
		return <-ch
	}
	requireErrorStatusOp(t, runOffThread(view.MediaPlay), StatusWrongThread, "Element.MediaPlay")
	requireErrorStatusOp(t, runOffThread(func() error { return view.SetMediaSource("x") }),
		StatusWrongThread, "Element.SetMediaSource")
	requireErrorStatusOp(t, runOffThread(func() error { _, err := view.MediaBackend(); return err }),
		StatusWrongThread, "Element.MediaBackend")
	requireErrorStatusOp(t, runOffThread(func() error { return view.SetMediaVolume(0.2) }),
		StatusWrongThread, "Element.SetMediaVolume")

	var nilElement *Element
	requireErrorStatusOp(t, nilElement.MediaPlay(), StatusInvalidHandle, "Element.MediaPlay")
	requireErrorStatusOp(t, nilElement.SetMediaSource("x"), StatusInvalidHandle, "Element.SetMediaSource")
	if _, err := nilElement.MediaState(); err == nil {
		t.Fatal("nil MediaState should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaState")
	}
	if _, err := nilElement.MediaBackend(); err == nil {
		t.Fatal("nil MediaBackend should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaBackend")
	}

	if err := view.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	requireErrorStatusOp(t, view.MediaPlay(), StatusInvalidHandle, "Element.MediaPlay")
	requireErrorStatusOp(t, view.SetMediaSource("stale"), StatusInvalidHandle, "Element.SetMediaSource")
	if _, err := view.MediaState(); err == nil {
		t.Fatal("stale MediaState should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaState")
	}
	if _, err := view.MediaBackend(); err == nil {
		t.Fatal("stale MediaBackend should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaBackend")
	}
}

func TestMediaViewPlayback(t *testing.T) {
	fixture := buildMediaCoreFixture(t)
	if fixture == "" {
		t.Skip("playback fixture unavailable: set WENYI_MEDIA_CORE_FIXTURE to a built media-core DLL or provide g++ and the wenyi media_core_fixture.cpp source")
	}
	exe, err := os.Executable()
	if err != nil {
		t.Fatalf("os.Executable: %v", err)
	}
	cmd := exec.Command(exe, "-test.run=^TestMediaViewHelperProcess$", "-test.v")
	env := make([]string, 0, len(os.Environ())+2)
	for _, entry := range os.Environ() {
		if strings.HasPrefix(entry, "WENYI_MEDIA_CORE=") || strings.HasPrefix(entry, "GO_WENYI_MEDIA_HELPER=") {
			continue
		}
		env = append(env, entry)
	}
	env = append(env, "GO_WENYI_MEDIA_HELPER=playback", "WENYI_MEDIA_CORE="+fixture)
	cmd.Env = env
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("media playback helper failed: %v\n%s", err, output)
	}
}

func TestMediaViewHelperProcess(t *testing.T) {
	if os.Getenv("GO_WENYI_MEDIA_HELPER") != "playback" {
		return
	}
	runMediaPlayback(t)
}

func buildMediaCoreFixture(t *testing.T) string {
	t.Helper()
	if path := os.Getenv("WENYI_MEDIA_CORE_FIXTURE"); path != "" {
		if info, err := os.Stat(path); err == nil && !info.IsDir() {
			return path
		}
		t.Fatalf("WENYI_MEDIA_CORE_FIXTURE points to a missing file: %q", path)
	}
	var sourceRoot, source string
	candidates := make([]string, 0, 4)
	if root := os.Getenv("WENYI_ROOT"); root != "" {
		candidates = append(candidates, root)
	}
	if lib := os.Getenv("WENYI_LIBRARY"); lib != "" {
		// <root>/build/shared/libwenyi.dll -> <root>
		candidates = append(candidates, filepath.Clean(filepath.Join(filepath.Dir(lib), "..", "..")))
	}
	candidates = append(candidates,
		filepath.Join("..", "..", "..", "wenyi"),
		filepath.Join("..", "..", "wenyi"),
	)
	for _, root := range candidates {
		candidate := filepath.Join(root, "media", "tests", "media_core_fixture.cpp")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			sourceRoot = filepath.Clean(root)
			source = candidate
			break
		}
	}
	if source == "" {
		return ""
	}
	if runtime.GOOS != "windows" {
		return ""
	}
	compiler := ""
	if env := os.Getenv("CXX"); env != "" {
		if path, err := exec.LookPath(env); err == nil {
			compiler = path
		}
	}
	if compiler == "" {
		if path, err := exec.LookPath("g++"); err == nil {
			compiler = path
		}
	}
	if compiler == "" {
		if info, err := os.Stat(`C:\msys64\ucrt64\bin\g++.exe`); err == nil && !info.IsDir() {
			compiler = `C:\msys64\ucrt64\bin\g++.exe`
		}
	}
	if compiler == "" {
		return ""
	}
	include := filepath.Join(sourceRoot, "include")
	if info, err := os.Stat(filepath.Join(include, "wenyi", "wenyi_media_core.h")); err != nil || info.IsDir() {
		return ""
	}
	out := filepath.Join(t.TempDir(), "wenyi_media_core_fixture.dll")
	cmd := exec.Command(compiler,
		"-std=c++20", "-O2", "-shared", "-static",
		"-DWY_MEDIA_CORE_IMPLEMENTATION=1",
		"-I", include,
		"-o", out, source,
	)
	start := time.Now()
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("compile media core fixture: %v\n%s", err, output)
	}
	t.Logf("compiled test-only media core fixture in %s", time.Since(start))
	return out
}

func mediaCaptureColor(t *testing.T, window *Window, x, y int) Color {
	t.Helper()
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer img.Close()
	pixels, width, height, stride := img.Data()
	if x < 0 || y < 0 || x >= width || y >= height || len(pixels) < stride*height {
		t.Fatalf("capture pixel (%d,%d) outside %dx%d stride %d bytes %d", x, y, width, height, stride, len(pixels))
	}
	return capturedRGBAAt(pixels, stride, x, y)
}

func requireMediaColor(t *testing.T, got, want Color, tol int, label string) {
	t.Helper()
	if colorDistance(got, want) > tol {
		t.Fatalf("%s color = %+v, want %+v (tol %d)", label, got, want, tol)
	}
}

func mediaClick(t *testing.T, window *Window, x, y float32) {
	t.Helper()
	if err := window.InjectPointer(PointerDown, x, y, PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down (%v,%v): %v", x, y, err)
	}
	if err := window.InjectPointer(PointerUp, x, y, PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer up (%v,%v): %v", x, y, err)
	}
}

func runMediaPlayback(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	view, err := NewMediaViewE(root, NewStyle().Absolute().Left(0).Top(0).Width(320).Height(200))
	if err != nil {
		t.Fatalf("NewMediaViewE: %v", err)
	}

	backend, err := view.MediaBackend()
	if err != nil {
		t.Fatalf("MediaBackend: %v", err)
	}
	if !backend.Available || backend.BackendName != "wenyi-media-test-core" || backend.Error != "" ||
		backend.State != MediaStateIdle || backend.Buffering || backend.PositionMS != 0 ||
		backend.DurationMS != 0 || backend.Volume != 1 || backend.PlaybackRate != 1 ||
		backend.HasAudio || backend.HasVideo || backend.Muted || backend.Loop {
		t.Fatalf("initial backend = %+v", backend)
	}
	if available, _ := view.MediaBackendAvailable(); !available {
		t.Fatal("MediaBackendAvailable = false with fixture")
	}
	if name, _ := view.MediaBackendName(); name != "wenyi-media-test-core" {
		t.Fatalf("MediaBackendName = %q", name)
	}
	if state, _ := view.MediaState(); state != MediaStateIdle {
		t.Fatalf("initial MediaState = %v", state)
	}

	var stateChanges, metadataChanges, positionChanges, endedCount, errorCount, bufferingCount int
	var backendUnavailable int
	var lastState MediaState
	var lastMetadata string
	var lastPosition int64 = -1
	var lastBuffering bool
	var lastErrorStatus Status
	var lastErrorMessage string
	stateSub, err := view.OnMediaStateChanged(func(state MediaState) {
		stateChanges++
		lastState = state
	})
	if err != nil {
		t.Fatalf("OnMediaStateChanged: %v", err)
	}
	defer stateSub.Close()
	metadataSub, err := view.OnMediaMetadataChanged(func(title string) {
		metadataChanges++
		lastMetadata = title
	})
	if err != nil {
		t.Fatalf("OnMediaMetadataChanged: %v", err)
	}
	defer metadataSub.Close()
	positionSub, err := view.OnMediaPositionChanged(func(position int64) {
		positionChanges++
		lastPosition = position
	})
	if err != nil {
		t.Fatalf("OnMediaPositionChanged: %v", err)
	}
	defer positionSub.Close()
	endedSub, err := view.OnMediaEnded(func() { endedCount++ })
	if err != nil {
		t.Fatalf("OnMediaEnded: %v", err)
	}
	defer endedSub.Close()
	errorSub, err := view.OnMediaError(func(status Status, message string) {
		errorCount++
		lastErrorStatus = status
		lastErrorMessage = message
	})
	if err != nil {
		t.Fatalf("OnMediaError: %v", err)
	}
	defer errorSub.Close()
	bufferingSub, err := view.OnMediaBuffering(func(buffering bool) {
		bufferingCount++
		lastBuffering = buffering
	})
	if err != nil {
		t.Fatalf("OnMediaBuffering: %v", err)
	}
	defer bufferingSub.Close()
	unavailableSub, err := view.OnMediaBackendUnavailable(func(Status, string) { backendUnavailable++ })
	if err != nil {
		t.Fatalf("OnMediaBackendUnavailable: %v", err)
	}
	defer unavailableSub.Close()

	frameEven := Color{R: 200, G: 70, B: 60, A: 255}
	frameOdd := Color{R: 60, G: 170, B: 200, A: 255}
	mediaBg := Color{R: 20, G: 20, B: 24, A: 255}
	// Source setup yields paused metadata and the first decoded frame.
	if err := view.SetMediaSource("test:video"); err != nil {
		t.Fatalf("SetMediaSource: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStatePaused {
		t.Fatalf("state after source = %v", state)
	}
	if duration, _ := view.MediaDurationMS(); duration != 4000 {
		t.Fatalf("duration = %d, want 4000", duration)
	}
	if title, _ := view.MediaTitle(); title != "Test Clip" {
		t.Fatalf("title = %q", title)
	}
	if source, _ := view.MediaSource(); source != "test:video" {
		t.Fatalf("source = %q", source)
	}
	if hasAudio, _ := view.MediaHasAudio(); !hasAudio {
		t.Fatal("MediaHasAudio = false")
	}
	if hasVideo, _ := view.MediaHasVideo(); !hasVideo {
		t.Fatal("MediaHasVideo = false")
	}
	if width, _ := view.MediaVideoWidth(); width != 64 {
		t.Fatalf("video width = %d", width)
	}
	if height, _ := view.MediaVideoHeight(); height != 48 {
		t.Fatalf("video height = %d", height)
	}
	if mediaErr, _ := view.MediaError(); mediaErr != "" {
		t.Fatalf("unexpected media error %q", mediaErr)
	}
	if stateChanges < 1 || metadataChanges < 1 || lastState != MediaStatePaused ||
		lastMetadata != "Test Clip" {
		t.Fatalf("source events state=%d/%v metadata=%d/%q",
			stateChanges, lastState, metadataChanges, lastMetadata)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit source: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameEven, 1, "first frame center")
	requireMediaColor(t, mediaCaptureColor(t, window, 100, 40), frameEven, 1, "first frame upper")
	requireMediaColor(t, mediaCaptureColor(t, window, 60, 10), frameEven, 1, "first frame corner")

	// Deterministic frame stepping and throttled position event.
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStatePlaying {
		t.Fatalf("state after play = %v", state)
	}
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("App.Frame: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 100 {
		t.Fatalf("position = %d, want 100", pos)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameOdd, 1, "second frame center")
	if err := view.MediaPause(); err != nil {
		t.Fatalf("MediaPause: %v", err)
	}
	if err := app.Frame(0.2); err != nil {
		t.Fatalf("App.Frame paused: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 100 {
		t.Fatalf("paused position = %d, want 100", pos)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameOdd, 1, "paused frame center")
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay again: %v", err)
	}
	for i := 0; i < 5; i++ {
		if err := app.Frame(0.1); err != nil {
			t.Fatalf("App.Frame %d: %v", i, err)
		}
	}
	if pos, _ := view.MediaPositionMS(); pos != 600 {
		t.Fatalf("position after 500ms = %d, want 600", pos)
	}
	if positionChanges != 1 || lastPosition != 600 {
		t.Fatalf("position events = %d last=%d, want 1/600", positionChanges, lastPosition)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameEven, 1, "even frame center")

	// Seeking, relative seek, clamping and playback rate.
	if err := view.MediaPause(); err != nil {
		t.Fatalf("MediaPause: %v", err)
	}
	if err := view.MediaSeek(1500); err != nil {
		t.Fatalf("MediaSeek: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 1500 {
		t.Fatalf("seek position = %d", pos)
	}
	if err := view.MediaSeekRelative(-500); err != nil {
		t.Fatalf("MediaSeekRelative(-500): %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 1000 {
		t.Fatalf("relative seek position = %d", pos)
	}
	if err := view.MediaSeekRelative(100000); err != nil {
		t.Fatalf("MediaSeekRelative clamp: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 4000 {
		t.Fatalf("clamped position = %d", pos)
	}
	requireErrorStatusOp(t, view.MediaSeek(-1), StatusInvalidArgument, "Element.MediaSeek")
	if err := view.MediaSeek(0); err != nil {
		t.Fatalf("MediaSeek(0): %v", err)
	}
	if err := view.SetMediaPlaybackRate(2); err != nil {
		t.Fatalf("SetMediaPlaybackRate(2): %v", err)
	}
	if rate, _ := view.MediaPlaybackRate(); rate != 2 {
		t.Fatalf("rate = %v", rate)
	}
	requireErrorStatusOp(t, view.SetMediaPlaybackRate(0.1), StatusInvalidArgument, "Element.SetMediaPlaybackRate")
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay rate: %v", err)
	}
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("App.Frame rate: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 200 {
		t.Fatalf("rate 2 position = %d, want 200", pos)
	}
	if err := view.MediaPause(); err != nil {
		t.Fatalf("MediaPause rate: %v", err)
	}
	requireStatus(t, view.SetMediaPlaybackRate(1), StatusOK)

	// Loop and ended transitions.
	if err := view.SetMediaLoop(true); err != nil {
		t.Fatalf("SetMediaLoop: %v", err)
	}
	if loop, _ := view.MediaLoop(); !loop {
		t.Fatal("MediaLoop = false")
	}
	if err := view.MediaSeek(3900); err != nil {
		t.Fatalf("MediaSeek loop: %v", err)
	}
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay loop: %v", err)
	}
	if err := app.Frame(0.2); err != nil {
		t.Fatalf("App.Frame loop: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStatePlaying {
		t.Fatalf("loop state = %v", state)
	}
	if pos, _ := view.MediaPositionMS(); pos != 100 {
		t.Fatalf("loop position = %d, want 100", pos)
	}
	if err := view.MediaPause(); err != nil {
		t.Fatalf("MediaPause loop: %v", err)
	}
	if err := view.SetMediaLoop(false); err != nil {
		t.Fatalf("SetMediaLoop(false): %v", err)
	}
	if err := view.MediaSeek(3900); err != nil {
		t.Fatalf("MediaSeek end: %v", err)
	}
	endedBefore := endedCount
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay end: %v", err)
	}
	if err := app.Frame(0.2); err != nil {
		t.Fatalf("App.Frame end: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStateEnded {
		t.Fatalf("ended state = %v", state)
	}
	if pos, _ := view.MediaPositionMS(); pos != 4000 {
		t.Fatalf("ended position = %d", pos)
	}
	if endedCount != endedBefore+1 {
		t.Fatalf("ended events = %d, want %d", endedCount, endedBefore+1)
	}
	if err := view.MediaStop(); err != nil {
		t.Fatalf("MediaStop: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStateStopped {
		t.Fatalf("stopped state = %v", state)
	}
	if pos, _ := view.MediaPositionMS(); pos != 0 {
		t.Fatalf("stopped position = %d", pos)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit stop: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), mediaBg, 1, "stopped background")

	// Volume, mute and property resets.
	requireStatus(t, view.SetMediaVolume(0.25), StatusOK)
	if volume, _ := view.MediaVolume(); volume != 0.25 {
		t.Fatalf("volume = %v", volume)
	}
	requireErrorStatusOp(t, view.SetMediaVolume(1.5), StatusInvalidArgument, "Element.SetMediaVolume")
	if err := view.MediaSetVolume(0.5); err != nil {
		t.Fatalf("MediaSetVolume(0.5): %v", err)
	}
	if volume, _ := view.MediaVolume(); volume != 0.5 {
		t.Fatalf("volume after action = %v", volume)
	}
	requireErrorStatusOp(t, view.MediaSetVolume(2), StatusInvalidArgument, "Element.MediaSetVolume")
	if err := view.MediaToggleMute(); err != nil {
		t.Fatalf("MediaToggleMute: %v", err)
	}
	if muted, _ := view.MediaMuted(); !muted {
		t.Fatal("MediaToggleMute did not mute")
	}
	if err := view.MediaMute(false); err != nil {
		t.Fatalf("MediaMute(false): %v", err)
	}
	if muted, _ := view.MediaMuted(); muted {
		t.Fatal("MediaMute(false) left muted")
	}
	if err := view.MediaToggleMute(); err != nil {
		t.Fatalf("MediaToggleMute again: %v", err)
	}
	requireStatus(t, view.ResetProperty(PropMediaVolume), StatusOK)
	if volume, _ := view.MediaVolume(); volume != 1 {
		t.Fatalf("reset volume = %v", volume)
	}
	requireStatus(t, view.ResetProperty(PropMediaMuted), StatusOK)
	if muted, _ := view.MediaMuted(); muted {
		t.Fatal("reset muted = true")
	}
	requireStatus(t, view.SetMediaControlHeight(24), StatusOK)
	if height, _ := view.MediaControlHeight(); height != 24 {
		t.Fatalf("control height = %v", height)
	}
	requireStatus(t, view.ResetProperty(PropMediaControlHeight), StatusOK)
	if height, _ := view.MediaControlHeight(); height != 36 {
		t.Fatalf("reset control height = %v", height)
	}
	requireErrorStatusOp(t, view.ResetProperty(PropMediaState), StatusReadOnly, "Element.ResetProperty")
	if err := view.SetMany(map[Property]Value{PropMediaState: IntValue(2)}); err == nil {
		t.Fatal("SetMany read-only state should fail")
	} else {
		requireErrorStatusOp(t, err, StatusReadOnly, "Element.SetMany")
	}

	// Explicit local colors round-trip and reset.
	if err := view.SetMediaBackgroundColor(RGB(11, 22, 33)); err != nil {
		t.Fatalf("SetMediaBackgroundColor: %v", err)
	}
	if color, _ := view.MediaBackgroundColor(); color != RGB(11, 22, 33) {
		t.Fatalf("background color = %v", color)
	}
	requireStatus(t, view.ResetProperty(PropMediaBackgroundColor), StatusOK)
	if color, _ := view.MediaBackgroundColor(); color != mediaBg {
		t.Fatalf("reset background color = %v", color)
	}
	if err := view.SetMediaControlColor(RGB(44, 55, 66)); err != nil ||
		func() bool { c, _ := view.MediaControlColor(); return c != RGB(44, 55, 66) }() {
		t.Fatalf("control color round-trip: %v", err)
	}
	if err := view.SetMediaTrackColor(RGB(77, 88, 99)); err != nil ||
		func() bool { c, _ := view.MediaTrackColor(); return c != RGB(77, 88, 99) }() {
		t.Fatalf("track color round-trip: %v", err)
	}
	if err := view.SetMediaAccentColor(RGB(111, 122, 133)); err != nil ||
		func() bool { c, _ := view.MediaAccentColor(); return c != RGB(111, 122, 133) }() {
		t.Fatalf("accent color round-trip: %v", err)
	}

	// Audio-only source and audio-only rendering of video media.
	if err := view.SetMediaSource("test:audio"); err != nil {
		t.Fatalf("SetMediaSource audio: %v", err)
	}
	if hasAudio, _ := view.MediaHasAudio(); !hasAudio {
		t.Fatal("audio source MediaHasAudio = false")
	}
	if hasVideo, _ := view.MediaHasVideo(); hasVideo {
		t.Fatal("audio source MediaHasVideo = true")
	}
	if title, _ := view.MediaTitle(); title != "Test Audio" {
		t.Fatalf("audio title = %q", title)
	}
	if duration, _ := view.MediaDurationMS(); duration != 3000 {
		t.Fatalf("audio duration = %d", duration)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit audio: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 100, 80), mediaBg, 1, "audio-only background")
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay audio: %v", err)
	}
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("App.Frame audio: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 100 {
		t.Fatalf("audio position = %d", pos)
	}
	if err := view.SetMediaAudioOnly(true); err != nil {
		t.Fatalf("SetMediaAudioOnly(true): %v", err)
	}
	if audioOnly, _ := view.MediaAudioOnly(); !audioOnly {
		t.Fatal("MediaAudioOnly = false")
	}
	if err := view.SetMediaSource("test:video"); err != nil {
		t.Fatalf("SetMediaSource video audio-only: %v", err)
	}
	if hasVideo, _ := view.MediaHasVideo(); !hasVideo {
		t.Fatal("audio-only video source MediaHasVideo = false")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit audio-only: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 100, 80), mediaBg, 1, "audio-only video background")
	if err := view.SetMediaAudioOnly(false); err != nil {
		t.Fatalf("SetMediaAudioOnly(false): %v", err)
	}
	if err := view.MediaPlay(); err != nil {
		t.Fatalf("MediaPlay video: %v", err)
	}
	if err := app.Frame(0.1); err != nil {
		t.Fatalf("App.Frame video: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameOdd, 1, "video frame after audio-only")
	if err := view.MediaPause(); err != nil {
		t.Fatalf("MediaPause video: %v", err)
	}

	// Transport controls visibility and pointer/keyboard input.
	if err := view.MediaSeek(0); err != nil {
		t.Fatalf("MediaSeek controls: %v", err)
	}
	if err := view.SetMediaControlsVisible(false); err != nil {
		t.Fatalf("SetMediaControlsVisible(false): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit controls hidden: %v", err)
	}
	mediaClick(t, window, 18, 182)
	if state, _ := view.MediaState(); state != MediaStatePaused {
		t.Fatalf("click hidden controls toggled state to %v", state)
	}
	if err := view.SetMediaControlsVisible(true); err != nil {
		t.Fatalf("SetMediaControlsVisible(true): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit controls shown: %v", err)
	}
	mediaClick(t, window, 18, 182)
	if state, _ := view.MediaState(); state != MediaStatePlaying {
		t.Fatalf("play control click state = %v, want playing", state)
	}
	mediaClick(t, window, 18, 182)
	if state, _ := view.MediaState(); state != MediaStatePaused {
		t.Fatalf("pause control click state = %v, want paused", state)
	}
	mutedBefore := func() bool { v, _ := view.MediaMuted(); return v }()
	mediaClick(t, window, 46, 182)
	if muted, _ := view.MediaMuted(); muted == mutedBefore {
		t.Fatalf("mute control click did not toggle muted=%v", muted)
	}
	mediaClick(t, window, 46, 182)
	if muted, _ := view.MediaMuted(); muted != mutedBefore {
		t.Fatalf("second mute click did not restore muted=%v", muted)
	}
	if err := window.InjectPointer(PointerDown, 105.5, 182, PointerButtonLeft); err != nil {
		t.Fatalf("progress down: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos < 998 || pos > 1002 {
		t.Fatalf("progress click position = %d, want ~1000", pos)
	}
	if err := window.InjectPointer(PointerMove, 184.5, 182, PointerButtonLeft); err != nil {
		t.Fatalf("progress move: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos < 2998 || pos > 3002 {
		t.Fatalf("progress drag position = %d, want ~3000", pos)
	}
	if err := window.InjectPointer(PointerUp, 184.5, 182, PointerButtonLeft); err != nil {
		t.Fatalf("progress up: %v", err)
	}

	// Focus and keyboard controls.
	if err := view.Focus(); err != nil {
		t.Fatalf("Focus: %v", err)
	}
	if !view.Focused() {
		t.Fatal("MediaView not focused")
	}
	const (
		keySpace = 32
		keyLeft  = 37
		keyUp    = 38
		keyRight = 39
		keyDown  = 40
	)
	if err := window.InjectKey(KeyDown, keySpace, 0); err != nil {
		t.Fatalf("InjectKey space: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStatePlaying {
		t.Fatalf("space key state = %v, want playing", state)
	}
	if err := window.InjectKey(KeyDown, keySpace, 0); err != nil {
		t.Fatalf("InjectKey space 2: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStatePaused {
		t.Fatalf("space key state 2 = %v, want paused", state)
	}
	mutedBeforeKey := func() bool { v, _ := view.MediaMuted(); return v }()
	if err := window.InjectKey(KeyDown, 'm', 0); err != nil {
		t.Fatalf("InjectKey m: %v", err)
	}
	if muted, _ := view.MediaMuted(); muted == mutedBeforeKey {
		t.Fatal("m key did not toggle muted")
	}
	if err := view.MediaSeek(1000); err != nil {
		t.Fatalf("MediaSeek keyboard: %v", err)
	}
	if err := window.InjectKey(KeyDown, keyRight, 0); err != nil {
		t.Fatalf("InjectKey right: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 4000 {
		t.Fatalf("right key position = %d, want 4000", pos)
	}
	if err := window.InjectKey(KeyDown, keyLeft, 0); err != nil {
		t.Fatalf("InjectKey left: %v", err)
	}
	if pos, _ := view.MediaPositionMS(); pos != 0 {
		t.Fatalf("left key position = %d, want 0", pos)
	}
	if err := view.SetMediaVolume(0.5); err != nil {
		t.Fatalf("SetMediaVolume keyboard: %v", err)
	}
	if err := window.InjectKey(KeyDown, keyUp, 0); err != nil {
		t.Fatalf("InjectKey up: %v", err)
	}
	if volume, _ := view.MediaVolume(); math.Abs(volume-0.55) > 1e-9 {
		t.Fatalf("up key volume = %v, want 0.55", volume)
	}
	if err := window.InjectKey(KeyDown, keyDown, 0); err != nil {
		t.Fatalf("InjectKey down: %v", err)
	}
	if volume, _ := view.MediaVolume(); math.Abs(volume-0.5) > 1e-9 {
		t.Fatalf("down key volume = %v, want 0.5", volume)
	}

	// Error and buffering state transitions/events.
	errorBefore := errorCount
	if err := view.SetMediaSource("test:error"); err != nil {
		t.Fatalf("SetMediaSource error: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStateError {
		t.Fatalf("error source state = %v", state)
	}
	if message, _ := view.MediaError(); message != "test decode error" {
		t.Fatalf("MediaError = %q", message)
	}
	if errorCount != errorBefore+1 || lastErrorStatus != StatusIO ||
		lastErrorMessage != "test decode error" {
		t.Fatalf("error events count=%d status=%s message=%q",
			errorCount, lastErrorStatus.Name(), lastErrorMessage)
	}
	requireErrorStatusOp(t, view.MediaPlay(), StatusInvalidState, "Element.MediaPlay")

	bufferingBefore := bufferingCount
	if err := view.SetMediaSource("test:slow"); err != nil {
		t.Fatalf("SetMediaSource slow: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStateLoading {
		t.Fatalf("slow state = %v", state)
	}
	if buffering, _ := view.MediaBuffering(); !buffering {
		t.Fatal("slow MediaBuffering = false")
	}
	if mediaErr, _ := view.MediaError(); mediaErr != "" {
		t.Fatalf("slow error = %q", mediaErr)
	}
	if bufferingCount != bufferingBefore+1 || !lastBuffering {
		t.Fatalf("buffering events count=%d last=%v", bufferingCount, lastBuffering)
	}
	for i := 0; i < 3; i++ {
		if err := app.Frame(0.1); err != nil {
			t.Fatalf("App.Frame slow %d: %v", i, err)
		}
	}
	if state, _ := view.MediaState(); state != MediaStatePaused {
		t.Fatalf("slow completion state = %v", state)
	}
	if buffering, _ := view.MediaBuffering(); buffering {
		t.Fatal("slow completion MediaBuffering = true")
	}
	if lastBuffering {
		t.Fatal("last buffering event = true after completion")
	}
	if title, _ := view.MediaTitle(); title != "Slow Clip" {
		t.Fatalf("slow title = %q", title)
	}
	if duration, _ := view.MediaDurationMS(); duration != 3000 {
		t.Fatalf("slow duration = %d", duration)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit slow: %v", err)
	}
	requireMediaColor(t, mediaCaptureColor(t, window, 160, 80), frameEven, 1, "slow frame center")

	// Queries and backend snapshot.
	if state, err := view.MediaQueryState(); err != nil || state != MediaStatePaused {
		t.Fatalf("MediaQueryState = %v, %v", state, err)
	}
	if duration, err := view.MediaQueryDuration(); err != nil || duration != 3000 {
		t.Fatalf("MediaQueryDuration = %d, %v", duration, err)
	}
	propPosition, _ := view.MediaPositionMS()
	if position, err := view.MediaQueryPosition(); err != nil || position != propPosition {
		t.Fatalf("MediaQueryPosition = %d, %v, prop=%d", position, err, propPosition)
	}
	backend, err = view.MediaBackend()
	if err != nil {
		t.Fatalf("MediaBackend: %v", err)
	}
	if !backend.Available || backend.State != MediaStatePaused || backend.DurationMS != 3000 ||
		backend.VideoWidth != 64 || backend.VideoHeight != 48 || !backend.HasAudio || !backend.HasVideo ||
		backend.BackendName != "wenyi-media-test-core" || backend.Error != "" {
		t.Fatalf("playback backend = %+v", backend)
	}

	// Autoplay and reload on a separate component.
	autoplay, err := NewMediaViewE(root, NewStyle().Absolute().Left(0).Top(0).Width(320).Height(200))
	if err != nil {
		t.Fatalf("NewMediaViewE autoplay: %v", err)
	}
	if err := autoplay.SetMediaAutoplay(true); err != nil {
		t.Fatalf("SetMediaAutoplay: %v", err)
	}
	if err := autoplay.SetMediaSource("test:video"); err != nil {
		t.Fatalf("autoplay source: %v", err)
	}
	if state, _ := autoplay.MediaState(); state != MediaStatePlaying {
		t.Fatalf("autoplay state = %v, want playing", state)
	}
	if err := autoplay.MediaReload(); err != nil {
		t.Fatalf("MediaReload: %v", err)
	}
	if state, _ := autoplay.MediaState(); state != MediaStatePlaying {
		t.Fatalf("reload state = %v, want playing", state)
	}
	if pos, _ := autoplay.MediaPositionMS(); pos != 0 {
		t.Fatalf("reload position = %d, want 0", pos)
	}
	if err := autoplay.Destroy(); err != nil {
		t.Fatalf("destroy autoplay: %v", err)
	}

	// Empty source resets metadata/state.
	if err := view.SetMediaSource(""); err != nil {
		t.Fatalf("SetMediaSource empty: %v", err)
	}
	if state, _ := view.MediaState(); state != MediaStateIdle {
		t.Fatalf("empty source state = %v, want idle", state)
	}
	if duration, _ := view.MediaDurationMS(); duration != 0 {
		t.Fatalf("empty source duration = %d", duration)
	}
	if title, _ := view.MediaTitle(); title != "" {
		t.Fatalf("empty source title = %q", title)
	}
	if hasAudio, _ := view.MediaHasAudio(); hasAudio {
		t.Fatal("empty source MediaHasAudio = true")
	}
	if hasVideo, _ := view.MediaHasVideo(); hasVideo {
		t.Fatal("empty source MediaHasVideo = true")
	}

	// Destroy/churn cleanup and stale-handle errors.
	for i := 0; i < 4; i++ {
		churn, err := NewMediaViewE(root, NewStyle().Absolute().Left(0).Top(0).Width(320).Height(200))
		if err != nil {
			t.Fatalf("churn NewMediaViewE: %v", err)
		}
		if err := churn.SetMediaSource("test:video"); err != nil {
			t.Fatalf("churn source: %v", err)
		}
		if err := churn.MediaPlay(); err != nil {
			t.Fatalf("churn play: %v", err)
		}
		if err := app.Frame(0.1); err != nil {
			t.Fatalf("churn frame: %v", err)
		}
		if err := churn.Destroy(); err != nil {
			t.Fatalf("churn destroy: %v", err)
		}
	}
	if err := view.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	requireErrorStatusOp(t, view.MediaPlay(), StatusInvalidHandle, "Element.MediaPlay")
	if _, err := view.MediaState(); err == nil {
		t.Fatal("stale MediaState expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaState")
	}
	if _, err := view.MediaBackend(); err == nil {
		t.Fatal("stale MediaBackend expected error")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.MediaBackend")
	}
	requireErrorStatusOp(t, view.Destroy(), StatusInvalidHandle, "Element.Destroy")
	if backendUnavailable != 0 {
		t.Fatalf("fixture produced %d backend-unavailable events", backendUnavailable)
	}
}
