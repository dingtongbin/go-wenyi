// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ComponentDefID is a stable application component definition handle.
type ComponentDefID uint64

// ComponentInstance is a stable application component instance handle.
type ComponentInstance uint64

// Effect is a component-local effect handle.
type Effect uint64

// ComponentUpdatePolicy selects how a component reacts to prop updates.
type ComponentUpdatePolicy uint32

const (
	ComponentUpdateBindOnly ComponentUpdatePolicy = ComponentUpdatePolicy(cabi.ComponentUpdateBindOnly)
	ComponentUpdateRebuild  ComponentUpdatePolicy = ComponentUpdatePolicy(cabi.ComponentUpdateRebuild)
	ComponentUpdateManual   ComponentUpdatePolicy = ComponentUpdatePolicy(cabi.ComponentUpdateManual)
)

// EffectPhase is passed to EffectFunc for run and cleanup.
type EffectPhase uint32

const (
	EffectPhaseRun     EffectPhase = EffectPhase(cabi.EffectPhaseRun)
	EffectPhaseCleanup EffectPhase = EffectPhase(cabi.EffectPhaseCleanup)
)

// SlotSpec declares one named component slot.
type SlotSpec struct {
	Key      uint64
	Name     string
	Required bool
}

// ComponentBuildContext is passed to a component builder or fallback. Use
// ParentElement to compose ordinary base components into the component root.
type ComponentBuildContext struct {
	Runtime      *Runtime
	App          *App
	Instance     ComponentInstance
	Parent       uint64
	SceneContext unsafe.Pointer
}

// ParentElement returns a non-owning Element view over the builder parent in
// the resolved scene context. Its lifetime is bounded by the scene (window/app).
func (c ComponentBuildContext) ParentElement() *Element {
	if c.Runtime == nil || c.App == nil {
		return &Element{err: invalidHandleError("ComponentBuildContext.ParentElement")}
	}
	return c.App.elementForContext(c.SceneContext, c.Parent)
}

func decodeComponentBuildContext(rt *Runtime, raw *cabi.AppComponentBuildContext) ComponentBuildContext {
	return ComponentBuildContext{
		Runtime:      rt,
		App:          rt.app,
		Instance:     ComponentInstance(raw.Instance),
		Parent:       raw.Parent,
		SceneContext: raw.SceneContext,
	}
}

// ComponentDefDesc describes one reusable application component definition.
// Build is a coarse lifecycle callback (mount/structural rebuild only), never a
// per-frame or per-property callback.
type ComponentDefDesc struct {
	ID           uint64
	Name         string
	Props        []FieldSpec
	State        []FieldSpec
	Slots        []SlotSpec
	UpdatePolicy ComponentUpdatePolicy
	Build        func(ComponentBuildContext) (*Element, error)
}

// ComponentInstanceDesc creates one component instance. SceneContext is
// optional: nil resolves from parent instance, parent native component, owner
// page/window or finally the app context. Most callers use CreateOn.
type ComponentInstanceDesc struct {
	Definition     ComponentDefID
	Parent         uint64
	Key            uint64
	Owner          uint64
	Props          []AppValue
	ParentInstance ComponentInstance
	SceneContext   unsafe.Pointer
}

// ComponentChild is one desired keyed child for ReconcileChildren.
type ComponentChild struct {
	Definition ComponentDefID
	Key        uint64
	Props      []AppValue
}

// ComponentFallbackFunc builds a fallback root for a failed component subtree.
type ComponentFallbackFunc func(ctx ComponentBuildContext, status Status, message string) (*Element, error)

// EffectFunc runs after mount and when a declared local-state dependency
// changes. Phase EffectPhaseCleanup runs before a re-run and on destroy.
type EffectFunc func(instance ComponentInstance, phase EffectPhase, effect Effect) error

// BoundaryInfo is a snapshot of component or page error-boundary state.
type BoundaryInfo struct {
	Configured     bool
	FallbackActive bool
	RetryCount     uint32
	ErrorStatus    Status
	ErrorOrigin    uint64
	FallbackBuilds uint64
}

// ComponentsAPI is the coarse-grained Go facade over application component
// definitions, instances, local state, slots, context, effects, keyed children
// and error boundaries.
type ComponentsAPI struct {
	rt *Runtime

	mu         sync.Mutex
	defCB      map[ComponentDefID]uintptr
	handlerCB  map[ComponentInstance]uintptr
	boundaryCB map[ComponentInstance]uintptr
	effectCB   map[Effect]uintptr
	effectOwn  map[Effect]ComponentInstance
}

