// SPDX-License-Identifier: Apache-2.0

package components

import (
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestControlledLifecycleCleanup(t *testing.T) {
	_, window, root := newTestWindow(t)
	before := rootChildCount(t, root)

	// Controlled Input: active helper subscription writes before Close, then
	// Close releases the callback, destroys the element and is idempotent.
	state := "seed"
	writes := 0
	binding := Binding[string]{
		Read: func() (string, error) { return state, nil },
		Write: func(v string) error {
			writes++
			state = v
			return nil
		},
	}
	input, err := NewInput(root, InputOptions{
		Controlled: &binding,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(200).Height(36)),
		},
	})
	if err != nil {
		t.Fatalf("lifecycle NewInput: %v", err)
	}
	if len(input.subscriptions) != 1 || !input.subscriptions[0].Active() {
		t.Fatalf("input subscriptions = %v", input.subscriptions)
	}
	inputSub := input.subscriptions[0]
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit input lifecycle: %v", err)
	}
	if err := input.Focus(); err != nil {
		t.Fatalf("Focus input lifecycle: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused input lifecycle: %v", err)
	}
	if err := window.InjectText("!"); err != nil {
		t.Fatalf("InjectText lifecycle: %v", err)
	}
	if writes != 1 || !strings.Contains(input.Text(), "!") {
		t.Fatalf("controlled input before close = writes:%d text:%q", writes, input.Text())
	}
	if err := input.Close(); err != nil {
		t.Fatalf("input.Close: %v", err)
	}
	if inputSub.Active() {
		t.Fatal("input subscription still active after Close")
	}
	if len(input.subscriptions) != 0 || input.Valid() {
		t.Fatalf("input after Close = subs:%d valid:%v", len(input.subscriptions), input.Valid())
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("input.Close leaked nodes: %d -> %d", before, after)
	}
	if err := input.Close(); err != nil {
		t.Fatalf("second input.Close: %v", err)
	}
	if err := input.Destroy(); err != nil {
		t.Fatalf("input.Destroy after Close: %v", err)
	}
	var nilControlled *ControlledElement
	if err := nilControlled.Close(); err != nil {
		t.Fatalf("nil ControlledElement.Close: %v", err)
	}
	if err := nilControlled.Destroy(); err != nil {
		t.Fatalf("nil ControlledElement.Destroy: %v", err)
	}

	// Controlled TextArea uses Destroy alias cleanup.
	areaState := "area"
	areaBinding := Binding[string]{
		Read: func() (string, error) { return areaState, nil },
		Write: func(v string) error {
			areaState = v
			return nil
		},
	}
	area, err := NewTextArea(root, TextAreaOptions{
		Controlled: &areaBinding,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(220).Height(96)),
		},
	})
	if err != nil {
		t.Fatalf("lifecycle NewTextArea: %v", err)
	}
	if len(area.subscriptions) != 1 || !area.subscriptions[0].Active() {
		t.Fatalf("textarea subscriptions = %v", area.subscriptions)
	}
	areaSub := area.subscriptions[0]
	if err := area.Destroy(); err != nil {
		t.Fatalf("textarea.Destroy: %v", err)
	}
	if areaSub.Active() || area.Valid() || len(area.subscriptions) != 0 {
		t.Fatalf("textarea after Destroy = active:%v valid:%v subs:%d",
			areaSub.Active(), area.Valid(), len(area.subscriptions))
	}
	if err := area.Close(); err != nil {
		t.Fatalf("textarea.Close after Destroy: %v", err)
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("textarea.Destroy leaked nodes: %d -> %d", before, after)
	}

	// External embedded Element.Destroy bypasses wrapper teardown until Close
	// is called; Close must still release the helper subscription safely.
	checkboxBinding := Binding[bool]{
		Read:  func() (bool, error) { return false, nil },
		Write: func(bool) error { return nil },
	}
	checkbox, err := NewCheckbox(root, CheckboxOptions{
		Label:      "Lifecycle checkbox",
		Controlled: &checkboxBinding,
	})
	if err != nil {
		t.Fatalf("lifecycle NewCheckbox: %v", err)
	}
	if len(checkbox.subscriptions) != 1 {
		t.Fatalf("checkbox subscriptions = %v", checkbox.subscriptions)
	}
	checkboxSub := checkbox.subscriptions[0]
	if err := checkbox.Element.Destroy(); err != nil {
		t.Fatalf("checkbox.Element.Destroy: %v", err)
	}
	if err := checkbox.Close(); err != nil {
		t.Fatalf("checkbox.Close after Element.Destroy: %v", err)
	}
	if checkboxSub.Active() || checkbox.Valid() || len(checkbox.subscriptions) != 0 {
		t.Fatalf("checkbox after Close = active:%v valid:%v subs:%d",
			checkboxSub.Active(), checkbox.Valid(), len(checkbox.subscriptions))
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("checkbox.Close leaked nodes: %d -> %d", before, after)
	}

	// Controlled Toggle and Slider Open/Close lifecycle.
	toggleBinding := Binding[bool]{
		Read:  func() (bool, error) { return false, nil },
		Write: func(bool) error { return nil },
	}
	toggle, err := NewToggle(root, ToggleOptions{Label: "Lifecycle toggle", Controlled: &toggleBinding})
	if err != nil {
		t.Fatalf("lifecycle NewToggle: %v", err)
	}
	if len(toggle.subscriptions) != 1 || !toggle.subscriptions[0].Active() {
		t.Fatalf("toggle subscriptions = %v", toggle.subscriptions)
	}
	toggleSub := toggle.subscriptions[0]
	if err := toggle.Close(); err != nil {
		t.Fatalf("toggle.Close: %v", err)
	}
	if toggleSub.Active() || toggle.Valid() || rootChildCount(t, root) != before {
		t.Fatalf("toggle after Close = active:%v valid:%v children:%d",
			toggleSub.Active(), toggle.Valid(), rootChildCount(t, root))
	}

	sliderBinding := Binding[float64]{
		Read:  func() (float64, error) { return 0.5, nil },
		Write: func(float64) error { return nil },
	}
	slider, err := NewSlider(root, SliderOptions{
		Min: 0, Max: 1, Step: 0.1,
		Controlled: &sliderBinding,
	})
	if err != nil {
		t.Fatalf("lifecycle NewSlider: %v", err)
	}
	if len(slider.subscriptions) != 1 || !slider.subscriptions[0].Active() {
		t.Fatalf("slider subscriptions = %v", slider.subscriptions)
	}
	sliderSub := slider.subscriptions[0]
	if err := slider.Close(); err != nil {
		t.Fatalf("slider.Close: %v", err)
	}
	if sliderSub.Active() || slider.Valid() || rootChildCount(t, root) != before {
		t.Fatalf("slider after Close = active:%v valid:%v children:%d",
			sliderSub.Active(), slider.Valid(), rootChildCount(t, root))
	}

	// Controlled RadioGroup closes all per-item subscriptions and destroys root.
	radioSelected := int64(0)
	radioBinding := Binding[int64]{
		Read: func() (int64, error) { return radioSelected, nil },
		Write: func(v int64) error {
			radioSelected = v
			return nil
		},
	}
	group, err := NewRadioGroup(root, RadioGroupOptions{
		Value:      55,
		Controlled: &radioBinding,
		Options:    []RadioItem{{Label: "A"}, {Label: "B"}},
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(220).Height(90)),
		},
	})
	if err != nil {
		t.Fatalf("lifecycle NewRadioGroup: %v", err)
	}
	if len(group.subscriptions) != 2 || !group.subscriptions[0].Active() || !group.subscriptions[1].Active() {
		t.Fatalf("radio group subscriptions = %v", group.subscriptions)
	}
	groupSubs := append([]*wenyi.Subscription(nil), group.subscriptions...)
	if err := group.Close(); err != nil {
		t.Fatalf("group.Close: %v", err)
	}
	for index, sub := range groupSubs {
		if sub.Active() {
			t.Fatalf("radio group subscription %d still active", index)
		}
	}
	if group.Root.Valid() || len(group.subscriptions) != 0 || rootChildCount(t, root) != before {
		t.Fatalf("radio group after Close = rootValid:%v subs:%d children:%d",
			group.Root.Valid(), len(group.subscriptions), rootChildCount(t, root))
	}
	if err := group.Close(); err != nil {
		t.Fatalf("second group.Close: %v", err)
	}
	if err := group.Destroy(); err != nil {
		t.Fatalf("group.Destroy after Close: %v", err)
	}
	var nilGroup *RadioGroup
	if err := nilGroup.Close(); err != nil {
		t.Fatalf("nil RadioGroup.Close: %v", err)
	}
	if err := nilGroup.Destroy(); err != nil {
		t.Fatalf("nil RadioGroup.Destroy: %v", err)
	}

	// Repeated dynamic create/close in one live window does not leave active
	// subscriptions or child nodes behind.
	loopBinding := Binding[string]{
		Read:  func() (string, error) { return "loop", nil },
		Write: func(string) error { return nil },
	}
	for index := 0; index < 5; index++ {
		ctrl, err := NewInput(root, InputOptions{Controlled: &loopBinding})
		if err != nil {
			t.Fatalf("dynamic NewInput %d: %v", index, err)
		}
		if len(ctrl.subscriptions) != 1 {
			t.Fatalf("dynamic input %d subscriptions = %v", index, ctrl.subscriptions)
		}
		sub := ctrl.subscriptions[0]
		if err := ctrl.Close(); err != nil {
			t.Fatalf("dynamic input %d Close: %v", index, err)
		}
		if sub.Active() {
			t.Fatalf("dynamic input %d subscription remained active", index)
		}
		if after := rootChildCount(t, root); after != before {
			t.Fatalf("dynamic input %d leaked nodes: %d -> %d", index, before, after)
		}
	}

	// Scene/App teardown still releases controlled subscriptions; subsequent
	// wrapper Close remains nil-safe and idempotent against invalid handles.
	otherApp, err := wenyi.NewApp(wenyi.AppOptions{
		Width: 200, Height: 150, Headless: true, Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("other NewApp: %v", err)
	}
	otherWindow, err := otherApp.NewWindow(wenyi.WindowOptions{Title: "lifecycle-other", Show: false})
	if err != nil {
		otherApp.Close()
		t.Fatalf("other NewWindow: %v", err)
	}
	otherBinding := Binding[string]{
		Read:  func() (string, error) { return "other", nil },
		Write: func(string) error { return nil },
	}
	otherCtrl, err := NewInput(otherWindow.Root(), InputOptions{Controlled: &otherBinding})
	if err != nil {
		_ = otherWindow.Close()
		otherApp.Close()
		t.Fatalf("other controlled NewInput: %v", err)
	}
	otherSub := otherCtrl.subscriptions[0]
	if !otherSub.Active() {
		t.Fatal("other controlled subscription inactive before App.Close")
	}
	otherApp.Close()
	if otherSub.Active() {
		t.Fatal("other controlled subscription still active after App.Close")
	}
	if err := otherCtrl.Close(); err != nil {
		t.Fatalf("otherCtrl.Close after App.Close: %v", err)
	}
	if err := otherCtrl.Close(); err != nil {
		t.Fatalf("second otherCtrl.Close: %v", err)
	}
	if err := otherCtrl.Destroy(); err != nil {
		t.Fatalf("otherCtrl.Destroy after App.Close: %v", err)
	}
}

