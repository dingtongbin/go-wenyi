// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"
	"runtime"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// Layout constants for the showcase shell and example grid. They are plain
// layout rules (not theme tokens): one 32px control height, a 96px label
// column, 16px panel gutters/padding, and a 24px content inset. Specialized
// controls keep their native proportions: a 28px Range, a 12px ProgressBar,
// 22px Badge/Spinner, 24px List rows, a 120px nested ScrollArea viewport and a
// 96px Canvas box.
const (
	contentPadH         float32 = 24
	contentPadTop       float32 = 20
	contentPadBottom    float32 = 40
	sectionGap          float32 = 20
	gridGap             float32 = 16
	panelPadding        float32 = 16
	panelBorder         float32 = 1
	panelGap            float32 = 10
	panelDemoGap        float32 = 10
	rowGap              float32 = 10
	labelColumnWidth    float32 = 96
	controlHeight       float32 = 32
	iconButtonSize      float32 = 32
	statusHeight        float32 = 18
	rowLabelInsetTop    float32 = 7
	sectionTitleHeight  float32 = 22
	sectionDescHeight   float32 = 30
	panelTitleHeight    float32 = 20
	panelPurposeHeight  float32 = 30
	listHeight          float32 = 122
	listItemHeight      float32 = 24
	scrollViewport      float32 = 120
	canvasHeight        float32 = 96
	appBarWideHeight    float32 = 70
	appBarCompactHeight float32 = 94
	appBarWideMinWidth  float32 = 940
	twoColumnMinWidth   float32 = 1000
)

// showcaseOptions carries the launch-time dimensions and renderer label used
// to build the responsive shell. buildShowcase fills defaults for tests.
type showcaseOptions struct {
	Width    int
	Height   int
	Renderer string
}

// layoutMetrics is the build-time result of the responsive shell rules:
// width < 1000 uses one content column (two columns at >= 1000), and width
// < 940 uses the compact three-row app bar (two rows at >= 940). Panels are
// pixel-exact grid cells to avoid percentage-width intrinsic-measurement drift.
type layoutMetrics struct {
	width           float32
	height          float32
	compactHeader   bool
	columns         int
	contentWidth    float32
	cellWidth       float32
	panelInnerWidth float32
	controlWidth    float32
}

func computeLayoutMetrics(width, height float32) layoutMetrics {
	if width <= 0 {
		width = 1040
	}
	if height <= 0 {
		height = 820
	}
	columns := 1
	if width >= twoColumnMinWidth {
		columns = 2
	}
	contentWidth := width - 2*contentPadH
	if contentWidth < 200 {
		contentWidth = 200
	}
	cellWidth := contentWidth
	if columns > 1 {
		cellWidth = (contentWidth - gridGap*float32(columns-1)) / float32(columns)
	}
	panelInner := cellWidth - 2*panelPadding - 2*panelBorder
	if panelInner < 120 {
		panelInner = 120
	}
	controlWidth := panelInner - labelColumnWidth - rowGap
	if controlWidth < 80 {
		controlWidth = 80
	}
	return layoutMetrics{
		width:           width,
		height:          height,
		compactHeader:   width < appBarWideMinWidth,
		columns:         columns,
		contentWidth:    contentWidth,
		cellWidth:       cellWidth,
		panelInnerWidth: panelInner,
		controlWidth:    controlWidth,
	}
}

// sectionSpec is the single ordered information architecture for the showcase.
// Tests use it to verify every named section and its panels are rendered.
type sectionSpec struct {
	ID          string
	Title       string
	Description string
}

