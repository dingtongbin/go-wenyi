// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// A11yRole mirrors wy_a11y_role plus the registry role extensions.
type A11yRole int32

const (
	A11yRoleNone      A11yRole = 0
	A11yRoleGeneric   A11yRole = 1
	A11yRoleButton    A11yRole = 2
	A11yRoleCheckbox  A11yRole = 3
	A11yRoleRadio     A11yRole = 4
	A11yRoleSwitch    A11yRole = 5
	A11yRoleSlider    A11yRole = 6
	A11yRoleTextInput A11yRole = 7
	A11yRoleLabel     A11yRole = 8
	A11yRoleImage     A11yRole = 9
	A11yRoleList      A11yRole = 10
	A11yRoleListItem  A11yRole = 11
	A11yRoleDialog    A11yRole = 12
	A11yRoleProgress  A11yRole = 13
	A11yRoleGroup     A11yRole = A11yRole(cabi.A11yRoleGroup)
	A11yRoleTooltip   A11yRole = A11yRole(cabi.A11yRoleTooltip)
	A11yRoleStatus    A11yRole = A11yRole(cabi.A11yRoleStatus)
	A11yRoleAlert     A11yRole = A11yRole(cabi.A11yRoleAlert)
	A11yRoleMenu      A11yRole = A11yRole(cabi.A11yRoleMenu)
	A11yRoleMenuItem  A11yRole = A11yRole(cabi.A11yRoleMenuItem)
)

// A11yAction mirrors wy_a11y_action for App.A11yAction.
type A11yAction int32

const (
	A11yActionFocus     A11yAction = A11yAction(cabi.A11yActionFocus)
	A11yActionActivate  A11yAction = A11yAction(cabi.A11yActionActivate)
	A11yActionIncrement A11yAction = A11yAction(cabi.A11yActionIncrement)
	A11yActionDecrement A11yAction = A11yAction(cabi.A11yActionDecrement)
	A11yActionSetValue  A11yAction = A11yAction(cabi.A11yActionSetValue)
)

// Component state flags (WY_COMPONENT_STATE_*) carried by ComponentInfo.State.
const (
	ComponentStateEnabled      uint32 = 1 << 0
	ComponentStateVisible      uint32 = 1 << 1
	ComponentStateFocused      uint32 = 1 << 2
	ComponentStateHovered      uint32 = 1 << 3
	ComponentStatePressed      uint32 = 1 << 4
	ComponentStateChecked      uint32 = 1 << 5
	ComponentStateSelected     uint32 = 1 << 6
	ComponentStateOpen         uint32 = 1 << 7
	ComponentStateActive       uint32 = 1 << 8
	ComponentStateReadOnly     uint32 = 1 << 9
	ComponentStateSecure       uint32 = 1 << 10
	ComponentStateFocusVisible uint32 = 1 << 11
)

// ComponentInfo is a decoded wy_component_info snapshot.
type ComponentInfo struct {
	TypeID     uint32
	NodeKind   uint32
	Flags      uint32
	State      uint32
	Parent     uint64
	StableID   uint64
	ChildCount uint32
	Index      uint32
}

// Element is a non-owning wrapper over one native component handle. The native
// scene owns the node; closing the window or app invalidates the wrapper.
type Element struct {
	app       *App
	scene     *sceneRef
	ctx       unsafe.Pointer
	handle    uint64
	typeID    uint32
	style     Style
	hasStyle  bool
	textStyle TextStyle
	root      bool
	err       error

	// IconButton fallback glyph child and wrapper-side label.
	glyphText *Element
	iconLabel string
	// Overlay wrapper state for tooltip/notification title+message mapping.
	overlayTitle   string
	overlayMessage string
	// dataProviderID identifies the Go data-provider closure table entry
	// installed by SetDataItems on this wrapper, or 0 when none is installed.
	dataProviderID uintptr
}

func newRootElement(app *App, scene *sceneRef, handle uint64) *Element {
	return &Element{
		app:      app,
		scene:    scene,
		ctx:      scene.ctx,
		handle:   handle,
		typeID:   0,
		style:    NewStyle(),
		hasStyle: true,
		root:     true,
	}
}

func newElement(parent *Element, typeID uint32, style Style, textStyle TextStyle) (*Element, error) {
	if parent == nil || !parent.Valid() {
		return nil, invalidHandleError("create element")
	}
	style = style.normalized()
	textStyle = textStyle.normalized()
	styleC := style.toC()
	textStyleC := textStyle.toC()
	desc := cabi.ComponentDesc{
		StructSize: cabi.SizeofComponentDesc,
		TypeID:     typeID,
		Parent:     parent.handle,
		Style:      &styleC,
		TextStyle:  &textStyleC,
	}
	var handle uint64
	status := parent.app.api.ComponentCreate(parent.ctx, &desc, &handle)
	runtime.KeepAlive(&desc)
	runtime.KeepAlive(&styleC)
	runtime.KeepAlive(&textStyleC)
	runtime.KeepAlive(&handle)
	if status != cabi.OK || handle == 0 {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(parent.ctx, "wy_component_create", status)
	}
	return &Element{
		app:       parent.app,
		scene:     parent.scene,
		ctx:       parent.ctx,
		handle:    handle,
		typeID:    typeID,
		style:     style,
		hasStyle:  true,
		textStyle: textStyle,
	}, nil
}

func newComponentOrRecord(parent *Element, typeID uint32, style Style, textStyle TextStyle) *Element {
	e, err := newElement(parent, typeID, style, textStyle)
	if err != nil {
		failed := &Element{typeID: typeID, style: style, hasStyle: true, textStyle: textStyle, err: err}
		if parent != nil {
			failed.app = parent.app
			failed.scene = parent.scene
			failed.ctx = parent.ctx
		}
		return failed
	}
	return e
}

// Err returns the first error recorded during construction.
func (e *Element) Err() error {
	if e == nil {
		return invalidHandleError("Element.Err")
	}
	return e.err
}

func (e *Element) record(err error) {
	if err != nil && e.err == nil {
		e.err = err
	}
}

// Valid reports whether the wrapper still refers to a live native component.
func (e *Element) Valid() bool {
	if e == nil || e.app == nil || e.scene == nil || e.handle == 0 {
		return false
	}
	if !e.scene.alive.Load() || e.app.closed.Load() {
		return false
	}
	return e.app.api.ComponentIsValid(e.ctx, e.handle) != 0
}

// Handle returns the native component handle (0 if never created).
func (e *Element) Handle() uint64 {
	if e == nil {
		return 0
	}
	return e.handle
}

// App returns the App that owns this element's scene, or nil when the wrapper
// is uninitialized. It lets component kits resolve per-App state such as loaded
// font handles without package-global fallbacks.
func (e *Element) App() *App {
	if e == nil {
		return nil
	}
	return e.app
}

// SameScene reports whether e and other are live non-owning element wrappers
// for the same App, Window scene and native scene context. It compares scene
// identity rather than component handles: numeric handles are only meaningful
// within one scene and cannot prove ownership across windows or Apps. Nil,
// uninitialized, stale, destroyed or closed-window wrappers and elements from
// another window/scene or App return false. This is a pure Go identity check
// over already-validated public wrappers (aside from the native liveness checks
// already performed by Valid); it allocates no shadow state and adds no C ABI.
func (e *Element) SameScene(other *Element) bool {
	if e == nil || other == nil {
		return false
	}
	if e.app == nil || other.app == nil || e.app != other.app {
		return false
	}
	if e.scene == nil || other.scene == nil || e.scene != other.scene {
		return false
	}
	if e.ctx == nil || e.ctx != other.ctx {
		return false
	}
	return e.Valid() && other.Valid()
}

// TypeID returns the WY_TYPE_* id recorded for this element.
func (e *Element) TypeID() uint32 {
	if e == nil {
		return 0
	}
	return e.typeID
}

