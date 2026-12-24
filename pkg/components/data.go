// SPDX-License-Identifier: Apache-2.0

package components

import (
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const (
	defaultTableRowHeight     float32 = 28
	tableRowHorizontalPadding float32 = 8
)

// TableColumn configures one plain table column. Title is the header cell
// UTF-8 text. Width is the explicit pixel width shared by header and body
// cells; zero lets the cell flex in the native row. Align selects left,
// center or right text alignment; center and right are explicit native text
// alignment values. Style is an optional explicit native style for the header
// and body Text cells of this column; zero generates a minimal width/flex and
// clip style. TextStyle is an optional explicit native text style; zero uses
// the table recipe's text style with Align applied. No typography system or
// hidden column state is added.
type TableColumn struct {
	Title     string
	Width     float32
	Align     wenyi.TextAlign
	Style     wenyi.Style
	TextStyle wenyi.TextStyle
}

// TableRow configures one plain table row. Cells must contain exactly one
// UTF-8 string per Table column. Disabled maps to the native List disabled
// item flag so pointer activation is ignored and disabled row recipes apply.
// A11yName is an optional explicit accessible name for the row; when empty
// non-empty cells are joined with spaces as the native ListItem name. Rows
// are data sources only; materialized row nodes remain owned by the native
// List and may be recycled or destroyed at any time.
type TableRow struct {
	Cells    []string
	Disabled bool
	A11yName string
}

// TableOptions configures a plain Table composition. Columns is required and
// Rows may be empty or updated later. RowHeight is the native List item height
// and header height in pixels (0 selects 28). Height is the bounded native List
// viewport height; 0 lets the Body flex to fill an explicitly sized Root.
// Recipe is an optional explicit table root recipe (BaseOptions.Recipe is used
// when nil); BaseOptions.Style/TextStyle override its resolved Base/Text.
// HeaderStyle optionally overrides the plain header Row style while the header
// keeps row display, full width and RowHeight; default header coloring comes
// from the explicit Palette. RowStyle is an optional native normal-state row
// visual recipe; RowStates supplies optional hover/pressed/focus/selected/
// disabled/error row recipes. RowStateStyles opts into native per-row state
// recipes (WY_PROP_ROW_STATE_STYLES) and is enabled automatically when RowStyle
// or any RowStates entry is non-zero. Native row recipes control visual row
// fields only; row geometry/padding stays native List-owned. BaseOptions
// applies recipe, style, text style, debug name and accessibility metadata to
// Root. There is no sorting, filtering, paging, selection model or grid/table
// role in this helper; callers keep that logic and use SetProvider for rich or
// custom rows.
type TableOptions struct {
	Columns        []TableColumn
	Rows           []TableRow
	RowHeight      float32
	Height         float32
	Recipe         *Recipe
	HeaderStyle    wenyi.Style
	RowStyle       wenyi.Style
	RowStates      StateStyles
	RowStateStyles bool
	BaseOptions
}

// Table is a plain composed data view: a native Column Root containing a Row
// Header of Text cells and a native List Body backed by a Go DataProvider and
// RowBuilder. Body delegates virtualization, materialization, recycling,
// scrolling, selection and activation to the native List; the Go wrapper keeps
// only the source rows and column configuration, never materialized row nodes.
// SetProvider delegates rich/custom rows to a caller-owned DataProvider. Public
// roles are the native Column Group, Text Label header cells, List list and
// ListItem rows; the current public role set has no table or grid role, so no
// fake table/grid role is set. The internal provider's Item callback reports
// tab-separated cell text for ItemText queries and composed row accessibility
// names, while RowBuilder creates the individual Text cells. Callers should not
// copy a Table value because its provider closures refer to the original
// receiver.
type Table struct {
	Root   *wenyi.Element
	Header *wenyi.Element
	Body   *wenyi.Element

	columns        []TableColumn
	rowHeight      float32
	cellStyles     []wenyi.Style
	cellTextStyles []wenyi.TextStyle
	rows           []TableRow
	external       bool
	customProvider *wenyi.DataProvider
}

// PlainTableRecipe returns an explicit plain browser-like Table root recipe
// for p: a full-width native Column root with palette background and a 13px
// unwrapped palette text style. Header colors and cell styles derive from the
// same explicit palette when not overridden.
func PlainTableRecipe(p Palette) Recipe {
	return Recipe{
		Base: wenyi.NewStyle().
			Display(wenyi.DisplayColumn).
			WidthPercent(100).
			Background(p.Background),
		Text: wenyi.NewTextStyle().Size(13).Color(p.Text).Wrap(false),
	}
}

func resolveTableRecipe(explicit *Recipe, base BaseOptions) Recipe {
	var recipe Recipe
	switch {
	case explicit != nil:
		recipe = *explicit
	case base.Recipe != nil:
		recipe = *base.Recipe
	default:
		recipe = PlainTableRecipe(activePalette(base.Palette))
	}
	if base.Style != nil {
		recipe.Base = *base.Style
	}
	if base.TextStyle != nil {
		recipe.Text = *base.TextStyle
	}
	recipe.Base = recipe.Base.Display(wenyi.DisplayColumn)
	return recipe
}

func validTextAlign(align wenyi.TextAlign) bool {
	return align == wenyi.TextAlignLeft || align == wenyi.TextAlignCenter ||
		align == wenyi.TextAlignRight
}

func validateTableRow(op string, columns int, row TableRow) error {
	if len(row.Cells) != columns {
		return errorf(op, wenyi.StatusInvalidArgument, "table row must contain exactly one cell per column")
	}
	for _, cell := range row.Cells {
		if err := validateComponentString(op, "table cell", cell); err != nil {
			return err
		}
	}
	return validateComponentString(op, "table row accessibility name", row.A11yName)
}

func copyAndValidateTableRows(op string, columns int, rows []TableRow) ([]TableRow, error) {
	if len(rows) == 0 {
		return nil, nil
	}
	copied := make([]TableRow, len(rows))
	for index, row := range rows {
		if err := validateTableRow(op, columns, row); err != nil {
			return nil, err
		}
		copied[index] = TableRow{
			Cells:    append([]string(nil), row.Cells...),
			Disabled: row.Disabled,
			A11yName: row.A11yName,
		}
	}
	return copied, nil
}

func validateTableOptions(op string, opts TableOptions) (float32, error) {
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return 0, err
	}
	if len(opts.Columns) == 0 {
		return 0, errorf(op, wenyi.StatusInvalidArgument, "table requires at least one column")
	}
	rowHeight := opts.RowHeight
	if rowHeight == 0 {
		rowHeight = defaultTableRowHeight
	} else if !validFiniteNonNegative(rowHeight) || rowHeight <= 0 {
		return 0, errorf(op, wenyi.StatusInvalidArgument, "table row height must be finite and positive")
	}
	if !validFiniteNonNegative(opts.Height) {
		return 0, errorf(op, wenyi.StatusInvalidArgument, "table height must be finite and non-negative")
	}
	for _, column := range opts.Columns {
		if err := validateComponentString(op, "table column title", column.Title); err != nil {
			return 0, err
		}
		if !validFiniteNonNegative(column.Width) {
			return 0, errorf(op, wenyi.StatusInvalidArgument, "table column width must be finite and non-negative")
		}
		if !validTextAlign(column.Align) {
			return 0, errorf(op, wenyi.StatusInvalidArgument, "table column alignment is invalid")
		}
	}
	for _, row := range opts.Rows {
		if err := validateTableRow(op, len(opts.Columns), row); err != nil {
			return 0, err
		}
	}
	return rowHeight, nil
}

