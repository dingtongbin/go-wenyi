// SPDX-License-Identifier: Apache-2.0

package wenyi

import "testing"

func TestElementSameSceneIdentity(t *testing.T) {
	app := newHeadlessTestApp(t)
	window1 := newHeadlessTestWindow(t, app)
	window2 := newHeadlessTestWindow(t, app)
	root1 := window1.Root()
	root2 := window2.Root()

	if root1.SameScene(root2) {
		t.Fatal("distinct headless window wrappers must not be same scene")
	}
	if root2.SameScene(root1) {
		t.Fatal("same-scene identity must be symmetric")
	}
	if root1.Handle() != root2.Handle() {
		t.Fatalf("headless window roots = %#x/%#x, expected shared-context handle collision",
			root1.Handle(), root2.Handle())
	}

	first := NewContainer(root1, NewStyle().Width(100).Height(40))
	if first.Err() != nil {
		t.Fatalf("first container: %v", first.Err())
	}
	sibling, err := NewTextE(root1, "sibling", NewStyle().Width(80).Height(20), TextStyle{})
	if err != nil {
		t.Fatalf("sibling: %v", err)
	}
	second := NewContainer(root2, NewStyle().Width(100).Height(40))
	if second.Err() != nil {
		t.Fatalf("second container: %v", second.Err())
	}
	if !first.SameScene(root1) || !root1.SameScene(first) || !first.SameScene(sibling) ||
		!sibling.SameScene(first) {
		t.Fatal("elements from the same scene must report SameScene true")
	}
	if first.SameScene(second) {
		t.Fatal("elements from different windows must not report SameScene true")
	}
	// Window.Wrap and Element.Wrap use the receiver's scene identity.
	wrapped, err := window1.Wrap(first.Handle())
	if err != nil {
		t.Fatalf("Window.Wrap: %v", err)
	}
	if !wrapped.SameScene(first) {
		t.Fatal("Window.Wrap element does not retain receiver scene identity")
	}
	wrappedFromRoot, err := root1.Wrap(first.Handle())
	if err != nil {
		t.Fatalf("Element.Wrap: %v", err)
	}
	if !wrappedFromRoot.SameScene(first) {
		t.Fatal("Element.Wrap element does not retain receiver scene identity")
	}

	var nilElement *Element
	if nilElement.SameScene(root1) || root1.SameScene(nilElement) || nilElement.SameScene(nilElement) {
		t.Fatal("nil element must not report SameScene true")
	}
	if (&Element{}).SameScene(root1) || root1.SameScene(&Element{}) {
		t.Fatal("uninitialized element must not report SameScene true")
	}

	otherApp := newHeadlessTestApp(t)
	otherWindow := newHeadlessTestWindow(t, otherApp)
	otherRoot := otherWindow.Root()
	if root1.SameScene(otherRoot) {
		t.Fatal("roots from different Apps must not report SameScene true")
	}

	if err := first.Destroy(); err != nil {
		t.Fatalf("first Destroy: %v", err)
	}
	if first.SameScene(root1) || root1.SameScene(first) {
		t.Fatal("destroyed element must not report SameScene true")
	}
	if err := window1.Close(); err != nil {
		t.Fatalf("window1 Close: %v", err)
	}
	if root1.SameScene(root1) || root1.SameScene(sibling) || sibling.SameScene(root1) {
		t.Fatal("closed-window elements must not report SameScene true")
	}
}
