// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// RegistryKind selects one public content-registry metadata table
// (WY_REGISTRY_* from wenyi_components.h).
type RegistryKind uint32

const (
	RegistryType                RegistryKind = RegistryKind(cabi.RegistryType)
	RegistryProperty            RegistryKind = RegistryKind(cabi.RegistryProperty)
	RegistryEvent               RegistryKind = RegistryKind(cabi.RegistryEvent)
	RegistryAction              RegistryKind = RegistryKind(cabi.RegistryAction)
	RegistryQuery               RegistryKind = RegistryKind(cabi.RegistryQuery)
	RegistryStyleProperty       RegistryKind = RegistryKind(cabi.RegistryStyleProperty)
	RegistryStyleState          RegistryKind = RegistryKind(cabi.RegistryStyleState)
	RegistryA11yRole            RegistryKind = RegistryKind(cabi.RegistryA11yRole)
	RegistryCapability          RegistryKind = RegistryKind(cabi.RegistryCapability)
	RegistryFeature             RegistryKind = RegistryKind(cabi.RegistryFeature)
	RegistryAnimationCapability RegistryKind = RegistryKind(cabi.RegistryAnimationCapability)
	RegistryResource3D          RegistryKind = RegistryKind(cabi.RegistryResource3D)
	RegistryDomain              RegistryKind = RegistryKind(cabi.RegistryDomain)
)

// Registry metadata flags (WY_META_FLAG_*).
const (
	MetaFlagReserved     uint32 = cabi.MetaFlagReserved
	MetaFlagReadOnly     uint32 = cabi.MetaFlagReadOnly
	MetaFlagInherited    uint32 = cabi.MetaFlagInherited
	MetaFlagRequired     uint32 = cabi.MetaFlagRequired
	MetaFlagClamped      uint32 = cabi.MetaFlagClamped
	MetaFlagTypeSpecific uint32 = cabi.MetaFlagTypeSpecific
	MetaFlagImplemented  uint32 = cabi.MetaFlagImplemented
)

// RegistryMetadata is one decoded wy_metadata descriptor from the native
// content/component registry. Name and Description are copied into Go strings
// (the native records borrow static library storage). EventClass is the event
// class bit index for RegistryEvent entries and 0xffffffff otherwise. MinI64
// and MaxI64 are the optional property bounds when defined by the native
// metadata table (zero otherwise).
type RegistryMetadata struct {
	Kind        RegistryKind
	ID          uint32
	Owner       uint32
	Flags       uint32
	ValueKind   ValueKind
	EventClass  uint32
	BaseType    uint32
	Name        string
	Description string
	MinI64      int64
	MaxI64      int64
}

// RegistryCount returns the number of metadata entries in one native content
// registry table (wy_registry_count). owner is the owning component type ID,
// or 0 for the global catalog where the kind supports it; type-scoped kinds use
// live WY_TYPE_* IDs. It queries the native core's static content registry,
// which is distinct from Go's per-App kit/component registry and requires no
// App context. Invalid arguments and unknown kinds/owners return structured
// errors with the native status.
func RegistryCount(kind RegistryKind, owner uint32) (uint32, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return 0, err
	}
	var count uint32
	status := api.RegistryCount(uint32(kind), owner, &count)
	runtime.KeepAlive(&count)
	if status != cabi.OK {
		return 0, statusError("wy_registry_count", status)
	}
	return count, nil
}

// RegistryAt returns the metadata entry at index in one native content
// registry table (wy_registry_at). kind, owner and returned descriptor fields
// mirror wy_registry_* and wy_metadata; Name and Description are copied before
// returning. Out-of-range indices, unknown IDs/owners and invalid kinds return
// structured errors with the native status.
func RegistryAt(kind RegistryKind, owner, index uint32) (RegistryMetadata, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return RegistryMetadata{}, err
	}
	raw := cabi.Metadata{StructSize: cabi.SizeofMetadata}
	status := api.RegistryAt(uint32(kind), owner, index, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return RegistryMetadata{}, statusError("wy_registry_at", status)
	}
	return registryMetadataFromC(raw), nil
}

// RegistryGet returns the metadata entry with ID id from one native content
// registry table (wy_registry_get). kind, owner and returned descriptor fields
// mirror wy_registry_* and wy_metadata; Name and Description are copied before
// returning. Unknown IDs/owners and invalid kinds return structured errors with
// the native status.
func RegistryGet(kind RegistryKind, owner, id uint32) (RegistryMetadata, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return RegistryMetadata{}, err
	}
	raw := cabi.Metadata{StructSize: cabi.SizeofMetadata}
	status := api.RegistryGet(uint32(kind), owner, id, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return RegistryMetadata{}, statusError("wy_registry_get", status)
	}
	return registryMetadataFromC(raw), nil
}

func registryMetadataFromC(raw cabi.Metadata) RegistryMetadata {
	return RegistryMetadata{
		Kind:        RegistryKind(raw.Kind),
		ID:          raw.ID,
		Owner:       raw.Owner,
		Flags:       raw.Flags,
		ValueKind:   ValueKind(raw.ValueKind),
		EventClass:  raw.EventClass,
		BaseType:    raw.BaseType,
		Name:        decodeCStr(raw.Name),
		Description: decodeCStr(raw.Description),
		MinI64:      raw.MinI64,
		MaxI64:      raw.MaxI64,
	}
}