var showcaseSections = []sectionSpec{
	{
		ID:          "actions",
		Title:       "Actions & feedback",
		Description: "Button and icon-button events, disabled switching and feedback indicators.",
	},
	{
		ID:          "text",
		Title:       "Text & inputs",
		Description: "Single-line Input and multi-line TextArea controls with live text events.",
	},
	{
		ID:          "selection",
		Title:       "Selection & range",
		Description: "Checkbox, Radio and Toggle state, plus a Range that drives the ProgressBar.",
	},
	{
		ID:          "collections",
		Title:       "Lists & scrolling",
		Description: "Virtualized List selection, nested ScrollArea scrolling and a unified-default ScrollBar.",
	},
	{
		ID:          "canvas",
		Title:       "Canvas & overlays",
		Description: "Retained Canvas display list plus Modal, Notification and Tooltip overlays.",
	},
	{
		ID:          "registry",
		Title:       "Component runtime & registry",
		Description: "Per-App kit installation with App.Use and CreateComponent; no global registry, no theme.",
	},
}

// panelSpec is the shared example-panel template description: every panel has
// a title, a short purpose sentence and one builder that fills the demo column.
type panelSpec struct {
	ID      string
	Title   string
	Purpose string
	Build   func(u *uiBuilder, demo *wenyi.Element)
}

// sampleStatProps configures the local kit component.
type sampleStatProps struct {
	Label string
	Value string
}

// sampleKit is a tiny local kit registered into the application through the
// public per-App component registry. It is not a package-global registry and
// carries no theme.
type sampleKit struct{}

func (sampleKit) Name() string { return "sample" }

func (sampleKit) Install(app *wenyi.App) error {
	return app.RegisterComponent(wenyi.ComponentDef{
		Name:    "sample.stat",
		Summary: "Compact label/value stat row composed from public base components",
		Factory: func(parent *wenyi.Element, options any) (*wenyi.Element, error) {
			props, ok := options.(sampleStatProps)
			if !ok {
				return nil, fmt.Errorf("sample.stat expects sampleStatProps, got %T", options)
			}
			row := wenyi.NewRow(parent, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).Gap(8).FlexShrink(0))
			if row.Err() != nil {
				return nil, row.Err()
			}
			label := wenyi.NewText(row, props.Label, wenyi.NewStyle().Width(140).Height(22),
				wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(70, 70, 70)))
			if label.Err() != nil {
				return nil, label.Err()
			}
			value := wenyi.NewBadge(row, props.Value,
				wenyi.NewStyle().Height(22).PaddingHV(2, 8).Background(wenyi.RGB(236, 236, 236)).
					Border(1, wenyi.RGB(150, 150, 150)).Radius(11),
				wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 20, 20)))
			if value.Err() != nil {
				return nil, value.Err()
			}
			return row, nil
		},
	})
}

type showcaseState struct {
	window  *wenyi.Window
	app     *wenyi.App
	options showcaseOptions
	metrics layoutMetrics

	versionText  string
	runtimeText  string
	rendererText string

	// types records every base component type ID constructed by the showcase.
	// Tests use it to verify the 25-type capability probe still covers all 25.
	types map[uint32]bool

	clicks   int
	items    int
	spinner  *wenyi.Element
	notify   *wenyi.Element
	modal    *wenyi.Element
	tooltip  *wenyi.Element
	input    *wenyi.Element
	notes    *wenyi.Element
	click    *wenyi.Element
	rangeEl  *wenyi.Element
	progress *wenyi.Element
	list     *wenyi.Element
	area     *wenyi.Element
	scroll   *wenyi.Element

	// Persistent shell and navigation-free section controls.
	title         *wenyi.Element
	subtitle      *wenyi.Element
	versionBadge  *wenyi.Element
	runtimeBadge  *wenyi.Element
	rendererBadge *wenyi.Element
	appStatus     *wenyi.Element
	contentHost   *wenyi.Element
	contentScroll *wenyi.Element
	content       *wenyi.Element

	// Interactive controls used by tests and event wiring.
	increment        *wenyi.Element
	reset            *wenyi.Element
	icon             *wenyi.Element
	iconPlus         *wenyi.Element
	disableIncrement *wenyi.Element
	clearInput       *wenyi.Element
	checkBox         *wenyi.Element
	toggle           *wenyi.Element
	radioA           *wenyi.Element
	radioB           *wenyi.Element
	listScope        *wenyi.Element
	appendButton     *wenyi.Element
	nextButton       *wenyi.Element
	scrollBar        *wenyi.Element
	scrollDown       *wenyi.Element
	scrollUp         *wenyi.Element
	openDialog       *wenyi.Element
	notifyButton     *wenyi.Element
	tooltipButton    *wenyi.Element
	confirmButton    *wenyi.Element
	cancelButton     *wenyi.Element
	dismissButton    *wenyi.Element
	sampleStat       *wenyi.Element

	statusText   *wenyi.Element
	inputStatus  *wenyi.Element
	notesStatus  *wenyi.Element
	selectStatus *wenyi.Element
	rangeStatus  *wenyi.Element
	listStatus   *wenyi.Element
	scrollStatus *wenyi.Element
	overlayState *wenyi.Element
	registryText *wenyi.Element
}

