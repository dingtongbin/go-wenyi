// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
	"github.com/ebitengine/purego"
)

const (
	testKeyEscape = 27
	testKeyEnd    = 35
	testKeyHome   = 36
	testKeyUp     = 38
	testKeyDown   = 40
	testModShift  = 1 << 0
	testModCtrl   = 1 << 1
)

const testClipboardPlatformID = "go-wenyi-selection-test"

var (
	testClipboardMu        sync.Mutex
	testClipboardText      string
	testClipboardStorage   []byte
	testClipboardWrites    int
	testClipboardOnce      sync.Once
	testClipboardRegErr    error
	testClipboardReadCB    uintptr
	testClipboardWriteCB   uintptr
	testClipboardReadThunk = func(user uintptr, outText **byte, outLen *uint32) int {
		if outText == nil || outLen == nil {
			return 0
		}
		testClipboardMu.Lock()
		defer testClipboardMu.Unlock()
		if testClipboardText == "" {
			*outText = nil
			*outLen = 0
			return 1
		}
		testClipboardStorage = append(testClipboardStorage[:0], testClipboardText...)
		testClipboardStorage = append(testClipboardStorage, 0)
		*outText = &testClipboardStorage[0]
		*outLen = uint32(len(testClipboardText))
		return 1
	}
	testClipboardWriteThunk = func(user uintptr, utf8 *byte, length uint32) int {
		testClipboardMu.Lock()
		defer testClipboardMu.Unlock()
		if utf8 == nil && length != 0 {
			return 0
		}
		testClipboardText = cStringN(utf8, length)
		testClipboardWrites++
		return 1
	}
)

func resetTestClipboard(t *testing.T) {
	t.Helper()
	testClipboardMu.Lock()
	testClipboardText = ""
	testClipboardWrites = 0
	testClipboardMu.Unlock()
}

func testClipboardValue() (string, int) {
	testClipboardMu.Lock()
	defer testClipboardMu.Unlock()
	return testClipboardText, testClipboardWrites
}

func writeTestClipboard(t *testing.T, text string) {
	t.Helper()
	testClipboardMu.Lock()
	testClipboardText = text
	testClipboardMu.Unlock()
}

func registerTestClipboardPlatform(t *testing.T) {
	t.Helper()
	testClipboardOnce.Do(func() {
		api, err := ensureLoaded("")
		if err != nil {
			testClipboardRegErr = err
			return
		}
		registerAddr, err := cabi.LoadSymbol(libHandle, "wy_register_platform_adapter")
		if err != nil {
			testClipboardRegErr = err
			return
		}
		var register func(adapter unsafe.Pointer) int32
		purego.RegisterFunc(&register, registerAddr)
		testClipboardReadCB = purego.NewCallback(testClipboardReadThunk)
		testClipboardWriteCB = purego.NewCallback(testClipboardWriteThunk)
		// wy_platform_adapter is 408 bytes; a zero struct_size skips the
		// minimum-size check while every referenced field is initialized.
		var blob [51]uintptr
		base := unsafe.Pointer(&blob[0])
		*(*uint32)(base) = 0
		*(*uint32)(unsafe.Add(base, 4)) = api.Version()
		idPtr, idBuf := cstr(testClipboardPlatformID)
		*(*uintptr)(unsafe.Add(base, 8)) = uintptr(unsafe.Pointer(idPtr))
		*(*uint32)(unsafe.Add(base, 16)) = 1 << 14 // WY_PLATFORM_CAPABILITY_CLIPBOARD
		*(*uintptr)(unsafe.Add(base, 248)) = testClipboardReadCB
		*(*uintptr)(unsafe.Add(base, 256)) = testClipboardWriteCB
		status := register(base)
		runtime.KeepAlive(blob)
		runtime.KeepAlive(idBuf)
		if status != cabi.OK {
			testClipboardRegErr = &Error{Op: "wy_register_platform_adapter", Status: Status(status)}
		}
	})
	if testClipboardRegErr != nil {
		t.Fatalf("register test clipboard platform: %v", testClipboardRegErr)
	}
}

