// SPDX-License-Identifier: Apache-2.0

package config

import (
	"sync"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Change is one committed configuration change delivered to a watcher. Key is
// the field metadata key; NativeKey is the native AppStore key. Old and New
// are Go-owned copies supplied by the native store (nil when the key was
// absent before/after). Values are valid for the callback and cannot mutate
// the store.
type Change struct {
	Key       string
	NativeKey uint64
	Old       *wenyi.Value
	New       *wenyi.Value
}

// Subscription is a native store subscription owned by a Config watcher.
// Close unsubscribes and releases the Go callback closure.
type Subscription struct {
	store  *wenyi.StoreAPI
	handle wenyi.StoreSubscription

	mu     sync.Mutex
	closed bool
}

// Handle returns the native store subscription handle, or zero after Close.
func (s *Subscription) Handle() wenyi.StoreSubscription {
	if s == nil {
		return 0
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return 0
	}
	return s.handle
}

// Close removes the watcher. It is idempotent. Closing after App.Close or
// after the config slice was destroyed succeeds. A close attempted from inside
// a store notification callback is rejected with WY_ERR_REENTRANT and leaves
// the subscription active; a close from another goroutine returns
// WY_ERR_WRONG_THREAD without releasing the subscription.
func (s *Subscription) Close() error {
	if s == nil {
		return nil
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return nil
	}
	if s.store == nil || s.handle == 0 {
		s.closed = true
		return nil
	}
	if err := s.store.Unsubscribe(s.handle); err != nil {
		if errorStatus(err) == wenyi.StatusInvalidHandle {
			s.closed = true
			return nil
		}
		return err
	}
	s.closed = true
	return nil
}

func (c *Config) subscribe(nativeKey uint64, fn func(Change)) (*Subscription, error) {
	handle, err := c.store.Subscribe(c.slice, nativeKey, func(change wenyi.StoreChange) {
		key := ""
		if field, ok := c.schema.lookupID(change.Key); ok {
			key = field.field.Key
		}
		fn(Change{Key: key, NativeKey: change.Key, Old: change.Old, New: change.New})
	})
	if err != nil {
		return nil, err
	}
	return &Subscription{store: c.store, handle: handle}, nil
}

// Watch subscribes to changes for every declared configuration key through
// one native wildcard slice subscription. Callbacks run on the owner thread
// after a commit is durable and are coalesced per transaction/key by the
// native store. Callbacks fire once per changed key, never per frame, and
// mutating the store from inside a callback returns WY_ERR_REENTRANT.
func (c *Config) Watch(fn func(Change)) (*Subscription, error) {
	if err := c.ready("Config.Watch"); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &wenyi.Error{Op: "Config.Watch", Status: wenyi.StatusInvalidArgument, Message: "watch callback is nil"}
	}
	return c.subscribe(wenyi.StoreKeyAny, fn)
}

// WatchKey subscribes to changes for one declared configuration key.
func (c *Config) WatchKey(key string, fn func(Change)) (*Subscription, error) {
	if err := c.ready("Config.WatchKey"); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &wenyi.Error{Op: "Config.WatchKey", Status: wenyi.StatusInvalidArgument, Message: "watch callback is nil"}
	}
	field, ok := c.schema.lookup(key)
	if !ok {
		return nil, unknownKeyError(key)
	}
	return c.subscribe(field.field.ID, fn)
}

// Bind attaches a native slice-key property binding for one configuration
// key. Values are applied immediately and on later commits by the native
// runtime without a Go callback. flags may include
// wenyi.BindingResetOnMissing.
func (c *Config) Bind(target *wenyi.Element, property wenyi.Property, key string, flags uint32) (wenyi.Binding, error) {
	if err := c.ready("Config.Bind"); err != nil {
		return 0, err
	}
	field, ok := c.schema.lookup(key)
	if !ok {
		return 0, unknownKeyError(key)
	}
	binding, err := c.store.BindSlice(target, property, c.slice, field.field.ID, flags)
	if err != nil {
		return 0, err
	}
	return binding, nil
}
