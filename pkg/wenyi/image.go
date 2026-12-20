// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ImageFit mirrors wy_image_fit and selects how an Image node maps its source
// rectangle into its layout box.
type ImageFit int32

const (
	ImageFitStretch ImageFit = ImageFit(cabi.ImageFitStretch)
	ImageFitContain ImageFit = ImageFit(cabi.ImageFitContain)
	ImageFitCover   ImageFit = ImageFit(cabi.ImageFitCover)
)

// ImageFilter mirrors wy_image_filter and selects nearest-neighbor or bilinear
// sampling for CanvasDraw.DrawImage. Image nodes always sample linearly in the
// core (wy_image_node_create has no filter parameter).
type ImageFilter int32

const (
	ImageFilterNearest ImageFilter = ImageFilter(cabi.ImageFilterNearest)
	ImageFilterLinear  ImageFilter = ImageFilter(cabi.ImageFilterLinear)
)

// ImageOptions configures a raw Image scene node.
type ImageOptions struct {
	// Style positions and sizes the image node. The zero Style uses the core
	// default style; set Width and/or Height for a visible layout box.
	Style Style
	// Source selects a sub-rectangle of the texture. A zero width or height
	// uses the full texture; negative or non-finite values are rejected.
	Source Rect
	// Fit selects stretch (default), contain or cover.
	Fit ImageFit
}

// Image is a raw scene Image node (wy_image_node_create) referencing an App
// texture. The wrapper is a non-owning view like Canvas: closing the window or
// app invalidates it, and texture Release does not destroy mounted nodes.
type Image struct {
	app     *App
	scene   *sceneRef
	ctx     unsafe.Pointer
	handle  uint64
	texture *Texture
}

// NewImage creates an Image node under parent referencing texture. The texture
// must belong to the same App and be live; parent must be a valid element in a
// live scene. Options.Default zero values create a stretched full-texture image
// with the default style. All calls are owner-thread confined and return
// structured errors for invalid handles, foreign textures, invalid fit modes,
// invalid source rectangles and native validation failures.
func NewImage(parent *Element, texture *Texture, opts ImageOptions) (*Image, error) {
	const op = "NewImage"
	if parent == nil || !parent.Valid() {
		return nil, invalidHandleError(op)
	}
	if texture == nil || !texture.Valid() {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture is nil, released or belongs to a closed app"}
	}
	if texture.app != parent.app {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "texture belongs to a different app"}
	}
	if err := requireOwnerThread(parent.app, parent.ctx, op); err != nil {
		return nil, err
	}
	if opts.Fit != ImageFitStretch && opts.Fit != ImageFitContain && opts.Fit != ImageFitCover {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "image fit must be stretch, contain or cover"}
	}
	if !validImageSource(opts.Source) {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "image source rectangle must be finite and non-negative"}
	}
	src := opts.Source.toC()
	handle := parent.app.api.ImageNodeCreate(parent.ctx, parent.handle, texture.handle, src, uint8(opts.Fit))
	runtime.KeepAlive(&src)
	if handle == 0 {
		return nil, contextError(parent.ctx, "wy_image_node_create", cabi.ErrInvalidState)
	}
	img := &Image{
		app:     parent.app,
		scene:   parent.scene,
		ctx:     parent.ctx,
		handle:  handle,
		texture: texture,
	}
	if err := img.SetStyle(opts.Style); err != nil {
		// The core exposes no transactional image creation; remove the raw
		// node so a rejected style does not leave an orphan in the tree.
		parent.app.api.NodeDestroy(parent.ctx, handle)
		return nil, err
	}
	return img, nil
}

func validImageSource(src Rect) bool {
	if math.IsNaN(float64(src.X)) || math.IsInf(float64(src.X), 0) ||
		math.IsNaN(float64(src.Y)) || math.IsInf(float64(src.Y), 0) ||
		math.IsNaN(float64(src.W)) || math.IsInf(float64(src.W), 0) ||
		math.IsNaN(float64(src.H)) || math.IsInf(float64(src.H), 0) {
		return false
	}
	return src.W >= 0 && src.H >= 0
}

func finiteRect(r Rect) bool {
	if math.IsNaN(float64(r.X)) || math.IsInf(float64(r.X), 0) ||
		math.IsNaN(float64(r.Y)) || math.IsInf(float64(r.Y), 0) ||
		math.IsNaN(float64(r.W)) || math.IsInf(float64(r.W), 0) ||
		math.IsNaN(float64(r.H)) || math.IsInf(float64(r.H), 0) {
		return false
	}
	return true
}

func (i *Image) valid() bool {
	return i != nil && i.app != nil && i.scene != nil && i.handle != 0 &&
		i.scene.alive.Load() && i.app.alive()
}

// Valid reports whether the image node is still attached to a live scene.
func (i *Image) Valid() bool {
	return i.valid()
}

// Handle returns the raw scene node handle, or 0 for nil or destroyed nodes.
func (i *Image) Handle() uint64 {
	if i == nil {
		return 0
	}
	return i.handle
}

// SetStyle replaces the image node style (wy_node_set_style).
func (i *Image) SetStyle(style Style) error {
	const op = "Image.SetStyle"
	if !i.valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(i.app, i.ctx, op); err != nil {
		return err
	}
	raw := style.normalized().toC()
	status := i.app.api.NodeSetStyle(i.ctx, i.handle, &raw)
	runtime.KeepAlive(&raw)
	return opError(i.ctx, op, status)
}

// SetVisible shows or hides the image node.
func (i *Image) SetVisible(visible bool) error {
	const op = "Image.SetVisible"
	if !i.valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(i.app, i.ctx, op); err != nil {
		return err
	}
	status := i.app.api.NodeSetVisible(i.ctx, i.handle, boolToU8(visible))
	return opError(i.ctx, op, status)
}

// Destroy removes the image node and its subtree from the scene
// (wy_node_destroy). The wrapper becomes invalid; later calls return
// StatusInvalidHandle.
func (i *Image) Destroy() error {
	const op = "Image.Destroy"
	if !i.valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(i.app, i.ctx, op); err != nil {
		return err
	}
	i.app.api.NodeDestroy(i.ctx, i.handle)
	i.handle = 0
	return nil
}