func (e *Element) require(op string) error {
	if e == nil {
		return invalidHandleError(op)
	}
	if !e.Valid() {
		if e.err != nil {
			return e.err
		}
		return invalidHandleError(op)
	}
	return nil
}

func (e *Element) setPropValue(prop uint32, value *cabi.Value, op string) error {
	if err := e.require(op); err != nil {
		return err
	}
	status := e.app.api.ComponentSet(e.ctx, e.handle, prop, value)
	runtime.KeepAlive(value)
	return opError(e.ctx, op, status)
}

func (e *Element) getPropValue(prop uint32, op string) (cabi.Value, error) {
	if err := e.require(op); err != nil {
		return cabi.Value{}, err
	}
	value := cabi.Value{StructSize: cabi.SizeofValue}
	status := e.app.api.ComponentGet(e.ctx, e.handle, prop, &value)
	runtime.KeepAlive(&value)
	if status != cabi.OK {
		return cabi.Value{}, contextError(e.ctx, op, status)
	}
	return value, nil
}

func (e *Element) setStringProp(prop uint32, s string, op string) error {
	if err := e.require(op); err != nil {
		return err
	}
	ptr, buf := cstr(s)
	value := cabi.MakeStr(ptr, uint32(len(s)))
	status := e.app.api.ComponentSet(e.ctx, e.handle, prop, &value)
	runtime.KeepAlive(&value)
	runtime.KeepAlive(buf)
	return opError(e.ctx, op, status)
}

func (e *Element) getStringProp(prop uint32, op string) (string, error) {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return "", err
	}
	if value.Kind != cabi.ValueStr {
		return "", &Error{Op: op, Status: StatusInvalidArgument, Message: "property is not a string"}
	}
	if value.Str.Data == nil || value.Str.Len == 0 {
		return "", nil
	}
	return cStringN(value.Str.Data, value.Str.Len), nil
}

func (e *Element) setBoolProp(prop uint32, v bool, op string) error {
	value := cabi.MakeBool(v)
	return e.setPropValue(prop, &value, op)
}

func (e *Element) getBoolProp(prop uint32, op string) (bool, error) {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return false, err
	}
	return valueToBool(value)
}

func (e *Element) setF64Prop(prop uint32, v float64, op string) error {
	value := cabi.MakeF64(v)
	return e.setPropValue(prop, &value, op)
}

func (e *Element) getF64Prop(prop uint32, op string) (float64, error) {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return 0, err
	}
	return valueToF64(value)
}

func (e *Element) setI64Prop(prop uint32, v int64, op string) error {
	value := cabi.MakeI64(v)
	return e.setPropValue(prop, &value, op)
}

func (e *Element) getI64Prop(prop uint32, op string) (int64, error) {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return 0, err
	}
	return valueToI64(value)
}

func (e *Element) setColorProp(prop uint32, c Color, op string) error {
	value := cabi.MakeColor(c.toC())
	return e.setPropValue(prop, &value, op)
}

func (e *Element) getColorProp(prop uint32, op string) Color {
	value, err := e.getPropValue(prop, op)
	if err != nil || value.Kind != cabi.ValueColor {
		return Color{}
	}
	return colorFromC(value.Color)
}

func (e *Element) setHandleProp(prop uint32, handle uint64, op string) error {
	value := cabi.MakeHandle(handle)
	return e.setPropValue(prop, &value, op)
}

func valueToBool(v cabi.Value) (bool, error) {
	switch v.Kind {
	case cabi.ValueBool, cabi.ValueU64:
		return v.U64 != 0, nil
	case cabi.ValueI64:
		return v.I64 != 0, nil
	default:
		return false, &Error{Op: "property", Status: StatusInvalidArgument, Message: "property is not boolean"}
	}
}

func valueToF64(v cabi.Value) (float64, error) {
	switch v.Kind {
	case cabi.ValueF64:
		return v.F64, nil
	case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
		return float64(v.I64), nil
	case cabi.ValueU64, cabi.ValueBool:
		return float64(v.U64), nil
	default:
		return 0, &Error{Op: "property", Status: StatusInvalidArgument, Message: "property is not numeric"}
	}
}

func valueToI64(v cabi.Value) (int64, error) {
	switch v.Kind {
	case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
		return v.I64, nil
	case cabi.ValueU64, cabi.ValueBool:
		return int64(v.U64), nil
	case cabi.ValueF64:
		return int64(v.F64), nil
	default:
		return 0, &Error{Op: "property", Status: StatusInvalidArgument, Message: "property is not an integer"}
	}
}

func (e *Element) invoke(action uint32, args ...cabi.Value) (cabi.Value, error) {
	if err := e.require("Element.invoke"); err != nil {
		return cabi.Value{}, err
	}
	var argPtr *cabi.Value
	if len(args) != 0 {
		argPtr = &args[0]
	}
	result := cabi.Value{StructSize: cabi.SizeofValue}
	status := e.app.api.ComponentInvoke(e.ctx, e.handle, action, argPtr, uint32(len(args)), &result)
	runtime.KeepAlive(args)
	runtime.KeepAlive(result)
	if status != cabi.OK {
		return cabi.Value{}, contextError(e.ctx, fmt.Sprintf("wy_component_invoke(0x%x)", action), status)
	}
	return result, nil
}

func (e *Element) invokeNoArgs(action uint32) error {
	_, err := e.invoke(action)
	return err
}

func (e *Element) invokeI64(action uint32, v int64) error {
	arg := cabi.MakeI64(v)
	_, err := e.invoke(action, arg)
	return err
}

func (e *Element) invokeF64(action uint32, v float64) error {
	arg := cabi.MakeF64(v)
	_, err := e.invoke(action, arg)
	return err
}

func (e *Element) invokeHandle(action uint32, handle uint64) error {
	arg := cabi.MakeHandle(handle)
	_, err := e.invoke(action, arg)
	return err
}

func (e *Element) invokeStr(action uint32, text string) error {
	if err := e.require("Element.invoke"); err != nil {
		return err
	}
	ptr, buf := cstr(text)
	arg := cabi.MakeStr(ptr, uint32(len(text)))
	_, err := e.invoke(action, arg)
	runtime.KeepAlive(buf)
	return err
}

func (e *Element) query(queryID uint32, args []cabi.Value, fn func(*cabi.QueryItem) int) error {
	return e.queryOp("Element.query", queryID, args, fn)
}

// queryOp runs wy_component_query with an operation-specific structured error.
func (e *Element) queryOp(op string, queryID uint32, args []cabi.Value, fn func(*cabi.QueryItem) int) error {
	if err := e.require(op); err != nil {
		return err
	}
	ensureCallbacks()
	callbackID := queryCallbacks.add(fn)
	defer queryCallbacks.remove(callbackID)
	var argPtr *cabi.Value
	if len(args) != 0 {
		argPtr = &args[0]
	}
	status := e.app.api.ComponentQuery(e.ctx, e.handle, queryID, argPtr, uint32(len(args)), queryEventCB, callbackID)
	runtime.KeepAlive(args)
	return opError(e.ctx, op, status)
}

// ListLayout is a helper returning the laid-out bounds from WY_QUERY_LAYOUT.
func (e *Element) layout() (Rect, error) {
	var out Rect
	err := e.query(cabi.QueryLayout, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueRect {
			out = rectFromC(item.Value.Rect)
		}
		return cabi.QueryStop
	})
	if err != nil {
		return Rect{}, err
	}
	return out, nil
}

// Layout returns the absolute border-box layout rect of the element.
func (e *Element) Layout() (Rect, error) {
	if err := e.require("Element.Layout"); err != nil {
		return Rect{}, err
	}
	return e.layout()
}

