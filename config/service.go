// SPDX-License-Identifier: Apache-2.0

package config

import (
	"errors"
	"fmt"
	"sync"
	"sync/atomic"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Option configures a Config service's native Store slice identity.
type Option func(*serviceOptions)

type serviceOptions struct {
	sliceID   uint64
	sliceName string
}

// WithSliceID overrides the native AppStore slice ID. Zero selects
// DefaultSliceID. Slice IDs must be unique for the lifetime of one App.
func WithSliceID(id uint64) Option {
	return func(options *serviceOptions) { options.sliceID = id }
}

// WithSliceName overrides the diagnostic slice name. An empty name selects
// DefaultSliceName.
func WithSliceName(name string) Option {
	return func(options *serviceOptions) { options.sliceName = name }
}

// Config is a typed application configuration service whose live values are
// the fields of one application-scoped native AppStore slice. It is owned per
// App and owner-thread confined for all native operations. The zero value is
// invalid; obtain a Config from New or NewWithSources.
type Config struct {
	store   *wenyi.StoreAPI
	slice   wenyi.StoreSlice
	sliceID uint64
	schema  *Schema
	sources copiedSources

	closed  atomic.Bool
	closeMu sync.Mutex
}

// Update is one keyed configuration value passed to Apply.
type Update struct {
	Key   string
	Value wenyi.Value
}

// New creates a Config service initialized from schema defaults only, using
// the default native slice ID and name. It is equivalent to
// NewWithSources(app, schema, Sources{}, opts...).
func New(app *wenyi.App, schema *Schema, opts ...Option) (*Config, error) {
	return NewWithSources(app, schema, Sources{}, opts...)
}

// NewWithSources creates a Config service, evaluates the ordered source
// layers (defaults < file < env < overrides), validates the result, registers
// the native AppStore slice and commits the initial values atomically.
//
// Source parsing and validation happen before any native slice is created, so
// a failed construction leaves no slice behind. All native setup uses coarse
// Store calls; the slice ID must be free in the App.
func NewWithSources(app *wenyi.App, schema *Schema, sources Sources, opts ...Option) (*Config, error) {
	if schema == nil {
		return nil, fmt.Errorf("%w: schema is nil", ErrSchema)
	}
	if app == nil {
		return nil, &wenyi.Error{Op: "Config.New", Status: wenyi.StatusInvalidHandle, Message: "app is nil"}
	}
	runtime := app.Runtime()
	if runtime == nil || runtime.Store() == nil {
		return nil, &wenyi.Error{Op: "Config.New", Status: wenyi.StatusInvalidHandle, Message: "application runtime is not live"}
	}
	// Info performs an owner-thread/liveness check on the native runtime
	// before any source file is read or native slice is registered.
	if _, err := runtime.Info(); err != nil {
		return nil, err
	}
	copied, err := copySources(sources)
	if err != nil {
		return nil, err
	}
	settings := serviceOptions{sliceID: DefaultSliceID, sliceName: DefaultSliceName}
	for _, option := range opts {
		if option != nil {
			option(&settings)
		}
	}
	if settings.sliceID == 0 {
		settings.sliceID = DefaultSliceID
	}
	if settings.sliceName == "" {
		settings.sliceName = DefaultSliceName
	}
	store := runtime.Store()
	cfg := &Config{
		store:   store,
		sliceID: settings.sliceID,
		schema:  schema,
		sources: copied,
	}
	values, err := cfg.resolveSources()
	if err != nil {
		return nil, err
	}
	fields := make([]wenyi.FieldSpec, len(schema.fields))
	for i := range schema.fields {
		field := schema.fields[i].field
		fields[i] = wenyi.FieldSpec{Key: field.ID, Kind: field.Kind, Name: field.Key}
	}
	slice, err := store.CreateSlice(wenyi.SliceDesc{
		ID:     settings.sliceID,
		Scope:  wenyi.StoreScopeApp,
		Name:   settings.sliceName,
		Fields: fields,
	})
	if err != nil {
		return nil, err
	}
	if err := store.Transaction(func(tx *wenyi.StoreTx) error {
		for i := range schema.fields {
			field := schema.fields[i].field
			if err := tx.Set(slice, field.ID, values[i]); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		_ = store.DestroySlice(slice)
		return nil, err
	}
	cfg.slice = slice
	return cfg, nil
}

func (c *Config) ready(op string) error {
	if c == nil {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "config service is not initialized"}
	}
	if c.closed.Load() {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "config service is closed"}
	}
	if c.store == nil || c.slice == 0 || c.schema == nil {
		return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidHandle, Message: "config service is not initialized"}
	}
	return nil
}

