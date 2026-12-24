// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"errors"
	"math"
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// A11y flag bits mirrored from WY_A11Y_* in include/wenyi/wenyi.h.
const (
	A11yFlagDisabled  uint32 = cabi.A11yFlagDisabled
	A11yFlagChecked   uint32 = cabi.A11yFlagChecked
	A11yFlagSelected  uint32 = cabi.A11yFlagSelected
	A11yFlagExpanded  uint32 = cabi.A11yFlagExpanded
	A11yFlagFocusable uint32 = cabi.A11yFlagFocusable
	A11yFlagHidden    uint32 = cabi.A11yFlagHidden
	A11yFlagSecure    uint32 = cabi.A11yFlagSecure
	A11yFlagHasPopup  uint32 = cabi.A11yFlagHasPopup
	A11yFlagModal     uint32 = cabi.A11yFlagModal
	A11yFlagRequired  uint32 = cabi.A11yFlagRequired
	A11yFlagInvalid   uint32 = cabi.A11yFlagInvalid
)

// A11yInfo is the decoded accessibility snapshot returned by WY_QUERY_A11Y.
type A11yInfo struct {
	Role        A11yRole
	Flags       uint32
	Name        string
	Description string
	ValueMin    float32
	ValueMax    float32
	ValueNow    float32
	InputScope  int32
}

// LengthKind mirrors wy_length_kind for computed style lengths.
type LengthKind int32

const (
	LengthAuto    LengthKind = LengthKind(cabi.LengthAuto)
	LengthPx      LengthKind = LengthKind(cabi.LengthPx)
	LengthPercent LengthKind = LengthKind(cabi.LengthPercent)
)

// StyleLength is one computed style length (kind + value).
type StyleLength struct {
	Kind  LengthKind `json:"kind"`
	Value float32    `json:"value"`
}

func styleLengthFromC(l cabi.Length) StyleLength {
	return StyleLength{Kind: LengthKind(l.Kind), Value: l.Value}
}

// StyleSnapshot is the decoded computed wy_style record returned by
// WY_QUERY_COMPUTED_STYLE (and attached to TreeSnapshot nodes). Margin,
// padding, border width and border radius carry four values in top, right,
// bottom, left order (border radius in top-left, top-right, bottom-right,
// bottom-left order); transform carries the 6-value affine matrix.
type StyleSnapshot struct {
	Display        Display     `json:"display"`
	Position       Position    `json:"position"`
	BoxSizing      int32       `json:"box_sizing"`
	Width          StyleLength `json:"width"`
	Height         StyleLength `json:"height"`
	Left           StyleLength `json:"left"`
	Top            StyleLength `json:"top"`
	Right          StyleLength `json:"right"`
	Bottom         StyleLength `json:"bottom"`
	MinWidth       StyleLength `json:"min_width"`
	MinHeight      StyleLength `json:"min_height"`
	MaxWidth       StyleLength `json:"max_width"`
	MaxHeight      StyleLength `json:"max_height"`
	Margin         [4]float32  `json:"margin"`
	Padding        [4]float32  `json:"padding"`
	BorderWidth    [4]float32  `json:"border_width"`
	Background     Color       `json:"background"`
	BorderColor    Color       `json:"border_color"`
	BorderColors   [4]Color    `json:"border_colors"`
	BorderRadius   [4]float32  `json:"border_radius"`
	Gap            float32     `json:"gap"`
	FlexGrow       float32     `json:"flex_grow"`
	FlexShrink     float32     `json:"flex_shrink"`
	FlexBasis      StyleLength `json:"flex_basis"`
	AlignItems     Align       `json:"align_items"`
	AlignSelf      Align       `json:"align_self"`
	JustifyContent Justify     `json:"justify_content"`
	OverflowX      Overflow    `json:"overflow_x"`
	OverflowY      Overflow    `json:"overflow_y"`
	Opacity        float32     `json:"opacity"`
	ZIndex         int32       `json:"z_index"`
	Transform      [6]float32  `json:"transform"`
	Cursor         Cursor      `json:"cursor"`
	BlendMode      int32       `json:"blend_mode"`
	BlurRadius     float32     `json:"blur_radius"`
	ShadowColor    Color       `json:"shadow_color"`
	ShadowOffsetX  float32     `json:"shadow_offset_x"`
	ShadowOffsetY  float32     `json:"shadow_offset_y"`
	ShadowBlur     float32     `json:"shadow_blur"`
	// ShadowAmbientColor and its offset/blur fields describe the optional
	// secondary ambient outer shadow; alpha 0 disables it.
	ShadowAmbientColor   Color   `json:"shadow_ambient_color"`
	ShadowAmbientOffsetX float32 `json:"shadow_ambient_offset_x"`
	ShadowAmbientOffsetY float32 `json:"shadow_ambient_offset_y"`
	ShadowAmbientBlur    float32 `json:"shadow_ambient_blur"`
	// Optional style-state transition fields (wy_style.transition_*).
	TransitionDurationMS uint32          `json:"transition_duration_ms"`
	TransitionDelayMS    uint32          `json:"transition_delay_ms"`
	TransitionEasing     Easing          `json:"transition_easing"`
	TransitionProperties StyleTransition `json:"transition_properties"`
	TransitionFlags      uint32          `json:"transition_flags"`
}

