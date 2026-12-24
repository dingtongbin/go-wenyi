// SPDX-License-Identifier: Apache-2.0

package components

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func TestDefaultAccessibleNamesAndRoleOnlyUpdates(t *testing.T) {
	_, window, root := newTestWindow(t)

	defaultLabel, err := NewLabel(root, TextOptions{Text: "Field label"})
	if err != nil {
		t.Fatalf("default NewLabel: %v", err)
	}
	requireAlive(t, defaultLabel, testTypeText, root, "default NewLabel")
	labelInfo, err := defaultLabel.A11y()
	if err != nil {
		t.Fatalf("default label A11y: %v", err)
	}
	if labelInfo.Role != wenyi.A11yRoleLabel || labelInfo.Name != "Field label" || labelInfo.Description != "" {
		t.Fatalf("default label a11y = %+v, want Label/name fallback and empty description", labelInfo)
	}

	defaultText, err := NewText(root, TextOptions{Text: "Plain text"})
	if err != nil {
		t.Fatalf("default NewText: %v", err)
	}
	textInfo, err := defaultText.A11y()
	if err != nil {
		t.Fatalf("default text A11y: %v", err)
	}
	if textInfo.Role != wenyi.A11yRoleLabel || textInfo.Name != "Plain text" {
		t.Fatalf("default text a11y = %+v, want Label/Plain text", textInfo)
	}

	// Role-only Apply must not clear the native text-name fallback or other
	// unrelated accessibility fields.
	if err := Apply(defaultText, BaseOptions{A11y: A11yOptions{
		Role:        wenyi.A11yRoleGeneric,
		Description: "Role-only description",
	}}); err != nil {
		t.Fatalf("role-only Apply: %v", err)
	}
	textInfo, err = defaultText.A11y()
	if err != nil || textInfo.Role != wenyi.A11yRoleGeneric || textInfo.Name != "Plain text" ||
		textInfo.Description != "Role-only description" {
		t.Fatalf("role-only Apply a11y = %+v err=%v", textInfo, err)
	}
	if err := Apply(defaultText, BaseOptions{A11y: A11yOptions{Name: "Explicit name"}}); err != nil {
		t.Fatalf("name-only Apply: %v", err)
	}
	textInfo, err = defaultText.A11y()
	if err != nil || textInfo.Role != wenyi.A11yRoleGeneric || textInfo.Name != "Explicit name" ||
		textInfo.Description != "Role-only description" {
		t.Fatalf("name-only Apply a11y = %+v err=%v", textInfo, err)
	}

	explicitLabel, err := NewLabel(root, TextOptions{
		Text: "Raw label",
		BaseOptions: BaseOptions{A11y: A11yOptions{
			Role:        wenyi.A11yRoleLabel,
			Name:        "Explicit label name",
			Description: "Explicit label description",
		}},
	})
	if err != nil {
		t.Fatalf("explicit NewLabel: %v", err)
	}
	explicitInfo, err := explicitLabel.A11y()
	if err != nil || explicitInfo.Role != wenyi.A11yRoleLabel ||
		explicitInfo.Name != "Explicit label name" ||
		explicitInfo.Description != "Explicit label description" {
		t.Fatalf("explicit label a11y = %+v err=%v", explicitInfo, err)
	}

	overrideLabel, err := NewLabel(root, TextOptions{
		Text:        "Fallback label",
		BaseOptions: BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRoleGeneric}},
	})
	if err != nil {
		t.Fatalf("override NewLabel: %v", err)
	}
	overrideInfo, err := overrideLabel.A11y()
	if err != nil || overrideInfo.Role != wenyi.A11yRoleGeneric || overrideInfo.Name != "Fallback label" {
		t.Fatalf("override label a11y = %+v err=%v", overrideInfo, err)
	}

	// Standalone SetA11y with empty name/description updates only the role and
	// preserves existing string fields; explicit strings still update them.
	autoText, err := NewText(root, TextOptions{Text: "Auto name"})
	if err != nil {
		t.Fatalf("auto NewText: %v", err)
	}
	if err := SetA11y(autoText, wenyi.A11yRoleGeneric, "", ""); err != nil {
		t.Fatalf("role-only SetA11y: %v", err)
	}
	autoInfo, err := autoText.A11y()
	if err != nil || autoInfo.Role != wenyi.A11yRoleGeneric || autoInfo.Name != "Auto name" {
		t.Fatalf("role-only SetA11y a11y = %+v err=%v", autoInfo, err)
	}
	if err := SetA11y(autoText, wenyi.A11yRoleGeneric, "Set name", "Set description"); err != nil {
		t.Fatalf("explicit SetA11y: %v", err)
	}
	autoInfo, err = autoText.A11y()
	if err != nil || autoInfo.Name != "Set name" || autoInfo.Description != "Set description" {
		t.Fatalf("explicit SetA11y a11y = %+v err=%v", autoInfo, err)
	}
	if err := SetA11y(autoText, wenyi.A11yRoleButton, "", ""); err != nil {
		t.Fatalf("second role-only SetA11y: %v", err)
	}
	autoInfo, err = autoText.A11y()
	if err != nil || autoInfo.Role != wenyi.A11yRoleButton || autoInfo.Name != "Set name" ||
		autoInfo.Description != "Set description" {
		t.Fatalf("second role-only SetA11y a11y = %+v err=%v", autoInfo, err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit accessible-name updates: %v", err)
	}
}

