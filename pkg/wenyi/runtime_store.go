// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// StoreSlice is a stable AppStore slice handle (wy_store_slice).
type StoreSlice uint64

// Selector is a stable selector handle (wy_selector).
type Selector uint64

// Binding is a reactive component-property binding handle (wy_binding).
type Binding uint64

// StoreSubscription is a store-slice subscription handle.
type StoreSubscription uint64

// SelectorSubscription is a selector subscription handle.
type SelectorSubscription uint64

// Transaction is an active AppStore transaction handle.
type Transaction uint64

// StoreScope selects the lifetime owner of an AppStore slice.
type StoreScope uint32

const (
	StoreScopeApp       StoreScope = StoreScope(cabi.StoreScopeApp)
	StoreScopeWindow    StoreScope = StoreScope(cabi.StoreScopeWindow)
	StoreScopePage      StoreScope = StoreScope(cabi.StoreScopePage)
	StoreScopeComponent StoreScope = StoreScope(cabi.StoreScopeComponent)
)

// StoreKeyAny subscribes to every key in a slice. It is not a valid field key.
const StoreKeyAny uint64 = cabi.StoreKeyAny

// Store field descriptor flags.
const (
	StoreFieldReadOnly uint32 = cabi.StoreFieldReadOnly
	StoreFieldRequired uint32 = cabi.StoreFieldRequired
)

// Binding flags and source kinds.
const (
	BindingResetOnMissing uint32 = cabi.BindingResetOnMissing
	BindingSourceSlice    uint32 = cabi.BindingSourceSlice
	BindingSourceSelector uint32 = cabi.BindingSourceSelector
)

// FieldSpec declares one typed field of a slice, route-param, prop, state or
// context schema. KindUnknown accepts any value.
type FieldSpec struct {
	Key   uint64
	Kind  ValueKind
	Flags uint32
	Name  string
}

// SliceDesc describes one AppStore slice and its optional field schema.
type SliceDesc struct {
	ID     uint64
	Scope  StoreScope
	Owner  uint64
	Flags  uint32
	Name   string
	Fields []FieldSpec
}

// SelectorDep declares one slice/key dependency of a selector.
type SelectorDep struct {
	Slice StoreSlice
	Key   uint64
}

// SelectorDesc describes one lazy selector. Compute runs on the owner thread
// only when a dependency changed and a value is read or bound.
type SelectorDesc struct {
	ID           uint64
	Name         string
	Dependencies []SelectorDep
	Compute      func() (Value, error)
}

// BindingDesc declares one reactive component-property binding. SourceKind is
// BindingSourceSlice (Slice+Key) or BindingSourceSelector (Selector).
// Context is optional; nil uses the runtime app context. Component and
// Property are the target native component handle and WY_PROP_* property.
type BindingDesc struct {
	SourceKind uint32
	Flags      uint32
	Property   Property
	Slice      StoreSlice
	Key        uint64
	Selector   Selector
	Context    unsafe.Pointer
	Component  uint64
}

// StoreChange is one committed slice-key change delivered to a store
// subscription. Old/New are nil when the key was absent before/after.
type StoreChange struct {
	Slice StoreSlice
	Key   uint64
	Old   *Value
	New   *Value
}

// StoreAPI is the coarse-grained Go facade over wy_store and wy_selector.
type StoreAPI struct {
	rt *Runtime

	mu        sync.Mutex
	subCB     map[StoreSubscription]uintptr
	selCB     map[Selector]uintptr
	selSubCB  map[SelectorSubscription]uintptr
	selSubOwn map[SelectorSubscription]Selector
}

func newStoreAPI(rt *Runtime) *StoreAPI {
	return &StoreAPI{
		rt:        rt,
		subCB:     make(map[StoreSubscription]uintptr),
		selCB:     make(map[Selector]uintptr),
		selSubCB:  make(map[SelectorSubscription]uintptr),
		selSubOwn: make(map[SelectorSubscription]Selector),
	}
}

func encodeFieldSpecs(fields []FieldSpec) ([]cabi.StoreFieldDesc, [][]byte) {
	if len(fields) == 0 {
		return nil, nil
	}
	raw := make([]cabi.StoreFieldDesc, len(fields))
	keep := make([][]byte, 0, len(fields))
	for i, field := range fields {
		name, buf := cStr(field.Name)
		if buf != nil {
			keep = append(keep, buf)
		}
		raw[i] = cabi.StoreFieldDesc{
			StructSize: cabi.SizeofStoreFieldDesc,
			ValueKind:  uint32(field.Kind),
			Flags:      field.Flags,
			Key:        field.Key,
			Name:       name,
		}
	}
	return raw, keep
}

