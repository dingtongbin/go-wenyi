// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"runtime"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// TypeView3D is the public WY_TYPE_VIEW3D component type id (26).
const TypeView3D uint32 = cabi.TypeView3D

// View3D resource tier version constants mirror WY3D_VERSION_*.
const (
	View3DVersionMajor  uint32 = cabi.View3DVersionMajor
	View3DVersionMinor  uint32 = cabi.View3DVersionMinor
	View3DVersionPatch  uint32 = cabi.View3DVersionPatch
	View3DVersionPacked uint32 = (View3DVersionMajor << 16) | (View3DVersionMinor << 8) | View3DVersionPatch
)

// View3D resource capability bits returned by View3DCapabilities
// (WY3D_CAPABILITY_*).
const (
	View3DCapabilityMesh     uint64 = cabi.View3DResourceCapMesh
	View3DCapabilityMaterial uint64 = cabi.View3DResourceCapMaterial
	View3DCapabilityTexture  uint64 = cabi.View3DResourceCapTexture
	View3DCapabilityInstance uint64 = cabi.View3DResourceCapInstance
	View3DCapabilityView3D   uint64 = cabi.View3DResourceCapView3D
	View3DCapabilityCamera   uint64 = cabi.View3DResourceCapCamera
	View3DCapabilityRayPick  uint64 = cabi.View3DResourceCapRayPick
)

// View3D component capability bits returned by Element.View3DCaps
// (WY_VIEW3D_CAP_*).
const (
	View3DCapView3DComponent    uint64 = cabi.View3DComponentCapView3D
	View3DCapSceneGraph         uint64 = cabi.View3DComponentCapSceneGraph
	View3DCapPBRMaterial        uint64 = cabi.View3DComponentCapPBR
	View3DCapTextureSampling    uint64 = cabi.View3DComponentCapTexture
	View3DCapCamera             uint64 = cabi.View3DComponentCapCamera
	View3DCapTransformAnimation uint64 = cabi.View3DComponentCapTransformAnimation
	View3DCapMaterialAnimation  uint64 = cabi.View3DComponentCapMaterialAnimation
	View3DCapCameraAnimation    uint64 = cabi.View3DComponentCapCameraAnimation
	View3DCapRayPick            uint64 = cabi.View3DComponentCapRayPick
	View3DCapDPIResize          uint64 = cabi.View3DComponentCapDPIResize
	View3DCapMultiWindow        uint64 = cabi.View3DComponentCapMultiWindow
)

// View3D opaque value type identifiers carried by WY_VALUE_OPAQUE payloads
// (WY_VIEW3D_VALUE_TYPE_*).
const (
	View3DValueTypeCamera    uint64 = cabi.View3DValueTypeCamera
	View3DValueTypeTransform uint64 = cabi.View3DValueTypeTransform
)

// View3DPickHit is the wy_component_view3d_pick.flags bit set when a triangle
// was hit.
const View3DPickHit uint32 = cabi.View3DPickHit

// QueryRayPick and the other View3D query IDs mirror WY_QUERY_RAY_PICK,
// WY_QUERY_CAMERA, WY_QUERY_VIEW_BOUNDS and WY_QUERY_3D_CAPS.
const (
	QueryRayPick    uint32 = cabi.QueryRayPick
	QueryCamera     uint32 = cabi.QueryCamera
	QueryViewBounds uint32 = cabi.QueryViewBounds
	Query3DCaps     uint32 = cabi.Query3DCaps
)

// Projection mirrors wy_projection.
type Projection int32

const (
	ProjectionPerspective  Projection = Projection(cabi.ProjectionPerspective)
	ProjectionOrthographic Projection = Projection(cabi.ProjectionOrthographic)
)

// String returns the stable projection name.
func (p Projection) String() string {
	switch p {
	case ProjectionPerspective:
		return "perspective"
	case ProjectionOrthographic:
		return "orthographic"
	default:
		return "projection"
	}
}

// MaterialModel mirrors wy_material_model.
type MaterialModel int32

const (
	MaterialUnlit   MaterialModel = MaterialModel(cabi.MaterialUnlit)
	MaterialLambert MaterialModel = MaterialModel(cabi.MaterialLambert)
)

// String returns the stable material model name.
func (m MaterialModel) String() string {
	switch m {
	case MaterialUnlit:
		return "unlit"
	case MaterialLambert:
		return "lambert"
	default:
		return "material"
	}
}

// Camera mirrors wy_camera fields. Position/Target/Up are world-space
// coordinates; FovYDegrees, OrthoHeight, NearZ and FarZ describe the
// projection volume. The zero value is not valid; use DefaultCamera or set
// every field and pass the value to SetCamera/NewMaterial-driven helpers.
type Camera struct {
	Projection  Projection
	Position    [3]float32
	Target      [3]float32
	Up          [3]float32
	FovYDegrees float32
	OrthoHeight float32
	NearZ       float32
	FarZ        float32
}

// Vertex mirrors wy_vertex (position, normal and texture coordinates).
type Vertex struct {
	Position [3]float32
	Normal   [3]float32
	UV       [2]float32
}

