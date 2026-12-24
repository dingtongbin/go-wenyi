// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"slices"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// requireOwned validates the wrapper, owner thread and liveness for an
// error-returning Element operation. It reports StatusWrongThread before
// touching native component state when called off the App owner thread.
func (e *Element) requireOwned(op string) error {
	if e == nil {
		return invalidHandleError(op)
	}
	if e.app == nil || e.ctx == nil || e.scene == nil {
		return e.require(op)
	}
	if !e.scene.alive.Load() || e.app.closed.Load() {
		return e.require(op)
	}
	if err := requireOwnerThread(e.app, e.ctx, op); err != nil {
		return err
	}
	return e.require(op)
}

// Owned low-level helpers preserve the structured StatusWrongThread pre-check
// for newer component wrappers without changing the historical error paths of
// the original Element helpers.
func (e *Element) setOwnedBoolProp(prop uint32, v bool, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(prop, v, op)
}

func (e *Element) setOwnedF64Prop(prop uint32, v float64, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setF64Prop(prop, v, op)
}

func (e *Element) setOwnedI64Prop(prop uint32, v int64, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setI64Prop(prop, v, op)
}

func (e *Element) setOwnedU64Prop(prop uint32, v uint64, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	value := cabi.Value{StructSize: cabi.SizeofValue, Kind: cabi.ValueU64, U64: v}
	return e.setPropValue(prop, &value, op)
}

func (e *Element) setOwnedHandleProp(prop uint32, handle uint64, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setHandleProp(prop, handle, op)
}

func (e *Element) invokeOwned(op string, action uint32, args ...cabi.Value) (cabi.Value, error) {
	if err := e.requireOwned(op); err != nil {
		return cabi.Value{}, err
	}
	return e.invoke(action, args...)
}

func (e *Element) invokeOwnedNoArgs(op string, action uint32) error {
	_, err := e.invokeOwned(op, action)
	return err
}

func (e *Element) invokeOwnedI64(op string, action uint32, v int64) error {
	arg := cabi.MakeI64(v)
	_, err := e.invokeOwned(op, action, arg)
	return err
}

func (e *Element) invokeOwnedHandle(op string, action uint32, handle uint64) error {
	arg := cabi.MakeHandle(handle)
	_, err := e.invokeOwned(op, action, arg)
	return err
}

func (e *Element) invokeOwnedStr(op string, action uint32, text string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	ptr, buf := cstr(text)
	arg := cabi.MakeStr(ptr, uint32(len(text)))
	_, err := e.invoke(action, arg)
	runtime.KeepAlive(buf)
	return err
}

func (e *Element) queryOwned(op string, queryID uint32, args []cabi.Value, fn func(*cabi.QueryItem) int) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.queryOp(op, queryID, args, fn)
}

// encodeComponentProps converts a property map into sorted wy_prop records and
// keeps every encoded string/opaque buffer alive across the native call.
func encodeComponentProps(props map[Property]Value) ([]cabi.Prop, [][]byte) {
	if len(props) == 0 {
		return nil, nil
	}
	keys := make([]Property, 0, len(props))
	for prop := range props {
		keys = append(keys, prop)
	}
	slices.Sort(keys)
	entries := make([]cabi.Prop, len(keys))
	keep := make([][]byte, 0, len(keys))
	for i, prop := range keys {
		encoded := encodeValue(props[prop])
		entries[i] = cabi.Prop{
			StructSize: cabi.SizeofProp,
			ID:         uint32(prop),
			Value:      encoded.raw,
		}
		if encoded.keep != nil {
			keep = append(keep, encoded.keep)
		}
	}
	return entries, keep
}