func errorStatus(err error) wenyi.Status {
	var structured *wenyi.Error
	if errors.As(err, &structured) {
		return structured.Status
	}
	var runtimeErr wenyi.RuntimeError
	if errors.As(err, &runtimeErr) {
		return runtimeErr.Status
	}
	return wenyi.StatusInvalidState
}

// Schema returns the immutable schema backing this service.
func (c *Config) Schema() *Schema {
	if c == nil {
		return nil
	}
	return c.schema
}

// Slice returns the native AppStore slice handle holding the live values. The
// handle is owned by this service and becomes stale after Close or App.Close.
func (c *Config) Slice() wenyi.StoreSlice {
	if c == nil {
		return 0
	}
	return c.slice
}

// SliceID returns the configured native slice ID.
func (c *Config) SliceID() uint64 {
	if c == nil {
		return 0
	}
	return c.sliceID
}

// StoreKey returns the native AppStore key for one metadata key. It verifies
// that the service slice is still live on the owner thread.
func (c *Config) StoreKey(key string) (uint64, error) {
	if err := c.ready("Config.StoreKey"); err != nil {
		return 0, err
	}
	field, ok := c.schema.lookup(key)
	if !ok {
		return 0, unknownKeyError(key)
	}
	if _, err := c.store.Contains(c.slice, field.field.ID); err != nil {
		return 0, err
	}
	return field.field.ID, nil
}

func (c *Config) getByField(field *schemaField) (wenyi.Value, error) {
	value, err := c.store.Get(c.slice, field.field.ID)
	if err != nil {
		return wenyi.Value{}, err
	}
	if value.Kind != field.field.Kind {
		return wenyi.Value{}, newFieldError(field.field.Key, "", fmt.Errorf(
			"%w: stored value has kind %s, want %s", ErrTypeMismatch, kindName(value.Kind), kindName(field.field.Kind)))
	}
	if field.field.Kind == KindOpaque && value.TypeID != field.field.OpaqueType {
		return wenyi.Value{}, newFieldError(field.field.Key, "", fmt.Errorf(
			"%w: stored opaque type ID %d does not match field type %d", ErrTypeMismatch, value.TypeID, field.field.OpaqueType))
	}
	return cloneValue(value), nil
}

// Get reads the live typed value from the native store.
func (c *Config) Get(key string) (wenyi.Value, error) {
	if err := c.ready("Config.Get"); err != nil {
		return wenyi.Value{}, err
	}
	field, ok := c.schema.lookup(key)
	if !ok {
		return wenyi.Value{}, unknownKeyError(key)
	}
	return c.getByField(field)
}

func (c *Config) typedValue(op, key string, want Kind) (wenyi.Value, error) {
	if err := c.ready(op); err != nil {
		return wenyi.Value{}, err
	}
	value, err := c.Get(key)
	if err != nil {
		return wenyi.Value{}, err
	}
	if value.Kind != want {
		return wenyi.Value{}, newFieldError(key, "", fmt.Errorf(
			"%w: field is %s, not %s", ErrTypeMismatch, kindName(value.Kind), kindName(want)))
	}
	return value, nil
}

// Bool reads a bool field.
func (c *Config) Bool(key string) (bool, error) {
	value, err := c.typedValue("Config.Bool", key, KindBool)
	if err != nil {
		return false, err
	}
	return value.Bool, nil
}