type uiBuilder struct {
	app     *wenyi.App
	window  *wenyi.Window
	state   *showcaseState
	metrics layoutMetrics
	err     error
}

func (u *uiBuilder) record(err error) {
	if err != nil && u.err == nil {
		u.err = err
	}
}

func (u *uiBuilder) track(el *wenyi.Element) *wenyi.Element {
	if el == nil {
		u.record(fmt.Errorf("nil element"))
		return nil
	}
	if err := el.Err(); err != nil {
		u.record(err)
	}
	if typeID := el.TypeID(); typeID != 0 {
		u.state.types[typeID] = true
	}
	return el
}

func (u *uiBuilder) name(el *wenyi.Element, debugName string) *wenyi.Element {
	if el != nil {
		u.record(el.SetDebugName(debugName))
	}
	return el
}

// ---- Base constructor helpers (record the 25-type coverage) ----------------

func (u *uiBuilder) container(parent *wenyi.Element, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewContainer(parent, s))
}

func (u *uiBuilder) component(parent *wenyi.Element, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewComponent(parent, s))
}

func (u *uiBuilder) row(parent *wenyi.Element, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewRow(parent, s))
}

func (u *uiBuilder) column(parent *wenyi.Element, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewColumn(parent, s))
}

func (u *uiBuilder) text(parent *wenyi.Element, text string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewText(parent, text, s, ts))
}

func (u *uiBuilder) button(parent *wenyi.Element, label string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewButton(parent, label, s, ts))
}

func (u *uiBuilder) iconButton(parent *wenyi.Element, label string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewIconButton(parent, label, s, ts))
}

func (u *uiBuilder) input(parent *wenyi.Element, placeholder, text string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewInput(parent, placeholder, text, s, ts))
}

func (u *uiBuilder) textArea(parent *wenyi.Element, placeholder, text string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewTextArea(parent, placeholder, text, s, ts))
}

func (u *uiBuilder) checkbox(parent *wenyi.Element, label string, checked bool, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewCheckbox(parent, label, checked, s, ts))
}

func (u *uiBuilder) radio(parent *wenyi.Element, label string, checked bool, group int64, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewRadio(parent, label, checked, group, s, ts))
}

func (u *uiBuilder) toggle(parent *wenyi.Element, label string, checked bool, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewToggle(parent, label, checked, s, ts))
}

func (u *uiBuilder) rangeEl(parent *wenyi.Element, value, minimum, maximum, step float64, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewRange(parent, value, minimum, maximum, step, s))
}

func (u *uiBuilder) progressBar(parent *wenyi.Element, progress float64, vertical bool, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewProgressBar(parent, progress, vertical, s))
}

func (u *uiBuilder) spinner(parent *wenyi.Element, size float32, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewSpinner(parent, size, s))
}

func (u *uiBuilder) badge(parent *wenyi.Element, text string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewBadge(parent, text, s, ts))
}

func (u *uiBuilder) divider(parent *wenyi.Element, vertical bool, thickness float32, color wenyi.Color, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewDivider(parent, vertical, thickness, color, s))
}

func (u *uiBuilder) spacer(parent *wenyi.Element, size float32, vertical bool, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewSpacer(parent, size, vertical, s))
}

