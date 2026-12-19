// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"fmt"
	"hash/fnv"
	"math"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	// DefaultSliceID is the native AppStore slice ID used by New when no
	// WithSliceID option is given. Slice IDs must be unique per App lifetime;
	// callers sharing an App with custom slices can override it.
	DefaultSliceID uint64 = 0x434F4E4649470001
	// DefaultSliceName is the diagnostic slice name used when no
	// WithSliceName option is given.
	DefaultSliceName = "config"
)

// Kind is the supported configuration field kind. It aliases wenyi.ValueKind
// so field schemas map directly onto native AppStore field descriptors.
type Kind = wenyi.ValueKind

// Supported configuration field kinds.
const (
	KindBool    = wenyi.KindBool
	KindInt64   = wenyi.KindInt64
	KindFloat64 = wenyi.KindFloat64
	KindString  = wenyi.KindString
	KindColor   = wenyi.KindColor
	KindOpaque  = wenyi.KindOpaque
)

// Sentinel errors returned by schema, source and update validation. Errors
// about a specific field are wrapped in *FieldError and preserve these
// sentinels through errors.Is.
var (
	ErrSchema        = errors.New("config: invalid schema")
	ErrUnknownKey    = errors.New("config: unknown key")
	ErrTypeMismatch  = errors.New("config: value kind mismatch")
	ErrInvalidValue  = errors.New("config: invalid value")
	ErrInvalidSource = errors.New("config: invalid source")
	ErrDuplicateKey  = errors.New("config: duplicate key")
)

// FieldError identifies one field-level configuration failure.
type FieldError struct {
	Key   string
	Layer string // "default", "file", "env", "override", "update" or "schema"
	Err   error
}

// Error implements error.
func (e *FieldError) Error() string {
	if e == nil {
		return "<nil>"
	}
	if e.Layer != "" {
		return fmt.Sprintf("config: field %q (%s): %v", e.Key, e.Layer, e.Err)
	}
	return fmt.Sprintf("config: field %q: %v", e.Key, e.Err)
}

// Unwrap returns the underlying validation error.
func (e *FieldError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

func newFieldError(key, layer string, err error) error {
	if err == nil {
		return nil
	}
	return &FieldError{Key: key, Layer: layer, Err: err}
}

func unknownKeyError(key string) error {
	return &FieldError{
		Key:   key,
		Layer: "",
		Err:   fmt.Errorf("%w: %q is not declared by the schema", ErrUnknownKey, key),
	}
}

// Field declares one typed configuration value. Default must carry Key's
// value kind. ID is the optional explicit native AppStore field key; when
// zero, a deterministic FNV-1a 64-bit key derived from Key is used. EnvVar
// overrides the derived environment variable suffix (the configured env
// prefix is still prepended). For KindOpaque fields OpaqueType must be a
// nonzero native opaque type identifier. Validate, when non-nil, runs on the
// owner thread before a value is committed and must be deterministic.
type Field struct {
	Key         string
	Kind        Kind
	Default     wenyi.Value
	ID          uint64
	EnvVar      string
	OpaqueType  uint64
	Validate    func(wenyi.Value) error
	Description string
}

// BoolField declares a bool field with a default.
func BoolField(key string, def bool) Field {
	return Field{Key: key, Kind: KindBool, Default: wenyi.BoolValue(def)}
}

// IntField declares an int64 field with a default.
func IntField(key string, def int64) Field {
	return Field{Key: key, Kind: KindInt64, Default: wenyi.IntValue(def)}
}

// FloatField declares a float64 field with a default. The default must be
// finite; NewSchema rejects NaN and infinities.
func FloatField(key string, def float64) Field {
	return Field{Key: key, Kind: KindFloat64, Default: wenyi.FloatValue(def)}
}

// StringField declares a string field with a default.
func StringField(key string, def string) Field {
	return Field{Key: key, Kind: KindString, Default: wenyi.StringValue(def)}
}

// ColorField declares a color field with a default.
func ColorField(key string, def wenyi.Color) Field {
	return Field{Key: key, Kind: KindColor, Default: wenyi.ColorValue(def)}
}

// OpaqueField declares an opaque byte field with a native type identifier and
// default bytes. The default slice is copied.
func OpaqueField(key string, opaqueType uint64, def []byte) Field {
	cp := append([]byte(nil), def...)
	return Field{
		Key:        key,
		Kind:       KindOpaque,
		Default:    wenyi.OpaqueValue(opaqueType, cp),
		OpaqueType: opaqueType,
	}
}

// WithValidate returns a copy with a custom validation function.
func (f Field) WithValidate(fn func(wenyi.Value) error) Field {
	f.Validate = fn
	return f
}

// WithID returns a copy with an explicit native store key.
func (f Field) WithID(id uint64) Field {
	f.ID = id
	return f
}

// WithEnv returns a copy with an explicit environment variable suffix (the
// configured prefix is still prepended).
func (f Field) WithEnv(name string) Field {
	f.EnvVar = name
	return f
}

// WithDescription returns a copy with diagnostic metadata.
func (f Field) WithDescription(description string) Field {
	f.Description = description
	return f
}

func cloneValue(v wenyi.Value) wenyi.Value {
	if v.Kind == wenyi.KindOpaque && len(v.Opaque) != 0 {
		v.Opaque = append([]byte(nil), v.Opaque...)
	}
	return v
}

func cloneField(f Field) Field {
	f.Default = cloneValue(f.Default)
	return f
}

func kindName(k Kind) string {
	switch k {
	case KindBool:
		return "bool"
	case KindInt64:
		return "int64"
	case KindFloat64:
		return "float64"
	case KindString:
		return "string"
	case KindColor:
		return "color"
	case KindOpaque:
		return "opaque"
	default:
		return fmt.Sprintf("kind(%d)", uint32(k))
	}
}

func supportedKind(k Kind) bool {
	switch k {
	case KindBool, KindInt64, KindFloat64, KindString, KindColor, KindOpaque:
		return true
	default:
		return false
	}
}

func validateFieldKey(key string) error {
	if key == "" {
		return errors.New("key must not be empty")
	}
	if !utf8.ValidString(key) {
		return errors.New("key must be valid UTF-8")
	}
	if len(key) > 4096 {
		return errors.New("key exceeds 4096 bytes")
	}
	return nil
}

func deriveFieldID(key string) (uint64, error) {
	h := fnv.New64a()
	_, _ = h.Write([]byte(key))
	id := h.Sum64()
	if id == 0 || id == wenyi.StoreKeyAny {
		return 0, fmt.Errorf("%w: derived native key for %q is reserved; set Field.ID explicitly", ErrSchema, key)
	}
	return id, nil
}

func callValidator(f Field, v wenyi.Value) (err error) {
	if f.Validate == nil {
		return nil
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("validator panicked: %v", recovered)
		}
	}()
	return f.Validate(cloneValue(v))
}

