// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"bytes"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
)

func containsAll(haystack string, needles ...string) bool {
	for _, needle := range needles {
		if !strings.Contains(haystack, needle) {
			return false
		}
	}
	return true
}

func compactJSON(t *testing.T, document string) string {
	t.Helper()
	var out bytes.Buffer
	if err := json.Compact(&out, []byte(document)); err != nil {
		t.Fatalf("json.Compact: %v (%q)", err, document)
	}
	return out.String()
}

func TestTreeDumpExOptionsAndFilters(t *testing.T) {
	if TreeDumpPretty != 1 || TreeDumpSummary != 2 ||
		NodeKindBox != 0 || NodeKindText != 1 || NodeKindCanvas != 2 ||
		NodeKindImage != 3 || NodeKindView3D != 4 {
		t.Fatal("tree dump constants do not mirror wenyi_diagnostics.h/wenyi.h")
	}

	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	if err := root.SetDebugName("root"); err != nil {
		t.Fatalf("root SetDebugName: %v", err)
	}
	panelA := NewContainer(root, NewStyle().Width(300).Height(200))
	if panelA.Err() != nil {
		t.Fatalf("NewContainer panelA: %v", panelA.Err())
	}
	if err := panelA.SetDebugName("panel.a"); err != nil {
		t.Fatalf("panelA SetDebugName: %v", err)
	}
	titleA := NewText(panelA, "Alpha", NewStyle().Width(200).Height(24), TextStyle{})
	if titleA.Err() != nil {
		t.Fatalf("NewText titleA: %v", titleA.Err())
	}
	if err := titleA.SetDebugName("panel.a.title"); err != nil {
		t.Fatalf("titleA SetDebugName: %v", err)
	}
	innerA := NewContainer(panelA, NewStyle().Width(200).Height(60))
	if innerA.Err() != nil {
		t.Fatalf("NewContainer innerA: %v", innerA.Err())
	}
	if err := innerA.SetDebugName("panel.a.inner"); err != nil {
		t.Fatalf("innerA SetDebugName: %v", err)
	}
	labelA := NewText(innerA, "Inner", NewStyle().Width(180).Height(20), TextStyle{})
	if labelA.Err() != nil {
		t.Fatalf("NewText labelA: %v", labelA.Err())
	}
	if err := labelA.SetDebugName("panel.a.inner.label"); err != nil {
		t.Fatalf("labelA SetDebugName: %v", err)
	}
	panelB := NewContainer(root, NewStyle().Width(300).Height(120))
	if panelB.Err() != nil {
		t.Fatalf("NewContainer panelB: %v", panelB.Err())
	}
	if err := panelB.SetDebugName("panel.b"); err != nil {
		t.Fatalf("panelB SetDebugName: %v", err)
	}
	titleB := NewText(panelB, "Beta", NewStyle().Width(200).Height(24), TextStyle{})
	if titleB.Err() != nil {
		t.Fatalf("NewText titleB: %v", titleB.Err())
	}
	if err := titleB.SetDebugName("panel.b.title"); err != nil {
		t.Fatalf("titleB SetDebugName: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	compact, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	exDefault, err := window.DumpTreeEx(TreeDumpOptions{})
	if err != nil {
		t.Fatalf("Window.DumpTreeEx zero: %v", err)
	}
	if exDefault != compact {
		t.Fatal("Window.DumpTreeEx zero options differ from DumpTree")
	}
	appDefault, err := app.DumpTreeEx(TreeDumpOptions{})
	if err != nil {
		t.Fatalf("App.DumpTreeEx zero: %v", err)
	}
	if appDefault != compact {
		t.Fatal("App.DumpTreeEx zero options differ from DumpTree")
	}

	pretty, err := window.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty})
	if err != nil {
		t.Fatalf("DumpTreeEx pretty: %v", err)
	}
	requireValidJSON(t, "pretty tree", pretty)
	if !strings.Contains(pretty, "\n  \"root\":") {
		t.Fatalf("pretty tree is not indented by 2 spaces: %q", pretty[:min(200, len(pretty))])
	}
	if compactJSON(t, pretty) != compact {
		t.Fatal("pretty tree JSON differs from compact tree")
	}
	appPretty, err := app.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty})
	if err != nil {
		t.Fatalf("App.DumpTreeEx pretty: %v", err)
	}
	if appPretty != pretty {
		t.Fatal("headless App/Window pretty tree dumps differ")
	}
	prettyDefaultIndent, err := window.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty, Indent: 0})
	if err != nil {
		t.Fatalf("DumpTreeEx pretty indent 0: %v", err)
	}
	if prettyDefaultIndent != pretty {
		t.Fatal("indent 0 did not select the default 2-space indent")
	}
	prettyFour, err := window.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty, Indent: 4})
	if err != nil {
		t.Fatalf("DumpTreeEx pretty indent 4: %v", err)
	}
	requireValidJSON(t, "pretty indent 4", prettyFour)
	if !strings.Contains(prettyFour, "\n    \"root\":") {
		t.Fatalf("indent 4 tree is not indented by 4 spaces: %q", prettyFour[:min(200, len(prettyFour))])
	}
	if compactJSON(t, prettyFour) != compact {
		t.Fatal("indent 4 tree JSON differs from compact tree")
	}

	subtree, err := window.DumpTreeEx(TreeDumpOptions{Node: panelA.Handle()})
	if err != nil {
		t.Fatalf("DumpTreeEx subtree: %v", err)
	}
	requireValidJSON(t, "subtree", subtree)
	if !strings.Contains(subtree, fmt.Sprintf(`"root":%d`, panelA.Handle())) {
		t.Fatalf("subtree root mismatch: %s", subtree)
	}
	if !containsAll(subtree, "panel.a", "panel.a.title", "panel.a.inner", "panel.a.inner.label") ||
		strings.Contains(subtree, "panel.b") {
		t.Fatalf("unexpected subtree nodes: %s", subtree)
	}

	exact, err := window.DumpTreeEx(TreeDumpOptions{DebugName: "panel.a.inner"})
	if err != nil {
		t.Fatalf("DumpTreeEx exact filter: %v", err)
	}
	requireValidJSON(t, "exact filter", exact)
	if !containsAll(exact, `"debug_name":"panel.a.inner"`, `"debug_name":"panel.a.inner.label"`) ||
		strings.Contains(exact, "panel.a.title") || strings.Contains(exact, "panel.b") ||
		strings.Contains(exact, `"debug_name":"root"`) {
		t.Fatalf("unexpected exact debug-name filter: %s", exact)
	}

	prefix, err := window.DumpTreeEx(TreeDumpOptions{DebugNamePrefix: "panel.a"})
	if err != nil {
		t.Fatalf("DumpTreeEx prefix filter: %v", err)
	}
	requireValidJSON(t, "prefix filter", prefix)
	if !containsAll(prefix, "panel.a", "panel.a.title", "panel.a.inner.label") ||
		strings.Contains(prefix, "panel.b") {
		t.Fatalf("unexpected debug-name prefix filter: %s", prefix)
	}

	scopedFilter, err := window.DumpTreeEx(TreeDumpOptions{
		Node:            panelA.Handle(),
		DebugNamePrefix: "panel.a.inner",
	})
	if err != nil {
		t.Fatalf("DumpTreeEx scoped filter: %v", err)
	}
	requireValidJSON(t, "scoped filter", scopedFilter)
	if !containsAll(scopedFilter, "panel.a.inner", "panel.a.inner.label") ||
		strings.Contains(scopedFilter, "panel.a.title") || strings.Contains(scopedFilter, "panel.b") {
		t.Fatalf("unexpected scoped filter: %s", scopedFilter)
	}

	emptyFilter, err := window.DumpTreeEx(TreeDumpOptions{DebugName: "", DebugNamePrefix: ""})
	if err != nil {
		t.Fatalf("DumpTreeEx empty filter: %v", err)
	}
	if emptyFilter != compact {
		t.Fatal("empty debug-name filters changed the dump")
	}

	noMatch, err := window.DumpTreeEx(TreeDumpOptions{DebugName: "does.not.exist"})
	if err != nil {
		t.Fatalf("DumpTreeEx no match: %v", err)
	}
	requireValidJSON(t, "no match", noMatch)
	if !strings.Contains(noMatch, `"nodes":[]`) {
		t.Fatalf("no-match dump did not emit an empty node list: %s", noMatch)
	}

	textOnly, err := window.DumpTreeEx(TreeDumpOptions{KindMask: 1 << NodeKindText})
	if err != nil {
		t.Fatalf("DumpTreeEx kind filter: %v", err)
	}
	requireValidJSON(t, "kind filter", textOnly)
	if !containsAll(textOnly, `"kind":"text"`, "panel.a.title", "panel.b.title") ||
		strings.Contains(textOnly, `"kind":"box"`) {
		t.Fatalf("unexpected kind-mask dump: %s", textOnly)
	}
	boxMask, err := window.DumpTreeEx(TreeDumpOptions{KindMask: 1 << NodeKindBox})
	if err != nil {
		t.Fatalf("DumpTreeEx box kind filter: %v", err)
	}
	if !containsAll(boxMask, `"kind":"box"`, `"kind":"text"`) {
		t.Fatalf("box kind mask did not emit matched subtrees: %s", boxMask)
	}

	summary, err := window.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpSummary})
	if err != nil {
		t.Fatalf("DumpTreeEx summary: %v", err)
	}
	requireValidJSON(t, "summary", summary)
	if !containsAll(summary, `"mode":"summary"`, `"path":"`, `"layout":`, `"style":{"display":`) ||
		strings.Contains(summary, `"paint":`) || strings.Contains(summary, `"text_style":`) ||
		strings.Contains(summary, "\n") {
		t.Fatalf("unexpected summary dump: %s", summary)
	}
	summaryPretty, err := window.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpSummary | TreeDumpPretty, Indent: 3})
	if err != nil {
		t.Fatalf("DumpTreeEx pretty summary: %v", err)
	}
	requireValidJSON(t, "pretty summary", summaryPretty)
	if !strings.Contains(summaryPretty, "\n") || compactJSON(t, summaryPretty) != summary {
		t.Fatal("pretty summary JSON differs from compact summary")
	}
	summaryFiltered, err := window.DumpTreeEx(TreeDumpOptions{
		Flags:           TreeDumpSummary | TreeDumpPretty,
		DebugNamePrefix: "panel.a",
	})
	if err != nil {
		t.Fatalf("DumpTreeEx filtered summary: %v", err)
	}
	requireValidJSON(t, "filtered summary", summaryFiltered)
	if !containsAll(summaryFiltered, `"mode": "summary"`, "panel.a.inner.label") ||
		strings.Contains(summaryFiltered, "panel.b") {
		t.Fatalf("unexpected filtered summary: %s", summaryFiltered)
	}

	badOptions := []struct {
		name string
		opts TreeDumpOptions
	}{
		{"unknown flags", TreeDumpOptions{Flags: 1 << 20}},
		{"unknown kind mask", TreeDumpOptions{KindMask: 1 << 5}},
		{"unknown high kind mask", TreeDumpOptions{KindMask: 1 << 20}},
		{"indent too large", TreeDumpOptions{Indent: 17}},
		{"NUL debug name", TreeDumpOptions{DebugName: "bad\x00name"}},
		{"NUL debug prefix", TreeDumpOptions{DebugNamePrefix: "bad\x00prefix"}},
	}
	for _, tc := range badOptions {
		requireErrorStatusOp(t, func() error {
			_, err := window.DumpTreeEx(tc.opts)
			return err
		}(), StatusInvalidArgument, "Window.DumpTreeEx")
		requireErrorStatusOp(t, func() error {
			_, err := app.DumpTreeEx(tc.opts)
			return err
		}(), StatusInvalidArgument, "App.DumpTreeEx")
	}
	requireErrorStatusOp(t, func() error {
		_, err := window.DumpTreeEx(TreeDumpOptions{Node: 0xdeadbeef})
		return err
	}(), StatusInvalidHandle, "Window.DumpTreeEx")
	requireErrorStatusOp(t, func() error {
		_, err := app.DumpTreeEx(TreeDumpOptions{Node: 0xdeadbeef})
		return err
	}(), StatusInvalidHandle, "App.DumpTreeEx")

	results := make(chan error, 2)
	go func() {
		_, err := window.DumpTreeEx(TreeDumpOptions{})
		results <- err
	}()
	requireErrorStatusOp(t, <-results, StatusWrongThread, "Window.DumpTreeEx")
	go func() {
		_, err := app.DumpTreeEx(TreeDumpOptions{})
		results <- err
	}()
	requireErrorStatusOp(t, <-results, StatusWrongThread, "App.DumpTreeEx")

	var nilWindow *Window
	requireErrorStatusOp(t, func() error {
		_, err := nilWindow.DumpTreeEx(TreeDumpOptions{})
		return err
	}(), StatusInvalidHandle, "Window.DumpTreeEx")
	var nilApp *App
	requireErrorStatusOp(t, func() error {
		_, err := nilApp.DumpTreeEx(TreeDumpOptions{})
		return err
	}(), StatusInvalidHandle, "App.DumpTreeEx")

	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	requireErrorStatusOp(t, func() error {
		_, err := window.DumpTreeEx(TreeDumpOptions{})
		return err
	}(), StatusInvalidHandle, "Window.DumpTreeEx")
	if _, err := app.DumpTreeEx(TreeDumpOptions{Flags: TreeDumpPretty}); err != nil {
		t.Fatalf("App.DumpTreeEx after window close: %v", err)
	}
	app.Close()
	requireErrorStatusOp(t, func() error {
		_, err := app.DumpTreeEx(TreeDumpOptions{})
		return err
	}(), StatusInvalidHandle, "App.DumpTreeEx")
}
