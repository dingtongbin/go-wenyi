// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// PopoverOptions configures a plain Popover composed over a native Popup: a
// transparent host Popup rooted at Root containing a surface Content container
// host for arbitrary caller children. Trigger and Anchor are optional live
// same-scene elements (native trigger attachment, with native trigger anchor
// fallback when Anchor is nil). Placement, offsets, collision padding, arrow
// size, match-anchor width, RTL, overlay z, close/focus/scroll/modal options and
// focus-return fields map directly to native Popup options with zero values
// explicit. Recipe/BaseOptions style the Content surface (Recipe takes
// precedence over BaseOptions.Recipe; Style/TextStyle override resolved
// Base/Text); OverlayBaseOptions styles the root Popup host. All options and
// same-scene related elements are validated before node creation; partial native
// nodes are destroyed on failure. No open/placement/dismiss/focus state or
// timers are cached or implemented in Go.
type PopoverOptions struct {
	Trigger             *wenyi.Element
	Anchor              *wenyi.Element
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
	OverlayBaseOptions BaseOptions
}

// PlainPopoverRecipe returns an explicit plain Popover Content surface Recipe
// for p: a 220px-wide palette-derived column panel with padding 12, gap 8,
// radius 6, border and palette wrapping text. It is used only when neither
// PopoverOptions.Recipe nor BaseOptions.Recipe is set.
func PlainPopoverRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(220).
			Padding(12).
			Gap(8).
			Radius(6).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(13).Color(p.Text).Wrap(true),
	}
}

func plainPopoverOverlayRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn).Padding(0).Gap(0),
		Text: wenyi.NewTextStyle().Size(13).Color(p.Text).Wrap(true),
	}
}

// Popover is a plain wrapper over a native Popup root and its Content host.
// Popup is embedded for controller/Element access; Root and Content expose the
// native views directly. Methods are nil-safe wrappers over the embedded Popup
// and controller.Overlay with no hidden state.
type Popover struct {
	*Popup
	Root    *wenyi.Element
	Content *wenyi.Element
}

// NewPopover creates a plain Popover under parent. The native Popup root uses
// a plain transparent host by default, the Content container receives the
// resolved content recipe/BaseOptions, and all popup/overlay options are applied
// through controller.Overlay. Validation runs before node creation and partial
// native nodes are destroyed on failure.
func NewPopover(parent *wenyi.Element, opts PopoverOptions) (*Popover, error) {
	const op = "components.NewPopover"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.OverlayBaseOptions); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	popupOptions := PopupOptions{
		Anchor:              opts.Anchor,
		Trigger:             opts.Trigger,
		Placement:           opts.Placement,
		OffsetX:             opts.OffsetX,
		OffsetY:             opts.OffsetY,
		CollisionPadding:    opts.CollisionPadding,
		ArrowSize:           opts.ArrowSize,
		MatchAnchorWidth:    opts.MatchAnchorWidth,
		OverlayRTL:          opts.OverlayRTL,
		OverlayZ:            opts.OverlayZ,
		CloseOnEscape:       opts.CloseOnEscape,
		CloseOnBackdrop:     opts.CloseOnBackdrop,
		CloseOnFocusLoss:    opts.CloseOnFocusLoss,
		ScrollLock:          opts.ScrollLock,
		Modal:               opts.Modal,
		FocusTrap:           opts.FocusTrap,
		ReturnFocus:         opts.ReturnFocus,
		ReturnFocusFallback: opts.ReturnFocusFallback,
		BaseOptions:         opts.OverlayBaseOptions,
	}
	if err := validatePopupOptions(op, parent, popupOptions); err != nil {
		return nil, err
	}
	rootPalette := activePalette(opts.OverlayBaseOptions.Palette)
	hostRecipe := resolveSurfaceRecipe(plainPopoverOverlayRecipe, rootPalette, popupOptions.Recipe, popupOptions.BaseOptions)
	popupOptions.Recipe = &hostRecipe
	popup, err := NewPopup(parent, popupOptions)
	if err != nil {
		return nil, err
	}
	cleanup := func() { destroyAfterError(popup.Element) }

	contentPalette := rootPalette
	if opts.BaseOptions.Palette != nil {
		contentPalette = *opts.BaseOptions.Palette
	}
	contentRecipe := resolveSurfaceRecipe(PlainPopoverRecipe, contentPalette, opts.Recipe, opts.BaseOptions)
	content, err := checkCreated(wenyi.NewContainer(popup.Element, contentRecipe.Base), op)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(content, contentRecipe, opts.BaseOptions); err != nil {
		cleanup()
		return nil, err
	}
	return &Popover{Popup: popup, Root: popup.Element, Content: content}, nil
}

