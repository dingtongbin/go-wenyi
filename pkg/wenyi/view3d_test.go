// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"errors"
	"math"
	"strings"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func view3DTriangleMesh() MeshDesc {
	vertices := []Vertex{
		{Position: [3]float32{-1, -1, 0}, Normal: [3]float32{0, 0, 1}, UV: [2]float32{0, 0}},
		{Position: [3]float32{1, -1, 0}, Normal: [3]float32{0, 0, 1}, UV: [2]float32{1, 0}},
		{Position: [3]float32{0, 1, 0}, Normal: [3]float32{0, 0, 1}, UV: [2]float32{0.5, 1}},
	}
	return MeshDesc{Vertices: vertices, Indices: []uint32{0, 1, 2}}
}

func view3DCubeMesh() MeshDesc {
	faces := [][4][3]float32{
		{{-1, -1, 1}, {1, -1, 1}, {1, 1, 1}, {-1, 1, 1}},
		{{1, -1, -1}, {-1, -1, -1}, {-1, 1, -1}, {1, 1, -1}},
		{{1, -1, 1}, {1, -1, -1}, {1, 1, -1}, {1, 1, 1}},
		{{-1, -1, -1}, {-1, -1, 1}, {-1, 1, 1}, {-1, 1, -1}},
		{{-1, 1, 1}, {1, 1, 1}, {1, 1, -1}, {-1, 1, -1}},
		{{-1, -1, -1}, {1, -1, -1}, {1, -1, 1}, {-1, -1, 1}},
	}
	normals := [][3]float32{
		{0, 0, 1}, {0, 0, -1}, {1, 0, 0}, {-1, 0, 0}, {0, 1, 0}, {0, -1, 0},
	}
	uvs := [4][2]float32{{0, 1}, {1, 1}, {1, 0}, {0, 0}}
	var vertices []Vertex
	var indices []uint32
	for faceIndex, face := range faces {
		base := uint32(len(vertices))
		for corner := 0; corner < 4; corner++ {
			vertices = append(vertices, Vertex{
				Position: [3]float32{
					face[corner][0] * 0.65,
					face[corner][1] * 0.65,
					face[corner][2] * 0.65,
				},
				Normal: normals[faceIndex],
				UV:     uvs[corner],
			})
		}
		indices = append(indices, base, base+1, base+2, base, base+2, base+3)
	}
	return MeshDesc{Vertices: vertices, Indices: indices}
}

func view3DRotationTransform(rotY, rotX, scale float32) [16]float32 {
	const pi = 3.14159265358979323846
	cy := float32(math.Cos(float64(rotY) * pi / 180))
	sy := float32(math.Sin(float64(rotY) * pi / 180))
	cx := float32(math.Cos(float64(rotX) * pi / 180))
	sx := float32(math.Sin(float64(rotX) * pi / 180))
	ry := [16]float32{cy, 0, -sy, 0, 0, 1, 0, 0, sy, 0, cy, 0, 0, 0, 0, 1}
	rx := [16]float32{1, 0, 0, 0, 0, cx, sx, 0, 0, -sx, cx, 0, 0, 0, 0, 1}
	var out [16]float32
	for column := 0; column < 4; column++ {
		for row := 0; row < 4; row++ {
			var value float32
			for k := 0; k < 4; k++ {
				value += ry[k*4+row] * rx[column*4+k]
			}
			out[column*4+row] = value * scale
		}
	}
	out[15] = 1
	return out
}

func requireView3DCameraEqual(t *testing.T, got, want Camera) {
	t.Helper()
	if got.Projection != want.Projection || got.Position != want.Position || got.Target != want.Target ||
		got.Up != want.Up || got.FovYDegrees != want.FovYDegrees || got.OrthoHeight != want.OrthoHeight ||
		got.NearZ != want.NearZ || got.FarZ != want.FarZ {
		t.Fatalf("camera = %+v, want %+v", got, want)
	}
}