// Int64 reads an int64 field.
func (c *Config) Int64(key string) (int64, error) {
	value, err := c.typedValue("Config.Int64", key, KindInt64)
	if err != nil {
		return 0, err
	}
	return value.Int64, nil
}

// Float64 reads a float64 field.
func (c *Config) Float64(key string) (float64, error) {
	value, err := c.typedValue("Config.Float64", key, KindFloat64)
	if err != nil {
		return 0, err
	}
	return value.Float64, nil
}

// String reads a string field.
func (c *Config) String(key string) (string, error) {
	value, err := c.typedValue("Config.String", key, KindString)
	if err != nil {
		return "", err
	}
	return value.String, nil
}

// Color reads a color field.
func (c *Config) Color(key string) (wenyi.Color, error) {
	value, err := c.typedValue("Config.Color", key, KindColor)
	if err != nil {
		return wenyi.Color{}, err
	}
	return value.Color, nil
}

// Opaque reads opaque bytes. The returned slice is a fresh copy.
func (c *Config) Opaque(key string) ([]byte, error) {
	value, err := c.typedValue("Config.Opaque", key, KindOpaque)
	if err != nil {
		return nil, err
	}
	return append([]byte(nil), value.Opaque...), nil
}

// Snapshot reads every declared field from the native store into a fresh map
// keyed by metadata key. Values are Go-owned copies. Because the store is
// owner-thread confined and callbacks cannot mutate it, the snapshot is
// consistent for the calling goroutine.
func (c *Config) Snapshot() (map[string]wenyi.Value, error) {
	if err := c.ready("Config.Snapshot"); err != nil {
		return nil, err
	}
	out := make(map[string]wenyi.Value, len(c.schema.fields))
	for i := range c.schema.fields {
		field := &c.schema.fields[i]
		value, err := c.getByField(field)
		if err != nil {
			return nil, err
		}
		out[field.field.Key] = value
	}
	return out, nil
}

// Set validates one value and writes it to the native store. A native no-op
// (setting the same value) dispatches no notification. If called from inside a
// store notification callback, the native store rejects the mutation with
// WY_ERR_REENTRANT.
func (c *Config) Set(key string, value wenyi.Value) error {
	if err := c.ready("Config.Set"); err != nil {
		return err
	}
	field, ok := c.schema.lookup(key)
	if !ok {
		return unknownKeyError(key)
	}
	normalized, err := normalizeAndValidate(field.field, value)
	if err != nil {
		return newFieldError(key, "update", err)
	}
	return c.store.Set(c.slice, field.field.ID, normalized)
}

// Apply validates every update before touching the native store and then
// commits all writes in one native transaction. A validation error, native
// failure or duplicate key leaves all values unchanged and dispatches no
// notification.
func (c *Config) Apply(updates ...Update) error {
	if err := c.ready("Config.Apply"); err != nil {
		return err
	}
	if len(updates) == 0 {
		// Still run an empty native transaction so owner-thread and service
		// liveness rules hold for a no-op Apply.
		return c.store.Transaction(func(*wenyi.StoreTx) error { return nil })
	}
	type preparedUpdate struct {
		field *schemaField
		value wenyi.Value
	}
	prepared := make([]preparedUpdate, len(updates))
	seen := make(map[string]int, len(updates))
	for index, update := range updates {
		field, ok := c.schema.lookup(update.Key)
		if !ok {
			return unknownKeyError(update.Key)
		}
		if previous, duplicate := seen[update.Key]; duplicate {
			return newFieldError(update.Key, "update", fmt.Errorf(
				"%w: key is updated twice (updates %d and %d)", ErrDuplicateKey, previous, index))
		}
		seen[update.Key] = index
		normalized, err := normalizeAndValidate(field.field, update.Value)
		if err != nil {
			return newFieldError(update.Key, "update", err)
		}
		prepared[index] = preparedUpdate{field: field, value: normalized}
	}
	return c.store.Transaction(func(tx *wenyi.StoreTx) error {
		for _, item := range prepared {
			if err := tx.Set(c.slice, item.field.field.ID, item.value); err != nil {
				return err
			}
		}
		return nil
	})
}

