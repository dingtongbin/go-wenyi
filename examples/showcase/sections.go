// SPDX-License-Identifier: Apache-2.0

package main

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// showcasePanels returns the ordered panels for a named section. Every panel
// uses the shared buildPanel template and exampleRow grid.
func showcasePanels(sectionID string) []panelSpec {
	switch sectionID {
	case "actions":
		return []panelSpec{
			{
				ID:      "actions.buttons",
				Title:   "Buttons & live events",
				Purpose: "Plain Button/IconButton activation, state styles and a disabled-state switch.",
				Build:   (*uiBuilder).buildActionsButtonsPanel,
			},
			{
				ID:      "actions.feedback",
				Title:   "Spinner & badges",
				Purpose: "A ticking Spinner and plain Badge children driven by the frame loop.",
				Build:   (*uiBuilder).buildActionsFeedbackPanel,
			},
		}
	case "text":
		return []panelSpec{
			{
				ID:      "text.input",
				Title:   "Text input",
				Purpose: "Plain Input with live text status and a public Clear action.",
				Build:   (*uiBuilder).buildTextInputPanel,
			},
			{
				ID:      "text.notes",
				Title:   "Text area",
				Purpose: "Multi-line TextArea inside a column; type to see live byte counts.",
				Build:   (*uiBuilder).buildTextNotesPanel,
			},
		}
	case "selection":
		return []panelSpec{
			{
				ID:      "selection.choices",
				Title:   "Selection controls",
				Purpose: "Checkbox, Toggle and Radio buttons sharing one live state line.",
				Build:   (*uiBuilder).buildSelectionChoicesPanel,
			},
			{
				ID:      "selection.range",
				Title:   "Range & progress",
				Purpose: "Range value updates the ProgressBar through OnValueChange.",
				Build:   (*uiBuilder).buildSelectionRangePanel,
			},
		}
	case "collections":
		return []panelSpec{
			{
				ID:      "collections.list",
				Title:   "List",
				Purpose: "Virtualized List with programmatic append and wrapped selection.",
				Build:   (*uiBuilder).buildCollectionsListPanel,
			},
			{
				ID:      "collections.scroll",
				Title:   "Scroll area & scrollbar",
				Purpose: "Nested ScrollArea plus a standalone ScrollBar on unified defaults.",
				Build:   (*uiBuilder).buildCollectionsScrollPanel,
			},
		}
	case "canvas":
		return []panelSpec{
			{
				ID:      "canvas.canvas",
				Title:   "Canvas",
				Purpose: "Retained display-list escape hatch inside a plain Container.",
				Build:   (*uiBuilder).buildCanvasPanel,
			},
			{
				ID:      "canvas.overlays",
				Title:   "Overlays",
				Purpose: "Modal, Notification and Tooltip mounted under the window root.",
				Build:   (*uiBuilder).buildCanvasOverlaysPanel,
			},
		}
	case "registry":
		return []panelSpec{
			{
				ID:      "registry.registry",
				Title:   "Per-App registry",
				Purpose: "Local sample kit installed with App.Use and created with CreateComponent.",
				Build:   (*uiBuilder).buildRegistryPanel,
			},
			{
				ID:      "registry.composition",
				Title:   "Composition primitives",
				Purpose: "Container, Row, Column, Component, Divider and Spacer in one box.",
				Build:   (*uiBuilder).buildCompositionPanel,
			},
		}
	default:
		return nil
	}
}

