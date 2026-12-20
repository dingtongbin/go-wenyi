// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"runtime"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

type capturedFileDialog struct {
	descSize      uint32
	title         string
	location      string
	filtersNil    bool
	filterCount   uint32
	filters       []DialogFilter
	filterSizes   []uint32
	allowMultiple bool
	fn            uintptr
	user          uintptr
}

type capturedMessageDialog struct {
	descSize      uint32
	title         string
	message       string
	buttonsNil    bool
	buttonCount   uint32
	buttons       []string
	defaultButton int32
	cancelButton  int32
	flags         uint32
}

type fakeDialogState struct {
	openStatus int32
	saveStatus int32
	showStatus int32
	showResult int32

	openCalls int
	saveCalls int
	showCalls int
	gotFile   capturedFileDialog
	gotMsg    capturedMessageDialog
}

func captureFileDialog(desc *cabi.FileDialogDesc, fn, user uintptr) capturedFileDialog {
	if desc == nil {
		return capturedFileDialog{}
	}
	got := capturedFileDialog{
		descSize:      desc.StructSize,
		title:         cGoString(desc.Title),
		location:      cGoString(desc.DefaultLocation),
		filtersNil:    desc.Filters == nil,
		filterCount:   desc.FilterCount,
		allowMultiple: desc.AllowMultiple != 0,
		fn:            fn,
		user:          user,
	}
	if desc.Filters != nil && desc.FilterCount > 0 {
		raw := unsafe.Slice(desc.Filters, int(desc.FilterCount))
		got.filters = make([]DialogFilter, 0, len(raw))
		got.filterSizes = make([]uint32, 0, len(raw))
		for i := range raw {
			got.filters = append(got.filters, DialogFilter{
				Name:    cGoString(raw[i].Name),
				Pattern: cGoString(raw[i].Pattern),
			})
			got.filterSizes = append(got.filterSizes, raw[i].StructSize)
		}
	}
	return got
}

func captureMessageDialog(desc *cabi.MessageDialogDesc) capturedMessageDialog {
	if desc == nil {
		return capturedMessageDialog{}
	}
	got := capturedMessageDialog{
		descSize:      desc.StructSize,
		title:         cGoString(desc.Title),
		message:       cGoString(desc.Message),
		buttonsNil:    desc.Buttons == nil,
		buttonCount:   desc.ButtonCount,
		defaultButton: desc.DefaultButton,
		cancelButton:  desc.CancelButton,
		flags:         desc.Flags,
	}
	if desc.Buttons != nil && desc.ButtonCount > 0 {
		raw := unsafe.Slice(desc.Buttons, int(desc.ButtonCount))
		got.buttons = make([]string, 0, len(raw))
		for i := range raw {
			got.buttons = append(got.buttons, cGoString(raw[i]))
		}
	}
	return got
}

