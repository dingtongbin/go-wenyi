// SPDX-License-Identifier: Apache-2.0

package components

import (
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// SheetSide selects the native Popup placement preference used by a Sheet.
// The zero value is SheetTop. Values map to native PopupPlacement preferences:
// Top -> TopStart, Right -> RightStart, Bottom -> BottomStart and Left ->
// LeftStart. Native Popup has no edge-docked fill/stretch layout; the popup is
// anchored (by default to its parent) and native placement/clamping resolves the
// final rect. No custom placement math, slide transform, presence animation or
// timer is added.
type SheetSide int32

const (
	SheetTop SheetSide = iota
	SheetRight
	SheetBottom
	SheetLeft
)

// SheetOptions configures a plain Sheet composed over a native Popup. Side maps
// to native Popup placement preference and Anchor optionally overrides the
// placement anchor (default: parent). Width/Height are optional finite
// non-negative pixel overrides applied to the Content panel style; zero leaves
// the explicit PlainSheetRecipe geometry (360x200 for top/bottom, 320x360 for
// left/right). Title/Description, Trigger, Modal/Close/Focus/Scroll, focus
// return and all Recipe/BaseOptions fields follow DialogOptions semantics:
// Recipe/BaseOptions style the Content panel, OverlayBaseOptions styles the
// root Popup host, and Header/Body/Footer/Title/Description BaseOptions style
// those parts. The root defaults to A11yRoleDialog with Title/Description
// name/description fallbacks and labelled_by/described_by relations. All
// options and same-scene related elements are validated before node creation;
// partial native nodes are destroyed on failure. No state is cached.
type SheetOptions struct {
	Title               string
	Description         string
	Side                SheetSide
	Width               float32
	Height              float32
	Trigger             *wenyi.Element
	Anchor              *wenyi.Element
	OffsetX             float32
	OffsetY             float32
	Modal               bool
	CloseOnEscape       bool
	CloseOnBackdrop     bool
	CloseOnFocusLoss    bool
	ScrollLock          bool
	FocusTrap           bool
	ReturnFocus         *wenyi.Element
	ReturnFocusFallback *wenyi.Element
	Recipe              *Recipe
	BaseOptions
	OverlayBaseOptions     BaseOptions
	HeaderBaseOptions      BaseOptions
	BodyBaseOptions        BaseOptions
	FooterBaseOptions      BaseOptions
	TitleBaseOptions       BaseOptions
	DescriptionBaseOptions BaseOptions
}

func normalizedSheetSide(side SheetSide) SheetSide {
	switch side {
	case SheetTop, SheetRight, SheetBottom, SheetLeft:
		return side
	default:
		return SheetRight
	}
}

func validSheetSide(side SheetSide) bool {
	switch side {
	case SheetTop, SheetRight, SheetBottom, SheetLeft:
		return true
	default:
		return false
	}
}

func sheetPlacement(side SheetSide) wenyi.PopupPlacement {
	switch side {
	case SheetTop:
		return wenyi.PopupPlacementTopStart
	case SheetRight:
		return wenyi.PopupPlacementRightStart
	case SheetBottom:
		return wenyi.PopupPlacementBottomStart
	case SheetLeft:
		return wenyi.PopupPlacementLeftStart
	default:
		return wenyi.PopupPlacementRightStart
	}
}

// PlainSheetRecipe returns an explicit plain Sheet Content panel Recipe for side
// and palette p. Top/bottom default to 360x200 and left/right to 320x360 with
// palette background/border, padding 16 and gap 12. Invalid sides fall back to
// SheetRight for this value helper; NewSheet rejects invalid sides.
func PlainSheetRecipe(side SheetSide, p Palette) Recipe {
	side = normalizedSheetSide(side)
	width, height := float32(320), float32(360)
	if side == SheetTop || side == SheetBottom {
		width, height = 360, 200
	}
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(width).
			Height(height).
			Padding(16).
			Gap(12).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

// Sheet is the edge-oriented compound overlay shape promoted from Dialog: Root,
// Overlay, Popup, Content, Header, Body, Footer, Title and Description are the
// same live native views, with Side recording the requested side mapping. All
// controller methods are nil-safe wrappers over the embedded Dialog.
type Sheet struct {
	*Dialog
	Side SheetSide
}

// NewSheet creates a plain Sheet over a native Popup under parent. Side maps to
// native placement preference; Anchor defaults to parent so placement resolves
// around the host bounds through native Popup logic. Width/Height override only
// the Content panel dimensions. Validation occurs before node creation and any
// partial native nodes are destroyed on failure.
func NewSheet(parent *wenyi.Element, opts SheetOptions) (*Sheet, error) {
	const op = "components.NewSheet"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if !validSheetSide(opts.Side) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "sheet side is invalid")
	}
	if !validFiniteNonNegative(opts.Width) || !validFiniteNonNegative(opts.Height) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "sheet width and height must be finite and non-negative")
	}
	if !validFiniteFloat64(float64(opts.OffsetX)) || !validFiniteFloat64(float64(opts.OffsetY)) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "sheet offsets must be finite")
	}
	anchor := opts.Anchor
	if anchor == nil {
		anchor = parent
	}
	overlayBase := prepareDialogOverlayBase(opts.OverlayBaseOptions, opts.Title, opts.Description)
	popupOptions := PopupOptions{
		Anchor:              anchor,
		Trigger:             opts.Trigger,
		Placement:           sheetPlacement(opts.Side),
		OffsetX:             opts.OffsetX,
		OffsetY:             opts.OffsetY,
		CloseOnEscape:       opts.CloseOnEscape,
		CloseOnBackdrop:     opts.CloseOnBackdrop,
		CloseOnFocusLoss:    opts.CloseOnFocusLoss,
		ScrollLock:          opts.ScrollLock,
		Modal:               opts.Modal,
		FocusTrap:           opts.FocusTrap,
		ReturnFocus:         opts.ReturnFocus,
		ReturnFocusFallback: opts.ReturnFocusFallback,
		BaseOptions:         overlayBase,
	}
	side := opts.Side
	cfg := dialogSurfaceConfig{
		title:           opts.Title,
		description:     opts.Description,
		popupOptions:    popupOptions,
		contentRecipe:   opts.Recipe,
		contentBase:     opts.BaseOptions,
		headerBase:      opts.HeaderBaseOptions,
		bodyBase:        opts.BodyBaseOptions,
		footerBase:      opts.FooterBaseOptions,
		titleBase:       opts.TitleBaseOptions,
		descriptionBase: opts.DescriptionBaseOptions,
		defaultContent: func(p Palette) Recipe {
			return PlainSheetRecipe(side, p)
		},
		defaultOverlay: plainDialogOverlayRecipe,
	}
	if opts.Width > 0 || opts.Height > 0 {
		width, height := opts.Width, opts.Height
		cfg.adjustContent = func(style *wenyi.Style) {
			if width > 0 {
				*style = style.Width(width)
			}
			if height > 0 {
				*style = style.Height(height)
			}
		}
	}
	dialog, err := newDialogSurface(parent, op, cfg)
	if err != nil {
		return nil, err
	}
	return &Sheet{Dialog: dialog, Side: side}, nil
}

