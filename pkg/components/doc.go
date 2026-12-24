// SPDX-License-Identifier: Apache-2.0

// Package components provides source-owned plain base components, recipes and
// composition helpers over the public wenyi Go binding.
//
// # Ownership and boundaries
//
// Every node, layout pass, style state, event and commit is owned by the native
// wenyi scene through pkg/wenyi. This package owns only ordinary Go option
// values, explicit local recipes, small helpers and construction calls. It
// imports only the standard library and pkg/wenyi; it never imports internal
// ABI packages, config, i18n, examples or downstream kits and keeps no package
// globals, init hooks, registries, caches, timers, frame loops or second state
// graph.
//
// Constructors validate their parent and options before or through the public
// binding and clean up partial native nodes on failure. Non-wrapper
// constructors return (*wenyi.Element, error) (layout, text/icon, button,
// radio and progress/spinner/badge), while NewField returns (*Field, error),
// NewForm returns (*Form, error) and NewTable returns (*Table, error). NewToast
// and NewTooltip return (*Toast, error) / (*Tooltip, error) wrapping the
// native element. The controlled form constructors NewInput, NewTextArea,
// NewCheckbox, NewToggle and NewSlider return (*ControlledElement, error), and
// NewRadioGroup returns (*RadioGroup, error). ControlledElement embeds
// *wenyi.Element; ControlledElement and RadioGroup expose deterministic
// Close/Destroy cleanup (see Controlled values below). Errors remain structured
// *wenyi.Error values. Element wrappers are non-owning views invalidated by
// Window.Close or App.Close just like pkg/wenyi wrappers.
//
// # Explicit styling, no theme
//
// There is no Theme, ThemeProvider, theme token, theme scope, theme switching,
// CSS variable layer, Tailwind/React/Radix runtime, design-token registry or
// ambient styling state. PlainPalette returns an explicit browser-like neutral
// Palette value. Recipes, StateStyles, Style and TextStyle are explicit values
// passed into each constructor or options struct.
//
// A zero StateStyles field is unset and installs no native state style. Use
// wenyi.NewStyle() when an explicit native-default state style is intended.
// Palette is consulted only when a constructor derives its plain default recipe;
// an explicit Recipe is authoritative. BaseOptions.Style and TextStyle override
// the resolved recipe's base and text styles respectively.
//
// # Controlled values
//
// Binding is a thin controlled-value adapter (Read/Write plus optional
// Validate). It caches no value and runs no refresh loop; callers keep state in
// their application/native Store and pass bindings explicitly where needed.
// Native component state remains authoritative for uncontrolled components.
// Controlled constructors read their binding once at construction and write
// through Binding.Set on committed native semantic events; callback errors and
// recovered callback panics are converted to structured errors and routed to an
// optional OnError handler (constructor-time initial-read errors/panics are
// returned synchronously). Input, TextArea, Checkbox, Toggle and Slider
// constructors return *ControlledElement, which embeds *wenyi.Element and adds
// nil-safe idempotent Close/Destroy methods that close helper subscriptions and
// destroy the native element/subtree. RadioGroup exposes equivalent
// Close/Destroy methods. Without Close/Destroy, App/scene teardown releases all
// tracked subscriptions as before.
//
// # Plain controls and composition
//
// Input, TextArea, Checkbox, Toggle, Radio, RadioGroup, Slider and feedback
// constructors map only public native component properties, relations and
// layout containers. Field and Form are plain layout compositions with native
// semantic accessibility relations; they add no validation rule engine, form
// runtime, timer loop or second state graph.
//
// Table composes a native Column Row/List view with explicit column and row
// recipes over native DataProvider/RowBuilder virtualization: source rows are
// copied, but no materialized row nodes are cached in Go and no table/grid
// accessibility role is fabricated. Toast and Tooltip wrap native Notification
// and Tooltip overlays; native code owns show/hide/dismiss timing, stacking,
// trigger attachment, anchoring, hover delay and placement. Helpers add no Go
// timers, ticks, trigger registries or second overlay state machine, and toast
// subscription conveniences return caller-managed *wenyi.Subscription values.
// PlainTableRecipe, PlainToastRecipe and PlainTooltipRecipe supply explicit
// palette-derived defaults only when no explicit Recipe is supplied.
package components
