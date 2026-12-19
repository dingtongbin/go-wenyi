// SPDX-License-Identifier: Apache-2.0

package i18n

import "math"

// PluralCategory is a cardinal plural category used as a catalog key suffix
// ("<key>.<category>"). Custom rules may return other non-empty strings.
type PluralCategory string

// Common plural categories.
const (
	PluralZero  PluralCategory = "zero"
	PluralOne   PluralCategory = "one"
	PluralTwo   PluralCategory = "two"
	PluralFew   PluralCategory = "few"
	PluralMany  PluralCategory = "many"
	PluralOther PluralCategory = "other"
)

// PluralRule selects a plural category for a locale and numeric count.
// Implementations must be deterministic and should classify non-finite inputs
// as PluralOther.
type PluralRule interface {
	Category(locale Locale, n float64) PluralCategory
}

// PluralRuleFunc adapts a function to PluralRule. A nil function or an empty
// returned category is treated as PluralOther.
type PluralRuleFunc func(locale Locale, n float64) PluralCategory

// Category implements PluralRule.
func (f PluralRuleFunc) Category(locale Locale, n float64) PluralCategory {
	if f == nil {
		return PluralOther
	}
	category := f(locale, n)
	if category == "" {
		return PluralOther
	}
	return category
}

// EnglishPluralRule implements the English one/other cardinal distinction:
// abs(n) == 1 selects one, every other value (including non-finite inputs)
// selects other.
type EnglishPluralRule struct{}

// Category implements PluralRule.
func (EnglishPluralRule) Category(_ Locale, n float64) PluralCategory {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return PluralOther
	}
	if math.Abs(n) == 1 {
		return PluralOne
	}
	return PluralOther
}

// ChinesePluralRule implements a simplified Chinese zero/one/other rule:
// n == 0 selects zero, abs(n) == 1 selects one, and every other value
// (including non-finite inputs) selects other. This deliberately distinguishes
// zero and one for Chinese catalogs; strict CLDR Chinese cardinal data uses
// only "other", which callers can obtain through Options.PluralRules.
type ChinesePluralRule struct{}

// Category implements PluralRule.
func (ChinesePluralRule) Category(_ Locale, n float64) PluralCategory {
	if math.IsNaN(n) || math.IsInf(n, 0) {
		return PluralOther
	}
	if n == 0 {
		return PluralZero
	}
	if math.Abs(n) == 1 {
		return PluralOne
	}
	return PluralOther
}
