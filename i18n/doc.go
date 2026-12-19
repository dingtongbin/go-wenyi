// SPDX-License-Identifier: Apache-2.0

// Package i18n implements an optional Go-side locale-aware message service
// built on the public wenyi application runtime Store.
//
// Translation catalogs, app formatting and product locale policy are outside
// the wenyi core C ABI (docs/APP_FRAMEWORK.md §5). This package adds no native
// symbols: the active locale is stored as a field of one application-scoped
// native AppStore slice through the public wenyi.Runtime Store API, locale
// switches commit in one native transaction, native property bindings can
// observe the locale directly, and subscriptions are native store
// subscriptions on the locale key.
//
// A Service is owned per App and per Service value. There is no package-global
// current locale. Translation, locale, formatting, binding and subscription
// methods touch the native store on the owner thread and return
// WY_ERR_WRONG_THREAD from other goroutines (or WY_ERR_INVALID_HANDLE after
// Close/App.Close). BindLocale goes through wenyi.Store.BindSlice's
// Element.Valid precheck, which reports an element wrapper used off the owner
// thread as WY_ERR_INVALID_HANDLE. Catalog loading also verifies native
// owner-thread/liveness before mutating the Go catalog table, so every
// mutating method follows the same owner-thread rule.
//
// # Locales and fallback
//
// Locale tags are a BCP47-like subset: language[-script][-region][-variant...]
// with ASCII-only subtags; '_' is accepted and normalized to '-'. Canonical
// casing is language lower-case, script Titlecase, region UPPER-case and
// variants lower-case. Extensions, private-use singleton subtags,
// grandfathered tags and duplicate variants are rejected. Fallback uses
// deterministic subtag truncation (zh-Hans-CN -> zh-Hans -> zh), followed by
// the configured default locale chain with duplicates removed.
//
// # Catalogs and interpolation
//
// Catalogs are loaded from flat or nested Go maps and from flat or nested JSON
// objects (stdlib encoding/json only). Nested objects are flattened with '.'
// separators; keys must be non-empty dotted segments. Duplicate JSON keys,
// flattened key collisions, non-string leaves, arrays and trailing data are
// errors; a failed load leaves the previous catalog for that locale intact.
//
// Messages interpolate named arguments written as {name}. Doubled braces
// escape literal braces ({{ -> {, }} -> }). Missing arguments, empty
// placeholders {}, unmatched braces and malformed placeholders are preserved
// literally; no interpolation error or panic occurs. Arguments that are
// float values are formatted with the service number hook/default formatter,
// time.Time arguments with the date hook/default formatter, strings are
// inserted verbatim, nil becomes empty text, and other values use their
// String method or fmt.Sprint. Callback hooks must be deterministic and must
// not call back into the service.
//
// # Pluralization
//
// Plural forms are catalog keys with a category suffix:
//
//	items.count.one / items.count.other
//
// TranslatePlural selects a category with the active locale's PluralRule, then
// tries "<key>.<category>" and "<key>.other" in each fallback locale in order
// (category lookup precedes fallback to another locale's other form). A
// plural missing key returns the policy fallback text and a *MissingKeyError
// carrying the deterministic tried locale chain and category. The implicit
// "count" argument is supplied as locale-formatted number text unless args
// already contains "count". Built-in rules are English (abs(n)==1 -> one,
// else other) and a simplified Chinese rule (0 -> zero, abs(n)==1 -> one, else
// other); the Chinese rule is intentionally convenient for zero/one/other
// catalogs and is not a full CLDR cardinal rule set. Custom PluralRule values
// can be configured per canonical locale tag or language tag in Options.
// Non-finite plural inputs select "other" in the built-in rules. Unknown
// languages fall back to the English one/other rule unless a custom rule is
// configured.
//
// # Formatting scope
//
// Built-in number formatting is stdlib-only: ICU grouping/decimal separators
// are provided for en/zh (group ",", decimal "."), de (group ".", decimal
// ",") and fr (group U+202F narrow no-break space, decimal ","), with other
// languages falling back to the en layout. Built-in date formatting provides
// English ("Jan 2, 2006") and Chinese ("2006年1月2日") civil-date patterns;
// other languages fall back to the English pattern. Time zones are not
// converted. Supply NumberFormat and DateFormat hooks for full locale data.
//
// # Missing keys and diagnostics
//
// MissingPolicy controls fallback text: MissingReturnKey returns the requested
// message key and MissingReturnEmpty returns "". Translate and TranslatePlural
// always return a *MissingKeyError for a key absent from every fallback
// catalog; errors.Is(err, ErrMissingKey) succeeds and the error records the
// key, plural category (when applicable), active locale, deterministic tried
// chain, policy and fallback text. T/TPlural are UI conveniences that return
// the policy fallback text for missing keys and the message key for runtime
// errors; use Translate/TranslatePlural when errors or diagnostics matter.
package i18n
