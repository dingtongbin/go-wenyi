// SPDX-License-Identifier: Apache-2.0

package components

import (
	"github.com/dingtongbin/go-wenyi/pkg/controller"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const maxMenuItems = 1024

// MenuItem is one plain menu row. Label is UTF-8 row text; Value is an optional
// caller value reported by Menu selection helpers (Label is used when Value is
// empty). Disabled maps to WY_DATA_ITEM_FLAG_DISABLED so native ContextMenu
// ignores activation and keyboard navigation; Separator maps to
// WY_DATA_ITEM_FLAG_SEPARATOR and renders the native divider row. Separator and
// disabled rows are never activated by the native menu.
type MenuItem struct {
	Label     string
	Value     string
	Disabled  bool
	Separator bool
}

// MenuOptions configures a plain menu backed by the native ContextMenu
// component (WY_TYPE_CONTEXT_MENU). Native ContextMenu owns the Menu/MenuItem
// accessibility roles, keyboard navigation (Up/Down/Home/End/Enter/Space),
// pointer/hover selection, disabled/separator skipping, outside-click and
// Escape dismissal, placement at the pointer or explicit OpenAt point with
// viewport clamping, focus restoration and activation events.
//
// Trigger optionally names a live same-scene element attached through
// WY_PROP_CONTEXT_MENU: right-clicking Trigger or its descendants opens the
// menu at the pointer. Anchor optionally names a live same-scene element used by
// programmatic Show/Open to call native OpenAt below the anchor's layout rect
// plus OffsetX/OffsetY; native OpenAt clamps to the viewport. OpenAt remains
// available for explicit scene-space coordinates. ScrollLock,
// CloseOnFocusLoss, OverlayZ and ReturnFocusFallback map to the ContextMenu
// contract's supported overlay properties. Recipe/BaseOptions style the menu
// host (Recipe precedence over BaseOptions.Recipe; Style/TextStyle override
// resolved Base/Text) including explicit a11y metadata. OnSelect optionally
// installs a helper-owned item activation subscription (released by Destroy)
// and reports each activated item's Value (falling back to Label).
//
// Native limits: the ContextMenu contract has no left-click trigger property,
// no ContextMenu placement/offset property (Anchor/OffsetX/OffsetY only supply
// the explicit OpenAt point for programmatic Show), no close-on-escape/backdrop
// toggle, no modal flag and no focus-trap property; it always owns Escape/
// outside dismissal and keyboard navigation. Those unsupported Popup options are
// intentionally not exposed here rather than emulated in Go. OpenAt also
// accepts explicit scene-space coordinates. Item count is capped at the native
// 1024-row limit. No Go outside-click, Escape, keyboard or positioning
// registry/state is added.
type MenuOptions struct {
	Items               []MenuItem
	Trigger             *wenyi.Element
	Anchor              *wenyi.Element
	OffsetX             float32
	OffsetY             float32
	ScrollLock          bool
	CloseOnFocusLoss    bool
	OverlayZ            int64
	ReturnFocusFallback *wenyi.Element
	ItemHeight          float32
	Recipe              *Recipe
	BaseOptions
	OnSelect func(value string)
}

// PlainMenuRecipe returns an explicit plain menu host Recipe for p: palette
// background with a one-pixel border, four-pixel padding/radius and palette
// 14px text. It is used only when neither MenuOptions.Recipe nor
// BaseOptions.Recipe is set.
func PlainMenuRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Padding(4).
			Radius(4).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
	}
}

func resolveMenuRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainMenuRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

func menuItemValue(item MenuItem) string {
	if item.Value != "" {
		return item.Value
	}
	return item.Label
}

func prepareMenuItems(op string, items []MenuItem) ([]MenuItem, []wenyi.DataItem, error) {
	if len(items) > maxMenuItems {
		return nil, nil, errorf(op, wenyi.StatusLimit, "menu item count exceeds native limit")
	}
	copied := make([]MenuItem, len(items))
	dataItems := make([]wenyi.DataItem, len(items))
	for index, item := range items {
		if err := validateComponentString(op, "menu item label", item.Label); err != nil {
			return nil, nil, err
		}
		if err := validateComponentString(op, "menu item value", item.Value); err != nil {
			return nil, nil, err
		}
		if !item.Separator && item.Label == "" {
			return nil, nil, errorf(op, wenyi.StatusInvalidArgument, "non-separator menu item requires a label")
		}
		copied[index] = item
		data := wenyi.DataItem{Text: item.Label, Height: 0}
		if item.Disabled {
			data.Flags |= wenyi.DataItemFlagDisabled
		}
		if item.Separator {
			data.Flags |= wenyi.DataItemFlagSeparator
			data.Text = ""
		}
		dataItems[index] = data
	}
	return copied, dataItems, nil
}