func newClipboardTestWindow(t *testing.T, width, height int) (*App, *Window) {
	t.Helper()
	registerTestClipboardPlatform(t)
	app, err := NewApp(AppOptions{
		Width:      width,
		Height:     height,
		Headless:   true,
		Renderer:   RendererSoftware,
		PlatformID: testClipboardPlatformID,
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	info, err := app.PlatformInfo()
	if err != nil {
		t.Fatalf("PlatformInfo: %v", err)
	}
	if info.PlatformID != testClipboardPlatformID || info.ServiceCapabilities&ServiceCapClipboardText == 0 {
		t.Fatalf("platform info = %+v, want test clipboard platform", info)
	}
	window, err := app.NewWindow(WindowOptions{Title: "selection-menu-test", Width: width, Height: height, Show: false})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = window.Close() })
	return app, window
}

func injectPointer(t *testing.T, window *Window, eventType int32, x, y float32, button uint32, op string) {
	t.Helper()
	if err := window.InjectPointer(eventType, x, y, button); err != nil {
		t.Fatalf("%s: %v", op, err)
	}
}

func injectClickAt(t *testing.T, window *Window, x, y float32, button uint32) {
	t.Helper()
	injectPointer(t, window, PointerMove, x, y, 0, "click move")
	injectPointer(t, window, PointerDown, x, y, button, "click down")
	injectPointer(t, window, PointerUp, x, y, button, "click up")
}

func injectKeyDown(t *testing.T, window *Window, key int32, modifiers uint32) {
	t.Helper()
	if err := window.InjectKey(KeyDown, key, modifiers); err != nil {
		t.Fatalf("InjectKey(%d): %v", key, err)
	}
}

func findTreeKind(node *TreeNode, kind string) *TreeNode {
	if node == nil {
		return nil
	}
	if node.Kind == kind {
		return node
	}
	for _, child := range node.Children {
		if found := findTreeKind(child, kind); found != nil {
			return found
		}
	}
	return nil
}

func findContextMenuElement(t *testing.T, window *Window, root *Element) *Element {
	t.Helper()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := findTreeKind(snap.Root, "context_menu")
	if node == nil {
		return nil
	}
	menu, err := root.Wrap(node.ID)
	if err != nil {
		t.Fatalf("Wrap context menu: %v", err)
	}
	return menu
}

func TestSelectionAndContextMenuConstants(t *testing.T) {
	if PointerButtonLeft != 1 || PointerButtonMiddle != 2 || PointerButtonRight != 3 {
		t.Fatalf("pointer buttons = %d/%d/%d", PointerButtonLeft, PointerButtonMiddle, PointerButtonRight)
	}
	if cabi.TypeContextMenu != 28 || TypeContextMenu != 28 {
		t.Fatalf("context menu type = %d/%d, want 28", cabi.TypeContextMenu, TypeContextMenu)
	}
	if PropSelectable != Property(0x011D) || PropContextMenu != Property(0x0312) {
		t.Fatalf("props = 0x%x/0x%x", uint32(PropSelectable), uint32(PropContextMenu))
	}
	if ActionOpenAt != Action(0x0038) || ActionCopy != Action(0x0014) || ActionSetSelection != Action(0x0022) {
		t.Fatalf("actions = 0x%x/0x%x/0x%x", uint32(ActionOpenAt), uint32(ActionCopy), uint32(ActionSetSelection))
	}
	if A11yRoleMenu != 18 || A11yRoleMenuItem != 19 {
		t.Fatalf("a11y roles = %d/%d, want 18/19", A11yRoleMenu, A11yRoleMenuItem)
	}
	if DataItemFlagDisabled != 1 || DataItemFlagSeparator != 2 {
		t.Fatalf("data item flags = %d/%d", DataItemFlagDisabled, DataItemFlagSeparator)
	}
}

