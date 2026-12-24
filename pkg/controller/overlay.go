// SPDX-License-Identifier: Apache-2.0

package controller

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// Overlay is a thin non-owning controller for a live native overlay component
// (Popup, Modal, Tooltip, Notification or ContextMenu). It stores no open,
// order, placement or dismissal state; queries read live native records and
// actions delegate to the native overlay mechanism through pkg/wenyi.
type Overlay struct {
	*wenyi.Element
}

// NewOverlay wraps el as an overlay controller. el must be a live component
// whose native type contract supports WY_QUERY_OVERLAY_LAYER; nil/stale
// wrappers return StatusInvalidHandle and non-overlay components preserve the
// native StatusNotFound result.
func NewOverlay(el *wenyi.Element) (*Overlay, error) {
	const op = "controller.NewOverlay"
	if el == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "overlay element is nil")
	}
	if _, err := el.OverlayLayer(); err != nil {
		return nil, wrap(op, err)
	}
	return &Overlay{Element: el}, nil
}

func (o *Overlay) require(op string) (*wenyi.Element, error) {
	if o == nil || o.Element == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "overlay controller or element is nil")
	}
	if _, err := o.Element.OverlayLayer(); err != nil {
		return nil, wrap(op, err)
	}
	return o.Element, nil
}

// Show invokes the native overlay Show action (WY_ACTION_SHOW).
func (o *Overlay) Show() error {
	const op = "controller.Overlay.Show"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.Show())
}

// Hide invokes the native overlay Hide action (WY_ACTION_HIDE).
func (o *Overlay) Hide() error {
	const op = "controller.Overlay.Hide"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.Hide())
}

// Dismiss invokes the native overlay Dismiss action (WY_ACTION_DISMISS). The
// dismissal is vetoable through OnDismissRequested and uses the native
// programmatic reason.
func (o *Overlay) Dismiss() error {
	const op = "controller.Overlay.Dismiss"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.Dismiss())
}

// DismissWithReason invokes WY_ACTION_DISMISS_REASON with an explicit native
// public dismissal reason. The native core validates the reason range and
// still allows EventDismissRequested subscribers to veto the close.
func (o *Overlay) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "controller.Overlay.DismissWithReason"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.DismissWithReason(reason))
}

// OpenState returns the live WY_PROP_OPEN boolean.
func (o *Overlay) OpenState() (bool, error) {
	const op = "controller.Overlay.OpenState"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropOpen, op)
}

// OverlayLayer returns the live native overlay layer record through
// WY_QUERY_OVERLAY_LAYER. Closed overlays report Rank -1 and no open flag.
func (o *Overlay) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "controller.Overlay.OverlayLayer"
	el, err := o.require(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	layer, err := el.OverlayLayer()
	if err != nil {
		return wenyi.OverlayLayer{}, wrap(op, err)
	}
	return layer, nil
}

// OverlayPlacement returns the live native Popup placement record through
// WY_QUERY_OVERLAY_PLACEMENT. Non-Popup overlays preserve StatusNotFound.
func (o *Overlay) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "controller.Overlay.OverlayPlacement"
	el, err := o.require(op)
	if err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	placement, err := el.OverlayPlacement()
	if err != nil {
		return wenyi.OverlayPlacement{}, wrap(op, err)
	}
	return placement, nil
}

// LastDismissReason returns the live WY_PROP_LAST_DISMISS_REASON value.
func (o *Overlay) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "controller.Overlay.LastDismissReason"
	el, err := o.require(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	v, err := i64Prop(el, wenyi.PropLastDismissReason, op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return wenyi.OverlayDismissReason(v), nil
}

// OverlayInert reports the live WY_PROP_OVERLAY_INERT value: whether an
// overlay layer above the component makes it inert.
func (o *Overlay) OverlayInert() (bool, error) {
	const op = "controller.Overlay.OverlayInert"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropOverlayInert, op)
}

// SetAnchor sets WY_PROP_ANCHOR to a live element in the same scene; nil
// clears the anchor. Cross-scene, foreign-App and stale targets are rejected
// with StatusInvalidHandle before mutation.
func (o *Overlay) SetAnchor(anchor *wenyi.Element) error {
	const op = "controller.Overlay.SetAnchor"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	if err := requireRelated(op, el, anchor, "anchor"); err != nil {
		return err
	}
	return wrap(op, el.SetAnchor(anchor))
}

// AnchorHandle returns WY_PROP_ANCHOR as a raw handle (0 when unset).
func (o *Overlay) AnchorHandle() (uint64, error) {
	const op = "controller.Overlay.AnchorHandle"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return handleProp(el, wenyi.PropAnchor, op)
}

