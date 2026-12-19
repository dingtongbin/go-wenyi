// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"sort"
	"strings"
	"unicode"
)

// Kit is an installable component kit. A kit registers namespaced component
// definitions through the public App registry; there is no package-global
// registry or theme.
type Kit interface {
	Name() string
	Install(app *App) error
}

// ComponentDef describes one registered component factory.
type ComponentDef struct {
	Name    string // qualified: "<namespace>.<component>"
	Summary string
	Factory func(parent *Element, options any) (*Element, error)
}

type installFrame struct {
	kitName string
	added   []string
}

func validQualifiedName(name string) bool {
	if name == "" || strings.TrimSpace(name) != name {
		return false
	}
	for _, r := range name {
		if unicode.IsSpace(r) {
			return false
		}
	}
	parts := strings.Split(name, ".")
	if len(parts) < 2 {
		return false
	}
	for _, part := range parts {
		if part == "" {
			return false
		}
	}
	return true
}

// Use installs a kit into this App. Kit names are unique per App. If Install
// returns an error (or panics), every component registered during this install
// is rolled back and the kit is not marked installed.
func (a *App) Use(kit Kit) (err error) {
	if !a.alive() {
		return invalidHandleError("App.Use")
	}
	if kit == nil {
		return &Error{Op: "App.Use", Status: StatusInvalidArgument, Message: "kit must not be nil"}
	}
	name := kit.Name()
	if name == "" || strings.TrimSpace(name) != name {
		return &Error{Op: "App.Use", Status: StatusInvalidArgument, Message: "kit name must be non-empty without surrounding whitespace"}
	}
	for _, r := range name {
		if unicode.IsSpace(r) {
			return &Error{Op: "App.Use", Status: StatusInvalidArgument, Message: "kit name must not contain whitespace"}
		}
	}

	a.registryMu.Lock()
	if a.kits[name] {
		a.registryMu.Unlock()
		return &Error{Op: "App.Use", Status: StatusAlreadyExists, Message: fmt.Sprintf("kit %q is already installed", name)}
	}
	for _, frame := range a.installStack {
		if frame.kitName == name {
			a.registryMu.Unlock()
			return &Error{Op: "App.Use", Status: StatusAlreadyExists, Message: fmt.Sprintf("kit %q is already being installed", name)}
		}
	}
	frame := &installFrame{kitName: name}
	a.installStack = append(a.installStack, frame)
	a.registryMu.Unlock()

	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("wenyi: kit %q install panicked: %v", name, recovered)
		}
		a.registryMu.Lock()
		// Pop this frame (it is the most recent frame for this synchronous call).
		for i := len(a.installStack) - 1; i >= 0; i-- {
			if a.installStack[i] == frame {
				a.installStack = append(a.installStack[:i], a.installStack[i+1:]...)
				break
			}
		}
		if err != nil {
			for _, componentName := range frame.added {
				delete(a.components, componentName)
			}
		} else {
			a.kits[name] = true
		}
		a.registryMu.Unlock()
	}()

	err = kit.Install(a)
	return err
}

// RegisterComponent adds one qualified component definition to this App.
func (a *App) RegisterComponent(def ComponentDef) error {
	if !a.alive() {
		return invalidHandleError("App.RegisterComponent")
	}
	if !validQualifiedName(def.Name) {
		return &Error{
			Op:      "App.RegisterComponent",
			Status:  StatusInvalidArgument,
			Message: fmt.Sprintf("component name %q must be qualified as <namespace>.<component>", def.Name),
		}
	}
	if def.Factory == nil {
		return &Error{
			Op:      "App.RegisterComponent",
			Status:  StatusInvalidArgument,
			Message: fmt.Sprintf("component %q has a nil factory", def.Name),
		}
	}
	a.registryMu.Lock()
	defer a.registryMu.Unlock()
	if _, exists := a.components[def.Name]; exists {
		return &Error{
			Op:      "App.RegisterComponent",
			Status:  StatusAlreadyExists,
			Message: fmt.Sprintf("component %q is already registered", def.Name),
		}
	}
	a.components[def.Name] = def
	if n := len(a.installStack); n > 0 {
		a.installStack[n-1].added = append(a.installStack[n-1].added, def.Name)
	}
	return nil
}

// ComponentDef looks up one registered component definition.
func (a *App) ComponentDef(name string) (ComponentDef, bool) {
	if a == nil {
		return ComponentDef{}, false
	}
	a.registryMu.Lock()
	defer a.registryMu.Unlock()
	def, ok := a.components[name]
	return def, ok
}

// ComponentNames returns the sorted list of registered component names.
func (a *App) ComponentNames() []string {
	if a == nil {
		return nil
	}
	a.registryMu.Lock()
	names := make([]string, 0, len(a.components))
	for name := range a.components {
		names = append(names, name)
	}
	a.registryMu.Unlock()
	sort.Strings(names)
	return names
}

// CreateComponent builds a registered component through its factory.
func (a *App) CreateComponent(name string, parent *Element, options any) (element *Element, err error) {
	if !a.alive() {
		return nil, invalidHandleError("App.CreateComponent")
	}
	def, ok := a.ComponentDef(name)
	if !ok {
		return nil, &Error{
			Op:      "App.CreateComponent",
			Status:  StatusNotFound,
			Message: fmt.Sprintf("unknown component %q", name),
		}
	}
	if parent == nil || !parent.Valid() {
		return nil, invalidHandleError("App.CreateComponent")
	}
	if parent.app != a {
		return nil, &Error{
			Op:      "App.CreateComponent",
			Status:  StatusInvalidArgument,
			Message: "parent element belongs to a different App",
		}
	}
	defer func() {
		if recovered := recover(); recovered != nil {
			element = nil
			err = fmt.Errorf("wenyi: component %q factory panicked: %v", name, recovered)
		}
	}()
	element, err = def.Factory(parent, options)
	if err != nil {
		return nil, fmt.Errorf("wenyi: component %q: %w", name, err)
	}
	if element == nil {
		return nil, &Error{
			Op:      "App.CreateComponent",
			Status:  StatusInvalidState,
			Message: fmt.Sprintf("component %q factory returned a nil element", name),
		}
	}
	if !element.Valid() {
		if element.Err() != nil {
			return nil, fmt.Errorf("wenyi: component %q: %w", name, element.Err())
		}
		return nil, &Error{
			Op:      "App.CreateComponent",
			Status:  StatusInvalidState,
			Message: fmt.Sprintf("component %q factory returned an invalid element", name),
		}
	}
	return element, nil
}

// InstalledKits returns the sorted names of kits installed on this App.
func (a *App) InstalledKits() []string {
	if a == nil {
		return nil
	}
	a.registryMu.Lock()
	names := make([]string, 0, len(a.kits))
	for name := range a.kits {
		names = append(names, name)
	}
	a.registryMu.Unlock()
	sort.Strings(names)
	return names
}