func tableCellStyle(column TableColumn) wenyi.Style {
	var style wenyi.Style
	if styleInstalled(column.Style) {
		style = column.Style
	} else {
		style = wenyi.NewStyle()
		if column.Width > 0 {
			style = style.Width(column.Width).FlexShrink(0)
		} else {
			style = style.FlexGrow(1).FlexShrink(1).FlexBasis(0)
		}
		style = style.Overflow(wenyi.OverflowHidden)
	}
	if column.Width > 0 {
		style = style.Width(column.Width)
	}
	return style
}

func tableCellTextStyle(base wenyi.TextStyle, column TableColumn) wenyi.TextStyle {
	style := base
	if column.TextStyle != (wenyi.TextStyle{}) {
		style = column.TextStyle
	}
	return style.Align(column.Align)
}

func tableHeaderStyle(opts TableOptions, palette Palette, rowHeight float32) wenyi.Style {
	var style wenyi.Style
	if styleInstalled(opts.HeaderStyle) {
		style = opts.HeaderStyle
	} else {
		style = wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			WidthPercent(100).
			Height(rowHeight).
			PaddingHV(0, tableRowHorizontalPadding).
			Background(palette.Surface).
			BorderWidthTRBL(0, 0, 1, 0).
			BorderColorBottom(palette.Border)
	}
	return style.
		Display(wenyi.DisplayRow).
		WidthPercent(100).
		Height(rowHeight)
}

