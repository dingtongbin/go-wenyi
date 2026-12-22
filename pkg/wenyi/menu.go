// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"
	"sync"
	"unsafe"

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

// DataProvider supplies rows lazily to a List or ContextMenu. Count is
// required and returns the row count; Item, Text and RowBuilder are optional,
// but at least one must be set. When Text is set the native component prefers
// it for row text and falls back to Item when it returns an empty string.
// RowBuilder is an optional List row-template builder: each materialized row
// is a public Box host node passed to RowBuilder, which may create child
// components/nodes under host; native code clears children before recycling a
// host. Callbacks run synchronously on the owner thread during native
// component work; panics are contained and reported to the native library as
// an invalid-state status.
type DataProvider struct {
	Count      func() int
	Item       func(index int) DataItem
	Text       func(index int) string
	RowBuilder func(index int, host *Element)
}

// DataProviderInfo is the decoded wy_data_provider snapshot returned by
// Element.GetDataProvider. Installed is false when no provider is attached;
// Count, Item, Text and RowBuilder are nonzero when the corresponding native
// callback slot is populated.
type DataProviderInfo struct {
	Installed  bool
	Flags      uint32
	User       uintptr
	Count      uintptr
	Item       uintptr
	Text       uintptr
	RowBuilder uintptr
}

// dataProviderState is the Go-side table entry referenced by the native
// wy_data_provider user pointer. Callbacks run synchronously on the owner
// thread while the component collects rows. Scratch buffers keep borrowed
// callback strings alive until the native component copies them.
type dataProviderState struct {
	app        *App
	scene      *sceneRef
	handle     uint64
	hasItems   bool
	items      []DataItem
	count      func() int
	item       func(index int) DataItem
	text       func(index int) string
	rowBuilder func(index int, host *Element)

	textScratch         []byte
	nameScratch         []byte
	providerTextScratch []byte
}

type dataProviderRegistry struct {
	mu     sync.Mutex
	next   uintptr
	states map[uintptr]*dataProviderState
}

var dataProviders = &dataProviderRegistry{next: 1, states: make(map[uintptr]*dataProviderState)}

func (r *dataProviderRegistry) add(state *dataProviderState) uintptr {
	r.mu.Lock()
	defer r.mu.Unlock()
	id := r.next
	r.next++
	r.states[id] = state
	return id
}

func (r *dataProviderRegistry) get(id uintptr) *dataProviderState {
	r.mu.Lock()
	defer r.mu.Unlock()
	return r.states[id]
}

func (r *dataProviderRegistry) remove(id uintptr) {
	if id == 0 {
		return
	}
	r.mu.Lock()
	delete(r.states, id)
	r.mu.Unlock()
}

func (r *dataProviderRegistry) removeMatching(keepID uintptr, match func(*dataProviderState) bool) {
	r.mu.Lock()
	for id, state := range r.states {
		if id == keepID || state == nil {
			continue
		}
		if match(state) {
			delete(r.states, id)
		}
	}
	r.mu.Unlock()
}

func releaseDataProviderComponent(app *App, handle uint64) {
	if app == nil || handle == 0 {
		return
	}
	dataProviders.removeMatching(0, func(state *dataProviderState) bool {
		return state.app == app && state.handle == handle
	})
}

func releaseDataProviderComponentExcept(app *App, handle uint64, keepID uintptr) {
	if app == nil || handle == 0 {
		return
	}
	dataProviders.removeMatching(keepID, func(state *dataProviderState) bool {
		return state.app == app && state.handle == handle
	})
}

func releaseSceneDataProviders(scene *sceneRef) {
	if scene == nil {
		return
	}
	dataProviders.removeMatching(0, func(state *dataProviderState) bool {
		return state.scene == scene
	})
}

func releaseAppDataProviders(app *App) {
	if app == nil {
		return
	}
	dataProviders.removeMatching(0, func(state *dataProviderState) bool {
		return state.app == app
	})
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
	var count int
	switch {
	case state.count != nil:
		count = state.count()
	case state.hasItems:
		count = len(state.items)
	default:
		return int(cabi.ErrInvalidState)
	}
	if count < 0 || uint64(count) > uint64(^uint32(0)) {
		return int(cabi.ErrInvalidArgument)
	}
	*out = uint32(count)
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
	if state == nil {
		return int(cabi.ErrInvalidState)
	}
	var item DataItem
	switch {
	case state.item != nil:
		item = state.item(int(index))
	case state.hasItems:
		if uint64(index) >= uint64(len(state.items)) {
			return int(cabi.ErrInvalidArgument)
		}
		item = state.items[index]
	default:
		return int(cabi.ErrInvalidArgument)
	}
	raw := cabi.DataItem{
		StructSize: cabi.SizeofDataItem,
		Flags:      item.Flags,
		Height:     item.Height,
		A11yRole:   int32(item.A11yRole),
	}
	if item.Text != "" {
		ptr, buf := cstr(item.Text)
		state.textScratch = buf
		raw.Text = cabi.Str{Len: uint32(len(item.Text)), Flags: cabi.StrBorrowed, Data: ptr}
	} else {
		state.textScratch = nil
	}
	if item.A11yName != "" {
		ptr, buf := cstr(item.A11yName)
		state.nameScratch = buf
		raw.A11yName = cabi.Str{Len: uint32(len(item.A11yName)), Flags: cabi.StrBorrowed, Data: ptr}
	} else {
		state.nameScratch = nil
	}
	*out = raw
	return int(cabi.OK)
}

