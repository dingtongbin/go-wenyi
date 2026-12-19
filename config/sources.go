// SPDX-License-Identifier: Apache-2.0

package config

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"sort"
	"strconv"
	"unicode/utf8"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Sources configures the ordered configuration layers above schema defaults.
// Values are merged in ascending precedence: defaults < File < Env/EnvLookup <
// Overrides. Env and EnvLookup are mutually exclusive. Env is copied at
// construction; EnvLookup is invoked for each field on every load/reload so a
// caller can pass os.LookupEnv for live environment inspection. Overrides are
// keyed by field metadata key and copied at construction.
type Sources struct {
	File      string
	Env       map[string]string
	EnvPrefix string
	EnvLookup func(name string) (string, bool)
	Overrides map[string]wenyi.Value
}

type copiedSources struct {
	file      string
	env       map[string]string
	envPrefix string
	envLookup func(string) (string, bool)
	overrides map[string]wenyi.Value
}

func copySources(s Sources) (copiedSources, error) {
	if s.Env != nil && s.EnvLookup != nil {
		return copiedSources{}, fmt.Errorf("%w: Sources.Env and Sources.EnvLookup are mutually exclusive", ErrInvalidSource)
	}
	out := copiedSources{
		file:      s.File,
		envPrefix: s.EnvPrefix,
		envLookup: s.EnvLookup,
	}
	if s.Env != nil {
		out.env = make(map[string]string, len(s.Env))
		for key, value := range s.Env {
			out.env[key] = value
		}
	}
	if s.Overrides != nil {
		out.overrides = make(map[string]wenyi.Value, len(s.Overrides))
		for key, value := range s.Overrides {
			out.overrides[key] = cloneValue(value)
		}
	}
	return out, nil
}

// resolveSources evaluates every configured layer into schema field order.
// Every provided layer value is parsed and validated even when a higher layer
// overrides it, so a malformed lower layer is never silently hidden.
func (c *Config) resolveSources() ([]wenyi.Value, error) {
	fields := c.schema.sortedFields()
	values := make([]wenyi.Value, len(fields))
	for i := range fields {
		values[i] = cloneValue(fields[i].field.Default)
	}
	if c.sources.file != "" {
		fileValues, err := loadJSONConfigFile(c.schema, c.sources.file)
		if err != nil {
			return nil, err
		}
		for i := range fields {
			if value, ok := fileValues[fields[i].field.Key]; ok {
				values[i] = value
			}
		}
	}
	for i := range fields {
		field := fields[i].field
		name := envVarName(field, c.sources.envPrefix)
		var raw string
		var ok bool
		if c.sources.envLookup != nil {
			raw, ok = c.sources.envLookup(name)
		} else if c.sources.env != nil {
			raw, ok = c.sources.env[name]
		}
		if !ok {
			continue
		}
		value, err := parseEnvValue(field, raw)
		if err != nil {
			return nil, newFieldError(field.Key, "env", fmt.Errorf("env %s: %w", name, err))
		}
		values[i] = value
	}
	if len(c.sources.overrides) != 0 {
		overrideKeys := make([]string, 0, len(c.sources.overrides))
		for key := range c.sources.overrides {
			overrideKeys = append(overrideKeys, key)
		}
		sort.Strings(overrideKeys)
		for _, key := range overrideKeys {
			if _, ok := c.schema.lookup(key); !ok {
				return nil, newFieldError(key, "override", fmt.Errorf("%w: %q is not declared by the schema", ErrUnknownKey, key))
			}
		}
		for i := range fields {
			field := fields[i].field
			value, ok := c.sources.overrides[field.Key]
			if !ok {
				continue
			}
			normalized, err := normalizeAndValidate(field, value)
			if err != nil {
				return nil, newFieldError(field.Key, "override", err)
			}
			values[i] = normalized
		}
	}
	return values, nil
}