// SetMany sets multiple component properties in one native
// wy_component_set_many call. Properties are applied in ascending property ID
// order. The native core validates every entry before applying any of them;
// string and opaque values are copied into the call and no Go pointer escapes.
// Empty maps are accepted. Errors keep their structured native status
// (StatusInvalidArgument, StatusReadOnly, StatusNotFound, StatusLimit, ...).
func (e *Element) SetMany(props map[Property]Value) error {
	const op = "Element.SetMany"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	entries, keep := encodeComponentProps(props)
	var ptr *cabi.Prop
	if len(entries) != 0 {
		ptr = &entries[0]
	}
	status := e.app.api.ComponentSetMany(e.ctx, e.handle, ptr, uint32(len(entries)))
	runtime.KeepAlive(entries)
	runtime.KeepAlive(keep)
	return opError(e.ctx, op, status)
}

// GetMany reads multiple component properties in one native
// wy_component_get_many call. Values are returned in the same order as props;
// an empty slice returns an empty slice. Strings and opaque bytes are copied
// into Go memory before returning, so no borrowed native pointer escapes.
func (e *Element) GetMany(props []Property) ([]Value, error) {
	const op = "Element.GetMany"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	entries := make([]cabi.Prop, len(props))
	for i, prop := range props {
		entries[i] = cabi.Prop{
			StructSize: cabi.SizeofProp,
			ID:         uint32(prop),
			Value:      cabi.Value{StructSize: cabi.SizeofValue},
		}
	}
	var ptr *cabi.Prop
	if len(entries) != 0 {
		ptr = &entries[0]
	}
	status := e.app.api.ComponentGetMany(e.ctx, e.handle, ptr, uint32(len(entries)))
	if status != cabi.OK {
		return nil, contextError(e.ctx, op, status)
	}
	// The native get_many getter uses one shared per-component borrowed string
	// scratch for computed string properties, so when a batch returns more than
	// one string the earlier entries can be overwritten or invalidated by later
	// entries. Re-read each string property individually with wy_component_get
	// and copy it immediately in that case; non-string values are decoded from
	// the batch result.
	stringEntries := 0
	for i := range entries {
		if entries[i].Value.Kind == cabi.ValueStr {
			stringEntries++
		}
	}
	out := make([]Value, len(entries))
	for i := range entries {
		if stringEntries > 1 && entries[i].Value.Kind == cabi.ValueStr {
			var raw cabi.Value
			raw.StructSize = cabi.SizeofValue
			readStatus := e.app.api.ComponentGet(e.ctx, e.handle, entries[i].ID, &raw)
			runtime.KeepAlive(&raw)
			if readStatus != cabi.OK {
				return nil, contextError(e.ctx, op, readStatus)
			}
			out[i] = decodeOwnedCValue(e.app.api, &raw)
			continue
		}
		out[i] = decodeOwnedCValue(e.app.api, &entries[i].Value)
	}
	runtime.KeepAlive(entries)
	return out, nil
}

// ResetProperty resets one component property to its native type default via
// wy_component_reset. Passing Property(0) invokes the native whole-component
// reset (style, state styles, text style and owner-type properties). Read-only
// properties return StatusReadOnly; unknown properties return StatusNotFound.
func (e *Element) ResetProperty(prop Property) error {
	const op = "Element.ResetProperty"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	status := e.app.api.ComponentReset(e.ctx, e.handle, uint32(prop))
	return opError(e.ctx, op, status)
}

// StateStyle returns the explicit state style installed for state through
// wy_component_get_state_style. It returns StatusNotFound when no style is
// installed for that state and StatusInvalidArgument for an invalid state
// value. Use SetStateStyle/ClearStateStyle to modify state styles; StyleState
// returns the currently applied style state.
func (e *Element) StateStyle(state State) (Style, error) {
	const op = "Element.StateStyle"
	if err := e.requireOwned(op); err != nil {
		return Style{}, err
	}
	raw := cabi.Style{StructSize: cabi.SizeofStyle}
	status := e.app.api.ComponentGetStateStyle(e.ctx, e.handle, uint32(state), &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return Style{}, contextError(e.ctx, op, status)
	}
	raw.StructSize = cabi.SizeofStyle
	return Style{raw: raw, set: true}, nil
}
