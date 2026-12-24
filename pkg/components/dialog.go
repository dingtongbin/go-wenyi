// SPDX-License-Identifier: Apache-2.0

package components

import (
	"github.com/dingtongbin/go-wenyi/pkg/controller"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// DialogOptions configures a plain Dialog composed over a native Popup:
// a centered modal-capable Popup root containing a surface Content panel with
// Header (Title/Description), arbitrary Body host and Footer host. Title and
// Description are validated UTF-8 strings; empty values create hidden nodes and
// skip labelled/described relations. Trigger optionally attaches the native
// overlay trigger. Anchor optionally overrides the native placement anchor
// (default: the Dialog parent, with native PopupPlacementCenter); Modal,
// CloseOnEscape, CloseOnBackdrop, CloseOnFocusLoss, ScrollLock and FocusTrap map
// directly to native options with zero values explicit (no implicit modal or
// close policies). ReturnFocus/ReturnFocusFallback map to native focus return.
//
// Recipe/BaseOptions style the Content panel (Recipe takes precedence over
// BaseOptions.Recipe; Style/TextStyle override resolved Base/Text).
// OverlayBaseOptions styles the root Popup host (default plain transparent
// host); HeaderBaseOptions, BodyBaseOptions, FooterBaseOptions,
// TitleBaseOptions and DescriptionBaseOptions configure those parts. The root
// defaults to native A11yRoleDialog and uses Title/Description as explicit
// accessible name/description fallbacks when OverlayBaseOptions leaves them
// empty; non-empty Title/Description also set labelled_by/described_by. The
// core public role set contains A11yRoleDialog and native Popup sets the modal
// a11y flag when Modal is enabled; no synthetic role is invented.
//
// No open state, timers, animation runtime, focus engine or second runtime is
// stored in Go. All option values and same-scene related elements are validated
// before node creation; partial native nodes (and any attached trigger) are
// destroyed/unbound on failure.
type DialogOptions struct {
	Title               string
	Description         string
	Trigger             *wenyi.Element
	Anchor              *wenyi.Element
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

// PlainDialogOverlayRecipe returns the explicit plain host recipe used for a
// Dialog's root Popup: a column host with zero padding/gap and palette text.
// It is used only when OverlayBaseOptions has no Recipe/Style/TextStyle.
func plainDialogOverlayRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn).Padding(0).Gap(0),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

// PlainDialogRecipe returns the explicit plain Dialog Content panel Recipe for
// p: a 360px palette-derived surface with 16px padding/gap 12, radius 8,
// border and palette text. It is used when DialogOptions.Recipe and
// BaseOptions.Recipe are both nil.
func PlainDialogRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			Width(360).
			Padding(16).
			Gap(12).
			Radius(8).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

func plainDialogHeaderRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn).WidthPercent(100).Gap(6),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

func plainDialogBodyRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn).WidthPercent(100).Gap(8),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

func plainDialogFooterRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			WidthPercent(100).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyEnd).
			Gap(8),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(true),
	}
}

func plainDialogTitleRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().WidthPercent(100),
		Text: wenyi.NewTextStyle().FontWeight(600).Size(18).Color(p.Text).Wrap(true),
	}
}

func plainDialogDescriptionRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().WidthPercent(100),
		Text: wenyi.NewTextStyle().Size(13).Color(p.MutedText).Wrap(true),
	}
}

