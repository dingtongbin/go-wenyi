// SPDX-License-Identifier: Apache-2.0

package wenyi

import "github.com/dingtongbin/go-wenyi/internal/cabi"

// OverlayDismissReason is a public overlay dismissal reason
// (WY_OVERLAY_DISMISS_REASON_*). It is carried in dismiss request/dismissed
// event payloads and reported by WY_PROP_LAST_DISMISS_REASON.
type OverlayDismissReason int32

const (
	OverlayDismissReasonNone             OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonNone)
	OverlayDismissReasonProgrammatic     OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonProgrammatic)
	OverlayDismissReasonEscape           OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonEscape)
	OverlayDismissReasonOutsidePointer   OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonOutsidePointer)
	OverlayDismissReasonTriggerToggle    OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonTriggerToggle)
	OverlayDismissReasonFocusLoss        OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonFocusLoss)
	OverlayDismissReasonAncestorClose    OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonAncestorClose)
	OverlayDismissReasonDestroy          OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonDestroy)
	OverlayDismissReasonAnchorDestroyed  OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonAnchorDestroyed)
	OverlayDismissReasonTriggerDestroyed OverlayDismissReason = OverlayDismissReason(cabi.OverlayDismissReasonTriggerDestroyed)
)

// String returns the public reason name.
func (r OverlayDismissReason) String() string {
	switch r {
	case OverlayDismissReasonNone:
		return "none"
	case OverlayDismissReasonProgrammatic:
		return "programmatic"
	case OverlayDismissReasonEscape:
		return "escape"
	case OverlayDismissReasonOutsidePointer:
		return "outside-pointer"
	case OverlayDismissReasonTriggerToggle:
		return "trigger-toggle"
	case OverlayDismissReasonFocusLoss:
		return "focus-loss"
	case OverlayDismissReasonAncestorClose:
		return "ancestor-close"
	case OverlayDismissReasonDestroy:
		return "destroy"
	case OverlayDismissReasonAnchorDestroyed:
		return "anchor-destroyed"
	case OverlayDismissReasonTriggerDestroyed:
		return "trigger-destroyed"
	default:
		return "unknown"
	}
}

// Overlay dismissal policy bits reported by OverlayLayer.DismissPolicy
// (WY_OVERLAY_DISMISS_POLICY_*).
const (
	OverlayDismissPolicyEscape         uint32 = cabi.OverlayDismissPolicyEscape
	OverlayDismissPolicyOutsidePointer uint32 = cabi.OverlayDismissPolicyOutsidePointer
	OverlayDismissPolicyFocusLoss      uint32 = cabi.OverlayDismissPolicyFocusLoss
	OverlayDismissPolicyAncestorClose  uint32 = cabi.OverlayDismissPolicyAncestorClose
)

// Overlay placement result flags reported by OverlayPlacement.Flags
// (WY_OVERLAY_PLACEMENT_FLAG_*).
const (
	OverlayPlacementFlagFlippedX    uint32 = cabi.OverlayPlacementFlagFlippedX
	OverlayPlacementFlagFlippedY    uint32 = cabi.OverlayPlacementFlagFlippedY
	OverlayPlacementFlagShiftedX    uint32 = cabi.OverlayPlacementFlagShiftedX
	OverlayPlacementFlagShiftedY    uint32 = cabi.OverlayPlacementFlagShiftedY
	OverlayPlacementFlagRTL         uint32 = cabi.OverlayPlacementFlagRTL
	OverlayPlacementFlagMatchWidth  uint32 = cabi.OverlayPlacementFlagMatchWidth
	OverlayPlacementFlagArrow       uint32 = cabi.OverlayPlacementFlagArrow
	OverlayPlacementFlagClamped     uint32 = cabi.OverlayPlacementFlagClamped
	OverlayPlacementFlagAnchorPoint uint32 = cabi.OverlayPlacementFlagAnchorPoint
)

// Overlay layer state flags reported by OverlayLayer.Flags
// (WY_OVERLAY_LAYER_FLAG_*).
const (
	OverlayLayerFlagOpen          uint32 = cabi.OverlayLayerFlagOpen
	OverlayLayerFlagModal         uint32 = cabi.OverlayLayerFlagModal
	OverlayLayerFlagFocusTrap     uint32 = cabi.OverlayLayerFlagFocusTrap
	OverlayLayerFlagScrollLock    uint32 = cabi.OverlayLayerFlagScrollLock
	OverlayLayerFlagTopmost       uint32 = cabi.OverlayLayerFlagTopmost
	OverlayLayerFlagTopTrapping   uint32 = cabi.OverlayLayerFlagTopTrapping
	OverlayLayerFlagTopScrollLock uint32 = cabi.OverlayLayerFlagTopScrollLock
	OverlayLayerFlagInert         uint32 = cabi.OverlayLayerFlagInert
)