// newFakeDialogWindow creates a headless backing App and turns the window
// wrapper into a fake native window whose dialog ABI calls are recorded. No
// real native window or blocking dialog is created.
func newFakeDialogWindow(t *testing.T, state *fakeDialogState) (*App, *Window) {
	t.Helper()
	app := newHeadlessTestApp(t)
	win, err := app.NewWindow(WindowOptions{Title: "fake-dialog", Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	cloned := *app.api
	cloned.WindowOpenFileDialog = func(_ unsafe.Pointer, desc *cabi.FileDialogDesc, fn uintptr, user uintptr) int32 {
		state.openCalls++
		state.gotFile = captureFileDialog(desc, fn, user)
		return state.openStatus
	}
	cloned.WindowSaveFileDialog = func(_ unsafe.Pointer, desc *cabi.FileDialogDesc, fn uintptr, user uintptr) int32 {
		state.saveCalls++
		state.gotFile = captureFileDialog(desc, fn, user)
		return state.saveStatus
	}
	cloned.WindowShowMessageDialog = func(_ unsafe.Pointer, desc *cabi.MessageDialogDesc, outButton *int32) int32 {
		state.showCalls++
		state.gotMsg = captureMessageDialog(desc)
		if state.showStatus != cabi.OK {
			if outButton != nil {
				*outButton = -1
			}
			return state.showStatus
		}
		if outButton != nil {
			*outButton = state.showResult
		}
		return cabi.OK
	}
	cloned.WindowDestroy = func(unsafe.Pointer) {}
	var dummy byte
	win.api = &cloned
	win.native = unsafe.Pointer(&dummy)
	win.headless = false
	return app, win
}

func pendingDialogID(w *Window) uintptr {
	w.dialogMu.Lock()
	defer w.dialogMu.Unlock()
	return w.pendingDialogID
}

func makeCStringBytes(s string) []byte {
	buf := make([]byte, len(s)+1)
	copy(buf, s)
	return buf
}

func callFileDialogThunk(user uintptr, status int32, paths []string) {
	ptrs := make([]*byte, len(paths))
	buffers := make([][]byte, len(paths))
	for i, path := range paths {
		buffers[i] = makeCStringBytes(path)
		ptrs[i] = &buffers[i][0]
	}
	var rawPaths **byte
	if len(ptrs) != 0 {
		rawPaths = &ptrs[0]
	}
	fileDialogThunk(user, status, rawPaths, uint32(len(paths)))
	runtime.KeepAlive(ptrs)
	runtime.KeepAlive(buffers)
}

func TestFileDialogHeadlessAndInvalidUsage(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	called := false
	cb := func([]string, error) { called = true }

	requireStatus(t, win.OpenFileDialog(FileDialogOptions{Title: "Open"}, cb), StatusUnsupported)
	requireStatus(t, win.SaveFileDialog(FileDialogOptions{Title: "Save"}, cb), StatusUnsupported)
	idx, err := win.ShowMessageDialog(MessageDialogOptions{Title: "Notice", Message: "Body"})
	if idx != -1 {
		t.Fatalf("headless ShowMessageDialog index = %d, want -1", idx)
	}
	requireStatus(t, err, StatusUnsupported)
	if called {
		t.Fatal("headless file dialog must not invoke callback")
	}

	if _, err := win.OnFileDrop(nil); err == nil {
		t.Fatal("nil OnFileDrop callback should be rejected")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	// Nil receiver calls return structured invalid-handle errors.
	var nilWin *Window
	requireStatus(t, nilWin.OpenFileDialog(FileDialogOptions{}, cb), StatusInvalidHandle)
	requireStatus(t, nilWin.SaveFileDialog(FileDialogOptions{}, cb), StatusInvalidHandle)
	if idx, err := nilWin.ShowMessageDialog(MessageDialogOptions{}); idx != -1 {
		t.Fatalf("nil window ShowMessageDialog index = %d, want -1", idx)
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := nilWin.OnFileDrop(func([]string) {}); err == nil {
		t.Fatal("nil window OnFileDrop should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	requireStatus(t, win.Close(), StatusOK)
	requireStatus(t, win.OpenFileDialog(FileDialogOptions{}, cb), StatusInvalidHandle)
	requireStatus(t, win.SaveFileDialog(FileDialogOptions{}, cb), StatusInvalidHandle)
	if idx, err := win.ShowMessageDialog(MessageDialogOptions{}); idx != -1 {
		t.Fatalf("closed window ShowMessageDialog index = %d, want -1", idx)
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := win.OnFileDrop(func([]string) {}); err == nil {
		t.Fatal("closed window OnFileDrop should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if called {
		t.Fatal("rejected file dialog requests must not invoke callback")
	}
}

func TestFileDialogMarshalingAndAsyncCompletion(t *testing.T) {
	state := &fakeDialogState{openStatus: cabi.OK, saveStatus: cabi.OK}
	app, win := newFakeDialogWindow(t, state)

	var callbackCalls int
	var gotPaths []string
	var gotErr error
	opts := FileDialogOptions{
		Title:           "Open Archive",
		DefaultLocation: `C:\默认目录`,
		Filters: []DialogFilter{
			{Name: "Archives", Pattern: "*.zip;*.7z"},
			{Name: "All files", Pattern: "*.*"},
		},
		AllowMultiple: true,
	}
	cb := func(paths []string, err error) {
		callbackCalls++
		gotPaths = paths
		gotErr = err
	}
	if err := win.OpenFileDialog(opts, cb); err != nil {
		t.Fatalf("OpenFileDialog: %v", err)
	}
	if state.openCalls != 1 {
		t.Fatalf("open ABI calls = %d, want 1", state.openCalls)
	}
	got := state.gotFile
	if got.descSize != cabi.SizeofFileDialogDesc || got.descSize != 40 {
		t.Fatalf("file dialog desc struct_size = %d, want 40", got.descSize)
	}
	if got.title != opts.Title || got.location != opts.DefaultLocation {
		t.Fatalf("file dialog title/location = %q/%q", got.title, got.location)
	}
	if got.filtersNil || got.filterCount != 2 || len(got.filters) != 2 {
		t.Fatalf("file dialog filters count=%d nil=%v len=%d", got.filterCount, got.filtersNil, len(got.filters))
	}
	for i, want := range opts.Filters {
		if got.filters[i] != want {
			t.Fatalf("filter[%d] = %+v, want %+v", i, got.filters[i], want)
		}
		if got.filterSizes[i] != cabi.SizeofDialogFilter || got.filterSizes[i] != 24 {
			t.Fatalf("filter[%d] struct_size = %d, want 24", i, got.filterSizes[i])
		}
	}
	if !got.allowMultiple {
		t.Fatal("AllowMultiple was not marshaled")
	}
	if got.fn == 0 || got.user == 0 || got.fn != fileDialogCB {
		t.Fatalf("file dialog callback fn=%#x user=%#x", got.fn, got.user)
	}
	if fileDialogCallbacks.count() != 1 || pendingDialogID(win) != got.user {
		t.Fatalf("pending dialog registry=%d pending=%#x user=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win), got.user)
	}

	// One pending dialog per window: a second request is rejected without
	// leaking a registry entry.
	secondCalled := false
	err := win.OpenFileDialog(FileDialogOptions{}, func([]string, error) { secondCalled = true })
	if err == nil {
		t.Fatal("second pending dialog should be rejected")
	}
	requireStatus(t, err, StatusInvalidState)
	if state.openCalls != 1 || fileDialogCallbacks.count() != 1 {
		t.Fatalf("busy request side effects: calls=%d registry=%d",
			state.openCalls, fileDialogCallbacks.count())
	}

	// Simulate the core callback with C-owned paths and mutate the backing
	// buffers after delivery to prove the Go callback receives copies.
	firstPath := makeCStringBytes(`C:\档案\a.zip`)
	secondPath := makeCStringBytes(`D:\b.7z`)
	pathPtrs := []*byte{&firstPath[0], &secondPath[0]}
	fileDialogThunk(got.user, cabi.OK, &pathPtrs[0], 2)
	runtime.KeepAlive(pathPtrs)
	if callbackCalls != 1 {
		t.Fatalf("callback calls = %d, want 1", callbackCalls)
	}
	if gotErr != nil {
		t.Fatalf("completion error = %v", gotErr)
	}
	if len(gotPaths) != 2 || gotPaths[0] != `C:\档案\a.zip` || gotPaths[1] != `D:\b.7z` {
		t.Fatalf("copied paths = %q", gotPaths)
	}
	firstPath[0] = 'X'
	secondPath[0] = 'Y'
	if gotPaths[0] != `C:\档案\a.zip` || gotPaths[1] != `D:\b.7z` {
		t.Fatalf("callback paths aliased C buffers: %q", gotPaths)
	}
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("completion cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}
	if secondCalled {
		t.Fatal("rejected callback fired")
	}

	// Double completion for the same callback id is ignored.
	fileDialogThunk(got.user, cabi.OK, &pathPtrs[0], 2)
	if callbackCalls != 1 {
		t.Fatalf("double completion fired callback: calls=%d", callbackCalls)
	}

	// User cancellation completes with an empty result and nil error.
	var cancelCalls int
	var cancelPaths []string
	var cancelErr error
	if err := win.OpenFileDialog(FileDialogOptions{Title: "Cancel"}, func(paths []string, err error) {
		cancelCalls++
		cancelPaths = paths
		cancelErr = err
	}); err != nil {
		t.Fatalf("OpenFileDialog cancel request: %v", err)
	}
	cancelUser := state.gotFile.user
	fileDialogThunk(cancelUser, cabi.OK, nil, 0)
	if cancelCalls != 1 || len(cancelPaths) != 0 || cancelErr != nil {
		t.Fatalf("cancel result: calls=%d paths=%q err=%v", cancelCalls, cancelPaths, cancelErr)
	}
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("cancel cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}

	// Native completion failure maps to a structured *Error with its status.
	var errCalls int
	var errResult error
	var errPaths []string
	if err := win.OpenFileDialog(FileDialogOptions{Title: "Failing"}, func(paths []string, err error) {
		errCalls++
		errPaths = paths
		errResult = err
	}); err != nil {
		t.Fatalf("OpenFileDialog failing request: %v", err)
	}
	fileDialogThunk(state.gotFile.user, cabi.ErrIO, nil, 0)
	if errCalls != 1 {
		t.Fatalf("error callback calls = %d, want 1", errCalls)
	}
	if len(errPaths) != 0 {
		t.Fatalf("error callback paths = %q", errPaths)
	}
	var structured *Error
	if !errors.As(errResult, &structured) || structured.Status != StatusIO || structured.Op != "Window.OpenFileDialog" {
		t.Fatalf("error callback err = %#v", errResult)
	}
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("error cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}

	// A panicking callback must not escape the thunk and still cleans up.
	if err := win.OpenFileDialog(FileDialogOptions{Title: "Panic"}, func([]string, error) {
		panic("callback panic")
	}); err != nil {
		t.Fatalf("OpenFileDialog panic request: %v", err)
	}
	fileDialogThunk(state.gotFile.user, cabi.OK, &pathPtrs[0], 2)
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("panic cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}

	// A callback may start a fresh dialog because pending state and the
	// registry entry are cleared before user code runs.
	var reentrantCalls int
	reentrantDone := false
	if err := win.OpenFileDialog(FileDialogOptions{Title: "Outer"}, func([]string, error) {
		if err := win.OpenFileDialog(FileDialogOptions{Title: "Inner"}, func(paths []string, err error) {
			reentrantCalls++
			if err != nil || len(paths) != 1 || paths[0] != "inner.txt" {
				t.Errorf("inner result paths=%q err=%v", paths, err)
			}
		}); err != nil {
			t.Errorf("reentrant OpenFileDialog: %v", err)
		}
	}); err != nil {
		t.Fatalf("OpenFileDialog outer: %v", err)
	}
	fileDialogThunk(state.gotFile.user, cabi.OK, &pathPtrs[0], 1)
	reentrantDone = true
	if !reentrantDone || state.openCalls != 6 || fileDialogCallbacks.count() != 1 {
		t.Fatalf("reentrant state: calls=%d registry=%d", state.openCalls, fileDialogCallbacks.count())
	}
	innerUser := state.gotFile.user
	callFileDialogThunk(innerUser, cabi.OK, []string{"inner.txt"})
	if reentrantCalls != 1 || fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("inner completion: calls=%d registry=%d pending=%#x",
			reentrantCalls, fileDialogCallbacks.count(), pendingDialogID(win))
	}

	// Defaults: empty title uses "wenyi", empty filters are null, save path
	// uses the save ABI call.
	if err := win.SaveFileDialog(FileDialogOptions{DefaultLocation: `C:\out`}, func(paths []string, err error) {
		if err != nil || len(paths) != 1 || paths[0] != `C:\out\file.txt` {
			t.Errorf("save result paths=%q err=%v", paths, err)
		}
	}); err != nil {
		t.Fatalf("SaveFileDialog: %v", err)
	}
	if state.saveCalls != 1 {
		t.Fatalf("save ABI calls = %d, want 1", state.saveCalls)
	}
	saveGot := state.gotFile
	if saveGot.descSize != 40 || saveGot.title != "wenyi" || saveGot.location != `C:\out` {
		t.Fatalf("save descriptor = %+v", saveGot)
	}
	if !saveGot.filtersNil || saveGot.filterCount != 0 || saveGot.allowMultiple {
		t.Fatalf("save default filters = %+v", saveGot)
	}
	callFileDialogThunk(saveGot.user, cabi.OK, []string{`C:\out\file.txt`})
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("save completion cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}

	// Request-time ABI failure is mapped to a structured error and leaves no
	// pending state or registry entry.
	state.saveStatus = cabi.ErrInvalidArgument
	_ = app.api.ContextClearError(win.ctx)
	err = win.SaveFileDialog(FileDialogOptions{AllowMultiple: true}, func([]string, error) {})
	if err == nil {
		t.Fatal("save dialog AllowMultiple should fail")
	}
	requireStatus(t, err, StatusInvalidArgument)
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("failed request cleanup: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}
}

func TestFileDialogRegistryCleanupOnClose(t *testing.T) {
	// Direct thunk behavior: unknown ids and repeated take are no-ops.
	var calls int
	fileDialogThunk(999999, cabi.OK, nil, 0)
	id := fileDialogCallbacks.add(&fileDialogEntry{
		op:       "Window.OpenFileDialog",
		callback: func([]string, error) { calls++ },
	})
	callFileDialogThunk(id, cabi.OK, nil)
	callFileDialogThunk(id, cabi.OK, nil)
	if calls != 1 || fileDialogCallbacks.count() != 0 {
		t.Fatalf("direct thunk: calls=%d registry=%d", calls, fileDialogCallbacks.count())
	}

	// Window.Close removes a pending dialog entry and suppresses late delivery.
	state := &fakeDialogState{openStatus: cabi.OK}
	_, win := newFakeDialogWindow(t, state)
	closedCalled := false
	if err := win.OpenFileDialog(FileDialogOptions{Title: "Pending"}, func([]string, error) {
		closedCalled = true
	}); err != nil {
		t.Fatalf("OpenFileDialog pending: %v", err)
	}
	pendingUser := state.gotFile.user
	if fileDialogCallbacks.count() != 1 || pendingDialogID(win) != pendingUser {
		t.Fatalf("before close: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}
	requireStatus(t, win.Close(), StatusOK)
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win) != 0 {
		t.Fatalf("after window close: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win))
	}
	callFileDialogThunk(pendingUser, cabi.OK, []string{"late.txt"})
	if closedCalled {
		t.Fatal("callback fired after Window.Close")
	}

	// App.Close cleans pending dialogs on all remaining windows.
	state2 := &fakeDialogState{openStatus: cabi.OK}
	app2, win2 := newFakeDialogWindow(t, state2)
	appClosedCalled := false
	if err := win2.OpenFileDialog(FileDialogOptions{Title: "PendingApp"}, func([]string, error) {
		appClosedCalled = true
	}); err != nil {
		t.Fatalf("OpenFileDialog app pending: %v", err)
	}
	appUser := state2.gotFile.user
	app2.Close()
	if fileDialogCallbacks.count() != 0 || pendingDialogID(win2) != 0 {
		t.Fatalf("after App.Close: registry=%d pending=%#x",
			fileDialogCallbacks.count(), pendingDialogID(win2))
	}
	callFileDialogThunk(appUser, cabi.OK, []string{"late.txt"})
	if appClosedCalled {
		t.Fatal("callback fired after App.Close")
	}
}

func TestMessageDialogMarshalingAndStatus(t *testing.T) {
	state := &fakeDialogState{showStatus: cabi.OK, showResult: 1}
	app, win := newFakeDialogWindow(t, state)

	idx, err := win.ShowMessageDialog(MessageDialogOptions{
		Title:         "Confirm",
		Message:       "Extract here?",
		Buttons:       []string{"Yes", "No", "Cancel"},
		DefaultButton: 0,
		CancelButton:  2,
		Flags:         MessageDialogWarning | MessageDialogInformation,
	})
	if err != nil || idx != 1 {
		t.Fatalf("ShowMessageDialog = %d, %v; want 1, nil", idx, err)
	}
	if state.showCalls != 1 {
		t.Fatalf("show ABI calls = %d, want 1", state.showCalls)
	}
	got := state.gotMsg
	if got.descSize != cabi.SizeofMessageDialogDesc || got.descSize != 48 {
		t.Fatalf("message dialog struct_size = %d, want 48", got.descSize)
	}
	if got.title != "Confirm" || got.message != "Extract here?" {
		t.Fatalf("message dialog title/message = %q/%q", got.title, got.message)
	}
	if got.buttonsNil || got.buttonCount != 3 || len(got.buttons) != 3 ||
		got.buttons[0] != "Yes" || got.buttons[1] != "No" || got.buttons[2] != "Cancel" {
		t.Fatalf("message dialog buttons = %+v", got)
	}
	if got.defaultButton != 0 || got.cancelButton != 2 {
		t.Fatalf("message dialog default/cancel = %d/%d", got.defaultButton, got.cancelButton)
	}
	if got.flags != cabi.MessageDialogWarning|cabi.MessageDialogInformation {
		t.Fatalf("message dialog flags = %#x", got.flags)
	}

	// No buttons keeps count 0/nil so the core supplies its default OK button.
	state.showResult = 0
	idx, err = win.ShowMessageDialog(MessageDialogOptions{Message: "Done"})
	if err != nil || idx != 0 {
		t.Fatalf("default ShowMessageDialog = %d, %v; want 0, nil", idx, err)
	}
	got = state.gotMsg
	if got.descSize != 48 || got.title != "wenyi" || got.message != "Done" {
		t.Fatalf("default message descriptor = %+v", got)
	}
	if !got.buttonsNil || got.buttonCount != 0 || got.defaultButton != 0 || got.cancelButton != 0 || got.flags != 0 {
		t.Fatalf("default message descriptor fields = %+v", got)
	}

	// Explicit -1 indices pass through as "no button".
	if _, err := win.ShowMessageDialog(MessageDialogOptions{
		Title:         "None",
		Message:       "No bindings",
		Buttons:       []string{"OK"},
		DefaultButton: DialogButtonNone,
		CancelButton:  DialogButtonNone,
	}); err != nil {
		t.Fatalf("explicit none ShowMessageDialog: %v", err)
	}
	got = state.gotMsg
	if got.buttonCount != 1 || got.buttons[0] != "OK" || got.defaultButton != -1 || got.cancelButton != -1 {
		t.Fatalf("explicit none descriptor = %+v", got)
	}

	// Out-of-range int32 indices are rejected before the ABI call.
	beforeCall := state.showCalls
	if idx, err := win.ShowMessageDialog(MessageDialogOptions{DefaultButton: maxInt32Value + 1}); err == nil || idx != -1 {
		t.Fatalf("overflow index = %d, %v; want -1, error", idx, err)
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if state.showCalls != beforeCall {
		t.Fatal("overflow index reached the native call")
	}

	// ABI failure returns -1 and maps the status to a structured error.
	state.showStatus = cabi.ErrUnsupported
	_ = app.api.ContextClearError(win.ctx)
	idx, err = win.ShowMessageDialog(MessageDialogOptions{Title: "Fail", Message: "Body"})
	if idx != -1 {
		t.Fatalf("failed ShowMessageDialog index = %d, want -1", idx)
	}
	var structured *Error
	if !errors.As(err, &structured) || structured.Status != StatusUnsupported || structured.Op != "Window.ShowMessageDialog" {
		t.Fatalf("failed ShowMessageDialog err = %#v", err)
	}
}

func TestEventDecodeFileDropPathsAndText(t *testing.T) {
	pathA := []byte(`C:\archive\a.zip`)
	pathB := []byte("/tmp/b 7z.7z")
	stringsPtr := []cabi.Str{
		{Len: uint32(len(pathA)), Data: &pathA[0]},
		{Len: uint32(len(pathB)), Data: &pathB[0]},
	}
	raw := cabi.ComponentEvent{
		EventID:     cabi.ComponentEventFileDrop,
		EventClass:  cabi.EventClassDragDrop,
		Strings:     &stringsPtr[0],
		StringCount: 2,
	}
	ev := decodeEvent(&raw)
	if len(ev.Paths) != 2 || ev.Paths[0] != string(pathA) || ev.Paths[1] != string(pathB) {
		t.Fatalf("file drop paths = %q", ev.Paths)
	}
	if ev.DroppedText != "" {
		t.Fatalf("file drop unexpected dropped text = %q", ev.DroppedText)
	}
	if len(ev.Candidates) != 2 || ev.Candidates[0] != string(pathA) || ev.Candidates[1] != string(pathB) {
		t.Fatalf("legacy candidates decode changed: %q", ev.Candidates)
	}

	dropText := []byte("dropped text")
	textRaw := cabi.ComponentEvent{
		EventID:    cabi.ComponentEventFileDrop,
		EventClass: cabi.EventClassDragDrop,
		Text:       cabi.Str{Len: uint32(len(dropText)), Data: &dropText[0]},
	}
	textEv := decodeEvent(&textRaw)
	if textEv.DroppedText != "dropped text" || textEv.Text != "dropped text" || len(textEv.Paths) != 0 {
		t.Fatalf("text drop decode = paths:%q dropped:%q text:%q", textEv.Paths, textEv.DroppedText, textEv.Text)
	}

	// Non-file-drop events still populate Candidates from the strings array.
	candidateA := []byte("ni")
	candidateB := []byte("hao")
	candStrings := []cabi.Str{
		{Len: uint32(len(candidateA)), Data: &candidateA[0]},
		{Len: uint32(len(candidateB)), Data: &candidateB[0]},
	}
	candRaw := cabi.ComponentEvent{
		EventID:     cabi.ComponentEventTextCandidates,
		EventClass:  cabi.EventClassInputIME,
		Strings:     &candStrings[0],
		StringCount: 2,
	}
	candEv := decodeEvent(&candRaw)
	if len(candEv.Candidates) != 2 || candEv.Candidates[0] != "ni" || candEv.Candidates[1] != "hao" {
		t.Fatalf("candidate decode = %q", candEv.Candidates)
	}
	if candEv.Paths != nil {
		t.Fatalf("candidate event paths = %q, want nil", candEv.Paths)
	}
}

func injectTestFileDrop(t *testing.T, win *Window, paths []string, text string, x, y float32) {
	t.Helper()
	if win == nil || !win.valid() {
		t.Fatal("injectTestFileDrop on invalid window")
	}
	var pathPtrs []*byte
	var pathBuffers [][]byte
	if len(paths) != 0 {
		pathPtrs = make([]*byte, len(paths))
		pathBuffers = make([][]byte, len(paths))
		for i, path := range paths {
			pathBuffers[i] = makeCStringBytes(path)
			pathPtrs[i] = &pathBuffers[i][0]
		}
	}
	var rawPaths **byte
	if len(pathPtrs) != 0 {
		rawPaths = &pathPtrs[0]
	}
	var textPtr *byte
	var textLen uint32
	var textBuf []byte
	if text != "" {
		textBuf = makeCStringBytes(text)
		textPtr = &textBuf[0]
		textLen = uint32(len(text))
	}
	status := win.api.ContextInjectFileDrop(win.ctx, rawPaths, uint32(len(paths)), textPtr, textLen, x, y)
	runtime.KeepAlive(pathPtrs)
	runtime.KeepAlive(pathBuffers)
	runtime.KeepAlive(textBuf)
	if status != cabi.OK {
		t.Fatalf("wy_context_inject_file_drop: %s", Status(status).Name())
	}
}

func TestWindowOnFileDropAndRootSubscription(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	button := NewButton(win.Root(), "Drop Target", NewStyle().Width(240).Height(120), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := button.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("Layout = %+v, %v", rect, err)
	}
	x, y := rect.X+rect.W/2, rect.Y+rect.H/2

	var drops [][]string
	sub, err := win.OnFileDrop(func(paths []string) {
		drops = append(drops, paths)
	})
	if err != nil {
		t.Fatalf("OnFileDrop: %v", err)
	}
	if sub.Handle() == 0 || !sub.Active() {
		t.Fatalf("OnFileDrop subscription = %+v", sub)
	}

	var rawEvents []Event
	rawSub, err := win.Root().Subscribe(EventClassMask(EventClassDragDrop), EventFileDrop, func(ev Event) {
		if ev.Phase == EventPhaseCapture {
			return
		}
		rawEvents = append(rawEvents, ev)
	})
	if err != nil {
		t.Fatalf("root Subscribe: %v", err)
	}
	defer rawSub.Close()

	wantPaths := []string{`C:\archive\a.zip`, `D:\files\b 7z.7z`}
	injectTestFileDrop(t, win, wantPaths, "", x, y)
	if len(drops) != 1 || len(drops[0]) != 2 || drops[0][0] != wantPaths[0] || drops[0][1] != wantPaths[1] {
		t.Fatalf("OnFileDrop paths = %q, want %q", drops, wantPaths)
	}
	if len(rawEvents) != 1 || len(rawEvents[0].Paths) != 2 || rawEvents[0].Paths[0] != wantPaths[0] {
		t.Fatalf("root raw drop event = %+v", rawEvents)
	}
	if rawEvents[0].ID != EventFileDrop || rawEvents[0].Class != EventClassDragDrop {
		t.Fatalf("root raw event id/class = %#x/%d", rawEvents[0].ID, rawEvents[0].Class)
	}

	// Text drops carry Event.DroppedText and no paths.
	injectTestFileDrop(t, win, nil, "hello drop", x, y)
	if len(drops) != 2 || len(drops[1]) != 0 {
		t.Fatalf("text drop OnFileDrop = %q", drops)
	}
	if len(rawEvents) != 2 || rawEvents[1].DroppedText != "hello drop" ||
		rawEvents[1].Text != "hello drop" || len(rawEvents[1].Paths) != 0 {
		t.Fatalf("text drop raw event = %+v", rawEvents[1])
	}

	// Closing the subscription stops delivery.
	if err := sub.Close(); err != nil {
		t.Fatalf("subscription Close: %v", err)
	}
	if err := sub.Close(); err != nil {
		t.Fatalf("second subscription Close: %v", err)
	}
	injectTestFileDrop(t, win, []string{"ignored.zip"}, "", x, y)
	if len(drops) != 2 {
		t.Fatalf("closed subscription delivered drop: %q", drops)
	}

	// Window.Close releases an active root subscription.
	sub2, err := win.OnFileDrop(func([]string) {})
	if err != nil {
		t.Fatalf("OnFileDrop second: %v", err)
	}
	requireStatus(t, win.Close(), StatusOK)
	if sub2.Active() {
		t.Fatal("OnFileDrop subscription still active after Window.Close")
	}
	if err := sub2.Close(); err != nil {
		t.Fatalf("subscription Close after window close: %v", err)
	}

	// App.Close releases an active root subscription on a remaining window.
	win2 := newHeadlessTestWindow(t, app)
	sub3, err := win2.OnFileDrop(func([]string) {})
	if err != nil {
		t.Fatalf("OnFileDrop app cleanup: %v", err)
	}
	app.Close()
	if sub3.Active() {
		t.Fatal("OnFileDrop subscription still active after App.Close")
	}
	if err := sub3.Close(); err != nil {
		t.Fatalf("subscription Close after app close: %v", err)
	}
}