// SetStyle replaces the element style.
func (e *Element) SetStyle(s Style) error {
	if err := e.require("Element.SetStyle"); err != nil {
		return err
	}
	s = s.normalized()
	raw := s.toC()
	status := e.app.api.ComponentSetStyle(e.ctx, e.handle, &raw)
	runtime.KeepAlive(&raw)
	if err := opError(e.ctx, "Element.SetStyle", status); err != nil {
		return err
	}
	e.style = s
	e.hasStyle = true
	return nil
}

// Style returns the last style applied through this wrapper.
func (e *Element) Style() Style {
	if e == nil {
		return NewStyle()
	}
	return e.style.normalized()
}

// ApplyStyle reapplies the wrapper's last style.
func (e *Element) ApplyStyle() error {
	if e == nil {
		return invalidHandleError("Element.ApplyStyle")
	}
	return e.SetStyle(e.style)
}

// SetTextStyle replaces the element text style.
func (e *Element) SetTextStyle(t TextStyle) error {
	if err := e.require("Element.SetTextStyle"); err != nil {
		return err
	}
	t = t.normalized()
	raw := t.toC()
	status := e.app.api.ComponentSetTextStyle(e.ctx, e.handle, &raw)
	runtime.KeepAlive(&raw)
	if err := opError(e.ctx, "Element.SetTextStyle", status); err != nil {
		return err
	}
	e.textStyle = t
	return nil
}

// TextStyle returns the last text style applied through this wrapper.
func (e *Element) TextStyle() TextStyle {
	if e == nil {
		return NewTextStyle()
	}
	return e.textStyle.normalized()
}

// SetStateStyle installs a style for one native component state.
func (e *Element) SetStateStyle(state State, s Style) error {
	if err := e.require("Element.SetStateStyle"); err != nil {
		return err
	}
	raw := s.normalized().toC()
	status := e.app.api.ComponentSetStateStyle(e.ctx, e.handle, uint32(state), &raw)
	runtime.KeepAlive(&raw)
	return opError(e.ctx, "Element.SetStateStyle", status)
}

// ClearStateStyle removes a state style.
func (e *Element) ClearStateStyle(state State) error {
	if err := e.require("Element.ClearStateStyle"); err != nil {
		return err
	}
	status := e.app.api.ComponentClearStateStyle(e.ctx, e.handle, uint32(state))
	return opError(e.ctx, "Element.ClearStateStyle", status)
}

// SetHoverStyle installs the hover state style.
func (e *Element) SetHoverStyle(s Style) error { return e.SetStateStyle(StateHover, s) }

// SetPressedStyle installs the pressed state style.
func (e *Element) SetPressedStyle(s Style) error { return e.SetStateStyle(StatePressed, s) }

// SetFocusStyle installs the focus state style.
func (e *Element) SetFocusStyle(s Style) error { return e.SetStateStyle(StateFocus, s) }

// SetDisabledStyle installs the disabled state style.
func (e *Element) SetDisabledStyle(s Style) error { return e.SetStateStyle(StateDisabled, s) }

// SetEnabled enables or disables the element.
func (e *Element) SetEnabled(v bool) error {
	return e.setBoolProp(cabi.PropEnabled, v, "Element.SetEnabled")
}

// Enabled reports the element enabled flag.
func (e *Element) Enabled() bool {
	v, err := e.getBoolProp(cabi.PropEnabled, "Element.Enabled")
	return err == nil && v
}

// SetVisible shows or hides the element.
func (e *Element) SetVisible(v bool) error {
	return e.setBoolProp(cabi.PropVisible, v, "Element.SetVisible")
}

// Visible reports the element visible flag.
func (e *Element) Visible() bool {
	v, err := e.getBoolProp(cabi.PropVisible, "Element.Visible")
	return err == nil && v
}

// Focus moves focus to the element.
func (e *Element) Focus() error { return e.invokeNoArgs(cabi.ActionFocus) }

// Blur clears focus from the element.
func (e *Element) Blur() error { return e.invokeNoArgs(cabi.ActionBlur) }

// SetFocusable toggles focusability.
func (e *Element) SetFocusable(v bool) error {
	return e.setBoolProp(cabi.PropFocusable, v, "Element.SetFocusable")
}

// Focusable returns WY_PROP_FOCUSABLE.
func (e *Element) Focusable() bool {
	v, err := e.getBoolProp(cabi.PropFocusable, "Element.Focusable")
	return err == nil && v
}

// Focused reports the focused flag.
func (e *Element) Focused() bool {
	v, err := e.getBoolProp(cabi.PropFocused, "Element.Focused")
	return err == nil && v
}

// FocusVisible reports WY_COMPONENT_STATE_FOCUS_VISIBLE. It is true only when
// the element is logically focused and focus visuals should be shown (keyboard
// or programmatic focus, or a focused text input), not after a pointer click on
// a non-text control.
func (e *Element) FocusVisible() bool {
	info, err := e.Info()
	return err == nil && info.State&ComponentStateFocused != 0 &&
		info.State&ComponentStateFocusVisible != 0
}

// SetDebugName assigns a debug name used by tree dumps.
func (e *Element) SetDebugName(name string) error {
	return e.setStringProp(cabi.PropDebugName, name, "Element.SetDebugName")
}

// DebugName returns the debug name.
func (e *Element) DebugName() string {
	s, _ := e.getStringProp(cabi.PropDebugName, "Element.DebugName")
	return s
}

// SetTooltip sets the native tooltip text property.
func (e *Element) SetTooltip(text string) error {
	return e.setStringProp(cabi.PropTooltip, text, "Element.SetTooltip")
}

// SetA11y sets accessibility metadata on the element.
func (e *Element) SetA11y(role A11yRole, name, description string) error {
	if err := e.require("Element.SetA11y"); err != nil {
		return err
	}
	info := cabi.A11yInfo{
		StructSize: cabi.SizeofA11yInfo,
		Role:       int32(role),
	}
	existing := cabi.A11yInfo{StructSize: cabi.SizeofA11yInfo}
	if e.app.api.ComponentGetA11y(e.ctx, e.handle, &existing) == cabi.OK {
		info.Flags = existing.Flags
	}
	namePtr, nameBuf := cstr(name)
	descPtr, descBuf := cstr(description)
	info.Name = namePtr
	info.Description = descPtr
	status := e.app.api.ComponentSetA11y(e.ctx, e.handle, &info)
	runtime.KeepAlive(&info)
	runtime.KeepAlive(nameBuf)
	runtime.KeepAlive(descBuf)
	return opError(e.ctx, "Element.SetA11y", status)
}

// Add reparents child under this element as the last child.
func (e *Element) Add(child *Element) error {
	if err := e.require("Element.Add"); err != nil {
		return err
	}
	if child == nil || !child.Valid() {
		return invalidHandleError("Element.Add")
	}
	status := e.app.api.ComponentSetParent(e.ctx, child.handle, e.handle, ^uint32(0))
	return opError(e.ctx, "Element.Add", status)
}

// Destroy destroys this native subtree. The wrapper becomes invalid.
func (e *Element) Destroy() error {
	if err := e.require("Element.Destroy"); err != nil {
		return err
	}
	status := e.app.api.ComponentDestroy(e.ctx, e.handle)
	if err := opError(e.ctx, "Element.Destroy", status); err != nil {
		return err
	}
	releaseDataProviderComponent(e.app, e.handle)
	e.dataProviderID = 0
	e.handle = 0
	return nil
}

// Info returns the component info snapshot.
func (e *Element) Info() (ComponentInfo, error) {
	if err := e.require("Element.Info"); err != nil {
		return ComponentInfo{}, err
	}
	var raw cabi.ComponentInfo
	raw.StructSize = cabi.SizeofComponentInfo
	status := e.app.api.ComponentGetInfo(e.ctx, e.handle, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return ComponentInfo{}, contextError(e.ctx, "Element.Info", status)
	}
	return ComponentInfo{
		TypeID:     raw.TypeID,
		NodeKind:   raw.NodeKind,
		Flags:      raw.Flags,
		State:      raw.State,
		Parent:     raw.Parent,
		StableID:   raw.StableID,
		ChildCount: raw.ChildCount,
		Index:      raw.Index,
	}, nil
}

