// SPDX-License-Identifier: Apache-2.0

package i18n

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"time"
	"unicode"
)

// NumberFormatFunc formats a number for a canonical locale. Hooks must be
// deterministic and must not call back into the service. A nil hook in
// Options selects DefaultNumberFormat.
type NumberFormatFunc func(locale Locale, value float64) string

// DateFormatFunc formats a civil date/time for a canonical locale. The hook
// receives the time value as supplied by the caller; no timezone conversion is
// performed by the service. Hooks must be deterministic and must not call back
// into the service. A nil hook in Options selects DefaultDateFormat.
type DateFormatFunc func(locale Locale, t time.Time) string

// DefaultNumberFormat formats finite numbers with a decimal separator and
// 3-digit grouping for the built-in locale language table: en/zh use "," and
// ".", de uses "." and "," and fr uses U+202F and ",". Other languages fall
// back to the en layout. NaN and infinities format as "NaN", "Infinity" and
// "-Infinity". The fractional part uses the shortest round-trippable decimal
// representation (strconv.FormatFloat with precision -1).
func DefaultNumberFormat(locale Locale, value float64) string {
	if math.IsNaN(value) {
		return "NaN"
	}
	if math.IsInf(value, 1) {
		return "Infinity"
	}
	if math.IsInf(value, -1) {
		return "-Infinity"
	}
	group, decimal := ",", "."
	switch locale.Language() {
	case "de":
		group, decimal = ".", ","
	case "fr":
		group, decimal = "\u202f", ","
	case "zh":
		group, decimal = ",", "."
	}
	negative := math.Signbit(value)
	text := strconv.FormatFloat(math.Abs(value), 'f', -1, 64)
	integer := text
	fraction := ""
	if dot := strings.IndexByte(text, '.'); dot >= 0 {
		integer = text[:dot]
		fraction = text[dot+1:]
	}
	var builder strings.Builder
	if negative {
		builder.WriteByte('-')
	}
	writeGroupedInteger(&builder, integer, group)
	if fraction != "" {
		builder.WriteString(decimal)
		builder.WriteString(fraction)
	}
	return builder.String()
}

func writeGroupedInteger(builder *strings.Builder, digits, separator string) {
	if len(digits) <= 3 {
		builder.WriteString(digits)
		return
	}
	first := len(digits) % 3
	if first == 0 {
		first = 3
	}
	builder.WriteString(digits[:first])
	for index := first; index < len(digits); index += 3 {
		builder.WriteString(separator)
		builder.WriteString(digits[index : index+3])
	}
}

// DefaultDateFormat formats a civil date using the built-in patterns:
// Chinese locales use "2006年1月2日"; all other locales use the English
// "Jan 2, 2006" month-abbreviation pattern. Time and timezone fields are not
// included and no timezone conversion is performed.
func DefaultDateFormat(locale Locale, t time.Time) string {
	if locale.Language() == "zh" {
		return fmt.Sprintf("%d年%d月%d日", t.Year(), int(t.Month()), t.Day())
	}
	months := [...]string{
		"Jan", "Feb", "Mar", "Apr", "May", "Jun",
		"Jul", "Aug", "Sep", "Oct", "Nov", "Dec",
	}
	monthIndex := int(t.Month()) - 1
	month := "Jan"
	if monthIndex >= 0 && monthIndex < len(months) {
		month = months[monthIndex]
	}
	return fmt.Sprintf("%s %d, %d", month, t.Day(), t.Year())
}

func (s *Service) formatNumberFor(locale Locale, value float64) string {
	if s.numberFormat != nil {
		return s.numberFormat(locale, value)
	}
	return DefaultNumberFormat(locale, value)
}

func (s *Service) formatDateFor(locale Locale, t time.Time) string {
	if s.dateFormat != nil {
		return s.dateFormat(locale, t)
	}
	return DefaultDateFormat(locale, t)
}

// Args supplies named interpolation values for Translate and TranslatePlural.
// The map is never mutated by the service.
type Args map[string]any

func (s *Service) formatArg(locale Locale, value any) string {
	switch typed := value.(type) {
	case nil:
		return ""
	case string:
		return typed
	case bool:
		return strconv.FormatBool(typed)
	case int:
		return strconv.Itoa(typed)
	case int8:
		return strconv.FormatInt(int64(typed), 10)
	case int16:
		return strconv.FormatInt(int64(typed), 10)
	case int32:
		return strconv.FormatInt(int64(typed), 10)
	case int64:
		return strconv.FormatInt(typed, 10)
	case uint:
		return strconv.FormatUint(uint64(typed), 10)
	case uint8:
		return strconv.FormatUint(uint64(typed), 10)
	case uint16:
		return strconv.FormatUint(uint64(typed), 10)
	case uint32:
		return strconv.FormatUint(uint64(typed), 10)
	case uint64:
		return strconv.FormatUint(typed, 10)
	case float32:
		return s.formatNumberFor(locale, float64(typed))
	case float64:
		return s.formatNumberFor(locale, typed)
	case time.Time:
		return s.formatDateFor(locale, typed)
	case fmt.Stringer:
		return typed.String()
	default:
		return fmt.Sprint(value)
	}
}

func validPlaceholderName(name string) bool {
	if name == "" {
		return false
	}
	for _, r := range name {
		if r == '{' || r == '}' || unicode.IsSpace(r) {
			return false
		}
	}
	return true
}

func (s *Service) interpolate(locale Locale, template string, args Args) string {
	if !strings.ContainsAny(template, "{}") {
		return template
	}
	var builder strings.Builder
	builder.Grow(len(template))
	for index := 0; index < len(template); {
		c := template[index]
		if c == '{' {
			if index+1 < len(template) && template[index+1] == '{' {
				builder.WriteByte('{')
				index += 2
				continue
			}
			end := index + 1
			for end < len(template) && template[end] != '}' && template[end] != '{' {
				end++
			}
			if end < len(template) && template[end] == '}' && end > index+1 {
				name := template[index+1 : end]
				if validPlaceholderName(name) {
					if value, ok := args[name]; ok {
						builder.WriteString(s.formatArg(locale, value))
						index = end + 1
						continue
					}
				}
				builder.WriteString(template[index : end+1])
				index = end + 1
				continue
			}
			builder.WriteByte('{')
			index++
			continue
		}
		if c == '}' {
			if index+1 < len(template) && template[index+1] == '}' {
				builder.WriteByte('}')
				index += 2
				continue
			}
			builder.WriteByte('}')
			index++
			continue
		}
		builder.WriteByte(c)
		index++
	}
	return builder.String()
}
