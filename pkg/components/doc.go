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
// Constructors return (*wenyi.Element, error) and validate their parent and
// options before or through the public binding. Errors remain structured
// *wenyi.Error values; failed constructors clean up any partially created node.
// Element wrappers are non-owning views invalidated by Window.Close or
// App.Close just like pkg/wenyi wrappers.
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
package components
