// SPDX-License-Identifier: Apache-2.0

package components

import (
	"github.com/dingtongbin/go-wenyi/pkg/controller"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// SelectOption is one plain Select choice. Label is required UTF-8 display
// text; Value is optional caller data (Label is used when Value is empty).
// Disabled maps to the native List disabled row flag so pointer/keyboard
// selection skips it and Select refuses programmatic selection.
type SelectOption struct {
	Label    string
	Value    string
	Disabled bool
}

// SelectOptions configures a plain single-selection Select composed from a
// native Button trigger, a native Popup overlay and a native List body.
// Options are required (an empty slice is a valid empty list); Value is the
// initial selected value (empty means placeholder/unselected) and SelectedIndex
// optionally selects by option index instead (disabled/out-of-range indices
// fail validation; Controlled, when non-nil, is read once before construction
// and overrides both Value and SelectedIndex). Placeholder is the visible and
// accessible trigger-text fallback. Disabled disables the trigger button.
// Native selection changes write the selected option's Value (falling back to
// Label) through Binding.Set with errors/panics routed to OnError. OnChange
// receives the same selected value after native events and is panic-contained
// with errors routed to OnError. Duplicate effective option values are allowed:
// initial Value/Controlled resolution and SelectValue prefer the first enabled
// match and return StatusInvalidState only when matching options exist but all
// are disabled (missing initial values remain StatusInvalidArgument and missing
// SelectValue lookups remain StatusNotFound); SelectIndex selects an exact
// index and rejects disabled rows with StatusInvalidState. The native List
// remains the selection authority; no Go selection cache or
// outside/keyboard/positioning state exists.
//
// Recipe/BaseOptions style the Button trigger (Recipe precedence over
// BaseOptions.Recipe; Style/TextStyle override resolved Base/Text);
// RootBaseOptions styles the Container root host; OverlayBaseOptions styles the
// Popup root; ListBaseOptions styles the native List (default
// PlainOptionListRecipe). Placement/offsets/collision/arrow/match-width/RTL/z,
// close/focus/scroll/modal flags and ReturnFocus/ReturnFocusFallback map to
// PopupOptions. ListHeight and ItemHeight default to 180 and 28 pixels. The
// trigger gets the native Button role plus native trigger HasPopup/Controls/
// Expanded relations; Popup is a native Group and List is native List/ListItem;
// the public role set has no combobox/listbox role, so none is fabricated. All
// options, strings, controlled initial state and numeric bounds are validated
// before node creation; partial nodes/subscriptions are destroyed on failure.
// Destroy releases helper subscriptions and the native subtree deterministically.
type SelectOptions struct {
	Options             []SelectOption
	Value               string
	SelectedIndex       *int
	Placeholder         string
	Disabled            bool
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
	ListHeight          float32
	ItemHeight          float32
	Controlled          *Binding[string]
	OnChange            func(value string)
	OnError             func(error)
	Recipe              *Recipe
	BaseOptions
	RootBaseOptions    BaseOptions
	OverlayBaseOptions BaseOptions
	ListBaseOptions    BaseOptions
}

// PlainSelectRecipe returns an explicit plain Button trigger Recipe for p:
// 220x36 field surface with palette background/border/text and focus/hover/
// disabled/error state styles. Used when SelectOptions.Recipe and
// BaseOptions.Recipe are both nil.
func PlainSelectRecipe(p Palette) Recipe {
	base := wenyi.NewStyle().
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		Width(220).
		Height(36).
		PaddingHV(6, 10).
		Radius(4).
		Background(p.Background).
		Border(1, p.Border)
	return Recipe{
		Base: base,
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
		States: StateStyles{
			Hover:    base.Background(p.Surface),
			Focus:    base.Border(2, p.FocusRing),
			Disabled: base.Opacity(0.5),
			Error:    base.Border(2, p.Danger),
		},
	}
}

func resolveSelectRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainSelectRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

// PlainOptionListRecipe returns an explicit plain List surface Recipe for p:
// 220px wide by default with palette background/border/radius and palette 14px
// unwrapped text. Select/Combobox override height from ListHeight.
func PlainOptionListRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayBlock).
			Width(220).
			Height(180).
			Radius(4).
			Background(p.Background).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
	}
}

func plainOptionOverlayRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn).Padding(0).Gap(0),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
	}
}

func plainOptionRootRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().Display(wenyi.DisplayColumn),
		Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
	}
}

func selectOptionValue(option SelectOption) string {
	if option.Value != "" {
		return option.Value
	}
	return option.Label
}

func prepareSelectOptions(op string, options []SelectOption) ([]SelectOption, []wenyi.DataItem, error) {
	copied := make([]SelectOption, len(options))
	items := make([]wenyi.DataItem, len(options))
	for index, option := range options {
		if err := validateComponentString(op, "select option label", option.Label); err != nil {
			return nil, nil, err
		}
		if option.Label == "" {
			return nil, nil, errorf(op, wenyi.StatusInvalidArgument, "select option label must not be empty")
		}
		if err := validateComponentString(op, "select option value", option.Value); err != nil {
			return nil, nil, err
		}
		copied[index] = option
		item := wenyi.DataItem{Text: option.Label}
		if option.Disabled {
			item.Flags |= wenyi.DataItemFlagDisabled
		}
		items[index] = item
	}
	return copied, items, nil
}

func validateOptionSize(op string, height, itemHeight float32) (float32, float32, error) {
	if height == 0 {
		height = 180
	}
	if itemHeight == 0 {
		itemHeight = 28
	}
	if !validFiniteNonNegative(height) || height <= 0 {
		return 0, 0, errorf(op, wenyi.StatusInvalidArgument, "list height must be finite and positive")
	}
	if !validFiniteNonNegative(itemHeight) || itemHeight <= 0 {
		return 0, 0, errorf(op, wenyi.StatusInvalidArgument, "item height must be finite and positive")
	}
	return height, itemHeight, nil
}

func validateOptionPopupFields(op string, placement wenyi.PopupPlacement, offsetX, offsetY, collision, arrow float32, base BaseOptions) error {
	return validatePopupOptionFields(op, PopupOptions{
		Placement:        placement,
		OffsetX:          offsetX,
		OffsetY:          offsetY,
		CollisionPadding: collision,
		ArrowSize:        arrow,
		BaseOptions:      base,
	})
}

func notifySelectionChange(onChange func(string), onError func(error), value string) {
	if onChange == nil {
		return
	}
	defer func() {
		if recovered := recover(); recovered != nil && onError != nil {
			onError(callbackPanicError("components.OnChange", "OnChange", recovered))
		}
	}()
	onChange(value)
}

// findSelectOptionByValue scans all options matching value by effective value
// (Value when non-empty, otherwise Label). It returns the first enabled match
// index (or -1) and whether any matching option was disabled, so callers can
// prefer an enabled duplicate and report StatusInvalidState only when matches
// exist but every match is disabled.
func findSelectOptionByValue(options []SelectOption, value string) (int, bool) {
	sawDisabled := false
	for index, option := range options {
		if selectOptionValue(option) != value {
			continue
		}
		if option.Disabled {
			sawDisabled = true
			continue
		}
		return index, sawDisabled
	}
	return -1, sawDisabled
}

func resolveSelectInitialIndex(options []SelectOption, value string) (int, error) {
	if value == "" {
		return -1, nil
	}
	index, sawDisabled := findSelectOptionByValue(options, value)
	if index >= 0 {
		return index, nil
	}
	if sawDisabled {
		return 0, errorf("components.NewSelect", wenyi.StatusInvalidState, "initial select value matches only disabled options")
	}
	return 0, errorf("components.NewSelect", wenyi.StatusInvalidArgument, "initial select value does not match an option")
}

// Select is a plain single-selection control composed from a native Button
// trigger, native Popup host and native virtualized List. Root owns Trigger and
// Popup; Trigger is the native Button; Popup wraps the native Popup/controller;
// Overlay aliases Popup.Overlay; List is the native List body. Source options
// are stored only to map native list indices to caller values and build the
// native DataItems; selected index, open state, focus, dismissal and row
// materialization remain native. Helper subscriptions and nodes are released by
// Destroy (or App/scene close); no timers or second runtime exist.
type Select struct {
	Root    *wenyi.Element
	Trigger *wenyi.Element
	Popup   *Popup
	Overlay *controller.Overlay
	List    *wenyi.Element

	options       []SelectOption
	updateName    bool
	controlled    *Binding[string]
	onChange      func(string)
	onError       func(error)
	subscriptions []*wenyi.Subscription
	closed        bool
}

