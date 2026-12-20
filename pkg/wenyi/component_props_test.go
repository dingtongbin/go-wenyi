// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestComponentPropertyConstantsAndABI(t *testing.T) {
	if PropDataProvider != Property(0x0501) || PropOverscan != Property(0x0504) ||
		PropRecycle != Property(0x0505) || PropVariableHeight != Property(0x0506) {
		t.Fatalf("list property constants = 0x%x/0x%x/0x%x/0x%x",
			uint32(PropDataProvider), uint32(PropOverscan), uint32(PropRecycle), uint32(PropVariableHeight))
	}
	if cabi.PropDataProvider != 0x0501 || cabi.PropOverscan != 0x0504 ||
		cabi.PropRecycle != 0x0505 || cabi.PropVariableHeight != 0x0506 {
		t.Fatalf("cabi list property constants mismatch")
	}
	if cabi.QueryDataProvider != 0x0207 {
		t.Fatalf("QueryDataProvider = 0x%x, want 0x0207", cabi.QueryDataProvider)
	}
	if cabi.SizeofProp != 136 || cabi.SizeofValue != 128 {
		t.Fatalf("prop/value sizes = %d/%d", cabi.SizeofProp, cabi.SizeofValue)
	}
	if cabi.DataItemMinSize != cabi.SizeofDataItem || cabi.DataProviderMinSize != cabi.SizeofDataProvider {
		t.Fatalf("data provider min sizes = %d/%d sizeof %d/%d",
			cabi.DataItemMinSize, cabi.DataProviderMinSize, cabi.SizeofDataItem, cabi.SizeofDataProvider)
	}
}

