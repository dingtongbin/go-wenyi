// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"fmt"
	"math"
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

// GradientType mirrors wy_gradient_type.
type GradientType int32

const (
	GradientLinear GradientType = GradientType(cabi.GradientLinear)
	GradientRadial GradientType = GradientType(cabi.GradientRadial)
	GradientConic  GradientType = GradientType(cabi.GradientConic)
)

// GradientSpread mirrors wy_gradient_spread.
type GradientSpread int32

const (
	GradientPad     GradientSpread = GradientSpread(cabi.GradientPad)
	GradientRepeat  GradientSpread = GradientSpread(cabi.GradientRepeat)
	GradientReflect GradientSpread = GradientSpread(cabi.GradientReflect)
)

// GradientStop is one color stop in a Canvas gradient.
type GradientStop struct {
	Offset float32
	Color  Color
}

// Gradient describes a linear, radial or conic Canvas fill. Start is the linear
// start, radial center or conic center; End is the linear end point and is
// unused for radial/conic gradients. Radius applies to radial gradients and
// Angle is the conic start angle in radians. Stops must contain 2..4096 entries
// with finite non-decreasing offsets in 0..1; the native core copies them.
type Gradient struct {
	Type   GradientType
	Spread GradientSpread
	Start  Point
	End    Point
	Radius float32
	Angle  float32
	Stops  []GradientStop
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

func finiteFloat32(v float32) bool {
	return !math.IsNaN(float64(v)) && !math.IsInf(float64(v), 0)
}

func finitePoint(p Point) bool {
	return finiteFloat32(p.X) && finiteFloat32(p.Y)
}

func finiteTransform(transform [6]float32) bool {
	for _, value := range transform {
		if !finiteFloat32(value) {
			return false
		}
	}
	return true
}

func validCanvasRect(r Rect) bool {
	return finiteRect(r) && r.W >= 0 && r.H >= 0
}

func gradientError(g Gradient) string {
	if g.Type != GradientLinear && g.Type != GradientRadial && g.Type != GradientConic {
		return "gradient type must be linear, radial or conic"
	}
	if g.Spread != GradientPad && g.Spread != GradientRepeat && g.Spread != GradientReflect {
		return "gradient spread must be pad, repeat or reflect"
	}
	if len(g.Stops) < 2 || len(g.Stops) > 4096 {
		return "gradient requires between 2 and 4096 stops"
	}
	if !finitePoint(g.Start) || !finitePoint(g.End) {
		return "gradient start and end points must be finite"
	}
	if !finiteFloat32(g.Radius) || !finiteFloat32(g.Angle) {
		return "gradient radius and angle must be finite"
	}
	if g.Type == GradientRadial && g.Radius <= 0 {
		return "radial gradient radius must be positive"
	}
	previous := float32(0)
	for i, stop := range g.Stops {
		if !finiteFloat32(stop.Offset) || stop.Offset < 0 || stop.Offset > 1 {
			return "gradient stop offsets must be finite and within 0..1"
		}
		if i > 0 && stop.Offset < previous {
			return "gradient stop offsets must be non-decreasing"
		}
		previous = stop.Offset
	}
	return ""
}

// Save pushes the Canvas state.
func (d *CanvasDraw) Save() {
	d.record(d.api.CanvasSave(d.canvas), "wy_canvas_save")
}

// Restore pops the Canvas state.
func (d *CanvasDraw) Restore() {
	d.record(d.api.CanvasRestore(d.canvas), "wy_canvas_restore")
}

// SetTransform replaces the current Canvas transform with a column-major
// affine matrix [a, b, c, d, e, f]. Non-finite values record a structured
// *Error that Canvas.Update returns; drawing continues with a no-op.
func (d *CanvasDraw) SetTransform(transform [6]float32) {
	const op = "CanvasDraw.SetTransform"
	if d.err != nil {
		return
	}
	if !finiteTransform(transform) {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "canvas transform values must be finite"}
		return
	}
	raw := transform
	d.api.CanvasSetTransform(d.canvas, &raw[0])
	runtime.KeepAlive(&raw)
}

