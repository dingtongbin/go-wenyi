// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Canvas is a raw scene Canvas node (wy_canvas_create) that records a retained
// display list through the public immediate-drawing C ABI. It is an escape
// hatch for custom painting, not a second UI runtime; native hit-testing and
// event routing stay with the parent interactive component.
type Canvas struct {
	app    *App
	scene  *sceneRef
	ctx    unsafe.Pointer
	handle uint64
}

// NewCanvas creates a Canvas node under parent.
func NewCanvas(parent *Element, style Style) (*Canvas, error) {
	if parent == nil || !parent.Valid() {
		return nil, invalidHandleError("NewCanvas")
	}
	desc := cabi.DefaultCanvasDesc()
	desc.Style = style.normalized().toC()
	desc.Antialias = 1
	handle := parent.app.api.CanvasCreate(parent.ctx, parent.handle, &desc)
	runtime.KeepAlive(&desc)
	if handle == 0 {
		return nil, contextError(parent.ctx, "wy_canvas_create", cabi.ErrInvalidState)
	}
	return &Canvas{
		app:    parent.app,
		scene:  parent.scene,
		ctx:    parent.ctx,
		handle: handle,
	}, nil
}

func (c *Canvas) valid() bool {
	return c != nil && c.app != nil && c.scene != nil && c.handle != 0 &&
		c.scene.alive.Load() && !c.app.closed.Load()
}

// Handle returns the raw scene node handle.
func (c *Canvas) Handle() uint64 {
	if c == nil {
		return 0
	}
	return c.handle
}

// SetVisible shows or hides the canvas node.
func (c *Canvas) SetVisible(v bool) error {
	if !c.valid() {
		return invalidHandleError("Canvas.SetVisible")
	}
	status := c.app.api.NodeSetVisible(c.ctx, c.handle, boolToU8(v))
	return opError(c.ctx, "Canvas.SetVisible", status)
}

// Update begins a Canvas recording (resetting previous commands), invokes draw
// and ends the recording.
func (c *Canvas) Update(draw func(*CanvasDraw)) (err error) {
	if !c.valid() {
		return invalidHandleError("Canvas.Update")
	}
	if draw == nil {
		return &Error{Op: "Canvas.Update", Status: StatusInvalidArgument, Message: "draw callback must not be nil"}
	}
	api := c.app.api
	canvas := api.CanvasBegin(c.ctx, c.handle)
	if canvas == nil {
		return contextError(c.ctx, "wy_canvas_begin", cabi.ErrInvalidState)
	}
	d := &CanvasDraw{api: api, ctx: c.ctx, canvas: canvas, app: c.app}
	defer func() {
		if recovered := recover(); recovered != nil {
			_ = api.CanvasEnd(canvas)
			err = fmt.Errorf("wenyi: canvas draw panicked: %v", recovered)
			return
		}
		endStatus := api.CanvasEnd(canvas)
		if d.err != nil {
			err = d.err
			return
		}
		if endStatus != cabi.OK {
			err = contextError(c.ctx, "wy_canvas_end", endStatus)
		}
	}()
	draw(d)
	return nil
}

// CanvasDraw records retained drawing commands into an active Canvas builder.
// All methods are valid only for the duration of Canvas.Update's draw callback.
type CanvasDraw struct {
	api    *cabi.API
	ctx    unsafe.Pointer
	canvas unsafe.Pointer
	app    *App
	err    error
}

func (d *CanvasDraw) record(status int32, op string) {
	if d.err == nil && status != cabi.OK {
		d.err = contextError(d.ctx, op, status)
	}
}

// Save pushes the Canvas state.
func (d *CanvasDraw) Save() {
	d.record(d.api.CanvasSave(d.canvas), "wy_canvas_save")
}

// Restore pops the Canvas state.
func (d *CanvasDraw) Restore() {
	d.record(d.api.CanvasRestore(d.canvas), "wy_canvas_restore")
}

// Translate concatenates a translation.
func (d *CanvasDraw) Translate(x, y float32) { d.api.CanvasTranslate(d.canvas, x, y) }

// Scale concatenates a scale.
func (d *CanvasDraw) Scale(sx, sy float32) { d.api.CanvasScale(d.canvas, sx, sy) }

// Rotate concatenates a rotation in radians.
func (d *CanvasDraw) Rotate(radians float32) { d.api.CanvasRotate(d.canvas, radians) }

