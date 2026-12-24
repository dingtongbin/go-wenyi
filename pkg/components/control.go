// SPDX-License-Identifier: Apache-2.0

package components

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Binding is a thin controlled-value adapter. It stores no value: Value reads
// through Read each time and Set validates optional Validate and writes through
// Write once. Callers own application state (for example in an App Store or
// their own model); uncontrolled components keep state in the native element.
// There are no refresh loops, timers or cached copies.
type Binding[T any] struct {
	Read     func() (T, error)
	Write    func(T) error
	Validate func(T) error
}

// Value reads the current controlled value through Read. A nil receiver or
// nil Read returns a structured StatusInvalidState error. Panics from Read are
// recovered and converted to a structured StatusInvalidState error.
func (b Binding[T]) Value() (T, error) {
	var zero T
	if b.Read == nil {
		return zero, errorf("components.Binding.Value", wenyi.StatusInvalidState, "binding Read callback is nil")
	}
	return callBindingRead(b.Read)
}

// Set validates and writes v through Validate (when non-nil) and Write. A nil
// Write returns a structured StatusInvalidState error; callback errors are
// returned unchanged. Panics from Validate or Write are recovered and
// converted to structured StatusInvalidState errors.
func (b Binding[T]) Set(v T) error {
	if b.Write == nil {
		return errorf("components.Binding.Set", wenyi.StatusInvalidState, "binding Write callback is nil")
	}
	if b.Validate != nil {
		if err := callBindingValidate(b.Validate, v); err != nil {
			return err
		}
	}
	return callBindingWrite(b.Write, v)
}

func callbackPanicError(op, callback string, recovered any) error {
	return errorf(op, wenyi.StatusInvalidState, fmt.Sprintf("%s callback panicked: %v", callback, recovered))
}

func callBindingRead[T any](fn func() (T, error)) (value T, err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			var zero T
			value = zero
			err = callbackPanicError("components.Binding.Value", "Read", recovered)
		}
	}()
	return fn()
}

func callBindingValidate[T any](fn func(T) error, v T) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = callbackPanicError("components.Binding.Set", "Validate", recovered)
		}
	}()
	return fn(v)
}

func callBindingWrite[T any](fn func(T) error, v T) (err error) {
	defer func() {
		if recovered := recover(); recovered != nil {
			err = callbackPanicError("components.Binding.Set", "Write", recovered)
		}
	}()
	return fn(v)
}

// BindNative returns a Binding that reads and writes one native component
// property through Element.GetMany and Element.SetMany. Each Value or Set call
// performs a fresh native property read/write; no value is cached. encode and
// decode must be non-nil and el must be a live element; otherwise the returned
// binding reports structured errors.
func BindNative[T any](
	el *wenyi.Element,
	prop wenyi.Property,
	encode func(T) wenyi.Value,
	decode func(wenyi.Value) (T, error),
) Binding[T] {
	return Binding[T]{
		Read: func() (T, error) {
			var zero T
			if el == nil {
				return zero, errorf("components.BindNative.Read", wenyi.StatusInvalidHandle, "element is nil")
			}
			if decode == nil {
				return zero, errorf("components.BindNative.Read", wenyi.StatusInvalidArgument, "decode callback is nil")
			}
			values, err := el.GetMany([]wenyi.Property{prop})
			if err != nil {
				return zero, err
			}
			if len(values) != 1 {
				return zero, errorf("components.BindNative.Read", wenyi.StatusInvalidState, "property read returned no value")
			}
			return decode(values[0])
		},
		Write: func(v T) error {
			if el == nil {
				return errorf("components.BindNative.Write", wenyi.StatusInvalidHandle, "element is nil")
			}
			if encode == nil {
				return errorf("components.BindNative.Write", wenyi.StatusInvalidArgument, "encode callback is nil")
			}
			return el.SetMany(map[wenyi.Property]wenyi.Value{prop: encode(v)})
		},
	}
}

// readControlledInitial validates a controlled binding and reads its value
// once before a constructor creates native nodes. A binding without Write is
// rejected up front so event-time writes cannot silently fail. Read callback
// errors are returned unchanged.
func readControlledInitial[T any](op string, binding *Binding[T]) (T, bool, error) {
	var zero T
	if binding == nil {
		return zero, false, nil
	}
	if binding.Write == nil {
		return zero, true, errorf(op, wenyi.StatusInvalidState, "controlled binding Write callback is nil")
	}
	value, err := binding.Value()
	if err != nil {
		return zero, true, err
	}
	return value, true, nil
}

// writeControlledValue routes a Binding.Set event write through optional
// OnError. Errors (including recovered callback panics) are never cached and
// never trigger a read-back or feedback loop; native component state remains
// authoritative.
func writeControlledValue[T any](binding *Binding[T], value T, onError func(error)) {
	if binding == nil {
		return
	}
	if err := binding.Set(value); err != nil && onError != nil {
		onError(err)
	}
}

// ControlledElement wraps a native *wenyi.Element returned by controlled
// component constructors (Input, TextArea, Checkbox, Toggle, Slider) with
// deterministic helper-subscription cleanup. It embeds *wenyi.Element so all
// element methods remain available directly. Close and Destroy are equivalent:
// each closes helper-owned event subscriptions, destroys the native element
// (and its subtree) if still valid, and is nil-safe/idempotent. Callers that do
// not call Close/Destroy still release subscriptions when the App/scene closes,
// matching pkg/wenyi lifetime rules; dynamic create/destroy loops should call
// Close or Destroy on the wrapper to release Go callback closures immediately.
type ControlledElement struct {
	*wenyi.Element
	subscriptions []*wenyi.Subscription
	closed        bool
}

func newControlledElement(el *wenyi.Element, subs ...*wenyi.Subscription) *ControlledElement {
	out := &ControlledElement{Element: el}
	for _, sub := range subs {
		if sub != nil {
			out.subscriptions = append(out.subscriptions, sub)
		}
	}
	return out
}

func closeSubscriptionList(subs []*wenyi.Subscription) error {
	var firstErr error
	for _, sub := range subs {
		if sub == nil {
			continue
		}
		if err := sub.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}

func destroyValidElement(el *wenyi.Element) error {
	if el == nil || !el.Valid() {
		return nil
	}
	return el.Destroy()
}

func destroyControlledAfterError(el *wenyi.Element, subs []*wenyi.Subscription) {
	_ = closeSubscriptionList(subs)
	if el != nil {
		_ = el.Destroy()
	}
}

// Close closes helper-owned subscriptions and destroys the embedded native
// element if it is still valid. It is nil-safe and idempotent; repeated calls
// return nil. After App/scene close the embedded element is already invalid and
// Close still releases any remaining Go subscription wrappers.
func (e *ControlledElement) Close() error {
	if e == nil || e.closed {
		return nil
	}
	e.closed = true
	firstErr := closeSubscriptionList(e.subscriptions)
	e.subscriptions = nil
	if err := destroyValidElement(e.Element); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

// Destroy is the deterministic teardown alias for Close. It closes helper
// subscriptions and destroys the native element/subtree, and is idempotent.
func (e *ControlledElement) Destroy() error {
	return e.Close()
}