func TestSetHasPopupRejectsInvalidTargetsWithoutMutation(t *testing.T) {
	_, window, root := newTestWindow(t)

	trigger, err := NewButton(root, ButtonOptions{Label: "Trigger"})
	if err != nil {
		t.Fatalf("NewButton trigger: %v", err)
	}
	popup, err := wenyi.NewPopupE(root, wenyi.NewStyle().Width(100).Height(40))
	if err != nil {
		t.Fatalf("NewPopupE popup: %v", err)
	}
	_, _, foreignRoot := newTestWindow(t)
	foreignPopup, err := wenyi.NewPopupE(foreignRoot, wenyi.NewStyle().Width(100).Height(40))
	if err != nil {
		t.Fatalf("NewPopupE foreign popup: %v", err)
	}

	beforeInfo, err := trigger.A11y()
	if err != nil {
		t.Fatalf("trigger A11y before: %v", err)
	}
	beforeRelations, err := trigger.A11yRelations()
	if err != nil {
		t.Fatalf("trigger relations before: %v", err)
	}
	if beforeInfo.HasFlag(wenyi.A11yFlagHasPopup) || beforeRelations.Controls != 0 {
		t.Fatalf("trigger unexpectedly starts with popup metadata: info=%+v relations=%+v",
			beforeInfo, beforeRelations)
	}

	requireStatus(t, SetHasPopup(trigger, trigger), wenyi.StatusInvalidArgument)
	afterInfo, err := trigger.A11y()
	if err != nil || afterInfo != beforeInfo {
		t.Fatalf("self target mutated A11y: before=%+v after=%+v err=%v", beforeInfo, afterInfo, err)
	}
	afterRelations, err := trigger.A11yRelations()
	if err != nil || afterRelations != beforeRelations {
		t.Fatalf("self target mutated relations: before=%+v after=%+v err=%v",
			beforeRelations, afterRelations, err)
	}

	requireStatus(t, SetHasPopup(trigger, foreignPopup), wenyi.StatusInvalidHandle)
	afterInfo, err = trigger.A11y()
	if err != nil || afterInfo != beforeInfo {
		t.Fatalf("foreign target mutated A11y: before=%+v after=%+v err=%v", beforeInfo, afterInfo, err)
	}
	afterRelations, err = trigger.A11yRelations()
	if err != nil || afterRelations != beforeRelations {
		t.Fatalf("foreign target mutated relations: before=%+v after=%+v err=%v",
			beforeRelations, afterRelations, err)
	}

	if err := SetHasPopup(trigger, popup); err != nil {
		t.Fatalf("SetHasPopup success path: %v", err)
	}
	afterInfo, err = trigger.A11y()
	if err != nil || !afterInfo.HasFlag(wenyi.A11yFlagHasPopup) ||
		!afterInfo.HasFlag(wenyi.A11yFlagFocusable) {
		t.Fatalf("successful SetHasPopup flags = %#x err=%v", afterInfo.Flags, err)
	}
	afterRelations, err = trigger.A11yRelations()
	if err != nil || afterRelations.Controls != popup.Handle() {
		t.Fatalf("successful SetHasPopup controls = %+v err=%v", afterRelations, err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit popup metadata: %v", err)
	}
}

func TestIconButtonTextureOverridesGlyphRendering(t *testing.T) {
	app, window, root := newTestWindow(t)
	p := PlainPalette()
	texture := testTexture(t, app, 1, 1, []byte{0, 255, 0, 255})
	black := wenyi.RGB(0, 0, 0)
	buttonStyle := func(left float32) *wenyi.Style {
		style := wenyi.NewStyle().
			Position(wenyi.PositionAbsolute).
			Left(left).
			Top(20).
			Width(44).
			Height(44).
			Background(black).
			Border(1, black)
		return &style
	}

	textureOnly, err := NewIconButton(root, ButtonOptions{
		Label:   "Textured",
		Texture: texture,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   buttonStyle(20),
		},
	})
	if err != nil {
		t.Fatalf("texture-only NewIconButton: %v", err)
	}
	requireAlive(t, textureOnly, testTypeIconButton, root, "texture-only NewIconButton")

	textureWithGlyph, err := NewIconButton(root, ButtonOptions{
		Label:   "Menu",
		Glyph:   "IGNORED_GLYPH",
		Texture: texture,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   buttonStyle(80),
		},
	})
	if err != nil {
		t.Fatalf("texture+glyph NewIconButton: %v", err)
	}
	requireAlive(t, textureWithGlyph, testTypeIconButton, root, "texture+glyph NewIconButton")
	if textureWithGlyph.Label() != "" {
		t.Fatalf("texture+glyph button retained visible glyph %q", textureWithGlyph.Label())
	}
	withGlyphInfo, err := textureWithGlyph.A11y()
	if err != nil || withGlyphInfo.Role != wenyi.A11yRoleButton || withGlyphInfo.Name != "Menu" {
		t.Fatalf("texture+glyph button a11y = %+v err=%v", withGlyphInfo, err)
	}

	fallbackGlyph, err := NewIconButton(root, ButtonOptions{
		Glyph:   "Save",
		Texture: texture,
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   buttonStyle(140),
		},
	})
	if err != nil {
		t.Fatalf("texture+glyph fallback NewIconButton: %v", err)
	}
	requireAlive(t, fallbackGlyph, testTypeIconButton, root, "texture+glyph fallback NewIconButton")
	if fallbackGlyph.Label() != "" {
		t.Fatalf("texture+fallback-glyph button retained visible glyph %q", fallbackGlyph.Label())
	}
	fallbackInfo, err := fallbackGlyph.A11y()
	if err != nil || fallbackInfo.Role != wenyi.A11yRoleButton || fallbackInfo.Name != "Save" {
		t.Fatalf("texture+fallback-glyph button a11y = %+v err=%v", fallbackInfo, err)
	}

	glyphOnly, err := NewIconButton(root, ButtonOptions{
		Label: "Glyph label",
		Glyph: "G",
		BaseOptions: BaseOptions{
			Palette: &p,
			Style:   buttonStyle(200),
		},
	})
	if err != nil {
		t.Fatalf("glyph-only NewIconButton: %v", err)
	}
	requireAlive(t, glyphOnly, testTypeIconButton, root, "glyph-only NewIconButton")
	if glyphOnly.Label() != "G" {
		t.Fatalf("glyph-only button Label = %q, want G", glyphOnly.Label())
	}
	glyphOnlyInfo, err := glyphOnly.A11y()
	if err != nil || glyphOnlyInfo.Role != wenyi.A11yRoleButton || glyphOnlyInfo.Name != "Glyph label" {
		t.Fatalf("glyph-only button a11y = %+v err=%v", glyphOnlyInfo, err)
	}

	for name, btn := range map[string]*wenyi.Element{
		"texture-only":           textureOnly,
		"texture+glyph":          textureWithGlyph,
		"texture+fallback-glyph": fallbackGlyph,
	} {
		if textChildren := iconButtonTextChildren(t, btn); len(textChildren) != 0 {
			t.Fatalf("%s retains %d wrapper text children", name, len(textChildren))
		}
	}
	glyphChildren := iconButtonTextChildren(t, glyphOnly)
	if len(glyphChildren) != 1 {
		t.Fatalf("glyph-only button text children = %d, want 1", len(glyphChildren))
	}
	glyphChildA11y, err := glyphChildren[0].A11y()
	if err != nil || glyphChildA11y.Role != wenyi.A11yRoleLabel || glyphChildA11y.Name != "G" ||
		glyphChildA11y.HasFlag(wenyi.A11yFlagHidden) {
		t.Fatalf("glyph-only child a11y = %+v err=%v, want exposed Label named G", glyphChildA11y, err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit icon button texture precedence: %v", err)
	}
	tree, err := window.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	if strings.Contains(tree, "IGNORED_GLYPH") {
		t.Fatalf("texture+glyph tree retained ignored glyph: %s", tree)
	}

	dumpA11y, err := window.DumpA11yJSON()
	if err != nil {
		t.Fatalf("DumpA11yJSON: %v", err)
	}
	diagnosticA11y, err := window.SnapshotJSON(wenyi.DiagCoreA11y, 0)
	if err != nil {
		t.Fatalf("SnapshotJSON(DiagCoreA11y): %v", err)
	}
	for name, doc := range map[string]string{
		"DumpA11yJSON":               dumpA11y,
		"SnapshotJSON(DiagCoreA11y)": diagnosticA11y,
	} {
		requireNoEmptyLabelAndGlyphChild(t, name, doc)
	}

	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	defer func() {
		if err := img.Close(); err != nil {
			t.Errorf("CapturedImage.Close: %v", err)
		}
	}()
	pixels, width, height, stride := img.Data()
	if width < 125 || height < 65 || len(pixels) < stride*height {
		t.Fatalf("unexpected capture dimensions %dx%d stride=%d", width, height, stride)
	}
	centerOffset := (20+22)*stride + (80+22)*4
	requireColorNear(t, wenyi.RGBA(pixels[centerOffset], pixels[centerOffset+1],
		pixels[centerOffset+2], pixels[centerOffset+3]), wenyi.RGB(0, 255, 0), 2,
		"texture+glyph center pixel")
	for dy := 0; dy < 44; dy++ {
		for dx := 0; dx < 44; dx++ {
			textureOffset := (20+dy)*stride + (20+dx)*4
			glyphOffset := (20+dy)*stride + (80+dx)*4
			for channel := 0; channel < 4; channel++ {
				if pixels[textureOffset+channel] != pixels[glyphOffset+channel] {
					t.Fatalf("texture+glyph differs from texture-only at (%d,%d) channel %d: %d != %d",
						dx, dy, channel, pixels[glyphOffset+channel], pixels[textureOffset+channel])
				}
			}
		}
	}
}