// MeshDesc describes an app-shared mesh (wy_mesh_desc). Vertices and Indices
// are copied by the native core during NewMesh; Vertices must be non-empty,
// Indices must contain a positive multiple of three indices and every index
// must address a vertex. All coordinates/normals/UVs must be finite.
type MeshDesc struct {
	Vertices []Vertex
	Indices  []uint32
}

// MaterialDesc describes an app-shared material (wy_material_desc). Model
// selects Unlit or Lambert; BaseColor is unlit white by default; BaseTexture
// is 0 or a live texture handle from the same App. CullBackfaces enables
// back-face culling (the native default is true).
type MaterialDesc struct {
	Model         MaterialModel
	BaseColor     Color
	BaseTexture   uint64
	CullBackfaces bool
}

// InstanceDesc binds a live mesh and material with a column-major 4x4
// transform (wy_instance_desc). Mesh and Material are resource handles from
// the same App; Transform must contain finite values.
type InstanceDesc struct {
	Mesh      uint64
	Material  uint64
	Transform [16]float32
}

// View3DDesc mirrors wy_view3d_desc. DefaultView3DDesc returns the native
// initializer defaults: Style default, DefaultCamera, transparent clear color,
// MSAA 4, depth enabled, continuous disabled and render scale 1.
type View3DDesc struct {
	Style       Style
	Camera      Camera
	ClearColor  Color
	MSAA        uint8
	Depth       bool
	Continuous  bool
	RenderScale float32
}

// View3DPick mirrors wy_component_view3d_pick. Coordinates used to request
// the pick are component layout-local logical units with the origin at the
// View3D viewport top-left. Hit is true when a triangle was hit; Instance is
// then the hit instance handle, InstanceIndex its zero-based view slot,
// InstanceID its 1-based renderer id, Depth the normalised device depth in
// [0, 1] and Distance the world-space eye distance. HitPoint is the world-space
// intersection point.
type View3DPick struct {
	Hit           bool
	Flags         uint32
	Instance      uint64
	InstanceIndex uint64
	InstanceID    uint32
	Depth         float32
	Distance      float32
	HitPoint      [3]float32
}

func cameraFromC(raw cabi.Camera) Camera {
	return Camera{
		Projection:  Projection(raw.Projection),
		Position:    raw.Position,
		Target:      raw.Target,
		Up:          raw.Up,
		FovYDegrees: raw.FovYDegrees,
		OrthoHeight: raw.OrthoHeight,
		NearZ:       raw.NearZ,
		FarZ:        raw.FarZ,
	}
}

func (c Camera) toC() cabi.Camera {
	return cabi.Camera{
		StructSize:  cabi.SizeofCamera,
		Projection:  int32(c.Projection),
		Position:    c.Position,
		Target:      c.Target,
		Up:          c.Up,
		FovYDegrees: c.FovYDegrees,
		OrthoHeight: c.OrthoHeight,
		NearZ:       c.NearZ,
		FarZ:        c.FarZ,
	}
}

func view3DPickFromC(raw cabi.ComponentView3DPick) View3DPick {
	return View3DPick{
		Hit:           raw.Flags&cabi.View3DPickHit != 0,
		Flags:         raw.Flags,
		Instance:      raw.Instance,
		InstanceIndex: raw.InstanceIndex,
		InstanceID:    raw.InstanceID,
		Depth:         raw.Depth,
		Distance:      raw.Distance,
		HitPoint:      raw.Hit,
	}
}

// DefaultCamera returns the wy3d_camera_init defaults: perspective projection,
// position (0,0,3), target (0,0,0), up (0,1,0), 45 degree FOV, ortho height 2,
// near 0.1 and far 100.
func DefaultCamera() Camera {
	return Camera{
		Projection:  ProjectionPerspective,
		Position:    [3]float32{0, 0, 3},
		Target:      [3]float32{0, 0, 0},
		Up:          [3]float32{0, 1, 0},
		FovYDegrees: 45,
		OrthoHeight: 2,
		NearZ:       0.1,
		FarZ:        100,
	}
}

// DefaultMaterialDesc returns the wy3d_material_desc_init defaults: unlit
// opaque white material, no texture and back-face culling enabled.
func DefaultMaterialDesc() MaterialDesc {
	return MaterialDesc{
		Model:         MaterialUnlit,
		BaseColor:     RGBA(255, 255, 255, 255),
		BaseTexture:   0,
		CullBackfaces: true,
	}
}

// DefaultInstanceDesc returns the wy3d_instance_desc_init defaults: zero
// mesh/material handles and an identity column-major transform.
func DefaultInstanceDesc() InstanceDesc {
	return InstanceDesc{
		Transform: [16]float32{1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1, 0, 0, 0, 0, 1},
	}
}

// DefaultView3DDesc returns the current 396-byte Go wy_view3d_desc
// initialization defaults explicitly (Style default, DefaultCamera,
// transparent clear color, MSAA 4, depth enabled, continuous disabled and
// render scale 1). The exported legacy-safe wy3d_view3d_desc_init symbol only
// initializes the historical 376-byte layout; the public header's size-aware
// macro covers current/legacy C callers while Go builds the current fields
// directly.
func DefaultView3DDesc() View3DDesc {
	return View3DDesc{
		Style:       NewStyle(),
		Camera:      DefaultCamera(),
		ClearColor:  RGBA(0, 0, 0, 0),
		MSAA:        4,
		Depth:       true,
		Continuous:  false,
		RenderScale: 1,
	}
}

