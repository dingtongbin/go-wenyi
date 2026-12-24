// SPDX-License-Identifier: Apache-2.0

package components

import (
	"math"
	"runtime"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestIconGlyphTextureDecorativeAndSystem(t *testing.T) {
	app, window, root := newTestWindow(t)

	glyphStyle := wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(10).Top(10)
	glyph, err := NewIcon(root, IconOptions{
		Glyph: "A",
		Size:  32,
		BaseOptions: BaseOptions{
			DebugName: "glyph-icon",
			Style:     &glyphStyle,
			A11y: A11yOptions{
				Name:        "Letter A",
				Description: "Glyph icon",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewIcon glyph: %v", err)
	}
	requireAlive(t, glyph, testTypeContainer, root, "NewIcon glyph")
	if glyph.DebugName() != "glyph-icon" {
		t.Fatalf("glyph DebugName = %q", glyph.DebugName())
	}
	glyphChildren, err := glyph.Children()
	if err != nil || len(glyphChildren) != 1 || glyphChildren[0].TypeID() != testTypeText {
		t.Fatalf("glyph children = %+v err=%v", glyphChildren, err)
	}
	glyphChildA11y, err := glyphChildren[0].A11y()
	if err != nil || !glyphChildA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("glyph child a11y = %+v err=%v, want hidden", glyphChildA11y, err)
	}
	glyphA11y, err := glyph.A11y()
	if err != nil {
		t.Fatalf("glyph A11y: %v", err)
	}
	if glyphA11y.Role != wenyi.A11yRoleImage || glyphA11y.Name != "Letter A" ||
		glyphA11y.Description != "Glyph icon" || glyphA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("glyph root a11y = %+v", glyphA11y)
	}

	decorativeGlyph, err := NewIcon(root, IconOptions{
		Glyph:      "+",
		Size:       24,
		Decorative: true,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(60).Top(10)),
			A11y: A11yOptions{
				Role:        wenyi.A11yRoleButton,
				Name:        "ignored",
				Description: "ignored",
			},
		},
	})
	if err != nil {
		t.Fatalf("NewIcon decorative: %v", err)
	}
	requireAlive(t, decorativeGlyph, testTypeContainer, root, "NewIcon decorative")
	decorativeA11y, err := decorativeGlyph.A11y()
	if err != nil {
		t.Fatalf("decorative A11y: %v", err)
	}
	if decorativeA11y.Role != wenyi.A11yRoleNone || decorativeA11y.Name != "" ||
		decorativeA11y.Description != "" || !decorativeA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("decorative glyph a11y = %+v", decorativeA11y)
	}

	// Red/blue 2:1 texture verifies contain fit and real rendering.
	texture := testTexture(t, app, 2, 1, []byte{
		255, 0, 0, 255,
		0, 0, 255, 255,
	})
	textureStyle := wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(10).Top(120)
	textureIcon, err := NewIcon(root, IconOptions{
		Texture: texture,
		Fit:     wenyi.ImageFitContain,
		Size:    40,
		BaseOptions: BaseOptions{
			DebugName: "texture-icon",
			Style:     &textureStyle,
			A11y:      A11yOptions{Name: "Texture icon", Description: "Two color image"},
		},
	})
	if err != nil {
		t.Fatalf("NewIcon texture: %v", err)
	}
	requireAlive(t, textureIcon, testTypeContainer, root, "NewIcon texture")
	textureChildren, err := textureIcon.Children()
	if err != nil || len(textureChildren) != 1 {
		t.Fatalf("texture icon children = %+v err=%v", textureChildren, err)
	}
	textureA11y, err := textureIcon.A11y()
	if err != nil {
		t.Fatalf("texture icon A11y: %v", err)
	}
	if textureA11y.Role != wenyi.A11yRoleImage || textureA11y.Name != "Texture icon" ||
		textureA11y.Description != "Two color image" || textureA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("texture icon a11y = %+v", textureA11y)
	}

	decorativeTexture, err := NewIcon(root, IconOptions{
		Texture:    texture,
		Fit:        wenyi.ImageFitStretch,
		Size:       20,
		Decorative: true,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(70).Top(120)),
		},
	})
	if err != nil {
		t.Fatalf("NewIcon decorative texture: %v", err)
	}
	decorativeTextureA11y, err := decorativeTexture.A11y()
	if err != nil || decorativeTextureA11y.Role != wenyi.A11yRoleNone ||
		!decorativeTextureA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("decorative texture a11y = %+v err=%v", decorativeTextureA11y, err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit icons: %v", err)
	}
	glyphRect, err := glyph.Layout()
	if err != nil || glyphRect != (wenyi.Rect{X: 10, Y: 10, W: 32, H: 32}) {
		t.Fatalf("glyph layout = %+v err=%v", glyphRect, err)
	}
	textureRect, err := textureIcon.Layout()
	if err != nil || textureRect != (wenyi.Rect{X: 10, Y: 120, W: 40, H: 40}) {
		t.Fatalf("texture icon layout = %+v err=%v", textureRect, err)
	}
	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	if !strings.Contains(tree, `"image"`) {
		t.Fatalf("tree dump is missing image node: %s", tree)
	}
	// Contain letterboxes the 2:1 texture in the 40x40 icon: 40x20 at y=130,
	// red in the left half and blue in the right half.
	requireColorNear(t, capturePixel(t, window, 15, 140), wenyi.RGB(255, 0, 0), 2, "contain red")
	requireColorNear(t, capturePixel(t, window, 45, 140), wenyi.RGB(0, 0, 255), 2, "contain blue")

	otherApp, err := wenyi.NewApp(wenyi.AppOptions{
		Width: 100, Height: 100, Headless: true, Renderer: wenyi.RendererSoftware,
	})
	if err != nil {
		t.Fatalf("other NewApp: %v", err)
	}
	t.Cleanup(otherApp.Close)
	foreignTexture := testTexture(t, otherApp, 1, 1, []byte{1, 2, 3, 255})
	before := rootChildCount(t, root)
	requireStatus(t, func() error {
		_, err := NewIcon(root, IconOptions{Texture: foreignTexture, Fit: wenyi.ImageFitContain, Size: 20})
		return err
	}(), wenyi.StatusInvalidArgument)
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("foreign texture icon leaked nodes: %d -> %d", before, after)
	}
	released := testTexture(t, app, 1, 1, []byte{4, 5, 6, 255})
	if err := released.Release(); err != nil {
		t.Fatalf("Release texture: %v", err)
	}
	requireStatus(t, func() error {
		_, err := NewIcon(root, IconOptions{Texture: released, Size: 20})
		return err
	}(), wenyi.StatusInvalidArgument)
	requireStatus(t, func() error {
		_, err := NewIcon(root, IconOptions{Texture: texture, Fit: wenyi.ImageFit(99), Size: 20})
		return err
	}(), wenyi.StatusInvalidArgument)

	// Optional system icon helper uses public LoadSystemIcon + App.NewTexture.
	requireStatus(t, func() error {
		_, err := IconFromSystem(nil, app, wenyi.SystemIconFolder, IconOptions{Size: 20})
		return err
	}(), wenyi.StatusInvalidHandle)
	requireStatus(t, func() error {
		_, err := IconFromSystem(root, nil, wenyi.SystemIconFolder, IconOptions{Size: 20})
		return err
	}(), wenyi.StatusInvalidArgument)
	requireStatus(t, func() error {
		_, err := IconFromSystem(root, app, wenyi.SystemIconKind(99), IconOptions{Size: 20})
		return err
	}(), wenyi.StatusInvalidArgument)
	systemIcon, err := IconFromSystem(root, app, wenyi.SystemIconFolder, IconOptions{
		Size: 24,
		BaseOptions: BaseOptions{
			Style: stylePtr(wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(10).Top(180)),
		},
	})
	if runtime.GOOS == "windows" {
		if err != nil {
			t.Fatalf("IconFromSystem Windows: %v", err)
		}
		requireAlive(t, systemIcon, testTypeContainer, root, "IconFromSystem")
		systemChildren, err := systemIcon.Children()
		if err != nil || len(systemChildren) != 1 {
			t.Fatalf("system icon children = %+v err=%v", systemChildren, err)
		}
	} else {
		requireStatus(t, err, wenyi.StatusUnsupported)
	}
}