func TestControlledCallbackPanicsAreRecovered(t *testing.T) {
	_, window, root := newTestWindow(t)

	// Direct Binding panic recovery -> structured StatusInvalidState errors.
	readPanic := Binding[string]{
		Read:  func() (string, error) { panic("read boom") },
		Write: func(string) error { return nil },
	}
	if _, err := readPanic.Value(); err == nil {
		t.Fatal("Read panic expected structured error")
	} else if structured := requireStatus(t, err, wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Read callback panicked") ||
		!strings.Contains(structured.Message, "read boom") {
		t.Fatalf("Read panic message = %q", structured.Message)
	}

	validateWrites := 0
	validatePanic := Binding[string]{
		Read:  func() (string, error) { return "", nil },
		Write: func(string) error { validateWrites++; return nil },
		Validate: func(string) error {
			panic("validate boom")
		},
	}
	if err := validatePanic.Set("value"); err == nil {
		t.Fatal("Validate panic expected structured error")
	} else if structured := requireStatus(t, err, wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Validate callback panicked") ||
		!strings.Contains(structured.Message, "validate boom") || validateWrites != 0 {
		t.Fatalf("Validate panic = message:%q writes:%d", structured.Message, validateWrites)
	}

	writePanic := Binding[string]{
		Read:  func() (string, error) { return "", nil },
		Write: func(string) error { panic("write boom") },
	}
	if err := writePanic.Set("value"); err == nil {
		t.Fatal("Write panic expected structured error")
	} else if structured := requireStatus(t, err, wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Write callback panicked") ||
		!strings.Contains(structured.Message, "write boom") {
		t.Fatalf("Write panic message = %q", structured.Message)
	}

	// Constructor-time Read panic becomes a structured error with no node leak.
	before := rootChildCount(t, root)
	initialReadPanic := Binding[string]{
		Read:  func() (string, error) { panic("initial read boom") },
		Write: func(string) error { return nil },
	}
	initialInput, err := NewInput(root, InputOptions{
		Controlled: &initialReadPanic,
		OnError:    func(error) {},
	})
	requireNilResult(t, initialInput)
	if err == nil {
		t.Fatal("initial Read panic expected constructor error")
	}
	if structured := requireStatus(t, err, wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Read callback panicked") ||
		!strings.Contains(structured.Message, "initial read boom") {
		t.Fatalf("initial Read panic message = %q", structured.Message)
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("initial Read panic leaked nodes: %d -> %d", before, after)
	}
	initialCheckbox, err := NewCheckbox(root, CheckboxOptions{
		Label: "Panic checkbox",
		Controlled: &Binding[bool]{
			Read:  func() (bool, error) { panic("checkbox read boom") },
			Write: func(bool) error { return nil },
		},
	})
	requireNilResult(t, initialCheckbox)
	requireStatus(t, err, wenyi.StatusInvalidState)
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("checkbox initial Read panic leaked nodes: %d -> %d", before, after)
	}

	// Event-time Validate panic is routed to OnError without calling Write.
	state := "seed"
	writes := 0
	var validateRouted []error
	eventValidate := Binding[string]{
		Read: func() (string, error) { return state, nil },
		Write: func(v string) error {
			writes++
			state = v
			return nil
		},
		Validate: func(string) error { panic("event validate boom") },
	}
	validateControl, err := NewInput(root, InputOptions{
		Controlled: &eventValidate,
		OnError:    func(err error) { validateRouted = append(validateRouted, err) },
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(180).Height(36)),
		},
	})
	if err != nil {
		t.Fatalf("event validate NewInput: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit event validate input: %v", err)
	}
	if err := validateControl.Focus(); err != nil {
		t.Fatalf("Focus event validate input: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused event validate input: %v", err)
	}
	if err := window.InjectText("A"); err != nil {
		t.Fatalf("InjectText event validate input: %v", err)
	}
	if writes != 0 || len(validateRouted) != 1 || !strings.Contains(validateControl.Text(), "A") {
		t.Fatalf("event Validate panic = writes:%d routed:%v text:%q",
			writes, validateRouted, validateControl.Text())
	}
	if structured := requireStatus(t, validateRouted[0], wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Validate callback panicked") ||
		!strings.Contains(structured.Message, "event validate boom") {
		t.Fatalf("event Validate routed message = %q", structured.Message)
	}
	if err := validateControl.Close(); err != nil {
		t.Fatalf("close event validate input: %v", err)
	}

	// Event-time Write panic is routed to OnError while native text remains updated.
	writeState := "seed"
	var writeRouted []error
	eventWrite := Binding[string]{
		Read:  func() (string, error) { return writeState, nil },
		Write: func(string) error { panic("event write boom") },
	}
	writeControl, err := NewInput(root, InputOptions{
		Controlled: &eventWrite,
		OnError:    func(err error) { writeRouted = append(writeRouted, err) },
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Width(180).Height(36)),
		},
	})
	if err != nil {
		t.Fatalf("event write NewInput: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit event write input: %v", err)
	}
	if err := writeControl.Focus(); err != nil {
		t.Fatalf("Focus event write input: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused event write input: %v", err)
	}
	if err := window.InjectText("B"); err != nil {
		t.Fatalf("InjectText event write input: %v", err)
	}
	if len(writeRouted) != 1 || !strings.Contains(writeControl.Text(), "B") || writeState != "seed" {
		t.Fatalf("event Write panic = routed:%v text:%q state:%q",
			writeRouted, writeControl.Text(), writeState)
	}
	if structured := requireStatus(t, writeRouted[0], wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Write callback panicked") ||
		!strings.Contains(structured.Message, "event write boom") {
		t.Fatalf("event Write routed message = %q", structured.Message)
	}
	if err := writeControl.Close(); err != nil {
		t.Fatalf("close event write input: %v", err)
	}

	// Choice event callback panic is routed through the same binding recovery.
	var choiceRouted []error
	choosePanic := Binding[bool]{
		Read:  func() (bool, error) { return false, nil },
		Write: func(bool) error { panic("toggle write boom") },
	}
	toggle, err := NewToggle(root, ToggleOptions{
		Label:      "Panic toggle",
		Controlled: &choosePanic,
		OnError:    func(err error) { choiceRouted = append(choiceRouted, err) },
	})
	if err != nil {
		t.Fatalf("panic toggle NewToggle: %v", err)
	}
	if err := toggle.Toggle(); err != nil {
		t.Fatalf("panic toggle Toggle: %v", err)
	}
	if !toggle.Checked() || len(choiceRouted) != 1 {
		t.Fatalf("panic toggle = checked:%v routed:%v", toggle.Checked(), choiceRouted)
	}
	if structured := requireStatus(t, choiceRouted[0], wenyi.StatusInvalidState); !strings.Contains(structured.Message, "Write callback panicked") ||
		!strings.Contains(structured.Message, "toggle write boom") {
		t.Fatalf("toggle panic message = %q", structured.Message)
	}
	if err := toggle.Close(); err != nil {
		t.Fatalf("panic toggle Close: %v", err)
	}
}
