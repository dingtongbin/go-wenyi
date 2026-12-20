// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// TypeContextMenu is the public WY_TYPE_CONTEXT_MENU component type id.
const TypeContextMenu uint32 = cabi.TypeContextMenu

// DataItemFlag bits carried by DataItem.Flags (WY_DATA_ITEM_FLAG_*). List
// ignores unknown flags; ContextMenu renders Disabled rows as non-activatable
// and Separator rows as thin dividers.
const (
	DataItemFlagDisabled  uint32 = cabi.DataItemFlagDisabled
	DataItemFlagSeparator uint32 = cabi.DataItemFlagSeparator
)

// DataItem is one row supplied by a Go data provider installed on a List or
// ContextMenu with Element.SetDataItems. Strings are copied by the native
// component during the provider callback.
type DataItem struct {
	Text     string
	A11yName string
	Flags    uint32
	Height   float32
	A11yRole A11yRole
}

// dataProviderState is the Go-side table entry referenced by the native
// wy_data_provider user pointer. Callbacks run synchronously on the owner
// thread while the component collects rows.
type dataProviderState struct {
	app   *App
	items []DataItem
}

type dataProviderRegistry struct {
	mu     sync.Mutex
	next   uintptr
	states map[uintptr]*dataProviderState
}

var dataProviders = &dataProviderRegistry{next: 1, states: make(map[uintptr]*dataProviderState)}

func (r *dataProviderRegistry) add(app *App, items []DataItem) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.states[id] = &dataProviderState{app: app, items: items}
	return id
}

func (r *dataProviderRegistry) get(id uintptr) *dataProviderState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.states[id]
}

func (r *dataProviderRegistry) update(id uintptr, items []DataItem) bool {
	r.mu.Lock()
	defer r.mu.Unlock()
	state, ok := r.states[id]
	if !ok {
		return false
	}
	state.items = items
	return true
}

func (r *dataProviderRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.states, id)
	r.mu.Unlock()
}

func releaseDataProvider(id uintptr) {
	dataProviders.remove(id)
}

func releaseAppDataProviders(app *App) {
	if app == nil {
		return
	}
	dataProviders.mu.Lock()
	for id, state := range dataProviders.states {
		if state != nil && state.app == app {
			delete(dataProviders.states, id)
		}
	}
	dataProviders.mu.Unlock()
}

func dataCountThunk(user uintptr, out *uint32) (result int) {
	result = int(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = int(cabi.ErrInvalidState)
		}
	}()
	if out == nil {
		return int(cabi.ErrInvalidArgument)
	}
	state := dataProviders.get(user)
	if state == nil {
		return int(cabi.ErrInvalidState)
	}
	*out = uint32(len(state.items))
	return int(cabi.OK)
}

func dataItemThunk(user uintptr, index uint32, out *cabi.DataItem) (result int) {
	result = int(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = int(cabi.ErrInvalidState)
		}
	}()
	if out == nil {
		return int(cabi.ErrInvalidArgument)
	}
	state := dataProviders.get(user)
	if state == nil || int(index) >= len(state.items) {
		return int(cabi.ErrInvalidArgument)
	}
	item := state.items[index]
	out.StructSize = cabi.SizeofDataItem
	out.Flags = item.Flags
	out.Height = item.Height
	out.A11yRole = int32(item.A11yRole)
	var textBuf []byte
	var nameBuf []byte
	if item.Text != "" {
		ptr, buf := cstr(item.Text)
		textBuf = buf
		out.Text = cabi.Str{Len: uint32(len(item.Text)), Flags: cabi.StrBorrowed, Data: ptr}
	} else {
		out.Text = cabi.Str{}
	}
	if item.A11yName != "" {
		ptr, buf := cstr(item.A11yName)
		nameBuf = buf
		out.A11yName = cabi.Str{Len: uint32(len(item.A11yName)), Flags: cabi.StrBorrowed, Data: ptr}
	} else {
		out.A11yName = cabi.Str{}
	}
	runtime.KeepAlive(textBuf)
	runtime.KeepAlive(nameBuf)
	return int(cabi.OK)
}

