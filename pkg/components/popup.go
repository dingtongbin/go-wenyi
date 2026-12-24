// SPDX-License-Identifier: Apache-2.0

package components

import (
	"github.com/dingtongbin/go-wenyi/pkg/controller"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// PopupOptions configures a plain native Popup overlay (WY_TYPE_POPUP) and its
// controller. Anchor and Trigger are optional live elements in the same App
// scene; Trigger is attached through the native trigger mechanism (which also
// provides the native anchor fallback when Anchor is nil), while Anchor sets
// WY_PROP_ANCHOR. ReturnFocus and ReturnFocusFallback set native focus-return
// options. Placement selects one of the nine native PopupPlacement values.
// OffsetX/OffsetY, CollisionPadding, ArrowSize, MatchAnchorWidth, OverlayRTL,
// OverlayZ and the close/focus/scroll/modal booleans map directly to native
// properties with zero values explicit (no hidden default policies). Recipe is
// an optional explicit popup surface Recipe (BaseOptions.Recipe is used when
// nil); BaseOptions.Style/TextStyle override its resolved Base/Text and
// BaseOptions supplies debug-name/accessibility metadata. All option values
// and related elements are validated before node creation; partial native
// nodes are destroyed on failure. The wrapper keeps no open/placement/dismiss
// cache and creates only caller-managed subscriptions.
type PopupOptions struct {
	Anchor              *wenyi.Element
	Trigger             *wenyi.Element
	Placement           wenyi.PopupPlacement
	OffsetX             float32
	OffsetY             float32
	CollisionPadding    float32
	ArrowSize           float32
	MatchAnchorWidth    bool
	OverlayRTL          bool
	OverlayZ            int64
	CloseOnEscape       bool
	CloseOnBackdrop     bool
	CloseOnFocusLoss    bool
	ScrollLock          bool
	Modal               bool
	FocusTrap           bool
	ReturnFocus         *wenyi.Element
	ReturnFocusFallback *wenyi.Element
	Recipe              *Recipe
	BaseOptions
}

// PlainPopupRecipe returns an explicit plain popup surface Recipe for p: a
// local palette-derived column surface with padding, gap, radius and border
// and palette text. It is used only when neither PopupOptions.Recipe nor
// BaseOptions.Recipe is set.
func PlainPopupRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Padding(12).
			Gap(8).
			Radius(6).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

func resolvePopupRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainPopupRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

func validPopupPlacement(v wenyi.PopupPlacement) bool {
	switch v {
	case wenyi.PopupPlacementBottomStart,
		wenyi.PopupPlacementBottomEnd,
		wenyi.PopupPlacementTopStart,
		wenyi.PopupPlacementTopEnd,
		wenyi.PopupPlacementRightStart,
		wenyi.PopupPlacementRightEnd,
		wenyi.PopupPlacementLeftStart,
		wenyi.PopupPlacementLeftEnd,
		wenyi.PopupPlacementCenter:
		return true
	default:
		return false
	}
}

func validatePopupOptionFields(op string, opts PopupOptions) error {
	if !validPopupPlacement(opts.Placement) {
		return errorf(op, wenyi.StatusInvalidArgument, "popup placement is invalid")
	}
	if !validFiniteFloat64(float64(opts.OffsetX)) || !validFiniteFloat64(float64(opts.OffsetY)) {
		return errorf(op, wenyi.StatusInvalidArgument, "popup offsets must be finite")
	}
	if !validFiniteNonNegative(opts.CollisionPadding) {
		return errorf(op, wenyi.StatusInvalidArgument, "popup collision padding must be finite and non-negative")
	}
	if !validFiniteNonNegative(opts.ArrowSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "popup arrow size must be finite and non-negative")
	}
	return validateBaseOptions(op, opts.BaseOptions)
}

func validatePopupOptions(op string, parent *wenyi.Element, opts PopupOptions) error {
	if err := requireParent(parent, op); err != nil {
		return err
	}
	if err := validatePopupOptionFields(op, opts); err != nil {
		return err
	}
	if err := validateRelatedElement(op, "anchor", parent, opts.Anchor); err != nil {
		return err
	}
	if err := validateRelatedElement(op, "trigger", parent, opts.Trigger); err != nil {
		return err
	}
	if err := validateRelatedElement(op, "return focus", parent, opts.ReturnFocus); err != nil {
		return err
	}
	return validateRelatedElement(op, "return focus fallback", parent, opts.ReturnFocusFallback)
}

