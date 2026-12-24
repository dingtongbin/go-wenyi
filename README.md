# go-wenyi

Pure-Go binding and component composition host over the public
[wenyi](https://github.com/dingtongbin/wenyi) C ABI, loaded dynamically with
[`purego`](https://github.com/ebitengine/purego) (`v0.11.3`). Desktop builds use
no cgo and no C toolchain; Android builds require `CGO_ENABLED=1` with the
Android NDK clang because purego v0.11.3 implements Android `dlopen` through
cgo (see [Android](#android-partial-emulator-evidence-only)). No private
headers and no second UI runtime.

- Module: `github.com/dingtongbin/go-wenyi`
- Public package: `wenyi` (`pkg/wenyi/`, imported as
  `github.com/dingtongbin/go-wenyi/pkg/wenyi`)
- Plain base component package: `components` (`pkg/components/`, imported as
  `github.com/dingtongbin/go-wenyi/pkg/components`) - source-owned plain
  layouts, Text/Label, Icon/Button recipes, form/data/feedback controls,
  Popup/Dialog/Popover/Sheet overlay compounds and Menu/Select/Combobox option
  base components over the public `pkg/wenyi` + `pkg/controller` APIs; explicit
  Palette/Recipe/StateStyles values only, no theme and no second runtime
- Thin mechanism controllers: `controller` (`pkg/controller/`, imported as
  `github.com/dingtongbin/go-wenyi/pkg/controller`) - non-owning overlay/
  trigger/focus-composite/presence controllers over live native mechanisms
  with no cached state, timers, registries or second runtime
- Framework service packages: `config` (`config/`) and `i18n` (`i18n/`) - optional
  Go-side application configuration/localization services over the public
  runtime Store, outside the wenyi core C ABI
- Native dependency: `libwenyi.dll` (+ `SDL3.dll`, `libfreetype-6.dll`,
  `libharfbuzz-0.dll`) built from wenyi main `1c4a288`, unified public ABI
  `0.1.0` (including View3D type 26 with the separately versioned `wy3d_`
  resource tier, MediaView type 29 with the optional external media-core
  plugin ABI, and the T1 overlay/composite/presence/slot/a11y additive ABI). Android uses `libwenyi.so` + `libSDL3.so` from the wenyi
  `android-x86_64` / `android` CMake presets.

## What this is

`go-wenyi` is a thin host over the public wenyi application C ABI
(`include/wenyi/wenyi.h`, `wenyi_components.h`, `wenyi_3d.h`, `wenyi_app.h` and
the public diagnostics tier `wenyi_diagnostics.h`):

- Every component, style, layout pass, event, Canvas command, frame commit,
  capture, tree dump and application-runtime operation (state store,
  transactions, selectors, bindings, components, pages, router, windows,
  messages, tasks) is executed by the native wenyi library.
- The Go layer owns only convenience composition: value-style builders, typed
  wrappers, per-App component kits, callback closure lifetime and library
  loading. It holds handles and copied values, never a second state graph,
  router, page stack, window bus or scheduler.
- `config` and `i18n` are optional Go-side framework services over the public
  runtime Store/transaction/native-binding/coarse-callback APIs. They add no
  native ABI symbols, own no package-global state, and keep live configuration
  and active locale values in native application-scoped AppStore slices. Per
  `D:\code\wenyi\docs\APP_FRAMEWORK.md` §5, translation catalogs, app
  formatting and application/product configuration are outside the wenyi core
  C ABI; these packages are Go ecosystem services, not wenyi core features.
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
| `wenyi/wenyi_components.h` | generic component runtime, values, props, actions, queries, subscriptions, `wy_value_release` (including View3D type 26 and MediaView type 29 props/events/actions/queries/pick/backend records, Popup type 30 overlays, FocusScope composite/presence/dynamic-slot/a11y relation mechanisms and their public records) |
| `wenyi/wenyi_3d.h` | separately versioned 3D resource tier: `wy3d_version`, `wy3d_capabilities`, descriptor initializers and mesh/material/instance create/destroy/validate/transform exports |
| `wenyi/wenyi_media_core.h` | optional external media-core plugin ABI (not an app export and not resolved/bound by go-wenyi; libwenyi loads the external core for MediaView) |
| `wenyi/wenyi_app.h` | full 123-function application runtime tier: Store/transactions/selectors/bindings, application components, pages/router/loaders/view state, window registry, message bus/request-reply, tasks/timers |
| `wenyi/wenyi_diagnostics.h` | tree/display/a11y/event dumps, BMP capture, snapshots, automation, debug control, replay, diff/bundle, deterministic input injection (tests/demo) |

`internal/cabi` declares the matching Go structs and purego function tables for
all 123 `wenyi_app.h` exports, all 18 `wy3d_*` resource-tier symbols and the
diagnostics/core symbols used above, including `wy_window_open_file_dialog`, `wy_window_save_file_dialog`,
`wy_window_show_message_dialog`, the custom-chrome window route
(`wy_window_set_custom_chrome`, `wy_window_get_custom_chrome`,
`wy_window_chrome_metrics_init`, `wy_window_set_chrome_metrics`,
`wy_window_hit_test_chrome`, `wy_window_begin_drag`,
`wy_window_show_system_menu`), the window control/zoom/display/present-mode
route (`wy_window_minimize`/`maximize`/`restore`/`resize`/`focus`/`raise`,
`wy_window_set_cursor`/`set_pointer_capture`/`set_a11y_enabled`/`set_parent`/
`set_modal`, `wy_context_resize`, `wy_context_get/set_page_zoom`,
`wy_context_get/set_pinch_zoom`, `wy_window_set_page_zoom`/`set_pinch_zoom`,
`wy_context_get_display_count`/`get_display_info`, `wy_window_get_display`/
`get_scale_info`/`get_present_mode`/`query_present_mode`), the context/window
observability route (`wy_context_get_frame_stats`, `wy_context_get_present_stats`,
`wy_context_get_damage_rects`, `wy_context_get_window_count`,
`wy_context_get_window`, `wy_window_get_frame_stats`,
`wy_window_get_present_stats`, `wy_window_get_damage_rects`), clipboard text
read/write (`wy_context_clipboard_read_text`/`write_text`), raw scene
hit-testing (`wy_context_hit_test`) and standalone surface presentation
(`wy_surface_desc_init`, `wy_surface_create`, `wy_surface_create_ex`,
`wy_surface_destroy`, `wy_surface_resize`,
`wy_surface_get_present_mode`, `wy_surface_query_present_mode`, `wy_present`),
text layout measurement and caret geometry (`wy_text_measure`,
`wy_text_offset_at`, `wy_text_caret_at`), the
advanced Canvas draw route
(`wy_canvas_set_transform`/`concat_transform`, `wy_canvas_set_blend`/
`set_blur`/`set_shadow`, `wy_canvas_fill_gradient` and
`wy_canvas_draw_image_nine`) and the public
diagnostics tier (dumps, snapshots, hit-test, automation, debug command,
replay, waits, diff, bundle, redaction, crash context/handler and input
injection). The in-memory capture/image route (`wy_context_capture`,
`wy_window_capture`, `wy_image_data`, `wy_image_save_bmp`,
`wy_image_release`, `wy_image_diff_json`) and extended tree dump route
(`wy_context_dump_tree_ex`, `wy_window_dump_tree_ex`) are bound through the
same diagnostics tier. The component batch, state-style and data-provider
route (`wy_component_set_many`, `wy_component_get_many`, `wy_component_reset`,
`wy_component_get_state_style`, `wy_component_set_data_provider`,
`wy_component_get_data_provider`, `wy_component_notify_data`) is bound with
`wy_data_item`/`wy_data_provider` (`DataItem`/`DataProvider`), the
`wy_data_count_fn`/`wy_data_item_fn`/`wy_data_text_fn` callback slots, and the
mirrored `WY_PROP_DATA_PROVIDER`/`OVERSCAN`/`RECYCLE`/`VARIABLE_HEIGHT` and
`WY_QUERY_DATA_PROVIDER` constants. The ABI check/support, identity-string,
error-domain and content-registry route (`wy_abi_check`, `wy_abi_supports`,
`wy_abi_build_id`, `wy_abi_lock_hash`, `wy_error_domain_name`,
`wy_registry_count`, `wy_registry_at`, `wy_registry_get`) is bound with
`wy_abi_request`, `wy_abi_report` and `wy_metadata` mirrors and the
`ABI*`, `Registry*`, `Domain*` and `MetaFlag*` constants.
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
| `wy_style` | 320 | matches `Style`; `border_colors[4]` at 268, ambient shadow at 284/288/292/296, transition fields at 300/304/308/312/316 |
| `wy_text_style` | 112 | `font` at 8, `font_family[64]` at 40, `font_weight` at 104, `font_style` at 108 |
| `wy_text_caret` / `wy_text_metrics` | 24 / 36 | caret geometry and text layout/font metrics; all field offsets checked |
| `wy_config` | 80 | |
| `wy_window_desc` | 96 | optional `backdrop` at offset 68 |
| `wy_window_backdrop_desc` / `wy_window_backdrop_state` | 28 / 28 | generic window backdrop request and resolved native/fallback state; all field offsets checked |
| `wy_surface_desc` | 40 | opaque native window/display handles, size and present mode; all field offsets checked |
| `wy_window_event` | 32 | |
| `wy_dialog_filter` / `wy_file_dialog_desc` / `wy_message_dialog_desc` | 24 / 40 / 48 | native dialog descriptors |
| `wy_canvas_desc` / `wy_stroke` | 328 / 40 | `wy_canvas_desc` embeds `wy_style`; `antialias` at 324 |
| `wy_gradient_stop` / `wy_gradient` | 8 / 56 | gradient stop and fill descriptor; all field offsets checked |
| `wy_str` / `wy_value` / `wy_prop` | 16 / 128 / 136 | |
| `wy_component_desc` / `wy_component_info` | 144 / 72 | |
| `wy_component_event` | 304 | |
| `wy_query_item` | 216 | |
| `wy_error` / `wy_abi_identity` | 80 / 120 | |
| `wy_abi_request` / `wy_abi_report` / `wy_metadata` | 64 / 72 / 112 | ABI negotiation records and content-registry metadata; all field offsets checked |
| `wy_a11y_info` / `wy_app_config` / `wy_scale_info` | 48 / 32 / 80 | |
| `wy_system_theme` / `wy_info` / `wy_window_metrics` | 28 / 112 / 64 | public platform/capability, backdrop capabilities and window metric/backdrop state records |
| `wy_window_chrome_metrics` | 20 | custom titlebar geometry; fields at offsets 4/8/12/16 |
| `wy_display_info` | 48 | monitor index/primary/bounds/work area/scale; offsets 0/4/8/12/28/44 |
| `wy_frame_stats` / `wy_present_stats` | 152 / 336 | per-frame stage/paint/tile/cache and cumulative present/GPU/cache counters; all public field offsets checked |
| `wy_automation_query_desc` / `wy_diff_desc` / `wy_diag_crash_info` | 40 / 56 / 32 | diagnostics query/diff/crash descriptors |
| `wy_tree_dump_desc` | 48 | extended tree dump options/filters; all field offsets checked |
| `wy_component_term_cell` | 80 | terminal cell record + flags/colors |
| `wy_component_term_row` | 40 | terminal row record |
| `wy_component_term_metrics` | 128 | terminal metrics snapshot |
| `wy_component_term_selection` | 48 | terminal selection record |
| `wy_component_term_search_match` | 48 | terminal search match record |
| `wy_component_term_link` | 48 | terminal hyperlink span record |
| `wy_data_item` / `wy_data_provider` | 72 / 64 | List/ContextMenu data provider rows and descriptor; `row_builder` at offset 56 |
| `wy_scroll_metrics` / `wy_visible_range` | 80 / 40 | raw query records returned through `wy_query_item.data`; all field offsets checked |
| `wy_text_input_state` / `wy_line_metrics` | 64 / 48 | text/IME input state and per-line metrics query records; all field offsets checked |
| `wy_overlay_placement` / `wy_overlay_layer` | 144 / 112 | Popup placement solve and overlay layer stack query records; all field offsets checked |
| `wy_composite_state` / `wy_composite_item` | 104 / 64 | FocusScope composite state and candidate item query records; all field offsets checked |
| `wy_presence_state` / `wy_a11y_relations` | 80 / 88 | generic presence lifecycle and a11y relation/validation query records; all field offsets checked |
| `wy_animation_key` / `wy_animation_desc` / `wy_animation_info` | 168 / 88 / 40 | 2D property animation key, descriptor and info; all field offsets checked |
| `wy_camera` / `wy_vertex` | 60 / 32 | View3D camera and mesh vertex records; all field offsets checked |
| `wy_mesh_desc` / `wy_material_desc` / `wy_instance_desc` | 40 / 32 / 88 | 3D resource descriptors; all field offsets checked |
| `wy_view3d_desc` | 396 | View3D component descriptor; camera/clear/msaa/depth/continuous/render_scale at 324/384/388/389/390/392 |
| `wy_component_view3d_pick` | 72 | ray-pick query record; all field offsets checked |
| `wy_component_media_backend` | 136 | MediaView backend/state query record; all field offsets checked |

Every descriptor created by the binding sets `struct_size` to the exact record
size. String C arguments are NUL-terminated (or explicit-length) and kept alive
across the purego call with `runtime.KeepAlive`. Returned borrowed strings and
buffers are copied before returning to Go.

## Architecture

```text
.
├── pkg/wenyi/                         public Go binding package (`wenyi`)
│   ├── doc.go, errors.go, loader.go   library resolution, purego binding load, status/error
│   ├── loader_android.go, loader_notandroid.go  /proc/self/maps Android native library dir discovery
│   ├── abi.go                         ABI check/supports/build-id/lock-hash helpers
│   ├── content_registry.go            native content-registry count/at/get metadata queries
│   ├── platform.go                    PlatformInfo/SystemTheme, WindowMetrics, SetIMEArea, SetFullscreen, cap bits
│   ├── window_controls.go             native window state/focus/cursor/capture/a11y/parent/modal controls
│   ├── presentation.go                zoom, displays, scale info, present modes, context resize
│   ├── surface.go                     standalone presentation surfaces (SurfaceDesc/Surface, wy_surface_*/wy_present)
│   ├── chrome.go                      custom chrome state, metrics, hit testing, drag, system menu
│   ├── values.go                      Color, Style/TextStyle builders, enums, Rect
│   ├── stats.go                       FrameStats, PresentStats, DamageRects, timing capabilities
│   ├── clipboard.go                   App clipboard text read/write over the public ABI
│   ├── app.go                         App, Window, owner-thread Run loop, window enumeration, fonts, loading
│   ├── runtime.go                     App.Runtime, feature/info/error/context/pump, scene bridges
│   ├── runtime_values.go              public Value/ValueKind, AppValue, ABI encode/decode/own
│   ├── runtime_callbacks.go           purego runtime thunks + closure registry
│   ├── runtime_store.go               Store slices, transactions, selectors, subscriptions, bindings
│   ├── runtime_components.go          definitions, instances, props/state/slots/context/effects/keyed children
│   ├── runtime_router.go              routes, router stacks (app/window), pages, loaders, view state
│   ├── runtime_window_registry.go     runtime window registry and lifecycle metadata
│   ├── runtime_messages.go            typed message bus, request/reply, cancellation
│   ├── runtime_tasks.go               owner-thread tasks, delayed timers, injectable clock
│   ├── runtime_props.go               public WY_PROP_* property constants
│   ├── component_props.go             batch set_many/get_many/reset and state-style getter
  ├── component_styling.go           scrollbar and choice/range indicator property helpers
│   ├── animation.go                   2D property animation handles, enums, App.Frame() and completion helper
│   ├── element.go                     Element, 25 base constructors + convenience methods
  ├── interaction.go                 context focus traversal and accessibility action wrappers
│   ├── menu.go                        ContextMenu (type 28), List row recipes and data providers
  ├── popup.go                       Popup (type 30), placements and prop helpers
  ├── overlay.go                     overlay layer/placement/trigger/dismiss queries, props, actions and events
  ├── composite.go                   FocusScope composite/roving-focus/selection queries, props, actions and events
  ├── presence.go                    generic component presence lifecycle query, props, actions and events
  ├── slots.go                       dynamic slot attach/detach/clear actions and slot-changed event
  ├── a11y_relations.go              a11y relations/validation query, setters, flags and invalid-changed event
  ├── component_queries.go           exported raw component query ID constants
│   ├── term.go                        Term (type 27) constructor, actions, props, queries and subscriptions
│   ├── view3d.go                      View3D (type 26), 3D resource tier wrappers, props/actions/queries/events
│   ├── media.go                       MediaView (type 29), props/actions/queries and media event subscriptions
│   ├── tree_query.go                  Element component queries, safe Wrap, raw Window.HitTest, typed TreeSnapshot and lookups
│   ├── actions.go                     public Action constants (WY_ACTION_*)
│   ├── diagnostics.go                 diagnostics tier wrappers: dumps, snapshots, automation, replay, diff, bundle, crash
│   ├── capture.go                     in-memory RGBA capture, CapturedImage pixels/BMP/diff and release
│   ├── tree_dump.go                   extended DumpTreeEx options, filters and node-kind constants
│   ├── injection.go                   deterministic input injection: text, IME, wheel, file drop, pointer/key
│   ├── events.go                      Event, Subscription, typed event helpers
│   ├── dialogs.go                     native file/message dialog options, async callback registry
│   ├── callbacks.go                   core component/window callback thunks + registries
│   ├── canvas.go                      Canvas node + CanvasDraw retained display-list API
│   ├── registry.go                    per-App Kit / ComponentDef registry
│   └── *_test.go                      loader/layout/app/element/events/canvas/registry/runtime tests
├── pkg/controller/                    thin mechanism controllers over pkg/wenyi (no cached state/timers)
│   ├── doc.go, helpers.go             boundary/ownership contract, structured error/property helpers
│   ├── overlay.go, trigger.go         overlay layer/placement/dismiss/events and trigger lifecycle
│   ├── focus.go, presence.go          FocusScope composite/selection and presence lifecycle
│   └── *_test.go                      real-DLL overlay/trigger/focus/presence tests
├── pkg/components/                    plain base components/recipes over pkg/wenyi+controller (no Theme/runtime)
│   ├── doc.go, style.go, options.go   explicit Palette/Recipe/StateStyles/BaseOptions and Apply
│   ├── a11y.go, control.go            a11y relation helpers, Binding/BindNative, ControlledElement cleanup
│   ├── layout.go, text.go             Stack/Box/Row/Column/Spacer/Divider/ScrollArea/ScrollBar, Text/Label
│   ├── icon.go, button.go             glyph/texture icons, IconFromSystem, Button/IconButton variants/recipes
│   ├── input.go, choice.go            Input/TextArea, Checkbox/Toggle/Radio/RadioGroup + recipes/controlled bindings
│   ├── slider.go, progress.go         Slider, Progress, Spinner, Badge explicit controls/feedback
│   ├── field.go, form.go              plain Field/Form layout, a11y relations, invalid/required/error state
│   ├── data.go, toast.go, tooltip.go  Table, Toast, Tooltip wrappers and recipes
│   ├── popup.go, dialog.go            Popup and Dialog overlays over controller.Overlay/native Popup
│   ├── popover.go, sheet.go           Popover and edge-mapped Sheet compounds
│   ├── menu.go, select.go             ContextMenu-backed Menu and Button/Popup/List Select base
│   ├── combobox.go                    Input/Popup/filtered-List Combobox base
│   └── *_test.go                      real-DLL headless constructor/style/a11y/binding/layout/overlay/render tests
├── config/                            Go-side config service (schema/layers/reload/watch/bind over native Store)
├── i18n/                              Go-side i18n service (locales/catalogs/plural/format over native Store)
├── internal/cabi/                     public C structs/constants, purego API tables (app_api/app_types), loader
├── examples/showcase/                 capability showcase (app bar + scrollable sections, headless + visible + tests)
├── examples/androidprobe/             pure-Go Android binding probe (no cgo source)
├── examples/androidapp/               separate Go module + AGP shell: c-shared JNI host harness
├── scripts/stage.ps1, stage.sh        stage libwenyi + sibling DLLs into ignored bin/
├── scripts/build-android.ps1          cross-build Android probe + Go c-shared library with NDK clang
└── artifacts/                         ignored headless captures, tree dumps and Android emulator evidence
```

The runtime window registry source file was renamed from `runtime_windows.go`
to `runtime_window_registry.go`; the old name was excluded by Go's `_windows`
GOOS filename rule on non-Windows targets (including Android).

### Threading and lifetime

- The wenyi context is **owner-thread confined**. `NewApp` calls
  `runtime.LockOSThread()` before creating the context; `App.Close` destroys the
  context and calls `runtime.UnlockOSThread()`.
- Use an `App`, its windows, elements, canvases and subscriptions from the
  goroutine that created the App. Callbacks run synchronously on that owner
  thread during pump/commit/action calls.
- `Element` wrappers are non-owning views. Closing a `Window` or `App` marks the
  associated scene dead; wrapper methods then return `WY_ERR_INVALID_HANDLE`
  style errors instead of touching destroyed native memory. `Animation`
  wrappers own a native `wy_animation` handle; `Animation.Close` is idempotent,
  safe on nil/stale/double-close and after `App.Close`, and off-owner-thread
  calls return `WY_ERR_WRONG_THREAD`. Active animations are advanced by
  `Window.Run` (including headless scenes) or explicit `App.Frame(dt)` steps.
- `Mesh`, `Material` and `Instance` wrap app-shared 3D resource handles from
  `wy3d_*`. Their `Destroy` methods are idempotent, nil-safe and a no-op after
  `App.Close`; `Validate`, `Instance.SetTransform`/`Transform` and attachments
  are owner-thread confined and return structured `StatusWrongThread`/
  `StatusInvalidHandle` errors for off-thread, stale, destroyed or foreign-App
  handles. Resource wrappers are not callbacks and hold no package-global
  state.
- MediaView delegates playback to the optional external media core loaded by
  libwenyi (`WENYI_MEDIA_CORE` or platform default discovery); go-wenyi binds
  no codec, audio backend, `wy_media_core_get_api` export or media worker
  threads. A missing/ABI-mismatched core leaves the component in
  `MediaStateError` with copied error/backend diagnostics and structured
  `StatusUnsupported` action errors; process-cached loader success in libwenyi
  means fixture playback tests run in isolated test subprocesses.
- Subscriptions allocate a small integer callback id and dispatch through one
  process-wide `purego.NewCallback` thunk per callback signature. This avoids
  the fixed Windows callback-slot limit and keeps Go closures alive until
  `Subscription.Close`, `Window.Close` or `App.Close`. Async file-dialog
  callbacks use the same one-thunk/integer-id pattern; their registry entries
  are one-shot and removed on completion, `Window.Close` or `App.Close`, and
  callback panics are recovered before returning to C.

### Library resolution

`ResolveLibraryPath` applies this order (first existing regular file wins):

1. `AppOptions.LibraryPath` (or `Load(path)`), exclusive when set.
2. `WENYI_LIBRARY`, exclusive when set.
3. `WENYI_ROOT/build/shared[/(Release|Debug)]`, `WENYI_ROOT`;
   on Android, directories of mapped `.so` files from `/proc/self/maps` (the
   APK native library directory);
   `./bin`, `./lib`; `<exe-dir>/bin`, `<exe-dir>/lib`, `<exe-dir>`; `./`.
4. Development fallback `../wenyi/build/shared` and
   `../../wenyi/build/shared` relative to the working directory and executable
   directory.

On Windows the loader calls `LoadLibraryExW` with
`LOAD_WITH_ALTERED_SEARCH_PATH` and prepends the library directory to `PATH`, so
sibling dependencies (`SDL3.dll`, `libfreetype-6.dll`, `libharfbuzz-0.dll`)
resolve from the same directory. On Android and Unix, purego calls `dlopen`
with `RTLD_NOW`; sibling `libSDL3.so` must be resolvable by the platform linker
namespace (APK `jniLibs` directory, or `LD_LIBRARY_PATH` for adb-shell binaries).
The first successful load is process-wide; `LoadedLibraryPath()` reports it.
Resolution and load failures are structured `*wenyi.Error` values:
`ResolveLibraryPath` / `WY_ERR_NOT_FOUND` for missing files (message lists tried
paths), `LoadLibrary` / `WY_ERR_PLATFORM` for `dlopen` failure with
`GOOS/GOARCH` context, and `BindPublicABI` / `WY_ERR_UNSUPPORTED` for symbol
binding failure.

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

## Android (partial; emulator + real-device evidence)

Android is a **partial** platform row in wenyi core (not a support pass). The
Go-side layer below has been verified on the local Android 15 x86_64 emulator
(`wenyi_api35`) and, on 2026-12-19, on a real vivo V2301A (Android 16/SDK 36,
arm64-v8a, 1260x2800, density 560 / 3.50 scale, 104px top cutout) over adb.
Real-device evidence covers the arm64 headless Go probe, the Go APK harness
(including GPU/Vulkan, soft keyboard/ASCII input, rotation and Home/resume
repaint) and the wenyi core probe. `go-wenyi-vant` and `examples/showcase`
were not built or run on Android; release gaps are listed below.

### purego / cgo finding

`purego v0.11.3` does not support Android with `CGO_ENABLED=0`:

- `purego/dlfcn.go` and the no-cgo Linux stubs are gated off by `!android`;
  `purego/dlfcn_android.go` forwards `Dlopen`/`Dlsym`/`Dlclose` to
  `internal/cgo`, whose implementation is cgo-only (`import "C"`).
- Measured cross-build (Go 1.25.9, `CGO_ENABLED=0 GOOS=android GOARCH=arm64
  go build ./...`) fails in the dependency with:
  `purego@v0.11.3/dlfcn_android.go:21:13: undefined: cgo.Dlopen` (also
  `Dlsym`, `Dlclose`).
- With `CGO_ENABLED=1` and NDK clang `28.2.13676358` as `CC`, the binding
  builds for `android/amd64` and `android/arm64` and both callbacks and
  `RegisterFunc` work. Desktop builds remain `CGO_ENABLED=0` purego; the
  binding module still contains no `import "C"`.

Use NDK 35-target clang wrappers (`x86_64-linux-android35-clang.cmd`,
`aarch64-linux-android35-clang.cmd`) from
`$ANDROID_HOME/ndk/28.2.13676358/toolchains/llvm/prebuilt/windows-x86_64/bin`.
`GOARCH` is Go's `amd64` for x86_64 (ABI `x86_64`) and `arm64` (ABI
`arm64-v8a`).

### Loading and platform hooks

- Android resolves `libwenyi.so` via `AppOptions.LibraryPath`/`Load(path)`
  (exclusive), `WENYI_LIBRARY` (exclusive), `WENYI_ROOT`, then directories of
  mapped `.so` files parsed from `/proc/self/maps` (the APK native library
  directory, e.g. `/data/app/.../lib/x86_64`), then the regular candidates.
  The Go probe on adb shell ran with
  `LD_LIBRARY_PATH=/data/local/tmp/wenyi-go` and
  `WENYI_LIBRARY=/data/local/tmp/wenyi-go/libwenyi.so`. The APK harness ran
  without `WENYI_LIBRARY`/`LibraryPath` and resolved `libwenyi.so` from the APK
  native library directory discovered through `/proc/self/maps`.
- `App.PlatformInfo()` wraps `wy_context_get_info` (`wy_info`): selected
  `PlatformID` (`"android"` for the Android SDL3 profile, `"sdl3"` alias,
  `"headless"` for headless contexts), `BackendID`, renderer, driver/adapter,
  pixel size/scale, and input/service/font capability masks. `AppOptions`
  already exposes `PlatformID`/`BackendID`; an explicit missing adapter returns
  `WY_ERR_UNSUPPORTED`. Its `SystemTheme` field is the last observed
  `wy_system_theme` snapshot stored in `wy_info` (`ColorSchemeUnknown` until a
  query or theme event refreshes it).
- `App.SystemTheme()` wraps `wy_context_get_system_theme` to refresh and return
  the selected adapter's current OS appearance on demand: color scheme
  (`ColorSchemeUnknown`/`Light`/`Dark`), high-contrast/reduced-motion/system-
  color flags (`SystemThemeHighContrast`/`ReducedMotion`/`SystemColors`) and
  OS accent/background/surface/text colors. This is platform appearance
  information, not a design theme. Headless or unsupported adapters return
  structured `StatusUnsupported` errors, closed/nil Apps return
  `StatusInvalidHandle`, and off-owner-thread calls return `StatusWrongThread`.
- `Window.Metrics()` wraps `wy_window_get_metrics`: logical/pixel client size,
  combined and display scale, focused/visible/minimized/fullscreen/maximized.
- `WindowOptions.Fullscreen` and `Window.SetFullscreen(bool)` wrap the public
  window fullscreen field/`wy_window_set_fullscreen` call.
- `Window.SetIMEArea(rect, caretX)` wraps `wy_context_set_ime_area` for custom
  input placement; framework text inputs also trigger core IME placement
  automatically on focus.
- `Window.Run` pumps plus dispatches input through `wy_window_pump_events`;
  `RunOptions.OnEvent` receives `WindowEvent` lifecycle records:
  Android rotation is `WindowEventResized` (observed `1080x2400 -> 2400x1080`
  and back on emulator; `1260x2800 -> 2800x1260` and back on the real device),
  background/resume are minimized/restored plus focus lost/gained, and back is
  normalized to `WY_KEY_ESCAPE` (`27`) key-down delivered to the focused
  element subscription. Real-device Home/resume repaints after wenyi core
  requests a frame on restored/exposed events and retries SDL's transient
  Android surface-loss swapchain acquire. `Event` also decodes touch/pen
  pointer `PointerID`/`PointerType`/`Pressure`, gesture
  `Gesture`/`GestureScale`, IME composition offsets and candidate metadata
  (`Candidates` strings) on the existing component callbacks. No
  per-frame/per-property sync was added; the new platform queries are explicit
  coarse calls.
- Public C ABI gaps (not bypassed in Go): there is no safe-area/cutout inset,
  status bar/system bar visibility or color, or orientation-lock field in
  `wy_window_metrics`, `wy_info`, `wy_scale_info` or `wy_window_desc`
  (`wy_insets` is a generic value variant, not a window safe-area query), and
  no Android `AccessibilityNodeInfo` bridge (`a11y_available()` reports false;
  core returns `WY_ERR_UNSUPPORTED`). A future core app ABI addition would be
  needed to expose those without platform code moving into Go.

### Build, probe and harness

```powershell
# Cross-build probe + c-shared harness for x86_64 and arm64-v8a
powershell -ExecutionPolicy Bypass -File scripts\build-android.ps1 -Arch all -StageJniLibs
# Single ABI
powershell -ExecutionPolicy Bypass -File scripts\build-android.ps1 -Arch amd64 -StageJniLibs
```

Outputs: `artifacts/android/x86_64/{wenyi-androidprobe,libwengigo.so,libwengigo.h}`
and `artifacts/android/arm64-v8a/{wenyi-androidprobe,libwengigo.so,libwengigo.h}`
(the header is generated by cgo for `-buildmode=c-shared`). With
`-StageJniLibs`, the script copies `libwengigo.so`, wenyi core
`build/android-x86_64/libwenyi.so` + `_deps/sdl3/libSDL3.so` (or
`build/android/...` for arm64) into
`examples/androidapp/android/app/src/main/jniLibs/<abi>/`.

Headless probe on emulator (emulator only):

```powershell
$adb = 'D:\tools\android-sdk\platform-tools\adb.exe'
& $adb shell 'mkdir -p /data/local/tmp/wenyi-go'
& $adb push artifacts/android/x86_64/wenyi-androidprobe /data/local/tmp/wenyi-go/
& $adb push D:\code\wenyi\build\android-x86_64\libwenyi.so /data/local/tmp/wenyi-go/
& $adb push D:\code\wenyi\build\android-x86_64\_deps\sdl3\libSDL3.so /data/local/tmp/wenyi-go/
& $adb shell 'chmod 755 /data/local/tmp/wenyi-go/wenyi-androidprobe && cd /data/local/tmp/wenyi-go && LD_LIBRARY_PATH=/data/local/tmp/wenyi-go WENYI_LIBRARY=/data/local/tmp/wenyi-go/libwenyi.so ./wenyi-androidprobe --capture probe.bmp --tree probe.json'
```

Measured (emulator `wenyi_api35`, Android 15 x86_64, 2026-12-19):
library `/data/local/tmp/wenyi-go/libwenyi.so`, version `0.1.0`, ABI `0.1.0`,
feature `1`, platform `headless`, backend `software`, renderer `2`, pixel
`640x480`, tree `2173` bytes, capture `1228854` bytes, 3 frames. Cross-built
artifacts: x86_64 probe `3542064` bytes, `libwengigo.so` `3479592` bytes;
arm64-v8a probe `3442600` bytes, `libwengigo.so` `3384384` bytes.

Real arm64 device (`vivo V2301A`, Android 16, `10AD8R04UC00230`): pushed
`artifacts/android/arm64-v8a/wenyi-androidprobe` plus the current
`build/android/libwenyi.so` and `libSDL3.so` to `/data/local/tmp/wenyi-go` and
ran the same command; output: `library=/data/local/tmp/wenyi-go/libwenyi.so
version=0.1.0 abi=0.1.0 feature=1`, `platform=headless backend=software
renderer=2 driver=software adapter=cpu pixel=640x480 scale=1.00 input=0x0
services=0x0 fonts=0x1 software_fallback=false`, `tree_bytes=2173`,
`capture=probe.bmp bytes=1228854`, `frames=3 layout_passes=1 ok`. Local
evidence: `build/android_evidence/real_device/go_androidprobe_arm64.{txt,bmp}`
and `go_androidprobe_arm64_tree.json`.

Full window/input/lifecycle harness (separate Go module
`examples/androidapp`, c-shared `libwengigo.so` + AGP shell extending SDL's
`SDLActivity`): see [`examples/androidapp/README.md`](examples/androidapp/README.md).
Measured emulator-only logcat (`adb logcat -s wenyi-go`) with the x86_64 APK:

```text
platform=android backend=software renderer=2 driver=software adapter=cpu pixel=800x600 scale=1.00 input=0x3f services=0x3d fonts=0x1 software_fallback=true
metrics logical=411x914 pixel=1080x2400 scale=2.62 display_scale=2.62 focused=true visible=true fullscreen=false minimized=false
window_event type=6/8/9 ... (focus gained, resized, DPI changed)
pointer event=0x23/0x20/0x21 id=2 type=touch ... pressure=1.00/0.00
key_down key=104/101/108/111 ...; text event=0x32 text="h"...; key_down key=27 (back/Escape)
window_event type=8 width=2400 height=1080 ... (rotation) and back to 1080x2400
HOME/resume: window_event types 7/6 (focus) and 3/4 (minimized/restored)
```

The screenshot showed the focused `Input` with typed text (`hello`) and the
Android soft keyboard. `RendererGPU` requested the GPU backend with the default
software fallback; the emulator run selected `backend=software`
`software_fallback=true` (emulator started with
`-gpu swiftshader_indirect -feature -Vulkan`). Core GPU/Vulkan emulator
evidence is separate in the wenyi repository.

Real arm64 device (`vivo V2301A`, Android 16/SDK 36, 1260x2800, density 560):
the arm64-only APK (`4,465,609` bytes) rendered through
`libwenyi.so` loaded from the APK native library directory, showed the
on-device soft keyboard, accepted `adb shell input text hello` / `abc`, and
after HOME/resume kept the text/keyboard active and repainted; rotation
rendered in landscape. This exercised the wenyi core fixes for SDL3 Android
surface-loss swapchain retry (`src/render/gpu/gpu_renderer.cpp`) and
restored/exposed repaint requests (`src/core/window.cpp`). Local screenshots
are under `D:\code\wenyi\build\android_evidence\real_device\`
(`go_fresh_abc.png`, `go_resume_abc_def.png`, `go_fixed_rotation2.png`).

Final debug APK with both `arm64-v8a` and `x86_64` jniLibs (`libSDL3.so`,
`libwengigo.so`, `libwenyi.so` each): `8,607,216` bytes, built by AGP 9.0.1 /
Gradle 9.1.0; installed and launched on the x86_64 emulator. Local evidence
under ignored `artifacts/android/evidence/`: `androidprobe_headless.{bmp,txt}`,
`androidprobe_headless_tree.json`, `androidapp_final.logcat.txt`,
`androidapp_session.logcat.txt`, `androidapp_window.png` (keyboard/text `hello`)
and `androidapp_window_final.png`.

Limitations: cgo required for the Android Go build; Android debug APK only
(no release signing/AAB); full QWERTY/CJK IME composition and candidate
selection are not asserted beyond observed soft keyboard/ASCII input;
AccessibilityNodeInfo bridge not wired; safe-area/status-bar/cutout ABI
missing (content starts under the 104px status bar/cutout); bundled Android
font/CJK/emoji corpus unverified; no Android performance budgets or
device-loss/soak evidence.

## Quick start

```go
package main

import (
    "fmt"
    "github.com/dingtongbin/go-wenyi/pkg/wenyi"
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

`Color` (`RGB`, `RGBA`, `HexColor`, `WithAlpha`, `String`), `Font`, `Point`,
`Rect`, `FillRule`, `BlendMode`, `GradientType`, `GradientSpread`,
`GradientStop`, `Gradient`, `Style` (`NewStyle`), `TextStyle` (`NewTextStyle`).

`Style` is an opaque value matching `wy_style`; the zero `Style{}` and
`TextStyle{}` are valid and normalize to native defaults. All contract builders
are implemented: `Display`, `Position`, `Absolute`, `Relative`, `Width`,
`Height`, `WidthPercent`, `HeightPercent`, `MinWidth`, `MaxWidth`, `MinHeight`,
`MaxHeight`, `Left`, `Top`, `Right`, `Bottom`, `Margin`, `MarginHV`,
`MarginTRBL`, `Padding`, `PaddingHV`, `PaddingTRBL`, `Gap`, `Background`,
`Border`, `BorderWidth`, `BorderWidthTRBL`, `BorderColor`, `BorderColorTop`,
`BorderColorRight`, `BorderColorBottom`, `BorderColorLeft`, `Radius`,
`RadiusCorners`, `FlexGrow`, `FlexShrink`, `FlexBasis`, `AlignItems`,
`AlignSelf`, `JustifyContent`, `Overflow`, `Opacity`, `ZIndex`, `Shadow`,
`ShadowAmbient`, `Transition`, `TransitionDelay`,
`TransitionIgnoreReducedMotion`, `Cursor`, plus additive `Blur`, `Transform`,
`Translate`, `FillWidth`, `FillHeight`, `Clip`, `OverflowXY`.

`wy_style.border_colors[4]` mirrors per-side top/right/bottom/left border
colors appended after `shadow_blur`; a side whose alpha is 0 (including an
unset method) falls back to `border_color`, so single-color `BorderColor` /
`Border` builders keep their existing behavior. `StyleSnapshot.BorderColors`
returns the computed per-side values from `Element.ComputedStyle()`.

`wy_style` appends `shadow_ambient_color` and its offset/blur fields
(`shadow_ambient_offset_x`, `shadow_ambient_offset_y`, `shadow_ambient_blur`)
for an optional secondary ambient outer shadow rendered beneath the primary
`Shadow`. `Style.ShadowAmbient(color, offsetX, offsetY, blur)` sets them; an
ambient color with alpha 0 disables rendering while preserving the original
single-shadow path, and negative blur or non-finite offsets/blur are rejected
by the native core. `StyleSnapshot.ShadowAmbientColor`,
`ShadowAmbientOffsetX`, `ShadowAmbientOffsetY` and `ShadowAmbientBlur` expose
the computed secondary shadow color and geometry. The appended ambient fields
shift `wy_canvas_desc` to 328 bytes (`antialias` at 324) and `wy_view3d_desc`
to 396 bytes (camera/clear/msaa/depth/continuous/render_scale at
324/384/388/389/390/392).

`wy_style` also appends `transition_duration_ms` (300), `transition_delay_ms`
(304), `transition_easing` (308), `transition_properties` (312) and
`transition_flags` (316), making the record 320 bytes. `Style.Transition`
accepts `StyleTransition` bitmask constants (`StyleTransitionBackground`,
`Border`, `Opacity`, `Transform`, `Geometry`, `All`), duration in ms and an
`Easing`; `TransitionDelay` sets the delay, and
`TransitionIgnoreReducedMotion(bool)` toggles the reduced-motion opt-out flag
while preserving other flags. An empty mask or zero duration keeps instant
switching; the native core validates easing/mask/flag values.
`Style.Opacity(v)` sets `StyleFlagOpacityExplicit` so a state style can
intentionally override a base opacity (including `1.0`) while an unset state
opacity inherits it. `StyleSnapshot` exposes all five transition fields, and
`DefaultStyle().Gap` uses the native negative-zero unspecified sentinel.
The `wenyi_backend.h` paint-state/layer backend records gained matching ambient
fields but are not wrapped by this Go binding.

`TextStyle` additionally exposes `FontFamily`, `FontWeight` and `FontStyle`
builders matching the appended `wy_text_style` face-selection metadata used
when `Font` is 0. `FontFamilyMax` is 64; family names are truncated to 63 UTF-8
bytes and NUL-terminated. `FontWeight` takes OS/2 usWeightClass 1..1000 (0
means native default 400) and `FontStyle` selects `FontStyleNormal`,
`FontStyleItalic` or `FontStyleOblique`. An explicit `Font` handle always takes
precedence and ignores family/weight/slant metadata.

Enums: `Display*`, `Position*`, `Align*`, `Justify*`, `Overflow*`, `Cursor*`,
`TextAlign*`, `FontStyle*` (`FontStyleNormal`/`Italic`/`Oblique`),
`WrapMode` (`WrapNone`/`WrapWord`/`WrapCharacter`),
`State*` (`StateNormal`=1 .. `StateError`=7), `Renderer*`,
`A11yRole*`, `A11yAction*` (`A11yActionFocus`/`Activate`/`Increment`/
`Decrement`/`SetValue`), `BlendMode*` (`BlendSrcOver`=0 .. `BlendOverlay`=4),
`FillRule*` (`FillNonZero`/`FillEvenOdd`), `GradientType*`
(`GradientLinear`/`GradientRadial`/`GradientConic`) and `GradientSpread*`
(`GradientPad`/`GradientRepeat`/`GradientReflect`).

### App and Window

`NewApp(AppOptions)` creates the context and attached application runtime;
`App.Close` is idempotent. `App` also exposes `NewWindow`, `RequestFrame`,
`CaptureImage`, `DumpTreeEx`, `LoadFontFile`, `LoadFontBytes`, `DefaultFont`,
the per-App registry (`Use`, `RegisterComponent`, `ComponentDef`,
`ComponentNames`, `CreateComponent`, plus `InstalledKits`).

`App.LoadFontBytes(data []byte) (Font, error)` wraps `wy_font_load` for
in-memory TTF/OTF faces: the core copies the font bytes during the call, so the
Go slice may be modified or released immediately after it returns. Loaded fonts
are owned by the App and released by `App.Close`; text using a released font
falls back to the embedded default face. Empty or invalid data returns a
structured `StatusInvalidArgument` error, closed/nil Apps return
`StatusInvalidHandle`, and off-owner-thread calls return `StatusWrongThread`.
`LoadFontFile` remains the path-based wrapper with unchanged behavior.

`App.FocusNext(direction int32) error` wraps `wy_context_focus_next` for
context-wide focus traversal: positive direction moves to the next focusable
accessibility node, negative to the previous one, and zero returns a structured
`StatusInvalidArgument` error before native dispatch. `App.A11yAction(node
*Element, action A11yAction, value any) error` wraps `wy_context_a11y_action`
with `A11yActionFocus`/`Activate`/`Increment`/`Decrement`/`SetValue`; `value`
accepts nil (0) or a finite numeric Go value converted to the C float payload.
Actions run in the node's own scene context (headless or native window),
dispatch synchronously and record `WY_EVENT_A11Y_ACTION`; invalid
direction/action/value inputs return structured `StatusInvalidArgument` errors,
nil/foreign/stale node handles and closed/nil Apps return `StatusInvalidHandle`,
and off-owner-thread calls return `StatusWrongThread`. Existing element-level
`FocusNext`/`FocusPrev`/`FocusFirst`/`FocusLast` action helpers remain
compatible.

`Window` exposes `Root`, `Commit(force)`, `Present`, `RequestFrame`,
`RequestClose`, `CaptureBMP`, `CaptureImage`, `DumpTree`, `DumpTreeEx`,
`TreeSnapshot`, `Wrap`, `Run(RunOptions)`, `SetTitle`, `Close`, `LayoutPasses`
(plus `Headless`) and the diagnostics methods documented under
[Diagnostics](#diagnostics-wenyi_diagnosticsh). `App` also exposes
`RequestQuit()` and `ShouldQuit()`. `Run` pumps lifecycle events/runtime tasks, calls
`OnFrame(dt)`, commits, presents when `Present` is true and non-headless, and
idle-waits via `wy_context_wait_idle` when nothing is dirty. Frames committed
inside event callbacks or before `Run` starts are tracked as pending and
presented on the current `Run` iteration even though the core dirty flags were
cleared by the commit; a failed present stays pending until a later retry.

Callback-safe close/quit sequence for `Window.Run`: from a button or menu
callback (or `OnFrame`/`OnEvent`), call `Window.RequestClose()` to queue
`WY_WINDOW_EVENT_CLOSE_REQUESTED`, or `App.RequestQuit()` to set the shared
application quit flag. `Window.Run` observes either request, stops the pump
normally and returns `nil`; call `Window.Close()` or `App.Close()` only after
`Run` returns. Do not call `Window.Close()` inside a callback while `Run` is
active. Headless windows return `StatusUnsupported` from `RequestClose`; closed
or nil handles return structured `StatusInvalidHandle` errors.

Platform/mobile additions: `App.PlatformInfo() (PlatformInfo, error)` (from
`wy_context_get_info`), `App.SystemTheme() (SystemTheme, error)` (fresh
`wy_context_get_system_theme` query distinct from the `PlatformInfo` snapshot),
`Window.Metrics() (WindowMetrics, error)` (from
`wy_window_get_metrics`, including the resolved `Backdrop` state),
`Window.SetFullscreen(bool) error`,
`Window.SetIMEArea(rect, caretX) error` (from `wy_context_set_ime_area`), and
input/service/font capability bit constants (`InputCap*`, `ServiceCap*`,
`FontCap*`, `PlatformCapabilityWindowBackdrop`) plus `ColorScheme*`,
`SystemTheme*` and `WindowBackdrop*` appearance/request constants.
`WindowOptions.Backdrop` accepts a generic `WindowBackdropDesc`
(`WindowBackdropBlur`/`Tint`/`Noise`/`Desaturate`, `BlurRadius`,
`NoiseOpacity`, `Desaturate`, `FallbackColor`); `DefaultWindowBackdropDesc()`
returns the disabled opaque-black default, `PlatformInfo.WindowBackdropCapabilities`
reports native field support, and `WindowMetrics.Backdrop` (`WindowBackdropState`)
reports supported/requested/active flags, native-vs-fallback activation, high
contrast suppression and the opaque fallback color. When native backdrop fields
are unsupported or fail, the core deterministically clears the scene with the
opaque fallback color for capture/present; no native-behind pixel readback is
performed. Entering OS high contrast disables any previously applied native
backdrop (`set_window_backdrop` with flags 0) and reports the fallback state;
leaving high contrast reapplies the supported requested fields. The core's
size-aware compatibility contract accepts legacy 72-byte / current 96-byte
`wy_window_desc` (zero `struct_size` is legacy 72; `wy_window_create` ignores
backdrop for legacy descriptors), legacy 36-byte / current 64-byte
`wy_window_metrics` outputs, and legacy 104-byte / current 112-byte `wy_info`
outputs; `App.PlatformInfo` and `Window.Metrics` always request the current
sizes, while the raw exported `wy_window_desc_init` initializes only legacy 72
bytes. Platform adapter descriptors are 408 bytes current; zero/392-byte legacy
adapters normalize appended backdrop callbacks to null, and advertising
`PlatformCapabilityWindowBackdrop` requires the full 408-byte adapter with both
callbacks. `WindowOptions` booleans are literal: `Show`, `Resizable`,
`HighDPI`, `Fullscreen` and `CustomChrome` default to `false` in a zero struct;
set them explicitly (the showcase does). `AppOptions.PresentMode` and
`WindowOptions.PresentMode` select the context default / window presentation
mode (`PresentModeDefault` = inherit, `PresentModeVSync`, `PresentModeMailbox`,
`PresentModeImmediate`); explicit unsupported modes fail creation with
`StatusUnsupported` instead of silently falling back.

Window controls, zoom, displays and presentation: `Window` exposes
`Minimize`, `Maximize`, `Restore`, `Resize(width, height)`, `Focus`, `Raise`,
`SetCursor(Cursor)`, `SetPointerCapture(bool)`, `SetA11yEnabled(bool)`,
`SetParent(parent *Window, modal bool)` and `SetModal(bool)` over
`wy_window_minimize`/`maximize`/`restore`/`resize`/`focus`/`raise`,
`wy_window_set_cursor`/`set_pointer_capture`/`set_a11y_enabled`/`set_parent`/
`set_modal`. Headless windows return structured `StatusUnsupported`; closed or
nil windows return `StatusInvalidHandle`; adapters without the route surface
the native `WY_ERR_UNSUPPORTED` status; invalid resize values/cursor shapes
return the native `StatusInvalidArgument`. A parent must be a live native window
of the same App; a nil parent detaches and clears modal state, while
`SetModal(true)` without a parent returns `StatusInvalidState`.
`SetA11yEnabled(false)` succeeds on native windows and enabling without a native
bridge returns `StatusUnsupported`.

- `App.Resize(logicalWidth, logicalHeight, pixelWidth, pixelHeight,
  contentScale)` wraps `wy_context_resize`; invalid dimensions/scales return
  `StatusInvalidArgument`, and `contentScale == 0` keeps the current device
  scale.
- Zoom: `App.PageZoom`/`PinchZoom`/`SetPageZoom`/`SetPinchZoom` and
  `Window.PageZoom`/`PinchZoom`/`SetPageZoom`/`SetPinchZoom` wrap the context
  getters/setters and `wy_window_set_page_zoom`/`set_pinch_zoom`. Zoom values
  must be finite in `[0.1, 8.0]`, equal values are idempotent, page zoom reflows
  the layout viewport and pinch zoom is transform-only. Headless windows apply
  window-scoped zoom to their shared context scene.
- Displays and scale: `DisplayInfo{Index, Primary, Bounds, WorkArea, Scale}`
  mirrors `wy_display_info` and `ScaleInfo` mirrors `wy_scale_info`;
  `App.DisplayCount`, `App.DisplayInfo(index)`, `Window.DisplayInfo`,
  `App.ScaleInfo` and `Window.ScaleInfo` wrap
  `wy_context_get_display_count`/`get_display_info`, `wy_window_get_display`
  and `wy_context_get_scale_info`/`wy_window_get_scale_info`. Out-of-range
  display indices return native `StatusInvalidArgument`; missing window display
  routes return `StatusUnsupported`.
- Presentation: `PresentMode` mirrors `wy_present_mode` (`PresentModeDefault`,
  `PresentModeVSync`, `PresentModeMailbox`, `PresentModeImmediate`) and
  `WindowDisplayPrimary` mirrors `WY_WINDOW_DISPLAY_PRIMARY`.
  `Window.PresentMode()` wraps `wy_window_get_present_mode`;
  `Window.QueryPresentMode(mode)` wraps `wy_window_query_present_mode` and
  returns `(supported, nil)` without changing the active mode, or
  `StatusInvalidArgument` for an invalid mode.
- Standalone surfaces: `App.NewSurface(SurfaceDesc) (*Surface, error)` wraps
  `wy_surface_desc_init` and `wy_surface_create_ex`; `SurfaceDesc` mirrors
  `wy_surface_desc` (`NativeWindow`, `NativeDisplay`, `Width`, `Height`,
  `PresentMode`). Native handles are opaque and never dereferenced by Go or
  the binding; `NativeWindow` is required and must stay valid until the
  surface closes, `NativeDisplay` is optional, dimensions must be positive and
  `PresentModeDefault` inherits the App context default. Explicit unsupported
  modes fail creation with `StatusUnsupported`. `Surface` owns the native
  `wy_surface*` and exposes owner-thread `Resize(width, height)` over
  `wy_surface_resize`, `Present()` over `wy_present`, `PresentMode()` over
  `wy_surface_get_present_mode`, `QueryPresentMode(mode)` over
  `wy_surface_query_present_mode` (valid unsupported modes report
  `(false, nil)`), `Valid()` and idempotent `Close()` over
  `wy_surface_destroy`. `Resize` updates the attached context layout/render
  viewport; `App.Close` detaches and destroys remaining surfaces before the
  context is destroyed. Headless Apps and adapters without software
  presentation return `StatusUnsupported` from `NewSurface`; closed, stale or
  nil handles return `StatusInvalidHandle`; off-owner-thread calls return
  `StatusWrongThread` and leave the surface live. No theme or package-global
  surface state is added.
- Context observability, window enumeration, clipboard and raw hit-test:
  - `App.FrameStats()`/`Window.FrameStats()` wrap
    `wy_context_get_frame_stats`/`wy_window_get_frame_stats` and mirror
    `wy_frame_stats` (152 bytes; offsets checked in `layout_test.go`). All
    stage/paint/tile/glyph/layer fields and timing capability constants
    (`TimingCapLayout`, `TimingCapPaint`, `TimingCapCPURaster`,
    `TimingCapCPUEncode`, `TimingCapCPUSubmit`, `TimingCapPresentWait`,
    `TimingCapGPUWait`, `TimingCapGPUTimestamp`) are exposed. Headless windows
    query their shared context scene through the context call.
  - `App.PresentStats()`/`Window.PresentStats()` wrap
    `wy_context_get_present_stats`/`wy_window_get_present_stats` and mirror
    `wy_present_stats` (336 bytes); `PresentMode` is the negotiated
    `wy_present_mode` of the last successful present and production present
    paths keep readback/download counters at zero.
  - `App.DamageRects()`/`Window.DamageRects()` apply the public two-call
    damage-rect query convention (nil/0 count query, then copy up to capacity,
    retrying if the count grows) and return fresh `[]Rect` copies or nil when
    no rectangles are recorded; no borrowed native storage escapes. Headless
    windows use their shared context scene.
  - `App.WindowCount()`/`App.Windows()` enumerate live windows in creation
    order and return fresh slices of existing `NewWindow` wrappers. Native Apps
    use `wy_context_get_window_count`/`wy_context_get_window` and map each
    borrowed context-owned handle to its owning wrapper; headless Apps return
    their live headless scene window wrappers because headless windows have no
    native framework handle. Closed or nil Apps return 0/nil, and the returned
    slice does not transfer ownership.
  - `App.ClipboardReadText()`/`App.ClipboardWriteText(text)` wrap
    `wy_context_clipboard_read_text`/`wy_context_clipboard_write_text`. Reads
    copy the UTF-8 bytes out of the library-owned `wy_buffer` and release it
    before returning; an empty clipboard succeeds with `""`. Writes pass an
    explicit byte length and the core copies the input; the core rejects NUL
    bytes and oversized text with structured errors. Adapters without a
    clipboard route (for example the headless adapter) return
    `StatusUnsupported`.
  - `Window.HitTest(x, y)` wraps the raw `wy_context_hit_test` query and returns
    a validated non-owning `*Element` wrapper for the topmost enabled/visible
    node under logical scene coordinates, or `(nil, nil)` on a miss. It is
    read-only (no hover/focus/input/paint mutation), uses the committed layout,
    rejects non-finite coordinates with `StatusInvalidArgument`, and returns
    `StatusInvalidHandle`/`StatusWrongThread` for stale handles or off-owner
    calls.
  All these methods are owner-thread confined; error-returning methods report
  structured `*Error` values for closed/nil handles, wrong-thread calls and
  native failures.

Custom chrome / self-drawn titlebar: `WindowOptions.CustomChrome` opts a native
window into frameless custom chrome, and `Window` exposes the runtime custom
chrome ABI through owner-thread methods with structured errors:

- `SetCustomChrome(enabled bool) error` wraps `wy_window_set_custom_chrome`;
  opting in requires a platform adapter with custom-chrome support and
  otherwise returns the native `WY_ERR_UNSUPPORTED` error. `CustomChrome() bool`
  wraps `wy_window_get_custom_chrome` (false for headless/closed/nil windows).
- `SetChromeMetrics(ChromeMetrics) error` wraps
  `wy_window_set_chrome_metrics`. `ChromeMetrics` mirrors
  `wy_window_chrome_metrics` (`TitlebarHeight`, `CaptionButtonWidth`,
  `CaptionButtons`, `ResizeBorder`); `NewChromeMetrics()` returns the native
  defaults matching `wy_window_chrome_metrics_init` (36 px titlebar, 46 px
  caption buttons, 6 px resize border, minimize/maximize/close buttons). Invalid
  non-finite or negative geometry returns the native `StatusInvalidArgument`
  error; adapters without the native hit-test route return `StatusUnsupported`.
- `HitTestChrome(x, y float32) (ChromeRegion, error)` wraps
  `wy_window_hit_test_chrome` and classifies logical client coordinates as
  `ChromeRegionClient`, `ChromeRegionDrag`, `ChromeRegionMinimize`,
  `ChromeRegionMaximize`, `ChromeRegionClose` or `ChromeRegionResize*` (left,
  top, right, bottom and four corners). It returns `StatusInvalidState` when
  custom chrome is not enabled and `StatusInvalidArgument` for non-finite
  coordinates.
- `BeginDrag() error` wraps `wy_window_begin_drag` (native move fallback) and
  `ShowSystemMenu(x, y int32) error` wraps `wy_window_show_system_menu` (native
  system menu at a logical client point). `TitlebarButtonMinimize`,
  `TitlebarButtonMaximize` and `TitlebarButtonClose` mirror
  `WY_TITLEBAR_BUTTON_*`.
- Headless windows return structured `StatusUnsupported` errors; closed or nil
  windows return structured `StatusInvalidHandle` errors; unsupported platform
  adapters surface the native `WY_ERR_UNSUPPORTED` status and context message.
  No theme or package-global chrome state is added.

Windows shell helpers (pure Go, `CGO_ENABLED=0`):

- `LoadSystemIcon(kind SystemIconKind) (SystemIcon, error)` decodes the native
  shell stock icon for `SystemIconFile` (neutral generic page, independent of
  filename/extension) or `SystemIconFolder` (standard folder with tab) into
  row-major straight-alpha RGBA8 pixels via `SHGetFileInfoW` with
  `SHGFI_USEFILEATTRIBUTES`. Non-Windows builds return `StatusUnsupported`;
  invalid kinds return `StatusInvalidArgument`. Pass the result to
  `App.NewTexture` for Canvas/Image rendering.
- `OpenWithDefaultApp(path string) error` uses ShellExecuteW "open" (see
  `open_windows.go`); `(*Window).ChooseFolder(FolderDialogOptions)` uses
  `IFileOpenDialog` with `FOS_PICKFOLDERS` (see `choose_folder_windows.go`).

Native dialogs:

- `Window.OpenFileDialog(opts FileDialogOptions, callback FileDialogCallback) error`
  and `Window.SaveFileDialog(...) error` wrap
  `wy_window_open_file_dialog`/`wy_window_save_file_dialog`. Options carry
  `Title`, `DefaultLocation`, `Filters []DialogFilter{Name, Pattern}` and
  `AllowMultiple` (open dialogs only; save dialogs reject it with
  `StatusInvalidArgument`). The core copies the descriptor and UTF-8 strings
  before the request returns.
- Completion runs asynchronously on the owner thread from the window event pump
  (for example `Window.Run`) with copied UTF-8 paths. User cancellation yields
  an empty/nil path list and nil error; native/core failures yield `*wenyi.Error`
  with the completion status; callback panics are contained and never cross the
  C boundary.
- Only one file dialog may be pending per window: a second request returns
  `StatusInvalidState`. Headless windows and adapters without the native route
  return `StatusUnsupported`; closed windows return `StatusInvalidHandle`.
  Pending entries are released on completion, `Window.Close` and `App.Close`,
  and no callback fires after the window or app closes.
- `Window.ShowMessageDialog(opts MessageDialogOptions) (int, error)` wraps
  `wy_window_show_message_dialog` synchronously and returns the selected
  zero-based button index (`-1` with error on failure). Options carry `Title`,
  `Message`, `Buttons`, `DefaultButton`/`CancelButton` indices (`-1` /
  `DialogButtonNone` for none) and `Flags` (`MessageDialogError`,
  `MessageDialogWarning`, `MessageDialogInformation`). Empty `Buttons` uses the
  core default single "OK" button. Headless windows return `StatusUnsupported`.
- File-drop events: `Event.Paths` carries copied dropped file paths from
  `WY_EVENT_FILE_DROP` (`strings`/`string_count`) and `Event.DroppedText`
  carries dropped text when `text` is populated. `Window.OnFileDrop(func([]string))`
  subscribes the window root and fires once per drop (the root's capture-phase
  copy is ignored); its `*Subscription` is released by `Subscription.Close`,
  `Window.Close` and `App.Close`. Raw root subscriptions using
  `Window.Root().Subscribe(EventClassMask(EventClassDragDrop), EventFileDrop, fn)`
  see `EventPhaseCapture`/`EventPhaseTarget`/`EventPhaseBubble` phases (a drop
  over a descendant bubbles through root after capture) and can inspect
  `Event.DroppedText`.

### Text measurement and caret geometry

`App` exposes the public deterministic text layout and caret ABI as coarse
owner-thread methods; every call delegates shaping, wrapping, font fallback and
line metrics to the native library:

- `App.MeasureText(text string, style TextStyle, maxWidth float32, wrap WrapMode)
  (TextMetrics, error)` wraps `wy_text_measure`. `TextMetrics` mirrors
  `wy_text_metrics`: `LineCount`, `Width`, `Height`, `LineHeight`, `Ascent`,
  `Descent` and `Baseline` (`Baseline` is 0 when there are no lines; empty text
  reports `LineCount == 0` with resolved line/face metrics).
- `App.TextCaretAt(text string, style TextStyle, maxWidth float32, wrap WrapMode,
  byteOffset int32) (TextCaret, error)` wraps `wy_text_caret_at`. `TextCaret`
  mirrors `wy_text_caret`: layout-origin `X`/`Y`, line box `Height`, zero-based
  `LineIndex` and the clamped/snapped UTF-8 `ByteOffset`.
- `App.TextOffsetAt(text string, style TextStyle, maxWidth float32, wrap WrapMode,
  x, y float32) (int32, error)` wraps `wy_text_offset_at` and returns the
  nearest UTF-8 byte offset for pointer caret hit-testing (inverse of
  `TextCaretAt` for caret points).
- `WrapMode` mirrors the explicit `wrap` argument: `WrapNone` (0, no wrapping),
  `WrapWord` (1, word/ICU line breaking) and `WrapCharacter` (2, character
  breaking). It overrides the `TextStyle` wrap field for these APIs.
  `maxWidth == 0` is unconstrained; positive widths constrain wrapped lines.
  The zero `TextStyle` selects the native 16px default style.
- The UTF-8 byte length of `text` is passed explicitly. Non-finite or negative
  `maxWidth`, unknown wrap modes and non-finite `x`/`y` return structured
  `StatusInvalidArgument` errors before native code is called; invalid styles
  surface native `StatusInvalidArgument` errors, closed or nil Apps return
  `StatusInvalidHandle`, and off-owner-thread calls return
  `StatusWrongThread`. No theme or package-global state is involved.

### ABI introspection, content registry and error domains

- `QueryABIInfo()` remains the canonical `wy_abi_query` identity snapshot.
  `CheckABI(ABIRequest) (ABIReport, error)` wraps `wy_abi_check`: the request
  requires the library major version, a minor/revision no newer than the
  library's, and every bit in `RequiredFeatures` (256-bit `wy_caps` layout).
  On a mismatch it returns the populated `ABIReport` (library version, feature
  level and `MissingFeatures`) together with a structured `*Error` carrying
  `StatusABITooOld` or `StatusABIFeatureMissing`. `ABIRequest` and `ABIReport`
  mirror `wy_abi_request` (64 bytes) and `wy_abi_report` (72 bytes);
  `ABIFeatureLevel` mirrors `WY_ABI_FEATURE_LEVEL` and `ABIFeature*` constants
  mirror `WY_FEATURE_*`.
- `SupportsABI(ABIFeature) bool` wraps `wy_abi_supports` for feature indices
  0..255 (false for unsupported/unknown/out-of-range bits). `ABIBuildID()` and
  `ABILockHash()` wrap `wy_abi_build_id` and `wy_abi_lock_hash`, copying the
  borrowed `wy_str` bytes into Go strings; the same values remain available in
  `ABIInfo.BuildID` and `ABIInfo.LockHash`.
- `RegistryCount(kind RegistryKind, owner uint32) (uint32, error)`,
  `RegistryAt(kind, owner, index) (RegistryMetadata, error)` and
  `RegistryGet(kind, owner, id) (RegistryMetadata, error)` wrap
  `wy_registry_count`/`wy_registry_at`/`wy_registry_get` over the native static
  content registry. `RegistryKind` mirrors `WY_REGISTRY_*`,
  `MetaFlag*` mirrors `WY_META_FLAG_*`, and `RegistryMetadata` mirrors
  `wy_metadata` (112 bytes) with `Name`/`Description` copied out of static
  borrowed storage. `owner` is the component type ID for type-scoped tables or
  0 for global catalogs. This native content registry is distinct from the
  per-App kit/component registry (`App.Use`, `App.RegisterComponent`) and adds
  no package-global Go state; invalid kinds/owners/IDs/indices surface the
  native statuses (`StatusInvalidArgument`/`StatusNotFound`).
- `ErrorDomainName(domain int32) (string, error)` wraps
  `wy_error_domain_name`; `Domain*` constants mirror `WY_DOMAIN_*` (`abi`,
  `argument`, ..., `3d`), unknown domains return `"unknown"` with a nil error
  matching the native contract, and the returned borrowed string is copied.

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

### 2D property animation (issue #33)

- `App.NewAnimation(desc AnimationDesc) (*Animation, error)` wraps
  `wy_animation_create`. `AnimationDesc` carries `Target *Element`, `Keys
  []AnimationKey`, `DurationMS`, `DelayMS`, `IterationCount` (0 = infinite),
  `Direction` and `FillMode`; each `AnimationKey` carries `Prop Property`,
  `Easing`, normalized `Time` in `[0, 1]` and `Value`. The native core copies
  and sorts keys at creation. Go-side validation rejects empty/oversized key
  lists, zero durations, out-of-range/non-finite key times and unknown
  easing/direction/fill values with structured `StatusInvalidArgument` errors
  before native code is called; nil/stale/foreign-App targets return
  `StatusInvalidHandle`, wrong-thread calls return `StatusWrongThread`, and
  native property/value checks preserve `StatusNotFound` (property outside the
  target type contract), `StatusReadOnly` (non-animatable property) and
  `StatusInvalidArgument` (mismatched value kind).
- `Animation` exposes `Play()`, `Pause()`, `Stop()`, `Seek(timeMS uint32)`,
  `Info() (AnimationInfo, error)`, `Valid() bool`, `Handle() uint64` and
  idempotent `Close() error` over `wy_animation_play`, `wy_animation_pause`,
  `wy_animation_stop`, `wy_animation_seek`, `wy_animation_get_info` and
  `wy_animation_destroy`. Native types/constants are mirrored exactly:
  `EasingLinear`/`EaseIn`/`EaseOut`/`EaseInOut`/`Step`,
  `AnimationStateIdle`/`Playing`/`Paused`/`Completed`/`Stopped`,
  `AnimationDirectionNormal`/`Reverse`/`Alternate`/`AlternateReverse` and
  `AnimationFillNone`/`Forwards`/`Backwards`/`Both`; `AnimationInfo` mirrors
  `wy_animation_info` (`State`, `CurrentTimeMS`, `DurationMS`, `Iteration`,
  `Flags`). `cabi` mirrors `wy_animation_key` (168 bytes), `wy_animation_desc`
  (88 bytes) and `wy_animation_info` (40 bytes) with full size/offset checks in
  `layout_test.go` and `WY_ANIMATION_*_MIN_SIZE` parity.
- Animations are owner-thread confined and advanced only by native frame
  updates: `Window.Run` advances them automatically (headless runs use
  `wy_context_frame`), `App.Frame(dt)` wraps `wy_context_frame` for
  deterministic explicit stepping (finite non-negative `dt`; structured
  `StatusInvalidArgument`/`StatusInvalidHandle`/`StatusWrongThread` errors) and
  `Animation.Seek` applies an exact timeline position and pauses non-playing
  animations. `Play` from Idle/Stopped/Completed resets time and iteration;
  `Pause` is idempotent; `Stop` resets to the start value. Destroying the target
  component invalidates the native handle: `Play`/`Pause`/`Stop`/`Seek`/`Info`
  return `StatusInvalidHandle` and `Close` safely clears the wrapper.
- `Animation.Close` is idempotent and safe on nil receivers, repeated close,
  stale invalidated animations and after `App.Close`. Off-owner-thread `Close`
  returns `StatusWrongThread` and leaves the animation live; destroying an
  animation from a component callback returns `StatusReentrant` per the native
  reentrancy rule.
- Completion is delivered to target-component subscriptions as
  `WY_COMPONENT_EVENT_ANIMATION_COMPLETED` (lifecycle class) with the
  `wy_animation` handle payload; `Element.OnAnimationCompleted(func(animation
  uint64))` is the typed wrapper, and the raw event is also visible through
  `EventAnimationCompleted`. The public C headers define no
  `InitializeAnimation`/`PendingAnimation` hooks, so none are invented. All
  state stays in the native animation runtime; no theme or package-global
  animation state is added.

### Elements and events

All 25 original public base component types plus the built-in View3D (type 26),
Term (type 27) and MediaView (type 29) components are constructible and valid:

`NewContainer`, `NewComponent`, `NewRow`, `NewColumn`, `NewText`, `NewButton`,
`NewIconButton`, `NewInput`, `NewTextArea`, `NewCheckbox`, `NewRadio`,
`NewToggle`, `NewRange`, `NewProgressBar`, `NewSpinner`, `NewBadge`,
`NewDivider`, `NewSpacer`, `NewList`, `NewScrollArea`, `NewScrollBar`,
`NewTooltip`, `NewModal`, `NewNotification`, `NewFocusScope`, plus `NewView3D`/
`NewView3DE`/`NewView3DWithDesc`, `NewTerm` and `NewMediaView`/`NewMediaViewE` —
each returns a non-nil `*Element`; construction/property errors are available
through `Element.Err()`, and `NewTextE` / `NewButtonE` / `NewInputE` /
`NewTermE` return explicit errors.

Common methods: `Valid`, `Handle`, `SetStyle`, `SetTextStyle`, `SetStateStyle`,
`StateStyle`, `ClearStateStyle`, `SetMany`, `GetMany`, `ResetProperty`,
`SetEnabled`/`Enabled`, `SetVisible`/`Visible`, `Layout`,
`Bounds`, `Children`, `Parent`, `ComputedStyle`, `StyleState`, `State`, `A11y`,
`Slots`, `Wrap`, `ApplyStyle`, `Err`, `TypeID`, `Info`, `Destroy`, `Add`,
`Focus`/`Blur`, `SetDebugName`/`DebugName`, `SetA11y`, `SetTooltip`, plus
state-style aliases `SetHoverStyle`, `SetPressedStyle`, `SetFocusStyle`,
`SetDisabledStyle`, and data-provider methods `SetDataProvider`,
`SetDataProviderFuncs`, `SetDataItems`, `GetDataProvider`, `HasDataProvider`,
`NotifyData`, `NotifyDataChanged`, `NotifyDataRange` and `ClearDataProvider`.

### Batch properties, state styles and List data providers (issue #32)

- `Element.SetMany(props map[Property]Value) error` wraps
  `wy_component_set_many` with sorted `wy_prop` entries; strings and opaque
  payloads are copied into the call. The native core validates every entry
  before applying any of them; invalid, read-only, unknown or over-limit
  batches keep their structured statuses (`StatusInvalidArgument`,
  `StatusReadOnly`, `StatusNotFound`, `StatusLimit`).
- `Element.GetMany(props []Property) ([]Value, error)` wraps
  `wy_component_get_many` and returns values in the requested order (empty
  input returns an empty slice). Borrowed strings are copied before returning;
  when a batch contains more than one string property the wrapper re-reads
  each string with `wy_component_get` and copies it immediately because the
  native `get_many` getter shares one per-component borrowed string scratch.
- `Element.ResetProperty(prop Property) error` wraps `wy_component_reset` to
  restore one property's native default (`Property(0)` performs the native
  whole-component reset of style, state styles, text style and owner-type
  properties).
- `Element.StateStyle(state State) (Style, error)` wraps the raw
  `wy_component_get_state_style` getter, returning the installed style for
  `StateNormal`..`StateError` (`StatusNotFound` when unset,
  `StatusInvalidArgument` for invalid states). `StyleState()` remains the
  applied-state query (`WY_QUERY_STYLE_STATE`).
- `Element.SetDataProvider(DataProvider)` /
  `SetDataProviderFuncs(count, item, text)` install a lazy Go callback data
  provider on a List or ContextMenu over `wy_component_set_data_provider`.
  `DataProvider` carries `Count func() int` plus optional `Item
  func(index int) DataItem`, `Text func(index int) string` and List
  `RowBuilder func(index int, host *Element)` callbacks (at least one of
  `Item`/`Text`/`RowBuilder` is required). `RowBuilder` receives a public Box
  row host owned by the List and may create/update child components under it;
  the native pool clears children before recycling a host, and host geometry,
  selection and variable-height indexing stay native-owned. Callbacks run
  synchronously on the owner thread, borrowed strings are pinned and copied by
  the native component, and panics are contained as invalid-state statuses.
- `Element.GetDataProvider()`/`HasDataProvider()` wrap
  `wy_component_get_data_provider` and return `DataProviderInfo` (`Installed`,
  `Flags`, `User`, `Count`, `Item`, `Text`, `RowBuilder`); non-List/ContextMenu
  components return `StatusUnsupported`. `Element.NotifyDataChanged()` (alias
  `NotifyData`), `NotifyDataRange(start, count)` and `ClearDataProvider()`
  wrap `wy_component_notify_data` and provider detachment. The existing
  static `SetDataItems([]DataItem)` helper shares the same per-element
  provider registry and callback lifetime; state is released on replacement,
  `ClearDataProvider`, `Element.Destroy`, `Window.Close` and `App.Close`.
  `DataItem` flags `DataItemFlagDisabled`/`DataItemFlagSeparator`,
  `PropDataProvider`/`PropOverscan`/`PropRecycle`/`PropVariableHeight`/
  `PropRowStateStyles`, and `cabi` `wy_data_item`/`wy_data_provider` layouts
  (72/64 bytes, `row_builder` at offset 56) are mirrored and covered by ABI
  tests. No theme or package-global component state is added.
- All 225 numeric public `WY_PROP_*` constants are mirrored in `internal/cabi`
  and exported as typed `Property` values. This includes the text/IME and
  list/notification state constants `PropCompositionStart`/`CompositionEnd`
  (`0x0119`/`0x011A`), `PropMultiline` (`0x011B`), `PropAcceptTab` (`0x011C`),
  `PropMaterializedCount`/`FirstMaterialized`/`LastMaterialized`
  (`0x0215`..`0x0217`), `PropOrientation` (`0x0218`),
  `PropRemainingMS`/`QueueCount` (`0x0219`/`0x021A`), `PropCanUndo`/`CanRedo`
  (`0x030E`/`0x030F`), `PropEditable` (`0x0311`), and
  `PropCaretRect`/`IMEArea`/`CompositionText`/`CandidateCount`/`IMEActive`
  (`0x0701`..`0x0704`, `0x0706`). The 7 text query IDs (`0x0101`..`0x0107`)
  are mirrored in `internal/cabi` as `QueryTextCaretAt`, `QueryTextOffsetAt`,
  `QueryCaretRect`, `QuerySelectionRects`, `QueryLineCount`, `QueryLineMetrics`
  and `QueryTextMetrics`; raw `wy_query_item.data` records are mirrored as
  `ScrollMetrics` (80), `VisibleRange` (40), `TextInputState` (64) and
  `LineMetrics` (48). A11y roles 14..19 (`Group`, `Tooltip`, `Status`, `Alert`,
  `Menu`, `MenuItem`) are mirrored in both `internal/cabi` and `pkg/wenyi`.
  These are additive mirrors of existing public headers only; no core ABI or
  runtime behavior was added.

Events: `Subscribe(classMask, eventID, fn)`, `OnActivate`, `OnToggle`,
`OnValueChange`, `OnIndeterminateChange`, `OnLayoutChanged`, `OnSelect`,
`OnTextInput`, `OnHoverChange`, `OnPressedChange`, `OnFocusChange`,
`OnEnabledChange`, `OnScroll`, `OnItemSelected`, `OnItemActivated`,
`OnDismissed`, `OnOpened`, `OnClosed`, `OnShown`, `OnHidden`. `EventClassMask` and event class/event ID constants are
exported, including `EventIndeterminateChanged` (`0x011A`, value class,
boolean payload for Checkbox/ProgressBar indeterminate changes),
`EventLayoutChanged` (`0x011B`, lifecycle class, `Rect` payload with the new
committed layout rect, emitted only when the subscribed node's rect changes)
and the component event flag `EventFlagFocusVisible` (`1u << 3`). Raw
`EventFocusChanged` subscriptions decode `Event.Flags`; `Event.FocusVisible()`
reports whether the focus change targets a focus-visible element
(keyboard/Tab/programmatic/text-input focus rather than pointer focus on
non-text controls). `Event` carries pointer/touch fields (`PointerID`,
`PointerType` with `PointerType*` constants, `Pressure`, `IsTouch()`,
`IsPen()`), gesture fields (`Gesture`/`GestureKind` constants, `GestureScale`),
key fields (`Key`, `Repeat`, `Button`, `Modifiers`), IME fields
(`CompositionStart`/`CompositionEnd`, `CandidateCount`,
`SelectedCandidate`, `Candidates`), propagation phase (`Phase` with
`EventPhaseCapture`/`EventPhaseTarget`/`EventPhaseBubble`) and file-drop
fields (`Paths`, `DroppedText`). `Subscription.Close()` unsubscribes and
releases the Go closure; `Window.Close` / `App.Close` release remaining
subscriptions safely. `Window.OnFileDrop` is the root-level file-drop
convenience subscription; raw root subscriptions remain available through
`Window.Root().Subscribe`.

Convenience methods: see `element.go` for the full contract list (labels,
values, placeholders, checked/group/select, range bounds/step/increment,
progress/spinner/badge, list items/selection/offset, scroll area/scrollbar,
overlay open/title/message/show/hide, Popup placement/offsets/anchor,
focus-scope actions). `Element.SetRowStateStyles(bool)`/`RowStateStyles()`
wrap `PropRowStateStyles` (`0x0507`): default `false` applies List state-style
slots to the List host; `true` keeps the host base style and applies the slots
as per-row recipes, and toggling back restores host styles.

Component styling properties (mirrored constants `PropScrollbar*`,
`PropControlSize`, `PropIndicator*`, `PropMarkColor`, `PropTrack*`,
`PropThumb*`, `PropPlacement`/`PropOffsetX`/`PropOffsetY` and typed `Element`
getters/setters):

- `ScrollArea`/`ScrollBar`: `SetScrollbarTrackColor`/`ScrollbarTrackColor`,
  `SetScrollbarThumbColor`/`ScrollbarThumbColor` (also used by Term for
  `WY_PROP_TERM_SCROLLBAR_THUMB_COLOR`), `SetScrollbarThumbHoverColor`/
  `ScrollbarThumbHoverColor`, `SetScrollbarThumbPressedColor`/
  `ScrollbarThumbPressedColor` and `SetScrollbarRadius`/`ScrollbarRadius`
  (`PropScrollbarTrackColor` .. `PropScrollbarRadius` = `0x021B..0x021F`).
  Defaults are transparent track, neutral `#9E9E9E` thumb/hover/pressed colors
  and radius `-1` (automatic pill); radius below `-1` or non-finite is rejected.
- `Checkbox`/`Radio`/`Toggle`/`Range`: `SetControlSize`/`ControlSize`
  (`ControlSizeDefault`=0, `Small`=1, `Medium`=2, `Large`=3; values outside
  0..3 rejected), `SetIndicatorSize`/`IndicatorSize` (Checkbox/Radio),
  `SetTrackSize`/`TrackSize` and `SetThumbSize`/`ThumbSize` (Toggle/Range; zero
  keeps legacy geometry, negative/non-finite rejected), plus color helpers
  `SetIndicatorColor`/`IndicatorColor`, `SetIndicatorBorderColor`/
  `IndicatorBorderColor`, `SetIndicatorBackgroundColor`/
  `IndicatorBackgroundColor`, `SetMarkColor`/`MarkColor`, `SetTrackColor`/
  `TrackColor`, `SetTrackActiveColor`/`TrackActiveColor` and `SetThumbColor`/
  `ThumbColor` (`PropControlSize` .. `PropThumbSize` = `0x0220..0x022A`).
  All mutate through the native component property path and return structured
  errors; existing defaults/geometry remain unchanged when unset.
- Focus-visible state: `ComponentStateFocusVisible` (`1u << 11`) mirrors
  `WY_COMPONENT_STATE_FOCUS_VISIBLE`; `Element.FocusVisible()` reports it from
  the component state snapshot (keyboard/programmatic/text-input focus, not
  pointer focus on non-text controls).

### Popup overlay host (type 30)

`TypePopup` mirrors `WY_TYPE_POPUP = 30`; `NewPopup(parent, style)` /
`NewPopupE` create the generic anchor-positioned overlay host for arbitrary
child components. `PopupPlacement` mirrors `WY_POPUP_PLACEMENT_*`
(`PopupPlacementBottomStart`..`PopupPlacementCenter`) through
`SetPlacement`/`Placement` (`PropPlacement`), `SetOffsetX`/`OffsetX`
(`PropOffsetX`) and `SetOffsetY`/`OffsetY` (`PropOffsetY`); existing
`SetAnchor`, `SetCloseOnEscape`, `SetCloseOnBackdrop`, `SetModal`,
`SetTrapFocus`, `SetReturnFocus`, `SetOpen`/`Open`, `Show`, `Hide`, `Dismiss`,
`Close` and `OpenAt` work on Popup. Native layout flips/clamps the Popup
within its scene viewport, focus-trap cycles children on Tab, and closing
restores return focus. Lifecycle subscriptions `OnOpened`, `OnClosed`,
`OnShown`, `OnHidden` and `OnDismissed` report open/close/dismiss events.
Construction, placement, offset and property errors are structured.

### Plain base components (pkg/components)

`pkg/components` is a source-owned plain base layer over `pkg/wenyi` and the
thin `pkg/controller` mechanism helpers, with an additive public API and no
theme, package globals, `init` hooks, registries, timers or second runtime. It
imports only the standard library, `pkg/wenyi` and `pkg/controller`.

- **Explicit styling**: `Palette` (with `PlainPalette()` returning a fresh
  browser-like neutral value), `StateStyles` (`Hover`, `Pressed`, `Focus`,
  `Selected`, `Disabled`, `Error`), `Recipe{Base, Text, States}` and
  `PlainRecipe(p)`. A zero `StateStyles` field installs nothing; use
  `wenyi.NewStyle()` when an explicit native-default state style is wanted.
  `A11yOptions`, `BaseOptions` and `Apply(el, base)` apply explicit base/text
  style, non-zero state styles, debug name and accessibility metadata. An
  explicit `Recipe` is authoritative; `Palette` feeds only derived plain
  defaults, and `Style`/`TextStyle` override the resolved recipe.
- **Accessibility helpers**: `SetA11y`, `SetLabelledBy`, `SetDescribedBy` and
  `SetHasPopup` wrap the public T2.1 relation/flag APIs with validation and
  structured errors; no shadow state. Non-empty explicit name/description
  values are applied through public properties so empty options preserve the
  native text-name fallback, and `SetHasPopup` prevalidates self/foreign
  targets before mutating flags or relations.
- **Controlled adapters**: `Binding[T]` (`Read`, `Write`, optional `Validate`,
  `Value`, `Set`) and `BindNative(el, prop, encode, decode)` are thin
  controlled-value adapters with no cached value or refresh loop.
- **Layout, text and icon**: `NewStack` (`StackVertical`/`StackHorizontal`,
  `StackOptions` gap/padding/align/justify/clip mapped to native style fields),
  `NewBox`, `NewRow`, `NewColumn`, `NewSpacer`, `NewDivider`, `NewScrollArea`,
  `NewScrollBar`; `NewText` and `NewLabel` (native Text, optional selectable,
  Label role by default, label text as native accessible-name fallback);
  `NewIcon` builds a square plain container holding a
  tested texture `Image` (with `Fit`/`Size`) or a hidden-from-a11y glyph `Text`
  and handles `Decorative` visibility. `IconFromSystem` optionally decodes a
  stock system icon via `LoadSystemIcon` + `App.NewTexture` (app-owned texture).
- **Buttons**: `NewButton` and `NewIconButton` accept `ButtonOptions` with
  `ButtonVariant` (`ButtonDefault`/`Outline`/`Ghost`/`Danger`), `ButtonSize`
  (`Default`/`Small`/`Large`/`Icon`), `ButtonRecipe`/`PlainButtonRecipe`,
  explicit `Label`/`Glyph`/`Texture`, `Disabled`, and `BaseOptions`.
  `NewButton`/`NewIconButton` map to native Button/IconButton and apply fully
  materialized native state styles; `NewIconButton` uses `WY_PROP_ICON` for
  textures, which replace visible glyph rendering; the wrapper glyph child is
  removed through public tree APIs so no empty Label node is exposed in
  accessibility snapshots, while `Glyph` remains the accessible-name fallback
  when `Label` is empty. Both button constructors return
  `(*wenyi.Element, error)` with pre-mutation string/role validation,
  structured native errors, and cleanup of partial nodes on failure.
- **Form controls and feedback (T2.2b)**: `InputRecipe` (`PlainInputRecipe`,
  `PlainTextAreaRecipe`), `InputOptions`/`TextAreaOptions`, `NewInput` and
  `NewTextArea` map native Input/TextArea placeholder/value/read-only/secure/
  max-length and native multiline/accept-tab support (Input exposes
  `Multiline`; TextArea exposes `AcceptTab`; `editable` is not in the
  Input/TextArea type contract and is not exposed); explicit border/focus/error
  recipe colors and state styles are applied and validated option strings/
  controlled initial reads happen before node creation. `ChoiceRecipe`
  (`PlainChoiceRecipe`), `CheckboxOptions`, `ToggleOptions`, `RadioOptions`,
  `RadioItem`, `RadioGroupOptions`, `RadioGroup`, `NewCheckbox`, `NewToggle`,
  `NewRadio` and `NewRadioGroup` map native Checkbox/Toggle/Radio groups;
  native Radio mutual exclusion is used without Go exclusion state, and
  controlled bool/selected-index bindings read once and write on native
  committed events. `SliderRecipe` (`PlainSliderRecipe`), `SliderOptions` and
  `NewSlider` map native Range value/min/max/step/disabled with finite/range/
  step validation and controlled float writes; the current public Range
  contract has no vertical-orientation property, so
  `SliderOptions.Vertical=true` returns structured `StatusUnsupported` rather
  than emulating private state. `ProgressOptions`/`NewProgress` strictly
  requires a finite value in `[0,1]` and rejects out-of-range finite wrapper
  input with `StatusInvalidArgument` (stricter than the native progress value
  handler's clamping semantics; indeterminate/vertical flags map natively),
  `NewSpinner` (finite non-negative size, no Go timer/Tick) and `NewBadge`
  (UTF-8 text, Label role and text accessible-name fallback) apply explicit
  recipes/styles and expose native Progress/Label roles. `FieldOptions`,
  `Field{Root, Header, Label, ControlHost, Description, Error, Control}`,
  `NewField`, `AttachControl` (validates App/layout ownership before existing-
  control idempotence/replacement, public `Element.Add` reparenting + native
  required/invalid flags and `labelled_by`/`described_by` relations),
  `SetInvalid` (native invalid flags + explicit error text/style) and
  `FormOptions`/`Form`/`NewForm`/`AddField` provide plain layout composition
  with no validation rule engine or second runtime. `NewInput`, `NewTextArea`,
  `NewCheckbox`, `NewToggle` and `NewSlider` return `*ControlledElement`
  (embedding `*wenyi.Element` with nil-safe idempotent `Close`/`Destroy` that
  close helper event subscriptions and destroy the native element/subtree);
  `NewRadioGroup` returns `*RadioGroup`, which has equivalent `Close`/`Destroy`.
  Use `wrapper.Element` when an API such as `Field.AttachControl` requires
  `*wenyi.Element`; without Close/Destroy, App/scene teardown still releases
  tracked subscriptions.
  Controlled `Binding.Value`/`Set` recover Read/Validate/Write panics into
  structured `StatusInvalidState` errors: constructor initial-read panics are
  returned synchronously, and event-time errors/panics route to `OnError`.
- **Data view, toast and tooltip wrappers (T2.2c)**: `TableColumn`
  (`Title`/`Width`/`Align`/`Style`/`TextStyle`), `TableRow`
  (`Cells`/`Disabled`/`A11yName`), `TableOptions`
  (`Columns`/`Rows`/`RowHeight`/`Height`/`Recipe`/`HeaderStyle`/`RowStyle`/
  `RowStates`/`RowStateStyles`/`BaseOptions`), `Table{Root,Header,Body}`,
  `PlainTableRecipe` and `NewTable` compose a native Column root, a plain Row
  header of Text cells and a native List body. Body uses a Go
  `wenyi.DataProvider`/`RowBuilder` only as a lazy source/template for native
  List virtualization and recycling; no materialized Go row nodes are cached
  and no manual clipping is added. `SetRows` validates and copies cells
  atomically, reinstalls the table provider after a custom provider and calls
  native `Body.NotifyData`; `SetProvider` delegates arbitrary rich rows to a
  caller-owned `wenyi.DataProvider`; `OnRowActivated` is a thin helper over
  native `OnItemSelected` because the current List contract emits
  `WY_EVENT_ITEM_SELECTED` (not ContextMenu's `ItemActivated`); its returned
  subscription is caller-managed (`Subscription.Close` or App/scene close
  releases the Go closure; destroying the native target only deactivates the
  native callback). `RowStyle`
  maps to the native normal row-state recipe and `RowStates` to optional native
  row-state visuals; `RowStateStyles` enables `WY_PROP_ROW_STATE_STYLES`
  (automatically when row recipes are present). Header/cell
  Palette/Recipe/Style/TextStyle/alignment/width values are explicit;
  sorting/filtering/paging remain caller logic. Native roles are Column
  Group, header Text Label, List list and rows ListItem; the public role set
  has no table/grid role, so no fake table/grid role is set. `Table` covers
  the data-list use case through `Body` and `SetProvider`. `ToastOptions`
  (`Title`/`Message`/`DurationMS`/`QueueMax`/`Trigger`/`Recipe`/`BaseOptions`),
  `PlainToastRecipe`, `Toast` (embedding `*wenyi.Element`), `NewToast` and
  `Show`/`Hide`/`Dismiss` wrap native Notification (21) using native
  actions/trigger attach, timing, stacking and placement. `OnShown`,
  `OnDismissed` and `OnClosed` are convenience helpers returning
  caller-managed `*wenyi.Subscription` values; `OnClosed` subscribes to native
  Hidden because Notification does not emit Modal/Popup Closed, and full event
  access remains on `Toast.Element`. QueueMax is the native `PropQueueMax`
  configuration and QueueCount is native read-only state (1 while open, 0
  closed); no Go queue/timer/ticker is added. Notification remains the native
  text-only overlay (title/message composition); rich action buttons or hosted
  child content are not fabricated. Accessibility defaults to the native Alert
  role with Title-or-Message name fallback and explicit role/name/description
  overrides. `TooltipOptions` (`Text`/`DelayMS`/`Anchor`/
  `Recipe`/`BaseOptions`), `PlainTooltipRecipe`, `Tooltip` (embedding
  `*wenyi.Element`), `NewTooltip` and `Show`/`Hide`/`Dismiss` wrap native
  Tooltip (19); native core owns anchor hover delay/auto-hide and anchor
  placement. Tooltip type 19 has no placement property, so no Placement option
  is exposed; DelayMS=0 is manual-open only while a positive delay enables
  native timed hover. Defaults use the native Tooltip role with Text name
  fallback plus explicit role/name/description overrides. Toast Trigger and
  Tooltip Anchor targets must be live members of the parent's exact scene via
  `Element.SameScene` (same App/window scene/context identity, not numeric
  handle), rejecting same-App cross-window targets. Real-DLL tests (headless
  plus a hidden native two-window scene regression) cover table
  columns/rows/recipes/state styles/virtualized provider and
  activation/validation/cleanup/pixels, Toast trigger/two-open-toast
  stacking/timeout/dismiss events/queue props/validation/cleanup/pixels, and
  Tooltip anchor delay/hover auto-hide/placement/T1 overlay
  queries/validation/cleanup/pixels; no demos, ABI header/lock, dependencies,
  theme or Go timers/runtime were changed.

- **Overlay compound base components (T2.2d)**: `Popup` wraps native Popup
  (30) and `controller.Overlay`. `PopupOptions` covers `Anchor`, `Trigger`,
  `Placement`, `OffsetX`/`OffsetY`, `CollisionPadding`, `ArrowSize`,
  `MatchAnchorWidth`, `OverlayRTL`, `OverlayZ`, `CloseOnEscape`,
  `CloseOnBackdrop`, `CloseOnFocusLoss`, `ScrollLock`, `Modal`, `FocusTrap`,
  `ReturnFocus`, `ReturnFocusFallback`, explicit `Recipe` and `BaseOptions`.
  `NewPopup` validates values and same-scene related elements before node
  creation, applies the recipe and controller properties, and destroys partial
  nodes on failure; methods (`Show`/`Hide`/`Dismiss`/`DismissWithReason`,
  `OpenState`, `OverlayLayer`, `OverlayPlacement`, `LastDismissReason`,
  `OverlayInert`, anchor/trigger wrappers and all event subscriptions) return
  caller-managed subscriptions and keep no open/order/placement/dismiss cache.
  `DialogOptions` (`Title`, `Description`, optional `Trigger`/`Anchor`,
  modal/close/focus/scroll/focus-return options, Content `Recipe`/`BaseOptions`,
  `OverlayBaseOptions`, Header/Body/Footer/Title/Description `BaseOptions`)
  builds `Dialog{Root,Overlay,Popup,Content,Header,Body,Footer,Title,Description}`
  over native Popup anchored by default to parent with native Center placement.
  Its root defaults to public `A11yRoleDialog`, uses Title/Description as
  name/description fallbacks, sets native `labelled_by`/`described_by` when
  non-empty, hides empty Title/Description nodes, and leaves arbitrary content
  to callers under `Body` (Footer/Header hosts also available). `PopoverOptions`
  (Trigger/Anchor, placement/offsets/collision/arrow/match-width/RTL/z, close/
  modal/focus/scroll/return-focus options, Content `Recipe`/`BaseOptions`,
  `OverlayBaseOptions`) builds `Popover` embedding `*Popup` with `Root`/`Content`
  native views, native trigger toggle/placement and arbitrary Content children.
  `SheetOptions` adds `SheetSide` (`SheetTop`/`SheetRight`/`SheetBottom`/
  `SheetLeft` mapped to native TopStart/RightStart/BottomStart/LeftStart
  placement preferences), optional `Width`/`Height` overrides, optional
  `Anchor` (default parent), offsets, trigger and the same compound parts;
  `Sheet` embeds `*Dialog` plus `Side`, with `PlainSheetRecipe` explicit
  360x200/320x360 defaults. Native Popup has no edge-docked stretch layout, so
  Sheet Side selects native placement around its anchor and native clamping
  resolves the final rect; no custom placement math, slide transform, presence
  animation or timer exists. All overlay compounds validate before creation,
  destroy partial nodes on failure, retain no hidden subscriptions/timers/open
  state, and use native Popup roles/props/events.

- **Option base components (T2.2e)**: `Menu` wraps the native ContextMenu host
  (`Root`/`controller.Overlay`) with `MenuItem` (`Label`/`Value`/`Disabled`/
  `Separator`), `MenuOptions` (`Items`, optional native right-click `Trigger`
  and programmatic `Anchor` + offsets, `ScrollLock`, `CloseOnFocusLoss`,
  `OverlayZ`, `ReturnFocusFallback`, `ItemHeight`, `OnSelect`, `Recipe`/
  `BaseOptions`) and `PlainMenuRecipe`. Native ContextMenu owns Menu/MenuItem
  accessibility roles, keyboard navigation, disabled/separator skipping,
  Escape/outside dismissal, pointer/OpenAt placement/clamping and activation
  events; `Show`/`Open`/`OpenAt`/`Hide`/`Close`/`Dismiss`/`SetItems`/`OnSelect`
  are thin native wrappers and up to 1024 rows are accepted. Because the native
  ContextMenu contract has no left-click trigger property, configurable
  placement/close/modal/focus-trap flags, those Popup-only options are not
  fabricated in Go; `MenuOptions.OnSelect` uses a helper subscription released
  by `Destroy` and `Menu.OnSelect` returns caller-managed subscriptions.
  `SelectOptions`/`PlainSelectRecipe`/`PlainOptionListRecipe`/`Select`/
  `NewSelect` compose native Button trigger + Popup + List under a Container
  root, with initial `Value` or `SelectedIndex`, optional `Controlled
  Binding[string]`/`OnChange`/`OnError`, disabled option skipping, native
  selection metrics/label updates, Popup overlay options and explicit
  trigger/root/overlay/list styling. Duplicate effective option values are
  allowed: initial Value/Controlled lookup and SelectValue prefer the first
  enabled match and return StatusInvalidState only when matching options exist
  but all are disabled (missing initial values remain StatusInvalidArgument and
  missing SelectValue lookups remain StatusNotFound); default Modal/FocusTrap
  false and explicit Modal/FocusTrap true map to native OverlayLayer flags.
  `ComboboxOptions`/`PlainComboboxRecipe`/
  `PlainOptionListRecipe`/`Combobox`/`NewCombobox` compose native Input trigger
  + Popup + List/DataProvider, filter options on demand from live native
  `Input.Text()` (case-insensitive Label/Value substring; no Go text state),
  show/hide the Popup for matches/no matches, update native Input text and
  controlled value on selection, expose `Text`/`SelectedValue`/`SelectIndex`/
  `SelectValue`, and keep Input/Popup/List native roles (no fabricated
  combobox/listbox role). Duplicate effective values/Labels follow the same
  first-enabled-match rule across initial Value/Controlled display,
  SelectValue, SelectedValue and filtered SelectIndex, with all-disabled
  matches returning StatusInvalidState (unmatched initial Value stays free-form,
  missing SelectValue stays StatusNotFound), and Modal/FocusTrap map to native
  layer flags. `Destroy` releases helper subscriptions and subtrees
  deterministically; all constructors validate options, strings, bounds,
  controlled initial state and same-scene related targets before node creation
  and clean up partial nodes on failure. Native limits (no native combobox
  keyboard typeahead/active-descendant model, no free-text binding write,
  ContextMenu menu-role limitations) are documented in package docs and tests.
  No demos, ABI header/lock, dependencies, theme or Go timers were added.

### Thin mechanism controllers (pkg/controller)

`pkg/controller` is the T2.3a thin controller layer over live native wenyi
mechanisms. It imports only the standard library and `pkg/wenyi`; it never
imports `pkg/components`, `internal/cabi`, config, i18n, examples or downstream
kits. It keeps no package globals, `init` hooks, caches, registries, timers,
tickers, frame loops, keyboard/focus dispatch logic, theme or second runtime,
and adds no C ABI/header/lock or `pkg/wenyi` public API changes. Controllers
are non-owning views over live elements: every query reads native state, every
action delegates to the native mechanism, related targets are validated with
`Element.SameScene`, wrong-thread/stale/nil calls return structured
`*wenyi.Error` values, and every event method returns a caller-managed
`*wenyi.Subscription` (`Subscription.Close` is idempotent and releases the Go
callback; App/scene close also releases subscriptions). Constructors allocate
no hidden subscription or cleanup resource, so controllers need no
`Close`/`Destroy`.

- **Overlay** (`NewOverlay(el)` wraps a live overlay component: Popup, Modal,
  Tooltip, Notification or ContextMenu; non-overlay components preserve
  `StatusNotFound`): `Show`, `Hide`, `Dismiss` and
  `DismissWithReason(wenyi.OverlayDismissReason)` delegate native actions;
  `OpenState`, `OverlayLayer`, `OverlayPlacement`, `LastDismissReason` and
  `OverlayInert` read live native state. Same-scene target setters/getters:
  `SetAnchor`/`AnchorHandle`, `SetTrigger`/`TriggerHandle`,
  `AttachTrigger`/`DetachTrigger`, `SetReturnFocus`/`ReturnFocusHandle`,
  `SetReturnFocusFallback`/`ReturnFocusFallbackHandle`. Explicit native
  property setters/getters: `SetPlacement`/`PlacementPreference`,
  `SetOffset`/`SetOffsetX`/`SetOffsetY`/`OffsetX`/`OffsetY`,
  `SetCollisionPadding`/`CollisionPadding`, `SetArrowSize`/`ArrowSize`,
  `SetMatchAnchorWidth`/`MatchAnchorWidth`, `SetOverlayRTL`/`OverlayRTL`,
  `SetOverlayZ`/`OverlayZ`, `SetCloseOnEscape`/`CloseOnEscape`,
  `SetCloseOnBackdrop`/`CloseOnBackdrop`,
  `SetCloseOnFocusLoss`/`CloseOnFocusLoss`, `SetScrollLock`/`ScrollLock`,
  `SetModal`/`Modal`, `SetFocusTrap`/`FocusTrap`. Events:
  `OnDismissRequested` (callback returns true to veto via native
  `SubscribeResult`/`EventStop`), `OnDismissed`, `OnTriggerChanged`,
  `OnOpened`, `OnClosed`, `OnShown` and `OnHidden`. No Go open/order/placement
  or dismissal state machine is kept.
- **Trigger** (`NewTrigger(overlay, trigger)`): pairs a live overlay with a
  live, same-scene, non-self trigger without mutating attachment in the
  constructor. `Attach`, `Detach`, `Handle`, `Attached`, `State` (live
  `TriggerState` with overlay handle/open/layer flags, native trigger handle,
  attached/live state and trigger a11y flags/controls) and `OnTriggerChanged`
  delegate to native trigger actions/events. The native mechanism owns
  activation/toggle dismissal and accessibility wiring; there is no Go click
  registry or keyboard logic.
- **Focus** (`NewFocus(scope)` wraps a live FocusScope): `CompositeState`,
  `CompositeItem(index)` and `SetItemKey`; property getters/setters
  `Orientation`/`SetOrientation`, `Loop`/`SetLoop`,
  `SelectionMode`/`SetSelectionMode`, `FollowFocus`/`SetFollowFocus`,
  `FollowSelection`/`SetFollowSelection`, `RTL`/`SetRTL`,
  `TypeaheadEnabled`/`SetTypeahead`, `PageStride`/`SetPageStride`,
  `ActiveIndex`/`SetActiveIndex`; actions `SetActive`, `Home`, `End`,
  `PageUp`, `PageDown`, `Typeahead(text)`, `Select(index[, mode])`,
  `SelectAll` and `ClearSelection`; events `OnActiveChanged` and
  `OnSelectionChanged`. Native invalid/disabled/hidden/out-of-range validation
  and active/selection events remain authoritative with no cached selection or
  key dispatch.
- **Presence** (`NewPresence(el)` wraps a live component): `PresenceState` and
  `PresencePhase`; `Show`/`Hide` native actions; `SetEnterMS`/`EnterMS`,
  `SetExitMS`/`ExitMS`, `SetHideOnExit`/`HideOnExit` and atomic
  `Configure(enterMS, exitMS, hideOnExit)`; events `OnPhaseChanged`,
  `OnEnterCompleted` and `OnExitCompleted` wrap native presence. Timed
  transitions advance only through native frame scheduling (`App.Frame`/
  `Window.Run`/`Commit`), never Go timers/ticks; `hide-on-exit=false` preserves
  node visibility across the hidden phase as native configured.
- Controlled/uncontrolled adapters remain `pkg/components.Binding`/
  `BindNative` and `pkg/wenyi` AppStore bindings; no `state.go` or second
  controlled-value runtime is added.

### T1 overlay, composite, presence, slot and a11y mechanisms

All new error-returning `Element` wrappers preflight owner-thread confinement
and report `StatusWrongThread` before touching native state (matching the
existing `SetMany`/Media/View3D helpers); nil callbacks, stale handles and
invalid native arguments keep structured statuses. `SubscribeResult` accepts
callbacks returning `EventResult` (`EventContinue`/`EventStop`) to support the
core veto path.

- **Overlay layer/placement/trigger/dismissal**: `OverlayDismissReason`
  (`OverlayDismissReasonNone`..`OverlayDismissReasonTriggerDestroyed`),
  `OverlayDismissPolicy*`, `OverlayPlacementFlag*` and `OverlayLayerFlag*`
  mirror the T1 constants. `OverlayPlacement` / `OverlayLayer` decode
  `WY_QUERY_OVERLAY_PLACEMENT` / `WY_QUERY_OVERLAY_LAYER` via
  `Element.OverlayPlacement()` / `OverlayLayer()`; non-Popup placements and
  non-overlay layer queries return `StatusNotFound` because those queries are
  not in the component's type contract. Typed property helpers cover
  `SetCollisionPadding`/`CollisionPadding`, `SetArrowSize`/`ArrowSize`,
  `SetMatchAnchorWidth`/`MatchAnchorWidth`, `SetOverlayRTL`/`OverlayRTL`,
  `SetOverlayZ`/`OverlayZ`, `SetCloseOnFocusLoss`/`CloseOnFocusLoss`,
  `SetScrollLock`/`ScrollLock`, `SetReturnFocusFallback`/
  `ReturnFocusFallbackHandle`, `LastDismissReason` and `OverlayInert`.
  `SetTrigger`/`TriggerHandle`/`AttachTrigger`/`DetachTrigger` bind the trigger
  property/actions; `DismissWithReason` invokes `WY_ACTION_DISMISS_REASON`.
  `OnDismissRequested(func(OverlayDismissReason) bool)` returns true to veto the
  close (`WY_EVENT_STOP`) through `SubscribeResult`/`EventResult`
  (`EventContinue`/`EventStop`), while `OnDismissedWithReason` and
  `OnTriggerChanged` decode lifecycle payloads. No second layer stack or
  runtime is kept in Go.
- **FocusScope composite navigation/selection**: `CompositeOrientation`,
  `CompositeSelectionMode`, `CompositeItem*` flags, `CompositeState` and
  `CompositeItem` decode `WY_QUERY_COMPOSITE_STATE` / `WY_QUERY_COMPOSITE_ITEM`
  via `CompositeState()` / `CompositeItem(index)`. Typed property helpers cover
  orientation, loop, selection mode, follow-focus/follow-selection, RTL,
  typeahead, page stride, active index and `SetCompositeItemKey`/
  `CompositeItemKey`. Actions wrap `CompositeSetActive`,
  `Home`/`End`/`PageUp`/`PageDown`, `CompositeTypeahead(text)`,
  `CompositeSelect(index[, mode])`, `CompositeSelectAll` and
  `CompositeClearSelection`; `OnCompositeActiveChanged` and
  `OnCompositeSelectionChanged` decode the FOCUS/SELECTION event payloads.
- **Generic presence lifecycle**: `PresencePhase` (`Hidden`/`Entering`/
  `Visible`/`Exiting`) and `PresenceState` decode `WY_QUERY_PRESENCE` via
  `PresenceState()`. `PresencePhase`, `SetPresenceEnterMS`/`PresenceEnterMS`,
  `SetPresenceExitMS`/`PresenceExitMS`, `SetPresenceHideOnExit`/
  `PresenceHideOnExit`, `PresenceShow`/`PresenceHide` and
  `OnPresencePhaseChanged`/`OnPresenceEnterCompleted`/`OnPresenceExitCompleted`
  use the native time-based presence state; `App.Frame(dt)` advances it.
- **Dynamic slots**: `SlotAttach(slotID, child, name)`, `SlotDetach(slotID)`,
  `SlotClear()` and `OnSlotChanged(func(slotID uint32, index int32))` wrap the
  dynamic slot actions/event. `Slots()` reports nil `Child` for valid empty
  slots (handle 0) instead of failing; nonzero invalid or stale child handles
  still return an invalid-handle error.
- **A11y relations and validation**: `A11yRelations` decodes
  `WY_QUERY_A11Y_RELATIONS` via `A11yRelations()`. `SetA11yLabelledBy`,
  `SetA11yDescribedBy`, `SetA11yControls`, `SetA11yOwns`,
  `SetA11yActiveDescendant`, `SetInvalid`/`Invalid`,
  `SetRequired`/`Required`, `SetA11yFlags`/`A11yFlags` and
  `OnInvalidChanged` wrap the public relation/validation surface;
  `A11yInfo.HasFlag` plus `A11yFlag*` (through `A11yFlagInvalid`) expose flags.
- **Diagnostics and raw IDs**: `DiagCoreOverlay` (18) and `DiagCoreMotion` (19)
  select the new `App.SnapshotJSON`/`Window.SnapshotJSON` categories.
  `Query*` public constants mirror the synced text/IME query IDs and
  `QueryOverlayLayer`/`QueryOverlayPlacement`/`QueryCompositeState`/
  `QueryCompositeItem`/`QueryPresence`/`QueryA11yRelations` for diagnostics
  consumers; all new `Prop*`, `Action*` and `Event*` constants match the
  public header names without introducing a theme or a Go runtime.

### Text selection and ContextMenu (type 28)

- Selectable Text: `Element.SetSelectable(true)` opts a Text element into the
  native read-only selection/copy mode (focusable, drag selection, Ctrl+A/C
  and the framework default Cut/Copy/Paste/Select All context menu). Plain
  Text remains non-selectable by default. Helpers: `SetSelectable`,
  `Selectable`, `Copy`, `SelectionStart`, `SelectionEnd`,
  `SetSelectionRange(start, end)` (UTF-8 byte offsets) and `Focusable`.
- ContextMenu: `NewContextMenu(parent, style)` / `NewContextMenuE` create
  `WY_TYPE_CONTEXT_MENU` (type 28). `OpenAt(x, y)` opens at a scene point;
  `Close` and `Dismiss` close without/with dismissal; `AttachTo(target)` or
  `target.SetContextMenu(menu)` attaches it through `WY_PROP_CONTEXT_MENU`;
  `target.ContextMenuHandle()` / `target.ContextMenu()` read it back.
  `OnItemActivated` reports the activated item index in `Event.Int64`;
  `OnDismissed` reports dismissal. `AppendItem`, `ClearItems`,
  `SetItemHeight`, `RemoveItem`, `SetItemCount` and `SetItemText` cover simple
  rows; `SetDataItems([]DataItem)` installs a Go data provider supporting
  `DataItemFlagDisabled`, `DataItemFlagSeparator`, per-item height and
  accessibility name; List `SetDataProvider` also supports `RowBuilder`.
  `NotifyData`/`ClearDataProvider` update or detach the provider.
  `ItemText`, `ItemRect` and `ItemHandle` wrap `WY_QUERY_ITEM_TEXT/RECT/AT`;
  `ItemCount`/`SelectedIndex`/`Open` read component properties. Tree snapshots
  report kind `"context_menu"`. All menu state is explicit per-element; no
  theme or package-global state is added.

### Term (type 27)

`NewTerm(parent, style)` creates the built-in terminal component
(`WY_TYPE_TERM = 27`, `TypeID() == 27`) over the public generic component
runtime; the native library owns the libvterm parser, screen buffer,
scrollback, selection, search, input encoding and accessibility metadata. The
Go layer only forwards typed calls and copies borrowed callback-scoped text and
record bytes into Go values.

- Actions and helpers: `Write` (terminal output/ANSI bytes),
  `SendText`/`Paste`/`SendKey` (encoded input), `Resize`/`Fit`/`SetCellSize`,
  `ScrollLines`/`ScrollToOffset`/`ScrollToBottom`, `SetSelection`/
  `ClearSelection`/`CopySelection`/`PasteClipboard`/`SetSelectionMode`,
  `Search`/`SearchNext`/`SearchPrevious`/`ClearSearch`/`ScrollToMatch`,
  `ActivateLink`, `SetPaletteColor`/`ResetPalette`, `ClearScrollback`,
  `Reset`, `RefreshA11y` and `TakeOutput`.
- Properties: typed getters/setters for `Cols`, `Rows`, `Font`/`SetFont`,
  `FontSize`/`SetFontSize`, `CellWidth`/`CellHeight` (`SetCellWidth`/
  `SetCellHeight`), `ScrollbackLimit`, `ScrollOffset`, `ScrollbackRows`,
  `BufferRows`, `AlternateScreen`, cursor properties, `Title` (read-only from
  OSC title escape; `SetTitle` returns `StatusReadOnly`), `BellCount`,
  terminals modes (mouse/focus/bracketed paste/application cursor/keypad/
  auto-wrap/reverse video/origin mode), `AutoFit`/`SetAutoFit`,
  `Reflow`/`SetReflow`, explicit local colors (`SetBackground`/`Background`,
  foreground, cursor, cursor text, selection, search, link, link hover,
  link hover background, scrollbar thumb), `CompositionText`, `SearchError`,
  `ActiveSearchMatch`, `SearchMatchCount`, `HoveredLink`,
  `OSC52Clipboard`/`SetOSC52Clipboard`, `ShowScrollbar`/`SetShowScrollbar`,
  `SelectionMode`/`SetSelectionMode` and `IMEActive`, plus the exported
  `PropTerm*` property constants.
- Queries: `CellAt` (`TermCell`), `RowAt`/`RowText` (`TermRow`), `TermMetrics`
  (`TermMetrics`), `Selection` (`TermSelection`), `SelectedText`,
  `SearchMatches` (`[]TermSearchMatch`), `Links` (`[]TermLink`), `LinkAt`,
  `AccessibilityLines`, `AccessibilityCells` and `PaletteColor`. All returned
  records/strings are copied before returning; borrowed callback-scoped
  `item.text`/`item.data` pointers are never retained.
- Events: `OnTermOutput`, `OnTermTitleChanged`, `OnTermBell`,
  `OnTermClipboard`, `OnTermResize`, `OnTermLinkActivated` and
  `OnTermSearchChanged` subscribe through the existing
  `EventClassMask(EventClassTerm)` mechanism; `EventTermOutput` through
  `EventTermSearchChanged`, `EventClassTerm`, `ActionTerm*`,
  `ActionClearSelection` and the `TermCell*`/`TermRow*`/`TermMetrics*`/
  `TermSelection*`/`TermLink*` flag constants are exported.
- Tree snapshots report kind `"term"` for type 27. Terminal colors/palette and
  all other state are explicit per-element values; no theme or package-global
  state is added.

### View3D (type 26) and 3D resource tier

- `TypeView3D` mirrors `WY_TYPE_VIEW3D = 26`; `NewView3D(parent, style)` /
  `NewView3DE(parent, style)` create the component and `NewView3DWithDesc`
  applies a `View3DDesc` (rolling back the component on any property error).
  `View3DDesc`, `Camera`, `Vertex`, `MeshDesc`, `MaterialDesc`, `InstanceDesc`,
  `View3DPick`, `Projection` (`ProjectionPerspective`/`Orthographic`),
  `MaterialModel` (`MaterialUnlit`/`Lambert`), `DefaultCamera`,
  `DefaultMaterialDesc`, `DefaultInstanceDesc`, `DefaultView3DDesc`,
  `View3DVersion()`, `View3DCapabilities()`, `View3DCapability*` (tier bits),
  `View3DCap*` (component query bits), `View3DValueTypeCamera`/
  `View3DValueTypeTransform` and `View3DPickHit` mirror the public headers and
  `wy3d_*` constants. Go's `DefaultView3DDesc` explicitly builds the current
  396-byte layout semantics (style default, camera, transparent clear, MSAA 4,
  depth on, render scale 1); the exported legacy-safe
  `wy3d_view3d_desc_init` symbol initializes only the historical 376-byte
  layout without reading `struct_size` or writing past byte 376, while the
  public header's size-aware macro covers 344/360/376/396 C callers.
- All 18 `wy3d_*` public symbols are bound through purego
  (`wy3d_version`, `wy3d_capabilities`, descriptor initializers, mesh/material/
  instance create/destroy/validate and instance set/get transform).
  `App.NewMesh(MeshDesc)`, `App.NewMaterial(MaterialDesc)` and
  `App.NewInstance(InstanceDesc)` return owning `*Mesh`, `*Material` and
  `*Instance` wrappers with `Valid`, `Handle`, `Validate`, `Destroy`;
  `Instance` also exposes `SetTransform([16]float32)` and
  `Transform() ([16]float32, error)`. Descriptor/limit/finite/index/material/
  texture/stale-handle validation is performed by the native core and preserved
  as structured errors. `Destroy` is idempotent/nil-safe/post-`App.Close` safe;
  off-owner-thread or stale calls return structured `StatusWrongThread`/
  `StatusInvalidHandle` and do not invalidate live resources.
- `Element` View3D helpers: `SetCamera`/`Camera`, `SetProjection`/`Projection`,
  `SetClearColor`/`ClearColor`, `SetMSAA`/`MSAA`, `SetDepth`/`Depth`,
  `SetPicking`/`Picking`, `SetRenderScale`/`RenderScale`, `SetContinuous`/
  `Continuous`, `InstanceCount`, `LastInstance`, `AddInstance`/`AddInstanceHandle`,
  `RemoveInstance`/`RemoveInstanceHandle`, `ClearInstances`, `SetInstance`/
  `SetInstanceHandle`, `SetInstanceTransform` and `Repaint`.
- Queries/events: `PickAt(x, y) (View3DPick, error)` wraps
  `WY_QUERY_RAY_PICK` (read-only, no event); `PickInstanceAt(x, y)` wraps
  `WY_ACTION_PICK_AT` (returns the hit handle or 0 and emits picked);
  `QueryCamera`, `ViewBounds` (`WY_QUERY_VIEW_BOUNDS`) and `View3DCaps`
  (`WY_QUERY_3D_CAPS`); `OnView3DCameraChanged`, `OnView3DTransformChanged`
  (instance handle) and `OnView3DPicked` (handle, zero-based instance slot,
  `-1` on a miss) subscribe on `EventClass3D`. `Event.PayloadHandle` and
  `Event.Index` carry the decoded picked handle/slot; the raw event/action/
  property IDs and aliases (`Event*`, `Action*`, `Prop*`) are exported. Tree
  snapshots report kind `"view3d"`. No theme or package-global state is added.

### MediaView (type 29)

- `TypeMediaView` mirrors `WY_TYPE_MEDIA_VIEW = 29`; `NewMediaView` /
  `NewMediaViewE` create the component. `MediaState` mirrors
  `WY_MEDIA_STATE_*` (`Idle`, `Loading`, `Playing`, `Paused`, `Stopped`,
  `Ended`, `Error`), `MediaBackendInfo` decodes
  `wy_component_media_backend`, and public property/action/event/query IDs
  (`PropMedia*`, `ActionMedia*`, `EventMedia*`, `QueryMedia*`,
  `EventClassMedia`) are exported.
- Typed property helpers (error-returning, preserving structured native
  validation/read-only errors): `MediaSource`/`SetMediaSource`,
  `MediaState`, `MediaPositionMS`, `MediaDurationMS`, `MediaVolume`/
  `SetMediaVolume`, `MediaMuted`/`SetMediaMuted`, `MediaLoop`/`SetMediaLoop`,
  `MediaAutoplay`/`SetMediaAutoplay`, `MediaPlaybackRate`/
  `SetMediaPlaybackRate`, `MediaControlsVisible`/`SetMediaControlsVisible`,
  `MediaHasAudio`, `MediaHasVideo`, `MediaVideoWidth`, `MediaVideoHeight`,
  `MediaTitle`, `MediaError`, `MediaBuffering`, `MediaAudioOnly`/
  `SetMediaAudioOnly`, `MediaBackendAvailable`, `MediaBackendName`, explicit
  local color/geometry helpers `MediaBackgroundColor`/`SetMediaBackgroundColor`,
  `MediaControlColor`/`SetMediaControlColor`, `MediaTrackColor`/
  `SetMediaTrackColor`, `MediaAccentColor`/`SetMediaAccentColor`,
  `MediaControlHeight`/`SetMediaControlHeight`.
- Actions: `MediaPlay`, `MediaPause`, `MediaStop`, `MediaToggle`,
  `MediaSeek`, `MediaSeekRelative`, `MediaSetVolume`, `MediaMute`,
  `MediaToggleMute` and `MediaReload`. Queries: `MediaQueryState`,
  `MediaQueryPosition`, `MediaQueryDuration` and `MediaBackend`.
- Events: `OnMediaStateChanged`, `OnMediaMetadataChanged`,
  `OnMediaPositionChanged`, `OnMediaEnded`, `OnMediaError`,
  `OnMediaBuffering` and `OnMediaBackendUnavailable` subscribe on
  `EventClassMedia` with copied titles/error/backend text and decoded payload
  status. Tree snapshots report kind `"media_view"` (media title as text).
- No codec, demuxer, audio backend or media-core export is bound or shipped by
  go-wenyi: libwenyi loads the optional external `wy_media_core_get_api` plugin
  itself (`WENYI_MEDIA_CORE` or default discovery). Missing/mismatched cores
  keep the component in explicit `MediaStateError` with structured
  `StatusUnsupported` action errors and backend-unavailable events. Tests use
  wenyi's test-only deterministic fixture core compiled into a temporary DLL
  (no product dependency); see Tests below.

### Component tree queries and typed snapshots

The public component query ABI (`wy_component_query`, `WY_QUERY_*`) is exposed
through owner-thread wrappers with structured errors (stale/destroyed elements
return `StatusInvalidHandle`; native query failures keep their status and
context message):

- `(*Element).Wrap(handle)` and `(*Window).Wrap(handle)` build safe non-owning
  `Element` wrappers from a live child/parent handle or a `TreeSnapshot` node
  ID. Wrappers validate the handle through `wy_component_get_info` and
  populate `TypeID`, current computed style and text style.
- `(*Element).SameScene(other *Element) bool` compares exact live scene
  identity (owning App, Window scene reference and native scene context) rather
  than numeric handles, which are not ownership proof across windows/Apps. It
  returns false for nil, uninitialized, stale, destroyed, closed-window or
  different-window elements and is used by component wrappers validating
  related targets such as Toast triggers and Tooltip anchors.
- `(*Element).Children() ([]*Element, error)` wraps `WY_QUERY_CHILDREN` in
  native child order; `(*Element).Parent() (*Element, bool, error)` wraps
  `WY_QUERY_PARENT` (`nil, false, nil` for the scene root).
- `(*Element).Bounds() (Rect, error)` wraps `WY_QUERY_BOUNDS`;
  `(*Element).ComputedStyle() (StyleSnapshot, error)` wraps
  `WY_QUERY_COMPUTED_STYLE` with exported `StyleSnapshot` fields (display,
  position, box sizing, typed `StyleLength` values with `LengthKind`
  `LengthAuto`/`LengthPx`/`LengthPercent`, margin/padding/border/radius,
  background/border colors including per-side `BorderColors`, flex/align/
  overflow, opacity, transform, cursor, blend, blur and shadow);
  `(*Element).State() (uint32, error)` wraps `WY_QUERY_STATE`
  (`ComponentState*` bits); `(*Element).A11y() (A11yInfo, error)` wraps
  `WY_QUERY_A11Y` (`Role`, `Flags` with `A11yFlag*` bits, `Name`,
  `Description`, `ValueMin`/`ValueMax`/`ValueNow`, `InputScope`);
  `(*Element).Slots() ([]Slot, error)` wraps `WY_QUERY_SLOTS` with wrapped
  `Child` elements (nil for valid empty slots with native child handle 0) and
  copied slot names.
- `(*Element).StyleState() (State, error)` wraps `WY_QUERY_STYLE_STATE` and
  returns the applied component style state (`StateNormal`, `StateHover`,
  `StatePressed`, `StateDisabled`, `StateFocus`, `StateSelected`,
  `StateError`, or 0 for nodes without component state data). The query id is
  part of the generated common query contract (wenyi #25 / PR #26).
- `(*Window).TreeSnapshot() (*TreeSnapshot, error)` walks the live tree with
  the public `WY_QUERY_INFO`/`CHILDREN`/`PARENT`/`BOUNDS`/`COMPUTED_STYLE`/
  `STATE` queries and returns typed, copied `TreeNode` values (`ID`, `Parent`,
  `StableID`, `TypeID`, `NodeKind`, `Kind`, `DebugName`, `Text`, `Layout`,
  `Style`, `Flags`, `State`, `Children`). It is read-only (no commit, layout
  or paint) and does not parse `Window.DumpTree()` JSON; commit first when
  layout must reflect recent changes. `Kind` is the lowercase snake_case
  component type (`button`, `text`, `row`, `column`, `container`, `input`,
  `term`, ...) or the native node kind (`box`, `text`, `canvas`, `image`,
  `view3d`) for nodes without a known component type. `Text` is the first non-empty
  primary text property supported by the component (`WY_PROP_TEXT`,
  `WY_PROP_LABEL`, `WY_PROP_TITLE`/`WY_PROP_MESSAGE` for overlays, or the
  accessibility name for `IconButton`). `Style` is the decoded computed style
  (`StyleSnapshot`) and `State` is the `WY_QUERY_STATE` bitmask.
- `TreeSnapshot.FindByID(id)` returns a node by handle;
  `FindByDebugName(name)` returns the first pre-order node with an exact
  non-empty debug name; `FindByPath(indices ...int)` resolves a child-index
  path from the root (no indices returns the root, negative/out-of-range
  returns nil). `PrettyJSON() (string, error)` returns two-space indented JSON
  with a trailing newline for human debugging; the snapshot also marshals
  directly with `encoding/json`.

`Window.DumpTree()` remains the compact raw core tree/geometry dump; the typed
snapshot is built from the component query surface and is intended for live
tree inspection and deterministic UI tests.

### Diagnostics (`wenyi_diagnostics.h`)

All public diagnostics-tier wrappers call only public C ABI symbols through
purego (`CGO_ENABLED=0` desktop). Context/App/Window/Runtime methods are
owner-thread confined and return structured `*wenyi.Error` values:
`StatusInvalidHandle` after `Window.Close`/`App.Close`, `StatusWrongThread`
off the owner goroutine, and native status/context errors otherwise. Package
level helpers load the library on demand and return structured errors too.
Borrowed output buffers are copied and released before returning; string and
value arguments are kept alive across each call.

- Dumps: `App` and `Window` expose `DumpDisplayListJSON()`, `DumpA11yJSON()`,
  `DumpEventsJSON()` and `ClearEvents()`; `Window` uses the dedicated
  `wy_window_dump_*` calls for native windows and the context calls for
  headless scenes; `App.DumpFontProviderJSON()` wraps
  `wy_context_dump_font_provider`.
- Debug overlays: `DebugLayout`, `DebugPaint`, `DebugTiles`, `DebugEvents`,
  `DebugOverdraw`; `App`/`Window.SetDebugFlags(flags uint32)` and
  `DebugFlags() (uint32, error)` wrap the context debug flag calls.
- Snapshots: `App`/`Window.SnapshotJSON(category DiagCoreCategory, flags uint32)`
  wraps `wy_context_snapshot_json` with `DiagCoreScene` .. `DiagCoreAutomation`
  and optional `DiagSnapshotStrictRedaction`;
  `Runtime.SnapshotJSON(category DiagRuntimeCategory, flags uint32)` wraps
  `wy_app_snapshot_json_ex` with `DiagRuntimeStores` .. `DiagRuntimeTasks`.
  Snapshot queries are read-only (no commit, layout, paint, selector evaluation
  or store/route mutation). `HitTestJSON(x, y)` wraps
  `wy_context_hit_test_json`; non-finite coordinates return
  `StatusInvalidArgument` without touching native state.
- Semantic automation: `AutomationQuery{AutomationID, Role, Name, Limit}` with
  `App`/`Window.AutomationQueryJSON` and `AutomationInvokeJSON(automationID,
  action Action, value *Value)`. `Action` constants mirror `WY_ACTION_*`;
  a nil value passes no argument, a non-nil `Value` is encoded with the same
  value marshaling as the runtime tier. Missing automation IDs/invalid actions
  return structured native errors; the default result/error buffers are
  released.
- Debug control: `App`/`Window.DebugCommandJSON(command)` and
  `Runtime.DebugCommandJSON(command)` wrap `wy_context_debug_command_json` and
  `wy_app_debug_command_json`, returning the single `wenyi.debug.response`
  document (including `ok:false` protocol error responses, which are still
  returned as JSON with a nil error).
- Replay: `App`/`Window.ReplayJSONL(jsonl)` wraps `wy_context_replay_jsonl` and
  returns the `wenyi.replay.result` document; `ReplayEvents(path)` wraps
  `wy_context_replay_events` for legacy JSONL event files. Clear or dump the
  event trace with `DumpEventsJSON`/`ClearEvents`.
- Waits: `App`/`Window.WaitFor(condition DiagWaitCondition, timeout
  time.Duration)` wraps `wy_context_wait_for`; `Runtime.WaitFor(...)` and
  `Runtime.WaitForPredicate(DiagWaitPredicate, func() bool, timeout)` wrap
  `wy_app_wait_for` (one process-wide predicate thunk with panic containment).
  Timeout 0 checks once, positive sub-millisecond timeouts round up to 1 ms,
  negative timeouts return `StatusInvalidArgument`, and native timeouts return
  `StatusTimeout`.
- Redaction: `App`/`Window.SetRedactionMode` and `RedactionMode` wrap the live
  redaction mode calls (`DiagRedactionDefault`, `DiagRedactionStrict`);
  `Runtime.SetValueSensitivity(target, id, key, secret)` wraps
  `wy_diagnostics_set_value_sensitivity` with `DiagSensitive*` targets.
- Diff, stack and bundles: `DiagnosticsDiffJSON(before, after, ignorePaths)`
  (`wy_diagnostics_diff_json`, up to 64 ignore paths),
  `DiagnosticsBMPDiffJSON(beforePath, afterPath, tolerance)` (`0..255`),
  `DiagnosticsStackJSON(maxFrames)` (module-relative, no raw pointers),
  `App.ErrorContextJSON()` (`wy_diagnostics_error_context_json`) and
  `App.WriteDiagnosticsBundle(directory, flags)` with `DiagBundle*` flags
  (redacted by default; `DiagBundleStrictRedaction` for strict mode).
- Identity and crash tooling: `DiagnosticsSchemaVersion()`,
  `DiagSchemaVersion`, `DiagnosticsInfoJSON()`,
  `DiagnosticsCrashContextJSON(CrashInfo)` and
  `DiagnosticsInstallCrashHandler`/`DiagnosticsUninstallCrashHandler` (Windows
  opt-in process-wide handler writing `crash.json`; non-Windows returns
  `StatusUnsupported`, empty directory or reserved flags return
  `StatusInvalidArgument`).

Context error lookup ignores a stale native error record whose status does not
match the status returned by the current call, so a successful call after a
failure cannot relabel a later error with the old status.

### In-memory capture, image diff and extended tree dumps

- `App.CaptureImage() (*CapturedImage, error)` and
  `Window.CaptureImage() (*CapturedImage, error)` wrap `wy_context_capture`
  and `wy_window_capture` (headless windows use the context call). The capture
  calls are owner-thread confined and return structured
  `StatusInvalidHandle`/`StatusWrongThread` errors. `CapturedImage` owns the
  library-created `wy_image*` and releases it with idempotent `Close()`
  (`wy_image_release`); it is named `CapturedImage` to avoid changing the
  existing `Image` scene-node type. `Valid()`, `Width()`, `Height()`,
  `Stride()`, `Data() (pixels []byte, width, height, stride int)` (copied
  row-major RGBA8 pixels; no borrowed pointer escapes) and `SaveBMP(path)`
  (`wy_image_save_bmp`; empty/NUL paths return `StatusInvalidArgument`) cover
  image access. Closed/nil images return nil/zero metadata and
  `StatusInvalidHandle` from `SaveBMP`; an image remains safe to inspect, save
  and release after its originating App closes.
- `DiffImages(before, after *CapturedImage, tolerance uint8) (string, error)`
  wraps `wy_image_diff_json` and returns the schema-1 `wenyi.image.diff` JSON
  document (schema, availability, dimensions, tolerance, equal/max/mean error,
  diff/large-error pixel counts and bounded differences). Size mismatches
  succeed with `available:false` and `unavailable_reason:"size-mismatch"`;
  nil/closed/foreign images return `StatusInvalidArgument`.
- `App.DumpTreeEx(opts TreeDumpOptions)` and
  `Window.DumpTreeEx(opts TreeDumpOptions)` wrap `wy_context_dump_tree_ex` and
  `wy_window_dump_tree_ex`. The zero options match `DumpTree`.
  `TreeDumpOptions` mirrors `wy_tree_dump_desc`: `Flags` (`TreeDumpPretty`,
  `TreeDumpSummary`), `Node` subtree root handle (0 = scene root), `DebugName`
  exact filter, `DebugNamePrefix`, `KindMask` (bits `1 << NodeKindBox`,
  `NodeKindText`, `NodeKindCanvas`, `NodeKindImage`, `NodeKindView3D`; 0 = all
  kinds) and `Indent` (0 selects 2 spaces, valid 1..16). Matched filter nodes
  are emitted with their descendants; summary mode keeps concise records with
  path, kind, debug name, layout, key style fields, text and children.
  Invalid flags/kind mask/indent/NUL filter strings return
  `StatusInvalidArgument` before a native call, unknown subtree handles return
  `StatusInvalidHandle`, and queries are read-only and owner-thread confined.

### Deterministic input injection

`Window` exposes the public deterministic injection helpers over
`wenyi_diagnostics.h`. Every method is owner-thread confined and returns a
structured `*wenyi.Error`: closed windows return `StatusInvalidHandle`,
off-owner-thread calls return `StatusWrongThread` before touching native state,
and native validation failures return their status and context message.

- `InjectText(text string) error` wraps `wy_context_inject_text` and injects a
  UTF-8 `WY_EVENT_TEXT_INPUT`.
- `InjectTextEditing(text string, selectionStart, selectionEnd,
  compositionStart, compositionEnd int32) error` wraps
  `wy_context_inject_text_editing` for IME composition/edit updates; offsets
  are UTF-8 byte offsets into `text` clamped by the native core.
- `InjectTextCandidates(candidates []string, selected int32) error` wraps
  `wy_context_inject_text_candidates`; `selected` is the zero-based selected
  index (`-1` for none), an empty/nil list clears candidates, candidates are
  copied as UTF-8 C strings, and NUL bytes are rejected with
  `StatusInvalidArgument`.
- `InjectWheel(x, y, dx, dy float32, modifiers uint32) error` wraps
  `wy_context_inject_wheel`; `dx`/`dy` use logical-pixel browser-compatible
  deltas (positive right/down) and route to the deepest scrollable, List or
  TextArea under `(x, y)`.
- `InjectFileDrop(paths []string, text string, x, y float32) error` wraps
  `wy_context_inject_file_drop`; a drop carries either file paths or text, not
  both (empty/both and NUL paths return `StatusInvalidArgument`), and delivers
  capture/target/bubble events to the hit-tested node and ancestors.
- `InjectPointer(eventType int32, x, y float32, button uint32) error` and
  `InjectKey(eventType, key int32, modifiers uint32) error` wrap
  `wy_context_inject_pointer`/`wy_context_inject_key`. Pointer event constants
  are `PointerDown`, `PointerUp`, `PointerMove`, `PointerEnter`,
  `PointerLeave`, `PointerCancel`; key constants include `KeyDown`, `KeyUp`,
  `KeyTab`, `KeyEnter`. `button` is forwarded unchanged to `Event.Button`
  (1 primary; non-primary values such as 2 or 3 are forwarded as given).
- `InjectPointerEvent(PointerInjection{EventType, X, Y, Button, PointerType,
  PointerID, Pressure}) error` is the structured pointer variant over
  `wy_context_inject_pointer_ex` (wenyi #25 / PR #26). It supports
  `PointerTypeUnknown`/`PointerTypeMouse`/`PointerTypeTouch`/`PointerTypePen`,
  non-negative multi-pointer `PointerID` values and normalized 0..1
  `Pressure`, preserving the hit-test, focus and event-order semantics of
  `InjectPointer`. Invalid pointer types, negative IDs or non-finite/out-of-range
  pressure return structured `StatusInvalidArgument` errors before native
  dispatch; `Button` is forwarded unchanged to `Event.Button`. The legacy
  `InjectPointer` remains the mouse/pointer-ID 0/pressure 0 shorthand.

Focus requirements and event ordering for deterministic tests:

- Text, IME and key events target the currently focused node. Call
  `Element.Focus()` on a focusable TextArea/Input and `Window.Commit(true)`
  before injecting. With no focused target the injection still returns nil and
  is recorded in the event trace, but no component text is edited.
- Pointer, wheel and file-drop coordinates are hit-tested against the committed
  layout. Call `Window.Commit(true)` after creating/moving/resizing elements and
  before computing coordinates from `Element.Layout()`.
- Each injection call delivers events synchronously on the owner thread before
  returning; callbacks run in call order. Recorded trace order matches call
  order and is observable through `Window.DumpEventsJSON()` and
  `Window.ClearEvents()`. Pointer move/down/up synthesize
  `WY_EVENT_POINTER_ENTER`/`LEAVE` hover transitions before the pointer event
  itself; pointer down focuses the hit target (pointer modality) before
  dispatch; wheel dispatch handles the deepest scrollable before ancestors and
  may update hover state after dispatch; file-drop events bubble and
  `Window.OnFileDrop` runs once per path drop.
- `InjectTextEditing`/`InjectTextCandidates` update the focused text input's
  composition/candidate state (observable via component queries and raw
  `EventTextEditing`/`EventTextCandidates` subscriptions). The native core
  suppresses and does not record these events for secure text inputs while
  returning nil.

### Canvas

`NewCanvas(parent, style)` creates a raw `wy_canvas_create` node.
`Canvas.Update(draw)` calls `wy_canvas_begin` (resetting the previous display
list), invokes `CanvasDraw` (`Save`, `Restore`, `SetTransform`,
`ConcatTransform`, `Translate`, `Scale`, `Rotate`, `SetOpacity`, `SetBlend`,
`SetBlur`, `SetShadow`, `BeginPath`, `MoveTo`, `LineTo`, `QuadTo`, `CubicTo`,
`ClosePath`, `Rect`, `Circle`, `Ellipse`, `Fill`, `FillGradient`, `Stroke`,
`Clip`, `DrawImage`, `DrawImageNine`, `DrawText`) and calls `wy_canvas_end`.
Canvas nodes do not implement a second UI runtime; hit-testing/event routing
stays with the parent component.

- `SetTransform([6]float32)` and `ConcatTransform([6]float32)` wrap
  `wy_canvas_set_transform` and `wy_canvas_concat_transform` with the
  column-major affine matrix `[a, b, c, d, e, f]`.
- `SetBlend(BlendMode)`, `SetBlur(radius)` and
  `SetShadow(offsetX, offsetY, blur, color)` wrap `wy_canvas_set_blend`,
  `wy_canvas_set_blur` and `wy_canvas_set_shadow`; blur and shadow state are
  saved/restored with `Save`/`Restore`.
- `FillGradient(gradient Gradient, rule FillRule)` wraps
  `wy_canvas_fill_gradient`. `Gradient` carries `Type` (`GradientType`),
  `Spread` (`GradientSpread`), `Start`/`End` `Point`, `Radius`, `Angle` and
  `Stops []GradientStop` (`Offset` in 0..1 plus `Color`); the core copies the
  stops. Invalid types, spreads, stop counts/offsets, radial radii, fill rules
  or non-finite geometry record a structured `*Error` returned by
  `Canvas.Update`.
- `DrawImageNine(texture, dst, src, insets, tint, filter)` wraps
  `wy_canvas_draw_image_nine`; `insets` is `[4]float32` in top, right, bottom,
  left order and is source-relative. Zero `src` width or height selects the
  full texture; invalid textures, filters, rectangles, insets or slices record
  a structured `*Error` returned by `Canvas.Update` and skip the native call.
  `SetTransform`, `ConcatTransform`, `SetBlend`, `SetBlur` and `SetShadow`
  likewise validate and record the first `StatusInvalidArgument` error without
  calling native code.
- `Point`, `BlendMode`, `FillRule`, `GradientType`, `GradientSpread`,
  `GradientStop` and `Gradient` mirror the public C value/enum records; no
  theme or package-global Canvas state is involved.

### Textures and Image nodes

Textures and raw Image nodes wrap the existing public C ABI resource helpers
with purego (`CGO_ENABLED=0` desktop builds unchanged):

- `(*App).NewTexture(desc TextureDesc) (*Texture, error)` wraps
  `wy_texture_create`. `TextureDesc` carries `Width`, `Height`, `Stride`
  (0 means `Width*4`), `Format` (`TextureFormatRGBA8UNORM` or
  `TextureFormatRGBA8SRGB`) and row-major RGBA8 `Pixels`. Dimensions are limited
  to 1..8192; the core copies the pixel bytes before the call returns, so the
  Go slice can be reused immediately. Invalid dimensions, formats, strides or
  short pixel buffers return structured `StatusInvalidArgument` errors without
  calling native code.
- `(*Texture).Release() error` wraps `wy_texture_release`; it is idempotent,
  safe after `App.Close` (no-op) and rejects off-owner-thread calls with
  `StatusWrongThread` without releasing the texture. `Valid`, `Handle`,
  `Width`, `Height` and `Format` expose metadata. Textures live in the App's
  shared resource store and remain usable from any window scene in the same
  App.
- `NewImage(parent, texture, ImageOptions{Style, Source, Fit}) (*Image, error)`
  wraps `wy_image_node_create` plus `wy_node_set_style`. `Fit` selects
  `ImageFitStretch` (default), `ImageFitContain` or `ImageFitCover`; a zero
  `Source` width/height selects the full texture. `Image` exposes `Valid`,
  `Handle`, `SetStyle`, `SetVisible` and `Destroy`; closing the window/app
  invalidates the wrapper without touching destroyed native state. Image nodes
  sample textures linearly in the core.
- `(*CanvasDraw).DrawImage(texture, dst, src, tint, filter)` wraps
  `wy_canvas_draw_image`. `filter` selects `ImageFilterNearest` or
  `ImageFilterLinear`; invalid textures, foreign-app textures, bad filters and
  non-finite or negative rectangles record a structured error returned by
  `Canvas.Update`. `DrawImageNine` draws scalable nine-patch textures with the
  same texture/filter validation plus inset/slice validation.

Texture creation, image nodes and `Release` are owner-thread confined and
return structured `StatusWrongThread`/`StatusInvalidHandle` errors otherwise.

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

## Go-side framework services (`config`, `i18n`)

`config` (`github.com/dingtongbin/go-wenyi/config`) and `i18n`
(`github.com/dingtongbin/go-wenyi/i18n`) are optional, per-App framework
service packages layered on the public application runtime. They do not add
symbols to `wenyi.h`, `wenyi_components.h`, `wenyi_app.h` or the diagnostics
tier, do not create a second UI runtime, do not add a theme, and keep no
package-global configuration/locale state. Per `D:\code\wenyi\docs\APP_FRAMEWORK.md` §5,
translation catalogs, app formatting and application/product configuration
libraries belong outside the wenyi core C ABI; these packages are the Go-side
application services for those concerns.

Shared coarse-grained contract:

- Live config values and the active locale tag are stored in application-scoped
  native AppStore slices created through `Runtime.Store().CreateSlice`. Reads
  use native `Store.Get`, updates use native `Store.Transaction`/transactions,
  watchers/subscriptions use native `Store.Subscribe`, and `Bind`/`BindLocale`
  use native slice-key property bindings applied inside native commits.
- Notifications are coarse post-commit callbacks (one per changed config key or
  locale switch), never per-frame polling. Mutating the store from inside a
  notification is rejected by the native runtime with `WY_ERR_REENTRANT`.
- Services are owner-thread confined like the runtime: other goroutines receive
  structured `WY_ERR_WRONG_THREAD` errors (or `WY_ERR_INVALID_HANDLE` from the
  `Element.Valid` precheck used by `Bind`/`BindLocale`), and operations after
  `Close`/`App.Close` return `WY_ERR_INVALID_HANDLE`. `Close` is idempotent and
  destroys the owned slice. Native slice IDs must be unique for one App
  lifetime; destroyed slice IDs are not reused inside that App.
- The native store is authoritative. Direct writes through the exposed slice
  handle/locale key are observed by the service and native bindings. Default
  slice IDs are `config.DefaultSliceID` and `i18n.DefaultSliceID`, overridable
  via `config.WithSliceID` / `i18n.Options.SliceID`.

### `config`

```go
schema, err := config.NewSchema(
    config.StringField("app.locale", "en-US").WithEnv("LOCALE"),
    config.IntField("ui.width", 1200).WithValidate(func(v wenyi.Value) error {
        if v.Int64 < 320 || v.Int64 > 7680 {
            return errors.New("width out of range")
        }
        return nil
    }),
)
cfg, err := config.NewWithSources(app, schema, config.Sources{
    File: "app.json",          // flat JSON object: {"ui.width": 1440}
    EnvPrefix: "APP_",         // EnvVar "LOCALE" -> APP_LOCALE
    Env: map[string]string{"APP_LOCALE": "zh-CN"},
    Overrides: map[string]wenyi.Value{"ui.width": wenyi.IntValue(1600)},
})
```

API surface:

- Schema: `NewSchema`, `Schema.Keys/Fields/Field/StoreKey/Len`;
  `Field` kinds `KindBool`, `KindInt64`, `KindFloat64`, `KindString`,
  `KindColor`, `KindOpaque`; constructors `BoolField`, `IntField`, `FloatField`,
  `StringField`, `ColorField`, `OpaqueField` and modifiers `WithValidate`,
  `WithID`, `WithEnv`, `WithDescription`. Defaults are validated at schema
  construction; `Field.ID` zero derives a deterministic FNV-1a 64-bit native key.
- Sources: `Sources{File, Env, EnvPrefix, EnvLookup, Overrides}` merged with
  deterministic precedence defaults < file < env < overrides. Every provided
  layer value is parsed and validated even when overridden by a higher layer.
  `Env` (copied map) and `EnvLookup` (for example `os.LookupEnv`) are mutually
  exclusive.
- Service: `New(app, schema, opts...)`, `NewWithSources(app, schema, sources,
  opts...)`, `WithSliceID`, `WithSliceName`; `Schema`, `Slice`, `SliceID`,
  `StoreKey`, `Snapshot`, `Get`, typed getters `Bool/Int64/Float64/String/
  Color/Opaque`, `Set`, batch `Apply(...Update)`, transactional
  `Update(func(*Tx) error)` (`Tx.Set`/`Tx.Get` with read-your-writes),
  `Reload`, `Watch`/`WatchKey`, `Bind`, `Close`. `Change{Key, NativeKey, Old,
  New}` and `Subscription.Close/Handle`.
- Validation/rollback: `Set`/`Apply`/`Update` validate before commit and use
  native transactions; error/panic rollback leaves live values and observers
  untouched. `Reload` re-reads the file, re-queries env, re-validates copied
  overrides and commits the merged snapshot in one native transaction; parse or
  validation failures change nothing and dispatch no notification. Unchanged
  keys are skipped by the native store. Structured `FieldError` wraps sentinels
  `ErrSchema`, `ErrUnknownKey`, `ErrTypeMismatch`, `ErrInvalidValue`,
  `ErrInvalidSource`, `ErrDuplicateKey`.

Limitations (honest scope):

- Sources are Go-side application configuration, not a UI DSL. JSON files must
  be a single flat object keyed by metadata key; nested objects, arrays, `null`,
  duplicate keys, unknown keys and trailing data are rejected. JSON integers
  require integer syntax (`1.5`/`1e3` rejected), floats must be finite. Colors
  are strings `#RRGGBB`/`#RRGGBBAA`; opaque bytes are standard base64 strings.
- Environment values are strict strings parsed per kind (`strconv.ParseBool`,
  base-10 int64, finite float64, raw string, hex color, base64 opaque); empty
  values for non-string kinds fail. Derived env names upper-case ASCII letters,
  map `.`/`-`/`/` to `_`, and prepend `EnvPrefix`; `Field.EnvVar` overrides the
  suffix. Unrelated env variables are ignored.
- The service does not watch files or the environment; call `Reload` explicitly.
  `Reload` replaces live values from the layer stack (runtime `Set` changes are
  not sticky across reload unless placed in `Sources.Overrides`). Custom
  validators run on the owner thread and must be deterministic; panics are
  converted to validation errors.
- Config fields are native string/bool/int64/float64/color/opaque values; there
  are no arrays/objects/optional-absent encodings. The service declares all
  fields writable, so external native removal of a field leaves that field
  absent until set/reloaded and typed getters surface the native error.
- `Bind` uses `wenyi.Store.BindSlice`, so a nil/stale element or an element
  wrapper used off the owner thread reports `WY_ERR_INVALID_HANDLE` from the
  public `Element.Valid` precheck rather than `WY_ERR_WRONG_THREAD`.

### `i18n`

```go
tr, err := i18n.New(app, i18n.Options{
    DefaultLocale: "en-US",
    InitialLocale: "zh-Hans-CN",
    Missing:       i18n.MissingReturnKey,
})
err = tr.LoadJSONCatalog("zh-Hans", []byte(`{
    "home": {"title": "你好 {name}"},
    "items": {"one": "{count} 个", "other": "{count} 个"}
}`))
text, err := tr.Translate("home.title", i18n.Args{"name": "Ada"})
items, err := tr.TranslatePlural("items", 1000, nil)
// Locale switch commits once in the native store, updates native bindings,
// and notifies coarse subscribers on the owner thread.
sub, err := tr.Subscribe(func(change i18n.LocaleChange) { /* refresh UI */ })
err = tr.BindLocale(localeLabel, wenyi.PropText, 0)
err = tr.SetLocale("zh-Hans-CN")
```

API surface:

- Locales: `Locale`, `ParseLocale`, `FallbackChain`, `Language`, `Script`,
  `Region`, `String`. `Locale.FallbackChain` truncates subtags
  (`zh-Hans-CN -> zh-Hans -> zh`); the service tries the active chain then the
  configured default locale chain with duplicates removed.
- Options/Service: `Options{DefaultLocale (required), InitialLocale, Missing,
  PluralRules, NumberFormat, DateFormat, SliceID, SliceName}`; `New`,
  `DefaultLocale`, `Slice`, `SliceID`, `CurrentLocale`, `SetLocale` (one native
  transaction), `Translate`, `T`, `TranslatePlural`, `TPlural`,
  `PluralCategory`, `FormatNumber`, `FormatDate`, `LoadCatalog`,
  `LoadNestedCatalog`, `LoadJSONCatalog`, `LoadJSONCatalogFile`,
  `CatalogLocales`, `Subscribe`, `BindLocale`, `Close`.
- Messages: `Args map[string]any`; `{name}` interpolation; `{{`/`}}` escape
  literal braces; missing args, empty/malformed placeholders and unmatched
  braces are preserved literally. Float args use the number hook/formatter,
  `time.Time` args use the date hook/formatter, nil becomes empty, other values
  use `String()`/`fmt.Sprint`. `MissingPolicy` is `MissingReturnKey` (default)
  or `MissingReturnEmpty`; `Translate`/`TranslatePlural` return policy fallback
  text plus `*MissingKeyError{Key, Category, Locale, Tried, Policy,
  FallbackText}` (wrapping `ErrMissingKey`). `T`/`TPlural` return policy fallback
  text for missing keys and the key for runtime errors.
- Catalogs: flat `map[string]string`, nested `map[string]any` (also accepts
  nested `map[string]string`), flat/nested JSON objects, or JSON files (stdlib
  `encoding/json`). Nested objects flatten with `.`; keys must have non-empty
  dotted segments and values must be valid UTF-8 strings. Loads replace one
  locale atomically; failed loads keep the previous catalog. Sentinels:
  `ErrInvalidLocale`, `ErrInvalidCatalog`, `ErrInvalidKey`, `ErrCatalogIO`,
  `ErrMissingKey`, `ErrInvalidOption`.
- Pluralization: catalog keys use category suffixes (`items.count.one`,
  `items.count.other`). `TranslatePlural` selects the category with the active
  locale's `PluralRule`, then tries `<key>.<category>` then `<key>.other` per
  locale in fallback order. Unless `args["count"]` is supplied, implicit
  `count` is formatted with the number formatter/hook. Built-ins:
  `EnglishPluralRule` (`abs(n)==1 -> one`, else `other`) and
  `ChinesePluralRule` (simplified `0 -> zero`, `abs(n)==1 -> one`, else
  `other`); custom `PluralRule`/`PluralRuleFunc` map entries in
  `Options.PluralRules` take precedence along the fallback chain. Unknown
  languages fall back to the English one/other rule.
- Formatting: `NumberFormatFunc`/`DateFormatFunc` hooks receive the canonical
  active locale; built-ins `DefaultNumberFormat` (en/zh comma + dot, de dot +
  comma, fr U+202F + comma; other languages fall back to en) and
  `DefaultDateFormat` (en `"Jan 2, 2006"`, zh `"2006年1月2日"`; other languages
  fall back to en; no timezone conversion).
- Locale switching: `SetLocale` canonicalizes and commits via one native
  transaction; canonical no-op switches dispatch no notification. Native
  `BindLocale` updates bound properties inside the native commit; `Subscribe`
  creates one native store subscription on `LocaleKey` delivering
  `LocaleChange{Old, New}` once per commit. Unrelated store keys and frame
  commits do not fire callbacks.

Limitations (honest scope):

- Locale grammar is BCP47-like only: `language[-script][-region][-variant...]`
  with ASCII subtags, underscore accepted and normalized; extensions,
  private-use singleton subtags, grandfathered tags and duplicate variants are
  rejected. There is no language negotiation against platform settings; pass
  and switch locales explicitly.
- Catalog keys are flat dotted strings (nested input is flattened); values are
  strings only. There is no ICU MessageFormat, plural/select object syntax,
  number skeleton or format specifier syntax inside messages; plural forms use
  category-suffixed keys. Interpolation supports simple named `{name}` tokens
  with brace escaping only.
- Built-in plural rules are intentionally small: English one/other and a
  simplified Chinese zero/one/other rule (not a strict CLDR claim; CLDR Chinese
  has only `other`). Other languages need custom `PluralRule` entries; unknown
  languages use the English one/other fallback. Non-finite counts select
  `other` in built-ins. Plural lookup gives locale precedence over the `other`
  fallback within that locale.
- Built-in number/date data covers only the listed language separators and
  patterns; it is not a CLDR/ICU database, does not format currency/percent/
  time zones, and falls back to English for unspecified languages. Provide
  hooks for full locale coverage; hooks must be deterministic, must not block,
  and must not re-enter the service.
- Catalog loading is owner-thread confined like all mutating service methods
  and verifies native slice liveness first. Catalog tables are Go-owned
  immutable maps swapped under a mutex; the service does not watch catalog
  files (reload them explicitly).
- `i18n` does not automatically subscribe to `config`. A clean integration is
  to read a config string at startup and pass it as `Options.InitialLocale`, or
  bridge changes explicitly on the owner thread (for example via a runtime
  task) because calling `SetLocale` from inside a config store notification is
  rejected as reentrant by the native store.
- `BindLocale` uses `wenyi.Store.BindSlice`; its `Element.Valid` precheck reports
  a nil/stale element or an element wrapper used off the owner thread as
  `WY_ERR_INVALID_HANDLE`.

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

`examples/showcase` is a plain base-component capability showcase built from
public wenyi base components with neutral browser-like styling. It has no
theme, design system, custom palette/token layer, package-global registry or
demo-side optimization. It exercises all 25 base component types in
rows/columns/containers, live events/state updates (button counters, input and
textarea events, checkbox/toggle/radio state, range→progress sync, list
append/select, scroll area, spinner tick), Canvas drawing, Modal/Notification/
Tooltip overlays, and the per-App registry with a tiny local `sample` kit whose
`sample.stat` component is created through `App.CreateComponent`.

### Information architecture

The showcase uses one documented shell and one shared section/panel template
(`examples/showcase/showcase.go`, `examples/showcase/sections.go`):

- **Persistent app bar** (`showcase.appbar`): title, concise subtitle,
  version/runtime/renderer badges (`wenyi 0.1.0`, `Go 1.25.9 · purego ·
  CGO_ENABLED=0`, `renderer: software|gpu|...`) and a right-aligned live status
  line mirrored from the current example status. A 1px `Divider`
  (`showcase.appbar.divider`) separates it from the scrollable content.
- **Scrollable content viewport**: a core `ScrollArea`
  (`showcase.content.scroll`) owns the vertical scroll; its unified core
  scrollbar defaults are left untouched. The content column
  (`showcase.content`) uses 24px side padding, 20px top padding, 40px bottom
  padding and a 20px section rhythm.
- **Six named sections**, each with a title/description header and two example
  panels built from the same `panelSpec` template (title, purpose sentence,
  demo column) and `exampleRow` template (96px label column, control column,
  status lines aligned under the control column):

| Section | Panels | Capability probe |
| --- | --- | --- |
| Actions & feedback | Buttons & live events; Spinner & badges | Button/IconButton activation, hover/pressed/disabled styles, disable switch, live clicks/status, ticking Spinner, Badge |
| Text & inputs | Text input; Text area | Input + Clear + live status; multi-line TextArea + byte-count status |
| Selection & range | Selection controls; Range & progress | Checkbox/Toggle/Radio state line; Range→ProgressBar sync |
| Lists & scrolling | List; Scroll area & scrollbar | Virtualized List append/selection in a FocusScope; nested ScrollArea + standalone ScrollBar on unified core defaults |
| Canvas & overlays | Canvas; Overlays | Retained Canvas display list; Modal/Notification/Tooltip mounted under the window root |
| Component runtime & registry | Per-App registry; Composition primitives | `sample.stat` via `App.Use`/`App.CreateComponent`; Container/Component/Row/Column/Divider/Spacer composition |

- **Responsive rules**: at launch width `>= 1000px` panels use two equal
  columns with a 16px gutter and pixel-exact cell widths; `< 1000px` stacks to
  one column. The app bar uses two rows at `>= 940px` and a compact three-row
  layout below 940px so every badge and the live status stay inside the window.
- **Size ramp** (documented constants in `showcase.go`): row controls
  (Button, 32×32 IconButton, Input, Checkbox, Radio, Toggle) are 32px tall;
  specialized controls keep their native proportions: Range 28px, ProgressBar
  12px, Badge/Spinner 22px, TextArea 72px, List 122px with 24px rows, nested
  ScrollArea 120px, standalone ScrollBar unified default width, Canvas box
  96px, status lines 18px, panel padding 16px with a 1px border. Panels in one
  grid row stretch to the same height.
- **Shared interaction wiring**: all controls are built first, then one
  `wireEvents` step attaches callbacks and initial live labels; no theme,
  global registry or second runtime is introduced.

### Captures and flags

Headless capture (writes to ignored `artifacts/`):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH
go build -o artifacts/showcase.exe ./examples/showcase

# Software: default 1040x820 and narrow 820x820
.\artifacts\showcase.exe --headless --frames 3 --renderer software `
  --width 1040 --height 820 --capture artifacts/showcase.bmp --tree artifacts/showcase.json
.\artifacts\showcase.exe --headless --frames 3 --renderer software `
  --width 820 --height 820 --capture artifacts/showcase-narrow.bmp --tree artifacts/showcase-narrow.json

# GPU (D3D12 on this host): same scene at default and narrow sizes
.\artifacts\showcase.exe --headless --frames 3 --renderer gpu --gpu-driver d3d12 `
  --width 1040 --height 820 --capture artifacts/showcase-gpu.bmp --tree artifacts/showcase-gpu.json
.\artifacts\showcase.exe --headless --frames 3 --renderer gpu --gpu-driver d3d12 `
  --width 820 --height 820 --capture artifacts/showcase-gpu-narrow.bmp --tree artifacts/showcase-gpu-narrow.json
```

`artifacts/` is ignored; captures and tree JSON files are local evidence. The
inspected software and GPU captures match at both sizes: the app bar stays fixed
while the content column scrolls, all six sections stack cleanly at 820px, and
no panel, control, status line or overlay is clipped horizontally.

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

### Showcase tests

`examples/showcase/showcase_test.go` runs headless software rendering and
asserts:

- ordered section/panel catalog and responsive breakpoints/metrics;
- all 25 base component types instantiated, app-bar content, all six sections
  and twelve panels, List items, Canvas commands, hidden-then-open overlays,
  `sample.stat` registry isolation, and unified standalone ScrollBar defaults
  (no background/border/radius/padding overrides);
- grid geometry, equal-height panel rows, label/control/status column
  alignment, 32px control ramp, FocusScope-wrapped List actions and no
  horizontal clipping at 1040, 820 and 640px widths;
- main content scrolling keeps the app bar/scroll viewport fixed while sections
  shift, plus nested ScrollArea button/status updates;
- interactions: increment/reset/icon buttons, disable switch, range→progress,
  checkbox/toggle/radio, input clear, list append/wrap selection, modal
  open/confirm/cancel/hide, notification show/dismiss, tooltip show/hide,
  spinner frame hook and committed live status text;
- headless BMP capture dimensions and non-blank pixels at default and narrow
  widths.

Breakpoints are resolved at build time from the launch width (`--width`); a
visible native window resize does not rebuild the page.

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
- plain base components (`pkg/components`): real-DLL headless tests cover
  constructors/type/parent/invalid-option cleanup for layout, text, icon,
  button, input/textarea, choice, slider, progress/spinner/badge, field and
  form nodes; explicit `Palette`/`Recipe`/`StateStyles`/`Style`/`TextStyle`
  application and zero-vs-`wenyi.NewStyle` state styles; debug name and a11y
  role/name/description/relations/`SetHasPopup`; `Binding`/`BindNative` fresh
  reads/writes/validation and controlled input/choice/slider initial-read,
  committed-event write, validation-error routing and no-feedback checks;
  native stack style and layout positions; button variants/sizes,
  focus/hover/pressed/disabled styles, pointer activation and IconButton
  glyph/texture `PropIcon`; icon glyph/texture/decorative semantics and
  `IconFromSystem`; native Radio exclusivity and RadioGroup layout;
  Input/TextArea properties, focus/invalid/disabled computed styles and
  recipes; Choice/Slider/Progress/Spinner/Badge state/property mapping; Field
  semantic relations/invalid/required/error style and Form layout; repeated
  dynamic create/Close controlled lifecycle teardown, occupied-field foreign
  handle collision rejection, callback panic recovery and routed
  errors; and rendered pixel smoke checks for controls, feedback and fields
  with independent per-instance palettes and no mutable package state;
- overlay compound base components (`pkg/components` T2.2d): real-DLL
  headless tests cover Popup/Dialog/Popover/Sheet constructor validation (nil/
  stale parents, placement/offset/collision/arrow/finite bounds, title/
  description/debug/a11y strings, invalid roles, cross-window colliding
  handles, foreign-App/stale related targets), no leaked parent nodes or
  trigger mutation on failure, explicit recipes/state styles/part overrides/
  debug names/modal a11y flags, Dialog root A11yRoleDialog with
  labelled_by/described_by and hidden empty Title/Description, arbitrary body/
  content child hosts and pointer activation, trigger attachment/a11y/controls/
  detach, native Show/Hide/Dismiss/DismissWithReason/veto/reason/policy events,
  OpenState/OverlayLayer/OverlayPlacement flags and geometry, Sheet all four
  side-to-placement mappings/edge geometry and default anchor/recipe sizing,
  nil wrapper errors, subscription cleanup/idempotence, closed-window stale
  errors and rendered pixel smoke checks; no Go timers, open-state caches or
  global state;
- option base components (`pkg/components` T2.2e): real-DLL headless tests cover
  Menu/Select/Combobox constructor validation (nil/stale parents, invalid strings/
  roles/recipes/bounds, same-App cross-window colliding handles, foreign-App/
  stale related targets, invalid styles), zero leaked parent nodes and unchanged
  target a11y on failure, Menu ContextMenu role/default recipe/recipe state
  styles/a11y/metadata/row heights, right-click trigger attachment and pointer
  opening, keyboard Down/Up/Enter navigation skipping disabled/separator rows,
  disabled/separator pointer skipping, anchor OpenAt placement and surface
  pixel, Show/Hide/Close/Dismiss/DismissWithReason veto/reason events, atomic
  SetItems validation/update/1024-row limit and OnSelect callbacks/caller-managed
  subscriptions/Destroy cleanup; Select Button+Popup+List shape/default recipe/
  custom trigger/root/overlay/list recipes/state styles, native trigger/a11y
  relations, initial Value/SelectedIndex/Controlled read, trigger click open,
  placement/layer/scroll-lock flags/list geometry/surface pixel, disabled row
  skip, native selection updating label/accessible name/controlled
  Binding/OnChange and dismissing with Programmatic reason, backdrop/Escape
  dismissal, veto/reason validation, Close/Hide/Dismiss wrappers, programmatic
  SelectIndex/SelectValue including fallback Label and disabled/out-of-range/
  missing errors, Binding write error and OnChange panic routing, disabled
  trigger click, independent instances and nil wrapper/Destroy cleanup;
  duplicate effective-value coverage (disabled-first+enabled-second,
  enabled-first, mixed Label/Value fallback, all-disabled errors, initial
  Value/Controlled, SelectValue, SelectIndex, Combobox initial/SelectedValue/
  SelectValue/typing/filtering/selection), plus Select/Combobox Modal/FocusTrap
  true/false OverlayLayer modal/focus-trap/scroll/topmost flags and dismiss
  policy assertions; Combobox Input+Popup+DataProvider-List shape/custom recipes/root/overlay/list
  defaults and state styles, trigger/a11y relations/return-focus handles,
  Input clear/click open, placement/layer/list geometry/surface pixel, live
  Input text filtering (empty query shows all, substring "fa"/"fo"/zero-match
  refresh and Popup show/hide), disabled filtered row skip, selection updating
  native Input text/controlled value/OnChange and dismissing, free-form typing
  not writing the binding, programmatic SelectValue/SelectIndex on filtered rows
  with disabled/missing/out-of-range errors, write error/OnChange panic routing,
  Escape/outside/veto/dismiss/Close/Hide wrappers, disabled and empty-options
  behavior, trigger toggle, independent instances, helper subscription cleanup/
  idempotent Destroy and nil wrapper errors; no Go timers, outside/keyboard
  registries, position/text/selection caches or global state;
- thin mechanism controllers (`pkg/controller`): real-DLL tests (headless plus
  a hidden native two-window scene regression) cover overlay constructor/
  property validation and native errors, atomic offset validation, same-scene
  anchor/trigger/return-focus rejection of foreign-App/cross-window/stale
  targets and colliding headless handles, show/hide/dismiss with explicit
  reasons/veto/events/layer/placement/flags/property getters, subscription
  cleanup/idempotence/closed-window/nil/wrong-thread errors; trigger pairing/
  attach/detach/replace/destroy/pointer-toggle/state/events/cross-window
  rejection; FocusScope live state/item queries, configuration, active/nav/
  typeahead/selection actions, disabled/hidden/out-of-range validation,
  active/selection events, same-scene item keys and cleanup; presence timed/
  immediate transitions via `App.Frame`, atomic `Configure`, hide-on-exit
  configuration/events/cleanup; no skips or package-global/hidden state;
- automatic ABI drift guard against the sibling/env wenyi checkout:
  `TestWenyiLockedLayoutDrift` compares 67 mirrored `internal/cabi` public
  records (including `wy_window_backdrop_desc`/`wy_window_backdrop_state`,
  `wy_scroll_metrics`, `wy_visible_range`, `wy_text_input_state`,
  `wy_line_metrics`, `wy_overlay_placement`, `wy_overlay_layer`,
  `wy_composite_state`, `wy_composite_item`, `wy_presence_state` and
  `wy_a11y_relations`) against
  `abi/wenyi.api.lock.json` x64 size, alignment, every member offset and
  extra/missing fields (including `wy_style`, `wy_text_style`,
  `wy_data_provider`, `wy_window_desc`, `wy_window_metrics`, `wy_info`,
  `wy_canvas_desc`, `wy_view3d_desc` and 3D/media records);
  `TestWenyiHeaderConstantsDrift` parses
  `wenyi_components.h`/`wenyi.h`/`wenyi_platform.h` and checks all component
  event IDs (`EventLayoutChanged` in lifecycle class), the synced component
  properties (including the T2.1a property mirrors against both `internal/cabi`
  and exported `Property` constants), the 7 synced text/IME query IDs against
  `internal/cabi`, Popup type/placement constants, style transition/flag
  constants, backdrop field bits and platform capability bit, focus-visible
  state/event flag bits and font family/style constants; the T1 sync extends
  the guard to the 32 new overlay/composite/a11y-relation/presence properties,
  16 actions, 9 events, 13 public query IDs and six new records with focused
  tests for constants, sizes/min sizes and real-DLL overlay trigger/dismiss/veto,
  composite selection/active events, presence transitions, dynamic slots,
  a11y relations/validation and diagnostics overlay/motion snapshots;
  `TestScrollbarPropertyReset` verifies ScrollArea/ScrollBar setters and
  `ResetProperty` defaults (transparent track, neutral `#9E9E9E`
  thumb/hover/pressed, radius `-1`); drift tests skip only when no wenyi
  checkout with headers/lock is available;
- ABI sync with wenyi `1c4a288` (T1): mirrored the additive overlay layer/
  placement, FocusScope composite, presence, dynamic slot and a11y relation/
  validation surface in `internal/cabi` and `pkg/wenyi`; all six new records
  match the lock field-for-field, and real-DLL tests exercise Popup trigger
  attach/detach, dismissal reason/veto via `SubscribeResult`, layer/placement
  queries, composite state/item/actions/events, presence show/hide/query/enter/
  exit events, slot attach/detach/clear events, a11y relation/flag/validation
  behavior, and valid bounded `DiagCoreOverlay`/`DiagCoreMotion` snapshots.
- ABI legacy/current compatibility sync with wenyi `747b135`: audited
  `393ebdd..747b135` headers/lock semantics and deterministic tests cover
  exported `wy3d_view3d_desc_init` legacy 376-byte layout (style 300 at 4,
  camera at 304, clear/MSAA/depth/continuous/render-scale at 364..376, tail
  untouched) while Go `DefaultView3DDesc` remains current 396 bytes; exported
  `wy_window_desc_init` legacy 72-byte layout and `wy_window_create` accepting
  declared 72 or zero legacy descriptors (ignoring out-of-layout invalid
  backdrop metadata); legacy 36/zero and current 64 `wy_window_get_metrics`
  outputs; legacy 104/zero and current 112 `wy_context_get_info` outputs with
  trailing bytes untouched; zero/392 legacy platform adapters normalized with
  null backdrop callbacks and 408 current adapters required for the backdrop
  capability; high-contrast theme event disabling native backdrop with
  fallback and re-applying on exit; `DefaultWindowDesc` current 96-byte
  defaults and original `wy3d_view3d_desc_init` regression replaced with
  current-size layout assertions;
- ABI sync with wenyi `393ebdd`: `wy_style` 320 bytes with transition fields
  at 300/304/308/312/316, negative-zero gap sentinel and transition
  flags/properties; `wy_canvas_desc` 328 bytes (`antialias` 324),
  `wy_view3d_desc` 396 bytes (camera/clear/msaa/depth/continuous/render_scale
  at 324/384/388/389/390/392), `wy_data_provider` 64 bytes (`row_builder` at
  56), `wy_window_desc` 96 bytes (`backdrop` at 68), `wy_window_metrics` 64
  bytes (`backdrop` at 36), `wy_info` 112 bytes
  (`window_backdrop_capabilities` at 104), and new
  `wy_window_backdrop_desc`/`wy_window_backdrop_state` 28-byte records with
  all offsets checked. Tests cover transition builders, `StyleSnapshot`,
  deterministic midpoint/final/delay transitions and explicit-vs-inherited
  state opacity; List `RowBuilder` callback creation/recycling/rendering and
  `SetRowStateStyles` host/row recipes; Popup constructor, placement/offset
  props, focus trap, Escape/outside dismissal, OpenAt and lifecycle events;
  fake-platform backdrop capabilities/request/fallback state decoding,
  fallback capture pixels and invalid descriptor rejection;
- ABI sync with wenyi `3ebece5`: `wy_style` 300 bytes with ambient shadow fields
  at offsets 284/288/292/296, defaults zero (disabled), zero `Style`
  normalization; `wy_canvas_desc` 308 bytes (antialias 304), `wy_view3d_desc`
  376 bytes (camera/clear/msaa/depth/continuous/render_scale at
  304/364/368/369/370/372), and all shifted offsets checked; `ShadowAmbient`
  builder raw fields, `SetStyle`/`ComputedStyle`/`StyleSnapshot` round-trip,
  deterministic rendered red primary and green ambient offsets for primary-only,
  ambient-only and two-layer boxes, byte-identical single-shadow pixels when
  ambient alpha is 0 despite nonzero metadata, and invalid negative/non-finite
  ambient blur/offset errors without mutating the element; backend header
  ambient fields audited as not bound in Go;
- ABI sync with wenyi `4761320`: `wy_text_style` 112 bytes with `font_family`
  at 40, `font_weight` at 104, `font_style` at 108 and all field offsets
  checked; `FontFamily`/`FontWeight`/`FontStyle` builder, `FontFamilyMax=64`
  truncation/NUL and native validation, explicit `Font` precedence, native
  family selection/fallback metrics and rendered ink; new scrollbar/indicator
  property constants (`0x021B..0x022A`), helpers, defaults, round-trips and
  invalid-size/radius errors on ScrollArea/ScrollBar/Checkbox/Radio/Toggle/Range;
  `EventLayoutChanged` (`0x011B`) lifecycle subscription, rect payload, change
  deduplication, sibling isolation and percent resize reflow;
  `ComponentStateFocusVisible`/`Element.FocusVisible()` programmatic vs pointer
  checkbox focus;
- ABI sync with wenyi `e840cd2`: `wy_style` 284 bytes and
  `border_colors[4]` at offset 268, `wy_canvas_desc` 292 bytes (antialias 288),
  `wy_view3d_desc` 360 bytes with all shifted offsets checked; per-side
  `BorderColorTop/Right/Bottom/Left` builder tests, `SetStyle`/`ComputedStyle`
  and rendered top/right/bottom/left/fallback pixels; `wy_style` defaults leave
  side colors zero for fallback; `EventIndeterminateChanged` (0x011A) and
  `EventFlagFocusVisible` (1<<3) constants, raw FocusVisible flag decode across
  programmatic/pointer/modality-change/Tab focus events, and Checkbox/ProgressBar
  indeterminate event emission, payload, mixed a11y value and deduplication;
- exact Go/C struct sizes and offsets for all used public records;
- View3D/MediaView ABI and behavior: mirrored `wy_camera`/`wy_vertex`/
  `wy_mesh_desc`/`wy_material_desc`/`wy_instance_desc`/`wy_view3d_desc`/
  `wy_component_view3d_pick`/`wy_component_media_backend` sizes and offsets,
  all 18 `wy3d_*` bindings, native initializer defaults, resource lifecycle/
  validation/stale-handle/foreign-App/off-thread rules, headless software
  View3D render pixels/pick/events/actions/queries/props, tree kind
  `"view3d"`; MediaView unavailable-core fallback with structured
  `StatusUnsupported`/read-only/off-thread/stale errors, local colors/flags/
  resets, tree kind `"media_view"`, and deterministic fixture-core playback/
  frame/state/seek/loop/rate/volume/mute/audio-only/controls/events/queries/
  cleanup tests. `TestMediaViewPlayback` runs the fixture in an isolated
  subprocess because libwenyi caches loader success per process. It locates
  wenyi's test-only `media/tests/media_core_fixture.cpp` via `WENYI_ROOT`/
  `WENYI_LIBRARY`/sibling checkout and compiles it with `g++`/`CXX` into a
  temporary DLL (static runtime, no product dependency), or accepts a prebuilt
  `WENYI_MEDIA_CORE_FIXTURE` path; if neither a compiler nor the fixture is
  available the test skips with an explicit message (no silent skip in the
  local environment, where it runs);
- in-memory capture/image diff and extended tree dumps:
  `wy_tree_dump_desc` ABI size/offsets (48 bytes), mirrored `TreeDumpPretty`/
  `TreeDumpSummary` and `NodeKind*` constants, headless and fake-native
  `CaptureImage` RGBA data/stride/copy isolation, BMP save verification,
  `DiffImages` equal/changed/tolerant/size-mismatch documents and
  close/release/idempotent lifecycle (including after `App.Close`),
  `TreeDumpOptions` pretty/summary/subtree/debug-name/prefix/kind filters, and
  invalid/stale/closed/nil/off-thread error paths;
- headless App/Window lifecycle, forced commit, layout passes, non-blank BMP
  capture (pixel-verified), valid JSON tree dump, `Run` frame bounds;
- all 25 base constructors and convenience methods, state styles, fonts
  (`LoadFontBytes` valid/invalid/empty input, copied-memory lifetime,
  `TextStyle.Font`/`SetTextStyle` use, wrong-thread and closed-App errors);
  `LoadFontFile` path behavior remains covered;
- custom chrome bindings: `wy_window_chrome_metrics` size/offsets (20 bytes)
  and default metrics matching native `wy_window_chrome_metrics_init`, headless
  `StatusUnsupported` and invalid/closed-handle paths, and a deterministic fake
  platform adapter covering runtime custom-chrome enable/disable, metric
  validation and native hit-test regions (drag, caption buttons, resize edges),
  native drag/system-menu routes, adapter failure `WY_ERR_UNSUPPORTED` mapping
  and the unsupported-adapter path;
- context/window stats, damage rects, window list, clipboard and raw hit-test:
  `wy_frame_stats`/`wy_present_stats` ABI layouts (152/336 bytes with full
  field offset checks), `WY_TIMING_CAP_*` (`TimingCap*`) constants and
  Go/C conversion coverage; headless and fake-platform frame/present stats,
  damage-rect query/copy behavior (capacity growth, shrinking count, empty
  results, fresh-slice isolation and out-of-scene validation), native and
  headless window enumeration wrapper mapping/order/close behavior, clipboard
  fake-adapter read/write/empty/NUL/unsupported/error paths with `wy_buffer`
  release counting, raw `Window.HitTest` hit/miss/finite-coordinate/wrong-thread/
  stale-handle behavior, and off-thread/closed/nil structured errors for all
  new methods;
- native file/message dialog wrappers: headless `StatusUnsupported` and
  invalid-handle paths, exact descriptor/filter/button marshaling and
  `struct_size` layout, single-pending-window rejection, copied async UTF-8
  paths, cancellation/error status mapping, one-shot registry cleanup, double
  completion, callback panic containment, `Window.Close`/`App.Close` cleanup,
  and file-drop `Event.Paths`/`DroppedText` decoding plus root
  `Window.OnFileDrop` subscription through public diagnostics injection (no
  blocking real dialog is opened);
- programmatic activate/toggle/value/selection/text callbacks, pointer
  injection for hover/pressed/focus/enabled, unsubscribe and close cleanup;
- context-wide focus traversal and accessibility actions: `wy_context_focus_next`
  and `wy_context_a11y_action` purego binding, `A11yAction*` constants, forward/
  backward focus traversal with zero-direction rejection, A11y focus and
  activation callbacks with `WY_ACTIVATION_A11Y` payload, increment/decrement/
  set-value range updates with nil/int/float payload conversion, invalid action/
  value/stale/foreign/nil/off-thread/closed-App structured errors leaving state
  unchanged, while existing element-level FocusNext/FocusPrev helpers remain
  covered;
- text measurement and caret geometry: `wy_text_metrics`/`wy_text_caret` ABI
  size/offset checks (36/24 bytes), `WrapMode` constants, native
  `wy_text_measure`/`wy_text_offset_at`/`wy_text_caret_at` headless metrics,
  explicit line-height/baseline parity, empty/multiline/wrapped line counts,
  style-wrap override, UTF-8 multibyte clamping/round-trip and pointer offset
  hit-testing, exact argument marshaling (`struct_size`, explicit UTF-8 byte
  length, style fields, max width, wrap, coordinates, nil empty pointer),
  structured native error mapping and invalid/wrong-thread/closed/nil handle
  paths with no native call on rejected arguments;
- Canvas recording and tree presence; advanced Canvas draw wrappers
  (`SetTransform`, `ConcatTransform`, `SetBlend`, `SetBlur`, `SetShadow`,
  `FillGradient`, `DrawImageNine`): `wy_gradient_stop`/`wy_gradient` ABI
  size/offset checks (8/56 bytes), mirrored blend/fill/gradient constants,
  exact native argument/call-path capture, gradient and nine-patch pixel
  verification, transform/blend/blur/shadow render paths, and structured
  invalid/non-finite/foreign/released/stale-handle validation with no native
  call on rejected inputs;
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
- Android Go-side layer: `libraryFileNameFor`/Android `libwenyi.so` selection,
  `/proc/self/maps` native library dir parsing, Android resolution order
  (`WENYI_LIBRARY`/override/`WENYI_ROOT`/mapped dirs), structured
  `ResolveLibraryPath`/`LoadLibrary` errors, `App.PlatformInfo()` capability
  snapshots, `Window.SetIMEArea`/headless unsupported status paths, and
  touch/gesture/IME `Event` decoding; Android cross-compile was verified
  separately with NDK clang (`CGO_ENABLED=1`) because purego v0.11.3's Android
  loader requires cgo.
- fresh system theme queries: `App.SystemTheme()` headless
  `StatusUnsupported`, nil/closed `StatusInvalidHandle` and off-thread
  `StatusWrongThread` errors, mirrored `ColorScheme*`/`SystemTheme*` constants,
  `wy_system_theme` full field offsets, and a deterministic fake platform
  adapter covering known/unknown snapshots, repeated on-demand refreshes,
  colors/flags, `PlatformInfo` snapshot updates, service capability exposure
  and adapter-failure `StatusUnsupported` mapping;
- integrated headless composition test combining page builder, base components,
  application component instance, store selector binding, action-triggered
  transactions, effects and page tasks through one commit/tree dump;
- `config` service: schema/default validation, deterministic layer precedence
  (defaults < file < env < overrides), strict JSON/env parse errors, custom
  validator and transaction rollback, coalesced `Apply`/`Update` notifications,
  atomic `Reload` and rollback/no-notify on failures, watch/unsubscribe and
  reentrancy, native property binding updates, native-authoritative reads,
  service/App close safety and off-thread errors;
- `i18n` service: locale parsing/canonicalization and fallback-chain resolution,
  missing-key policies and deterministic `MissingKeyError` diagnostics,
  interpolation edge cases, plural rules/translation (English, simplified
  Chinese zero/one/other, custom rules), number/date default formatters and
  hooks, flat/nested Go-map and JSON catalog loading/error atomicity,
  transaction-backed locale switching with native bindings and coalesced
  callbacks, reentrancy/unsubscribe, concurrent off-thread misuse rejection and
  close/App.Close safety;
- no-cgo proof for the binding module: no `import "C"` sources in the root
  module (nested module `examples/androidapp` holds the cgo JNI export harness)
  and the test suite passes with `CGO_ENABLED=0`.

## Community

- [Contributing](CONTRIBUTING.md) - development, tests and pull-request process.
- [Governance](GOVERNANCE.md) - roles and decision making.
- [AI contribution policy](AI_POLICY.md) - authorship and merge gates.
- [Maintainers](MAINTAINERS.md) - current maintainers and review routing.
- [Release policy](RELEASES.md) - versioning and compatibility.
- [Security](SECURITY.md) - private vulnerability reporting.
- [Code of conduct](CODE_OF_CONDUCT.md) - community behavior and enforcement.
- [Support](SUPPORT.md) - support scope and issue guidance.
- [Changelog](CHANGELOG.md) - user-visible changes.

## License

Apache-2.0. See [LICENSE](LICENSE) and [NOTICE](NOTICE).