func TestSelectableTextCopyAndDefaultMenu(t *testing.T) {
	resetTestClipboard(t)
	_, window := newClipboardTestWindow(t, 480, 360)
	root := window.Root()
	const content = "log line one\nlog line two"
	text := NewText(root, content, NewStyle().Width(230).Height(60),
		NewTextStyle().Size(14).LineHeight(20).Color(RGB(0, 0, 0)))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if text.Selectable() {
		t.Fatal("plain Text must default to non-selectable")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := text.Layout()
	if err != nil || rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("text layout = %+v err=%v", rect, err)
	}

	// Plain Text keeps its non-selectable contract and no default menu.
	injectPointer(t, window, PointerMove, rect.X+20, rect.Y+10, 0, "plain move")
	injectPointer(t, window, PointerDown, rect.X+20, rect.Y+10, PointerButtonLeft, "plain down")
	injectPointer(t, window, PointerMove, rect.X+160, rect.Y+10, PointerButtonLeft, "plain drag")
	injectPointer(t, window, PointerUp, rect.X+160, rect.Y+10, PointerButtonLeft, "plain up")
	if text.SelectionStart() != 0 || text.SelectionEnd() != 0 {
		t.Fatalf("plain selection = %d..%d, want 0..0", text.SelectionStart(), text.SelectionEnd())
	}
	requireStatus(t, text.SetSelectionRange(0, 4), StatusUnsupported)
	requireStatus(t, text.Copy(), StatusUnsupported)
	injectClickAt(t, window, rect.X+40, rect.Y+10, PointerButtonRight)
	if menu := findContextMenuElement(t, window, root); menu != nil {
		t.Fatalf("plain Text opened a default context menu: %+v", menu)
	}

	// Opt-in selectable mode: focusable, drag selection, keyboard copy and the
	// framework default Copy/Select All menu.
	if err := text.SetSelectable(true); err != nil {
		t.Fatalf("SetSelectable(true): %v", err)
	}
	if !text.Selectable() {
		t.Fatal("Selectable() = false after SetSelectable(true)")
	}
	if !text.Focusable() {
		t.Fatal("selectable Text should be focusable")
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit selectable: %v", err)
	}
	injectPointer(t, window, PointerMove, rect.X+20, rect.Y+10, 0, "drag move")
	injectPointer(t, window, PointerDown, rect.X+20, rect.Y+10, PointerButtonLeft, "drag down")
	injectPointer(t, window, PointerMove, rect.X+120, rect.Y+10, PointerButtonLeft, "drag move 2")
	dragStart, dragEnd := text.SelectionStart(), text.SelectionEnd()
	if dragStart >= dragEnd || dragEnd > 12 {
		t.Fatalf("drag selection = %d..%d, want non-empty first-line range", dragStart, dragEnd)
	}
	injectPointer(t, window, PointerUp, rect.X+120, rect.Y+10, PointerButtonLeft, "drag up")

	injectKeyDown(t, window, 'a', testModCtrl)
	if text.SelectionStart() != 0 || text.SelectionEnd() != int64(len(content)) {
		t.Fatalf("Ctrl+A selection = %d..%d, want 0..%d", text.SelectionStart(), text.SelectionEnd(), len(content))
	}
	injectKeyDown(t, window, 'c', testModCtrl)
	if got, writes := testClipboardValue(); got != content || writes != 1 {
		t.Fatalf("Ctrl+C clipboard = %q writes=%d, want full content/1", got, writes)
	}

	// Explicit selection range and Copy action.
	if err := text.SetSelectionRange(0, 5); err != nil {
		t.Fatalf("SetSelectionRange: %v", err)
	}
	if text.SelectionStart() != 0 || text.SelectionEnd() != 5 {
		t.Fatalf("SetSelectionRange selection = %d..%d", text.SelectionStart(), text.SelectionEnd())
	}
	if err := text.Copy(); err != nil {
		t.Fatalf("Copy: %v", err)
	}
	if got, _ := testClipboardValue(); got != "log l" {
		t.Fatalf("Copy clipboard = %q, want %q", got, "log l")
	}

	// Right-click inside an existing selection preserves it and opens the
	// framework default read-only text menu.
	if err := text.SetSelectionRange(0, int64(len(content))); err != nil {
		t.Fatalf("SetSelectionRange all: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit all: %v", err)
	}
	writeTestClipboard(t, "stale")
	injectClickAt(t, window, rect.X+40, rect.Y+10, PointerButtonRight)
	menu := findContextMenuElement(t, window, root)
	if menu == nil {
		t.Fatal("right-click on selectable Text did not create the default context menu")
	}
	if menu.TypeID() != cabi.TypeContextMenu || menu.TypeID() != TypeContextMenu {
		t.Fatalf("default menu type = %d", menu.TypeID())
	}
	if !menu.Open() {
		t.Fatal("default context menu should be open")
	}
	if text.SelectionStart() != 0 || text.SelectionEnd() != int64(len(content)) {
		t.Fatalf("right-click inside selection changed selection to %d..%d", text.SelectionStart(), text.SelectionEnd())
	}
	if menu.ItemCount() != 4 {
		t.Fatalf("default menu item count = %d, want 4", menu.ItemCount())
	}
	for index, want := range []string{"Cut", "Copy", "Paste", "Select All"} {
		if got, err := menu.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("default menu item %d = %q err=%v, want %q", index, got, err, want)
		}
	}
	// Clicking Copy in the default menu copies the selection and closes the menu.
	copyRect, err := menu.ItemRect(1)
	if err != nil || copyRect.W <= 0 || copyRect.H <= 0 {
		t.Fatalf("Copy item rect = %+v err=%v", copyRect, err)
	}
	injectClickAt(t, window, copyRect.X+copyRect.W/2, copyRect.Y+copyRect.H/2, PointerButtonLeft)
	if menu.Open() {
		t.Fatal("clicking Copy item should close the default menu")
	}
	if got, _ := testClipboardValue(); got != content {
		t.Fatalf("menu Copy clipboard = %q, want %q", got, content)
	}
	if text.SelectionStart() != 0 || text.SelectionEnd() != int64(len(content)) {
		t.Fatalf("menu Copy changed selection to %d..%d", text.SelectionStart(), text.SelectionEnd())
	}

	// Right-click outside the selection collapses it; Cut/Copy/Paste are
	// disabled and keyboard navigation skips them to Select All.
	if err := text.SetSelectionRange(13, int64(len(content))); err != nil {
		t.Fatalf("SetSelectionRange line 2: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit line 2: %v", err)
	}
	injectClickAt(t, window, rect.X+40, rect.Y+10, PointerButtonRight)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 2: %v", err)
	}
	if !menu.Open() || text.SelectionStart() != text.SelectionEnd() {
		t.Fatalf("right-click outside selection: open=%v selection=%d..%d", menu.Open(), text.SelectionStart(), text.SelectionEnd())
	}
	injectKeyDown(t, window, testKeyDown, 0)
	if got := menu.SelectedIndex(); got != 3 {
		t.Fatalf("Down on disabled default menu selected index = %d, want 3 (Select All)", got)
	}
	injectKeyDown(t, window, KeyEnter, 0)
	if menu.Open() {
		t.Fatal("activating Select All should close the default menu")
	}
	if text.SelectionStart() != 0 || text.SelectionEnd() != int64(len(content)) {
		t.Fatalf("Select All selection = %d..%d", text.SelectionStart(), text.SelectionEnd())
	}

	// Turning selectable off restores the plain Text contract.
	if err := text.SetSelectable(false); err != nil {
		t.Fatalf("SetSelectable(false): %v", err)
	}
	if text.Selectable() || text.SelectionEnd() != 0 {
		t.Fatalf("selectable off: selectable=%v selectionEnd=%d", text.Selectable(), text.SelectionEnd())
	}
	requireStatus(t, text.Copy(), StatusUnsupported)
}

