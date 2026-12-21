// SPDX-License-Identifier: Apache-2.0

package cabi

import "unsafe"

// View3D component type and media/3D event classes mirrored from
// include/wenyi/wenyi_components.h.
const (
	TypeView3D    uint32 = 26
	TypeMediaView uint32 = 29
)

const (
	EventClassMedia uint32 = 19
)

// Projection values (wy_projection).
const (
	ProjectionPerspective  int32 = 0
	ProjectionOrthographic int32 = 1
)

// Material models (wy_material_model).
const (
	MaterialUnlit   int32 = 0
	MaterialLambert int32 = 1
)

// MediaView playback states (WY_MEDIA_STATE_*).
const (
	MediaStateIdle    int32 = 0
	MediaStateLoading int32 = 1
	MediaStatePlaying int32 = 2
	MediaStatePaused  int32 = 3
	MediaStateStopped int32 = 4
	MediaStateEnded   int32 = 5
	MediaStateError   int32 = 6
)

// View3D resource tier version and capability bits mirrored from
// include/wenyi/wenyi_3d.h.
const (
	View3DVersionMajor                   uint32 = 1
	View3DVersionMinor                   uint32 = 0
	View3DVersionPatch                   uint32 = 0
	View3DVersionPacked                  uint32 = 0x010000
	View3DValueTypeCamera                uint64 = 0x33564341
	View3DValueTypeTransform             uint64 = 0x33565452
	View3DResourceCapMesh                uint64 = 1 << 0
	View3DResourceCapMaterial            uint64 = 1 << 1
	View3DResourceCapTexture             uint64 = 1 << 2
	View3DResourceCapInstance            uint64 = 1 << 3
	View3DResourceCapView3D              uint64 = 1 << 4
	View3DResourceCapCamera              uint64 = 1 << 5
	View3DResourceCapRayPick             uint64 = 1 << 6
	View3DComponentCapView3D             uint64 = 1 << 0
	View3DComponentCapSceneGraph         uint64 = 1 << 1
	View3DComponentCapPBR                uint64 = 1 << 2
	View3DComponentCapTexture            uint64 = 1 << 3
	View3DComponentCapCamera             uint64 = 1 << 4
	View3DComponentCapTransformAnimation uint64 = 1 << 5
	View3DComponentCapMaterialAnimation  uint64 = 1 << 6
	View3DComponentCapCameraAnimation    uint64 = 1 << 7
	View3DComponentCapRayPick            uint64 = 1 << 8
	View3DComponentCapDPIResize          uint64 = 1 << 9
	View3DComponentCapMultiWindow        uint64 = 1 << 10
)

// View3D pick result flags (WY_COMPONENT_VIEW3D_PICK_HIT).
const (
	View3DPickHit uint32 = 1 << 0
)

// View3D and MediaView event IDs mirrored from include/wenyi/wenyi_components.h.
const (
	ComponentEventCameraChanged           uint32 = 0x0601
	ComponentEventTransformChanged        uint32 = 0x0602
	ComponentEventPicked                  uint32 = 0x0603
	ComponentEventMediaStateChanged       uint32 = 0x0801
	ComponentEventMediaMetadataChanged    uint32 = 0x0802
	ComponentEventMediaPositionChanged    uint32 = 0x0803
	ComponentEventMediaEnded              uint32 = 0x0804
	ComponentEventMediaError              uint32 = 0x0805
	ComponentEventMediaBuffering          uint32 = 0x0806
	ComponentEventMediaBackendUnavailable uint32 = 0x0807
)

// View3D and MediaView property IDs (WY_PROP_*).
const (
	PropCamera        uint32 = 0x0C01
	PropInstance      uint32 = 0x0C05
	PropPicking       uint32 = 0x0C08
	PropClearColor    uint32 = 0x0C0B
	PropMSAA          uint32 = 0x0C0C
	PropDepth         uint32 = 0x0C0D
	PropRenderScale   uint32 = 0x0C0E
	PropContinuous    uint32 = 0x0C0F
	PropInstanceCount uint32 = 0x0C10

	PropMediaSource           uint32 = 0x0E01
	PropMediaState            uint32 = 0x0E02
	PropMediaPositionMS       uint32 = 0x0E03
	PropMediaDurationMS       uint32 = 0x0E04
	PropMediaVolume           uint32 = 0x0E05
	PropMediaMuted            uint32 = 0x0E06
	PropMediaLoop             uint32 = 0x0E07
	PropMediaAutoplay         uint32 = 0x0E08
	PropMediaPlaybackRate     uint32 = 0x0E09
	PropMediaControlsVisible  uint32 = 0x0E0A
	PropMediaHasAudio         uint32 = 0x0E0B
	PropMediaHasVideo         uint32 = 0x0E0C
	PropMediaVideoWidth       uint32 = 0x0E0D
	PropMediaVideoHeight      uint32 = 0x0E0E
	PropMediaTitle            uint32 = 0x0E0F
	PropMediaError            uint32 = 0x0E10
	PropMediaBuffering        uint32 = 0x0E11
	PropMediaAudioOnly        uint32 = 0x0E12
	PropMediaBackendAvailable uint32 = 0x0E13
	PropMediaBackendName      uint32 = 0x0E14
	PropMediaBackgroundColor  uint32 = 0x0E15
	PropMediaControlColor     uint32 = 0x0E16
	PropMediaTrackColor       uint32 = 0x0E17
	PropMediaAccentColor      uint32 = 0x0E18
	PropMediaControlHeight    uint32 = 0x0E19
)