func (u *uiBuilder) list(parent *wenyi.Element, height, itemHeight float32, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewList(parent, height, itemHeight, s, ts))
}

func (u *uiBuilder) scrollArea(parent *wenyi.Element, height float32, vertical bool, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewScrollArea(parent, height, vertical, s))
}

func (u *uiBuilder) scrollBar(parent *wenyi.Element, vertical bool, value, minimum, maximum float64, thickness float32, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewScrollBar(parent, vertical, value, minimum, maximum, thickness, s))
}

func (u *uiBuilder) tooltip(parent *wenyi.Element, text string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewTooltip(parent, text, s, ts))
}

func (u *uiBuilder) modal(parent *wenyi.Element, title, message string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewModal(parent, title, message, s, ts))
}

func (u *uiBuilder) notification(parent *wenyi.Element, title, message string, s wenyi.Style, ts wenyi.TextStyle) *wenyi.Element {
	return u.track(wenyi.NewNotification(parent, title, message, s, ts))
}

func (u *uiBuilder) focusScope(parent *wenyi.Element, s wenyi.Style) *wenyi.Element {
	return u.track(wenyi.NewFocusScope(parent, s))
}

// ---- Neutral typography and control styles --------------------------------

func appTitleTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(18).Color(wenyi.RGB(20, 20, 20)).Wrap(false)
}

func appSubtitleTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(85, 85, 85)).Wrap(false)
}

func badgeTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(20, 20, 20)).Wrap(false)
}

func sectionTitleTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(16).Color(wenyi.RGB(20, 20, 20)).Wrap(false)
}

func mutedWrapTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(85, 85, 85)).Wrap(true).LineHeight(15)
}

func panelTitleTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 20, 20)).Wrap(false)
}

func bodyTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 20, 20)).Wrap(true)
}

func labelTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(85, 85, 85)).Wrap(false)
}

func statusTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(85, 85, 85)).Wrap(false)
}

func buttonTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 20, 20)).Align(wenyi.TextAlignCenter)
}

func primaryButtonTextStyle() wenyi.TextStyle {
	return wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(255, 255, 255)).Align(wenyi.TextAlignCenter)
}

func (u *uiBuilder) badgeStyle() wenyi.Style {
	return wenyi.NewStyle().Height(22).PaddingHV(2, 8).FlexShrink(0).
		Background(wenyi.RGB(236, 236, 236)).Border(1, wenyi.RGB(150, 150, 150)).Radius(11)
}

func (u *uiBuilder) buttonStyle(width float32) wenyi.Style {
	return wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(width).Height(controlHeight).PaddingHV(5, 12).FlexShrink(0).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand)
}

func (u *uiBuilder) buttonStateStyle(width float32, background, border wenyi.Color) wenyi.Style {
	return wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(width).Height(controlHeight).PaddingHV(5, 12).FlexShrink(0).
		Background(background).Border(1, border).Radius(4).Cursor(wenyi.CursorHand)
}

func (u *uiBuilder) disabledButtonStyle(width float32) wenyi.Style {
	return wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(width).Height(controlHeight).PaddingHV(5, 12).FlexShrink(0).
		Background(wenyi.RGB(232, 232, 232)).Border(1, wenyi.RGB(180, 180, 180)).Radius(4).Cursor(wenyi.CursorNotAllowed)
}

func (u *uiBuilder) primaryButtonStyle(width float32) wenyi.Style {
	return wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(width).Height(controlHeight).PaddingHV(5, 12).FlexShrink(0).
		Background(wenyi.RGB(60, 60, 60)).Border(1, wenyi.RGB(30, 30, 30)).Radius(4).Cursor(wenyi.CursorHand)
}

func (u *uiBuilder) iconButtonStyle() wenyi.Style {
	return wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Width(iconButtonSize).Height(iconButtonSize).FlexShrink(0).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(16).Cursor(wenyi.CursorHand)
}

