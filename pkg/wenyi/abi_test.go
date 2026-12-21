// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestABIConstants(t *testing.T) {
	if ABIFeatureLevel != 1 || cabi.ABIFeatureLevel != 1 {
		t.Fatalf("ABI feature level = %d/%d, want 1", ABIFeatureLevel, cabi.ABIFeatureLevel)
	}
	features := []struct {
		got  ABIFeature
		want uint64
	}{
		{ABIFeatureComponentRuntime, 0},
		{ABIFeatureContentRegistry, 1},
		{ABIFeatureStylePrimitives, 2},
		{ABIFeatureTextInput, 3},
		{ABIFeatureComponentSubscriptions, 4},
		{ABIFeature2DAnimation, 5},
		{ABIFeatureDiagnostics, 6},
		{ABIFeature3D, 7},
		{ABIFeatureContextPost, 8},
		{ABIFeatureAppSubscriptions, 9},
		{ABIFeatureAppDefinedTypes, 10},
	}
	for _, tc := range features {
		if uint64(tc.got) != tc.want {
			t.Errorf("ABI feature constant = %d, want %d", tc.got, tc.want)
		}
	}
	if cabi.FeatureComponentRuntime != 0 || cabi.FeatureContentRegistry != 1 ||
		cabi.FeatureStylePrimitives != 2 || cabi.FeatureTextInput != 3 ||
		cabi.FeatureComponentSubscriptions != 4 || cabi.Feature2DAnimation != 5 ||
		cabi.FeatureDiagnostics != 6 || cabi.Feature3D != 7 ||
		cabi.FeatureContextPost != 8 || cabi.FeatureAppSubscriptions != 9 ||
		cabi.FeatureAppDefinedTypes != 10 {
		t.Fatal("cabi feature constants do not match WY_FEATURE_*")
	}
}

func TestABICheckSupportsAndIdentityStrings(t *testing.T) {
	info, err := QueryABIInfo()
	if err != nil {
		t.Fatalf("QueryABIInfo: %v", err)
	}

	// A zero request asks for ABI 0.0.0 with no features and must be compatible
	// with the loaded library.
	report, err := CheckABI(ABIRequest{})
	if err != nil {
		t.Fatalf("CheckABI zero request: %v", err)
	}
	if report.Status != StatusOK {
		t.Fatalf("zero request report status = %s, want WY_OK", report.Status.Name())
	}
	if report.LibraryMajor != info.Major || report.LibraryMinor != info.Minor ||
		report.LibraryRevision != info.Revision || report.LibraryFeatureLevel != info.FeatureLevel {
		t.Fatalf("zero request report = %+v, want library fields from %+v", report, info)
	}
	if report.MissingFeatures != [4]uint64{} {
		t.Fatalf("zero request missing features = %v, want zero", report.MissingFeatures)
	}

	// The exact library version with supported features is compatible.
	exact := ABIRequest{Major: info.Major, Minor: info.Minor, Revision: info.Revision}
	exact.RequiredFeatures[0] = 1<<uint(ABIFeatureComponentRuntime) | 1<<uint(ABIFeatureContentRegistry)
	report, err = CheckABI(exact)
	if err != nil {
		t.Fatalf("CheckABI exact request: %v", err)
	}
	if report.Status != StatusOK || report.MissingFeatures != [4]uint64{} {
		t.Fatalf("exact request report = %+v, want OK without missing features", report)
	}

	// Every requested version component newer than the library is rejected
	// with StatusABITooOld and a populated report.
	versionMismatches := []ABIRequest{
		{Major: info.Major + 1, Minor: info.Minor, Revision: info.Revision},
		{Major: info.Major, Minor: info.Minor + 1, Revision: info.Revision},
		{Major: info.Major, Minor: info.Minor, Revision: info.Revision + 1},
	}
	for _, request := range versionMismatches {
		report, err := CheckABI(request)
		assertABIStatusError(t, err, StatusABITooOld)
		if report.Status != StatusABITooOld {
			t.Fatalf("CheckABI(%+v) report status = %s, want WY_ERR_ABI_TOO_OLD", request, report.Status.Name())
		}
		if report.LibraryMajor != info.Major || report.LibraryMinor != info.Minor ||
			report.LibraryRevision != info.Revision || report.LibraryFeatureLevel != info.FeatureLevel {
			t.Fatalf("CheckABI(%+v) report library fields = %+v, want %+v", request, report, info)
		}
		if report.MissingFeatures != [4]uint64{} {
			t.Fatalf("CheckABI(%+v) missing features = %v, want zero", request, report.MissingFeatures)
		}
	}

	// Requested feature bits beyond the supported set and across all four
	// capability words are reported in MissingFeatures without reporting the
	// supported bits from the same request.
	missingFeature := ABIFeature(200)
	missingRequest := exact
	missingRequest.RequiredFeatures[missingFeature/64] |= 1 << (uint64(missingFeature) % 64)
	report, err = CheckABI(missingRequest)
	assertABIStatusError(t, err, StatusABIFeatureMissing)
	if report.Status != StatusABIFeatureMissing {
		t.Fatalf("missing feature report status = %s, want WY_ERR_ABI_FEATURE_MISSING", report.Status.Name())
	}
	wantMissing := [4]uint64{}
	wantMissing[missingFeature/64] = 1 << (uint64(missingFeature) % 64)
	if report.MissingFeatures != wantMissing {
		t.Fatalf("missing features = %v, want %v", report.MissingFeatures, wantMissing)
	}
	if report.LibraryMajor != info.Major || report.LibraryMinor != info.Minor ||
		report.LibraryRevision != info.Revision || report.LibraryFeatureLevel != info.FeatureLevel {
		t.Fatalf("missing feature report library fields = %+v, want %+v", report, info)
	}

	// SupportsABI mirrors the native feature table and the identity capability
	// mask; known supported features report true, 3D and out-of-range bits false.
	for feature := ABIFeature(0); feature <= ABIFeature(10); feature++ {
		want := info.Capabilities[feature/64]&(uint64(1)<<(uint64(feature)%64)) != 0
		if got := SupportsABI(feature); got != want {
			t.Errorf("SupportsABI(%d) = %v, want %v from ABIInfo.Capabilities", feature, got, want)
		}
	}
	if !SupportsABI(ABIFeatureComponentRuntime) || !SupportsABI(ABIFeatureContentRegistry) {
		t.Fatal("SupportsABI reports core component/registry features unavailable")
	}
	if !SupportsABI(ABIFeature3D) {
		t.Fatal("SupportsABI(ABIFeature3D) = false, want true for the live 3D tier")
	}
	if SupportsABI(ABIFeature(256)) || SupportsABI(^ABIFeature(0)) {
		t.Fatal("SupportsABI accepted an out-of-range feature bit")
	}

	// Dedicated identity-string helpers return copied strings matching the
	// wy_abi_query snapshot.
	buildID, err := ABIBuildID()
	if err != nil {
		t.Fatalf("ABIBuildID: %v", err)
	}
	if buildID == "" || buildID != info.BuildID {
		t.Fatalf("ABIBuildID = %q, want ABIInfo.BuildID %q", buildID, info.BuildID)
	}
	lockHash, err := ABILockHash()
	if err != nil {
		t.Fatalf("ABILockHash: %v", err)
	}
	if lockHash == "" || lockHash != info.LockHash {
		t.Fatalf("ABILockHash = %q, want ABIInfo.LockHash %q", lockHash, info.LockHash)
	}
	if buildID == lockHash {
		t.Fatal("build ID and lock hash unexpectedly equal")
	}
	buildID2, err := ABIBuildID()
	if err != nil || buildID2 != buildID {
		t.Fatalf("second ABIBuildID = %q, %v; want %q", buildID2, err, buildID)
	}
	lockHash2, err := ABILockHash()
	if err != nil || lockHash2 != lockHash {
		t.Fatalf("second ABILockHash = %q, %v; want %q", lockHash2, err, lockHash)
	}
}

