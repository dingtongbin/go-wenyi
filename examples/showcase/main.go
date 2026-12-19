// SPDX-License-Identifier: Apache-2.0
//
// wenyi Go binding capability showcase.
//
// Plain base-component capability probe over the public wenyi C ABI through
// package wenyi (purego, no cgo). It demonstrates composition (rows, columns,
// containers, spacer, divider), all 25 base component types, live events and
// state updates, the per-App component registry with a tiny local kit, and the
// retained Canvas display list. It deliberately uses no theme or design system.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dingtongbin/go-wenyi"
)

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

func must(element *wenyi.Element) *wenyi.Element {
	if element.Err() != nil {
		panic(element.Err())
	}
	return element
}

func check(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: %s: %v\n", what, err)
		os.Exit(1)
	}
}

func parseRenderer(name string) (wenyi.Renderer, error) {
	switch strings.ToLower(name) {
	case "", "auto":
		return wenyi.RendererAuto, nil
	case "gpu":
		return wenyi.RendererGPU, nil
	case "software", "sw":
		return wenyi.RendererSoftware, nil
	case "null":
		return wenyi.RendererNull, nil
	default:
		return wenyi.RendererAuto, fmt.Errorf("unknown renderer %q (want auto|gpu|software|null)", name)
	}
}

type showcaseState struct {
	window *wenyi.Window
	app    *wenyi.App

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

	statusText   *wenyi.Element
	inputStatus  *wenyi.Element
	notesStatus  *wenyi.Element
	selectStatus *wenyi.Element
	rangeStatus  *wenyi.Element
	listStatus   *wenyi.Element
	scrollStatus *wenyi.Element
	overlayState *wenyi.Element
}

