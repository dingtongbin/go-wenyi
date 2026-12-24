// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// ToastOptions configures a plain native Notification (WY_TYPE_NOTIFICATION)
// toast wrapper. Title and Message are validated UTF-8 strings and map to the
// wrapper's native title/message composition; DurationMS (0 = no timeout) and
// QueueMax (0 = native default) are non-negative native properties. QueueMax
// maps to WY_PROP_QUEUE_MAX: the current core stores this configuration value
// and reports QueueCount 1 while a toast is open and 0 when closed, while
// multiple open toasts stack natively; this wrapper adds no Go queue. Trigger is
// an optional live component in the same scene attached through the native
// trigger action so pointer, keyboard and accessibility activation toggles the
// toast. Recipe is an optional explicit Recipe (BaseOptions.Recipe is used
// when nil); BaseOptions.Style/TextStyle override its resolved Base/Text.
// BaseOptions supplies explicit debug/accessibility metadata; when its
// A11y.Name is empty the Title (or Message when Title is empty) is used as the
// explicit accessible name and the native Alert role is preserved unless an
// explicit role is supplied. No Go timer, ticker, queue goroutine or theme is
// created: timing and queue properties are native Notification state.
type ToastOptions struct {
	Title      string
	Message    string
	DurationMS int64
	QueueMax   int64
	Trigger    *wenyi.Element
	Recipe     *Recipe
	BaseOptions
}

// Toast wraps one native Notification overlay. Show, Hide and Dismiss invoke
// native component actions; native code owns show/hide/dismiss timing,
// placement, stacking and lifecycle events. The embedded Element exposes all
// native properties and actions, including QueueCount/RemainingMS reads via
// GetMany. The core Notification is text-only (title/message composition); this
// wrapper does not fabricate rich action buttons or child-host slots. Helper
// subscription methods return caller-managed *wenyi.Subscription values and the
// wrapper owns no hidden subscriptions, timers or queue.
type Toast struct {
	*wenyi.Element
}

// PlainToastRecipe returns an explicit plain toast Recipe for p: a dark
// palette-derived surface, padding/radius/border and light wrapping text. It
// is used only when neither ToastOptions.Recipe nor BaseOptions.Recipe is set.
func PlainToastRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Width(280).
			PaddingHV(10, 12).
			Radius(6).
			Background(p.Text).
			Border(1, p.Border),
		Text: wenyi.NewTextStyle().Size(13).Color(p.Background).Wrap(true),
	}
}

func resolveToastRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainToastRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	return recipe
}

func validateRelatedElement(op, field string, parent, target *wenyi.Element) error {
	if target == nil {
		return nil
	}
	if !target.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is nil or no longer valid")
	}
	if parent == nil || parent.App() == nil || target.App() != parent.App() {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is not a live element in the parent's App")
	}
	wrapped, err := parent.Wrap(target.Handle())
	if err != nil || wrapped == nil || wrapped.Handle() != target.Handle() {
		return errorf(op, wenyi.StatusInvalidHandle, field+" is not a live element in the parent's scene")
	}
	return nil
}

func feedbackA11yBase(base BaseOptions, fallback string) BaseOptions {
	if base.A11y.Name == "" && fallback != "" {
		base.A11y.Name = fallback
	}
	return base
}

// NewToast creates a plain native Notification toast under parent. All option
// strings, durations, queue bounds, explicit base/recipe options and optional
// trigger ownership are validated before node creation; partial native nodes
// are destroyed on failure. The toast starts closed.
func NewToast(parent *wenyi.Element, opts ToastOptions) (*Toast, error) {
	const op = "components.NewToast"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "toast title", opts.Title); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "toast message", opts.Message); err != nil {
		return nil, err
	}
	if opts.DurationMS < 0 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "toast duration must be non-negative")
	}
	if opts.QueueMax < 0 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "toast queue max must be non-negative")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if err := validateRelatedElement(op, "trigger", parent, opts.Trigger); err != nil {
		return nil, err
	}
	recipe := resolveToastRecipe(opts.Recipe, opts.BaseOptions)
	fallbackName := opts.Title
	if fallbackName == "" {
		fallbackName = opts.Message
	}
	base := feedbackA11yBase(opts.BaseOptions, fallbackName)
	el := wenyi.NewNotification(parent, opts.Title, opts.Message, recipe.Base, recipe.Text)
	el, err := checkCreated(el, op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}
	props := make(map[wenyi.Property]wenyi.Value, 2)
	if opts.DurationMS > 0 {
		props[wenyi.PropDurationMS] = wenyi.IntValue(opts.DurationMS)
	}
	if opts.QueueMax > 0 {
		props[wenyi.PropQueueMax] = wenyi.IntValue(opts.QueueMax)
	}
	if len(props) != 0 {
		if err := el.SetMany(props); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	if opts.Trigger != nil {
		if err := el.AttachTrigger(opts.Trigger); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return &Toast{Element: el}, nil
}

func (t *Toast) require(op string) error {
	if t == nil || t.Element == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "toast is nil or no longer valid")
	}
	return requireElement(t.Element, op)
}

// Show invokes the native Notification Show action (WY_ACTION_SHOW). The toast
// opens and native timing/stack placement take over.
func (t *Toast) Show() error {
	const op = "components.Toast.Show"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Show()
}

// Hide invokes the native Notification Hide action (WY_ACTION_HIDE). Native
// code closes the overlay and dispatches the Hidden lifecycle event.
func (t *Toast) Hide() error {
	const op = "components.Toast.Hide"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Hide()
}

// Dismiss invokes the native Notification Dismiss action (WY_ACTION_DISMISS).
// Native code requests a vetoable close and dispatches Dismissed and Hidden
// lifecycle events.
func (t *Toast) Dismiss() error {
	const op = "components.Toast.Dismiss"
	if err := t.require(op); err != nil {
		return err
	}
	return t.Element.Dismiss()
}

// OnShown registers a no-argument callback on the native Shown lifecycle event
// and returns a caller-managed subscription. Use t.Element.OnShown for the
// full wenyi.Event signature.
func (t *Toast) OnShown(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Toast.OnShown"
	if err := t.require(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	return t.Element.OnShown(func(wenyi.Event) { fn() })
}

// OnDismissed registers a no-argument callback on the native Dismissed
// lifecycle event and returns a caller-managed subscription. The native event
// is emitted by Dismiss and native timeout auto-close (not by Hide, which only
// emits Hidden). Use t.Element.OnDismissedWithReason or t.Element.LastDismissReason
// for reasons.
func (t *Toast) OnDismissed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Toast.OnDismissed"
	if err := t.require(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	return t.Element.OnDismissed(func(wenyi.Event) { fn() })
}

// OnClosed registers a no-argument callback for the toast's close lifecycle
// and returns a caller-managed subscription. Notification does not emit the
// Modal/Popup Closed event; this thin helper subscribes to the native Hidden
// event that every Notification close path dispatches (Hide, Dismiss and
// timeout). Use t.Element.OnHidden for the full wenyi.Event signature.
func (t *Toast) OnClosed(fn func()) (*wenyi.Subscription, error) {
	const op = "components.Toast.OnClosed"
	if err := t.require(op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	return t.Element.OnHidden(func(wenyi.Event) { fn() })
}
