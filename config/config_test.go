// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestSchemaValidationAndHelpers(t *testing.T) {
	errTooSmall := errors.New("too small")
	schema, err := NewSchema(
		StringField("app.locale", "en").WithDescription("UI locale").WithEnv("LOCALE"),
		IntField("ui.width", 800).WithValidate(func(v wenyi.Value) error {
			if v.Int64 < 1 {
				return errTooSmall
			}
			return nil
		}),
		FloatField("ui.scale", 1.5),
		BoolField("ui.enabled", true),
		ColorField("ui.accent", wenyi.RGB(1, 2, 3)),
		OpaqueField("app.token", 42, []byte("abc")).WithID(9001),
	)
	if err != nil {
		t.Fatalf("NewSchema: %v", err)
	}
	if schema.Len() != 6 {
		t.Fatalf("Len = %d, want 6", schema.Len())
	}
	wantKeys := []string{"app.locale", "app.token", "ui.accent", "ui.enabled", "ui.scale", "ui.width"}
	if got := schema.Keys(); !reflect.DeepEqual(got, wantKeys) {
		t.Fatalf("Keys = %v, want %v", got, wantKeys)
	}
	token, ok := schema.Field("app.token")
	if !ok || token.ID != 9001 || token.Kind != KindOpaque || token.OpaqueType != 42 {
		t.Fatalf("token field = %+v ok=%v", token, ok)
	}
	locale, ok := schema.Field("app.locale")
	if !ok || locale.ID == 0 || locale.ID == wenyi.StoreKeyAny || locale.EnvVar != "LOCALE" || locale.Description != "UI locale" {
		t.Fatalf("locale field = %+v ok=%v", locale, ok)
	}
	if id, ok := schema.StoreKey("ui.width"); !ok || id == 0 || id == wenyi.StoreKeyAny {
		t.Fatalf("StoreKey ui.width = %d ok=%v", id, ok)
	}
	// Fields returns copies: mutating the returned default/opaque bytes must
	// not change the schema.
	fields := schema.Fields()
	for _, field := range fields {
		if field.Key == "app.token" {
			field.Default.Opaque[0] = 'z'
		}
	}
	again, _ := schema.Field("app.token")
	if string(again.Default.Opaque) != "abc" {
		t.Fatalf("schema default mutated through Fields copy: %q", again.Default.Opaque)
	}
	if _, ok := schema.Field("missing"); ok {
		t.Fatal("unknown field reported present")
	}
	if _, ok := schema.StoreKey("missing"); ok {
		t.Fatal("unknown field reported a store key")
	}

	// Option fields validate their default.
	if _, err := NewSchema(IntField("bad", 0).WithValidate(func(wenyi.Value) error { return errTooSmall })); !errors.Is(err, ErrSchema) || !errors.Is(err, errTooSmall) {
		t.Fatalf("invalid default validator error = %v", err)
	}
	if _, err := NewSchema(IntField("bad", 0).WithValidate(func(wenyi.Value) error { panic("boom") })); !errors.Is(err, ErrSchema) || !contains(err.Error(), "panicked") {
		t.Fatalf("panicking default validator error = %v", err)
	}

	invalid := []struct {
		name   string
		fields []Field
	}{
		{"empty", nil},
		{"empty key", []Field{IntField("", 1)}},
		{"invalid utf8 key", []Field{IntField(string([]byte{0xff}), 1)}},
		{"duplicate key", []Field{IntField("a", 1), StringField("a", "x")}},
		{"unsupported kind", []Field{{Key: "a", Kind: wenyi.KindUint64, Default: wenyi.UintValue(1)}}},
		{"default kind mismatch", []Field{{Key: "a", Kind: KindInt64, Default: wenyi.StringValue("x")}}},
		{"float nan", []Field{FloatField("a", math.NaN())}},
		{"float inf", []Field{FloatField("a", math.Inf(1))}},
		{"opaque zero type", []Field{{Key: "a", Kind: KindOpaque, Default: wenyi.OpaqueValue(1, []byte("x"))}}},
		{"opaque nonzero type on string", []Field{{Key: "a", Kind: KindString, Default: wenyi.StringValue("x"), OpaqueType: 5}}},
		{"opaque default type mismatch", []Field{{Key: "a", Kind: KindOpaque, OpaqueType: 1, Default: wenyi.OpaqueValue(2, []byte("x"))}}},
		{"duplicate explicit id", []Field{IntField("a", 1).WithID(123), IntField("b", 2).WithID(123)}},
		{"reserved id", []Field{IntField("a", 1).WithID(wenyi.StoreKeyAny)}},
		{"derived id collision", []Field{
			IntField("a", 1),
			func() Field {
				derived, _ := deriveFieldID("a")
				return IntField("b", 2).WithID(derived)
			}(),
		}},
	}
	for _, tc := range invalid {
		t.Run(tc.name, func(t *testing.T) {
			if _, err := NewSchema(tc.fields...); err == nil || !errors.Is(err, ErrSchema) {
				t.Fatalf("NewSchema error = %v, want ErrSchema", err)
			}
		})
	}
	if _, err := NewSchema(IntField(string(make([]byte, 4097)), 1)); !errors.Is(err, ErrSchema) {
		t.Fatalf("oversized key error = %v", err)
	}
}