// View3DVersion returns the loaded native 3D resource tier version components
// through wy3d_version.
func View3DVersion() (major, minor, patch int, err error) {
	api, err := ensureLoaded("")
	if err != nil {
		return 0, 0, 0, err
	}
	packed := api.View3DVersion()
	return int(packed >> 16 & 0xff), int(packed >> 8 & 0xff), int(packed & 0xff), nil
}

// View3DCapabilities returns the native 3D resource capability bit mask through
// wy3d_capabilities. Compare bits against View3DCapability*.
func View3DCapabilities() (uint64, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return 0, err
	}
	return api.View3DCapabilities(), nil
}

// Mesh owns an app-shared mesh resource created by App.NewMesh
// (wy3d_mesh_create). It is owner-thread confined and becomes invalid after
// Destroy or App.Close. The public defaults are defined by DefaultMaterialDesc,
// DefaultCamera, DefaultInstanceDesc and DefaultView3DDesc.
type Mesh struct {
	app    *App
	handle uint64
}

// Material owns an app-shared material resource created by App.NewMaterial.
type Material struct {
	app    *App
	handle uint64
}

// Instance owns an app-shared instance resource created by App.NewInstance.
type Instance struct {
	app    *App
	handle uint64
}

// NewMesh validates the call site and copies desc into app-shared storage
// through wy3d_mesh_create. Validation of descriptor structure, finiteness,
// limits and index bounds is performed by the native core. Errors are
// structured *Error values; closed or nil Apps return StatusInvalidHandle and
// off-owner-thread calls return StatusWrongThread before native code is called.
func (a *App) NewMesh(desc MeshDesc) (*Mesh, error) {
	const op = "App.NewMesh"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	if uint64(len(desc.Vertices)) > uint64(math.MaxUint32) || uint64(len(desc.Indices)) > uint64(math.MaxUint32) {
		return nil, &Error{Op: op, Status: StatusLimit, Message: "mesh vertex or index count exceeds the C ABI uint32 limit"}
	}
	raw := cabi.MeshDesc{
		StructSize:  cabi.SizeofMeshDesc,
		VertexCount: uint32(len(desc.Vertices)),
		IndexCount:  uint32(len(desc.Indices)),
	}
	var vertices []cabi.Vertex
	if len(desc.Vertices) != 0 {
		vertices = make([]cabi.Vertex, len(desc.Vertices))
		for i, v := range desc.Vertices {
			vertices[i] = cabi.Vertex{Position: v.Position, Normal: v.Normal, UV: v.UV}
		}
		raw.Vertices = &vertices[0]
	}
	var indices []uint32
	if len(desc.Indices) != 0 {
		indices = append([]uint32(nil), desc.Indices...)
		raw.Indices = &indices[0]
	}
	var handle uint64
	status := a.api.View3DMeshCreate(a.ctx, &raw, &handle)
	runtime.KeepAlive(&raw)
	runtime.KeepAlive(vertices)
	runtime.KeepAlive(indices)
	if status != cabi.OK || handle == 0 {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, op, status)
	}
	return &Mesh{app: a, handle: handle}, nil
}

// Valid reports whether m is a live mesh wrapper whose App is open.
func (m *Mesh) Valid() bool {
	return m != nil && m.app != nil && m.app.alive() && m.handle != 0
}

// Handle returns the native wy_mesh handle, or 0 for nil, destroyed or
// App-closed wrappers.
func (m *Mesh) Handle() uint64 {
	if !m.Valid() {
		return 0
	}
	return m.handle
}

// Validate checks liveness through wy3d_mesh_validate. Destroyed, nil or
// App-closed wrappers return StatusInvalidHandle; off-owner-thread calls return
// StatusWrongThread.
func (m *Mesh) Validate() error {
	const op = "Mesh.Validate"
	if !m.Valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(m.app, m.app.ctx, op); err != nil {
		return err
	}
	status := m.app.api.View3DMeshValidate(m.app.ctx, m.handle)
	if status != cabi.OK {
		return contextError(m.app.ctx, op, status)
	}
	return nil
}

// Destroy destroys the native mesh through wy3d_mesh_destroy and clears the
// wrapper handle. It is idempotent, nil-safe and a no-op after App.Close.
// Off-owner-thread calls return StatusWrongThread and leave the resource live.
// Destroying a mesh causes instances that referenced it to be skipped by
// rendering and picking until they are replaced or destroyed.
func (m *Mesh) Destroy() error {
	const op = "Mesh.Destroy"
	if m == nil || m.app == nil || m.handle == 0 {
		return nil
	}
	if !m.app.alive() {
		m.handle = 0
		return nil
	}
	if err := requireOwnerThread(m.app, m.app.ctx, op); err != nil {
		return err
	}
	status := m.app.api.View3DMeshDestroy(m.app.ctx, m.handle)
	if status != cabi.OK {
		return contextError(m.app.ctx, op, status)
	}
	m.handle = 0
	return nil
}

