// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"math"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func near32(a, b float32) bool {
	d := float64(a) - float64(b)
	return math.Abs(d) < 0.1
}

func TestSyncedT1ConstantsAndRecords(t *testing.T) {
	props := []struct {
		name string
		got  Property
		cabi uint32
		want uint32
	}{
		{"PropCollisionPadding", PropCollisionPadding, cabi.PropCollisionPadding, 0x060C},
		{"PropArrowSize", PropArrowSize, cabi.PropArrowSize, 0x060D},
		{"PropMatchAnchorWidth", PropMatchAnchorWidth, cabi.PropMatchAnchorWidth, 0x060E},
		{"PropOverlayRTL", PropOverlayRTL, cabi.PropOverlayRTL, 0x060F},
		{"PropOverlayZ", PropOverlayZ, cabi.PropOverlayZ, 0x0610},
		{"PropCloseOnFocusLoss", PropCloseOnFocusLoss, cabi.PropCloseOnFocusLoss, 0x0611},
		{"PropScrollLock", PropScrollLock, cabi.PropScrollLock, 0x0612},
		{"PropReturnFocusFallback", PropReturnFocusFallback, cabi.PropReturnFocusFallback, 0x0613},
		{"PropLastDismissReason", PropLastDismissReason, cabi.PropLastDismissReason, 0x0614},
		{"PropOverlayInert", PropOverlayInert, cabi.PropOverlayInert, 0x0615},
		{"PropTrigger", PropTrigger, cabi.PropTrigger, 0x0616},
		{"PropCompositeOrientation", PropCompositeOrientation, cabi.PropCompositeOrientation, 0x0904},
		{"PropCompositeLoop", PropCompositeLoop, cabi.PropCompositeLoop, 0x0905},
		{"PropCompositeSelectionMode", PropCompositeSelectionMode, cabi.PropCompositeSelectionMode, 0x0906},
		{"PropCompositeFollowFocus", PropCompositeFollowFocus, cabi.PropCompositeFollowFocus, 0x0907},
		{"PropCompositeFollowSelection", PropCompositeFollowSelection, cabi.PropCompositeFollowSelection, 0x0908},
		{"PropCompositeRTL", PropCompositeRTL, cabi.PropCompositeRTL, 0x0909},
		{"PropCompositeTypeahead", PropCompositeTypeahead, cabi.PropCompositeTypeahead, 0x090A},
		{"PropCompositePageStride", PropCompositePageStride, cabi.PropCompositePageStride, 0x090B},
		{"PropCompositeActiveIndex", PropCompositeActiveIndex, cabi.PropCompositeActiveIndex, 0x090C},
		{"PropCompositeItemKey", PropCompositeItemKey, cabi.PropCompositeItemKey, 0x090D},
		{"PropA11yLabelledBy", PropA11yLabelledBy, cabi.PropA11yLabelledBy, 0x0B06},
		{"PropA11yDescribedBy", PropA11yDescribedBy, cabi.PropA11yDescribedBy, 0x0B07},
		{"PropA11yControls", PropA11yControls, cabi.PropA11yControls, 0x0B08},
		{"PropA11yOwns", PropA11yOwns, cabi.PropA11yOwns, 0x0B09},
		{"PropA11yActiveDescendant", PropA11yActiveDescendant, cabi.PropA11yActiveDescendant, 0x0B0A},
		{"PropInvalid", PropInvalid, cabi.PropInvalid, 0x0B0B},
		{"PropRequired", PropRequired, cabi.PropRequired, 0x0B0C},
		{"PropPresencePhase", PropPresencePhase, cabi.PropPresencePhase, 0x0F01},
		{"PropPresenceEnterMS", PropPresenceEnterMS, cabi.PropPresenceEnterMS, 0x0F02},
		{"PropPresenceExitMS", PropPresenceExitMS, cabi.PropPresenceExitMS, 0x0F03},
		{"PropPresenceHideOnExit", PropPresenceHideOnExit, cabi.PropPresenceHideOnExit, 0x0F04},
	}
	for _, tc := range props {
		if uint32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Errorf("%s public/cabi = %#x/%#x, want %#x", tc.name, uint32(tc.got), tc.cabi, tc.want)
		}
	}

	actions := []struct {
		name string
		got  Action
		cabi uint32
		want uint32
	}{
		{"ActionDismissReason", ActionDismissReason, cabi.ActionDismissReason, 0x0039},
		{"ActionAttachTrigger", ActionAttachTrigger, cabi.ActionAttachTrigger, 0x003A},
		{"ActionDetachTrigger", ActionDetachTrigger, cabi.ActionDetachTrigger, 0x003B},
		{"ActionCompositeSetActive", ActionCompositeSetActive, cabi.ActionCompositeSetActive, 0x003C},
		{"ActionCompositeHome", ActionCompositeHome, cabi.ActionCompositeHome, 0x003D},
		{"ActionCompositeEnd", ActionCompositeEnd, cabi.ActionCompositeEnd, 0x003E},
		{"ActionCompositePageUp", ActionCompositePageUp, cabi.ActionCompositePageUp, 0x003F},
		{"ActionCompositePageDown", ActionCompositePageDown, cabi.ActionCompositePageDown, 0x0040},
		{"ActionCompositeTypeahead", ActionCompositeTypeahead, cabi.ActionCompositeTypeahead, 0x0041},
		{"ActionCompositeSelect", ActionCompositeSelect, cabi.ActionCompositeSelect, 0x0042},
		{"ActionCompositeSelectAll", ActionCompositeSelectAll, cabi.ActionCompositeSelectAll, 0x0043},
		{"ActionPresenceShow", ActionPresenceShow, cabi.ActionPresenceShow, 0x0044},
		{"ActionPresenceHide", ActionPresenceHide, cabi.ActionPresenceHide, 0x0045},
		{"ActionSlotAttach", ActionSlotAttach, cabi.ActionSlotAttach, 0x0046},
		{"ActionSlotDetach", ActionSlotDetach, cabi.ActionSlotDetach, 0x0047},
		{"ActionSlotClear", ActionSlotClear, cabi.ActionSlotClear, 0x0048},
	}
	for _, tc := range actions {
		if uint32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Errorf("%s public/cabi = %#x/%#x, want %#x", tc.name, uint32(tc.got), tc.cabi, tc.want)
		}
	}

	events := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"EventDismissRequested", EventDismissRequested, 0x011C},
		{"EventTriggerChanged", EventTriggerChanged, 0x011D},
		{"EventCompositeActiveChanged", EventCompositeActiveChanged, 0x011E},
		{"EventCompositeSelectionChanged", EventCompositeSelectionChanged, 0x011F},
		{"EventPresencePhaseChanged", EventPresencePhaseChanged, 0x0120},
		{"EventPresenceEnterCompleted", EventPresenceEnterCompleted, 0x0121},
		{"EventPresenceExitCompleted", EventPresenceExitCompleted, 0x0122},
		{"EventSlotChanged", EventSlotChanged, 0x0123},
		{"EventInvalidChanged", EventInvalidChanged, 0x0124},
	}
	for _, tc := range events {
		if tc.got != tc.want {
			t.Errorf("%s = %#x, want %#x", tc.name, tc.got, tc.want)
		}
	}

	queries := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"QueryTextCaretAt", QueryTextCaretAt, 0x0101},
		{"QueryTextOffsetAt", QueryTextOffsetAt, 0x0102},
		{"QueryCaretRect", QueryCaretRect, 0x0103},
		{"QuerySelectionRects", QuerySelectionRects, 0x0104},
		{"QueryLineCount", QueryLineCount, 0x0105},
		{"QueryLineMetrics", QueryLineMetrics, 0x0106},
		{"QueryTextMetrics", QueryTextMetrics, 0x0107},
		{"QueryOverlayLayer", QueryOverlayLayer, 0x0A01},
		{"QueryOverlayPlacement", QueryOverlayPlacement, 0x0A02},
		{"QueryCompositeState", QueryCompositeState, 0x0A03},
		{"QueryCompositeItem", QueryCompositeItem, 0x0A04},
		{"QueryPresence", QueryPresence, 0x0A05},
		{"QueryA11yRelations", QueryA11yRelations, 0x0A06},
	}
	for _, tc := range queries {
		if tc.got != tc.want {
			t.Errorf("%s = %#x, want %#x", tc.name, tc.got, tc.want)
		}
	}

	reasons := []struct {
		got  OverlayDismissReason
		cabi int32
		want int32
	}{
		{OverlayDismissReasonNone, cabi.OverlayDismissReasonNone, 0},
		{OverlayDismissReasonProgrammatic, cabi.OverlayDismissReasonProgrammatic, 1},
		{OverlayDismissReasonEscape, cabi.OverlayDismissReasonEscape, 2},
		{OverlayDismissReasonOutsidePointer, cabi.OverlayDismissReasonOutsidePointer, 3},
		{OverlayDismissReasonTriggerToggle, cabi.OverlayDismissReasonTriggerToggle, 4},
		{OverlayDismissReasonFocusLoss, cabi.OverlayDismissReasonFocusLoss, 5},
		{OverlayDismissReasonAncestorClose, cabi.OverlayDismissReasonAncestorClose, 6},
		{OverlayDismissReasonDestroy, cabi.OverlayDismissReasonDestroy, 7},
		{OverlayDismissReasonAnchorDestroyed, cabi.OverlayDismissReasonAnchorDestroyed, 8},
		{OverlayDismissReasonTriggerDestroyed, cabi.OverlayDismissReasonTriggerDestroyed, 9},
	}
	for _, tc := range reasons {
		if int32(tc.got) != tc.want || tc.cabi != tc.want {
			t.Errorf("OverlayDismissReason = %d/%d, want %d", tc.got, tc.cabi, tc.want)
		}
	}

	flags := []struct {
		name   string
		public uint32
		cabi   uint32
		want   uint32
	}{
		{"OverlayDismissPolicyEscape", OverlayDismissPolicyEscape, cabi.OverlayDismissPolicyEscape, 1 << 0},
		{"OverlayDismissPolicyOutsidePointer", OverlayDismissPolicyOutsidePointer, cabi.OverlayDismissPolicyOutsidePointer, 1 << 1},
		{"OverlayDismissPolicyFocusLoss", OverlayDismissPolicyFocusLoss, cabi.OverlayDismissPolicyFocusLoss, 1 << 2},
		{"OverlayDismissPolicyAncestorClose", OverlayDismissPolicyAncestorClose, cabi.OverlayDismissPolicyAncestorClose, 1 << 3},
		{"OverlayPlacementFlagFlippedX", OverlayPlacementFlagFlippedX, cabi.OverlayPlacementFlagFlippedX, 1 << 0},
		{"OverlayPlacementFlagFlippedY", OverlayPlacementFlagFlippedY, cabi.OverlayPlacementFlagFlippedY, 1 << 1},
		{"OverlayPlacementFlagShiftedX", OverlayPlacementFlagShiftedX, cabi.OverlayPlacementFlagShiftedX, 1 << 2},
		{"OverlayPlacementFlagShiftedY", OverlayPlacementFlagShiftedY, cabi.OverlayPlacementFlagShiftedY, 1 << 3},
		{"OverlayPlacementFlagRTL", OverlayPlacementFlagRTL, cabi.OverlayPlacementFlagRTL, 1 << 4},
		{"OverlayPlacementFlagMatchWidth", OverlayPlacementFlagMatchWidth, cabi.OverlayPlacementFlagMatchWidth, 1 << 5},
		{"OverlayPlacementFlagArrow", OverlayPlacementFlagArrow, cabi.OverlayPlacementFlagArrow, 1 << 6},
		{"OverlayPlacementFlagClamped", OverlayPlacementFlagClamped, cabi.OverlayPlacementFlagClamped, 1 << 7},
		{"OverlayPlacementFlagAnchorPoint", OverlayPlacementFlagAnchorPoint, cabi.OverlayPlacementFlagAnchorPoint, 1 << 8},
		{"OverlayLayerFlagOpen", OverlayLayerFlagOpen, cabi.OverlayLayerFlagOpen, 1 << 0},
		{"OverlayLayerFlagModal", OverlayLayerFlagModal, cabi.OverlayLayerFlagModal, 1 << 1},
		{"OverlayLayerFlagFocusTrap", OverlayLayerFlagFocusTrap, cabi.OverlayLayerFlagFocusTrap, 1 << 2},
		{"OverlayLayerFlagScrollLock", OverlayLayerFlagScrollLock, cabi.OverlayLayerFlagScrollLock, 1 << 3},
		{"OverlayLayerFlagTopmost", OverlayLayerFlagTopmost, cabi.OverlayLayerFlagTopmost, 1 << 4},
		{"OverlayLayerFlagTopTrapping", OverlayLayerFlagTopTrapping, cabi.OverlayLayerFlagTopTrapping, 1 << 5},
		{"OverlayLayerFlagTopScrollLock", OverlayLayerFlagTopScrollLock, cabi.OverlayLayerFlagTopScrollLock, 1 << 6},
		{"OverlayLayerFlagInert", OverlayLayerFlagInert, cabi.OverlayLayerFlagInert, 1 << 7},
		{"CompositeItemFocused", CompositeItemFocused, cabi.CompositeItemFocused, 1 << 0},
		{"CompositeItemActive", CompositeItemActive, cabi.CompositeItemActive, 1 << 1},
		{"CompositeItemSelected", CompositeItemSelected, cabi.CompositeItemSelected, 1 << 2},
		{"CompositeItemDisabled", CompositeItemDisabled, cabi.CompositeItemDisabled, 1 << 3},
		{"CompositeItemHidden", CompositeItemHidden, cabi.CompositeItemHidden, 1 << 4},
		{"CompositeItemRangeAnchor", CompositeItemRangeAnchor, cabi.CompositeItemRangeAnchor, 1 << 5},
		{"A11yFlagDisabled", A11yFlagDisabled, cabi.A11yFlagDisabled, 1 << 0},
		{"A11yFlagChecked", A11yFlagChecked, cabi.A11yFlagChecked, 1 << 1},
		{"A11yFlagSelected", A11yFlagSelected, cabi.A11yFlagSelected, 1 << 2},
		{"A11yFlagExpanded", A11yFlagExpanded, cabi.A11yFlagExpanded, 1 << 3},
		{"A11yFlagFocusable", A11yFlagFocusable, cabi.A11yFlagFocusable, 1 << 4},
		{"A11yFlagHidden", A11yFlagHidden, cabi.A11yFlagHidden, 1 << 5},
		{"A11yFlagSecure", A11yFlagSecure, cabi.A11yFlagSecure, 1 << 6},
		{"A11yFlagHasPopup", A11yFlagHasPopup, cabi.A11yFlagHasPopup, 1 << 7},
		{"A11yFlagModal", A11yFlagModal, cabi.A11yFlagModal, 1 << 8},
		{"A11yFlagRequired", A11yFlagRequired, cabi.A11yFlagRequired, 1 << 9},
		{"A11yFlagInvalid", A11yFlagInvalid, cabi.A11yFlagInvalid, 1 << 10},
	}
	for _, tc := range flags {
		if tc.public != tc.want || tc.cabi != tc.want {
			t.Errorf("%s public/cabi = %#x/%#x, want %#x", tc.name, tc.public, tc.cabi, tc.want)
		}
	}

	if int32(CompositeOrientationBoth) != 0 || cabi.CompositeOrientationBoth != 0 ||
		int32(CompositeOrientationHorizontal) != 1 || cabi.CompositeOrientationHorizontal != 1 ||
		int32(CompositeOrientationVertical) != 2 || cabi.CompositeOrientationVertical != 2 {
		t.Fatal("composite orientation constants drift")
	}
	if int32(CompositeSelectionNone) != 0 || cabi.CompositeSelectionNone != 0 ||
		int32(CompositeSelectionSingle) != 1 || cabi.CompositeSelectionSingle != 1 ||
		int32(CompositeSelectionMultiple) != 2 || cabi.CompositeSelectionMultiple != 2 ||
		int32(CompositeSelectionRange) != 3 || cabi.CompositeSelectionRange != 3 {
		t.Fatal("composite selection constants drift")
	}
	if int32(PresencePhaseHidden) != 0 || cabi.PresencePhaseHidden != 0 ||
		int32(PresencePhaseEntering) != 1 || cabi.PresencePhaseEntering != 1 ||
		int32(PresencePhaseVisible) != 2 || cabi.PresencePhaseVisible != 2 ||
		int32(PresencePhaseExiting) != 3 || cabi.PresencePhaseExiting != 3 {
		t.Fatal("presence phase constants drift")
	}
	if uint32(DiagCoreOverlay) != 18 || cabi.DiagCoreOverlay != 18 ||
		uint32(DiagCoreMotion) != 19 || cabi.DiagCoreMotion != 19 {
		t.Fatal("diagnostics overlay/motion categories drift")
	}

	records := []struct {
		name string
		size uint32
		min  uint32
		want uint32
	}{
		{"OverlayPlacement", cabi.SizeofOverlayPlacement, cabi.OverlayPlacementMinSize, 144},
		{"OverlayLayer", cabi.SizeofOverlayLayer, cabi.OverlayLayerMinSize, 112},
		{"CompositeState", cabi.SizeofCompositeState, cabi.CompositeStateMinSize, 104},
		{"CompositeItem", cabi.SizeofCompositeItem, cabi.CompositeItemMinSize, 64},
		{"PresenceState", cabi.SizeofPresenceState, cabi.PresenceStateMinSize, 80},
		{"A11yRelations", cabi.SizeofA11yRelations, cabi.A11yRelationsMinSize, 88},
	}
	for _, tc := range records {
		if tc.size != tc.want || tc.min != tc.want {
			t.Errorf("%s size/min = %d/%d, want %d", tc.name, tc.size, tc.min, tc.want)
		}
	}
	if cabi.SizeofOverlayPlacement != uint32(unsafe.Sizeof(cabi.OverlayPlacement{})) {
		t.Fatal("OverlayPlacement Sizeof var disagrees with unsafe.Sizeof")
	}
}

