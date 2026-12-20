// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"sync/atomic"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

type fakePresentState struct {
	frameCalls   int
	presentCalls atomic.Int32
	presentFail  int
	frameCallsW  atomic.Int32
}

func newFakePresentWindow(t *testing.T, state *fakePresentState) (*App, *Window) {
	t.Helper()
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	cloned := *app.api
	cloned.WindowDestroy = func(unsafe.Pointer) {}
	cloned.WindowPumpEvents = func(unsafe.Pointer, uintptr, uintptr) int32 { return cabi.OK }
	cloned.WindowCommit = func(unsafe.Pointer, uint32) uint64 {
		state.frameCalls++
		return 7
	}
	cloned.WindowNeedsFrame = func(unsafe.Pointer) uint8 { return 0 }
	cloned.WindowFrame = func(unsafe.Pointer, float64) int32 {
		state.frameCallsW.Add(1)
		return cabi.OK
	}
	cloned.WindowPresent = func(unsafe.Pointer) int32 {
		state.presentCalls.Add(1)
		if state.presentFail > 0 {
			state.presentFail--
			return cabi.ErrGPU
		}
		return cabi.OK
	}
	var dummy byte
	win.api = &cloned
	win.native = unsafe.Pointer(&dummy)
	win.headless = false
	return app, win
}

func TestRunPresentsFrameCommittedInOnFrame(t *testing.T) {
	state := &fakePresentState{}
	_, win := newFakePresentWindow(t, state)
	frames := 0
	err := win.Run(RunOptions{
		MaxFrames: 2,
		Present:   true,
		OnFrame: func(float64) {
			frames++
			if frames == 1 {
				if err := win.Commit(true); err != nil {
					t.Errorf("Commit: %v", err)
				}
			}
		},
	})
	if err != nil {
		t.Fatalf("Run: %v", err)
	}
	if state.frameCalls != 1 {
		t.Fatalf("WindowCommit calls = %d, want 1", state.frameCalls)
	}
	if got := state.presentCalls.Load(); got != 1 {
		t.Fatalf("WindowPresent calls = %d, want 1 (commit inside callback must present immediately)", got)
	}
	if got := state.frameCallsW.Load(); got != 0 {
		t.Fatalf("WindowFrame calls = %d, want 0", got)
	}
	if frames != 2 {
		t.Fatalf("OnFrame calls = %d, want 2", frames)
	}
}

func TestRunPresentsPreRunCommittedFrame(t *testing.T) {
	state := &fakePresentState{}
	_, win := newFakePresentWindow(t, state)
	if err := win.Commit(true); err != nil {
		t.Fatalf("pre-Run Commit: %v", err)
	}
	if err := win.Run(RunOptions{MaxFrames: 1, Present: true}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := state.presentCalls.Load(); got != 1 {
		t.Fatalf("WindowPresent calls = %d, want 1 for pre-Run commit", got)
	}
	if got := state.frameCallsW.Load(); got != 0 {
		t.Fatalf("WindowFrame calls = %d, want 0", got)
	}
}

func TestRunRetriesFailedPresentOfPendingFrame(t *testing.T) {
	state := &fakePresentState{presentFail: 1}
	_, win := newFakePresentWindow(t, state)
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := win.Run(RunOptions{MaxFrames: 2, Present: true}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := state.presentCalls.Load(); got != 2 {
		t.Fatalf("WindowPresent calls = %d, want 2 (failed present must remain pending)", got)
	}
	if win.pendingPresent {
		t.Fatal("pendingPresent still set after successful retry")
	}
}

func TestRunWithoutPresentDoesNotBusyPresent(t *testing.T) {
	state := &fakePresentState{}
	_, win := newFakePresentWindow(t, state)
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := win.Run(RunOptions{MaxFrames: 2, Present: false}); err != nil {
		t.Fatalf("Run: %v", err)
	}
	if got := state.presentCalls.Load(); got != 0 {
		t.Fatalf("WindowPresent calls = %d, want 0 when Present=false", got)
	}
	if !win.pendingPresent {
		t.Fatal("pendingPresent cleared without a successful present")
	}
	if err := win.Present(); err != nil {
		t.Fatalf("manual Present: %v", err)
	}
	if win.pendingPresent {
		t.Fatal("pendingPresent still set after manual Present")
	}
}
