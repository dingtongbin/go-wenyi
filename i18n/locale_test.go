// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"math"
	"reflect"
	"testing"
	"time"
)

func TestParseLocaleAndFallbackChain(t *testing.T) {
	valid := []struct {
		input    string
		want     Locale
		language string
		script   string
		region   string
		chain    []Locale
	}{
		{"en", "en", "en", "", "", []Locale{"en"}},
		{"EN_us", "en-US", "en", "", "US", []Locale{"en-US", "en"}},
		{"zh_hans_cn", "zh-Hans-CN", "zh", "Hans", "CN", []Locale{"zh-Hans-CN", "zh-Hans", "zh"}},
		{"sr-latn-rs", "sr-Latn-RS", "sr", "Latn", "RS", []Locale{"sr-Latn-RS", "sr-Latn", "sr"}},
		{"es-419", "es-419", "es", "", "419", []Locale{"es-419", "es"}},
		{"de-CH-1996", "de-CH-1996", "de", "", "CH", []Locale{"de-CH-1996", "de-CH", "de"}},
		{"sl-rozaj-biske", "sl-rozaj-biske", "sl", "", "", []Locale{"sl-rozaj-biske", "sl-rozaj", "sl"}},
		{"fil", "fil", "fil", "", "", []Locale{"fil"}},
		{"abcdef", "abcdef", "abcdef", "", "", []Locale{"abcdef"}},
	}
	for _, tc := range valid {
		locale, err := ParseLocale(tc.input)
		if err != nil {
			t.Fatalf("ParseLocale(%q): %v", tc.input, err)
		}
		if locale != tc.want || locale.String() != string(tc.want) {
			t.Fatalf("ParseLocale(%q) = %q, want %q", tc.input, locale, tc.want)
		}
		if locale.Language() != tc.language || locale.Script() != tc.script || locale.Region() != tc.region {
			t.Fatalf("parts of %q = lang=%q script=%q region=%q", locale, locale.Language(), locale.Script(), locale.Region())
		}
		if chain := locale.FallbackChain(); !reflect.DeepEqual(chain, tc.chain) {
			t.Fatalf("FallbackChain(%q) = %v, want %v", locale, chain, tc.chain)
		}
	}
	if chain := Locale("").FallbackChain(); chain != nil {
		t.Fatalf("FallbackChain(empty) = %v, want nil", chain)
	}

	invalid := []string{
		"", "e", "abcd", "123", "en-", "-en", "en--US", "en-USA",
		"en-u-ca", "en-x-private", "en-US-US", "en-abcde-ABCDE",
		" en-US", "en US", "en-ä", "en-1234-1234", "en-toolongvariant",
	}
	for _, input := range invalid {
		if _, err := ParseLocale(input); err == nil || !errors.Is(err, ErrInvalidLocale) {
			t.Fatalf("ParseLocale(%q) error = %v, want ErrInvalidLocale", input, err)
		}
	}
}

func TestBuiltInPluralRules(t *testing.T) {
	english := EnglishPluralRule{}
	englishCases := []struct {
		n    float64
		want PluralCategory
	}{
		{0, PluralOther},
		{1, PluralOne},
		{-1, PluralOne},
		{1.0, PluralOne},
		{1.5, PluralOther},
		{2, PluralOther},
		{math.NaN(), PluralOther},
		{math.Inf(1), PluralOther},
		{math.Inf(-1), PluralOther},
	}
	for _, tc := range englishCases {
		if got := english.Category(Locale("en-US"), tc.n); got != tc.want {
			t.Fatalf("EnglishPluralRule(%v) = %q, want %q", tc.n, got, tc.want)
		}
	}
	chinese := ChinesePluralRule{}
	chineseCases := []struct {
		n    float64
		want PluralCategory
	}{
		{0, PluralZero},
		{math.Copysign(0, -1), PluralZero},
		{1, PluralOne},
		{-1, PluralOne},
		{2, PluralOther},
		{1.5, PluralOther},
		{math.NaN(), PluralOther},
		{math.Inf(1), PluralOther},
	}
	for _, tc := range chineseCases {
		if got := chinese.Category(Locale("zh-Hans-CN"), tc.n); got != tc.want {
			t.Fatalf("ChinesePluralRule(%v) = %q, want %q", tc.n, got, tc.want)
		}
	}

	if got := (PluralRuleFunc(nil)).Category(Locale("en"), 1); got != PluralOther {
		t.Fatalf("nil PluralRuleFunc = %q, want other", got)
	}
	empty := PluralRuleFunc(func(Locale, float64) PluralCategory { return "" })
	if got := empty.Category(Locale("en"), 1); got != PluralOther {
		t.Fatalf("empty PluralRuleFunc = %q, want other", got)
	}
	custom := PluralRuleFunc(func(locale Locale, n float64) PluralCategory {
		if locale != Locale("ru-RU") || n != 3 {
			return PluralOther
		}
		return PluralFew
	})
	if got := custom.Category(Locale("ru-RU"), 3); got != PluralFew {
		t.Fatalf("custom PluralRuleFunc = %q", got)
	}
}

func TestDefaultNumberAndDateFormat(t *testing.T) {
	numberCases := []struct {
		locale Locale
		value  float64
		want   string
	}{
		{"en-US", 0, "0"},
		{"en-US", 1234567, "1,234,567"},
		{"en-US", -1234.5, "-1,234.5"},
		{"en-US", 999, "999"},
		{"en-US", 1000, "1,000"},
		{"en-US", 0.125, "0.125"},
		{"en-US", math.NaN(), "NaN"},
		{"en-US", math.Inf(1), "Infinity"},
		{"en-US", math.Inf(-1), "-Infinity"},
		{"zh-Hans-CN", 1234567.5, "1,234,567.5"},
		{"de-DE", 1234567.5, "1.234.567,5"},
		{"fr-FR", 1234567.5, "1\u202f234\u202f567,5"},
		{"xx-YY", 1234567.5, "1,234,567.5"},
	}
	for _, tc := range numberCases {
		if got := DefaultNumberFormat(tc.locale, tc.value); got != tc.want {
			t.Fatalf("DefaultNumberFormat(%q, %v) = %q, want %q", tc.locale, tc.value, got, tc.want)
		}
	}
	date := time.Date(2026, time.December, 19, 15, 4, 5, 0, time.UTC)
	dateCases := []struct {
		locale Locale
		want   string
	}{
		{"en-US", "Dec 19, 2026"},
		{"zh-Hans-CN", "2026年12月19日"},
		{"fr-FR", "Dec 19, 2026"},
	}
	for _, tc := range dateCases {
		if got := DefaultDateFormat(tc.locale, date); got != tc.want {
			t.Fatalf("DefaultDateFormat(%q) = %q, want %q", tc.locale, got, tc.want)
		}
	}
}