func (s *Sheet) dialogFor(op string) (*Dialog, error) {
	if s == nil || s.Dialog == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "sheet is nil or no longer valid")
	}
	if err := requireElement(s.Dialog.Root, op); err != nil {
		return nil, err
	}
	return s.Dialog, nil
}

// Show invokes the native Popup Show action.
func (s *Sheet) Show() error {
	const op = "components.Sheet.Show"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.Show()
}

// Hide invokes the native Popup Hide action.
func (s *Sheet) Hide() error {
	const op = "components.Sheet.Hide"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.Hide()
}

// Dismiss invokes the native Popup Dismiss action.
func (s *Sheet) Dismiss() error {
	const op = "components.Sheet.Dismiss"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.Dismiss()
}

// DismissWithReason invokes native dismissal with an explicit reason.
func (s *Sheet) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Sheet.DismissWithReason"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.DismissWithReason(reason)
}

// OpenState returns the live native open state.
func (s *Sheet) OpenState() (bool, error) {
	const op = "components.Sheet.OpenState"
	d, err := s.dialogFor(op)
	if err != nil {
		return false, err
	}
	return d.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (s *Sheet) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Sheet.OverlayLayer"
	d, err := s.dialogFor(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return d.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (s *Sheet) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Sheet.OverlayPlacement"
	d, err := s.dialogFor(op)
	if err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return d.OverlayPlacement()
}

// LastDismissReason returns the native last dismissal reason.
func (s *Sheet) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Sheet.LastDismissReason"
	d, err := s.dialogFor(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return d.LastDismissReason()
}

// OverlayInert reports whether an overlay layer above makes the sheet inert.
func (s *Sheet) OverlayInert() (bool, error) {
	const op = "components.Sheet.OverlayInert"
	d, err := s.dialogFor(op)
	if err != nil {
		return false, err
	}
	return d.OverlayInert()
}

// SetAnchor sets the native placement anchor with same-scene validation; nil
// clears it.
func (s *Sheet) SetAnchor(anchor *wenyi.Element) error {
	const op = "components.Sheet.SetAnchor"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.SetAnchor(anchor)
}

// AnchorHandle returns the native anchor handle (0 when unset).
func (s *Sheet) AnchorHandle() (uint64, error) {
	const op = "components.Sheet.AnchorHandle"
	d, err := s.dialogFor(op)
	if err != nil {
		return 0, err
	}
	return d.AnchorHandle()
}

// AttachTrigger attaches a live same-scene trigger through the native trigger
// action.
func (s *Sheet) AttachTrigger(trigger *wenyi.Element) error {
	const op = "components.Sheet.AttachTrigger"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.AttachTrigger(trigger)
}

// DetachTrigger clears the native trigger binding.
func (s *Sheet) DetachTrigger() error {
	const op = "components.Sheet.DetachTrigger"
	d, err := s.dialogFor(op)
	if err != nil {
		return err
	}
	return d.DetachTrigger()
}

// TriggerHandle returns the native trigger handle (0 when unset).
func (s *Sheet) TriggerHandle() (uint64, error) {
	const op = "components.Sheet.TriggerHandle"
	d, err := s.dialogFor(op)
	if err != nil {
		return 0, err
	}
	return d.TriggerHandle()
}

// OnDismissRequested subscribes to the native vetoable dismissal request; true
// vetoes the close. Returned subscription is caller-managed.
func (s *Sheet) OnDismissRequested(fn func(wenyi.OverlayDismissReason) bool) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnDismissRequested"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnDismissRequested(fn)
}

// OnDismissed subscribes to the native dismissed event with decoded reason.
// Returned subscription is caller-managed.
func (s *Sheet) OnDismissed(fn func(wenyi.OverlayDismissReason)) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnDismissed"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnDismissed(fn)
}

// OnTriggerChanged subscribes to native trigger changes; returned subscription
// is caller-managed.
func (s *Sheet) OnTriggerChanged(fn func(uint64)) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnTriggerChanged"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnTriggerChanged(fn)
}

// OnOpened subscribes to the native opened event; returned subscription is
// caller-managed.
func (s *Sheet) OnOpened(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnOpened"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnOpened(fn)
}

// OnClosed subscribes to the native closed event; returned subscription is
// caller-managed.
func (s *Sheet) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnClosed"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnClosed(fn)
}

// OnShown subscribes to the native shown event; returned subscription is
// caller-managed.
func (s *Sheet) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnShown"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnShown(fn)
}

// OnHidden subscribes to the native hidden event; returned subscription is
// caller-managed.
func (s *Sheet) OnHidden(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Sheet.OnHidden"
	d, err := s.dialogFor(op)
	if err != nil {
		return nil, err
	}
	return d.OnHidden(fn)
}