// NewSelect creates a plain Select under parent. All options, strings, controlled
// initial state, popup fields, recipes/BaseOptions, ListHeight/ItemHeight and
// related elements are validated before node creation. Partial nodes and helper
// subscriptions are destroyed on failure.
func NewSelect(parent *wenyi.Element, opts SelectOptions) (*Select, error) {
	const op = "components.NewSelect"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.RootBaseOptions); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.OverlayBaseOptions); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.ListBaseOptions); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "placeholder", opts.Placeholder); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "value", opts.Value); err != nil {
		return nil, err
	}
	if err := validateRelatedElement(op, "return focus", parent, opts.ReturnFocus); err != nil {
		return nil, err
	}
	if err := validateRelatedElement(op, "return focus fallback", parent, opts.ReturnFocusFallback); err != nil {
		return nil, err
	}
	if err := validateOptionPopupFields(op, opts.Placement, opts.OffsetX, opts.OffsetY,
		opts.CollisionPadding, opts.ArrowSize, opts.OverlayBaseOptions); err != nil {
		return nil, err
	}
	listHeight, itemHeight, err := validateOptionSize(op, opts.ListHeight, opts.ItemHeight)
	if err != nil {
		return nil, err
	}
	options, dataItems, err := prepareSelectOptions(op, opts.Options)
	if err != nil {
		return nil, err
	}
	selectedIndex := -1
	if opts.SelectedIndex != nil {
		index := *opts.SelectedIndex
		if index < 0 || index >= len(options) {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "initial select option index is out of range")
		}
		if options[index].Disabled {
			return nil, errorf(op, wenyi.StatusInvalidState, "initial select option is disabled")
		}
		selectedIndex = index
	}
	if opts.Controlled != nil {
		read, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		if err := validateComponentString(op, "controlled initial value", read); err != nil {
			return nil, err
		}
		selectedIndex, err = resolveSelectInitialIndex(options, read)
		if err != nil {
			if structured, ok := err.(*wenyi.Error); ok {
				cp := *structured
				cp.Op = op
				return nil, &cp
			}
			return nil, err
		}
	} else if opts.SelectedIndex == nil {
		selectedIndex, err = resolveSelectInitialIndex(options, opts.Value)
		if err != nil {
			if structured, ok := err.(*wenyi.Error); ok {
				cp := *structured
				cp.Op = op
				return nil, &cp
			}
			return nil, err
		}
	}

	palette := activePalette(opts.BaseOptions.Palette)
	rootRecipe := plainOptionRootRecipe(palette)
	if opts.RootBaseOptions.Recipe != nil || opts.RootBaseOptions.Style != nil || opts.RootBaseOptions.Palette != nil {
		rootRecipe = resolveBaseRecipe(opts.RootBaseOptions)
	}
	rootRecipe.Base = rootRecipe.Base.Display(wenyi.DisplayColumn)
	root, err := checkCreated(wenyi.NewContainer(parent, rootRecipe.Base), op)
	if err != nil {
		return nil, err
	}
	cleanupRoot := func() { destroyAfterError(root) }
	if err := applyResolvedRecipe(root, rootRecipe, opts.RootBaseOptions); err != nil {
		cleanupRoot()
		return nil, err
	}

	label := selectDisplayLabel(options, selectedIndex, opts.Placeholder)
	triggerRecipe := resolveSelectRecipe(opts.Recipe, opts.BaseOptions)
	triggerBase := opts.BaseOptions
	updateName := triggerBase.A11y.Name == ""
	trigger, err := NewButton(root, ButtonOptions{
		Label:       label,
		Disabled:    opts.Disabled,
		Recipe:      &ButtonRecipe{Recipe: triggerRecipe},
		BaseOptions: triggerBase,
	})
	if err != nil {
		cleanupRoot()
		return nil, err
	}

	overlayRecipe := resolveSurfaceRecipe(plainOptionOverlayRecipe, palette, nil, opts.OverlayBaseOptions)
	popupOptions := PopupOptions{
		Anchor:              trigger,
		Trigger:             trigger,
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
		Recipe:              &overlayRecipe,
		BaseOptions:         opts.OverlayBaseOptions,
	}
	popup, err := NewPopup(root, popupOptions)
	if err != nil {
		cleanupRoot()
		return nil, err
	}

	listPalette := palette
	if opts.ListBaseOptions.Palette != nil {
		listPalette = *opts.ListBaseOptions.Palette
	}
	listRecipe := resolveSurfaceRecipe(PlainOptionListRecipe, listPalette, nil, opts.ListBaseOptions)
	if opts.ListHeight > 0 {
		listRecipe.Base = listRecipe.Base.Height(listHeight)
	}
	list, err := checkCreated(wenyi.NewList(popup.Element, listHeight, itemHeight, listRecipe.Base, listRecipe.Text), op)
	if err != nil {
		cleanupRoot()
		return nil, err
	}
	if err := applyResolvedRecipe(list, listRecipe, opts.ListBaseOptions); err != nil {
		cleanupRoot()
		return nil, err
	}
	if err := list.SetDataItems(dataItems); err != nil {
		cleanupRoot()
		return nil, err
	}
	if selectedIndex >= 0 {
		if err := list.Select(int64(selectedIndex)); err != nil {
			cleanupRoot()
			return nil, err
		}
	}

	selection := &Select{
		Root:       root,
		Trigger:    trigger,
		Popup:      popup,
		Overlay:    popup.Overlay,
		List:       list,
		options:    options,
		updateName: updateName,
		controlled: opts.Controlled,
		onChange:   opts.OnChange,
		onError:    opts.OnError,
	}
	sub, err := list.OnItemSelected(func(index int64) {
		selection.handleItemSelected(int(index))
	})
	if err != nil {
		cleanupRoot()
		return nil, err
	}
	selection.subscriptions = append(selection.subscriptions, sub)
	return selection, nil
}

