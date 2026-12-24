// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ChoiceRecipe is the explicit local styling recipe for Checkbox, Radio,
// Toggle and RadioGroup items. Embedded Recipe supplies base/text/state styles.
// Non-zero color fields map to native choice color properties where the
// component contract supports them (indicator/mark colors on Checkbox/Radio;
// track/thumb colors on Toggle; shared indicator color on all three). Size
// fields map to the corresponding native control geometry properties (zero
// keeps native defaults). There is no palette or theme lookup once an explicit
// recipe is supplied.
type ChoiceRecipe struct {
	Recipe
	IndicatorColor           wenyi.Color
	IndicatorBorderColor     wenyi.Color
	IndicatorBackgroundColor wenyi.Color
	MarkColor                wenyi.Color
	TrackColor               wenyi.Color
	TrackActiveColor         wenyi.Color
	ThumbColor               wenyi.Color
	ControlSize              int64
	IndicatorSize            float32
	TrackSize                float32
	ThumbSize                float32
}

// CheckboxOptions configures a plain native Checkbox (WY_TYPE_CHECKBOX).
// Controlled, when non-nil, supplies the initial checked value through one
// Read and writes subsequent committed native toggles through Binding.Set;
// binding errors/panics are routed to OnError. Indeterminate sets the native
// mixed state independently of the checked value. NewCheckbox returns a
// *ControlledElement with deterministic Close/Destroy subscription cleanup.
type CheckboxOptions struct {
	Label         string
	Checked       bool
	Indeterminate bool
	Disabled      bool
	Controlled    *Binding[bool]
	OnError       func(error)
	Recipe        *ChoiceRecipe
	BaseOptions
}

// ToggleOptions configures a plain native Toggle (WY_TYPE_TOGGLE) with the
// native Switch role. Controlled follows CheckboxOptions semantics. NewToggle
// returns a *ControlledElement with deterministic Close/Destroy cleanup.
type ToggleOptions struct {
	Label      string
	Checked    bool
	Disabled   bool
	Controlled *Binding[bool]
	OnError    func(error)
	Recipe     *ChoiceRecipe
	BaseOptions
}

// RadioOptions configures a plain native Radio (WY_TYPE_RADIO). Group is the
// native radio group id; native core handles mutual exclusion among checked
// radios in the same group (group 0 uses the shared-parent native rule).
type RadioOptions struct {
	Label    string
	Checked  bool
	Group    int64
	Disabled bool
	Recipe   *ChoiceRecipe
	BaseOptions
}

// RadioItem configures one radio in a RadioGroup.
type RadioItem struct {
	Label    string
	Checked  bool
	Disabled bool
	Recipe   *ChoiceRecipe
	BaseOptions
}

// RadioGroupOptions configures a plain column of native Radio children. Value
// is the native radio group id passed to each radio. Options defines the items
// in order. Controlled, when non-nil, holds the selected zero-based item index
// (-1 for no selection): it is read once for initial selection and writes the
// newly checked item index on native toggles, with errors/panics routed to
// OnError. Gap is in logical pixels and is always applied (zero sets zero gap).
// NewRadioGroup's returned *RadioGroup has deterministic Close/Destroy methods
// that close helper subscriptions and destroy the root subtree.
type RadioGroupOptions struct {
	Value      int64
	Options    []RadioItem
	Controlled *Binding[int64]
	OnError    func(error)
	Gap        float32
	BaseOptions
}

// RadioGroup holds the plain column root and its ordered native Radio children.
type RadioGroup struct {
	Root          *wenyi.Element
	Radios        []*wenyi.Element
	subscriptions []*wenyi.Subscription
	closed        bool
}

