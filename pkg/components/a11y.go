// SPDX-License-Identifier: Apache-2.0

package components

import "github.com/dingtongbin/go-wenyi/pkg/wenyi"

// SetA11y sets the explicit accessibility role on el and applies non-empty
// explicit name/description values through public property setters. Empty
// name/description arguments leave existing values untouched so native
// text-name fallback remains intact; use A11yOptions/Apply or property APIs for
// broader metadata updates. It validates all arguments before any mutation and
// returns structured errors.
func SetA11y(el *wenyi.Element, role wenyi.A11yRole, name, description string) error {
	const op = "components.SetA11y"
	if err := requireElement(el, op); err != nil {
		return err
	}
	if err := validateA11yRole(op, role); err != nil {
		return err
	}
	if err := validateComponentString(op, "accessibility name", name); err != nil {
		return err
	}
	if err := validateComponentString(op, "accessibility description", description); err != nil {
		return err
	}
	props := map[wenyi.Property]wenyi.Value{
		wenyi.PropA11yRole: wenyi.IntValue(int64(role)),
	}
	if name != "" {
		props[wenyi.PropA11yName] = wenyi.StringValue(name)
	}
	if description != "" {
		props[wenyi.PropA11yDescription] = wenyi.StringValue(description)
	}
	return el.SetMany(props)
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
// on trigger are preserved. It validates that popup is a live component in the
// same App, is not trigger itself and resolves in trigger's scene before any
// mutation, so rejected targets leave flags and relations unchanged. It does
// not attach the core overlay trigger binding; use Element.SetTrigger or
// AttachTrigger for that mechanism.
func SetHasPopup(trigger, popup *wenyi.Element) error {
	const op = "components.SetHasPopup"
	if err := requireElement(trigger, op); err != nil {
		return err
	}
	if popup == nil || !popup.Valid() {
		return errorf(op, wenyi.StatusInvalidHandle, "popup is nil or no longer valid")
	}
	if trigger.App() == nil || popup.App() == nil || trigger.App() != popup.App() {
		return errorf(op, wenyi.StatusInvalidHandle, "popup is not a live component in the trigger's scene")
	}
	if trigger.Handle() == popup.Handle() {
		return errorf(op, wenyi.StatusInvalidArgument, "popup cannot be the trigger itself")
	}
	popupInfo, err := popup.Info()
	if err != nil {
		return err
	}
	if popupInfo.TypeID == 0 {
		return errorf(op, wenyi.StatusInvalidHandle, "popup is not a live component in the trigger's scene")
	}
	if _, err := trigger.Wrap(popup.Handle()); err != nil {
		return err
	}
	info, err := trigger.A11y()
	if err != nil {
		return err
	}
	oldRelations, err := trigger.A11yRelations()
	if err != nil {
		return err
	}
	if err := trigger.SetA11yControls(popup); err != nil {
		return err
	}
	if err := trigger.SetA11yFlags(info.Flags | wenyi.A11yFlagHasPopup); err != nil {
		var previous *wenyi.Element
		if oldRelations.Controls != 0 {
			if oldElement, wrapErr := trigger.Wrap(oldRelations.Controls); wrapErr == nil {
				previous = oldElement
			}
		}
		_ = trigger.SetA11yControls(previous)
		return err
	}
	return nil
}