func validateMenuOptions(op string, parent *wenyi.Element, opts MenuOptions) ([]MenuItem, []wenyi.DataItem, error) {
	if err := requireParent(parent, op); err != nil {
		return nil, nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, nil, err
	}
	if !validFiniteFloat64(float64(opts.OffsetX)) || !validFiniteFloat64(float64(opts.OffsetY)) {
		return nil, nil, errorf(op, wenyi.StatusInvalidArgument, "menu offsets must be finite")
	}
	if !validFiniteNonNegative(opts.ItemHeight) {
		return nil, nil, errorf(op, wenyi.StatusInvalidArgument, "menu item height must be finite and non-negative")
	}
	if err := validateRelatedElement(op, "trigger", parent, opts.Trigger); err != nil {
		return nil, nil, err
	}
	if err := validateRelatedElement(op, "anchor", parent, opts.Anchor); err != nil {
		return nil, nil, err
	}
	if err := validateRelatedElement(op, "return focus fallback", parent, opts.ReturnFocusFallback); err != nil {
		return nil, nil, err
	}
	items, dataItems, err := prepareMenuItems(op, opts.Items)
	if err != nil {
		return nil, nil, err
	}
	return items, dataItems, nil
}

// Menu is a plain wrapper over one native ContextMenu host (Root) and
// controller.Overlay. It stores only source items and optional anchor/offset
// configuration for programmatic Show/Open; open/selection/keyboard state stays
// native. Helper subscriptions created for MenuOptions.OnSelect are released by
// Destroy (or App/scene close); OnSelect returns caller-managed subscriptions.
type Menu struct {
	Root    *wenyi.Element
	Overlay *controller.Overlay

	items         []MenuItem
	anchor        *wenyi.Element
	offsetX       float32
	offsetY       float32
	subscriptions []*wenyi.Subscription
	closed        bool
}