func buildShowcase(app *wenyi.App, window *wenyi.Window) (*showcaseState, error) {
	root := window.Root()
	if !root.Valid() {
		return nil, fmt.Errorf("root is invalid: %w", root.Err())
	}
	state := &showcaseState{window: window, app: app, clicks: 0, items: 0}

	white := wenyi.RGB(255, 255, 255)
	ink := wenyi.RGB(20, 20, 20)
	muted := wenyi.RGB(85, 85, 85)
	line := wenyi.RGB(210, 210, 210)

	bodyStyle := wenyi.NewTextStyle().Size(13).Color(ink).Wrap(true)
	labelStyle := wenyi.NewTextStyle().Size(13).Color(muted).Wrap(false)
	headingStyle := wenyi.NewTextStyle().Size(15).Color(ink).Wrap(false)
	buttonText := wenyi.NewTextStyle().Size(13).Color(ink).Align(wenyi.TextAlignCenter)

	// Header -----------------------------------------------------------------
	page := must(wenyi.NewColumn(root, wenyi.NewStyle().WidthPercent(100).HeightPercent(100).Padding(12).Gap(10)))
	header := must(wenyi.NewRow(page, wenyi.NewStyle().WidthPercent(100).Height(38).Gap(10).AlignItems(wenyi.AlignCenter)))
	title := must(wenyi.NewText(header, "wenyi Go binding capability showcase",
		wenyi.NewStyle().FlexGrow(1).Height(30), wenyi.NewTextStyle().Size(21).Color(ink)))
	_ = title.SetDebugName("showcase.title")
	headerBadge := must(wenyi.NewBadge(header, "Go 1.25 · purego · CGO_ENABLED=0",
		wenyi.NewStyle().Height(22).PaddingHV(2, 9).Background(wenyi.RGB(235, 235, 235)).
			Border(1, wenyi.RGB(140, 140, 140)).Radius(11),
		wenyi.NewTextStyle().Size(12).Color(ink)))
	_ = headerBadge.SetDebugName("showcase.badge")
	must(wenyi.NewSpacer(header, 4, false, wenyi.NewStyle()))
	icon := must(wenyi.NewIconButton(header, "i",
		wenyi.NewStyle().Width(32).Height(32).Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).Background(wenyi.RGB(239, 239, 239)).
			Border(1, wenyi.RGB(118, 118, 118)).Radius(16).Cursor(wenyi.CursorHand),
		wenyi.NewTextStyle().Size(15).Color(ink)))
	_ = icon.SetDebugName("showcase.icon")

	must(wenyi.NewDivider(page, false, 1, line, wenyi.NewStyle().WidthPercent(100).Height(1).FlexShrink(0)))

	main := must(wenyi.NewRow(page, wenyi.NewStyle().WidthPercent(100).Gap(16).AlignItems(wenyi.AlignStart)))

	// Left column ------------------------------------------------------------
	left := must(wenyi.NewColumn(main, wenyi.NewStyle().Width(474).Gap(8).FlexShrink(0)))

	must(wenyi.NewText(left, "Buttons and live events", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	buttonRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(36).Gap(8).AlignItems(wenyi.AlignCenter)))
	increment := must(wenyi.NewButton(buttonRow, "Increment", wenyi.NewStyle().Width(112).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	_ = increment.SetDebugName("showcase.increment")
	_ = increment.SetHoverStyle(wenyi.NewStyle().Width(112).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(224, 224, 224)).Border(1, wenyi.RGB(90, 90, 90)).Radius(4).Cursor(wenyi.CursorHand))
	_ = increment.SetPressedStyle(wenyi.NewStyle().Width(112).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(208, 208, 208)).Border(1, wenyi.RGB(60, 60, 60)).Radius(4).Cursor(wenyi.CursorHand))
	_ = increment.SetDisabledStyle(wenyi.NewStyle().Width(112).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(232, 232, 232)).Border(1, wenyi.RGB(180, 180, 180)).Radius(4).Cursor(wenyi.CursorNotAllowed))
	reset := must(wenyi.NewButton(buttonRow, "Reset", wenyi.NewStyle().Width(86).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	iconPlus := must(wenyi.NewIconButton(buttonRow, "+", wenyi.NewStyle().Width(34).Height(34).
		Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).JustifyContent(wenyi.JustifyCenter).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(17).Cursor(wenyi.CursorHand), buttonText))
	state.click = must(wenyi.NewText(buttonRow, "Clicks: 0", wenyi.NewStyle().FlexGrow(1).Height(22), bodyStyle))
	_ = state.click.SetDebugName("showcase.clicks")

	disableRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(28).Gap(10).AlignItems(wenyi.AlignCenter)))
	disableCheck := must(wenyi.NewCheckbox(disableRow, "Disable Increment button", false,
		wenyi.NewStyle().Width(200).Height(28).Cursor(wenyi.CursorHand), bodyStyle))
	state.statusText = must(wenyi.NewText(disableRow, "events update this line", wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))
	_ = state.statusText.SetDebugName("showcase.status")

	must(wenyi.NewText(left, "Text input and text area", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	inputRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(36).Gap(8).AlignItems(wenyi.AlignCenter)))
	state.input = must(wenyi.NewInput(inputRow, "Type a name", "Go", wenyi.NewStyle().Width(300).Height(34).PaddingHV(4, 8).
		Background(white).Border(1, wenyi.RGB(118, 118, 118)).Radius(4), wenyi.NewTextStyle().Size(14).Color(ink)))
	_ = state.input.SetDebugName("showcase.input")
	clearButton := must(wenyi.NewButton(inputRow, "Clear", wenyi.NewStyle().Width(74).Height(34).PaddingHV(6, 12).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	state.inputStatus = must(wenyi.NewText(inputRow, "input: Go", wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))

	state.notes = must(wenyi.NewTextArea(left, "Notes (multi-line text area)", "Plain base TextArea inside a Column.\nType to see live text events.",
		wenyi.NewStyle().WidthPercent(100).Height(72).Padding(6).Background(white).Border(1, wenyi.RGB(118, 118, 118)).Radius(4),
		wenyi.NewTextStyle().Size(13).Color(ink).Wrap(true)))
	_ = state.notes.SetDebugName("showcase.notes")
	state.notesStatus = must(wenyi.NewText(left, "notes: ready", wenyi.NewStyle().WidthPercent(100).Height(20), labelStyle))

	must(wenyi.NewText(left, "Selection controls", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	choiceRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(30).Gap(10).AlignItems(wenyi.AlignCenter)))
	checkBox := must(wenyi.NewCheckbox(choiceRow, "Checkbox", false, wenyi.NewStyle().Width(132).Height(28).Cursor(wenyi.CursorHand), bodyStyle))
	toggle := must(wenyi.NewToggle(choiceRow, "Toggle", false, wenyi.NewStyle().Width(112).Height(28).Cursor(wenyi.CursorHand), bodyStyle))
	radioA := must(wenyi.NewRadio(choiceRow, "Radio A", true, 1, wenyi.NewStyle().Width(96).Height(28).Cursor(wenyi.CursorHand), bodyStyle))
	radioB := must(wenyi.NewRadio(choiceRow, "Radio B", false, 1, wenyi.NewStyle().Width(96).Height(28).Cursor(wenyi.CursorHand), bodyStyle))
	state.selectStatus = must(wenyi.NewText(left, "selection: checkbox=false toggle=false radio=A",
		wenyi.NewStyle().WidthPercent(100).Height(20), labelStyle))

	must(wenyi.NewText(left, "Range, progress and feedback", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	rangeRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(32).Gap(10).AlignItems(wenyi.AlignCenter)))
	state.rangeEl = must(wenyi.NewRange(rangeRow, 35, 0, 100, 1, wenyi.NewStyle().Width(196).Height(28).FlexShrink(0).Cursor(wenyi.CursorHand)))
	_ = state.rangeEl.SetDebugName("showcase.range")
	state.rangeStatus = must(wenyi.NewText(rangeRow, "range: 35", wenyi.NewStyle().Width(100).Height(22).FlexShrink(0), labelStyle))
	state.progress = must(wenyi.NewProgressBar(rangeRow, 0.35, false, wenyi.NewStyle().Width(140).Height(12).FlexShrink(0).
		Background(wenyi.RGB(226, 226, 226)).Border(1, wenyi.RGB(180, 180, 180)).Radius(6)))
	_ = state.progress.SetDebugName("showcase.progress")

	feedbackRow := must(wenyi.NewRow(left, wenyi.NewStyle().WidthPercent(100).Height(28).Gap(10).AlignItems(wenyi.AlignCenter)))
	state.spinner = must(wenyi.NewSpinner(feedbackRow, 22, wenyi.NewStyle().Width(22).Height(22)))
	_ = state.spinner.SetDebugName("showcase.spinner")
	must(wenyi.NewText(feedbackRow, "Spinner ticks from OnFrame(dt); Badge below is a base Badge.",
		wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))
	badge := must(wenyi.NewBadge(feedbackRow, "3 new",
		wenyi.NewStyle().Height(22).PaddingHV(2, 9).Background(wenyi.RGB(236, 236, 236)).
			Border(1, wenyi.RGB(150, 150, 150)).Radius(11),
		wenyi.NewTextStyle().Size(12).Color(ink)))
	_ = badge.SetDebugName("showcase.badge2")

	// Right column -----------------------------------------------------------
	right := must(wenyi.NewColumn(main, wenyi.NewStyle().Width(474).Gap(8).FlexShrink(0)))

	must(wenyi.NewText(right, "List (virtualized core component)", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	state.list = must(wenyi.NewList(right, 122, 24, wenyi.NewStyle().WidthPercent(100).Height(122).
		Background(white).Border(1, line).Radius(4).Overflow(wenyi.OverflowHidden), bodyStyle))
	_ = state.list.SetDebugName("showcase.list")
	for i := 1; i <= 8; i++ {
		state.items++
		check(state.list.AppendItem(fmt.Sprintf("List item %d", i)), "list append")
	}
	listRow := must(wenyi.NewRow(right, wenyi.NewStyle().WidthPercent(100).Height(30).Gap(8).AlignItems(wenyi.AlignCenter)))
	appendButton := must(wenyi.NewButton(listRow, "Append item", wenyi.NewStyle().Width(104).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	nextButton := must(wenyi.NewButton(listRow, "Select next", wenyi.NewStyle().Width(104).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	state.listStatus = must(wenyi.NewText(listRow, "selected: none", wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))

	must(wenyi.NewText(right, "Scroll area and scrollbar", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	scrollRow := must(wenyi.NewRow(right, wenyi.NewStyle().WidthPercent(100).Height(100).Gap(8).AlignItems(wenyi.AlignStart)))
	state.area = must(wenyi.NewScrollArea(scrollRow, 100, true, wenyi.NewStyle().Width(424).Height(100).
		Background(white).Border(1, line).Radius(4).Overflow(wenyi.OverflowHidden)))
	_ = state.area.SetDebugName("showcase.scrollarea")
	scrollContent := must(wenyi.NewColumn(state.area, wenyi.NewStyle().WidthPercent(100).FlexShrink(0).Gap(2).Padding(4)))
	for i := 1; i <= 10; i++ {
		must(wenyi.NewText(scrollContent, fmt.Sprintf("Scroll row %d — wheel or ScrollBy/ScrollTo", i),
			wenyi.NewStyle().WidthPercent(100).Height(22).FlexShrink(0), labelStyle))
	}
	scrollBar := must(wenyi.NewScrollBar(scrollRow, true, 0.2, 0, 1, 0, wenyi.NewStyle()))
	_ = scrollBar.SetDebugName("showcase.scrollbar")
	scrollControls := must(wenyi.NewRow(right, wenyi.NewStyle().WidthPercent(100).Height(30).Gap(8).AlignItems(wenyi.AlignCenter)))
	scrollDown := must(wenyi.NewButton(scrollControls, "Scroll +40", wenyi.NewStyle().Width(100).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	scrollUp := must(wenyi.NewButton(scrollControls, "Scroll -40", wenyi.NewStyle().Width(100).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	state.scrollStatus = must(wenyi.NewText(scrollControls, "scroll offset: 0", wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))

	must(wenyi.NewText(right, "Canvas (retained display-list escape hatch)", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	canvasBox := must(wenyi.NewContainer(right, wenyi.NewStyle().WidthPercent(100).Height(76).
		Background(wenyi.RGB(250, 250, 250)).Border(1, line).Radius(4).Padding(4)))
	canvas, err := wenyi.NewCanvas(canvasBox, wenyi.NewStyle().WidthPercent(100).HeightPercent(100))
	if err != nil {
		return nil, err
	}
	err = canvas.Update(func(d *wenyi.CanvasDraw) {
		d.BeginPath()
		d.Rect(4, 4, 150, 50, 10, 10)
		d.Fill(wenyi.RGB(228, 236, 248))
		d.Stroke(1.5, wenyi.RGB(70, 100, 160))
		d.BeginPath()
		d.Circle(36, 30, 15)
		d.Fill(wenyi.RGB(70, 110, 190))
		d.BeginPath()
		d.Ellipse(80, 30, 20, 11)
		d.Fill(wenyi.RGB(220, 150, 70))
		d.BeginPath()
		d.MoveTo(120, 44)
		d.QuadTo(140, 8, 168, 28)
		d.CubicTo(180, 14, 196, 36, 214, 24)
		d.Stroke(2, wenyi.RGB(60, 60, 60))
		d.Save()
		d.Translate(214, 10)
		d.BeginPath()
		d.Rect(0, 0, 236, 44, 6, 6)
		d.Clip()
		d.SetOpacity(0.95)
		d.DrawText("Retained Canvas display list", 8, 26,
			wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(30, 30, 30)))
		d.Restore()
	})
	if err != nil {
		return nil, err
	}
	_ = canvas

	// Overlay controls + kit registry demo ----------------------------------
	must(wenyi.NewText(right, "Overlays and per-App component registry", wenyi.NewStyle().WidthPercent(100).Height(22), headingStyle))
	overlayRow := must(wenyi.NewRow(right, wenyi.NewStyle().WidthPercent(100).Height(32).Gap(8).AlignItems(wenyi.AlignCenter)))
	openDialog := must(wenyi.NewButton(overlayRow, "Open dialog", wenyi.NewStyle().Width(104).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	notifyButton := must(wenyi.NewButton(overlayRow, "Notify", wenyi.NewStyle().Width(84).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	tooltipButton := must(wenyi.NewButton(overlayRow, "Tooltip", wenyi.NewStyle().Width(84).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))
	state.overlayState = must(wenyi.NewText(overlayRow, "overlays closed", wenyi.NewStyle().FlexGrow(1).Height(22), labelStyle))

	// Registry: install the tiny local kit and build one of its components via
	// CreateComponent, alongside direct base components.
	if err := app.Use(sampleKit{}); err != nil {
		return nil, fmt.Errorf("install sample kit: %w", err)
	}
	stat, err := app.CreateComponent("sample.stat", right, sampleStatProps{
		Label: "Kit component",
		Value: "sample.stat",
	})
	if err != nil {
		return nil, err
	}
	if stat.Err() != nil {
		return nil, stat.Err()
	}
	_ = stat.SetDebugName("showcase.sample-stat")
	directRow := must(wenyi.NewRow(right, wenyi.NewStyle().WidthPercent(100).Height(24).Gap(8).AlignItems(wenyi.AlignCenter)))
	must(wenyi.NewText(directRow, "direct base components:", wenyi.NewStyle().Width(160).Height(22), labelStyle))
	must(wenyi.NewBadge(directRow, "Row + Text + Badge", wenyi.NewStyle().Height(22).PaddingHV(2, 8).
		Background(wenyi.RGB(236, 236, 236)).Border(1, wenyi.RGB(150, 150, 150)).Radius(11),
		wenyi.NewTextStyle().Size(12).Color(ink)))
	must(wenyi.NewText(right, fmt.Sprintf("registry: %d components registered (per-App, no global registry)",
		len(app.ComponentNames())), wenyi.NewStyle().WidthPercent(100).Height(20), labelStyle))

	// Overlay nodes: Modal, Notification and Tooltip live under root and are
	// auto-placed by the core overlay placement pass when opened.
	state.modal = must(wenyi.NewModal(root, "wenyi dialog", "Plain base Modal with Confirm/Cancel buttons composed from public Button children.",
		wenyi.NewStyle().Width(380).Padding(16).Gap(10).Background(white).Border(1, wenyi.RGB(110, 110, 110)).
			Radius(6).Shadow(wenyi.RGBA(0, 0, 0, 70), 0, 8, 22),
		wenyi.NewTextStyle().Size(14).Color(ink).Wrap(true)))
	_ = state.modal.SetDebugName("showcase.modal")
	modalFooter := must(wenyi.NewRow(state.modal, wenyi.NewStyle().Display(wenyi.DisplayRow).WidthPercent(100).Height(32).
		JustifyContent(wenyi.JustifyEnd).Gap(8).FlexShrink(0)))
	confirmButton := must(wenyi.NewButton(modalFooter, "Confirm", wenyi.NewStyle().Width(86).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(60, 60, 60)).Border(1, wenyi.RGB(30, 30, 30)).Radius(4).Cursor(wenyi.CursorHand),
		wenyi.NewTextStyle().Size(13).Color(white).Align(wenyi.TextAlignCenter)))
	cancelButton := must(wenyi.NewButton(modalFooter, "Cancel", wenyi.NewStyle().Width(86).Height(30).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))

	state.notify = must(wenyi.NewNotification(root, "Notification", "Saved changes are reported by the core Notification.",
		wenyi.NewStyle().Width(310).Padding(12).Gap(8).Background(white).Border(1, wenyi.RGB(110, 110, 110)).
			Radius(5).Shadow(wenyi.RGBA(0, 0, 0, 60), 0, 6, 18),
		wenyi.NewTextStyle().Size(13).Color(ink).Wrap(true)))
	_ = state.notify.SetDebugName("showcase.notification")
	notifyFooter := must(wenyi.NewRow(state.notify, wenyi.NewStyle().WidthPercent(100).Height(30).
		JustifyContent(wenyi.JustifyEnd).Gap(8).FlexShrink(0)))
	dismissButton := must(wenyi.NewButton(notifyFooter, "Dismiss", wenyi.NewStyle().Width(80).Height(28).PaddingHV(4, 10).
		Background(wenyi.RGB(239, 239, 239)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4).Cursor(wenyi.CursorHand), buttonText))

	state.tooltip = must(wenyi.NewTooltip(root, "Tooltip anchored to the header badge",
		wenyi.NewStyle().PaddingHV(6, 10).Background(wenyi.RGB(40, 40, 40)).Radius(4),
		wenyi.NewTextStyle().Size(12).Color(white)))
	_ = state.tooltip.SetAnchor(headerBadge)
	_ = state.tooltip.SetDelayMS(0)

	// Events ----------------------------------------------------------------
	updateSelection := func() {
		radioName := "A"
		if radioB.Checked() && !radioA.Checked() {
			radioName = "B"
		}
		_ = state.selectStatus.SetText(fmt.Sprintf("selection: checkbox=%v toggle=%v radio=%s",
			checkBox.Checked(), toggle.Checked(), radioName))
	}
	stats, _ := increment.OnActivate(func(wenyi.Event) {
		state.clicks++
		_ = state.click.SetText(fmt.Sprintf("Clicks: %d", state.clicks))
		_ = state.statusText.SetText(fmt.Sprintf("Increment activated (%d)", state.clicks))
	})
	_ = stats
	_, _ = reset.OnActivate(func(wenyi.Event) {
		state.clicks = 0
		_ = state.click.SetText("Clicks: 0")
		_ = state.rangeEl.SetValue(35.0)
		_ = state.progress.SetProgress(0.35)
		_ = state.rangeStatus.SetText("range: 35")
		_ = checkBox.SetChecked(false)
		_ = toggle.SetChecked(false)
		_ = radioA.SetChecked(true)
		updateSelection()
		_ = state.statusText.SetText("Reset programmatically via public actions")
	})
	_, _ = iconPlus.OnActivate(func(wenyi.Event) {
		state.clicks++
		_ = state.click.SetText(fmt.Sprintf("Clicks: %d", state.clicks))
	})
	_, _ = disableCheck.OnToggle(func(disabled bool) {
		_ = increment.SetEnabled(!disabled)
		if disabled {
			_ = state.statusText.SetText("Increment disabled via SetEnabled(false)")
		} else {
			_ = state.statusText.SetText("Increment enabled again")
		}
	})
	updateInputStatus := func(prefix string) {
		value := state.input.StringValue()
		if len(value) > 22 {
			value = value[:22] + "..."
		}
		_ = state.inputStatus.SetText(prefix + ": " + value)
	}
	_, _ = state.input.Subscribe(wenyi.EventClassMask(wenyi.EventClassText), 0, func(ev wenyi.Event) {
		if ev.Flags&wenyi.EventFlagRawInput == 0 {
			updateInputStatus("input")
		}
	})
	_, _ = clearButton.OnActivate(func(wenyi.Event) {
		_ = state.input.Clear()
		updateInputStatus("input cleared")
	})
	_, _ = state.notes.OnTextInput(func(text string) {
		_ = state.notesStatus.SetText(fmt.Sprintf("notes: %d bytes (last event %d bytes)", len(state.notes.StringValue()), len(text)))
	})
	_, _ = checkBox.OnToggle(func(bool) { updateSelection() })
	_, _ = toggle.OnToggle(func(bool) { updateSelection() })
	_, _ = radioA.OnSelect(func(int64) { updateSelection() })
	_, _ = radioB.OnSelect(func(int64) { updateSelection() })
	_, _ = state.rangeEl.OnValueChange(func(value float64) {
		_ = state.rangeStatus.SetText(fmt.Sprintf("range: %.0f", value))
		_ = state.progress.SetProgress(value / 100.0)
	})
	_, _ = state.list.OnSelect(func(index int64) {
		_ = state.listStatus.SetText(fmt.Sprintf("selected: %d (%d items)", index, state.list.ItemCount()))
	})
	_, _ = appendButton.OnActivate(func(wenyi.Event) {
		state.items++
		_ = state.list.AppendItem(fmt.Sprintf("List item %d", state.items))
		_ = state.listStatus.SetText(fmt.Sprintf("appended item %d (%d items)", state.items, state.list.ItemCount()))
	})
	_, _ = nextButton.OnActivate(func(wenyi.Event) {
		count := state.list.ItemCount()
		if count > 0 {
			next := state.list.SelectedIndex() + 1
			if next < 0 || next >= count {
				next = 0
			}
			_ = state.list.Select(next)
		}
	})
	updateScroll := func(prefix string) {
		_ = state.scrollStatus.SetText(fmt.Sprintf("%s — offset: %.0f / max %.0f", prefix, state.area.Offset(), state.area.MaxOffset()))
	}
	_, _ = state.area.OnScroll(func(float64) { updateScroll("scrolled") })
	_, _ = scrollDown.OnActivate(func(wenyi.Event) {
		_ = state.area.ScrollBy(40)
		updateScroll("ScrollBy +40")
	})
	_, _ = scrollUp.OnActivate(func(wenyi.Event) {
		_ = state.area.ScrollBy(-40)
		updateScroll("ScrollBy -40")
	})
	_, _ = openDialog.OnActivate(func(wenyi.Event) {
		if state.modal.Open() {
			_ = state.modal.Hide()
			_ = state.overlayState.SetText("modal hidden")
		} else {
			_ = state.modal.Show()
			_ = state.overlayState.SetText("modal open")
		}
	})
	_, _ = confirmButton.OnActivate(func(wenyi.Event) { _ = state.modal.Confirm() })
	_, _ = cancelButton.OnActivate(func(wenyi.Event) { _ = state.modal.Cancel() })
	_, _ = state.modal.Subscribe(wenyi.EventClassMask(wenyi.EventClassActivation), wenyi.EventConfirmed, func(wenyi.Event) {
		_ = state.overlayState.SetText("modal confirmed")
	})
	_, _ = state.modal.Subscribe(wenyi.EventClassMask(wenyi.EventClassActivation), wenyi.EventCanceled, func(wenyi.Event) {
		_ = state.overlayState.SetText("modal canceled")
	})
	_, _ = notifyButton.OnActivate(func(wenyi.Event) {
		_ = state.notify.Show()
		_ = state.overlayState.SetText("notification shown")
	})
	_, _ = dismissButton.OnActivate(func(wenyi.Event) {
		_ = state.notify.Dismiss()
		_ = state.overlayState.SetText("notification dismissed")
	})
	_, _ = state.notify.OnDismissed(func(wenyi.Event) {
		_ = state.overlayState.SetText("notification dismissed")
	})
	_, _ = tooltipButton.OnActivate(func(wenyi.Event) {
		if state.tooltip.Open() {
			_ = state.tooltip.Hide()
			_ = state.overlayState.SetText("tooltip hidden")
		} else {
			_ = state.tooltip.Show()
			_ = state.overlayState.SetText("tooltip shown")
		}
	})
	_, _ = icon.OnActivate(func(wenyi.Event) {
		_ = state.overlayState.SetText("icon button activated")
	})

	// Initial live labels.
	_ = state.scrollStatus.SetText("scroll offset: 0")
	_ = state.selectStatus.SetText("selection: checkbox=false toggle=false radio=A")

	return state, nil
}

func (s *showcaseState) onFrame(dt float64) {
	if s.spinner != nil {
		_ = s.spinner.Tick(dt)
	}
}

func main() {
	headless := flag.Bool("headless", false, "run without a native window")
	frames := flag.Int("frames", 0, "maximum frames (0 = until close; headless defaults to 3)")
	seconds := flag.Float64("seconds", 0, "maximum run seconds (0 = until close)")
	capture := flag.String("capture", "", "write the last committed frame to this BMP path")
	tree := flag.String("tree", "", "write the tree/geometry JSON dump to this path")
	rendererFlag := flag.String("renderer", "auto", "renderer: auto, gpu, software or null")
	gpuDriver := flag.String("gpu-driver", "", "GPU backend override (d3d12, vulkan; empty uses the framework default)")
	width := flag.Int("width", 1040, "window width")
	height := flag.Int("height", 820, "window height")
	title := flag.String("title", "wenyi Go binding showcase", "window title")
	library := flag.String("library", "", "optional path to libwenyi")
	flag.Parse()

	renderer, err := parseRenderer(*rendererFlag)
	check(err, "renderer flag")
	if *headless && (*rendererFlag == "" || strings.EqualFold(*rendererFlag, "auto")) {
		renderer = wenyi.RendererSoftware
	}
	maxFrames := *frames
	if *headless && maxFrames == 0 && *seconds == 0 {
		maxFrames = 3
	}

	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:       *width,
		Height:      *height,
		Headless:    *headless,
		Renderer:    renderer,
		GPUDriver:   *gpuDriver,
		LibraryPath: *library,
	})
	if err != nil {
		var structured *wenyi.Error
		if errors.As(err, &structured) {
			fmt.Fprintf(os.Stderr, "showcase: NewApp: %v\n", structured)
		} else {
			fmt.Fprintf(os.Stderr, "showcase: NewApp: %v\n", err)
		}
		os.Exit(1)
	}
	defer app.Close()

	window, err := app.NewWindow(wenyi.WindowOptions{
		Title:        *title,
		Width:        *width,
		Height:       *height,
		Show:         !*headless,
		Resizable:    true,
		HighDPI:      true,
		CustomChrome: false,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: NewWindow: %v\n", err)
		os.Exit(1)
	}
	defer window.Close()

	state, err := buildShowcase(app, window)
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: build: %v\n", err)
		os.Exit(1)
	}

	eventsSeen := 0
	runErr := window.Run(wenyi.RunOptions{
		MaxFrames:  maxFrames,
		MaxSeconds: *seconds,
		Present:    !*headless,
		OnFrame:    state.onFrame,
		OnEvent: func(ev wenyi.WindowEvent) {
			eventsSeen++
		},
	})
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "showcase: Run: %v\n", runErr)
		os.Exit(1)
	}

	// Ensure the latest state is committed before capture/dump.
	check(window.Commit(true), "final commit")

	if *capture != "" {
		if dir := filepath.Dir(*capture); dir != "." && dir != "" {
			check(os.MkdirAll(dir, 0o755), "create capture directory")
		}
		check(window.CaptureBMP(*capture), "capture BMP")
		info, statErr := os.Stat(*capture)
		if statErr == nil {
			fmt.Printf("showcase: captured %s (%d bytes)\n", *capture, info.Size())
		} else {
			fmt.Printf("showcase: captured %s\n", *capture)
		}
	}
	if *tree != "" {
		if dir := filepath.Dir(*tree); dir != "." && dir != "" {
			check(os.MkdirAll(dir, 0o755), "create tree directory")
		}
		dump, dumpErr := window.DumpTree()
		check(dumpErr, "dump tree")
		check(os.WriteFile(*tree, []byte(dump+"\n"), 0o644), "write tree dump")
		fmt.Printf("showcase: tree %s (%d bytes)\n", *tree, len(dump)+1)
	}
	fmt.Printf("showcase: headless=%v renderer=%s clicks=%d components=%d layout_passes=%d window_events=%d\n",
		*headless, *rendererFlag, state.clicks, len(app.ComponentNames()), window.LayoutPasses(), eventsSeen)
}
