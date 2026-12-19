// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"
)

type testKit struct {
	name    string
	install func(app *App) error
}

func (k *testKit) Name() string { return k.name }
func (k *testKit) Install(app *App) error {
	if k.install != nil {
		return k.install(app)
	}
	return nil
}

func TestRegistryKitInstallAndCreate(t *testing.T) {
	app1 := newHeadlessTestApp(t)
	app2 := newHeadlessTestApp(t)
	window1 := newHeadlessTestWindow(t, app1)
	root1 := window1.Root()

	kit := &testKit{
		name: "sample",
		install: func(app *App) error {
			if err := app.RegisterComponent(ComponentDef{
				Name:    "sample.stat",
				Summary: "A tiny stat row",
				Factory: func(parent *Element, options any) (*Element, error) {
					label, ok := options.(string)
					if !ok || label == "" {
						return nil, fmt.Errorf("sample.stat expects a non-empty string option")
					}
					row := NewRow(parent, NewStyle().Display(DisplayRow).Gap(6).Height(24))
					if row.Err() != nil {
						return nil, row.Err()
					}
					if badge := NewBadge(row, "kit", NewStyle().Width(48).Height(20), TextStyle{}); badge.Err() != nil {
						return nil, badge.Err()
					}
					if text := NewText(row, label, NewStyle().Width(120).Height(20), TextStyle{}); text.Err() != nil {
						return nil, text.Err()
					}
					return row, nil
				},
			}); err != nil {
				return err
			}
			return app.RegisterComponent(ComponentDef{
				Name:    "sample.banner",
				Summary: "Banner text",
				Factory: func(parent *Element, options any) (*Element, error) {
					text := NewText(parent, fmt.Sprint(options), NewStyle().Width(200).Height(24), TextStyle{})
					if text.Err() != nil {
						return nil, text.Err()
					}
					return text, nil
				},
			})
		},
	}
	if err := app1.Use(kit); err != nil {
		t.Fatalf("Use: %v", err)
	}
	if got := app1.ComponentNames(); !reflect.DeepEqual(got, []string{"sample.banner", "sample.stat"}) {
		t.Fatalf("ComponentNames = %v", got)
	}
	if app2.ComponentNames() != nil && len(app2.ComponentNames()) != 0 {
		t.Fatalf("app2 should not see app1 registry: %v", app2.ComponentNames())
	}
	def, ok := app1.ComponentDef("sample.stat")
	if !ok || def.Summary != "A tiny stat row" || def.Factory == nil {
		t.Fatalf("ComponentDef = %+v ok=%v", def, ok)
	}
	if _, ok := app2.ComponentDef("sample.stat"); ok {
		t.Fatal("app2 ComponentDef should not find app1 component")
	}
	if got := app1.InstalledKits(); !reflect.DeepEqual(got, []string{"sample"}) {
		t.Fatalf("InstalledKits = %v", got)
	}

	// Create through the registry and mix direct base components.
	stat, err := app1.CreateComponent("sample.stat", root1, "42 ms")
	if err != nil {
		t.Fatalf("CreateComponent: %v", err)
	}
	if !stat.Valid() {
		t.Fatal("created component is invalid")
	}
	banner, err := app1.CreateComponent("sample.banner", root1, "hello")
	if err != nil {
		t.Fatalf("CreateComponent banner: %v", err)
	}
	if banner.Text() != "hello" {
		t.Fatalf("banner text = %q", banner.Text())
	}
	if button := NewButton(root1, "base", NewStyle().Width(80).Height(30), TextStyle{}); button.Err() != nil {
		t.Fatalf("base component: %v", button.Err())
	}

	// Rejected options and unknown component produce clear errors.
	if _, err := app1.CreateComponent("sample.stat", root1, 123); err == nil {
		t.Fatal("expected type rejection error for stat options")
	} else if !strings.Contains(err.Error(), "expects a non-empty string option") {
		t.Fatalf("unexpected rejection error: %v", err)
	}
	if _, err := app1.CreateComponent("sample.missing", root1, nil); err == nil {
		t.Fatal("expected unknown component error")
	} else {
		var structured *Error
		if !errors.As(err, &structured) || structured.Status != StatusNotFound {
			t.Fatalf("expected not found error, got %v", err)
		}
	}
	// CreateComponent requires valid parent from the same app.
	window2 := newHeadlessTestWindow(t, app2)
	if _, err := app1.CreateComponent("sample.banner", window2.Root(), "x"); err == nil {
		t.Fatal("expected cross-app parent rejection")
	}
	// Same kit can be installed on another App independently.
	if err := app2.Use(kit); err != nil {
		t.Fatalf("Use on app2: %v", err)
	}
	if got := app2.ComponentNames(); !reflect.DeepEqual(got, []string{"sample.banner", "sample.stat"}) {
		t.Fatalf("app2 ComponentNames = %v", got)
	}
	component2, err := app2.CreateComponent("sample.banner", window2.Root(), "app2")
	if err != nil || component2.Text() != "app2" {
		t.Fatalf("app2 CreateComponent: e=%v err=%v", component2, err)
	}
}