func TestButtonVariantsSizesAndInteraction(t *testing.T) {
	app, window, root := newTestWindow(t)
	p := PlainPalette()

	// Recipe validation and defaults.
	defaultRecipe := PlainButtonRecipe(ButtonDefault, ButtonSizeDefault, p)
	if defaultRecipe.Radius != 4 || defaultRecipe.DisabledOpacity != 0.5 {
		t.Fatalf("default plain button recipe metrics = radius %v opacity %v",
			defaultRecipe.Radius, defaultRecipe.DisabledOpacity)
	}
	if defaultRecipe.Base == (wenyi.Style{}) || defaultRecipe.Text == (wenyi.TextStyle{}) {
		t.Fatal("PlainButtonRecipe returned zero base/text styles")
	}
	for name, state := range map[string]wenyi.Style{
		"hover": defaultRecipe.States.Hover, "pressed": defaultRecipe.States.Pressed,
		"focus": defaultRecipe.States.Focus, "selected": defaultRecipe.States.Selected,
		"disabled": defaultRecipe.States.Disabled, "error": defaultRecipe.States.Error,
	} {
		if state == (wenyi.Style{}) {
			t.Fatalf("PlainButtonRecipe %s state style is zero", name)
		}
	}
	fallbackRecipe := PlainButtonRecipe(ButtonVariant(99), ButtonSize(99), p)
	if fallbackRecipe.Base != defaultRecipe.Base || fallbackRecipe.Text != defaultRecipe.Text {
		t.Fatal("PlainButtonRecipe invalid enum did not fall back to defaults")
	}

	variants := []struct {
		name   string
		value  ButtonVariant
		bg     wenyi.Color
		border wenyi.Color
		bw     float32
	}{
		{"default", ButtonDefault, p.Primary, p.Primary, 1},
		{"outline", ButtonOutline, p.Background, p.Border, 1},
		{"ghost", ButtonGhost, wenyi.RGBA(0, 0, 0, 0), wenyi.RGBA(0, 0, 0, 0), 1},
		{"danger", ButtonDanger, p.Danger, p.Danger, 1},
	}
	for _, tc := range variants {
		btn, err := NewButton(root, ButtonOptions{
			Label:   "Label-" + tc.name,
			Variant: tc.value,
			Size:    ButtonSizeDefault,
			BaseOptions: BaseOptions{
				Palette:   &p,
				DebugName: "button-" + tc.name,
			},
		})
		if err != nil {
			t.Fatalf("NewButton %s: %v", tc.name, err)
		}
		requireAlive(t, btn, testTypeButton, root, "NewButton "+tc.name)
		if btn.Label() != "Label-"+tc.name || btn.DebugName() != "button-"+tc.name {
			t.Fatalf("%s label/debug = %q/%q", tc.name, btn.Label(), btn.DebugName())
		}
		a11y, err := btn.A11y()
		if err != nil || a11y.Role != wenyi.A11yRoleButton || a11y.Name != "Label-"+tc.name {
			t.Fatalf("%s a11y = %+v err=%v", tc.name, a11y, err)
		}
		for _, state := range []wenyi.State{
			wenyi.StateHover, wenyi.StatePressed, wenyi.StateFocus,
			wenyi.StateSelected, wenyi.StateDisabled, wenyi.StateError,
		} {
			requireStateStyleInstalled(t, btn, state, true)
		}
		if err := window.Commit(true); err != nil {
			t.Fatalf("Commit button %s: %v", tc.name, err)
		}
		computed, err := btn.ComputedStyle()
		if err != nil {
			t.Fatalf("%s ComputedStyle: %v", tc.name, err)
		}
		requireColorNear(t, computed.Background, tc.bg, 0, tc.name+" background")
		if computed.BorderColor != tc.border || computed.BorderWidth != [4]float32{tc.bw, tc.bw, tc.bw, tc.bw} {
			t.Fatalf("%s border = color %v widths %v", tc.name, computed.BorderColor, computed.BorderWidth)
		}
		if computed.BorderRadius != [4]float32{4, 4, 4, 4} {
			t.Fatalf("%s radius = %v", tc.name, computed.BorderRadius)
		}
		if computed.Height.Kind != wenyi.LengthPx || computed.Height.Value != 36 {
			t.Fatalf("%s height = %+v", tc.name, computed.Height)
		}
	}

	sizes := []struct {
		name    string
		size    ButtonSize
		height  float32
		padding [4]float32
		font    float32
		icon    bool
	}{
		{"default", ButtonSizeDefault, 36, [4]float32{7, 14, 7, 14}, 14, false},
		{"small", ButtonSizeSmall, 28, [4]float32{4, 10, 4, 10}, 13, false},
		{"large", ButtonSizeLarge, 44, [4]float32{10, 18, 10, 18}, 15, false},
		{"icon", ButtonSizeIcon, 36, [4]float32{0, 0, 0, 0}, 16, true},
	}
	for _, tc := range sizes {
		btn, err := NewButton(root, ButtonOptions{
			Label: "Size",
			Size:  tc.size,
			BaseOptions: BaseOptions{
				Palette: &p,
			},
		})
		if err != nil {
			t.Fatalf("NewButton size %s: %v", tc.name, err)
		}
		if err := window.Commit(true); err != nil {
			t.Fatalf("Commit size %s: %v", tc.name, err)
		}
		computed, err := btn.ComputedStyle()
		if err != nil {
			t.Fatalf("size %s ComputedStyle: %v", tc.name, err)
		}
		if computed.Height.Kind != wenyi.LengthPx || computed.Height.Value != tc.height {
			t.Fatalf("size %s height = %+v, want %v", tc.name, computed.Height, tc.height)
		}
		if computed.Padding != tc.padding {
			t.Fatalf("size %s padding = %v, want %v", tc.name, computed.Padding, tc.padding)
		}
		if tc.icon {
			if computed.Width.Kind != wenyi.LengthPx || computed.Width.Value != 36 {
				t.Fatalf("icon size width = %+v, want 36", computed.Width)
			}
		} else if computed.Width.Kind != wenyi.LengthAuto {
			t.Fatalf("size %s width kind = %v, want auto", tc.name, computed.Width.Kind)
		}
		if btn.TextStyle() != PlainButtonRecipe(ButtonDefault, tc.size, p).Text {
			t.Fatalf("size %s text style does not match plain recipe", tc.name)
		}
	}

	// Custom ButtonRecipe: Radius/DisabledOpacity knobs and explicit overrides.
	customBase := wenyi.NewStyle().Width(150).Height(40).Background(wenyi.RGB(12, 34, 56))
	customText := wenyi.NewTextStyle().Size(16).Color(wenyi.RGB(240, 230, 220))
	customHover := wenyi.NewStyle().Width(150).Height(40).Background(wenyi.RGB(20, 40, 60))
	customRecipe := ButtonRecipe{
		Recipe: Recipe{
			Base:   customBase,
			Text:   customText,
			States: StateStyles{Hover: customHover},
		},
		Radius:          9,
		DisabledOpacity: 0.4,
	}
	customBtn, err := NewButton(root, ButtonOptions{
		Label:    "Custom",
		Recipe:   &customRecipe,
		Disabled: true,
		BaseOptions: BaseOptions{
			DebugName: "custom-button",
			Palette:   &p,
		},
	})
	if err != nil {
		t.Fatalf("custom ButtonRecipe: %v", err)
	}
	if customBtn.Style() != customBase.Radius(9) || customBtn.TextStyle() != customText {
		t.Fatal("custom ButtonRecipe did not apply Radius/Text metrics")
	}
	if customBtn.Enabled() {
		t.Fatal("custom disabled button is enabled")
	}
	hoverStyle, err := customBtn.StateStyle(wenyi.StateHover)
	if err != nil || hoverStyle != customHover.Radius(9) {
		t.Fatalf("custom hover style = %v err=%v", hoverStyle, err)
	}
	disabledStyle, err := customBtn.StateStyle(wenyi.StateDisabled)
	if err != nil || disabledStyle != customBase.Radius(9).Opacity(0.4) {
		t.Fatalf("custom disabled style = %v err=%v", disabledStyle, err)
	}
	requireStateStyleInstalled(t, customBtn, wenyi.StatePressed, false)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit custom button: %v", err)
	}
	computed, err := customBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("custom button ComputedStyle: %v", err)
	}
	requireNear(t, computed.Opacity, 0.4, "custom disabled opacity")
	if computed.BorderRadius != [4]float32{9, 9, 9, 9} {
		t.Fatalf("custom button radius = %v", computed.BorderRadius)
	}

	// ButtonOptions.Recipe takes precedence over BaseOptions.Recipe, while a
	// generic BaseOptions.Recipe alone is applied verbatim.
	genericBase := wenyi.NewStyle().Width(130).Height(34).Background(wenyi.RGB(7, 8, 9))
	genericRecipe := Recipe{Base: genericBase}
	genericBtn, err := NewButton(root, ButtonOptions{
		Label: "Generic recipe",
		BaseOptions: BaseOptions{
			Recipe:  &genericRecipe,
			Palette: &p,
		},
	})
	if err != nil {
		t.Fatalf("generic BaseOptions.Recipe button: %v", err)
	}
	if genericBtn.Style() != genericBase {
		t.Fatal("BaseOptions.Recipe was not applied to Button")
	}
	precedenceRecipe := PlainButtonRecipe(ButtonDanger, ButtonSizeSmall, p)
	precedenceBtn, err := NewButton(root, ButtonOptions{
		Label:  "Precedence",
		Recipe: &precedenceRecipe,
		BaseOptions: BaseOptions{
			Recipe: &genericRecipe,
		},
	})
	if err != nil {
		t.Fatalf("precedence button: %v", err)
	}
	if precedenceBtn.Style() != precedenceRecipe.Base {
		t.Fatal("ButtonOptions.Recipe did not take precedence over BaseOptions.Recipe")
	}

	// Explicit BaseOptions.Style/TextStyle override button recipes.
	overrideStyle := wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(20).Top(20).Width(124).Height(36).
		Background(wenyi.RGB(80, 90, 100))
	overrideText := wenyi.NewTextStyle().Size(19).Color(wenyi.RGB(250, 250, 250))
	clickBtn, err := NewButton(root, ButtonOptions{
		Label: "Click",
		BaseOptions: BaseOptions{
			Palette:   &p,
			Style:     &overrideStyle,
			TextStyle: &overrideText,
			DebugName: "click-button",
		},
	})
	if err != nil {
		t.Fatalf("click button: %v", err)
	}
	if clickBtn.Style() != overrideStyle || clickBtn.TextStyle() != overrideText {
		t.Fatal("button explicit Style/TextStyle overrides were not applied")
	}
	var activated []wenyi.Event
	sub, err := clickBtn.OnActivate(func(ev wenyi.Event) { activated = append(activated, ev) })
	if err != nil {
		t.Fatalf("OnActivate: %v", err)
	}
	defer sub.Close()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit click button: %v", err)
	}
	rect, err := clickBtn.Layout()
	if err != nil || rect.W != 124 || rect.H != 36 {
		t.Fatalf("click button layout = %+v err=%v", rect, err)
	}
	centerX := rect.X + rect.W/2
	centerY := rect.Y + rect.H/2
	if err := window.InjectPointer(wenyi.PointerMove, centerX, centerY, 0); err != nil {
		t.Fatalf("InjectPointer move: %v", err)
	}
	hoverComputed, err := clickBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("hover ComputedStyle: %v", err)
	}
	requireColorNear(t, hoverComputed.Background, darkenColor(p.Primary, 0.12), 1, "button hover background")
	if err := window.InjectPointer(wenyi.PointerDown, centerX, centerY, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	pressedComputed, err := clickBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("pressed ComputedStyle: %v", err)
	}
	requireColorNear(t, pressedComputed.Background, darkenColor(p.Primary, 0.24), 1, "button pressed background")
	if err := window.InjectPointer(wenyi.PointerUp, centerX, centerY, wenyi.PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
	if len(activated) != 1 {
		t.Fatalf("activated events = %d, want 1", len(activated))
	}

	// Disabled state applies the native disabled style and blocks activation.
	disabledBtn, err := NewButton(root, ButtonOptions{
		Label:    "Disabled",
		Disabled: true,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style: stylePtr(wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(20).Top(120).Width(120).Height(36).
				Background(p.Primary)),
		},
	})
	if err != nil {
		t.Fatalf("disabled button: %v", err)
	}
	var disabledActivations int
	disabledSub, err := disabledBtn.OnActivate(func(wenyi.Event) { disabledActivations++ })
	if err != nil {
		t.Fatalf("disabled OnActivate: %v", err)
	}
	defer disabledSub.Close()
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit disabled button: %v", err)
	}
	if disabledBtn.Enabled() {
		t.Fatal("disabled button is enabled")
	}
	disabledComputed, err := disabledBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("disabled ComputedStyle: %v", err)
	}
	requireNear(t, disabledComputed.Opacity, 0.5, "disabled button opacity")
	disabledRect, err := disabledBtn.Layout()
	if err != nil {
		t.Fatalf("disabled button Layout: %v", err)
	}
	for _, event := range []struct {
		typ    int32
		button uint32
	}{
		{wenyi.PointerMove, 0},
		{wenyi.PointerDown, wenyi.PointerButtonLeft},
		{wenyi.PointerUp, wenyi.PointerButtonLeft},
	} {
		if err := window.InjectPointer(event.typ, disabledRect.X+disabledRect.W/2, disabledRect.Y+disabledRect.H/2, event.button); err != nil {
			t.Fatalf("InjectPointer disabled button: %v", err)
		}
	}
	if disabledActivations != 0 {
		t.Fatalf("disabled button delivered %d activations", disabledActivations)
	}
	if err := disabledBtn.SetEnabled(true); err != nil {
		t.Fatalf("SetEnabled(true): %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit enabled button: %v", err)
	}
	enabledComputed, err := disabledBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("enabled ComputedStyle: %v", err)
	}
	requireNear(t, enabledComputed.Opacity, 1, "enabled button opacity")
	if err := disabledBtn.Focus(); err != nil {
		t.Fatalf("Focus button: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit focused button: %v", err)
	}
	focusComputed, err := disabledBtn.ComputedStyle()
	if err != nil {
		t.Fatalf("focus ComputedStyle: %v", err)
	}
	if focusComputed.BorderWidth[0] != 2 || focusComputed.BorderColor != p.FocusRing {
		t.Fatalf("focused button border = %v / %v", focusComputed.BorderWidth, focusComputed.BorderColor)
	}

	// IconButton glyph, sizes, state styles and texture binding.
	iconSizes := []struct {
		size   ButtonSize
		extent float32
	}{
		{ButtonSizeSmall, 28}, {ButtonSizeDefault, 36}, {ButtonSizeLarge, 44}, {ButtonSizeIcon, 36},
	}
	for _, tc := range iconSizes {
		iconBtn, err := NewIconButton(root, ButtonOptions{
			Label: "Close",
			Glyph: "x",
			Size:  tc.size,
			BaseOptions: BaseOptions{
				Palette: &p,
			},
		})
		if err != nil {
			t.Fatalf("NewIconButton size %v: %v", tc.size, err)
		}
		requireAlive(t, iconBtn, testTypeIconButton, root, "NewIconButton")
		if iconBtn.Label() != "x" {
			t.Fatalf("icon button glyph label = %q", iconBtn.Label())
		}
		a11y, err := iconBtn.A11y()
		if err != nil || a11y.Role != wenyi.A11yRoleButton || a11y.Name != "Close" {
			t.Fatalf("icon button a11y = %+v err=%v", a11y, err)
		}
		if err := window.Commit(true); err != nil {
			t.Fatalf("Commit icon button: %v", err)
		}
		computed, err := iconBtn.ComputedStyle()
		if err != nil {
			t.Fatalf("icon button ComputedStyle: %v", err)
		}
		if computed.Width.Kind != wenyi.LengthPx || computed.Width.Value != tc.extent ||
			computed.Height.Kind != wenyi.LengthPx || computed.Height.Value != tc.extent {
			t.Fatalf("icon button extent = %+v x %+v, want %v", computed.Width, computed.Height, tc.extent)
		}
		requireZeroPadding(t, computed.Padding)
		for _, state := range []wenyi.State{
			wenyi.StateHover, wenyi.StatePressed, wenyi.StateFocus,
			wenyi.StateSelected, wenyi.StateDisabled, wenyi.StateError,
		} {
			requireStateStyleInstalled(t, iconBtn, state, true)
		}
	}

	texture := testTexture(t, app, 1, 1, []byte{0, 255, 0, 255})
	textureBtn, err := NewIconButton(root, ButtonOptions{
		Label:   "Menu",
		Texture: texture,
		BaseOptions: BaseOptions{
			DebugName: "texture-icon-button",
			Palette:   &p,
		},
	})
	if err != nil {
		t.Fatalf("textured NewIconButton: %v", err)
	}
	requireAlive(t, textureBtn, testTypeIconButton, root, "textured NewIconButton")
	values, err := textureBtn.GetMany([]wenyi.Property{wenyi.PropIcon})
	if err != nil || len(values) != 1 || values[0].Kind != wenyi.KindHandle ||
		values[0].Handle != texture.Handle() {
		t.Fatalf("icon button PropIcon = %+v err=%v", values, err)
	}
	a11y, err := textureBtn.A11y()
	if err != nil || a11y.Role != wenyi.A11yRoleButton || a11y.Name != "Menu" {
		t.Fatalf("texture button a11y = %+v err=%v", a11y, err)
	}
	var iconActivations int
	iconSub, err := textureBtn.OnActivate(func(wenyi.Event) { iconActivations++ })
	if err != nil {
		t.Fatalf("texture button OnActivate: %v", err)
	}
	defer iconSub.Close()
	if err := textureBtn.Activate(); err != nil {
		t.Fatalf("texture button Activate: %v", err)
	}
	if iconActivations != 1 {
		t.Fatalf("texture button activations = %d, want 1", iconActivations)
	}

	// Invalid button options return structured errors without leaking nodes.
	before := rootChildCount(t, root)
	invalidButtonCalls := []struct {
		name string
		call func() (*wenyi.Element, error)
	}{
		{"variant", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Variant: ButtonVariant(99)})
		}},
		{"size", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Size: ButtonSize(99)})
		}},
		{"button glyph", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Glyph: "x"})
		}},
		{"button texture", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Texture: texture})
		}},
		{"button NUL label", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad\x00label"})
		}},
		{"icon button invalid UTF-8 glyph", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{Label: "bad", Glyph: string([]byte{0xff})})
		}},
		{"recipe radius", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Recipe: &ButtonRecipe{Radius: -1}})
		}},
		{"recipe opacity", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{Label: "bad", Recipe: &ButtonRecipe{DisabledOpacity: 2}})
		}},
		{"icon button empty", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{})
		}},
		{"icon button variant", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{Label: "bad", Variant: ButtonVariant(99)})
		}},
		{"icon button size", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{Label: "bad", Size: ButtonSize(99)})
		}},
		{"icon button invalid style", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{
				Label: "bad",
				BaseOptions: BaseOptions{
					Style: stylePtr(wenyi.NewStyle().Width(float32(math.NaN()))),
				},
			})
		}},
	}
	for _, tc := range invalidButtonCalls {
		if _, err := tc.call(); err == nil {
			t.Fatalf("%s expected error", tc.name)
		} else {
			requireStatus(t, err, wenyi.StatusInvalidArgument)
		}
	}
	if after := rootChildCount(t, root); after != before {
		t.Fatalf("invalid button options leaked nodes: %d -> %d", before, after)
	}

	if err := texture.Release(); err != nil {
		t.Fatalf("release texture: %v", err)
	}
	requireStatus(t, func() error {
		_, err := NewIconButton(root, ButtonOptions{Label: "released", Texture: texture})
		return err
	}(), wenyi.StatusInvalidArgument)
}