func (u *uiBuilder) buildActionsButtonsPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "actions.buttons", "Actions", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.actions.buttons.controls", 8)
		increment := u.button(row, "Increment", u.buttonStyle(100), buttonTextStyle())
		u.name(increment, "showcase.increment")
		u.record(increment.SetHoverStyle(u.buttonStateStyle(100, wenyi.RGB(224, 224, 224), wenyi.RGB(90, 90, 90))))
		u.record(increment.SetPressedStyle(u.buttonStateStyle(100, wenyi.RGB(208, 208, 208), wenyi.RGB(60, 60, 60))))
		u.record(increment.SetDisabledStyle(u.disabledButtonStyle(100)))
		s.increment = increment

		reset := u.button(row, "Reset", u.buttonStyle(78), buttonTextStyle())
		u.name(reset, "showcase.reset")
		s.reset = reset
		iconPlus := u.iconButton(row, "+", u.iconButtonStyle(), buttonTextStyle())
		u.name(iconPlus, "showcase.icon-plus")
		s.iconPlus = iconPlus
		icon := u.iconButton(row, "i", u.iconButtonStyle(), buttonTextStyle())
		u.name(icon, "showcase.icon")
		s.icon = icon

		click := u.text(body, "Clicks: 0", wenyi.NewStyle().Width(u.metrics.controlWidth).Height(statusHeight).FlexShrink(0),
			wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(20, 20, 20)).Wrap(false))
		u.name(click, "showcase.clicks")
		s.click = click
		s.statusText = u.status(body, "showcase.status", "Ready — events update this line")
	})
	u.exampleRow(demo, "actions.disabled", "Disabled", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.actions.disabled.controls", 8)
		disable := u.checkbox(row, "Disable Increment button", false, u.choiceStyle(220), bodyTextStyle())
		u.name(disable, "showcase.disable-increment")
		s.disableIncrement = disable
	})
}

func (u *uiBuilder) buildActionsFeedbackPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "actions.spinner", "Spinner", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.actions.spinner.controls", 10)
		spinner := u.spinner(row, 22, wenyi.NewStyle().Width(22).Height(22).FlexShrink(0))
		u.name(spinner, "showcase.spinner")
		s.spinner = spinner
		u.text(row, "Ticks from OnFrame(dt) each frame",
			wenyi.NewStyle().FlexGrow(1).Height(statusHeight).FlexShrink(1), statusTextStyle())
	})
	u.exampleRow(demo, "actions.badge", "Badge", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.actions.badge.controls", 10)
		badge := u.badge(row, "3 new", u.badgeStyle(), badgeTextStyle())
		u.name(badge, "showcase.badge2")
		u.text(row, "Plain base Badge child",
			wenyi.NewStyle().FlexGrow(1).Height(statusHeight).FlexShrink(1), statusTextStyle())
	})
	u.exampleRow(demo, "actions.note", "Note", func(body *wenyi.Element) {
		u.text(body, "Both controls are plain base components; the frame loop only calls Spinner.Tick(dt).",
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0), mutedWrapTextStyle())
	})
}

func (u *uiBuilder) buildTextInputPanel(demo *wenyi.Element) {
	s := u.state
	const clearWidth float32 = 74
	inputWidth := u.metrics.controlWidth - clearWidth - 8
	u.exampleRow(demo, "text.input", "Name", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.text.input.controls", 8)
		input := u.input(row, "Type a name", "Go", u.inputStyle(inputWidth),
			wenyi.NewTextStyle().Size(14).Color(wenyi.RGB(20, 20, 20)))
		u.name(input, "showcase.input")
		s.input = input
		clear := u.button(row, "Clear", u.buttonStyle(clearWidth), buttonTextStyle())
		u.name(clear, "showcase.clear-input")
		s.clearInput = clear
		s.inputStatus = u.status(body, "showcase.input.status", "input: Go")
	})
	u.exampleRow(demo, "text.events", "Events", func(body *wenyi.Element) {
		u.text(body, "Text events update the status line; Clear resets the field.",
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0), mutedWrapTextStyle())
	})
}

func (u *uiBuilder) buildTextNotesPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "text.notes", "Notes", func(body *wenyi.Element) {
		notes := u.textArea(body, "Notes (multi-line text area)",
			"Plain base TextArea inside a Column.\nType to see live text events.",
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(72).Padding(6).FlexShrink(0).
				Background(wenyi.RGB(255, 255, 255)).Border(1, wenyi.RGB(118, 118, 118)).Radius(4),
			wenyi.NewTextStyle().Size(13).Color(wenyi.RGB(20, 20, 20)).Wrap(true))
		u.name(notes, "showcase.notes")
		s.notes = notes
		s.notesStatus = u.status(body, "showcase.notes.status", "notes: ready")
	})
}

