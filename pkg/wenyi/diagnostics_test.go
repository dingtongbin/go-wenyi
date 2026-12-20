// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"errors"
	"math"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
	"unsafe"
)

func requireValidJSON(t *testing.T, name, doc string) {
	t.Helper()
	if !json.Valid([]byte(doc)) {
		t.Fatalf("%s is not valid JSON: %q", name, doc)
	}
}

func TestDiagnosticsMetadataDumpsAndFlags(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	text := NewText(root, "diagnostic text", NewStyle().Width(180).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	button := NewButton(root, "Save", NewStyle().Width(100).Height(32), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := button.SetDebugName("main.save"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := button.SetA11y(A11yRoleButton, "Save", "Save the document"); err != nil {
		t.Fatalf("SetA11y: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	version, err := DiagnosticsSchemaVersion()
	if err != nil {
		t.Fatalf("DiagnosticsSchemaVersion: %v", err)
	}
	if version != 1 || DiagSchemaVersion != 1 {
		t.Fatalf("schema version = %d, const = %d, want 1", version, DiagSchemaVersion)
	}
	info, err := DiagnosticsInfoJSON()
	if err != nil {
		t.Fatalf("DiagnosticsInfoJSON: %v", err)
	}
	requireValidJSON(t, "diagnostics info", info)
	if !strings.Contains(info, `"schema":"wenyi.diagnostics.info"`) || !strings.Contains(info, `"name":"scene"`) {
		t.Fatalf("diagnostics info missing schema/categories: %s", info)
	}

	for name, dump := range map[string]func() (string, error){
		"App.DumpDisplayListJSON":    app.DumpDisplayListJSON,
		"Window.DumpDisplayListJSON": window.DumpDisplayListJSON,
	} {
		doc, err := dump()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireValidJSON(t, name, doc)
		if !strings.Contains(doc, `"commands"`) {
			t.Fatalf("%s missing commands: %s", name, doc)
		}
	}
	for name, dump := range map[string]func() (string, error){
		"App.DumpA11yJSON":    app.DumpA11yJSON,
		"Window.DumpA11yJSON": window.DumpA11yJSON,
	} {
		doc, err := dump()
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireValidJSON(t, name, doc)
		if !strings.Contains(doc, "Save") {
			t.Fatalf("%s missing a11y name: %s", name, doc)
		}
	}
	fontProvider, err := app.DumpFontProviderJSON()
	if err != nil {
		t.Fatalf("DumpFontProviderJSON: %v", err)
	}
	requireValidJSON(t, "font provider", fontProvider)

	events, err := window.DumpEventsJSON()
	if err != nil {
		t.Fatalf("DumpEventsJSON: %v", err)
	}
	requireValidJSON(t, "events", events)
	if !strings.Contains(events, `"events":[]`) {
		t.Fatalf("expected empty event trace: %s", events)
	}
	if err := window.InjectPointer(PointerDown, 10, 10, 1); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	if err := window.InjectPointer(PointerUp, 10, 10, 1); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
	events, err = window.DumpEventsJSON()
	if err != nil {
		t.Fatalf("DumpEventsJSON after inject: %v", err)
	}
	if !strings.Contains(events, `"type":0`) || !strings.Contains(events, `"type":1`) {
		t.Fatalf("event trace missing injected events: %s", events)
	}
	appEvents, err := app.DumpEventsJSON()
	if err != nil {
		t.Fatalf("App.DumpEventsJSON: %v", err)
	}
	if appEvents != events {
		t.Fatalf("headless app/window event traces differ")
	}
	if err := window.ClearEvents(); err != nil {
		t.Fatalf("ClearEvents: %v", err)
	}
	cleared, err := app.DumpEventsJSON()
	if err != nil {
		t.Fatalf("DumpEventsJSON after clear: %v", err)
	}
	if !strings.Contains(cleared, `"events":[]`) {
		t.Fatalf("events not cleared: %s", cleared)
	}
	if err := app.ClearEvents(); err != nil {
		t.Fatalf("App.ClearEvents: %v", err)
	}

	if flags, err := app.DebugFlags(); err != nil || flags != 0 {
		t.Fatalf("initial DebugFlags = %d, err=%v", flags, err)
	}
	if err := window.SetDebugFlags(DebugLayout | DebugPaint); err != nil {
		t.Fatalf("SetDebugFlags: %v", err)
	}
	if flags, err := app.DebugFlags(); err != nil || flags != DebugLayout|DebugPaint {
		t.Fatalf("DebugFlags = %d, err=%v", flags, err)
	}
	if flags, err := window.DebugFlags(); err != nil || flags != DebugLayout|DebugPaint {
		t.Fatalf("Window.DebugFlags = %d, err=%v", flags, err)
	}
	if err := app.SetDebugFlags(DebugOverdraw); err != nil {
		t.Fatalf("App.SetDebugFlags: %v", err)
	}
	if flags, err := window.DebugFlags(); err != nil || flags != DebugOverdraw {
		t.Fatalf("DebugFlags after app set = %d, err=%v", flags, err)
	}
	if err := window.SetDebugFlags(0); err != nil {
		t.Fatalf("reset debug flags: %v", err)
	}
}

func TestDiagnosticsSnapshotsHitTestAndAutomation(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	button := NewButton(root, "Save", NewStyle().Width(120).Height(36), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := button.SetDebugName("main.save"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := button.SetA11y(A11yRoleButton, "Save", ""); err != nil {
		t.Fatalf("SetA11y: %v", err)
	}
	text := NewText(root, "greeting", NewStyle().Width(160).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}
	if err := text.SetDebugName("greeting.text"); err != nil {
		t.Fatalf("text SetDebugName: %v", err)
	}
	if err := text.SetA11y(A11yRoleLabel, "Greeting", ""); err != nil {
		t.Fatalf("text SetA11y: %v", err)
	}
	activations := 0
	sub, err := button.OnActivate(func(Event) { activations++ })
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	defer sub.Close()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	coreCategories := []DiagCoreCategory{
		DiagCoreScene, DiagCoreStyle, DiagCoreLayout, DiagCoreDisplay, DiagCoreFocus,
		DiagCoreHover, DiagCoreScroll, DiagCoreHitTest, DiagCoreInput, DiagCoreA11y,
		DiagCoreWindow, DiagCoreDPI, DiagCorePresent, DiagCorePerformance, DiagCoreMemory,
		DiagCoreThreads, DiagCoreErrors, DiagCoreAutomation,
	}
	for _, category := range coreCategories {
		doc, err := app.SnapshotJSON(category, 0)
		if err != nil {
			t.Fatalf("App.SnapshotJSON(%d): %v", category, err)
		}
		requireValidJSON(t, "core snapshot", doc)
		if !strings.Contains(doc, `"schema":"wenyi.core.snapshot"`) || !strings.Contains(doc, `"kind":"core"`) {
			t.Fatalf("core snapshot %d missing schema/kind: %s", category, doc)
		}
		windowDoc, err := window.SnapshotJSON(category, 0)
		if err != nil {
			t.Fatalf("Window.SnapshotJSON(%d): %v", category, err)
		}
		if windowDoc != doc {
			t.Fatalf("headless app/window snapshot %d differs", category)
		}
	}
	scene, err := window.SnapshotJSON(DiagCoreScene, 0)
	if err != nil {
		t.Fatalf("scene snapshot: %v", err)
	}
	if !strings.Contains(scene, `"debug_name":"main.save"`) || !strings.Contains(scene, `"debug_name":"greeting.text"`) {
		t.Fatalf("scene snapshot missing debug names: %s", scene)
	}
	if strict, err := window.SnapshotJSON(DiagCoreScene, DiagSnapshotStrictRedaction); err != nil {
		t.Fatalf("strict snapshot: %v", err)
	} else if !strings.Contains(strict, `"mode":"strict"`) || !strings.Contains(strict, "main.save") {
		t.Fatalf("strict snapshot missing strict redaction/identities: %s", strict)
	}
	if _, err := window.SnapshotJSON(DiagCoreCategory(999), 0); err == nil {
		t.Fatal("expected invalid category error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := window.SnapshotJSON(DiagCoreScene, 0x80); err == nil {
		t.Fatal("expected invalid flags error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	rect, err := button.Layout()
	if err != nil {
		t.Fatalf("Layout: %v", err)
	}
	cx, cy := rect.X+rect.W/2, rect.Y+rect.H/2
	hit, err := window.HitTestJSON(cx, cy)
	if err != nil {
		t.Fatalf("HitTestJSON: %v", err)
	}
	requireValidJSON(t, "hit test", hit)
	if !strings.Contains(hit, `"category":"hit_test"`) ||
		!strings.Contains(hit, `"path":[`) ||
		!strings.Contains(hit, `"hit":`) {
		t.Fatalf("hit test document missing fields: %s", hit)
	}
	if !strings.Contains(hit, `"text":"Save"`) {
		t.Fatalf("hit test did not land on the Save button text: %s", hit)
	}
	sceneAfterHit, err := window.SnapshotJSON(DiagCoreScene, 0)
	if err != nil {
		t.Fatalf("scene snapshot after hit test: %v", err)
	}
	if sceneAfterHit != scene {
		t.Fatal("hit test mutated the scene snapshot")
	}
	if _, err := window.HitTestJSON(float32(math.NaN()), 1); err == nil {
		t.Fatal("expected non-finite hit-test error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	query, err := window.AutomationQueryJSON(AutomationQuery{AutomationID: "main.save"})
	if err != nil {
		t.Fatalf("AutomationQueryJSON: %v", err)
	}
	requireValidJSON(t, "automation query", query)
	if !strings.Contains(query, `"schema":"wenyi.automation.query"`) ||
		!strings.Contains(query, `"automation_id":"main.save"`) ||
		!strings.Contains(query, `"count":1`) {
		t.Fatalf("automation query missing match: %s", query)
	}
	byRole, err := app.AutomationQueryJSON(AutomationQuery{Role: "button"})
	if err != nil {
		t.Fatalf("AutomationQueryJSON role: %v", err)
	}
	if !strings.Contains(byRole, "main.save") || strings.Contains(byRole, "greeting.text") {
		t.Fatalf("automation role query mismatch: %s", byRole)
	}
	byName, err := window.AutomationQueryJSON(AutomationQuery{Name: "Save"})
	if err != nil {
		t.Fatalf("AutomationQueryJSON name: %v", err)
	}
	if !strings.Contains(byName, "main.save") {
		t.Fatalf("automation name query mismatch: %s", byName)
	}

	result, err := window.AutomationInvokeJSON("main.save", ActionActivate, nil)
	if err != nil {
		t.Fatalf("AutomationInvokeJSON: %v", err)
	}
	requireValidJSON(t, "automation invoke", result)
	if !strings.Contains(result, `"schema":"wenyi.automation.result"`) ||
		!strings.Contains(result, `"name":"ok"`) {
		t.Fatalf("automation invoke result mismatch: %s", result)
	}
	if activations != 1 {
		t.Fatalf("activations = %d, want 1", activations)
	}
	updated := StringValue("updated")
	result, err = window.AutomationInvokeJSON("greeting.text", ActionSetValue, &updated)
	if err != nil {
		t.Fatalf("AutomationInvokeJSON set value: %v", err)
	}
	requireValidJSON(t, "automation invoke set value", result)
	if got := text.Text(); got != "updated" {
		t.Fatalf("text after automation set value = %q", got)
	}
	if _, err := window.AutomationInvokeJSON("missing", ActionActivate, nil); err == nil {
		t.Fatal("expected missing automation error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := window.AutomationInvokeJSON("", ActionActivate, nil); err == nil {
		t.Fatal("expected empty automation id error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	runtime := app.Runtime()
	runtimeCategories := []DiagRuntimeCategory{
		DiagRuntimeStores, DiagRuntimeSelectors, DiagRuntimeBindings, DiagRuntimeComponents,
		DiagRuntimePages, DiagRuntimeRouter, DiagRuntimeWindows, DiagRuntimeMessages, DiagRuntimeTasks,
	}
	for _, category := range runtimeCategories {
		doc, err := runtime.SnapshotJSON(category, 0)
		if err != nil {
			t.Fatalf("Runtime.SnapshotJSON(%d): %v", category, err)
		}
		requireValidJSON(t, "runtime snapshot", doc)
		if !strings.Contains(doc, `"schema":"wenyi.runtime.snapshot"`) || !strings.Contains(doc, `"kind":"runtime"`) {
			t.Fatalf("runtime snapshot %d missing schema/kind: %s", category, doc)
		}
	}
	if _, err := runtime.SnapshotJSON(DiagRuntimeStores, 0x80); err == nil {
		t.Fatal("expected invalid runtime snapshot flags error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	for name, call := range map[string]func(string) (string, error){
		"App.DebugCommandJSON":     app.DebugCommandJSON,
		"Window.DebugCommandJSON":  window.DebugCommandJSON,
		"Runtime.DebugCommandJSON": runtime.DebugCommandJSON,
	} {
		doc, err := call(`{"command":"debug.state"}`)
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		requireValidJSON(t, name, doc)
		if !strings.Contains(doc, `"schema":"wenyi.debug.response"`) {
			t.Fatalf("%s missing response schema: %s", name, doc)
		}
	}
}

func TestDiagnosticsReplayWaitDiffRedactionAndBundles(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	input := NewInput(root, "Name", "", NewStyle().Width(180).Height(32), TextStyle{})
	if input.Err() != nil {
		t.Fatalf("NewInput: %v", input.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	script := `{"record":"meta","schema_version":1}
{"record":"frame","dt":0.016}
{"type":0,"x":10,"y":10,"button":1}
{"type":1,"x":10,"y":10,"button":1}
{"type":8,"text":"replay"}
{"record":"frame","dt":0.016}
`
	replay, err := window.ReplayJSONL(script)
	if err != nil {
		t.Fatalf("ReplayJSONL: %v", err)
	}
	requireValidJSON(t, "replay", replay)
	if !strings.Contains(replay, `"schema":"wenyi.replay.result"`) ||
		!strings.Contains(replay, `"ok":true`) ||
		!strings.Contains(replay, `"frames":2`) {
		t.Fatalf("unexpected replay result: %s", replay)
	}
	appReplay, err := app.ReplayJSONL(script)
	if err != nil {
		t.Fatalf("App.ReplayJSONL: %v", err)
	}
	if !strings.Contains(appReplay, `"ok":true`) {
		t.Fatalf("unexpected app replay result: %s", appReplay)
	}

	legacy := `{"type":0,"x":10,"y":10,"button":1}
{"type":8,"text":"file-replay"}
`
	path := filepath.Join(t.TempDir(), "events.jsonl")
	if err := os.WriteFile(path, []byte(legacy), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := window.ClearEvents(); err != nil {
		t.Fatalf("ClearEvents: %v", err)
	}
	if err := window.ReplayEvents(path); err != nil {
		t.Fatalf("ReplayEvents: %v", err)
	}
	events, err := window.DumpEventsJSON()
	if err != nil {
		t.Fatalf("DumpEventsJSON: %v", err)
	}
	if !strings.Contains(events, "file-replay") {
		t.Fatalf("replayed file text missing from events: %s", events)
	}
	if err := app.ReplayEvents(filepath.Join(t.TempDir(), "missing.jsonl")); err == nil {
		t.Fatal("expected missing replay file error")
	} else {
		requireStatus(t, err, StatusIO)
	}

	if err := app.WaitFor(DiagWaitSettled, time.Second); err != nil {
		t.Fatalf("App.WaitFor settled: %v", err)
	}
	if err := window.WaitFor(DiagWaitPaint, time.Second); err != nil {
		t.Fatalf("Window.WaitFor paint: %v", err)
	}
	if err := app.WaitFor(DiagWaitMessages, time.Second); err == nil {
		t.Fatal("expected runtime-only context wait error")
	} else {
		requireStatus(t, err, StatusUnsupported)
	}
	if err := app.WaitFor(DiagWaitSettled, -time.Millisecond); err == nil {
		t.Fatal("expected negative timeout error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	rt := app.Runtime()
	if err := rt.WaitFor(DiagWaitSettled, time.Second); err != nil {
		t.Fatalf("Runtime.WaitFor settled: %v", err)
	}
	if err := rt.WaitFor(DiagWaitPredicate, 0); err == nil {
		t.Fatal("expected missing predicate error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	calls := 0
	if err := rt.WaitForPredicate(DiagWaitPredicate, func() bool {
		calls++
		return calls >= 2
	}, time.Second); err != nil {
		t.Fatalf("WaitForPredicate: %v", err)
	}
	if calls < 2 {
		t.Fatalf("predicate calls = %d, want >= 2", calls)
	}
	if err := rt.WaitForPredicate(DiagWaitPredicate, nil, time.Second); err == nil {
		t.Fatal("expected nil predicate error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := rt.WaitForPredicate(DiagWaitPredicate, func() bool { return false }, time.Millisecond); err == nil {
		t.Fatal("expected predicate timeout")
	} else {
		requireStatus(t, err, StatusTimeout)
	}
	if err := rt.WaitForPredicate(DiagWaitPredicate, func() bool { panic("predicate panic") }, time.Millisecond); err == nil {
		t.Fatal("expected panic predicate timeout")
	} else {
		requireStatus(t, err, StatusTimeout)
	}

	if mode, err := app.RedactionMode(); err != nil || mode != DiagRedactionDefault {
		t.Fatalf("initial redaction mode = %d, err=%v", mode, err)
	}
	if err := app.SetRedactionMode(DiagRedactionStrict); err != nil {
		t.Fatalf("SetRedactionMode strict: %v", err)
	}
	if mode, err := window.RedactionMode(); err != nil || mode != DiagRedactionStrict {
		t.Fatalf("redaction mode after set = %d, err=%v", mode, err)
	}
	strictScene, err := window.SnapshotJSON(DiagCoreScene, 0)
	if err != nil {
		t.Fatalf("strict scene snapshot: %v", err)
	}
	if !strings.Contains(strictScene, `"mode":"strict"`) {
		t.Fatalf("strict live redaction not reflected: %s", strictScene)
	}
	if err := window.SetRedactionMode(DiagRedactionDefault); err != nil {
		t.Fatalf("reset redaction mode: %v", err)
	}
	if err := app.SetRedactionMode(DiagRedactionMode(7)); err == nil {
		t.Fatal("expected invalid redaction mode error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := app.SetRedactionMode(DiagRedactionDefault); err != nil {
		t.Fatalf("restore redaction mode: %v", err)
	}

	slice, err := rt.Store().CreateSlice(SliceDesc{
		ID:     0x101,
		Scope:  StoreScopeApp,
		Name:   "diag.secret",
		Fields: []FieldSpec{{Key: 1, Kind: KindString, Name: "token"}},
	})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	if err := rt.Store().Set(slice, 1, StringValue("top-secret-token")); err != nil {
		t.Fatalf("Store.Set: %v", err)
	}
	if err := rt.SetValueSensitivity(DiagSensitivityTarget(99), uint64(slice), 1, true); err == nil {
		t.Fatal("expected invalid sensitivity target error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := rt.SetValueSensitivity(DiagSensitiveStoreField, uint64(slice), 1, true); err != nil {
		t.Fatalf("SetValueSensitivity: %v", err)
	}
	stores, err := rt.SnapshotJSON(DiagRuntimeStores, 0)
	if err != nil {
		t.Fatalf("stores snapshot: %v", err)
	}
	if strings.Contains(stores, "top-secret-token") || !strings.Contains(stores, `"sensitivity":"secret"`) {
		t.Fatalf("secret store field not redacted/annotated: %s", stores)
	}

	errorContext, err := app.ErrorContextJSON()
	if err != nil {
		t.Fatalf("ErrorContextJSON: %v", err)
	}
	requireValidJSON(t, "error context", errorContext)
	if !strings.Contains(errorContext, `"schema":"wenyi.error.context"`) {
		t.Fatalf("error context missing schema: %s", errorContext)
	}

	before := `{"a":1,"b":{"c":2}}`
	after := `{"a":2,"b":{"c":3}}`
	diff, err := DiagnosticsDiffJSON(before, after, []string{"/b/**"})
	if err != nil {
		t.Fatalf("DiagnosticsDiffJSON: %v", err)
	}
	requireValidJSON(t, "diff", diff)
	if !strings.Contains(diff, `"equal":false`) || !strings.Contains(diff, `"/a"`) || strings.Contains(diff, `"/b"`) {
		t.Fatalf("unexpected diff document: %s", diff)
	}
	same, err := DiagnosticsDiffJSON(before, before, nil)
	if err != nil {
		t.Fatalf("DiagnosticsDiffJSON equal: %v", err)
	}
	if !strings.Contains(same, `"equal":true`) {
		t.Fatalf("equal diff mismatch: %s", same)
	}
	if _, err := DiagnosticsDiffJSON("{", "{}", nil); err == nil {
		t.Fatal("expected invalid diff JSON error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	tooMany := make([]string, 65)
	for i := range tooMany {
		tooMany[i] = "/a"
	}
	if _, err := DiagnosticsDiffJSON(before, after, tooMany); err == nil {
		t.Fatal("expected ignore path limit error")
	} else {
		requireStatus(t, err, StatusLimit)
	}

	stack, err := DiagnosticsStackJSON(8)
	if err != nil {
		t.Fatalf("DiagnosticsStackJSON: %v", err)
	}
	requireValidJSON(t, "stack", stack)
	if !strings.Contains(stack, `"schema":"wenyi.stack"`) || strings.Contains(stack, `"pointer"`) {
		t.Fatalf("unexpected stack document: %s", stack)
	}

	dir := t.TempDir()
	manifest, err := app.WriteDiagnosticsBundle(dir, DiagBundleNoCapture)
	if err != nil {
		t.Fatalf("WriteDiagnosticsBundle: %v", err)
	}
	requireValidJSON(t, "bundle manifest", manifest)
	if !strings.Contains(manifest, `"schema":"wenyi.bundle"`) {
		t.Fatalf("bundle manifest missing schema: %s", manifest)
	}
	if info, err := os.Stat(filepath.Join(dir, "bundle.json")); err != nil || info.IsDir() {
		t.Fatalf("bundle.json missing: %v", err)
	}
	if _, err := app.WriteDiagnosticsBundle(dir, 1<<10); err == nil {
		t.Fatal("expected invalid bundle flags error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}

	firstBMP := filepath.Join(t.TempDir(), "first.bmp")
	secondBMP := filepath.Join(t.TempDir(), "second.bmp")
	if err := window.CaptureBMP(firstBMP); err != nil {
		t.Fatalf("CaptureBMP first: %v", err)
	}
	if err := window.CaptureBMP(secondBMP); err != nil {
		t.Fatalf("CaptureBMP second: %v", err)
	}
	bmpDiff, err := DiagnosticsBMPDiffJSON(firstBMP, secondBMP, 0)
	if err != nil {
		t.Fatalf("DiagnosticsBMPDiffJSON: %v", err)
	}
	requireValidJSON(t, "bmp diff", bmpDiff)
	if !strings.Contains(bmpDiff, `"source":"bmp"`) || !strings.Contains(bmpDiff, `"equal":true`) {
		t.Fatalf("unexpected BMP diff: %s", bmpDiff)
	}
	if _, err := DiagnosticsBMPDiffJSON(firstBMP, secondBMP, 256); err == nil {
		t.Fatal("expected BMP tolerance error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := DiagnosticsBMPDiffJSON(firstBMP, filepath.Join(t.TempDir(), "missing.bmp"), 0); err == nil {
		t.Fatal("expected missing BMP error")
	} else {
		requireStatus(t, err, StatusIO)
	}

	var anchor int
	crash, err := DiagnosticsCrashContextJSON(CrashInfo{
		Code:      int32(-1073741819), // 0xC0000005 access violation
		ThreadID:  1,
		Address:   uint64(uintptr(unsafe.Pointer(&anchor))),
		MaxFrames: 8,
	})
	if err != nil {
		t.Fatalf("DiagnosticsCrashContextJSON: %v", err)
	}
	requireValidJSON(t, "crash context", crash)
	if !strings.Contains(crash, `"schema":"wenyi.crash"`) || !strings.Contains(crash, `"name":"access_violation"`) {
		t.Fatalf("unexpected crash context: %s", crash)
	}
	if err := DiagnosticsInstallCrashHandler("", 0); err == nil {
		t.Fatal("expected empty crash directory error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := DiagnosticsInstallCrashHandler(t.TempDir(), 1); err == nil {
		t.Fatal("expected reserved crash flag error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	err = DiagnosticsInstallCrashHandler(t.TempDir(), 0)
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("DiagnosticsInstallCrashHandler: %v", err)
		}
		if err := DiagnosticsUninstallCrashHandler(); err != nil {
			t.Fatalf("DiagnosticsUninstallCrashHandler: %v", err)
		}
	} else {
		requireStatus(t, err, StatusUnsupported)
		requireStatus(t, DiagnosticsUninstallCrashHandler(), StatusUnsupported)
	}
}

func TestDiagnosticsLifetimeAndOwnerThread(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)

	// Wrong-owner-thread calls must fail before touching native state.
	wrongThread := make(chan error, 1)
	go func() {
		_, err := window.SnapshotJSON(DiagCoreScene, 0)
		wrongThread <- err
	}()
	if err := <-wrongThread; err == nil {
		t.Fatal("expected wrong-thread snapshot error")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusWrongThread {
			t.Fatalf("wrong-thread snapshot error = %v, want StatusWrongThread", err)
		}
	}
	wrongThread = make(chan error, 1)
	go func() {
		_, err := app.DumpEventsJSON()
		wrongThread <- err
	}()
	if err := <-wrongThread; err == nil {
		t.Fatal("expected wrong-thread app dump error")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusWrongThread {
			t.Fatalf("wrong-thread app error = %v, want StatusWrongThread", err)
		}
	}

	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if _, err := window.DumpDisplayListJSON(); err == nil {
		t.Fatal("expected closed window dump error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := window.SnapshotJSON(DiagCoreScene, 0); err == nil {
		t.Fatal("expected closed window snapshot error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := window.ClearEvents(); err == nil {
		t.Fatal("expected closed window clear error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := window.DebugFlags(); err == nil {
		t.Fatal("expected closed window debug flags error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := window.AutomationQueryJSON(AutomationQuery{}); err == nil {
		t.Fatal("expected closed window automation query error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if err := window.WaitFor(DiagWaitSettled, 0); err == nil {
		t.Fatal("expected closed window wait error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	app.Close()
	if _, err := app.DumpDisplayListJSON(); err == nil {
		t.Fatal("expected closed app dump error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := app.SnapshotJSON(DiagCoreScene, 0); err == nil {
		t.Fatal("expected closed app snapshot error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := app.DebugCommandJSON(`{"command":"debug.state"}`); err == nil {
		t.Fatal("expected closed app debug command error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := app.ErrorContextJSON(); err == nil {
		t.Fatal("expected closed app error-context error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := app.WriteDiagnosticsBundle(t.TempDir(), 0); err == nil {
		t.Fatal("expected closed app bundle error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	if _, err := app.Runtime().SnapshotJSON(DiagRuntimeStores, 0); err == nil {
		t.Fatal("expected closed runtime snapshot error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}
