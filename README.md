# go-wenyi

Pure-Go binding and component composition host over the public
[wenyi](https://github.com/dingtongbin/wenyi) C ABI, loaded dynamically with
[`purego`](https://github.com/ebitengine/purego) (`v0.11.3`). No cgo, no C
toolchain, no private headers, no second UI runtime.

- Module: `github.com/dingtongbin/go-wenyi`
- Public package: `wenyi` (repository root)
- Native dependency: `libwenyi.dll` (+ `SDL3.dll`, `libfreetype-6.dll`,
  `libharfbuzz-0.dll`) built from wenyi commit `eb09739`, unified public ABI
  `0.1.0`.

## What this is

`go-wenyi` is a thin host over the public wenyi application C ABI
(`include/wenyi/wenyi.h`, `wenyi_components.h`, `wenyi_app.h` and the public
diagnostics tier `wenyi_diagnostics.h`):

- Every component, style, layout pass, event, Canvas command, frame commit,
  capture, tree dump and application-runtime operation (state store,
  transactions, selectors, bindings, components, pages, router, windows,
  messages, tasks) is executed by the native wenyi library.
- The Go layer owns only convenience composition: value-style builders, typed
  wrappers, per-App component kits, callback closure lifetime and library
  loading. It holds handles and copied values, never a second state graph,
  router, page stack, window bus or scheduler.
- The Go API is coarse-grained and composition-oriented: use transactions and
  batch calls (`Store.Transaction`, `SetProps`, `ReconcileChildren`,
  `Router.Restore`, `Task`/message `Pump`), native property bindings, and
  coarse lifecycle/effect/message/loader callbacks. There is no per-frame Go
  state synchronization and no per-property Go callback.
- There is **no theme** and **no package-global component registry**. Kits are
  installed per App (`App.Use`, `App.RegisterComponent`) and component names
  are qualified (`<namespace>.<component>`).
- All comments/sources are English; all Go files carry
  `SPDX-License-Identifier: Apache-2.0`.

## Public ABI boundary

Only these public headers define the boundary used by the binding:

| Header | Used for |
| --- | --- |
| `wenyi/wenyi.h` | context, window, style, layout, Canvas, fonts, buffers |
| `wenyi/wenyi_components.h` | generic component runtime, values, props, actions, queries, subscriptions, `wy_value_release` |
| `wenyi/wenyi_app.h` | full 123-function application runtime tier: Store/transactions/selectors/bindings, application components, pages/router/loaders/view state, window registry, message bus/request-reply, tasks/timers |
| `wenyi/wenyi_diagnostics.h` | tree dump, BMP capture, deterministic input injection (tests/demo) |

`internal/cabi` declares the matching Go structs and purego function tables for
all 123 `wenyi_app.h` exports plus the diagnostics/core symbols used above.
Callback registration uses one process-wide `purego.NewCallback` thunk per C
callback signature and an integer-id closure registry, so native callback slots
are bounded by the ABI signature count rather than subscriptions/instances.
Windows struct-by-value callback parameters (for example `wy_str` in component
and page error callbacks) are received as pointers to the caller temporary,
matching the Windows x64 aggregate ABI; every Go callback thunk returns a
`uintptr` status/result because the Go runtime's Windows callback bridge requires
one pointer-sized result.
No private wenyi header, C++ implementation detail, or alternate scene/layout/
input/state runtime is copied or imported. The C++ client headers under
`D:\code\wenyi\clients\cpp\include\wenyi` were used only as call-sequence
reference.

### Verified C layout

`layout_test.go` checks the Go struct sizes and offsets against values measured
from the public C headers with the MSYS2 UCRT64 C++ compiler:

| Record | Size | Notes |
| --- | ---: | --- |
| `wy_color` / `wy_point` / `wy_rect` / `wy_insets` | 4 / 8 / 16 / 16 | fixed value types |
| `wy_length` | 8 | `kind` + `value` |
| `wy_style` | 268 | matches `Style` |
| `wy_text_style` | 40 | `font` at offset 8 |
| `wy_config` | 80 | |
| `wy_window_desc` | 72 | |
| `wy_window_event` | 32 | |
| `wy_canvas_desc` / `wy_stroke` | 276 / 40 | |
| `wy_str` / `wy_value` / `wy_prop` | 16 / 128 / 136 | |
| `wy_component_desc` / `wy_component_info` | 144 / 72 | |
| `wy_component_event` | 304 | |
| `wy_query_item` | 216 | |
| `wy_error` / `wy_abi_identity` | 80 / 120 | |
| `wy_a11y_info` / `wy_app_config` / `wy_scale_info` | 48 / 32 / 80 | |

Every descriptor created by the binding sets `struct_size` to the exact record
size. String C arguments are NUL-terminated (or explicit-length) and kept alive
across the purego call with `runtime.KeepAlive`. Returned borrowed strings and
buffers are copied before returning to Go.

## Architecture

```text
.
├── doc.go, errors.go, loader.go       library resolution, purego binding load, status/error
├── values.go                          Color, Style/TextStyle builders, enums, Rect
├── app.go                             App, Window, owner-thread Run loop, fonts, loading
├── runtime.go                         App.Runtime, feature/info/error/context/pump, scene bridges
├── runtime_values.go                  public Value/ValueKind, AppValue, ABI encode/decode/own
├── runtime_callbacks.go               purego runtime thunks + closure registry
├── runtime_store.go                   Store slices, transactions, selectors, subscriptions, bindings
├── runtime_components.go              definitions, instances, props/state/slots/context/effects/keyed children
├── runtime_router.go                  routes, router stacks (app/window), pages, loaders, view state
├── runtime_windows.go                 runtime window registry and lifecycle metadata
├── runtime_messages.go                typed message bus, request/reply, cancellation
├── runtime_tasks.go                   owner-thread tasks, delayed timers, injectable clock
├── runtime_props.go                   public WY_PROP_* property constants
├── element.go                         Element, 25 base constructors + convenience methods
├── events.go                          Event, Subscription, typed event helpers
├── callbacks.go                       core component/window callback thunks + registries
├── canvas.go                          Canvas node + CanvasDraw retained display-list API
├── registry.go                        per-App Kit / ComponentDef registry
├── internal/cabi/                     public C structs/constants, purego API tables (app_api/app_types), loader
├── examples/showcase/                 capability showcase (headless + visible)
├── scripts/stage.ps1, stage.sh        stage libwenyi + sibling DLLs into ignored bin/
├── *_test.go                          loader/layout/app/element/events/canvas/registry/runtime tests
└── artifacts/                         ignored headless captures and tree dumps
```

### Threading and lifetime

- The wenyi context is **owner-thread confined**. `NewApp` calls
  `runtime.LockOSThread()` before creating the context; `App.Close` destroys the
  context and calls `runtime.UnlockOSThread()`.
- Use an `App`, its windows, elements, canvases and subscriptions from the
  goroutine that created the App. Callbacks run synchronously on that owner
  thread during pump/commit/action calls.
- `Element` wrappers are non-owning views. Closing a `Window` or `App` marks the
  associated scene dead; wrapper methods then return `WY_ERR_INVALID_HANDLE`
  style errors instead of touching destroyed native memory.
- Subscriptions allocate a small integer callback id and dispatch through one
  process-wide `purego.NewCallback` thunk per callback signature. This avoids
  the fixed Windows callback-slot limit and keeps Go closures alive until
  `Subscription.Close`, `Window.Close` or `App.Close`.

### Library resolution

`ResolveLibraryPath` applies this order (first existing regular file wins):

1. `AppOptions.LibraryPath` (or `Load(path)`), exclusive when set.
2. `WENYI_LIBRARY`, exclusive when set.
3. `WENYI_ROOT/build/shared[/(Release|Debug)]`, `WENYI_ROOT`;
   `./bin`, `./lib`; `<exe-dir>/bin`, `<exe-dir>/lib`, `<exe-dir>`; `./`.
4. Development fallback `../wenyi/build/shared` and
   `../../wenyi/build/shared` relative to the working directory and executable
   directory.

On Windows the loader calls `LoadLibraryExW` with
`LOAD_WITH_ALTERED_SEARCH_PATH` and prepends the library directory to `PATH`, so
sibling dependencies (`SDL3.dll`, `libfreetype-6.dll`, `libharfbuzz-0.dll`)
resolve from the same directory. The first successful load is process-wide;
`LoadedLibraryPath()` reports it.

### Staging the native library

No DLL is committed to git (`bin/` and `*.dll` are ignored). Choose one:

```powershell
# Option A: stage into ignored bin/ (resolved automatically by tests and demos)
powershell -ExecutionPolicy Bypass -File scripts\stage.ps1
# or with an explicit source directory
powershell -ExecutionPolicy Bypass -File scripts\stage.ps1 -Source D:\code\wenyi\build\shared

# Option B: point at the shared build directly (sibling DLLs resolve automatically)
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"

# Option C: use a wenyi checkout root
$env:WENYI_ROOT = "D:\code\wenyi"
```

## Quick start

```go
package main

import (
    "fmt"
    "github.com/dingtongbin/go-wenyi"
)

func main() {
    app, err := wenyi.NewApp(wenyi.AppOptions{
        Width: 800, Height: 600, Headless: true, Renderer: wenyi.RendererSoftware,
    })
    if err != nil {
        panic(err)
    }
    defer app.Close()

    win, err := app.NewWindow(wenyi.WindowOptions{Title: "hello", Show: false})
    if err != nil {
        panic(err)
    }
    defer win.Close()

    clicks := 0
    label := wenyi.NewText(win.Root(), "Clicks: 0",
        wenyi.NewStyle().Width(120).Height(24),
        wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 20, 20)))
    button := wenyi.NewButton(win.Root(), "Increment",
        wenyi.NewStyle().Width(110).Height(34).PaddingHV(6, 12).
            Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4),
        wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 20, 20)))
    _, _ = button.OnActivate(func(wenyi.Event) {
        clicks++
        _ = label.SetText(fmt.Sprintf("Clicks: %d", clicks))
    })
    _ = button.Activate()

    _ = win.Commit(true)
    _ = win.CaptureBMP("artifacts/hello.bmp")
    tree, _ := win.DumpTree()
    fmt.Println(len(tree), "bytes of tree JSON")
}
```

## API surface

### Values and builders

`Color` (`RGB`, `RGBA`, `HexColor`, `WithAlpha`, `String`), `Font`, `Rect`,
`Style` (`NewStyle`), `TextStyle` (`NewTextStyle`).

`Style` is an opaque value matching `wy_style`; the zero `Style{}` and
`TextStyle{}` are valid and normalize to native defaults. All contract builders
are implemented: `Display`, `Position`, `Absolute`, `Relative`, `Width`,
`Height`, `WidthPercent`, `HeightPercent`, `MinWidth`, `MaxWidth`, `MinHeight`,
`MaxHeight`, `Left`, `Top`, `Right`, `Bottom`, `Margin`, `MarginHV`,
`MarginTRBL`, `Padding`, `PaddingHV`, `PaddingTRBL`, `Gap`, `Background`,
`Border`, `BorderWidth`, `BorderWidthTRBL`, `BorderColor`, `Radius`,
`RadiusCorners`, `FlexGrow`, `FlexShrink`, `FlexBasis`, `AlignItems`,
`AlignSelf`, `JustifyContent`, `Overflow`, `Opacity`, `ZIndex`, `Shadow`,
`Cursor`, plus additive `Blur`, `Transform`, `Translate`, `FillWidth`,
`FillHeight`, `Clip`, `OverflowXY`.

Enums: `Display*`, `Position*`, `Align*`, `Justify*`, `Overflow*`, `Cursor*`,
`TextAlign*`, `State*` (`StateNormal`=1 .. `StateError`=7), `Renderer*`,
`A11yRole*`.

### App and Window

`NewApp(AppOptions)` creates the context and attached application runtime;
`App.Close` is idempotent. `App` also exposes `NewWindow`, `RequestFrame`,
`LoadFontFile`, `DefaultFont`, the per-App registry
(`Use`, `RegisterComponent`, `ComponentDef`, `ComponentNames`,
`CreateComponent`, plus `InstalledKits`).

`Window` exposes `Root`, `Commit(force)`, `Present`, `RequestFrame`,
`CaptureBMP`, `DumpTree`, `Run(RunOptions)`, `SetTitle`, `Close`,
`LayoutPasses` (plus `Headless`). `Run` pumps lifecycle events/runtime tasks,
calls `OnFrame(dt)`, commits, presents when `Present` is true and non-headless,
and idle-waits via `wy_context_wait_idle` when nothing is dirty.

`WindowOptions` booleans are literal: `Show`, `Resizable` and `HighDPI` default
to `false` in a zero struct; set them explicitly (the showcase does).

### Application runtime (`wenyi_app.h`, all 123 functions)

`App.Runtime()` returns `*Runtime`; the runtime is owner-thread confined and
invalidated by `App.Close`. `Runtime` exposes `Info()`, `Supports(feature)`,
`LastError()`, `ClearError()`, `Context()`, `RequestFrame()` and
`Pump(max) (PumpResult, error)`, plus coarse feature groups:

- **Values**: `Value`/`ValueKind`, `AppValue`, constructors `NoneValue`,
  `IntValue`, `UintValue`, `FloatValue`, `BoolValue`, `StringValue`,
  `ColorValue`, `RectValue`, `InsetsValue`, `HandleValue`, `PointerValue`,
  `DurationValue`, `IndexValue`, `OpaqueValue`. Strings and opaque payloads are
  copied in both directions; owned native values are released via
  `wy_value_release`. `Property` constants (`PropText`, `PropVisible`,
  `PropEnabled`, ...) mirror `WY_PROP_*`.
- **Store** (`Runtime.Store()`): `CreateSlice`/`DestroySlice`, `Set`/`Remove`/
  `Get`/`Contains`, `Transaction(func(*StoreTx) error)` (automatic rollback on
  error or panic, read-your-writes inside, single coalesced dispatch on commit),
  explicit `BeginTransaction`/`StoreTx.Set`/`SetMany`/`Commit`/`Rollback`,
  `Subscribe` (`StoreKeyAny` or exact key), `Unsubscribe`, `CreateSelector`/
  `DestroySelector`/`SelectorGet`/`SubscribeSelector`/`UnsubscribeSelector`, and
  reactive property bindings `Bind`, `BindSlice`, `BindSelector`, `Unbind`
  (`BindingDesc.SourceKind` is slice or selector; optional `BindingResetOnMissing`).
- **Components** (`Runtime.Components()`): `RegisterDefinition`/`UnregisterDefinition`
  with props/state/slots schemas, `Build` lifecycle callback, update policy and
  optional `RequireContext`; `CreateInstance`/`CreateOn`/`DestroyInstance`;
  batch `SetProps` and `GetProps` (plus `GetProp`/`SetKey`/`FindChild`);
  `GetState`/`SetState`; `AddEffect`/`RemoveEffect`/`RunEffects`; `AttachSlot`/
  `GetSlot`/`DetachSlot`; `SetContext`/`GetContext`; one-call
  `ReconcileChildren` for keyed child collections; `SetErrorHandler`,
  `GetError`, `SetErrorBoundary`, `RetryComponent`, `GetBoundaryInfo`;
  `RequestRebuild`, `GetRoot`. Builders receive `ComponentBuildContext` and
  compose ordinary base components through `ParentElement()`.
- **Router and Pages** (`Runtime.Router()`, `Runtime.RouterFor(window)`,
  `Runtime.Pages()`): `RouterAPI.Register`/`Unregister`, `Navigate`/
  `NavigatePath`, `Replace`, `PushModal`/`PopModal`, `Back`/`Forward`, `Current`,
  `StackSize`/`StackAt`, whole-stack `Restore`. App-level and per-window stacks
  share the same `RouterAPI` type. `PagesAPI` provides `SetLoader`,
  `CompleteLoad`, `RetryLoad`, `LoadState`, `SetErrorBoundary`, `RetryPage`,
  `BoundaryInfo`, `CaptureViewState`/`RestoreViewState`/`ViewState`/
  `ScrollState`, and `GetRoot`/`GetRoute`/`GetParam`/`GetWindow`. Page builders
  and hooks receive `PageContext` with `ParentElement()` and `Param(key)`.
- **Windows** (`Runtime.Windows()`): `Register`, `Unregister`, `Info`, `Count`,
  `At`, `All`, `SetNative`, `SetParent`, `RequestFocus`, `RequestClose`,
  `CancelClose`, `SyncNative` over `AppWindow` handles.
- **Messages** (`Runtime.Messages()`): `Send`, `Broadcast`, `Subscribe`
  (normal handlers with exact ID or `MessageAny`), `SubscribeRequests`,
  `Unsubscribe`, asynchronous `Request(MessageRequest)` + `Reply`,
  `CancelRequest`, and `Pump(max)`. Requests/replies use the same ordered queue;
  no-handler replies complete with `StatusNotFound`, closed targets with
  `StatusCanceled`.
- **Tasks** (`Runtime.Tasks()`): `Post`, `PostForWindow`, `PostAfter`
  (`time.Duration`), `PostForPage`, `Cancel`, `Pump(max)`, `Now` (ns) and
  deterministic `SetClock`/`ClearClock`.

Coarse-grained contract: the Go layer contains no state graph, router, page
stack, window table, message queue or scheduler, and does not synchronize
properties or state per frame. Transactions group mutations and dispatch once;
`SetProps`/`GetProps`/`ReconcileChildren`/`Restore` are native batch calls;
bindings update component properties inside native C++ commits without Go
callbacks; runtime callbacks are limited to coarse lifecycle/build/effect/
message/request/loader/view-boundary events. `Store.Set`/`Get` and
`Components.GetProp`/`SetState` remain single-key calls because the C ABI has
no batch form for those operations; wrap related writes in `Store.Transaction`
or `StoreTx.SetMany` to avoid repeated commits. Callbacks run synchronously on
the owner thread; reentrancy follows the native rules (mutating during store
notification returns `StatusReentrant`). During `App.Close` the native runtime
is destroyed before framework windows with Go callback closures still
registered for dispose/effect cleanup, and then all callback registrations are
released.

### Elements and events

All 25 public base component types are constructible and valid:

`NewContainer`, `NewComponent`, `NewRow`, `NewColumn`, `NewText`, `NewButton`,
`NewIconButton`, `NewInput`, `NewTextArea`, `NewCheckbox`, `NewRadio`,
`NewToggle`, `NewRange`, `NewProgressBar`, `NewSpinner`, `NewBadge`,
`NewDivider`, `NewSpacer`, `NewList`, `NewScrollArea`, `NewScrollBar`,
`NewTooltip`, `NewModal`, `NewNotification`, `NewFocusScope` — each returns a
non-nil `*Element`; construction/property errors are available through
`Element.Err()`, and `NewTextE` / `NewButtonE` / `NewInputE` return explicit
errors.

Common methods: `Valid`, `Handle`, `SetStyle`, `SetTextStyle`, `SetStateStyle`,
`ClearStateStyle`, `SetEnabled`/`Enabled`, `SetVisible`/`Visible`, `Layout`,
`ApplyStyle`, `Err`, `TypeID`, `Info`, `Destroy`, `Add`, `Focus`/`Blur`,
`SetDebugName`/`DebugName`, `SetA11y`, `SetTooltip`, plus state-style aliases
`SetHoverStyle`, `SetPressedStyle`, `SetFocusStyle`, `SetDisabledStyle`.

Events: `Subscribe(classMask, eventID, fn)`, `OnActivate`, `OnToggle`,
`OnValueChange`, `OnSelect`, `OnTextInput`, `OnHoverChange`, `OnPressedChange`,
`OnFocusChange`, `OnEnabledChange`, `OnScroll`, `OnItemSelected`,
`OnItemActivated`, `OnDismissed`. `EventClassMask` and event class/event ID
constants are exported. `Subscription.Close()` unsubscribes and releases the Go
closure; `Window.Close` / `App.Close` release remaining subscriptions safely.

Convenience methods: see `element.go` for the full contract list (labels,
values, placeholders, checked/group/select, range bounds/step/increment,
progress/spinner/badge, list items/selection/offset, scroll area/scrollbar,
overlay open/title/message/show/hide, focus-scope actions).

### Canvas

`NewCanvas(parent, style)` creates a raw `wy_canvas_create` node.
`Canvas.Update(draw)` calls `wy_canvas_begin` (resetting the previous display
list), invokes `CanvasDraw` (`Save`, `Restore`, `Translate`, `Scale`, `Rotate`,
`SetOpacity`, `BeginPath`, `MoveTo`, `LineTo`, `QuadTo`, `CubicTo`,
`ClosePath`, `Rect`, `Circle`, `Ellipse`, `Fill`, `Stroke`, `Clip`, `DrawText`)
and calls `wy_canvas_end`. Canvas nodes do not implement a second UI runtime;
hit-testing/event routing stays with the parent component.

### Per-App kit registry

```go
type Kit interface {
    Name() string
    Install(app *App) error
}
type ComponentDef struct {
    Name    string // "<namespace>.<component>"
    Summary string
    Factory func(parent *Element, options any) (*Element, error)
}
```

`App.Use` is transactional: duplicate kit/component names are rejected, and a
failing or panicking `Install` rolls back every component registered during
that call. `App.CreateComponent` returns structured errors for unknown names,
invalid parents, rejected options or panicking/nil factories.

## Contract deviations (additive, Go-specific)

Go does not support method overloading, so four method names shared by multiple
component types use polymorphic signatures, with statically typed aliases where
useful:

| Contract name | Implementation |
| --- | --- |
| `SetValue` (Input/TextArea: string; Range/ScrollBar: float64) | `SetValue(v any) error` accepts `string` or numeric values; typed aliases `SetStringValue(string) error` and `SetFloatValue(float64) error` are provided. |
| `Value` (Input/TextArea: string; Range/ScrollBar: float64) | `Value() any` returns `string` for text controls and `float64` for Range/ScrollBar/ProgressBar; typed aliases `StringValue() string`, `FloatValue() float64`, `Text() string` are provided. |
| `Select` (Radio: no args; List: index) | `Select(args ...any) error` selects a List index when called with an index on a List, otherwise selects a Radio (optional group argument). |
| `Tick(seconds float64)` | Shared by ProgressBar, Spinner, Tooltip and Notification; invokes `WY_ACTION_TICK` with milliseconds. |

Other implementation notes:

- `IconButton` has no `WY_PROP_LABEL` property in the public component contract.
  `NewIconButton`/`SetLabel`/`Label` update a plain child `Text` glyph and the
  accessibility name, as the C++ UI wrapper does.
- `Notification` exposes only `WY_PROP_MESSAGE` (no title property); the wrapper
  composes `title + "\n" + message` into the native message text and keeps both
  values for `Title()`/`Message()`. `Tooltip.SetTitle`/`SetMessage` map to the
  native `WY_PROP_TEXT` property.
- `OnTextInput` ignores the raw-input phase of `WY_COMPONENT_EVENT_TEXT_INPUT`
  so the callback fires once for the committed semantic event.
- `NewApp` keeps the owning goroutine locked to its OS thread until
  `App.Close`; all UI calls must stay on that owner goroutine.

### Runtime notes and limits

- `App.Close` destroys the `wy_app` runtime before closing framework windows so
  associated native windows always outlive runtime window records, then
  releases every Go callback registration. A runtime operation after close
  returns `StatusInvalidHandle`.
- Store transactions batch notifications but single-key mutations still use
  `wy_store_set`/`wy_store_remove` per key because the public ABI has no array
  setter. Property bindings, `SetProps`, `GetProps`, `ReconcileChildren`,
  `Restore` and pump calls are native batch operations.
- Component context providers are implemented; page/window-seeded context
  providers remain outside the core runtime residual scope documented in
  `D:\code\wenyi\docs\COMPONENT_MODEL.md`.
- The message bus is the in-process owner-thread transport only; cross-process
  transport is explicitly outside `wenyi_app.h` in the core runtime and is not
  emulated in Go.
- `Windows.Register` never creates a native window; `NativeWindow` /
  `Windows.SetNative` optionally associate a live framework `*Window`
  (headless windows have no native handle and are rejected). The runtime never
  destroys the associated window.
- Store/selector `Get`/`GetProps`/`LoadState`/`GetParam`/`GetContext` return
  Go-owned copies; callbacks receive copied values valid for the callback or
  beyond at Go's discretion. No Go wrapper retains borrowed C pointers.

## Demo

`examples/showcase` is a plain base-component capability showcase (no theme, no
custom palette/design system). It exercises all 25 base component types in
rows/columns/containers, live events/state updates (button counters, input and
textarea events, checkbox/toggle/radio state, range→progress sync, list
append/select, scroll area, spinner tick), Canvas drawing, Modal/Notification/
Tooltip overlays, and the per-App registry with a tiny local `sample` kit whose
`sample.stat` component is created through `App.CreateComponent`.

Headless capture (writes to ignored `artifacts/`):

```powershell
$env:CGO_ENABLED = "0"
go run ./examples/showcase --headless --frames 3 `
  --capture artifacts/showcase.bmp --tree artifacts/showcase.json --renderer software
```

Flags: `--headless`, `--frames N`, `--seconds S`, `--capture file.bmp`,
`--tree file.json`, `--renderer auto|gpu|software|null`,
`--gpu-driver d3d12|vulkan`, `--width`, `--height`, `--title`, `--library`.
Headless defaults to 3 frames when neither `--frames`
nor `--seconds` is given, and `auto` renderer falls back to software in
headless mode unless `--renderer` is explicit.

Visible interactive launch (runs until the window is closed):

```powershell
go run ./examples/showcase
# or bounded visible smoke check:
go run ./examples/showcase --seconds 2
```

## Tests

```powershell
$env:CGO_ENABLED = "0"
# Optional: stage first or set WENYI_LIBRARY; the ../wenyi fallback works on this host
powershell -ExecutionPolicy Bypass -File scripts\stage.ps1
go test ./...
go vet ./...
```

Coverage includes:

- purego dynamic loading, resolution order (`AppOptions.LibraryPath`,
  `WENYI_LIBRARY`, `WENYI_ROOT`, local `bin/`, dev fallback), version `0.1.0`,
  ABI identity;
- exact Go/C struct sizes and offsets for all used public records;
- headless App/Window lifecycle, forced commit, layout passes, non-blank BMP
  capture (pixel-verified), valid JSON tree dump, `Run` frame bounds;
- all 25 base constructors and convenience methods, state styles, fonts;
- programmatic activate/toggle/value/selection/text callbacks, pointer
  injection for hover/pressed/focus/enabled, unsubscribe and close cleanup;
- Canvas recording and tree presence;
- per-App registry isolation, duplicate rejection, rollback on failed and
  panicking installs, mixed kit + base creation;
- full `wenyi_app.h` ABI surface coverage: 123/123 public runtime symbols bound
  and runtime struct sizes/offsets verified against the C headers;
- AppStore transactions (read-your-writes, coalesced notifications, rollback on
  error and panic, explicit begin/commit/rollback), subscriptions, lazy
  selectors and native slice/selector property bindings;
- component definitions/instances: batch props, local state, dependency
  effects/cleanup/errors, slots, context provider inheritance and REBUILD
  consumer filtering, one-call keyed reconcile with identity/state retention,
  component error boundary fallback and bounded retry;
- routes: lifecycle callbacks, typed path parameters, navigate-path/override,
  replace, modal push/pop, guards/denial, retained roots, app/window stacks,
  history restore, async loaders (completion/retry/stale/cancel/start failure),
  page error boundary fallback/retry/limit, page-scoped slices/tasks, view-state
  capture/restore and scroll state;
- runtime window registry: IDs, parent/modal/cycle validation, focus/close
  metadata, child blocking, window-scoped slice/task teardown and running-task
  BUSY;
- typed messages: targeted/app/broadcast delivery, wildcard and exact filters,
  payload copies and kind rejection, unsubscribe/window cleanup, request/reply
  immediate/deferred/NotFound/Canceled, cancel semantics and window-close
  cancellation;
- tasks/timers: FIFO pump limits, idempotent queued cancellation, deterministic
  clock and delayed-task ordering without sleeping, clock replacement BUSY,
  window/page-scoped tasks, and batched `Runtime.Pump`;
- coarse-grained ABI audit test counting wrapped ABI calls to prove batch
  props/reconcile/transactions/pump and zero Go `ComponentSet` calls during
  native binding updates;
- integrated headless composition test combining page builder, base components,
  application component instance, store selector binding, action-triggered
  transactions, effects and page tasks through one commit/tree dump;
- no-cgo proof: no `import "C"` sources and the test suite passes with
  `CGO_ENABLED=0`.

## License

Apache-2.0. See `LICENSE`.