// ----- Constructors ---------------------------------------------------------

func NewContainer(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeContainer, style, TextStyle{})
}

func NewComponent(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeComponent, style, TextStyle{})
}

func NewRow(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeRow, style.Display(DisplayRow), TextStyle{})
}

func NewColumn(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeColumn, style.Display(DisplayColumn), TextStyle{})
}

func NewText(parent *Element, text string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeText, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropText, text, "NewText"))
	}
	return e
}

func NewButton(parent *Element, label string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeButton, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropLabel, label, "NewButton"))
	}
	return e
}

func NewIconButton(parent *Element, label string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeIconButton, style, ts)
	if e.err == nil {
		e.iconLabel = label
		if glyph, err := newElement(e, cabi.TypeText, NewStyle(), ts); err != nil {
			e.record(err)
		} else {
			e.glyphText = glyph
			e.record(glyph.setStringProp(cabi.PropText, label, "NewIconButton"))
		}
		if err := e.SetA11y(A11yRoleButton, label, ""); err != nil {
			e.record(err)
		}
	}
	return e
}

func NewInput(parent *Element, placeholder, text string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeInput, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropPlaceholder, placeholder, "NewInput"))
		e.record(e.setStringProp(cabi.PropText, text, "NewInput"))
	}
	return e
}

func NewTextArea(parent *Element, placeholder, text string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeTextArea, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropPlaceholder, placeholder, "NewTextArea"))
		e.record(e.setStringProp(cabi.PropText, text, "NewTextArea"))
	}
	return e
}

func NewCheckbox(parent *Element, label string, checked bool, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeCheckbox, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropLabel, label, "NewCheckbox"))
		e.record(e.setBoolProp(cabi.PropChecked, checked, "NewCheckbox"))
	}
	return e
}

func NewRadio(parent *Element, label string, checked bool, group int64, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeRadio, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropLabel, label, "NewRadio"))
		e.record(e.setI64Prop(cabi.PropRadioGroup, group, "NewRadio"))
		e.record(e.setBoolProp(cabi.PropChecked, checked, "NewRadio"))
	}
	return e
}

func NewToggle(parent *Element, label string, checked bool, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeToggle, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropLabel, label, "NewToggle"))
		e.record(e.setBoolProp(cabi.PropChecked, checked, "NewToggle"))
	}
	return e
}

func NewRange(parent *Element, value, minimum, maximum, step float64, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeRange, style, TextStyle{})
	if e.err == nil {
		e.record(e.setF64Prop(cabi.PropMin, minimum, "NewRange"))
		e.record(e.setF64Prop(cabi.PropMax, maximum, "NewRange"))
		e.record(e.setF64Prop(cabi.PropStep, step, "NewRange"))
		e.record(e.setF64Prop(cabi.PropValue, value, "NewRange"))
	}
	return e
}

func NewProgressBar(parent *Element, progress float64, vertical bool, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeProgressBar, style, TextStyle{})
	if e.err == nil {
		e.record(e.setF64Prop(cabi.PropProgress, progress, "NewProgressBar"))
		e.record(e.setBoolProp(cabi.PropVertical, vertical, "NewProgressBar"))
	}
	return e
}

func NewSpinner(parent *Element, size float32, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeSpinner, style, TextStyle{})
	if e.err == nil && size > 0 {
		e.record(e.setF64Prop(cabi.PropSize, float64(size), "NewSpinner"))
	}
	return e
}

func NewBadge(parent *Element, text string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeBadge, style, ts)
	if e.err == nil {
		e.record(e.setStringProp(cabi.PropText, text, "NewBadge"))
	}
	return e
}

func NewDivider(parent *Element, vertical bool, thickness float32, color Color, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeDivider, style, TextStyle{})
	if e.err == nil {
		if thickness > 0 {
			e.record(e.setF64Prop(cabi.PropThickness, float64(thickness), "NewDivider"))
		}
		e.record(e.setBoolProp(cabi.PropVertical, vertical, "NewDivider"))
		if color != (Color{}) {
			e.record(e.setColorProp(cabi.PropColor, color, "NewDivider"))
		}
	}
	return e
}

func NewSpacer(parent *Element, size float32, vertical bool, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeSpacer, style, TextStyle{})
	if e.err == nil {
		if size > 0 {
			e.record(e.setF64Prop(cabi.PropSize, float64(size), "NewSpacer"))
		}
		e.record(e.setBoolProp(cabi.PropVertical, vertical, "NewSpacer"))
	}
	return e
}

func NewList(parent *Element, height, itemHeight float32, style Style, ts TextStyle) *Element {
	if height > 0 {
		style = style.Height(height)
	}
	e := newComponentOrRecord(parent, cabi.TypeList, style, ts)
	if e.err == nil && itemHeight > 0 {
		e.record(e.setF64Prop(cabi.PropItemHeight, float64(itemHeight), "NewList"))
	}
	return e
}

func NewScrollArea(parent *Element, height float32, vertical bool, style Style) *Element {
	if height > 0 {
		style = style.Height(height)
	}
	e := newComponentOrRecord(parent, cabi.TypeScrollArea, style, TextStyle{})
	if e.err == nil {
		e.record(e.setBoolProp(cabi.PropVertical, vertical, "NewScrollArea"))
	}
	return e
}

func NewScrollBar(parent *Element, vertical bool, value, minimum, maximum float64, thickness float32, style Style) *Element {
	e := newComponentOrRecord(parent, cabi.TypeScrollBar, style, TextStyle{})
	if e.err == nil {
		e.record(e.setBoolProp(cabi.PropVertical, vertical, "NewScrollBar"))
		e.record(e.setF64Prop(cabi.PropMin, minimum, "NewScrollBar"))
		e.record(e.setF64Prop(cabi.PropMax, maximum, "NewScrollBar"))
		e.record(e.setF64Prop(cabi.PropValue, value, "NewScrollBar"))
		if thickness > 0 {
			e.record(e.setF64Prop(cabi.PropThickness, float64(thickness), "NewScrollBar"))
		}
	}
	return e
}

func NewTooltip(parent *Element, text string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeTooltip, style, ts)
	if e.err == nil {
		e.overlayTitle = text
		e.overlayMessage = text
		e.record(e.setStringProp(cabi.PropText, text, "NewTooltip"))
	}
	return e
}

func NewModal(parent *Element, title, message string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeModal, style, ts)
	if e.err == nil {
		e.overlayTitle = title
		e.overlayMessage = message
		e.record(e.setStringProp(cabi.PropTitle, title, "NewModal"))
		e.record(e.setStringProp(cabi.PropMessage, message, "NewModal"))
	}
	return e
}

func NewNotification(parent *Element, title, message string, style Style, ts TextStyle) *Element {
	e := newComponentOrRecord(parent, cabi.TypeNotification, style, ts)
	if e.err == nil {
		e.overlayTitle = title
		e.overlayMessage = message
		e.record(e.syncNotificationMessage())
	}
	return e
}

func NewFocusScope(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeFocusScope, style, TextStyle{})
}

// NewButtonE is the explicit error-returning variant of NewButton.
func NewButtonE(parent *Element, label string, style Style, ts TextStyle) (*Element, error) {
	e, err := newElement(parent, cabi.TypeButton, style, ts)
	if err != nil {
		return nil, err
	}
	if err := e.setStringProp(cabi.PropLabel, label, "NewButton"); err != nil {
		return nil, err
	}
	return e, nil
}

