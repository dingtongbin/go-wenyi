// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestValidationAndTransactionalUpdates(t *testing.T) {
	app := newTestApp(t)
	errOutOfRange := errors.New("width out of range")
	schema, err := NewSchema(
		IntField("ui.width", 800).WithValidate(func(v wenyi.Value) error {
			if v.Int64 < 100 || v.Int64 > 2000 {
				return errOutOfRange
			}
			return nil
		}),
		StringField("ui.label", "hi"),
		BoolField("ui.enabled", true),
		ColorField("ui.accent", wenyi.RGB(1, 2, 3)),
		OpaqueField("app.blob", 5, []byte("init")),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := New(app, schema)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = cfg.Close() }()

	var events []Change
	sub, err := cfg.Watch(func(change Change) {
		events = append(events, change)
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	defer func() { _ = sub.Close() }()

	// Single Set validation failure: live state and observers untouched.
	err = cfg.Set("ui.width", wenyi.IntValue(50))
	if err == nil || !errors.Is(err, ErrInvalidValue) || !errors.Is(err, errOutOfRange) {
		t.Fatalf("Set out-of-range error = %v", err)
	}
	if fieldErr := requireFieldError(t, err, "update"); fieldErr.Key != "ui.width" {
		t.Fatalf("FieldError key = %q", fieldErr.Key)
	}
	if got, _ := cfg.Int64("ui.width"); got != 800 {
		t.Fatalf("width after rejected Set = %d", got)
	}
	if len(events) != 0 {
		t.Fatalf("rejected Set dispatched %d events", len(events))
	}
	if err := cfg.Set("ui.label", wenyi.IntValue(3)); err == nil || !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("Set wrong kind error = %v", err)
	}
	if err := cfg.Set("missing", wenyi.IntValue(3)); err == nil || !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("Set unknown key error = %v", err)
	}

	// Successful Set notifies once with old/new copies.
	if err := cfg.Set("ui.width", wenyi.IntValue(1024)); err != nil {
		t.Fatalf("Set width: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("events = %d, want 1", len(events))
	}
	first := events[0]
	widthKey, _ := cfg.StoreKey("ui.width")
	if first.Key != "ui.width" || first.NativeKey != widthKey || first.Old == nil || first.New == nil ||
		first.Old.Int64 != 800 || first.New.Int64 != 1024 {
		t.Fatalf("unexpected change: %+v", first)
	}
	// Setting the same value is a native no-op.
	if err := cfg.Set("ui.width", wenyi.IntValue(1024)); err != nil {
		t.Fatalf("redundant Set: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("redundant Set dispatched events: %d", len(events))
	}

	// Apply validates the whole batch first: one bad value rolls back all.
	err = cfg.Apply(
		Update{Key: "ui.width", Value: wenyi.IntValue(900)},
		Update{Key: "ui.label", Value: wenyi.StringValue("never")},
		Update{Key: "ui.enabled", Value: wenyi.StringValue("not-bool")},
	)
	if err == nil || !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("Apply bad batch error = %v", err)
	}
	if width, _ := cfg.Int64("ui.width"); width != 1024 {
		t.Fatalf("width after bad Apply = %d", width)
	}
	if label, _ := cfg.String("ui.label"); label != "hi" {
		t.Fatalf("label after bad Apply = %q", label)
	}
	if len(events) != 1 {
		t.Fatalf("bad Apply dispatched events: %d", len(events))
	}
	// Duplicate keys are rejected deterministically.
	err = cfg.Apply(
		Update{Key: "ui.width", Value: wenyi.IntValue(900)},
		Update{Key: "ui.width", Value: wenyi.IntValue(901)},
	)
	if err == nil || !errors.Is(err, ErrDuplicateKey) {
		t.Fatalf("Apply duplicate error = %v", err)
	}
	if err := cfg.Apply(); err != nil {
		t.Fatalf("empty Apply: %v", err)
	}

	// Valid batch commits in one transaction with one notification per key.
	if err := cfg.Apply(
		Update{Key: "ui.width", Value: wenyi.IntValue(1100)},
		Update{Key: "ui.label", Value: wenyi.StringValue("two")},
		Update{Key: "ui.enabled", Value: wenyi.BoolValue(false)},
		Update{Key: "ui.accent", Value: wenyi.ColorValue(wenyi.RGBA(4, 5, 6, 7))},
		Update{Key: "app.blob", Value: wenyi.OpaqueValue(5, []byte{9, 8})},
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if len(events) != 6 {
		t.Fatalf("events after batch = %d, want 6", len(events))
	}
	batchKeys := map[string]int{}
	for _, event := range events[1:] {
		batchKeys[event.Key]++
	}
	for _, key := range []string{"ui.width", "ui.label", "ui.enabled", "ui.accent", "app.blob"} {
		if batchKeys[key] != 1 {
			t.Fatalf("batch key %q event count = %d (all=%v)", key, batchKeys[key], batchKeys)
		}
	}
	if accent, _ := cfg.Color("ui.accent"); accent != (wenyi.Color{R: 4, G: 5, B: 6, A: 7}) {
		t.Fatalf("accent = %+v", accent)
	}
	if blob, _ := cfg.Opaque("app.blob"); string(blob) != string([]byte{9, 8}) {
		t.Fatalf("blob = %v", blob)
	}

	// Update: read-your-writes inside, one coalesced notification per key.
	beforeUpdate := len(events)
	err = cfg.Update(func(tx *Tx) error {
		if err := tx.Set("ui.width", wenyi.IntValue(1200)); err != nil {
			return err
		}
		if err := tx.Set("ui.width", wenyi.IntValue(1300)); err != nil {
			return err
		}
		if err := tx.Set("ui.label", wenyi.StringValue("tx")); err != nil {
			return err
		}
		if value, err := tx.Get("ui.width"); err != nil || value.Int64 != 1300 {
			t.Fatalf("tx.Get width = %+v err=%v", value, err)
		}
		return nil
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if len(events) != beforeUpdate+2 {
		t.Fatalf("Update events = %d, want %d", len(events), beforeUpdate+2)
	}
	var widthEvent *Change
	for i := range events[beforeUpdate:] {
		if events[beforeUpdate+i].Key == "ui.width" {
			widthEvent = &events[beforeUpdate+i]
		}
	}
	if widthEvent == nil || widthEvent.Old.Int64 != 1100 || widthEvent.New.Int64 != 1300 {
		t.Fatalf("coalesced width event = %+v", widthEvent)
	}

	// Update rollback on error and panic.
	rollbackErr := errors.New("abort update")
	beforeRollback := len(events)
	err = cfg.Update(func(tx *Tx) error {
		if err := tx.Set("ui.label", wenyi.StringValue("rolled-back")); err != nil {
			return err
		}
		if err := tx.Set("ui.width", wenyi.IntValue(1500)); err != nil {
			return err
		}
		return rollbackErr
	})
	if !errors.Is(err, rollbackErr) {
		t.Fatalf("Update rollback error = %v", err)
	}
	if label, _ := cfg.String("ui.label"); label != "tx" {
		t.Fatalf("label after rollback = %q", label)
	}
	if width, _ := cfg.Int64("ui.width"); width != 1300 {
		t.Fatalf("width after rollback = %d", width)
	}
	if len(events) != beforeRollback {
		t.Fatalf("rollback dispatched %d events", len(events)-beforeRollback)
	}
	err = cfg.Update(func(tx *Tx) error {
		if err := tx.Set("ui.width", wenyi.IntValue(1999)); err != nil {
			return err
		}
		panic("boom")
	})
	if err == nil || !contains(err.Error(), "panicked") {
		t.Fatalf("Update panic error = %v", err)
	}
	if width, _ := cfg.Int64("ui.width"); width != 1300 {
		t.Fatalf("width after panic rollback = %d", width)
	}
	if len(events) != beforeRollback {
		t.Fatalf("panic dispatched %d events", len(events)-beforeRollback)
	}
	if err := cfg.Update(nil); err == nil {
		t.Fatal("Update(nil) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
}

func TestWatchAndReentrancy(t *testing.T) {
	app := newTestApp(t)
	schema, err := NewSchema(
		IntField("ui.width", 800),
		StringField("ui.label", "start"),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := New(app, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cfg.Close() }()

	if _, err := cfg.Watch(nil); err == nil {
		t.Fatal("Watch(nil) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := cfg.WatchKey("ui.width", nil); err == nil {
		t.Fatal("WatchKey(nil) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidArgument)
	}
	if _, err := cfg.WatchKey("missing", func(Change) {}); err == nil || !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("WatchKey unknown error = %v", err)
	}

	var allEvents []Change
	allSub, err := cfg.Watch(func(change Change) {
		stored := change
		if change.Old != nil {
			copy := *change.Old
			stored.Old = &copy
		}
		if change.New != nil {
			copy := *change.New
			stored.New = &copy
		}
		allEvents = append(allEvents, stored)
		if change.New != nil && change.New.Kind == wenyi.KindString {
			change.New.String = "mutated-in-callback"
		}
	})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}
	defer func() { _ = allSub.Close() }()
	if allSub.Handle() == 0 {
		t.Fatal("active subscription has zero handle")
	}

	var labelEvents []Change
	labelSub, err := cfg.WatchKey("ui.label", func(change Change) {
		labelEvents = append(labelEvents, change)
	})
	if err != nil {
		t.Fatalf("WatchKey: %v", err)
	}
	if err := cfg.Set("ui.label", wenyi.StringValue("changed")); err != nil {
		t.Fatal(err)
	}
	if len(allEvents) != 1 || len(labelEvents) != 1 {
		t.Fatalf("events all=%d label=%d, want 1/1", len(allEvents), len(labelEvents))
	}
	if got, _ := cfg.String("ui.label"); got != "changed" {
		t.Fatalf("callback mutation leaked into store: %q", got)
	}
	if err := cfg.Set("ui.width", wenyi.IntValue(900)); err != nil {
		t.Fatal(err)
	}
	if len(allEvents) != 2 || len(labelEvents) != 1 {
		t.Fatalf("events after width all=%d label=%d, want 2/1", len(allEvents), len(labelEvents))
	}
	if err := labelSub.Close(); err != nil {
		t.Fatalf("labelSub.Close: %v", err)
	}
	if err := labelSub.Close(); err != nil {
		t.Fatalf("second labelSub.Close: %v", err)
	}
	if labelSub.Handle() != 0 {
		t.Fatal("closed subscription returned nonzero handle")
	}
	if err := cfg.Set("ui.label", wenyi.StringValue("after-unsubscribe")); err != nil {
		t.Fatal(err)
	}
	if len(allEvents) != 3 || len(labelEvents) != 1 {
		t.Fatalf("events after unsubscribe all=%d label=%d, want 3/1", len(allEvents), len(labelEvents))
	}

	// Store mutation from inside a notification is rejected as reentrant.
	var setErr error
	setSub, err := cfg.WatchKey("ui.label", func(Change) {
		if setErr == nil {
			setErr = cfg.Set("ui.label", wenyi.StringValue("inside"))
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = setSub.Close() }()
	if err := cfg.Set("ui.label", wenyi.StringValue("outside")); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, setErr, wenyi.StatusReentrant)
	if got, _ := cfg.String("ui.label"); got != "outside" {
		t.Fatalf("label after reentrant attempt = %q", got)
	}

	// Closing a subscription from inside its own callback is rejected and the
	// subscription stays live until closed from outside.
	var reentrantSub *Subscription
	var closeErr error
	reentrantCalls := 0
	reentrantSub, err = cfg.WatchKey("ui.width", func(Change) {
		reentrantCalls++
		if closeErr == nil {
			closeErr = reentrantSub.Close()
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := cfg.Set("ui.width", wenyi.IntValue(901)); err != nil {
		t.Fatal(err)
	}
	requireStatus(t, closeErr, wenyi.StatusReentrant)
	if reentrantCalls != 1 {
		t.Fatalf("reentrant callback count = %d", reentrantCalls)
	}
	if err := cfg.Set("ui.width", wenyi.IntValue(902)); err != nil {
		t.Fatal(err)
	}
	if reentrantCalls != 2 {
		t.Fatalf("subscription did not stay active: calls=%d", reentrantCalls)
	}
	if err := reentrantSub.Close(); err != nil {
		t.Fatalf("reentrantSub.Close outside callback: %v", err)
	}
	if err := cfg.Set("ui.width", wenyi.IntValue(903)); err != nil {
		t.Fatal(err)
	}
	if reentrantCalls != 2 {
		t.Fatalf("closed subscription still fired: calls=%d", reentrantCalls)
	}

	// The native store is authoritative: external native removal/addition is
	// observed with nil old/new pointers.
	nativeStore := app.Runtime().Store()
	labelKey, _ := cfg.StoreKey("ui.label")
	if err := nativeStore.Remove(cfg.Slice(), labelKey); err != nil {
		t.Fatalf("native Remove: %v", err)
	}
	if _, err := cfg.String("ui.label"); err == nil {
		t.Fatal("String after native Remove must fail")
	} else {
		requireStatus(t, err, wenyi.StatusNotFound)
	}
	last := allEvents[len(allEvents)-1]
	if last.Key != "ui.label" || last.New != nil || last.Old == nil || last.Old.String != "outside" {
		t.Fatalf("remove change = %+v", last)
	}
	if err := cfg.Set("ui.label", wenyi.StringValue("restored")); err != nil {
		t.Fatalf("Set after native Remove: %v", err)
	}
	last = allEvents[len(allEvents)-1]
	if last.Key != "ui.label" || last.New == nil || last.New.String != "restored" || last.Old != nil {
		t.Fatalf("re-add change = %+v", last)
	}
}

func TestNativeBindings(t *testing.T) {
	app := newTestApp(t)
	window := newTestWindow(t, app)
	schema, err := NewSchema(
		StringField("ui.title", "Hello"),
		BoolField("ui.enabled", true),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := New(app, schema)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = cfg.Close() }()
	label := wenyi.NewText(window.Root(), "placeholder",
		wenyi.NewStyle().Width(180).Height(24),
		wenyi.NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatalf("NewText: %v", label.Err())
	}
	textBinding, err := cfg.Bind(label, wenyi.PropText, "ui.title", 0)
	if err != nil {
		t.Fatalf("Bind text: %v", err)
	}
	if textBinding == 0 {
		t.Fatal("Bind returned zero binding handle")
	}
	if got := label.Text(); got != "Hello" {
		t.Fatalf("initial bound text = %q, want Hello", got)
	}
	if err := cfg.Set("ui.title", wenyi.StringValue("World")); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "World" {
		t.Fatalf("bound text after Set = %q, want World", got)
	}
	enabledBinding, err := cfg.Bind(label, wenyi.PropEnabled, "ui.enabled", 0)
	if err != nil {
		t.Fatalf("Bind enabled: %v", err)
	}
	if !label.Enabled() {
		t.Fatal("initial enabled binding = false, want true")
	}
	if err := cfg.Apply(
		Update{Key: "ui.title", Value: wenyi.StringValue("Batch")},
		Update{Key: "ui.enabled", Value: wenyi.BoolValue(false)},
	); err != nil {
		t.Fatalf("Apply: %v", err)
	}
	if got := label.Text(); got != "Batch" {
		t.Fatalf("bound text after Apply = %q", got)
	}
	if label.Enabled() {
		t.Fatal("bound enabled after Apply = true, want false")
	}
	if err := app.Runtime().Store().Unbind(textBinding); err != nil {
		t.Fatalf("Unbind text: %v", err)
	}
	if err := cfg.Set("ui.title", wenyi.StringValue("AfterUnbind")); err != nil {
		t.Fatal(err)
	}
	if got := label.Text(); got != "Batch" {
		t.Fatalf("unbound text changed to %q", got)
	}
	if err := app.Runtime().Store().Unbind(enabledBinding); err != nil {
		t.Fatalf("Unbind enabled: %v", err)
	}
	if _, err := cfg.Bind(label, wenyi.PropText, "missing", 0); err == nil || !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("Bind unknown key error = %v", err)
	}
	if _, err := cfg.Bind(nil, wenyi.PropText, "ui.title", 0); err == nil {
		t.Fatal("Bind nil target must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func runOffThread(fn func() error) error {
	done := make(chan error, 1)
	go func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				done <- errors.New("off-thread panic")
			}
		}()
		done <- fn()
	}()
	return <-done
}

func TestCloseAppAndOwnerThreadRules(t *testing.T) {
	app := newTestApp(t)
	window := newTestWindow(t, app)
	schema, err := NewSchema(
		IntField("ui.width", 800),
		StringField("ui.label", "start"),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := New(app, schema)
	if err != nil {
		t.Fatal(err)
	}
	label := wenyi.NewText(window.Root(), "placeholder",
		wenyi.NewStyle().Width(160).Height(24), wenyi.NewTextStyle().Size(14))
	if label.Err() != nil {
		t.Fatalf("NewText: %v", label.Err())
	}
	if _, err := cfg.Bind(label, wenyi.PropText, "ui.label", 0); err != nil {
		t.Fatalf("Bind: %v", err)
	}
	watchSub, err := cfg.Watch(func(Change) {})
	if err != nil {
		t.Fatalf("Watch: %v", err)
	}

	// Native owner-thread confinement propagates through every runtime method.
	offThreadCases := []struct {
		name string
		fn   func() error
	}{
		{"Get", func() error { _, err := cfg.Get("ui.width"); return err }},
		{"Bool", func() error { _, err := cfg.Bool("ui.width"); return err }},
		{"Snapshot", func() error { _, err := cfg.Snapshot(); return err }},
		{"Set", func() error { return cfg.Set("ui.width", wenyi.IntValue(900)) }},
		{"Apply", func() error { return cfg.Apply(Update{Key: "ui.width", Value: wenyi.IntValue(900)}) }},
		{"Update", func() error { return cfg.Update(func(*Tx) error { return nil }) }},
		{"Reload", func() error { return cfg.Reload() }},
		{"Watch", func() error { _, err := cfg.Watch(func(Change) {}); return err }},
		{"WatchKey", func() error { _, err := cfg.WatchKey("ui.width", func(Change) {}); return err }},
	}
	for _, tc := range offThreadCases {
		err := runOffThread(tc.fn)
		if err == nil {
			t.Fatalf("off-thread %s unexpectedly succeeded", tc.name)
		}
		requireStatus(t, err, wenyi.StatusWrongThread)
	}
	// Bind goes through the public Element.Valid precheck, which reports a
	// wrapper used off the owner thread as invalid handle; it must fail
	// without touching the binding.
	if err := runOffThread(func() error {
		_, err := cfg.Bind(label, wenyi.PropText, "ui.label", 0)
		return err
	}); err == nil {
		t.Fatal("off-thread Bind unexpectedly succeeded")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	// A failed off-thread Close must not mark the service closed.
	requireStatus(t, runOffThread(func() error { return cfg.Close() }), wenyi.StatusWrongThread)
	if got, err := cfg.Int64("ui.width"); err != nil || got != 800 {
		t.Fatalf("service unusable after failed off-thread Close: %v err=%v", got, err)
	}
	if err := cfg.Set("ui.width", wenyi.IntValue(901)); err != nil {
		t.Fatalf("Set after failed off-thread Close: %v", err)
	}

	// Closing the service invalidates every operation and its subscription.
	if err := cfg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := cfg.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	closedCases := []struct {
		name string
		fn   func() error
	}{
		{"Get", func() error { _, err := cfg.Get("ui.width"); return err }},
		{"Set", func() error { return cfg.Set("ui.width", wenyi.IntValue(902)) }},
		{"Apply", func() error { return cfg.Apply(Update{Key: "ui.width", Value: wenyi.IntValue(902)}) }},
		{"Update", func() error { return cfg.Update(func(*Tx) error { return nil }) }},
		{"Reload", func() error { return cfg.Reload() }},
		{"Snapshot", func() error { _, err := cfg.Snapshot(); return err }},
		{"Watch", func() error { _, err := cfg.Watch(func(Change) {}); return err }},
		{"WatchKey", func() error { _, err := cfg.WatchKey("ui.width", func(Change) {}); return err }},
		{"Bind", func() error { _, err := cfg.Bind(label, wenyi.PropText, "ui.label", 0); return err }},
		{"StoreKey", func() error { _, err := cfg.StoreKey("ui.label"); return err }},
	}
	for _, tc := range closedCases {
		requireStatus(t, tc.fn(), wenyi.StatusInvalidHandle)
	}
	if err := watchSub.Close(); err != nil {
		t.Fatalf("watchSub.Close after service Close: %v", err)
	}
	if watchSub.Handle() != 0 {
		t.Fatal("closed watch subscription returned nonzero handle")
	}

	// App.Close without Config.Close: all live operations fail safely.
	cfg2, err := New(app, schema, WithSliceID(8300))
	if err != nil {
		t.Fatalf("New cfg2: %v", err)
	}
	sub2, err := cfg2.Watch(func(Change) {})
	if err != nil {
		t.Fatalf("Watch cfg2: %v", err)
	}
	app.Close()
	appClosedCases := []struct {
		name string
		fn   func() error
	}{
		{"Get", func() error { _, err := cfg2.Get("ui.width"); return err }},
		{"Set", func() error { return cfg2.Set("ui.width", wenyi.IntValue(903)) }},
		{"Apply", func() error { return cfg2.Apply(Update{Key: "ui.width", Value: wenyi.IntValue(903)}) }},
		{"Update", func() error { return cfg2.Update(func(*Tx) error { return nil }) }},
		{"Reload", func() error { return cfg2.Reload() }},
		{"Snapshot", func() error { _, err := cfg2.Snapshot(); return err }},
		{"Watch", func() error { _, err := cfg2.Watch(func(Change) {}); return err }},
		{"Bind", func() error { _, err := cfg2.Bind(label, wenyi.PropText, "ui.label", 0); return err }},
	}
	for _, tc := range appClosedCases {
		requireStatus(t, tc.fn(), wenyi.StatusInvalidHandle)
	}
	if err := sub2.Close(); err != nil {
		t.Fatalf("subscription Close after App.Close: %v", err)
	}
	if err := cfg2.Close(); err != nil {
		t.Fatalf("Config.Close after App.Close: %v", err)
	}
	if _, err := New(app, schema, WithSliceID(8301)); err == nil {
		t.Fatal("New after App.Close must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}

	// New validates arguments and owner-thread confinement.
	if _, err := New(nil, schema); err == nil {
		t.Fatal("New(nil app) must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := New(app, nil); err == nil || !errors.Is(err, ErrSchema) {
		t.Fatalf("New(nil schema) error = %v", err)
	}
	app3 := newTestApp(t)
	if err := runOffThread(func() error {
		_, err := New(app3, schema)
		return err
	}); err == nil {
		t.Fatal("New from another goroutine must fail")
	} else {
		requireStatus(t, err, wenyi.StatusWrongThread)
	}
	// The failed off-thread New did not consume the default slice ID.
	cfg3, err := New(app3, schema)
	if err != nil {
		t.Fatalf("New after off-thread failure: %v", err)
	}
	_ = cfg3.Close()
}