func (u *uiBuilder) inputStyle(width float32) wenyi.Style {
	return wenyi.NewStyle().Width(width).Height(controlHeight).PaddingHV(4, 8).FlexShrink(0).
		Background(wenyi.RGB(255, 255, 255)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4)
}

func (u *uiBuilder) choiceStyle(width float32) wenyi.Style {
	return wenyi.NewStyle().Width(width).Height(controlHeight).FlexShrink(0).Cursor(wenyi.CursorHand)
}

// ---- Shell, section and panel templates -----------------------------------

// buildShowcase builds the default 1040x820 software-rendered showcase. CLI
// entry points call buildShowcaseWithOptions with the real width/height.
func buildShowcase(app *wenyi.App, window *wenyi.Window) (*showcaseState, error) {
	renderer := "auto"
	if app != nil && app.Headless() {
		renderer = "software"
	}
	return buildShowcaseWithOptions(app, window, showcaseOptions{
		Width:    1040,
		Height:   820,
		Renderer: renderer,
	})
}

func buildShowcaseWithOptions(app *wenyi.App, window *wenyi.Window, opts showcaseOptions) (*showcaseState, error) {
	if app == nil || window == nil {
		return nil, fmt.Errorf("nil app or window")
	}
	root := window.Root()
	if !root.Valid() {
		return nil, fmt.Errorf("root is invalid: %w", root.Err())
	}
	if opts.Width <= 0 {
		opts.Width = 1040
	}
	if opts.Height <= 0 {
		opts.Height = 820
	}
	if opts.Renderer == "" {
		if app.Headless() {
			opts.Renderer = "software"
		} else {
			opts.Renderer = "auto"
		}
	}
	major, minor, patch, err := wenyi.Version()
	if err != nil {
		return nil, fmt.Errorf("query wenyi version: %w", err)
	}
	metrics := computeLayoutMetrics(float32(opts.Width), float32(opts.Height))
	state := &showcaseState{
		window:       window,
		app:          app,
		options:      opts,
		metrics:      metrics,
		versionText:  fmt.Sprintf("wenyi %d.%d.%d", major, minor, patch),
		runtimeText:  fmt.Sprintf("Go %s · purego · CGO_ENABLED=0", strings.TrimPrefix(runtime.Version(), "go")),
		rendererText: "renderer: " + opts.Renderer,
		types:        make(map[uint32]bool),
	}
	if err := app.Use(sampleKit{}); err != nil {
		return nil, fmt.Errorf("install sample kit: %w", err)
	}
	u := &uiBuilder{app: app, window: window, state: state, metrics: metrics}
	u.buildShell(root)
	if u.err != nil {
		return nil, u.err
	}
	for _, section := range showcaseSections {
		u.buildSection(state.content, section)
	}
	if u.err != nil {
		return nil, u.err
	}
	u.buildOverlays(root)
	if u.err != nil {
		return nil, u.err
	}
	u.wireEvents()
	if u.err != nil {
		return nil, u.err
	}
	return state, nil
}

func (u *uiBuilder) buildShell(root *wenyi.Element) {
	u.record(root.SetStyle(wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).Padding(0).Gap(0).Background(wenyi.RGB(255, 255, 255))))
	page := u.column(root, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).HeightPercent(100).Padding(0).Gap(0).Background(wenyi.RGB(255, 255, 255)))
	u.name(page, "showcase.page")

	u.buildAppBar(page)
	divider := u.divider(page, false, 1, wenyi.RGB(210, 210, 210),
		wenyi.NewStyle().WidthPercent(100).Height(1).FlexShrink(0))
	u.name(divider, "showcase.appbar.divider")

	host := u.column(page, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0).Overflow(wenyi.OverflowHidden))
	u.name(host, "showcase.content.host")
	u.state.contentHost = host

	scroll := u.scrollArea(host, 0, true, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		FlexGrow(1).FlexShrink(1).FlexBasis(0).Gap(0).Overflow(wenyi.OverflowHidden))
	u.name(scroll, "showcase.content.scroll")
	u.state.contentScroll = scroll

	content := u.column(scroll, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).FlexShrink(0).
		PaddingTRBL(contentPadTop, contentPadH, contentPadBottom, contentPadH).Gap(sectionGap))
	u.name(content, "showcase.content")
	u.state.content = content
}

