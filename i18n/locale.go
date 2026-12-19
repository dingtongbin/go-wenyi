// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"errors"
	"fmt"
	"strings"
)

// Sentinel errors returned by locale, catalog, option, key lookup and file
// operations. Detailed errors wrap these sentinels for errors.Is.
var (
	ErrInvalidLocale  = errors.New("i18n: invalid locale")
	ErrInvalidCatalog = errors.New("i18n: invalid catalog")
	ErrInvalidKey     = errors.New("i18n: invalid message key")
	ErrCatalogIO      = errors.New("i18n: catalog file error")
	ErrMissingKey     = errors.New("i18n: missing message key")
	ErrInvalidOption  = errors.New("i18n: invalid option")
)

// Locale is a canonical BCP47-like locale tag such as "zh-Hans-CN". Use
// ParseLocale to construct a validated canonical value.
type Locale string

func isASCIIAlpha(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) {
			return false
		}
	}
	return true
}

func isASCIIDigit(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if c < '0' || c > '9' {
			return false
		}
	}
	return true
}

func isASCIIAlnum(s string) bool {
	if s == "" {
		return false
	}
	for i := 0; i < len(s); i++ {
		c := s[i]
		if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) {
			return false
		}
	}
	return true
}

// ParseLocale validates and canonicalizes a BCP47-like locale tag. Underscores
// are accepted as segment separators. The supported grammar is
// language[-script][-region][-variant...] where language is 2-3 or 5-8 ASCII
// letters, script is 4 ASCII letters, region is 2 ASCII letters or 3 digits,
// and each variant is 5-8 ASCII alphanumerics or 4 characters starting with a
// digit. Extensions, private-use tags and duplicate variants are rejected.
func ParseLocale(tag string) (Locale, error) {
	if tag == "" {
		return "", fmt.Errorf("%w: locale tag is empty", ErrInvalidLocale)
	}
	normalized := strings.ReplaceAll(tag, "_", "-")
	parts := strings.Split(normalized, "-")
	for _, part := range parts {
		if part == "" {
			return "", fmt.Errorf("%w: %q contains an empty subtag", ErrInvalidLocale, tag)
		}
	}
	language := parts[0]
	if !isASCIIAlpha(language) || !((len(language) >= 2 && len(language) <= 3) || (len(language) >= 5 && len(language) <= 8)) {
		return "", fmt.Errorf("%w: %q has an invalid language subtag", ErrInvalidLocale, tag)
	}
	out := make([]string, 0, len(parts))
	out = append(out, strings.ToLower(language))
	index := 1
	if index < len(parts) && len(parts[index]) == 4 && isASCIIAlpha(parts[index]) {
		script := parts[index]
		out = append(out, strings.ToUpper(script[:1])+strings.ToLower(script[1:]))
		index++
	}
	if index < len(parts) {
		region := parts[index]
		if (len(region) == 2 && isASCIIAlpha(region)) || (len(region) == 3 && isASCIIDigit(region)) {
			out = append(out, strings.ToUpper(region))
			index++
		}
	}
	seenVariants := make(map[string]struct{})
	for ; index < len(parts); index++ {
		variant := parts[index]
		if !isASCIIAlnum(variant) {
			return "", fmt.Errorf("%w: %q has a non-alphanumeric subtag", ErrInvalidLocale, tag)
		}
		valid := (len(variant) >= 5 && len(variant) <= 8) ||
			(len(variant) == 4 && variant[0] >= '0' && variant[0] <= '9')
		if !valid {
			return "", fmt.Errorf("%w: %q contains unsupported subtag %q", ErrInvalidLocale, tag, variant)
		}
		lower := strings.ToLower(variant)
		if _, duplicate := seenVariants[lower]; duplicate {
			return "", fmt.Errorf("%w: %q contains duplicate variant %q", ErrInvalidLocale, tag, variant)
		}
		seenVariants[lower] = struct{}{}
		out = append(out, lower)
	}
	return Locale(strings.Join(out, "-")), nil
}

// String returns the canonical tag text.
func (l Locale) String() string { return string(l) }

// Language returns the primary language subtag.
func (l Locale) Language() string {
	text := string(l)
	if index := strings.IndexByte(text, '-'); index >= 0 {
		return text[:index]
	}
	return text
}

// Script returns the 4-letter script subtag, or "" when absent.
func (l Locale) Script() string {
	parts := strings.Split(string(l), "-")
	if len(parts) >= 2 && len(parts[1]) == 4 && isASCIIAlpha(parts[1]) {
		return parts[1]
	}
	return ""
}

// Region returns the 2-letter or 3-digit region subtag, or "" when absent.
func (l Locale) Region() string {
	parts := strings.Split(string(l), "-")
	index := 1
	if index < len(parts) && len(parts[index]) == 4 && isASCIIAlpha(parts[index]) {
		index++
	}
	if index < len(parts) {
		candidate := parts[index]
		if (len(candidate) == 2 && isASCIIAlpha(candidate)) || (len(candidate) == 3 && isASCIIDigit(candidate)) {
			return candidate
		}
	}
	return ""
}

// FallbackChain returns this locale followed by each subtag truncation:
// zh-Hans-CN -> [zh-Hans-CN, zh-Hans, zh]. The returned slice is a fresh copy.
func (l Locale) FallbackChain() []Locale {
	if l == "" {
		return nil
	}
	parts := strings.Split(string(l), "-")
	chain := make([]Locale, 0, len(parts))
	for count := len(parts); count >= 1; count-- {
		chain = append(chain, Locale(strings.Join(parts[:count], "-")))
	}
	return chain
}
