// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"testing"
)

func newCatalogTestService(t *testing.T) *Service {
	t.Helper()
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en-US"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	t.Cleanup(func() { _ = svc.Close() })
	return svc
}

func TestLoadFlatAndNestedCatalogs(t *testing.T) {
	svc := newCatalogTestService(t)
	messages := map[string]string{"home.title": "Home", "home.empty": ""}
	if err := svc.LoadCatalog("EN_us", messages); err != nil {
		t.Fatalf("LoadCatalog: %v", err)
	}
	// Caller map mutation must not affect the loaded catalog.
	messages["home.title"] = "mutated"
	delete(messages, "home.empty")
	if got, err := svc.Translate("home.title", nil); err != nil || got != "Home" {
		t.Fatalf("Translate = %q err=%v", got, err)
	}
	if got, err := svc.Translate("home.empty", nil); err != nil || got != "" {
		t.Fatalf("Translate empty = %q err=%v", got, err)
	}
	if err := svc.LoadCatalog("en-US", nil); err != nil {
		t.Fatalf("LoadCatalog nil: %v", err)
	}
	if _, err := svc.Translate("home.title", nil); !errors.Is(err, ErrMissingKey) {
		t.Fatalf("nil catalog translation error = %v", err)
	}

	nested := map[string]any{
		"app": map[string]any{
			"title": "Nested App",
			"menu": map[string]string{
				"file": "File",
				"edit": "Edit",
			},
		},
		"flat.key": "Flat Value",
	}
	if err := svc.LoadNestedCatalog("en-US", nested); err != nil {
		t.Fatalf("LoadNestedCatalog: %v", err)
	}
	for key, want := range map[string]string{
		"app.title":     "Nested App",
		"app.menu.file": "File",
		"app.menu.edit": "Edit",
		"flat.key":      "Flat Value",
	} {
		got, err := svc.Translate(key, nil)
		if err != nil || got != want {
			t.Fatalf("Translate(%q) = %q err=%v, want %q", key, got, err, want)
		}
	}
	if err := svc.LoadNestedCatalog("en-US", nil); err != nil {
		t.Fatalf("LoadNestedCatalog nil: %v", err)
	}
	if _, err := svc.Translate("app.title", nil); !errors.Is(err, ErrMissingKey) {
		t.Fatalf("cleared catalog translation error = %v", err)
	}

	// All catalog load errors preserve the previous catalog for the locale.
	if err := svc.LoadCatalog("en-US", map[string]string{"keep": "present"}); err != nil {
		t.Fatal(err)
	}
	badFlat := map[string]map[string]string{
		"empty key":          {"": "x"},
		"leading dot":        {".a": "x"},
		"trailing dot":       {"a.": "x"},
		"empty segment":      {"a..b": "x"},
		"invalid utf8 key":   {string([]byte{0xff}): "x"},
		"invalid utf8 value": {"k": string([]byte{0xff})},
	}
	for name, messages := range badFlat {
		if err := svc.LoadCatalog("en-US", messages); err == nil || !errors.Is(err, ErrInvalidCatalog) {
			t.Fatalf("flat %s: LoadCatalog error = %v, want ErrInvalidCatalog", name, err)
		}
	}
	badNested := []map[string]any{
		{"a": nil},
		{"a": 1},
		{"a": true},
		{"a": []string{"x"}},
		{"": "x"},
		{"a": map[string]any{"": "x"}},
		{"a.b": "flat", "a": map[string]any{"b": "nested"}},
	}
	for index, nested := range badNested {
		if err := svc.LoadNestedCatalog("en-US", nested); err == nil || !errors.Is(err, ErrInvalidCatalog) {
			t.Fatalf("LoadNestedCatalog[%d] error = %v, want ErrInvalidCatalog", index, err)
		}
	}
	if got, err := svc.Translate("keep", nil); err != nil || got != "present" {
		t.Fatalf("catalog lost after errors: %q err=%v", got, err)
	}
	if err := svc.LoadCatalog("en-US", map[string]string{"x": "y"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("invalid locale", map[string]string{"x": "y"}); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("invalid locale error = %v", err)
	}
	locales := svc.CatalogLocales()
	if !reflect.DeepEqual(locales, []Locale{"en-US"}) {
		t.Fatalf("CatalogLocales = %v", locales)
	}
	if err := svc.LoadCatalog("de", map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("zh-Hans", map[string]string{"a": "b"}); err != nil {
		t.Fatal(err)
	}
	if got := svc.CatalogLocales(); !reflect.DeepEqual(got, []Locale{"de", "en-US", "zh-Hans"}) {
		t.Fatalf("CatalogLocales sorted = %v", got)
	}
}

func TestLoadJSONCatalog(t *testing.T) {
	svc := newCatalogTestService(t)
	data := []byte(`{
		"home": {
			"title": "Hello {name}",
			"items": {
				"one": "{count} item",
				"other": "{count} items"
			}
		},
		"flat.key": "Flat",
		"empty": ""
	}`)
	if err := svc.LoadJSONCatalog("en-US", data); err != nil {
		t.Fatalf("LoadJSONCatalog: %v", err)
	}
	for key, want := range map[string]string{
		"home.title":       "Hello Ada",
		"home.items.one":   "{count} item",
		"home.items.other": "{count} items",
		"flat.key":         "Flat",
		"empty":            "",
	} {
		got, err := svc.Translate(key, Args{"name": "Ada"})
		if err != nil || got != want {
			t.Fatalf("Translate(%q) = %q err=%v, want %q", key, got, err, want)
		}
	}

	// Preserve a known catalog while checking JSON errors.
	if err := svc.LoadJSONCatalog("en-US", []byte(`{"keep":"old"}`)); err != nil {
		t.Fatal(err)
	}
	invalid := []struct {
		name string
		data []byte
	}{
		{"empty", nil},
		{"invalid", []byte(`{"a":`)},
		{"top array", []byte(`["a"]`)},
		{"top string", []byte(`"a"`)},
		{"trailing", []byte(`{"a":"x"} {}`)},
		{"duplicate key", []byte(`{"a":"1","a":"2"}`)},
		{"nested duplicate", []byte(`{"o":{"a":"1","a":"2"}}`)},
		{"flatten collision", []byte(`{"a":{"b":"x"},"a.b":"y"}`)},
		{"number leaf", []byte(`{"a":1}`)},
		{"bool leaf", []byte(`{"a":true}`)},
		{"null leaf", []byte(`{"a":null}`)},
		{"array leaf", []byte(`{"a":["x"]}`)},
		{"empty key", []byte(`{"":"x"}`)},
		{"nested empty key", []byte(`{"o":{"":"x"}}`)},
		{"empty segment", []byte(`{"a":{"": {"b":"x"}}}`)},
		{"invalid utf8", []byte{'{', '"', 'a', '"', ':', '"', 0xff, '"', '}'}},
	}
	for _, tc := range invalid {
		if err := svc.LoadJSONCatalog("en-US", tc.data); err == nil || !errors.Is(err, ErrInvalidCatalog) {
			t.Fatalf("JSON %s: LoadJSONCatalog error = %v, want ErrInvalidCatalog", tc.name, err)
		}
	}
	if got, err := svc.Translate("keep", nil); err != nil || got != "old" {
		t.Fatalf("catalog lost after JSON errors: %q err=%v", got, err)
	}
	if err := svc.LoadJSONCatalog("bad locale", []byte(`{"a":"x"}`)); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("invalid locale error = %v", err)
	}

	dir := t.TempDir()
	path := filepath.Join(dir, "catalog.json")
	if err := os.WriteFile(path, []byte(`{"file":"loaded"}`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadJSONCatalogFile("en-US", path); err != nil {
		t.Fatalf("LoadJSONCatalogFile: %v", err)
	}
	if got, err := svc.Translate("file", nil); err != nil || got != "loaded" {
		t.Fatalf("file message = %q err=%v", got, err)
	}
	if err := svc.LoadJSONCatalogFile("en-US", filepath.Join(dir, "missing.json")); err == nil || !errors.Is(err, ErrCatalogIO) {
		t.Fatalf("missing file error = %v, want ErrCatalogIO", err)
	}
	badPath := filepath.Join(dir, "bad.json")
	if err := os.WriteFile(badPath, []byte(`{"a":`), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadJSONCatalogFile("en-US", badPath); err == nil || !errors.Is(err, ErrInvalidCatalog) {
		t.Fatalf("bad file error = %v, want ErrInvalidCatalog", err)
	}
	if got, err := svc.Translate("file", nil); err != nil || got != "loaded" {
		t.Fatalf("catalog lost after file error: %q err=%v", got, err)
	}
}