func applyPopupOverlayOptions(overlay *controller.Overlay, opts PopupOptions) error {
	if err := overlay.SetPlacement(opts.Placement); err != nil {
		return err
	}
	if err := overlay.SetOffset(float64(opts.OffsetX), float64(opts.OffsetY)); err != nil {
		return err
	}
	if err := overlay.SetCollisionPadding(opts.CollisionPadding); err != nil {
		return err
	}
	if err := overlay.SetArrowSize(opts.ArrowSize); err != nil {
		return err
	}
	if err := overlay.SetMatchAnchorWidth(opts.MatchAnchorWidth); err != nil {
		return err
	}
	if err := overlay.SetOverlayRTL(opts.OverlayRTL); err != nil {
		return err
	}
	if err := overlay.SetOverlayZ(opts.OverlayZ); err != nil {
		return err
	}
	if err := overlay.SetCloseOnEscape(opts.CloseOnEscape); err != nil {
		return err
	}
	if err := overlay.SetCloseOnBackdrop(opts.CloseOnBackdrop); err != nil {
		return err
	}
	if err := overlay.SetCloseOnFocusLoss(opts.CloseOnFocusLoss); err != nil {
		return err
	}
	if err := overlay.SetScrollLock(opts.ScrollLock); err != nil {
		return err
	}
	if err := overlay.SetModal(opts.Modal); err != nil {
		return err
	}
	if err := overlay.SetFocusTrap(opts.FocusTrap); err != nil {
		return err
	}
	if opts.Anchor != nil {
		if err := overlay.SetAnchor(opts.Anchor); err != nil {
			return err
		}
	}
	if opts.ReturnFocus != nil {
		if err := overlay.SetReturnFocus(opts.ReturnFocus); err != nil {
			return err
		}
	}
	if opts.ReturnFocusFallback != nil {
		if err := overlay.SetReturnFocusFallback(opts.ReturnFocusFallback); err != nil {
			return err
		}
	}
	// Attach the trigger last: on success no later constructor failure can
	// leave the caller's trigger wired to a partially constructed popup.
	if opts.Trigger != nil {
		if err := overlay.AttachTrigger(opts.Trigger); err != nil {
			return err
		}
	}
	return nil
}

// NewPopup creates a native Popup under parent, applies the explicit resolved
// recipe/accessibility metadata and maps every PopupOptions field through
// controller.Overlay. All options and same-scene related elements are
// validated before node creation; any native failure destroys the partial
// popup subtree. The popup starts closed through the native mechanism.
func NewPopup(parent *wenyi.Element, opts PopupOptions) (*Popup, error) {
	const op = "components.NewPopup"
	if err := validatePopupOptions(op, parent, opts); err != nil {
		return nil, err
	}
	recipe := resolvePopupRecipe(opts.Recipe, opts.BaseOptions)
	el, err := wenyi.NewPopupE(parent, recipe.Base)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	overlay, err := controller.NewOverlay(el)
	if err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if err := applyPopupOverlayOptions(overlay, opts); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	return &Popup{Element: el, Overlay: overlay}, nil
}

// Popup is a plain wrapper over one native Popup element and its
// controller.Overlay. All operations delegate to the live native overlay
// mechanism through controller.Overlay; no open, order, placement or dismissal
// state is cached in Go and no Go click/outside/Escape/focus logic is added.
// The embedded Element exposes raw component properties/events and Overlay
// exposes the full controller property/query API.
type Popup struct {
	*wenyi.Element
	Overlay *controller.Overlay
}

func (p *Popup) overlayFor(op string) (*controller.Overlay, error) {
	if p == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "popup is nil or no longer valid")
	}
	return requireOverlayElement(p.Element, p.Overlay, op, "popup")
}

func requireOverlayElement(el *wenyi.Element, overlay *controller.Overlay, op, label string) (*controller.Overlay, error) {
	if overlay == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, label+" overlay controller is nil or no longer valid")
	}
	if err := requireElement(el, op); err != nil {
		return nil, err
	}
	return overlay, nil
}