// NewInputE is the explicit error-returning variant of NewInput.
func NewInputE(parent *Element, placeholder, text string, style Style, ts TextStyle) (*Element, error) {
	e, err := newElement(parent, cabi.TypeInput, style, ts)
	if err != nil {
		return nil, err
	}
	if err := e.setStringProp(cabi.PropPlaceholder, placeholder, "NewInput"); err != nil {
		return nil, err
	}
	if err := e.setStringProp(cabi.PropText, text, "NewInput"); err != nil {
		return nil, err
	}
	return e, nil
}

// NewTextE is the explicit error-returning variant of NewText.
func NewTextE(parent *Element, text string, style Style, ts TextStyle) (*Element, error) {
	e, err := newElement(parent, cabi.TypeText, style, ts)
	if err != nil {
		return nil, err
	}
	if err := e.setStringProp(cabi.PropText, text, "NewText"); err != nil {
		return nil, err
	}
	return e, nil
}

// ----- Convenience methods shared across component types --------------------

// SetText sets WY_PROP_TEXT.
func (e *Element) SetText(text string) error {
	return e.setStringProp(cabi.PropText, text, "Element.SetText")
}

// Text returns WY_PROP_TEXT.
func (e *Element) Text() string {
	s, _ := e.getStringProp(cabi.PropText, "Element.Text")
	return s
}

// SetLabel sets WY_PROP_LABEL. IconButton has no label property in the public
// component contract, so its wrapper label updates the glyph text child and the
// accessibility name instead.
func (e *Element) SetLabel(label string) error {
	if e == nil {
		return invalidHandleError("Element.SetLabel")
	}
	if e.typeID == cabi.TypeIconButton {
		if err := e.require("Element.SetLabel"); err != nil {
			return err
		}
		e.iconLabel = label
		if e.glyphText != nil && e.glyphText.Valid() {
			if err := e.glyphText.SetText(label); err != nil {
				return err
			}
		}
		return e.SetA11y(A11yRoleButton, label, "")
	}
	return e.setStringProp(cabi.PropLabel, label, "Element.SetLabel")
}

// Label returns WY_PROP_LABEL (or the IconButton glyph label).
func (e *Element) Label() string {
	if e == nil {
		return ""
	}
	if e.typeID == cabi.TypeIconButton {
		if e.glyphText != nil && e.glyphText.Valid() {
			if text := e.glyphText.Text(); text != "" || e.iconLabel == "" {
				return text
			}
		}
		return e.iconLabel
	}
	s, _ := e.getStringProp(cabi.PropLabel, "Element.Label")
	return s
}

// Activate invokes WY_ACTION_ACTIVATE.
func (e *Element) Activate() error {
	return e.invokeNoArgs(cabi.ActionActivate)
}

// SetValue sets the element's primary value. It accepts string for text-like
// controls and a numeric value for Range, ScrollBar and ProgressBar. Because Go
// has no method overloading, typed aliases SetStringValue / SetFloatValue are
// also provided.
func (e *Element) SetValue(v any) error {
	switch value := v.(type) {
	case string:
		return e.SetText(value)
	case float64:
		return e.SetFloatValue(value)
	case float32:
		return e.SetFloatValue(float64(value))
	case int:
		return e.SetFloatValue(float64(value))
	case int8:
		return e.SetFloatValue(float64(value))
	case int16:
		return e.SetFloatValue(float64(value))
	case int32:
		return e.SetFloatValue(float64(value))
	case int64:
		return e.SetFloatValue(float64(value))
	case uint:
		return e.SetFloatValue(float64(value))
	case uint8:
		return e.SetFloatValue(float64(value))
	case uint16:
		return e.SetFloatValue(float64(value))
	case uint32:
		return e.SetFloatValue(float64(value))
	case uint64:
		return e.SetFloatValue(float64(value))
	default:
		return &Error{Op: "Element.SetValue", Status: StatusInvalidArgument, Message: fmt.Sprintf("unsupported value type %T", v)}
	}
}

// SetStringValue sets WY_PROP_TEXT with a statically typed string.
func (e *Element) SetStringValue(v string) error {
	return e.SetText(v)
}

// SetFloatValue sets WY_PROP_VALUE with a statically typed float64.
func (e *Element) SetFloatValue(v float64) error {
	return e.setF64Prop(cabi.PropValue, v, "Element.SetValue")
}

// Value returns the element's primary value: string for Input/TextArea/Text/
// Badge, float64 for Range and ScrollBar. Typed aliases StringValue and
// FloatValue are provided for code that needs a concrete type.
func (e *Element) Value() any {
	if e == nil {
		return nil
	}
	switch e.typeID {
	case cabi.TypeRange, cabi.TypeScrollBar:
		return e.FloatValue()
	case cabi.TypeProgressBar:
		return e.Progress()
	default:
		return e.StringValue()
	}
}

// StringValue returns WY_PROP_TEXT as a string.
func (e *Element) StringValue() string {
	s, _ := e.getStringProp(cabi.PropText, "Element.StringValue")
	return s
}

// FloatValue returns WY_PROP_VALUE as a float64.
func (e *Element) FloatValue() float64 {
	v, err := e.getF64Prop(cabi.PropValue, "Element.FloatValue")
	if err != nil {
		return 0
	}
	return v
}

// SetPlaceholder sets WY_PROP_PLACEHOLDER.
func (e *Element) SetPlaceholder(text string) error {
	return e.setStringProp(cabi.PropPlaceholder, text, "Element.SetPlaceholder")
}

// Placeholder returns WY_PROP_PLACEHOLDER.
func (e *Element) Placeholder() string {
	s, _ := e.getStringProp(cabi.PropPlaceholder, "Element.Placeholder")
	return s
}

// SetReadOnly toggles WY_PROP_READ_ONLY.
func (e *Element) SetReadOnly(v bool) error {
	return e.setBoolProp(cabi.PropReadOnly, v, "Element.SetReadOnly")
}

// ReadOnly returns WY_PROP_READ_ONLY.
func (e *Element) ReadOnly() bool {
	v, err := e.getBoolProp(cabi.PropReadOnly, "Element.ReadOnly")
	return err == nil && v
}

// SetSecure toggles WY_PROP_SECURE (masked password text input).
func (e *Element) SetSecure(v bool) error {
	return e.setBoolProp(cabi.PropSecure, v, "Element.SetSecure")
}

// Secure returns WY_PROP_SECURE.
func (e *Element) Secure() bool {
	v, err := e.getBoolProp(cabi.PropSecure, "Element.Secure")
	return err == nil && v
}

// SetSelectable toggles WY_PROP_SELECTABLE. On a Text element this opts into
// the native read-only selection/copy mode (focusable, mouse drag selection,
// Ctrl+A/C, and the framework default Copy/Select All context menu); plain
// Text stays non-selectable by default.
func (e *Element) SetSelectable(v bool) error {
	return e.setBoolProp(cabi.PropSelectable, v, "Element.SetSelectable")
}

// Selectable returns WY_PROP_SELECTABLE.
func (e *Element) Selectable() bool {
	v, err := e.getBoolProp(cabi.PropSelectable, "Element.Selectable")
	return err == nil && v
}

// Copy invokes WY_ACTION_COPY to copy the selected text of a selectable Text
// or text editor to the platform clipboard.
func (e *Element) Copy() error {
	return e.invokeNoArgs(cabi.ActionCopy)
}

// SelectionStart returns WY_PROP_SELECTION_START (UTF-8 byte offset).
func (e *Element) SelectionStart() int64 {
	v, _ := e.getI64Prop(cabi.PropSelectionStart, "Element.SelectionStart")
	return v
}

// SelectionEnd returns WY_PROP_SELECTION_END (UTF-8 byte offset).
func (e *Element) SelectionEnd() int64 {
	v, _ := e.getI64Prop(cabi.PropSelectionEnd, "Element.SelectionEnd")
	return v
}

