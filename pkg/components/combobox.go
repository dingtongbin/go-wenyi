// SPDX-License-Identifier: Apache-2.0

package components

import (
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/controller"
	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// ComboboxOption is one plain Combobox suggestion row. Label is required UTF-8
// text; Value is optional caller data (Label is used when Value is empty).
// Disabled maps to the native List disabled row flag and is skipped by native
// pointer/keyboard selection and by programmatic selection methods.
type ComboboxOption struct {
	Label    string
	Value    string
	Disabled bool
}

// ComboboxOptions configures a plain editable Combobox composed from a native
// Input trigger, native Popup overlay and native List/DataProvider body.
// Options are validated and copied as the source suggestion list. Value is the
// initial selected/free-form value; Text optionally overrides the initial Input
// display text. Placeholder sets the native Input placeholder and is used as
// the fallback accessible name only when BaseOptions.A11y.Name is empty;
// Disabled disables the Input trigger. Controlled, when non-nil, is read once
// before construction and overrides Value for the initial value. Duplicate
// effective option values are allowed: initial display text uses the Label of
// the first enabled option whose effective value matches, returning
// StatusInvalidState when matching options exist but all are disabled, and
// otherwise displaying the unmatched free-form value (unless Text is
// non-empty). Native option selection writes the selected option's Value
// (falling back to Label) through Binding.Set with errors/panics routed to
// OnError; OnChange receives the same value and callback panics are routed to
// OnError. Free typing filters options but does not write the controlled
// binding or OnChange.
//
// Filtering is derived on demand from the live native Input.Text() property
// inside the native List DataProvider callbacks: a case-insensitive substring
// match against option Label or effective Value; an empty/whitespace query
// matches all options. No Go text copy/cache is kept. On each committed native
// Input text event the List refreshes via NotifyData; if matches exist the
// Popup is shown and if the filtered count is zero the Popup is hidden. Option
// selection updates the native Input text to the selected Label, writes the
// controlled/OnChange value and dismisses the Popup with the programmatic
// reason. Disabled matching options remain visible as disabled rows but are
// ignored by selection. Empty options are allowed and yield zero matches.
//
// Recipe/BaseOptions style the Input trigger via resolveInputRecipe semantics
// (Recipe precedence over BaseOptions.Recipe; Style/TextStyle and border color
// overrides apply); RootBaseOptions styles the Container root;
// OverlayBaseOptions styles the Popup root; ListBaseOptions styles the native
// List. Placement/offset/collision/arrow/match-width/RTL/z, close/focus/scroll/
// modal flags and ReturnFocus/ReturnFocusFallback map to PopupOptions.
// ListHeight/ItemHeight default to 180/28 pixels. Input retains the native
// TextInput role and native trigger HasPopup/Controls/Expanded relations; Popup
// is native Group and List is native List/ListItem; no combobox/listbox role is
// fabricated because the public role set has none. All options, strings,
// controlled initial state and bounds are validated before node creation;
// partial nodes/subscriptions are destroyed on failure. Destroy releases helper
// subscriptions and the native subtree deterministically. Combobox.SelectValue
// returns the first enabled effective-value match and StatusInvalidState only
// when matches exist but all are disabled (missing lookups remain
// StatusNotFound); SelectIndex rejects disabled filtered rows with
// StatusInvalidState. Native Input/List limitations are documented: there is no
// native combobox keyboard typeahead/active-descendant model or listbox role;
// native List Row selection is the selection event and free text is not
// committed to the binding automatically.
type ComboboxOptions struct {
	Options             []ComboboxOption
	Value               string
	Text                string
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
	Recipe              *InputRecipe
	BaseOptions
	RootBaseOptions    BaseOptions
	OverlayBaseOptions BaseOptions
	ListBaseOptions    BaseOptions
}

// PlainComboboxRecipe returns an explicit plain InputRecipe for p: a 220x36
// field with palette background/border/text, focus/disabled/error state styles
// and border color overrides. Used when ComboboxOptions.Recipe and
// BaseOptions.Recipe are both nil.
func PlainComboboxRecipe(p Palette) InputRecipe {
	base := wenyi.NewStyle().
		Width(220).
		Height(36).
		PaddingHV(6, 10).
		Radius(4).
		Background(p.Background).
		Border(1, p.Border)
	return InputRecipe{
		Recipe: Recipe{
			Base: base,
			Text: wenyi.NewTextStyle().Size(14).Color(p.Text).Wrap(false),
			States: StateStyles{
				Focus:    base.Border(2, p.FocusRing),
				Disabled: base.Opacity(0.5),
				Error:    base.Border(2, p.Danger),
			},
		},
		BorderColor:        p.Border,
		FocusBorderColor:   p.FocusRing,
		InvalidBorderColor: p.Danger,
	}
}

func resolveComboboxRecipe(explicit *InputRecipe, base BaseOptions) InputRecipe {
	var recipe InputRecipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = InputRecipe{Recipe: *base.Recipe}
	default:
		recipe = PlainComboboxRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	if recipe.BorderColor != (wenyi.Color{}) && base.Style == nil {
		recipe.Base = recipe.Base.BorderColor(recipe.BorderColor)
	}
	if recipe.FocusBorderColor != (wenyi.Color{}) {
		if styleInstalled(recipe.States.Focus) {
			recipe.States.Focus = recipe.States.Focus.BorderColor(recipe.FocusBorderColor)
		} else {
			recipe.States.Focus = recipe.Base.BorderColor(recipe.FocusBorderColor)
		}
	}
	if recipe.InvalidBorderColor != (wenyi.Color{}) {
		if styleInstalled(recipe.States.Error) {
			recipe.States.Error = recipe.States.Error.BorderColor(recipe.InvalidBorderColor)
		} else {
			recipe.States.Error = recipe.Base.BorderColor(recipe.InvalidBorderColor)
		}
	}
	return recipe
}

func comboboxOptionValue(option ComboboxOption) string {
	if option.Value != "" {
		return option.Value
	}
	return option.Label
}

func prepareComboboxOptions(op string, options []ComboboxOption) ([]ComboboxOption, error) {
	copied := make([]ComboboxOption, len(options))
	for index, option := range options {
		if err := validateComponentString(op, "combobox option label", option.Label); err != nil {
			return nil, err
		}
		if option.Label == "" {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "combobox option label must not be empty")
		}
		if err := validateComponentString(op, "combobox option value", option.Value); err != nil {
			return nil, err
		}
		copied[index] = option
	}
	return copied, nil
}