// SetTrigger sets WY_PROP_TRIGGER to a live element in the same scene; nil
// clears the trigger property. For native trigger attachment with trigger
// events and controls relations use AttachTrigger or Trigger.
func (o *Overlay) SetTrigger(trigger *wenyi.Element) error {
	const op = "controller.Overlay.SetTrigger"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	if err := requireRelated(op, el, trigger, "trigger"); err != nil {
		return err
	}
	return wrap(op, el.SetTrigger(trigger))
}

// TriggerHandle returns WY_PROP_TRIGGER as a raw handle (0 when unset).
func (o *Overlay) TriggerHandle() (uint64, error) {
	const op = "controller.Overlay.TriggerHandle"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return handleProp(el, wenyi.PropTrigger, op)
}

// AttachTrigger invokes WY_ACTION_ATTACH_TRIGGER with a live same-scene
// trigger. The native core owns trigger activation, toggle dismissal and
// trigger accessibility relations/events; this call keeps no Go registry.
func (o *Overlay) AttachTrigger(trigger *wenyi.Element) error {
	const op = "controller.Overlay.AttachTrigger"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	if trigger == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "trigger is nil")
	}
	if err := requireRelated(op, el, trigger, "trigger"); err != nil {
		return err
	}
	return wrap(op, el.AttachTrigger(trigger))
}

// DetachTrigger invokes WY_ACTION_DETACH_TRIGGER (idempotent natively).
func (o *Overlay) DetachTrigger() error {
	const op = "controller.Overlay.DetachTrigger"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.DetachTrigger())
}

// SetPlacement sets WY_PROP_PLACEMENT on a Popup/anchored overlay. Native
// validation rejects values outside PopupPlacementBottomStart..Center.
func (o *Overlay) SetPlacement(v wenyi.PopupPlacement) error {
	const op = "controller.Overlay.SetPlacement"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetPlacement(v))
}

// PlacementPreference returns the live WY_PROP_PLACEMENT value.
func (o *Overlay) PlacementPreference() (wenyi.PopupPlacement, error) {
	const op = "controller.Overlay.PlacementPreference"
	el, err := o.require(op)
	if err != nil {
		return wenyi.PopupPlacementBottomStart, err
	}
	v, err := i64Prop(el, wenyi.PropPlacement, op)
	if err != nil {
		return wenyi.PopupPlacementBottomStart, err
	}
	return wenyi.PopupPlacement(v), nil
}

// SetOffsetX sets WY_PROP_OFFSET_X.
func (o *Overlay) SetOffsetX(v float64) error {
	const op = "controller.Overlay.SetOffsetX"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetOffsetX(v))
}

// SetOffsetY sets WY_PROP_OFFSET_Y.
func (o *Overlay) SetOffsetY(v float64) error {
	const op = "controller.Overlay.SetOffsetY"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetOffsetY(v))
}

// SetOffset sets WY_PROP_OFFSET_X and WY_PROP_OFFSET_Y through one native
// component_set_many call; native validation is atomic.
func (o *Overlay) SetOffset(x, y float64) error {
	const op = "controller.Overlay.SetOffset"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetMany(map[wenyi.Property]wenyi.Value{
		wenyi.PropOffsetX: wenyi.FloatValue(x),
		wenyi.PropOffsetY: wenyi.FloatValue(y),
	}))
}

// OffsetX returns the live WY_PROP_OFFSET_X value.
func (o *Overlay) OffsetX() (float64, error) {
	const op = "controller.Overlay.OffsetX"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return f64Prop(el, wenyi.PropOffsetX, op)
}

// OffsetY returns the live WY_PROP_OFFSET_Y value.
func (o *Overlay) OffsetY() (float64, error) {
	const op = "controller.Overlay.OffsetY"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return f64Prop(el, wenyi.PropOffsetY, op)
}

// SetCollisionPadding sets WY_PROP_COLLISION_PADDING (native validates finite
// non-negative pixels).
func (o *Overlay) SetCollisionPadding(v float32) error {
	const op = "controller.Overlay.SetCollisionPadding"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCollisionPadding(v))
}

// CollisionPadding returns the live WY_PROP_COLLISION_PADDING value.
func (o *Overlay) CollisionPadding() (float32, error) {
	const op = "controller.Overlay.CollisionPadding"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	v, err := f64Prop(el, wenyi.PropCollisionPadding, op)
	if err != nil {
		return 0, err
	}
	return float32(v), nil
}