// NewContextMenu creates a plain ContextMenu popup (WY_TYPE_CONTEXT_MENU, type
// 28) under parent. The native component owns layout, placement clamping,
// pointer/keyboard navigation, dismissal, accessibility and item rows; the Go
// wrapper forwards the public component API. Construction errors are recorded
// on Element.Err.
func NewContextMenu(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeContextMenu, style, TextStyle{})
}

// NewContextMenuE is the explicit error-returning variant of NewContextMenu.
func NewContextMenuE(parent *Element, style Style) (*Element, error) {
	return newElement(parent, cabi.TypeContextMenu, style, TextStyle{})
}

func (e *Element) invokeMenuAction(op string, action uint32, args ...cabi.Value) error {
	if err := e.require(op); err != nil {
		return err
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
		return contextError(e.ctx, op, status)
	}
	return nil
}

// SetDataItems installs or replaces a Go-backed List/ContextMenu data provider
// with the supplied rows. Supported item flags include DataItemFlagDisabled
// and DataItemFlagSeparator; item Height is used as the row height when the
// component defines per-item heights. The native component copies strings and
// rows during collection, so the slice is copied before returning.
func (e *Element) SetDataItems(items []DataItem) error {
	const op = "Element.SetDataItems"
	if err := e.require(op); err != nil {
		return err
	}
	ensureCallbacks()
	copied := append([]DataItem(nil), items...)
	if e.dataProviderID != 0 {
		if !dataProviders.update(e.dataProviderID, copied) {
			e.dataProviderID = 0
		}
	}
	if e.dataProviderID == 0 {
		id := dataProviders.add(e.app, copied)
		provider := cabi.DataProvider{
			StructSize: cabi.SizeofDataProvider,
			User:       id,
			Count:      dataCountCB,
			Item:       dataItemCB,
		}
		status := e.app.api.ComponentSetDataProvider(e.ctx, e.handle, &provider)
		runtime.KeepAlive(&provider)
		if status != cabi.OK {
			dataProviders.remove(id)
			return contextError(e.ctx, op, status)
		}
		e.dataProviderID = id
		return nil
	}
	status := e.app.api.ComponentNotifyData(e.ctx, e.handle, 0, ^uint32(0))
	return opError(e.ctx, op, status)
}

// NotifyData notifies the native component that all provider rows changed.
func (e *Element) NotifyData() error {
	const op = "Element.NotifyData"
	if err := e.require(op); err != nil {
		return err
	}
	status := e.app.api.ComponentNotifyData(e.ctx, e.handle, 0, ^uint32(0))
	return opError(e.ctx, op, status)
}

// ClearDataProvider detaches any data provider from this List/ContextMenu.
func (e *Element) ClearDataProvider() error {
	const op = "Element.ClearDataProvider"
	if err := e.require(op); err != nil {
		return err
	}
	status := e.app.api.ComponentSetDataProvider(e.ctx, e.handle, nil)
	if status != cabi.OK {
		return contextError(e.ctx, op, status)
	}
	if e.dataProviderID != 0 {
		dataProviders.remove(e.dataProviderID)
		e.dataProviderID = 0
	}
	return nil
}

// OpenAt opens a ContextMenu at the explicit scene-space point (x, y) through
// WY_ACTION_OPEN_AT. The native core clamps placement inside the viewport.
func (e *Element) OpenAt(x, y float32) error {
	return e.invokeMenuAction("Element.OpenAt", cabi.ActionOpenAt,
		cabi.MakeF64(float64(x)), cabi.MakeF64(float64(y)))
}

// AttachTo attaches this ContextMenu to target through WY_PROP_CONTEXT_MENU so
// a right-click on target or its descendants opens the menu at the pointer.
func (e *Element) AttachTo(target *Element) error {
	if target == nil {
		return invalidHandleError("Element.AttachTo")
	}
	return target.SetContextMenu(e)
}