func selectDisplayLabel(options []SelectOption, index int, placeholder string) string {
	if index >= 0 && index < len(options) {
		return options[index].Label
	}
	return placeholder
}

func (s *Select) require(op string) error {
	if s == nil || s.Root == nil || s.Trigger == nil || s.Popup == nil || s.List == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "select is nil or no longer valid")
	}
	if err := requireElement(s.Root, op); err != nil {
		return err
	}
	return requireElement(s.List, op)
}

func (s *Select) reportError(err error) {
	if err != nil && s != nil && s.onError != nil {
		s.onError(err)
	}
}

func (s *Select) setDisplayLabel(label string) error {
	if err := s.Trigger.SetLabel(label); err != nil {
		return err
	}
	if s.updateName {
		return s.Trigger.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yName: wenyi.StringValue(label),
		})
	}
	return nil
}

func (s *Select) handleItemSelected(index int) {
	if s == nil || s.closed || index < 0 || index >= len(s.options) {
		return
	}
	option := s.options[index]
	if option.Disabled {
		return
	}
	if err := s.setDisplayLabel(option.Label); err != nil {
		s.reportError(err)
	}
	value := selectOptionValue(option)
	writeControlledValue(s.controlled, value, s.onError)
	notifySelectionChange(s.onChange, s.onError, value)
	if s.Popup != nil {
		if err := s.Popup.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic); err != nil {
			s.reportError(err)
		}
	}
}

// Show invokes the native Popup Show action.
func (s *Select) Show() error {
	const op = "components.Select.Show"
	if err := s.require(op); err != nil {
		return err
	}
	return s.Popup.Show()
}

// Open invokes Show.
func (s *Select) Open() error { return s.Show() }

// Hide invokes the native Popup Hide action.
func (s *Select) Hide() error {
	const op = "components.Select.Hide"
	if err := s.require(op); err != nil {
		return err
	}
	return s.Popup.Hide()
}