func comboboxQuery(inputText string) string {
	return strings.ToLower(strings.TrimSpace(inputText))
}

func comboboxMatches(option ComboboxOption, queryLower string) bool {
	if queryLower == "" {
		return true
	}
	if strings.Contains(strings.ToLower(option.Label), queryLower) {
		return true
	}
	return strings.Contains(strings.ToLower(comboboxOptionValue(option)), queryLower)
}

func comboboxFilteredCount(options []ComboboxOption, inputText string) int {
	query := comboboxQuery(inputText)
	count := 0
	for _, option := range options {
		if comboboxMatches(option, query) {
			count++
		}
	}
	return count
}

func comboboxFilteredOption(options []ComboboxOption, inputText string, target int) (ComboboxOption, bool) {
	if target < 0 {
		return ComboboxOption{}, false
	}
	query := comboboxQuery(inputText)
	seen := 0
	for _, option := range options {
		if !comboboxMatches(option, query) {
			continue
		}
		if seen == target {
			return option, true
		}
		seen++
	}
	return ComboboxOption{}, false
}

func comboboxFilteredIndex(options []ComboboxOption, inputText string, originalIndex int) int {
	if originalIndex < 0 || originalIndex >= len(options) {
		return -1
	}
	query := comboboxQuery(inputText)
	seen := 0
	for index, option := range options {
		if !comboboxMatches(option, query) {
			continue
		}
		if index == originalIndex {
			return seen
		}
		seen++
	}
	return -1
}

