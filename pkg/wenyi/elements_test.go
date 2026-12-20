// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestAllTwentyFiveBaseConstructors(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	cases := []struct {
		name   string
		typeID uint32
		build  func() *Element
	}{
		{"Component", cabi.TypeComponent, func() *Element { return NewComponent(root, NewStyle().Width(10).Height(10)) }},
		{"Container", cabi.TypeContainer, func() *Element { return NewContainer(root, NewStyle().Width(10).Height(10)) }},
		{"Row", cabi.TypeRow, func() *Element { return NewRow(root, NewStyle().Width(100).Height(20)) }},
		{"Column", cabi.TypeColumn, func() *Element { return NewColumn(root, NewStyle().Width(100).Height(40)) }},
		{"Text", cabi.TypeText, func() *Element { return NewText(root, "text", NewStyle().Width(80).Height(20), TextStyle{}) }},
		{"Button", cabi.TypeButton, func() *Element { return NewButton(root, "button", NewStyle().Width(90).Height(30), TextStyle{}) }},
		{"IconButton", cabi.TypeIconButton, func() *Element { return NewIconButton(root, "+", NewStyle().Width(32).Height(32), TextStyle{}) }},
		{"Input", cabi.TypeInput, func() *Element { return NewInput(root, "hint", "value", NewStyle().Width(160).Height(32), TextStyle{}) }},
		{"TextArea", cabi.TypeTextArea, func() *Element {
			return NewTextArea(root, "notes", "body", NewStyle().Width(160).Height(80), TextStyle{})
		}},
		{"Checkbox", cabi.TypeCheckbox, func() *Element {
			return NewCheckbox(root, "check", false, NewStyle().Width(140).Height(28), TextStyle{})
		}},
		{"Radio", cabi.TypeRadio, func() *Element {
			return NewRadio(root, "radio", false, 1, NewStyle().Width(140).Height(28), TextStyle{})
		}},
		{"Toggle", cabi.TypeToggle, func() *Element {
			return NewToggle(root, "toggle", false, NewStyle().Width(140).Height(28), TextStyle{})
		}},
		{"Range", cabi.TypeRange, func() *Element { return NewRange(root, 0.5, 0, 1, 0.05, NewStyle().Width(160).Height(28)) }},
		{"ProgressBar", cabi.TypeProgressBar, func() *Element { return NewProgressBar(root, 0.3, false, NewStyle().Width(160).Height(12)) }},
		{"Spinner", cabi.TypeSpinner, func() *Element { return NewSpinner(root, 24, NewStyle().Width(24).Height(24)) }},
		{"Badge", cabi.TypeBadge, func() *Element { return NewBadge(root, "new", NewStyle().Width(60).Height(20), TextStyle{}) }},
		{"Divider", cabi.TypeDivider, func() *Element {
			return NewDivider(root, false, 1, RGB(200, 200, 200), NewStyle().Width(160).Height(1))
		}},
		{"Spacer", cabi.TypeSpacer, func() *Element { return NewSpacer(root, 8, false, NewStyle().Width(8).Height(20)) }},
		{"List", cabi.TypeList, func() *Element { return NewList(root, 140, 24, NewStyle().Width(180), TextStyle{}) }},
		{"ScrollArea", cabi.TypeScrollArea, func() *Element { return NewScrollArea(root, 120, true, NewStyle().Width(180)) }},
		{"ScrollBar", cabi.TypeScrollBar, func() *Element { return NewScrollBar(root, true, 0.2, 0, 1, 10, NewStyle().Width(10).Height(100)) }},
		{"Tooltip", cabi.TypeTooltip, func() *Element { return NewTooltip(root, "tip", NewStyle().Width(100), TextStyle{}) }},
		{"Modal", cabi.TypeModal, func() *Element { return NewModal(root, "Title", "Message", NewStyle().Width(260), TextStyle{}) }},
		{"Notification", cabi.TypeNotification, func() *Element { return NewNotification(root, "Notice", "Body", NewStyle().Width(240), TextStyle{}) }},
		{"FocusScope", cabi.TypeFocusScope, func() *Element { return NewFocusScope(root, NewStyle().Width(100).Height(40)) }},
	}
	if len(cases) != 25 {
		t.Fatalf("expected 25 base types, got %d", len(cases))
	}
	built := make([]*Element, 0, len(cases))
	for _, tc := range cases {
		e := tc.build()
		if e == nil {
			t.Fatalf("%s constructor returned nil", tc.name)
		}
		if e.Err() != nil {
			t.Fatalf("%s constructor error: %v", tc.name, e.Err())
		}
		if !e.Valid() {
			t.Fatalf("%s is not valid", tc.name)
		}
		if e.Handle() == 0 {
			t.Fatalf("%s handle is zero", tc.name)
		}
		if e.TypeID() != tc.typeID {
			t.Fatalf("%s TypeID = %d, want %d", tc.name, e.TypeID(), tc.typeID)
		}
		info, err := e.Info()
		if err != nil {
			t.Fatalf("%s Info: %v", tc.name, err)
		}
		if info.TypeID != tc.typeID {
			t.Fatalf("%s Info.TypeID = %d, want %d", tc.name, info.TypeID, tc.typeID)
		}
		built = append(built, e)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	if !strings.Contains(tree, "Notice") || !strings.Contains(tree, "Message") {
		t.Fatalf("tree missing overlay text: %s", tree)
	}
	// Every element remains a valid wrapper; capture must succeed with all types.
	if err := window.CaptureBMP(t.TempDir() + "/all.bmp"); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	for i, e := range built {
		if !e.Valid() {
			t.Fatalf("%s became invalid", cases[i].name)
		}
	}
}