// Close invokes the native Popup Hide action.
func (s *Select) Close() error { return s.Hide() }

// Dismiss invokes the native Popup Dismiss action.
func (s *Select) Dismiss() error {
	const op = "components.Select.Dismiss"
	if err := s.require(op); err != nil {
		return err
	}
	return s.Popup.Dismiss()
}

// DismissWithReason invokes native Popup dismissal with an explicit reason.
func (s *Select) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Select.DismissWithReason"
	if err := s.require(op); err != nil {
		return err
	}
	return s.Popup.DismissWithReason(reason)
}

// OpenState returns the live native Popup open state.
func (s *Select) OpenState() (bool, error) {
	const op = "components.Select.OpenState"
	if err := s.require(op); err != nil {
		return false, err
	}
	return s.Popup.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (s *Select) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Select.OverlayLayer"
	if err := s.require(op); err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return s.Popup.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (s *Select) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Select.OverlayPlacement"
	if err := s.require(op); err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return s.Popup.OverlayPlacement()
}

// LastDismissReason returns the live native last dismissal reason.
func (s *Select) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Select.LastDismissReason"
	if err := s.require(op); err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return s.Popup.LastDismissReason()
}

// OverlayInert reports whether a native overlay layer above makes the select
// popup inert.
func (s *Select) OverlayInert() (bool, error) {
	const op = "components.Select.OverlayInert"
	if err := s.require(op); err != nil {
		return false, err
	}
	return s.Popup.OverlayInert()
}

// SelectedIndex returns the live native List SelectedIndex (-1 for none).
func (s *Select) SelectedIndex() (int, error) {
	const op = "components.Select.SelectedIndex"
	if err := s.require(op); err != nil {
		return -1, err
	}
	return int(s.List.SelectedIndex()), nil
}

// SelectedValue returns the source option Value (falling back to Label) at the
// live native selected index; empty string and -1 mean unselected.
func (s *Select) SelectedValue() (string, error) {
	const op = "components.Select.SelectedValue"
	index, err := s.SelectedIndex()
	if err != nil {
		return "", err
	}
	if index < 0 {
		return "", nil
	}
	if index >= len(s.options) {
		return "", errorf(op, wenyi.StatusInvalidState, "native selected index is out of range")
	}
	return selectOptionValue(s.options[index]), nil
}

// SelectIndex selects an option by index through the native List selection
// action. Disabled options are rejected with StatusInvalidState before native
// mutation, preserving the skip-disabled contract for programmatic calls too.
func (s *Select) SelectIndex(index int) error {
	const op = "components.Select.SelectIndex"
	if err := s.require(op); err != nil {
		return err
	}
	if index < 0 || index >= len(s.options) {
		return errorf(op, wenyi.StatusInvalidArgument, "select option index is out of range")
	}
	if s.options[index].Disabled {
		return errorf(op, wenyi.StatusInvalidState, "select option is disabled")
	}
	if err := s.List.Select(int64(index)); err != nil {
		return err
	}
	return nil
}

// SelectValue selects the first enabled option whose Value (or Label fallback)
// matches value through SelectIndex, skipping disabled duplicates. Missing
// values return StatusNotFound and values matching only disabled options return
// StatusInvalidState.
func (s *Select) SelectValue(value string) error {
	const op = "components.Select.SelectValue"
	if err := s.require(op); err != nil {
		return err
	}
	index, sawDisabled := findSelectOptionByValue(s.options, value)
	if index >= 0 {
		return s.SelectIndex(index)
	}
	if sawDisabled {
		return errorf(op, wenyi.StatusInvalidState, "select value matches only disabled options")
	}
	return errorf(op, wenyi.StatusNotFound, "select value does not match an option")
}

// Destroy closes helper-owned event subscriptions and destroys Root (and its
// Trigger/Popup/List subtree). It is nil-safe and idempotent; repeated calls
// return nil. Caller-owned subscriptions are not closed.
func (s *Select) Destroy() error {
	if s == nil || s.closed {
		return nil
	}
	s.closed = true
	subs := s.subscriptions
	s.subscriptions = nil
	firstErr := closeSubscriptionList(subs)
	if err := destroyValidElement(s.Root); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