// NewMaterial validates the call site and creates an app-shared material
// handle through wy3d_material_create. Model must be Unlit or Lambert,
// BaseTexture must be 0 or a live texture handle in this App, and all checks
// are preserved as structured native errors.
func (a *App) NewMaterial(desc MaterialDesc) (*Material, error) {
	const op = "App.NewMaterial"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	raw := cabi.MaterialDesc{
		StructSize:    cabi.SizeofMaterialDesc,
		Model:         int32(desc.Model),
		BaseColor:     desc.BaseColor.toC(),
		BaseTexture:   desc.BaseTexture,
		CullBackfaces: boolToU8(desc.CullBackfaces),
	}
	var handle uint64
	status := a.api.View3DMaterialCreate(a.ctx, &raw, &handle)
	runtime.KeepAlive(&raw)
	if status != cabi.OK || handle == 0 {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, op, status)
	}
	return &Material{app: a, handle: handle}, nil
}

// Valid reports whether mat is a live material wrapper whose App is open.
func (mat *Material) Valid() bool {
	return mat != nil && mat.app != nil && mat.app.alive() && mat.handle != 0
}

// Handle returns the native wy_material handle, or 0 when invalid.
func (mat *Material) Handle() uint64 {
	if !mat.Valid() {
		return 0
	}
	return mat.handle
}

// Validate checks liveness through wy3d_material_validate.
func (mat *Material) Validate() error {
	const op = "Material.Validate"
	if !mat.Valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(mat.app, mat.app.ctx, op); err != nil {
		return err
	}
	status := mat.app.api.View3DMaterialValidate(mat.app.ctx, mat.handle)
	if status != cabi.OK {
		return contextError(mat.app.ctx, op, status)
	}
	return nil
}

// Destroy destroys the native material through wy3d_material_destroy. It is
// idempotent, nil-safe and a no-op after App.Close; off-owner-thread calls
// return StatusWrongThread and leave the material live.
func (mat *Material) Destroy() error {
	const op = "Material.Destroy"
	if mat == nil || mat.app == nil || mat.handle == 0 {
		return nil
	}
	if !mat.app.alive() {
		mat.handle = 0
		return nil
	}
	if err := requireOwnerThread(mat.app, mat.app.ctx, op); err != nil {
		return err
	}
	status := mat.app.api.View3DMaterialDestroy(mat.app.ctx, mat.handle)
	if status != cabi.OK {
		return contextError(mat.app.ctx, op, status)
	}
	mat.handle = 0
	return nil
}

// NewInstance creates an app-shared instance handle through
// wy3d_instance_create. Mesh and Material must be live resource handles in this
// App and Transform must be finite; native validation failures remain
// structured errors.
func (a *App) NewInstance(desc InstanceDesc) (*Instance, error) {
	const op = "App.NewInstance"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	raw := cabi.InstanceDesc{
		StructSize: cabi.SizeofInstanceDesc,
		Mesh:       desc.Mesh,
		Material:   desc.Material,
		Transform:  desc.Transform,
	}
	var handle uint64
	status := a.api.View3DInstanceCreate(a.ctx, &raw, &handle)
	runtime.KeepAlive(&raw)
	if status != cabi.OK || handle == 0 {
		if status == cabi.OK {
			status = cabi.ErrInvalidState
		}
		return nil, contextError(a.ctx, op, status)
	}
	return &Instance{app: a, handle: handle}, nil
}

// Valid reports whether inst is a live instance wrapper whose App is open.
func (inst *Instance) Valid() bool {
	return inst != nil && inst.app != nil && inst.app.alive() && inst.handle != 0
}

// Handle returns the native wy_instance handle, or 0 when invalid.
func (inst *Instance) Handle() uint64 {
	if !inst.Valid() {
		return 0
	}
	return inst.handle
}

// Validate checks liveness through wy3d_instance_validate.
func (inst *Instance) Validate() error {
	const op = "Instance.Validate"
	if !inst.Valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(inst.app, inst.app.ctx, op); err != nil {
		return err
	}
	status := inst.app.api.View3DInstanceValidate(inst.app.ctx, inst.handle)
	if status != cabi.OK {
		return contextError(inst.app.ctx, op, status)
	}
	return nil
}

// SetTransform replaces the column-major 4x4 transform of a live instance via
// wy3d_instance_set_transform. Non-finite transforms return the native
// StatusInvalidArgument error; stale or destroyed handles return
// StatusInvalidHandle; off-owner-thread calls return StatusWrongThread.
func (inst *Instance) SetTransform(transform [16]float32) error {
	const op = "Instance.SetTransform"
	if !inst.Valid() {
		return invalidHandleError(op)
	}
	if err := requireOwnerThread(inst.app, inst.app.ctx, op); err != nil {
		return err
	}
	raw := transform
	status := inst.app.api.View3DInstanceSetTransform(inst.app.ctx, inst.handle, &raw[0])
	runtime.KeepAlive(&raw)
	return opError(inst.app.ctx, op, status)
}