// SetArrowSize sets WY_PROP_ARROW_SIZE (native validates finite
// non-negative pixels; 0 hides the arrow).
func (o *Overlay) SetArrowSize(v float32) error {
	const op = "controller.Overlay.SetArrowSize"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetArrowSize(v))
}

// ArrowSize returns the live WY_PROP_ARROW_SIZE value.
func (o *Overlay) ArrowSize() (float32, error) {
	const op = "controller.Overlay.ArrowSize"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	v, err := f64Prop(el, wenyi.PropArrowSize, op)
	if err != nil {
		return 0, err
	}
	return float32(v), nil
}

// SetMatchAnchorWidth sets WY_PROP_MATCH_ANCHOR_WIDTH.
func (o *Overlay) SetMatchAnchorWidth(v bool) error {
	const op = "controller.Overlay.SetMatchAnchorWidth"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetMatchAnchorWidth(v))
}

// MatchAnchorWidth returns the live WY_PROP_MATCH_ANCHOR_WIDTH value.
func (o *Overlay) MatchAnchorWidth() (bool, error) {
	const op = "controller.Overlay.MatchAnchorWidth"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropMatchAnchorWidth, op)
}

// SetOverlayRTL sets WY_PROP_OVERLAY_RTL (mirrors start/end placements).
func (o *Overlay) SetOverlayRTL(v bool) error {
	const op = "controller.Overlay.SetOverlayRTL"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetOverlayRTL(v))
}

// OverlayRTL returns the live WY_PROP_OVERLAY_RTL value.
func (o *Overlay) OverlayRTL() (bool, error) {
	const op = "controller.Overlay.OverlayRTL"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropOverlayRTL, op)
}

// SetOverlayZ sets WY_PROP_OVERLAY_Z (layer z-index override).
func (o *Overlay) SetOverlayZ(v int64) error {
	const op = "controller.Overlay.SetOverlayZ"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetOverlayZ(v))
}

// OverlayZ returns the live WY_PROP_OVERLAY_Z value.
func (o *Overlay) OverlayZ() (int64, error) {
	const op = "controller.Overlay.OverlayZ"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return i64Prop(el, wenyi.PropOverlayZ, op)
}

// SetCloseOnEscape sets WY_PROP_CLOSE_ON_ESCAPE.
func (o *Overlay) SetCloseOnEscape(v bool) error {
	const op = "controller.Overlay.SetCloseOnEscape"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCloseOnEscape(v))
}

// CloseOnEscape returns the live WY_PROP_CLOSE_ON_ESCAPE value.
func (o *Overlay) CloseOnEscape() (bool, error) {
	const op = "controller.Overlay.CloseOnEscape"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCloseOnEscape, op)
}

// SetCloseOnBackdrop sets WY_PROP_CLOSE_ON_BACKDROP.
func (o *Overlay) SetCloseOnBackdrop(v bool) error {
	const op = "controller.Overlay.SetCloseOnBackdrop"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCloseOnBackdrop(v))
}

// CloseOnBackdrop returns the live WY_PROP_CLOSE_ON_BACKDROP value.
func (o *Overlay) CloseOnBackdrop() (bool, error) {
	const op = "controller.Overlay.CloseOnBackdrop"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCloseOnBackdrop, op)
}

// SetCloseOnFocusLoss sets WY_PROP_CLOSE_ON_FOCUS_LOSS.
func (o *Overlay) SetCloseOnFocusLoss(v bool) error {
	const op = "controller.Overlay.SetCloseOnFocusLoss"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetCloseOnFocusLoss(v))
}

// CloseOnFocusLoss returns the live WY_PROP_CLOSE_ON_FOCUS_LOSS value.
func (o *Overlay) CloseOnFocusLoss() (bool, error) {
	const op = "controller.Overlay.CloseOnFocusLoss"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropCloseOnFocusLoss, op)
}

// SetScrollLock sets WY_PROP_SCROLL_LOCK (locks background scrolling while
// the overlay is open).
func (o *Overlay) SetScrollLock(v bool) error {
	const op = "controller.Overlay.SetScrollLock"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetScrollLock(v))
}

// ScrollLock returns the live WY_PROP_SCROLL_LOCK value.
func (o *Overlay) ScrollLock() (bool, error) {
	const op = "controller.Overlay.ScrollLock"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropScrollLock, op)
}

// SetModal sets WY_PROP_MODAL.
func (o *Overlay) SetModal(v bool) error {
	const op = "controller.Overlay.SetModal"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetModal(v))
}