// Show invokes the native Popup Show action and returns its structured error.
func (p *Popup) Show() error {
	const op = "components.Popup.Show"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Show()
}

// Hide invokes the native Popup Hide action and returns its structured error.
func (p *Popup) Hide() error {
	const op = "components.Popup.Hide"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Hide()
}

// Dismiss invokes the native Popup Dismiss action (vetoable through
// OnDismissRequested) and returns its structured error.
func (p *Popup) Dismiss() error {
	const op = "components.Popup.Dismiss"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Dismiss()
}

// DismissWithReason invokes the native Popup dismissal action with an explicit
// public OverlayDismissReason; native reason validation and veto apply.
func (p *Popup) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Popup.DismissWithReason"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.DismissWithReason(reason)
}

// OpenState returns the live native WY_PROP_OPEN state without caching.
func (p *Popup) OpenState() (bool, error) {
	const op = "components.Popup.OpenState"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return false, err
	}
	return overlay.OpenState()
}

// OverlayLayer returns the live native WY_QUERY_OVERLAY_LAYER record.
func (p *Popup) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Popup.OverlayLayer"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return overlay.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (p *Popup) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Popup.OverlayPlacement"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return overlay.OverlayPlacement()
}

// LastDismissReason returns the native last dismissal reason.
func (p *Popup) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Popup.LastDismissReason"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return overlay.LastDismissReason()
}

// OverlayInert reports whether a native overlay layer above the popup makes it
// inert.
func (p *Popup) OverlayInert() (bool, error) {
	const op = "components.Popup.OverlayInert"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return false, err
	}
	return overlay.OverlayInert()
}

// SetAnchor sets WY_PROP_ANCHOR using controller same-scene validation; nil
// clears the anchor.
func (p *Popup) SetAnchor(anchor *wenyi.Element) error {
	const op = "components.Popup.SetAnchor"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.SetAnchor(anchor)
}

// AnchorHandle returns WY_PROP_ANCHOR as a raw handle (0 when unset).
func (p *Popup) AnchorHandle() (uint64, error) {
	const op = "components.Popup.AnchorHandle"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return 0, err
	}
	return overlay.AnchorHandle()
}

// AttachTrigger attaches a live same-scene trigger through the native trigger
// action; native trigger activation, toggle dismissal and a11y wiring apply.
func (p *Popup) AttachTrigger(trigger *wenyi.Element) error {
	const op = "components.Popup.AttachTrigger"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.AttachTrigger(trigger)
}

// DetachTrigger clears the native trigger binding (idempotent natively).
func (p *Popup) DetachTrigger() error {
	const op = "components.Popup.DetachTrigger"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.DetachTrigger()
}

// TriggerHandle returns WY_PROP_TRIGGER as a raw handle (0 when unset).
func (p *Popup) TriggerHandle() (uint64, error) {
	const op = "components.Popup.TriggerHandle"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return 0, err
	}
	return overlay.TriggerHandle()
}

// OnDismissRequested subscribes to the native vetoable dismissal request; true
// vetoes the close. Returned subscription is caller-managed.
func (p *Popup) OnDismissRequested(fn func(wenyi.OverlayDismissReason) bool) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnDismissRequested"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnDismissRequested(fn)
}

// OnDismissed subscribes to the native dismissed event with decoded reason.
// Returned subscription is caller-managed.
func (p *Popup) OnDismissed(fn func(wenyi.OverlayDismissReason)) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnDismissed"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnDismissed(fn)
}

// OnTriggerChanged subscribes to native trigger changes; returned subscription
// is caller-managed.
func (p *Popup) OnTriggerChanged(fn func(uint64)) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnTriggerChanged"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnTriggerChanged(fn)
}

// OnOpened subscribes to the native opened event; returned subscription is
// caller-managed.
func (p *Popup) OnOpened(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnOpened"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnOpened(fn)
}

// OnClosed subscribes to the native closed event; returned subscription is
// caller-managed.
func (p *Popup) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnClosed"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnClosed(fn)
}

// OnShown subscribes to the native shown event; returned subscription is
// caller-managed.
func (p *Popup) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnShown"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnShown(fn)
}

// OnHidden subscribes to the native hidden event; returned subscription is
// caller-managed.
func (p *Popup) OnHidden(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popup.OnHidden"
	overlay, err := p.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnHidden(fn)
}