func TestT1HeaderConstantsDrift(t *testing.T) {
	root := findWenyiCheckout(t)
	components := readWenyiHeader(t, root, "include/wenyi/wenyi_components.h")
	core := readWenyiHeader(t, root, "include/wenyi/wenyi.h")
	diagnostics := readWenyiHeader(t, root, "include/wenyi/wenyi_diagnostics.h")

	check := func(header, name string, public, cabiValue uint32) {
		t.Helper()
		expression, ok := cHeaderValue(header, name)
		if !ok {
			t.Errorf("%s not found in public wenyi headers", name)
			return
		}
		parsed, ok := parseCInteger(expression)
		if !ok {
			t.Errorf("cannot parse %s = %q", name, expression)
			return
		}
		if uint32(parsed) != public {
			t.Errorf("%s = %d, public constant = %d", name, parsed, public)
		}
		if uint32(parsed) != cabiValue {
			t.Errorf("%s = %d, internal/cabi constant = %d", name, parsed, cabiValue)
		}
	}

	actions := []struct {
		header string
		public Action
		cabi   uint32
	}{
		{"WY_ACTION_DISMISS_REASON", ActionDismissReason, cabi.ActionDismissReason},
		{"WY_ACTION_ATTACH_TRIGGER", ActionAttachTrigger, cabi.ActionAttachTrigger},
		{"WY_ACTION_DETACH_TRIGGER", ActionDetachTrigger, cabi.ActionDetachTrigger},
		{"WY_ACTION_COMPOSITE_SET_ACTIVE", ActionCompositeSetActive, cabi.ActionCompositeSetActive},
		{"WY_ACTION_COMPOSITE_HOME", ActionCompositeHome, cabi.ActionCompositeHome},
		{"WY_ACTION_COMPOSITE_END", ActionCompositeEnd, cabi.ActionCompositeEnd},
		{"WY_ACTION_COMPOSITE_PAGE_UP", ActionCompositePageUp, cabi.ActionCompositePageUp},
		{"WY_ACTION_COMPOSITE_PAGE_DOWN", ActionCompositePageDown, cabi.ActionCompositePageDown},
		{"WY_ACTION_COMPOSITE_TYPEAHEAD", ActionCompositeTypeahead, cabi.ActionCompositeTypeahead},
		{"WY_ACTION_COMPOSITE_SELECT", ActionCompositeSelect, cabi.ActionCompositeSelect},
		{"WY_ACTION_COMPOSITE_SELECT_ALL", ActionCompositeSelectAll, cabi.ActionCompositeSelectAll},
		{"WY_ACTION_PRESENCE_SHOW", ActionPresenceShow, cabi.ActionPresenceShow},
		{"WY_ACTION_PRESENCE_HIDE", ActionPresenceHide, cabi.ActionPresenceHide},
		{"WY_ACTION_SLOT_ATTACH", ActionSlotAttach, cabi.ActionSlotAttach},
		{"WY_ACTION_SLOT_DETACH", ActionSlotDetach, cabi.ActionSlotDetach},
		{"WY_ACTION_SLOT_CLEAR", ActionSlotClear, cabi.ActionSlotClear},
	}
	for _, tc := range actions {
		check(components, tc.header, uint32(tc.public), tc.cabi)
	}

	overlayChecks := []struct {
		header string
		public uint32
		cabi   uint32
	}{
		{"WY_OVERLAY_DISMISS_REASON_NONE", uint32(OverlayDismissReasonNone), uint32(cabi.OverlayDismissReasonNone)},
		{"WY_OVERLAY_DISMISS_REASON_PROGRAMMATIC", uint32(OverlayDismissReasonProgrammatic), uint32(cabi.OverlayDismissReasonProgrammatic)},
		{"WY_OVERLAY_DISMISS_REASON_ESCAPE", uint32(OverlayDismissReasonEscape), uint32(cabi.OverlayDismissReasonEscape)},
		{"WY_OVERLAY_DISMISS_REASON_OUTSIDE_POINTER", uint32(OverlayDismissReasonOutsidePointer), uint32(cabi.OverlayDismissReasonOutsidePointer)},
		{"WY_OVERLAY_DISMISS_REASON_TRIGGER_TOGGLE", uint32(OverlayDismissReasonTriggerToggle), uint32(cabi.OverlayDismissReasonTriggerToggle)},
		{"WY_OVERLAY_DISMISS_REASON_FOCUS_LOSS", uint32(OverlayDismissReasonFocusLoss), uint32(cabi.OverlayDismissReasonFocusLoss)},
		{"WY_OVERLAY_DISMISS_REASON_ANCESTOR_CLOSE", uint32(OverlayDismissReasonAncestorClose), uint32(cabi.OverlayDismissReasonAncestorClose)},
		{"WY_OVERLAY_DISMISS_REASON_DESTROY", uint32(OverlayDismissReasonDestroy), uint32(cabi.OverlayDismissReasonDestroy)},
		{"WY_OVERLAY_DISMISS_REASON_ANCHOR_DESTROYED", uint32(OverlayDismissReasonAnchorDestroyed), uint32(cabi.OverlayDismissReasonAnchorDestroyed)},
		{"WY_OVERLAY_DISMISS_REASON_TRIGGER_DESTROYED", uint32(OverlayDismissReasonTriggerDestroyed), uint32(cabi.OverlayDismissReasonTriggerDestroyed)},
		{"WY_OVERLAY_DISMISS_POLICY_ESCAPE", OverlayDismissPolicyEscape, cabi.OverlayDismissPolicyEscape},
		{"WY_OVERLAY_DISMISS_POLICY_OUTSIDE_POINTER", OverlayDismissPolicyOutsidePointer, cabi.OverlayDismissPolicyOutsidePointer},
		{"WY_OVERLAY_DISMISS_POLICY_FOCUS_LOSS", OverlayDismissPolicyFocusLoss, cabi.OverlayDismissPolicyFocusLoss},
		{"WY_OVERLAY_DISMISS_POLICY_ANCESTOR_CLOSE", OverlayDismissPolicyAncestorClose, cabi.OverlayDismissPolicyAncestorClose},
		{"WY_OVERLAY_PLACEMENT_FLAG_FLIPPED_X", OverlayPlacementFlagFlippedX, cabi.OverlayPlacementFlagFlippedX},
		{"WY_OVERLAY_PLACEMENT_FLAG_FLIPPED_Y", OverlayPlacementFlagFlippedY, cabi.OverlayPlacementFlagFlippedY},
		{"WY_OVERLAY_PLACEMENT_FLAG_SHIFTED_X", OverlayPlacementFlagShiftedX, cabi.OverlayPlacementFlagShiftedX},
		{"WY_OVERLAY_PLACEMENT_FLAG_SHIFTED_Y", OverlayPlacementFlagShiftedY, cabi.OverlayPlacementFlagShiftedY},
		{"WY_OVERLAY_PLACEMENT_FLAG_RTL", OverlayPlacementFlagRTL, cabi.OverlayPlacementFlagRTL},
		{"WY_OVERLAY_PLACEMENT_FLAG_MATCH_WIDTH", OverlayPlacementFlagMatchWidth, cabi.OverlayPlacementFlagMatchWidth},
		{"WY_OVERLAY_PLACEMENT_FLAG_ARROW", OverlayPlacementFlagArrow, cabi.OverlayPlacementFlagArrow},
		{"WY_OVERLAY_PLACEMENT_FLAG_CLAMPED", OverlayPlacementFlagClamped, cabi.OverlayPlacementFlagClamped},
		{"WY_OVERLAY_PLACEMENT_FLAG_ANCHOR_POINT", OverlayPlacementFlagAnchorPoint, cabi.OverlayPlacementFlagAnchorPoint},
		{"WY_OVERLAY_LAYER_FLAG_OPEN", OverlayLayerFlagOpen, cabi.OverlayLayerFlagOpen},
		{"WY_OVERLAY_LAYER_FLAG_MODAL", OverlayLayerFlagModal, cabi.OverlayLayerFlagModal},
		{"WY_OVERLAY_LAYER_FLAG_FOCUS_TRAP", OverlayLayerFlagFocusTrap, cabi.OverlayLayerFlagFocusTrap},
		{"WY_OVERLAY_LAYER_FLAG_SCROLL_LOCK", OverlayLayerFlagScrollLock, cabi.OverlayLayerFlagScrollLock},
		{"WY_OVERLAY_LAYER_FLAG_TOPMOST", OverlayLayerFlagTopmost, cabi.OverlayLayerFlagTopmost},
		{"WY_OVERLAY_LAYER_FLAG_TOP_TRAPPING", OverlayLayerFlagTopTrapping, cabi.OverlayLayerFlagTopTrapping},
		{"WY_OVERLAY_LAYER_FLAG_TOP_SCROLL_LOCK", OverlayLayerFlagTopScrollLock, cabi.OverlayLayerFlagTopScrollLock},
		{"WY_OVERLAY_LAYER_FLAG_INERT", OverlayLayerFlagInert, cabi.OverlayLayerFlagInert},
	}
	for _, tc := range overlayChecks {
		check(components, tc.header, tc.public, tc.cabi)
	}

	compositeChecks := []struct {
		header string
		public uint32
		cabi   uint32
	}{
		{"WY_COMPOSITE_ORIENTATION_BOTH", uint32(CompositeOrientationBoth), uint32(cabi.CompositeOrientationBoth)},
		{"WY_COMPOSITE_ORIENTATION_HORIZONTAL", uint32(CompositeOrientationHorizontal), uint32(cabi.CompositeOrientationHorizontal)},
		{"WY_COMPOSITE_ORIENTATION_VERTICAL", uint32(CompositeOrientationVertical), uint32(cabi.CompositeOrientationVertical)},
		{"WY_COMPOSITE_SELECTION_NONE", uint32(CompositeSelectionNone), uint32(cabi.CompositeSelectionNone)},
		{"WY_COMPOSITE_SELECTION_SINGLE", uint32(CompositeSelectionSingle), uint32(cabi.CompositeSelectionSingle)},
		{"WY_COMPOSITE_SELECTION_MULTIPLE", uint32(CompositeSelectionMultiple), uint32(cabi.CompositeSelectionMultiple)},
		{"WY_COMPOSITE_SELECTION_RANGE", uint32(CompositeSelectionRange), uint32(cabi.CompositeSelectionRange)},
		{"WY_COMPOSITE_ITEM_FOCUSED", CompositeItemFocused, cabi.CompositeItemFocused},
		{"WY_COMPOSITE_ITEM_ACTIVE", CompositeItemActive, cabi.CompositeItemActive},
		{"WY_COMPOSITE_ITEM_SELECTED", CompositeItemSelected, cabi.CompositeItemSelected},
		{"WY_COMPOSITE_ITEM_DISABLED", CompositeItemDisabled, cabi.CompositeItemDisabled},
		{"WY_COMPOSITE_ITEM_HIDDEN", CompositeItemHidden, cabi.CompositeItemHidden},
		{"WY_COMPOSITE_ITEM_RANGE_ANCHOR", CompositeItemRangeAnchor, cabi.CompositeItemRangeAnchor},
		{"WY_PRESENCE_PHASE_HIDDEN", uint32(PresencePhaseHidden), uint32(cabi.PresencePhaseHidden)},
		{"WY_PRESENCE_PHASE_ENTERING", uint32(PresencePhaseEntering), uint32(cabi.PresencePhaseEntering)},
		{"WY_PRESENCE_PHASE_VISIBLE", uint32(PresencePhaseVisible), uint32(cabi.PresencePhaseVisible)},
		{"WY_PRESENCE_PHASE_EXITING", uint32(PresencePhaseExiting), uint32(cabi.PresencePhaseExiting)},
	}
	for _, tc := range compositeChecks {
		check(components, tc.header, tc.public, tc.cabi)
	}

	a11yChecks := []struct {
		header string
		public uint32
		cabi   uint32
	}{
		{"WY_A11Y_HAS_POPUP", A11yFlagHasPopup, cabi.A11yFlagHasPopup},
		{"WY_A11Y_MODAL", A11yFlagModal, cabi.A11yFlagModal},
		{"WY_A11Y_REQUIRED", A11yFlagRequired, cabi.A11yFlagRequired},
		{"WY_A11Y_INVALID", A11yFlagInvalid, cabi.A11yFlagInvalid},
	}
	for _, tc := range a11yChecks {
		check(core, tc.header, tc.public, tc.cabi)
	}
	check(diagnostics, "WY_DIAG_CORE_OVERLAY", uint32(DiagCoreOverlay), cabi.DiagCoreOverlay)
	check(diagnostics, "WY_DIAG_CORE_MOTION", uint32(DiagCoreMotion), cabi.DiagCoreMotion)
}