func (u *uiBuilder) buildSelectionChoicesPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "selection.flags", "Flags", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.selection.flags.controls", 8)
		checkBox := u.checkbox(row, "Checkbox", false, u.choiceStyle(132), bodyTextStyle())
		u.name(checkBox, "showcase.checkbox")
		s.checkBox = checkBox
		toggle := u.toggle(row, "Toggle", false, u.choiceStyle(112), bodyTextStyle())
		u.name(toggle, "showcase.toggle")
		s.toggle = toggle
	})
	u.exampleRow(demo, "selection.radio", "Radio", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.selection.radio.controls", 8)
		radioA := u.radio(row, "Radio A", true, 1, u.choiceStyle(96), bodyTextStyle())
		u.name(radioA, "showcase.radio-a")
		s.radioA = radioA
		radioB := u.radio(row, "Radio B", false, 1, u.choiceStyle(96), bodyTextStyle())
		u.name(radioB, "showcase.radio-b")
		s.radioB = radioB
		s.selectStatus = u.status(body, "showcase.select.status", "selection: checkbox=false toggle=false radio=A")
	})
}

func (u *uiBuilder) buildSelectionRangePanel(demo *wenyi.Element) {
	s := u.state
	rangeWidth := u.metrics.controlWidth
	if rangeWidth > 320 {
		rangeWidth = 320
	}
	u.exampleRow(demo, "selection.range", "Range", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.selection.range.controls", 8)
		rangeEl := u.rangeEl(row, 35, 0, 100, 1,
			wenyi.NewStyle().Width(rangeWidth).Height(28).FlexShrink(0).Cursor(wenyi.CursorHand))
		u.name(rangeEl, "showcase.range")
		s.rangeEl = rangeEl
		s.rangeStatus = u.status(body, "showcase.range.status", "range: 35")
	})
	u.exampleRow(demo, "selection.progress", "Progress", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.selection.progress.controls", 8)
		progress := u.progressBar(row, 0.35, false, wenyi.NewStyle().Width(rangeWidth).Height(12).FlexShrink(0).
			Background(wenyi.RGB(226, 226, 226)).Border(1, wenyi.RGB(180, 180, 180)).Radius(6))
		u.name(progress, "showcase.progress")
		s.progress = progress
	})
}

func (u *uiBuilder) buildCollectionsListPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "collections.list", "Items", func(body *wenyi.Element) {
		list := u.list(body, listHeight, listItemHeight,
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(listHeight).FlexShrink(0).
				Background(wenyi.RGB(255, 255, 255)).Border(1, wenyi.RGB(210, 210, 210)).Radius(4).
				Overflow(wenyi.OverflowHidden),
			bodyTextStyle())
		u.name(list, "showcase.list")
		s.list = list
		for i := 1; i <= 8; i++ {
			s.items++
			u.record(list.AppendItem(fmt.Sprintf("List item %d", i)))
		}
	})
	u.exampleRow(demo, "collections.list-actions", "Actions", func(body *wenyi.Element) {
		scope := u.focusScope(body, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0).Gap(8))
		u.name(scope, "showcase.list.focus-scope")
		s.listScope = scope
		appendButton := u.button(scope, "Append item", u.buttonStyle(104), buttonTextStyle())
		u.name(appendButton, "showcase.append-item")
		s.appendButton = appendButton
		nextButton := u.button(scope, "Select next", u.buttonStyle(104), buttonTextStyle())
		u.name(nextButton, "showcase.select-next")
		s.nextButton = nextButton
		u.record(scope.AddFocusable(appendButton))
		u.record(scope.AddFocusable(nextButton))
		s.listStatus = u.status(body, "showcase.list.status", "selected: none")
	})
}