// ConcatTransform concatenates a column-major affine matrix [a, b, c, d, e, f]
// with the current Canvas transform. Non-finite values record a structured
// *Error that Canvas.Update returns; drawing continues with a no-op.
func (d *CanvasDraw) ConcatTransform(transform [6]float32) {
	const op = "CanvasDraw.ConcatTransform"
	if d.err != nil {
		return
	}
	if !finiteTransform(transform) {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "canvas transform values must be finite"}
		return
	}
	raw := transform
	d.api.CanvasConcatTransform(d.canvas, &raw[0])
	runtime.KeepAlive(&raw)
}

// Translate concatenates a translation.
func (d *CanvasDraw) Translate(x, y float32) { d.api.CanvasTranslate(d.canvas, x, y) }

// Scale concatenates a scale.
func (d *CanvasDraw) Scale(sx, sy float32) { d.api.CanvasScale(d.canvas, sx, sy) }

// Rotate concatenates a rotation in radians.
func (d *CanvasDraw) Rotate(radians float32) { d.api.CanvasRotate(d.canvas, radians) }

// SetOpacity sets global opacity for subsequent commands (0..1).
func (d *CanvasDraw) SetOpacity(v float32) { d.api.CanvasSetOpacity(d.canvas, v) }

// SetBlend sets the blend mode for subsequent Canvas commands. Invalid modes
// record a structured *Error that Canvas.Update returns; drawing continues
// with a no-op.
func (d *CanvasDraw) SetBlend(mode BlendMode) {
	const op = "CanvasDraw.SetBlend"
	if d.err != nil {
		return
	}
	if mode < BlendSrcOver || mode > BlendOverlay {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "blend mode must be src-over, plus, multiply, screen or overlay"}
		return
	}
	d.api.CanvasSetBlend(d.canvas, int32(mode))
}

// SetBlur sets the layer blur radius for subsequent Canvas commands; 0
// disables it. Negative or non-finite radii record a structured *Error that
// Canvas.Update returns.
func (d *CanvasDraw) SetBlur(radius float32) {
	const op = "CanvasDraw.SetBlur"
	if d.err != nil {
		return
	}
	if !finiteFloat32(radius) || radius < 0 {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "blur radius must be finite and non-negative"}
		return
	}
	d.api.CanvasSetBlur(d.canvas, radius)
}

// SetShadow sets a drop shadow for subsequent Canvas commands; a zero-alpha
// color disables it. Negative or non-finite blur and non-finite offsets record
// a structured *Error that Canvas.Update returns.
func (d *CanvasDraw) SetShadow(offsetX, offsetY, blur float32, color Color) {
	const op = "CanvasDraw.SetShadow"
	if d.err != nil {
		return
	}
	if !finiteFloat32(offsetX) || !finiteFloat32(offsetY) || !finiteFloat32(blur) || blur < 0 {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "shadow offsets and blur must be finite with non-negative blur"}
		return
	}
	d.api.CanvasSetShadow(d.canvas, offsetX, offsetY, blur, color.toC())
}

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