func TestOverlayLayerPlacementTriggerAndDismiss(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	anchor := NewButton(root, "Anchor", NewStyle().Position(PositionAbsolute).Left(20).Top(20).Width(80).Height(24), TextStyle{})
	if anchor.Err() != nil {
		t.Fatalf("anchor: %v", anchor.Err())
	}
	popup, err := NewPopupE(root, NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	content := NewContainer(popup, NewStyle().Width(100).Height(40))
	if content.Err() != nil {
		t.Fatalf("popup content: %v", content.Err())
	}

	initialLayer, err := popup.OverlayLayer()
	if err != nil {
		t.Fatalf("OverlayLayer initial: %v", err)
	}
	if initialLayer.Rank != -1 || initialLayer.Flags&OverlayLayerFlagOpen != 0 {
		t.Fatalf("initial overlay layer = %+v, want closed rank -1", initialLayer)
	}
	// Non-overlay components do not carry WY_QUERY_OVERLAY_LAYER in their
	// type contract, so the native query resolver returns StatusNotFound
	// before reaching the overlay-layer error branch.
	if _, err := anchor.OverlayLayer(); err == nil {
		t.Fatal("anchor.OverlayLayer should fail for a non-overlay component")
	} else {
		requireErrorStatusOp(t, err, StatusNotFound, "Element.OverlayLayer")
	}
	if _, err := anchor.OverlayPlacement(); err == nil {
		t.Fatal("anchor.OverlayPlacement should fail for a non-Popup component")
	} else {
		requireErrorStatusOp(t, err, StatusNotFound, "Element.OverlayPlacement")
	}

	if popup.CollisionPadding() != 0 || popup.ArrowSize() != 0 || popup.MatchAnchorWidth() ||
		popup.OverlayRTL() || popup.OverlayZ() != 0 || popup.CloseOnFocusLoss() ||
		popup.ScrollLock() || popup.ReturnFocusFallbackHandle() != 0 ||
		popup.LastDismissReason() != OverlayDismissReasonNone || popup.OverlayInert() {
		t.Fatal("new overlay properties do not start at their zero defaults")
	}

	if err := popup.SetCollisionPadding(5); err != nil || popup.CollisionPadding() != 5 {
		t.Fatalf("SetCollisionPadding err=%v got=%v", err, popup.CollisionPadding())
	}
	if err := popup.SetArrowSize(6); err != nil || popup.ArrowSize() != 6 {
		t.Fatalf("SetArrowSize err=%v got=%v", err, popup.ArrowSize())
	}
	if err := popup.SetMatchAnchorWidth(true); err != nil || !popup.MatchAnchorWidth() {
		t.Fatalf("SetMatchAnchorWidth err=%v", err)
	}
	if err := popup.SetOverlayRTL(true); err != nil || !popup.OverlayRTL() {
		t.Fatalf("SetOverlayRTL err=%v", err)
	}
	if err := popup.SetOverlayZ(120); err != nil || popup.OverlayZ() != 120 {
		t.Fatalf("SetOverlayZ err=%v got=%d", err, popup.OverlayZ())
	}
	if err := popup.SetCloseOnFocusLoss(true); err != nil || !popup.CloseOnFocusLoss() {
		t.Fatalf("SetCloseOnFocusLoss err=%v", err)
	}
	if err := popup.SetScrollLock(true); err != nil || !popup.ScrollLock() {
		t.Fatalf("SetScrollLock err=%v", err)
	}
	if err := popup.SetReturnFocusFallback(anchor); err != nil || popup.ReturnFocusFallbackHandle() != anchor.Handle() {
		t.Fatalf("SetReturnFocusFallback err=%v handle=%#x", err, popup.ReturnFocusFallbackHandle())
	}
	if err := popup.SetPlacement(PopupPlacementBottomStart); err != nil {
		t.Fatalf("SetPlacement: %v", err)
	}
	if err := popup.SetCloseOnEscape(true); err != nil {
		t.Fatalf("SetCloseOnEscape: %v", err)
	}
	requireErrorStatusOp(t, popup.SetCollisionPadding(-1), StatusInvalidArgument, "Element.SetCollisionPadding")
	requireErrorStatusOp(t, popup.SetArrowSize(float32(math.NaN())), StatusInvalidArgument, "Element.SetArrowSize")

	var triggerEvents []uint64
	triggerSub, err := popup.OnTriggerChanged(func(trigger uint64) { triggerEvents = append(triggerEvents, trigger) })
	if err != nil {
		t.Fatalf("OnTriggerChanged: %v", err)
	}
	defer triggerSub.Close()

	if err := popup.AttachTrigger(nil); err == nil {
		t.Fatal("AttachTrigger(nil) should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Element.AttachTrigger")
	}
	if err := popup.AttachTrigger(anchor); err != nil {
		t.Fatalf("AttachTrigger: %v", err)
	}
	if popup.TriggerHandle() != anchor.Handle() {
		t.Fatalf("TriggerHandle = %#x, want %#x", popup.TriggerHandle(), anchor.Handle())
	}
	if len(triggerEvents) != 1 || triggerEvents[0] != anchor.Handle() {
		t.Fatalf("trigger changed events = %#x", triggerEvents)
	}
	anchorA11y, err := anchor.A11y()
	if err != nil {
		t.Fatalf("anchor.A11y: %v", err)
	}
	if !anchorA11y.HasFlag(A11yFlagHasPopup) {
		t.Fatalf("trigger a11y flags = %#x, want HAS_POPUP", anchorA11y.Flags)
	}
	anchorRelations, err := anchor.A11yRelations()
	if err != nil {
		t.Fatalf("anchor.A11yRelations: %v", err)
	}
	if anchorRelations.Controls != popup.Handle() {
		t.Fatalf("trigger auto controls = %#x, want popup %#x", anchorRelations.Controls, popup.Handle())
	}

	if err := popup.AttachTrigger(popup); err == nil {
		t.Fatal("AttachTrigger(self) should fail")
	} else {
		requireStatus(t, err, StatusInvalidArgument)
	}
	if err := popup.DetachTrigger(); err != nil || popup.TriggerHandle() != 0 {
		t.Fatalf("DetachTrigger err=%v handle=%#x", err, popup.TriggerHandle())
	}
	if len(triggerEvents) != 2 || triggerEvents[1] != 0 {
		t.Fatalf("detach events = %#x", triggerEvents)
	}
	if err := popup.SetTrigger(anchor); err != nil {
		t.Fatalf("SetTrigger: %v", err)
	}
	if popup.TriggerHandle() != anchor.Handle() {
		t.Fatalf("SetTrigger handle = %#x", popup.TriggerHandle())
	}

	veto := true
	var requestReasons []OverlayDismissReason
	requestSub, err := popup.OnDismissRequested(func(reason OverlayDismissReason) bool {
		requestReasons = append(requestReasons, reason)
		return veto
	})
	if err != nil {
		t.Fatalf("OnDismissRequested: %v", err)
	}
	defer requestSub.Close()
	var dismissedReasons []OverlayDismissReason
	dismissedSub, err := popup.OnDismissedWithReason(func(reason OverlayDismissReason) {
		dismissedReasons = append(dismissedReasons, reason)
	})
	if err != nil {
		t.Fatalf("OnDismissedWithReason: %v", err)
	}
	defer dismissedSub.Close()

	if err := anchor.Focus(); err != nil {
		t.Fatalf("anchor.Focus: %v", err)
	}
	if err := popup.Show(); err != nil {
		t.Fatalf("popup.Show: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit popup: %v", err)
	}
	if !popup.Open() || popup.TriggerHandle() != anchor.Handle() {
		t.Fatalf("popup open=%v trigger=%#x", popup.Open(), popup.TriggerHandle())
	}
	anchorA11y, err = anchor.A11y()
	if err != nil || !anchorA11y.HasFlag(A11yFlagExpanded) {
		t.Fatalf("open trigger a11y flags=%#x err=%v, want EXPANDED", anchorA11y.Flags, err)
	}

	placement, err := popup.OverlayPlacement()
	if err != nil {
		t.Fatalf("OverlayPlacement: %v", err)
	}
	if placement.Anchor != anchor.Handle() ||
		placement.RequestedPlacement != PopupPlacementBottomStart ||
		placement.ResolvedPlacement != PopupPlacementBottomEnd {
		t.Fatalf("placement anchor/requested/resolved = %#x/%v/%v",
			placement.Anchor, placement.RequestedPlacement, placement.ResolvedPlacement)
	}
	if placement.Flags&OverlayPlacementFlagRTL == 0 ||
		placement.Flags&OverlayPlacementFlagMatchWidth == 0 ||
		placement.Flags&OverlayPlacementFlagArrow == 0 {
		t.Fatalf("placement flags = %#x, want RTL|MATCH_WIDTH|ARROW", placement.Flags)
	}
	if !near32(placement.Rect.W, 80) || !near32(placement.ArrowRect.W, 6) ||
		!near32(placement.CollisionPadding, 5) || !near32(placement.ArrowSize, 6) {
		t.Fatalf("placement geometry = %+v", placement)
	}
	if !near32(placement.AnchorRect.X, 20) || !near32(placement.AnchorRect.Y, 20) ||
		!near32(placement.AnchorRect.W, 80) || !near32(placement.AnchorRect.H, 24) {
		t.Fatalf("placement anchor rect = %+v", placement.AnchorRect)
	}
	if placement.Viewport.W <= 0 || placement.Viewport.H <= 0 ||
		placement.Rect.X < placement.Viewport.X || placement.Rect.Y < placement.Viewport.Y ||
		placement.Rect.X+placement.Rect.W > placement.Viewport.X+placement.Viewport.W+0.01 ||
		placement.Rect.Y+placement.Rect.H > placement.Viewport.Y+placement.Viewport.H+0.01 {
		t.Fatalf("placement outside viewport: rect=%+v viewport=%+v", placement.Rect, placement.Viewport)
	}
	if placement.Generation == 0 {
		t.Fatal("placement generation = 0 after solve")
	}

	layer, err := popup.OverlayLayer()
	if err != nil {
		t.Fatalf("OverlayLayer: %v", err)
	}
	if layer.Flags&OverlayLayerFlagOpen == 0 || layer.Flags&OverlayLayerFlagTopmost == 0 ||
		layer.Flags&OverlayLayerFlagScrollLock == 0 || layer.Flags&OverlayLayerFlagTopScrollLock == 0 {
		t.Fatalf("open layer flags = %#x", layer.Flags)
	}
	if layer.Component != popup.Handle() || layer.TypeID != TypePopup ||
		layer.Anchor != anchor.Handle() || layer.ReturnFocus != anchor.Handle() ||
		layer.ReturnFocusFallback != anchor.Handle() || layer.ZIndex != 120 ||
		layer.Rank != 0 || layer.ScrollLockDepth != 1 ||
		layer.LastDismissReason != OverlayDismissReasonNone {
		t.Fatalf("open layer record = %+v", layer)
	}
	if layer.DismissPolicy&OverlayDismissPolicyEscape == 0 ||
		layer.DismissPolicy&OverlayDismissPolicyFocusLoss == 0 {
		t.Fatalf("open layer dismiss policy = %#x, want ESCAPE|FOCUS_LOSS", layer.DismissPolicy)
	}
	if popup.OverlayInert() {
		t.Fatal("topmost open popup should not be inert")
	}

	if err := popup.DismissWithReason(OverlayDismissReasonProgrammatic); err != nil {
		t.Fatalf("vetoed DismissWithReason: %v", err)
	}
	if !popup.Open() {
		t.Fatal("vetoed dismissal closed popup")
	}
	if len(requestReasons) != 1 || requestReasons[0] != OverlayDismissReasonProgrammatic {
		t.Fatalf("veto request reasons = %v", requestReasons)
	}
	if len(dismissedReasons) != 0 {
		t.Fatalf("vetoed dismissal emitted dismissed events = %v", dismissedReasons)
	}
	requireStatus(t, popup.DismissWithReason(OverlayDismissReasonNone), StatusInvalidArgument)
	requireStatus(t, popup.DismissWithReason(OverlayDismissReasonAncestorClose), StatusInvalidArgument)
	if len(requestReasons) != 1 {
		t.Fatalf("invalid dismiss reasons reached request event: %v", requestReasons)
	}

	veto = false
	if err := popup.DismissWithReason(OverlayDismissReasonFocusLoss); err != nil {
		t.Fatalf("allowed DismissWithReason: %v", err)
	}
	if popup.Open() {
		t.Fatal("allowed dismissal left popup open")
	}
	if len(requestReasons) != 2 || requestReasons[1] != OverlayDismissReasonFocusLoss {
		t.Fatalf("request reasons = %v", requestReasons)
	}
	if len(dismissedReasons) != 1 || dismissedReasons[0] != OverlayDismissReasonFocusLoss {
		t.Fatalf("dismissed reasons = %v", dismissedReasons)
	}
	if popup.LastDismissReason() != OverlayDismissReasonFocusLoss {
		t.Fatalf("LastDismissReason = %v, want focus-loss", popup.LastDismissReason())
	}
	anchorA11y, err = anchor.A11y()
	if err != nil || anchorA11y.HasFlag(A11yFlagExpanded) {
		t.Fatalf("closed trigger a11y flags=%#x err=%v, want EXPANDED clear", anchorA11y.Flags, err)
	}
	layer, err = popup.OverlayLayer()
	if err != nil {
		t.Fatalf("closed OverlayLayer: %v", err)
	}
	if layer.Rank != -1 || layer.ScrollLockDepth != 0 || layer.Flags&OverlayLayerFlagOpen != 0 {
		t.Fatalf("closed layer = %+v", layer)
	}

	if err := popup.DetachTrigger(); err != nil {
		t.Fatalf("final DetachTrigger: %v", err)
	}
	if popup.TriggerHandle() != 0 {
		t.Fatalf("detached TriggerHandle = %#x", popup.TriggerHandle())
	}
	if len(triggerEvents) == 0 || triggerEvents[len(triggerEvents)-1] != 0 {
		t.Fatalf("final trigger events = %#x", triggerEvents)
	}
	anchorA11y, err = anchor.A11y()
	if err != nil || anchorA11y.HasFlag(A11yFlagHasPopup) {
		t.Fatalf("detached trigger flags=%#x err=%v, want HAS_POPUP clear", anchorA11y.Flags, err)
	}
	anchorRelations, err = anchor.A11yRelations()
	if err != nil || anchorRelations.Controls != 0 {
		t.Fatalf("detached trigger controls=%#x err=%v, want 0", anchorRelations.Controls, err)
	}
}

func TestCompositeScopeMechanism(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	scope := NewFocusScope(root, NewStyle().Position(PositionAbsolute).Left(10).Top(10).Width(420).Height(40))
	if scope.Err() != nil {
		t.Fatalf("NewFocusScope: %v", scope.Err())
	}
	labels := []string{"Alpha", "Bravo", "Charlie", "Delta", "Echo", "Foxtrot"}
	items := make([]*Element, len(labels))
	for i, label := range labels {
		items[i] = NewButton(scope, label, NewStyle().Width(60).Height(24), TextStyle{})
		if items[i].Err() != nil {
			t.Fatalf("button %q: %v", label, items[i].Err())
		}
	}
	if err := items[1].SetEnabled(false); err != nil {
		t.Fatalf("disable Bravo: %v", err)
	}
	if err := items[2].SetVisible(false); err != nil {
		t.Fatalf("hide Charlie: %v", err)
	}
	if err := items[3].SetCompositeItemKey(201); err != nil {
		t.Fatalf("SetCompositeItemKey: %v", err)
	}
	if items[3].CompositeItemKey() != 201 {
		t.Fatalf("CompositeItemKey = %d, want 201", items[3].CompositeItemKey())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit composite: %v", err)
	}

	state, err := scope.CompositeState()
	if err != nil {
		t.Fatalf("CompositeState: %v", err)
	}
	if state.Orientation != CompositeOrientationBoth || state.SelectionMode != CompositeSelectionNone ||
		state.ActiveIndex != -1 || state.FocusIndex != -1 || state.ItemCount != int64(len(items)) ||
		state.SelectedCount != 0 || state.AnchorIndex != -1 || state.ActiveComponent != 0 || state.ActiveKey != 0 {
		t.Fatalf("initial composite state = %+v", state)
	}
	if item0, err := scope.CompositeItem(0); err != nil || item0.Index != 0 ||
		item0.Component != items[0].Handle() || item0.Flags != 0 {
		t.Fatalf("item0 = %+v err=%v", item0, err)
	}
	if item1, err := scope.CompositeItem(1); err != nil || item1.Flags&CompositeItemDisabled == 0 {
		t.Fatalf("item1 = %+v err=%v, want DISABLED", item1, err)
	}
	if item2, err := scope.CompositeItem(2); err != nil || item2.Flags&CompositeItemHidden == 0 {
		t.Fatalf("item2 = %+v err=%v, want HIDDEN", item2, err)
	}
	if item3, err := scope.CompositeItem(3); err != nil || item3.Component != items[3].Handle() || item3.Key != 201 {
		t.Fatalf("item3 = %+v err=%v, want component/key 201", item3, err)
	}
	if scope.CompositeLoop() != true || scope.CompositeFollowFocus() || scope.CompositeFollowSelection() ||
		scope.CompositeRTL() || !scope.CompositeTypeaheadEnabled() || scope.CompositePageStride() != 1 ||
		scope.CompositeActiveIndex() != -1 {
		t.Fatal("composite properties do not start at their documented defaults")
	}

	requireStatus(t, func() error {
		_, err := items[0].CompositeState()
		return err
	}(), StatusUnsupported)
	requireStatus(t, items[0].CompositeHome(), StatusUnsupported)
	requireStatus(t, func() error {
		_, err := scope.CompositeItem(-1)
		return err
	}(), StatusInvalidArgument)
	requireStatus(t, func() error {
		_, err := scope.CompositeItem(int64(len(items)))
		return err
	}(), StatusNotFound)
	requireStatus(t, scope.SetCompositeOrientation(CompositeOrientation(9)), StatusInvalidArgument)
	requireStatus(t, scope.SetCompositeSelectionMode(CompositeSelectionMode(9)), StatusInvalidArgument)
	requireStatus(t, scope.SetCompositePageStride(0), StatusInvalidArgument)
	requireStatus(t, scope.SetCompositeActiveIndex(-2), StatusInvalidArgument)
	requireStatus(t, scope.SetCompositeActiveIndex(int64(len(items))), StatusInvalidArgument)
	requireStatus(t, scope.SetCompositeActiveIndex(1), StatusInvalidState)
	requireStatus(t, scope.SetCompositeActiveIndex(2), StatusInvalidState)
	requireStatus(t, scope.CompositeSelect(0), StatusUnsupported)
	requireStatus(t, scope.CompositeSelectAll(), StatusUnsupported)

	if err := scope.SetCompositeOrientation(CompositeOrientationHorizontal); err != nil || scope.CompositeOrientation() != CompositeOrientationHorizontal {
		t.Fatalf("SetCompositeOrientation err=%v got=%v", err, scope.CompositeOrientation())
	}
	if err := scope.SetCompositeLoop(false); err != nil || scope.CompositeLoop() {
		t.Fatalf("SetCompositeLoop err=%v", err)
	}
	if err := scope.SetCompositeLoop(true); err != nil || !scope.CompositeLoop() {
		t.Fatalf("SetCompositeLoop restore err=%v", err)
	}
	if err := scope.SetCompositeSelectionMode(CompositeSelectionMultiple); err != nil ||
		scope.CompositeSelectionMode() != CompositeSelectionMultiple {
		t.Fatalf("SetCompositeSelectionMode err=%v got=%v", err, scope.CompositeSelectionMode())
	}
	if err := scope.SetCompositeFollowFocus(true); err != nil || !scope.CompositeFollowFocus() {
		t.Fatalf("SetCompositeFollowFocus err=%v", err)
	}
	if err := scope.SetCompositeFollowFocus(false); err != nil || scope.CompositeFollowFocus() {
		t.Fatalf("SetCompositeFollowFocus reset err=%v", err)
	}
	if err := scope.SetCompositeFollowSelection(true); err != nil || !scope.CompositeFollowSelection() {
		t.Fatalf("SetCompositeFollowSelection err=%v", err)
	}
	if err := scope.SetCompositeFollowSelection(false); err != nil || scope.CompositeFollowSelection() {
		t.Fatalf("SetCompositeFollowSelection reset err=%v", err)
	}
	if err := scope.SetCompositeRTL(true); err != nil || !scope.CompositeRTL() {
		t.Fatalf("SetCompositeRTL err=%v", err)
	}
	if err := scope.SetCompositeTypeahead(false); err != nil || scope.CompositeTypeaheadEnabled() {
		t.Fatalf("SetCompositeTypeahead err=%v", err)
	}
	if err := scope.SetCompositeTypeahead(true); err != nil || !scope.CompositeTypeaheadEnabled() {
		t.Fatalf("SetCompositeTypeahead restore err=%v", err)
	}
	if err := scope.SetCompositePageStride(2); err != nil || scope.CompositePageStride() != 2 {
		t.Fatalf("SetCompositePageStride err=%v got=%d", err, scope.CompositePageStride())
	}

	type activeEvent struct {
		index    int64
		previous int32
	}
	type selectionEvent struct {
		count   int64
		changed int32
	}
	var activeEvents []activeEvent
	var selectionEvents []selectionEvent
	activeSub, err := scope.OnCompositeActiveChanged(func(index int64, previous int32) {
		activeEvents = append(activeEvents, activeEvent{index, previous})
	})
	if err != nil {
		t.Fatalf("OnCompositeActiveChanged: %v", err)
	}
	defer activeSub.Close()
	selectionSub, err := scope.OnCompositeSelectionChanged(func(count int64, changed int32) {
		selectionEvents = append(selectionEvents, selectionEvent{count, changed})
	})
	if err != nil {
		t.Fatalf("OnCompositeSelectionChanged: %v", err)
	}
	defer selectionSub.Close()

	if err := scope.CompositeHome(); err != nil {
		t.Fatalf("CompositeHome: %v", err)
	}
	state, err = scope.CompositeState()
	if err != nil {
		t.Fatalf("CompositeState after home: %v", err)
	}
	if state.ActiveIndex != 0 || state.ActiveComponent != items[0].Handle() ||
		state.ActiveKey == 0 || state.Orientation != CompositeOrientationHorizontal ||
		state.SelectionMode != CompositeSelectionMultiple {
		t.Fatalf("state after home = %+v", state)
	}
	if !items[0].Focused() && state.FocusIndex != 0 {
		t.Fatalf("CompositeHome did not focus active item: focusIndex=%d focused=%v", state.FocusIndex, items[0].Focused())
	}
	if len(activeEvents) != 1 || activeEvents[0].index != 0 || activeEvents[0].previous != -1 {
		t.Fatalf("active events after home = %+v", activeEvents)
	}

	if err := scope.CompositeEnd(); err != nil {
		t.Fatalf("CompositeEnd: %v", err)
	}
	if scope.CompositeActiveIndex() != int64(len(items)-1) {
		t.Fatalf("active index after end = %d, want %d", scope.CompositeActiveIndex(), len(items)-1)
	}
	if len(activeEvents) != 2 || activeEvents[1].index != int64(len(items)-1) || activeEvents[1].previous != 0 {
		t.Fatalf("active events after end = %+v", activeEvents)
	}
	if err := scope.CompositePageUp(); err != nil {
		t.Fatalf("CompositePageUp: %v", err)
	}
	if scope.CompositeActiveIndex() != 3 {
		t.Fatalf("active index after page up = %d, want 3", scope.CompositeActiveIndex())
	}
	if err := scope.CompositePageDown(); err != nil {
		t.Fatalf("CompositePageDown: %v", err)
	}
	if scope.CompositeActiveIndex() != int64(len(items)-1) {
		t.Fatalf("active index after page down = %d, want %d", scope.CompositeActiveIndex(), len(items)-1)
	}
	if err := scope.CompositeHome(); err != nil {
		t.Fatalf("CompositeHome second: %v", err)
	}
	if err := scope.CompositeTypeahead("de"); err != nil {
		t.Fatalf("CompositeTypeahead: %v", err)
	}
	if scope.CompositeActiveIndex() != 3 {
		t.Fatalf("active index after typeahead de = %d, want 3", scope.CompositeActiveIndex())
	}
	if err := scope.CompositeSetActive(4, false); err != nil {
		t.Fatalf("CompositeSetActive(4,false): %v", err)
	}
	if scope.CompositeActiveIndex() != 4 {
		t.Fatalf("active index after SetActive(4,false) = %d, want 4", scope.CompositeActiveIndex())
	}
	requireStatus(t, scope.CompositeSetActive(1), StatusInvalidState)
	requireStatus(t, scope.CompositeSetActive(2), StatusInvalidState)
	requireStatus(t, scope.CompositeSetActive(0, true, false), StatusInvalidArgument)

	if err := scope.CompositeSelect(0); err != nil {
		t.Fatalf("CompositeSelect(0): %v", err)
	}
	requireStatus(t, scope.CompositeSelect(1), StatusInvalidState)
	requireStatus(t, scope.CompositeSelect(2), StatusInvalidState)
	requireStatus(t, scope.CompositeSelect(0, 1, 2), StatusInvalidArgument)
	if state, err = scope.CompositeState(); err != nil || state.SelectedCount != 1 {
		t.Fatalf("state after selecting 0 = %+v err=%v", state, err)
	}
	if item, err := scope.CompositeItem(0); err != nil || item.Flags&CompositeItemSelected == 0 {
		t.Fatalf("item0 selected flags = %+v err=%v", item, err)
	}
	if err := scope.CompositeSelect(3, 1); err != nil {
		t.Fatalf("CompositeSelect(3,toggle): %v", err)
	}
	if state, err = scope.CompositeState(); err != nil || state.SelectedCount != 2 {
		t.Fatalf("state after toggle select 3 = %+v err=%v", state, err)
	}
	if err := scope.CompositeSelect(3, 1); err != nil {
		t.Fatalf("CompositeSelect(3,toggle off): %v", err)
	}
	if state, err = scope.CompositeState(); err != nil || state.SelectedCount != 1 {
		t.Fatalf("state after toggle deselect 3 = %+v err=%v", state, err)
	}
	if err := scope.CompositeSelectAll(); err != nil {
		t.Fatalf("CompositeSelectAll: %v", err)
	}
	if state, err = scope.CompositeState(); err != nil || state.SelectedCount != 4 {
		t.Fatalf("state after select all = %+v err=%v, want 4 selected", state, err)
	}
	if item, err := scope.CompositeItem(1); err != nil || item.Flags&CompositeItemSelected != 0 {
		t.Fatalf("disabled item1 selected flags = %+v err=%v", item, err)
	}
	if item, err := scope.CompositeItem(2); err != nil || item.Flags&CompositeItemSelected != 0 {
		t.Fatalf("hidden item2 selected flags = %+v err=%v", item, err)
	}
	if err := scope.CompositeClearSelection(); err != nil {
		t.Fatalf("CompositeClearSelection: %v", err)
	}
	if state, err = scope.CompositeState(); err != nil || state.SelectedCount != 0 {
		t.Fatalf("state after clear selection = %+v err=%v", state, err)
	}
	if len(selectionEvents) == 0 {
		t.Fatal("selection changes emitted no WY_EVENT_COMPOSITE_SELECTION_CHANGED events")
	}
	lastSelection := selectionEvents[len(selectionEvents)-1]
	if lastSelection.count != 0 || lastSelection.changed != -1 {
		t.Fatalf("last selection event = %+v, want count 0 changed -1", lastSelection)
	}
	sawSelectedOne := false
	for _, ev := range selectionEvents {
		if ev.count == 1 && ev.changed == 0 {
			sawSelectedOne = true
			break
		}
	}
	if !sawSelectedOne {
		t.Fatalf("selection events never reported selecting index 0: %+v", selectionEvents)
	}
	if err := scope.SetCompositeActiveIndex(-1); err != nil {
		t.Fatalf("SetCompositeActiveIndex(-1): %v", err)
	}
	if scope.CompositeActiveIndex() != -1 {
		t.Fatalf("CompositeActiveIndex after -1 = %d, want -1", scope.CompositeActiveIndex())
	}
	state, err = scope.CompositeState()
	if err != nil || state.ActiveIndex != -1 || state.ActiveComponent != 0 || state.ActiveKey != 0 {
		t.Fatalf("state after clearing active index = %+v err=%v", state, err)
	}
}

func TestPresenceLifecycleEventsAndQuery(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	button := NewButton(root, "Presence", NewStyle().Position(PositionAbsolute).Left(20).Top(20).Width(120).Height(30), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("NewButton: %v", button.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit initial: %v", err)
	}
	state, err := button.PresenceState()
	if err != nil {
		t.Fatalf("PresenceState: %v", err)
	}
	if state.Phase != PresencePhaseVisible || state.Component != button.Handle() ||
		state.EnterMS != 0 || state.ExitMS != 0 || !state.HideOnExit || state.ElapsedMS != 0 {
		t.Fatalf("initial presence state = %+v", state)
	}
	if button.PresencePhase() != PresencePhaseVisible {
		t.Fatalf("PresencePhase = %v, want visible", button.PresencePhase())
	}
	if err := button.SetPresenceEnterMS(100); err != nil || button.PresenceEnterMS() != 100 {
		t.Fatalf("SetPresenceEnterMS err=%v got=%d", err, button.PresenceEnterMS())
	}
	if err := button.SetPresenceExitMS(80); err != nil || button.PresenceExitMS() != 80 {
		t.Fatalf("SetPresenceExitMS err=%v got=%d", err, button.PresenceExitMS())
	}
	if err := button.SetPresenceHideOnExit(false); err != nil || button.PresenceHideOnExit() {
		t.Fatalf("SetPresenceHideOnExit(false) err=%v got=%v", err, button.PresenceHideOnExit())
	}
	if err := button.SetPresenceHideOnExit(true); err != nil || !button.PresenceHideOnExit() {
		t.Fatalf("SetPresenceHideOnExit(true) err=%v got=%v", err, button.PresenceHideOnExit())
	}
	requireErrorStatusOp(t, button.SetPresenceEnterMS(-1), StatusInvalidArgument, "Element.SetPresenceEnterMS")
	requireErrorStatusOp(t, button.SetPresenceExitMS(1<<32), StatusInvalidArgument, "Element.SetPresenceExitMS")
	requireErrorStatusOp(t, button.SetMany(map[Property]Value{PropPresencePhase: IntValue(1)}), StatusReadOnly, "Element.SetMany")

	var phases []PresencePhase
	var enters []PresencePhase
	var exits []PresencePhase
	phaseSub, err := button.OnPresencePhaseChanged(func(phase PresencePhase) { phases = append(phases, phase) })
	if err != nil {
		t.Fatalf("OnPresencePhaseChanged: %v", err)
	}
	defer phaseSub.Close()
	enterSub, err := button.OnPresenceEnterCompleted(func(phase PresencePhase) { enters = append(enters, phase) })
	if err != nil {
		t.Fatalf("OnPresenceEnterCompleted: %v", err)
	}
	defer enterSub.Close()
	exitSub, err := button.OnPresenceExitCompleted(func(phase PresencePhase) { exits = append(exits, phase) })
	if err != nil {
		t.Fatalf("OnPresenceExitCompleted: %v", err)
	}
	defer exitSub.Close()

	if err := button.PresenceHide(); err != nil {
		t.Fatalf("PresenceHide timed: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil {
		t.Fatalf("PresenceState exiting: %v", err)
	}
	if state.Phase != PresencePhaseExiting || state.ElapsedMS != 0 || state.EnterMS != 100 || state.ExitMS != 80 ||
		len(phases) != 1 || phases[0] != PresencePhaseExiting || len(enters) != 0 || len(exits) != 0 {
		t.Fatalf("exiting state=%+v phases=%v enters=%v exits=%v", state, phases, enters, exits)
	}
	if !button.Visible() {
		t.Fatal("exiting button became invisible before exit duration elapsed")
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("Frame exit progress: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseExiting || math.Abs(state.ElapsedMS-40) > 0.01 {
		t.Fatalf("mid-exit state=%+v err=%v, want exiting 40ms", state, err)
	}
	if len(phases) != 1 || len(exits) != 0 {
		t.Fatalf("mid-exit emitted unexpected events phases=%v exits=%v", phases, exits)
	}
	if err := app.Frame(0.06); err != nil {
		t.Fatalf("Frame exit completion: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseHidden || math.Abs(state.ElapsedMS-80) > 0.01 {
		t.Fatalf("hidden state=%+v err=%v, want hidden 80ms", state, err)
	}
	if len(phases) != 2 || phases[1] != PresencePhaseHidden ||
		len(exits) != 1 || exits[0] != PresencePhaseHidden || len(enters) != 0 {
		t.Fatalf("exit completion events phases=%v enters=%v exits=%v", phases, enters, exits)
	}
	if button.Visible() {
		t.Fatal("hidden presence node is still visible")
	}

	if err := button.PresenceShow(); err != nil {
		t.Fatalf("PresenceShow timed: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseEntering || state.ElapsedMS != 0 {
		t.Fatalf("entering state=%+v err=%v", state, err)
	}
	if len(phases) != 3 || phases[2] != PresencePhaseEntering || len(enters) != 0 {
		t.Fatalf("entering events phases=%v enters=%v", phases, enters)
	}
	if !button.Visible() {
		t.Fatal("entering button is not visible")
	}
	if err := app.Frame(0.04); err != nil {
		t.Fatalf("Frame enter progress: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseEntering || math.Abs(state.ElapsedMS-40) > 0.01 {
		t.Fatalf("mid-enter state=%+v err=%v, want entering 40ms", state, err)
	}
	if err := app.Frame(0.07); err != nil {
		t.Fatalf("Frame enter completion: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseVisible || math.Abs(state.ElapsedMS-100) > 0.01 {
		t.Fatalf("visible state=%+v err=%v, want visible 100ms", state, err)
	}
	if len(phases) != 4 || phases[3] != PresencePhaseVisible ||
		len(enters) != 1 || enters[0] != PresencePhaseVisible {
		t.Fatalf("enter completion events phases=%v enters=%v exits=%v", phases, enters, exits)
	}
	if err := button.PresenceShow(); err != nil {
		t.Fatalf("idempotent PresenceShow: %v", err)
	}
	if len(phases) != 4 || len(enters) != 1 {
		t.Fatalf("idempotent show emitted events phases=%v enters=%v", phases, enters)
	}
	if err := button.SetPresenceExitMS(0); err != nil {
		t.Fatalf("SetPresenceExitMS(0): %v", err)
	}
	if err := button.PresenceHide(); err != nil {
		t.Fatalf("immediate PresenceHide: %v", err)
	}
	state, err = button.PresenceState()
	if err != nil || state.Phase != PresencePhaseHidden || state.ElapsedMS != 0 {
		t.Fatalf("immediate hidden state=%+v err=%v", state, err)
	}
	if len(phases) != 5 || phases[4] != PresencePhaseHidden ||
		len(exits) != 2 || exits[1] != PresencePhaseHidden {
		t.Fatalf("immediate hide events phases=%v exits=%v", phases, exits)
	}
}

func TestDynamicSlotActionsAndEvents(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	host := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(10).Top(10).Width(200).Height(80))
	child1 := NewButton(root, "One", NewStyle().Position(PositionAbsolute).Left(20).Top(20).Width(80).Height(24), TextStyle{})
	child2 := NewButton(root, "Two", NewStyle().Position(PositionAbsolute).Left(120).Top(20).Width(80).Height(24), TextStyle{})
	if host.Err() != nil || child1.Err() != nil || child2.Err() != nil {
		t.Fatalf("constructors: host=%v child1=%v child2=%v", host.Err(), child1.Err(), child2.Err())
	}
	if slots, err := host.Slots(); err != nil || len(slots) != 0 {
		t.Fatalf("initial slots = %v err=%v", slots, err)
	}
	if _, err := host.OnSlotChanged(nil); err == nil {
		t.Fatal("OnSlotChanged(nil) should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidArgument, "Element.OnSlotChanged")
	}
	type slotEvent struct {
		slot  uint32
		index int32
	}
	var events []slotEvent
	sub, err := host.OnSlotChanged(func(slot uint32, index int32) {
		events = append(events, slotEvent{slot, index})
	})
	if err != nil {
		t.Fatalf("OnSlotChanged: %v", err)
	}
	defer sub.Close()

	if err := host.SlotAttach(5, child1, "primary"); err != nil {
		t.Fatalf("SlotAttach(5): %v", err)
	}
	if len(events) != 1 || events[0] != (slotEvent{5, 0}) {
		t.Fatalf("events after attach 5 = %+v", events)
	}
	slots, err := host.Slots()
	if err != nil || len(slots) != 1 || slots[0].SlotID != 5 || slots[0].Name != "primary" ||
		slots[0].Child == nil || slots[0].Child.Handle() != child1.Handle() {
		t.Fatalf("slots after attach 5 = %+v err=%v", slots, err)
	}
	if err := host.SlotAttach(5, child1, "primary"); err != nil {
		t.Fatalf("idempotent SlotAttach: %v", err)
	}
	if len(events) != 1 {
		t.Fatalf("idempotent attach emitted event: %+v", events)
	}
	if err := host.SlotAttach(5, child1, "renamed"); err != nil {
		t.Fatalf("rename SlotAttach: %v", err)
	}
	if len(events) != 2 || events[1] != (slotEvent{5, 0}) {
		t.Fatalf("events after rename = %+v", events)
	}
	slots, err = host.Slots()
	if err != nil || len(slots) != 1 || slots[0].Name != "renamed" {
		t.Fatalf("slots after rename = %+v err=%v", slots, err)
	}
	if err := host.SlotAttach(6, child2, ""); err != nil {
		t.Fatalf("SlotAttach(6): %v", err)
	}
	if len(events) != 3 || events[2] != (slotEvent{6, 1}) {
		t.Fatalf("events after attach 6 = %+v", events)
	}
	if err := host.SlotAttach(8, nil, "empty"); err != nil {
		t.Fatalf("SlotAttach(8,nil): %v", err)
	}
	if len(events) != 4 || events[3] != (slotEvent{8, 2}) {
		t.Fatalf("events after attach 8 = %+v", events)
	}
	slots, err = host.Slots()
	if err != nil || len(slots) != 3 || slots[0].Child == nil || slots[1].Child == nil ||
		slots[1].Child.Handle() != child2.Handle() || slots[2].SlotID != 8 ||
		slots[2].Name != "empty" || slots[2].Child != nil {
		t.Fatalf("slots after 3 attaches = %+v err=%v", slots, err)
	}
	requireStatus(t, host.SlotAttach(0, child1, ""), StatusInvalidArgument)
	requireStatus(t, host.SlotAttach(9, &Element{}, ""), StatusInvalidHandle)
	if err := host.SlotDetach(5); err != nil {
		t.Fatalf("SlotDetach(5): %v", err)
	}
	if len(events) != 5 || events[4] != (slotEvent{5, -1}) {
		t.Fatalf("events after detach 5 = %+v", events)
	}
	slots, err = host.Slots()
	if err != nil || len(slots) != 2 || slots[0].SlotID != 6 || slots[1].SlotID != 8 {
		t.Fatalf("slots after detach 5 = %+v err=%v", slots, err)
	}
	requireStatus(t, host.SlotDetach(99), StatusNotFound)
	if len(events) != 5 {
		t.Fatalf("failed detach emitted event: %+v", events)
	}
	if err := host.SlotClear(); err != nil {
		t.Fatalf("SlotClear: %v", err)
	}
	if len(events) != 6 || events[5] != (slotEvent{0, -1}) {
		t.Fatalf("events after clear = %+v", events)
	}
	if slots, err = host.Slots(); err != nil || len(slots) != 0 {
		t.Fatalf("slots after clear = %+v err=%v", slots, err)
	}
	if err := host.SlotClear(); err != nil {
		t.Fatalf("empty SlotClear: %v", err)
	}
	if len(events) != 6 {
		t.Fatalf("empty clear emitted event: %+v", events)
	}
}

func TestA11yRelationsValidationAndFlags(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	owner := NewContainer(root, NewStyle().Position(PositionAbsolute).Left(10).Top(10).Width(240).Height(80))
	child := NewButton(owner, "Child", NewStyle().Width(80).Height(24), TextStyle{})
	label := NewButton(root, "Label", NewStyle().Position(PositionAbsolute).Left(10).Top(100).Width(80).Height(24), TextStyle{})
	desc := NewButton(root, "Description", NewStyle().Position(PositionAbsolute).Left(100).Top(100).Width(80).Height(24), TextStyle{})
	control := NewButton(root, "Control", NewStyle().Position(PositionAbsolute).Left(190).Top(100).Width(80).Height(24), TextStyle{})
	owned := NewButton(root, "Owned", NewStyle().Position(PositionAbsolute).Left(280).Top(100).Width(80).Height(24), TextStyle{})
	other := NewButton(root, "Other", NewStyle().Position(PositionAbsolute).Left(370).Top(100).Width(80).Height(24), TextStyle{})
	for name, el := range map[string]*Element{"owner": owner, "child": child, "label": label, "desc": desc, "control": control, "owned": owned, "other": other} {
		if el.Err() != nil {
			t.Fatalf("%s: %v", name, el.Err())
		}
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	relations, err := owner.A11yRelations()
	if err != nil {
		t.Fatalf("A11yRelations: %v", err)
	}
	if relations.LabelledBy != 0 || relations.DescribedBy != 0 || relations.Controls != 0 ||
		relations.Owns != 0 || relations.ActiveDescendant != 0 || relations.Required || relations.Invalid {
		t.Fatalf("initial a11y relations = %+v", relations)
	}

	if err := owner.SetA11yLabelledBy(label); err != nil {
		t.Fatalf("SetA11yLabelledBy: %v", err)
	}
	if err := owner.SetA11yDescribedBy(desc); err != nil {
		t.Fatalf("SetA11yDescribedBy: %v", err)
	}
	if err := owner.SetA11yControls(control); err != nil {
		t.Fatalf("SetA11yControls: %v", err)
	}
	if err := owner.SetA11yOwns(owned); err != nil {
		t.Fatalf("SetA11yOwns: %v", err)
	}
	if err := owner.SetA11yActiveDescendant(child); err != nil {
		t.Fatalf("SetA11yActiveDescendant: %v", err)
	}
	relations, err = owner.A11yRelations()
	if err != nil {
		t.Fatalf("A11yRelations after set: %v", err)
	}
	if relations.LabelledBy != label.Handle() || relations.DescribedBy != desc.Handle() ||
		relations.Controls != control.Handle() || relations.Owns != owned.Handle() ||
		relations.ActiveDescendant != child.Handle() {
		t.Fatalf("a11y relations after set = %+v", relations)
	}

	requireStatus(t, owner.SetA11yLabelledBy(owner), StatusInvalidArgument)
	requireStatus(t, owner.SetA11yActiveDescendant(other), StatusInvalidArgument)
	if err := owner.SetA11yLabelledBy(nil); err != nil {
		t.Fatalf("clear SetA11yLabelledBy: %v", err)
	}
	relations, _ = owner.A11yRelations()
	if relations.LabelledBy != 0 || relations.DescribedBy != desc.Handle() {
		t.Fatalf("relations after clearing labelled_by = %+v", relations)
	}
	temp := NewButton(root, "Temp", NewStyle().Position(PositionAbsolute).Left(10).Top(140).Width(80).Height(24), TextStyle{})
	if temp.Err() != nil {
		t.Fatalf("temp: %v", temp.Err())
	}
	if err := owner.SetA11yLabelledBy(temp); err != nil {
		t.Fatalf("SetA11yLabelledBy(temp): %v", err)
	}
	if relations, _ = owner.A11yRelations(); relations.LabelledBy != temp.Handle() {
		t.Fatalf("labelled_by temp = %#x, want %#x", relations.LabelledBy, temp.Handle())
	}
	handle := temp.Handle()
	if err := temp.Destroy(); err != nil {
		t.Fatalf("temp.Destroy: %v", err)
	}
	requireStatus(t, owner.SetA11yLabelledBy(temp), StatusInvalidHandle)
	relations, _ = owner.A11yRelations()
	if relations.LabelledBy != 0 || relations.DescribedBy != desc.Handle() ||
		relations.Controls != control.Handle() || relations.Owns != owned.Handle() ||
		relations.ActiveDescendant != child.Handle() || handle == 0 {
		t.Fatalf("relations after destroying target = %+v", relations)
	}

	if err := owner.SetA11yFlags(A11yFlagHasPopup | A11yFlagModal); err != nil || owner.A11yFlags() != A11yFlagHasPopup|A11yFlagModal {
		t.Fatalf("SetA11yFlags err=%v flags=%#x", err, owner.A11yFlags())
	}
	a11y, err := owner.A11y()
	if err != nil {
		t.Fatalf("owner.A11y: %v", err)
	}
	if !a11y.HasFlag(A11yFlagHasPopup) || !a11y.HasFlag(A11yFlagModal) || a11y.HasFlag(A11yFlagInvalid) {
		t.Fatalf("owner a11y flags = %#x", a11y.Flags)
	}
	if err := owner.SetA11yFlags(0); err != nil || owner.A11yFlags() != 0 {
		t.Fatalf("clear SetA11yFlags err=%v flags=%#x", err, owner.A11yFlags())
	}

	var invalidEvents []bool
	invalidSub, err := owner.OnInvalidChanged(func(v bool) { invalidEvents = append(invalidEvents, v) })
	if err != nil {
		t.Fatalf("OnInvalidChanged: %v", err)
	}
	defer invalidSub.Close()

	if state, err := owner.StyleState(); err != nil || state != StateNormal {
		t.Fatalf("initial StyleState = %v err=%v, want normal", state, err)
	}
	if err := owner.SetRequired(true); err != nil || !owner.Required() {
		t.Fatalf("SetRequired(true) err=%v got=%v", err, owner.Required())
	}
	relations, _ = owner.A11yRelations()
	if !relations.Required || relations.Invalid || relations.Flags&A11yFlagRequired == 0 {
		t.Fatalf("required relations = %+v", relations)
	}
	if err := owner.SetInvalid(true); err != nil || !owner.Invalid() {
		t.Fatalf("SetInvalid(true) err=%v got=%v", err, owner.Invalid())
	}
	if len(invalidEvents) != 1 || !invalidEvents[0] {
		t.Fatalf("invalid changed events after true = %v", invalidEvents)
	}
	relations, _ = owner.A11yRelations()
	if !relations.Invalid || !relations.Required || relations.Flags&A11yFlagInvalid == 0 {
		t.Fatalf("invalid relations = %+v", relations)
	}
	a11y, _ = owner.A11y()
	if !a11y.HasFlag(A11yFlagInvalid) || !a11y.HasFlag(A11yFlagRequired) {
		t.Fatalf("invalid a11y flags = %#x, want INVALID|REQUIRED", a11y.Flags)
	}
	if state, err := owner.StyleState(); err != nil || state != StateError {
		t.Fatalf("invalid StyleState = %v err=%v, want error", state, err)
	}
	if err := owner.SetInvalid(true); err != nil {
		t.Fatalf("SetInvalid(true) idempotent: %v", err)
	}
	if len(invalidEvents) != 1 {
		t.Fatalf("idempotent SetInvalid emitted event: %v", invalidEvents)
	}
	if err := owner.SetInvalid(false); err != nil || owner.Invalid() {
		t.Fatalf("SetInvalid(false) err=%v got=%v", err, owner.Invalid())
	}
	if len(invalidEvents) != 2 || invalidEvents[1] {
		t.Fatalf("invalid changed events after false = %v", invalidEvents)
	}
	relations, _ = owner.A11yRelations()
	if relations.Invalid || !relations.Required || relations.Flags&A11yFlagInvalid != 0 || relations.Flags&A11yFlagRequired == 0 {
		t.Fatalf("relations after invalid false = %+v", relations)
	}
	if err := owner.SetRequired(false); err != nil || owner.Required() {
		t.Fatalf("SetRequired(false) err=%v got=%v", err, owner.Required())
	}
	relations, _ = owner.A11yRelations()
	if relations.Required || relations.Flags&A11yFlagRequired != 0 {
		t.Fatalf("relations after required false = %+v", relations)
	}
}

func TestT1BindingValidationAndOwnerThread(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	popup, err := NewPopupE(root, NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	if content := NewContainer(popup, NewStyle().Width(80).Height(20)); content.Err() != nil {
		t.Fatalf("popup content: %v", content.Err())
	}
	button := NewButton(root, "Thread", NewStyle().Width(80).Height(24), TextStyle{})
	if button.Err() != nil {
		t.Fatalf("button: %v", button.Err())
	}
	scope := NewFocusScope(root, NewStyle().Width(120).Height(30))
	if scope.Err() != nil {
		t.Fatalf("FocusScope: %v", scope.Err())
	}
	owner := NewContainer(root, NewStyle().Width(120).Height(30))
	if owner.Err() != nil {
		t.Fatalf("owner: %v", owner.Err())
	}

	nilChecks := []struct {
		name string
		call func() error
		op   string
	}{
		{"SubscribeResult", func() error {
			_, err := popup.SubscribeResult(EventClassAll, 0, nil)
			return err
		}, "Element.SubscribeResult"},
		{"OnDismissRequested", func() error {
			_, err := popup.OnDismissRequested(nil)
			return err
		}, "Element.OnDismissRequested"},
		{"OnTriggerChanged", func() error {
			_, err := popup.OnTriggerChanged(nil)
			return err
		}, "Element.OnTriggerChanged"},
		{"OnCompositeActiveChanged", func() error {
			_, err := scope.OnCompositeActiveChanged(nil)
			return err
		}, "Element.OnCompositeActiveChanged"},
		{"OnPresencePhaseChanged", func() error {
			_, err := button.OnPresencePhaseChanged(nil)
			return err
		}, "Element.OnPresencePhaseChanged"},
		{"OnInvalidChanged", func() error {
			_, err := owner.OnInvalidChanged(nil)
			return err
		}, "Element.OnInvalidChanged"},
	}
	for _, tc := range nilChecks {
		if err := tc.call(); err == nil {
			t.Errorf("%s(nil) should fail", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusInvalidArgument, tc.op)
		}
	}

	threadChecks := []struct {
		name string
		call func() error
		op   string
	}{
		{"OverlayLayer", func() error {
			_, err := popup.OverlayLayer()
			return err
		}, "Element.OverlayLayer"},
		{"CompositeState", func() error {
			_, err := scope.CompositeState()
			return err
		}, "Element.CompositeState"},
		{"PresenceState", func() error {
			_, err := button.PresenceState()
			return err
		}, "Element.PresenceState"},
		{"A11yRelations", func() error {
			_, err := owner.A11yRelations()
			return err
		}, "Element.A11yRelations"},
		{"SetPresenceEnterMS", func() error {
			return button.SetPresenceEnterMS(10)
		}, "Element.SetPresenceEnterMS"},
		{"SetA11yFlags", func() error {
			return owner.SetA11yFlags(0)
		}, "Element.SetA11yFlags"},
		{"SubscribeResult", func() error {
			_, err := popup.SubscribeResult(EventClassAll, 0, func(Event) EventResult { return EventContinue })
			return err
		}, "Element.SubscribeResult"},
	}
	for _, tc := range threadChecks {
		call := tc.call
		ch := make(chan error, 1)
		go func() { ch <- call() }()
		if err := <-ch; err == nil {
			t.Errorf("%s off owner thread should fail", tc.name)
		} else {
			requireErrorStatusOp(t, err, StatusWrongThread, tc.op)
		}
	}
}

func TestDiagnosticsOverlayAndMotionSnapshots(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()

	anchor := NewButton(root, "Anchor", NewStyle().Position(PositionAbsolute).Left(20).Top(20).Width(80).Height(24), TextStyle{})
	popup, err := NewPopupE(root, NewStyle())
	if err != nil {
		t.Fatalf("NewPopupE: %v", err)
	}
	content := NewContainer(popup, NewStyle().Width(100).Height(40))
	if anchor.Err() != nil || content.Err() != nil {
		t.Fatalf("constructors: anchor=%v content=%v", anchor.Err(), content.Err())
	}
	if err := popup.SetAnchor(anchor); err != nil {
		t.Fatalf("SetAnchor: %v", err)
	}
	if err := popup.SetOverlayZ(120); err != nil {
		t.Fatalf("SetOverlayZ: %v", err)
	}
	if err := popup.SetScrollLock(true); err != nil {
		t.Fatalf("SetScrollLock: %v", err)
	}
	if err := popup.Show(); err != nil {
		t.Fatalf("popup.Show: %v", err)
	}
	mover := NewButton(root, "Mover", NewStyle().Position(PositionAbsolute).Left(20).Top(80).Width(100).Height(24), TextStyle{})
	if mover.Err() != nil {
		t.Fatalf("mover: %v", mover.Err())
	}
	if err := mover.SetPresenceExitMS(100); err != nil {
		t.Fatalf("SetPresenceExitMS: %v", err)
	}
	if err := mover.PresenceHide(); err != nil {
		t.Fatalf("PresenceHide: %v", err)
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	overlayJSON, err := window.SnapshotJSON(DiagCoreOverlay, 0)
	if err != nil {
		t.Fatalf("SnapshotJSON overlay: %v", err)
	}
	if len(overlayJSON) == 0 || len(overlayJSON) > 1<<20 || !json.Valid([]byte(overlayJSON)) {
		t.Fatalf("overlay snapshot invalid/bounds: len=%d valid=%v", len(overlayJSON), json.Valid([]byte(overlayJSON)))
	}
	var overlay struct {
		Schema     string `json:"schema"`
		Kind       string `json:"kind"`
		Category   string `json:"category"`
		CategoryID uint32 `json:"category_id"`
		Available  bool   `json:"available"`
		Data       struct {
			LayerCount      int    `json:"layer_count"`
			ScrollLockDepth uint32 `json:"scroll_lock_depth"`
			Topmost         uint64 `json:"topmost"`
			Layers          []struct {
				Component uint64 `json:"component"`
				TypeID    uint32 `json:"type_id"`
				ZIndex    int64  `json:"z_index"`
				Flags     uint32 `json:"flags"`
			} `json:"layers"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(overlayJSON), &overlay); err != nil {
		t.Fatalf("unmarshal overlay snapshot: %v", err)
	}
	if overlay.Schema != "wenyi.core.snapshot" || overlay.Kind != "core" ||
		overlay.Category != "overlay" || overlay.CategoryID != uint32(DiagCoreOverlay) ||
		!overlay.Available || overlay.Data.LayerCount != 1 || overlay.Data.ScrollLockDepth != 1 ||
		overlay.Data.Topmost != popup.Handle() || len(overlay.Data.Layers) != 1 {
		t.Fatalf("overlay snapshot = %+v", overlay)
	}
	layer := overlay.Data.Layers[0]
	if layer.Component != popup.Handle() || layer.TypeID != TypePopup || layer.ZIndex != 120 ||
		layer.Flags&OverlayLayerFlagOpen == 0 || layer.Flags&OverlayLayerFlagTopmost == 0 {
		t.Fatalf("overlay snapshot layer = %+v", layer)
	}

	motionJSON, err := window.SnapshotJSON(DiagCoreMotion, 0)
	if err != nil {
		t.Fatalf("SnapshotJSON motion: %v", err)
	}
	if len(motionJSON) == 0 || len(motionJSON) > 1<<20 || !json.Valid([]byte(motionJSON)) {
		t.Fatalf("motion snapshot invalid/bounds: len=%d valid=%v", len(motionJSON), json.Valid([]byte(motionJSON)))
	}
	var motion struct {
		Schema     string `json:"schema"`
		Kind       string `json:"kind"`
		Category   string `json:"category"`
		CategoryID uint32 `json:"category_id"`
		Available  bool   `json:"available"`
		Data       struct {
			NeedsFrame   bool `json:"needs_frame"`
			FrameReasons struct {
				Presence bool `json:"presence"`
			} `json:"frame_reasons"`
		} `json:"data"`
	}
	if err := json.Unmarshal([]byte(motionJSON), &motion); err != nil {
		t.Fatalf("unmarshal motion snapshot: %v", err)
	}
	if motion.Schema != "wenyi.core.snapshot" || motion.Kind != "core" ||
		motion.Category != "motion" || motion.CategoryID != uint32(DiagCoreMotion) ||
		!motion.Available || !motion.Data.NeedsFrame || !motion.Data.FrameReasons.Presence {
		t.Fatalf("motion snapshot = %+v", motion)
	}
}