func (u *uiBuilder) buildCollectionsScrollPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "collections.scroll", "Content", func(body *wenyi.Element) {
		row := u.row(body, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignStart).
			Width(u.metrics.controlWidth).Height(scrollViewport).FlexShrink(0).Gap(8))
		u.name(row, "showcase.row.collections.scroll.controls")
		area := u.scrollArea(row, 0, true, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
			FlexGrow(1).FlexShrink(1).FlexBasis(0).Height(scrollViewport).
			Background(wenyi.RGB(255, 255, 255)).Border(1, wenyi.RGB(210, 210, 210)).Radius(4).
			Overflow(wenyi.OverflowHidden))
		u.name(area, "showcase.scrollarea")
		s.area = area
		scrollContent := u.column(area, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
			WidthPercent(100).FlexShrink(0).Gap(2).Padding(4))
		for i := 1; i <= 10; i++ {
			u.text(scrollContent, fmt.Sprintf("Scroll row %d · wheel or ScrollBy/ScrollTo", i),
				wenyi.NewStyle().WidthPercent(100).Height(22).FlexShrink(0), statusTextStyle())
		}
		// Standalone ScrollBar: unified core defaults, no style overrides.
		scrollBar := u.scrollBar(row, true, 0.2, 0, 1, 0, wenyi.NewStyle())
		u.name(scrollBar, "showcase.scrollbar")
		s.scrollBar = scrollBar
		s.scroll = scrollBar
		s.scrollStatus = u.status(body, "showcase.scroll.status", "scroll offset: 0")
	})
	u.exampleRow(demo, "collections.scroll-actions", "Controls", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.collections.scroll-actions.controls", 8)
		down := u.button(row, "Scroll +40", u.buttonStyle(96), buttonTextStyle())
		u.name(down, "showcase.scroll-down")
		s.scrollDown = down
		up := u.button(row, "Scroll -40", u.buttonStyle(96), buttonTextStyle())
		u.name(up, "showcase.scroll-up")
		s.scrollUp = up
	})
}

func (u *uiBuilder) buildCanvasPanel(demo *wenyi.Element) {
	u.exampleRow(demo, "canvas.canvas", "Canvas", func(body *wenyi.Element) {
		box := u.container(body, wenyi.NewStyle().Display(wenyi.DisplayBlock).
			Width(u.metrics.controlWidth).Height(canvasHeight).FlexShrink(0).
			Background(wenyi.RGB(250, 250, 250)).Border(1, wenyi.RGB(210, 210, 210)).Radius(4).Padding(4))
		u.name(box, "showcase.canvas.box")
		canvas, err := wenyi.NewCanvas(box, wenyi.NewStyle().WidthPercent(100).HeightPercent(100))
		if err != nil {
			u.record(err)
			return
		}
		innerW := u.metrics.controlWidth - 10
		innerH := canvasHeight - 10
		err = canvas.Update(func(d *wenyi.CanvasDraw) {
			d.BeginPath()
			d.Rect(4, 5, 104, 48, 8, 8)
			d.Fill(wenyi.RGB(228, 236, 248))
			d.Stroke(1.5, wenyi.RGB(70, 100, 160))
			d.BeginPath()
			d.Circle(30, 30, 13)
			d.Fill(wenyi.RGB(70, 110, 190))
			d.BeginPath()
			d.Ellipse(72, 30, 16, 9)
			d.Fill(wenyi.RGB(220, 150, 70))
			d.BeginPath()
			d.MoveTo(6, innerH-16)
			d.QuadTo(26, innerH-28, 46, innerH-14)
			d.CubicTo(58, innerH-30, 74, innerH-10, 94, innerH-22)
			d.Stroke(2, wenyi.RGB(60, 60, 60))
			d.Save()
			d.Translate(118, 12)
			d.BeginPath()
			clipW := innerW - 118 - 8
			if clipW < 60 {
				clipW = 60
			}
			d.Rect(0, 0, clipW, 48, 6, 6)
			d.Clip()
			d.SetOpacity(0.95)
			d.DrawText("Retained Canvas display list", 8, 28,
				wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(30, 30, 30)))
			d.Restore()
		})
		u.record(err)
	})
}

