// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestElementTreeQueries(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	bg := RGB(10, 20, 30)
	container := NewContainer(root, NewStyle().
		Width(300).Height(200).
		PaddingTRBL(1, 2, 3, 4).
		MarginHV(5, 6).
		Background(bg).
		Border(2, RGB(40, 50, 60)).
		RadiusCorners(1, 2, 3, 4).
		Gap(7).
		Opacity(0.75))
	if container.Err() != nil {
		t.Fatalf("NewContainer: %v", container.Err())
	}
	row := NewRow(container, NewStyle().Width(250).Height(50).Gap(4))
	if row.Err() != nil {
		t.Fatalf("NewRow: %v", row.Err())
	}
	text := NewText(row, "Hello", NewStyle().Width(80).Height(24), TextStyle{}.Size(14))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	button := NewButton(row, "Save", NewStyle().Width(90).Height(30).Background(RGB(200, 210, 220)), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := button.SetA11y(A11yRoleButton, "Save", "Save the file"); err != nil {
		t.Fatalf("SetA11y: %v", err)
	}
	if err := button.SetStateStyle(StateFocus, NewStyle().Background(RGB(1, 2, 3))); err != nil {
		t.Fatalf("SetStateStyle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	rootChildren, err := root.Children()
	if err != nil {
		t.Fatalf("root.Children: %v", err)
	}
	if len(rootChildren) != 1 || rootChildren[0].Handle() != container.Handle() {
		t.Fatalf("root children = %+v", rootChildren)
	}
	if got := rootChildren[0]; !got.Valid() || got.TypeID() != cabi.TypeContainer || got.App() != app {
		t.Fatalf("container wrapper valid=%v type=%d app=%p", got.Valid(), got.TypeID(), got.App())
	}
	containerChildren, err := container.Children()
	if err != nil {
		t.Fatalf("container.Children: %v", err)
	}
	if len(containerChildren) != 1 || containerChildren[0].Handle() != row.Handle() || containerChildren[0].TypeID() != cabi.TypeRow {
		t.Fatalf("container children = %+v", containerChildren)
	}
	rowChildren, err := row.Children()
	if err != nil {
		t.Fatalf("row.Children: %v", err)
	}
	if len(rowChildren) != 2 || rowChildren[0].Handle() != text.Handle() || rowChildren[1].Handle() != button.Handle() {
		t.Fatalf("row children = %+v", rowChildren)
	}
	if rowChildren[0].TypeID() != cabi.TypeText || rowChildren[1].TypeID() != cabi.TypeButton {
		t.Fatalf("row child types = %d, %d", rowChildren[0].TypeID(), rowChildren[1].TypeID())
	}
	leafChildren, err := rowChildren[0].Children()
	if err != nil {
		t.Fatalf("text.Children: %v", err)
	}
	if len(leafChildren) != 0 {
		t.Fatalf("text children = %+v", leafChildren)
	}

	parent, ok, err := rowChildren[1].Parent()
	if err != nil || !ok || parent == nil || parent.Handle() != row.Handle() || parent.TypeID() != cabi.TypeRow {
		t.Fatalf("button.Parent = %+v ok=%v err=%v", parent, ok, err)
	}
	parent, ok, err = container.Parent()
	if err != nil || !ok || parent == nil || parent.Handle() != root.Handle() {
		t.Fatalf("container.Parent = %+v ok=%v err=%v", parent, ok, err)
	}
	parent, ok, err = root.Parent()
	if err != nil || ok || parent != nil {
		t.Fatalf("root.Parent = %+v ok=%v err=%v, want nil,false,nil", parent, ok, err)
	}

	wrapped, err := window.Wrap(button.Handle())
	if err != nil {
		t.Fatalf("Window.Wrap: %v", err)
	}
	if wrapped.Handle() != button.Handle() || wrapped.TypeID() != cabi.TypeButton || !wrapped.Valid() {
		t.Fatalf("Window.Wrap result = %+v", wrapped)
	}
	if wrapped.Label() != "Save" {
		t.Fatalf("wrapped button label = %q", wrapped.Label())
	}
	wrappedFromElement, err := rowChildren[0].Wrap(button.Handle())
	if err != nil || wrappedFromElement.Handle() != button.Handle() {
		t.Fatalf("Element.Wrap = %+v, %v", wrappedFromElement, err)
	}
	if _, err := window.Wrap(0); err == nil {
		t.Fatal("expected invalid handle error for Wrap(0)")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := window.Wrap(0xdeadbeef); err == nil {
		t.Fatal("expected stale handle error for Wrap")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	bounds, err := container.Bounds()
	if err != nil {
		t.Fatalf("container.Bounds: %v", err)
	}
	layout, err := container.Layout()
	if err != nil {
		t.Fatalf("container.Layout: %v", err)
	}
	if bounds != layout || bounds.W != 300 || bounds.H != 200 {
		t.Fatalf("container bounds = %+v layout = %+v", bounds, layout)
	}

	style, err := container.ComputedStyle()
	if err != nil {
		t.Fatalf("container.ComputedStyle: %v", err)
	}
	if style.Background != bg || style.Width.Kind != LengthPx || style.Width.Value != 300 ||
		style.Height.Kind != LengthPx || style.Height.Value != 200 ||
		style.Padding != [4]float32{1, 2, 3, 4} ||
		style.Margin != [4]float32{5, 6, 5, 6} ||
		style.BorderWidth != [4]float32{2, 2, 2, 2} ||
		style.BorderColor != RGB(40, 50, 60) ||
		style.BorderRadius != [4]float32{1, 2, 3, 4} ||
		style.Gap != 7 || style.Opacity != 0.75 {
		t.Fatalf("container ComputedStyle = %+v", style)
	}

	buttonState, err := button.State()
	if err != nil {
		t.Fatalf("button.State: %v", err)
	}
	if buttonState&ComponentStateEnabled == 0 || buttonState&ComponentStateVisible == 0 {
		t.Fatalf("button state = %#x", buttonState)
	}
	if err := button.Focus(); err != nil {
		t.Fatalf("button.Focus: %v", err)
	}
	buttonState, err = button.State()
	if err != nil {
		t.Fatalf("button.State after focus: %v", err)
	}
	if buttonState&ComponentStateFocused == 0 {
		t.Fatalf("button state after focus = %#x", buttonState)
	}
	// WY_QUERY_STYLE_STATE is implemented in the native core but omitted from
	// the generated type query contract in the current wenyi build, so the
	// public query currently returns WY_ERR_NOT_FOUND. Validate the value if a
	// future native library exposes it, otherwise require the structured status.
	if state, err := button.StyleState(); err == nil {
		if state != StateFocus {
			t.Fatalf("button StyleState after focus = %v, want %v", state, StateFocus)
		}
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	computed, err := button.ComputedStyle()
	if err != nil {
		t.Fatalf("button ComputedStyle focused: %v", err)
	}
	if computed.Background != RGB(1, 2, 3) {
		t.Fatalf("button focused computed background = %v", computed.Background)
	}
	if state, err := text.StyleState(); err == nil {
		if state != StateNormal {
			t.Fatalf("text StyleState = %v, want %v", state, StateNormal)
		}
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	a11y, err := button.A11y()
	if err != nil {
		t.Fatalf("button.A11y: %v", err)
	}
	if a11y.Role != A11yRoleButton || a11y.Name != "Save" || a11y.Description != "Save the file" {
		t.Fatalf("button A11y = %+v", a11y)
	}
	slots, err := button.Slots()
	if err != nil {
		t.Fatalf("button.Slots: %v", err)
	}
	if len(slots) != 0 {
		t.Fatalf("button slots = %+v", slots)
	}

	if err := button.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	if _, err := button.Children(); err == nil {
		t.Fatal("expected stale element Children error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := button.Bounds(); err == nil {
		t.Fatal("expected stale element Bounds error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := button.ComputedStyle(); err == nil {
		t.Fatal("expected stale element ComputedStyle error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := button.A11y(); err == nil {
		t.Fatal("expected stale element A11y error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, _, err := button.Parent(); err == nil {
		t.Fatal("expected stale element Parent error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestWindowTreeSnapshot(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	if err := root.SetDebugName("window.root"); err != nil {
		t.Fatalf("root SetDebugName: %v", err)
	}

	container := NewContainer(root, NewStyle().Width(360).Height(240))
	if container.Err() != nil {
		t.Fatalf("NewContainer: %v", container.Err())
	}
	if err := container.SetDebugName("main"); err != nil {
		t.Fatalf("container debug name: %v", err)
	}
	row := NewRow(container, NewStyle().Width(300).Height(40))
	if row.Err() != nil {
		t.Fatalf("NewRow: %v", row.Err())
	}
	if err := row.SetDebugName("toolbar"); err != nil {
		t.Fatalf("row debug name: %v", err)
	}
	text := NewText(row, "Title", NewStyle().Width(100).Height(24), TextStyle{}.Size(16))
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if err := text.SetDebugName("title"); err != nil {
		t.Fatalf("text debug name: %v", err)
	}
	buttonColor := RGB(210, 220, 230)
	button := NewButton(row, "Go", NewStyle().Width(80).Height(32).Background(buttonColor), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := button.SetDebugName("main.go"); err != nil {
		t.Fatalf("button debug name: %v", err)
	}
	if err := button.SetA11y(A11yRoleButton, "Go", ""); err != nil {
		t.Fatalf("button SetA11y: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	if snap == nil || snap.Root == nil {
		t.Fatal("TreeSnapshot returned nil root")
	}
	if snap.Root.ID != root.Handle() || snap.Root.Parent != 0 {
		t.Fatalf("root node = %+v", snap.Root)
	}
	if len(snap.Root.Children) != 1 || snap.Root.Children[0].ID != container.Handle() {
		t.Fatalf("root children = %+v", snap.Root.Children)
	}
	containerNode := snap.Root.Children[0]
	if containerNode.Kind != "container" || containerNode.DebugName != "main" ||
		containerNode.TypeID != cabi.TypeContainer || containerNode.Parent != root.Handle() {
		t.Fatalf("container node = %+v", containerNode)
	}
	if len(containerNode.Children) != 1 || containerNode.Children[0].ID != row.Handle() {
		t.Fatalf("container children = %+v", containerNode.Children)
	}
	rowNode := containerNode.Children[0]
	if rowNode.Kind != "row" || rowNode.DebugName != "toolbar" || rowNode.Parent != container.Handle() {
		t.Fatalf("row node = %+v", rowNode)
	}
	if len(rowNode.Children) != 2 || rowNode.Children[0].ID != text.Handle() || rowNode.Children[1].ID != button.Handle() {
		t.Fatalf("row children = %+v", rowNode.Children)
	}

	textNode := snap.FindByDebugName("title")
	if textNode == nil || textNode.ID != text.Handle() || textNode.Kind != "text" || textNode.Text != "Title" {
		t.Fatalf("FindByDebugName(title) = %+v", textNode)
	}
	buttonNode := snap.FindByDebugName("main.go")
	if buttonNode == nil || buttonNode.ID != button.Handle() || buttonNode.Kind != "button" ||
		buttonNode.Text != "Go" || buttonNode.Parent != row.Handle() {
		t.Fatalf("FindByDebugName(main.go) = %+v", buttonNode)
	}
	if buttonNode.Style.Background != buttonColor || buttonNode.Style.Width.Kind != LengthPx || buttonNode.Style.Width.Value != 80 {
		t.Fatalf("button node style = %+v", buttonNode.Style)
	}
	bounds, err := button.Bounds()
	if err != nil {
		t.Fatalf("button.Bounds: %v", err)
	}
	if buttonNode.Layout != bounds {
		t.Fatalf("button node layout = %+v, want %+v", buttonNode.Layout, bounds)
	}
	info, err := button.Info()
	if err != nil {
		t.Fatalf("button.Info: %v", err)
	}
	if buttonNode.Flags != info.Flags || buttonNode.State != info.State {
		t.Fatalf("button node flags/state = %#x/%#x, info %#x/%#x", buttonNode.Flags, buttonNode.State, info.Flags, info.State)
	}
	if buttonNode.State&ComponentStateEnabled == 0 || buttonNode.State&ComponentStateVisible == 0 {
		t.Fatalf("button node state = %#x", buttonNode.State)
	}
	if snap.FindByDebugName("missing") != nil || snap.FindByDebugName("") != nil {
		t.Fatal("FindByDebugName matched missing/empty name")
	}
	if snap.FindByID(button.Handle()) != buttonNode || snap.FindByID(1234567) != nil {
		t.Fatal("FindByID mismatch")
	}
	if snap.FindByPath() != snap.Root {
		t.Fatal("FindByPath() did not return root")
	}
	if snap.FindByPath(0) != containerNode || snap.FindByPath(0, 0) != rowNode ||
		snap.FindByPath(0, 0, 1) != buttonNode {
		t.Fatal("FindByPath index resolution mismatch")
	}
	if snap.FindByPath(-1) != nil || snap.FindByPath(0, 9) != nil || snap.FindByPath(0, 0, 0, 0) != nil {
		t.Fatal("FindByPath out-of-range resolution mismatch")
	}

	pretty, err := snap.PrettyJSON()
	if err != nil {
		t.Fatalf("PrettyJSON: %v", err)
	}
	if !strings.Contains(pretty, "\n  \"root\"") || !strings.Contains(pretty, "\"debug_name\": \"main.go\"") {
		t.Fatalf("PrettyJSON is not indented as expected: %s", pretty[:min(300, len(pretty))])
	}
	if !json.Valid([]byte(pretty)) {
		t.Fatal("PrettyJSON is not valid JSON")
	}
	var decoded map[string]any
	if err := json.Unmarshal([]byte(pretty), &decoded); err != nil {
		t.Fatalf("unmarshal PrettyJSON: %v", err)
	}
	if _, ok := decoded["root"]; !ok {
		t.Fatalf("PrettyJSON missing root key: %v", decoded)
	}
	compact, err := json.Marshal(snap)
	if err != nil || !json.Valid(compact) {
		t.Fatalf("json.Marshal(snap) = %q, err=%v", compact, err)
	}

	// A closed window or a non-owner thread cannot build a snapshot.
	errCh := make(chan error, 1)
	go func() {
		_, err := window.TreeSnapshot()
		errCh <- err
	}()
	if err := <-errCh; err == nil {
		t.Fatal("expected wrong-thread TreeSnapshot error")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusWrongThread {
			t.Fatalf("wrong-thread TreeSnapshot error = %v, want StatusWrongThread", err)
		}
	}
	if err := window.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := window.TreeSnapshot(); err == nil {
		t.Fatal("expected closed-window TreeSnapshot error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := window.Wrap(button.Handle()); err == nil {
		t.Fatal("expected closed-window Wrap error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestTreeSnapshotTextKinds(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	items := []*Element{
		NewText(root, "plain text", NewStyle().Height(20), TextStyle{}),
		NewBadge(root, "badge", NewStyle().Height(20), TextStyle{}),
		NewButton(root, "button label", NewStyle().Height(24), TextStyle{}),
		NewCheckbox(root, "checkbox label", false, NewStyle().Height(24), TextStyle{}),
		NewInput(root, "hint", "input value", NewStyle().Height(28), TextStyle{}),
		NewTooltip(root, "tooltip text", NewStyle().Height(20), TextStyle{}),
		NewModal(root, "modal title", "modal body", NewStyle().Height(20), TextStyle{}),
		NewNotification(root, "notice title", "notice body", NewStyle().Height(20), TextStyle{}),
		NewIconButton(root, "icon-label", NewStyle().Width(32).Height(32), TextStyle{}),
	}
	names := []string{
		"kind.text", "kind.badge", "kind.button", "kind.checkbox", "kind.input",
		"kind.tooltip", "kind.modal", "kind.notification", "kind.icon",
	}
	want := []string{
		"plain text", "badge", "button label", "checkbox label", "input value",
		"tooltip text", "modal title", "notice title\nnotice body", "icon-label",
	}
	for i, item := range items {
		if item.Err() != nil {
			t.Fatalf("%s constructor: %v", names[i], item.Err())
		}
		if err := item.SetDebugName(names[i]); err != nil {
			t.Fatalf("%s SetDebugName: %v", names[i], err)
		}
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	for i, name := range names {
		node := snap.FindByDebugName(name)
		if node == nil {
			t.Fatalf("missing node %q", name)
		}
		if node.Text != want[i] {
			t.Fatalf("node %q text = %q, want %q", name, node.Text, want[i])
		}
	}
}