func newComponentsAPI(rt *Runtime) *ComponentsAPI {
	return &ComponentsAPI{
		rt:         rt,
		defCB:      make(map[ComponentDefID]uintptr),
		handlerCB:  make(map[ComponentInstance]uintptr),
		boundaryCB: make(map[ComponentInstance]uintptr),
		effectCB:   make(map[Effect]uintptr),
		effectOwn:  make(map[Effect]ComponentInstance),
	}
}

func makeSlotDefs(slots []SlotSpec) ([]cabi.AppSlotDef, [][]byte) {
	if len(slots) == 0 {
		return nil, nil
	}
	raw := make([]cabi.AppSlotDef, len(slots))
	keep := make([][]byte, 0, len(slots))
	for i, slot := range slots {
		name, buf := cStr(slot.Name)
		if buf != nil {
			keep = append(keep, buf)
		}
		var required uint32
		if slot.Required {
			required = 1
		}
		raw[i] = cabi.AppSlotDef{
			StructSize: cabi.SizeofAppSlotDef,
			Key:        slot.Key,
			Name:       name,
			Required:   required,
		}
	}
	return raw, keep
}

// RegisterDefinition registers one immutable component definition.
func (c *ComponentsAPI) RegisterDefinition(desc ComponentDefDesc) (ComponentDefID, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.RegisterDefinition")
	}
	if err := c.rt.valid("Components.RegisterDefinition"); err != nil {
		return 0, err
	}
	if desc.Build == nil {
		return 0, &Error{Op: "Components.RegisterDefinition", Status: StatusInvalidArgument, Message: "component build callback is nil"}
	}
	name, keepName := cStr(desc.Name)
	props, keepProps := encodeFieldSpecs(desc.Props)
	state, keepState := encodeFieldSpecs(desc.State)
	slots, keepSlots := makeSlotDefs(desc.Slots)
	cbID := c.rt.addCallback(&componentBuildEntry{rt: c.rt, fn: desc.Build})
	var slotsPtr *cabi.AppSlotDef
	if len(slots) != 0 {
		slotsPtr = &slots[0]
	}
	raw := cabi.AppComponentDefDesc{
		StructSize:   cabi.SizeofAppComponentDefDesc,
		ID:           desc.ID,
		Name:         name,
		Props:        fieldDescPtr(props),
		PropCount:    uint32(len(props)),
		State:        fieldDescPtr(state),
		StateCount:   uint32(len(state)),
		Slots:        slotsPtr,
		SlotCount:    uint32(len(slots)),
		Build:        componentBuildCB,
		User:         cbID,
		UpdatePolicy: uint32(desc.UpdatePolicy),
	}
	var out uint64
	status := c.rt.app.api.AppComponentDefRegister(c.rt.app.runtime, &raw, &out)
	runtime.KeepAlive(keepName)
	runtime.KeepAlive(keepProps)
	runtime.KeepAlive(keepState)
	runtime.KeepAlive(keepSlots)
	runtime.KeepAlive(slots)
	if status != cabi.OK {
		c.rt.removeCallback(cbID)
		return 0, c.rt.appOpError("Components.RegisterDefinition", status)
	}
	def := ComponentDefID(out)
	c.mu.Lock()
	c.defCB[def] = cbID
	c.mu.Unlock()
	return def, nil
}