func resolveSurfaceRecipe(defaultFactory func(Palette) Recipe, fallback Palette, explicit *Recipe, base BaseOptions) Recipe {
	palette := fallback
	if base.Palette != nil {
		palette = *base.Palette
	}
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = defaultFactory(palette)
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

// Dialog is a plain compound overlay view: Root (native Popup element), Overlay
// (thin controller), Popup wrapper, Content surface, Header containing
// Title/Description nodes, arbitrary Body child host and Footer host. Body and
// Footer are normal native containers; callers add arbitrary components under
// Body (or Header/Footer) using public constructors. No state is cached.
type Dialog struct {
	Root        *wenyi.Element
	Overlay     *controller.Overlay
	Popup       *Popup
	Content     *wenyi.Element
	Header      *wenyi.Element
	Body        *wenyi.Element
	Footer      *wenyi.Element
	Title       *wenyi.Element
	Description *wenyi.Element
}

type dialogSurfaceConfig struct {
	title           string
	description     string
	popupOptions    PopupOptions
	contentRecipe   *Recipe
	contentBase     BaseOptions
	headerBase      BaseOptions
	bodyBase        BaseOptions
	footerBase      BaseOptions
	titleBase       BaseOptions
	descriptionBase BaseOptions
	defaultContent  func(Palette) Recipe
	defaultOverlay  func(Palette) Recipe
	adjustContent   func(*wenyi.Style)
}

func newDialogSurface(parent *wenyi.Element, op string, cfg dialogSurfaceConfig) (*Dialog, error) {
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "title", cfg.title); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "description", cfg.description); err != nil {
		return nil, err
	}
	for _, base := range []BaseOptions{
		cfg.contentBase, cfg.headerBase, cfg.bodyBase, cfg.footerBase,
		cfg.titleBase, cfg.descriptionBase,
	} {
		if err := validateBaseOptions(op, base); err != nil {
			return nil, err
		}
	}
	popupOptions := cfg.popupOptions
	if err := validatePopupOptions(op, parent, popupOptions); err != nil {
		return nil, err
	}
	if cfg.titleBase.A11y.Role == 0 {
		cfg.titleBase.A11y.Role = wenyi.A11yRoleLabel
	}

	rootPalette := activePalette(popupOptions.BaseOptions.Palette)
	hostRecipe := resolveSurfaceRecipe(cfg.defaultOverlay, rootPalette, popupOptions.Recipe, popupOptions.BaseOptions)
	popupOptions.Recipe = &hostRecipe
	popup, err := NewPopup(parent, popupOptions)
	if err != nil {
		return nil, err
	}
	cleanup := func() { destroyAfterError(popup.Element) }

	contentPalette := rootPalette
	if cfg.contentBase.Palette != nil {
		contentPalette = *cfg.contentBase.Palette
	}
	contentRecipe := resolveSurfaceRecipe(cfg.defaultContent, contentPalette, cfg.contentRecipe, cfg.contentBase)
	contentRecipe.Base = contentRecipe.Base.Display(wenyi.DisplayColumn)
	if cfg.adjustContent != nil {
		cfg.adjustContent(&contentRecipe.Base)
	}
	content, err := checkCreated(wenyi.NewContainer(popup.Element, contentRecipe.Base), op)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(content, contentRecipe, cfg.contentBase); err != nil {
		cleanup()
		return nil, err
	}

	headerRecipe := resolveSurfaceRecipe(plainDialogHeaderRecipe, contentPalette, nil, cfg.headerBase)
	headerRecipe.Base = headerRecipe.Base.Display(wenyi.DisplayColumn)
	header, err := checkCreated(wenyi.NewColumn(content, headerRecipe.Base), op)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(header, headerRecipe, cfg.headerBase); err != nil {
		cleanup()
		return nil, err
	}

	bodyRecipe := resolveSurfaceRecipe(plainDialogBodyRecipe, contentPalette, nil, cfg.bodyBase)
	bodyRecipe.Base = bodyRecipe.Base.Display(wenyi.DisplayColumn)
	body, err := checkCreated(wenyi.NewContainer(content, bodyRecipe.Base), op)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(body, bodyRecipe, cfg.bodyBase); err != nil {
		cleanup()
		return nil, err
	}

	footerRecipe := resolveSurfaceRecipe(plainDialogFooterRecipe, contentPalette, nil, cfg.footerBase)
	footerRecipe.Base = footerRecipe.Base.Display(wenyi.DisplayRow)
	footer, err := checkCreated(wenyi.NewRow(content, footerRecipe.Base), op)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(footer, footerRecipe, cfg.footerBase); err != nil {
		cleanup()
		return nil, err
	}

	titleRecipe := resolveSurfaceRecipe(plainDialogTitleRecipe, contentPalette, nil, cfg.titleBase)
	titleNode, err := wenyi.NewTextE(header, cfg.title, titleRecipe.Base, titleRecipe.Text)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(titleNode, titleRecipe, cfg.titleBase); err != nil {
		cleanup()
		return nil, err
	}
	if cfg.title == "" {
		if err := titleNode.SetVisible(false); err != nil {
			cleanup()
			return nil, err
		}
	}

	descriptionRecipe := resolveSurfaceRecipe(plainDialogDescriptionRecipe, contentPalette, nil, cfg.descriptionBase)
	descriptionNode, err := wenyi.NewTextE(header, cfg.description, descriptionRecipe.Base, descriptionRecipe.Text)
	if err != nil {
		cleanup()
		return nil, err
	}
	if err := applyResolvedRecipe(descriptionNode, descriptionRecipe, cfg.descriptionBase); err != nil {
		cleanup()
		return nil, err
	}
	if cfg.description == "" {
		if err := descriptionNode.SetVisible(false); err != nil {
			cleanup()
			return nil, err
		}
	}

	if cfg.title != "" {
		if err := SetLabelledBy(popup.Element, titleNode); err != nil {
			cleanup()
			return nil, err
		}
	}
	if cfg.description != "" {
		if err := SetDescribedBy(popup.Element, descriptionNode); err != nil {
			cleanup()
			return nil, err
		}
	}

	return &Dialog{
		Root:        popup.Element,
		Overlay:     popup.Overlay,
		Popup:       popup,
		Content:     content,
		Header:      header,
		Body:        body,
		Footer:      footer,
		Title:       titleNode,
		Description: descriptionNode,
	}, nil
}

func prepareDialogOverlayBase(base BaseOptions, title, description string) BaseOptions {
	if base.A11y.Role == 0 {
		base.A11y.Role = wenyi.A11yRoleDialog
	}
	if base.A11y.Name == "" && title != "" {
		base.A11y.Name = title
	}
	if base.A11y.Description == "" && description != "" {
		base.A11y.Description = description
	}
	return base
}