// Tx is the transaction view passed to Config.Update. Writes are immediately
// visible to reads inside the callback and are rolled back atomically if the
// callback returns an error or panics.
type Tx struct {
	cfg *Config
	tx  *wenyi.StoreTx
}

// Set validates and writes one field inside the active transaction.
func (t *Tx) Set(key string, value wenyi.Value) error {
	if t == nil || t.cfg == nil || t.tx == nil {
		return &wenyi.Error{Op: "Config.Tx.Set", Status: wenyi.StatusInvalidState, Message: "config transaction is not active"}
	}
	if err := t.cfg.ready("Config.Tx.Set"); err != nil {
		return err
	}
	field, ok := t.cfg.schema.lookup(key)
	if !ok {
		return unknownKeyError(key)
	}
	normalized, err := normalizeAndValidate(field.field, value)
	if err != nil {
		return newFieldError(key, "update", err)
	}
	return t.tx.Set(t.cfg.slice, field.field.ID, normalized)
}

// Get reads one field inside the active transaction, observing earlier writes
// made through the same transaction.
func (t *Tx) Get(key string) (wenyi.Value, error) {
	if t == nil || t.cfg == nil || t.tx == nil {
		return wenyi.Value{}, &wenyi.Error{Op: "Config.Tx.Get", Status: wenyi.StatusInvalidState, Message: "config transaction is not active"}
	}
	if err := t.cfg.ready("Config.Tx.Get"); err != nil {
		return wenyi.Value{}, err
	}
	field, ok := t.cfg.schema.lookup(key)
	if !ok {
		return wenyi.Value{}, unknownKeyError(key)
	}
	return t.cfg.getByField(field)
}

// Update runs fn inside one native Store transaction and commits once. An
// error or panic rolls back every mutation and dispatches no notification.
func (c *Config) Update(fn func(tx *Tx) error) error {
	if err := c.ready("Config.Update"); err != nil {
		return err
	}
	if fn == nil {
		return &wenyi.Error{Op: "Config.Update", Status: wenyi.StatusInvalidArgument, Message: "update callback is nil"}
	}
	return c.store.Transaction(func(stx *wenyi.StoreTx) error {
		return fn(&Tx{cfg: c, tx: stx})
	})
}

// Reload re-evaluates the source layers (re-reading the JSON file, re-querying
// Env/EnvLookup and re-applying copied overrides), validates every value and
// commits the merged result in one native transaction. On any read, parse or
// validation failure the live store is untouched and no notification fires.
// Unchanged values are skipped by the native store, so watchers only observe
// keys whose values changed.
func (c *Config) Reload() error {
	if err := c.ready("Config.Reload"); err != nil {
		return err
	}
	values, err := c.resolveSources()
	if err != nil {
		return err
	}
	return c.store.Transaction(func(tx *wenyi.StoreTx) error {
		for i := range c.schema.fields {
			field := c.schema.fields[i].field
			if err := tx.Set(c.slice, field.ID, values[i]); err != nil {
				return err
			}
		}
		return nil
	})
}

// Close destroys the native slice owned by this service, which also removes
// its native bindings and subscriptions. It is idempotent. Close after
// App.Close or after the slice was already destroyed succeeds. Non-owner-thread
// or reentrant close attempts return the native error and leave the service
// usable on the owner thread.
func (c *Config) Close() error {
	if c == nil {
		return nil
	}
	c.closeMu.Lock()
	defer c.closeMu.Unlock()
	if c.closed.Load() {
		return nil
	}
	if c.store == nil || c.slice == 0 {
		c.closed.Store(true)
		return nil
	}
	if err := c.store.DestroySlice(c.slice); err != nil {
		if errorStatus(err) == wenyi.StatusInvalidHandle {
			c.closed.Store(true)
			return nil
		}
		return err
	}
	c.closed.Store(true)
	return nil
}