func (u *uiBuilder) buildAppBar(parent *wenyi.Element) *wenyi.Element {
	m := u.metrics
	height := appBarWideHeight
	padH := contentPadH
	gap := float32(6)
	if m.compactHeader {
		height = appBarCompactHeight
		padH = 16
		gap = 4
	}
	bar := u.column(parent, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		WidthPercent(100).Height(height).FlexShrink(0).
		PaddingTRBL(8, padH, 8, padH).Gap(gap).Background(wenyi.RGB(255, 255, 255)))
	u.name(bar, "showcase.appbar")

	badgeRow := func(row *wenyi.Element) *wenyi.Element {
		badges := u.row(row, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			Height(26).FlexShrink(0).Gap(8))
		return badges
	}
	newBadge := func(parent *wenyi.Element, text, debugName string) *wenyi.Element {
		badge := u.badge(parent, text, u.badgeStyle(), badgeTextStyle())
		u.name(badge, debugName)
		return badge
	}
	newStatus := func(parent *wenyi.Element, style wenyi.Style) *wenyi.Element {
		status := u.text(parent, "Ready — events update this line", style,
			wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(85, 85, 85)).Wrap(false).Align(wenyi.TextAlignRight))
		u.name(status, "showcase.app.status")
		u.state.appStatus = status
		return status
	}

	if !m.compactHeader {
		row1 := u.row(bar, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			WidthPercent(100).Height(26).FlexShrink(0).Gap(12))
		u.name(row1, "showcase.appbar.row.0")
		title := u.text(row1, "wenyi Go binding capability showcase",
			wenyi.NewStyle().FlexGrow(1).Height(24).FlexShrink(1), appTitleTextStyle())
		u.name(title, "showcase.title")
		u.state.title = title
		badges := badgeRow(row1)
		u.name(badges, "showcase.appbar.badges")
		u.state.versionBadge = newBadge(badges, u.state.versionText, "showcase.badge")
		u.state.runtimeBadge = newBadge(badges, u.state.runtimeText, "showcase.badge.runtime")
		u.state.rendererBadge = newBadge(badges, u.state.rendererText, "showcase.badge.renderer")

		row2 := u.row(bar, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			WidthPercent(100).Height(22).FlexShrink(0).Gap(12))
		u.name(row2, "showcase.appbar.row.1")
		subtitle := u.text(row2, "Plain base components over the public wenyi C ABI",
			wenyi.NewStyle().FlexGrow(1).Height(18).FlexShrink(1), appSubtitleTextStyle())
		u.name(subtitle, "showcase.subtitle")
		u.state.subtitle = subtitle
		newStatus(row2, wenyi.NewStyle().Width(360).Height(statusHeight).FlexShrink(0))
		return bar
	}

	row1 := u.row(bar, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		WidthPercent(100).Height(26).FlexShrink(0).Gap(12))
	u.name(row1, "showcase.appbar.row.0")
	title := u.text(row1, "wenyi Go binding capability showcase",
		wenyi.NewStyle().FlexGrow(1).Height(24).FlexShrink(1), appTitleTextStyle())
	u.name(title, "showcase.title")
	u.state.title = title
	u.state.versionBadge = newBadge(row1, u.state.versionText, "showcase.badge")

	row2 := u.row(bar, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		WidthPercent(100).Height(22).FlexShrink(0).Gap(12))
	u.name(row2, "showcase.appbar.row.1")
	subtitle := u.text(row2, "Plain base components over the public wenyi C ABI",
		wenyi.NewStyle().FlexGrow(1).Height(18).FlexShrink(1), appSubtitleTextStyle())
	u.name(subtitle, "showcase.subtitle")
	u.state.subtitle = subtitle
	u.state.rendererBadge = newBadge(row2, u.state.rendererText, "showcase.badge.renderer")

	row3 := u.row(bar, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		WidthPercent(100).Height(22).FlexShrink(0).Gap(12))
	u.name(row3, "showcase.appbar.row.2")
	u.state.runtimeBadge = newBadge(row3, u.state.runtimeText, "showcase.badge.runtime")
	newStatus(row3, wenyi.NewStyle().FlexGrow(1).Height(statusHeight).FlexShrink(1))
	return bar
}

