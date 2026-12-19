// SPDX-License-Identifier: Apache-2.0

// Package config implements an optional Go-side typed application
// configuration service built on the public wenyi application runtime Store.
//
// Configuration and product settings are intentionally outside the wenyi core
// C ABI (docs/APP_FRAMEWORK.md §5). This package therefore adds no native
// symbols: every live value is stored in an application-scoped AppStore slice
// through the public wenyi.Runtime Store API, mutations use native
// transactions, changes are observed through native slice subscriptions, and
// native property bindings read directly from the same slice.
//
// A service is owned per App instance and per Config value. There is no
// package-global configuration state. All runtime operations are owner-thread
// confined by the native store and return WY_ERR_WRONG_THREAD (or
// WY_ERR_INVALID_HANDLE after App.Close) from other goroutines. Bind goes
// through wenyi.Store.BindSlice's Element.Valid precheck, which reports an
// element wrapper used off the owner thread as WY_ERR_INVALID_HANDLE.
//
// # Schema and layers
//
// A Schema declares typed fields (bool, int64, float64, string, color and
// opaque bytes), defaults, optional custom validation, optional explicit
// native store keys and optional environment variable names. Values are merged
// deterministically in ascending precedence:
//
//	defaults < JSON file < environment < explicit overrides
//
// The JSON file is a flat object keyed by field metadata key; it is ordinary
// application configuration data, not a UI schema. Environment values are
// strings parsed per field kind, and explicit overrides are typed
// wenyi.Value entries. Every layer value is validated before use; a parse or
// validation failure returns an error and leaves the live native store
// untouched (no partial notification).
//
// # Native state
//
// New creates an application-scoped slice whose field schema mirrors the
// configuration Schema. Methods read and write that slice directly, so direct
// native store reads/bindings observe the same authoritative values. Reload
// recomputes the layers and applies changed values in one native transaction.
// Watch/WatchKey subscribe through the native store subscription mechanism;
// Change callbacks fire once per changed key per commit.
//
// # Limitations
//
// JSON files are flat objects; nested objects and arrays are rejected. Unknown
// keys, duplicate JSON keys and wrong JSON value types are errors. Integers in
// JSON must use integer syntax (fraction and exponent forms are rejected) and
// all floating-point values must be finite. Colors use "#RRGGBB" or
// "#RRGGBBAA"; opaque values use standard base64 in JSON/environment layers.
// Environment variable names are derived from the metadata key by upper-casing
// ASCII letters, replacing '.', '-' and '/' with '_', and prepending the
// configured prefix, unless Field.EnvVar overrides the suffix. The service
// does not watch the file system or environment: call Reload explicitly.
package config