func fieldDescPtr(fields []cabi.StoreFieldDesc) *cabi.StoreFieldDesc {
	if len(fields) == 0 {
		return nil
	}
	return &fields[0]
}

// CreateSlice registers one scoped AppStore slice with a validated schema.
func (s *StoreAPI) CreateSlice(desc SliceDesc) (StoreSlice, error) {
	if s == nil {
		return 0, runtimeInvalidError("Store.CreateSlice")
	}
	if err := s.rt.valid("Store.CreateSlice"); err != nil {
		return 0, err
	}
	fields, keepFields := encodeFieldSpecs(desc.Fields)
	name, keepName := cStr(desc.Name)
	raw := cabi.StoreSliceDesc{
		StructSize: cabi.SizeofStoreSliceDesc,
		Scope:      uint32(desc.Scope),
		Flags:      desc.Flags,
		ID:         desc.ID,
		Owner:      desc.Owner,
		Name:       name,
		Fields:     fieldDescPtr(fields),
		FieldCount: uint32(len(fields)),
	}
	var out uint64
	status := s.rt.app.api.StoreSliceCreate(s.rt.store, &raw, &out)
	if status != cabi.OK {
		runtime.KeepAlive(keepFields)
		runtime.KeepAlive(keepName)
		return 0, s.rt.appOpError("Store.CreateSlice", status)
	}
	runtime.KeepAlive(keepFields)
	runtime.KeepAlive(keepName)
	return StoreSlice(out), nil
}

// DestroySlice removes a slice and its contents. Native callbacks referencing
// the slice are not allowed to destroy during notification.
func (s *StoreAPI) DestroySlice(slice StoreSlice) error {
	if s == nil {
		return runtimeInvalidError("Store.DestroySlice")
	}
	if err := s.rt.valid("Store.DestroySlice"); err != nil {
		return err
	}
	status := s.rt.app.api.StoreSliceDestroy(s.rt.store, uint64(slice))
	return s.rt.appOpError("Store.DestroySlice", status)
}

// Set writes one value. Inside a transaction the write is immediately visible
// to reads and notifications are coalesced at commit.
func (s *StoreAPI) Set(slice StoreSlice, key uint64, value Value) error {
	if s == nil {
		return runtimeInvalidError("Store.Set")
	}
	if err := s.rt.valid("Store.Set"); err != nil {
		return err
	}
	encoded := encodeValue(value)
	status := s.rt.app.api.StoreSet(s.rt.store, uint64(slice), key, &encoded.raw)
	runtime.KeepAlive(encoded)
	return s.rt.appOpError("Store.Set", status)
}

// Remove removes one key from a slice.
func (s *StoreAPI) Remove(slice StoreSlice, key uint64) error {
	if s == nil {
		return runtimeInvalidError("Store.Remove")
	}
	if err := s.rt.valid("Store.Remove"); err != nil {
		return err
	}
	status := s.rt.app.api.StoreRemove(s.rt.store, uint64(slice), key)
	return s.rt.appOpError("Store.Remove", status)
}

