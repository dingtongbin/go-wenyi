// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestRegistryConstants(t *testing.T) {
	kinds := []struct {
		got  RegistryKind
		want uint32
	}{
		{RegistryType, 1},
		{RegistryProperty, 2},
		{RegistryEvent, 3},
		{RegistryAction, 4},
		{RegistryQuery, 5},
		{RegistryStyleProperty, 6},
		{RegistryStyleState, 7},
		{RegistryA11yRole, 8},
		{RegistryCapability, 9},
		{RegistryFeature, 10},
		{RegistryAnimationCapability, 11},
		{RegistryResource3D, 12},
		{RegistryDomain, 13},
	}
	for _, tc := range kinds {
		if uint32(tc.got) != tc.want {
			t.Errorf("RegistryKind constant = %d, want %d", tc.got, tc.want)
		}
	}
	flags := []struct {
		got  uint32
		want uint32
	}{
		{MetaFlagReserved, 1 << 0},
		{MetaFlagReadOnly, 1 << 1},
		{MetaFlagInherited, 1 << 2},
		{MetaFlagRequired, 1 << 3},
		{MetaFlagClamped, 1 << 4},
		{MetaFlagTypeSpecific, 1 << 5},
		{MetaFlagImplemented, 1 << 6},
	}
	for _, tc := range flags {
		if tc.got != tc.want {
			t.Errorf("MetaFlag constant = %#x, want %#x", tc.got, tc.want)
		}
	}
}

func TestRegistryTypeAndScopedQueries(t *testing.T) {
	typeCount, err := RegistryCount(RegistryType, 0)
	if err != nil {
		t.Fatalf("RegistryCount(RegistryType): %v", err)
	}
	if typeCount == 0 {
		t.Fatal("RegistryCount(RegistryType) = 0, want registered types")
	}

	// Known type metadata and its round-trip through Get.
	button, err := RegistryGet(RegistryType, 0, cabi.TypeButton)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryType, Button): %v", err)
	}
	if button.Kind != RegistryType || button.ID != cabi.TypeButton || button.Owner != 0 ||
		button.BaseType != cabi.TypeComponent || button.Name != "Button" ||
		button.ValueKind != KindNone || button.EventClass != ^uint32(0) {
		t.Fatalf("Button metadata = %+v", button)
	}

	// Every reported count entry must round-trip through RegistryGet.
	for index := uint32(0); index < typeCount; index++ {
		at, err := RegistryAt(RegistryType, 0, index)
		if err != nil {
			t.Fatalf("RegistryAt(RegistryType, %d): %v", index, err)
		}
		if at.Kind != RegistryType || at.Owner != 0 || at.ID == 0 || at.Name == "" {
			t.Fatalf("RegistryAt(RegistryType, %d) = %+v", index, at)
		}
		got, err := RegistryGet(RegistryType, 0, at.ID)
		if err != nil {
			t.Fatalf("RegistryGet(RegistryType, %d): %v", at.ID, err)
		}
		if got != at {
			t.Fatalf("RegistryGet(RegistryType, %d) = %+v, want %+v", at.ID, got, at)
		}
	}

	// Owner-scoped property entries for a live type report that owner and
	// round-trip through Get.
	buttonProps, err := RegistryCount(RegistryProperty, cabi.TypeButton)
	if err != nil {
		t.Fatalf("RegistryCount(RegistryProperty, Button): %v", err)
	}
	if buttonProps == 0 {
		t.Fatal("Button has no type-scoped properties")
	}
	for index := uint32(0); index < buttonProps; index++ {
		at, err := RegistryAt(RegistryProperty, cabi.TypeButton, index)
		if err != nil {
			t.Fatalf("RegistryAt(RegistryProperty, Button, %d): %v", index, err)
		}
		if at.Kind != RegistryProperty || at.Owner != cabi.TypeButton || at.ID == 0 || at.Name == "" {
			t.Fatalf("Button property %d = %+v", index, at)
		}
		got, err := RegistryGet(RegistryProperty, cabi.TypeButton, at.ID)
		if err != nil {
			t.Fatalf("RegistryGet(RegistryProperty, Button, %d): %v", at.ID, err)
		}
		if got != at {
			t.Fatalf("RegistryGet(RegistryProperty, Button, %d) = %+v, want %+v", at.ID, got, at)
		}
	}
}