func styleSnapshotFromC(raw cabi.Style) StyleSnapshot {
	return StyleSnapshot{
		Display:              Display(raw.Display),
		Position:             Position(raw.Position),
		BoxSizing:            raw.BoxSizing,
		Width:                styleLengthFromC(raw.Width),
		Height:               styleLengthFromC(raw.Height),
		Left:                 styleLengthFromC(raw.Left),
		Top:                  styleLengthFromC(raw.Top),
		Right:                styleLengthFromC(raw.Right),
		Bottom:               styleLengthFromC(raw.Bottom),
		MinWidth:             styleLengthFromC(raw.MinWidth),
		MinHeight:            styleLengthFromC(raw.MinHeight),
		MaxWidth:             styleLengthFromC(raw.MaxWidth),
		MaxHeight:            styleLengthFromC(raw.MaxHeight),
		Margin:               raw.Margin,
		Padding:              raw.Padding,
		BorderWidth:          raw.BorderWidth,
		Background:           colorFromC(raw.Background),
		BorderColor:          colorFromC(raw.BorderColor),
		BorderColors:         borderColorsFromC(raw.BorderColors),
		BorderRadius:         raw.BorderRadius,
		Gap:                  raw.Gap,
		FlexGrow:             raw.FlexGrow,
		FlexShrink:           raw.FlexShrink,
		FlexBasis:            styleLengthFromC(raw.FlexBasis),
		AlignItems:           Align(raw.AlignItems),
		AlignSelf:            Align(raw.AlignSelf),
		JustifyContent:       Justify(raw.JustifyContent),
		OverflowX:            Overflow(raw.OverflowX),
		OverflowY:            Overflow(raw.OverflowY),
		Opacity:              raw.Opacity,
		ZIndex:               raw.ZIndex,
		Transform:            raw.Transform,
		Cursor:               Cursor(raw.Cursor),
		BlendMode:            raw.BlendMode,
		BlurRadius:           raw.BlurRadius,
		ShadowColor:          colorFromC(raw.ShadowColor),
		ShadowOffsetX:        raw.ShadowOffsetX,
		ShadowOffsetY:        raw.ShadowOffsetY,
		ShadowBlur:           raw.ShadowBlur,
		ShadowAmbientColor:   colorFromC(raw.ShadowAmbientColor),
		ShadowAmbientOffsetX: raw.ShadowAmbientOffsetX,
		ShadowAmbientOffsetY: raw.ShadowAmbientOffsetY,
		ShadowAmbientBlur:    raw.ShadowAmbientBlur,
		TransitionDurationMS: raw.TransitionDurationMS,
		TransitionDelayMS:    raw.TransitionDelayMS,
		TransitionEasing:     Easing(raw.TransitionEasing),
		TransitionProperties: StyleTransition(raw.TransitionProperties),
		TransitionFlags:      raw.TransitionFlags,
	}
}

// Slot is one named child slot returned by WY_QUERY_SLOTS.
type Slot struct {
	SlotID uint32
	Flags  uint32
	Name   string
	// Child is a safe wrapper for the live child component handle. It is nil
	// for a valid empty slot (native child handle 0, including empty dynamic
	// slots). A nonzero invalid or stale child handle causes Slots to return an
	// error instead of a Slot.
	Child *Element
}

