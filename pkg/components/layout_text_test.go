// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func rootChildCount(t *testing.T, root *wenyi.Element) int {
	t.Helper()
	children, err := root.Children()
	if err != nil {
		t.Fatalf("root.Children: %v", err)
	}
	return len(children)
}

func TestLayoutConstructorsAndNativeStyleMapping(t *testing.T) {
	_, window, root := newTestWindow(t)

	// All constructors reject nil and stale parents with structured errors.
	nilParentCalls := []struct {
		name string
		call func() (*wenyi.Element, error)
	}{
		{"NewStack", func() (*wenyi.Element, error) { return NewStack(nil, StackOptions{}) }},
		{"NewBox", func() (*wenyi.Element, error) { return NewBox(nil, BaseOptions{}) }},
		{"NewRow", func() (*wenyi.Element, error) { return NewRow(nil, BaseOptions{}) }},
		{"NewColumn", func() (*wenyi.Element, error) { return NewColumn(nil, BaseOptions{}) }},
		{"NewSpacer", func() (*wenyi.Element, error) { return NewSpacer(nil, 8, true, BaseOptions{}) }},
		{"NewDivider", func() (*wenyi.Element, error) {
			return NewDivider(nil, false, 1, wenyi.RGB(1, 2, 3), BaseOptions{})
		}},
		{"NewScrollArea", func() (*wenyi.Element, error) { return NewScrollArea(nil, true, BaseOptions{}) }},
		{"NewScrollBar", func() (*wenyi.Element, error) { return NewScrollBar(nil, false, BaseOptions{}) }},
		{"NewText", func() (*wenyi.Element, error) { return NewText(nil, TextOptions{Text: "x"}) }},
		{"NewLabel", func() (*wenyi.Element, error) { return NewLabel(nil, TextOptions{Text: "x"}) }},
		{"NewIcon", func() (*wenyi.Element, error) { return NewIcon(nil, IconOptions{Glyph: "+"}) }},
		{"NewButton", func() (*wenyi.Element, error) { return NewButton(nil, ButtonOptions{Label: "x"}) }},
		{"NewIconButton", func() (*wenyi.Element, error) { return NewIconButton(nil, ButtonOptions{Label: "x"}) }},
	}
	for _, tc := range nilParentCalls {
		if _, err := tc.call(); err == nil {
			t.Fatalf("%s(nil parent) expected error", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	stale, err := NewBox(root, BaseOptions{})
	if err != nil {
		t.Fatalf("stale parent NewBox: %v", err)
	}
	if err := stale.Destroy(); err != nil {
		t.Fatalf("destroy stale parent: %v", err)
	}
	requireStatus(t, func() error {
		_, err := NewBox(stale, BaseOptions{})
		return err
	}(), wenyi.StatusInvalidHandle)
	requireStatus(t, func() error {
		_, err := NewText(stale, TextOptions{Text: "x"})
		return err
	}(), wenyi.StatusInvalidHandle)

	// Invalid option values are rejected as structured errors and do not leave
	// partial nodes under the parent.
	before := rootChildCount(t, root)
	invalidCalls := []struct {
		name string
		call func() error
		want wenyi.Status
	}{
		{"stack direction", func() error {
			_, err := NewStack(root, StackOptions{Direction: StackDirection(99)})
			return err
		}, wenyi.StatusInvalidArgument},
		{"stack gap negative", func() error {
			_, err := NewStack(root, StackOptions{Gap: -1})
			return err
		}, wenyi.StatusInvalidArgument},
		{"stack gap NaN", func() error {
			_, err := NewStack(root, StackOptions{Gap: float32(math.NaN())})
			return err
		}, wenyi.StatusInvalidArgument},
		{"stack padding negative", func() error {
			_, err := NewStack(root, StackOptions{Padding: [4]float32{0, -1, 0, 0}})
			return err
		}, wenyi.StatusInvalidArgument},
		{"stack align", func() error {
			_, err := NewStack(root, StackOptions{Align: wenyi.Align(99)})
			return err
		}, wenyi.StatusInvalidArgument},
		{"stack justify", func() error {
			_, err := NewStack(root, StackOptions{Justify: wenyi.Justify(99)})
			return err
		}, wenyi.StatusInvalidArgument},
		{"spacer negative", func() error {
			_, err := NewSpacer(root, -1, false, BaseOptions{})
			return err
		}, wenyi.StatusInvalidArgument},
		{"spacer NaN", func() error {
			_, err := NewSpacer(root, float32(math.NaN()), false, BaseOptions{})
			return err
		}, wenyi.StatusInvalidArgument},
		{"divider negative", func() error {
			_, err := NewDivider(root, false, -1, wenyi.RGB(0, 0, 0), BaseOptions{})
			return err
		}, wenyi.StatusInvalidArgument},
		{"divider Inf", func() error {
			_, err := NewDivider(root, false, float32(math.Inf(1)), wenyi.RGB(0, 0, 0), BaseOptions{})
			return err
		}, wenyi.StatusInvalidArgument},
		{"label invalid a11y role", func() error {
			_, err := NewLabel(root, TextOptions{Text: "bad", BaseOptions: BaseOptions{
				A11y: A11yOptions{Role: wenyi.A11yRole(999), Name: "bad"},
			}})
			return err
		}, wenyi.StatusInvalidArgument},
		{"text invalid style", func() error {
			bad := wenyi.NewStyle().Width(float32(math.NaN()))
			_, err := NewText(root, TextOptions{Text: "bad", BaseOptions: BaseOptions{Style: &bad}})
			return err
		}, wenyi.StatusInvalidArgument},
		{"text NUL", func() error {
			_, err := NewText(root, TextOptions{Text: "bad\x00text"})
			return err
		}, wenyi.StatusInvalidArgument},
		{"label invalid UTF-8", func() error {
			_, err := NewLabel(root, TextOptions{Text: string([]byte{0xff, 0xfe})})
			return err
		}, wenyi.StatusInvalidArgument},
		{"icon invalid glyph UTF-8", func() error {
			_, err := NewIcon(root, IconOptions{Glyph: string([]byte{0xff})})
			return err
		}, wenyi.StatusInvalidArgument},
		{"icon no content", func() error {
			_, err := NewIcon(root, IconOptions{})
			return err
		}, wenyi.StatusInvalidArgument},
		{"icon size negative", func() error {
			_, err := NewIcon(root, IconOptions{Glyph: "+", Size: -1})
			return err
		}, wenyi.StatusInvalidArgument},
		{"icon size NaN", func() error {
			_, err := NewIcon(root, IconOptions{Glyph: "+", Size: float32(math.NaN())})
			return err
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidCalls {
		if err := tc.call(); err == nil {
			t.Fatalf("%s expected error", tc.name)
		} else {
			requireStatus(t, err, tc.want)
		}
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("invalid constructors leaked nodes: children %d -> %d", before, after)
	}

	// Native style mapping and actual native layout for a vertical stack.
	palette := PlainPalette()
	baseStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(10).Top(10).
		Width(200).Height(100).
		Background(palette.Surface)
	textStyle := wenyi.NewTextStyle().Size(15).Color(palette.Text)
	recipe := Recipe{Base: baseStyle, Text: textStyle}
	stack, err := NewStack(root, StackOptions{
		Direction: StackVertical,
		Gap:       8,
		Padding:   [4]float32{4, 6, 4, 6},
		Align:     wenyi.AlignCenter,
		Justify:   wenyi.JustifySpaceBetween,
		Clip:      true,
		BaseOptions: BaseOptions{
			DebugName: "vertical-stack",
			Recipe:    &recipe,
		},
	})
	if err != nil {
		t.Fatalf("NewStack vertical: %v", err)
	}
	requireAlive(t, stack, testTypeColumn, root, "NewStack vertical")
	if stack.TextStyle() != textStyle {
		t.Fatal("NewStack did not apply recipe text style")
	}
	child1, err := NewBox(stack, BaseOptions{Style: stylePtr(wenyi.NewStyle().Width(50).Height(20).FlexShrink(0))})
	if err != nil {
		t.Fatalf("stack child1: %v", err)
	}
	child2, err := NewBox(stack, BaseOptions{Style: stylePtr(wenyi.NewStyle().Width(60).Height(24).FlexShrink(0))})
	if err != nil {
		t.Fatalf("stack child2: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit stack: %v", err)
	}
	stackComputed, err := stack.ComputedStyle()
	if err != nil {
		t.Fatalf("stack ComputedStyle: %v", err)
	}
	if stackComputed.Display != wenyi.DisplayColumn {
		t.Fatalf("stack display = %v, want column", stackComputed.Display)
	}
	requireNear(t, stackComputed.Gap, 8, "stack gap")
	if stackComputed.Padding != [4]float32{4, 6, 4, 6} {
		t.Fatalf("stack padding = %v, want [4 6 4 6]", stackComputed.Padding)
	}
	if stackComputed.AlignItems != wenyi.AlignCenter ||
		stackComputed.JustifyContent != wenyi.JustifySpaceBetween ||
		stackComputed.OverflowX != wenyi.OverflowHidden ||
		stackComputed.OverflowY != wenyi.OverflowHidden {
		t.Fatalf("stack computed style = %+v", stackComputed)
	}
	if stackComputed.Background != palette.Surface || stack.DebugName() != "vertical-stack" {
		t.Fatalf("stack background/debug = %v/%q", stackComputed.Background, stack.DebugName())
	}
	stackRect, err := stack.Layout()
	if err != nil {
		t.Fatalf("stack.Layout: %v", err)
	}
	if stackRect != (wenyi.Rect{X: 10, Y: 10, W: 200, H: 100}) {
		t.Fatalf("stack layout = %+v", stackRect)
	}
	c1, err := child1.Layout()
	if err != nil {
		t.Fatalf("child1.Layout: %v", err)
	}
	c2, err := child2.Layout()
	if err != nil {
		t.Fatalf("child2.Layout: %v", err)
	}
	// Padding top 4 starts content at y=14. With height 100, 8px gap and
	// space-between justification, the free main-axis space (40px) is
	// distributed between the two children after the explicit gap:
	// child2 y = 14 + 20 + 8 + 40 = 82.
	if c1.Y != 14 || c2.Y != 82 {
		t.Fatalf("stack child vertical layouts = %+v / %+v", c1, c2)
	}
	if c1.W != 50 || c1.H != 20 || c2.W != 60 || c2.H != 24 {
		t.Fatalf("stack child sizes = %+v / %+v", c1, c2)
	}
	if c1.X < 16 || c2.X < 16 || c1.X+c1.W > 194.01 || c2.X+c2.W > 194.01 {
		t.Fatalf("stack centered children outside content box: %+v / %+v", c1, c2)
	}

	horizontal, err := NewStack(root, StackOptions{
		Direction: StackHorizontal,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(120).Height(40)),
		},
	})
	if err != nil {
		t.Fatalf("NewStack horizontal: %v", err)
	}
	requireAlive(t, horizontal, testTypeRow, root, "NewStack horizontal")
	row, err := NewRow(root, BaseOptions{DebugName: "row"})
	if err != nil {
		t.Fatalf("NewRow: %v", err)
	}
	requireAlive(t, row, testTypeRow, root, "NewRow")
	column, err := NewColumn(root, BaseOptions{DebugName: "column"})
	if err != nil {
		t.Fatalf("NewColumn: %v", err)
	}
	requireAlive(t, column, testTypeColumn, root, "NewColumn")
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit row/column: %v", err)
	}
	horizontalComputed, err := horizontal.ComputedStyle()
	if err != nil {
		t.Fatalf("horizontal ComputedStyle: %v", err)
	}
	if horizontalComputed.Display != wenyi.DisplayRow ||
		horizontalComputed.AlignItems != wenyi.AlignStart ||
		horizontalComputed.JustifyContent != wenyi.JustifyStart ||
		horizontalComputed.OverflowX != wenyi.OverflowVisible ||
		horizontalComputed.OverflowY != wenyi.OverflowVisible {
		t.Fatalf("horizontal stack computed style = %+v", horizontalComputed)
	}
	requireNear(t, horizontalComputed.Gap, 0, "horizontal default gap")
	if horizontalComputed.Padding != ([4]float32{}) {
		t.Fatalf("horizontal default padding = %v", horizontalComputed.Padding)
	}
	rowComputed, err := row.ComputedStyle()
	if err != nil || rowComputed.Display != wenyi.DisplayRow {
		t.Fatalf("row display = %+v err=%v", rowComputed.Display, err)
	}
	columnComputed, err := column.ComputedStyle()
	if err != nil || columnComputed.Display != wenyi.DisplayColumn {
		t.Fatalf("column display = %+v err=%v", columnComputed.Display, err)
	}

	spacer, err := NewSpacer(root, 12, true, BaseOptions{DebugName: "spacer"})
	if err != nil {
		t.Fatalf("NewSpacer: %v", err)
	}
	requireAlive(t, spacer, testTypeSpacer, root, "NewSpacer")
	if spacer.Size() != 12 || !spacer.Vertical() {
		t.Fatalf("spacer size/vertical = %v/%v", spacer.Size(), spacer.Vertical())
	}
	divider, err := NewDivider(root, false, 2, palette.Border, BaseOptions{DebugName: "divider"})
	if err != nil {
		t.Fatalf("NewDivider: %v", err)
	}
	requireAlive(t, divider, testTypeDivider, root, "NewDivider")
	if divider.Thickness() != 2 || divider.Vertical() || divider.Color() != palette.Border {
		t.Fatalf("divider thickness/vertical/color = %v/%v/%v", divider.Thickness(), divider.Vertical(), divider.Color())
	}
	scrollArea, err := NewScrollArea(root, true, BaseOptions{})
	if err != nil {
		t.Fatalf("NewScrollArea: %v", err)
	}
	requireAlive(t, scrollArea, testTypeScrollArea, root, "NewScrollArea")
	if !scrollArea.Vertical() {
		t.Fatal("ScrollArea vertical flag is false")
	}
	scrollBar, err := NewScrollBar(root, false, BaseOptions{})
	if err != nil {
		t.Fatalf("NewScrollBar: %v", err)
	}
	requireAlive(t, scrollBar, testTypeScrollBar, root, "NewScrollBar")
	if scrollBar.Vertical() {
		t.Fatal("ScrollBar vertical flag is true")
	}
}

func TestTextAndLabelConstructors(t *testing.T) {
	_, window, root := newTestWindow(t)

	baseStyle := wenyi.NewStyle().Width(160).Height(28).Background(wenyi.RGB(250, 250, 250))
	textStyle := wenyi.NewTextStyle().Size(18).Color(wenyi.RGB(20, 30, 40))
	text, err := NewText(root, TextOptions{
		Text:       "Hello world",
		Selectable: true,
		BaseOptions: BaseOptions{
			DebugName: "greeting",
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleGeneric,
				Name:        "Greeting",
				Description: "Greeting text",
			},
			Style:     &baseStyle,
			TextStyle: &textStyle,
		},
	})
	if err != nil {
		t.Fatalf("NewText: %v", err)
	}
	requireAlive(t, text, testTypeText, root, "NewText")
	if text.Text() != "Hello world" || !text.Selectable() || text.DebugName() != "greeting" {
		t.Fatalf("text state = %q selectable=%v debug=%q", text.Text(), text.Selectable(), text.DebugName())
	}
	if text.Style() != baseStyle || text.TextStyle() != textStyle {
		t.Fatal("NewText did not apply explicit Style/TextStyle")
	}
	a11y, err := text.A11y()
	if err != nil {
		t.Fatalf("text A11y: %v", err)
	}
	if a11y.Role != wenyi.A11yRoleGeneric || a11y.Name != "Greeting" || a11y.Description != "Greeting text" {
		t.Fatalf("text a11y = %+v", a11y)
	}

	plainText, err := NewText(root, TextOptions{Text: "plain"})
	if err != nil {
		t.Fatalf("plain NewText: %v", err)
	}
	requireAlive(t, plainText, testTypeText, root, "plain NewText")
	if plainText.Text() != "plain" || plainText.Selectable() {
		t.Fatalf("plain text = %q selectable=%v", plainText.Text(), plainText.Selectable())
	}
	plainA11y, err := plainText.A11y()
	if err != nil || plainA11y.Role != wenyi.A11yRoleLabel || plainA11y.Name != "plain" {
		t.Fatalf("plain text a11y = %+v err=%v, want default label role and text-name fallback", plainA11y, err)
	}

	label, err := NewLabel(root, TextOptions{
		Text:       "Field label",
		Selectable: true,
		BaseOptions: BaseOptions{
			DebugName: "field-label",
			A11y: A11yOptions{
				Name:        "Field name",
				Description: "Field description",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewLabel: %v", err)
	}
	requireAlive(t, label, testTypeText, root, "NewLabel")
	if label.Text() != "Field label" || !label.Selectable() || label.DebugName() != "field-label" {
		t.Fatalf("label state = %q selectable=%v debug=%q", label.Text(), label.Selectable(), label.DebugName())
	}
	labelA11y, err := label.A11y()
	if err != nil {
		t.Fatalf("label A11y: %v", err)
	}
	if labelA11y.Role != wenyi.A11yRoleLabel || labelA11y.Name != "Field name" ||
		labelA11y.Description != "Field description" {
		t.Fatalf("label a11y = %+v", labelA11y)
	}

	overrideRole, err := NewLabel(root, TextOptions{
		Text: "Generic label",
		BaseOptions: BaseOptions{
			A11y: A11yOptions{Role: wenyi.A11yRoleGeneric},
		},
	})
	if err != nil {
		t.Fatalf("NewLabel override role: %v", err)
	}
	overrideA11y, err := overrideRole.A11y()
	if err != nil || overrideA11y.Role != wenyi.A11yRoleGeneric || overrideA11y.Name != "Generic label" {
		t.Fatalf("NewLabel override role = %+v err=%v, want generic role with text-name fallback", overrideA11y, err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit text: %v", err)
	}
	rect, err := text.Layout()
	if err != nil || rect.W != 160 || rect.H != 28 {
		t.Fatalf("text layout = %+v err=%v", rect, err)
	}
	computed, err := text.ComputedStyle()
	if err != nil || computed.Background != wenyi.RGB(250, 250, 250) {
		t.Fatalf("text computed background = %+v err=%v", computed, err)
	}
}