func TestTextButtonIconButtonMethods(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	text := NewText(root, "initial", NewStyle().Width(120).Height(24), NewTextStyle().Size(14))
	if text.Text() != "initial" {
		t.Fatalf("Text = %q", text.Text())
	}
	if err := text.SetText("updated"); err != nil {
		t.Fatalf("SetText: %v", err)
	}
	if text.Text() != "updated" {
		t.Fatalf("Text after SetText = %q", text.Text())
	}

	button := NewButton(root, "Save", NewStyle().Width(100).Height(34), TextStyle{})
	if button.Label() != "Save" {
		t.Fatalf("Label = %q", button.Label())
	}
	if err := button.SetLabel("Apply"); err != nil {
		t.Fatalf("SetLabel: %v", err)
	}
	if button.Label() != "Apply" {
		t.Fatalf("Label after SetLabel = %q", button.Label())
	}
	var activated bool
	sub, err := button.OnActivate(func(ev Event) {
		activated = true
		if ev.ID != EventActivated || ev.Class != EventClassActivation {
			t.Errorf("unexpected activate event: %+v", ev)
		}
		if ev.Target != button.Handle() {
			t.Errorf("event target = %d, want %d", ev.Target, button.Handle())
		}
	})
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	defer sub.Close()
	if err := button.Activate(); err != nil {
		t.Fatalf("Activate: %v", err)
	}
	if !activated {
		t.Fatal("Activate did not fire OnActivate")
	}

	icon := NewIconButton(root, "i", NewStyle().Width(36).Height(36), TextStyle{})
	if icon.Err() != nil {
		t.Fatalf("NewIconButton: %v", icon.Err())
	}
	if icon.Label() != "i" {
		t.Fatalf("icon label = %q", icon.Label())
	}
	if err := icon.SetLabel("k"); err != nil {
		t.Fatalf("icon SetLabel: %v", err)
	}
	if icon.Label() != "k" {
		t.Fatalf("icon label after set = %q", icon.Label())
	}
	iconActivated := 0
	iconSub, err := icon.OnActivate(func(Event) { iconActivated++ })
	if err != nil {
		t.Fatalf("icon OnActivate: %v", err)
	}
	defer iconSub.Close()
	if err := icon.Activate(); err != nil {
		t.Fatalf("icon Activate: %v", err)
	}
	if iconActivated != 1 {
		t.Fatalf("icon activations = %d", iconActivated)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	tree, _ := window.DumpTree()
	if !strings.Contains(tree, `"k"`) && !strings.Contains(tree, "k") {
		t.Fatalf("tree missing icon glyph: %s", tree)
	}
}

func TestInputAndTextAreaMethods(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	input := NewInput(root, "Name", "initial", NewStyle().Width(200).Height(34), TextStyle{})
	if input.Err() != nil {
		t.Fatalf("NewInput: %v", input.Err())
	}
	if input.Placeholder() != "Name" {
		t.Fatalf("Placeholder = %q", input.Placeholder())
	}
	if got := input.Value(); got != "initial" {
		t.Fatalf("Value = %v (%T)", got, got)
	}
	if got := input.StringValue(); got != "initial" {
		t.Fatalf("StringValue = %q", got)
	}
	if err := input.SetValue("hello"); err != nil {
		t.Fatalf("SetValue: %v", err)
	}
	if got := input.StringValue(); got != "hello" {
		t.Fatalf("value after SetValue = %q", got)
	}
	if got := input.Value().(string); got != "hello" {
		t.Fatalf("Value() = %q", got)
	}
	if err := input.SetPlaceholder("Hint"); err != nil {
		t.Fatalf("SetPlaceholder: %v", err)
	}
	if input.Placeholder() != "Hint" {
		t.Fatalf("Placeholder after set = %q", input.Placeholder())
	}
	if input.ReadOnly() {
		t.Fatal("ReadOnly should start false")
	}
	if err := input.SetReadOnly(true); err != nil {
		t.Fatalf("SetReadOnly: %v", err)
	}
	if !input.ReadOnly() {
		t.Fatal("ReadOnly should be true")
	}
	if err := input.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	if input.StringValue() != "" {
		t.Fatalf("value after Clear = %q", input.StringValue())
	}
	if err := input.SetReadOnly(false); err != nil {
		t.Fatalf("SetReadOnly false: %v", err)
	}
	if input.Secure() {
		t.Fatal("Secure should start false")
	}
	if err := input.SetSecure(true); err != nil {
		t.Fatalf("SetSecure: %v", err)
	}
	if !input.Secure() {
		t.Fatal("Secure should be true")
	}
	if err := input.SetSecure(false); err != nil || input.Secure() {
		t.Fatalf("SetSecure false: err=%v secure=%v", err, input.Secure())
	}
	if (&Element{}).Secure() {
		t.Fatal("zero Element.Secure() should be false")
	}

	area := NewTextArea(root, "Notes", "line1\nline2", NewStyle().Width(200).Height(80), TextStyle{})
	if area.Err() != nil {
		t.Fatalf("NewTextArea: %v", area.Err())
	}
	if area.Placeholder() != "Notes" || area.StringValue() != "line1\nline2" {
		t.Fatalf("area initial placeholder=%q value=%q", area.Placeholder(), area.StringValue())
	}
	if err := area.SetValue("changed"); err != nil {
		t.Fatalf("area SetValue: %v", err)
	}
	if area.StringValue() != "changed" {
		t.Fatalf("area value = %q", area.StringValue())
	}
	if err := area.SetReadOnly(true); err != nil || !area.ReadOnly() {
		t.Fatalf("area SetReadOnly: err=%v readOnly=%v", err, area.ReadOnly())
	}
	if err := area.Clear(); err != nil {
		t.Fatalf("area Clear: %v", err)
	}
	if area.StringValue() != "" {
		t.Fatalf("area after clear = %q", area.StringValue())
	}
}

func TestChoiceControls(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	checkbox := NewCheckbox(root, "Accept", false, NewStyle().Width(160).Height(28), TextStyle{})
	if checkbox.Err() != nil {
		t.Fatalf("NewCheckbox: %v", checkbox.Err())
	}
	if checkbox.Label() != "Accept" || checkbox.Checked() {
		t.Fatalf("checkbox initial label=%q checked=%v", checkbox.Label(), checkbox.Checked())
	}
	var toggleValues []bool
	sub, err := checkbox.OnToggle(func(v bool) { toggleValues = append(toggleValues, v) })
	if err != nil {
		t.Fatalf("checkbox OnToggle: %v", err)
	}
	defer sub.Close()
	if err := checkbox.Toggle(); err != nil {
		t.Fatalf("checkbox Toggle: %v", err)
	}
	if !checkbox.Checked() {
		t.Fatal("checkbox should be checked after Toggle")
	}
	if err := checkbox.SetChecked(false); err != nil {
		t.Fatalf("checkbox SetChecked: %v", err)
	}
	if checkbox.Checked() {
		t.Fatal("checkbox should be unchecked after SetChecked(false)")
	}
	if err := checkbox.SetLabel("Accepted"); err != nil {
		t.Fatalf("checkbox SetLabel: %v", err)
	}
	if checkbox.Label() != "Accepted" {
		t.Fatalf("checkbox label = %q", checkbox.Label())
	}
	if len(toggleValues) != 2 || toggleValues[0] != true || toggleValues[1] != false {
		t.Fatalf("toggle values = %v", toggleValues)
	}

	radioA := NewRadio(root, "A", true, 7, NewStyle().Width(140).Height(28), TextStyle{})
	radioB := NewRadio(root, "B", false, 7, NewStyle().Width(140).Height(28), TextStyle{})
	if radioA.Err() != nil || radioB.Err() != nil {
		t.Fatalf("NewRadio: %v / %v", radioA.Err(), radioB.Err())
	}
	if !radioA.Checked() || radioB.Checked() {
		t.Fatalf("radio initial A=%v B=%v", radioA.Checked(), radioB.Checked())
	}
	if radioA.Group() != 7 || radioB.Group() != 7 {
		t.Fatalf("radio groups = %d, %d", radioA.Group(), radioB.Group())
	}
	var selected []int64
	selSub, err := radioB.OnSelect(func(group int64) { selected = append(selected, group) })
	if err != nil {
		t.Fatalf("radio OnSelect: %v", err)
	}
	defer selSub.Close()
	if err := radioB.Select(); err != nil {
		t.Fatalf("radio Select: %v", err)
	}
	if !radioB.Checked() || radioA.Checked() {
		t.Fatalf("after select B: A=%v B=%v", radioA.Checked(), radioB.Checked())
	}
	if len(selected) != 1 || selected[0] != 7 {
		t.Fatalf("selected payload = %v", selected)
	}
	if err := radioB.SetGroup(9); err != nil {
		t.Fatalf("radio SetGroup: %v", err)
	}
	if radioB.Group() != 9 {
		t.Fatalf("radio group = %d", radioB.Group())
	}
	if err := radioA.Toggle(); err != nil {
		t.Fatalf("radio Toggle: %v", err)
	}

	toggle := NewToggle(root, "Dark", false, NewStyle().Width(160).Height(28), TextStyle{})
	if toggle.Err() != nil {
		t.Fatalf("NewToggle: %v", toggle.Err())
	}
	if err := toggle.Toggle(); err != nil {
		t.Fatalf("toggle Toggle: %v", err)
	}
	if !toggle.Checked() {
		t.Fatal("toggle should be checked")
	}
	if err := toggle.SetChecked(false); err != nil {
		t.Fatalf("toggle SetChecked: %v", err)
	}
	if toggle.Checked() {
		t.Fatal("toggle should be unchecked")
	}
}

func TestRangeAndFeedbackControls(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	r := NewRange(root, 50, 0, 100, 5, NewStyle().Width(200).Height(28))
	if r.Err() != nil {
		t.Fatalf("NewRange: %v", r.Err())
	}
	if got := r.Value(); got != float64(50) {
		t.Fatalf("range initial = %v (%T)", got, got)
	}
	if r.Minimum() != 0 || r.Maximum() != 100 || r.Step() != 5 {
		t.Fatalf("range bounds = %v..%v step %v", r.Minimum(), r.Maximum(), r.Step())
	}
	if err := r.Increment(); err != nil {
		t.Fatalf("range Increment: %v", err)
	}
	if r.FloatValue() != 55 {
		t.Fatalf("range after increment = %v", r.FloatValue())
	}
	if err := r.Decrement(); err != nil {
		t.Fatalf("range Decrement: %v", err)
	}
	if r.FloatValue() != 50 {
		t.Fatalf("range after decrement = %v", r.FloatValue())
	}
	if err := r.SetValue(20.0); err != nil {
		t.Fatalf("range SetValue: %v", err)
	}
	if r.FloatValue() != 20 {
		t.Fatalf("range after set = %v", r.FloatValue())
	}
	if err := r.SetMinimum(10); err != nil || r.Minimum() != 10 {
		t.Fatalf("SetMinimum err=%v min=%v", err, r.Minimum())
	}
	if err := r.SetMaximum(30); err != nil || r.Maximum() != 30 {
		t.Fatalf("SetMaximum err=%v max=%v", err, r.Maximum())
	}
	if err := r.SetStep(2); err != nil || r.Step() != 2 {
		t.Fatalf("SetStep err=%v step=%v", err, r.Step())
	}
	if err := r.SetValue(100.0); err != nil {
		t.Fatalf("range SetValue clamp: %v", err)
	}
	if r.FloatValue() != 30 {
		t.Fatalf("range clamped value = %v, want 30", r.FloatValue())
	}

	p := NewProgressBar(root, 0.25, false, NewStyle().Width(200).Height(12))
	if p.Err() != nil {
		t.Fatalf("NewProgressBar: %v", p.Err())
	}
	if p.Progress() != 0.25 || p.Vertical() {
		t.Fatalf("progress initial = %v vertical=%v", p.Progress(), p.Vertical())
	}
	if err := p.SetProgress(0.75); err != nil || p.Progress() != 0.75 {
		t.Fatalf("SetProgress err=%v progress=%v", err, p.Progress())
	}
	if err := p.SetVertical(true); err != nil || !p.Vertical() {
		t.Fatalf("SetVertical err=%v vertical=%v", err, p.Vertical())
	}
	if err := p.SetIndeterminate(true); err != nil || !p.Indeterminate() {
		t.Fatalf("SetIndeterminate err=%v indeterminate=%v", err, p.Indeterminate())
	}
	if err := p.Tick(0.25); err != nil {
		t.Fatalf("progress Tick: %v", err)
	}
	if err := p.SetIndeterminate(false); err != nil || p.Indeterminate() {
		t.Fatalf("SetIndeterminate false: err=%v val=%v", err, p.Indeterminate())
	}

	s := NewSpinner(root, 28, NewStyle().Width(28).Height(28))
	if s.Err() != nil {
		t.Fatalf("NewSpinner: %v", s.Err())
	}
	if s.Size() != 28 {
		t.Fatalf("spinner size = %v", s.Size())
	}
	if err := s.SetSize(32); err != nil || s.Size() != 32 {
		t.Fatalf("spinner SetSize err=%v size=%v", err, s.Size())
	}
	if err := s.Tick(0.1); err != nil {
		t.Fatalf("spinner Tick: %v", err)
	}

	badge := NewBadge(root, "new", NewStyle().Width(60).Height(20), TextStyle{})
	if badge.Err() != nil {
		t.Fatalf("NewBadge: %v", badge.Err())
	}
	if badge.Text() != "new" {
		t.Fatalf("badge text = %q", badge.Text())
	}
	if err := badge.SetText("updated"); err != nil || badge.Text() != "updated" {
		t.Fatalf("badge SetText err=%v text=%q", err, badge.Text())
	}
	if err := badge.SetCount(5); err != nil || badge.Count() != 5 {
		t.Fatalf("badge SetCount err=%v count=%d", err, badge.Count())
	}
	if err := badge.SetMaxCount(9); err != nil || badge.MaxCount() != 9 {
		t.Fatalf("badge SetMaxCount err=%v max=%d", err, badge.MaxCount())
	}
	if err := badge.Clear(); err != nil {
		t.Fatalf("badge Clear: %v", err)
	}
	if badge.Count() != 0 {
		t.Fatalf("badge count after clear = %d", badge.Count())
	}
}

func TestDividerSpacerAndFocusScope(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	d := NewDivider(root, false, 2, RGB(180, 180, 180), NewStyle().Width(200).Height(2))
	if d.Err() != nil {
		t.Fatalf("NewDivider: %v", d.Err())
	}
	if d.Vertical() {
		t.Fatal("divider should be horizontal")
	}
	if d.Thickness() != 2 {
		t.Fatalf("divider thickness = %v", d.Thickness())
	}
	if err := d.SetVertical(true); err != nil || !d.Vertical() {
		t.Fatalf("divider SetVertical err=%v vertical=%v", err, d.Vertical())
	}
	if err := d.SetThickness(3); err != nil || d.Thickness() != 3 {
		t.Fatalf("divider SetThickness err=%v thickness=%v", err, d.Thickness())
	}
	if err := d.SetColor(RGB(120, 120, 120)); err != nil {
		t.Fatalf("divider SetColor: %v", err)
	}
	if d.Color() != RGB(120, 120, 120) {
		t.Fatalf("divider color = %+v", d.Color())
	}

	sp := NewSpacer(root, 12, false, NewStyle().Width(12).Height(20))
	if sp.Err() != nil {
		t.Fatalf("NewSpacer: %v", sp.Err())
	}
	if sp.Size() != 12 || sp.Vertical() {
		t.Fatalf("spacer initial size=%v vertical=%v", sp.Size(), sp.Vertical())
	}
	if err := sp.SetSize(16); err != nil || sp.Size() != 16 {
		t.Fatalf("spacer SetSize err=%v size=%v", err, sp.Size())
	}
	if err := sp.SetVertical(true); err != nil || !sp.Vertical() {
		t.Fatalf("spacer SetVertical err=%v vertical=%v", err, sp.Vertical())
	}

	scope := NewFocusScope(root, NewStyle().Width(200).Height(100))
	if scope.Err() != nil {
		t.Fatalf("NewFocusScope: %v", scope.Err())
	}
	b1 := NewButton(scope, "one", NewStyle().Width(80).Height(28), TextStyle{})
	b2 := NewButton(scope, "two", NewStyle().Width(80).Height(28), TextStyle{})
	if err := scope.AddFocusable(b1); err != nil {
		t.Fatalf("AddFocusable: %v", err)
	}
	if err := scope.AddFocusable(b2); err != nil {
		t.Fatalf("AddFocusable 2: %v", err)
	}
	if err := scope.SetTrapFocus(true); err != nil || !scope.TrapFocus() {
		t.Fatalf("SetTrapFocus err=%v trap=%v", err, scope.TrapFocus())
	}
	if err := scope.FocusNext(); err != nil {
		t.Fatalf("FocusNext: %v", err)
	}
	if err := scope.FocusPrev(); err != nil {
		t.Fatalf("FocusPrev: %v", err)
	}
	if err := scope.FocusFirst(); err != nil {
		t.Fatalf("FocusFirst: %v", err)
	}
	if err := scope.FocusLast(); err != nil {
		t.Fatalf("FocusLast: %v", err)
	}
	if err := scope.ActivateScope(); err != nil || !scope.Active() {
		t.Fatalf("ActivateScope err=%v active=%v", err, scope.Active())
	}
	if err := scope.DeactivateScope(); err != nil {
		t.Fatalf("DeactivateScope: %v", err)
	}
	if err := scope.RemoveFocusable(b1); err != nil {
		t.Fatalf("RemoveFocusable: %v", err)
	}
	if err := scope.ClearFocusables(); err != nil {
		t.Fatalf("ClearFocusables: %v", err)
	}
	if scope.FocusableCount() < 0 {
		t.Fatalf("FocusableCount = %d", scope.FocusableCount())
	}
}

func TestListControls(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	list := NewList(root, 140, 24, NewStyle().Width(220), TextStyle{})
	if list.Err() != nil {
		t.Fatalf("NewList: %v", list.Err())
	}
	for i := 0; i < 10; i++ {
		if err := list.AppendItem("item"); err != nil {
			t.Fatalf("AppendItem: %v", err)
		}
	}
	if list.ItemCount() != 10 {
		t.Fatalf("ItemCount = %d", list.ItemCount())
	}
	if err := list.SetItemText(0, "first"); err != nil {
		t.Fatalf("SetItemText: %v", err)
	}
	var selected []int64
	sub, err := list.OnSelect(func(index int64) { selected = append(selected, index) })
	if err != nil {
		t.Fatalf("list OnSelect: %v", err)
	}
	defer sub.Close()
	if err := list.Select(3); err != nil {
		t.Fatalf("list Select: %v", err)
	}
	if list.SelectedIndex() != 3 {
		t.Fatalf("SelectedIndex = %d", list.SelectedIndex())
	}
	if len(selected) != 1 || selected[0] != 3 {
		t.Fatalf("selected = %v", selected)
	}
	if err := list.SetItemHeight(28); err != nil {
		t.Fatalf("SetItemHeight: %v", err)
	}
	if err := list.RemoveItem(0); err != nil {
		t.Fatalf("RemoveItem: %v", err)
	}
	if list.ItemCount() != 9 {
		t.Fatalf("ItemCount after remove = %d", list.ItemCount())
	}
	if err := list.SetItemCount(4); err != nil {
		t.Fatalf("SetItemCount: %v", err)
	}
	if list.ItemCount() != 4 {
		t.Fatalf("ItemCount after count = %d", list.ItemCount())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	if err := list.ScrollTo(20); err != nil {
		t.Fatalf("ScrollTo: %v", err)
	}
	if got := list.Offset(); got < 0 {
		t.Fatalf("Offset = %v", got)
	}
	if list.MaxOffset() < 0 {
		t.Fatalf("MaxOffset = %v", list.MaxOffset())
	}
	if err := list.ClearItems(); err != nil {
		t.Fatalf("ClearItems: %v", err)
	}
	if list.ItemCount() != 0 {
		t.Fatalf("ItemCount after clear = %d", list.ItemCount())
	}
	if err := list.Refresh(); err != nil {
		t.Fatalf("Refresh: %v", err)
	}
	tree, err := window.DumpTree()
	if err != nil || len(tree) == 0 {
		t.Fatalf("DumpTree: %v", err)
	}
}

func TestScrollAreaAndScrollBar(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	area := NewScrollArea(root, 120, true, NewStyle().Width(200))
	if area.Err() != nil {
		t.Fatalf("NewScrollArea: %v", area.Err())
	}
	if !area.Vertical() {
		t.Fatal("scroll area should start vertical")
	}
	if err := area.SetMaxOffset(100); err != nil {
		t.Fatalf("SetMaxOffset: %v", err)
	}
	var scrollValues []float64
	sub, err := area.OnScroll(func(v float64) { scrollValues = append(scrollValues, v) })
	if err != nil {
		t.Fatalf("area OnScroll: %v", err)
	}
	defer sub.Close()
	if err := area.SetOffset(20); err != nil {
		t.Fatalf("SetOffset: %v", err)
	}
	if area.Offset() != 20 {
		t.Fatalf("Offset = %v", area.Offset())
	}
	if err := area.ScrollTo(50); err != nil {
		t.Fatalf("ScrollTo: %v", err)
	}
	if area.Offset() != 50 {
		t.Fatalf("Offset after ScrollTo = %v", area.Offset())
	}
	if err := area.ScrollBy(10); err != nil {
		t.Fatalf("ScrollBy: %v", err)
	}
	if area.Offset() != 60 {
		t.Fatalf("Offset after ScrollBy = %v", area.Offset())
	}
	if area.MaxOffset() != 100 {
		t.Fatalf("MaxOffset = %v", area.MaxOffset())
	}
	if len(scrollValues) == 0 {
		t.Fatal("expected scroll callbacks")
	}
	if err := area.SetVertical(false); err != nil || area.Vertical() {
		t.Fatalf("SetVertical err=%v vertical=%v", err, area.Vertical())
	}

	bar := NewScrollBar(root, true, 0.25, 0, 1, 12, NewStyle().Width(12).Height(120))
	if bar.Err() != nil {
		t.Fatalf("NewScrollBar: %v", bar.Err())
	}
	if got := bar.Value(); got != float64(0.25) {
		t.Fatalf("scrollbar Value = %v (%T)", got, got)
	}
	if bar.Minimum() != 0 || bar.Maximum() != 1 || !bar.Vertical() || bar.Thickness() != 12 {
		t.Fatalf("scrollbar props min=%v max=%v vertical=%v thickness=%v", bar.Minimum(), bar.Maximum(), bar.Vertical(), bar.Thickness())
	}
	if err := bar.SetValue(0.6); err != nil {
		t.Fatalf("scrollbar SetValue: %v", err)
	}
	if bar.FloatValue() != 0.6 {
		t.Fatalf("scrollbar value = %v", bar.FloatValue())
	}
	if err := bar.SetMinimum(0); err != nil {
		t.Fatalf("scrollbar SetMinimum: %v", err)
	}
	if err := bar.SetMaximum(2); err != nil {
		t.Fatalf("scrollbar SetMaximum: %v", err)
	}
	if err := bar.SetVertical(false); err != nil || bar.Vertical() {
		t.Fatalf("scrollbar SetVertical err=%v vertical=%v", err, bar.Vertical())
	}
	if err := bar.SetThickness(16); err != nil || bar.Thickness() != 16 {
		t.Fatalf("scrollbar SetThickness err=%v thickness=%v", err, bar.Thickness())
	}
	var barValues []float64
	barSub, err := bar.OnValueChange(func(v float64) { barValues = append(barValues, v) })
	if err != nil {
		t.Fatalf("scrollbar OnValueChange: %v", err)
	}
	defer barSub.Close()
	if err := bar.Increment(); err != nil {
		t.Fatalf("scrollbar Increment: %v", err)
	}
	if err := bar.Decrement(); err != nil {
		t.Fatalf("scrollbar Decrement: %v", err)
	}
}

func TestOverlayControls(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	tooltip := NewTooltip(root, "tip", NewStyle().Width(120), TextStyle{})
	if tooltip.Err() != nil {
		t.Fatalf("NewTooltip: %v", tooltip.Err())
	}
	if tooltip.Text() != "tip" {
		t.Fatalf("tooltip text = %q", tooltip.Text())
	}
	if err := tooltip.SetTitle("tip title"); err != nil || tooltip.Text() != "tip title" {
		t.Fatalf("tooltip SetTitle err=%v text=%q", err, tooltip.Text())
	}
	if err := tooltip.SetMessage("tip message"); err != nil || tooltip.Text() != "tip message" {
		t.Fatalf("tooltip SetMessage err=%v text=%q", err, tooltip.Text())
	}
	if err := tooltip.SetDelayMS(50); err != nil {
		t.Fatalf("tooltip SetDelayMS: %v", err)
	}
	if tooltip.Open() {
		t.Fatal("tooltip should start closed")
	}
	if err := tooltip.Show(); err != nil || !tooltip.Open() {
		t.Fatalf("tooltip Show err=%v open=%v", err, tooltip.Open())
	}
	if err := tooltip.Hide(); err != nil || tooltip.Open() {
		t.Fatalf("tooltip Hide err=%v open=%v", err, tooltip.Open())
	}
	if err := tooltip.SetOpen(true); err != nil || !tooltip.Open() {
		t.Fatalf("tooltip SetOpen err=%v open=%v", err, tooltip.Open())
	}
	if err := tooltip.SetOpen(false); err != nil || tooltip.Open() {
		t.Fatalf("tooltip SetOpen false err=%v open=%v", err, tooltip.Open())
	}

	modal := NewModal(root, "Dialog", "Body", NewStyle().Width(280), TextStyle{})
	if modal.Err() != nil {
		t.Fatalf("NewModal: %v", modal.Err())
	}
	if modal.Title() != "Dialog" || modal.Message() != "Body" {
		t.Fatalf("modal title=%q message=%q", modal.Title(), modal.Message())
	}
	if err := modal.SetTitle("New title"); err != nil || modal.Title() != "New title" {
		t.Fatalf("modal SetTitle err=%v title=%q", err, modal.Title())
	}
	if err := modal.SetMessage("New body"); err != nil || modal.Message() != "New body" {
		t.Fatalf("modal SetMessage err=%v message=%q", err, modal.Message())
	}
	var confirmed, canceled, dismissed int
	cSub, _ := modal.OnActivate(func(Event) {})
	defer cSub.Close()
	// Confirm/cancel events are in the activation class; use generic Subscribe.
	subC, err := modal.Subscribe(EventClassMask(cabi.EventClassActivation), EventConfirmed, func(Event) { confirmed++ })
	if err != nil {
		t.Fatalf("modal subscribe confirmed: %v", err)
	}
	defer subC.Close()
	subX, err := modal.Subscribe(EventClassMask(cabi.EventClassActivation), EventCanceled, func(Event) { canceled++ })
	if err != nil {
		t.Fatalf("modal subscribe canceled: %v", err)
	}
	defer subX.Close()
	subD, err := modal.OnDismissed(func(Event) { dismissed++ })
	if err != nil {
		t.Fatalf("modal OnDismissed: %v", err)
	}
	defer subD.Close()
	if err := modal.Show(); err != nil || !modal.Open() {
		t.Fatalf("modal Show err=%v open=%v", err, modal.Open())
	}
	if err := modal.Confirm(); err != nil || modal.Open() || confirmed != 1 {
		t.Fatalf("modal Confirm err=%v open=%v confirmed=%d", err, modal.Open(), confirmed)
	}
	if err := modal.Show(); err != nil {
		t.Fatalf("modal Show 2: %v", err)
	}
	if err := modal.Cancel(); err != nil || modal.Open() || canceled != 1 {
		t.Fatalf("modal Cancel err=%v open=%v canceled=%d", err, modal.Open(), canceled)
	}
	if err := modal.Show(); err != nil {
		t.Fatalf("modal Show 3: %v", err)
	}
	if err := modal.Dismiss(); err != nil || modal.Open() || dismissed != 1 {
		t.Fatalf("modal Dismiss err=%v open=%v dismissed=%d", err, modal.Open(), dismissed)
	}
	if err := modal.SetModal(true); err != nil {
		t.Fatalf("modal SetModal: %v", err)
	}
	if err := modal.SetCloseOnEscape(true); err != nil {
		t.Fatalf("modal SetCloseOnEscape: %v", err)
	}
	if err := modal.SetCloseOnBackdrop(true); err != nil {
		t.Fatalf("modal SetCloseOnBackdrop: %v", err)
	}
	if err := modal.SetConfirmLabel("OK"); err != nil {
		t.Fatalf("modal SetConfirmLabel: %v", err)
	}
	if err := modal.SetCancelLabel("Back"); err != nil {
		t.Fatalf("modal SetCancelLabel: %v", err)
	}

	notification := NewNotification(root, "Saved", "All changes stored", NewStyle().Width(260), TextStyle{})
	if notification.Err() != nil {
		t.Fatalf("NewNotification: %v", notification.Err())
	}
	if notification.Title() != "Saved" || notification.Message() != "All changes stored" {
		t.Fatalf("notification title=%q message=%q", notification.Title(), notification.Message())
	}
	coreMessage, err := notification.getStringProp(cabi.PropMessage, "test")
	if err != nil || coreMessage != "Saved\nAll changes stored" {
		t.Fatalf("native notification message = %q err=%v", coreMessage, err)
	}
	if err := notification.SetTitle("Warning"); err != nil || notification.Title() != "Warning" {
		t.Fatalf("notification SetTitle err=%v title=%q", err, notification.Title())
	}
	coreMessage, _ = notification.getStringProp(cabi.PropMessage, "test")
	if coreMessage != "Warning\nAll changes stored" {
		t.Fatalf("native notification message after SetTitle = %q", coreMessage)
	}
	if err := notification.SetMessage("Disk full"); err != nil || notification.Message() != "Disk full" {
		t.Fatalf("notification SetMessage err=%v message=%q", err, notification.Message())
	}
	notifDismissed := 0
	nSub, err := notification.OnDismissed(func(Event) { notifDismissed++ })
	if err != nil {
		t.Fatalf("notification OnDismissed: %v", err)
	}
	defer nSub.Close()
	if err := notification.SetDurationMS(100); err != nil {
		t.Fatalf("notification SetDurationMS: %v", err)
	}
	if err := notification.Show(); err != nil || !notification.Open() {
		t.Fatalf("notification Show err=%v open=%v", err, notification.Open())
	}
	if err := notification.Tick(0.2); err != nil {
		t.Fatalf("notification Tick: %v", err)
	}
	if notification.Open() || notifDismissed != 1 {
		t.Fatalf("notification after tick open=%v dismissed=%d", notification.Open(), notifDismissed)
	}
	if err := notification.Show(); err != nil {
		t.Fatalf("notification Show 2: %v", err)
	}
	if err := notification.Hide(); err != nil || notification.Open() {
		t.Fatalf("notification Hide err=%v open=%v", err, notification.Open())
	}
	if err := notification.SetOpen(true); err != nil || !notification.Open() {
		t.Fatalf("notification SetOpen err=%v open=%v", err, notification.Open())
	}
	if err := notification.SetOpen(false); err != nil || notification.Open() {
		t.Fatalf("notification SetOpen false err=%v open=%v", err, notification.Open())
	}
}

func TestElementAppAccessor(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	if root == nil || root.App() != app {
		t.Fatalf("root App() = %v, want %p", root.App(), app)
	}
	child := NewContainer(root, NewStyle().Width(40).Height(20))
	if child.Err() != nil || child.App() != app {
		t.Fatalf("child App() = %v (err %v), want %p", child.App(), child.Err(), app)
	}
	var nilElement *Element
	if nilElement.App() != nil {
		t.Fatal("nil Element App() should be nil")
	}
}