// NewDialog creates a plain Dialog over a native Popup under parent. The popup
// is anchored to opts.Anchor (or parent by default) with native Center placement
// so the Content panel is centered in its host; trigger, modal/focus/close/
// scroll options and related element ownership are validated before node
// creation. Partial native nodes are destroyed on failure.
func NewDialog(parent *wenyi.Element, opts DialogOptions) (*Dialog, error) {
	const op = "components.NewDialog"
	anchor := opts.Anchor
	if anchor == nil {
		anchor = parent
	}
	overlayBase := prepareDialogOverlayBase(opts.OverlayBaseOptions, opts.Title, opts.Description)
	popupOptions := PopupOptions{
		Anchor:              anchor,
		Trigger:             opts.Trigger,
		Placement:           wenyi.PopupPlacementCenter,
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
		defaultContent:  PlainDialogRecipe,
		defaultOverlay:  plainDialogOverlayRecipe,
	}
	return newDialogSurface(parent, op, cfg)
}

func (d *Dialog) overlayFor(op string) (*controller.Overlay, error) {
	if d == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "dialog is nil or no longer valid")
	}
	return requireOverlayElement(d.Root, d.Overlay, op, "dialog")
}

// Show invokes the native Popup Show action.
func (d *Dialog) Show() error {
	const op = "components.Dialog.Show"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Show()
}

// Hide invokes the native Popup Hide action.
func (d *Dialog) Hide() error {
	const op = "components.Dialog.Hide"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Hide()
}

// Dismiss invokes the native Popup Dismiss action.
func (d *Dialog) Dismiss() error {
	const op = "components.Dialog.Dismiss"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.Dismiss()
}

// DismissWithReason invokes native dismissal with an explicit reason.
func (d *Dialog) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Dialog.DismissWithReason"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.DismissWithReason(reason)
}

// OpenState returns the live native open state.
func (d *Dialog) OpenState() (bool, error) {
	const op = "components.Dialog.OpenState"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return false, err
	}
	return overlay.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (d *Dialog) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Dialog.OverlayLayer"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return overlay.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (d *Dialog) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Dialog.OverlayPlacement"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return overlay.OverlayPlacement()
}

// LastDismissReason returns the native last dismissal reason.
func (d *Dialog) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Dialog.LastDismissReason"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return overlay.LastDismissReason()
}

// OverlayInert reports whether a native overlay layer above makes the dialog
// inert.
func (d *Dialog) OverlayInert() (bool, error) {
	const op = "components.Dialog.OverlayInert"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return false, err
	}
	return overlay.OverlayInert()
}

// SetAnchor sets the native placement anchor with same-scene validation; nil
// clears it.
func (d *Dialog) SetAnchor(anchor *wenyi.Element) error {
	const op = "components.Dialog.SetAnchor"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.SetAnchor(anchor)
}

// AnchorHandle returns the native anchor handle (0 when unset).
func (d *Dialog) AnchorHandle() (uint64, error) {
	const op = "components.Dialog.AnchorHandle"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return 0, err
	}
	return overlay.AnchorHandle()
}

// AttachTrigger attaches a live same-scene trigger through the native trigger
// action.
func (d *Dialog) AttachTrigger(trigger *wenyi.Element) error {
	const op = "components.Dialog.AttachTrigger"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.AttachTrigger(trigger)
}

// DetachTrigger clears the native trigger binding.
func (d *Dialog) DetachTrigger() error {
	const op = "components.Dialog.DetachTrigger"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return err
	}
	return overlay.DetachTrigger()
}

// TriggerHandle returns the native trigger handle (0 when unset).
func (d *Dialog) TriggerHandle() (uint64, error) {
	const op = "components.Dialog.TriggerHandle"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return 0, err
	}
	return overlay.TriggerHandle()
}

// OnDismissRequested subscribes to the native vetoable dismissal request; true
// vetoes the close. Returned subscription is caller-managed.
func (d *Dialog) OnDismissRequested(fn func(wenyi.OverlayDismissReason) bool) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnDismissRequested"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnDismissRequested(fn)
}

// OnDismissed subscribes to the native dismissed event with decoded reason.
// Returned subscription is caller-managed.
func (d *Dialog) OnDismissed(fn func(wenyi.OverlayDismissReason)) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnDismissed"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnDismissed(fn)
}

// OnTriggerChanged subscribes to native trigger changes; returned subscription
// is caller-managed.
func (d *Dialog) OnTriggerChanged(fn func(uint64)) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnTriggerChanged"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnTriggerChanged(fn)
}

// OnOpened subscribes to the native opened event; returned subscription is
// caller-managed.
func (d *Dialog) OnOpened(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnOpened"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnOpened(fn)
}

// OnClosed subscribes to the native closed event; returned subscription is
// caller-managed.
func (d *Dialog) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnClosed"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnClosed(fn)
}

// OnShown subscribes to the native shown event; returned subscription is
// caller-managed.
func (d *Dialog) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnShown"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnShown(fn)
}

// OnHidden subscribes to the native hidden event; returned subscription is
// caller-managed.
func (d *Dialog) OnHidden(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Dialog.OnHidden"
	overlay, err := d.overlayFor(op)
	if err != nil {
		return nil, err
	}
	return overlay.OnHidden(fn)
}