// Close closes helper-owned controlled subscriptions and destroys Root (and its
// radio subtree) if still valid. Nil-safe and idempotent; repeated calls return
// nil. After App/scene close it still releases any remaining Go subscription
// wrappers without touching invalid native handles.
func (g *RadioGroup) Close() error {
	if g == nil || g.closed {
		return nil
	}
	g.closed = true
	firstErr := closeSubscriptionList(g.subscriptions)
	g.subscriptions = nil
	if err := destroyValidElement(g.Root); err != nil && firstErr == nil {
		firstErr = err
	}
	return firstErr
}

// Destroy is the deterministic teardown alias for Close.
func (g *RadioGroup) Destroy() error {
	return g.Close()
}

// PlainChoiceRecipe returns an explicit browser-like plain ChoiceRecipe for p.
// It uses explicit base/text/state styles, palette-driven native indicator,
// mark, track and thumb colors, and native default control geometry.
func PlainChoiceRecipe(p Palette) ChoiceRecipe {
	recipe := PlainRecipe(p)
	recipe.Base = recipe.Base.PaddingHV(2, 2).Radius(4)
	recipe.Text = recipe.Text.Size(14).Wrap(false)
	recipe.States = StateStyles{
		Hover:    recipe.Base.Background(p.Surface),
		Focus:    recipe.Base.Background(p.Accent),
		Selected: recipe.Base.Background(p.Accent),
		Disabled: recipe.Base.Opacity(0.5),
		Error:    recipe.Base.Background(p.Surface).Border(1, p.Danger),
	}
	return ChoiceRecipe{
		Recipe:                   recipe,
		IndicatorColor:           p.Primary,
		IndicatorBorderColor:     p.Border,
		IndicatorBackgroundColor: p.Background,
		MarkColor:                p.PrimaryText,
		TrackColor:               p.Border,
		TrackActiveColor:         p.Primary,
		ThumbColor:               p.PrimaryText,
		ControlSize:              wenyi.ControlSizeDefault,
	}
}

func validateChoiceRecipe(op string, recipe ChoiceRecipe) error {
	switch recipe.ControlSize {
	case wenyi.ControlSizeDefault, wenyi.ControlSizeSmall, wenyi.ControlSizeMedium, wenyi.ControlSizeLarge:
	default:
		return errorf(op, wenyi.StatusInvalidArgument, "choice control size is invalid")
	}
	if !validFiniteNonNegative(recipe.IndicatorSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "choice indicator size must be finite and non-negative")
	}
	if !validFiniteNonNegative(recipe.TrackSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "choice track size must be finite and non-negative")
	}
	if !validFiniteNonNegative(recipe.ThumbSize) {
		return errorf(op, wenyi.StatusInvalidArgument, "choice thumb size must be finite and non-negative")
	}
	return nil
}

func resolveChoiceRecipe(op string, explicit *ChoiceRecipe, base BaseOptions) (ChoiceRecipe, BaseOptions, error) {
	var recipe ChoiceRecipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = ChoiceRecipe{Recipe: *base.Recipe}
	default:
		recipe = PlainChoiceRecipe(activePalette(base.Palette))
	}
	if err := validateChoiceRecipe(op, recipe); err != nil {
		return ChoiceRecipe{}, BaseOptions{}, err
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe, base, nil
}

// Native component type ids used only to select contract-supported native
// choice style properties (matching wenyi_components.h WY_TYPE_* values).
const (
	componentTypeCheckbox = 4
	componentTypeRadio    = 5
	componentTypeToggle   = 6
)

