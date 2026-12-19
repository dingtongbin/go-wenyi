// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ValueKind mirrors wy_value.kind for application-runtime state, props,
// params, context, selectors and message payloads.
type ValueKind uint32

const (
	KindNone       ValueKind = ValueKind(cabi.ValueNone)
	KindInt64      ValueKind = ValueKind(cabi.ValueI64)
	KindUint64     ValueKind = ValueKind(cabi.ValueU64)
	KindFloat64    ValueKind = ValueKind(cabi.ValueF64)
	KindBool       ValueKind = ValueKind(cabi.ValueBool)
	KindString     ValueKind = ValueKind(cabi.ValueStr)
	KindColor      ValueKind = ValueKind(cabi.ValueColor)
	KindRect       ValueKind = ValueKind(cabi.ValueRect)
	KindInsets     ValueKind = ValueKind(cabi.ValueInsets)
	KindSize       ValueKind = ValueKind(cabi.ValueSize)
	KindCorners    ValueKind = ValueKind(cabi.ValueCorners)
	KindHandle     ValueKind = ValueKind(cabi.ValueHandle)
	KindPointer    ValueKind = ValueKind(cabi.ValuePointer)
	KindDurationMS ValueKind = ValueKind(cabi.ValueDurationMS)
	KindIndex      ValueKind = ValueKind(cabi.ValueIndex)
	KindUnknown    ValueKind = ValueKind(cabi.ValueUnknown)
	KindOpaque     ValueKind = ValueKind(cabi.ValueOpaque)
)

// Insets is four logical edges in top, right, bottom, left order.
type Insets struct {
	Top, Right, Bottom, Left float32
}

// Value is a typed application-runtime value. It is a plain Go value: strings
// and opaque bytes are copied across the C ABI boundary in both directions so
// callers never own native memory. The zero Value is KindNone. Fields are
// interpreted according to Kind; use the constructors for clarity.
type Value struct {
	Kind    ValueKind
	Int64   int64
	Uint64  uint64
	Float64 float64
	Bool    bool
	String  string
	Color   Color
	Rect    Rect
	Insets  Insets
	Handle  uint64
	Pointer unsafe.Pointer
	TypeID  uint64 // KindOpaque type/schema identifier
	Opaque  []byte // KindOpaque immutable bytes
}

// NoneValue returns a KindNone value.
func NoneValue() Value { return Value{Kind: KindNone} }

// IntValue builds a signed 64-bit value.
func IntValue(v int64) Value { return Value{Kind: KindInt64, Int64: v} }

// UintValue builds an unsigned 64-bit value.
func UintValue(v uint64) Value { return Value{Kind: KindUint64, Uint64: v} }

// FloatValue builds a 64-bit floating-point value.
func FloatValue(v float64) Value { return Value{Kind: KindFloat64, Float64: v} }

// BoolValue builds a boolean value.
func BoolValue(v bool) Value { return Value{Kind: KindBool, Bool: v} }

// StringValue builds a UTF-8 string value.
func StringValue(v string) Value { return Value{Kind: KindString, String: v} }

// ColorValue builds a color value.
func ColorValue(c Color) Value { return Value{Kind: KindColor, Color: c} }

// RectValue builds a rectangle value.
func RectValue(r Rect) Value { return Value{Kind: KindRect, Rect: r} }

// InsetsValue builds an insets value.
func InsetsValue(i Insets) Value { return Value{Kind: KindInsets, Insets: i} }

// HandleValue builds a handle value.
func HandleValue(h uint64) Value { return Value{Kind: KindHandle, Handle: h} }

// PointerValue builds a pointer value. Message payloads reject pointer values.
func PointerValue(p unsafe.Pointer) Value { return Value{Kind: KindPointer, Pointer: p} }

// DurationValue builds a millisecond duration value.
func DurationValue(ms int64) Value { return Value{Kind: KindDurationMS, Int64: ms} }

// IndexValue builds an index value.
func IndexValue(i int64) Value { return Value{Kind: KindIndex, Int64: i} }

// OpaqueValue builds a type-tagged immutable byte value. TypeID must be
// nonzero and len(data) must not exceed the native opaque payload limit.
func OpaqueValue(typeID uint64, data []byte) Value {
	cp := make([]byte, len(data))
	copy(cp, data)
	return Value{Kind: KindOpaque, TypeID: typeID, Opaque: cp}
}

// AppValue is one keyed value used by props, state, params and route entries.
type AppValue struct {
	Key   uint64
	Value Value
}

func kindToC(k ValueKind) uint32 { return uint32(k) }

func kindFromC(k uint32) ValueKind { return ValueKind(k) }

// encodedValue keeps borrowed string/opaque bytes alive across a C ABI call.
type encodedValue struct {
	raw  cabi.Value
	keep []byte
}