// Transform copies the column-major 4x4 transform of a live instance via
// wy3d_instance_get_transform.
func (inst *Instance) Transform() ([16]float32, error) {
	const op = "Instance.Transform"
	var out [16]float32
	if !inst.Valid() {
		return out, invalidHandleError(op)
	}
	if err := requireOwnerThread(inst.app, inst.app.ctx, op); err != nil {
		return out, err
	}
	status := inst.app.api.View3DInstanceGetTransform(inst.app.ctx, inst.handle, &out[0])
	runtime.KeepAlive(&out)
	if status != cabi.OK {
		return [16]float32{}, contextError(inst.app.ctx, op, status)
	}
	return out, nil
}

// Destroy destroys the native instance through wy3d_instance_destroy. It is
// idempotent, nil-safe and a no-op after App.Close; off-owner-thread calls
// return StatusWrongThread and leave the instance live.
func (inst *Instance) Destroy() error {
	const op = "Instance.Destroy"
	if inst == nil || inst.app == nil || inst.handle == 0 {
		return nil
	}
	if !inst.app.alive() {
		inst.handle = 0
		return nil
	}
	if err := requireOwnerThread(inst.app, inst.app.ctx, op); err != nil {
		return err
	}
	status := inst.app.api.View3DInstanceDestroy(inst.app.ctx, inst.handle)
	if status != cabi.OK {
		return contextError(inst.app.ctx, op, status)
	}
	inst.handle = 0
	return nil
}

// NewView3D creates a View3D component (WY_TYPE_VIEW3D, type 26) under parent.
// The native core owns the 3D viewport child, camera/render state, picking,
// accessibility, layout and software/GPU painting; construction errors are
// recorded on Element.Err.
func NewView3D(parent *Element, style Style) *Element {
	return newComponentOrRecord(parent, cabi.TypeView3D, style, TextStyle{})
}

// NewView3DE is the explicit error-returning variant of NewView3D.
func NewView3DE(parent *Element, style Style) (*Element, error) {
	return newElement(parent, cabi.TypeView3D, style, TextStyle{})
}

// NewView3DWithDesc creates a View3D component and applies desc through the
// public component properties/actions. It returns a structured error (and
// destroys the partially created component) if any property is rejected.
func NewView3DWithDesc(parent *Element, desc View3DDesc) (*Element, error) {
	e, err := newElement(parent, cabi.TypeView3D, desc.Style, TextStyle{})
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*Element, error) {
		_ = e.Destroy()
		return nil, err
	}
	if err := e.SetCamera(desc.Camera); err != nil {
		return fail(err)
	}
	if err := e.SetClearColor(desc.ClearColor); err != nil {
		return fail(err)
	}
	if err := e.SetMSAA(int(desc.MSAA)); err != nil {
		return fail(err)
	}
	if err := e.SetDepth(desc.Depth); err != nil {
		return fail(err)
	}
	if err := e.SetRenderScale(desc.RenderScale); err != nil {
		return fail(err)
	}
	if err := e.SetContinuous(desc.Continuous); err != nil {
		return fail(err)
	}
	return e, nil
}

func (e *Element) invokeWithOp(op string, action uint32, args ...cabi.Value) (cabi.Value, error) {
	if err := e.requireOwned(op); err != nil {
		return cabi.Value{}, err
	}
	var argPtr *cabi.Value
	if len(args) != 0 {
		argPtr = &args[0]
	}
	result := cabi.Value{StructSize: cabi.SizeofValue}
	status := e.app.api.ComponentInvoke(e.ctx, e.handle, action, argPtr, uint32(len(args)), &result)
	runtime.KeepAlive(args)
	runtime.KeepAlive(result)
	if status != cabi.OK {
		return cabi.Value{}, contextError(e.ctx, op, status)
	}
	return result, nil
}

func (e *Element) getCheckedBool(prop uint32, op string) (bool, error) {
	if err := e.requireOwned(op); err != nil {
		return false, err
	}
	return e.getBoolProp(prop, op)
}

func (e *Element) getCheckedI64(prop uint32, op string) (int64, error) {
	if err := e.requireOwned(op); err != nil {
		return 0, err
	}
	return e.getI64Prop(prop, op)
}

func (e *Element) getCheckedF64(prop uint32, op string) (float64, error) {
	if err := e.requireOwned(op); err != nil {
		return 0, err
	}
	return e.getF64Prop(prop, op)
}

func (e *Element) getCheckedColor(prop uint32, op string) (Color, error) {
	if err := e.requireOwned(op); err != nil {
		return Color{}, err
	}
	value, err := e.getPropValue(prop, op)
	if err != nil {
		return Color{}, err
	}
	if value.Kind != cabi.ValueColor {
		return Color{}, &Error{Op: op, Status: StatusInvalidState, Message: "property is not a color"}
	}
	return colorFromC(value.Color), nil
}

func (e *Element) getCheckedString(prop uint32, op string) (string, error) {
	if err := e.requireOwned(op); err != nil {
		return "", err
	}
	return e.getStringProp(prop, op)
}

// SetCamera sets WY_PROP_CAMERA through WY_ACTION_CAMERA_SET. The native core
// validates the camera (projection, finite vectors, positive FOV/near/far and
// near < far), synchronizes the view node and emits WY_COMPONENT_EVENT_CAMERA_CHANGED.
func (e *Element) SetCamera(camera Camera) error {
	const op = "Element.SetCamera"
	raw := camera.toC()
	arg := cabi.MakeOpaque(cabi.View3DValueTypeCamera, unsafe.Pointer(&raw), uint64(cabi.SizeofCamera))
	_, err := e.invokeWithOp(op, cabi.ActionCameraSet, arg)
	runtime.KeepAlive(&raw)
	return err
}