func applyChoiceStyleProps(el *wenyi.Element, recipe ChoiceRecipe) error {
	props := make(map[wenyi.Property]wenyi.Value, 8)
	addColor := func(prop wenyi.Property, c wenyi.Color) {
		if c != (wenyi.Color{}) {
			props[prop] = wenyi.ColorValue(c)
		}
	}
	addSize := func(prop wenyi.Property, v float32) {
		if v > 0 {
			props[prop] = wenyi.FloatValue(float64(v))
		}
	}
	switch el.TypeID() {
	case componentTypeCheckbox, componentTypeRadio:
		if recipe.ControlSize != 0 {
			props[wenyi.PropControlSize] = wenyi.IntValue(recipe.ControlSize)
		}
		addSize(wenyi.PropIndicatorSize, recipe.IndicatorSize)
		addColor(wenyi.PropIndicatorColor, recipe.IndicatorColor)
		addColor(wenyi.PropIndicatorBorderColor, recipe.IndicatorBorderColor)
		addColor(wenyi.PropIndicatorBackgroundColor, recipe.IndicatorBackgroundColor)
		addColor(wenyi.PropMarkColor, recipe.MarkColor)
	case componentTypeToggle:
		if recipe.ControlSize != 0 {
			props[wenyi.PropControlSize] = wenyi.IntValue(recipe.ControlSize)
		}
		addColor(wenyi.PropIndicatorColor, recipe.IndicatorColor)
		addColor(wenyi.PropTrackColor, recipe.TrackColor)
		addColor(wenyi.PropTrackActiveColor, recipe.TrackActiveColor)
		addColor(wenyi.PropThumbColor, recipe.ThumbColor)
		addSize(wenyi.PropTrackSize, recipe.TrackSize)
		addSize(wenyi.PropThumbSize, recipe.ThumbSize)
	default:
		return errorf("components.applyChoiceStyleProps", wenyi.StatusInvalidState,
			"choice recipe requires Checkbox, Radio or Toggle element")
	}
	if len(props) == 0 {
		return nil
	}
	return el.SetMany(props)
}

func applyChoiceSetup(el *wenyi.Element, recipe ChoiceRecipe, base BaseOptions) error {
	if err := applyResolvedRecipe(el, recipe.Recipe, base); err != nil {
		return err
	}
	return applyChoiceStyleProps(el, recipe)
}