func encodeValue(v Value) encodedValue {
	raw := cabi.Value{StructSize: cabi.SizeofValue, Kind: kindToC(v.Kind)}
	var keep []byte
	switch v.Kind {
	case KindNone:
		raw.Kind = cabi.ValueNone
	case KindInt64, KindDurationMS, KindIndex:
		raw.I64 = v.Int64
	case KindUint64:
		raw.U64 = v.Uint64
	case KindFloat64:
		raw.F64 = v.Float64
	case KindBool:
		if v.Bool {
			raw.U64 = 1
		}
	case KindString:
		if len(v.String) != 0 {
			keep = []byte(v.String)
			raw.Str = cabi.Str{Len: uint32(len(keep)), Flags: cabi.StrBorrowed, Data: &keep[0]}
		}
	case KindColor:
		raw.Color = v.Color.toC()
	case KindRect:
		raw.Rect = cabi.Rect{X: v.Rect.X, Y: v.Rect.Y, W: v.Rect.W, H: v.Rect.H}
	case KindInsets:
		raw.Insets = cabi.Insets{Top: v.Insets.Top, Right: v.Insets.Right, Bottom: v.Insets.Bottom, Left: v.Insets.Left}
	case KindHandle:
		raw.Handle = v.Handle
	case KindPointer:
		raw.Ptr = v.Pointer
	case KindUnknown:
		raw.Kind = cabi.ValueUnknown
	case KindOpaque:
		if len(v.Opaque) != 0 {
			keep = append([]byte(nil), v.Opaque...)
			raw.Ptr = unsafe.Pointer(&keep[0])
		}
		raw.Handle = v.TypeID
		raw.U64 = uint64(len(v.Opaque))
	case KindSize, KindCorners:
		// The C layout carries no dedicated payload fields for these kinds.
	default:
		raw.Kind = kindToC(v.Kind)
	}
	return encodedValue{raw: raw, keep: keep}
}

func decodeCValue(raw cabi.Value) Value {
	v := Value{Kind: kindFromC(raw.Kind)}
	switch raw.Kind {
	case cabi.ValueI64, cabi.ValueDurationMS, cabi.ValueIndex:
		v.Int64 = raw.I64
	case cabi.ValueU64:
		v.Uint64 = raw.U64
	case cabi.ValueF64:
		v.Float64 = raw.F64
	case cabi.ValueBool:
		v.Bool = raw.U64 != 0
	case cabi.ValueStr:
		if raw.Str.Data != nil && raw.Str.Len != 0 {
			v.String = cStringN(raw.Str.Data, raw.Str.Len)
		}
	case cabi.ValueColor:
		v.Color = colorFromC(raw.Color)
	case cabi.ValueRect:
		v.Rect = rectFromC(raw.Rect)
	case cabi.ValueInsets:
		v.Insets = Insets{Top: raw.Insets.Top, Right: raw.Insets.Right, Bottom: raw.Insets.Bottom, Left: raw.Insets.Left}
	case cabi.ValueHandle:
		v.Handle = raw.Handle
	case cabi.ValuePointer:
		v.Pointer = raw.Ptr
	case cabi.ValueOpaque:
		v.TypeID = raw.Handle
		if raw.Ptr != nil && raw.U64 != 0 {
			v.Opaque = append([]byte(nil), unsafe.Slice((*byte)(raw.Ptr), int(raw.U64))...)
		}
	}
	return v
}

// decodeOwnedCValue copies a caller-owned wy_value into Go memory and releases
// the native allocation when the value owns one.
func decodeOwnedCValue(api *cabi.API, raw *cabi.Value) Value {
	v := decodeCValue(*raw)
	if raw.Flags&cabi.ValueFlagOwned != 0 && api != nil && api.ValueRelease != nil {
		_ = api.ValueRelease(raw)
	}
	return v
}

type encodedValues struct {
	raw  []cabi.AppValue
	keep [][]byte
}

func encodeAppValues(values []AppValue) encodedValues {
	if len(values) == 0 {
		return encodedValues{}
	}
	out := encodedValues{raw: make([]cabi.AppValue, len(values)), keep: make([][]byte, 0, len(values))}
	for i, value := range values {
		ev := encodeValue(value.Value)
		out.raw[i] = cabi.AppValue{Key: value.Key, Value: ev.raw}
		if ev.keep != nil {
			out.keep = append(out.keep, ev.keep)
		}
	}
	return out
}

func (v *encodedValues) ptr() *cabi.AppValue {
	if len(v.raw) == 0 {
		return nil
	}
	return &v.raw[0]
}

// decodeOwnedAppValues copies an array of caller-owned wy_app_value records
// and releases every owned payload.
func decodeOwnedAppValues(api *cabi.API, raw []cabi.AppValue) []AppValue {
	out := make([]AppValue, len(raw))
	for i := range raw {
		out[i] = AppValue{Key: raw[i].Key, Value: decodeOwnedCValue(api, &raw[i].Value)}
	}
	return out
}

// cStr builds a borrowed wy_str plus the byte slice that keeps it alive.
func cStr(s string) (cabi.Str, []byte) {
	if len(s) == 0 {
		return cabi.Str{Flags: cabi.StrBorrowed}, nil
	}
	buf := []byte(s)
	return cabi.Str{Len: uint32(len(buf)), Flags: cabi.StrBorrowed, Data: &buf[0]}, buf
}

func unsafeSliceAppValues(ptr *cabi.AppValue, n int) []cabi.AppValue {
	if ptr == nil || n <= 0 {
		return nil
	}
	return unsafe.Slice(ptr, n)
}

func decodeCStr(s cabi.Str) string {
	if s.Data == nil || s.Len == 0 {
		return ""
	}
	return cStringN(s.Data, s.Len)
}