// SetSelectionRange sets the text selection with WY_ACTION_SET_SELECTION.
// start and end are UTF-8 byte offsets; the native core clamps them to the
// text length. Term uses its own row/column SetSelection method instead.
func (e *Element) SetSelectionRange(start, end int64) error {
	_, err := e.invoke(cabi.ActionSetSelection, cabi.MakeI64(start), cabi.MakeI64(end))
	return err
}

// Clear invokes WY_ACTION_CLEAR.
func (e *Element) Clear() error {
	return e.invokeNoArgs(cabi.ActionClear)
}

// SetChecked sets WY_PROP_CHECKED.
func (e *Element) SetChecked(v bool) error {
	return e.setBoolProp(cabi.PropChecked, v, "Element.SetChecked")
}

// Checked returns WY_PROP_CHECKED.
func (e *Element) Checked() bool {
	v, err := e.getBoolProp(cabi.PropChecked, "Element.Checked")
	return err == nil && v
}

// Toggle toggles a Checkbox/Toggle, or selects a Radio.
func (e *Element) Toggle() error {
	if e == nil {
		return invalidHandleError("Element.Toggle")
	}
	if e.typeID == cabi.TypeRadio {
		return e.Select()
	}
	return e.invokeNoArgs(cabi.ActionToggle)
}

// SetGroup sets WY_PROP_RADIO_GROUP.
func (e *Element) SetGroup(group int64) error {
	return e.setI64Prop(cabi.PropRadioGroup, group, "Element.SetGroup")
}

// Group returns WY_PROP_RADIO_GROUP.
func (e *Element) Group() int64 {
	v, err := e.getI64Prop(cabi.PropRadioGroup, "Element.Group")
	if err != nil {
		return 0
	}
	return v
}

func toInt64(v any) (int64, bool) {
	switch n := v.(type) {
	case int:
		return int64(n), true
	case int8:
		return int64(n), true
	case int16:
		return int64(n), true
	case int32:
		return int64(n), true
	case int64:
		return n, true
	case uint:
		return int64(n), true
	case uint8:
		return int64(n), true
	case uint16:
		return int64(n), true
	case uint32:
		return int64(n), true
	case uint64:
		if n > uint64(^uint64(0)>>1) {
			return 0, false
		}
		return int64(n), true
	default:
		return 0, false
	}
}

// Select selects a List item when called with an index, or selects a Radio in
// its group when called with no arguments. (Go has no method overloading, so
// the variadic form serves both component contracts.)
func (e *Element) Select(args ...any) error {
	if e == nil {
		return invalidHandleError("Element.Select")
	}
	if e.typeID == cabi.TypeList && len(args) == 1 {
		index, ok := toInt64(args[0])
		if !ok {
			return &Error{Op: "Element.Select", Status: StatusInvalidArgument, Message: "list index must be an integer"}
		}
		return e.invokeI64(cabi.ActionSelectIndex, index)
	}
	group := e.Group()
	if len(args) == 1 {
		if parsed, ok := toInt64(args[0]); ok {
			group = parsed
		} else {
			return &Error{Op: "Element.Select", Status: StatusInvalidArgument, Message: "radio group must be an integer"}
		}
	} else if len(args) > 1 {
		return &Error{Op: "Element.Select", Status: StatusInvalidArgument, Message: "too many arguments"}
	}
	return e.invokeI64(cabi.ActionSelect, group)
}

// SetMinimum sets WY_PROP_MIN.
func (e *Element) SetMinimum(v float64) error {
	return e.setF64Prop(cabi.PropMin, v, "Element.SetMinimum")
}

// Minimum returns WY_PROP_MIN.
func (e *Element) Minimum() float64 {
	v, _ := e.getF64Prop(cabi.PropMin, "Element.Minimum")
	return v
}

// SetMaximum sets WY_PROP_MAX.
func (e *Element) SetMaximum(v float64) error {
	return e.setF64Prop(cabi.PropMax, v, "Element.SetMaximum")
}

// Maximum returns WY_PROP_MAX.
func (e *Element) Maximum() float64 {
	v, _ := e.getF64Prop(cabi.PropMax, "Element.Maximum")
	return v
}

// SetStep sets WY_PROP_STEP.
func (e *Element) SetStep(v float64) error {
	return e.setF64Prop(cabi.PropStep, v, "Element.SetStep")
}

// Step returns WY_PROP_STEP.
func (e *Element) Step() float64 {
	v, _ := e.getF64Prop(cabi.PropStep, "Element.Step")
	return v
}

// Increment invokes WY_ACTION_INCREMENT.
func (e *Element) Increment() error {
	return e.invokeNoArgs(cabi.ActionIncrement)
}

// Decrement invokes WY_ACTION_DECREMENT.
func (e *Element) Decrement() error {
	return e.invokeNoArgs(cabi.ActionDecrement)
}

// SetProgress sets WY_PROP_PROGRESS.
func (e *Element) SetProgress(v float64) error {
	return e.setF64Prop(cabi.PropProgress, v, "Element.SetProgress")
}

// Progress returns WY_PROP_PROGRESS.
func (e *Element) Progress() float64 {
	v, err := e.getF64Prop(cabi.PropProgress, "Element.Progress")
	if err != nil {
		return 0
	}
	return v
}

// SetVertical sets WY_PROP_VERTICAL.
func (e *Element) SetVertical(v bool) error {
	return e.setBoolProp(cabi.PropVertical, v, "Element.SetVertical")
}

// Vertical returns WY_PROP_VERTICAL.
func (e *Element) Vertical() bool {
	v, err := e.getBoolProp(cabi.PropVertical, "Element.Vertical")
	return err == nil && v
}

// SetIndeterminate sets WY_PROP_INDETERMINATE.
func (e *Element) SetIndeterminate(v bool) error {
	return e.setBoolProp(cabi.PropIndeterminate, v, "Element.SetIndeterminate")
}

// Indeterminate returns WY_PROP_INDETERMINATE.
func (e *Element) Indeterminate() bool {
	v, err := e.getBoolProp(cabi.PropIndeterminate, "Element.Indeterminate")
	return err == nil && v
}

// Tick advances a host-driven timer/animation control by seconds.
func (e *Element) Tick(seconds float64) error {
	return e.invokeF64(cabi.ActionTick, seconds*1000.0)
}

// SetSize sets WY_PROP_SIZE.
func (e *Element) SetSize(v float32) error {
	return e.setF64Prop(cabi.PropSize, float64(v), "Element.SetSize")
}

// Size returns WY_PROP_SIZE.
func (e *Element) Size() float32 {
	v, _ := e.getF64Prop(cabi.PropSize, "Element.Size")
	return float32(v)
}

// SetCount sets WY_PROP_COUNT.
func (e *Element) SetCount(v int64) error {
	return e.setI64Prop(cabi.PropCount, v, "Element.SetCount")
}

// Count returns WY_PROP_COUNT.
func (e *Element) Count() int64 {
	v, _ := e.getI64Prop(cabi.PropCount, "Element.Count")
	return v
}

// SetMaxCount sets WY_PROP_MAX_COUNT.
func (e *Element) SetMaxCount(v int64) error {
	return e.setI64Prop(cabi.PropMaxCount, v, "Element.SetMaxCount")
}

// MaxCount returns WY_PROP_MAX_COUNT.
func (e *Element) MaxCount() int64 {
	v, _ := e.getI64Prop(cabi.PropMaxCount, "Element.MaxCount")
	return v
}

// SetItemHeight sets WY_PROP_ITEM_HEIGHT.
func (e *Element) SetItemHeight(v float32) error {
	return e.setF64Prop(cabi.PropItemHeight, float64(v), "Element.SetItemHeight")
}

// AppendItem invokes WY_ACTION_APPEND_ITEM on a List.
func (e *Element) AppendItem(text string) error {
	return e.invokeStr(cabi.ActionAppendItem, text)
}

