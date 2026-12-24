// SPDX-License-Identifier: Apache-2.0

package controller

import (
	"errors"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func errorf(op string, status wenyi.Status, message string) error {
	return &wenyi.Error{Op: op, Status: status, Message: message}
}

// wrap preserves structured native status/domain/context details while naming
// the controller operation that failed.
func wrap(op string, err error) error {
	if err == nil {
		return nil
	}
	var werr *wenyi.Error
	if errors.As(err, &werr) {
		cp := *werr
		cp.Op = op
		return &cp
	}
	return &wenyi.Error{Op: op, Status: wenyi.StatusInvalidState, Message: err.Error()}
}

func requireElement(el *wenyi.Element, op, field string) error {
	if el == nil {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is nil")
	}
	if !el.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is nil or no longer valid")
	}
	return nil
}

// requireRelated validates an optional non-nil related element (anchor,
// trigger, return focus) belongs to base's exact live scene. A nil target
// clears/omits the relation and is accepted here; callers reject nil where
// required.
func requireRelated(op string, base, target *wenyi.Element, field string) error {
	if target == nil {
		return nil
	}
	if err := requireElement(base, op, "overlay element"); err != nil {
		return err
	}
	if err := requireElement(target, op, field); err != nil {
		return err
	}
	if !base.SameScene(target) {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is not a live element in the same scene")
	}
	return nil
}

func propValue(el *wenyi.Element, prop wenyi.Property, op string) (wenyi.Value, error) {
	values, err := el.GetMany([]wenyi.Property{prop})
	if err != nil {
		return wenyi.Value{}, wrap(op, err)
	}
	if len(values) != 1 {
		return wenyi.Value{}, errorf(op, wenyi.StatusInvalidState, "property query returned no value")
	}
	return values[0], nil
}

func boolProp(el *wenyi.Element, prop wenyi.Property, op string) (bool, error) {
	v, err := propValue(el, prop, op)
	if err != nil {
		return false, err
	}
	switch v.Kind {
	case wenyi.KindBool:
		return v.Bool, nil
	case wenyi.KindUint64:
		return v.Uint64 != 0, nil
	case wenyi.KindInt64:
		return v.Int64 != 0, nil
	default:
		return false, errorf(op, wenyi.StatusInvalidState, "property value is not boolean")
	}
}

func i64Prop(el *wenyi.Element, prop wenyi.Property, op string) (int64, error) {
	v, err := propValue(el, prop, op)
	if err != nil {
		return 0, err
	}
	switch v.Kind {
	case wenyi.KindInt64, wenyi.KindDurationMS, wenyi.KindIndex:
		return v.Int64, nil
	case wenyi.KindUint64:
		return int64(v.Uint64), nil
	case wenyi.KindBool:
		if v.Bool {
			return 1, nil
		}
		return 0, nil
	default:
		return 0, errorf(op, wenyi.StatusInvalidState, "property value is not an integer")
	}
}

func f64Prop(el *wenyi.Element, prop wenyi.Property, op string) (float64, error) {
	v, err := propValue(el, prop, op)
	if err != nil {
		return 0, err
	}
	if v.Kind != wenyi.KindFloat64 {
		return 0, errorf(op, wenyi.StatusInvalidState, "property value is not a number")
	}
	return v.Float64, nil
}

func handleProp(el *wenyi.Element, prop wenyi.Property, op string) (uint64, error) {
	v, err := propValue(el, prop, op)
	if err != nil {
		return 0, err
	}
	switch v.Kind {
	case wenyi.KindHandle:
		return v.Handle, nil
	case wenyi.KindUint64:
		return v.Uint64, nil
	case wenyi.KindInt64:
		if v.Int64 < 0 {
			return 0, errorf(op, wenyi.StatusInvalidState, "property value is not a component handle")
		}
		return uint64(v.Int64), nil
	default:
		return 0, errorf(op, wenyi.StatusInvalidState, "property value is not a component handle")
	}
}