// validateFieldValue checks value against field kind, kind-specific rules and
// the optional custom validator. It does not copy value.
func validateFieldValue(f Field, v wenyi.Value) error {
	if v.Kind != f.Kind {
		return fmt.Errorf("%w: got %s, want %s", ErrTypeMismatch, kindName(v.Kind), kindName(f.Kind))
	}
	switch f.Kind {
	case KindFloat64:
		if math.IsNaN(v.Float64) || math.IsInf(v.Float64, 0) {
			return fmt.Errorf("%w: float64 value must be finite", ErrInvalidValue)
		}
	case KindOpaque:
		if f.OpaqueType == 0 {
			return fmt.Errorf("%w: opaque field requires a nonzero OpaqueType", ErrSchema)
		}
		if v.TypeID != f.OpaqueType {
			return fmt.Errorf("%w: opaque type ID %d does not match field type %d", ErrTypeMismatch, v.TypeID, f.OpaqueType)
		}
	}
	if f.Validate != nil {
		if err := callValidator(f, v); err != nil {
			return fmt.Errorf("%w: validator: %w", ErrInvalidValue, err)
		}
	}
	return nil
}

func normalizeAndValidate(f Field, v wenyi.Value) (wenyi.Value, error) {
	if err := validateFieldValue(f, v); err != nil {
		return wenyi.Value{}, err
	}
	return cloneValue(v), nil
}

type schemaField struct {
	field Field // normalized: resolved ID, cloned default
}

// Schema is an immutable validated set of configuration fields sorted by
// metadata key. It is safe for concurrent read-only use across services.
type Schema struct {
	fields []schemaField
	byKey  map[string]int
	byID   map[uint64]int
}