// FillGradient fills the recorded path with a linear, radial or conic gradient
// using the given fill rule. Invalid gradients or rules record a structured
// *Error that Canvas.Update returns; drawing continues with a no-op. The core
// copies the stop slice before returning.
func (d *CanvasDraw) FillGradient(gradient Gradient, rule FillRule) {
	const op = "CanvasDraw.FillGradient"
	if d.err != nil {
		return
	}
	if rule != FillNonZero && rule != FillEvenOdd {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "fill rule must be non-zero or even-odd"}
		return
	}
	if message := gradientError(gradient); message != "" {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: message}
		return
	}
	stops := make([]cabi.GradientStop, len(gradient.Stops))
	for i, stop := range gradient.Stops {
		stops[i] = cabi.GradientStop{Offset: stop.Offset, Color: stop.Color.toC()}
	}
	raw := cabi.Gradient{
		StructSize: cabi.SizeofGradient,
		Type:       int32(gradient.Type),
		Spread:     int32(gradient.Spread),
		Start:      gradient.Start.toC(),
		End:        gradient.End.toC(),
		Radius:     gradient.Radius,
		Angle:      gradient.Angle,
		Stops:      &stops[0],
		StopCount:  uint32(len(stops)),
	}
	d.api.CanvasFillGradient(d.canvas, &raw, int32(rule))
	runtime.KeepAlive(&raw)
	runtime.KeepAlive(stops)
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

func (d *CanvasDraw) validateDrawImage(op string, texture *Texture, dst, src Rect, filter ImageFilter) bool {
	if d.err != nil {
		return false
	}
	if texture == nil || !texture.Valid() {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "texture is nil, released or belongs to a closed app"}
		return false
	}
	if d.app != nil && texture.app != d.app {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "texture belongs to a different app"}
		return false
	}
	if filter != ImageFilterNearest && filter != ImageFilterLinear {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image filter must be nearest or linear"}
		return false
	}
	if !validCanvasRect(dst) || !validCanvasRect(src) {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image destination and source rectangles must be finite and non-negative"}
		return false
	}
	return true
}

// DrawImage draws texture into dst using src (zero src width or height selects
// the full texture), tint and filter (ImageFilterNearest or ImageFilterLinear).
// The texture must be live and belong to the same App that owns the canvas.
// Invalid textures, filters or non-finite or negative rectangles record a
// structured *Error that Canvas.Update returns; drawing continues with a
// no-op.
func (d *CanvasDraw) DrawImage(texture *Texture, dst, src Rect, tint Color, filter ImageFilter) {
	const op = "CanvasDraw.DrawImage"
	if !d.validateDrawImage(op, texture, dst, src, filter) {
		return
	}
	d.api.CanvasDrawImage(d.canvas, texture.handle, dst.toC(), src.toC(), tint.toC(), int32(filter))
}

// DrawImageNine draws a nine-patch texture into dst using src (zero src width
// or height selects the full texture), source-relative corner insets in
// top, right, bottom, left order, tint and filter. The texture must be live and
// belong to the same App that owns the canvas. Invalid textures, filters,
// rectangles, insets or slices record a structured *Error that Canvas.Update
// returns; drawing continues with a no-op.
func (d *CanvasDraw) DrawImageNine(texture *Texture, dst, src Rect, insets [4]float32, tint Color, filter ImageFilter) {
	const op = "CanvasDraw.DrawImageNine"
	if !d.validateDrawImage(op, texture, dst, src, filter) {
		return
	}
	top, right, bottom, left := insets[0], insets[1], insets[2], insets[3]
	if !finiteFloat32(top) || !finiteFloat32(right) || !finiteFloat32(bottom) || !finiteFloat32(left) ||
		top < 0 || right < 0 || bottom < 0 || left < 0 {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image nine-patch insets must be finite and non-negative"}
		return
	}
	sourceWidth, sourceHeight := src.W, src.H
	if sourceWidth <= 0 || sourceHeight <= 0 {
		sourceWidth = float32(texture.width)
		sourceHeight = float32(texture.height)
	}
	if left+right >= sourceWidth || top+bottom >= sourceHeight ||
		left+right >= dst.W || top+bottom >= dst.H {
		d.err = &Error{Op: op, Status: StatusInvalidArgument, Message: "image nine-patch insets must leave positive source and destination slices"}
		return
	}
	rawInsets := cabi.Insets{Top: top, Right: right, Bottom: bottom, Left: left}
	d.api.CanvasDrawImageNine(d.canvas, texture.handle, dst.toC(), src.toC(), rawInsets, tint.toC(), int32(filter))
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