func (u *uiBuilder) buildSection(parent *wenyi.Element, spec sectionSpec) {
	section := u.column(parent, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(u.metrics.contentWidth).FlexShrink(0).Gap(12))
	u.name(section, "showcase.section."+spec.ID)

	header := u.column(section, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(u.metrics.contentWidth).FlexShrink(0).Gap(2))
	title := u.text(header, spec.Title, wenyi.NewStyle().Width(u.metrics.contentWidth).Height(sectionTitleHeight).FlexShrink(0), sectionTitleTextStyle())
	u.name(title, "showcase.section."+spec.ID+".title")
	desc := u.text(header, spec.Description, wenyi.NewStyle().Width(u.metrics.contentWidth).Height(sectionDescHeight).FlexShrink(0), mutedWrapTextStyle())
	u.name(desc, "showcase.section."+spec.ID+".desc")

	panels := showcasePanels(spec.ID)
	if len(panels) == 0 {
		return
	}
	grid := u.column(section, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(u.metrics.contentWidth).FlexShrink(0).Gap(gridGap))
	u.name(grid, "showcase.section."+spec.ID+".grid")
	cols := u.metrics.columns
	for start := 0; start < len(panels); start += cols {
		row := u.row(grid, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStretch).
			Width(u.metrics.contentWidth).FlexShrink(0).Gap(gridGap))
		u.name(row, fmt.Sprintf("showcase.section.%s.row.%d", spec.ID, start/cols))
		for j := 0; j < cols; j++ {
			idx := start + j
			cell := u.column(row, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
				Width(u.metrics.cellWidth).FlexShrink(0).Gap(gridGap))
			if idx < len(panels) {
				u.name(cell, "showcase.panel."+panels[idx].ID+".cell")
				u.buildPanel(cell, panels[idx])
			}
		}
	}
}

func (u *uiBuilder) buildPanel(cell *wenyi.Element, spec panelSpec) {
	inner := u.metrics.panelInnerWidth
	panel := u.column(cell, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(u.metrics.cellWidth).FlexGrow(1).FlexShrink(0).Padding(panelPadding).Gap(panelGap).
		Background(wenyi.RGB(255, 255, 255)).Border(panelBorder, wenyi.RGB(210, 210, 210)).Radius(6))
	u.name(panel, "showcase.panel."+spec.ID)

	header := u.column(panel, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(inner).FlexShrink(0).Gap(2))
	title := u.text(header, spec.Title, wenyi.NewStyle().Width(inner).Height(panelTitleHeight).FlexShrink(0), panelTitleTextStyle())
	u.name(title, "showcase.panel."+spec.ID+".title")
	purpose := u.text(header, spec.Purpose, wenyi.NewStyle().Width(inner).Height(panelPurposeHeight).FlexShrink(0), mutedWrapTextStyle())
	u.name(purpose, "showcase.panel."+spec.ID+".desc")

	demo := u.column(panel, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(inner).FlexShrink(0).Gap(panelDemoGap))
	u.name(demo, "showcase.panel."+spec.ID+".demo")
	if spec.Build != nil {
		spec.Build(u, demo)
	}
}

// exampleRow is the single example-row template: a 96px label column aligned
// to the first control line, then a control column followed by aligned status
// lines. Label/control/status x positions are identical in every panel.
func (u *uiBuilder) exampleRow(parent *wenyi.Element, id, label string, fill func(body *wenyi.Element)) *wenyi.Element {
	row := u.row(parent, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
		Width(u.metrics.panelInnerWidth).FlexShrink(0).Gap(rowGap))
	u.name(row, "showcase.row."+id)
	labelEl := u.text(row, label, wenyi.NewStyle().Width(labelColumnWidth).Height(statusHeight).FlexShrink(0).
		MarginTRBL(rowLabelInsetTop, 0, 0, 0), labelTextStyle())
	u.name(labelEl, "showcase.row."+id+".label")
	body := u.column(row, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
		Width(u.metrics.controlWidth).FlexShrink(0).Gap(8))
	u.name(body, "showcase.row."+id+".control")
	fill(body)
	return row
}