// ClearItems invokes WY_ACTION_CLEAR_ITEMS.
func (e *Element) ClearItems() error {
	return e.invokeNoArgs(cabi.ActionClearItems)
}

// SetItemCount invokes WY_ACTION_SET_ITEM_COUNT.
func (e *Element) SetItemCount(count int64) error {
	return e.invokeI64(cabi.ActionSetItemCount, count)
}

// SetItemText invokes WY_ACTION_SET_ITEM_TEXT.
func (e *Element) SetItemText(index int64, text string) error {
	if err := e.require("Element.SetItemText"); err != nil {
		return err
	}
	ptr, buf := cstr(text)
	args := [2]cabi.Value{cabi.MakeI64(index), cabi.MakeStr(ptr, uint32(len(text)))}
	_, err := e.invoke(cabi.ActionSetItemText, args[0], args[1])
	runtime.KeepAlive(buf)
	return err
}

// RemoveItem invokes WY_ACTION_REMOVE_ITEM.
func (e *Element) RemoveItem(index int64) error {
	return e.invokeI64(cabi.ActionRemoveItem, index)
}

// SelectedIndex returns WY_PROP_SELECTED_INDEX or -1.
func (e *Element) SelectedIndex() int64 {
	v, err := e.getI64Prop(cabi.PropSelectedIndex, "Element.SelectedIndex")
	if err != nil {
		return -1
	}
	return v
}

// ItemCount returns WY_PROP_ITEM_COUNT.
func (e *Element) ItemCount() int64 {
	v, _ := e.getI64Prop(cabi.PropItemCount, "Element.ItemCount")
	return v
}

// Refresh invokes WY_ACTION_REFRESH.
func (e *Element) Refresh() error {
	return e.invokeNoArgs(cabi.ActionRefresh)
}

// SetOffset sets WY_PROP_OFFSET.
func (e *Element) SetOffset(v float64) error {
	return e.setF64Prop(cabi.PropOffset, v, "Element.SetOffset")
}

// Offset returns WY_PROP_OFFSET.
func (e *Element) Offset() float64 {
	v, _ := e.getF64Prop(cabi.PropOffset, "Element.Offset")
	return v
}

// MaxOffset returns WY_PROP_MAX_OFFSET.
func (e *Element) MaxOffset() float64 {
	v, _ := e.getF64Prop(cabi.PropMaxOffset, "Element.MaxOffset")
	return v
}

// SetMaxOffset sets WY_PROP_MAX_OFFSET.
func (e *Element) SetMaxOffset(v float64) error {
	return e.setF64Prop(cabi.PropMaxOffset, v, "Element.SetMaxOffset")
}

// ScrollTo invokes WY_ACTION_SCROLL_TO.
func (e *Element) ScrollTo(v float64) error {
	return e.invokeF64(cabi.ActionScrollTo, v)
}

// ScrollBy invokes WY_ACTION_SCROLL_BY.
func (e *Element) ScrollBy(v float64) error {
	return e.invokeF64(cabi.ActionScrollBy, v)
}

// EnsureVisible invokes WY_ACTION_ENSURE_VISIBLE for a child element.
func (e *Element) EnsureVisible(child *Element) error {
	if child == nil || !child.Valid() {
		return invalidHandleError("Element.EnsureVisible")
	}
	return e.invokeHandle(cabi.ActionEnsureVisible, child.handle)
}

// ViewportExtent returns WY_PROP_VIEWPORT_EXTENT.
func (e *Element) ViewportExtent() float64 {
	v, _ := e.getF64Prop(cabi.PropViewportExtent, "Element.ViewportExtent")
	return v
}

// ContentExtent returns WY_PROP_CONTENT_EXTENT.
func (e *Element) ContentExtent() float64 {
	v, _ := e.getF64Prop(cabi.PropContentExtent, "Element.ContentExtent")
	return v
}

// SetThickness sets WY_PROP_THICKNESS.
func (e *Element) SetThickness(v float32) error {
	return e.setF64Prop(cabi.PropThickness, float64(v), "Element.SetThickness")
}

// Thickness returns WY_PROP_THICKNESS.
func (e *Element) Thickness() float32 {
	v, _ := e.getF64Prop(cabi.PropThickness, "Element.Thickness")
	return float32(v)
}

// SetOpen sets WY_PROP_OPEN.
func (e *Element) SetOpen(v bool) error {
	return e.setBoolProp(cabi.PropOpen, v, "Element.SetOpen")
}

// Open returns WY_PROP_OPEN.
func (e *Element) Open() bool {
	v, err := e.getBoolProp(cabi.PropOpen, "Element.Open")
	return err == nil && v
}

// SetTitle sets the overlay title. Tooltip maps title to its TEXT property;
// Notification composes its title and message into the native message text.
func (e *Element) SetTitle(title string) error {
	if e == nil {
		return invalidHandleError("Element.SetTitle")
	}
	switch e.typeID {
	case cabi.TypeTooltip:
		e.overlayTitle = title
		e.overlayMessage = title
		return e.setStringProp(cabi.PropText, title, "Element.SetTitle")
	case cabi.TypeNotification:
		e.overlayTitle = title
		return e.syncNotificationMessage()
	case cabi.TypeTerm:
		return &Error{Op: "Element.SetTitle", Status: StatusReadOnly, Message: "terminal title is controlled by the terminal escape stream"}
	default:
		e.overlayTitle = title
		return e.setStringProp(cabi.PropTitle, title, "Element.SetTitle")
	}
}

// Title returns the last title set through the wrapper or WY_PROP_TITLE.
func (e *Element) Title() string {
	if e == nil {
		return ""
	}
	if e.typeID == cabi.TypeTerm {
		s, _ := e.getStringProp(cabi.PropTermTitle, "Element.Title")
		return s
	}
	if e.typeID == cabi.TypeNotification || e.typeID == cabi.TypeTooltip {
		return e.overlayTitle
	}
	s, _ := e.getStringProp(cabi.PropTitle, "Element.Title")
	return s
}

// SetMessage sets the overlay message. Tooltip maps message to its TEXT
// property; Notification composes title and message into the native message.
func (e *Element) SetMessage(message string) error {
	if e == nil {
		return invalidHandleError("Element.SetMessage")
	}
	switch e.typeID {
	case cabi.TypeTooltip:
		e.overlayMessage = message
		e.overlayTitle = message
		return e.setStringProp(cabi.PropText, message, "Element.SetMessage")
	case cabi.TypeNotification:
		e.overlayMessage = message
		return e.syncNotificationMessage()
	default:
		e.overlayMessage = message
		return e.setStringProp(cabi.PropMessage, message, "Element.SetMessage")
	}
}

// Message returns the last message set through the wrapper or WY_PROP_MESSAGE.
func (e *Element) Message() string {
	if e == nil {
		return ""
	}
	if e.typeID == cabi.TypeNotification {
		return e.overlayMessage
	}
	s, _ := e.getStringProp(cabi.PropMessage, "Element.Message")
	return s
}

func (e *Element) syncNotificationMessage() error {
	combined := e.overlayMessage
	if e.overlayTitle != "" && e.overlayMessage != "" {
		combined = e.overlayTitle + "\n" + e.overlayMessage
	} else if e.overlayTitle != "" {
		combined = e.overlayTitle
	}
	return e.setStringProp(cabi.PropMessage, combined, "Element.SetMessage")
}

// Close invokes WY_ACTION_CLOSE (closes a ContextMenu without dismissing).
func (e *Element) Close() error {
	return e.invokeNoArgs(cabi.ActionClose)
}

// Show invokes WY_ACTION_SHOW (tooltips, modals, notifications).
func (e *Element) Show() error {
	return e.invokeNoArgs(cabi.ActionShow)
}

// Hide invokes WY_ACTION_HIDE.
func (e *Element) Hide() error {
	return e.invokeNoArgs(cabi.ActionHide)
}