// Camera returns WY_PROP_CAMERA decoded as a Camera.
func (e *Element) Camera() (Camera, error) {
	const op = "Element.Camera"
	if err := e.requireOwned(op); err != nil {
		return Camera{}, err
	}
	value, err := e.getPropValue(cabi.PropCamera, op)
	if err != nil {
		return Camera{}, err
	}
	if value.Kind != cabi.ValueOpaque || value.Handle != cabi.View3DValueTypeCamera ||
		value.U64 != uint64(cabi.SizeofCamera) || value.Ptr == nil {
		return Camera{}, &Error{Op: op, Status: StatusInvalidState, Message: "camera property is malformed"}
	}
	raw := *(*cabi.Camera)(value.Ptr)
	runtime.KeepAlive(value)
	return cameraFromC(raw), nil
}

// Projection returns the camera projection mode.
func (e *Element) Projection() (Projection, error) {
	camera, err := e.Camera()
	if err != nil {
		return 0, err
	}
	return camera.Projection, nil
}

// SetProjection updates only the camera projection mode, preserving the rest of
// the current camera and emitting the camera-changed event through SetCamera.
func (e *Element) SetProjection(projection Projection) error {
	camera, err := e.Camera()
	if err != nil {
		return err
	}
	camera.Projection = projection
	return e.SetCamera(camera)
}

// SetClearColor sets WY_PROP_CLEAR_COLOR.
func (e *Element) SetClearColor(color Color) error {
	const op = "Element.SetClearColor"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setColorProp(cabi.PropClearColor, color, op)
}

// ClearColor returns WY_PROP_CLEAR_COLOR.
func (e *Element) ClearColor() (Color, error) {
	return e.getCheckedColor(cabi.PropClearColor, "Element.ClearColor")
}

// SetMSAA sets WY_PROP_MSAA. The native core accepts the sample counts 1 or 4
// and returns StatusInvalidArgument for other values.
func (e *Element) SetMSAA(samples int) error {
	const op = "Element.SetMSAA"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setI64Prop(cabi.PropMSAA, int64(samples), op)
}

// MSAA returns WY_PROP_MSAA (1 or 4).
func (e *Element) MSAA() (int, error) {
	v, err := e.getCheckedI64(cabi.PropMSAA, "Element.MSAA")
	return int(v), err
}

// SetDepth enables or disables depth testing through WY_PROP_DEPTH.
func (e *Element) SetDepth(enabled bool) error {
	const op = "Element.SetDepth"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropDepth, enabled, op)
}

// Depth returns WY_PROP_DEPTH.
func (e *Element) Depth() (bool, error) {
	return e.getCheckedBool(cabi.PropDepth, "Element.Depth")
}

// SetPicking enables or disables pointer/pick processing through
// WY_PROP_PICKING.
func (e *Element) SetPicking(enabled bool) error {
	const op = "Element.SetPicking"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropPicking, enabled, op)
}

// Picking returns WY_PROP_PICKING.
func (e *Element) Picking() (bool, error) {
	return e.getCheckedBool(cabi.PropPicking, "Element.Picking")
}

// SetRenderScale sets WY_PROP_RENDER_SCALE in the native [0.1, 4.0] range.
func (e *Element) SetRenderScale(scale float32) error {
	const op = "Element.SetRenderScale"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setF64Prop(cabi.PropRenderScale, float64(scale), op)
}

// RenderScale returns WY_PROP_RENDER_SCALE.
func (e *Element) RenderScale() (float32, error) {
	v, err := e.getCheckedF64(cabi.PropRenderScale, "Element.RenderScale")
	return float32(v), err
}

// SetContinuous sets WY_PROP_CONTINUOUS. Enabling it requests frames through
// the normal context/window frame loop until disabled.
func (e *Element) SetContinuous(enabled bool) error {
	const op = "Element.SetContinuous"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setBoolProp(cabi.PropContinuous, enabled, op)
}

// Continuous returns WY_PROP_CONTINUOUS.
func (e *Element) Continuous() (bool, error) {
	return e.getCheckedBool(cabi.PropContinuous, "Element.Continuous")
}

// InstanceCount returns the read-only WY_PROP_INSTANCE_COUNT.
func (e *Element) InstanceCount() (int64, error) {
	return e.getCheckedI64(cabi.PropInstanceCount, "Element.InstanceCount")
}

// LastInstance returns WY_PROP_INSTANCE (the most recently added live instance
// handle, or 0 when none).
func (e *Element) LastInstance() (uint64, error) {
	const op = "Element.LastInstance"
	if err := e.requireOwned(op); err != nil {
		return 0, err
	}
	value, err := e.getPropValue(cabi.PropInstance, op)
	if err != nil {
		return 0, err
	}
	if value.Kind != cabi.ValueHandle {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "instance property is not a handle"}
	}
	return value.Handle, nil
}