func (u *uiBuilder) buildCanvasOverlaysPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "canvas.overlays", "Overlays", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.canvas.overlays.controls", 8)
		openDialog := u.button(row, "Open dialog", u.buttonStyle(104), buttonTextStyle())
		u.name(openDialog, "showcase.open-dialog")
		s.openDialog = openDialog
		notifyButton := u.button(row, "Notify", u.buttonStyle(84), buttonTextStyle())
		u.name(notifyButton, "showcase.notify")
		s.notifyButton = notifyButton
		tooltipButton := u.button(row, "Tooltip", u.buttonStyle(84), buttonTextStyle())
		u.name(tooltipButton, "showcase.tooltip-button")
		s.tooltipButton = tooltipButton
		s.overlayState = u.status(body, "showcase.overlay.status", "overlays closed")
	})
	u.exampleRow(demo, "canvas.note", "Note", func(body *wenyi.Element) {
		u.text(body, "Modal, Notification and Tooltip live under the window root and are placed by the core overlay pass.",
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0), mutedWrapTextStyle())
	})
}

func (u *uiBuilder) buildRegistryPanel(demo *wenyi.Element) {
	s := u.state
	u.exampleRow(demo, "registry.kit", "Kit", func(body *wenyi.Element) {
		row := u.controlRow(body, "showcase.row.registry.kit.controls", 8)
		stat, err := u.app.CreateComponent("sample.stat", row, sampleStatProps{
			Label: "Kit component",
			Value: "sample.stat",
		})
		if err != nil {
			u.record(err)
			return
		}
		if err := stat.Err(); err != nil {
			u.record(err)
			return
		}
		u.name(stat, "showcase.sample-stat")
		s.sampleStat = stat
	})
	u.exampleRow(demo, "registry.direct", "Direct", func(body *wenyi.Element) {
		row := u.row(body, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0).Gap(8))
		u.name(row, "showcase.row.registry.direct.controls")
		u.text(row, "direct base components:", wenyi.NewStyle().Width(150).Height(22).FlexShrink(0), labelTextStyle())
		badge := u.badge(row, "Row + Text + Badge", u.badgeStyle(), badgeTextStyle())
		u.name(badge, "showcase.registry.direct.badge")
		status := fmt.Sprintf("registry: %d registered · per-App · no global registry", len(u.app.ComponentNames()))
		s.registryText = u.status(body, "showcase.registry.status", status)
	})
}

func (u *uiBuilder) buildCompositionPanel(demo *wenyi.Element) {
	u.exampleRow(demo, "registry.composition", "Primitives", func(body *wenyi.Element) {
		// TypeContainer is a plain box (column layout by default); the visible
		// row composition lives in one explicit Row child.
		box := u.container(body, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStretch).
			Width(u.metrics.controlWidth).Height(64).FlexShrink(0).PaddingHV(8, 10).
			Background(wenyi.RGB(255, 255, 255)).Border(1, wenyi.RGB(210, 210, 210)).Radius(4))
		u.name(box, "showcase.composition.box")
		row := u.row(box, wenyi.NewStyle().Display(wenyi.DisplayRow).AlignItems(wenyi.AlignCenter).
			Width(u.metrics.controlWidth-22).Height(46).FlexShrink(0).Gap(8))
		u.name(row, "showcase.composition.row")
		component := u.component(row, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStart).
			Gap(1).FlexShrink(0))
		u.name(component, "showcase.composition.component")
		u.text(component, "Component", wenyi.NewStyle().Height(16),
			wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(20, 20, 20)).Wrap(false))
		u.text(component, "plain wrapper", wenyi.NewStyle().Height(14),
			wenyi.NewTextStyle().Size(11).Color(wenyi.RGB(85, 85, 85)).Wrap(false))
		u.divider(row, true, 1, wenyi.RGB(210, 210, 210), wenyi.NewStyle().Width(1).Height(22).FlexShrink(0))
		column := u.column(row, wenyi.NewStyle().Display(wenyi.DisplayColumn).AlignItems(wenyi.AlignStart).
			Gap(1).FlexShrink(0))
		u.text(column, "Row + Column", wenyi.NewStyle().Height(16),
			wenyi.NewTextStyle().Size(12).Color(wenyi.RGB(20, 20, 20)).Wrap(false))
		u.text(column, "Divider + Spacer", wenyi.NewStyle().Height(14),
			wenyi.NewTextStyle().Size(11).Color(wenyi.RGB(85, 85, 85)).Wrap(false))
		u.spacer(row, 4, false, wenyi.NewStyle())
		badge := u.badge(row, "base", u.badgeStyle(), badgeTextStyle())
		u.name(badge, "showcase.composition.badge")
	})
	u.exampleRow(demo, "registry.composition-note", "Note", func(body *wenyi.Element) {
		u.text(body, "Container, Row, Column, Component, Divider and Spacer compose every section and panel on this page.",
			wenyi.NewStyle().Width(u.metrics.controlWidth).Height(controlHeight).FlexShrink(0), mutedWrapTextStyle())
	})
}

