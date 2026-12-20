// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestClipboardFakeAdapterReadWriteAndValidation(t *testing.T) {
	resetTestClipboard(t)
	app, _ := newClipboardTestWindow(t, 320, 240)

	// Empty clipboard succeeds with an empty string.
	if text, err := app.ClipboardReadText(); err != nil || text != "" {
		t.Fatalf("empty ClipboardReadText = %q, err=%v; want empty, nil", text, err)
	}

	const content = "Hello, 世界\nline two"
	if err := app.ClipboardWriteText(content); err != nil {
		t.Fatalf("ClipboardWriteText: %v", err)
	}
	if stored, writes := testClipboardValue(); stored != content || writes != 1 {
		t.Fatalf("adapter clipboard = %q writes=%d, want %q writes=1", stored, writes, content)
	}
	if text, err := app.ClipboardReadText(); err != nil || text != content {
		t.Fatalf("ClipboardReadText = %q, err=%v; want %q", text, err, content)
	}

	// Read after overwriting returns the new value (no stale borrowed bytes).
	const second = "second ✓"
	if err := app.ClipboardWriteText(second); err != nil {
		t.Fatalf("ClipboardWriteText second: %v", err)
	}
	if text, err := app.ClipboardReadText(); err != nil || text != second {
		t.Fatalf("ClipboardReadText second = %q, err=%v; want %q", text, err, second)
	}

	// Empty write is valid and replaces the clipboard with empty text.
	if err := app.ClipboardWriteText(""); err != nil {
		t.Fatalf("ClipboardWriteText empty: %v", err)
	}
	if stored, writes := testClipboardValue(); stored != "" || writes != 3 {
		t.Fatalf("adapter after empty write = %q writes=%d, want empty/3", stored, writes)
	}
	if text, err := app.ClipboardReadText(); err != nil || text != "" {
		t.Fatalf("ClipboardReadText after empty write = %q, err=%v", text, err)
	}

	// NUL bytes are rejected by the core before reaching the adapter.
	_, writesBefore := testClipboardValue()
	if err := app.ClipboardWriteText("bad\x00text"); err == nil {
		t.Fatal("ClipboardWriteText with NUL should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.ClipboardWriteText")
	}
	if _, writesAfter := testClipboardValue(); writesAfter != writesBefore {
		t.Fatalf("NUL write reached adapter: writes %d -> %d", writesBefore, writesAfter)
	}
}

func TestClipboardHeadlessUnsupported(t *testing.T) {
	app := newHeadlessTestApp(t)
	if _, err := app.ClipboardReadText(); err == nil {
		t.Fatal("headless ClipboardReadText should fail")
	} else {
		structured := requireErrorStatusOp(t, err, StatusUnsupported, "App.ClipboardReadText")
		if structured.Message == "" {
			t.Fatal("headless ClipboardReadText error has no message")
		}
	}
	if err := app.ClipboardWriteText("text"); err == nil {
		t.Fatal("headless ClipboardWriteText should fail")
	} else {
		structured := requireErrorStatusOp(t, err, StatusUnsupported, "App.ClipboardWriteText")
		if structured.Message == "" {
			t.Fatal("headless ClipboardWriteText error has no message")
		}
	}
}

func TestClipboardReadCopiesAndReleasesBuffer(t *testing.T) {
	resetTestClipboard(t)
	writeTestClipboard(t, "release-me")
	app, _ := newClipboardTestWindow(t, 200, 150)
	saved := app.api

	// Success path copies the buffer bytes before releasing exactly once.
	cloned := *saved
	releases := 0
	cloned.BufferRelease = func(buffer unsafe.Pointer) {
		releases++
		saved.BufferRelease(buffer)
	}
	app.api = &cloned
	text, err := app.ClipboardReadText()
	app.api = saved
	if err != nil || text != "release-me" {
		t.Fatalf("ClipboardReadText = %q, err=%v; want release-me, nil", text, err)
	}
	if releases != 1 {
		t.Fatalf("BufferRelease calls on success = %d, want 1", releases)
	}

	// An error status with a non-nil output buffer must release it too.
	var dummy byte
	errorReleases := 0
	clonedErr := *saved
	clonedErr.ContextClipboardReadText = func(_ unsafe.Pointer, out *unsafe.Pointer) int32 {
		*out = unsafe.Pointer(&dummy)
		return cabi.ErrIO
	}
	clonedErr.BufferRelease = func(buffer unsafe.Pointer) {
		if buffer == unsafe.Pointer(&dummy) {
			errorReleases++
		}
	}
	app.api = &clonedErr
	_, err = app.ClipboardReadText()
	app.api = saved
	if err == nil {
		t.Fatal("ClipboardReadText injected error should fail")
	}
	requireErrorStatusOp(t, err, StatusIO, "App.ClipboardReadText")
	if errorReleases != 1 {
		t.Fatalf("BufferRelease calls on error = %d, want 1", errorReleases)
	}

	// A OK status with no buffer is reported as a structured invalid state.
	clonedNil := *saved
	clonedNil.ContextClipboardReadText = func(_ unsafe.Pointer, out *unsafe.Pointer) int32 {
		*out = nil
		return cabi.OK
	}
	app.api = &clonedNil
	_, err = app.ClipboardReadText()
	app.api = saved
	if err == nil {
		t.Fatal("ClipboardReadText with nil buffer should fail")
	}
	requireErrorStatusOp(t, err, StatusInvalidState, "App.ClipboardReadText")
}
