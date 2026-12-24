# Changelog

All notable user-visible changes are documented here.

## [Unreleased]

### Go binding

- Added the plain base component package `pkg/components` (T2.2a): explicit
  `Palette`/`PlainPalette`, `StateStyles`, `Recipe`/`PlainRecipe`,
  `A11yOptions`/`BaseOptions`/`Apply`, a11y relation helpers (`SetA11y`,
  `SetLabelledBy`, `SetDescribedBy`, `SetHasPopup`), thin controlled adapters
  (`Binding[T]`, `BindNative`), plain layout constructors (`NewStack`,
  `NewBox`, `NewRow`, `NewColumn`, `NewSpacer`, `NewDivider`, `NewScrollArea`,
  `NewScrollBar`), `NewText`/`NewLabel`, glyph/texture `NewIcon` +
  optional `IconFromSystem`, and variant/size/recipe-driven `NewButton`/
  `NewIconButton` (including `WY_PROP_ICON` textures and native state styles).
  Zero state styles install nothing while `wenyi.NewStyle()` installs an
  explicit native-default style; recipe precedence and validation are
  documented. The package imports only the standard library + `pkg/wenyi`, has
  no package globals/init/theme/registry/timers or second runtime, and adds
  real-DLL headless tests for constructors, types, parent/error/cleanup paths,
  explicit styles and state styles, a11y metadata/relations, controlled
  bindings/fresh native reads, native stack layout/style mapping, button
  variants/sizes/focus/hover/pressed/disabled/activation events, icon
  glyph/texture/decorative behavior, system icon loading, and rendered pixel
  smoke checks. T2.2a-fix1 preserves native accessible-name fallback for
  default labels/role-only updates, makes `SetHasPopup` validate self/foreign
  targets before mutation, renders only `Texture` when both `Texture` and
  `Glyph` are supplied, and prevalidates debug/accessibility option strings
  atomically. T2.2a-fix2 removes the empty wrapper glyph `Text` child on the
  textured `IconButton` path through public tree APIs, so no empty Label node
  is exposed in accessibility snapshots while texture rendering/layout and
  glyph-only behavior remain unchanged. No existing demo, ABI header/lock, or
  dependency changed.

- Added T2.2b plain form controls, feedback and composition to
  `pkg/components`: `InputRecipe`/`PlainInputRecipe`/`PlainTextAreaRecipe`,
  `InputOptions`/`TextAreaOptions`, `NewInput`/`NewTextArea` with explicit
  recipes/state styles, native input properties, validation, accessibility
  metadata and optional one-read/native-event-write `Binding[string]` with
  `OnError` routing; `ChoiceRecipe`/`PlainChoiceRecipe`,
  `CheckboxOptions`/`ToggleOptions`/`RadioOptions`/`RadioItem`/
  `RadioGroupOptions`/`RadioGroup`, `NewCheckbox`/`NewToggle`/`NewRadio`/
  `NewRadioGroup` with native Radio exclusivity and optional controlled
  bool/selected-index bindings; `SliderRecipe`/`PlainSliderRecipe`,
  `SliderOptions`, `NewSlider` with native Range bounds/step/value validation,
  controlled float binding and explicit `StatusUnsupported` for vertical
  orientation because the public Range contract has no vertical property;
  `ProgressOptions`/`NewProgress`, `NewSpinner`, `NewBadge` with explicit
  style/recipe options, roles, no Go timers/ticks and Badge text-name
  accessibility fallback; `FieldOptions`/`Field`/`NewField`,
  `AttachControl` (public reparenting plus native required/invalid flags and
  `labelled_by`/`described_by` relations), `SetInvalid` error style/text, and
  `FormOptions`/`Form`/`NewForm`/`AddField` plain layout composition. Real-DLL
  headless tests cover constructors/roles/state styles/controlled bindings/
  events/validation cleanup/native exclusivity/layout/relations/computed
  styles/pixel smoke; no demos, ABI headers/lock, dependencies or second
  runtime/theme changed. T2.2b-fix1 adds `ControlledElement` wrappers (embedding
  `*wenyi.Element`) for Input/TextArea/Checkbox/Toggle/Slider and
  `RadioGroup.Close`/`Destroy` deterministic subscription/node teardown,
  recovers controlled Binding Read/Validate/Write panics into structured
  errors routed to `OnError` on events (initial-read panics returned by
  constructors), validates Field `AttachControl` foreign-App ownership before
  idempotence/replacement (including colliding context-local handles), and
  corrects docs for `editable` contract membership and Progress wrapper
  strictness versus native clamping.

- Added T2.2c plain data view and feedback wrappers to `pkg/components`:
  `TableColumn`/`TableRow`/`TableOptions`/`Table{Root,Header,Body}`,
  `PlainTableRecipe`, `NewTable`, `SetRows`, `SetProvider` and thin
  `OnRowActivated` over native `List` `DataProvider`/`RowBuilder`
  virtualization; `ToastOptions`/`PlainToastRecipe`/`Toast`/`NewToast` over
  native Notification with native timing, trigger attach, stacking, a11y
  defaults, caller-managed lifecycle subscription helpers and no Go timers or
  queue (native Notification remains text-only with no fabricated rich
  actions); `TooltipOptions`/`PlainTooltipRecipe`/`Tooltip`/`NewTooltip` over
  native Tooltip with native anchor hover delay/auto-hide, layout placement
  and no placement option (type 19 contract has no placement property).
  Explicit palette/recipe/header/column/row/state styling, atomic validation
  and partial cleanup, real-DLL headless tests for table provider switching
  and pixels, toast timeout/trigger/two-open-stack/queue props, tooltip
  delay/anchor/overlay queries and pixel smoke; exact same-scene related target
  validation via additive Go helper `Element.SameScene` rejects cross-window
  Toast Trigger/Tooltip Anchor handles; no demos, ABI headers/lock,
  dependencies, theme, package globals, Go timers or second runtime changed.

- Added T2.2d overlay compound base components to `pkg/components` using
  `pkg/wenyi` and `pkg/controller`: `PopupOptions`/`PlainPopupRecipe`/`Popup`/
  `NewPopup` over native Popup with anchor/trigger/placement/offsets/collision/
  arrow/match-width/RTL/z/close/focus/scroll/modal/return-focus options and
  thin controller-backed actions, queries, trigger/anchor helpers and
  caller-managed subscriptions; `DialogOptions`/`PlainDialogRecipe`/`Dialog`/
  `NewDialog` composing a parent-anchored centered Popup with Content panel,
  Header/Title/Description, arbitrary Body host and Footer, explicit per-part
  Recipe/BaseOptions, A11yRoleDialog default/name-description fallbacks and
  labelled_by/described_by relations; `PopoverOptions`/`PlainPopoverRecipe`/
  `Popover`/`NewPopover` composing Popup with trigger/anchor placement and
  Content child host; `SheetSide`/`SheetOptions`/`PlainSheetRecipe`/`Sheet`/
  `NewSheet` mapping Top/Right/Bottom/Left to native Popup placement
  preferences with optional Width/Height, parent-default anchor, edge geometry
  and native placement limitations documented. All compounds validate
  options/strings/related elements before node creation, destroy partial nodes
  on failure, keep no open/placement/dismiss/focus state, timers, animation
  runtime, click/keyboard registries, globals or second runtime. Real-DLL
  headless tests cover validation/no-leak cleanup, recipes/state styles,
  a11y/relations, arbitrary content hosts, trigger/policy/veto events, layer/
  placement/flags, Sheet side geometry/defaults, subscriptions, pixels and
  independent instances; no demos, ABI headers/lock, dependencies, theme,
  pkg/wenyi or pkg/controller API changes.