func TestCallABIStringCopiesAndMapsErrors(t *testing.T) {
	backing := []byte("wenyi-build-id-123")
	got, err := callABIString("wy_abi_build_id", func(out *cabi.Str) int32 {
		out.Len = uint32(len(backing))
		out.Flags = cabi.StrStatic
		out.Data = &backing[0]
		return cabi.OK
	})
	if err != nil {
		t.Fatalf("callABIString success: %v", err)
	}
	if got != "wenyi-build-id-123" {
		t.Fatalf("callABIString = %q, want backing text", got)
	}
	backing[0] = 'X'
	if got != "wenyi-build-id-123" {
		t.Fatalf("callABIString result aliased borrowed bytes: %q", got)
	}

	empty, err := callABIString("wy_abi_lock_hash", func(out *cabi.Str) int32 {
		out.Len = 4
		out.Data = nil
		return cabi.OK
	})
	if err != nil || empty != "" {
		t.Fatalf("callABIString nil data = %q, %v; want empty string and nil error", empty, err)
	}

	_, err = callABIString("wy_abi_build_id", func(out *cabi.Str) int32 {
		return cabi.ErrInvalidArgument
	})
	requireErrorStatusOp(t, err, StatusInvalidArgument, "wy_abi_build_id")
}

func TestErrorDomainNames(t *testing.T) {
	domains := []struct {
		domain int32
		name   string
	}{
		{DomainABI, "abi"},
		{DomainArgument, "argument"},
		{DomainState, "state"},
		{DomainMemory, "memory"},
		{DomainIO, "io"},
		{DomainGPU, "gpu"},
		{DomainPlatform, "platform"},
		{DomainComponent, "component"},
		{DomainQuery, "query"},
		{DomainResource, "resource"},
		{DomainA11y, "a11y"},
		{DomainStyle, "style"},
		{DomainData, "data"},
		{DomainDialog, "dialog"},
		{DomainAnimation, "animation"},
		{DomainDiagnostics, "diagnostics"},
		{Domain3D, "3d"},
	}
	for i, tc := range domains {
		if tc.domain != int32(i+1) {
			t.Fatalf("domain constant %d = %d, want %d", i, tc.domain, i+1)
		}
		got, err := ErrorDomainName(tc.domain)
		if err != nil {
			t.Fatalf("ErrorDomainName(%d): %v", tc.domain, err)
		}
		if got != tc.name {
			t.Fatalf("ErrorDomainName(%d) = %q, want %q", tc.domain, got, tc.name)
		}
	}
	for _, unknown := range []int32{0, -1, 18, 999} {
		got, err := ErrorDomainName(unknown)
		if err != nil {
			t.Fatalf("ErrorDomainName(%d): unexpected error %v", unknown, err)
		}
		if got != "unknown" {
			t.Fatalf("ErrorDomainName(%d) = %q, want %q", unknown, got, "unknown")
		}
	}
}

func assertABIStatusError(t *testing.T, err error, want Status) {
	t.Helper()
	requireErrorStatusOp(t, err, want, "wy_abi_check")
}