func TestView3DConstantsAndDefaults(t *testing.T) {
	if TypeView3D != 26 || cabi.TypeView3D != 26 {
		t.Fatalf("View3D type = %d/%d, want 26", TypeView3D, cabi.TypeView3D)
	}
	if EventClass3D != 16 || EventClassMedia != 19 {
		t.Fatalf("event classes 3D=%d media=%d, want 16/19", EventClass3D, EventClassMedia)
	}
	props := []struct {
		name string
		got  Property
		want uint32
	}{
		{"PropCamera", PropCamera, 0x0C01},
		{"PropInstance", PropInstance, 0x0C05},
		{"PropPicking", PropPicking, 0x0C08},
		{"PropClearColor", PropClearColor, 0x0C0B},
		{"PropMSAA", PropMSAA, 0x0C0C},
		{"PropDepth", PropDepth, 0x0C0D},
		{"PropRenderScale", PropRenderScale, 0x0C0E},
		{"PropContinuous", PropContinuous, 0x0C0F},
		{"PropInstanceCount", PropInstanceCount, 0x0C10},
		{"PropView3DCamera", PropView3DCamera, 0x0C01},
		{"PropView3DInstance", PropView3DInstance, 0x0C05},
		{"PropView3DInstanceCount", PropView3DInstanceCount, 0x0C10},
	}
	for _, tc := range props {
		if uint32(tc.got) != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, uint32(tc.got), tc.want)
		}
	}
	actions := []struct {
		name string
		got  Action
		want uint32
	}{
		{"ActionCameraSet", ActionCameraSet, 0x0301},
		{"ActionTransformSet", ActionTransformSet, 0x0302},
		{"ActionPickAt", ActionPickAt, 0x0305},
		{"ActionInstanceAdd", ActionInstanceAdd, 0x0306},
		{"ActionInstanceRemove", ActionInstanceRemove, 0x0307},
		{"ActionInstanceClear", ActionInstanceClear, 0x0308},
		{"ActionRepaint", ActionRepaint, 0x0309},
		{"ActionView3DCameraSet", ActionView3DCameraSet, 0x0301},
		{"ActionView3DRepaint", ActionView3DRepaint, 0x0309},
	}
	for _, tc := range actions {
		if uint32(tc.got) != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, uint32(tc.got), tc.want)
		}
	}
	events := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"EventCameraChanged", EventCameraChanged, 0x0601},
		{"EventTransformChanged", EventTransformChanged, 0x0602},
		{"EventPicked", EventPicked, 0x0603},
		{"EventView3DCameraChanged", EventView3DCameraChanged, 0x0601},
		{"EventView3DTransformChanged", EventView3DTransformChanged, 0x0602},
		{"EventView3DPicked", EventView3DPicked, 0x0603},
		{"EventMediaStateChanged", EventMediaStateChanged, 0x0801},
		{"EventMediaMetadataChanged", EventMediaMetadataChanged, 0x0802},
		{"EventMediaPositionChanged", EventMediaPositionChanged, 0x0803},
		{"EventMediaEnded", EventMediaEnded, 0x0804},
		{"EventMediaError", EventMediaError, 0x0805},
		{"EventMediaBuffering", EventMediaBuffering, 0x0806},
		{"EventMediaBackendUnavailable", EventMediaBackendUnavailable, 0x0807},
	}
	for _, tc := range events {
		if tc.got != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, tc.got, tc.want)
		}
	}
	queries := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"QueryRayPick", QueryRayPick, 0x0701},
		{"QueryCamera", QueryCamera, 0x0702},
		{"QueryViewBounds", QueryViewBounds, 0x0703},
		{"Query3DCaps", Query3DCaps, 0x0705},
	}
	for _, tc := range queries {
		if tc.got != tc.want {
			t.Errorf("%s = 0x%x, want 0x%x", tc.name, tc.got, tc.want)
		}
	}
	if View3DValueTypeCamera != 0x33564341 || View3DValueTypeTransform != 0x33565452 ||
		View3DPickHit != 1 {
		t.Fatalf("View3D value/pick constants = %#x/%#x/%#x",
			View3DValueTypeCamera, View3DValueTypeTransform, View3DPickHit)
	}
	if View3DVersionMajor != 1 || View3DVersionMinor != 0 || View3DVersionPatch != 0 ||
		View3DVersionPacked != 0x010000 {
		t.Fatalf("View3D version constants = %d.%d.%d packed=%#x",
			View3DVersionMajor, View3DVersionMinor, View3DVersionPatch, View3DVersionPacked)
	}
	if View3DCapabilityMesh != 1<<0 || View3DCapabilityMaterial != 1<<1 ||
		View3DCapabilityTexture != 1<<2 || View3DCapabilityInstance != 1<<3 ||
		View3DCapabilityView3D != 1<<4 || View3DCapabilityCamera != 1<<5 ||
		View3DCapabilityRayPick != 1<<6 {
		t.Fatal("View3D resource capability constants do not mirror WY3D_CAPABILITY_*")
	}
	if View3DCapView3DComponent != 1<<0 || View3DCapRayPick != 1<<8 ||
		View3DCapMultiWindow != 1<<10 {
		t.Fatal("View3D component capability constants do not mirror WY_VIEW3D_CAP_*")
	}

	major, minor, patch, err := View3DVersion()
	if err != nil || major != 1 || minor != 0 || patch != 0 {
		t.Fatalf("View3DVersion = %d.%d.%d, %v", major, minor, patch, err)
	}
	caps, err := View3DCapabilities()
	if err != nil {
		t.Fatalf("View3DCapabilities: %v", err)
	}
	if caps&(View3DCapabilityMesh|View3DCapabilityMaterial|View3DCapabilityTexture|
		View3DCapabilityInstance|View3DCapabilityView3D|View3DCapabilityCamera|
		View3DCapabilityRayPick) != caps {
		t.Fatalf("View3DCapabilities = %#x, want implemented resource bits", caps)
	}

	camera := DefaultCamera()
	if camera.Projection != ProjectionPerspective || camera.Position != [3]float32{0, 0, 3} ||
		camera.Target != [3]float32{0, 0, 0} || camera.Up != [3]float32{0, 1, 0} ||
		camera.FovYDegrees != 45 || camera.OrthoHeight != 2 || camera.NearZ != 0.1 || camera.FarZ != 100 {
		t.Fatalf("DefaultCamera = %+v", camera)
	}
	if camera.Projection.String() != "perspective" || ProjectionOrthographic.String() != "orthographic" ||
		MaterialUnlit.String() != "unlit" || MaterialLambert.String() != "lambert" ||
		Projection(9).String() != "projection" || MaterialModel(9).String() != "material" {
		t.Fatal("projection/material model string names are not stable")
	}
	material := DefaultMaterialDesc()
	if material.Model != MaterialUnlit || material.BaseColor != RGBA(255, 255, 255, 255) ||
		material.BaseTexture != 0 || !material.CullBackfaces {
		t.Fatalf("DefaultMaterialDesc = %+v", material)
	}
	instance := DefaultInstanceDesc()
	identity := [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1}
	if instance.Mesh != 0 || instance.Material != 0 || instance.Transform != identity {
		t.Fatalf("DefaultInstanceDesc = %+v", instance)
	}
	viewDesc := DefaultView3DDesc()
	if viewDesc.Camera != camera || viewDesc.ClearColor != RGBA(0, 0, 0, 0) ||
		viewDesc.MSAA != 4 || !viewDesc.Depth || viewDesc.Continuous || viewDesc.RenderScale != 1 {
		t.Fatalf("DefaultView3DDesc = %+v", viewDesc)
	}

	// The bound native initializers match the Go defaults exactly.
	app := newHeadlessTestApp(t)
	var rawCamera cabi.Camera
	app.api.View3DCameraInit(&rawCamera)
	if rawCamera.StructSize != cabi.SizeofCamera ||
		cameraFromC(rawCamera) != camera {
		t.Fatalf("wy3d_camera_init = %+v, want %+v", cameraFromC(rawCamera), camera)
	}
	var rawMaterial cabi.MaterialDesc
	app.api.View3DMaterialDescInit(&rawMaterial)
	if rawMaterial.StructSize != cabi.SizeofMaterialDesc ||
		rawMaterial.Model != int32(material.Model) ||
		rawMaterial.BaseColor != material.BaseColor.toC() ||
		rawMaterial.BaseTexture != material.BaseTexture ||
		(rawMaterial.CullBackfaces != 0) != material.CullBackfaces {
		t.Fatalf("wy3d_material_desc_init = %+v, want %+v", rawMaterial, material)
	}
	var rawInstance cabi.InstanceDesc
	app.api.View3DInstanceDescInit(&rawInstance)
	if rawInstance.StructSize != cabi.SizeofInstanceDesc || rawInstance.Transform != identity {
		t.Fatalf("wy3d_instance_desc_init = %+v", rawInstance)
	}
	// The exported legacy-safe wy3d_view3d_desc_init symbol initializes only
	// the historical 376-byte layout and never reads struct_size or writes
	// trailing memory; current Go callers build the 396-byte layout explicitly.
	const legacyView3DSize = 376
	var rawViewStorage [int(unsafe.Sizeof(cabi.View3DDesc{})) + 32]byte
	for index := range rawViewStorage {
		rawViewStorage[index] = 0xAB
	}
	app.api.View3DView3DDescInit((*cabi.View3DDesc)(unsafe.Pointer(&rawViewStorage[0])))
	if got := *(*uint32)(unsafe.Pointer(&rawViewStorage[0])); got != legacyView3DSize {
		t.Fatalf("legacy wy3d_view3d_desc_init struct_size = %d, want %d", got, legacyView3DSize)
	}
	for index := legacyView3DSize; index < len(rawViewStorage); index++ {
		if rawViewStorage[index] != 0xAB {
			t.Fatalf("legacy wy3d_view3d_desc_init wrote byte %d = %#x, want untouched 0xAB",
				index, rawViewStorage[index])
		}
	}
	legacyStyle := (*cabi.Style)(unsafe.Pointer(&rawViewStorage[4]))
	if legacyStyle.StructSize != 300 || legacyStyle.Width.Kind != cabi.LengthAuto ||
		legacyStyle.Opacity != 1 || legacyStyle.Transform != [6]float32{1, 0, 0, 1, 0, 0} {
		t.Fatalf("legacy wy3d_view3d_desc_init style = %+v", *legacyStyle)
	}
	legacyCamera := (*cabi.Camera)(unsafe.Pointer(&rawViewStorage[304]))
	if legacyCamera.StructSize != cabi.SizeofCamera ||
		cameraFromC(*legacyCamera) != camera {
		t.Fatalf("legacy wy3d_view3d_desc_init camera = %+v", cameraFromC(*legacyCamera))
	}
	legacyClear := (*cabi.Color)(unsafe.Pointer(&rawViewStorage[364]))
	if *legacyClear != (cabi.Color{}) || rawViewStorage[368] != 4 || rawViewStorage[369] != 1 ||
		rawViewStorage[370] != 0 || *(*float32)(unsafe.Pointer(&rawViewStorage[372])) != 1 {
		t.Fatalf("legacy wy3d_view3d_desc_init fields = clear %+v msaa %d depth %d continuous %d scale %v",
			*legacyClear, rawViewStorage[368], rawViewStorage[369], rawViewStorage[370],
			*(*float32)(unsafe.Pointer(&rawViewStorage[372])))
	}
	if cabi.SizeofView3DDesc != 396 || cabi.SizeofStyle != 320 || viewDesc.Style.toC().StructSize != 320 {
		t.Fatalf("current View3D descriptor layout = %d/style %d, want 396/320",
			cabi.SizeofView3DDesc, cabi.SizeofStyle)
	}
	var rawMesh cabi.MeshDesc
	app.api.View3DMeshDescInit(&rawMesh)
	if rawMesh.StructSize != cabi.SizeofMeshDesc || rawMesh.Vertices != nil ||
		rawMesh.VertexCount != 0 || rawMesh.Indices != nil || rawMesh.IndexCount != 0 {
		t.Fatalf("wy3d_mesh_desc_init = %+v", rawMesh)
	}
}