func TestRegistryDuplicatesAndRollback(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	if err := app.RegisterComponent(ComponentDef{Name: "alpha.one", Summary: "one", Factory: func(parent *Element, options any) (*Element, error) {
		return NewText(parent, "one", NewStyle(), TextStyle{}), nil
	}}); err != nil {
		t.Fatalf("RegisterComponent: %v", err)
	}
	// Duplicate component name.
	err := app.RegisterComponent(ComponentDef{Name: "alpha.one", Factory: func(parent *Element, options any) (*Element, error) {
		return NewText(parent, "dup", NewStyle(), TextStyle{}), nil
	}})
	var structured *Error
	if !errors.As(err, &structured) || structured.Status != StatusAlreadyExists {
		t.Fatalf("duplicate component error = %v", err)
	}
	// Unqualified name and nil factory rejected.
	if err := app.RegisterComponent(ComponentDef{Name: "unqualified", Factory: func(parent *Element, options any) (*Element, error) {
		return NewText(parent, "x", NewStyle(), TextStyle{}), nil
	}}); err == nil {
		t.Fatal("unqualified component name should be rejected")
	}
	if err := app.RegisterComponent(ComponentDef{Name: "alpha.nilfactory"}); err == nil {
		t.Fatal("nil factory should be rejected")
	}
	if err := app.RegisterComponent(ComponentDef{Name: "alpha.", Factory: func(parent *Element, options any) (*Element, error) {
		return NewText(parent, "x", NewStyle(), TextStyle{}), nil
	}}); err == nil {
		t.Fatal("trailing-dot name should be rejected")
	}

	// Duplicate kit names rejected, including the same kit installed twice.
	kitA := &testKit{name: "dupkit"}
	if err := app.Use(kitA); err != nil {
		t.Fatalf("Use kitA: %v", err)
	}
	if err := app.Use(kitA); err == nil {
		t.Fatal("duplicate kit name should be rejected")
	} else if !errors.As(err, &structured) || structured.Status != StatusAlreadyExists {
		t.Fatalf("duplicate kit error = %v", err)
	}
	other := &testKit{name: "dupkit"}
	if err := app.Use(other); err == nil {
		t.Fatal("same kit name from another kit instance should be rejected")
	}

	// Failed install rolls back all components it registered.
	failing := &testKit{
		name: "failing",
		install: func(app *App) error {
			if err := app.RegisterComponent(ComponentDef{Name: "failing.first", Factory: func(parent *Element, options any) (*Element, error) {
				return NewText(parent, "first", NewStyle(), TextStyle{}), nil
			}}); err != nil {
				return err
			}
			if err := app.RegisterComponent(ComponentDef{Name: "failing.second", Factory: func(parent *Element, options any) (*Element, error) {
				return NewText(parent, "second", NewStyle(), TextStyle{}), nil
			}}); err != nil {
				return err
			}
			return errors.New("boom")
		},
	}
	if err := app.Use(failing); err == nil {
		t.Fatal("failing kit should return error")
	}
	if _, ok := app.ComponentDef("failing.first"); ok {
		t.Fatal("failing.first should be rolled back")
	}
	if _, ok := app.ComponentDef("failing.second"); ok {
		t.Fatal("failing.second should be rolled back")
	}
	if got := app.InstalledKits(); !reflect.DeepEqual(got, []string{"dupkit"}) {
		t.Fatalf("InstalledKits after failed install = %v", got)
	}

	// Duplicate component registration inside a kit causes rollback.
	duplicating := &testKit{
		name: "duplicating",
		install: func(app *App) error {
			if err := app.RegisterComponent(ComponentDef{Name: "duplicating.ok", Factory: func(parent *Element, options any) (*Element, error) {
				return NewText(parent, "ok", NewStyle(), TextStyle{}), nil
			}}); err != nil {
				return err
			}
			return app.RegisterComponent(ComponentDef{Name: "alpha.one", Factory: func(parent *Element, options any) (*Element, error) {
				return NewText(parent, "dup", NewStyle(), TextStyle{}), nil
			}})
		},
	}
	if err := app.Use(duplicating); err == nil {
		t.Fatal("kit registering duplicate component should fail")
	}
	if _, ok := app.ComponentDef("duplicating.ok"); ok {
		t.Fatal("duplicating.ok should be rolled back")
	}
	// Registry still has original alpha.one untouched.
	if def, ok := app.ComponentDef("alpha.one"); !ok || def.Summary != "one" {
		t.Fatalf("alpha.one changed after rollback: %+v ok=%v", def, ok)
	}

	// Kit that panics is rolled back and converted into an error.
	panicking := &testKit{
		name: "panicker",
		install: func(app *App) error {
			_ = app.RegisterComponent(ComponentDef{Name: "panicker.x", Factory: func(parent *Element, options any) (*Element, error) {
				return NewText(parent, "x", NewStyle(), TextStyle{}), nil
			}})
			panic("install failed")
		},
	}
	if err := app.Use(panicking); err == nil {
		t.Fatal("panicking kit should return error")
	}
	if _, ok := app.ComponentDef("panicker.x"); ok {
		t.Fatal("panicker.x should be rolled back")
	}

	// Factory panics and nil results are converted to errors.
	if err := app.RegisterComponent(ComponentDef{Name: "alpha.panic", Factory: func(parent *Element, options any) (*Element, error) {
		panic("factory boom")
	}}); err != nil {
		t.Fatalf("register panic factory: %v", err)
	}
	if _, err := app.CreateComponent("alpha.panic", root, nil); err == nil {
		t.Fatal("panicking factory should return error")
	}
	if err := app.RegisterComponent(ComponentDef{Name: "alpha.nil", Factory: func(parent *Element, options any) (*Element, error) {
		return nil, nil
	}}); err != nil {
		t.Fatalf("register nil factory: %v", err)
	}
	if _, err := app.CreateComponent("alpha.nil", root, nil); err == nil {
		t.Fatal("nil factory result should return error")
	}
	// ComponentNames returns a copy.
	names := app.ComponentNames()
	names[0] = "mutated"
	if app.ComponentNames()[0] == "mutated" {
		t.Fatal("ComponentNames returned aliased slice")
	}
	// nil kit rejected.
	if err := app.Use(nil); err == nil {
		t.Fatal("nil kit should be rejected")
	}
	if err := app.Use(&testKit{name: ""}); err == nil {
		t.Fatal("empty kit name should be rejected")
	}
}