func loadJSONConfigFile(schema *Schema, path string) (map[string]wenyi.Value, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w: file %q: %w", ErrInvalidSource, path, err)
	}
	values, err := parseJSONConfig(schema, data)
	if err != nil {
		return nil, fmt.Errorf("%w: file %q: %w", ErrInvalidSource, path, err)
	}
	return values, nil
}

// parseJSONConfig accepts a single flat JSON object keyed by metadata key.
// Duplicate keys, unknown keys, nested objects/arrays and trailing data are
// rejected; keys are resolved in sorted order for deterministic diagnostics.
func parseJSONConfig(schema *Schema, data []byte) (map[string]wenyi.Value, error) {
	if !utf8.Valid(data) {
		return nil, fmt.Errorf("%w: file is not valid UTF-8", ErrInvalidSource)
	}
	decoder := json.NewDecoder(bytes.NewReader(data))
	token, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: invalid JSON: %v", ErrInvalidSource, err)
	}
	if delim, ok := token.(json.Delim); !ok || delim != '{' {
		return nil, fmt.Errorf("%w: top-level JSON value must be an object", ErrInvalidSource)
	}
	rawFields := make(map[string]json.RawMessage)
	rawKeys := make([]string, 0)
	for decoder.More() {
		keyToken, err := decoder.Token()
		if err != nil {
			return nil, fmt.Errorf("%w: invalid JSON object key: %v", ErrInvalidSource, err)
		}
		key, ok := keyToken.(string)
		if !ok {
			return nil, fmt.Errorf("%w: JSON object key is not a string", ErrInvalidSource)
		}
		if _, duplicate := rawFields[key]; duplicate {
			return nil, fmt.Errorf("%w: duplicate JSON key %q", ErrInvalidSource, key)
		}
		var raw json.RawMessage
		if err := decoder.Decode(&raw); err != nil {
			return nil, fmt.Errorf("%w: invalid JSON value for %q: %v", ErrInvalidSource, key, err)
		}
		rawFields[key] = raw
		rawKeys = append(rawKeys, key)
	}
	endToken, err := decoder.Token()
	if err != nil {
		return nil, fmt.Errorf("%w: invalid JSON object terminator: %v", ErrInvalidSource, err)
	}
	if delim, ok := endToken.(json.Delim); !ok || delim != '}' {
		return nil, fmt.Errorf("%w: invalid JSON object terminator", ErrInvalidSource)
	}
	if extra, err := decoder.Token(); !errors.Is(err, io.EOF) {
		if err != nil {
			return nil, fmt.Errorf("%w: trailing JSON data: %v", ErrInvalidSource, err)
		}
		return nil, fmt.Errorf("%w: trailing JSON data after top-level object: %v", ErrInvalidSource, extra)
	}

	sort.Strings(rawKeys)
	for _, key := range rawKeys {
		if _, ok := schema.lookup(key); !ok {
			return nil, newFieldError(key, "file", fmt.Errorf("%w: %q is not declared by the schema", ErrUnknownKey, key))
		}
	}
	out := make(map[string]wenyi.Value, len(rawFields))
	for _, sf := range schema.sortedFields() {
		raw, ok := rawFields[sf.field.Key]
		if !ok {
			continue
		}
		value, err := parseJSONFieldValue(sf.field, raw)
		if err != nil {
			return nil, newFieldError(sf.field.Key, "file", err)
		}
		out[sf.field.Key] = value
	}
	return out, nil
}

func jsonValueTypeName(value any) string {
	switch value.(type) {
	case nil:
		return "null"
	case bool:
		return "bool"
	case json.Number:
		return "number"
	case string:
		return "string"
	case []any:
		return "array"
	case map[string]any:
		return "object"
	default:
		return fmt.Sprintf("%T", value)
	}
}

