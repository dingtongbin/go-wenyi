// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func foreignControlsForHandle(t *testing.T, target uint64) (*wenyi.Element, *wenyi.Element, *wenyi.Element) {
	t.Helper()
	_, _, foreignRoot := newTestWindow(t)
	var colliding *wenyi.Element
	for {
		candidate, err := NewInput(foreignRoot, InputOptions{Placeholder: "foreign"})
		if err != nil {
			t.Fatalf("foreign NewInput: %v", err)
		}
		if candidate.Handle() == target {
			colliding = candidate.Element
			break
		}
		if candidate.Handle() > target {
			t.Fatalf("foreign handle allocation passed target %#x at %#x", target, candidate.Handle())
		}
	}
	extra, err := NewInput(foreignRoot, InputOptions{Placeholder: "foreign-extra"})
	if err != nil {
		t.Fatalf("foreign extra NewInput: %v", err)
	}
	if extra.Handle() == target {
		t.Fatalf("non-colliding foreign control unexpectedly used target handle %#x", target)
	}
	return foreignRoot, colliding, extra.Element
}

func TestFieldCompositionRelationsAndInvalidState(t *testing.T) {
	_, window, root := newTestWindow(t)
	p := PlainPalette()
	p.Text = wenyi.RGB(25, 30, 35)
	p.MutedText = wenyi.RGB(110, 115, 120)
	p.Danger = wenyi.RGB(190, 25, 35)
	p.Background = wenyi.RGB(250, 250, 250)

	rootStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(20).
		Width(280).
		Background(p.Background)
	labelStyle := wenyi.NewStyle().Height(20).WidthPercent(100).Background(wenyi.RGB(240, 240, 240))
	descriptionStyle := wenyi.NewStyle().Height(18).WidthPercent(100).Background(wenyi.RGB(235, 240, 245))
	errorStyle := wenyi.NewStyle().Height(16).WidthPercent(100).Background(wenyi.RGB(250, 235, 235))
	field, err := NewField(root, FieldOptions{
		Label:            "Email",
		Description:      "We never share it",
		Required:         true,
		Invalid:          false,
		Gap:              8,
		LabelStyle:       labelStyle,
		DescriptionStyle: descriptionStyle,
		ErrorStyle:       errorStyle,
		BaseOptions: BaseOptions{
			DebugName: "email-field",
			Palette:   &p,
			Style:     &rootStyle,
			A11y:      A11yOptions{Name: "Email field"},
		},
	})
	if err != nil {
		t.Fatalf("NewField: %v", err)
	}
	if field == nil || field.Root == nil || field.Header == nil || field.Label == nil ||
		field.ControlHost == nil || field.Description == nil || field.Error == nil {
		t.Fatal("NewField returned incomplete field view")
	}
	requireAlive(t, field.Root, testTypeContainer, root, "NewField root")
	requireAlive(t, field.Header, testTypeRow, field.Root, "NewField header")
	requireAlive(t, field.Label, testTypeText, field.Header, "NewField label")
	requireAlive(t, field.ControlHost, testTypeContainer, field.Root, "NewField control host")
	requireAlive(t, field.Description, testTypeText, field.Root, "NewField description")
	requireAlive(t, field.Error, testTypeText, field.Root, "NewField error")
	if field.Control != nil {
		t.Fatal("NewField unexpectedly set Control before AttachControl")
	}
	if field.Root.Style() != rootStyle.Display(wenyi.DisplayColumn).Gap(8) ||
		field.Root.DebugName() != "email-field" {
		t.Fatal("NewField did not apply explicit root style/debug name")
	}
	if field.Label.Text() != "Email" || field.Description.Text() != "We never share it" ||
		field.Error.Text() != "" {
		t.Fatalf("field texts = label:%q description:%q error:%q",
			field.Label.Text(), field.Description.Text(), field.Error.Text())
	}
	if field.Label.Style() != labelStyle || field.Description.Style() != descriptionStyle ||
		field.Error.Style() != errorStyle {
		t.Fatal("NewField did not apply explicit child text styles")
	}
	wantLabelTextStyle := wenyi.NewTextStyle().Color(p.Text).Size(14).Wrap(true)
	wantDescriptionTextStyle := wenyi.NewTextStyle().Color(p.MutedText).Size(12).Wrap(true)
	wantErrorTextStyle := wenyi.NewTextStyle().Color(p.Danger).Size(12).Wrap(true)
	if field.Label.TextStyle() != wantLabelTextStyle ||
		field.Description.TextStyle() != wantDescriptionTextStyle ||
		field.Error.TextStyle() != wantErrorTextStyle {
		t.Fatal("NewField child text styles do not match explicit palette-derived styles")
	}
	labelA11y, err := field.Label.A11y()
	if err != nil || labelA11y.Role != wenyi.A11yRoleLabel || labelA11y.Name != "Email" {
		t.Fatalf("field label a11y = %+v err=%v", labelA11y, err)
	}
	if field.Description.Visible() != true || field.Error.Visible() != false {
		t.Fatalf("field child visibility = description:%v error:%v",
			field.Description.Visible(), field.Error.Visible())
	}
	rootA11y, err := field.Root.A11y()
	if err != nil || rootA11y.Name != "Email field" || rootA11y.Role == wenyi.A11yRoleNone {
		t.Fatalf("field root a11y = %+v err=%v", rootA11y, err)
	}
	if !field.Root.Required() || field.Root.Invalid() {
		t.Fatalf("field root required/invalid = %v/%v", field.Root.Required(), field.Root.Invalid())
	}
	rootChildren, err := field.Root.Children()
	if err != nil || len(rootChildren) != 4 ||
		rootChildren[0].Handle() != field.Header.Handle() ||
		rootChildren[1].Handle() != field.ControlHost.Handle() ||
		rootChildren[2].Handle() != field.Description.Handle() ||
		rootChildren[3].Handle() != field.Error.Handle() {
		t.Fatalf("field root children order = %v err=%v", rootChildren, err)
	}

	control, err := NewInput(root, InputOptions{
		Placeholder: "you@example.com",
		BaseOptions: BaseOptions{
			Palette: &p,
			Style: stylePtr(wenyi.NewStyle().
				Width(260).
				Height(38).
				Background(wenyi.RGB(255, 255, 255))),
		},
	})
	if err != nil {
		t.Fatalf("field control NewInput: %v", err)
	}
	if err := field.AttachControl(control.Element); err != nil {
		t.Fatalf("Field.AttachControl: %v", err)
	}
	if field.Control != control.Element {
		t.Fatal("Field.AttachControl did not record Control")
	}
	parent, ok, err := control.Parent()
	if err != nil || !ok || parent == nil || parent.Handle() != field.ControlHost.Handle() {
		t.Fatalf("attached control parent = %v/%v err=%v", parent, ok, err)
	}
	hostChildren, err := field.ControlHost.Children()
	if err != nil || len(hostChildren) != 1 || hostChildren[0].Handle() != control.Handle() {
		t.Fatalf("control host children = %v err=%v", hostChildren, err)
	}
	if !field.Root.Required() || !control.Required() || control.Invalid() {
		t.Fatalf("attached control required/invalid = %v/%v (root required=%v)",
			control.Required(), control.Invalid(), field.Root.Required())
	}
	relations, err := control.A11yRelations()
	if err != nil || relations.LabelledBy != field.Label.Handle() ||
		relations.DescribedBy != field.Description.Handle() {
		t.Fatalf("attached control relations = %+v err=%v", relations, err)
	}
	controlA11y, err := control.A11y()
	if err != nil || !controlA11y.HasFlag(wenyi.A11yFlagRequired) ||
		controlA11y.HasFlag(wenyi.A11yFlagInvalid) {
		t.Fatalf("attached control a11y = %+v err=%v", controlA11y, err)
	}
	if err := field.AttachControl(control.Element); err != nil {
		t.Fatalf("idempotent reattach: %v", err)
	}
	hostChildren, err = field.ControlHost.Children()
	if err != nil || len(hostChildren) != 1 {
		t.Fatalf("idempotent reattach children = %v err=%v", hostChildren, err)
	}

	// Occupied fields must reject foreign-App controls before the
	// idempotence/replacement check, including colliding context-local handles.
	occupiedHandle := field.Control.Handle()
	foreignRoot, collidingForeign, nonCollidingForeign := foreignControlsForHandle(t, occupiedHandle)
	foreignBefore := rootChildCount(t, foreignRoot)
	hostBefore := rootChildCount(t, field.ControlHost)
	requireStatus(t, field.AttachControl(collidingForeign), wenyi.StatusInvalidHandle)
	requireStatus(t, field.AttachControl(nonCollidingForeign), wenyi.StatusInvalidHandle)
	if field.Control == nil || field.Control != control.Element ||
		field.Control.Handle() != occupiedHandle {
		t.Fatal("occupied field changed control after rejecting foreign targets")
	}
	if after := rootChildCount(t, field.ControlHost); after != hostBefore {
		t.Fatalf("foreign rejection mutated control host: %d -> %d", hostBefore, after)
	}
	if after := rootChildCount(t, foreignRoot); after != foreignBefore {
		t.Fatalf("foreign rejection reparented foreign children: %d -> %d", foreignBefore, after)
	}
	for name, foreign := range map[string]*wenyi.Element{
		"colliding": collidingForeign, "non-colliding": nonCollidingForeign,
	} {
		parent, ok, err := foreign.Parent()
		if err != nil || !ok || parent.Handle() != foreignRoot.Handle() {
			t.Fatalf("%s foreign control parent = %v/%v err=%v", name, parent, ok, err)
		}
	}

	// Replacing with another control or attaching a layout node/foreign/stale target is rejected.
	replacement, err := NewInput(root, InputOptions{Placeholder: "replacement"})
	if err != nil {
		t.Fatalf("replacement NewInput: %v", err)
	}
	requireStatus(t, field.AttachControl(replacement.Element), wenyi.StatusInvalidState)
	replacementParent, ok, err := replacement.Parent()
	if err != nil || !ok || replacementParent.Handle() != root.Handle() {
		t.Fatalf("rejected replacement moved parent = %v/%v err=%v", replacementParent, ok, err)
	}
	if err := replacement.Destroy(); err != nil {
		t.Fatalf("destroy replacement: %v", err)
	}

	fresh, err := NewField(root, FieldOptions{Label: "Fresh"})
	if err != nil {
		t.Fatalf("fresh NewField: %v", err)
	}
	requireStatus(t, fresh.AttachControl(nil), wenyi.StatusInvalidHandle)
	requireStatus(t, fresh.AttachControl(fresh.Root), wenyi.StatusInvalidArgument)
	requireStatus(t, fresh.AttachControl(fresh.Label), wenyi.StatusInvalidArgument)
	requireStatus(t, fresh.AttachControl(fresh.ControlHost), wenyi.StatusInvalidArgument)
	_, _, foreignRoot = newTestWindow(t)
	foreignControl, err := NewInput(foreignRoot, InputOptions{Placeholder: "foreign"})
	if err != nil {
		t.Fatalf("foreign NewInput: %v", err)
	}
	requireStatus(t, fresh.AttachControl(foreignControl.Element), wenyi.StatusInvalidHandle)
	foreignParent, ok, err := foreignControl.Parent()
	if err != nil || !ok || foreignParent.Handle() != foreignRoot.Handle() {
		t.Fatalf("foreign control moved parent = %v/%v err=%v", foreignParent, ok, err)
	}
	staleControl, err := NewInput(root, InputOptions{Placeholder: "stale"})
	if err != nil {
		t.Fatalf("stale NewInput: %v", err)
	}
	if err := staleControl.Destroy(); err != nil {
		t.Fatalf("destroy stale control: %v", err)
	}
	requireStatus(t, fresh.AttachControl(staleControl.Element), wenyi.StatusInvalidHandle)
	if fresh.Control != nil {
		t.Fatal("rejected AttachControl set Control")
	}
	var nilField *Field
	requireStatus(t, nilField.AttachControl(control.Element), wenyi.StatusInvalidHandle)
	requireStatus(t, nilField.SetInvalid(true, "x"), wenyi.StatusInvalidHandle)
	requireStatus(t, fresh.SetInvalid(true, "bad\x00message"), wenyi.StatusInvalidArgument)
	requireStatus(t, fresh.SetInvalid(true, string([]byte{0xff})), wenyi.StatusInvalidArgument)
	if fresh.Root.Invalid() || fresh.Error.Text() != "" || fresh.Error.Visible() {
		t.Fatal("invalid SetInvalid message mutated field state")
	}

	// Invalid state updates both native invalid flags and the visible error text/style.
	beforeError := field.Error
	if err := field.SetInvalid(true, "Email is required"); err != nil {
		t.Fatalf("Field.SetInvalid(true): %v", err)
	}
	if !field.Root.Invalid() || !control.Invalid() ||
		field.Error.Text() != "Email is required" || !field.Error.Visible() ||
		field.Error != beforeError || field.Error.Style() != errorStyle {
		t.Fatalf("field invalid state = root:%v control:%v error:%q visible:%v",
			field.Root.Invalid(), control.Invalid(), field.Error.Text(), field.Error.Visible())
	}
	rootA11y, err = field.Root.A11y()
	if err != nil || !rootA11y.HasFlag(wenyi.A11yFlagInvalid) {
		t.Fatalf("invalid field root a11y = %+v err=%v", rootA11y, err)
	}
	controlA11y, err = control.A11y()
	if err != nil || !controlA11y.HasFlag(wenyi.A11yFlagInvalid) {
		t.Fatalf("invalid control a11y = %+v err=%v", controlA11y, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit invalid field: %v", err)
	}
	controlComputed, err := control.ComputedStyle()
	if err != nil || controlComputed.BorderColor != p.Danger ||
		controlComputed.BorderWidth != [4]float32{2, 2, 2, 2} {
		t.Fatalf("invalid control computed style = %+v err=%v", controlComputed, err)
	}
	fieldRect, err := field.Root.Layout()
	if err != nil || fieldRect.W != 280 || fieldRect.H <= 0 {
		t.Fatalf("field layout = %+v err=%v", fieldRect, err)
	}
	headerRect, err := field.Header.Layout()
	if err != nil {
		t.Fatalf("field header layout: %v", err)
	}
	hostRect, err := field.ControlHost.Layout()
	if err != nil {
		t.Fatalf("field host layout: %v", err)
	}
	descriptionRect, err := field.Description.Layout()
	if err != nil {
		t.Fatalf("field description layout: %v", err)
	}
	errorRect, err := field.Error.Layout()
	if err != nil {
		t.Fatalf("field error layout: %v", err)
	}
	if headerRect.Y != 20 || headerRect.H != 20 ||
		hostRect.Y != headerRect.Y+headerRect.H+8 || hostRect.H != 36 ||
		descriptionRect.Y != hostRect.Y+hostRect.H+8 || descriptionRect.H != 18 ||
		errorRect.Y != descriptionRect.Y+descriptionRect.H+8 || errorRect.H != 16 ||
		fieldRect.H != headerRect.H+hostRect.H+descriptionRect.H+errorRect.H+24 {
		t.Fatalf("field layout rects = root:%+v header:%+v host:%+v description:%+v error:%+v",
			fieldRect, headerRect, hostRect, descriptionRect, errorRect)
	}

	if err := field.SetInvalid(false, ""); err != nil {
		t.Fatalf("Field.SetInvalid(false): %v", err)
	}
	if field.Root.Invalid() || control.Invalid() ||
		field.Error.Text() != "" || field.Error.Visible() {
		t.Fatalf("cleared field invalid state = root:%v control:%v error:%q visible:%v",
			field.Root.Invalid(), control.Invalid(), field.Error.Text(), field.Error.Visible())
	}
	controlA11y, err = control.A11y()
	if err != nil || controlA11y.HasFlag(wenyi.A11yFlagInvalid) {
		t.Fatalf("cleared control a11y = %+v err=%v", controlA11y, err)
	}
}

func TestFormCompositionLayoutAndValidation(t *testing.T) {
	_, window, root := newTestWindow(t)
	p := PlainPalette()
	p.Surface = wenyi.RGB(248, 248, 248)

	formStyle := wenyi.NewStyle().
		Position(wenyi.PositionAbsolute).
		Left(20).
		Top(20).
		Width(300).
		Height(230).
		Background(p.Surface)
	form, err := NewForm(root, FormOptions{
		Gap: 12,
		BaseOptions: BaseOptions{
			DebugName: "login-form",
			Palette:   &p,
			Style:     &formStyle,
			A11y:      A11yOptions{Name: "Login form"},
		},
	})
	if err != nil {
		t.Fatalf("NewForm: %v", err)
	}
	if form == nil || form.Root == nil || len(form.Fields) != 0 {
		t.Fatal("NewForm returned incomplete form view")
	}
	requireAlive(t, form.Root, testTypeContainer, root, "NewForm root")
	if form.Root.Style() != formStyle.Display(wenyi.DisplayColumn).Gap(12) ||
		form.Root.DebugName() != "login-form" {
		t.Fatal("NewForm did not apply explicit root style/debug name")
	}
	formA11y, err := form.Root.A11y()
	if err != nil || formA11y.Name != "Login form" || formA11y.Role == wenyi.A11yRoleNone {
		t.Fatalf("form root a11y = %+v err=%v", formA11y, err)
	}

	fieldStyle := wenyi.NewStyle().Width(280).Height(80)
	fieldA, err := form.AddField(FieldOptions{
		Label:       "Email",
		Description: "Account email",
		Required:    true,
		Gap:         4,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   &fieldStyle,
		},
	})
	if err != nil {
		t.Fatalf("Form.AddField A: %v", err)
	}
	fieldB, err := form.AddField(FieldOptions{
		Label:     "Password",
		ErrorText: "Password is required",
		Required:  true,
		Invalid:   true,
		Gap:       4,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   stylePtr(wenyi.NewStyle().Width(280).Height(80)),
		},
	})
	if err != nil {
		t.Fatalf("Form.AddField B: %v", err)
	}
	if len(form.Fields) != 2 || form.Fields[0] != fieldA || form.Fields[1] != fieldB {
		t.Fatalf("form fields = %+v", form.Fields)
	}
	if parentA, ok, err := fieldA.Root.Parent(); err != nil || !ok || parentA.Handle() != form.Root.Handle() {
		t.Fatalf("field A parent = %v/%v err=%v", parentA, ok, err)
	}
	if parentB, ok, err := fieldB.Root.Parent(); err != nil || !ok || parentB.Handle() != form.Root.Handle() {
		t.Fatalf("field B parent = %v/%v err=%v", parentB, ok, err)
	}
	if !fieldB.Root.Required() || !fieldB.Root.Invalid() ||
		fieldB.Error.Text() != "Password is required" || !fieldB.Error.Visible() {
		t.Fatalf("field B initial state = required:%v invalid:%v error:%q visible:%v",
			fieldB.Root.Required(), fieldB.Root.Invalid(),
			fieldB.Error.Text(), fieldB.Error.Visible())
	}
	controlA, err := NewInput(fieldB.Root, InputOptions{
		Placeholder: "password",
		BaseOptions: BaseOptions{Style: stylePtr(wenyi.NewStyle().Width(260).Height(36))},
	})
	if err != nil {
		t.Fatalf("field B control NewInput: %v", err)
	}
	if err := fieldB.AttachControl(controlA.Element); err != nil {
		t.Fatalf("field B AttachControl: %v", err)
	}
	if !controlA.Required() || !controlA.Invalid() {
		t.Fatalf("field B attached control flags = required:%v invalid:%v",
			controlA.Required(), controlA.Invalid())
	}

	beforeChildren := rootChildCount(t, root)
	beforeFormChildren := rootChildCount(t, form.Root)
	invalidAdds := []struct {
		name   string
		call   func() (*Field, error)
		status wenyi.Status
	}{
		{"nil form", func() (*Field, error) {
			var nilForm *Form
			return nilForm.AddField(FieldOptions{Label: "x"})
		}, wenyi.StatusInvalidHandle},
		{"label NUL", func() (*Field, error) {
			return form.AddField(FieldOptions{Label: "bad\x00label"})
		}, wenyi.StatusInvalidArgument},
		{"description invalid UTF-8", func() (*Field, error) {
			return form.AddField(FieldOptions{
				Label: "x", Description: string([]byte{0xff}),
			})
		}, wenyi.StatusInvalidArgument},
		{"error text NUL", func() (*Field, error) {
			return form.AddField(FieldOptions{Label: "x", ErrorText: "bad\x00error"})
		}, wenyi.StatusInvalidArgument},
		{"gap negative", func() (*Field, error) {
			return form.AddField(FieldOptions{Label: "x", Gap: -1})
		}, wenyi.StatusInvalidArgument},
		{"gap NaN", func() (*Field, error) {
			return form.AddField(FieldOptions{Label: "x", Gap: float32(math.NaN())})
		}, wenyi.StatusInvalidArgument},
		{"base debug NUL", func() (*Field, error) {
			return form.AddField(FieldOptions{
				Label: "x", BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}, wenyi.StatusInvalidArgument},
		{"base a11y invalid UTF-8", func() (*Field, error) {
			return form.AddField(FieldOptions{
				Label: "x", BaseOptions: BaseOptions{
					A11y: A11yOptions{Name: string([]byte{0xff})},
				},
			})
		}, wenyi.StatusInvalidArgument},
		{"invalid root style cleanup", func() (*Field, error) {
			return form.AddField(FieldOptions{
				Label: "x", BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
		}, wenyi.StatusInvalidArgument},
		{"invalid label style cleanup", func() (*Field, error) {
			return form.AddField(FieldOptions{
				Label:      "x",
				LabelStyle: wenyi.NewStyle().Height(float32(math.NaN())),
			})
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidAdds {
		field, err := tc.call()
		if field != nil {
			t.Fatalf("%s returned field %v on error", tc.name, field)
		}
		requireStatus(t, err, tc.status)
		if len(form.Fields) != 2 {
			t.Fatalf("%s mutated form.Fields: %d", tc.name, len(form.Fields))
		}
		if after := rootChildCount(t, root); after != beforeChildren {
			t.Fatalf("%s leaked field roots: %d -> %d", tc.name, beforeChildren, after)
		}
		if after := rootChildCount(t, form.Root); after != beforeFormChildren {
			t.Fatalf("%s leaked field children: %d -> %d", tc.name, beforeFormChildren, after)
		}
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit form: %v", err)
	}
	formComputed, err := form.Root.ComputedStyle()
	if err != nil {
		t.Fatalf("form ComputedStyle: %v", err)
	}
	if formComputed.Width.Value != 300 || formComputed.Height.Value != 230 ||
		formComputed.Background != p.Surface || formComputed.Gap < 11.9 || formComputed.Gap > 12.1 {
		t.Fatalf("form computed style = %+v", formComputed)
	}
	formRect, err := form.Root.Layout()
	if err != nil || formRect != (wenyi.Rect{X: 20, Y: 20, W: 300, H: 230}) {
		t.Fatalf("form layout = %+v err=%v", formRect, err)
	}
	rectA, err := fieldA.Root.Layout()
	if err != nil {
		t.Fatalf("field A layout: %v", err)
	}
	rectB, err := fieldB.Root.Layout()
	if err != nil {
		t.Fatalf("field B layout: %v", err)
	}
	if rectA.Y != 20 || rectB.Y != rectA.Y+rectA.H+12 ||
		rectA.W != 280 || rectA.H != 80 || rectB.W != 280 || rectB.H != 80 {
		t.Fatalf("form field layouts = A:%+v B:%+v", rectA, rectB)
	}
	requireColorNear(t, capturePixel(t, window, 310, 220), p.Surface, 2, "form background pixel")

	// Form rejects invalid construction options before/with cleanup.
	beforeRoot := rootChildCount(t, root)
	invalidForms := []struct {
		name   string
		call   func() (*Form, error)
		status wenyi.Status
	}{
		{"nil parent", func() (*Form, error) {
			return NewForm(nil, FormOptions{})
		}, wenyi.StatusInvalidHandle},
		{"gap negative", func() (*Form, error) {
			return NewForm(root, FormOptions{Gap: -1})
		}, wenyi.StatusInvalidArgument},
		{"gap NaN", func() (*Form, error) {
			return NewForm(root, FormOptions{Gap: float32(math.NaN())})
		}, wenyi.StatusInvalidArgument},
		{"base debug NUL", func() (*Form, error) {
			return NewForm(root, FormOptions{BaseOptions: BaseOptions{DebugName: "bad\x00debug"}})
		}, wenyi.StatusInvalidArgument},
		{"base a11y invalid UTF-8", func() (*Form, error) {
			return NewForm(root, FormOptions{BaseOptions: BaseOptions{
				A11y: A11yOptions{Description: string([]byte{0xff})},
			}})
		}, wenyi.StatusInvalidArgument},
		{"invalid style cleanup", func() (*Form, error) {
			return NewForm(root, FormOptions{BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Height(float32(math.NaN()))),
			}})
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidForms {
		form, err := tc.call()
		if form != nil {
			t.Fatalf("%s returned form %v on error", tc.name, form)
		}
		requireStatus(t, err, tc.status)
		if after := rootChildCount(t, root); after != beforeRoot {
			t.Fatalf("%s leaked form root: %d -> %d", tc.name, beforeRoot, after)
		}
	}

	// Field options validate independently before node creation.
	beforeRoot = rootChildCount(t, root)
	invalidFields := []struct {
		name   string
		call   func() (*Field, error)
		status wenyi.Status
	}{
		{"nil parent", func() (*Field, error) {
			return NewField(nil, FieldOptions{Label: "x"})
		}, wenyi.StatusInvalidHandle},
		{"label NUL", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "bad\x00label"})
		}, wenyi.StatusInvalidArgument},
		{"description invalid UTF-8", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", Description: string([]byte{0xff})})
		}, wenyi.StatusInvalidArgument},
		{"error text NUL", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", ErrorText: "bad\x00error"})
		}, wenyi.StatusInvalidArgument},
		{"gap negative", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", Gap: -1})
		}, wenyi.StatusInvalidArgument},
		{"gap NaN", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", Gap: float32(math.NaN())})
		}, wenyi.StatusInvalidArgument},
		{"base debug NUL", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", BaseOptions: BaseOptions{DebugName: "bad\x00debug"}})
		}, wenyi.StatusInvalidArgument},
		{"base a11y invalid UTF-8", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", BaseOptions: BaseOptions{
				A11y: A11yOptions{Name: string([]byte{0xff})},
			}})
		}, wenyi.StatusInvalidArgument},
		{"invalid root style cleanup", func() (*Field, error) {
			return NewField(root, FieldOptions{Label: "x", BaseOptions: BaseOptions{
				Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
			}})
		}, wenyi.StatusInvalidArgument},
		{"invalid description style cleanup", func() (*Field, error) {
			return NewField(root, FieldOptions{
				Label:            "x",
				DescriptionStyle: wenyi.NewStyle().Width(float32(math.NaN())),
			})
		}, wenyi.StatusInvalidArgument},
	}
	for _, tc := range invalidFields {
		field, err := tc.call()
		if field != nil {
			t.Fatalf("%s returned field %v on error", tc.name, field)
		}
		requireStatus(t, err, tc.status)
		if after := rootChildCount(t, root); after != beforeRoot {
			t.Fatalf("%s leaked field nodes: %d -> %d", tc.name, beforeRoot, after)
		}
	}

	if err := form.Root.Destroy(); err != nil {
		t.Fatalf("destroy form root: %v", err)
	}
	if _, err := form.AddField(FieldOptions{Label: "after destroy"}); err == nil {
		t.Fatal("stale form accepted AddField")
	} else {
		requireStatus(t, err, wenyi.StatusInvalidHandle)
	}
}