// wrapElementHandle builds a safe non-owning Element wrapper for a live
// component handle in the given scene. It validates the handle through
// ComponentGetInfo and initializes the wrapper type and style metadata.
func wrapElementHandle(app *App, scene *sceneRef, ctx unsafe.Pointer, handle uint64, op string) (*Element, error) {
	if app == nil || scene == nil || ctx == nil || handle == 0 {
		return nil, invalidHandleError(op)
	}
	var info cabi.ComponentInfo
	info.StructSize = cabi.SizeofComponentInfo
	status := app.api.ComponentGetInfo(ctx, handle, &info)
	runtime.KeepAlive(&info)
	if status != cabi.OK {
		return nil, contextError(ctx, op, status)
	}
	elem := &Element{
		app:       app,
		scene:     scene,
		ctx:       ctx,
		handle:    handle,
		typeID:    info.TypeID,
		style:     NewStyle(),
		hasStyle:  true,
		textStyle: NewTextStyle(),
	}
	// Best-effort live style metadata; the handle itself is already validated.
	if raw, err := elem.computedStyleRaw(op); err == nil {
		elem.style = Style{raw: raw, set: true}
	}
	var rawText cabi.TextStyle
	rawText.StructSize = cabi.SizeofTextStyle
	tsStatus := app.api.ComponentGetTextStyle(ctx, handle, &rawText)
	runtime.KeepAlive(&rawText)
	if tsStatus == cabi.OK && rawText.StructSize != 0 {
		rawText.StructSize = cabi.SizeofTextStyle
		elem.textStyle = TextStyle{raw: rawText, set: true}
	}
	return elem, nil
}

// Wrap returns a non-owning Element wrapper for a live component handle in
// this window's scene. It validates the handle and returns structured errors
// for closed windows, wrong-thread calls, invalid handles or native failures.
// Use it to wrap child/parent handles or IDs from a TreeSnapshot.
func (w *Window) Wrap(handle uint64) (*Element, error) {
	const op = "Window.Wrap"
	if !w.valid() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, err
	}
	return wrapElementHandle(w.app, w.scene, w.ctx, handle, op)
}

// HitTest runs the raw owner-thread scene hit test (wy_context_hit_test) at
// scene logical coordinates (x, y) and returns a non-owning Element wrapper
// for the topmost enabled/visible node under the point, or (nil, nil) when no
// node is hit. The query is read-only: it does not change hover, focus, input
// recording or paint state. It uses the current layout, so commit after layout
// changes before hit-testing. Non-finite coordinates return structured
// StatusInvalidArgument errors; closed or nil windows return
// StatusInvalidHandle and off-owner-thread calls return StatusWrongThread. The
// returned wrapper is invalidated when its node is destroyed or the window or
// App closes.
func (w *Window) HitTest(x, y float32) (*Element, error) {
	const op = "Window.HitTest"
	if !w.valid() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, err
	}
	if math.IsNaN(float64(x)) || math.IsInf(float64(x), 0) || math.IsNaN(float64(y)) || math.IsInf(float64(y), 0) {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "hit-test coordinates must be finite"}
	}
	handle := w.api.ContextHitTest(w.ctx, x, y)
	if handle == 0 {
		return nil, nil
	}
	return wrapElementHandle(w.app, w.scene, w.ctx, handle, op)
}

// Wrap returns a non-owning Element wrapper for a live component handle in the
// same scene as e (for example a child or parent handle). The receiver supplies
// the scene/context; it does not need to be the handle's parent. Structured
// errors are returned for invalid handles, wrong-thread calls and native
// failures.
func (e *Element) Wrap(handle uint64) (*Element, error) {
	const op = "Element.Wrap"
	if e == nil || e.app == nil || e.scene == nil || e.ctx == nil ||
		!e.scene.alive.Load() || e.app.closed.Load() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(e.app, e.ctx, op); err != nil {
		return nil, err
	}
	return wrapElementHandle(e.app, e.scene, e.ctx, handle, op)
}