// View3D and MediaView action IDs (WY_ACTION_*).
const (
	ActionCameraSet      uint32 = 0x0301
	ActionTransformSet   uint32 = 0x0302
	ActionPickAt         uint32 = 0x0305
	ActionInstanceAdd    uint32 = 0x0306
	ActionInstanceRemove uint32 = 0x0307
	ActionInstanceClear  uint32 = 0x0308
	ActionRepaint        uint32 = 0x0309

	ActionMediaPlay         uint32 = 0x0501
	ActionMediaPause        uint32 = 0x0502
	ActionMediaStop         uint32 = 0x0503
	ActionMediaToggle       uint32 = 0x0504
	ActionMediaSeek         uint32 = 0x0505
	ActionMediaSeekRelative uint32 = 0x0506
	ActionMediaSetVolume    uint32 = 0x0507
	ActionMediaMute         uint32 = 0x0508
	ActionMediaReload       uint32 = 0x0509
)

// View3D and MediaView query IDs (WY_QUERY_*).
const (
	QueryRayPick       uint32 = 0x0701
	QueryCamera        uint32 = 0x0702
	QueryViewBounds    uint32 = 0x0703
	Query3DCaps        uint32 = 0x0705
	QueryMediaState    uint32 = 0x0901
	QueryMediaPosition uint32 = 0x0902
	QueryMediaDuration uint32 = 0x0903
	QueryMediaBackend  uint32 = 0x0904
)

// Camera is wy_camera (60 bytes).
type Camera struct {
	StructSize  uint32
	Projection  int32
	Position    [3]float32
	Target      [3]float32
	Up          [3]float32
	FovYDegrees float32
	OrthoHeight float32
	NearZ       float32
	FarZ        float32
}

// Vertex is wy_vertex (32 bytes).
type Vertex struct {
	Position [3]float32
	Normal   [3]float32
	UV       [2]float32
}

// MeshDesc is wy_mesh_desc (40 bytes).
type MeshDesc struct {
	StructSize  uint32
	Vertices    *Vertex
	VertexCount uint32
	Indices     *uint32
	IndexCount  uint32
}

// MaterialDesc is wy_material_desc (32 bytes).
type MaterialDesc struct {
	StructSize    uint32
	Model         int32
	BaseColor     Color
	BaseTexture   uint64
	CullBackfaces uint8
}

// InstanceDesc is wy_instance_desc (88 bytes).
type InstanceDesc struct {
	StructSize uint32
	Mesh       uint64
	Material   uint64
	Transform  [16]float32
}

// View3DDesc is wy_view3d_desc (344 bytes).
type View3DDesc struct {
	StructSize  uint32
	Style       Style
	Camera      Camera
	ClearColor  Color
	MSAA        uint8
	Depth       uint8
	Continuous  uint8
	RenderScale float32
}

// ComponentView3DPick is wy_component_view3d_pick (72 bytes).
type ComponentView3DPick struct {
	StructSize    uint32
	Flags         uint32
	Instance      uint64
	InstanceIndex uint64
	InstanceID    uint32
	Reserved0     uint32
	Depth         float32
	Distance      float32
	Hit           [3]float32
	Reserved      [2]uint64
}

// ComponentMediaBackend is wy_component_media_backend (136 bytes).
type ComponentMediaBackend struct {
	StructSize   uint32
	Available    uint32
	State        uint32
	Buffering    uint32
	PositionMS   int64
	DurationMS   int64
	VideoWidth   uint32
	VideoHeight  uint32
	HasAudio     uint32
	HasVideo     uint32
	Muted        uint32
	Loop         uint32
	Volume       float64
	PlaybackRate float64
	BackendName  Str
	Error        Str
	Reserved     [4]uint64
}

// Min sizes mirror WY_COMPONENT_*_MIN_SIZE.
const (
	ComponentView3DPickMinSize   uint32 = 72
	ComponentMediaBackendMinSize uint32 = 136
)

// Sizes of the public 3D/media records, computed from the Go mirrors.
var (
	SizeofCamera                = uint32(unsafe.Sizeof(Camera{}))
	SizeofVertex                = uint32(unsafe.Sizeof(Vertex{}))
	SizeofMeshDesc              = uint32(unsafe.Sizeof(MeshDesc{}))
	SizeofMaterialDesc          = uint32(unsafe.Sizeof(MaterialDesc{}))
	SizeofInstanceDesc          = uint32(unsafe.Sizeof(InstanceDesc{}))
	SizeofView3DDesc            = uint32(unsafe.Sizeof(View3DDesc{}))
	SizeofComponentView3DPick   = uint32(unsafe.Sizeof(ComponentView3DPick{}))
	SizeofComponentMediaBackend = uint32(unsafe.Sizeof(ComponentMediaBackend{}))
)

// MakeU64 builds a wy_value carrying an unsigned 64-bit integer.
func MakeU64(v uint64) Value {
	return Value{StructSize: SizeofValue, Kind: ValueU64, U64: v}
}

// MakeOpaque builds a wy_value carrying a borrowed type-tagged opaque payload.
func MakeOpaque(typeID uint64, data unsafe.Pointer, size uint64) Value {
	return Value{StructSize: SizeofValue, Kind: ValueOpaque, Handle: typeID, Ptr: data, U64: size}
}