func dataTextThunk(user uintptr, index uint32, out *cabi.Str) (result int) {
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
	var text string
	switch {
	case state.text != nil:
		text = state.text(int(index))
	case state.item != nil:
		text = state.item(int(index)).Text
	case state.hasItems:
		if uint64(index) >= uint64(len(state.items)) {
			return int(cabi.ErrInvalidArgument)
		}
		text = state.items[index].Text
	default:
		return int(cabi.ErrInvalidArgument)
	}
	if text == "" {
		state.providerTextScratch = nil
		*out = cabi.Str{Flags: cabi.StrBorrowed}
		return int(cabi.OK)
	}
	ptr, buf := cstr(text)
	state.providerTextScratch = buf
	*out = cabi.Str{Len: uint32(len(text)), Flags: cabi.StrBorrowed, Data: ptr}
	return int(cabi.OK)
}

func dataRowThunk(user uintptr, ctx unsafe.Pointer, index uint32, host uint64) (result int) {
	result = int(cabi.ErrInvalidState)
	defer func() {
		if recover() != nil {
			result = int(cabi.ErrInvalidState)
		}
	}()
	state := dataProviders.get(user)
	if state == nil {
		return int(cabi.ErrInvalidState)
	}
	if state.rowBuilder == nil {
		return int(cabi.ErrUnsupported)
	}
	if ctx == nil || host == 0 {
		return int(cabi.ErrInvalidArgument)
	}
	hostElement, err := wrapElementHandle(state.app, state.scene, ctx, host, "DataProvider.RowBuilder")
	if err != nil {
		if appErr, ok := err.(*Error); ok {
			return int(appErr.Status)
		}
		return int(cabi.ErrInvalidHandle)
	}
	state.rowBuilder(int(index), hostElement)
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

// SetRowStateStyles controls WY_PROP_ROW_STATE_STYLES on a List. False (the
// default) applies state-style slots to the List host; true opts into per-row
// state recipes so host state styles are cleared and materialized rows receive
// the state styles instead. Toggling back restores host state styles.
func (e *Element) SetRowStateStyles(v bool) error {
	return e.setBoolProp(cabi.PropRowStateStyles, v, "Element.SetRowStateStyles")
}

// RowStateStyles returns WY_PROP_ROW_STATE_STYLES.
func (e *Element) RowStateStyles() bool {
	v, err := e.getBoolProp(cabi.PropRowStateStyles, "Element.RowStateStyles")
	return err == nil && v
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

func (e *Element) installDataProvider(state *dataProviderState, raw cabi.DataProvider, op string) error {
	id := dataProviders.add(state)
	raw.StructSize = cabi.SizeofDataProvider
	raw.User = id
	status := e.app.api.ComponentSetDataProvider(e.ctx, e.handle, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		dataProviders.remove(id)
		return contextError(e.ctx, op, status)
	}
	releaseDataProviderComponentExcept(e.app, e.handle, id)
	if e.dataProviderID != 0 && e.dataProviderID != id {
		dataProviders.remove(e.dataProviderID)
	}
	e.dataProviderID = id
	return nil
}

// SetDataItems installs or replaces a Go-backed List/ContextMenu data provider
// with the supplied rows. Supported item flags include DataItemFlagDisabled
// and DataItemFlagSeparator; item Height is used as the row height when the
// component defines per-item heights. The native component copies strings and
// rows during collection, so the slice is copied before returning.
func (e *Element) SetDataItems(items []DataItem) error {
	const op = "Element.SetDataItems"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	ensureCallbacks()
	copied := append([]DataItem(nil), items...)
	state := &dataProviderState{
		app:      e.app,
		scene:    e.scene,
		handle:   e.handle,
		hasItems: true,
		items:    copied,
	}
	raw := cabi.DataProvider{
		Count: dataCountCB,
		Item:  dataItemCB,
	}
	return e.installDataProvider(state, raw, op)
}

// SetDataProvider installs or replaces a lazy Go callback data provider on a
// List or ContextMenu. Count is required; Item, Text and RowBuilder are
// optional but at least one must be set. RowBuilder enables the List row
// template host for arbitrary child components. The native component copies
// callback strings before returning and the Go closure state is released on
// replacement, ClearDataProvider, Element.Destroy, Window.Close or App.Close.
// Invalid providers return StatusInvalidArgument without disturbing any
// existing provider; unsupported component types return StatusUnsupported.
func (e *Element) SetDataProvider(provider DataProvider) error {
	const op = "Element.SetDataProvider"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if provider.Count == nil || (provider.Item == nil && provider.Text == nil && provider.RowBuilder == nil) {
		return &Error{
			Op:      op,
			Status:  StatusInvalidArgument,
			Message: "data provider requires Count and Item, Text or RowBuilder",
		}
	}
	ensureCallbacks()
	raw := cabi.DataProvider{Count: dataCountCB}
	if provider.Item != nil {
		raw.Item = dataItemCB
	}
	if provider.Text != nil {
		raw.Text = dataTextCB
	}
	if provider.RowBuilder != nil {
		raw.RowBuilder = dataRowCB
	}
	state := &dataProviderState{
		app:        e.app,
		scene:      e.scene,
		handle:     e.handle,
		count:      provider.Count,
		item:       provider.Item,
		text:       provider.Text,
		rowBuilder: provider.RowBuilder,
	}
	return e.installDataProvider(state, raw, op)
}

// SetDataProviderFuncs is a convenience wrapper around SetDataProvider for
// callers that prefer separate callback arguments. Pass a DataProvider with
// RowBuilder set to install a List row template builder.
func (e *Element) SetDataProviderFuncs(count func() int, item func(index int) DataItem, text func(index int) string) error {
	return e.SetDataProvider(DataProvider{Count: count, Item: item, Text: text})
}

// GetDataProvider returns the native data provider snapshot for a List or
// ContextMenu from wy_component_get_data_provider. When no provider is
// installed Installed is false and all callback fields are zero. Unsupported
// component types return StatusUnsupported.
func (e *Element) GetDataProvider() (DataProviderInfo, error) {
	const op = "Element.GetDataProvider"
	if err := e.requireOwned(op); err != nil {
		return DataProviderInfo{}, err
	}
	raw := cabi.DataProvider{StructSize: cabi.SizeofDataProvider}
	status := e.app.api.ComponentGetDataProvider(e.ctx, e.handle, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return DataProviderInfo{}, contextError(e.ctx, op, status)
	}
	return DataProviderInfo{
		Installed:  raw.User != 0 || raw.Count != 0 || raw.Item != 0 || raw.Text != 0 || raw.RowBuilder != 0,
		Flags:      raw.Flags,
		User:       raw.User,
		Count:      raw.Count,
		Item:       raw.Item,
		Text:       raw.Text,
		RowBuilder: raw.RowBuilder,
	}, nil
}

// HasDataProvider reports whether a native data provider is attached to this
// List or ContextMenu.
func (e *Element) HasDataProvider() (bool, error) {
	info, err := e.GetDataProvider()
	if err != nil {
		return false, err
	}
	return info.Installed, nil
}

func (e *Element) notifyDataRange(start, count uint32, op string) error {
	if err := e.requireOwned(op); err != nil {
		return err
	}
	status := e.app.api.ComponentNotifyData(e.ctx, e.handle, start, count)
	return opError(e.ctx, op, status)
}

// NotifyData notifies the native component that all provider rows changed.
func (e *Element) NotifyData() error {
	return e.notifyDataRange(0, ^uint32(0), "Element.NotifyData")
}

// NotifyDataChanged notifies the native List/ContextMenu that all rows from
// its installed data provider changed. It is an alias for NotifyData and
// wraps wy_component_notify_data with start=0 and count=all.
func (e *Element) NotifyDataChanged() error {
	return e.notifyDataRange(0, ^uint32(0), "Element.NotifyDataChanged")
}

// NotifyDataRange notifies the native component that rows starting at start
// changed. count == ^uint32(0) notifies all remaining rows; the native core
// validates the range and returns StatusInvalidArgument when out of range.
func (e *Element) NotifyDataRange(start, count uint32) error {
	return e.notifyDataRange(start, count, "Element.NotifyDataRange")
}

// ClearDataProvider detaches any data provider from this List/ContextMenu and
// releases the Go callback closure state.
func (e *Element) ClearDataProvider() error {
	const op = "Element.ClearDataProvider"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	status := e.app.api.ComponentSetDataProvider(e.ctx, e.handle, nil)
	if status != cabi.OK {
		return contextError(e.ctx, op, status)
	}
	releaseDataProviderComponent(e.app, e.handle)
	e.dataProviderID = 0
	return nil
}

// OpenAt opens a ContextMenu or Popup at the explicit scene-space point (x, y)
// through WY_ACTION_OPEN_AT. The native core clamps placement inside the
// viewport. Popups use it when no anchor handle is set.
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