func TestInvalidOptionStringsAreRejectedAtomically(t *testing.T) {
	app, window, root := newTestWindow(t)

	owner, err := NewButton(root, ButtonOptions{Label: "Owner"})
	if err != nil {
		t.Fatalf("NewButton owner: %v", err)
	}
	ownerInfo, err := owner.A11y()
	if err != nil {
		t.Fatalf("owner A11y: %v", err)
	}
	ownerRelations, err := owner.A11yRelations()
	if err != nil {
		t.Fatalf("owner relations: %v", err)
	}
	invalidA11yCalls := []struct {
		name string
		call func() error
	}{
		{"name NUL", func() error {
			return SetA11y(owner, wenyi.A11yRoleButton, "bad\x00name", "")
		}},
		{"name invalid UTF-8", func() error {
			return SetA11y(owner, wenyi.A11yRoleButton, string([]byte{0xff}), "")
		}},
		{"description NUL", func() error {
			return SetA11y(owner, wenyi.A11yRoleButton, "ok", "bad\x00description")
		}},
		{"description invalid UTF-8", func() error {
			return SetA11y(owner, wenyi.A11yRoleButton, "ok", string([]byte{0xff}))
		}},
		{"role invalid", func() error {
			return SetA11y(owner, wenyi.A11yRole(999), "ok", "description")
		}},
	}
	for _, tc := range invalidA11yCalls {
		requireStatus(t, tc.call(), wenyi.StatusInvalidArgument)
		afterInfo, err := owner.A11y()
		if err != nil || afterInfo != ownerInfo {
			t.Fatalf("SetA11y %s mutated metadata: before=%+v after=%+v err=%v",
				tc.name, ownerInfo, afterInfo, err)
		}
		afterRelations, err := owner.A11yRelations()
		if err != nil || afterRelations != ownerRelations {
			t.Fatalf("SetA11y %s mutated relations: before=%+v after=%+v err=%v",
				tc.name, ownerRelations, afterRelations, err)
		}
	}

	baseStyle := wenyi.NewStyle().Width(140).Height(48).Background(wenyi.RGB(10, 20, 30))
	textStyle := wenyi.NewTextStyle().Size(17).Color(wenyi.RGB(230, 240, 250))
	hoverStyle := wenyi.NewStyle().Width(140).Height(48).Background(wenyi.RGB(20, 30, 40))
	existing, err := NewBox(root, BaseOptions{
		DebugName: "before",
		A11y: A11yOptions{
			Role:        wenyi.A11yRoleGeneric,
			Name:        "Before name",
			Description: "Before description",
		},
		Recipe: &Recipe{
			Base:   baseStyle,
			Text:   textStyle,
			States: StateStyles{Hover: hoverStyle},
		},
	})
	if err != nil {
		t.Fatalf("sentinel NewBox: %v", err)
	}
	originalStyle := existing.Style()
	originalTextStyle := existing.TextStyle()
	originalInfo, err := existing.A11y()
	if err != nil {
		t.Fatalf("sentinel A11y: %v", err)
	}
	originalRelations, err := existing.A11yRelations()
	if err != nil {
		t.Fatalf("sentinel relations: %v", err)
	}
	originalHover, err := existing.StateStyle(wenyi.StateHover)
	if err != nil {
		t.Fatalf("sentinel hover style: %v", err)
	}

	badStyle := wenyi.NewStyle().Width(999).Background(wenyi.RGB(1, 2, 3))
	badTextStyle := wenyi.NewTextStyle().Size(77)
	badPressed := wenyi.NewStyle().Width(55).Background(wenyi.RGB(4, 5, 6))
	invalidApplies := []struct {
		name string
		base BaseOptions
	}{
		{"debug name NUL", BaseOptions{DebugName: "bad\x00debug"}},
		{"debug name invalid UTF-8", BaseOptions{DebugName: string([]byte{0xff})}},
		{"a11y name NUL", BaseOptions{A11y: A11yOptions{Name: "bad\x00name"}}},
		{"a11y name invalid UTF-8", BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}}},
		{"a11y description NUL", BaseOptions{A11y: A11yOptions{Description: "bad\x00description"}}},
		{"a11y description invalid UTF-8", BaseOptions{A11y: A11yOptions{Description: string([]byte{0xff})}}},
		{"a11y role invalid", BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999), Name: "bad"}}},
		{"debug NUL with style/text/state", BaseOptions{
			DebugName: "bad\x00debug",
			Style:     &badStyle,
			TextStyle: &badTextStyle,
			Recipe: &Recipe{
				Base:   badStyle,
				Text:   badTextStyle,
				States: StateStyles{Pressed: badPressed},
			},
		}},
		{"a11y name invalid with style/text/state", BaseOptions{
			A11y:      A11yOptions{Name: string([]byte{0xff})},
			Style:     &badStyle,
			TextStyle: &badTextStyle,
			Recipe: &Recipe{
				Base:   badStyle,
				Text:   badTextStyle,
				States: StateStyles{Pressed: badPressed},
			},
		}},
	}
	for _, tc := range invalidApplies {
		requireStatus(t, Apply(existing, tc.base), wenyi.StatusInvalidArgument)
		if existing.Style() != originalStyle || existing.TextStyle() != originalTextStyle {
			t.Fatalf("Apply %s mutated style/text style", tc.name)
		}
		if existing.DebugName() != "before" {
			t.Fatalf("Apply %s mutated debug name to %q", tc.name, existing.DebugName())
		}
		afterInfo, err := existing.A11y()
		if err != nil || afterInfo != originalInfo {
			t.Fatalf("Apply %s mutated a11y: before=%+v after=%+v err=%v",
				tc.name, originalInfo, afterInfo, err)
		}
		afterRelations, err := existing.A11yRelations()
		if err != nil || afterRelations != originalRelations {
			t.Fatalf("Apply %s mutated relations: before=%+v after=%+v err=%v",
				tc.name, originalRelations, afterRelations, err)
		}
		afterHover, err := existing.StateStyle(wenyi.StateHover)
		if err != nil || afterHover != originalHover {
			t.Fatalf("Apply %s mutated hover state style: before=%v after=%v err=%v",
				tc.name, originalHover, afterHover, err)
		}
		requireStateStyleInstalled(t, existing, wenyi.StatePressed, false)
	}

	beforeChildren := rootChildCount(t, root)
	invalidConstructors := []struct {
		name string
		call func() (*wenyi.Element, error)
	}{
		{"NewStack debug NUL", func() (*wenyi.Element, error) {
			return NewStack(root, StackOptions{BaseOptions: BaseOptions{DebugName: "bad\x00debug"}})
		}},
		{"NewBox debug invalid UTF-8", func() (*wenyi.Element, error) {
			return NewBox(root, BaseOptions{DebugName: string([]byte{0xff})})
		}},
		{"NewBox invalid role", func() (*wenyi.Element, error) {
			return NewBox(root, BaseOptions{A11y: A11yOptions{Role: wenyi.A11yRole(999)}})
		}},
		{"NewRow a11y name NUL", func() (*wenyi.Element, error) {
			return NewRow(root, BaseOptions{A11y: A11yOptions{Name: "bad\x00name"}})
		}},
		{"NewColumn a11y name invalid UTF-8", func() (*wenyi.Element, error) {
			return NewColumn(root, BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}})
		}},
		{"NewSpacer a11y description NUL", func() (*wenyi.Element, error) {
			return NewSpacer(root, 0, true, BaseOptions{A11y: A11yOptions{Description: "bad\x00description"}})
		}},
		{"NewDivider a11y description invalid UTF-8", func() (*wenyi.Element, error) {
			return NewDivider(root, false, 1, wenyi.RGB(1, 2, 3),
				BaseOptions{A11y: A11yOptions{Description: string([]byte{0xff})}})
		}},
		{"NewScrollArea debug NUL", func() (*wenyi.Element, error) {
			return NewScrollArea(root, true, BaseOptions{DebugName: "bad\x00debug"})
		}},
		{"NewScrollBar a11y name NUL", func() (*wenyi.Element, error) {
			return NewScrollBar(root, false, BaseOptions{A11y: A11yOptions{Name: "bad\x00name"}})
		}},
		{"NewText a11y name NUL", func() (*wenyi.Element, error) {
			return NewText(root, TextOptions{
				Text:        "valid text",
				BaseOptions: BaseOptions{A11y: A11yOptions{Name: "bad\x00name"}},
			})
		}},
		{"NewLabel a11y description invalid UTF-8", func() (*wenyi.Element, error) {
			return NewLabel(root, TextOptions{
				Text:        "valid label",
				BaseOptions: BaseOptions{A11y: A11yOptions{Description: string([]byte{0xff})}},
			})
		}},
		{"NewIcon debug invalid UTF-8", func() (*wenyi.Element, error) {
			return NewIcon(root, IconOptions{
				Glyph:       "+",
				BaseOptions: BaseOptions{DebugName: string([]byte{0xff})},
			})
		}},
		{"NewIcon a11y name NUL", func() (*wenyi.Element, error) {
			return NewIcon(root, IconOptions{
				Glyph:       "+",
				BaseOptions: BaseOptions{A11y: A11yOptions{Name: "bad\x00name"}},
			})
		}},
		{"NewButton debug NUL", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{
				Label:       "valid",
				BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}},
		{"NewButton a11y name invalid UTF-8", func() (*wenyi.Element, error) {
			return NewButton(root, ButtonOptions{
				Label:       "valid",
				BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}},
			})
		}},
		{"NewIconButton debug NUL", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{
				Label:       "valid",
				BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}},
		{"NewIconButton a11y description NUL", func() (*wenyi.Element, error) {
			return NewIconButton(root, ButtonOptions{
				Label:       "valid",
				BaseOptions: BaseOptions{A11y: A11yOptions{Description: "bad\x00description"}},
			})
		}},
		{"IconFromSystem debug NUL", func() (*wenyi.Element, error) {
			return IconFromSystem(root, app, wenyi.SystemIconFolder, IconOptions{
				BaseOptions: BaseOptions{DebugName: "bad\x00debug"},
			})
		}},
		{"IconFromSystem a11y name invalid UTF-8", func() (*wenyi.Element, error) {
			return IconFromSystem(root, app, wenyi.SystemIconFolder, IconOptions{
				BaseOptions: BaseOptions{A11y: A11yOptions{Name: string([]byte{0xff})}},
			})
		}},
		{"IconFromSystem glyph NUL", func() (*wenyi.Element, error) {
			return IconFromSystem(root, app, wenyi.SystemIconFolder, IconOptions{
				Glyph: "bad\x00glyph",
			})
		}},
	}
	for _, tc := range invalidConstructors {
		el, err := tc.call()
		if el != nil {
			t.Fatalf("%s returned element %v on invalid options", tc.name, el)
		}
		requireStatus(t, err, wenyi.StatusInvalidArgument)
		if afterChildren := rootChildCount(t, root); afterChildren != beforeChildren {
			t.Fatalf("%s leaked child nodes: %d -> %d", tc.name, beforeChildren, afterChildren)
		}
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit invalid-option regression sentinels: %v", err)
	}
}