func TestView3DResourceLifecycleAndValidation(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	var nilApp *App
	if _, err := nilApp.NewMesh(view3DTriangleMesh()); err == nil {
		t.Fatal("nil App.NewMesh should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewMesh")
	}
	if _, err := app.NewMesh(MeshDesc{}); err == nil {
		t.Fatal("empty MeshDesc should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewMesh")
	}
	badVertices := view3DTriangleMesh()
	badVertices.Vertices[1].Position[0] = float32(math.NaN())
	if _, err := app.NewMesh(badVertices); err == nil {
		t.Fatal("NaN vertex should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewMesh")
	}
	badIndices := view3DTriangleMesh()
	badIndices.Indices = []uint32{0, 1, 3}
	if _, err := app.NewMesh(badIndices); err == nil {
		t.Fatal("out-of-range index should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewMesh")
	}
	badIndexCount := view3DTriangleMesh()
	badIndexCount.Indices = []uint32{0, 1}
	if _, err := app.NewMesh(badIndexCount); err == nil {
		t.Fatal("non-triangle index count should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewMesh")
	}

	mesh, err := app.NewMesh(view3DTriangleMesh())
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	if !mesh.Valid() || mesh.Handle() == 0 {
		t.Fatalf("mesh valid=%v handle=%d", mesh.Valid(), mesh.Handle())
	}
	if err := mesh.Validate(); err != nil {
		t.Fatalf("Mesh.Validate: %v", err)
	}

	badModel := DefaultMaterialDesc()
	badModel.Model = MaterialModel(9)
	if _, err := app.NewMaterial(badModel); err == nil {
		t.Fatal("invalid material model should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewMaterial")
	}
	badTexture := DefaultMaterialDesc()
	badTexture.BaseTexture = 0xDEADBEEF
	if _, err := app.NewMaterial(badTexture); err == nil {
		t.Fatal("stale base texture should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewMaterial")
	}
	material, err := app.NewMaterial(MaterialDesc{
		Model:         MaterialLambert,
		BaseColor:     RGB(235, 128, 48),
		CullBackfaces: false,
	})
	if err != nil {
		t.Fatalf("NewMaterial: %v", err)
	}
	if !material.Valid() || material.Handle() == 0 {
		t.Fatalf("material valid=%v handle=%d", material.Valid(), material.Handle())
	}
	if err := material.Validate(); err != nil {
		t.Fatalf("Material.Validate: %v", err)
	}

	if _, err := app.NewInstance(InstanceDesc{Mesh: mesh.Handle()}); err == nil {
		t.Fatal("instance without material should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewInstance")
	}
	if _, err := app.NewInstance(InstanceDesc{Mesh: 0xDEADBEEF, Material: material.Handle()}); err == nil {
		t.Fatal("instance with stale mesh should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewInstance")
	}
	badTransform := DefaultInstanceDesc()
	badTransform.Transform[0] = float32(math.Inf(1))
	if _, err := app.NewInstance(InstanceDesc{
		Mesh: mesh.Handle(), Material: material.Handle(), Transform: badTransform.Transform,
	}); err == nil {
		t.Fatal("non-finite instance transform should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "App.NewInstance")
	}
	instance, err := app.NewInstance(InstanceDesc{
		Mesh:      mesh.Handle(),
		Material:  material.Handle(),
		Transform: view3DRotationTransform(20, -10, 1),
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	if !instance.Valid() || instance.Handle() == 0 {
		t.Fatalf("instance valid=%v handle=%d", instance.Valid(), instance.Handle())
	}
	if err := instance.Validate(); err != nil {
		t.Fatalf("Instance.Validate: %v", err)
	}
	gotTransform, err := instance.Transform()
	if err != nil || gotTransform != view3DRotationTransform(20, -10, 1) {
		t.Fatalf("Instance.Transform = %v, %v", gotTransform, err)
	}
	updated := [16]float32{2, 0, 0, 0, 0, 2, 0, 0, 0, 0, 2, 0, 0.25, 0.5, 0.75, 1}
	if err := instance.SetTransform(updated); err != nil {
		t.Fatalf("Instance.SetTransform: %v", err)
	}
	if got, err := instance.Transform(); err != nil || got != updated {
		t.Fatalf("transform after set = %v, %v", got, err)
	}
	nanTransform := updated
	nanTransform[5] = float32(math.NaN())
	if err := instance.SetTransform(nanTransform); err == nil {
		t.Fatal("NaN transform should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Instance.SetTransform")
	}
	if got, err := instance.Transform(); err != nil || got != updated {
		t.Fatalf("failed transform mutated instance: %v, %v", got, err)
	}

	// Off-owner-thread calls fail with StatusWrongThread and leave resources live.
	runOffThread := func(call func() error) error {
		ch := make(chan error, 1)
		go func() { ch <- call() }()
		return <-ch
	}
	requireErrorStatusOp(t, runOffThread(func() error {
		_, err := app.NewMesh(view3DTriangleMesh())
		return err
	}), StatusWrongThread, "App.NewMesh")
	requireErrorStatusOp(t, runOffThread(mesh.Validate), StatusWrongThread, "Mesh.Validate")
	requireErrorStatusOp(t, runOffThread(mesh.Destroy), StatusWrongThread, "Mesh.Destroy")
	requireErrorStatusOp(t, runOffThread(material.Destroy), StatusWrongThread, "Material.Destroy")
	requireErrorStatusOp(t, runOffThread(func() error {
		return instance.SetTransform(updated)
	}), StatusWrongThread, "Instance.SetTransform")
	requireErrorStatusOp(t, runOffThread(func() error {
		_, err := instance.Transform()
		return err
	}), StatusWrongThread, "Instance.Transform")
	if !mesh.Valid() || !material.Valid() || !instance.Valid() {
		t.Fatal("wrong-thread calls invalidated resources")
	}

	// Destroying an instance invalidates only its wrapper; raw stale handles fail
	// native creation.
	oldInstanceHandle := instance.Handle()
	if err := instance.Destroy(); err != nil {
		t.Fatalf("Instance.Destroy: %v", err)
	}
	if instance.Valid() || instance.Handle() != 0 {
		t.Fatalf("destroyed instance valid=%v handle=%d", instance.Valid(), instance.Handle())
	}
	requireErrorStatusOp(t, instance.Validate(), StatusInvalidHandle, "Instance.Validate")
	requireErrorStatusOp(t, instance.SetTransform(updated), StatusInvalidHandle, "Instance.SetTransform")
	if _, err := instance.Transform(); err == nil {
		t.Fatal("destroyed Instance.Transform should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Instance.Transform")
	}
	if err := instance.Destroy(); err != nil {
		t.Fatalf("second Instance.Destroy: %v", err)
	}
	if oldInstanceHandle == 0 {
		t.Fatal("instance handle was zero")
	}

	// Destroying a referenced mesh lets the existing instance stay live while
	// new instances or stale handles fail.
	if err := mesh.Destroy(); err != nil {
		t.Fatalf("Mesh.Destroy: %v", err)
	}
	if mesh.Valid() || mesh.Handle() != 0 {
		t.Fatalf("destroyed mesh valid=%v handle=%d", mesh.Valid(), mesh.Handle())
	}
	requireErrorStatusOp(t, mesh.Validate(), StatusInvalidHandle, "Mesh.Validate")
	if err := mesh.Destroy(); err != nil {
		t.Fatalf("second Mesh.Destroy: %v", err)
	}
	liveWithDeadMesh, err := app.NewInstance(InstanceDesc{
		Mesh: mesh.Handle(), Material: material.Handle(), Transform: DefaultInstanceDesc().Transform,
	})
	if err == nil || liveWithDeadMesh != nil {
		t.Fatal("NewInstance with destroyed mesh wrapper should fail")
	}
	requireErrorStatusOp(t, err, StatusInvalidHandle, "App.NewInstance")

	mesh2, err := app.NewMesh(view3DTriangleMesh())
	if err != nil {
		t.Fatalf("second NewMesh: %v", err)
	}
	instance2, err := app.NewInstance(InstanceDesc{
		Mesh: mesh2.Handle(), Material: material.Handle(), Transform: DefaultInstanceDesc().Transform,
	})
	if err != nil {
		t.Fatalf("second NewInstance: %v", err)
	}
	if err := mesh2.Destroy(); err != nil {
		t.Fatalf("destroy referenced mesh: %v", err)
	}
	if err := instance2.Validate(); err != nil {
		t.Fatalf("instance referencing destroyed mesh should remain valid: %v", err)
	}

	if err := material.Destroy(); err != nil {
		t.Fatalf("Material.Destroy: %v", err)
	}
	if material.Valid() || material.Handle() != 0 {
		t.Fatalf("destroyed material valid=%v handle=%d", material.Valid(), material.Handle())
	}
	requireErrorStatusOp(t, material.Validate(), StatusInvalidHandle, "Material.Validate")
	if err := material.Destroy(); err != nil {
		t.Fatalf("second Material.Destroy: %v", err)
	}

	// A foreign App's live instance handle is rejected by the native context.
	app2 := newHeadlessTestApp(t)
	_ = newHeadlessTestWindow(t, app2)
	meshOther, err := app2.NewMesh(view3DTriangleMesh())
	if err != nil {
		t.Fatalf("other NewMesh: %v", err)
	}
	materialOther, err := app2.NewMaterial(DefaultMaterialDesc())
	if err != nil {
		t.Fatalf("other NewMaterial: %v", err)
	}
	instanceOther, err := app2.NewInstance(InstanceDesc{
		Mesh: meshOther.Handle(), Material: materialOther.Handle(), Transform: DefaultInstanceDesc().Transform,
	})
	if err != nil {
		t.Fatalf("other NewInstance: %v", err)
	}
	view, err := NewView3DE(root, NewStyle().Width(100).Height(100))
	if err != nil {
		t.Fatalf("NewView3DE: %v", err)
	}
	if err := view.AddInstance(instanceOther); err == nil {
		t.Fatal("foreign instance should be rejected")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.AddInstanceHandle")
	}
	if err := instance2.Destroy(); err != nil {
		t.Fatalf("destroy instance2: %v", err)
	}
	if err := view.Destroy(); err != nil {
		t.Fatalf("destroy view: %v", err)
	}

	// App.Close invalidates remaining wrappers; their Destroy is a safe no-op.
	meshClosed, err := app.NewMesh(view3DTriangleMesh())
	if err != nil {
		t.Fatalf("NewMesh before close: %v", err)
	}
	app.Close()
	if meshClosed.Valid() || meshClosed.Handle() != 0 {
		t.Fatalf("post-close mesh valid=%v handle=%d", meshClosed.Valid(), meshClosed.Handle())
	}
	requireErrorStatusOp(t, meshClosed.Validate(), StatusInvalidHandle, "Mesh.Validate")
	if err := meshClosed.Destroy(); err != nil {
		t.Fatalf("post-close Mesh.Destroy: %v", err)
	}
	if instance2.Valid() || instance2.Handle() != 0 {
		t.Fatal("instance should be invalid after App.Close")
	}
	requireErrorStatusOp(t, instance2.SetTransform(updated), StatusInvalidHandle, "Instance.SetTransform")

	var nilMesh *Mesh
	var nilMaterial *Material
	var nilInstance *Instance
	if nilMesh.Valid() || nilMesh.Handle() != 0 || nilMaterial.Valid() || nilMaterial.Handle() != 0 ||
		nilInstance.Valid() || nilInstance.Handle() != 0 {
		t.Fatal("nil resource accessors returned live values")
	}
	if err := nilMesh.Destroy(); err != nil {
		t.Fatalf("nil Mesh.Destroy: %v", err)
	}
	requireStatus(t, nilMaterial.Destroy(), StatusOK)
	requireStatus(t, nilInstance.Destroy(), StatusOK)
	requireErrorStatusOp(t, nilMesh.Validate(), StatusInvalidHandle, "Mesh.Validate")
	requireErrorStatusOp(t, nilMaterial.Validate(), StatusInvalidHandle, "Material.Validate")
	requireErrorStatusOp(t, nilInstance.Validate(), StatusInvalidHandle, "Instance.Validate")
	// Nil Element wrappers return structured errors.
	var nilView *Element
	requireErrorStatusOp(t, nilView.AddInstance(nil), StatusInvalidHandle, "Element.AddInstance")
}

func TestView3DPropertiesEventsPickAndRender(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	if err := root.SetStyle(NewStyle().Background(RGB(6, 8, 12))); err != nil {
		t.Fatalf("root SetStyle: %v", err)
	}
	view, err := NewView3DE(root, NewStyle().
		Absolute().Left(0).Top(0).Width(320).Height(240))
	if err != nil {
		t.Fatalf("NewView3DE: %v", err)
	}
	if view.TypeID() != cabi.TypeView3D || view.TypeID() != 26 {
		t.Fatalf("View3D type id = %d, want 26", view.TypeID())
	}
	// Empty desc with zero style uses defaults only after explicit setup; use
	// NewView3D (non-error helper) nil-parent error recording.
	if bad := NewView3D(nil, NewStyle()); bad == nil || bad.Err() == nil {
		t.Fatal("NewView3D(nil) should record an error")
	} else {
		requireStatus(t, bad.Err(), StatusInvalidHandle)
	}
	if got, err := view.Camera(); err != nil {
		t.Fatalf("Camera: %v", err)
	} else {
		requireView3DCameraEqual(t, got, DefaultCamera())
	}
	if color, err := view.ClearColor(); err != nil || color != (Color{}) {
		t.Fatalf("ClearColor = %v, %v", color, err)
	}
	if msaa, err := view.MSAA(); err != nil || msaa != 4 {
		t.Fatalf("MSAA = %d, %v", msaa, err)
	}
	if depth, err := view.Depth(); err != nil || !depth {
		t.Fatalf("Depth = %v, %v", depth, err)
	}
	if picking, err := view.Picking(); err != nil || !picking {
		t.Fatalf("Picking = %v, %v", picking, err)
	}
	if scale, err := view.RenderScale(); err != nil || scale != 1 {
		t.Fatalf("RenderScale = %v, %v", scale, err)
	}
	if continuous, err := view.Continuous(); err != nil || continuous {
		t.Fatalf("Continuous = %v, %v", continuous, err)
	}
	if count, err := view.InstanceCount(); err != nil || count != 0 {
		t.Fatalf("InstanceCount = %d, %v", count, err)
	}
	if last, err := view.LastInstance(); err != nil || last != 0 {
		t.Fatalf("LastInstance = %d, %v", last, err)
	}
	if caps, err := view.View3DCaps(); err != nil {
		t.Fatalf("View3DCaps: %v", err)
	} else if caps&(View3DCapView3DComponent|View3DCapRayPick|View3DCapCamera) == 0 ||
		caps&View3DCapTransformAnimation != 0 || caps&View3DCapPBRMaterial != 0 {
		t.Fatalf("View3DCaps = %#x", caps)
	}

	// Property validation errors leave previous values intact.
	requireErrorStatusOp(t, view.SetMSAA(2), StatusInvalidArgument, "Element.SetMSAA")
	if msaa, _ := view.MSAA(); msaa != 4 {
		t.Fatalf("MSAA after invalid set = %d", msaa)
	}
	requireErrorStatusOp(t, view.SetRenderScale(0), StatusInvalidArgument, "Element.SetRenderScale")
	requireErrorStatusOp(t, view.SetRenderScale(float32(math.NaN())), StatusInvalidArgument, "Element.SetRenderScale")
	badCamera := DefaultCamera()
	badCamera.FovYDegrees = 0
	requireErrorStatusOp(t, view.SetCamera(badCamera), StatusInvalidArgument, "Element.SetCamera")
	requireStatus(t, view.SetMSAA(1), StatusOK)
	requireStatus(t, view.SetMSAA(4), StatusOK)
	requireStatus(t, view.SetDepth(false), StatusOK)
	if depth, _ := view.Depth(); depth {
		t.Fatal("Depth after false = true")
	}
	requireStatus(t, view.SetDepth(true), StatusOK)
	requireStatus(t, view.SetRenderScale(1.5), StatusOK)
	if scale, _ := view.RenderScale(); scale != 1.5 {
		t.Fatalf("RenderScale = %v, want 1.5", scale)
	}
	requireStatus(t, view.SetContinuous(true), StatusOK)
	if continuous, _ := view.Continuous(); !continuous {
		t.Fatal("Continuous after true = false")
	}
	requireStatus(t, view.SetContinuous(false), StatusOK)
	requireStatus(t, view.SetPicking(false), StatusOK)
	if picking, _ := view.Picking(); picking {
		t.Fatal("Picking after false = true")
	}
	requireStatus(t, view.SetPicking(true), StatusOK)

	cameraEvents, transformEvents, pickEvents := 0, 0, 0
	var lastTransform uint64
	var lastPickInstance uint64
	lastPickIndex := -99
	cameraSub, err := view.OnView3DCameraChanged(func() { cameraEvents++ })
	if err != nil {
		t.Fatalf("OnView3DCameraChanged: %v", err)
	}
	defer cameraSub.Close()
	transformSub, err := view.OnView3DTransformChanged(func(instance uint64) {
		transformEvents++
		lastTransform = instance
	})
	if err != nil {
		t.Fatalf("OnView3DTransformChanged: %v", err)
	}
	defer transformSub.Close()
	pickSub, err := view.OnView3DPicked(func(instance uint64, index int) {
		pickEvents++
		lastPickInstance = instance
		lastPickIndex = index
	})
	if err != nil {
		t.Fatalf("OnView3DPicked: %v", err)
	}
	defer pickSub.Close()
	if _, err := view.OnView3DCameraChanged(nil); err == nil {
		t.Fatal("nil camera callback should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnView3DCameraChanged")
	}
	if _, err := view.OnView3DTransformChanged(nil); err == nil {
		t.Fatal("nil transform callback should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnView3DTransformChanged")
	}
	if _, err := view.OnView3DPicked(nil); err == nil {
		t.Fatal("nil picked callback should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnView3DPicked")
	}

	camera := DefaultCamera()
	camera.Position = [3]float32{0, 0.25, 3.2}
	camera.FovYDegrees = 42
	if err := view.SetCamera(camera); err != nil {
		t.Fatalf("SetCamera: %v", err)
	}
	if cameraEvents != 1 {
		t.Fatalf("camera changed events = %d, want 1", cameraEvents)
	}
	if got, err := view.Camera(); err != nil {
		t.Fatalf("Camera: %v", err)
	} else {
		requireView3DCameraEqual(t, got, camera)
	}
	if got, err := view.QueryCamera(); err != nil {
		t.Fatalf("QueryCamera: %v", err)
	} else {
		requireView3DCameraEqual(t, got, camera)
	}
	if err := view.SetProjection(ProjectionOrthographic); err != nil {
		t.Fatalf("SetProjection: %v", err)
	}
	if projection, _ := view.Projection(); projection != ProjectionOrthographic || cameraEvents != 2 {
		t.Fatalf("projection = %v events=%d", projection, cameraEvents)
	}
	if err := view.SetProjection(ProjectionPerspective); err != nil {
		t.Fatalf("SetProjection back: %v", err)
	}

	if err := view.SetClearColor(RGBA(10, 34, 68, 255)); err != nil {
		t.Fatalf("SetClearColor: %v", err)
	}
	if color, err := view.ClearColor(); err != nil || color != RGBA(10, 34, 68, 255) {
		t.Fatalf("ClearColor = %v, %v", color, err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	layout, err := view.Layout()
	if err != nil {
		t.Fatalf("view.Layout: %v", err)
	}
	if bounds, err := view.ViewBounds(); err != nil {
		t.Fatalf("ViewBounds: %v", err)
	} else if bounds != layout {
		t.Fatalf("ViewBounds = %+v, layout = %+v", bounds, layout)
	}
	snap, err := window.TreeSnapshot()
	if err != nil {
		t.Fatalf("TreeSnapshot: %v", err)
	}
	node := snap.FindByID(view.Handle())
	if node == nil || node.Kind != "view3d" || node.TypeID != 26 {
		t.Fatalf("View3D tree node = %+v", node)
	}
	if tree, err := window.DumpTree(); err != nil {
		t.Fatalf("DumpTree: %v", err)
	} else if !strings.Contains(tree, `"kind":"view3d"`) {
		t.Fatalf("DumpTree missing view3d node kind: %s", tree)
	}

	mesh, err := app.NewMesh(view3DCubeMesh())
	if err != nil {
		t.Fatalf("NewMesh: %v", err)
	}
	defer mesh.Destroy()
	material, err := app.NewMaterial(MaterialDesc{
		Model:         MaterialLambert,
		BaseColor:     RGBA(235, 128, 48, 255),
		CullBackfaces: false,
	})
	if err != nil {
		t.Fatalf("NewMaterial: %v", err)
	}
	defer material.Destroy()
	instance, err := app.NewInstance(InstanceDesc{
		Mesh:      mesh.Handle(),
		Material:  material.Handle(),
		Transform: view3DRotationTransform(32, -20, 1.25),
	})
	if err != nil {
		t.Fatalf("NewInstance: %v", err)
	}
	if err := view.AddInstance(instance); err != nil {
		t.Fatalf("AddInstance: %v", err)
	}
	if count, err := view.InstanceCount(); err != nil || count != 1 {
		t.Fatalf("InstanceCount = %d, %v", count, err)
	}
	if last, err := view.LastInstance(); err != nil || last != instance.Handle() {
		t.Fatalf("LastInstance = %d, %v, want %d", last, err, instance.Handle())
	}
	updatedTransform := view3DRotationTransform(10, 5, 1.2)
	if err := view.SetInstanceTransform(instance, updatedTransform); err != nil {
		t.Fatalf("SetInstanceTransform: %v", err)
	}
	if transformEvents != 1 || lastTransform != instance.Handle() {
		t.Fatalf("transform events=%d last=%d, want 1/%d", transformEvents, lastTransform, instance.Handle())
	}
	if err := view.SetInstanceTransform(instance, [16]float32{float32(math.NaN())}); err == nil {
		t.Fatal("NaN view transform should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.SetInstanceTransform")
	}
	if err := view.Repaint(); err != nil {
		t.Fatalf("Repaint: %v", err)
	}

	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit render: %v", err)
	}
	img, err := window.CaptureImage()
	if err != nil {
		t.Fatalf("CaptureImage: %v", err)
	}
	pixels, width, height, stride := img.Data()
	_ = img.Close()
	if width != 800 || height != 600 || len(pixels) < stride*height {
		t.Fatalf("capture size = %dx%d stride=%d bytes=%d", width, height, stride, len(pixels))
	}
	clear := RGB(10, 34, 68)
	corner := capturedRGBAAt(pixels, stride, 3, 3)
	if colorDistance(corner, clear) > 1 {
		t.Fatalf("corner pixel = %v, want view clear color %v", corner, clear)
	}
	center := capturedRGBAAt(pixels, stride, 160, 120)
	if colorDistance(center, clear) <= 25 {
		t.Fatalf("center pixel %v did not render the mesh over clear %v", center, clear)
	}
	covered := 0
	for y := 0; y < 240; y++ {
		for x := 0; x < 320; x++ {
			if colorDistance(capturedRGBAAt(pixels, stride, x, y), clear) > 0 {
				covered++
			}
		}
	}
	if covered < 4000 {
		t.Fatalf("rendered View3D mesh covered only %d pixels, want >= 4000", covered)
	}

	pick, err := view.PickAt(160, 120)
	if err != nil {
		t.Fatalf("PickAt: %v", err)
	}
	if !pick.Hit || pick.Flags&View3DPickHit == 0 || pick.Instance != instance.Handle() ||
		pick.InstanceIndex != 0 || pick.InstanceID != 1 || pick.Depth < 0 || pick.Depth > 1 ||
		pick.Distance <= 1 || pick.Distance >= 10 {
		t.Fatalf("center pick = %+v", pick)
	}
	if pickEvents != 0 {
		t.Fatalf("read-only PickAt emitted %d picked events, want 0", pickEvents)
	}
	miss, err := view.PickAt(2, 2)
	if err != nil {
		t.Fatalf("PickAt miss: %v", err)
	}
	if miss.Hit || miss.Flags != 0 || miss.Instance != 0 || miss.InstanceID != 0 {
		t.Fatalf("miss pick = %+v", miss)
	}
	pickedHandle, err := view.PickInstanceAt(160, 120)
	if err != nil || pickedHandle != instance.Handle() {
		t.Fatalf("PickInstanceAt = %#x, %v, want %#x", pickedHandle, err, instance.Handle())
	}
	if pickEvents != 1 || lastPickInstance != instance.Handle() || lastPickIndex != 0 {
		t.Fatalf("picked event = count %d instance %#x index %d", pickEvents, lastPickInstance, lastPickIndex)
	}
	missedHandle, err := view.PickInstanceAt(2, 2)
	if err != nil || missedHandle != 0 {
		t.Fatalf("PickInstanceAt miss = %#x, %v", missedHandle, err)
	}
	if pickEvents != 2 || lastPickInstance != 0 || lastPickIndex != -1 {
		t.Fatalf("miss picked event = count %d instance %#x index %d", pickEvents, lastPickInstance, lastPickIndex)
	}

	// Pointer input picks and focuses through the normal input path.
	if err := view.Blur(); err != nil {
		t.Fatalf("Blur: %v", err)
	}
	if err := window.InjectPointer(PointerDown, 160, 120, PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down: %v", err)
	}
	if !view.Focused() {
		t.Fatal("pointer pick did not focus View3D")
	}
	if pickEvents != 3 || lastPickInstance != instance.Handle() || lastPickIndex != 0 {
		t.Fatalf("pointer pick event = count %d instance %#x index %d", pickEvents, lastPickInstance, lastPickIndex)
	}
	if err := window.InjectPointer(PointerUp, 160, 120, PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer up: %v", err)
	}
	requireStatus(t, view.SetPicking(false), StatusOK)
	if err := window.InjectPointer(PointerDown, 160, 120, PointerButtonLeft); err != nil {
		t.Fatalf("InjectPointer down disabled: %v", err)
	}
	if pickEvents != 3 {
		t.Fatalf("disabled picking emitted event: %d", pickEvents)
	}
	requireStatus(t, view.SetPicking(true), StatusOK)

	// Remove/clear and raw handle paths.
	if err := view.RemoveInstance(instance); err != nil {
		t.Fatalf("RemoveInstance: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 0 {
		t.Fatalf("InstanceCount after remove = %d", count)
	}
	requireErrorStatusOp(t, view.RemoveInstanceHandle(0xDEADBEEF), StatusInvalidHandle, "Element.RemoveInstanceHandle")
	if err := view.SetInstance(instance); err != nil {
		t.Fatalf("SetInstance: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 1 {
		t.Fatalf("InstanceCount after SetInstance = %d", count)
	}
	if err := view.SetInstance(nil); err != nil {
		t.Fatalf("SetInstance(nil): %v", err)
	}
	if count, _ := view.InstanceCount(); count != 0 {
		t.Fatalf("InstanceCount after clear = %d", count)
	}
	requireErrorStatusOp(t, view.AddInstanceHandle(0xDEADBEEF), StatusInvalidHandle, "Element.AddInstanceHandle")
	if err := view.ClearInstances(); err != nil {
		t.Fatalf("ClearInstances: %v", err)
	}
	if err := view.AddInstance(instance); err != nil {
		t.Fatalf("AddInstance again: %v", err)
	}
	if err := view.AddInstanceHandle(instance.Handle()); err != nil {
		t.Fatalf("AddInstanceHandle: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 2 {
		t.Fatalf("InstanceCount = %d, want 2", count)
	}
	if err := view.RemoveInstanceHandle(instance.Handle()); err != nil {
		t.Fatalf("RemoveInstanceHandle: %v", err)
	}
	if count, _ := view.InstanceCount(); count != 0 {
		t.Fatalf("InstanceCount after duplicate handle remove = %d, want 0", count)
	}
	if err := view.AddInstance(instance); err != nil {
		t.Fatalf("AddInstance after duplicate remove: %v", err)
	}

	// Resize/DPI changes update layout bounds and keep picking stable in
	// component-local coordinates.
	if err := app.Resize(480, 360, 960, 720, 2); err != nil {
		t.Fatalf("App.Resize: %v", err)
	}
	requireStatus(t, view.SetStyle(NewStyle().Absolute().Left(0).Top(0).Width(480).Height(360)), StatusOK)
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit resized: %v", err)
	}
	if bounds, err := view.ViewBounds(); err != nil || bounds.W != 480 || bounds.H != 360 {
		t.Fatalf("resized ViewBounds = %+v, %v", bounds, err)
	}
	if resizedPick, err := view.PickAt(240, 180); err != nil || !resizedPick.Hit ||
		resizedPick.Instance != instance.Handle() {
		t.Fatalf("resized pick = %+v, %v", resizedPick, err)
	}

	// NewView3DWithDesc applies the descriptor and rolls back invalid input.
	desc := DefaultView3DDesc()
	desc.Style = NewStyle().Absolute().Left(10).Top(20).Width(120).Height(90)
	desc.ClearColor = RGBA(1, 2, 3, 255)
	desc.MSAA = 1
	desc.Depth = false
	desc.RenderScale = 0.5
	desc.Continuous = true
	fromDesc, err := NewView3DWithDesc(root, desc)
	if err != nil {
		t.Fatalf("NewView3DWithDesc: %v", err)
	}
	if color, _ := fromDesc.ClearColor(); color != RGBA(1, 2, 3, 255) {
		t.Fatalf("desc clear color = %v", color)
	}
	if msaa, _ := fromDesc.MSAA(); msaa != 1 {
		t.Fatalf("desc msaa = %d", msaa)
	}
	if depth, _ := fromDesc.Depth(); depth {
		t.Fatal("desc depth = true, want false")
	}
	if scale, _ := fromDesc.RenderScale(); scale != 0.5 {
		t.Fatalf("desc render scale = %v", scale)
	}
	if continuous, _ := fromDesc.Continuous(); !continuous {
		t.Fatal("desc continuous = false, want true")
	}
	if err := fromDesc.Destroy(); err != nil {
		t.Fatalf("destroy desc view: %v", err)
	}
	invalidDesc := DefaultView3DDesc()
	invalidDesc.MSAA = 2
	if bad, err := NewView3DWithDesc(root, invalidDesc); err == nil || bad != nil {
		t.Fatal("invalid View3DDesc should fail and roll back")
	} else if !errors.As(err, new(*Error)) {
		t.Fatalf("invalid View3DDesc error is not structured: %v", err)
	}
	if invalid, err := NewView3DWithDesc(nil, desc); err == nil || invalid != nil {
		t.Fatal("NewView3DWithDesc(nil) should fail")
	} else {
		requireStatus(t, err, StatusInvalidHandle)
	}

	if err := view.Destroy(); err != nil {
		t.Fatalf("destroy view: %v", err)
	}
	requireErrorStatusOp(t, func() error {
		_, err := view.Camera()
		return err
	}(), StatusInvalidHandle, "Element.Camera")
	requireErrorStatusOp(t, view.SetContinuous(true), StatusInvalidHandle, "Element.SetContinuous")
	requireErrorStatusOp(t, view.Repaint(), StatusInvalidHandle, "Element.Repaint")
	if _, err := view.PickAt(0, 0); err == nil {
		t.Fatal("destroyed view PickAt should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.PickAt")
	}
	if _, err := nilViewQuery(t); err == nil {
		t.Fatal("nil view query should fail")
	}
}

func nilViewQuery(t *testing.T) (View3DPick, error) {
	t.Helper()
	var view *Element
	return view.PickAt(0, 0)
}

func colorDistance(a, b Color) int {
	diff := func(x, y uint8) int {
		if x > y {
			return int(x - y)
		}
		return int(y - x)
	}
	max := func(x, y int) int {
		if x > y {
			return x
		}
		return y
	}
	return max(max(diff(a.R, b.R), diff(a.G, b.G)), max(diff(a.B, b.B), diff(a.A, b.A)))
}
