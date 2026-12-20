// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// ABIFeatureLevel mirrors WY_ABI_FEATURE_LEVEL from wenyi_components.h.
const ABIFeatureLevel uint32 = cabi.ABIFeatureLevel

// ABIFeature identifies one core C ABI feature index (WY_FEATURE_*). Values
// are feature bit indices in the 256-bit wy_caps layout, not pre-shifted masks.
type ABIFeature uint64

const (
	ABIFeatureComponentRuntime       ABIFeature = ABIFeature(cabi.FeatureComponentRuntime)
	ABIFeatureContentRegistry        ABIFeature = ABIFeature(cabi.FeatureContentRegistry)
	ABIFeatureStylePrimitives        ABIFeature = ABIFeature(cabi.FeatureStylePrimitives)
	ABIFeatureTextInput              ABIFeature = ABIFeature(cabi.FeatureTextInput)
	ABIFeatureComponentSubscriptions ABIFeature = ABIFeature(cabi.FeatureComponentSubscriptions)
	ABIFeature2DAnimation            ABIFeature = ABIFeature(cabi.Feature2DAnimation)
	ABIFeatureDiagnostics            ABIFeature = ABIFeature(cabi.FeatureDiagnostics)
	ABIFeature3D                     ABIFeature = ABIFeature(cabi.Feature3D)
	ABIFeatureContextPost            ABIFeature = ABIFeature(cabi.FeatureContextPost)
	ABIFeatureAppSubscriptions       ABIFeature = ABIFeature(cabi.FeatureAppSubscriptions)
	ABIFeatureAppDefinedTypes        ABIFeature = ABIFeature(cabi.FeatureAppDefinedTypes)
)

// ABIRequest is the compatibility requirement passed to CheckABI. Major,
// Minor and Revision mirror wy_abi_request.abi_major/abi_minor/abi_revision
// and must match the library's major version with a minor/revision no newer
// than the library's. RequiredFeatures is the 256-bit wy_caps feature mask
// (bit N is RequiredFeatures[N/64] bit N%64, using ABIFeature indices). The
// zero ABIRequest requests ABI 0.0.0 with no required features.
type ABIRequest struct {
	Major            uint32
	Minor            uint32
	Revision         uint32
	RequiredFeatures [4]uint64
}

// ABIReport is the compatibility result copied from wy_abi_report. Library
// fields always report the loaded library's ABI version and feature level;
// MissingFeatures lists required feature bits the library does not support.
// Status is the native status value from the report (StatusOK on a compatible
// request, StatusABITooOld or StatusABIFeatureMissing on a mismatch).
type ABIReport struct {
	Status              Status
	LibraryMajor        uint32
	LibraryMinor        uint32
	LibraryRevision     uint32
	LibraryFeatureLevel uint32
	MissingFeatures     [4]uint64
}

// CheckABI asks the loaded library whether it is compatible with request
// through wy_abi_check. The major version must equal the library major; within
// that major the requested minor/revision must not be newer than the
// library's; and every bit set in RequiredFeatures must be supported.
//
// It returns a nil error and StatusOK report on compatibility. On an ABI
// mismatch it returns the decoded report (including the native library
// version, feature level and MissingFeatures bits) together with a structured
// *Error carrying StatusABITooOld or StatusABIFeatureMissing. Other native
// failures return a structured *Error with their status. QueryABIInfo remains
// available as the canonical identity snapshot query.
func CheckABI(request ABIRequest) (ABIReport, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return ABIReport{}, err
	}
	rawRequest := cabi.ABIRequest{
		StructSize:       cabi.SizeofABIRequest,
		ABIMajor:         request.Major,
		ABIMinor:         request.Minor,
		ABIRevision:      request.Revision,
		RequiredFeatures: request.RequiredFeatures,
	}
	rawReport := cabi.ABIReport{StructSize: cabi.SizeofABIReport}
	status := api.ABICheck(&rawRequest, &rawReport)
	runtime.KeepAlive(&rawRequest)
	runtime.KeepAlive(&rawReport)
	report := abiReportFromC(rawReport)
	if status != cabi.OK {
		return report, statusError("wy_abi_check", status)
	}
	return report, nil
}

// SupportsABI reports whether the loaded library supports feature
// (wy_abi_supports). Feature indices outside 0..255, unknown feature bits and
// unavailable libraries report false. QueryABIInfo additionally exposes the
// full 256-bit capability mask.
func SupportsABI(feature ABIFeature) bool {
	api, err := ensureLoaded("")
	if err != nil || api == nil {
		return false
	}
	return api.ABISupports(uint64(feature)) != 0
}

// ABIBuildID returns the loaded library's ABI build identifier through
// wy_abi_build_id. The native record borrows static library storage; the
// returned Go string is copied before returning. QueryABIInfo also reports the
// same identifier in ABIInfo.BuildID.
func ABIBuildID() (string, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	return callABIString("wy_abi_build_id", func(out *cabi.Str) int32 {
		return api.ABIBuildID(out)
	})
}

// ABILockHash returns the loaded library's public ABI lock hash through
// wy_abi_lock_hash. The native record borrows static library storage; the
// returned Go string is copied before returning. QueryABIInfo also reports the
// same value in ABIInfo.LockHash.
func ABILockHash() (string, error) {
	api, err := ensureLoaded("")
	if err != nil {
		return "", err
	}
	return callABIString("wy_abi_lock_hash", func(out *cabi.Str) int32 {
		return api.ABILockHash(out)
	})
}

// callABIString invokes one of the wy_str-returning ABI/error helpers and
// copies the borrowed bytes into a Go string before returning.
func callABIString(op string, call func(out *cabi.Str) int32) (string, error) {
	var out cabi.Str
	status := call(&out)
	runtime.KeepAlive(&out)
	if status != cabi.OK {
		return "", statusError(op, status)
	}
	return decodeCStr(out), nil
}

func abiReportFromC(raw cabi.ABIReport) ABIReport {
	return ABIReport{
		Status:              Status(raw.Status),
		LibraryMajor:        raw.LibraryMajor,
		LibraryMinor:        raw.LibraryMinor,
		LibraryRevision:     raw.LibraryRevision,
		LibraryFeatureLevel: raw.LibraryFeatureLevel,
		MissingFeatures:     raw.MissingFeatures,
	}
}