// UnregisterDefinition removes a definition that has no live instances.
func (c *ComponentsAPI) UnregisterDefinition(def ComponentDefID) error {
	if c == nil {
		return runtimeInvalidError("Components.UnregisterDefinition")
	}
	if err := c.rt.valid("Components.UnregisterDefinition"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentDefUnregister(c.rt.app.runtime, uint64(def))
	if status != cabi.OK {
		return c.rt.appOpError("Components.UnregisterDefinition", status)
	}
	c.mu.Lock()
	cbID := c.defCB[def]
	delete(c.defCB, def)
	c.mu.Unlock()
	c.rt.removeCallback(cbID)
	return nil
}

// RequireContext declares typed required context keys for a definition before
// any instance exists.
func (c *ComponentsAPI) RequireContext(def ComponentDefID, fields []FieldSpec) error {
	if c == nil {
		return runtimeInvalidError("Components.RequireContext")
	}
	if err := c.rt.valid("Components.RequireContext"); err != nil {
		return err
	}
	raw, keep := encodeFieldSpecs(fields)
	var ptr *cabi.StoreFieldDesc
	if len(raw) != 0 {
		ptr = &raw[0]
	}
	status := c.rt.app.api.AppComponentDefRequireContext(c.rt.app.runtime, uint64(def), ptr, uint32(len(raw)))
	runtime.KeepAlive(keep)
	runtime.KeepAlive(raw)
	return c.rt.appOpError("Components.RequireContext", status)
}

// CreateInstance creates one component instance from a registered definition.
func (c *ComponentsAPI) CreateInstance(desc ComponentInstanceDesc) (ComponentInstance, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.CreateInstance")
	}
	if err := c.rt.valid("Components.CreateInstance"); err != nil {
		return 0, err
	}
	props := encodeAppValues(desc.Props)
	raw := cabi.AppComponentInstanceDesc{
		StructSize:     cabi.SizeofAppComponentInstanceDesc,
		Definition:     uint64(desc.Definition),
		Parent:         desc.Parent,
		Key:            desc.Key,
		Owner:          desc.Owner,
		Props:          props.ptr(),
		PropCount:      uint32(len(props.raw)),
		ParentInstance: uint64(desc.ParentInstance),
		SceneContext:   desc.SceneContext,
	}
	var out uint64
	status := c.rt.app.api.AppComponentCreate(c.rt.app.runtime, &raw, &out)
	runtime.KeepAlive(props)
	if status != cabi.OK {
		return 0, c.rt.appOpError("Components.CreateInstance", status)
	}
	return ComponentInstance(out), nil
}

// CreateOn creates an instance rooted under an existing Element's native tree
// and scene context. This is the ergonomic form for ordinary composition.
func (c *ComponentsAPI) CreateOn(parent *Element, def ComponentDefID, key uint64, props ...AppValue) (ComponentInstance, error) {
	if parent == nil || !parent.Valid() {
		return 0, invalidHandleError("Components.CreateOn")
	}
	if c == nil || c.rt == nil || parent.app != c.rt.app {
		return 0, runtimeInvalidError("Components.CreateOn")
	}
	return c.CreateInstance(ComponentInstanceDesc{
		Definition:   def,
		Parent:       parent.handle,
		Key:          key,
		Props:        props,
		SceneContext: parent.ctx,
	})
}