// OverlayPlacement is the decoded wy_overlay_placement record returned by
// Element.OverlayPlacement. Geometry is in scene layout coordinates and
// reflects the last native placement solve.
type OverlayPlacement struct {
	Flags              uint32
	RequestedPlacement PopupPlacement
	ResolvedPlacement  PopupPlacement
	Anchor             uint64
	Generation         uint32
	Viewport           Rect
	AnchorRect         Rect
	Rect               Rect
	ArrowRect          Rect
	CollisionPadding   float32
	ArrowSize          float32
	Gap                float32
}

func overlayPlacementFromC(raw cabi.OverlayPlacement) OverlayPlacement {
	return OverlayPlacement{
		Flags:              raw.Flags,
		RequestedPlacement: PopupPlacement(raw.RequestedPlacement),
		ResolvedPlacement:  PopupPlacement(raw.ResolvedPlacement),
		Anchor:             raw.Anchor,
		Generation:         raw.Generation,
		Viewport:           rectFromC(raw.Viewport),
		AnchorRect:         rectFromC(raw.AnchorRect),
		Rect:               rectFromC(raw.Rect),
		ArrowRect:          rectFromC(raw.ArrowRect),
		CollisionPadding:   raw.CollisionPadding,
		ArrowSize:          raw.ArrowSize,
		Gap:                raw.Gap,
	}
}

// OverlayLayer is the decoded wy_overlay_layer record returned by
// Element.OverlayLayer. Closed overlay components report zero open flags and
// Rank -1; non-overlay components do not have this query in their type contract
// and return StatusNotFound instead of a record.
type OverlayLayer struct {
	Flags               uint32
	TypeID              uint32
	LastDismissReason   OverlayDismissReason
	DismissPolicy       uint32
	ScrollLockDepth     uint32
	Component           uint64
	Anchor              uint64
	ReturnFocus         uint64
	ReturnFocusFallback uint64
	Order               uint64
	ZIndex              int64
	Rank                int32
}

func overlayLayerFromC(raw cabi.OverlayLayer) OverlayLayer {
	return OverlayLayer{
		Flags:               raw.Flags,
		TypeID:              raw.TypeID,
		LastDismissReason:   OverlayDismissReason(raw.LastDismissReason),
		DismissPolicy:       raw.DismissPolicy,
		ScrollLockDepth:     raw.ScrollLockDepth,
		Component:           raw.Component,
		Anchor:              raw.Anchor,
		ReturnFocus:         raw.ReturnFocus,
		ReturnFocusFallback: raw.ReturnFocusFallback,
		Order:               raw.Order,
		ZIndex:              raw.ZIndex,
		Rank:                raw.Rank,
	}
}

