// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestCanvasRecordingAndTree(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	canvas, err := NewCanvas(root, NewStyle().Width(220).Height(100).Background(RGB(250, 250, 250)))
	if err != nil {
		t.Fatalf("NewCanvas: %v", err)
	}
	if canvas.Handle() == 0 {
		t.Fatal("canvas handle is zero")
	}
	if _, err := NewCanvas(nil, Style{}); err == nil {
		t.Fatal("NewCanvas with nil parent should fail")
	}
	if err := canvas.Update(nil); err == nil {
		t.Fatal("Update with nil draw should fail")
	}
	updates := 0
	drawCalls := 0
	err = canvas.Update(func(d *CanvasDraw) {
		updates++
		d.Save()
		d.Translate(4, 4)
		d.Scale(1.1, 1.1)
		d.Rotate(0.25)
		d.SetOpacity(0.9)
		d.BeginPath()
		d.MoveTo(2, 2)
		d.LineTo(60, 8)
		d.QuadTo(70, 30, 40, 44)
		d.CubicTo(20, 50, 10, 30, 2, 2)
		d.ClosePath()
		d.Fill(RGB(80, 120, 200))
		d.Stroke(1.5, RGB(20, 20, 20))
		d.Rect(10, 10, 80, 28, 6, 6)
		d.Fill(RGB(230, 230, 230))
		d.Circle(140, 40, 18)
		d.Fill(RGB(200, 80, 80))
		d.Ellipse(180, 50, 20, 10)
		d.Fill(RGB(80, 180, 100))
		d.Save()
		d.BeginPath()
		d.Rect(100, 10, 40, 30, 0, 0)
		d.Clip()
		d.DrawText("canvas", 12, 24, NewTextStyle().Size(14).Color(RGB(0, 0, 0)))
		d.Restore()
		d.Restore()
		drawCalls++
	})
	if err != nil {
		t.Fatalf("Canvas.Update: %v", err)
	}
	if updates != 1 || drawCalls != 1 {
		t.Fatalf("draw callback count = %d/%d", updates, drawCalls)
	}
	// Re-recording resets old commands without error.
	if err := canvas.Update(func(d *CanvasDraw) {
		d.Rect(0, 0, 40, 40, 4, 4)
		d.Fill(RGB(10, 10, 10))
	}); err != nil {
		t.Fatalf("Canvas.Update second: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	rect, err := canvas.rectFromNode()
	if err != nil {
		t.Fatalf("canvas layout query: %v", err)
	}
	if rect.W <= 0 || rect.H <= 0 {
		t.Fatalf("canvas layout = %+v", rect)
	}
	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	var parsed map[string]any
	if err := json.Unmarshal([]byte(tree), &parsed); err != nil {
		t.Fatalf("tree JSON: %v", err)
	}
	if !jsonContainsString(parsed, "canvas") {
		t.Fatalf("tree missing canvas node kind: %s", tree)
	}
	if err := canvas.SetVisible(false); err != nil {
		t.Fatalf("SetVisible false: %v", err)
	}
	if err := canvas.SetVisible(true); err != nil {
		t.Fatalf("SetVisible true: %v", err)
	}
	bmp := filepath.Join(t.TempDir(), "canvas.bmp")
	if err := window.CaptureBMP(bmp); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	info, err := os.Stat(bmp)
	if err != nil || info.Size() < 1000 {
		t.Fatalf("bmp: info=%v err=%v", info, err)
	}
	if err := window.Close(); err != nil {
		t.Fatalf("Window.Close: %v", err)
	}
	if err := canvas.Update(func(d *CanvasDraw) {}); err == nil {
		t.Fatal("Update after window close should fail")
	}
	if err := canvas.SetVisible(true); err == nil {
		t.Fatal("SetVisible after window close should fail")
	}
}

func (c *Canvas) rectFromNode() (Rect, error) {
	if !c.valid() {
		return Rect{}, invalidHandleError("canvas layout")
	}
	el := &Element{app: c.app, scene: c.scene, ctx: c.ctx, handle: c.handle}
	return el.layout()
}

func jsonContainsString(v any, needle string) bool {
	switch value := v.(type) {
	case string:
		return value == needle
	case []any:
		for _, item := range value {
			if jsonContainsString(item, needle) {
				return true
			}
		}
	case map[string]any:
		for _, item := range value {
			if jsonContainsString(item, needle) {
				return true
			}
		}
	}
	return false
}