// Get reads one key. The returned Value owns Go copies, never native memory.
func (s *StoreAPI) Get(slice StoreSlice, key uint64) (Value, error) {
	if s == nil {
		return Value{}, runtimeInvalidError("Store.Get")
	}
	if err := s.rt.valid("Store.Get"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := s.rt.app.api.StoreGet(s.rt.store, uint64(slice), key, &raw)
	if status != cabi.OK {
		return Value{}, s.rt.appOpError("Store.Get", status)
	}
	return decodeOwnedCValue(s.rt.app.api, &raw), nil
}

// Contains reports whether a key is present in a slice.
func (s *StoreAPI) Contains(slice StoreSlice, key uint64) (bool, error) {
	if s == nil {
		return false, runtimeInvalidError("Store.Contains")
	}
	if err := s.rt.valid("Store.Contains"); err != nil {
		return false, err
	}
	var out uint8
	status := s.rt.app.api.StoreContains(s.rt.store, uint64(slice), key, &out)
	if status != cabi.OK {
		return false, s.rt.appOpError("Store.Contains", status)
	}
	return out != 0, nil
}

// StoreTx is one native AppStore transaction. Set/Remove/SetMany mutation
// calls are visible to reads immediately and are rolled back or dispatched
// atomically at Commit/Rollback.
type StoreTx struct {
	store      *StoreAPI
	handle     Transaction
	active     bool
	committed  bool
	rolledBack bool
}

// BeginTransaction begins an explicit transaction. Most callers should use
// Store.Transaction for automatic rollback on error/panic.
func (s *StoreAPI) BeginTransaction() (*StoreTx, error) {
	if s == nil {
		return nil, runtimeInvalidError("Store.BeginTransaction")
	}
	if err := s.rt.valid("Store.BeginTransaction"); err != nil {
		return nil, err
	}
	var out uint64
	status := s.rt.app.api.StoreTransactionBegin(s.rt.store, &out)
	if status != cabi.OK {
		return nil, s.rt.appOpError("Store.BeginTransaction", status)
	}
	return &StoreTx{store: s, handle: Transaction(out), active: true}, nil
}

// Handle returns the native transaction handle, or zero after completion.
func (t *StoreTx) Handle() Transaction {
	if t == nil || !t.active {
		return 0
	}
	return t.handle
}

func (t *StoreTx) require(op string) error {
	if t == nil || t.store == nil || !t.active {
		return &Error{Op: op, Status: StatusInvalidState, Message: "store transaction is not active"}
	}
	return t.store.rt.valid(op)
}

// Set writes one value inside the transaction.
func (t *StoreTx) Set(slice StoreSlice, key uint64, value Value) error {
	if err := t.require("StoreTx.Set"); err != nil {
		return err
	}
	return t.store.Set(slice, key, value)
}

// Remove removes one key inside the transaction.
func (t *StoreTx) Remove(slice StoreSlice, key uint64) error {
	if err := t.require("StoreTx.Remove"); err != nil {
		return err
	}
	return t.store.Remove(slice, key)
}

// SetMany applies a batch of keyed writes to one slice inside the transaction.
func (t *StoreTx) SetMany(slice StoreSlice, values []AppValue) error {
	if err := t.require("StoreTx.SetMany"); err != nil {
		return err
	}
	for _, value := range values {
		if err := t.store.Set(slice, value.Key, value.Value); err != nil {
			return err
		}
	}
	return nil
}

// Commit applies all transaction changes in one notification dispatch.
func (t *StoreTx) Commit() error {
	if err := t.require("StoreTx.Commit"); err != nil {
		return err
	}
	store := t.store
	status := store.rt.app.api.StoreTransactionCommit(store.rt.store, uint64(t.handle))
	t.active = false
	if status == cabi.OK {
		t.committed = true
	}
	return store.rt.appOpError("StoreTx.Commit", status)
}

// Rollback restores every value changed by this transaction without dispatch.
func (t *StoreTx) Rollback() error {
	if err := t.require("StoreTx.Rollback"); err != nil {
		return err
	}
	store := t.store
	status := store.rt.app.api.StoreTransactionRollback(store.rt.store, uint64(t.handle))
	if status == cabi.OK {
		t.active = false
		t.rolledBack = true
	}
	return store.rt.appOpError("StoreTx.Rollback", status)
}

// Transaction runs fn inside one native transaction. Returning an error or
// panicking rolls back every mutation; nil commits and dispatches once.
func (s *StoreAPI) Transaction(fn func(*StoreTx) error) (err error) {
	if fn == nil {
		return &Error{Op: "Store.Transaction", Status: StatusInvalidArgument, Message: "transaction callback is nil"}
	}
	tx, err := s.BeginTransaction()
	if err != nil {
		return err
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			if tx.active {
				_ = tx.Rollback()
			}
			err = fmt.Errorf("wenyi: store transaction panicked: %v", recovered)
		}
	}()
	if err = fn(tx); err != nil {
		if tx.active {
			_ = tx.Rollback()
		}
		return err
	}
	if !tx.active {
		if tx.committed {
			return nil
		}
		return &Error{Op: "Store.Transaction", Status: StatusInvalidState, Message: "transaction was rolled back inside callback"}
	}
	return tx.Commit()
}

// Subscribe registers a coarse post-commit store change callback. key may be
// StoreKeyAny to observe every key in the slice.
func (s *StoreAPI) Subscribe(slice StoreSlice, key uint64, fn func(StoreChange)) (StoreSubscription, error) {
	if s == nil {
		return 0, runtimeInvalidError("Store.Subscribe")
	}
	if err := s.rt.valid("Store.Subscribe"); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: "Store.Subscribe", Status: StatusInvalidArgument, Message: "store subscription callback is nil"}
	}
	cbID := s.rt.addCallback(&storeSubscriptionEntry{fn: fn})
	var out uint64
	status := s.rt.app.api.StoreSubscribe(s.rt.store, uint64(slice), key, storeChangeCB, cbID, &out)
	if status != cabi.OK {
		s.rt.removeCallback(cbID)
		return 0, s.rt.appOpError("Store.Subscribe", status)
	}
	sub := StoreSubscription(out)
	s.mu.Lock()
	s.subCB[sub] = cbID
	s.mu.Unlock()
	return sub, nil
}

