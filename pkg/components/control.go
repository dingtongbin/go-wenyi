// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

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
// nil Read returns a structured StatusInvalidState error.
func (b Binding[T]) Value() (T, error) {
	var zero T
	if b.Read == nil {
		return zero, errorf("components.Binding.Value", wenyi.StatusInvalidState, "binding Read callback is nil")
	}
	value, err := b.Read()
	if err != nil {
		return zero, err
	}
	return value, nil
}

// Set validates and writes v through Validate (when non-nil) and Write. A nil
// Write returns a structured StatusInvalidState error; callback errors are
// returned unchanged.
func (b Binding[T]) Set(v T) error {
	if b.Write == nil {
		return errorf("components.Binding.Set", wenyi.StatusInvalidState, "binding Write callback is nil")
	}
	if b.Validate != nil {
		if err := b.Validate(v); err != nil {
			return err
		}
	}
	return b.Write(v)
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
// OnError. Errors are never cached and never trigger a read-back or feedback
// loop; native component state remains authoritative.
func writeControlledValue[T any](binding *Binding[T], value T, onError func(error)) {
	if binding == nil {
		return
	}
	if err := binding.Set(value); err != nil && onError != nil {
		onError(err)
	}
}