func tableBodyStyle(height float32) wenyi.Style {
	style := wenyi.NewStyle().
		Display(wenyi.DisplayBlock).
		WidthPercent(100)
	if height > 0 {
		return style.Height(height).FlexShrink(0)
	}
	return style.FlexGrow(1).FlexShrink(1).FlexBasis(0)
}

func rowStatesInstalled(states StateStyles) bool {
	return styleInstalled(states.Hover) || styleInstalled(states.Pressed) ||
		styleInstalled(states.Focus) || styleInstalled(states.Selected) ||
		styleInstalled(states.Disabled) || styleInstalled(states.Error)
}

func applyTableRowStyles(body *wenyi.Element, opts TableOptions) error {
	hasRowStyle := styleInstalled(opts.RowStyle)
	hasStates := rowStatesInstalled(opts.RowStates)
	if hasRowStyle {
		if err := body.SetStateStyle(wenyi.StateNormal, opts.RowStyle); err != nil {
			return err
		}
	}
	if hasStates {
		if err := applyStateStyles(body, opts.RowStates); err != nil {
			return err
		}
	}
	if opts.RowStateStyles || hasRowStyle || hasStates {
		return body.SetRowStateStyles(true)
	}
	return nil
}

func tableRowA11yName(row TableRow) string {
	if row.A11yName != "" {
		return row.A11yName
	}
	var builder strings.Builder
	for _, cell := range row.Cells {
		if cell == "" {
			continue
		}
		if builder.Len() != 0 {
			builder.WriteByte(' ')
		}
		builder.WriteString(cell)
	}
	return builder.String()
}

// NewTable creates a plain table under parent. All options, columns, rows,
// strings and numeric bounds are validated before node creation; any native
// failure destroys the partial Root/Header/Body subtree. The native Body List
// is configured with the table's row source provider and row template builder.
func NewTable(parent *wenyi.Element, opts TableOptions) (*Table, error) {
	const op = "components.NewTable"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	rowHeight, err := validateTableOptions(op, opts)
	if err != nil {
		return nil, err
	}
	rows, err := copyAndValidateTableRows(op, len(opts.Columns), opts.Rows)
	if err != nil {
		return nil, err
	}

	palette := activePalette(opts.BaseOptions.Palette)
	recipe := resolveTableRecipe(opts.Recipe, opts.BaseOptions)
	root, err := checkCreated(wenyi.NewColumn(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(root, recipe, opts.BaseOptions); err != nil {
		destroyAfterError(root)
		return nil, err
	}

	header, err := checkCreated(wenyi.NewRow(root, tableHeaderStyle(opts, palette, rowHeight)), op)
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	columns := append([]TableColumn(nil), opts.Columns...)
	cellStyles := make([]wenyi.Style, len(columns))
	cellTextStyles := make([]wenyi.TextStyle, len(columns))
	for index, column := range columns {
		cellStyles[index] = tableCellStyle(column)
		cellTextStyles[index] = tableCellTextStyle(recipe.Text, column)
		if _, err := wenyi.NewTextE(header, column.Title, cellStyles[index], cellTextStyles[index]); err != nil {
			destroyAfterError(root)
			return nil, err
		}
	}

	body, err := checkCreated(wenyi.NewList(root, opts.Height, rowHeight, tableBodyStyle(opts.Height), recipe.Text), op)
	if err != nil {
		destroyAfterError(root)
		return nil, err
	}
	if err := applyTableRowStyles(body, opts); err != nil {
		destroyAfterError(root)
		return nil, err
	}

	table := &Table{
		Root:           root,
		Header:         header,
		Body:           body,
		columns:        columns,
		rowHeight:      rowHeight,
		cellStyles:     cellStyles,
		cellTextStyles: cellTextStyles,
		rows:           rows,
	}
	if err := body.SetDataProvider(table.provider()); err != nil {
		destroyAfterError(root)
		return nil, err
	}
	return table, nil
}

func (t *Table) provider() wenyi.DataProvider {
	return wenyi.DataProvider{
		Count: func() int {
			return len(t.rows)
		},
		Item: func(index int) wenyi.DataItem {
			if t == nil || index < 0 || index >= len(t.rows) {
				return wenyi.DataItem{}
			}
			row := t.rows[index]
			item := wenyi.DataItem{
				Text:     strings.Join(row.Cells, "\t"),
				A11yName: tableRowA11yName(row),
				Height:   t.rowHeight,
				A11yRole: wenyi.A11yRoleListItem,
			}
			if row.Disabled {
				item.Flags = wenyi.DataItemFlagDisabled
			}
			return item
		},
		RowBuilder: func(index int, host *wenyi.Element) {
			if t == nil || host == nil || !host.Valid() || index < 0 || index >= len(t.rows) {
				return
			}
			row := t.rows[index]
			for columnIndex := range t.columns {
				text := ""
				if columnIndex < len(row.Cells) {
					text = row.Cells[columnIndex]
				}
				if _, err := wenyi.NewTextE(host, text, t.cellStyles[columnIndex],
					t.cellTextStyles[columnIndex]); err != nil {
					return
				}
			}
			if name := tableRowA11yName(row); name != "" {
				_ = host.SetMany(map[wenyi.Property]wenyi.Value{
					wenyi.PropA11yName: wenyi.StringValue(name),
				})
			}
		},
	}
}

// SetRows validates and copies rows as the table's row source, reinstalls the
// table provider when a custom provider is active, and invokes the native
// Body.NotifyData to refresh the virtualized List. Invalid rows return a
// structured error without changing the current source or native list state.
func (t *Table) SetRows(rows []TableRow) error {
	const op = "components.Table.SetRows"
	if t == nil || t.Body == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "table is nil or no longer valid")
	}
	if err := requireElement(t.Body, op); err != nil {
		return err
	}
	copied, err := copyAndValidateTableRows(op, len(t.columns), rows)
	if err != nil {
		return err
	}
	previousRows := t.rows
	previousExternal := t.external
	previousProvider := t.customProvider
	t.rows = copied
	t.external = false
	t.customProvider = nil
	if previousExternal {
		if err := t.Body.SetDataProvider(t.provider()); err != nil {
			t.rows = previousRows
			t.external = previousExternal
			t.customProvider = previousProvider
			return err
		}
	}
	if err := t.Body.NotifyData(); err != nil {
		t.rows = previousRows
		if previousExternal && previousProvider != nil {
			_ = t.Body.SetDataProvider(*previousProvider)
		}
		t.external = previousExternal
		t.customProvider = previousProvider
		return err
	}
	return nil
}