// OverlayLayer returns the component's live overlay layer record through
// WY_QUERY_OVERLAY_LAYER. It is supported on overlay components (Tooltip,
// Modal, Notification, ContextMenu and Popup). Closed overlay components report
// zero open flags and Rank -1; non-overlay components return StatusNotFound
// because the query is not part of their type contract.
func (e *Element) OverlayLayer() (OverlayLayer, error) {
	const op = "Element.OverlayLayer"
	var out OverlayLayer
	found := false
	err := e.queryOwned(op, cabi.QueryOverlayLayer, nil, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryOverlayLayer && item.Data != nil &&
			item.DataSize >= uint64(cabi.OverlayLayerMinSize) {
			out = overlayLayerFromC(*(*cabi.OverlayLayer)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return OverlayLayer{}, err
	}
	if !found {
		return OverlayLayer{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no overlay layer record"}
	}
	return out, nil
}

// OverlayPlacement returns the Popup's last placement solve through
// WY_QUERY_OVERLAY_PLACEMENT. It is supported only on Popup components;
// other component types return StatusNotFound because the query is not part of
// their type contract.
func (e *Element) OverlayPlacement() (OverlayPlacement, error) {
	const op = "Element.OverlayPlacement"
	var out OverlayPlacement
	found := false
	err := e.queryOwned(op, cabi.QueryOverlayPlacement, nil, func(item *cabi.QueryItem) int {
		if item.QueryID == cabi.QueryOverlayPlacement && item.Data != nil &&
			item.DataSize >= uint64(cabi.OverlayPlacementMinSize) {
			out = overlayPlacementFromC(*(*cabi.OverlayPlacement)(item.Data))
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return OverlayPlacement{}, err
	}
	if !found {
		return OverlayPlacement{}, &Error{Op: op, Status: StatusInvalidState, Message: "query returned no overlay placement record"}
	}
	return out, nil
}

func (e *Element) handleProp(prop uint32, op string) uint64 {
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return 0
	}
	switch value.Kind {
	case cabi.ValueHandle:
		return value.Handle
	case cabi.ValueU64, cabi.ValueBool:
		return value.U64
	case cabi.ValueI64, cabi.ValueIndex, cabi.ValueDurationMS:
		return uint64(value.I64)
	default:
		return 0
	}
}

// SetCollisionPadding sets WY_PROP_COLLISION_PADDING (non-negative finite
// pixels kept between the overlay and the work area edges).
func (e *Element) SetCollisionPadding(v float32) error {
	return e.setOwnedF64Prop(cabi.PropCollisionPadding, float64(v), "Element.SetCollisionPadding")
}

// CollisionPadding returns WY_PROP_COLLISION_PADDING.
func (e *Element) CollisionPadding() float32 {
	v, err := e.getF64Prop(cabi.PropCollisionPadding, "Element.CollisionPadding")
	if err != nil {
		return 0
	}
	return float32(v)
}

// SetArrowSize sets WY_PROP_ARROW_SIZE (non-negative finite pixels; 0 hides
// the arrow).
func (e *Element) SetArrowSize(v float32) error {
	return e.setOwnedF64Prop(cabi.PropArrowSize, float64(v), "Element.SetArrowSize")
}

// ArrowSize returns WY_PROP_ARROW_SIZE.
func (e *Element) ArrowSize() float32 {
	v, err := e.getF64Prop(cabi.PropArrowSize, "Element.ArrowSize")
	if err != nil {
		return 0
	}
	return float32(v)
}

// SetMatchAnchorWidth sets WY_PROP_MATCH_ANCHOR_WIDTH.
func (e *Element) SetMatchAnchorWidth(v bool) error {
	return e.setOwnedBoolProp(cabi.PropMatchAnchorWidth, v, "Element.SetMatchAnchorWidth")
}

// MatchAnchorWidth returns WY_PROP_MATCH_ANCHOR_WIDTH.
func (e *Element) MatchAnchorWidth() bool {
	v, err := e.getBoolProp(cabi.PropMatchAnchorWidth, "Element.MatchAnchorWidth")
	return err == nil && v
}

// SetOverlayRTL sets WY_PROP_OVERLAY_RTL (mirrors start/end placements).
func (e *Element) SetOverlayRTL(v bool) error {
	return e.setOwnedBoolProp(cabi.PropOverlayRTL, v, "Element.SetOverlayRTL")
}

// OverlayRTL returns WY_PROP_OVERLAY_RTL.
func (e *Element) OverlayRTL() bool {
	v, err := e.getBoolProp(cabi.PropOverlayRTL, "Element.OverlayRTL")
	return err == nil && v
}

// SetOverlayZ sets WY_PROP_OVERLAY_Z (the layer z-index override).
func (e *Element) SetOverlayZ(v int64) error {
	return e.setOwnedI64Prop(cabi.PropOverlayZ, v, "Element.SetOverlayZ")
}

// OverlayZ returns WY_PROP_OVERLAY_Z.
func (e *Element) OverlayZ() int64 {
	v, _ := e.getI64Prop(cabi.PropOverlayZ, "Element.OverlayZ")
	return v
}

// SetCloseOnFocusLoss sets WY_PROP_CLOSE_ON_FOCUS_LOSS.
func (e *Element) SetCloseOnFocusLoss(v bool) error {
	return e.setOwnedBoolProp(cabi.PropCloseOnFocusLoss, v, "Element.SetCloseOnFocusLoss")
}

// CloseOnFocusLoss returns WY_PROP_CLOSE_ON_FOCUS_LOSS.
func (e *Element) CloseOnFocusLoss() bool {
	v, err := e.getBoolProp(cabi.PropCloseOnFocusLoss, "Element.CloseOnFocusLoss")
	return err == nil && v
}

// SetScrollLock sets WY_PROP_SCROLL_LOCK (locks background scrolling while
// the overlay is open).
func (e *Element) SetScrollLock(v bool) error {
	return e.setOwnedBoolProp(cabi.PropScrollLock, v, "Element.SetScrollLock")
}

// ScrollLock returns WY_PROP_SCROLL_LOCK.
func (e *Element) ScrollLock() bool {
	v, err := e.getBoolProp(cabi.PropScrollLock, "Element.ScrollLock")
	return err == nil && v
}

// SetReturnFocusFallback sets WY_PROP_RETURN_FOCUS_FALLBACK; nil clears it.
// The fallback is used when the normal return-focus target is unavailable.
func (e *Element) SetReturnFocusFallback(target *Element) error {
	const op = "Element.SetReturnFocusFallback"
	if target == nil {
		return e.setOwnedHandleProp(cabi.PropReturnFocusFallback, 0, op)
	}
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if !target.Valid() {
		return invalidHandleError(op)
	}
	return e.setHandleProp(cabi.PropReturnFocusFallback, target.handle, op)
}

// ReturnFocusFallbackHandle returns WY_PROP_RETURN_FOCUS_FALLBACK as a raw
// component handle, or 0 when unset or unreadable.
func (e *Element) ReturnFocusFallbackHandle() uint64 {
	return e.handleProp(cabi.PropReturnFocusFallback, "Element.ReturnFocusFallbackHandle")
}

// LastDismissReason returns WY_PROP_LAST_DISMISS_REASON (read-only).
func (e *Element) LastDismissReason() OverlayDismissReason {
	v, _ := e.getI64Prop(cabi.PropLastDismissReason, "Element.LastDismissReason")
	return OverlayDismissReason(v)
}

// OverlayInert reports WY_PROP_OVERLAY_INERT (read-only): whether an overlay
// layer above this component makes it inert.
func (e *Element) OverlayInert() bool {
	v, err := e.getBoolProp(cabi.PropOverlayInert, "Element.OverlayInert")
	return err == nil && v
}

// SetTrigger sets WY_PROP_TRIGGER to a trigger component handle; nil or a zero
// handle detaches the trigger. A nil argument clears the property.
func (e *Element) SetTrigger(trigger *Element) error {
	const op = "Element.SetTrigger"
	if trigger == nil {
		return e.setOwnedHandleProp(cabi.PropTrigger, 0, op)
	}
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if !trigger.Valid() {
		return invalidHandleError(op)
	}
	return e.setHandleProp(cabi.PropTrigger, trigger.handle, op)
}

// TriggerHandle returns WY_PROP_TRIGGER as a raw component handle, or 0 when
// detached.
func (e *Element) TriggerHandle() uint64 {
	return e.handleProp(cabi.PropTrigger, "Element.TriggerHandle")
}

// AttachTrigger invokes WY_ACTION_ATTACH_TRIGGER with trigger's handle. The
// trigger must be non-nil and valid; last attach wins for one overlay.
func (e *Element) AttachTrigger(trigger *Element) error {
	const op = "Element.AttachTrigger"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if trigger == nil || !trigger.Valid() {
		return invalidHandleError(op)
	}
	return e.invokeHandle(cabi.ActionAttachTrigger, trigger.handle)
}

// DetachTrigger invokes WY_ACTION_DETACH_TRIGGER (idempotent).
func (e *Element) DetachTrigger() error {
	return e.invokeOwnedNoArgs("Element.DetachTrigger", cabi.ActionDetachTrigger)
}

// DismissWithReason invokes WY_ACTION_DISMISS_REASON with reason. Native
// validation accepts the public dismissal reasons 1..5 (Programmatic through
// FocusLoss) and rejects other values with StatusInvalidArgument. The close is
// still vetoable through EventDismissRequested.
func (e *Element) DismissWithReason(reason OverlayDismissReason) error {
	return e.invokeOwnedI64("Element.DismissWithReason", cabi.ActionDismissReason, int64(reason))
}

// OnDismissRequested subscribes to WY_EVENT_DISMISS_REQUESTED. The callback
// receives the proposed WY_OVERLAY_DISMISS_REASON_* and returns true to veto
// the close (WY_EVENT_STOP) or false to allow it.
func (e *Element) OnDismissRequested(fn func(reason OverlayDismissReason) bool) (*Subscription, error) {
	const op = "Element.OnDismissRequested"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.SubscribeResult(EventClassMask(cabi.EventClassLifecycle), cabi.EventDismissRequested, func(ev Event) EventResult {
		if fn(OverlayDismissReason(ev.Int64)) {
			return EventStop
		}
		return EventContinue
	})
}

// OnDismissedWithReason subscribes to WY_EVENT_DISMISSED and decodes the
// dismissal reason from payload.i64.
func (e *Element) OnDismissedWithReason(fn func(reason OverlayDismissReason)) (*Subscription, error) {
	const op = "Element.OnDismissedWithReason"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventDismissed, func(ev Event) {
		fn(OverlayDismissReason(ev.Int64))
	})
}

// OnTriggerChanged subscribes to WY_EVENT_TRIGGER_CHANGED; the callback
// receives the new trigger handle (0 when detached or destroyed).
func (e *Element) OnTriggerChanged(fn func(trigger uint64)) (*Subscription, error) {
	const op = "Element.OnTriggerChanged"
	if err := e.requireOwned(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClassLifecycle), cabi.EventTriggerChanged, func(ev Event) {
		fn(uint64(ev.Int64))
	})
}
