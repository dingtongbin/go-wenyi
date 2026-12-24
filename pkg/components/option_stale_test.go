// SPDX-License-Identifier: Apache-2.0

package components

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestMenuSelectComboboxClosedWindowStaleAndCleanup(t *testing.T) {
	_, window, root := newTestWindow(t)
	menu, err := NewMenu(root, MenuOptions{
		Items:    []MenuItem{{Label: "Open", Value: "open"}},
		OnSelect: func(string) {},
	})
	if err != nil {
		t.Fatalf("NewMenu: %v", err)
	}
	selection, err := NewSelect(root, SelectOptions{
		Options: []SelectOption{{Label: "One", Value: "one"}},
		Value:   "one",
	})
	if err != nil {
		t.Fatalf("NewSelect: %v", err)
	}
	combo, err := NewCombobox(root, ComboboxOptions{
		Options: []ComboboxOption{{Label: "One", Value: "one"}},
		Value:   "one",
	})
	if err != nil {
		t.Fatalf("NewCombobox: %v", err)
	}
	menuSub := menu.subscriptions[0]
	selectSub := selection.subscriptions[0]
	comboSubs := append([]*wenyi.Subscription(nil), combo.subscriptions...)

	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	for _, call := range []struct {
		name string
		fn   func() error
	}{
		{"Menu.Show", func() error { return menu.Show() }},
		{"Menu.SetItems", func() error { return menu.SetItems(nil) }},
		{"Menu.OpenState", func() error { _, err := menu.OpenState(); return err }},
		{"Select.Show", func() error { return selection.Show() }},
		{"Select.SelectIndex", func() error { return selection.SelectIndex(0) }},
		{"Select.SelectedValue", func() error { _, err := selection.SelectedValue(); return err }},
		{"Combobox.Show", func() error { return combo.Show() }},
		{"Combobox.Text", func() error { _, err := combo.Text(); return err }},
		{"Combobox.SelectValue", func() error { return combo.SelectValue("one") }},
	} {
		if err := call.fn(); err == nil {
			t.Fatalf("closed-window %s should fail", call.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidHandle)
		}
	}
	for _, cleanup := range []struct {
		name string
		fn   func() error
	}{
		{"Menu.Destroy", menu.Destroy},
		{"Select.Destroy", selection.Destroy},
		{"Combobox.Destroy", combo.Destroy},
	} {
		if err := cleanup.fn(); err != nil {
			t.Fatalf("closed-window %s = %v, want nil", cleanup.name, err)
		}
		if err := cleanup.fn(); err != nil {
			t.Fatalf("closed-window second %s = %v, want nil", cleanup.name, err)
		}
	}
	if menuSub.Active() || selectSub.Active() {
		t.Fatalf("closed-window helper subscriptions still active menu=%v select=%v",
			menuSub.Active(), selectSub.Active())
	}
	for index, sub := range comboSubs {
		if sub.Active() {
			t.Fatalf("closed-window Combobox subscription %d still active", index)
		}
	}
}