// ---- Event wiring ----------------------------------------------------------

func (u *uiBuilder) wireEvents() {
	s := u.state
	setStatus := func(message string) {
		if s.statusText != nil {
			u.record(s.statusText.SetText(message))
		}
		if s.appStatus != nil {
			u.record(s.appStatus.SetText(message))
		}
	}
	updateSelection := func() {
		radioName := "A"
		if s.radioB.Checked() && !s.radioA.Checked() {
			radioName = "B"
		}
		u.record(s.selectStatus.SetText(fmt.Sprintf("selection: checkbox=%v toggle=%v radio=%s",
			s.checkBox.Checked(), s.toggle.Checked(), radioName)))
	}

	_, _ = s.increment.OnActivate(func(wenyi.Event) {
		s.clicks++
		u.record(s.click.SetText(fmt.Sprintf("Clicks: %d", s.clicks)))
		setStatus(fmt.Sprintf("Increment activated (%d)", s.clicks))
	})
	_, _ = s.reset.OnActivate(func(wenyi.Event) {
		s.clicks = 0
		u.record(s.click.SetText("Clicks: 0"))
		u.record(s.rangeEl.SetValue(35.0))
		u.record(s.progress.SetProgress(0.35))
		u.record(s.rangeStatus.SetText("range: 35"))
		u.record(s.checkBox.SetChecked(false))
		u.record(s.toggle.SetChecked(false))
		u.record(s.radioA.SetChecked(true))
		updateSelection()
		setStatus("Reset programmatically via public actions")
	})
	_, _ = s.iconPlus.OnActivate(func(wenyi.Event) {
		s.clicks++
		u.record(s.click.SetText(fmt.Sprintf("Clicks: %d", s.clicks)))
		setStatus(fmt.Sprintf("Icon button + activated (%d)", s.clicks))
	})
	_, _ = s.icon.OnActivate(func(wenyi.Event) {
		u.record(s.overlayState.SetText("icon button activated"))
		setStatus("Info icon button activated")
	})
	_, _ = s.disableIncrement.OnToggle(func(disabled bool) {
		u.record(s.increment.SetEnabled(!disabled))
		if disabled {
			setStatus("Increment disabled via SetEnabled(false)")
		} else {
			setStatus("Increment enabled again")
		}
	})
	updateInputStatus := func(prefix string) {
		value := s.input.StringValue()
		if len(value) > 22 {
			value = value[:22] + "..."
		}
		if prefix == "input cleared" && value == "" {
			u.record(s.inputStatus.SetText("input cleared"))
			return
		}
		u.record(s.inputStatus.SetText(prefix + ": " + value))
	}
	_, _ = s.input.Subscribe(wenyi.EventClassMask(wenyi.EventClassText), 0, func(ev wenyi.Event) {
		if ev.Flags&wenyi.EventFlagRawInput == 0 {
			updateInputStatus("input")
		}
	})
	_, _ = s.clearInput.OnActivate(func(wenyi.Event) {
		u.record(s.input.Clear())
		updateInputStatus("input cleared")
	})
	_, _ = s.notes.OnTextInput(func(text string) {
		u.record(s.notesStatus.SetText(fmt.Sprintf("notes: %d bytes (last event %d bytes)",
			len(s.notes.StringValue()), len(text))))
	})
	_, _ = s.checkBox.OnToggle(func(bool) { updateSelection() })
	_, _ = s.toggle.OnToggle(func(bool) { updateSelection() })
	_, _ = s.radioA.OnSelect(func(int64) { updateSelection() })
	_, _ = s.radioB.OnSelect(func(int64) { updateSelection() })
	_, _ = s.rangeEl.OnValueChange(func(value float64) {
		u.record(s.rangeStatus.SetText(fmt.Sprintf("range: %.0f", value)))
		u.record(s.progress.SetProgress(value / 100.0))
	})
	_, _ = s.list.OnSelect(func(index int64) {
		u.record(s.listStatus.SetText(fmt.Sprintf("selected: %d (%d items)", index, s.list.ItemCount())))
	})
	_, _ = s.appendButton.OnActivate(func(wenyi.Event) {
		s.items++
		u.record(s.list.AppendItem(fmt.Sprintf("List item %d", s.items)))
		u.record(s.listStatus.SetText(fmt.Sprintf("appended item %d (%d items)", s.items, s.list.ItemCount())))
	})
	_, _ = s.nextButton.OnActivate(func(wenyi.Event) {
		count := s.list.ItemCount()
		if count > 0 {
			next := s.list.SelectedIndex() + 1
			if next < 0 || next >= count {
				next = 0
			}
			u.record(s.list.Select(next))
		}
	})
	updateScroll := func(prefix string) {
		u.record(s.scrollStatus.SetText(fmt.Sprintf("%s — offset: %.0f / max %.0f",
			prefix, s.area.Offset(), s.area.MaxOffset())))
	}
	_, _ = s.area.OnScroll(func(float64) { updateScroll("scrolled") })
	_, _ = s.scrollDown.OnActivate(func(wenyi.Event) {
		u.record(s.area.ScrollBy(40))
		updateScroll("ScrollBy +40")
	})
	_, _ = s.scrollUp.OnActivate(func(wenyi.Event) {
		u.record(s.area.ScrollBy(-40))
		updateScroll("ScrollBy -40")
	})
	_, _ = s.openDialog.OnActivate(func(wenyi.Event) {
		if s.modal.Open() {
			u.record(s.modal.Hide())
			u.record(s.overlayState.SetText("modal hidden"))
		} else {
			u.record(s.modal.Show())
			u.record(s.overlayState.SetText("modal open"))
		}
	})
	_, _ = s.confirmButton.OnActivate(func(wenyi.Event) { u.record(s.modal.Confirm()) })
	_, _ = s.cancelButton.OnActivate(func(wenyi.Event) { u.record(s.modal.Cancel()) })
	_, _ = s.modal.Subscribe(wenyi.EventClassMask(wenyi.EventClassActivation), wenyi.EventConfirmed, func(wenyi.Event) {
		u.record(s.overlayState.SetText("modal confirmed"))
	})
	_, _ = s.modal.Subscribe(wenyi.EventClassMask(wenyi.EventClassActivation), wenyi.EventCanceled, func(wenyi.Event) {
		u.record(s.overlayState.SetText("modal canceled"))
	})
	_, _ = s.notifyButton.OnActivate(func(wenyi.Event) {
		u.record(s.notify.Show())
		u.record(s.overlayState.SetText("notification shown"))
	})
	_, _ = s.dismissButton.OnActivate(func(wenyi.Event) {
		u.record(s.notify.Dismiss())
		u.record(s.overlayState.SetText("notification dismissed"))
	})
	_, _ = s.notify.OnDismissed(func(wenyi.Event) {
		u.record(s.overlayState.SetText("notification dismissed"))
	})
	_, _ = s.tooltipButton.OnActivate(func(wenyi.Event) {
		if s.tooltip.Open() {
			u.record(s.tooltip.Hide())
			u.record(s.overlayState.SetText("tooltip hidden"))
		} else {
			u.record(s.tooltip.Show())
			u.record(s.overlayState.SetText("tooltip shown"))
		}
	})

	// Initial live labels.
	setStatus("Ready — events update this line")
	u.record(s.scrollStatus.SetText("scroll offset: 0"))
	u.record(s.selectStatus.SetText("selection: checkbox=false toggle=false radio=A"))
}

func (s *showcaseState) onFrame(dt float64) {
	if s.spinner != nil {
		_ = s.spinner.Tick(dt)
	}
}