// SetContextMenu attaches a ContextMenu to this element through
// WY_PROP_CONTEXT_MENU. Passing nil detaches the menu. An attached business
// menu overrides the framework default text menu for Input/TextArea/selectable
// Text descendants.
func (e *Element) SetContextMenu(menu *Element) error {
	const op = "Element.SetContextMenu"
	if menu == nil {
		return e.setHandleProp(cabi.PropContextMenu, 0, op)
	}
	if !menu.Valid() {
		return invalidHandleError(op)
	}
	return e.setHandleProp(cabi.PropContextMenu, menu.handle, op)
}

// ContextMenuHandle returns the WY_PROP_CONTEXT_MENU handle attached to this
// element, or 0 when none is attached.
func (e *Element) ContextMenuHandle() uint64 {
	value, err := e.getPropValue(cabi.PropContextMenu, "Element.ContextMenuHandle")
	if err != nil || value.Kind != cabi.ValueHandle {
		return 0
	}
	return value.Handle
}

// ContextMenu returns the attached ContextMenu wrapped as a live Element, or
// nil when none is attached.
func (e *Element) ContextMenu() *Element {
	handle := e.ContextMenuHandle()
	if handle == 0 {
		return nil
	}
	menu, err := wrapElementHandle(e.app, e.scene, e.ctx, handle, "Element.ContextMenu")
	if err != nil {
		return nil
	}
	return menu
}

func (e *Element) queryItemValue(op string, queryID uint32, index int64, consume func(cabi.QueryItem)) error {
	found := false
	err := e.queryOp(op, queryID, []cabi.Value{cabi.MakeI64(index)}, func(item *cabi.QueryItem) int {
		found = true
		consume(*item)
		return cabi.QueryStop
	})
	if err != nil {
		return err
	}
	if !found {
		return &Error{Op: op, Status: StatusInvalidState, Message: "query returned no item record"}
	}
	return nil
}

// ItemText returns the text of a List/ContextMenu row by index through
// WY_QUERY_ITEM_TEXT. The borrowed native string is copied before returning.
func (e *Element) ItemText(index int64) (string, error) {
	const op = "Element.ItemText"
	var text string
	err := e.queryItemValue(op, cabi.QueryItemText, index, func(item cabi.QueryItem) {
		if item.Value.Kind == cabi.ValueStr {
			text = cStringN(item.Value.Str.Data, item.Value.Str.Len)
		} else if item.Text.Data != nil && item.Text.Len != 0 {
			text = cStringN(item.Text.Data, item.Text.Len)
		}
	})
	if err != nil {
		return "", err
	}
	return text, nil
}

// ItemRect returns the absolute layout rect of a List/ContextMenu row by index
// through WY_QUERY_ITEM_RECT.
func (e *Element) ItemRect(index int64) (Rect, error) {
	const op = "Element.ItemRect"
	var out Rect
	foundRect := false
	err := e.queryItemValue(op, cabi.QueryItemRect, index, func(item cabi.QueryItem) {
		if item.Value.Kind == cabi.ValueRect {
			out = rectFromC(item.Value.Rect)
			foundRect = true
		}
	})
	if err != nil {
		return Rect{}, err
	}
	if !foundRect {
		return Rect{}, &Error{Op: op, Status: StatusInvalidState, Message: "item query returned no rect"}
	}
	return out, nil
}

// ItemHandle returns the native item node handle for a List/ContextMenu row
// through WY_QUERY_ITEM_AT.
func (e *Element) ItemHandle(index int64) (uint64, error) {
	const op = "Element.ItemHandle"
	var handle uint64
	found := false
	err := e.queryItemValue(op, cabi.QueryItemAt, index, func(item cabi.QueryItem) {
		if item.Value.Kind == cabi.ValueHandle {
			handle = item.Value.Handle
			found = true
		} else if item.Value.Kind == cabi.ValueU64 {
			handle = item.Value.U64
			found = true
		}
	})
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "item query returned no handle"}
	}
	return handle, nil
}