func iconButtonTextChildren(t *testing.T, el *wenyi.Element) []*wenyi.Element {
	t.Helper()
	children, err := el.Children()
	if err != nil {
		t.Fatalf("Children: %v", err)
	}
	var textChildren []*wenyi.Element
	for _, child := range children {
		if child == nil {
			continue
		}
		info, err := child.Info()
		if err != nil {
			t.Fatalf("child Info: %v", err)
		}
		if info.NodeKind == wenyi.NodeKindText {
			textChildren = append(textChildren, child)
		}
	}
	return textChildren
}

type a11ySnapshotNode struct {
	Node  uint64 `json:"node"`
	Role  int32  `json:"role"`
	Flags uint32 `json:"flags"`
	Name  string `json:"name"`
}

type a11ySnapshotDocument struct {
	Nodes []a11ySnapshotNode `json:"nodes"`
	Data  struct {
		Nodes []a11ySnapshotNode `json:"nodes"`
	} `json:"data"`
}

func requireNoEmptyLabelAndGlyphChild(t *testing.T, source, doc string) {
	t.Helper()
	var parsed a11ySnapshotDocument
	if err := json.Unmarshal([]byte(doc), &parsed); err != nil {
		t.Fatalf("%s is not valid JSON: %v", source, err)
	}
	nodes := parsed.Nodes
	if len(nodes) == 0 {
		nodes = parsed.Data.Nodes
	}
	if len(nodes) == 0 {
		t.Fatalf("%s contains no snapshot nodes", source)
	}
	labels := make(map[string]int)
	buttons := make(map[string]bool)
	for _, node := range nodes {
		role := wenyi.A11yRole(node.Role)
		switch role {
		case wenyi.A11yRoleLabel:
			if node.Name == "" {
				t.Fatalf("%s exposes an empty Label node: node=%d flags=%#x", source, node.Node, node.Flags)
			}
			labels[node.Name]++
		case wenyi.A11yRoleButton:
			buttons[node.Name] = true
		}
	}
	if labels["G"] != 1 {
		t.Fatalf("%s glyph-only Label count = %d, want 1", source, labels["G"])
	}
	for _, want := range []string{"Textured", "Menu", "Save", "Glyph label"} {
		if !buttons[want] {
			t.Fatalf("%s missing button accessible name %q", source, want)
		}
	}
}