// DestroyInstance destroys an instance, its native root, effects, slots and
// child instances.
func (c *ComponentsAPI) DestroyInstance(instance ComponentInstance) error {
	if c == nil {
		return runtimeInvalidError("Components.DestroyInstance")
	}
	if err := c.rt.valid("Components.DestroyInstance"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentDestroy(c.rt.app.runtime, uint64(instance))
	if status != cabi.OK {
		return c.rt.appOpError("Components.DestroyInstance", status)
	}
	c.mu.Lock()
	var remove []uintptr
	if id := c.handlerCB[instance]; id != 0 {
		remove = append(remove, id)
		delete(c.handlerCB, instance)
	}
	if id := c.boundaryCB[instance]; id != 0 {
		remove = append(remove, id)
		delete(c.boundaryCB, instance)
	}
	for effect, owner := range c.effectOwn {
		if owner == instance {
			if id := c.effectCB[effect]; id != 0 {
				remove = append(remove, id)
			}
			delete(c.effectCB, effect)
			delete(c.effectOwn, effect)
		}
	}
	c.mu.Unlock()
	for _, id := range remove {
		c.rt.removeCallback(id)
	}
	return nil
}

// SetProps replaces a batch of props in one native ABI call. With the default
// BindOnly policy this never rebuilds the component root.
func (c *ComponentsAPI) SetProps(instance ComponentInstance, props []AppValue) error {
	if c == nil {
		return runtimeInvalidError("Components.SetProps")
	}
	if err := c.rt.valid("Components.SetProps"); err != nil {
		return err
	}
	encoded := encodeAppValues(props)
	status := c.rt.app.api.AppComponentSetProps(c.rt.app.runtime, uint64(instance), encoded.ptr(), uint32(len(encoded.raw)))
	runtime.KeepAlive(encoded)
	return c.rt.appOpError("Components.SetProps", status)
}

// GetProp reads one prop value.
func (c *ComponentsAPI) GetProp(instance ComponentInstance, key uint64) (Value, error) {
	if c == nil {
		return Value{}, runtimeInvalidError("Components.GetProp")
	}
	if err := c.rt.valid("Components.GetProp"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := c.rt.app.api.AppComponentGetProp(c.rt.app.runtime, uint64(instance), key, &raw)
	if status != cabi.OK {
		return Value{}, c.rt.appOpError("Components.GetProp", status)
	}
	return decodeOwnedCValue(c.rt.app.api, &raw), nil
}

// GetProps reads the complete sorted prop snapshot in one coarse call.
func (c *ComponentsAPI) GetProps(instance ComponentInstance) ([]AppValue, error) {
	if c == nil {
		return nil, runtimeInvalidError("Components.GetProps")
	}
	if err := c.rt.valid("Components.GetProps"); err != nil {
		return nil, err
	}
	var count uint32
	status := c.rt.app.api.AppComponentGetProps(c.rt.app.runtime, uint64(instance), nil, 0, &count)
	if status != cabi.OK {
		return nil, c.rt.appOpError("Components.GetProps", status)
	}
	if count == 0 {
		return []AppValue{}, nil
	}
	raw := make([]cabi.AppValue, count)
	status = c.rt.app.api.AppComponentGetProps(c.rt.app.runtime, uint64(instance), &raw[0], count, &count)
	runtime.KeepAlive(raw)
	if status != cabi.OK {
		return nil, c.rt.appOpError("Components.GetProps", status)
	}
	return decodeOwnedAppValues(c.rt.app.api, raw[:count]), nil
}

// SetKey changes the sibling key of an instance.
func (c *ComponentsAPI) SetKey(instance ComponentInstance, key uint64) error {
	if c == nil {
		return runtimeInvalidError("Components.SetKey")
	}
	if err := c.rt.valid("Components.SetKey"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentSetKey(c.rt.app.runtime, uint64(instance), key)
	return c.rt.appOpError("Components.SetKey", status)
}

// FindChild locates a keyed child instance of parent. A zero parent finds an
// app-level instance with that key.
func (c *ComponentsAPI) FindChild(parent ComponentInstance, key uint64) (ComponentInstance, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.FindChild")
	}
	if err := c.rt.valid("Components.FindChild"); err != nil {
		return 0, err
	}
	var out uint64
	status := c.rt.app.api.AppComponentFind(c.rt.app.runtime, uint64(parent), key, &out)
	if status != cabi.OK {
		return 0, c.rt.appOpError("Components.FindChild", status)
	}
	return ComponentInstance(out), nil
}

// GetState reads one local-state key.
func (c *ComponentsAPI) GetState(instance ComponentInstance, key uint64) (Value, error) {
	if c == nil {
		return Value{}, runtimeInvalidError("Components.GetState")
	}
	if err := c.rt.valid("Components.GetState"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := c.rt.app.api.AppComponentGetState(c.rt.app.runtime, uint64(instance), key, &raw)
	if status != cabi.OK {
		return Value{}, c.rt.appOpError("Components.GetState", status)
	}
	return decodeOwnedCValue(c.rt.app.api, &raw), nil
}

// SetState writes one local-state key and runs dependent effects.
func (c *ComponentsAPI) SetState(instance ComponentInstance, key uint64, value Value) error {
	if c == nil {
		return runtimeInvalidError("Components.SetState")
	}
	if err := c.rt.valid("Components.SetState"); err != nil {
		return err
	}
	encoded := encodeValue(value)
	status := c.rt.app.api.AppComponentSetState(c.rt.app.runtime, uint64(instance), key, &encoded.raw)
	runtime.KeepAlive(encoded)
	return c.rt.appOpError("Components.SetState", status)
}

// RequestRebuild asks the runtime to rebuild an instance subtree while keeping
// keyed child identities and local state.
func (c *ComponentsAPI) RequestRebuild(instance ComponentInstance) error {
	if c == nil {
		return runtimeInvalidError("Components.RequestRebuild")
	}
	if err := c.rt.valid("Components.RequestRebuild"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentRequestRebuild(c.rt.app.runtime, uint64(instance))
	return c.rt.appOpError("Components.RequestRebuild", status)
}

// GetRoot returns the native root component handle owned by the instance.
func (c *ComponentsAPI) GetRoot(instance ComponentInstance) (uint64, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.GetRoot")
	}
	if err := c.rt.valid("Components.GetRoot"); err != nil {
		return 0, err
	}
	var root uint64
	status := c.rt.app.api.AppComponentGetRoot(c.rt.app.runtime, uint64(instance), &root)
	if status != cabi.OK {
		return 0, c.rt.appOpError("Components.GetRoot", status)
	}
	return root, nil
}

// AttachSlot attaches a native component to a declared slot.
func (c *ComponentsAPI) AttachSlot(instance ComponentInstance, slotKey uint64, nativeComponent uint64) error {
	if c == nil {
		return runtimeInvalidError("Components.AttachSlot")
	}
	if err := c.rt.valid("Components.AttachSlot"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentSlotAttach(c.rt.app.runtime, uint64(instance), slotKey, nativeComponent)
	return c.rt.appOpError("Components.AttachSlot", status)
}

// GetSlot returns the native component attached to a slot.
func (c *ComponentsAPI) GetSlot(instance ComponentInstance, slotKey uint64) (uint64, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.GetSlot")
	}
	if err := c.rt.valid("Components.GetSlot"); err != nil {
		return 0, err
	}
	var out uint64
	status := c.rt.app.api.AppComponentSlotGet(c.rt.app.runtime, uint64(instance), slotKey, &out)
	if status != cabi.OK {
		return 0, c.rt.appOpError("Components.GetSlot", status)
	}
	return out, nil
}

// DetachSlot removes one slot attachment.
func (c *ComponentsAPI) DetachSlot(instance ComponentInstance, slotKey uint64) error {
	if c == nil {
		return runtimeInvalidError("Components.DetachSlot")
	}
	if err := c.rt.valid("Components.DetachSlot"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentSlotDetach(c.rt.app.runtime, uint64(instance), slotKey)
	return c.rt.appOpError("Components.DetachSlot", status)
}

// AddEffect registers an effect bound to local-state dependency keys and runs
// it if dirty. The returned handle remains usable even when the initial run
// reports a callback error so callers can remove it.
func (c *ComponentsAPI) AddEffect(instance ComponentInstance, dependencies []uint64, fn EffectFunc) (Effect, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.AddEffect")
	}
	if err := c.rt.valid("Components.AddEffect"); err != nil {
		return 0, err
	}
	if fn == nil {
		return 0, &Error{Op: "Components.AddEffect", Status: StatusInvalidArgument, Message: "effect callback is nil"}
	}
	var deps []uint64
	var depPtr *uint64
	if len(dependencies) != 0 {
		deps = append([]uint64(nil), dependencies...)
		depPtr = &deps[0]
	}
	cbID := c.rt.addCallback(&effectCallbackEntry{fn: fn})
	raw := cabi.AppEffectDesc{
		StructSize:      cabi.SizeofAppEffectDesc,
		Dependencies:    depPtr,
		DependencyCount: uint32(len(deps)),
		Callback:        effectCB,
		User:            cbID,
	}
	var out uint64
	status := c.rt.app.api.AppComponentEffectAdd(c.rt.app.runtime, uint64(instance), &raw, &out)
	runtime.KeepAlive(deps)
	if out == 0 {
		c.rt.removeCallback(cbID)
		return 0, c.rt.appOpError("Components.AddEffect", status)
	}
	effect := Effect(out)
	c.mu.Lock()
	c.effectCB[effect] = cbID
	c.effectOwn[effect] = instance
	c.mu.Unlock()
	return effect, c.rt.appOpError("Components.AddEffect", status)
}

// RemoveEffect removes one effect after running its cleanup phase.
func (c *ComponentsAPI) RemoveEffect(instance ComponentInstance, effect Effect) error {
	if c == nil {
		return runtimeInvalidError("Components.RemoveEffect")
	}
	if err := c.rt.valid("Components.RemoveEffect"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentEffectRemove(c.rt.app.runtime, uint64(instance), uint64(effect))
	if status != cabi.OK {
		return c.rt.appOpError("Components.RemoveEffect", status)
	}
	c.mu.Lock()
	cbID := c.effectCB[effect]
	delete(c.effectCB, effect)
	delete(c.effectOwn, effect)
	c.mu.Unlock()
	c.rt.removeCallback(cbID)
	return nil
}

// RunEffects runs dirty effects for an instance and reports how many ran.
func (c *ComponentsAPI) RunEffects(instance ComponentInstance) (int, error) {
	if c == nil {
		return 0, runtimeInvalidError("Components.RunEffects")
	}
	if err := c.rt.valid("Components.RunEffects"); err != nil {
		return 0, err
	}
	var ran uint32
	status := c.rt.app.api.AppComponentRunEffects(c.rt.app.runtime, uint64(instance), &ran)
	return int(ran), c.rt.appOpError("Components.RunEffects", status)
}

// SetErrorHandler installs or clears (fn == nil) the component build/error
// notification callback.
func (c *ComponentsAPI) SetErrorHandler(instance ComponentInstance, fn func(instance ComponentInstance, status Status, message string)) error {
	if c == nil {
		return runtimeInvalidError("Components.SetErrorHandler")
	}
	if err := c.rt.valid("Components.SetErrorHandler"); err != nil {
		return err
	}
	var newID uintptr
	callback := uintptr(0)
	if fn != nil {
		newID = c.rt.addCallback(&componentErrorEntry{fn: fn})
		callback = componentErrorCB
	}
	status := c.rt.app.api.AppComponentSetErrorHandler(c.rt.app.runtime, uint64(instance), callback, newID)
	if status != cabi.OK {
		c.rt.removeCallback(newID)
		return c.rt.appOpError("Components.SetErrorHandler", status)
	}
	c.mu.Lock()
	oldID := c.handlerCB[instance]
	if newID == 0 {
		delete(c.handlerCB, instance)
	} else {
		c.handlerCB[instance] = newID
	}
	c.mu.Unlock()
	c.rt.removeCallback(oldID)
	return nil
}

// GetError returns the structured error record recorded for an instance.
func (c *ComponentsAPI) GetError(instance ComponentInstance) (RuntimeError, error) {
	if c == nil {
		return RuntimeError{}, runtimeInvalidError("Components.GetError")
	}
	if err := c.rt.valid("Components.GetError"); err != nil {
		return RuntimeError{}, err
	}
	raw := cabi.Error{StructSize: cabi.SizeofError}
	status := c.rt.app.api.AppComponentGetError(c.rt.app.runtime, uint64(instance), &raw)
	if status != cabi.OK {
		return RuntimeError{}, c.rt.appOpError("Components.GetError", status)
	}
	return RuntimeError{
		Status:    Status(raw.Status),
		Domain:    raw.Domain,
		Code:      raw.Code,
		Severity:  raw.Severity,
		Message:   decodeCStr(raw.Message),
		Operation: decodeCStr(raw.Operation),
		Detail:    raw.Detail,
	}, nil
}

// SetErrorBoundary configures the component build error boundary and its
// fallback tree builder.
func (c *ComponentsAPI) SetErrorBoundary(instance ComponentInstance, maxRetries uint32, fallback ComponentFallbackFunc) error {
	if c == nil {
		return runtimeInvalidError("Components.SetErrorBoundary")
	}
	if err := c.rt.valid("Components.SetErrorBoundary"); err != nil {
		return err
	}
	if fallback == nil {
		return &Error{Op: "Components.SetErrorBoundary", Status: StatusInvalidArgument, Message: "boundary fallback callback is nil"}
	}
	cbID := c.rt.addCallback(&componentFallbackEntry{rt: c.rt, fn: fallback})
	raw := cabi.AppComponentErrorBoundaryDesc{
		StructSize: cabi.SizeofAppComponentErrorBoundaryDesc,
		Fallback:   componentFallbackCB,
		User:       cbID,
		MaxRetries: maxRetries,
	}
	status := c.rt.app.api.AppComponentSetErrorBoundary(c.rt.app.runtime, uint64(instance), &raw)
	if status != cabi.OK {
		c.rt.removeCallback(cbID)
		return c.rt.appOpError("Components.SetErrorBoundary", status)
	}
	c.mu.Lock()
	oldID := c.boundaryCB[instance]
	c.boundaryCB[instance] = cbID
	c.mu.Unlock()
	c.rt.removeCallback(oldID)
	return nil
}

// RetryComponent explicitly retries a failed component/subtree build.
func (c *ComponentsAPI) RetryComponent(instance ComponentInstance) error {
	if c == nil {
		return runtimeInvalidError("Components.Retry")
	}
	if err := c.rt.valid("Components.Retry"); err != nil {
		return err
	}
	status := c.rt.app.api.AppComponentRetry(c.rt.app.runtime, uint64(instance))
	return c.rt.appOpError("Components.Retry", status)
}

// GetBoundaryInfo snapshots the configured/fallback/retry state of a component
// error boundary.
func (c *ComponentsAPI) GetBoundaryInfo(instance ComponentInstance) (BoundaryInfo, error) {
	if c == nil {
		return BoundaryInfo{}, runtimeInvalidError("Components.GetBoundaryInfo")
	}
	if err := c.rt.valid("Components.GetBoundaryInfo"); err != nil {
		return BoundaryInfo{}, err
	}
	raw := cabi.AppBoundaryInfo{StructSize: cabi.SizeofAppBoundaryInfo}
	status := c.rt.app.api.AppComponentGetBoundaryInfo(c.rt.app.runtime, uint64(instance), &raw)
	if status != cabi.OK {
		return BoundaryInfo{}, c.rt.appOpError("Components.GetBoundaryInfo", status)
	}
	return boundaryInfoFromC(raw), nil
}

func boundaryInfoFromC(raw cabi.AppBoundaryInfo) BoundaryInfo {
	return BoundaryInfo{
		Configured:     raw.Configured != 0,
		FallbackActive: raw.FallbackActive != 0,
		RetryCount:     raw.RetryCount,
		ErrorStatus:    Status(raw.ErrorStatus),
		ErrorOrigin:    raw.ErrorOrigin,
		FallbackBuilds: raw.FallbackBuilds,
	}
}

// SetContext sets one provider-local context key on an instance. Descendants
// inherit it; only declaring REBUILD consumers are rebuilt on change.
func (c *ComponentsAPI) SetContext(instance ComponentInstance, key uint64, value Value) error {
	if c == nil {
		return runtimeInvalidError("Components.SetContext")
	}
	if err := c.rt.valid("Components.SetContext"); err != nil {
		return err
	}
	encoded := encodeValue(value)
	status := c.rt.app.api.AppComponentSetContext(c.rt.app.runtime, uint64(instance), key, &encoded.raw)
	runtime.KeepAlive(encoded)
	return c.rt.appOpError("Components.SetContext", status)
}

// GetContext resolves one context key from the instance or its nearest
// providing ancestor.
func (c *ComponentsAPI) GetContext(instance ComponentInstance, key uint64) (Value, error) {
	if c == nil {
		return Value{}, runtimeInvalidError("Components.GetContext")
	}
	if err := c.rt.valid("Components.GetContext"); err != nil {
		return Value{}, err
	}
	raw := cabi.Value{StructSize: cabi.SizeofValue}
	status := c.rt.app.api.AppComponentGetContext(c.rt.app.runtime, uint64(instance), key, &raw)
	if status != cabi.OK {
		return Value{}, c.rt.appOpError("Components.GetContext", status)
	}
	return decodeOwnedCValue(c.rt.app.api, &raw), nil
}

// ReconcileChildren reconciles the parent's keyed child collection in one
// deterministic batch call. Retained keys keep identity/state/effects; absent
// keys are destroyed after cleanup; new keys are built in request order.
func (c *ComponentsAPI) ReconcileChildren(parent ComponentInstance, children []ComponentChild) error {
	if c == nil {
		return runtimeInvalidError("Components.ReconcileChildren")
	}
	if err := c.rt.valid("Components.ReconcileChildren"); err != nil {
		return err
	}
	if len(children) == 0 {
		status := c.rt.app.api.AppComponentReconcileChildren(c.rt.app.runtime, uint64(parent), nil, 0)
		return c.rt.appOpError("Components.ReconcileChildren", status)
	}
	raw := make([]cabi.AppComponentChildDesc, len(children))
	encodedProps := make([]encodedValues, len(children))
	for i, child := range children {
		encodedProps[i] = encodeAppValues(child.Props)
		raw[i] = cabi.AppComponentChildDesc{
			StructSize: cabi.SizeofAppComponentChildDesc,
			Definition: uint64(child.Definition),
			Key:        child.Key,
			Props:      encodedProps[i].ptr(),
			PropCount:  uint32(len(encodedProps[i].raw)),
		}
	}
	status := c.rt.app.api.AppComponentReconcileChildren(c.rt.app.runtime, uint64(parent), &raw[0], uint32(len(raw)))
	runtime.KeepAlive(encodedProps)
	runtime.KeepAlive(raw)
	return c.rt.appOpError("Components.ReconcileChildren", status)
}
