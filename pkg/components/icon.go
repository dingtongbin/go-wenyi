// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

const defaultIconSize float32 = 20

// IconOptions configures a plain icon box. Texture selects a native texture
// image with Fit; otherwise Glyph is rendered as a native Text placeholder.
// Size is the square edge in logical pixels (0 selects the plain default 20).
// Decorative hides the icon and its contents from accessibility metadata;
// otherwise the root exposes role Image with Name/Description (Name falls back
// to Glyph when unset).
type IconOptions struct {
	Texture    *wenyi.Texture
	Glyph      string
	Fit        wenyi.ImageFit
	Size       float32
	Decorative bool
	BaseOptions
}

func validImageFit(fit wenyi.ImageFit) bool {
	return fit == wenyi.ImageFitStretch || fit == wenyi.ImageFitContain || fit == wenyi.ImageFitCover
}

// NewIcon creates a plain square icon host: a native Container styled with the
// resolved recipe and sized to the square edge, containing either a native
// Image node using Texture with Fit or a native Text glyph placeholder. The
// root carries accessibility role Image or is hidden when Decorative is true.
func NewIcon(parent *wenyi.Element, opts IconOptions) (*wenyi.Element, error) {
	const op = "components.NewIcon"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if opts.Texture == nil && opts.Glyph == "" {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "icon requires a live texture or glyph text")
	}
	if err := validateComponentString(op, "glyph", opts.Glyph); err != nil {
		return nil, err
	}
	if opts.Texture != nil {
		if !opts.Texture.Valid() {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "icon texture is released or belongs to a closed app")
		}
		if !validImageFit(opts.Fit) {
			return nil, errorf(op, wenyi.StatusInvalidArgument, "icon fit must be stretch, contain or cover")
		}
	}
	size := opts.Size
	if math.IsNaN(float64(size)) || math.IsInf(float64(size), 0) || size < 0 {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "icon size must be finite and non-negative")
	}
	if size == 0 {
		size = defaultIconSize
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}

	recipe := resolveBaseRecipe(opts.BaseOptions)
	recipe.Base = recipe.Base.
		Display(wenyi.DisplayRow).
		AlignItems(wenyi.AlignCenter).
		JustifyContent(wenyi.JustifyCenter).
		Width(size).
		Height(size)
	recipe.Text = recipe.Text.Align(wenyi.TextAlignCenter)

	base := opts.BaseOptions
	base.A11y = A11yOptions{}
	el, err := checkCreated(wenyi.NewContainer(parent, recipe.Base), op)
	if err != nil {
		return nil, err
	}
	if err := applyResolvedRecipe(el, recipe, base); err != nil {
		destroyAfterError(el)
		return nil, err
	}

	if opts.Texture != nil {
		imageStyle := wenyi.NewStyle().
			Position(wenyi.PositionAbsolute).
			Left(0).
			Top(0).
			WidthPercent(100).
			HeightPercent(100)
		if _, err := wenyi.NewImage(el, opts.Texture, wenyi.ImageOptions{
			Style: imageStyle,
			Fit:   opts.Fit,
		}); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	} else {
		glyphStyle := wenyi.NewStyle().
			Display(wenyi.DisplayRow).
			AlignItems(wenyi.AlignCenter).
			JustifyContent(wenyi.JustifyCenter).
			WidthPercent(100).
			HeightPercent(100)
		glyph, err := wenyi.NewTextE(el, opts.Glyph, glyphStyle, recipe.Text)
		if err != nil {
			destroyAfterError(el)
			return nil, err
		}
		if err := glyph.SetA11yFlags(wenyi.A11yFlagHidden); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}

	if opts.Decorative {
		if err := el.SetMany(map[wenyi.Property]wenyi.Value{
			wenyi.PropA11yRole: wenyi.IntValue(int64(wenyi.A11yRoleNone)),
		}); err != nil {
			destroyAfterError(el)
			return nil, err
		}
		if err := el.SetA11yFlags(wenyi.A11yFlagHidden); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	} else {
		role := opts.A11y.Role
		if role == 0 {
			role = wenyi.A11yRoleImage
		}
		name := opts.A11y.Name
		if name == "" && opts.Glyph != "" {
			name = opts.Glyph
		}
		if err := applyA11yOptions(el, A11yOptions{
			Role: role, Name: name, Description: opts.A11y.Description,
		}); err != nil {
			destroyAfterError(el)
			return nil, err
		}
	}
	return el, nil
}

// IconFromSystem decodes a native stock system icon through LoadSystemIcon,
// uploads it as an App-owned texture through App.NewTexture and creates an
// icon using NewIcon. The created texture remains owned by app until App.Close
// (or until explicitly released elsewhere after the icon is destroyed); it is
// released here if icon creation fails. Platforms without a system icon
// implementation return the native StatusUnsupported error.
func IconFromSystem(parent *wenyi.Element, app *wenyi.App, kind wenyi.SystemIconKind, opts IconOptions) (*wenyi.Element, error) {
	const op = "components.IconFromSystem"
	if err := requireParent(parent, op); err != nil {
		return nil, err
	}
	if app == nil {
		return nil, errorf(op, wenyi.StatusInvalidArgument, "app is nil")
	}
	if err := validateBaseOptions(op, opts.BaseOptions); err != nil {
		return nil, err
	}
	if err := validateComponentString(op, "glyph", opts.Glyph); err != nil {
		return nil, err
	}
	icon, err := wenyi.LoadSystemIcon(kind)
	if err != nil {
		return nil, err
	}
	texture, err := app.NewTexture(wenyi.TextureDesc{
		Width:  icon.Width,
		Height: icon.Height,
		Pixels: icon.Pixels,
	})
	if err != nil {
		return nil, err
	}
	opts.Texture = texture
	el, err := NewIcon(parent, opts)
	if err != nil {
		_ = texture.Release()
		return nil, err
	}
	return el, nil
}
