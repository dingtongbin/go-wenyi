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
  capture and tree dump is executed by the native wenyi library.
- The Go layer owns only convenience composition: value-style builders, typed
  wrappers, per-App component kits, callback closure lifetime and library
  loading.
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
| `wenyi/wenyi_components.h` | generic component runtime, values, props, actions, queries, subscriptions |
| `wenyi/wenyi_app.h` | owner-thread application runtime (tasks/messages pumped in the loop) |
| `wenyi/wenyi_diagnostics.h` | tree dump, BMP capture, deterministic input injection (tests/demo) |

`internal/cabi` declares the matching Go structs and purego function tables.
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
├── element.go                         Element, 25 base constructors + convenience methods
├── events.go                          Event, Subscription, typed event helpers
├── callbacks.go                       purego callback thunks + closure registries
├── canvas.go                          Canvas node + CanvasDraw retained display-list API
├── registry.go                        per-App Kit / ComponentDef registry
├── internal/cabi/                     public C structs, constants, purego API table, loader
├── examples/showcase/                 capability showcase (headless + visible)
├── scripts/stage.ps1, stage.sh        stage libwenyi + sibling DLLs into ignored bin/
├── *_test.go                          loader/layout/app/element/events/canvas/registry tests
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

All contracted public names remain available; the changes above are additive or
call-syntax compatible.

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
`--tree file.json`, `--renderer auto|gpu|software|null`, `--width`, `--height`,
`--title`, `--library`. Headless defaults to 3 frames when neither `--frames`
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
- no-cgo proof: no `import "C"` sources and the test suite passes with
  `CGO_ENABLED=0`.

## License

Apache-2.0. See `LICENSE`.