// Dismiss invokes WY_ACTION_DISMISS.
func (e *Element) Dismiss() error {
	return e.invokeNoArgs(cabi.ActionDismiss)
}

// Confirm invokes WY_ACTION_CONFIRM (Modal).
func (e *Element) Confirm() error {
	return e.invokeNoArgs(cabi.ActionConfirm)
}

// Cancel invokes WY_ACTION_CANCEL (Modal).
func (e *Element) Cancel() error {
	return e.invokeNoArgs(cabi.ActionCancel)
}

// SetModal sets WY_PROP_MODAL.
func (e *Element) SetModal(v bool) error {
	return e.setBoolProp(cabi.PropModal, v, "Element.SetModal")
}

// SetCloseOnEscape sets WY_PROP_CLOSE_ON_ESCAPE.
func (e *Element) SetCloseOnEscape(v bool) error {
	return e.setBoolProp(cabi.PropCloseOnEscape, v, "Element.SetCloseOnEscape")
}

// SetCloseOnBackdrop sets WY_PROP_CLOSE_ON_BACKDROP.
func (e *Element) SetCloseOnBackdrop(v bool) error {
	return e.setBoolProp(cabi.PropCloseOnBackdrop, v, "Element.SetCloseOnBackdrop")
}

// SetConfirmLabel sets WY_PROP_CONFIRM_LABEL.
func (e *Element) SetConfirmLabel(label string) error {
	return e.setStringProp(cabi.PropConfirmLabel, label, "Element.SetConfirmLabel")
}

// SetCancelLabel sets WY_PROP_CANCEL_LABEL.
func (e *Element) SetCancelLabel(label string) error {
	return e.setStringProp(cabi.PropCancelLabel, label, "Element.SetCancelLabel")
}

// SetAnchor sets WY_PROP_ANCHOR to another element.
func (e *Element) SetAnchor(anchor *Element) error {
	if anchor == nil {
		return e.setHandleProp(cabi.PropAnchor, 0, "Element.SetAnchor")
	}
	if !anchor.Valid() {
		return invalidHandleError("Element.SetAnchor")
	}
	return e.setHandleProp(cabi.PropAnchor, anchor.handle, "Element.SetAnchor")
}

// SetDelayMS sets WY_PROP_DELAY_MS.
func (e *Element) SetDelayMS(v int64) error {
	return e.setI64Prop(cabi.PropDelayMS, v, "Element.SetDelayMS")
}

// SetDurationMS sets WY_PROP_DURATION_MS.
func (e *Element) SetDurationMS(v int64) error {
	return e.setI64Prop(cabi.PropDurationMS, v, "Element.SetDurationMS")
}

// SetQueueMax sets WY_PROP_QUEUE_MAX.
func (e *Element) SetQueueMax(v int64) error {
	return e.setI64Prop(cabi.PropQueueMax, v, "Element.SetQueueMax")
}

// SetReturnFocus sets WY_PROP_RETURN_FOCUS.
func (e *Element) SetReturnFocus(target *Element) error {
	if target == nil {
		return e.setHandleProp(cabi.PropReturnFocus, 0, "Element.SetReturnFocus")
	}
	if !target.Valid() {
		return invalidHandleError("Element.SetReturnFocus")
	}
	return e.setHandleProp(cabi.PropReturnFocus, target.handle, "Element.SetReturnFocus")
}

// SetFocusScope sets WY_PROP_FOCUS_SCOPE.
func (e *Element) SetFocusScope(target *Element) error {
	if target == nil {
		return e.setHandleProp(cabi.PropFocusScope, 0, "Element.SetFocusScope")
	}
	if !target.Valid() {
		return invalidHandleError("Element.SetFocusScope")
	}
	return e.setHandleProp(cabi.PropFocusScope, target.handle, "Element.SetFocusScope")
}

// SetTrapFocus sets WY_PROP_FOCUS_TRAP.
func (e *Element) SetTrapFocus(v bool) error {
	return e.setBoolProp(cabi.PropFocusTrap, v, "Element.SetTrapFocus")
}

// TrapFocus returns WY_PROP_FOCUS_TRAP.
func (e *Element) TrapFocus() bool {
	v, err := e.getBoolProp(cabi.PropFocusTrap, "Element.TrapFocus")
	return err == nil && v
}

// SetActive sets WY_PROP_ACTIVE.
func (e *Element) SetActive(v bool) error {
	return e.setBoolProp(cabi.PropActive, v, "Element.SetActive")
}

// Active returns WY_PROP_ACTIVE.
func (e *Element) Active() bool {
	v, err := e.getBoolProp(cabi.PropActive, "Element.Active")
	return err == nil && v
}

// FocusFirst invokes WY_ACTION_FOCUS_FIRST.
func (e *Element) FocusFirst() error { return e.invokeNoArgs(cabi.ActionFocusFirst) }

// FocusLast invokes WY_ACTION_FOCUS_LAST.
func (e *Element) FocusLast() error { return e.invokeNoArgs(cabi.ActionFocusLast) }

// FocusNext invokes WY_ACTION_FOCUS_NEXT.
func (e *Element) FocusNext() error { return e.invokeNoArgs(cabi.ActionFocusNext) }

// FocusPrev invokes WY_ACTION_FOCUS_PREV.
func (e *Element) FocusPrev() error { return e.invokeNoArgs(cabi.ActionFocusPrev) }

// ClearFocusables invokes WY_ACTION_CLEAR_FOCUSABLES.
func (e *Element) ClearFocusables() error { return e.invokeNoArgs(cabi.ActionClearFocusables) }

// AddFocusable registers a descendant as focusable.
func (e *Element) AddFocusable(child *Element) error {
	if child == nil || !child.Valid() {
		return invalidHandleError("Element.AddFocusable")
	}
	return e.invokeHandle(cabi.ActionAddFocusable, child.handle)
}

// RemoveFocusable removes a registered focusable.
func (e *Element) RemoveFocusable(child *Element) error {
	if child == nil || !child.Valid() {
		return invalidHandleError("Element.RemoveFocusable")
	}
	return e.invokeHandle(cabi.ActionRemoveFocusable, child.handle)
}

// ActivateScope invokes WY_ACTION_ACTIVATE_SCOPE.
func (e *Element) ActivateScope() error { return e.invokeNoArgs(cabi.ActionActivateScope) }

// DeactivateScope invokes WY_ACTION_DEACTIVATE_SCOPE.
func (e *Element) DeactivateScope() error { return e.invokeNoArgs(cabi.ActionDeactivateScope) }

// FocusableCount returns WY_PROP_FOCUSABLE_COUNT.
func (e *Element) FocusableCount() int64 {
	v, _ := e.getI64Prop(cabi.PropFocusableCount, "Element.FocusableCount")
	return v
}

// FocusIndex returns WY_PROP_FOCUS_INDEX or -1.
func (e *Element) FocusIndex() int64 {
	v, err := e.getI64Prop(cabi.PropFocusIndex, "Element.FocusIndex")
	if err != nil {
		return -1
	}
	return v
}

// SetColor sets WY_PROP_COLOR.
func (e *Element) SetColor(c Color) error {
	return e.setColorProp(cabi.PropColor, c, "Element.SetColor")
}

// Color returns WY_PROP_COLOR.
func (e *Element) Color() Color {
	return e.getColorProp(cabi.PropColor, "Element.Color")
}

// SetTextInputProperties is retained as a small helper for callers that want
// to set placeholder and value together.
func (e *Element) SetTextInput(placeholder, text string) error {
	if err := e.SetPlaceholder(placeholder); err != nil {
		return err
	}
	return e.SetText(text)
}

// String returns a short diagnostic description.
func (e *Element) String() string {
	if e == nil {
		return "<nil element>"
	}
	return fmt.Sprintf("wenyi.Element{type=%d, handle=%d}", e.typeID, e.handle)
}