// SetOpacity sets global opacity for subsequent commands (0..1).
func (d *CanvasDraw) SetOpacity(v float32) { d.api.CanvasSetOpacity(d.canvas, v) }

// BeginPath starts a new empty path.
func (d *CanvasDraw) BeginPath() { d.api.CanvasBeginPath(d.canvas) }

// MoveTo appends a move-to command.
func (d *CanvasDraw) MoveTo(x, y float32) { d.api.CanvasMoveTo(d.canvas, x, y) }

// LineTo appends a line-to command.
func (d *CanvasDraw) LineTo(x, y float32) { d.api.CanvasLineTo(d.canvas, x, y) }

// QuadTo appends a quadratic curve.
func (d *CanvasDraw) QuadTo(cx, cy, x, y float32) {
	d.api.CanvasQuadTo(d.canvas, cx, cy, x, y)
}

// CubicTo appends a cubic curve.
func (d *CanvasDraw) CubicTo(c1x, c1y, c2x, c2y, x, y float32) {
	d.api.CanvasCubicTo(d.canvas, c1x, c1y, c2x, c2y, x, y)
}

// ClosePath closes the current contour.
func (d *CanvasDraw) ClosePath() { d.api.CanvasClose(d.canvas) }

// Rect appends a rounded rectangle.
func (d *CanvasDraw) Rect(x, y, w, h, rx, ry float32) {
	d.api.CanvasRect(d.canvas, cabi.Rect{X: x, Y: y, W: w, H: h}, rx, ry)
}

// Circle appends a circle.
func (d *CanvasDraw) Circle(cx, cy, r float32) { d.api.CanvasCircle(d.canvas, cx, cy, r) }

// Ellipse appends an ellipse.
func (d *CanvasDraw) Ellipse(cx, cy, rx, ry float32) {
	d.api.CanvasEllipse(d.canvas, cx, cy, rx, ry)
}

// Fill fills the recorded path with a solid color.
func (d *CanvasDraw) Fill(c Color) {
	d.api.CanvasFill(d.canvas, c.toC(), cabi.FillNonZero)
}

// Stroke strokes the recorded path.
func (d *CanvasDraw) Stroke(width float32, c Color) {
	stroke := cabi.Stroke{
		StructSize: cabi.SizeofStroke,
		Width:      width,
		Color:      c.toC(),
		MiterLimit: 4,
	}
	d.api.CanvasStroke(d.canvas, &stroke)
	runtime.KeepAlive(&stroke)
}

// Clip intersects the current clip with the recorded path.
func (d *CanvasDraw) Clip() { d.api.CanvasClip(d.canvas, cabi.FillNonZero) }

// DrawImage draws texture into dst using src (zero src width or height selects
// the full texture), tint and filter (ImageFilterNearest or ImageFilterLinear).
// The texture must be live and belong to the same App that owns the canvas.
// Invalid textures, filters or non-finite rectangles record a structured
// *Error that Canvas.Update returns; drawing continues with a no-op.
func (d *CanvasDraw) DrawImage(texture *Texture, dst, src Rect, tint Color, filter ImageFilter) {
	const op = "CanvasDraw.DrawImage"
	if d.err != nil {
		return
	}
	if texture == nil || !texture.Valid() {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "texture is nil, released or belongs to a closed app"}
		return
	}
	if d.app != nil && texture.app != d.app {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "texture belongs to a different app"}
		return
	}
	if filter != ImageFilterNearest && filter != ImageFilterLinear {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image filter must be nearest or linear"}
		return
	}
	if !finiteRect(dst) || !finiteRect(src) {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image destination and source rectangles must be finite"}
		return
	}
	d.api.CanvasDrawImage(d.canvas, texture.handle, dst.toC(), src.toC(), tint.toC(), int32(filter))
}

// DrawText draws UTF-8 text at (x, y) using the provided text style.
func (d *CanvasDraw) DrawText(text string, x, y float32, ts TextStyle) {
	style := ts.normalized().toC()
	ptr, buf := cstr(text)
	pos := cabi.Point{X: x, Y: y}
	d.api.CanvasDrawText(d.canvas, ptr, uint32(len(text)), pos, &style)
	runtime.KeepAlive(buf)
	runtime.KeepAlive(&style)
	runtime.KeepAlive(&pos)
}