func parseJSONFieldValue(f Field, raw json.RawMessage) (wenyi.Value, error) {
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	var decoded any
	if err := decoder.Decode(&decoded); err != nil {
		return wenyi.Value{}, fmt.Errorf("%w: invalid JSON value: %v", ErrInvalidValue, err)
	}
	switch f.Kind {
	case KindBool:
		value, ok := decoded.(bool)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON bool, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		return normalizeAndValidate(f, wenyi.BoolValue(value))
	case KindInt64:
		number, ok := decoded.(json.Number)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON integer, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		value, err := strconv.ParseInt(number.String(), 10, 64)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: %q is not a 64-bit integer", ErrInvalidValue, number.String())
		}
		return normalizeAndValidate(f, wenyi.IntValue(value))
	case KindFloat64:
		number, ok := decoded.(json.Number)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON number, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		value, err := strconv.ParseFloat(number.String(), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return wenyi.Value{}, fmt.Errorf("%w: %q is not a finite float64", ErrInvalidValue, number.String())
		}
		return normalizeAndValidate(f, wenyi.FloatValue(value))
	case KindString:
		value, ok := decoded.(string)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON string, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		return normalizeAndValidate(f, wenyi.StringValue(value))
	case KindColor:
		text, ok := decoded.(string)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON color string, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		color, err := parseHexColor(text)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: %v", ErrInvalidValue, err)
		}
		return normalizeAndValidate(f, wenyi.ColorValue(color))
	case KindOpaque:
		text, ok := decoded.(string)
		if !ok {
			return wenyi.Value{}, fmt.Errorf("%w: expected JSON base64 string, got %s", ErrInvalidValue, jsonValueTypeName(decoded))
		}
		data, err := base64.StdEncoding.DecodeString(text)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: invalid base64 payload: %v", ErrInvalidValue, err)
		}
		return normalizeAndValidate(f, wenyi.OpaqueValue(f.OpaqueType, data))
	default:
		return wenyi.Value{}, fmt.Errorf("%w: unsupported field kind %s", ErrSchema, kindName(f.Kind))
	}
}

func parseEnvValue(f Field, raw string) (wenyi.Value, error) {
	var value wenyi.Value
	switch f.Kind {
	case KindBool:
		parsed, err := strconv.ParseBool(raw)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: %q is not a bool", ErrInvalidValue, raw)
		}
		value = wenyi.BoolValue(parsed)
	case KindInt64:
		parsed, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: %q is not an int64", ErrInvalidValue, raw)
		}
		value = wenyi.IntValue(parsed)
	case KindFloat64:
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return wenyi.Value{}, fmt.Errorf("%w: %q is not a finite float64", ErrInvalidValue, raw)
		}
		value = wenyi.FloatValue(parsed)
	case KindString:
		value = wenyi.StringValue(raw)
	case KindColor:
		color, err := parseHexColor(raw)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: %v", ErrInvalidValue, err)
		}
		value = wenyi.ColorValue(color)
	case KindOpaque:
		data, err := base64.StdEncoding.DecodeString(raw)
		if err != nil {
			return wenyi.Value{}, fmt.Errorf("%w: invalid base64 payload: %v", ErrInvalidValue, err)
		}
		value = wenyi.OpaqueValue(f.OpaqueType, data)
	default:
		return wenyi.Value{}, fmt.Errorf("%w: unsupported field kind %s", ErrSchema, kindName(f.Kind))
	}
	return normalizeAndValidate(f, value)
}

func parseHexColor(text string) (wenyi.Color, error) {
	if len(text) != 7 && len(text) != 9 {
		return wenyi.Color{}, errors.New("color must be #RRGGBB or #RRGGBBAA")
	}
	if text[0] != '#' {
		return wenyi.Color{}, errors.New("color must start with '#'")
	}
	for i := 1; i < len(text); i++ {
		c := text[i]
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return wenyi.Color{}, fmt.Errorf("invalid hex digit %q in color", c)
		}
	}
	return wenyi.HexColor(text), nil
}
