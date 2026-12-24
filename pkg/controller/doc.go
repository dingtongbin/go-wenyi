// SPDX-License-Identifier: Apache-2.0

// Package controller provides thin Go controllers over live native wenyi
// mechanisms. Controllers wrap public pkg/wenyi elements and translate Go calls
// directly into native component properties, actions, queries and events. The
// native core remains the only owner of open/order, placement, dismissal,
// focus/composite, selection and presence state.
//
// # Boundaries
//
// The package imports only the standard library and pkg/wenyi. It never imports
// pkg/components, internal ABI packages, config, i18n, examples or downstream
// kits. It contains no package-global state, init hooks, registries, caches,
// timers, tickers, frame loops, focus/keyboard dispatch logic, second runtime
// or theme abstractions. All comments and errors are explicit ordinary Go
// source; structured errors preserve native wenyi.Status values.
//
// # Ownership and lifetime
//
// A controller is a non-owning view over live wenyi.Element wrappers. It keeps
// no shadow copy of native state: every query reads the live component, every
// setter/action delegates to the public binding and every event subscription is
// the native *wenyi.Subscription returned by pkg/wenyi. Destroying an element,
// closing its Window or closing its App invalidates wrappers and subscriptions
// just as for raw pkg/wenyi usage. Call Subscription.Close (idempotent, owner
// goroutine) for deterministic callback cleanup. Constructors and methods
// allocate no subscription or hidden cleanup resource, so controllers have no
// Close/Destroy step; nil receivers and stale elements return structured
// wenyi.StatusInvalidHandle errors.
//
// Related elements (overlay anchor/trigger/return-focus and trigger pairing)
// are validated through Element.SameScene so elements from another App, window
// scene or stale/destroyed wrapper are rejected before native mutation.
//
// # Mechanism coverage
//
// Overlay wraps a live overlay component (Popup, Modal, Tooltip, Notification,
// ContextMenu) for show/hide/dismiss with explicit native dismiss reasons,
// vetoable dismissal subscriptions, layer/placement query records and native
// overlay properties. Trigger pairs an overlay with a same-scene trigger
// element and delegates attach/detach/handle queries/change events to the native
// trigger mechanism. Focus wraps a FocusScope composite element for live
// composite state/item queries, active/navigation/typeahead/selection actions
// and active/selection subscriptions. Presence wraps a live component for
// native enter/exit presence configuration, show/hide actions, phase/state
// queries and lifecycle subscriptions; timed transitions advance only through
// App.Frame/Commit, never Go timers.
//
// Controlled/uncontrolled value adapters remain in pkg/components (Binding /
// BindNative) and pkg/wenyi AppStore bindings; this package adds no second
// state or controlled-value runtime.
package controller