// findComboboxOptionByValue scans all options matching value by effective value
// (Value when non-empty, otherwise Label). It returns the first enabled match
// index (or -1) and whether any matching option was disabled, so callers prefer
// enabled duplicates and report StatusInvalidState only when matches exist but
// every match is disabled.
func findComboboxOptionByValue(options []ComboboxOption, value string) (int, bool) {
	sawDisabled := false
	for index, option := range options {
		if comboboxOptionValue(option) != value {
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

// findComboboxOptionByLabel scans all options whose Label exactly matches text
// and returns the first enabled match index (or -1), reporting whether any
// matching disabled option was seen.
func findComboboxOptionByLabel(options []ComboboxOption, text string) (int, bool) {
	sawDisabled := false
	for index, option := range options {
		if option.Label != text {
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

// Combobox is a plain editable combobox composed from a native Input trigger,
// native Popup host and native List body. Root owns Input and Popup; Overlay
// aliases Popup.Overlay; List is the native List body. Source options are stored
// only for provider filtering and index/value mapping; filtering reads live
// native Input.Text() on demand and native List selection remains the selection
// event. Helper subscriptions and nodes are released by Destroy (or App/scene
// close); no timers or second runtime exist.
type Combobox struct {
	Root    *wenyi.Element
	Input   *wenyi.Element
	Popup   *Popup
	Overlay *controller.Overlay
	List    *wenyi.Element

	options       []ComboboxOption
	controlled    *Binding[string]
	onChange      func(string)
	onError       func(error)
	subscriptions []*wenyi.Subscription
	closed        bool
}

// NewCombobox creates a plain Combobox under parent. All options, strings,
// controlled initial state, popup fields, recipes/BaseOptions, sizes and related
// elements are validated before node creation. Partial nodes and helper
// subscriptions are destroyed on failure.
func NewCombobox(parent *wenyi.Element, opts ComboboxOptions) (*Combobox, error) {
	const op = "components.NewCombobox"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	for _, base := range []BaseOptions{
		opts.BaseOptions, opts.RootBaseOptions, opts.OverlayBaseOptions, opts.ListBaseOptions,
	} {
		if err := validateBaseOptions(op, base); err != nil {
			return nil, err
		}
	}
	if err := validateComponentString(op, "placeholder", opts.Placeholder); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "value", opts.Value); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "text", opts.Text); err != nil {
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
	options, err := prepareComboboxOptions(op, opts.Options)
	if err != nil {
		return nil, err
	}
	initialValue := opts.Value
	if opts.Controlled != nil {
		read, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		if err := validateComponentString(op, "controlled initial value", read); err != nil {
			return nil, err
		}
		initialValue = read
	}
	initialMatchedLabel := ""
	if initialValue != "" {
		index, sawDisabled := findComboboxOptionByValue(options, initialValue)
		if index >= 0 {
			initialMatchedLabel = options[index].Label
		} else if sawDisabled {
			return nil, errorf(op, wenyi.StatusInvalidState, "initial combobox value matches only disabled options")
		}
	}
	displayText := opts.Text
	if displayText == "" {
		if initialMatchedLabel != "" {
			displayText = initialMatchedLabel
		} else {
			displayText = initialValue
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

	inputRecipe := resolveComboboxRecipe(opts.Recipe, opts.BaseOptions)
	inputBase := opts.BaseOptions
	if inputBase.A11y.Name == "" && opts.Placeholder != "" {
		inputBase.A11y.Name = opts.Placeholder
	}
	input, err := wenyi.NewInputE(root, opts.Placeholder, displayText, inputRecipe.Base, inputRecipe.Text)
	if err != nil {
		cleanupRoot()
		return nil, err
	}
	if err := applyResolvedRecipe(input, inputRecipe.Recipe, inputBase); err != nil {
		cleanupRoot()
		return nil, err
	}
	if opts.Disabled {
		if err := input.SetEnabled(false); err != nil {
			cleanupRoot()
			return nil, err
		}
	}

	overlayRecipe := resolveSurfaceRecipe(plainOptionOverlayRecipe, palette, nil, opts.OverlayBaseOptions)
	popupOptions := PopupOptions{
		Anchor:              input,
		Trigger:             input,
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

	provider := wenyi.DataProvider{
		Count: func() int {
			if input == nil || !input.Valid() {
				return 0
			}
			return comboboxFilteredCount(options, input.Text())
		},
		Item: func(index int) wenyi.DataItem {
			if input == nil || !input.Valid() {
				return wenyi.DataItem{}
			}
			option, ok := comboboxFilteredOption(options, input.Text(), index)
			if !ok {
				return wenyi.DataItem{}
			}
			item := wenyi.DataItem{Text: option.Label, Height: itemHeight}
			if option.Disabled {
				item.Flags = wenyi.DataItemFlagDisabled
			}
			return item
		},
	}
	if err := list.SetDataProvider(provider); err != nil {
		cleanupRoot()
		return nil, err
	}

	combo := &Combobox{
		Root:       root,
		Input:      input,
		Popup:      popup,
		Overlay:    popup.Overlay,
		List:       list,
		options:    options,
		controlled: opts.Controlled,
		onChange:   opts.OnChange,
		onError:    opts.OnError,
	}
	textSub, err := input.OnTextInput(func(string) {
		combo.handleTextInput()
	})
	if err != nil {
		cleanupRoot()
		return nil, err
	}
	combo.subscriptions = append(combo.subscriptions, textSub)
	selectionSub, err := list.OnItemSelected(func(index int64) {
		combo.handleItemSelected(int(index))
	})
	if err != nil {
		_ = closeSubscriptionList(combo.subscriptions)
		combo.subscriptions = nil
		cleanupRoot()
		return nil, err
	}
	combo.subscriptions = append(combo.subscriptions, selectionSub)
	return combo, nil
}

func (c *Combobox) require(op string) error {
	if c == nil || c.Root == nil || c.Input == nil || c.Popup == nil || c.List == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "combobox is nil or no longer valid")
	}
	if err := requireElement(c.Root, op); err != nil {
		return err
	}
	if err := requireElement(c.Input, op); err != nil {
		return err
	}
	return requireElement(c.List, op)
}

func (c *Combobox) reportError(err error) {
	if err != nil && c != nil && c.onError != nil {
		c.onError(err)
	}
}

func (c *Combobox) handleTextInput() {
	if c == nil || c.closed {
		return
	}
	text := c.Input.Text()
	if err := c.List.NotifyData(); err != nil {
		c.reportError(err)
		return
	}
	count := comboboxFilteredCount(c.options, text)
	open, err := c.Popup.OpenState()
	if err != nil {
		c.reportError(err)
		return
	}
	if count > 0 && !open {
		if err := c.Popup.Show(); err != nil {
			c.reportError(err)
		}
	} else if count == 0 && open {
		if err := c.Popup.Hide(); err != nil {
			c.reportError(err)
		}
	}
}

func (c *Combobox) handleItemSelected(index int) {
	if c == nil || c.closed {
		return
	}
	text := c.Input.Text()
	option, ok := comboboxFilteredOption(c.options, text, index)
	if !ok || option.Disabled {
		return
	}
	if err := c.Input.SetText(option.Label); err != nil {
		c.reportError(err)
	}
	value := comboboxOptionValue(option)
	writeControlledValue(c.controlled, value, c.onError)
	notifySelectionChange(c.onChange, c.onError, value)
	if c.Popup != nil {
		if err := c.Popup.DismissWithReason(wenyi.OverlayDismissReasonProgrammatic); err != nil {
			c.reportError(err)
		}
	}
}

// Show invokes the native Popup Show action.
func (c *Combobox) Show() error {
	const op = "components.Combobox.Show"
	if err := c.require(op); err != nil {
		return err
	}
	return c.Popup.Show()
}

// Open invokes Show.
func (c *Combobox) Open() error { return c.Show() }

// Hide invokes the native Popup Hide action.
func (c *Combobox) Hide() error {
	const op = "components.Combobox.Hide"
	if err := c.require(op); err != nil {
		return err
	}
	return c.Popup.Hide()
}

// Close invokes the native Popup Hide action.
func (c *Combobox) Close() error { return c.Hide() }

// Dismiss invokes the native Popup Dismiss action.
func (c *Combobox) Dismiss() error {
	const op = "components.Combobox.Dismiss"
	if err := c.require(op); err != nil {
		return err
	}
	return c.Popup.Dismiss()
}

// DismissWithReason invokes native Popup dismissal with an explicit reason.
func (c *Combobox) DismissWithReason(reason wenyi.OverlayDismissReason) error {
	const op = "components.Combobox.DismissWithReason"
	if err := c.require(op); err != nil {
		return err
	}
	return c.Popup.DismissWithReason(reason)
}

// OpenState returns the live native Popup open state.
func (c *Combobox) OpenState() (bool, error) {
	const op = "components.Combobox.OpenState"
	if err := c.require(op); err != nil {
		return false, err
	}
	return c.Popup.OpenState()
}

// OverlayLayer returns the live native overlay layer record.
func (c *Combobox) OverlayLayer() (wenyi.OverlayLayer, error) {
	const op = "components.Combobox.OverlayLayer"
	if err := c.require(op); err != nil {
		return wenyi.OverlayLayer{}, err
	}
	return c.Popup.OverlayLayer()
}

// OverlayPlacement returns the live native Popup placement record.
func (c *Combobox) OverlayPlacement() (wenyi.OverlayPlacement, error) {
	const op = "components.Combobox.OverlayPlacement"
	if err := c.require(op); err != nil {
		return wenyi.OverlayPlacement{}, err
	}
	return c.Popup.OverlayPlacement()
}

// LastDismissReason returns the live native last dismissal reason.
func (c *Combobox) LastDismissReason() (wenyi.OverlayDismissReason, error) {
	const op = "components.Combobox.LastDismissReason"
	if err := c.require(op); err != nil {
		return wenyi.OverlayDismissReasonNone, err
	}
	return c.Popup.LastDismissReason()
}

// OverlayInert reports whether a native overlay layer above makes the input
// trigger inert.
func (c *Combobox) OverlayInert() (bool, error) {
	const op = "components.Combobox.OverlayInert"
	if err := c.require(op); err != nil {
		return false, err
	}
	return c.Popup.OverlayInert()
}

// Text returns the live native Input.Text() content.
func (c *Combobox) Text() (string, error) {
	const op = "components.Combobox.Text"
	if err := c.require(op); err != nil {
		return "", err
	}
	return c.Input.Text(), nil
}

// SelectedValue returns the effective Value of the first enabled source option
// whose Label exactly matches the live native Input text, skipping disabled
// duplicate Labels. If Input text matches only disabled option Labels it
// returns StatusInvalidState; otherwise unmatched free-form Input text is
// returned as-is. It never caches the value.
func (c *Combobox) SelectedValue() (string, error) {
	const op = "components.Combobox.SelectedValue"
	if err := c.require(op); err != nil {
		return "", err
	}
	text := c.Input.Text()
	index, sawDisabled := findComboboxOptionByLabel(c.options, text)
	if index >= 0 {
		return comboboxOptionValue(c.options[index]), nil
	}
	if sawDisabled {
		return "", errorf(op, wenyi.StatusInvalidState, "combobox input text matches only disabled options")
	}
	return text, nil
}

// SelectIndex selects an entry in the current filtered list through the native
// List Select action after refreshing provider rows against live Input.Text().
// Disabled options are rejected with StatusInvalidState; out-of-range indices
// return StatusInvalidArgument.
func (c *Combobox) SelectIndex(index int) error {
	const op = "components.Combobox.SelectIndex"
	if err := c.require(op); err != nil {
		return err
	}
	if err := c.List.NotifyData(); err != nil {
		return err
	}
	option, ok := comboboxFilteredOption(c.options, c.Input.Text(), index)
	if !ok {
		return errorf(op, wenyi.StatusInvalidArgument, "combobox filtered index is out of range")
	}
	if option.Disabled {
		return errorf(op, wenyi.StatusInvalidState, "combobox option is disabled")
	}
	return c.List.Select(int64(index))
}

// SelectValue selects the first enabled source option whose effective Value
// matches value, skipping disabled duplicates. It updates the native Input text
// to that option's Label, refreshes the filtered List provider and triggers
// native List selection so the normal selection handler updates the
// controlled/OnChange result and dismisses the Popup. Missing values return
// StatusNotFound; values matching only disabled options return
// StatusInvalidState.
func (c *Combobox) SelectValue(value string) error {
	const op = "components.Combobox.SelectValue"
	if err := c.require(op); err != nil {
		return err
	}
	sourceIndex, sawDisabled := findComboboxOptionByValue(c.options, value)
	if sourceIndex < 0 {
		if sawDisabled {
			return errorf(op, wenyi.StatusInvalidState, "combobox value matches only disabled options")
		}
		return errorf(op, wenyi.StatusNotFound, "combobox value does not match an option")
	}
	previousText := c.Input.Text()
	label := c.options[sourceIndex].Label
	if err := c.Input.SetText(label); err != nil {
		return err
	}
	if err := c.List.NotifyData(); err != nil {
		_ = c.Input.SetText(previousText)
		return err
	}
	filteredIndex := comboboxFilteredIndex(c.options, label, sourceIndex)
	if filteredIndex < 0 {
		_ = c.Input.SetText(previousText)
		_ = c.List.NotifyData()
		return errorf(op, wenyi.StatusInvalidState, "combobox option is not present in filtered rows")
	}
	if err := c.List.Select(int64(filteredIndex)); err != nil {
		_ = c.Input.SetText(previousText)
		_ = c.List.NotifyData()
		return err
	}
	return nil
}

// Destroy closes helper-owned event subscriptions and destroys Root (and its
// Input/Popup/List subtree). It is nil-safe and idempotent; repeated calls
// return nil. Caller-owned subscriptions are not closed.
func (c *Combobox) Destroy() error {
	if c == nil || c.closed {
		return nil
	}
	c.closed = true
	subs := c.subscriptions
	c.subscriptions = nil
	firstErr := closeSubscriptionList(subs)
	if err := destroyValidElement(c.Root); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}
