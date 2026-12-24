// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// SetA11y sets explicit accessibility role, name and description on el through
// Element.SetA11y. It validates el and returns structured errors; existing
// native flags are preserved by the binding.
func SetA11y(el *wenyi.Element, role wenyi.A11yRole, name, description string) error {
	const op = "components.SetA11y"
	if err := requireElement(el, op); err != nil {
		return err
	}
	return el.SetA11y(role, name, description)
}

// SetLabelledBy sets the native labelled_by relation from control to label
// through Element.SetA11yLabelledBy. A nil label clears the relation. Both
// non-nil elements must be live in the same scene; native validation rejects
// self-targets and stale handles.
func SetLabelledBy(control, label *wenyi.Element) error {
	const op = "components.SetLabelledBy"
	if err := requireElement(control, op); err != nil {
		return err
	}
	if label != nil && !label.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "label is no longer valid")
	}
	return control.SetA11yLabelledBy(label)
}

// SetDescribedBy sets the native described_by relation from control to
// description through Element.SetA11yDescribedBy. A nil description clears the
// relation. Both non-nil elements must be live in the same scene.
func SetDescribedBy(control, description *wenyi.Element) error {
	const op = "components.SetDescribedBy"
	if err := requireElement(control, op); err != nil {
		return err
	}
	if description != nil && !description.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "description is no longer valid")
	}
	return control.SetA11yDescribedBy(description)
}

// SetHasPopup marks trigger with WY_A11Y_HAS_POPUP and sets its native controls
// relation to popup using the public T2.1 flag and relation APIs. Existing flags
// on trigger are preserved. It does not attach the core overlay trigger binding;
// use Element.SetTrigger or AttachTrigger for that mechanism. Both elements
// must be live in the same scene.
func SetHasPopup(trigger, popup *wenyi.Element) error {
	const op = "components.SetHasPopup"
	if err := requireElement(trigger, op); err != nil {
		return err
	}
	if popup == nil || !popup.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "popup is nil or no longer valid")
	}
	info, err := trigger.A11y()
	if err != nil {
		return err
	}
	if err := trigger.SetA11yFlags(info.Flags | wenyi.A11yFlagHasPopup); err != nil {
		return err
	}
	return trigger.SetA11yControls(popup)
}
