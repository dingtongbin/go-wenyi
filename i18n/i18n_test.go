// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"math"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

type testStringer string

func (s testStringer) String() string { return "S:" + string(s) }

func TestFallbackChainAndResolution(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en-US", InitialLocale: "zh-Hans-CN"})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = svc.Close() }()
	if svc.DefaultLocale() != Locale("en-US") {
		t.Fatalf("DefaultLocale = %q", svc.DefaultLocale())
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != Locale("zh-Hans-CN") {
		t.Fatalf("CurrentLocale = %q err=%v", locale, err)
	}
	if err := svc.LoadCatalog("zh-Hans-CN", map[string]string{"exact": "exact-zh-Hans-CN"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("zh-Hans", map[string]string{"hans": "hans-zh-Hans", "both": "zh-Hans"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("zh", map[string]string{"base": "base-zh"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("en-US", map[string]string{"defaultOnly": "en-US-fallback", "both": "en-US"}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("en", map[string]string{"enOnly": "en-fallback"}); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"exact":       "exact-zh-Hans-CN",
		"hans":        "hans-zh-Hans",
		"base":        "base-zh",
		"both":        "zh-Hans",
		"defaultOnly": "en-US-fallback",
		"enOnly":      "en-fallback",
	}
	for key, want := range cases {
		got, err := svc.Translate(key, nil)
		if err != nil || got != want {
			t.Fatalf("Translate(%q) = %q err=%v, want %q", key, got, err, want)
		}
	}

	// Missing key reports the exact deterministic fallback chain.
	_, err = svc.Translate("absent", nil)
	if !errors.Is(err, ErrMissingKey) {
		t.Fatalf("missing error = %v, want ErrMissingKey", err)
	}
	var missing *MissingKeyError
	if !errors.As(err, &missing) {
		t.Fatalf("error %v is not *MissingKeyError", err)
	}
	wantChain := []Locale{"zh-Hans-CN", "zh-Hans", "zh", "en-US", "en"}
	if !reflect.DeepEqual(missing.Tried, wantChain) {
		t.Fatalf("Tried = %v, want %v", missing.Tried, wantChain)
	}
	if missing.Key != "absent" || missing.Locale != "zh-Hans-CN" || missing.FallbackText != "absent" ||
		missing.Policy != MissingReturnKey || missing.Category != "" {
		t.Fatalf("unexpected MissingKeyError: %+v", missing)
	}
	// Mutating the returned diagnostic slice must not alter later diagnostics.
	missing.Tried[0] = "mutated"
	_, err = svc.Translate("absent", nil)
	if !errors.As(err, &missing) || missing.Tried[0] != "zh-Hans-CN" {
		t.Fatalf("diagnostic slice shared state: %+v", missing)
	}
	firstError := err.Error()
	_, err = svc.Translate("absent", nil)
	if err == nil || err.Error() != firstError {
		t.Fatalf("missing error string is not deterministic:\n%q\n%q", firstError, err)
	}
	if !containsText(err.Error(), "zh-Hans-CN") || !containsText(err.Error(), "missing message key") {
		t.Fatalf("missing error diagnostic = %q", err.Error())
	}
	if got := svc.T("absent", nil); got != "absent" {
		t.Fatalf("T(missing) = %q, want key", got)
	}

	if err := svc.SetLocale("fr-CA"); err != nil {
		t.Fatalf("SetLocale fr-CA: %v", err)
	}
	if locale, _ := svc.CurrentLocale(); locale != Locale("fr-CA") {
		t.Fatalf("CurrentLocale after switch = %q", locale)
	}
	if got, err := svc.Translate("defaultOnly", nil); err != nil || got != "en-US-fallback" {
		t.Fatalf("fr-CA default fallback = %q err=%v", got, err)
	}
	if _, err := svc.Translate("base", nil); !errors.Is(err, ErrMissingKey) {
		t.Fatalf("fr-CA base error = %v", err)
	}
	_, err = svc.Translate("absent", nil)
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v", err)
	}
	if want := []Locale{"fr-CA", "fr", "en-US", "en"}; !reflect.DeepEqual(missing.Tried, want) {
		t.Fatalf("fr-CA Tried = %v, want %v", missing.Tried, want)
	}

	// Active locale equal to default locale: chain is deduplicated.
	if err := svc.SetLocale("en-US"); err != nil {
		t.Fatal(err)
	}
	_, err = svc.Translate("absent", nil)
	if !errors.As(err, &missing) {
		t.Fatalf("error = %v", err)
	}
	if want := []Locale{"en-US", "en"}; !reflect.DeepEqual(missing.Tried, want) {
		t.Fatalf("en-US Tried = %v, want %v", missing.Tried, want)
	}
}

func TestMissingPoliciesAndDiagnostics(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", Missing: MissingReturnKey})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	text, err := svc.Translate("missing.key", nil)
	if text != "missing.key" || !errors.Is(err, ErrMissingKey) {
		t.Fatalf("Translate missing = %q err=%v", text, err)
	}
	var missing *MissingKeyError
	if !errors.As(err, &missing) || missing.Policy != MissingReturnKey || missing.FallbackText != "missing.key" {
		t.Fatalf("missing diagnostic = %+v", missing)
	}
	if !containsText(err.Error(), `fallback "missing.key"`) {
		t.Fatalf("missing error text = %q", err.Error())
	}
	if got := svc.T("missing.key", nil); got != "missing.key" {
		t.Fatalf("T missing = %q", got)
	}

	svcEmpty, err := New(app, Options{DefaultLocale: "en", Missing: MissingReturnEmpty, SliceID: 8511})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svcEmpty.Close() }()
	text, err = svcEmpty.Translate("missing.key", nil)
	if text != "" || !errors.Is(err, ErrMissingKey) {
		t.Fatalf("empty policy Translate = %q err=%v", text, err)
	}
	if !errors.As(err, &missing) || missing.Policy != MissingReturnEmpty || missing.FallbackText != "" {
		t.Fatalf("empty policy diagnostic = %+v", missing)
	}
	if got := svcEmpty.T("missing.key", nil); got != "" {
		t.Fatalf("empty policy T = %q, want empty", got)
	}
	text, err = svcEmpty.TranslatePlural("missing.plural", 2, nil)
	if text != "" || !errors.Is(err, ErrMissingKey) {
		t.Fatalf("empty policy TranslatePlural = %q err=%v", text, err)
	}
	if !errors.As(err, &missing) || missing.Category != PluralOther || missing.FallbackText != "" {
		t.Fatalf("empty policy plural diagnostic = %+v", missing)
	}
	if got := svcEmpty.TPlural("missing.plural", 2, nil); got != "" {
		t.Fatalf("empty policy TPlural = %q, want empty", got)
	}
}

func TestInterpolationEdgeCases(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en-US", InitialLocale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	if err := svc.LoadCatalog("en-US", map[string]string{
		"hello":     "Hello {name}!",
		"repeat":    "{name} {name} {missing} {name}",
		"escapes":   "{{{name}}} {{name}} {name} }} {{",
		"malformed": "a {} b {c d} e {unclosed f {g}h i}g",
		"types":     "{nil}|{bool}|{int}|{uint}|{str}|{stringer}|{amount}|{when}|{other}",
	}); err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		key  string
		args Args
		want string
	}{
		{"hello", Args{"name": "Ada"}, "Hello Ada!"},
		{"repeat", Args{"name": "Ada"}, "Ada Ada {missing} Ada"},
		{"escapes", Args{"name": "Ada"}, "{Ada} {name} Ada } {"},
		{"malformed", nil, "a {} b {c d} e {unclosed f {g}h i}g"},
		{"hello", nil, "Hello {name}!"},
	}
	for _, tc := range cases {
		got, err := svc.Translate(tc.key, tc.args)
		if err != nil || got != tc.want {
			t.Fatalf("Translate(%q) = %q err=%v, want %q", tc.key, got, err, tc.want)
		}
	}

	when := time.Date(2026, time.December, 19, 15, 4, 5, 0, time.UTC)
	args := Args{
		"nil":      nil,
		"bool":     true,
		"int":      -42,
		"uint":     uint64(7),
		"str":      "s",
		"stringer": testStringer("v"),
		"amount":   1234.5,
		"when":     when,
		"other":    []int{1, 2},
	}
	got, err := svc.Translate("types", args)
	want := "|true|-42|7|s|S:v|1,234.5|Dec 19, 2026|[1 2]"
	if err != nil || got != want {
		t.Fatalf("Translate types = %q err=%v, want %q", got, err, want)
	}
	if len(args) != 9 {
		t.Fatalf("Translate mutated caller Args: %v", args)
	}
	if err := svc.SetLocale("de-DE"); err != nil {
		t.Fatalf("SetLocale de-DE: %v", err)
	}
	got, err = svc.Translate("types", args)
	want = "|true|-42|7|s|S:v|1.234,5|Dec 19, 2026|[1 2]"
	if err != nil || got != want {
		t.Fatalf("Translate de types = %q err=%v, want %q", got, err, want)
	}
	if err := svc.SetLocale("zh-Hans-CN"); err != nil {
		t.Fatalf("SetLocale zh: %v", err)
	}
	got, err = svc.Translate("types", args)
	want = "|true|-42|7|s|S:v|1,234.5|2026年12月19日|[1 2]"
	if err != nil || got != want {
		t.Fatalf("Translate zh types = %q err=%v, want %q", got, err, want)
	}
}

func TestTranslatePlural(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	if err := svc.LoadCatalog("en", map[string]string{
		"items.one":    "{count} item for {name}",
		"items.other":  "{count} items for {name}",
		"only.other":   "{count} thing",
		"priority.one": "en-one",
		"cn.zero":      "zero-en",
		"cn.one":       "one-en",
		"cn.other":     "{count}-en",
	}); err != nil {
		t.Fatal(err)
	}
	if err := svc.LoadCatalog("zh", map[string]string{
		"cn.zero":        "零个",
		"cn.one":         "一个",
		"cn.other":       "{count}个",
		"priority.other": "zh-other",
		"only.other":     "zh-thing",
	}); err != nil {
		t.Fatal(err)
	}
	pluralCases := []struct {
		key   string
		count float64
		args  Args
		want  string
	}{
		{"items", 1, Args{"name": "Ada"}, "1 item for Ada"},
		{"items", 2, Args{"name": "Ada"}, "2 items for Ada"},
		{"items", 0, Args{"name": "Ada"}, "0 items for Ada"},
		{"items", 1000, Args{"name": "Ada"}, "1,000 items for Ada"},
		{"items", 1, Args{"name": "Ada", "count": "CUSTOM"}, "CUSTOM item for Ada"},
		{"only", 1, nil, "1 thing"},
		{"only", 2, nil, "2 thing"},
		{"items", math.NaN(), Args{"name": "Ada"}, "NaN items for Ada"},
	}
	for _, tc := range pluralCases {
		got, err := svc.TranslatePlural(tc.key, tc.count, tc.args)
		if err != nil || got != tc.want {
			t.Fatalf("TranslatePlural(%q, %v) = %q err=%v, want %q", tc.key, tc.count, got, err, tc.want)
		}
	}
	args := Args{"name": "Ada"}
	if _, err := svc.TranslatePlural("items", 2, args); err != nil {
		t.Fatal(err)
	}
	if _, mutated := args["count"]; mutated {
		t.Fatalf("TranslatePlural mutated caller Args: %v", args)
	}

	text, err := svc.TranslatePlural("nope", 2, nil)
	if text != "nope" || !errors.Is(err, ErrMissingKey) {
		t.Fatalf("missing plural = %q err=%v", text, err)
	}
	var missing *MissingKeyError
	if !errors.As(err, &missing) || missing.Key != "nope" || missing.Category != PluralOther ||
		missing.FallbackText != "nope" || !reflect.DeepEqual(missing.Tried, []Locale{"en"}) {
		t.Fatalf("missing plural diagnostic = %+v", missing)
	}
	if !containsText(err.Error(), `category "other"`) {
		t.Fatalf("missing plural error text = %q", err.Error())
	}
	if got := svc.TPlural("nope", 2, nil); got != "nope" {
		t.Fatalf("TPlural missing = %q", got)
	}

	// Chinese simplified categories through the zh fallback catalog.
	if err := svc.SetLocale("zh-Hans-CN"); err != nil {
		t.Fatal(err)
	}
	zhCases := []struct {
		count float64
		want  string
	}{
		{0, "零个"},
		{1, "一个"},
		{-1, "一个"},
		{2, "2个"},
		{1.5, "1.5个"},
		{1234, "1,234个"},
	}
	for _, tc := range zhCases {
		got, err := svc.TranslatePlural("cn", tc.count, nil)
		if err != nil || got != tc.want {
			t.Fatalf("TranslatePlural(cn, %v) = %q err=%v, want %q", tc.count, got, err, tc.want)
		}
	}
	if cat, err := svc.PluralCategory(0); err != nil || cat != PluralZero {
		t.Fatalf("PluralCategory(0) in zh = %q err=%v", cat, err)
	}
	if cat, err := svc.PluralCategory(1); err != nil || cat != PluralOne {
		t.Fatalf("PluralCategory(1) in zh = %q err=%v", cat, err)
	}
	if cat, err := svc.PluralCategory(2); err != nil || cat != PluralOther {
		t.Fatalf("PluralCategory(2) in zh = %q err=%v", cat, err)
	}
	// Locale precedence beats category precedence: zh's other form wins before
	// the default en catalog's one form.
	if got, err := svc.TranslatePlural("priority", 1, nil); err != nil || got != "zh-other" {
		t.Fatalf("priority plural = %q err=%v, want zh-other", got, err)
	}
	if got, err := svc.TranslatePlural("only", 1, nil); err != nil || got != "zh-thing" {
		t.Fatalf("only plural = %q err=%v", got, err)
	}
}

func TestCustomPluralRules(t *testing.T) {
	app := newTestApp(t)
	var lastLocale Locale
	var lastCount float64
	ruleCalls := 0
	ruRule := PluralRuleFunc(func(locale Locale, n float64) PluralCategory {
		lastLocale = locale
		lastCount = n
		ruleCalls++
		if math.Trunc(n) != n || math.IsNaN(n) || math.IsInf(n, 0) {
			return PluralOther
		}
		value := int(math.Abs(n))
		switch {
		case value == 0:
			return PluralZero
		case value%10 == 1 && value%100 != 11:
			return PluralOne
		case value%10 >= 2 && value%10 <= 4 && !(value%100 >= 12 && value%100 <= 14):
			return PluralFew
		default:
			return PluralMany
		}
	})
	svc, err := New(app, Options{
		DefaultLocale: "en",
		InitialLocale: "ru-RU",
		PluralRules:   map[string]PluralRule{"RU": ruRule},
	})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	defer func() { _ = svc.Close() }()
	if err := svc.LoadCatalog("ru-RU", map[string]string{
		"n.one":   "one",
		"n.few":   "few",
		"n.many":  "many",
		"n.zero":  "zero",
		"n.other": "other",
	}); err != nil {
		t.Fatal(err)
	}
	ruCases := []struct {
		count float64
		want  string
		cat   PluralCategory
	}{
		{1, "one", PluralOne},
		{2, "few", PluralFew},
		{5, "many", PluralMany},
		{11, "many", PluralMany},
		{21, "one", PluralOne},
		{0, "zero", PluralZero},
		{1.5, "other", PluralOther},
	}
	for _, tc := range ruCases {
		cat, err := svc.PluralCategory(tc.count)
		if err != nil || cat != tc.cat {
			t.Fatalf("PluralCategory(%v) = %q err=%v, want %q", tc.count, cat, err, tc.cat)
		}
		got, err := svc.TranslatePlural("n", tc.count, nil)
		if err != nil || got != tc.want {
			t.Fatalf("TranslatePlural(n, %v) = %q err=%v, want %q", tc.count, got, err, tc.want)
		}
		if lastLocale != Locale("ru-RU") {
			t.Fatalf("custom rule locale = %q, want active ru-RU", lastLocale)
		}
	}
	if ruleCalls == 0 || lastCount != 1.5 {
		t.Fatalf("custom rule calls=%d lastCount=%v", ruleCalls, lastCount)
	}

	// Custom rule for "zh" overrides the built-in Chinese rule even for a
	// zh-Hans-CN active locale.
	override, err := New(app, Options{
		DefaultLocale: "zh-Hans-CN",
		InitialLocale: "zh-Hans-CN",
		PluralRules: map[string]PluralRule{
			"zh": PluralRuleFunc(func(Locale, float64) PluralCategory { return PluralOther }),
		},
		SliceID: 8521,
	})
	if err != nil {
		t.Fatalf("New override: %v", err)
	}
	defer func() { _ = override.Close() }()
	if cat, err := override.PluralCategory(0); err != nil || cat != PluralOther {
		t.Fatalf("override PluralCategory(0) = %q err=%v, want other", cat, err)
	}
	if cat, err := override.PluralCategory(1); err != nil || cat != PluralOther {
		t.Fatalf("override PluralCategory(1) = %q err=%v, want other", cat, err)
	}

	// Unknown language uses the English one/other fallback rule.
	japanese, err := New(app, Options{DefaultLocale: "ja", SliceID: 8522})
	if err != nil {
		t.Fatalf("New ja: %v", err)
	}
	defer func() { _ = japanese.Close() }()
	if cat, err := japanese.PluralCategory(1); err != nil || cat != PluralOne {
		t.Fatalf("ja PluralCategory(1) = %q err=%v, want one", cat, err)
	}
	if cat, err := japanese.PluralCategory(2); err != nil || cat != PluralOther {
		t.Fatalf("ja PluralCategory(2) = %q err=%v, want other", cat, err)
	}
}

func TestFormattingHooksAndDefaultLocaleData(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	if got, err := svc.FormatNumber(1234567.5); err != nil || got != "1,234,567.5" {
		t.Fatalf("en FormatNumber = %q err=%v", got, err)
	}
	when := time.Date(2026, time.December, 19, 0, 0, 0, 0, time.UTC)
	if got, err := svc.FormatDate(when); err != nil || got != "Dec 19, 2026" {
		t.Fatalf("en FormatDate = %q err=%v", got, err)
	}
	if err := svc.SetLocale("de-DE"); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.FormatNumber(1234567.5); err != nil || got != "1.234.567,5" {
		t.Fatalf("de FormatNumber = %q err=%v", got, err)
	}
	if got, err := svc.FormatDate(when); err != nil || got != "Dec 19, 2026" {
		t.Fatalf("de FormatDate fallback = %q err=%v", got, err)
	}
	if err := svc.SetLocale("fr"); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.FormatNumber(1234567.5); err != nil || got != "1\u202f234\u202f567,5" {
		t.Fatalf("fr FormatNumber = %q err=%v", got, err)
	}
	if err := svc.SetLocale("zh-Hans-CN"); err != nil {
		t.Fatal(err)
	}
	if got, err := svc.FormatNumber(1234567.5); err != nil || got != "1,234,567.5" {
		t.Fatalf("zh FormatNumber = %q err=%v", got, err)
	}
	if got, err := svc.FormatDate(when); err != nil || got != "2026年12月19日" {
		t.Fatalf("zh FormatDate = %q err=%v", got, err)
	}

	numberCalls := 0
	dateCalls := 0
	var numberLocale Locale
	var dateLocale Locale
	hooked, err := New(app, Options{
		DefaultLocale: "en-US",
		InitialLocale: "en-US",
		NumberFormat: func(locale Locale, value float64) string {
			numberCalls++
			numberLocale = locale
			return "N[" + string(locale) + "]:" + strconv.FormatFloat(value, 'f', 2, 64)
		},
		DateFormat: func(locale Locale, t time.Time) string {
			dateCalls++
			dateLocale = locale
			return "D[" + string(locale) + "]:" + t.Format("2006-01-02")
		},
		SliceID: 8531,
	})
	if err != nil {
		t.Fatalf("New hooked: %v", err)
	}
	defer func() { _ = hooked.Close() }()
	if err := hooked.LoadCatalog("en-US", map[string]string{
		"msg":         "{amount} {when}",
		"items.one":   "{count} item",
		"items.other": "{count} items",
	}); err != nil {
		t.Fatal(err)
	}
	got, err := hooked.Translate("msg", Args{"amount": 12.5, "when": when})
	if err != nil || got != "N[en-US]:12.50 D[en-US]:2026-12-19" {
		t.Fatalf("hooked Translate = %q err=%v", got, err)
	}
	if numberLocale != "en-US" || dateLocale != "en-US" {
		t.Fatalf("hook locales = %q/%q", numberLocale, dateLocale)
	}
	before := numberCalls
	if got, err := hooked.TranslatePlural("items", 1, nil); err != nil || got != "N[en-US]:1.00 item" {
		t.Fatalf("hooked TranslatePlural = %q err=%v", got, err)
	}
	if numberCalls != before+1 {
		t.Fatalf("TranslatePlural implicit count hook calls = %d, want %d", numberCalls, before+1)
	}
	before = numberCalls
	if got, err := hooked.TranslatePlural("items", 2, Args{"count": "two"}); err != nil || got != "two items" {
		t.Fatalf("hooked TranslatePlural explicit count = %q err=%v", got, err)
	}
	if numberCalls != before {
		t.Fatalf("explicit count unexpectedly called number hook: %d", numberCalls-before)
	}
	if got, err := hooked.FormatNumber(3); err != nil || got != "N[en-US]:3.00" {
		t.Fatalf("hooked FormatNumber = %q err=%v", got, err)
	}
	if got, err := hooked.FormatDate(when); err != nil || got != "D[en-US]:2026-12-19" {
		t.Fatalf("hooked FormatDate = %q err=%v", got, err)
	}
	if numberCalls == 0 || dateCalls == 0 {
		t.Fatal("hooks were not called")
	}
}

func TestInvalidStoredLocaleAndKeys(t *testing.T) {
	app := newTestApp(t)
	svc, err := New(app, Options{DefaultLocale: "en", InitialLocale: "en-US"})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = svc.Close() }()
	if err := app.Runtime().Store().Set(svc.Slice(), LocaleKey, wenyi.StringValue("bad_tag")); err != nil {
		t.Fatalf("native Set invalid locale: %v", err)
	}
	if _, err := svc.CurrentLocale(); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("CurrentLocale invalid stored value error = %v", err)
	}
	if _, err := svc.Translate("x", nil); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("Translate invalid stored locale error = %v", err)
	}
	if got := svc.T("x", nil); got != "x" {
		t.Fatalf("T with invalid stored locale = %q, want key", got)
	}
	if _, err := svc.PluralCategory(1); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("PluralCategory invalid stored locale error = %v", err)
	}
	if _, err := svc.FormatNumber(1); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("FormatNumber invalid stored locale error = %v", err)
	}
	if _, err := svc.FormatDate(time.Now()); err == nil || !errors.Is(err, ErrInvalidLocale) {
		t.Fatalf("FormatDate invalid stored locale error = %v", err)
	}
	if err := svc.SetLocale("fr-CA"); err != nil {
		t.Fatalf("SetLocale repair: %v", err)
	}
	if locale, err := svc.CurrentLocale(); err != nil || locale != Locale("fr-CA") {
		t.Fatalf("CurrentLocale after repair = %q err=%v", locale, err)
	}

	badKeys := []string{"", ".a", "a.", "a..b"}
	for _, key := range badKeys {
		if _, err := svc.Translate(key, nil); err == nil || !errors.Is(err, ErrInvalidKey) || errors.Is(err, ErrMissingKey) {
			t.Fatalf("Translate(%q) error = %v, want ErrInvalidKey", key, err)
		}
		if _, err := svc.TranslatePlural(key, 1, nil); err == nil || !errors.Is(err, ErrInvalidKey) {
			t.Fatalf("TranslatePlural(%q) error = %v, want ErrInvalidKey", key, err)
		}
		if got := svc.T(key, nil); got != key {
			t.Fatalf("T(%q) = %q, want key", key, got)
		}
	}
}

func containsText(haystack, needle string) bool {
	return strings.Contains(haystack, needle)
}