func contains(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}

func TestDefaultsAndNativeState(t *testing.T) {
	app := newTestApp(t)
	schema, err := NewSchema(
		BoolField("flag", true),
		IntField("count", -7),
		FloatField("ratio", 2.5),
		StringField("name", "hello"),
		ColorField("accent", wenyi.RGBA(1, 2, 3, 4)),
		OpaqueField("blob", 99, []byte{1, 2, 3}),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := New(app, schema, WithSliceID(8100), WithSliceName("config-test"))
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = cfg.Close() }()
	if cfg.SliceID() != 8100 || cfg.Slice() == 0 || cfg.Schema() != schema {
		t.Fatalf("service identity: id=%d slice=%d schema=%p", cfg.SliceID(), cfg.Slice(), cfg.Schema())
	}
	if got, err := cfg.Bool("flag"); err != nil || !got {
		t.Fatalf("Bool = %v err=%v", got, err)
	}
	if got, err := cfg.Int64("count"); err != nil || got != -7 {
		t.Fatalf("Int64 = %v err=%v", got, err)
	}
	if got, err := cfg.Float64("ratio"); err != nil || got != 2.5 {
		t.Fatalf("Float64 = %v err=%v", got, err)
	}
	if got, err := cfg.String("name"); err != nil || got != "hello" {
		t.Fatalf("String = %q err=%v", got, err)
	}
	if got, err := cfg.Color("accent"); err != nil || got != (wenyi.Color{R: 1, G: 2, B: 3, A: 4}) {
		t.Fatalf("Color = %+v err=%v", got, err)
	}
	blob, err := cfg.Opaque("blob")
	if err != nil || !reflect.DeepEqual(blob, []byte{1, 2, 3}) {
		t.Fatalf("Opaque = %v err=%v", blob, err)
	}
	blob[0] = 77
	if again, err := cfg.Opaque("blob"); err != nil || again[0] != 1 {
		t.Fatalf("Opaque result aliases native state: %v err=%v", again, err)
	}

	// Native AppStore is authoritative: the same key holds the same value.
	key, err := cfg.StoreKey("name")
	if err != nil {
		t.Fatalf("StoreKey: %v", err)
	}
	nativeValue, err := app.Runtime().Store().Get(cfg.Slice(), key)
	if err != nil || nativeValue.Kind != wenyi.KindString || nativeValue.String != "hello" {
		t.Fatalf("native store Get = %+v err=%v", nativeValue, err)
	}
	if got, err := cfg.Get("name"); err != nil || got.Kind != wenyi.KindString || got.String != "hello" {
		t.Fatalf("Get = %+v err=%v", got, err)
	}

	snapshot, err := cfg.Snapshot()
	if err != nil || len(snapshot) != 6 {
		t.Fatalf("Snapshot len=%d err=%v", len(snapshot), err)
	}
	delete(snapshot, "name")
	snapshot["count"] = wenyi.IntValue(99)
	if got, _ := cfg.Int64("count"); got != -7 {
		t.Fatalf("snapshot mutation leaked into store: %d", got)
	}
	if got, err := cfg.Get("name"); err != nil || got.String != "hello" {
		t.Fatalf("snapshot delete leaked into store: %+v err=%v", got, err)
	}

	// Typed getters report kind mismatches and unknown keys deterministically.
	if _, err := cfg.Int64("name"); !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("Int64(name) error = %v, want ErrTypeMismatch", err)
	}
	if _, err := cfg.Get("missing"); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("Get(missing) error = %v, want ErrUnknownKey", err)
	}
	if _, err := cfg.Bool("missing"); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("Bool(missing) error = %v, want ErrUnknownKey", err)
	}
	if _, err := cfg.StoreKey("missing"); !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("StoreKey(missing) error = %v, want ErrUnknownKey", err)
	}

	// Duplicate native slice IDs are rejected without disturbing the first.
	if _, err := New(app, schema, WithSliceID(8100)); err == nil {
		t.Fatal("duplicate slice ID must fail")
	} else {
		requireStatus(t, err, wenyi.StatusAlreadyExists)
	}
	if got, err := cfg.String("name"); err != nil || got != "hello" {
		t.Fatalf("first config damaged by duplicate slice: %q err=%v", got, err)
	}

	if err := cfg.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := cfg.Close(); err != nil {
		t.Fatalf("second Close: %v", err)
	}
	if _, err := app.Runtime().Store().Get(cfg.Slice(), key); err == nil {
		t.Fatal("native get after Close must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
	if _, err := cfg.Get("name"); err == nil {
		t.Fatal("Get after Close must fail")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}

func TestLayerPrecedence(t *testing.T) {
	app := newTestApp(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "app.json")
	writeFile(t, file, `{
		"app.locale": "fr",
		"ui.width": 1024,
		"ui.enabled": false,
		"ui.scale": 2.25,
		"ui.accent": "#10203040",
		"app.token": "ZmlsZQ=="
	}`)
	schema, err := NewSchema(
		StringField("app.locale", "en").WithEnv("LOCALE"),
		IntField("ui.width", 800).WithEnv("WIDTH"),
		BoolField("ui.enabled", true),
		FloatField("ui.scale", 1.5),
		ColorField("ui.accent", wenyi.RGB(1, 2, 3)),
		OpaqueField("app.token", 7, []byte("def")),
	)
	if err != nil {
		t.Fatal(err)
	}
	cfg, err := NewWithSources(app, schema, Sources{
		File:      file,
		EnvPrefix: "APP_",
		Env: map[string]string{
			"APP_LOCALE":   "de",
			"APP_WIDTH":    "1280",
			"APP_UI_SCALE": "3.5",
			"OTHER":        "ignored",
		},
		Overrides: map[string]wenyi.Value{
			"ui.width":   wenyi.IntValue(1440),
			"ui.enabled": wenyi.BoolValue(true),
		},
	})
	if err != nil {
		t.Fatalf("NewWithSources: %v", err)
	}
	defer func() { _ = cfg.Close() }()

	locale, _ := cfg.String("app.locale")
	width, _ := cfg.Int64("ui.width")
	enabled, _ := cfg.Bool("ui.enabled")
	scale, _ := cfg.Float64("ui.scale")
	accent, _ := cfg.Color("ui.accent")
	token, _ := cfg.Opaque("app.token")
	if locale != "de" {
		t.Fatalf("locale = %q, want de (env over file)", locale)
	}
	if width != 1440 {
		t.Fatalf("width = %d, want 1440 (override over env)", width)
	}
	if !enabled {
		t.Fatal("enabled = false, want true (override over file)")
	}
	if scale != 3.5 {
		t.Fatalf("scale = %v, want 3.5 (env over file)", scale)
	}
	if accent != wenyi.RGBA(0x10, 0x20, 0x30, 0x40) {
		t.Fatalf("accent = %+v", accent)
	}
	if string(token) != "file" {
		t.Fatalf("token = %q, want file", token)
	}

	// Defaults win only when no layer provides a value.
	defaultsOnly, err := New(app, schema, WithSliceID(8201))
	if err != nil {
		t.Fatalf("defaults-only New: %v", err)
	}
	defer func() { _ = defaultsOnly.Close() }()
	if locale, _ := defaultsOnly.String("app.locale"); locale != "en" {
		t.Fatalf("default locale = %q", locale)
	}
	if width, _ := defaultsOnly.Int64("ui.width"); width != 800 {
		t.Fatalf("default width = %d", width)
	}
	if token, _ := defaultsOnly.Opaque("app.token"); string(token) != "def" {
		t.Fatalf("default token = %q", token)
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("WriteFile %s: %v", path, err)
	}
}

func TestReloadSourcesAndAtomicRollback(t *testing.T) {
	app := newTestApp(t)
	dir := t.TempDir()
	file := filepath.Join(dir, "app.json")
	writeFile(t, file, `{"app.locale":"fr","ui.width":900,"ui.enabled":true}`)
	schema, err := NewSchema(
		StringField("app.locale", "en"),
		IntField("ui.width", 800).WithValidate(func(v wenyi.Value) error {
			if v.Int64 < 100 || v.Int64 > 2000 {
				return errors.New("width out of range")
			}
			return nil
		}),
		BoolField("ui.enabled", true),
		FloatField("ui.scale", 1.5),
	)
	if err != nil {
		t.Fatal(err)
	}
	env := map[string]string{"APP_UI_SCALE": "1.75"}
	lookup := func(name string) (string, bool) {
		value, ok := env[name]
		return value, ok
	}
	cfg, err := NewWithSources(app, schema, Sources{
		File:      file,
		EnvPrefix: "APP_",
		EnvLookup: lookup,
	})
	if err != nil {
		t.Fatalf("NewWithSources: %v", err)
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

	// Change file, env lookup, and add a non-schema env variable.
	writeFile(t, file, `{"app.locale":"fr","ui.width":1100,"ui.enabled":false}`)
	env["APP_UI_SCALE"] = "2.5"
	env["APP_UNKNOWN"] = "ignored"
	if err := cfg.Reload(); err != nil {
		t.Fatalf("Reload: %v", err)
	}
	if got, _ := cfg.String("app.locale"); got != "fr" {
		t.Fatalf("locale after reload = %q", got)
	}
	if got, _ := cfg.Int64("ui.width"); got != 1100 {
		t.Fatalf("width after reload = %d", got)
	}
	if got, _ := cfg.Bool("ui.enabled"); got != false {
		t.Fatalf("enabled after reload = %v", got)
	}
	if got, _ := cfg.Float64("ui.scale"); got != 2.5 {
		t.Fatalf("scale after reload = %v", got)
	}
	if len(events) != 3 {
		t.Fatalf("reload events = %d, want 3 (unchanged locale skipped): %+v", len(events), events)
	}
	seenKeys := map[string]int{}
	for _, event := range events {
		seenKeys[event.Key]++
		if event.NativeKey == 0 || event.Old == nil || event.New == nil {
			t.Fatalf("unexpected change: %+v", event)
		}
	}
	if seenKeys["ui.width"] != 1 || seenKeys["ui.enabled"] != 1 || seenKeys["ui.scale"] != 1 || seenKeys["app.locale"] != 0 {
		t.Fatalf("reload changed keys = %v", seenKeys)
	}

	// Parse failure: no live change, no notification.
	beforeEvents := len(events)
	writeFile(t, file, `{"ui.width": 1200,`)
	if err := cfg.Reload(); err == nil || !errors.Is(err, ErrInvalidSource) {
		t.Fatalf("invalid JSON Reload error = %v", err)
	}
	if got, _ := cfg.Int64("ui.width"); got != 1100 {
		t.Fatalf("width after parse failure = %d", got)
	}
	if len(events) != beforeEvents {
		t.Fatalf("parse failure dispatched %d events", len(events)-beforeEvents)
	}

	// Validation failure in file: no live change, no notification.
	writeFile(t, file, `{"ui.width": 50}`)
	if err := cfg.Reload(); err == nil || !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("validator Reload error = %v", err)
	}
	if fieldErr := requireFieldError(t, cfg.Reload(), "file"); fieldErr.Key != "ui.width" {
		t.Fatalf("validator FieldError key = %q", fieldErr.Key)
	}
	if got, _ := cfg.Int64("ui.width"); got != 1100 {
		t.Fatalf("width after validation failure = %d", got)
	}
	if len(events) != beforeEvents {
		t.Fatalf("validation failure dispatched %d events", len(events)-beforeEvents)
	}

	// Environment parse failure rolls back too.
	writeFile(t, file, `{"app.locale":"fr","ui.width":1100,"ui.enabled":false}`)
	env["APP_UI_SCALE"] = "not-a-number"
	err = cfg.Reload()
	if err == nil || !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("env parse Reload error = %v", err)
	}
	fieldErr := requireFieldError(t, err, "env")
	if fieldErr.Key != "ui.scale" || !contains(err.Error(), "APP_UI_SCALE") {
		t.Fatalf("env FieldError = %+v (%v)", fieldErr, err)
	}
	if got, _ := cfg.Float64("ui.scale"); got != 2.5 {
		t.Fatalf("scale after env failure = %v", got)
	}
	if len(events) != beforeEvents {
		t.Fatalf("env failure dispatched %d events", len(events)-beforeEvents)
	}

	// Recoverable reload after errors.
	env["APP_UI_SCALE"] = "3"
	if err := cfg.Reload(); err != nil {
		t.Fatalf("recover Reload: %v", err)
	}
	if got, _ := cfg.Float64("ui.scale"); got != 3 {
		t.Fatalf("scale after recover = %v", got)
	}
	if len(events) != beforeEvents+1 {
		t.Fatalf("recover events = %d, want %d", len(events), beforeEvents+1)
	}

	// A reload triggered from inside a watcher callback is rejected by the
	// native store (reentrant) and changes nothing.
	reentrantErr := error(nil)
	reentrantSub, err := cfg.WatchKey("ui.width", func(Change) {
		if reentrantErr == nil {
			reentrantErr = cfg.Reload()
		}
	})
	if err != nil {
		t.Fatalf("WatchKey: %v", err)
	}
	defer func() { _ = reentrantSub.Close() }()
	writeFile(t, file, `{"ui.width": 1200}`)
	if err := cfg.Apply(Update{Key: "ui.width", Value: wenyi.IntValue(1300)}); err != nil {
		t.Fatalf("Apply trigger: %v", err)
	}
	if reentrantErr == nil {
		t.Fatal("Reload inside watch callback must fail")
	}
	requireStatus(t, reentrantErr, wenyi.StatusReentrant)
}

func TestParseErrors(t *testing.T) {
	app := newTestApp(t)
	schema, err := NewSchema(
		BoolField("b", false),
		IntField("i", 1),
		FloatField("f", 1.5),
		StringField("s", "ok"),
		ColorField("c", wenyi.RGB(0, 0, 0)),
		OpaqueField("o", 3, nil),
	)
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()

	envCases := []struct {
		name  string
		key   string
		value string
		field string
	}{
		{"bool", "APP_B", "yes", "b"},
		{"int", "APP_I", "1.5", "i"},
		{"int overflow", "APP_I", "99999999999999999999999", "i"},
		{"float nan", "APP_F", "NaN", "f"},
		{"float inf", "APP_F", "Inf", "f"},
		{"float overflow", "APP_F", "1e999", "f"},
		{"color short", "APP_C", "#12345", "c"},
		{"color digit", "APP_C", "#GGGGGG", "c"},
		{"opaque base64", "APP_O", "!!!", "o"},
	}
	for _, tc := range envCases {
		_, err := NewWithSources(app, schema, Sources{
			EnvPrefix: "APP_",
			Env:       map[string]string{tc.key: tc.value},
		})
		if err == nil || !errors.Is(err, ErrInvalidValue) {
			t.Fatalf("env %s: error = %v, want ErrInvalidValue", tc.name, err)
		}
		fieldErr := requireFieldError(t, err, "env")
		if fieldErr.Key != tc.field {
			t.Fatalf("env %s: FieldError key = %q, want %q", tc.name, fieldErr.Key, tc.field)
		}
	}

	// Valid env forms.
	validEnvCfg, err := NewWithSources(app, schema, Sources{
		EnvPrefix: "APP_",
		Env: map[string]string{
			"APP_B": "true", "APP_I": "-42", "APP_F": "2.5", "APP_S": "",
			"APP_C": "#010203", "APP_O": "AQID",
		},
	}, WithSliceID(8400))
	if err != nil {
		t.Fatalf("valid env NewWithSources: %v", err)
	}
	if value, err := validEnvCfg.Bool("b"); err != nil || !value {
		t.Fatalf("env bool = %v err=%v", value, err)
	}
	if value, err := validEnvCfg.Int64("i"); err != nil || value != -42 {
		t.Fatalf("env int = %v err=%v", value, err)
	}
	if value, err := validEnvCfg.Float64("f"); err != nil || value != 2.5 {
		t.Fatalf("env float = %v err=%v", value, err)
	}
	if value, err := validEnvCfg.String("s"); err != nil || value != "" {
		t.Fatalf("env empty string = %q err=%v", value, err)
	}
	if value, err := validEnvCfg.Color("c"); err != nil || value != wenyi.RGB(1, 2, 3) {
		t.Fatalf("env color = %+v err=%v", value, err)
	}
	if value, err := validEnvCfg.Opaque("o"); err != nil || string(value) != string([]byte{1, 2, 3}) {
		t.Fatalf("env opaque = %v err=%v", value, err)
	}
	if err := validEnvCfg.Close(); err != nil {
		t.Fatalf("valid env Close: %v", err)
	}

	fileCases := []struct {
		name     string
		content  string
		sentinel error
		layer    string
		field    string
	}{
		{"invalid json", `{"i":`, ErrInvalidSource, "", ""},
		{"top array", `[]`, ErrInvalidSource, "", ""},
		{"trailing", `{"i":1} {}`, ErrInvalidSource, "", ""},
		{"duplicate", `{"i":1,"i":2}`, ErrInvalidSource, "", ""},
		{"unknown key", `{"zzz":1}`, ErrUnknownKey, "file", "zzz"},
		{"int fraction", `{"i":1.5}`, ErrInvalidValue, "file", "i"},
		{"int exponent", `{"i":1e3}`, ErrInvalidValue, "file", "i"},
		{"int overflow", `{"i":9223372036854775808}`, ErrInvalidValue, "file", "i"},
		{"float string", `{"f":"1.5"}`, ErrInvalidValue, "file", "f"},
		{"float overflow", `{"f":1e999}`, ErrInvalidValue, "file", "f"},
		{"bool string", `{"b":"true"}`, ErrInvalidValue, "file", "b"},
		{"string number", `{"s":1}`, ErrInvalidValue, "file", "s"},
		{"color invalid", `{"c":"#12345"}`, ErrInvalidValue, "file", "c"},
		{"color nonstring", `{"c":123}`, ErrInvalidValue, "file", "c"},
		{"opaque invalid", `{"o":"!!!"}`, ErrInvalidValue, "file", "o"},
		{"nested object", `{"s":{"a":"b"}}`, ErrInvalidValue, "file", "s"},
		{"array value", `{"s":["a"]}`, ErrInvalidValue, "file", "s"},
		{"null value", `{"s":null}`, ErrInvalidValue, "file", "s"},
	}
	for _, tc := range fileCases {
		path := filepath.Join(dir, tc.name+".json")
		writeFile(t, path, tc.content)
		_, err := NewWithSources(app, schema, Sources{File: path})
		if err == nil || !errors.Is(err, tc.sentinel) {
			t.Fatalf("file %s: error = %v, want %v", tc.name, err, tc.sentinel)
		}
		if tc.layer != "" {
			fieldErr := requireFieldError(t, err, tc.layer)
			if fieldErr.Key != tc.field {
				t.Fatalf("file %s: FieldError key = %q, want %q", tc.name, fieldErr.Key, tc.field)
			}
		}
	}

	// Invalid UTF-8 file bytes.
	path := filepath.Join(dir, "invalid-utf8.json")
	if err := os.WriteFile(path, []byte{0xff, 0xfe}, 0o600); err != nil {
		t.Fatal(err)
	}
	if _, err := NewWithSources(app, schema, Sources{File: path}); err == nil || !errors.Is(err, ErrInvalidSource) {
		t.Fatalf("invalid UTF-8 error = %v", err)
	}
	// Missing file.
	if _, err := NewWithSources(app, schema, Sources{File: filepath.Join(dir, "missing.json")}); err == nil || !errors.Is(err, ErrInvalidSource) {
		t.Fatalf("missing file error = %v", err)
	}

	// Invalid lower layer is rejected even when a higher layer overrides it.
	path = filepath.Join(dir, "masked.json")
	writeFile(t, path, `{"i":"not-an-int"}`)
	if _, err := NewWithSources(app, schema, Sources{
		File:      path,
		Overrides: map[string]wenyi.Value{"i": wenyi.IntValue(5)},
	}); err == nil || !errors.Is(err, ErrInvalidValue) {
		t.Fatalf("masked invalid file error = %v", err)
	}

	// Invalid override values and unknown keys.
	if _, err := NewWithSources(app, schema, Sources{Overrides: map[string]wenyi.Value{"i": wenyi.StringValue("x")}}); err == nil || !errors.Is(err, ErrTypeMismatch) {
		t.Fatalf("override mismatch error = %v", err)
	}
	if _, err := NewWithSources(app, schema, Sources{Overrides: map[string]wenyi.Value{"missing": wenyi.IntValue(1)}}); err == nil || !errors.Is(err, ErrUnknownKey) {
		t.Fatalf("override unknown error = %v", err)
	}
	if _, err := NewWithSources(app, schema, Sources{Env: map[string]string{}, EnvLookup: func(string) (string, bool) { return "", false }}); err == nil || !errors.Is(err, ErrInvalidSource) {
		t.Fatalf("env conflict error = %v", err)
	}

	// Failed constructions did not create the default native slice: the same
	// ID is still available.
	cfg, err := New(app, schema)
	if err != nil {
		t.Fatalf("New after failed constructions: %v", err)
	}
	_ = cfg.Close()
}