- Fixed T2.2e duplicate effective-value lookups in `pkg/components` Select and
  Combobox: initial Value/Controlled resolution, SelectValue, SelectedValue
  and filtered selection now scan all matching options, prefer the first enabled
  match, and return StatusInvalidState only when matches exist but all are
  disabled (missing statuses remain documented); added duplicate-value
  regressions (disabled-first+enabled-second and enabled-first selection with
  explicit Value and Label-fallback duplicates, all-disabled errors, typing/
  filtering/selection) and Select/Combobox Modal/FocusTrap native
  OverlayLayerFlagModal/OverlayLayerFlagFocusTrap/policy flag coverage.
- Added T2.2e plain option base components to `pkg/components` using
  `pkg/wenyi` and `pkg/controller`: `MenuItem`/`MenuOptions`/`PlainMenuRecipe`/
  `Menu`/`NewMenu` wrap native ContextMenu + controller.Overlay with native
  Menu/MenuItem roles and keyboard navigation, disabled/separator rows,
  right-click Trigger attachment, optional Anchor OpenAt Show/Open,
  Show/OpenAt/Hide/Close/Open/Dismiss/DismissWithReason, atomic SetItems up to
  the native 1024-row limit, and caller-managed or helper OnSelect activation
  callbacks; `SelectOption`/`SelectOptions`/
  `PlainSelectRecipe`/`PlainOptionListRecipe`/`Select`/`NewSelect` compose
  native Button trigger + Popup + List with initial Value/SelectedIndex,
  Controlled Binding[string]/OnChange/OnError, disabled option skip and native
  selection updates/dismissal; `ComboboxOption`/`ComboboxOptions`/
  `PlainComboboxRecipe`/`Combobox`/`NewCombobox` compose native Input trigger +
  Popup + List/DataProvider with live Input.Text()-derived filtering (no Go text
  cache), Popup show/hide for matches/no matches, selection updating native
  Input text/value and dismissal, free-text filtering not writing the binding,
  Text/SelectedValue/SelectIndex/SelectValue helpers. All constructors validate
  options/strings/bounds/controlled initial state/same-scene targets before node
  creation, clean partial nodes on failure and Destroy releases helper
  subscriptions/subtrees deterministically. Native limits documented: ContextMenu
  has no left-click trigger, configurable placement/close/modal/focus-trap or
  popup-option properties; no combobox/listbox a11y role or native combobox
  keyboard active-descendant model exists; free typing does not write the
  controlled binding. Real-DLL headless tests cover validation/cleanup, recipes/
  state styles/a11y/relations, roles/keyboard/disabled/separators, overlay
  placement/flags/pixels, controlled callbacks/error routing, filtering/selection,
  independent instances and Destroy/idempotence; no demos, ABI headers/lock,
  dependencies, theme, globals, timers or pkg/wenyi/pkg/controller changes.
  T2.3b examples remain pending.

- Added the thin mechanism controller package `pkg/controller` (T2.3a) over
  `pkg/wenyi`: `Overlay` (`NewOverlay`) wraps live overlay components for
  show/hide/dismiss with explicit native dismiss reasons, vetoable
  dismissal events, layer/placement/last-reason/inert queries, native
  property setters/getters (anchor, trigger, placement, offsets, collision
  padding, arrow size, match-anchor width, RTL, z-index, close-on-escape/
  backdrop/focus-loss, scroll lock, modal, focus trap, return focus/fallback)
  and lifecycle subscriptions; `Trigger` (`NewTrigger`) pairs live same-scene
  non-self overlay/trigger elements for native attach/detach/handle/state/
  change-event delegation; `Focus` (`NewFocus`) wraps FocusScope for live
  composite state/item queries, configuration setters/getters, active/nav/
  typeahead/selection actions and active/selection subscriptions; `Presence`
  (`NewPresence`) wraps live components for native presence state/phase, show/
  hide, enter/exit/hide-on-exit getters/setters, atomic `Configure`, and phase/
  completed subscriptions driven only by native frames. Controllers hold no
  cached open/order/placement/active/selection/phase state, timers, tickers,
  frame loops, click/focus registries, package globals or second runtime; all
  subscriptions are caller-managed and idempotently closed. Real-DLL tests
  cover properties/native validation, dismiss veto/reasons, layer/placement,
  layer flags, headless/native multi-window same-App cross-scene rejection,
  trigger pointer toggle and replacement/destruction, composite navigation/
  selection/disabled-hidden validation, presence deterministic `App.Frame`
  transitions and hide-on-exit behavior, subscription cleanup, wrong-thread/
  stale/nil errors; no demos, ABI headers/lock, dependencies, theme or
  `pkg/wenyi` public API changed.

- Additive T1 ABI sync with wenyi main `1c4a288` (issue #70): mirrored every
  T1 public header addition in `internal/cabi`: `WY_A11Y_HAS_POPUP`/`MODAL`/
  `REQUIRED`/`INVALID`; overlay dismiss reasons/policies, placement/layer
  flags and `wy_overlay_placement` (144 bytes), `wy_overlay_layer` (112);
  FocusScope composite orientations/selection modes/item flags and
  `wy_composite_state` (104), `wy_composite_item` (64); presence phases and
  `wy_presence_state` (80); `wy_a11y_relations` (88); the 32 new properties
  (`0x060C`..`0x0616`, `0x0904`..`0x090D`, `0x0B06`..`0x0B0C`,
  `0x0F01`..`0x0F04`), 16 actions (`0x0039`..`0x0048`), 9 events
  (`0x011C`..`0x0124`), 6 query IDs (`0x0A01`..`0x0A06`), and diagnostics
  categories `WY_DIAG_CORE_OVERLAY = 18` / `WY_DIAG_CORE_MOTION = 19`, with
  min-size mirrors and lock offset checks. Exported additive Go constants,
  `OverlayPlacement`/`OverlayLayer`/`CompositeState`/`CompositeItem`/
  `PresenceState`/`A11yRelations` decoders, typed overlay/composite/presence/
  slot/a11y element helpers with owner-thread `StatusWrongThread` preflights,
  `EventResult`/`SubscribeResult` for vetoing dismiss requests, and public
  `Query*` constants (including the synced text/IME IDs). Updated
  `Element.Slots()` to report nil `Child` for valid empty dynamic slots (nonzero
  invalid/stale child handles still error) and updated the ContextMenu lifecycle
  expectation for the new dismiss-request event. Focused constants/layout tests and real-DLL behavior tests cover
  overlay trigger attach/detach and layer/placement queries, dismissal
  reason/veto, composite state/item/selection/active actions and events,
  presence timed/immediate transitions and events, dynamic slot attach/detach/
  clear events, a11y relations/flags/validation, and valid bounded overlay/
  motion diagnostic snapshots. No core ABI, theme, Go runtime or second state
  graph was added.

- Additive component-header mirror sync (T2.1a, verified against wenyi main
  `f00a66c`): mirrored the 18 public `WY_PROP_*` constants missing from
  `internal/cabi`/`pkg/wenyi` — `PropCompositionStart`/`CompositionEnd`
  (`0x0119`/`0x011A`), `PropMultiline` (`0x011B`), `PropAcceptTab` (`0x011C`),
  `PropMaterializedCount`/`FirstMaterialized`/`LastMaterialized`
  (`0x0215`..`0x0217`), `PropOrientation` (`0x0218`), `PropRemainingMS`/
  `QueueCount` (`0x0219`/`0x021A`), `PropCanUndo`/`CanRedo` (`0x030E`/`0x030F`),
  `PropEditable` (`0x0311`) and `PropCaretRect`/`IMEArea`/`CompositionText`/
  `CandidateCount`/`IMEActive` (`0x0701`..`0x0704`, `0x0706`). Mirrored the 7
  public text query IDs (`0x0101`..`0x0107`) in `internal/cabi` and the
  header's 4 query records (`ScrollMetrics` 80, `VisibleRange` 40,
  `TextInputState` 64, `LineMetrics` 48) with layout/lock offset checks and
  size/min-size constants. Mirrored a11y roles 14..19 in `internal/cabi` and
  routed the existing public role constants through them. Extended the header
  drift guard to cover the newly mirrored properties and text/IME query IDs;
  added focused constant, record-layout, native property round-trip and text
  query tests. No core ABI, runtime behavior or existing wrapper semantics
  changed.