// Children returns wrapped child elements in native child order using
// WY_QUERY_CHILDREN. The returned wrappers are non-owning views; closing the
// window/app invalidates them. Returns structured errors for stale elements or
// native query failures.
func (e *Element) Children() ([]*Element, error) {
	const op = "Element.Children"
	if err := e.require(op); err != nil {
		return nil, err
	}
	var handles []uint64
	err := e.queryOp(op, cabi.QueryChildren, nil, func(item *cabi.QueryItem) int {
		if item.Value.Kind == cabi.ValueHandle {
			handles = append(handles, item.Value.Handle)
		}
		return cabi.QueryContinue
	})
	if err != nil {
		return nil, err
	}
	if len(handles) == 0 {
		return nil, nil
	}
	children := make([]*Element, 0, len(handles))
	for _, handle := range handles {
		child, err := wrapElementHandle(e.app, e.scene, e.ctx, handle, op)
		if err != nil {
			return nil, err
		}
		children = append(children, child)
	}
	return children, nil
}

// Parent returns the wrapped parent element using WY_QUERY_PARENT. The boolean
// is false (with a nil parent and nil error) when the element has no parent
// (for example the scene root).
func (e *Element) Parent() (*Element, bool, error) {
	const op = "Element.Parent"
	if err := e.require(op); err != nil {
		return nil, false, err
	}
	var handle uint64
	found := false
	err := e.queryOp(op, cabi.QueryParent, nil, func(item *cabi.QueryItem) int {
		found = true
		if item.Value.Kind == cabi.ValueHandle {
			handle = item.Value.Handle
		}
		return cabi.QueryStop
	})
	if err != nil {
		return nil, false, err
	}
	if !found {
		return nil, false, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no parent record"}
	}
	if handle == 0 {
		return nil, false, nil
	}
	parent, err := wrapElementHandle(e.app, e.scene, e.ctx, handle, op)
	if err != nil {
		return nil, false, err
	}
	return parent, true, nil
}