func TestRegistryMetadataKinds(t *testing.T) {
	// Global property metadata (ID 1 = visible, bool kind).
	visible, err := RegistryGet(RegistryProperty, 0, cabi.PropVisible)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryProperty, visible): %v", err)
	}
	if visible.Kind != RegistryProperty || visible.ID != cabi.PropVisible || visible.Owner != 0 ||
		visible.Name != "visible" || visible.ValueKind != KindBool || visible.EventClass != ^uint32(0) {
		t.Fatalf("visible property metadata = %+v", visible)
	}
	opacity, err := RegistryGet(RegistryProperty, 0, cabi.PropOpacity)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryProperty, opacity): %v", err)
	}
	if opacity.MinI64 != 0 || opacity.MaxI64 != 1 {
		t.Fatalf("opacity property bounds = [%d, %d], want [0, 1]", opacity.MinI64, opacity.MaxI64)
	}

	// Event, action and query metadata.
	event, err := RegistryGet(RegistryEvent, 0, 32)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryEvent, 32): %v", err)
	}
	if event.Kind != RegistryEvent || event.ID != 32 || event.Name != "pointer_down" ||
		event.EventClass != EventClassPointer {
		t.Fatalf("pointer_down event metadata = %+v", event)
	}
	action, err := RegistryGet(RegistryAction, 0, cabi.ActionActivate)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryAction, activate): %v", err)
	}
	if action.Kind != RegistryAction || action.ID != cabi.ActionActivate || action.Name != "activate" {
		t.Fatalf("activate action metadata = %+v", action)
	}
	query, err := RegistryGet(RegistryQuery, 0, cabi.QueryInfo)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryQuery, info): %v", err)
	}
	if query.Kind != RegistryQuery || query.ID != cabi.QueryInfo || query.Name != "info" ||
		query.ValueKind != KindUnknown {
		t.Fatalf("info query metadata = %+v", query)
	}

	// Style property metadata and type-specific owner flag.
	color, err := RegistryGet(RegistryStyleProperty, 0, 1)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryStyleProperty, 1): %v", err)
	}
	if color.Kind != RegistryStyleProperty || color.ID != 1 || color.Name != "color" ||
		color.ValueKind != KindColor || color.Flags != 0 {
		t.Fatalf("style color property metadata = %+v", color)
	}
	scopedColor, err := RegistryGet(RegistryStyleProperty, cabi.TypeButton, 1)
	if err != nil {
		t.Fatalf("RegistryGet(RegistryStyleProperty, Button, 1): %v", err)
	}
	if scopedColor.Owner != cabi.TypeButton || scopedColor.Flags != MetaFlagTypeSpecific {
		t.Fatalf("type-scoped style color metadata = %+v", scopedColor)
	}

	styleStates, err := RegistryCount(RegistryStyleState, 0)
	if err != nil || styleStates == 0 {
		t.Fatalf("RegistryCount(RegistryStyleState) = %d, %v", styleStates, err)
	}
	normal, err := RegistryGet(RegistryStyleState, 0, 1)
	if err != nil || normal.Name != "normal" {
		t.Fatalf("RegistryGet(RegistryStyleState, 1) = %+v, %v", normal, err)
	}
	a11yRoles, err := RegistryCount(RegistryA11yRole, 0)
	if err != nil || a11yRoles == 0 {
		t.Fatalf("RegistryCount(RegistryA11yRole) = %d, %v", a11yRoles, err)
	}
	menuItem, err := RegistryGet(RegistryA11yRole, 0, 19)
	if err != nil || menuItem.Name != "menu_item" {
		t.Fatalf("RegistryGet(RegistryA11yRole, 19) = %+v, %v", menuItem, err)
	}
	animationCaps, err := RegistryCount(RegistryAnimationCapability, 0)
	if err != nil || animationCaps == 0 {
		t.Fatalf("RegistryCount(RegistryAnimationCapability) = %d, %v", animationCaps, err)
	}
	transform, err := RegistryGet(RegistryAnimationCapability, 0, 1)
	if err != nil || transform.Name != "transform" {
		t.Fatalf("RegistryGet(RegistryAnimationCapability, 1) = %+v, %v", transform, err)
	}
	resources3D, err := RegistryCount(RegistryResource3D, 0)
	if err != nil || resources3D == 0 {
		t.Fatalf("RegistryCount(RegistryResource3D) = %d, %v", resources3D, err)
	}
	mesh, err := RegistryGet(RegistryResource3D, 0, 1)
	if err != nil || mesh.Name != "mesh" || mesh.Flags&MetaFlagReserved != 0 {
		t.Fatalf("RegistryGet(RegistryResource3D, 1) = %+v, %v", mesh, err)
	}
	reserved3D, err := RegistryGet(RegistryResource3D, 0, 6)
	if err != nil || reserved3D.Name != "light" || reserved3D.Flags&MetaFlagReserved == 0 {
		t.Fatalf("RegistryGet(RegistryResource3D, 6) = %+v, %v", reserved3D, err)
	}

	// Feature/capability metadata mirrors the supported vs reserved flags.
	contentRegistry, err := RegistryGet(RegistryFeature, 0, uint32(cabi.FeatureContentRegistry))
	if err != nil {
		t.Fatalf("RegistryGet(RegistryFeature, content_registry): %v", err)
	}
	if contentRegistry.Kind != RegistryFeature || contentRegistry.Name != "content_registry" ||
		contentRegistry.Flags != 0 {
		t.Fatalf("content_registry feature metadata = %+v", contentRegistry)
	}
	feature3D, err := RegistryGet(RegistryFeature, 0, uint32(cabi.Feature3D))
	if err != nil {
		t.Fatalf("RegistryGet(RegistryFeature, 3d): %v", err)
	}
	if feature3D.Name != "3d" || feature3D.Flags != 0 {
		t.Fatalf("3d feature metadata = %+v", feature3D)
	}
	capability, err := RegistryGet(RegistryCapability, 0, uint32(cabi.FeatureContentRegistry))
	if err != nil || capability.Kind != RegistryCapability || capability.Name != "content_registry" {
		t.Fatalf("RegistryGet(RegistryCapability, content_registry) = %+v, %v", capability, err)
	}

	// Domain metadata table matches the error-domain names.
	domains, err := RegistryCount(RegistryDomain, 0)
	if err != nil || domains != 17 {
		t.Fatalf("RegistryCount(RegistryDomain) = %d, %v; want 17", domains, err)
	}
	for id, want := range map[uint32]string{1: "abi", 11: "a11y", 17: "3d"} {
		meta, err := RegistryGet(RegistryDomain, 0, id)
		if err != nil {
			t.Fatalf("RegistryGet(RegistryDomain, %d): %v", id, err)
		}
		if meta.Kind != RegistryDomain || meta.ID != id || meta.Name != want {
			t.Fatalf("RegistryGet(RegistryDomain, %d) = %+v, want name %q", id, meta, want)
		}
	}
}