// NewCheckbox creates a plain native Checkbox with explicit recipe styling,
// label fallback accessible name, optional indeterminate/disabled state and
// optional controlled checked binding. Validation and the controlled initial
// read happen before node creation; failures clean up partial nodes. The
// returned *ControlledElement provides idempotent Close/Destroy teardown.
func NewCheckbox(parent *wenyi.Element, opts CheckboxOptions) (*ControlledElement, error) {
	const op = "components.NewCheckbox"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	recipe, base, err := resolveChoiceRecipe(op, opts.Recipe, opts.BaseOptions)
	if err != nil {
		return nil, err
	}
	checked := opts.Checked
	if opts.Controlled != nil {
		initial, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		checked = initial
	}
	el, err := checkCreated(wenyi.NewCheckbox(parent, opts.Label, checked, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyChoiceSetup(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Indeterminate {
		if err := el.SetIndeterminate(true); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	var sub *wenyi.Subscription
	if opts.Controlled != nil {
		var subErr error
		sub, subErr = el.OnToggle(func(checked bool) {
			writeControlledValue(opts.Controlled, checked, opts.OnError)
		})
		if subErr != nil {
			destroyAfterError(el)
			return nil, subErr
		}
	}
	return newControlledElement(el, sub), nil
}

// NewToggle creates a plain native Toggle with explicit recipe styling, label
// fallback accessible name, the native Switch role, optional disabled state
// and optional controlled checked binding. The returned *ControlledElement
// provides idempotent Close/Destroy teardown.
func NewToggle(parent *wenyi.Element, opts ToggleOptions) (*ControlledElement, error) {
	const op = "components.NewToggle"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	recipe, base, err := resolveChoiceRecipe(op, opts.Recipe, opts.BaseOptions)
	if err != nil {
		return nil, err
	}
	checked := opts.Checked
	if opts.Controlled != nil {
		initial, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		checked = initial
	}
	el, err := checkCreated(wenyi.NewToggle(parent, opts.Label, checked, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyChoiceSetup(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	var sub *wenyi.Subscription
	if opts.Controlled != nil {
		var subErr error
		sub, subErr = el.OnToggle(func(checked bool) {
			writeControlledValue(opts.Controlled, checked, opts.OnError)
		})
		if subErr != nil {
			destroyAfterError(el)
			return nil, subErr
		}
	}
	return newControlledElement(el, sub), nil
}

// NewRadio creates a plain native Radio with explicit recipe styling, label
// fallback accessible name, native Radio role/group id and optional disabled
// state.
func NewRadio(parent *wenyi.Element, opts RadioOptions) (*wenyi.Element, error) {
	const op = "components.NewRadio"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "label", opts.Label); err != nil {
		return nil, err
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	recipe, base, err := resolveChoiceRecipe(op, opts.Recipe, opts.BaseOptions)
	if err != nil {
		return nil, err
	}
	el, err := checkCreated(wenyi.NewRadio(parent, opts.Label, opts.Checked, opts.Group, recipe.Base, recipe.Text), op)
	if err != nil {
		return nil, err
	}
	if err := applyChoiceSetup(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	if opts.Disabled {
		if err := el.SetEnabled(false); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// NewRadioGroup creates a plain column Container holding ordered native Radio
// children in one native group. Mutual exclusion is performed by the native
// core; this helper keeps no Go exclusion state. Controlled optionally reads
// the initial selected item index once and writes newly selected item indices
// on native toggles. All item options and controlled state are validated
// before root creation; any failure destroys the partial subtree.
func NewRadioGroup(parent *wenyi.Element, opts RadioGroupOptions) (*RadioGroup, error) {
	const op = "components.NewRadioGroup"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if len(opts.Options) == 0 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "radio group requires at least one item")
	}
	if !validFiniteNonNegative(opts.Gap) {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "radio group gap must be finite and non-negative")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	checked := make([]bool, len(opts.Options))
	for index, item := range opts.Options {
		if err := validateComponentString(op, "radio label", item.Label); err != nil {
			return nil, err
		}
		if err := validateBaseOptions(op, item.BaseOptions); err != nil {
			return nil, err
		}
		if _, _, err := resolveChoiceRecipe(op, item.Recipe, item.BaseOptions); err != nil {
			return nil, err
		}
		checked[index] = item.Checked
	}
	selected := int64(-1)
	if opts.Controlled != nil {
		initial, _, err := readControlledInitial(op, opts.Controlled)
		if err != nil {
			return nil, err
		}
		if initial < -1 || initial >= int64(len(opts.Options)) {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "controlled radio selection index is out of range")
		}
		selected = initial
		for index := range checked {
			checked[index] = int64(index) == selected
		}
	}

	rootRecipe := resolveBaseRecipe(opts.BaseOptions)
	rootRecipe.Base = rootRecipe.Base.Display(wenyi.DisplayColumn).Gap(opts.Gap)
	root, err := checkCreated(wenyi.NewContainer(parent, rootRecipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(root, rootRecipe, opts.BaseOptions); err != nil {
		destroyAfterError(root)
		return nil, err
	}

	group := &RadioGroup{
		Root:   root,
		Radios: make([]*wenyi.Element, 0, len(opts.Options)),
	}
	for index, item := range opts.Options {
		radio, err := NewRadio(root, RadioOptions{
			Label:       item.Label,
			Checked:     checked[index],
			Group:       opts.Value,
			Disabled:    item.Disabled,
			Recipe:      item.Recipe,
			BaseOptions: item.BaseOptions,
		})
		if err != nil {
			destroyAfterError(root)
			return nil, err
		}
		group.Radios = append(group.Radios, radio)
	}

	if opts.Controlled != nil {
		for index, radio := range group.Radios {
			itemIndex := int64(index)
			sub, err := radio.OnToggle(func(state bool) {
				if !state {
					return
				}
				writeControlledValue(opts.Controlled, itemIndex, opts.OnError)
			})
			if err != nil {
				destroyControlledAfterError(root, group.subscriptions)
				group.subscriptions = nil
				return nil, err
			}
			group.subscriptions = append(group.subscriptions, sub)
		}
	}
	return group, nil
}