// NewMenu creates a plain Menu over native ContextMenu under parent. All option
// values, items and same-scene related elements are validated before node
// creation. Recipe/BaseOptions, ItemHeight, supported overlay properties,
// initial items, optional helper OnSelect subscription and optional native
// Trigger attachment are applied in that order; partial native nodes and
// helper subscriptions are cleaned up on failure.
func NewMenu(parent *wenyi.Element, opts MenuOptions) (*Menu, error) {
	const op = "components.NewMenu"
	items, dataItems, err := validateMenuOptions(op, parent, opts)
	if err != nil {
		return nil, err
	}
	recipe := resolveMenuRecipe(opts.Recipe, opts.BaseOptions)
	root, err := checkCreated(wenyi.NewContextMenu(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(root, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	overlay, err := controller.NewOverlay(root)
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if opts.ItemHeight > 0 {
		if err := root.SetItemHeight(opts.ItemHeight); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}
	if err := overlay.SetScrollLock(opts.ScrollLock); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if err := overlay.SetCloseOnFocusLoss(opts.CloseOnFocusLoss); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if err := overlay.SetOverlayZ(opts.OverlayZ); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if opts.ReturnFocusFallback != nil {
		if err := overlay.SetReturnFocusFallback(opts.ReturnFocusFallback); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}
	if err := root.SetDataItems(dataItems); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	menu := &Menu{
		Root:    root,
		Overlay: overlay,
		items:   items,
		anchor:  opts.Anchor,
		offsetX: opts.OffsetX,
		offsetY: opts.OffsetY,
	}
	if opts.OnSelect != nil {
		sub, err := menu.onItemActivated(opts.OnSelect)
		if err != nil {
			destroyAfterError(root)
			return nil, err
		}
		menu.subscriptions = append(menu.subscriptions, sub)
	}
	if opts.Trigger != nil {
		if err := root.AttachTo(opts.Trigger); err != nil {
			_ = closeSubscriptionList(menu.subscriptions)
			destroyAfterError(root)
			return nil, err
		}
	}
	return menu, nil
}

func (m *Menu) require(op string) (*controller.Overlay, error) {
	if m == nil || m.Root == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "menu is nil or no longer valid")
	}
	return requireOverlayElement(m.Root, m.Overlay, op, "menu")
}

func (m *Menu) onItemActivated(fn func(string)) (*wenyi.Subscription, error) {
	return m.Root.OnItemActivated(func(ev wenyi.Event) {
		index := int(ev.Int64)
		if index < 0 || index >= len(m.items) {
			return
		}
		fn(menuItemValue(m.items[index]))
	})
}

// OnSelect subscribes to native WY_EVENT_ITEM_ACTIVATED and maps the activated
// row index to its Value (or Label fallback). Disabled and separator rows are
// skipped by the native menu and never activate. The returned subscription is
// caller-managed; Close it deterministically. OnSelect(nil) fails with
// StatusInvalidArgument.
func (m *Menu) OnSelect(fn func(value string)) (*wenyi.Subscription, error) {
	const op = "components.Menu.OnSelect"
	if _, err := m.require(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	return m.onItemActivated(fn)
}

// Destroy closes helper-owned OnSelect subscriptions and destroys Root. It is
// nil-safe and idempotent; repeated calls return nil. It does not destroy a
// caller-managed subscription returned by OnSelect.
func (m *Menu) Destroy() error {
	if m == nil || m.closed {
		return nil
	}
	m.closed = true
	subs := m.subscriptions
	m.subscriptions = nil
	firstErr := closeSubscriptionList(subs)
	if err := destroyValidElement(m.Root); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

// Close invokes the native ContextMenu Close action (closes without a
// dismissed event).
func (m *Menu) Close() error {
	const op = "components.Menu.Close"
	overlay, err := m.require(op)
	if err != nil {
		return err
	}
	return overlay.Hide()
}

// Hide invokes the native ContextMenu Hide action (closes without a dismissed
// event, same native handling as Close).
func (m *Menu) Hide() error {
	const op = "components.Menu.Hide"
	overlay, err := m.require(op)
	if err != nil {
		return err
	}
	return overlay.Hide()
}

// Open invokes Show.
func (m *Menu) Open() error { return m.Show() }

// Show opens the menu through native OpenAt when Anchor is configured (below
// the anchor's live layout rect plus offsets, clamped by native OpenAt), or
// through the native Show action otherwise.
func (m *Menu) Show() error {
	const op = "components.Menu.Show"
	if _, err := m.require(op); err != nil {
		return err
	}
	if m.anchor == nil {
		return m.Root.Show()
	}
	if err := requireElement(m.anchor, op); err != nil {
		return err
	}
	rect, err := m.anchor.Layout()
	if err != nil {
		return err
	}
	return m.Root.OpenAt(rect.X+m.offsetX, rect.Y+rect.H+m.offsetY)
}

// OpenAt opens the menu at an explicit scene-space point through native
// WY_ACTION_OPEN_AT; coordinates must be finite and the native core clamps the
// menu inside the viewport.
func (m *Menu) OpenAt(x, y float32) error {
	const op = "components.Menu.OpenAt"
	if _, err := m.require(op); err != nil {
		return err
	}
	if !validFiniteFloat64(float64(x)) || !validFiniteFloat64(float64(y)) {
		return errorf(op, wenyi.StatusInvalidArgument, "menu open point must be finite")
	}
	return m.Root.OpenAt(x, y)
}

// Dismiss invokes the native ContextMenu Dismiss action (vetoable, emits
// Dismissed/Closed/Hidden).
func (m *Menu) Dismiss() error {
	const op = "components.Menu.Dismiss"
	overlay, err := m.require(op)
	if err != nil {
		return err
	}
	return overlay.Dismiss()
}

// DismissWithReason invokes native dismissal with an explicit public reason.
func (m *Menu) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Menu.DismissWithReason"
	overlay, err := m.require(op)
	if err != nil {
		return err
	}
	return overlay.DismissWithReason(reason)
}

// OpenState returns the live native open flag.
func (m *Menu) OpenState() (bool, error) {
	const op = "components.Menu.OpenState"
	overlay, err := m.require(op)
	if err != nil {
		return false, err
	}
	return overlay.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (m *Menu) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Menu.OverlayLayer"
	overlay, err := m.require(op)
	if err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return overlay.OverlayLayer()
}

// LastDismissReason returns the live native last dismissal reason.
func (m *Menu) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Menu.LastDismissReason"
	overlay, err := m.require(op)
	if err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return overlay.LastDismissReason()
}

// OverlayInert reports whether a native overlay layer above makes the menu
// inert.
func (m *Menu) OverlayInert() (bool, error) {
	const op = "components.Menu.OverlayInert"
	overlay, err := m.require(op)
	if err != nil {
		return false, err
	}
	return overlay.OverlayInert()
}

// SelectedIndex returns the live native selected menu row index (-1 for none).
func (m *Menu) SelectedIndex() (int, error) {
	const op = "components.Menu.SelectedIndex"
	if _, err := m.require(op); err != nil {
		return -1, err
	}
	return int(m.Root.SelectedIndex()), nil
}

// SetItems validates and copies items atomically, replaces the native data
// provider rows and updates the source used for selection callbacks. Invalid
// items leave the existing source/native rows unchanged; a native failure leaves
// the previous source intact.
func (m *Menu) SetItems(items []MenuItem) error {
	const op = "components.Menu.SetItems"
	if _, err := m.require(op); err != nil {
		return err
	}
	itemsCopy, dataItems, err := prepareMenuItems(op, items)
	if err != nil {
		return err
	}
	if err := m.Root.SetDataItems(dataItems); err != nil {
		return err
	}
	m.items = itemsCopy
	return nil
}
