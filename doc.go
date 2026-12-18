// SPDX-License-Identifier: Apache-2.0

// Package wenyi is a pure-Go binding and component composition host over the
// public wenyi C ABI, loaded dynamically with purego (no cgo).
//
// The package wraps only the public headers include/wenyi/wenyi.h,
// wenyi_components.h, wenyi_app.h and the public diagnostics tier
// wenyi_diagnostics.h. It does not implement a second scene/layout/render/input
// or state runtime: every component, style, event, Canvas command and frame
// commit is executed by the native wenyi library.
//
// # Owner thread
//
// The wenyi context is owner-thread confined. NewApp calls runtime.LockOSThread
// so the calling goroutine stays on its OS thread; App.Close calls
// runtime.UnlockOSThread. Use an App, its windows, elements, canvases and
// subscriptions from the goroutine that created the App.
//
// # Component registry
//
// Each App owns an independent namespaced component registry (Use,
// RegisterComponent, CreateComponent). There is no package-global component
// registry and no theme.
package wenyi