// AddInstance adds a live Instance of the same App to this View3D through
// WY_ACTION_INSTANCE_ADD. Passing a nil, destroyed or foreign instance returns
// a structured StatusInvalidHandle error.
func (e *Element) AddInstance(instance *Instance) error {
	const op = "Element.AddInstance"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if !instance.Valid() {
		return invalidHandleError(op)
	}
	return e.AddInstanceHandle(instance.handle)
}

// AddInstanceHandle adds a raw wy_instance handle through
// WY_ACTION_INSTANCE_ADD. The native core validates that the handle is live in
// this component's context and returns StatusInvalidHandle otherwise.
func (e *Element) AddInstanceHandle(handle uint64) error {
	const op = "Element.AddInstanceHandle"
	_, err := e.invokeWithOp(op, cabi.ActionInstanceAdd, cabi.MakeHandle(handle))
	return err
}

// RemoveInstance removes a live Instance of the same App from this View3D
// through WY_ACTION_INSTANCE_REMOVE.
func (e *Element) RemoveInstance(instance *Instance) error {
	const op = "Element.RemoveInstance"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if !instance.Valid() {
		return invalidHandleError(op)
	}
	return e.RemoveInstanceHandle(instance.handle)
}

// RemoveInstanceHandle removes a raw wy_instance handle through
// WY_ACTION_INSTANCE_REMOVE.
func (e *Element) RemoveInstanceHandle(handle uint64) error {
	const op = "Element.RemoveInstanceHandle"
	_, err := e.invokeWithOp(op, cabi.ActionInstanceRemove, cabi.MakeHandle(handle))
	return err
}

// ClearInstances removes all instances from this View3D through
// WY_ACTION_INSTANCE_CLEAR.
func (e *Element) ClearInstances() error {
	const op = "Element.ClearInstances"
	_, err := e.invokeWithOp(op, cabi.ActionInstanceClear)
	return err
}

// SetInstance appends a live instance through WY_PROP_INSTANCE, or clears all
// instances when instance is nil.
func (e *Element) SetInstance(instance *Instance) error {
	const op = "Element.SetInstance"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if instance == nil {
		return e.SetInstanceHandle(0)
	}
	if !instance.Valid() {
		return invalidHandleError(op)
	}
	return e.SetInstanceHandle(instance.handle)
}

// SetInstanceHandle appends a raw wy_instance handle through WY_PROP_INSTANCE;
// handle 0 clears the instance list.
func (e *Element) SetInstanceHandle(handle uint64) error {
	const op = "Element.SetInstanceHandle"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	return e.setHandleProp(cabi.PropInstance, handle, op)
}

// SetInstanceTransform sets an attached instance transform through
// WY_ACTION_TRANSFORM_SET (instance handle + opaque column-major float[16]).
// The native core validates the live instance, finite transform and emits
// WY_COMPONENT_EVENT_TRANSFORM_CHANGED.
func (e *Element) SetInstanceTransform(instance *Instance, transform [16]float32) error {
	const op = "Element.SetInstanceTransform"
	if err := e.requireOwned(op); err != nil {
		return err
	}
	if !instance.Valid() {
		return invalidHandleError(op)
	}
	raw := transform
	args := [2]cabi.Value{
		cabi.MakeHandle(instance.handle),
		cabi.MakeOpaque(cabi.View3DValueTypeTransform, unsafe.Pointer(&raw[0]), 16*4),
	}
	_, err := e.invokeWithOp(op, cabi.ActionTransformSet, args[0], args[1])
	runtime.KeepAlive(&raw)
	return err
}

// Repaint marks the view dirty for the next commit through WY_ACTION_REPAINT.
func (e *Element) Repaint() error {
	const op = "Element.Repaint"
	_, err := e.invokeWithOp(op, cabi.ActionRepaint)
	return err
}

// QueryCamera returns the camera from WY_QUERY_CAMERA (copied from the
// callback-scoped record).
func (e *Element) QueryCamera() (Camera, error) {
	const op = "Element.QueryCamera"
	if err := e.requireOwned(op); err != nil {
		return Camera{}, err
	}
	var out Camera
	found := false
	err := e.queryOp(op, cabi.QueryCamera, nil, func(item *cabi.QueryItem) int {
		switch {
		case item.Data != nil && item.DataSize >= uint64(cabi.SizeofCamera):
			raw := *(*cabi.Camera)(item.Data)
			out = cameraFromC(raw)
			found = true
		case item.Value.Kind == cabi.ValueOpaque && item.Value.Handle == cabi.View3DValueTypeCamera &&
			item.Value.Ptr != nil && item.Value.U64 >= uint64(cabi.SizeofCamera):
			raw := *(*cabi.Camera)(item.Value.Ptr)
			out = cameraFromC(raw)
			found = true
		}
		return cabi.QueryStop
	})
	if err != nil {
		return Camera{}, err
	}
	if !found {
		return Camera{}, &Error{Op: op, Status: StatusInvalidState, Message: "camera query returned no record"}
	}
	return out, nil
}