// Bounds returns the absolute border-box rectangle from WY_QUERY_BOUNDS.
func (e *Element) Bounds() (Rect, error) {
	const op = "Element.Bounds"
	if err := e.require(op); err != nil {
		return Rect{}, err
	}
	var out Rect
	found := false
	err := e.queryOp(op, cabi.QueryBounds, nil, func(item *cabi.QueryItem) int {
		found = true
		if item.Value.Kind == cabi.ValueRect {
			out = rectFromC(item.Value.Rect)
		}
		return cabi.QueryStop
	})
	if err != nil {
		return Rect{}, err
	}
	if !found {
		return Rect{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no bounds record"}
	}
	return out, nil
}

func (e *Element) computedStyleRaw(op string) (cabi.Style, error) {
	if err := e.require(op); err != nil {
		return cabi.Style{}, err
	}
	var out cabi.Style
	found := false
	err := e.queryOp(op, cabi.QueryComputedStyle, nil, func(item *cabi.QueryItem) int {
		if item.Data != nil && item.DataSize >= uint64(unsafe.Sizeof(cabi.Style{})) {
			out = *(*cabi.Style)(item.Data)
			out.StructSize = cabi.SizeofStyle
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return cabi.Style{}, err
	}
	if !found {
		return cabi.Style{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no computed style"}
	}
	return out, nil
}

// ComputedStyle returns the decoded computed style from
// WY_QUERY_COMPUTED_STYLE.
func (e *Element) ComputedStyle() (StyleSnapshot, error) {
	const op = "Element.ComputedStyle"
	raw, err := e.computedStyleRaw(op)
	if err != nil {
		return StyleSnapshot{}, err
	}
	return styleSnapshotFromC(raw), nil
}

// StyleState returns the applied component style state from WY_QUERY_STYLE_STATE
// (StateNormal, StateHover, StatePressed, StateDisabled, StateFocus,
// StateSelected or StateError; 0 for nodes without component state data).
func (e *Element) StyleState() (State, error) {
	const op = "Element.StyleState"
	if err := e.require(op); err != nil {
		return 0, err
	}
	var out State
	found := false
	err := e.queryOp(op, cabi.QueryStyleState, nil, func(item *cabi.QueryItem) int {
		switch item.Value.Kind {
		case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
			out = State(item.Value.I64)
			found = true
		case cabi.ValueU64:
			out = State(item.Value.U64)
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no style state record"}
	}
	return out, nil
}

// State returns the WY_QUERY_STATE component state bitmask (ComponentState*
// bits such as ComponentStateEnabled, ComponentStateVisible and
// ComponentStateFocused).
func (e *Element) State() (uint32, error) {
	const op = "Element.State"
	if err := e.require(op); err != nil {
		return 0, err
	}
	var out uint32
	found := false
	err := e.queryOp(op, cabi.QueryState, nil, func(item *cabi.QueryItem) int {
		switch item.Value.Kind {
		case cabi.ValueU64:
			out = uint32(item.Value.U64)
			found = true
		case cabi.ValueI64:
			out = uint32(item.Value.I64)
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no state record"}
	}
	return out, nil
}

// A11y returns the accessibility snapshot from WY_QUERY_A11Y (role, flags,
// name, description, value range and input scope). Strings are copied before
// returning.
func (e *Element) A11y() (A11yInfo, error) {
	const op = "Element.A11y"
	if err := e.require(op); err != nil {
		return A11yInfo{}, err
	}
	var out A11yInfo
	found := false
	err := e.queryOp(op, cabi.QueryA11y, nil, func(item *cabi.QueryItem) int {
		if item.Data != nil && item.DataSize >= uint64(unsafe.Sizeof(cabi.A11yInfo{})) {
			raw := *(*cabi.A11yInfo)(item.Data)
			out = A11yInfo{
				Role:        A11yRole(raw.Role),
				Flags:       raw.Flags,
				Name:        cGoString(raw.Name),
				Description: cGoString(raw.Description),
				ValueMin:    raw.ValueMin,
				ValueMax:    raw.ValueMax,
				ValueNow:    raw.ValueNow,
				InputScope:  raw.InputScope,
			}
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return A11yInfo{}, err
	}
	if !found {
		return A11yInfo{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no accessibility record"}
	}
	return out, nil
}

// Slots returns the named child slots from WY_QUERY_SLOTS with wrapped child
// elements. A valid empty slot whose native child handle is 0 (including an
// empty dynamic slot) is returned with Child nil; a nonzero invalid or stale
// child handle returns an error.
func (e *Element) Slots() ([]Slot, error) {
	const op = "Element.Slots"
	if err := e.require(op); err != nil {
		return nil, err
	}
	type rawSlot struct {
		slotID uint32
		flags  uint32
		child  uint64
		name   string
	}
	var raws []rawSlot
	err := e.queryOp(op, cabi.QuerySlots, nil, func(item *cabi.QueryItem) int {
		raw := rawSlot{child: item.Value.Handle}
		if item.Data != nil && item.DataSize >= uint64(unsafe.Sizeof(cabi.Slot{})) {
			slot := *(*cabi.Slot)(item.Data)
			raw.slotID = slot.SlotID
			raw.flags = slot.Flags
			raw.child = slot.Child
			raw.name = cStringN(slot.Name.Data, slot.Name.Len)
		}
		raws = append(raws, raw)
		return cabi.QueryContinue
	})
	if err != nil {
		return nil, err
	}
	slots := make([]Slot, 0, len(raws))
	for _, raw := range raws {
		var child *Element
		if raw.child != 0 {
			var err error
			child, err = wrapElementHandle(e.app, e.scene, e.ctx, raw.child, op)
			if err != nil {
				return nil, err
			}
		}
		slots = append(slots, Slot{
			SlotID: raw.slotID,
			Flags:  raw.flags,
			Name:   raw.name,
			Child:  child,
		})
	}
	return slots, nil
}

// TreeNode is one node in a typed Window.TreeSnapshot. Kind is the lowercase
// snake_case component type (for example "button", "text", "row", "column",
// "container") or the native node kind ("box", "text", "canvas", "image",
// "view3d") for nodes without a known component type. Text is the first
// non-empty primary text property (WY_PROP_TEXT, WY_PROP_LABEL, WY_PROP_TITLE,
// WY_PROP_MESSAGE) supported by that component. Layout is the absolute
// border-box rectangle; Flags is ComponentInfo.Flags and State is the
// WY_QUERY_STATE component state bitmask.
type TreeNode struct {
	ID        uint64        `json:"id"`
	StableID  uint64        `json:"stable_id,omitempty"`
	Parent    uint64        `json:"parent"`
	TypeID    uint32        `json:"type_id"`
	NodeKind  uint32        `json:"node_kind"`
	Kind      string        `json:"kind"`
	DebugName string        `json:"debug_name,omitempty"`
	Text      string        `json:"text,omitempty"`
	Layout    Rect          `json:"layout"`
	Style     StyleSnapshot `json:"style"`
	Flags     uint32        `json:"flags"`
	State     uint32        `json:"state"`
	Children  []*TreeNode   `json:"children,omitempty"`
}

// TreeSnapshot is a typed snapshot of a window's live component tree built
// from public component queries (WY_QUERY_*). It never parses DumpTree JSON and
// holds copied values plus node IDs.
type TreeSnapshot struct {
	Root *TreeNode `json:"root"`

	byID        map[uint64]*TreeNode
	byDebugName map[string]*TreeNode
}

func componentKindName(typeID uint32) string {
	switch typeID {
	case cabi.TypeComponent:
		return "component"
	case cabi.TypeButton:
		return "button"
	case cabi.TypeIconButton:
		return "icon_button"
	case cabi.TypeCheckbox:
		return "checkbox"
	case cabi.TypeRadio:
		return "radio"
	case cabi.TypeToggle:
		return "toggle"
	case cabi.TypeRange:
		return "range"
	case cabi.TypeInput:
		return "input"
	case cabi.TypeTextArea:
		return "text_area"
	case cabi.TypeScrollArea:
		return "scroll_area"
	case cabi.TypeScrollBar:
		return "scrollbar"
	case cabi.TypeList:
		return "list"
	case cabi.TypeText:
		return "text"
	case cabi.TypeProgressBar:
		return "progress_bar"
	case cabi.TypeSpinner:
		return "spinner"
	case cabi.TypeBadge:
		return "badge"
	case cabi.TypeDivider:
		return "divider"
	case cabi.TypeSpacer:
		return "spacer"
	case cabi.TypeTooltip:
		return "tooltip"
	case cabi.TypeModal:
		return "modal"
	case cabi.TypeNotification:
		return "notification"
	case cabi.TypeFocusScope:
		return "focus_scope"
	case cabi.TypeRow:
		return "row"
	case cabi.TypeColumn:
		return "column"
	case cabi.TypeContainer:
		return "container"
	case cabi.TypeView3D:
		return "view3d"
	case cabi.TypeTerm:
		return "term"
	case cabi.TypeContextMenu:
		return "context_menu"
	case cabi.TypeMediaView:
		return "media_view"
	default:
		return ""
	}
}

func nodeKindName(kind uint32) string {
	switch kind {
	case 0:
		return "box"
	case 1:
		return "text"
	case 2:
		return "canvas"
	case 3:
		return "image"
	case 4:
		return "view3d"
	default:
		return "unknown"
	}
}

func treeNodeText(e *Element) string {
	var props []uint32
	switch e.typeID {
	case cabi.TypeText, cabi.TypeBadge, cabi.TypeInput, cabi.TypeTextArea, cabi.TypeTooltip:
		props = []uint32{cabi.PropText}
	case cabi.TypeButton, cabi.TypeCheckbox, cabi.TypeRadio, cabi.TypeToggle:
		props = []uint32{cabi.PropLabel}
	case cabi.TypeModal:
		props = []uint32{cabi.PropTitle, cabi.PropMessage}
	case cabi.TypeNotification:
		props = []uint32{cabi.PropMessage}
	case cabi.TypeMediaView:
		props = []uint32{cabi.PropMediaTitle}
	case cabi.TypeIconButton:
		if info, err := e.A11y(); err == nil && info.Name != "" {
			return info.Name
		}
		return ""
	default:
		return ""
	}
	for _, prop := range props {
		if value, err := e.getStringProp(prop, "Window.TreeSnapshot"); err == nil && value != "" {
			return value
		}
	}
	return ""
}

func treeSnapshotError(op string, err error) error {
	if err == nil {
		return nil
	}
	var structured *Error
	if errors.As(err, &structured) {
		copied := *structured
		copied.Op = op
		return &copied
	}
	return err
}

func (t *TreeSnapshot) indexNode(node *TreeNode) {
	if node == nil {
		return
	}
	if t.byID == nil {
		t.byID = make(map[uint64]*TreeNode)
	}
	if t.byDebugName == nil {
		t.byDebugName = make(map[string]*TreeNode)
	}
	if _, exists := t.byID[node.ID]; !exists {
		t.byID[node.ID] = node
	}
	if node.DebugName != "" {
		if _, exists := t.byDebugName[node.DebugName]; !exists {
			t.byDebugName[node.DebugName] = node
		}
	}
}

func (w *Window) snapshotNode(node *Element, op string, snap *TreeSnapshot, visiting map[uint64]bool) (*TreeNode, error) {
	if node == nil || !node.Valid() {
		return nil, invalidHandleError(op)
	}
	if visiting[node.handle] {
		return nil, &Error{Op: op, Status: StatusInvalidState, Message: "component tree contains a cycle"}
	}
	visiting[node.handle] = true
	defer delete(visiting, node.handle)

	info, err := node.Info()
	if err != nil {
		return nil, treeSnapshotError(op, err)
	}
	bounds, err := node.Bounds()
	if err != nil {
		return nil, treeSnapshotError(op, err)
	}
	style, err := node.ComputedStyle()
	if err != nil {
		return nil, treeSnapshotError(op, err)
	}
	state, err := node.State()
	if err != nil {
		return nil, treeSnapshotError(op, err)
	}
	children, err := node.Children()
	if err != nil {
		return nil, treeSnapshotError(op, err)
	}

	kind := componentKindName(info.TypeID)
	if kind == "" {
		kind = nodeKindName(info.NodeKind)
	}
	out := &TreeNode{
		ID:        node.handle,
		StableID:  info.StableID,
		Parent:    info.Parent,
		TypeID:    info.TypeID,
		NodeKind:  info.NodeKind,
		Kind:      kind,
		DebugName: node.DebugName(),
		Text:      treeNodeText(node),
		Layout:    bounds,
		Style:     style,
		Flags:     info.Flags,
		State:     state,
	}
	snap.indexNode(out)
	if len(children) != 0 {
		out.Children = make([]*TreeNode, 0, len(children))
		for _, child := range children {
			childNode, err := w.snapshotNode(child, op, snap, visiting)
			if err != nil {
				return nil, err
			}
			out.Children = append(out.Children, childNode)
		}
	}
	return out, nil
}

// TreeSnapshot walks the live component tree of this window through the public
// component query API (WY_QUERY_INFO/CHILDREN/PARENT/BOUNDS/COMPUTED_STYLE/
// STATE) and returns typed nodes with copied values. It is owner-thread
// confined, read-only (it does not commit, lay out or paint) and returns
// structured errors for closed windows, wrong-thread calls and query failures.
// Call Window.Commit first when the layout must reflect recent changes.
func (w *Window) TreeSnapshot() (*TreeSnapshot, error) {
	const op = "Window.TreeSnapshot"
	if !w.valid() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, err
	}
	if w.root == nil || !w.root.Valid() {
		return nil, invalidHandleError(op)
	}
	snap := &TreeSnapshot{
		byID:        make(map[uint64]*TreeNode),
		byDebugName: make(map[string]*TreeNode),
	}
	root, err := w.snapshotNode(w.root, op, snap, make(map[uint64]bool))
	if err != nil {
		return nil, err
	}
	snap.Root = root
	return snap, nil
}

// FindByID returns the node with the given native component handle, or nil.
func (t *TreeSnapshot) FindByID(id uint64) *TreeNode {
	if t == nil || t.byID == nil {
		return nil
	}
	return t.byID[id]
}

// FindByDebugName returns the first node in pre-order whose debug name exactly
// matches name, or nil when absent or when name is empty (unnamed nodes are not
// indexed). Duplicate debug names resolve to the first pre-order match.
func (t *TreeSnapshot) FindByDebugName(name string) *TreeNode {
	if t == nil || name == "" || t.byDebugName == nil {
		return nil
	}
	return t.byDebugName[name]
}

// FindByPath resolves a child-index path starting at the root: no indices
// returns the root, FindByPath(1, 0) returns root.Children[1].Children[0]. It
// returns nil for a nil snapshot, negative indices or out-of-range indices.
func (t *TreeSnapshot) FindByPath(indices ...int) *TreeNode {
	if t == nil || t.Root == nil {
		return nil
	}
	current := t.Root
	for _, index := range indices {
		if index < 0 || index >= len(current.Children) {
			return nil
		}
		current = current.Children[index]
	}
	return current
}

// PrettyJSON returns the tree snapshot as indented JSON (two-space indent with
// a trailing newline) for human debugging.
func (t *TreeSnapshot) PrettyJSON() (string, error) {
	data, err := json.MarshalIndent(t, "", "  ")
	if err != nil {
		return "", err
	}
	return string(data) + "\n", nil
}