// NewSchema validates fields and builds an immutable Schema. Fields are sorted
// by metadata key so evaluation, reload, snapshot and error ordering are
// deterministic regardless of declaration order.
func NewSchema(fields ...Field) (*Schema, error) {
	if len(fields) == 0 {
		return nil, fmt.Errorf("%w: at least one field is required", ErrSchema)
	}
	normalized := make([]schemaField, 0, len(fields))
	seenKeys := make(map[string]struct{}, len(fields))
	seenIDs := make(map[uint64]string, len(fields))
	for _, raw := range fields {
		key := raw.Key
		if err := validateFieldKey(key); err != nil {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: %v", ErrSchema, err))
		}
		if _, dup := seenKeys[key]; dup {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: field key is declared twice", ErrSchema))
		}
		seenKeys[key] = struct{}{}
		if !supportedKind(raw.Kind) {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: unsupported field kind %s", ErrSchema, kindName(raw.Kind)))
		}
		if raw.Kind == KindOpaque {
			if raw.OpaqueType == 0 {
				return nil, newFieldError(key, "schema", fmt.Errorf("%w: opaque field requires a nonzero OpaqueType", ErrSchema))
			}
		} else if raw.OpaqueType != 0 {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: OpaqueType is only valid for opaque fields", ErrSchema))
		}
		id := raw.ID
		if id == 0 {
			derived, err := deriveFieldID(key)
			if err != nil {
				return nil, newFieldError(key, "schema", err)
			}
			id = derived
		} else if id == wenyi.StoreKeyAny {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: native store key must not be WY_STORE_KEY_ANY", ErrSchema))
		}
		if other, dup := seenIDs[id]; dup {
			return nil, newFieldError(key, "schema", fmt.Errorf("%w: native store key %d is already used by %q", ErrSchema, id, other))
		}
		seenIDs[id] = key

		field := cloneField(raw)
		field.ID = id
		defaultValue, err := normalizeAndValidate(field, field.Default)
		if err != nil {
			return nil, newFieldError(key, "default", fmt.Errorf("%w: %w", ErrSchema, err))
		}
		field.Default = defaultValue
		normalized = append(normalized, schemaField{field: field})
	}
	sort.Slice(normalized, func(i, j int) bool {
		return normalized[i].field.Key < normalized[j].field.Key
	})
	schema := &Schema{
		fields: normalized,
		byKey:  make(map[string]int, len(normalized)),
		byID:   make(map[uint64]int, len(normalized)),
	}
	for i := range normalized {
		schema.byKey[normalized[i].field.Key] = i
		schema.byID[normalized[i].field.ID] = i
	}
	return schema, nil
}

// Len returns the number of declared fields.
func (s *Schema) Len() int {
	if s == nil {
		return 0
	}
	return len(s.fields)
}

// Keys returns the sorted metadata keys.
func (s *Schema) Keys() []string {
	if s == nil {
		return nil
	}
	keys := make([]string, len(s.fields))
	for i := range s.fields {
		keys[i] = s.fields[i].field.Key
	}
	return keys
}

// Fields returns a sorted copy of the normalized fields, including resolved
// native IDs and copied defaults.
func (s *Schema) Fields() []Field {
	if s == nil {
		return nil
	}
	out := make([]Field, len(s.fields))
	for i := range s.fields {
		out[i] = cloneField(s.fields[i].field)
	}
	return out
}

// Field returns a copy of one normalized field.
func (s *Schema) Field(key string) (Field, bool) {
	sf, ok := s.lookup(key)
	if !ok {
		return Field{}, false
	}
	return cloneField(sf.field), true
}

// StoreKey returns the resolved native AppStore key for a metadata key.
func (s *Schema) StoreKey(key string) (uint64, bool) {
	sf, ok := s.lookup(key)
	if !ok {
		return 0, false
	}
	return sf.field.ID, true
}

func (s *Schema) lookup(key string) (*schemaField, bool) {
	if s == nil {
		return nil, false
	}
	index, ok := s.byKey[key]
	if !ok {
		return nil, false
	}
	return &s.fields[index], true
}

func (s *Schema) lookupID(id uint64) (*schemaField, bool) {
	if s == nil {
		return nil, false
	}
	index, ok := s.byID[id]
	if !ok {
		return nil, false
	}
	return &s.fields[index], true
}

func (s *Schema) sortedFields() []schemaField {
	if s == nil {
		return nil
	}
	return s.fields
}

// envVarName computes the environment variable name for a field. An explicit
// Field.EnvVar is used as the suffix; otherwise the metadata key is upper-cased
// (ASCII) with '.', '-' and '/' replaced by '_'. The prefix is always prepended.
func envVarName(f Field, prefix string) string {
	suffix := f.EnvVar
	if suffix == "" {
		var b strings.Builder
		b.Grow(len(f.Key))
		for i := 0; i < len(f.Key); i++ {
			c := f.Key[i]
			switch {
			case c >= 'a' && c <= 'z':
				b.WriteByte(c - 'a' + 'A')
			case (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '_':
				b.WriteByte(c)
			case c == '.' || c == '-' || c == '/':
				b.WriteByte('_')
			default:
				b.WriteByte(c)
			}
		}
		suffix = b.String()
	}
	return prefix + suffix
}