func TestContextMenuItemsAttachActivateAndDismiss(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	// Constructors report errors consistently.
	bad := NewContextMenu(nil, NewStyle())
	if bad == nil || bad.Err() == nil || bad.Valid() {
		t.Fatalf("NewContextMenu(nil) = %v err=%v valid=%v", bad, bad.Err(), bad.Valid())
	}
	requireStatus(t, bad.Err(), StatusInvalidHandle)
	if _, err := NewContextMenuE(nil, NewStyle()); err == nil {
		t.Fatal("NewContextMenuE(nil) expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	target := NewContainer(root, NewStyle().Width(200).Height(40).Background(RGB(238, 238, 238)))
	if target.Err() != nil {
		t.Fatalf("NewContainer: %v", target.Err())
	}
	target.SetDebugName("menu.target")

	menu, err := NewContextMenuE(root, NewStyle())
	if err != nil || menu == nil || !menu.Valid() {
		t.Fatalf("NewContextMenuE: menu=%v err=%v", menu, err)
	}
	if menu.TypeID() != cabi.TypeContextMenu || menu.TypeID() != 28 {
		t.Fatalf("menu type = %d, want 28", menu.TypeID())
	}
	if err := menu.SetDebugName("test.menu"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	a11y, err := menu.A11y()
	if err != nil || a11y.Role != A11yRoleMenu {
		t.Fatalf("menu A11y = %+v err=%v, want role Menu", a11y, err)
	}

	// Plain append/clear item path.
	if err := menu.SetItemHeight(24); err != nil {
		t.Fatalf("SetItemHeight: %v", err)
	}
	for _, label := range []string{"Open", "Preview", "Copy path"} {
		if err := menu.AppendItem(label); err != nil {
			t.Fatalf("AppendItem(%q): %v", label, err)
		}
	}
	if menu.ItemCount() != 3 {
		t.Fatalf("ItemCount = %d, want 3", menu.ItemCount())
	}
	if got, err := menu.ItemText(1); err != nil || got != "Preview" {
		t.Fatalf("ItemText(1) = %q err=%v, want Preview", got, err)
	}
	if err := menu.ClearItems(); err != nil {
		t.Fatalf("ClearItems: %v", err)
	}
	if menu.ItemCount() != 0 {
		t.Fatalf("ItemCount after ClearItems = %d", menu.ItemCount())
	}

	// Provider-backed items support disabled and separator flags, item height
	// and accessibility names.
	items := []DataItem{
		{Text: "Open"},
		{Text: "Busy", Flags: DataItemFlagDisabled},
		{Text: "", Flags: DataItemFlagSeparator},
		{Text: "Extract", A11yName: "Extract selected"},
	}
	if err := menu.SetDataItems(items); err != nil {
		t.Fatalf("SetDataItems: %v", err)
	}
	if menu.ItemCount() != 4 {
		t.Fatalf("provider ItemCount = %d, want 4", menu.ItemCount())
	}
	for index, want := range []string{"Open", "Busy", "", "Extract"} {
		if got, err := menu.ItemText(int64(index)); err != nil || got != want {
			t.Fatalf("provider ItemText(%d) = %q err=%v, want %q", index, got, err, want)
		}
	}
	if _, err := menu.ItemText(-1); err == nil {
		t.Fatal("ItemText(-1) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := menu.ItemText(99); err == nil {
		t.Fatal("ItemText(99) expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if handle, err := menu.ItemHandle(1); err != nil || handle == 0 {
		t.Fatalf("ItemHandle(1) = %d err=%v", handle, err)
	}

	var activated []int64
	activatedSub, err := menu.OnItemActivated(func(ev Event) { activated = append(activated, ev.Int64) })
	if err != nil {
		t.Fatalf("OnItemActivated: %v", err)
	}
	defer activatedSub.Close()
	dismissed := 0
	dismissedSub, err := menu.OnDismissed(func(Event) { dismissed++ })
	if err != nil {
		t.Fatalf("OnDismissed: %v", err)
	}
	defer dismissedSub.Close()
	var lifecycle []uint32
	lifecycleSub, err := menu.Subscribe(EventClassMask(EventClassLifecycle), 0, func(ev Event) {
		lifecycle = append(lifecycle, ev.ID)
	})
	if err != nil {
		t.Fatalf("Subscribe lifecycle: %v", err)
	}
	defer lifecycleSub.Close()

	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu: %v", err)
	}
	if !menu.Open() {
		t.Fatal("menu should be open after OpenAt")
	}
	if menu.SelectedIndex() != -1 {
		t.Fatalf("SelectedIndex after open = %d, want -1", menu.SelectedIndex())
	}
	menuRect, err := menu.Layout()
	if err != nil {
		t.Fatalf("menu Layout: %v", err)
	}
	if abs32(menuRect.X-20) > 0.5 || abs32(menuRect.Y-100) > 0.5 {
		t.Fatalf("menu layout = %+v, want x=20 y=100", menuRect)
	}
	if len(lifecycle) < 2 || lifecycle[0] != EventOpened || lifecycle[1] != EventShown {
		t.Fatalf("open lifecycle events = %#x, want Opened,Shown", lifecycle)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByDebugName("test.menu")
	if node == nil || node.Kind != "context_menu" || node.TypeID != TypeContextMenu {
		t.Fatalf("context menu tree node = %+v", node)
	}
	row0, err := menu.ItemRect(0)
	if err != nil || abs32(row0.H-24) > 0.5 {
		t.Fatalf("item 0 rect = %+v err=%v, want height 24", row0, err)
	}
	sepRect, err := menu.ItemRect(2)
	if err != nil || abs32(sepRect.H-9) > 0.5 {
		t.Fatalf("separator rect = %+v err=%v, want height 9", sepRect, err)
	}
	row1, err := menu.ItemRect(1)
	if err != nil || row1.Y <= row0.Y || row1.Y >= sepRect.Y {
		t.Fatalf("item rect ordering row0=%+v row1=%+v sep=%+v err=%v", row0, row1, sepRect, err)
	}

	// Keyboard navigation skips disabled and separator rows.
	injectKeyDown(t, window, testKeyDown, 0)
	if got := menu.SelectedIndex(); got != 0 {
		t.Fatalf("Down selected index = %d, want 0", got)
	}
	injectKeyDown(t, window, testKeyDown, 0)
	if got := menu.SelectedIndex(); got != 3 {
		t.Fatalf("second Down selected index = %d, want 3", got)
	}
	injectKeyDown(t, window, testKeyUp, 0)
	if got := menu.SelectedIndex(); got != 0 {
		t.Fatalf("Up selected index = %d, want 0", got)
	}
	injectKeyDown(t, window, KeyEnter, 0)
	if menu.Open() || len(activated) != 1 || activated[0] != 0 {
		t.Fatalf("Enter activated=%v open=%v, want [0] closed", activated, menu.Open())
	}
	if dismissed != 0 {
		t.Fatalf("dismissed after activation = %d, want 0", dismissed)
	}

	// Disabled row click is ignored and keeps the menu open; enabled row click
	// activates the same index and closes the menu.
	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt 2: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 2: %v", err)
	}
	disabledRect, err := menu.ItemRect(1)
	if err != nil {
		t.Fatalf("disabled rect: %v", err)
	}
	injectClickAt(t, window, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2, PointerButtonLeft)
	if !menu.Open() || len(activated) != 1 {
		t.Fatalf("disabled click: open=%v activated=%v", menu.Open(), activated)
	}
	enabledRect, err := menu.ItemRect(3)
	if err != nil {
		t.Fatalf("enabled rect: %v", err)
	}
	injectClickAt(t, window, enabledRect.X+enabledRect.W/2, enabledRect.Y+enabledRect.H/2, PointerButtonLeft)
	if menu.Open() || len(activated) != 2 || activated[1] != 3 {
		t.Fatalf("enabled click: open=%v activated=%v, want [0 3]", menu.Open(), activated)
	}

	// Escape dismisses and emits Dismissed/Closed/Hidden.
	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt 3: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 3: %v", err)
	}
	lifecycle = nil
	injectKeyDown(t, window, testKeyEscape, 0)
	if menu.Open() || dismissed != 1 {
		t.Fatalf("Escape: open=%v dismissed=%d, want closed/1", menu.Open(), dismissed)
	}
	wantDismissEvents := []uint32{EventDismissRequested, EventDismissed, EventClosed, EventHidden}
	if len(lifecycle) != len(wantDismissEvents) {
		t.Fatalf("dismiss lifecycle events = %#x, want %#x", lifecycle, wantDismissEvents)
	}
	for i, id := range wantDismissEvents {
		if lifecycle[i] != id {
			t.Fatalf("dismiss lifecycle[%d] = %#x, want %#x", i, lifecycle[i], id)
		}
	}

	// Outside click dismisses.
	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt 4: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 4: %v", err)
	}
	injectClickAt(t, window, 440, 330, PointerButtonLeft)
	if menu.Open() || dismissed != 2 {
		t.Fatalf("outside click: open=%v dismissed=%d, want closed/2", menu.Open(), dismissed)
	}

	// Programmatic Close does not dismiss; Dismiss does.
	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt 5: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 5: %v", err)
	}
	if err := menu.Close(); err != nil || menu.Open() || dismissed != 2 {
		t.Fatalf("Close: err=%v open=%v dismissed=%d", err, menu.Open(), dismissed)
	}
	if err := menu.OpenAt(20, 100); err != nil {
		t.Fatalf("OpenAt 6: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit menu 6: %v", err)
	}
	if err := menu.Dismiss(); err != nil || menu.Open() || dismissed != 3 {
		t.Fatalf("Dismiss: err=%v open=%v dismissed=%d", err, menu.Open(), dismissed)
	}

	// Update provider items while reusing the menu.
	updated := []DataItem{{Text: "Rename"}, {Text: "", Flags: DataItemFlagSeparator}, {Text: "Delete", Flags: DataItemFlagDisabled}}
	if err := menu.SetDataItems(updated); err != nil {
		t.Fatalf("SetDataItems update: %v", err)
	}
	if menu.ItemCount() != 3 {
		t.Fatalf("updated ItemCount = %d, want 3", menu.ItemCount())
	}
	if got, err := menu.ItemText(0); err != nil || got != "Rename" {
		t.Fatalf("updated ItemText(0) = %q err=%v", got, err)
	}
	if err := menu.NotifyData(); err != nil {
		t.Fatalf("NotifyData: %v", err)
	}

	// Attach to a target component; right-click opens at the pointer.
	if err := target.SetContextMenu(menu); err != nil {
		t.Fatalf("SetContextMenu: %v", err)
	}
	if target.ContextMenuHandle() != menu.Handle() || target.ContextMenu() == nil || target.ContextMenu().Handle() != menu.Handle() {
		t.Fatalf("attached menu handle = %d/%v, want %d", target.ContextMenuHandle(), target.ContextMenu(), menu.Handle())
	}
	// Invalid target handle/type is rejected by the native property.
	requireStatus(t, menu.SetContextMenu(target), StatusInvalidHandle)
	if err := target.SetContextMenu(nil); err != nil {
		t.Fatalf("detach: %v", err)
	}
	if target.ContextMenuHandle() != 0 || target.ContextMenu() != nil {
		t.Fatalf("detached menu = %d/%v", target.ContextMenuHandle(), target.ContextMenu())
	}
	if err := menu.AttachTo(target); err != nil {
		t.Fatalf("AttachTo: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit target: %v", err)
	}
	targetRect, err := target.Layout()
	if err != nil {
		t.Fatalf("target Layout: %v", err)
	}
	injectClickAt(t, window, targetRect.X+30, targetRect.Y+20, PointerButtonRight)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit right-click: %v", err)
	}
	if !menu.Open() {
		t.Fatal("right-click on target did not open attached menu")
	}
	openRect, err := menu.Layout()
	if err != nil {
		t.Fatalf("menu Layout: %v", err)
	}
	if abs32(openRect.X-(targetRect.X+30)) > 1 || abs32(openRect.Y-(targetRect.Y+20)) > 1 {
		t.Fatalf("attached menu layout = %+v, want pointer (%v,%v)", openRect, targetRect.X+30, targetRect.Y+20)
	}
	// Activate first updated row (Rename) via mouse to verify provider content.
	renameRect, err := menu.ItemRect(0)
	if err != nil {
		t.Fatalf("Rename rect: %v", err)
	}
	injectClickAt(t, window, renameRect.X+renameRect.W/2, renameRect.Y+renameRect.H/2, PointerButtonLeft)
	if menu.Open() || len(activated) != 3 || activated[2] != 0 {
		t.Fatalf("attached menu activation: open=%v activated=%v openRect=%+v renameRect=%+v targetRect=%+v", menu.Open(), activated, openRect, renameRect, targetRect)
	}

	// Independent menus keep independent state and data.
	second := NewContextMenu(root, NewStyle())
	if second.Err() != nil {
		t.Fatalf("second menu: %v", second.Err())
	}
	if err := second.SetDataItems([]DataItem{{Text: "Only"}, {Text: "Two"}}); err != nil {
		t.Fatalf("second SetDataItems: %v", err)
	}
	if second.ItemCount() != 2 || menu.ItemCount() != 3 {
		t.Fatalf("independent item counts = second:%d first:%d", second.ItemCount(), menu.ItemCount())
	}
	if firstText, _ := menu.ItemText(0); firstText != "Rename" {
		t.Fatalf("first menu text changed to %q", firstText)
	}

	// Stale handles and unsupported component types fail with structured errors.
	if err := menu.ClearDataProvider(); err != nil {
		t.Fatalf("ClearDataProvider: %v", err)
	}
	if err := menu.Destroy(); err != nil {
		t.Fatalf("Destroy menu: %v", err)
	}
	requireStatus(t, menu.OpenAt(1, 2), StatusInvalidHandle)
	requireStatus(t, menu.SetDataItems(items), StatusInvalidHandle)
	requireStatus(t, menu.AttachTo(target), StatusInvalidHandle)
	if _, err := menu.ItemText(0); err == nil {
		t.Fatal("stale ItemText expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := menu.OnDismissed(func(Event) {}); err == nil {
		t.Fatal("stale OnDismissed expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	// Target had the destroyed menu attached; native right-click must ignore the
	// stale handle without panicking.
	injectClickAt(t, window, targetRect.X+30, targetRect.Y+20, PointerButtonRight)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit after menu destroy: %v", err)
	}
	text := NewText(root, "plain", NewStyle().Width(100).Height(24), TextStyle{})
	requireStatus(t, text.OpenAt(1, 2), StatusNotFound)
	if _, err := text.ItemText(0); err == nil {
		t.Fatal("ItemText on Text expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	requireStatus(t, second.SetContextMenu(target), StatusInvalidHandle)
}

func abs32(v float32) float32 {
	if v < 0 {
		return -v
	}
	return v
}
