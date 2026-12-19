// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"bytes"
	"testing"
)

func valuesEqual(left, right Value) bool {
	if left.Kind != right.Kind {
		return false
	}
	switch left.Kind {
	case KindString:
		return left.String == right.String
	case KindColor:
		return left.Color == right.Color
	case KindRect:
		return left.Rect == right.Rect
	case KindInsets:
		return left.Insets == right.Insets
	case KindHandle:
		return left.Handle == right.Handle
	case KindOpaque:
		return left.TypeID == right.TypeID && bytes.Equal(left.Opaque, right.Opaque)
	case KindPointer:
		return left.Pointer == right.Pointer
	default:
		return left.Int64 == right.Int64 && left.Uint64 == right.Uint64 &&
			left.Float64 == right.Float64 && left.Bool == right.Bool
	}
}

func TestRuntimeValueRoundTrip(t *testing.T) {
	_, rt, _ := newRuntimeTestApp(t)
	store := rt.Store()
	slice, err := store.CreateSlice(SliceDesc{ID: 9500, Scope: StoreScopeApp, Name: "values"})
	if err != nil {
		t.Fatalf("CreateSlice: %v", err)
	}
	cases := []struct {
		key   uint64
		value Value
	}{
		{1, IntValue(-42)},
		{2, UintValue(1<<63 + 5)},
		{3, FloatValue(3.5)},
		{4, BoolValue(true)},
		{5, StringValue("héllo 🌍")},
		{6, ColorValue(RGBA(10, 20, 30, 200))},
		{7, RectValue(Rect{X: 1, Y: 2, W: 30, H: 40})},
		{8, InsetsValue(Insets{Top: 1, Right: 2, Bottom: 3, Left: 4})},
		{9, HandleValue(0xCAFEBABE)},
		{10, DurationValue(2500)},
		{11, IndexValue(3)},
		{12, OpaqueValue(0xABCD, []byte{0, 1, 2, 255, 0xFE})},
		{13, StringValue("")},
		{14, OpaqueValue(0x77, nil)},
	}
	for _, tc := range cases {
		if err := store.Set(slice, tc.key, tc.value); err != nil {
			t.Fatalf("Set key %d kind %v: %v", tc.key, tc.value.Kind, err)
		}
		got, err := store.Get(slice, tc.key)
		if err != nil {
			t.Fatalf("Get key %d: %v", tc.key, err)
		}
		if !valuesEqual(got, tc.value) {
			t.Fatalf("key %d: got %+v want %+v", tc.key, got, tc.value)
		}
	}
	requireStatus(t, store.Set(slice, 15, NoneValue()), StatusInvalidArgument)
	requireStatus(t, store.Set(slice, 15, OpaqueValue(0, []byte{1})), StatusInvalidArgument)

	// Returned opaque bytes are Go-owned copies.
	opaque, err := store.Get(slice, 12)
	if err != nil {
		t.Fatal(err)
	}
	opaque.Opaque[0] = 99
	again, _ := store.Get(slice, 12)
	if !bytes.Equal(again.Opaque, []byte{0, 1, 2, 255, 0xFE}) {
		t.Fatalf("stored opaque bytes mutated: %v", again.Opaque)
	}

	// Opaque and string values round-trip through message payload copies.
	wins := rt.Windows()
	w, err := wins.Register(AppWindowDesc{ID: 9501, Name: "values-window"})
	if err != nil {
		t.Fatal(err)
	}
	var received *Value
	sub, err := rt.Messages().Subscribe(w, 9502, func(sender, target AppWindow, message Message, payload *Value) {
		received = payload
	})
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = rt.Messages().Unsubscribe(sub) }()
	payload := OpaqueValue(0x1234, []byte("payload-bytes"))
	if err := rt.Messages().Send(w, w, 9502, &payload); err != nil {
		t.Fatalf("Send opaque: %v", err)
	}
	if _, err := rt.Messages().Pump(1); err != nil {
		t.Fatal(err)
	}
	if received == nil || received.Kind != KindOpaque || received.TypeID != 0x1234 ||
		string(received.Opaque) != "payload-bytes" {
		t.Fatalf("message opaque payload = %+v", received)
	}

	// Selector compute callbacks may return strings and opaque bytes; the
	// runtime copies them before returning.
	if err := store.Set(slice, 20, StringValue("seed")); err != nil {
		t.Fatal(err)
	}
	selOpaque, err := store.CreateSelector(SelectorDesc{
		ID: 9503, Name: "opaque.selector",
		Dependencies: []SelectorDep{{Slice: slice, Key: 20}},
		Compute: func() (Value, error) {
			return OpaqueValue(0x55, []byte("selector-opaque")), nil
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 2; i++ {
		got, err := store.SelectorGet(selOpaque)
		if err != nil {
			t.Fatalf("SelectorGet opaque: %v", err)
		}
		if got.Kind != KindOpaque || got.TypeID != 0x55 || string(got.Opaque) != "selector-opaque" {
			t.Fatalf("selector opaque = %+v", got)
		}
	}
}