// SetProvider replaces the Body List data provider with a caller-owned
// DataProvider and RowBuilder. The provider is validated with the same Count
// plus Item/Text/RowBuilder requirement as Element.SetDataProvider and is
// invoked lazily by the native List. A later SetRows switches back to the
// table's own cell provider. Provider callbacks and errors remain caller-owned.
func (t *Table) SetProvider(provider wenyi.DataProvider) error {
	const op = "components.Table.SetProvider"
	if t == nil || t.Body == nil {
		return errorf(op, wenyi.StatusInvalidHandle, "table is nil or no longer valid")
	}
	if err := requireElement(t.Body, op); err != nil {
		return err
	}
	if provider.Count == nil || (provider.Item == nil && provider.Text == nil && provider.RowBuilder == nil) {
		return errorf(op, wenyi.StatusInvalidArgument,
			"data provider requires Count and Item, Text or RowBuilder")
	}
	if err := t.Body.SetDataProvider(provider); err != nil {
		return err
	}
	copied := provider
	t.customProvider = &copied
	t.external = true
	return nil
}

// OnRowActivated registers a thin callback helper for row activation. The
// current native List contract emits WY_EVENT_ITEM_SELECTED (not ContextMenu's
// WY_EVENT_ITEM_ACTIVATED) when a non-disabled row is selected by pointer
// activation, keyboard selection or Element.Select(index); this helper wraps
// Body.OnItemSelected and reports the zero-based row index. The returned
// *wenyi.Subscription is caller-managed: call Subscription.Close (or close the
// App/scene) to release the Go callback closure and registry entry. Destroying
// the Body/native subtree only deactivates the native subscription target; it
// does not release the Go subscription wrapper, so call Close for deterministic
// cleanup.
func (t *Table) OnRowActivated(fn func(index int)) (*wenyi.Subscription, error) {
	const op = "components.Table.OnRowActivated"
	if t == nil || t.Body == nil {
		return nil, errorf(op, wenyi.StatusInvalidHandle, "table is nil or no longer valid")
	}
	if err := requireElement(t.Body, op); err != nil {
		return nil, err
	}
	if fn == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "callback must not be nil")
	}
	return t.Body.OnItemSelected(func(index int64) {
		fn(int(index))
	})
}