// Unsubscribe removes one store subscription and releases its Go closure.
func (s *StoreAPI) Unsubscribe(sub StoreSubscription) error {
	if s == nil {
		return runtimeInvalidError("Store.Unsubscribe")
	}
	if err := s.rt.valid("Store.Unsubscribe"); err != nil {
		return err
	}
	status := s.rt.app.api.StoreUnsubscribe(s.rt.store, uint64(sub))
	if status != cabi.OK {
		return s.rt.appOpError("Store.Unsubscribe", status)
	}
	s.mu.Lock()
	cbID := s.subCB[sub]
	delete(s.subCB, sub)
	s.mu.Unlock()
	s.rt.removeCallback(cbID)
	return nil
}

// CreateSelector registers a lazy selector with explicit dependencies. The
// compute callback runs only when an input dependency changed.
func (s *StoreAPI) CreateSelector(desc SelectorDesc) (Selector, error) {
	if s == nil {
		return 0, runtimeInvalidError("Store.CreateSelector")
	}
	if err := s.rt.valid("Store.CreateSelector"); err != nil {
		return 0, err
	}
	if desc.Compute == nil {
		return 0, &Error{Op: "Store.CreateSelector", Status: StatusInvalidArgument, Message: "selector compute callback is nil"}
	}
	name, keepName := cStr(desc.Name)
	var deps []cabi.SelectorDep
	if len(desc.Dependencies) != 0 {
		deps = make([]cabi.SelectorDep, len(desc.Dependencies))
		for i, dep := range desc.Dependencies {
			deps[i] = cabi.SelectorDep{
				StructSize: cabi.SizeofSelectorDep,
				Slice:      uint64(dep.Slice),
				Key:        dep.Key,
			}
		}
	}
	cbID := s.rt.addCallback(&selectorComputeEntry{fn: desc.Compute})
	var depPtr *cabi.SelectorDep
	if len(deps) != 0 {
		depPtr = &deps[0]
	}
	raw := cabi.SelectorDesc{
		StructSize:      cabi.SizeofSelectorDesc,
		ID:              desc.ID,
		Name:            name,
		Dependencies:    depPtr,
		DependencyCount: uint32(len(deps)),
		Compute:         selectorComputeCB,
		User:            cbID,
	}
	var out uint64
	status := s.rt.app.api.SelectorCreate(s.rt.store, &raw, &out)
	runtime.KeepAlive(deps)
	runtime.KeepAlive(keepName)
	if status != cabi.OK {
		s.rt.removeCallback(cbID)
		return 0, s.rt.appOpError("Store.CreateSelector", status)
	}
	selector := Selector(out)
	s.mu.Lock()
	s.selCB[selector] = cbID
	s.mu.Unlock()
	return selector, nil
}

// DestroySelector removes a selector, its bindings and its subscriptions.
func (s *StoreAPI) DestroySelector(selector Selector) error {
	if s == nil {
		return runtimeInvalidError("Store.DestroySelector")
	}
	if err := s.rt.valid("Store.DestroySelector"); err != nil {
		return err
	}
	status := s.rt.app.api.SelectorDestroy(s.rt.store, uint64(selector))
	if status != cabi.OK {
		return s.rt.appOpError("Store.DestroySelector", status)
	}
	s.mu.Lock()
	computeCB := s.selCB[selector]
	delete(s.selCB, selector)
	var subIDs []uintptr
	for sub, owner := range s.selSubOwn {
		if owner == selector {
			if id := s.selSubCB[sub]; id != 0 {
				subIDs = append(subIDs, id)
			}
			delete(s.selSubCB, sub)
			delete(s.selSubOwn, sub)
		}
	}
	s.mu.Unlock()
	s.rt.removeCallback(computeCB)
	for _, id := range subIDs {
		s.rt.removeCallback(id)
	}
	return nil
}