// PickAt performs a read-only triangle pick in viewport-local logical
// coordinates through WY_QUERY_RAY_PICK and returns the copied pick record.
// Picking is not limited by WY_PROP_PICKING and does not emit an event.
func (e *Element) PickAt(x, y float32) (View3DPick, error) {
	const op = "Element.PickAt"
	if err := e.requireOwned(op); err != nil {
		return View3DPick{}, err
	}
	args := []cabi.Value{cabi.MakeF64(float64(x)), cabi.MakeF64(float64(y))}
	var out View3DPick
	found := false
	err := e.queryOp(op, cabi.QueryRayPick, args, func(item *cabi.QueryItem) int {
		if item.Data != nil && item.DataSize >= uint64(cabi.SizeofComponentView3DPick) {
			raw := *(*cabi.ComponentView3DPick)(item.Data)
			out = view3DPickFromC(raw)
		}
		found = true
		return cabi.QueryStop
	})
	if err != nil {
		return View3DPick{}, err
	}
	if !found {
		return View3DPick{}, &Error{Op: op, Status: StatusInvalidState, Message: "pick query returned no record"}
	}
	return out, nil
}

// PickInstanceAt invokes WY_ACTION_PICK_AT (viewport-local x, y), returning the
// hit instance handle or 0 on a miss. Unlike PickAt, invoking the action emits
// WY_COMPONENT_EVENT_PICKED with the hit handle and zero-based instance slot
// (-1 on a miss).
func (e *Element) PickInstanceAt(x, y float32) (uint64, error) {
	const op = "Element.PickInstanceAt"
	result, err := e.invokeWithOp(op, cabi.ActionPickAt,
		cabi.MakeF64(float64(x)), cabi.MakeF64(float64(y)))
	if err != nil {
		return 0, err
	}
	if result.Kind == cabi.ValueHandle {
		return result.Handle, nil
	}
	if result.Kind == cabi.ValueNone {
		return 0, nil
	}
	return 0, &Error{Op: op, Status: StatusInvalidState, Message: "pick action returned an unexpected result"}
}

// ViewBounds returns the View3D viewport layout bounds from
// WY_QUERY_VIEW_BOUNDS.
func (e *Element) ViewBounds() (Rect, error) {
	const op = "Element.ViewBounds"
	if err := e.requireOwned(op); err != nil {
		return Rect{}, err
	}
	var out Rect
	found := false
	err := e.queryOp(op, cabi.QueryViewBounds, nil, func(item *cabi.QueryItem) int {
		found = true
		if item.Value.Kind == cabi.ValueRect {
			out = rectFromC(item.Value.Rect)
		}
		return cabi.QueryStop
	})
	if err != nil {
		return Rect{}, err
	}
	if !found {
		return Rect{}, &Error{Op: op, Status: StatusInvalidState, Message: "view bounds query returned no record"}
	}
	return out, nil
}

// View3DCaps returns the implemented View3D capability mask from
// WY_QUERY_3D_CAPS. Compare against View3DCap*.
func (e *Element) View3DCaps() (uint64, error) {
	const op = "Element.View3DCaps"
	if err := e.requireOwned(op); err != nil {
		return 0, err
	}
	var out uint64
	found := false
	err := e.queryOp(op, cabi.Query3DCaps, nil, func(item *cabi.QueryItem) int {
		found = true
		switch item.Value.Kind {
		case cabi.ValueU64:
			out = item.Value.U64
		case cabi.ValueI64:
			out = uint64(item.Value.I64)
		}
		return cabi.QueryStop
	})
	if err != nil {
		return 0, err
	}
	if !found {
		return 0, &Error{Op: op, Status: StatusInvalidState, Message: "capability query returned no record"}
	}
	return out, nil
}

func (e *Element) subscribeView3DEvent(eventID uint32, op string, fn func(Event)) (*Subscription, error) {
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.Subscribe(EventClassMask(cabi.EventClass3D), eventID, fn)
}

// OnView3DCameraChanged subscribes to WY_COMPONENT_EVENT_CAMERA_CHANGED (event
// class 3D).
func (e *Element) OnView3DCameraChanged(fn func()) (*Subscription, error) {
	const op = "Element.OnView3DCameraChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeView3DEvent(cabi.ComponentEventCameraChanged, op, func(Event) { fn() })
}

// OnView3DTransformChanged subscribes to WY_COMPONENT_EVENT_TRANSFORM_CHANGED
// and receives the instance handle whose transform changed.
func (e *Element) OnView3DTransformChanged(fn func(instance uint64)) (*Subscription, error) {
	const op = "Element.OnView3DTransformChanged"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeView3DEvent(cabi.ComponentEventTransformChanged, op, func(ev Event) {
		fn(ev.PayloadHandle)
	})
}

// OnView3DPicked subscribes to WY_COMPONENT_EVENT_PICKED and receives the hit
// instance handle (0 on a miss) and the zero-based view instance slot (-1 on a
// miss).
func (e *Element) OnView3DPicked(fn func(instance uint64, index int)) (*Subscription, error) {
	const op = "Element.OnView3DPicked"
	if fn == nil {
		return nil, &Error{Op: op, Status: StatusInvalidArgument, Message: "callback must not be nil"}
	}
	return e.subscribeView3DEvent(cabi.ComponentEventPicked, op, func(ev Event) {
		fn(ev.PayloadHandle, int(ev.Index))
	})
}