func (u *uiBuilder) controlRow(parent *wenyi.Element, debugName string, gap float32) *wenyi.Element {
	row := u.row(parent, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
		Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0).Gap(gap))
	if debugName != "" {
		u.name(row, debugName)
	}
	return row
}

func (u *uiBuilder) status(parent *wenyi.Element, debugName, text string) *wenyi.Element {
	el := u.text(parent, text, wenyi.NewStyle().Width(u.metrics.controlWidth).Height(statusHeight).FlexShrink(0), statusTextStyle())
	if debugName != "" {
		u.name(el, debugName)
	}
	return el
}

// ---- Overlays --------------------------------------------------------------

func (u *uiBuilder) buildOverlays(root *wenyi.Element) {
	s := u.state
	white := wenyi.RGB(255, 255, 255)
	ink := wenyi.RGB(20, 20, 20)

	modal := u.modal(root, "wenyi dialog",
		"Plain base Modal with Confirm and Cancel buttons composed from public Button children.",
		wenyi.NewStyle().Width(380).Padding(16).Gap(10).Background(white).
			Border(1, wenyi.RGB(110, 110, 110)).Radius(6).Shadow(wenyi.RGBA(0, 0, 0, 70), 0, 8, 22),
		wenyi.NewTextStyle().Size(14).Color(ink).Wrap(true))
	u.name(modal, "showcase.modal")
	s.modal = modal
	modalFooter := u.row(modal, wenyi.NewStyle().Display(wenyi.DisplayRow).WidthPercent(100).Height(controlHeight).
		JustifyContent(wenyi.JustifyEnd).Gap(8).FlexShrink(0))
	u.name(modalFooter, "showcase.modal.footer")
	confirm := u.button(modalFooter, "Confirm", u.primaryButtonStyle(86), primaryButtonTextStyle())
	u.name(confirm, "showcase.modal.confirm")
	s.confirmButton = confirm
	cancel := u.button(modalFooter, "Cancel", u.buttonStyle(86), buttonTextStyle())
	u.name(cancel, "showcase.modal.cancel")
	s.cancelButton = cancel

	notify := u.notification(root, "Notification", "Saved changes are reported by the core Notification.",
		wenyi.NewStyle().Width(310).Padding(12).Gap(8).Background(white).
			Border(1, wenyi.RGB(110, 110, 110)).Radius(5).Shadow(wenyi.RGBA(0, 0, 0, 60), 0, 6, 18),
		wenyi.NewTextStyle().Size(13).Color(ink).Wrap(true))
	u.name(notify, "showcase.notification")
	s.notify = notify
	notifyFooter := u.row(notify, wenyi.NewStyle().Display(wenyi.DisplayRow).WidthPercent(100).Height(controlHeight).
		JustifyContent(wenyi.JustifyEnd).Gap(8).FlexShrink(0))
	u.name(notifyFooter, "showcase.notification.footer")
	dismiss := u.button(notifyFooter, "Dismiss", u.buttonStyle(80), buttonTextStyle())
	u.name(dismiss, "showcase.notification.dismiss")
	s.dismissButton = dismiss

	tooltip := u.tooltip(root, "Tooltip anchored to the app-bar version badge",
		wenyi.NewStyle().PaddingHV(6, 10).Background(wenyi.RGB(40, 40, 40)).Radius(4),
		wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(255, 255, 255)))
	u.name(tooltip, "showcase.tooltip")
	s.tooltip = tooltip
	u.record(tooltip.SetAnchor(s.versionBadge))
	u.record(tooltip.SetDelayMS(0))
}