// SelectorGet evaluates (if dirty) and reads one selector value.
func (s *StoreAPI) SelectorGet(selector Selector) (Value, error) {
	if s == nil {
		return Value{}, runtimeInvalidError("Store.SelectorGet")
	}
	if err := s.rt.valid("Store.SelectorGet"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := s.rt.app.api.SelectorGet(s.rt.store, uint64(selector), &raw)
	if status != cabi.OK {
		return Value{}, s.rt.appOpError("Store.SelectorGet", status)
	}
	return decodeOwnedCValue(s.rt.app.api, &raw), nil
}

// SubscribeSelector observes a selector only when its computed value changes.
func (s *StoreAPI) SubscribeSelector(selector Selector, fn func(Value)) (SelectorSubscription, error) {
	if s == nil {
		return 0, runtimeInvalidError("Store.SubscribeSelector")
	}
	if err := s.rt.valid("Store.SubscribeSelector"); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: "Store.SubscribeSelector", Status: StatusInvalidArgument, Message: "selector subscription callback is nil"}
	}
	cbID := s.rt.addCallback(&selectorSubscriptionEntry{fn: fn})
	var out uint64
	status := s.rt.app.api.SelectorSubscribe(s.rt.store, uint64(selector), selectorChangeCB, cbID, &out)
	if status != cabi.OK {
		s.rt.removeCallback(cbID)
		return 0, s.rt.appOpError("Store.SubscribeSelector", status)
	}
	sub := SelectorSubscription(out)
	s.mu.Lock()
	s.selSubCB[sub] = cbID
	s.selSubOwn[sub] = selector
	s.mu.Unlock()
	return sub, nil
}

// UnsubscribeSelector removes one selector subscription.
func (s *StoreAPI) UnsubscribeSelector(sub SelectorSubscription) error {
	if s == nil {
		return runtimeInvalidError("Store.UnsubscribeSelector")
	}
	if err := s.rt.valid("Store.UnsubscribeSelector"); err != nil {
		return err
	}
	status := s.rt.app.api.SelectorUnsubscribe(s.rt.store, uint64(sub))
	if status != cabi.OK {
		return s.rt.appOpError("Store.UnsubscribeSelector", status)
	}
	s.mu.Lock()
	cbID := s.selSubCB[sub]
	delete(s.selSubCB, sub)
	delete(s.selSubOwn, sub)
	s.mu.Unlock()
	s.rt.removeCallback(cbID)
	return nil
}

// Bind attaches a reactive property binding. The initial value is applied
// immediately and later updates happen inside the native runtime commit path.
func (s *StoreAPI) Bind(desc BindingDesc) (Binding, error) {
	if s == nil {
		return 0, runtimeInvalidError("Store.Bind")
	}
	if err := s.rt.valid("Store.Bind"); err != nil {
		return 0, err
	}
	raw := cabi.StoreBindingDesc{
		StructSize: cabi.SizeofStoreBindingDesc,
		SourceKind: desc.SourceKind,
		Flags:      desc.Flags,
		Property:   uint32(desc.Property),
		Slice:      uint64(desc.Slice),
		Key:        desc.Key,
		Selector:   uint64(desc.Selector),
		Context:    desc.Context,
		Component:  desc.Component,
	}
	var out uint64
	status := s.rt.app.api.StoreBind(s.rt.store, &raw, &out)
	if status != cabi.OK {
		return 0, s.rt.appOpError("Store.Bind", status)
	}
	return Binding(out), nil
}

// BindSlice binds a slice key to one component property.
func (s *StoreAPI) BindSlice(target *Element, property Property, slice StoreSlice, key uint64, flags uint32) (Binding, error) {
	if target == nil || !target.Valid() {
		return 0, invalidHandleError("Store.BindSlice")
	}
	return s.Bind(BindingDesc{
		SourceKind: BindingSourceSlice,
		Flags:      flags,
		Property:   property,
		Slice:      slice,
		Key:        key,
		Context:    target.ctx,
		Component:  target.handle,
	})
}

// BindSelector binds a selector result to one component property.
func (s *StoreAPI) BindSelector(target *Element, property Property, selector Selector, flags uint32) (Binding, error) {
	if target == nil || !target.Valid() {
		return 0, invalidHandleError("Store.BindSelector")
	}
	return s.Bind(BindingDesc{
		SourceKind: BindingSourceSelector,
		Flags:      flags,
		Property:   property,
		Selector:   selector,
		Context:    target.ctx,
		Component:  target.handle,
	})
}

// Unbind removes one property binding.
func (s *StoreAPI) Unbind(binding Binding) error {
	if s == nil {
		return runtimeInvalidError("Store.Unbind")
	}
	if err := s.rt.valid("Store.Unbind"); err != nil {
		return err
	}
	status := s.rt.app.api.StoreUnbind(s.rt.store, uint64(binding))
	return s.rt.appOpError("Store.Unbind", status)
}