func requireZeroPadding(t *testing.T, padding [4]float32) {
	t.Helper()
	if padding != ([4]float32{}) {
		t.Fatalf("icon button padding = %v, want zero", padding)
	}
}

func TestExplicitStylesRenderAndNoGlobalStateLeak(t *testing.T) {
	_, window, root := newTestWindow(t)

	red := wenyi.RGB(200, 40, 20)
	green := wenyi.RGB(20, 160, 60)
	redStyle := wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(20).Top(120).Width(60).Height(40).Background(red)
	greenStyle := wenyi.NewStyle().Position(wenyi.PositionAbsolute).Left(100).Top(120).Width(60).Height(40).Background(green)
	redBox, err := NewBox(root, BaseOptions{Style: &redStyle, DebugName: "red"})
	if err != nil {
		t.Fatalf("red box: %v", err)
	}
	greenBox, err := NewBox(root, BaseOptions{Style: &greenStyle, DebugName: "green"})
	if err != nil {
		t.Fatalf("green box: %v", err)
	}
	if redBox.Style() != redStyle || greenBox.Style() != greenStyle {
		t.Fatal("boxes did not keep independent explicit styles")
	}

	// Two explicit palettes must produce independent button styles.
	p1 := PlainPalette()
	p1.Primary = wenyi.RGB(11, 22, 33)
	p1.PrimaryText = wenyi.RGB(240, 240, 240)
	p2 := PlainPalette()
	p2.Primary = wenyi.RGB(44, 55, 66)
	p2.PrimaryText = wenyi.RGB(10, 10, 10)
	b1, err := NewButton(root, ButtonOptions{Label: "One", BaseOptions: BaseOptions{Palette: &p1}})
	if err != nil {
		t.Fatalf("button one: %v", err)
	}
	b2, err := NewButton(root, ButtonOptions{Label: "Two", BaseOptions: BaseOptions{Palette: &p2}})
	if err != nil {
		t.Fatalf("button two: %v", err)
	}
	// Mutating the caller's copied palette after construction must not alter
	// either created component or another constructor's defaults.
	p1.Primary = wenyi.RGB(250, 0, 250)
	p2.Primary = wenyi.RGB(0, 250, 250)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	redRect, err := redBox.Layout()
	if err != nil || redRect != (wenyi.Rect{X: 20, Y: 120, W: 60, H: 40}) {
		t.Fatalf("red layout = %+v err=%v", redRect, err)
	}
	greenRect, err := greenBox.Layout()
	if err != nil || greenRect != (wenyi.Rect{X: 100, Y: 120, W: 60, H: 40}) {
		t.Fatalf("green layout = %+v err=%v", greenRect, err)
	}
	requireColorNear(t, capturePixel(t, window, 30, 130), red, 1, "red box render")
	requireColorNear(t, capturePixel(t, window, 110, 130), green, 1, "green box render")
	computed1, err := b1.ComputedStyle()
	if err != nil {
		t.Fatalf("b1 ComputedStyle: %v", err)
	}
	computed2, err := b2.ComputedStyle()
	if err != nil {
		t.Fatalf("b2 ComputedStyle: %v", err)
	}
	requireColorNear(t, computed1.Background, wenyi.RGB(11, 22, 33), 0, "button one palette")
	requireColorNear(t, computed2.Background, wenyi.RGB(44, 55, 66), 0, "button two palette")
	// A fresh palette call stays on the documented plain defaults.
	fresh := PlainPalette()
	if fresh.Primary != wenyi.RGB(37, 99, 235) {
		t.Fatalf("PlainPalette leaked mutable state: %+v", fresh)
	}
}