// Modal returns the live WY_PROP_MODAL value.
func (o *Overlay) Modal() (bool, error) {
	const op = "controller.Overlay.Modal"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropModal, op)
}

// SetFocusTrap sets WY_PROP_FOCUS_TRAP through Element.SetTrapFocus.
func (o *Overlay) SetFocusTrap(v bool) error {
	const op = "controller.Overlay.SetFocusTrap"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	return wrap(op, el.SetTrapFocus(v))
}

// FocusTrap returns the live WY_PROP_FOCUS_TRAP value.
func (o *Overlay) FocusTrap() (bool, error) {
	const op = "controller.Overlay.FocusTrap"
	el, err := o.require(op)
	if err != nil {
		return false, err
	}
	return boolProp(el, wenyi.PropFocusTrap, op)
}

// SetReturnFocus sets WY_PROP_RETURN_FOCUS to a live same-scene element; nil
// clears it.
func (o *Overlay) SetReturnFocus(target *wenyi.Element) error {
	const op = "controller.Overlay.SetReturnFocus"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	if err := requireRelated(op, el, target, "return focus"); err != nil {
		return err
	}
	return wrap(op, el.SetReturnFocus(target))
}

// ReturnFocusHandle returns WY_PROP_RETURN_FOCUS as a raw handle (0 when
// unset).
func (o *Overlay) ReturnFocusHandle() (uint64, error) {
	const op = "controller.Overlay.ReturnFocusHandle"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return handleProp(el, wenyi.PropReturnFocus, op)
}

// SetReturnFocusFallback sets WY_PROP_RETURN_FOCUS_FALLBACK to a live
// same-scene element; nil clears it.
func (o *Overlay) SetReturnFocusFallback(target *wenyi.Element) error {
	const op = "controller.Overlay.SetReturnFocusFallback"
	el, err := o.require(op)
	if err != nil {
		return err
	}
	if err := requireRelated(op, el, target, "return focus fallback"); err != nil {
		return err
	}
	return wrap(op, el.SetReturnFocusFallback(target))
}

// ReturnFocusFallbackHandle returns WY_PROP_RETURN_FOCUS_FALLBACK as a raw
// handle (0 when unset).
func (o *Overlay) ReturnFocusFallbackHandle() (uint64, error) {
	const op = "controller.Overlay.ReturnFocusFallbackHandle"
	el, err := o.require(op)
	if err != nil {
		return 0, err
	}
	return handleProp(el, wenyi.PropReturnFocusFallback, op)
}

// OnDismissRequested subscribes to the native vetoable dismissal request event
// through Element.OnDismissRequested. The callback runs on the owner thread; a
// true return vetoes the close. The returned subscription is caller-managed and
// must be closed with Subscription.Close for deterministic cleanup.
func (o *Overlay) OnDismissRequested(fn func(reason wenyi.OverlayDismissReason) bool) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnDismissRequested"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnDismissRequested(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnDismissed subscribes to WY_EVENT_DISMISSED with its decoded dismissal
// reason. The returned subscription is caller-managed.
func (o *Overlay) OnDismissed(fn func(reason wenyi.OverlayDismissReason)) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnDismissed"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnDismissedWithReason(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnTriggerChanged subscribes to the native trigger-changed event and reports
// the new trigger handle (0 when detached or destroyed). The returned
// subscription is caller-managed.
func (o *Overlay) OnTriggerChanged(fn func(trigger uint64)) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnTriggerChanged"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnTriggerChanged(fn)
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnOpened subscribes to the native WY_EVENT_OPENED lifecycle event. The
// returned subscription is caller-managed.
func (o *Overlay) OnOpened(fn func()) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnOpened"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnOpened(func(wenyi.Event) { fn() })
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnClosed subscribes to the native WY_EVENT_CLOSED lifecycle event. The
// returned subscription is caller-managed.
func (o *Overlay) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnClosed"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnClosed(func(wenyi.Event) { fn() })
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnShown subscribes to the native WY_EVENT_SHOWN lifecycle event. The
// returned subscription is caller-managed.
func (o *Overlay) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnShown"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnShown(func(wenyi.Event) { fn() })
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}

// OnHidden subscribes to the native WY_EVENT_HIDDEN lifecycle event. The
// returned subscription is caller-managed.
func (o *Overlay) OnHidden(fn func()) (*wenyi.Subscription, error) {
	const op = "controller.Overlay.OnHidden"
	el, err := o.require(op)
	if err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	sub, err := el.OnHidden(func(wenyi.Event) { fn() })
	if err != nil {
		return nil, wrap(op, err)
	}
	return sub, nil
}