func (p *Popover) popupFor(op string) (*Popup, error) {
	if p == nil || p.Popup == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "popover is nil or no longer valid")
	}
	if err := requireElement(p.Root, op); err != nil {
		return nil, err
	}
	return p.Popup, nil
}

// Show invokes the native Popup Show action.
func (p *Popover) Show() error {
	const op = "components.Popover.Show"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.Show()
}

// Hide invokes the native Popup Hide action.
func (p *Popover) Hide() error {
	const op = "components.Popover.Hide"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.Hide()
}

// Dismiss invokes the native Popup Dismiss action.
func (p *Popover) Dismiss() error {
	const op = "components.Popover.Dismiss"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.Dismiss()
}

// DismissWithReason invokes native dismissal with an explicit reason.
func (p *Popover) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Popover.DismissWithReason"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.DismissWithReason(reason)
}

// OpenState returns the live native open state.
func (p *Popover) OpenState() (bool, error) {
	const op = "components.Popover.OpenState"
	popup, err := p.popupFor(op)
	if err != nil {
		return false, err
	}
	return popup.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (p *Popover) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Popover.OverlayLayer"
	popup, err := p.popupFor(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return popup.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (p *Popover) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Popover.OverlayPlacement"
	popup, err := p.popupFor(op)
	if err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return popup.OverlayPlacement()
}

// LastDismissReason returns the native last dismissal reason.
func (p *Popover) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Popover.LastDismissReason"
	popup, err := p.popupFor(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return popup.LastDismissReason()
}

// OverlayInert reports whether an overlay layer above makes the popover inert.
func (p *Popover) OverlayInert() (bool, error) {
	const op = "components.Popover.OverlayInert"
	popup, err := p.popupFor(op)
	if err != nil {
		return false, err
	}
	return popup.OverlayInert()
}

// SetAnchor sets the native placement anchor with same-scene validation; nil
// clears it.
func (p *Popover) SetAnchor(anchor *wenyi.Element) error {
	const op = "components.Popover.SetAnchor"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.SetAnchor(anchor)
}

// AnchorHandle returns the native anchor handle (0 when unset).
func (p *Popover) AnchorHandle() (uint64, error) {
	const op = "components.Popover.AnchorHandle"
	popup, err := p.popupFor(op)
	if err != nil {
		return 0, err
	}
	return popup.AnchorHandle()
}

// AttachTrigger attaches a live same-scene trigger through the native trigger
// action.
func (p *Popover) AttachTrigger(trigger *wenyi.Element) error {
	const op = "components.Popover.AttachTrigger"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.AttachTrigger(trigger)
}

// DetachTrigger clears the native trigger binding.
func (p *Popover) DetachTrigger() error {
	const op = "components.Popover.DetachTrigger"
	popup, err := p.popupFor(op)
	if err != nil {
		return err
	}
	return popup.DetachTrigger()
}

// TriggerHandle returns the native trigger handle (0 when unset).
func (p *Popover) TriggerHandle() (uint64, error) {
	const op = "components.Popover.TriggerHandle"
	popup, err := p.popupFor(op)
	if err != nil {
		return 0, err
	}
	return popup.TriggerHandle()
}

// OnDismissRequested subscribes to the native vetoable dismissal request; true
// vetoes the close. Returned subscription is caller-managed.
func (p *Popover) OnDismissRequested(fn func(wenyi.OverlayDismissReason) bool) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnDismissRequested"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnDismissRequested(fn)
}

// OnDismissed subscribes to the native dismissed event with decoded reason.
// Returned subscription is caller-managed.
func (p *Popover) OnDismissed(fn func(wenyi.OverlayDismissReason)) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnDismissed"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnDismissed(fn)
}

// OnTriggerChanged subscribes to native trigger changes; returned subscription
// is caller-managed.
func (p *Popover) OnTriggerChanged(fn func(uint64)) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnTriggerChanged"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnTriggerChanged(fn)
}

// OnOpened subscribes to the native opened event; returned subscription is
// caller-managed.
func (p *Popover) OnOpened(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnOpened"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnOpened(fn)
}

// OnClosed subscribes to the native closed event; returned subscription is
// caller-managed.
func (p *Popover) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnClosed"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnClosed(fn)
}

// OnShown subscribes to the native shown event; returned subscription is
// caller-managed.
func (p *Popover) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnShown"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnShown(fn)
}

// OnHidden subscribes to the native hidden event; returned subscription is
// caller-managed.
func (p *Popover) OnHidden(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Popover.OnHidden"
	popup, err := p.popupFor(op)
	if err != nil {
		return nil, err
	}
	return popup.OnHidden(fn)
}