func TestRegistryInvalidArguments(t *testing.T) {
	_, err := RegistryCount(RegistryKind(0), 0)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_registry_count")
	_, err = RegistryCount(RegistryKind(999), 0)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_registry_count")

	_, err = RegistryCount(RegistryType, 1)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_count")
	_, err = RegistryCount(RegistryProperty, 999)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_count")
	_, err = RegistryCount(RegistryProperty, 26)
	if err != nil {
		t.Fatalf("RegistryCount(RegistryProperty, View3D): %v", err)
	}
	_, err = RegistryCount(RegistryDomain, 1)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_count")

	_, err = RegistryAt(RegistryKind(0), 0, 0)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_registry_at")
	_, err = RegistryGet(RegistryKind(999), 0, 1)
	requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_registry_get")

	typeCount, err := RegistryCount(RegistryType, 0)
	if err != nil {
		t.Fatalf("RegistryCount(RegistryType): %v", err)
	}
	_, err = RegistryAt(RegistryType, 0, typeCount)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_at")
	_, err = RegistryGet(RegistryType, 0, 0xffff)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_get")
	_, err = RegistryGet(RegistryProperty, cabi.TypeButton, 0)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_get")
	_, err = RegistryAt(RegistryProperty, cabi.TypeButton, 0xffff)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_at")
	_, err = RegistryGet(RegistryStyleProperty, 999, 1)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_get")
	_, err = RegistryGet(RegistryDomain, 0, 18)
	requireErrorStatusOp(t, err, StatusNotFound, "wy_registry_get")
}

func TestRegistryMetadataCopyIsolation(t *testing.T) {
	name := []byte("Button")
	description := []byte("native registry description")
	raw := cabi.Metadata{
		StructSize:  cabi.SizeofMetadata,
		Kind:        cabi.RegistryType,
		ID:          2,
		Owner:       0,
		Flags:       64,
		ValueKind:   cabi.ValueNone,
		EventClass:  ^uint32(0),
		BaseType:    1,
		Name:        cabi.Str{Len: uint32(len(name)), Flags: cabi.StrStatic, Data: &name[0]},
		Description: cabi.Str{Len: uint32(len(description)), Flags: cabi.StrStatic, Data: &description[0]},
		MinI64:      -7,
		MaxI64:      42,
	}
	got := registryMetadataFromC(raw)
	if got.Kind != RegistryType || got.ID != 2 || got.Owner != 0 || got.Flags != 64 ||
		got.ValueKind != KindNone || got.EventClass != ^uint32(0) || got.BaseType != 1 ||
		got.Name != "Button" || got.Description != "native registry description" ||
		got.MinI64 != -7 || got.MaxI64 != 42 {
		t.Fatalf("converted metadata = %+v", got)
	}
	for i := range name {
		name[i] = 'X'
	}
	for i := range description {
		description[i] = 'Y'
	}
	if got.Name != "Button" || got.Description != "native registry description" {
		t.Fatalf("returned metadata aliased native strings: %+v", got)
	}

	// A malformed borrowed string (nonzero length, nil data) is handled as
	// empty instead of dereferencing nil.
	empty := registryMetadataFromC(cabi.Metadata{
		Name:        cabi.Str{Len: 4},
		Description: cabi.Str{Len: 8},
	})
	if empty.Name != "" || empty.Description != "" {
		t.Fatalf("nil-data metadata strings = %q/%q, want empty", empty.Name, empty.Description)
	}
}