- ABI legacy/current compatibility sync with wenyi main `747b135` (issue #68):
  audited `393ebdd..747b135` public headers/lock (no layout size changes;
  size-aware init/query semantics and high-contrast backdrop updates) and
  updated the exported `wy3d_view3d_desc_init` test/documentation to the
  legacy-safe 376-byte layout (the exported symbol initializes style 300 at
  offset 4, camera at 304, clear/MSAA/depth/continuous/render-scale through
  byte 376 and leaves trailing bytes untouched; Go `DefaultView3DDesc` keeps
  the current 396-byte explicit fields). Added internal `wy_window_desc_init`
  binding and tests for its legacy 72-byte output, current `DefaultWindowDesc`
  96-byte defaults, and `wy_window_create` accepting declared 72/zero legacy
  descriptors while ignoring out-of-layout invalid backdrop metadata. Added
  tests for legacy 36/zero vs current 64 `wy_window_get_metrics`, legacy
  104/zero vs current 112 `wy_context_get_info` with untouched trailing bytes,
  and platform adapter zero/392-byte legacy normalization vs 408-byte current
  descriptor capability validation. Extended the fake platform adapter with
  system-theme/poll routes to test high-contrast theme events disabling native
  backdrop to deterministic fallback and re-applying it on exit. Updated
  package docs, README and changelog; full gates run against the latest
  `libwenyi.dll` built from `747b135`.
- ABI sync with wenyi main `393ebdd` (issue #66): mirrored the 320-byte
  `wy_style` record with appended `transition_duration_ms` (300),
  `transition_delay_ms` (304), `transition_easing` (308),
  `transition_properties` (312) and `transition_flags` (316); added
  `StyleTransition*`/`StyleTransitionFlag*`/`StyleFlagOpacityExplicit`
  constants, `Style.Transition`, `TransitionDelay`,
  `TransitionIgnoreReducedMotion`, explicit opacity presence in
  `Style.Opacity`, native negative-zero gap default, and `StyleSnapshot`
  transition fields. Updated dependent layouts: `wy_canvas_desc` 328 bytes
  (`antialias` 324), `wy_view3d_desc` 396 bytes
  (camera/clear/msaa/depth/continuous/render_scale 324/384/388/389/390/392),
  `wy_data_provider` 64 bytes (`row_builder` 56), `wy_window_desc` 96 bytes
  (`backdrop` 68), `wy_window_metrics` 64 bytes (`backdrop` 36) and `wy_info`
  112 bytes (`window_backdrop_capabilities` 104). Added 28-byte
  `wy_window_backdrop_desc`/`wy_window_backdrop_state` mirrors, backdrop
  constants and `PlatformCapabilityWindowBackdrop`; public
  `WindowBackdropDesc`/`WindowBackdropState`, `WindowOptions.Backdrop`,
  `DefaultWindowBackdropDesc()`, `PlatformInfo.WindowBackdropCapabilities` and
  `WindowMetrics.Backdrop`. Added `DataProvider.RowBuilder`/
  `DataProviderInfo.RowBuilder` with a purego row callback that wraps the
  native row Box host as an `Element`; added `Element.SetRowStateStyles`/
  `RowStateStyles` (`PropRowStateStyles` 0x0507), `TypePopup` (30),
  `PopupPlacement*` constants, `NewPopup`/`NewPopupE`,
  `SetPlacement`/`Placement`, `SetOffsetX`/`OffsetX`, `SetOffsetY`/`OffsetY`
  and `OnOpened`/`OnClosed`/`OnShown`/`OnHidden`. Extended the ABI drift guard
  to 57 mirrored records and the new header constants. Tests cover transition
  midpoints/targets/delays, explicit-vs-inherited state opacity, List row
  builder rendering/recycling and row-vs-host state recipes, Popup placement/
  clamping/focus trap/Escape/OpenAt/lifecycle events, and fake-platform
  backdrop capabilities, fallback metrics, deterministic fallback capture
  pixels and invalid request rejection. Audited `3ebece5..393ebdd`: public
  headers changed only in `wenyi.h`/`wenyi.hpp`, `wenyi_components.h` and
  `wenyi_platform.h` (no new exported WY_API functions; the platform adapter
  appended backdrop callbacks and grew to 408 bytes, mirrored by test fake
  adapters; production Go does not register platform adapters). Full gates run
  against the latest `libwenyi.dll` built from `393ebdd`.
- ABI drift guard (issue #63): added tests that locate the wenyi checkout from
  `WENYI_ROOT`, `WENYI_LIBRARY` or a sibling `../wenyi` path and compare the Go
  binding against public sources: `TestWenyiLockedLayoutDrift` checks 55
  mirrored `internal/cabi` records against `abi/wenyi.api.lock.json` x64
  sizes, alignment, member offsets and extra fields; `TestWenyiHeaderConstantsDrift`
  parses `wenyi_components.h`/`wenyi.h` to verify all component event IDs
  (`WY_EVENT_LAYOUT_CHANGED` and lifecycle class), synced scrollbar/indicator
  properties `0x021B..0x022A` against both `internal/cabi` and exported
  `Property` constants, focus-visible state/event flag bits and font
  family/style constants. Added `TestScrollbarPropertyReset` covering
  `SetScrollbar*`/`Scrollbar*` and `ResetProperty` defaults on ScrollArea and
  ScrollBar (transparent track, neutral `#9E9E9E` thumb/hover/pressed, radius
  `-1`). Drift tests skip only when no wenyi checkout with public headers and
  lock metadata is available.
- ABI sync with wenyi main `3ebece5` (issue #62): mirrored the appended
  `wy_style` ambient shadow fields (`shadow_ambient_color` at offset 284,
  `shadow_ambient_offset_x` 288, `shadow_ambient_offset_y` 292,
  `shadow_ambient_blur` 296) for a 300-byte `Style` record; default ambient
  fields remain zero and disable the secondary shadow. Added
  `Style.ShadowAmbient(color, offsetX, offsetY, blur)` and exposed
  `ShadowAmbientColor`/`ShadowAmbientOffsetX`/`ShadowAmbientOffsetY`/
  `ShadowAmbientBlur` on `StyleSnapshot` from `ComputedStyle`/tree snapshots.
  Updated dependent layouts: `wy_canvas_desc` is 308 bytes (`antialias` at
  304) and `wy_view3d_desc` is 376 bytes (camera/clear/msaa/depth/continuous/
  render_scale at 304/364/368/369/370/372). Added layout, builder, computed
  snapshot, deterministic rendered primary/ambient/two-layer pixel, byte-equal
  alpha-0 disabled shadow and invalid negative/non-finite metadata tests. Full
  gates run against the latest `libwenyi.dll` built from `3ebece5`. Audited
  `4761320..3ebece5`: `wenyi_backend.h` also appends matching fields to
  `wy_backend_paint_state`/`wy_backend_layer`, but those backend records are
  not bound by go-wenyi; no other public header symbols changed.
- ABI sync with wenyi main `4761320` (issue #60): mirrored the expanded
  `wy_text_style` layout (112 bytes; `font_family[64]` at offset 40,
  `font_weight` at 104, `font_style` at 108) and `wy_text_style_init` default
  weight 400. Added `FontFamily`, `FontWeight`, `FontStyle`,
  `FontFamilyMax = 64` and `FontStyleNormal`/`Italic`/`Oblique` builder helpers
  with 63-byte truncation/NUL termination and native explicit-`Font` precedence.
  Mirrored `WY_EVENT_LAYOUT_CHANGED = 0x011B` as `EventLayoutChanged` and added
  `Element.OnLayoutChanged(func(Rect))` over the lifecycle class.
  `ComponentStateFocusVisible`/`Element.FocusVisible()` were already mirrored
  and are now covered with checkbox programmatic/pointer focus checks. Mirrored
  all new component properties (`0x021B..0x022A`) as `PropScrollbarTrackColor`
  .. `PropThumbSize` and added typed `Element` getters/setters: scrollbar
  track/thumb/hover/pressed colors and radius (shared `SetScrollbarThumbColor`
  dispatches between Term and ScrollArea/ScrollBar), `ControlSize` presets,
  indicator/track/thumb sizes and indicator/track/mark/thumb colors. Audited
  the public header diff `e840cd2..4761320`; no other public header fields or
  symbols changed. Deterministic tests cover text style size/offsets/defaults,
  font metadata builders/native validation/selection/render, all new property
  values/errors/round-trips, LayoutChanged emission/dedup/resize and focus
  visible state. Full gates run against the latest `libwenyi.dll`.
- ABI sync with wenyi main `e840cd2` (issue #58): mirrored the appended
  `wy_style.border_colors[4]` field in `internal/cabi.Style` (`SizeofStyle` now
  284; `border_colors` at offset 268) and updated all dependent public record
  layouts: `wy_canvas_desc` is 292 bytes (`antialias` at 288) and
  `wy_view3d_desc` is 360 bytes (camera/clear/msaa/depth/continuous/render_scale
  shifted to 288/348/352/353/354/356). Added `Style.BorderColorTop`,
  `BorderColorRight`, `BorderColorBottom` and `BorderColorLeft` matching
  `wy_style.border_colors` top/right/bottom/left order, preserving `BorderColor`
  fallback when a side color has alpha 0, and exposed `BorderColors` on
  `StyleSnapshot`. Mirrored `WY_EVENT_INDETERMINATE_CHANGED = 0x011A` as
  `EventIndeterminateChanged`, added `Element.OnIndeterminateChange`, and
  mirrored `WY_COMPONENT_EVENT_FLAG_FOCUS_VISIBLE = 1u << 3` as
  `EventFlagFocusVisible` plus `Event.FocusVisible()`. The only other public
  header delta from `ec7bd37..e840cd2` was the `WY_PROP_ICON` comment (`PropIcon`
  was already exposed) and the `wy_a11y_action`/focus traversal tier from issue
  #54. Deterministic tests cover style sizes/offsets/defaults, `SetStyle`,
  `ComputedStyle` and rendered mixed/fallback border pixels, FocusVisible event
  flag decoding for programmatic/pointer/modality/Tab focus, and Checkbox /
  ProgressBar indeterminate events including dedup and Checkbox mixed a11y
  value. Full gates run against the latest `libwenyi.dll`.
- Context focus traversal and accessibility actions (issue #54): bound
  `wy_context_focus_next` and `wy_context_a11y_action` through purego and added
  `(*App).FocusNext(direction int32) error` plus `(*App).A11yAction(node
  *Element, action A11yAction, value any) error`. Mirror `wy_a11y_action` as
  `A11yActionFocus`/`Activate`/`Increment`/`Decrement`/`SetValue`; zero
  direction, unknown actions, unsupported value types and non-finite values
  return structured `StatusInvalidArgument` errors before native dispatch;
  nil/foreign/stale node handles and closed/nil Apps return
  `StatusInvalidHandle`, and off-owner-thread calls return `StatusWrongThread`.
  `A11yAction` runs in the node's scene context, accepts nil or numeric payloads
  converted to finite float32 values, dispatches synchronously and records
  `WY_EVENT_A11Y_ACTION`. Tests cover forward/backward traversal, focus and
  activation callbacks with the accessibility source payload, range increment/
  decrement/set-value updates, and all invalid/stale/foreign/off-thread/closed
  paths; existing element-level `FocusNext`/`FocusPrev` action helpers remain
  compatible. Documentation and changelog updated.
- Fresh system theme queries (issue #53): bound `wy_context_get_system_theme`
  and added `(*App).SystemTheme() (SystemTheme, error)` returning the existing
  `SystemTheme` value type used by `PlatformInfo()`. Mirrored `wy_color_scheme`
  as `ColorSchemeUnknown`/`Light`/`Dark` and `WY_SYSTEM_THEME_*` as
  `SystemThemeHighContrast`/`ReducedMotion`/`SystemColors`; documented that
  `PlatformInfo().SystemTheme` is the last observed `wy_info` snapshot while
  `App.SystemTheme` refreshes the adapter route on demand. Headless or
  unsupported adapters return structured `StatusUnsupported`, closed/nil Apps
  return `StatusInvalidHandle`, and off-owner-thread calls return
  `StatusWrongThread`. Layout tests now check every `wy_system_theme` field
  offset, and tests cover the headless/error paths plus a deterministic fake
  platform adapter (repeated refreshes, colors/flags, service capability,
  snapshot updates and callback-failure mapping).
- Memory-backed font loading (issue #52): added `(*App).LoadFontBytes(data
  []byte) (Font, error)` wrapping the existing public `wy_font_load` call for
  TTF/OTF assets embedded in Go binaries. The native core copies the borrowed
  bytes during the call, so slices may be reused immediately; loaded fonts stay
  App-owned and are released by `App.Close`, and `LoadFontFile` behavior is
  unchanged. Empty or invalid input returns structured `StatusInvalidArgument`
  errors with native context text, closed/nil Apps return `StatusInvalidHandle`,
  and off-owner-thread calls return `StatusWrongThread`. Tests cover valid
  font bytes, invalid/empty/nil input, slice-mutation isolation,
  `TextStyle.Font`/`Element.SetTextStyle` rendering commits, wrong-thread calls
  and post-close behavior. Documentation distinguishes the memory-backed
  wrapper from `LoadFontFile`.
- View3D type 26 and MediaView type 29 bindings (issue #50): bound all 18
  public `wy3d_*` resource-tier symbols (`wy3d_version`, `wy3d_capabilities`,
  camera/mesh/material/instance/view3d descriptor initializers, mesh/material/
  instance create/destroy/validate and instance set/get transform) through
  purego; mirrored `wy_camera` (60 bytes), `wy_vertex` (32),
  `wy_mesh_desc` (40), `wy_material_desc` (32), `wy_instance_desc` (88),
  `wy_view3d_desc` (344), `wy_component_view3d_pick` (72) and
  `wy_component_media_backend` (136) with all sizes/offsets checked in
  `layout_test.go`; mirrored View3D/MediaView type, property, event, action,
  query, capability, pick-hit, projection, material-model and media-state
  constants. Added `Camera`, `Vertex`, `MeshDesc`, `MaterialDesc`,
  `InstanceDesc`, `View3DDesc`, `View3DPick`, `Projection`, `MaterialModel`,
  `DefaultCamera`, `DefaultMaterialDesc`, `DefaultInstanceDesc`,
  `DefaultView3DDesc`, `View3DVersion`, `View3DCapabilities`,
  `App.NewMesh`/`NewMaterial`/`NewInstance` and owning `Mesh`/`Material`/
  `Instance` wrappers (`Valid`, `Handle`, `Validate`, idempotent/nil-safe
  `Destroy`, `Instance.SetTransform`/`Transform`) with owner-thread, stale,
  foreign-App and post-`App.Close` rules; added `NewView3D`/`NewView3DE`/
  `NewView3DWithDesc` and typed `Element` camera/projection/clear-color/MSAA/
  depth/picking/render-scale/continuous/instance/repaint/pick/query/event
  helpers (`OnView3DCameraChanged`, `OnView3DTransformChanged`,
  `OnView3DPicked`) and tree kind `"view3d"`. Added `MediaState`,
  `MediaBackendInfo`, `NewMediaView`/`NewMediaViewE`, typed MediaView property,
  action, query and event helpers (`MediaSource`, state/position/duration/
  volume/muted/loop/autoplay/rate/controls, stream flags/size/title/error/
  buffering/backend availability, explicit local colors/control height,
  play/pause/stop/toggle/seek/seek-relative/volume/mute actions, query and
  backend snapshots, all seven media event subscriptions) and tree kind
  `"media_view"`. No codec/audio backend or media-core plugin export is bound;
  libwenyi loads the optional external core, and missing cores preserve
  structured `StatusUnsupported` errors and backend-unavailable events.
  Deterministic headless tests cover View3D resources/props/events/software
  render pixels/pick, MediaView unavailable-core fallback/validation/resets and
  fixture-core playback/frames/state/controls/events/queries, plus updated ABI
  feature/registry expectations for the now-live 3D tier. No theme or
  package-global media/3D state was added.
- ABI check, content registry and error-domain helpers (issue #35): bound
  `wy_abi_check`, `wy_abi_supports`, `wy_abi_build_id`, `wy_abi_lock_hash`,
  `wy_error_domain_name`, `wy_registry_count`, `wy_registry_at` and
  `wy_registry_get` through purego; mirrored `wy_abi_request` (64 bytes),
  `wy_abi_report` (72 bytes) and `wy_metadata` (112 bytes) with all field
  offsets checked in `layout_test.go`, the `WY_FEATURE_*`, `WY_DOMAIN_*`,
  `WY_REGISTRY_*` and `WY_META_FLAG_*` constants and `WY_ABI_FEATURE_LEVEL`.
  Added `ABIRequest`, `ABIReport`, `ABIFeature`, `ABIFeature*` constants,
  `CheckABI`, `SupportsABI`, `ABIBuildID`, `ABILockHash`, `RegistryKind`,
  `RegistryType`..`RegistryDomain`, `MetaFlag*`, `RegistryMetadata`,
  `RegistryCount`, `RegistryAt`, `RegistryGet`, `Domain*` constants and
  `ErrorDomainName`. Borrowed native strings (build ID, lock hash, registry
  names/descriptions and domain names) are copied before returning;
  `QueryABIInfo` remains available as the canonical identity snapshot.
  Deterministic real-library and copy-isolation tests cover ABI layout offsets,
  matching/newer-version/feature-mismatch checks, feature support, identity
  strings, registry count/at/get for global and type-scoped kinds, borrowed
  string copy isolation, domain name mapping including unknown domains and
  invalid argument/not-found paths. No theme or package-global state was added.
- Standalone surface presentation bindings (issue #34): bound
  `wy_surface_desc_init`, `wy_surface_create`, `wy_surface_create_ex`,
  `wy_surface_destroy`, `wy_surface_resize`, `wy_surface_get_present_mode`,
  `wy_surface_query_present_mode` and `wy_present` through purego; mirrored
  `wy_surface_desc` (40 bytes, all field offsets checked in `layout_test.go`)
  and reused the existing `wy_present_mode` constants
  (`PresentModeDefault`/`VSync`/`Mailbox`/`Immediate`). Added `SurfaceDesc`,
  `App.NewSurface(SurfaceDesc)`, and `Surface` with owner-thread `Resize`,
  `Present`, `PresentMode`, `QueryPresentMode`, `Valid` and idempotent `Close`;
  `App.Close` destroys remaining surfaces before context teardown.
  Deterministic headless, fake-platform-adapter and API-spy tests cover ABI
  layout/defaults, exact descriptor marshaling, inherited and explicit present
  modes, context resize and present statistics, `StatusUnsupported` for
  headless/no-software/unsupported-mode creation and adapter present failure,
  unsupported present-mode queries as `(false, nil)`, invalid/closed/nil/
  wrong-thread handles, post-`App.Close` safety and per-App isolation. No theme
  or package-global surface state was added.
- 2D property animation bindings (issue #33): bound `wy_animation_create`,
  `wy_animation_destroy`, `wy_animation_get_info`, `wy_animation_play`,
  `wy_animation_pause`, `wy_animation_stop` and `wy_animation_seek` through
  purego; mirrored `wy_animation_key` (168 bytes), `wy_animation_desc` (88
  bytes) and `wy_animation_info` (40 bytes) with all field offsets and
  `WY_ANIMATION_*_MIN_SIZE` parity checked in `layout_test.go`; mirrored
  `WY_EASING_*`, `WY_ANIMATION_STATE_*`, `WY_ANIMATION_DIRECTION_*` and
  `WY_ANIMATION_FILL_*`. Added `Easing`, `AnimationState`,
  `AnimationDirection`, `AnimationFill`, `AnimationKey`, `AnimationDesc`,
  `AnimationInfo` and `Animation`, plus `App.NewAnimation(AnimationDesc)`,
  `Animation.Play`/`Pause`/`Stop`/`Seek`/`Info`/`Valid`/`Handle`/idempotent
  `Close`, explicit `App.Frame(dt)` frame stepping over `wy_context_frame`,
  headless `Window.Run` frame advancement and typed
  `Element.OnAnimationCompleted(func(animation uint64))` over
  `WY_COMPONENT_EVENT_ANIMATION_COMPLETED`. Descriptor/target/thread validation
  returns structured errors before native calls where possible; target
  destruction invalidation, stale/closed/nil handles, callback reentrancy
  (`StatusReentrant` on animation destroy) and post-`App.Close` safety are
  covered by deterministic headless tests for opacity/color properties, delay,
  iterations, alternate direction, easing, seek clamping, stop/reset and
  completion payloads. The public headers define no
  `InitializeAnimation`/`PendingAnimation` hooks, so none were invented. No
  theme or package-global animation state was added.
- Component batch properties, reset, state-style getter and List data-provider
  bindings (issue #32): bound `wy_component_set_many`, `wy_component_get_many`,
  `wy_component_reset`, `wy_component_get_state_style`,
  `wy_component_set_data_provider`, `wy_component_get_data_provider` and
  `wy_component_notify_data` through purego; added `wy_data_count_fn`/
  `wy_data_item_fn`/`wy_data_text_fn` callback thunks and `DataItemMinSize`/
  `DataProviderMinSize` (`wy_data_item` 72 / `wy_data_provider` 56 bytes with
  all field offsets checked in `layout_test.go`), plus mirrored
  `PropDataProvider`/`PropOverscan`/`PropRecycle`/`PropVariableHeight` and
  `QueryDataProvider`. Added `Element.SetMany` (sorted `wy_prop` batch with
  copy-kept strings/opaque payloads and native all-entry validation),
  `Element.GetMany` (ordered values with safe string copying, including
  multi-string batches), `Element.ResetProperty` (single property or
  `Property(0)` whole-component reset) and `Element.StateStyle` (raw
  `wy_component_get_state_style`). Added `DataProvider`/`DataProviderInfo` and
  `Element.SetDataProvider`/`SetDataProviderFuncs`/`GetDataProvider`/
  `HasDataProvider`/`NotifyDataChanged`/`NotifyDataRange` over the existing
  `SetDataItems`/`NotifyData`/`ClearDataProvider` provider registry, with
  panic-contained callbacks, pinned callback string buffers, provider
  replacement and cleanup on `ClearDataProvider`, `Destroy`, `Window.Close`
  and `App.Close`. Deterministic headless tests cover ABI layout/constants,
  batch set/get/reset and atomic validation errors, state-style getter,
  count/item/text callbacks, notify/range validation, replacement/clear,
  independent List/ContextMenu providers, lifetime cleanup, stale/invalid/
  wrong-thread handles and panic containment. No theme or package-global
  component state was added.
- In-memory image capture/image access and extended tree dump bindings (issue
  #31): bound `wy_context_capture`, `wy_window_capture`, `wy_image_data`,
  `wy_image_save_bmp`, `wy_image_release`, `wy_image_diff_json`,
  `wy_context_dump_tree_ex` and `wy_window_dump_tree_ex` through purego;
  mirrored `wy_tree_dump_desc` (48 bytes, all field offsets checked in
  `layout_test.go`), `WY_TREE_DUMP_PRETTY`/`WY_TREE_DUMP_SUMMARY`
  (`TreeDumpPretty`/`TreeDumpSummary`) and `wy_node_kind`
  (`NodeKindBox`/`Text`/`Canvas`/`Image`/`View3D`). Added `CapturedImage`
  (named to preserve the existing `Image` scene-node type) with
  `App.CaptureImage`, `Window.CaptureImage`, `Data` (copied row-major RGBA8
  pixels plus width/height/stride; no borrowed pointer escapes), `SaveBMP`,
  idempotent `Close` over `wy_image_release`, metadata getters and safe
  stale/nil behavior, plus `DiffImages(before, after, tolerance uint8)`
  returning the `wy_image_diff_json` schema-1 document. Added
  `TreeDumpOptions` and `App.DumpTreeEx`/`Window.DumpTreeEx` for pretty,
  summary, subtree, debug-name/prefix, kind-mask and indent options with
  Go-side argument validation and structured invalid/stale/wrong-thread
  errors. Deterministic headless and fake-native tests cover ABI layout,
  capture pixels/stride/BMP save/diff/tolerance/size-mismatch, copy isolation,
  release/double-close and post-App.Close safety, extended dump filters/modes,
  and invalid/closed/nil/off-thread paths. No theme or package-global state
  was added.
- Text measurement and caret geometry bindings (issue #30): bound
  `wy_text_measure`, `wy_text_offset_at` and `wy_text_caret_at` through purego;
  mirrored `wy_text_metrics` (36 bytes) and `wy_text_caret` (24 bytes) with
  full size/offset checks in `layout_test.go`, `WY_TEXT_METRICS_MIN_SIZE`
  layout parity and the explicit wrap mode values (`WrapNone` = 0, `WrapWord` =
  1, `WrapCharacter` = 2). Added `TextMetrics`, `TextCaret`, `WrapMode`,
  `App.MeasureText`, `App.TextCaretAt` and `App.TextOffsetAt` with explicit
  UTF-8 byte lengths, style normalization, finite/non-negative width and
  finite-coordinate/wrap validation, structured errors and no native call on
  rejected arguments. Deterministic headless tests cover metrics, line
  height/baseline parity, empty/multiline/wrapped text, style wrap override,
  UTF-8 multibyte clamping and caret/offset round-trips, exact argument
  marshaling and invalid/wrong-thread/closed/nil handle paths. No theme or
  package-global state was added.
- Advanced Canvas draw bindings (issue #29): bound
  `wy_canvas_set_transform`, `wy_canvas_concat_transform`,
  `wy_canvas_set_blend`, `wy_canvas_set_blur`, `wy_canvas_set_shadow`,
  `wy_canvas_fill_gradient` and `wy_canvas_draw_image_nine` through purego;
  mirrored `wy_gradient_stop` (8 bytes) and `wy_gradient` (56 bytes) with full
  size/offset checks in `layout_test.go`, `WY_GRADIENT_*` type/spread
  constants, `wy_blend_mode` and `wy_fill_rule` constants. Added `Point`,
  `BlendMode` (`BlendSrcOver`, `BlendPlus`, `BlendMultiply`, `BlendScreen`,
  `BlendOverlay`), `FillRule` (`FillNonZero`, `FillEvenOdd`), `GradientType`,
  `GradientSpread`, `GradientStop`, `Gradient` and `CanvasDraw` methods
  `SetTransform`, `ConcatTransform`, `SetBlend`, `SetBlur`, `SetShadow`,
  `FillGradient` and `DrawImageNine` (four-value top/right/bottom/left
  insets). Arguments and texture/filter handles are validated with structured
  `StatusInvalidArgument` errors that preserve the first error and skip the
  native call; the core retains all drawing, gradient, blend, blur, shadow and
  nine-patch behavior with no Go runtime logic, theme or package-global state.
  Deterministic tests cover ABI layout/constants, exact argument marshaling,
  headless gradient/nine-slice/transform/blend/blur/shadow rendering,
  invalid/foreign/released/stale cases, and update README/package docs.
- Context/window stats, damage rects, window list, clipboard text and raw
  hit-test bindings (issue #28): bound `wy_context_get_frame_stats`,
  `wy_window_get_frame_stats`, `wy_context_get_present_stats`,
  `wy_window_get_present_stats`, `wy_context_get_damage_rects`,
  `wy_window_get_damage_rects`, `wy_context_get_window_count`,
  `wy_context_get_window`, `wy_context_clipboard_read_text`,
  `wy_context_clipboard_write_text` and `wy_context_hit_test` through purego;
  mirrored `wy_frame_stats` (152 bytes) and `wy_present_stats` (336 bytes) with
  full offset checks in `layout_test.go` and `WY_TIMING_CAP_*` constants
  (`TimingCap*`). Added `FrameStats`/`PresentStats` and `App`/`Window`
  `FrameStats()`, `PresentStats()` and `DamageRects()` (two-call count/copy
  query with retry/empty handling and fresh Go rect slices),
  `App.WindowCount()`/`App.Windows()` (context-side native window enumeration
  mapped to existing `NewWindow` wrappers; headless scene window wrappers for
  headless Apps), `App.ClipboardReadText()`/`ClipboardWriteText(string)`
  (copied UTF-8 text with `wy_buffer` release, empty/NUL/unsupported handling)
  and `Window.HitTest(x, y)` (raw hit test returning a validated non-owning
  `*Element` or nil on miss). Deterministic headless and fake-platform tests
  cover ABI layout, timing constants, stats conversions, damage-rect copying,
  window enumeration, clipboard success/error/release paths, hit-test
  hit/miss/coordinate validation, wrong-thread/closed/nil handles and
  unsupported routes.
- Window control, zoom, display and present-mode bindings (issue #27): bound
  `wy_window_minimize`, `wy_window_maximize`, `wy_window_restore`,
  `wy_window_resize`, `wy_window_focus`, `wy_window_raise`,
  `wy_window_set_cursor`, `wy_window_set_pointer_capture`,
  `wy_window_set_a11y_enabled`, `wy_window_set_parent`, `wy_window_set_modal`,
  `wy_context_resize`, `wy_context_get_page_zoom`, `wy_context_set_page_zoom`,
  `wy_context_get_pinch_zoom`, `wy_context_set_pinch_zoom`,
  `wy_window_set_page_zoom`, `wy_window_set_pinch_zoom`,
  `wy_context_get_display_count`, `wy_context_get_display_info`,
  `wy_window_get_display`, `wy_window_get_scale_info`,
  `wy_window_get_present_mode` and `wy_window_query_present_mode` through
  purego, and mirrored `wy_display_info` (48 bytes, offsets checked in
  `layout_test.go`), `wy_present_mode` (`PresentModeDefault`/`VSync`/`Mailbox`/
  `Immediate`), `WY_WINDOW_DISPLAY_PRIMARY` (`WindowDisplayPrimary`) and the
  existing `wy_cursor_shape` constants. Added `Window.Minimize`, `Maximize`,
  `Restore`, `Resize`, `Focus`, `Raise`, `SetCursor`, `SetPointerCapture`,
  `SetA11yEnabled`, `SetParent(parent, modal)` and `SetModal`; `App.Resize`,
  page/pinch zoom accessors/setters on `App` and `Window`; `DisplayInfo`,
  `ScaleInfo`, `WindowDisplayPrimary`, `App.DisplayCount`, `App.DisplayInfo`,
  `Window.DisplayInfo`, `App.ScaleInfo` and `Window.ScaleInfo`;
  `Window.PresentMode()` and `Window.QueryPresentMode(mode)`; and
  `AppOptions.PresentMode`/`WindowOptions.PresentMode` for mode selection.
  Headless/unsupported routes return structured `StatusUnsupported`, stale or
  nil handles return `StatusInvalidHandle`, native validation statuses
  (`StatusInvalidArgument`, `StatusInvalidState`, `StatusUnsupported`) are
  preserved, and deterministic headless plus fake-platform-adapter tests cover
  controls, parent/modal transitions, zoom reflow/pinch/scale state, display
  enumeration/info, present-mode negotiation/query and adapter failures.
- Custom chrome / self-drawn titlebar bindings (issue #26): mirrored
  `wy_window_chrome_metrics` (20 bytes, offsets checked in `layout_test.go`),
  `wy_window_chrome_region` (`ChromeRegionClient`/`Drag`/`Minimize`/`Maximize`/
  `Close`/`Resize*`), `WY_TITLEBAR_BUTTON_*` (`TitlebarButtonMinimize`/
  `Maximize`/`Close`) and bound `wy_window_set_custom_chrome`,
  `wy_window_get_custom_chrome`, `wy_window_chrome_metrics_init`,
  `wy_window_set_chrome_metrics`, `wy_window_hit_test_chrome`,
  `wy_window_begin_drag` and `wy_window_show_system_menu` through purego.
  Added `ChromeMetrics` with `NewChromeMetrics()` native defaults (36 px
  titlebar, 46 px caption buttons, 6 px resize border) and `Window`
  methods `SetCustomChrome`, `CustomChrome`, `SetChromeMetrics`,
  `HitTestChrome`, `BeginDrag` and `ShowSystemMenu`. Headless/closed/nil
  windows return structured `StatusUnsupported`/`StatusInvalidHandle` errors,
  unsupported adapters surface native `WY_ERR_UNSUPPORTED`, and deterministic
  fake-platform-adapter tests cover success paths, hit-test regions, invalid
  metrics/coordinates and adapter failures. No theme or package-global chrome
  state was added.
- Framework text selection/copy and ContextMenu support (wenyi issue #29 / PR
  #31): mirrored `WY_POINTER_BUTTON_LEFT/MIDDLE/RIGHT`,
  `WY_TYPE_CONTEXT_MENU = 28`, `WY_PROP_SELECTABLE`, `WY_PROP_CONTEXT_MENU`,
  `WY_ACTION_OPEN_AT`, `WY_A11Y_ROLE_MENU/MENU_ITEM` and
  `WY_DATA_ITEM_FLAG_DISABLED/SEPARATOR` in `internal/cabi` and `pkg/wenyi`
  with ABI layout checks for `wy_data_item` (72) and `wy_data_provider` (56).
  Added selectable Text helpers (`SetSelectable`, `Selectable`, `Copy`,
  `SelectionStart`/`SelectionEnd`, `SetSelectionRange`, `Focusable`),
  `NewContextMenu`/`NewContextMenuE`, `OpenAt`, `Close`, `AttachTo`,
  `SetContextMenu`/`ContextMenuHandle`/`ContextMenu`, provider-backed
  `SetDataItems`/`NotifyData`/`ClearDataProvider` (disabled and separator rows
  with per-item height/A11y name), `ItemText`/`ItemRect`/`ItemHandle` queries,
  ContextMenu tree kind `"context_menu"` and deterministic headless tests for
  drag selection, Ctrl+A/C, Copy/Select All default menu, custom ContextMenu
  open/attach/disabled/separator/activation/dismissal events, stale/invalid
  handles and isolated per-menu state. No theme or package-global component
  state was added.
- Built-in Term component (type 27): mirrored `WY_TYPE_TERM`, `WY_EVENT_CLASS_TERM`,
  `WY_COMPONENT_EVENT_TERM_*`, `WY_PROP_TERM_*`, `WY_ACTION_CLEAR_SELECTION`,
  `WY_ACTION_TERM_*`, `WY_QUERY_TERM_*`, cell/row/metrics/selection/search/link
  flags and `wy_component_term_*` record layouts in `internal/cabi` with ABI
  size/offset tests. Added `NewTerm`/`NewTermE`, typed `*Element` Term
  actions, property accessors, query methods (`CellAt`, `RowAt`/`RowText`,
  `TermMetrics`, `Selection`, `SelectedText`, `SearchMatches`, `Links`,
  `LinkAt`, `AccessibilityLines`, `AccessibilityCells`, `PaletteColor`) that
  copy borrowed callback-scoped text/data into Go values, typed event
  subscriptions (`OnTermOutput`, `OnTermTitleChanged`, `OnTermBell`,
  `OnTermClipboard`, `OnTermResize`, `OnTermLinkActivated`,
  `OnTermSearchChanged`), Term tree kind `"term"`, and deterministic headless
  tests for ANSI output, grid/metrics, selection, search, palette, links,
  scrollback/modes, events, local per-element state and invalid/stale handles.
  No theme or package-global component state was added.
- Component tree queries and typed snapshots: `Element.Children`, `Parent`,
  `Bounds`, `ComputedStyle` (`StyleSnapshot`/`StyleLength`/`LengthKind`),
  `StyleState`, `State`, `A11y` (`A11yInfo` and `A11yFlag*` constants), `Slots`,
  and safe `Wrap` constructors on `Element`/`Window` over the public
  `wy_component_query` surface; `Window.TreeSnapshot` returns typed
  `TreeSnapshot`/`TreeNode` values with `FindByID`, `FindByDebugName`,
  `FindByPath` and `PrettyJSON`, built from public component queries without
  parsing `DumpTree` JSON. `StyleState` calls `WY_QUERY_STYLE_STATE` directly
  and now returns the applied normal/hover/pressed/disabled/focus/selected/
  error state (wenyi #25 / PR #26 added the id to the generated common query
  contract). Added tests and docs.
- Deterministic input injection: exported `Window.InjectText` and
  `Window.InjectWheel`; added `Window.InjectTextEditing`,
  `Window.InjectTextCandidates` (binding `wy_context_inject_text_editing` and
  `wy_context_inject_text_candidates`), `Window.InjectFileDrop` and
  `Window.InjectPointerEvent(PointerInjection)` with owner-thread checks,
  structured errors, NUL/candidate/path validation, `PointerCancel` and
  documented focus/event ordering. `InjectPointerEvent` binds the additive
  `wy_context_inject_pointer_ex` (wenyi #25 / PR #26) and now supports
  touch/pen/unknown pointer types, non-negative multi-pointer IDs and
  normalized 0..1 pressure with structured `StatusInvalidArgument` validation;
  the legacy `InjectPointer` remains the mouse/pointer-ID 0/pressure 0
  shorthand and non-primary `button` values are forwarded unchanged.
- Diagnostics tier bindings: `internal/cabi` now binds the public
  `wenyi_diagnostics.h` symbols and records (`wy_automation_query_desc`,
  `wy_diff_desc`, `wy_diag_crash_info`), and `pkg/wenyi` exposes owner-thread,
  structured-error wrappers for display-list/a11y/event/font dumps, debug
  flags/overlays, core/runtime snapshots, hit-test, semantic automation
  query/invoke (`Action` constants), debug control commands, replay
  (JSONL/file), context/runtime waits including predicate waits, redaction
  mode and value sensitivity, JSON/BMP diff, native stack/error context,
  diagnostic bundles and crash context/handler install/uninstall. Context
  error lookup now ignores stale native error records whose status differs
  from the current call status.
- `Window.Run` now presents frames committed inside event callbacks or before
  the loop starts (`Window.Commit`/`WindowFrame` mark a pending frame cleared by
  successful `Present`). Previously the commit cleared core dirty flags so
  `Run` skipped `Present` until an unrelated event occurred, causing visible
  input lag; failed presents now stay pending for retry.
- System shell icons: `LoadSystemIcon(SystemIconKind)` returns
  `SystemIcon{Width, Height, Pixels}` RGBA8 straight-alpha pixels for
  `SystemIconFile` (one generic file icon, no extension classification) and
  `SystemIconFolder` (Windows folder icon with tab), decoded from
  `SHGetFileInfoW` + `GetIconInfo` + `GetDIBits` with mask fallback and all GDI
  handles freed. Pure Go (`CGO_ENABLED=0`); non-Windows returns
  `StatusUnsupported` and invalid kinds return `StatusInvalidArgument`.
- Textures and images: `(*App).NewTexture(TextureDesc)` / `(*Texture).Release`
  wrap `wy_texture_create`/`wy_texture_release` with RGBA8 UNORM/sRGB formats,
  stride/pixel validation, idempotent release and owner-thread errors;
  `NewImage(parent, texture, ImageOptions{Style, Source, Fit})` wraps
  `wy_image_node_create`/`wy_node_set_style`/`wy_node_destroy` with
  `ImageFitStretch`/`Contain`/`Cover` and `SetStyle`/`SetVisible`/`Destroy`;
  and `(*CanvasDraw).DrawImage(texture, dst, src, tint, filter)` wraps
  `wy_canvas_draw_image` with nearest/linear filtering and structured validation
  errors.
- Callback-safe close/quit: `(*Window).RequestClose()` wraps
  `wy_window_request_close` (queues `WY_WINDOW_EVENT_CLOSE_REQUESTED` so
  `Window.Run` stops normally), `(*App).RequestQuit()` wraps
  `wy_context_request_quit`, and `(*App).ShouldQuit()` reports the shared quit
  flag. `Window.Run` now observes quit requests made from callbacks and returns
  without requiring `Window.Close` inside the loop. Structured
  `StatusInvalidHandle`/`StatusUnsupported` errors and callback-safe sequence
  documentation are included.
- Native folder selection: `(*Window).ChooseFolder(FolderDialogOptions)`
  uses Windows `IFileOpenDialog` with `FOS_PICKFOLDERS`, title/default-folder
  options, cancellation as `("", nil)`, structured errors, and a non-Windows
  `StatusUnsupported` stub (no cgo).
- Shell-open helper: `OpenWithDefaultApp(path string) error` (Windows
  `ShellExecuteW` "open" verb with no cgo; non-Windows returns
  `StatusUnsupported`) for opening extracted archive entries with the OS
  default application.
- Input secure flag wrappers: `Element.SetSecure(bool)` and
  `Element.Secure()` map `WY_PROP_SECURE` for masked password fields.
- Native file-dialog wrappers in `pkg/wenyi`: `Window.OpenFileDialog` and
  `Window.SaveFileDialog` with `FileDialogOptions`, `DialogFilter` and an
  owner-thread async `FileDialogCallback` (one pending dialog per window,
  copied paths, cancellation/error mapping, headless `StatusUnsupported`,
  cleanup on completion/close and callback panic containment), plus synchronous
  `Window.ShowMessageDialog` with `MessageDialogOptions` and
  `MessageDialogFlags`.
- File-drop events: `Event.Paths` and `Event.DroppedText` decode
  `WY_EVENT_FILE_DROP` payloads, `Window.OnFileDrop` subscribes the window root
  once per drop, and `EventPhase*` constants expose the component event
  propagation phases.

## [0.1.0] - 2026-12-19

Initial release line of the Go binding.

### Go binding

- Pure-Go `github.com/dingtongbin/go-wenyi/pkg/wenyi` host over the public wenyi C ABI
  tiers (`wenyi.h`, `wenyi_components.h`, `wenyi_app.h`,
  `wenyi_diagnostics.h`) using `purego` v0.11.3 with `CGO_ENABLED=0` desktop
  builds.
- Typed value/style builders, `App`/`Window` lifecycle, 25 base component
  constructors and convenience methods, Canvas recording, event subscriptions,
  tree dumps and BMP captures.
- Coarse application-runtime facade: AppStore slices/transactions/selectors/
  bindings, runtime component definitions/instances/effects/slots/reconcile,
  pages/router/loaders/view state, window registry, typed messages/request-reply
  and owner-thread tasks/timers.
- Optional `config` service (validated layered configuration over native
  AppStore) and `i18n` service (locale resolution, catalogs, plurals and
  formatting over native AppStore).
- Native library loading/resolution for Windows amd64 and partial Android
  Go-side harness support; exact Go/C layout tests and no-cgo checks.
- `examples/showcase` desktop capability probe with paced visible frame loop,
  scrollable sections and deterministic headless captures.