func TestComponentSetManyGetManyAndReset(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	text := NewText(root, "initial", NewStyle().Width(160).Height(24), TextStyle{})
	if text.Err() != nil {
		t.Fatalf("NewText: %v", text.Err())
	}

	// Batch set across string, bool, integer and float properties.
	err := text.SetMany(map[Property]Value{
		PropText:      StringValue("batch-value"),
		PropEnabled:   BoolValue(false),
		PropVisible:   BoolValue(true),
		PropDebugName: StringValue("batch.debug"),
		PropTooltip:   StringValue("batch tooltip"),
		PropOpacity:   FloatValue(0.25),
		PropTextAlign: IntValue(int64(TextAlignCenter)),
		PropA11yName:  StringValue("Batch A11y"),
	})
	if err != nil {
		t.Fatalf("SetMany: %v", err)
	}
	if text.Text() != "batch-value" || text.Enabled() || !text.Visible() || text.DebugName() != "batch.debug" {
		t.Fatalf("SetMany native reads = text:%q enabled:%v visible:%v debug:%q",
			text.Text(), text.Enabled(), text.Visible(), text.DebugName())
	}

	got, err := text.GetMany([]Property{PropEnabled, PropVisible, PropOpacity, PropTextAlign, PropText})
	if err != nil {
		t.Fatalf("GetMany: %v", err)
	}
	if len(got) != 5 {
		t.Fatalf("GetMany len = %d, want 5", len(got))
	}
	if got[0].Kind != KindBool || got[0].Bool {
		t.Fatalf("GetMany enabled = %+v", got[0])
	}
	if got[1].Kind != KindBool || !got[1].Bool {
		t.Fatalf("GetMany visible = %+v", got[1])
	}
	if got[2].Kind != KindFloat64 || got[2].Float64 != 0.25 {
		t.Fatalf("GetMany opacity = %+v", got[2])
	}
	if got[3].Kind != KindInt64 || got[3].Int64 != int64(TextAlignCenter) {
		t.Fatalf("GetMany text align = %+v", got[3])
	}
	if got[4].Kind != KindString || got[4].String != "batch-value" {
		t.Fatalf("GetMany text = %+v", got[4])
	}
	if got, err := text.GetMany([]Property{PropDebugName}); err != nil || len(got) != 1 ||
		got[0].Kind != KindString || got[0].String != "batch.debug" {
		t.Fatalf("GetMany debug name = %+v err=%v", got, err)
	}
	if got, err := text.GetMany([]Property{PropTooltip}); err != nil || len(got) != 1 ||
		got[0].Kind != KindString || got[0].String != "batch tooltip" {
		t.Fatalf("GetMany tooltip = %+v err=%v", got, err)
	}

	// Multiple computed string properties must each be copied correctly rather
	// than sharing the native per-component borrowed scratch string.
	modal := NewModal(root, "Modal title long enough", "Modal message long enough", NewStyle().Width(240), TextStyle{})
	if modal.Err() != nil {
		t.Fatalf("NewModal: %v", modal.Err())
	}
	if err := modal.SetTooltip("Modal tooltip long enough"); err != nil {
		t.Fatalf("SetTooltip: %v", err)
	}
	strings, err := modal.GetMany([]Property{PropTooltip, PropTitle, PropMessage})
	if err != nil {
		t.Fatalf("GetMany multiple strings: %v", err)
	}
	wantStrings := []string{"Modal tooltip long enough", "Modal title long enough", "Modal message long enough"}
	if len(strings) != len(wantStrings) {
		t.Fatalf("GetMany multiple strings len = %d", len(strings))
	}
	for i, want := range wantStrings {
		if strings[i].Kind != KindString || strings[i].String != want {
			t.Fatalf("GetMany multiple strings[%d] = %+v, want %q", i, strings[i], want)
		}
	}

	// Empty batches are accepted.
	if err := text.SetMany(nil); err != nil {
		t.Fatalf("SetMany(nil): %v", err)
	}
	if got, err := text.GetMany(nil); err != nil || len(got) != 0 {
		t.Fatalf("GetMany(nil) = %v err=%v", got, err)
	}
	if got, err := text.GetMany([]Property{}); err != nil || len(got) != 0 {
		t.Fatalf("GetMany(empty) = %v err=%v", got, err)
	}

	// Reset single properties back to native defaults.
	if err := text.ResetProperty(PropText); err != nil {
		t.Fatalf("ResetProperty(PropText): %v", err)
	}
	if text.Text() != "" {
		t.Fatalf("Text after reset = %q, want empty", text.Text())
	}
	if err := text.ResetProperty(PropEnabled); err != nil {
		t.Fatalf("ResetProperty(PropEnabled): %v", err)
	}
	if !text.Enabled() {
		t.Fatal("Enabled after reset = false, want default true")
	}
	if err := text.ResetProperty(PropOpacity); err != nil {
		t.Fatalf("ResetProperty(PropOpacity): %v", err)
	}
	opacity, err := text.GetMany([]Property{PropOpacity})
	if err != nil || len(opacity) != 1 || opacity[0].Kind != KindFloat64 || opacity[0].Float64 != 1.0 {
		t.Fatalf("opacity after reset = %+v err=%v", opacity, err)
	}
	if err := text.ResetProperty(PropDebugName); err != nil {
		t.Fatalf("ResetProperty(PropDebugName): %v", err)
	}
	if text.DebugName() != "" {
		t.Fatalf("DebugName after reset = %q", text.DebugName())
	}

	// Whole-component reset (Property(0)) clears owner props and state styles.
	if err := text.SetStateStyle(StateFocus, NewStyle().Background(RGB(1, 2, 3))); err != nil {
		t.Fatalf("SetStateStyle: %v", err)
	}
	if err := text.SetMany(map[Property]Value{PropText: StringValue("reset-me"), PropEnabled: BoolValue(false)}); err != nil {
		t.Fatalf("SetMany before reset all: %v", err)
	}
	if err := text.ResetProperty(Property(0)); err != nil {
		t.Fatalf("ResetProperty(0): %v", err)
	}
	if text.Text() != "" || !text.Enabled() {
		t.Fatalf("after whole reset: text=%q enabled=%v", text.Text(), text.Enabled())
	}
	if _, err := text.StateStyle(StateFocus); err == nil {
		t.Fatal("StateStyle after whole reset expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	// Validation is atomic: a later invalid entry prevents earlier writes.
	if err := text.SetMany(map[Property]Value{PropEnabled: BoolValue(true)}); err != nil {
		t.Fatalf("SetMany enabled true: %v", err)
	}
	err = text.SetMany(map[Property]Value{
		PropEnabled: BoolValue(false),
		PropText:    IntValue(5),
	})
	requireStatus(t, err, StatusInvalidArgument)
	if !text.Enabled() {
		t.Fatal("SetMany partially applied a valid property before a validation error")
	}

	// Structured error cases.
	requireStatus(t, text.SetMany(map[Property]Value{Property(0x7fff): IntValue(1)}), StatusNotFound)
	requireStatus(t, text.SetMany(map[Property]Value{PropEnabled: StringValue("yes")}), StatusInvalidArgument)
	requireStatus(t, text.SetMany(map[Property]Value{PropLayoutRect: RectValue(Rect{})}), StatusReadOnly)
	requireStatus(t, text.ResetProperty(Property(0x7fff)), StatusNotFound)
	requireStatus(t, text.ResetProperty(PropLayoutRect), StatusReadOnly)
	if _, err := text.GetMany([]Property{Property(0x7fff)}); err == nil {
		t.Fatal("GetMany unknown property expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := text.GetMany([]Property{PropStyle}); err == nil {
		t.Fatal("GetMany read-only property expected error")
	} else {
		requireStatus(t, err, StatusReadOnly)
	}
	if _, err := text.GetMany([]Property{PropText, PropStyle}); err == nil {
		t.Fatal("GetMany mixed error expected error")
	} else {
		requireStatus(t, err, StatusReadOnly)
	}

	tooMany := make(map[Property]Value, 4097)
	for i := 0; i < 4097; i++ {
		tooMany[Property(0x10000+i)] = IntValue(0)
	}
	requireStatus(t, text.SetMany(tooMany), StatusLimit)
	props := make([]Property, 4097)
	for i := range props {
		props[i] = PropEnabled
	}
	if _, err := text.GetMany(props); err == nil {
		t.Fatal("GetMany over limit expected error")
	} else {
		requireStatus(t, err, StatusLimit)
	}

	// Wrong-thread, stale and nil wrappers return structured errors.
	errCh := make(chan error, 1)
	go func() {
		_, err := text.GetMany([]Property{PropText})
		errCh <- err
	}()
	if err := <-errCh; err == nil {
		t.Fatal("off-thread GetMany expected error")
	} else {
		requireStatus(t, err, StatusWrongThread)
	}
	if err := text.Destroy(); err != nil {
		t.Fatalf("Destroy: %v", err)
	}
	requireStatus(t, text.SetMany(map[Property]Value{PropText: StringValue("stale")}), StatusInvalidHandle)
	if _, err := text.GetMany([]Property{PropText}); err == nil {
		t.Fatal("stale GetMany expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	requireStatus(t, text.ResetProperty(PropText), StatusInvalidHandle)
	if _, err := text.StateStyle(StateHover); err == nil {
		t.Fatal("stale StateStyle expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	var nilElem *Element
	requireStatus(t, nilElem.SetMany(map[Property]Value{PropText: StringValue("nil")}), StatusInvalidHandle)
	if _, err := nilElem.GetMany([]Property{PropText}); err == nil {
		t.Fatal("nil GetMany expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
	requireStatus(t, nilElem.ResetProperty(PropText), StatusInvalidHandle)
	if _, err := nilElem.StateStyle(StateHover); err == nil {
		t.Fatal("nil StateStyle expected error")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}
}

func TestComponentStateStyleGetter(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	button := NewButton(root, "Save", NewStyle().Width(100).Height(32), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	hover := NewStyle().
		Width(140).
		Height(36).
		Background(RGB(12, 34, 56)).
		Border(2, RGB(200, 100, 50)).
		Radius(6)
	if err := button.SetStateStyle(StateHover, hover); err != nil {
		t.Fatalf("SetStateStyle: %v", err)
	}
	got, err := button.StateStyle(StateHover)
	if err != nil {
		t.Fatalf("StateStyle(StateHover): %v", err)
	}
	raw := got.toC()
	want := hover.toC()
	if raw.StructSize != cabi.SizeofStyle || raw.Background != want.Background ||
		raw.BorderColor != want.BorderColor || raw.Width != want.Width || raw.Height != want.Height ||
		raw.BorderRadius != want.BorderRadius || raw.BorderWidth != want.BorderWidth {
		t.Fatalf("StateStyle hover = %+v, want %+v", raw, want)
	}
	// The returned Style value can be applied to another element.
	other := NewButton(root, "Other", NewStyle().Width(60).Height(24), TextStyle{})
	if other.Err() != nil {
		t.Fatalf("NewButton other: %v", other.Err())
	}
	if err := other.SetStyle(got); err != nil {
		t.Fatalf("SetStyle(returned): %v", err)
	}
	computed, err := other.ComputedStyle()
	if err != nil {
		t.Fatalf("ComputedStyle: %v", err)
	}
	if computed.Background != colorFromC(want.Background) || computed.Width.Kind != LengthPx || computed.Width.Value != 140 {
		t.Fatalf("computed style from returned state style = %+v", computed)
	}

	if _, err := button.StateStyle(StatePressed); err == nil {
		t.Fatal("StateStyle(Pressed) expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}
	if _, err := button.StateStyle(State(0)); err == nil {
		t.Fatal("StateStyle(0) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if _, err := button.StateStyle(State(99)); err == nil {
		t.Fatal("StateStyle(99) expected error")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := button.ClearStateStyle(StateHover); err != nil {
		t.Fatalf("ClearStateStyle: %v", err)
	}
	if _, err := button.StateStyle(StateHover); err == nil {
		t.Fatal("StateStyle after clear expected error")
	} else {
		requireStatus(t, err, StatusNotFound)
	}

	errCh := make(chan error, 1)
	go func() {
		_, err := button.StateStyle(StateHover)
		errCh <- err
	}()
	if err := <-errCh; err == nil {
		t.Fatal("off-thread StateStyle expected error")
	} else {
		requireStatus(t, err, StatusWrongThread)
	}
}
