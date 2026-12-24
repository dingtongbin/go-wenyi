// SPDX-License-Identifier: Apache-2.0

package cabi

import (
	"math"
	"unsafe"
)

// Status codes from include/wenyi/wenyi.h. Every error is negative.
const (
	OK                   int32 = 0
	ErrInvalidArgument   int32 = -1
	ErrInvalidHandle     int32 = -2
	ErrOutOfMemory       int32 = -3
	ErrGPU               int32 = -4
	ErrIO                int32 = -5
	ErrUnsupported       int32 = -6
	ErrInvalidState      int32 = -7
	ErrWrongThread       int32 = -8
	ErrReentrant         int32 = -9
	ErrBusy              int32 = -10
	ErrTimeout           int32 = -11
	ErrCanceled          int32 = -12
	ErrABITooOld         int32 = -13
	ErrABIStructTooSmall int32 = -14
	ErrABIFeatureMissing int32 = -15
	ErrDeviceLost        int32 = -16
	ErrSuspended         int32 = -17
	ErrNotFound          int32 = -18
	ErrAlreadyExists     int32 = -19
	ErrLimit             int32 = -20
	ErrReadOnly          int32 = -21
	ErrSecure            int32 = -22
	ErrDenied            int32 = -23
	ErrPlatform          int32 = -24
	ErrQuery             int32 = -25
)

// Error domains (WY_DOMAIN_*).
const (
	DomainABI         int32 = 1
	DomainArgument    int32 = 2
	DomainState       int32 = 3
	DomainMemory      int32 = 4
	DomainIO          int32 = 5
	DomainGPU         int32 = 6
	DomainPlatform    int32 = 7
	DomainComponent   int32 = 8
	DomainQuery       int32 = 9
	DomainResource    int32 = 10
	DomainA11y        int32 = 11
	DomainStyle       int32 = 12
	DomainData        int32 = 13
	DomainDialog      int32 = 14
	DomainAnimation   int32 = 15
	DomainDiagnostics int32 = 16
	Domain3D          int32 = 17
)

// Core ABI feature level and feature bit indices from wenyi_components.h.
const (
	ABIFeatureLevel uint32 = 1

	FeatureComponentRuntime       uint64 = 0
	FeatureContentRegistry        uint64 = 1
	FeatureStylePrimitives        uint64 = 2
	FeatureTextInput              uint64 = 3
	FeatureComponentSubscriptions uint64 = 4
	Feature2DAnimation            uint64 = 5
	FeatureDiagnostics            uint64 = 6
	Feature3D                     uint64 = 7
	FeatureContextPost            uint64 = 8
	FeatureAppSubscriptions       uint64 = 9
	FeatureAppDefinedTypes        uint64 = 10
)

// Registry kinds (WY_REGISTRY_*) from wenyi_components.h.
const (
	RegistryType                uint32 = 1
	RegistryProperty            uint32 = 2
	RegistryEvent               uint32 = 3
	RegistryAction              uint32 = 4
	RegistryQuery               uint32 = 5
	RegistryStyleProperty       uint32 = 6
	RegistryStyleState          uint32 = 7
	RegistryA11yRole            uint32 = 8
	RegistryCapability          uint32 = 9
	RegistryFeature             uint32 = 10
	RegistryAnimationCapability uint32 = 11
	RegistryResource3D          uint32 = 12
	RegistryDomain              uint32 = 13
)

// Registry metadata flags (WY_META_FLAG_*).
const (
	MetaFlagReserved     uint32 = 1 << 0
	MetaFlagReadOnly     uint32 = 1 << 1
	MetaFlagInherited    uint32 = 1 << 2
	MetaFlagRequired     uint32 = 1 << 3
	MetaFlagClamped      uint32 = 1 << 4
	MetaFlagTypeSpecific uint32 = 1 << 5
	MetaFlagImplemented  uint32 = 1 << 6
)

// Pointer types (wy_pointer_type).
const (
	PointerTypeUnknown int32 = -1
	PointerTypeMouse   int32 = 0
	PointerTypeTouch   int32 = 1
	PointerTypePen     int32 = 2
)

// Pointer button values carried by wy_event.button and wy_platform_event.button
// (WY_POINTER_BUTTON_*).
const (
	PointerButtonLeft   = 1
	PointerButtonMiddle = 2
	PointerButtonRight  = 3
)

// Gesture kinds (wy_gesture_kind).
const (
	GesturePinch int32 = 0
	GesturePan   int32 = 1
)

// Input capability bits (WY_INPUT_CAP_*).
const (
	InputCapPointer        uint32 = 1 << 0
	InputCapMultiPointer   uint32 = 1 << 1
	InputCapPressure       uint32 = 1 << 2
	InputCapTouch          uint32 = 1 << 3
	InputCapPen            uint32 = 1 << 4
	InputCapGesture        uint32 = 1 << 5
	InputCapCursor         uint32 = 1 << 6
	InputCapPointerCapture uint32 = 1 << 7
)

// Service capability bits (WY_SERVICE_CAP_*).
const (
	ServiceCapClipboardText uint32 = 1 << 0
	ServiceCapDragDrop      uint32 = 1 << 1
	ServiceCapDialogOpen    uint32 = 1 << 2
	ServiceCapDialogSave    uint32 = 1 << 3
	ServiceCapDialogMessage uint32 = 1 << 4
	ServiceCapSystemTheme   uint32 = 1 << 5
)

// Font capability bits (WY_FONT_CAP_*).
const (
	FontCapSystemFallback uint32 = 1 << 0
	FontCapFontDir        uint32 = 1 << 1
	FontCapColorEmoji     uint32 = 1 << 2
)

// Stage-timing capability bits (WY_TIMING_CAP_*) reported by wy_frame_stats
// and wy_present_stats.
const (
	TimingCapLayout       uint32 = 1 << 0
	TimingCapPaint        uint32 = 1 << 1
	TimingCapCPURaster    uint32 = 1 << 2
	TimingCapCPUEncode    uint32 = 1 << 3
	TimingCapCPUSubmit    uint32 = 1 << 4
	TimingCapPresentWait  uint32 = 1 << 5
	TimingCapGPUWait      uint32 = 1 << 6
	TimingCapGPUTimestamp uint32 = 1 << 7
)

// Message dialog severity flags (WY_MESSAGE_DIALOG_*).
const (
	MessageDialogError       uint32 = 1 << 0
	MessageDialogWarning     uint32 = 1 << 1
	MessageDialogInformation uint32 = 1 << 2
)

// Renderer values (wy_renderer).
const (
	RendererAuto     int32 = 0
	RendererGPU      int32 = 1
	RendererSoftware int32 = 2
	RendererNull     int32 = 3
)

// Present mode values (wy_present_mode).
const (
	PresentModeDefault   int32 = 0
	PresentModeVSync     int32 = 1
	PresentModeMailbox   int32 = 2
	PresentModeImmediate int32 = 3
)

// Texture formats (wy_texture_format).
const (
	TextureFormatRGBA8UNORM int32 = 0
	TextureFormatRGBA8SRGB  int32 = 1
)

// Image fit modes (wy_image_fit).
const (
	ImageFitStretch int32 = 0
	ImageFitContain int32 = 1
	ImageFitCover   int32 = 2
)

// Image sampling filters (wy_image_filter).
const (
	ImageFilterNearest int32 = 0
	ImageFilterLinear  int32 = 1
)

// Gradient types (wy_gradient_type).
const (
	GradientLinear int32 = 0
	GradientRadial int32 = 1
	GradientConic  int32 = 2
)

// Gradient spread modes (wy_gradient_spread).
const (
	GradientPad     int32 = 0
	GradientRepeat  int32 = 1
	GradientReflect int32 = 2
)

// Display values (wy_display).
const (
	DisplayBlock  int32 = 0
	DisplayRow    int32 = 1
	DisplayColumn int32 = 2
	DisplayNone   int32 = 3
)

// Position values (wy_position).
const (
	PositionRelative int32 = 0
	PositionAbsolute int32 = 1
)

// Box sizing values (wy_box_sizing).
const (
	BoxBorderBox  int32 = 0
	BoxContentBox int32 = 1
)

// Align values (wy_align).
const (
	AlignStart   int32 = 0
	AlignCenter  int32 = 1
	AlignEnd     int32 = 2
	AlignStretch int32 = 3
	AlignAuto    int32 = 4
)

// Justify values (wy_justify).
const (
	JustifyStart        int32 = 0
	JustifyCenter       int32 = 1
	JustifyEnd          int32 = 2
	JustifySpaceBetween int32 = 3
	JustifySpaceAround  int32 = 4
)

// Overflow values (wy_overflow).
const (
	OverflowVisible int32 = 0
	OverflowHidden  int32 = 1
	OverflowScroll  int32 = 2
)

// Length kinds (wy_length_kind).
const (
	LengthAuto    int32 = 0
	LengthPx      int32 = 1
	LengthPercent int32 = 2
)

// Cursor shapes (wy_cursor_shape).
const (
	CursorAuto             int32 = 0
	CursorArrow            int32 = 1
	CursorIBeam            int32 = 2
	CursorHand             int32 = 3
	CursorCrosshair        int32 = 4
	CursorResizeHorizontal int32 = 5
	CursorResizeVertical   int32 = 6
	CursorMove             int32 = 7
	CursorNotAllowed       int32 = 8
	CursorHidden           int32 = 9
)

// Text alignment values used by wy_text_style.align.
const (
	TextAlignLeft   int32 = 0
	TextAlignCenter int32 = 1
	TextAlignRight  int32 = 2
)

// Wrap modes for wy_text_measure, wy_text_caret_at and wy_text_offset_at
// (explicit wrap argument: 0 = no wrap, 1 = word/ICU line breaking,
// 2 = character breaking).
const (
	WrapNone      int32 = 0
	WrapWord      int32 = 1
	WrapCharacter int32 = 2
)

// Blend modes (wy_blend_mode).
const (
	BlendSrcOver  int32 = 0
	BlendPlus     int32 = 1
	BlendMultiply int32 = 2
	BlendScreen   int32 = 3
	BlendOverlay  int32 = 4
)

// Style transition property bits (WY_STYLE_TRANSITION_*).
const (
	StyleTransitionBackground uint32 = 1 << 0
	StyleTransitionBorder     uint32 = 1 << 1
	StyleTransitionOpacity    uint32 = 1 << 2
	StyleTransitionTransform  uint32 = 1 << 3
	StyleTransitionGeometry   uint32 = 1 << 4
	StyleTransitionAll        uint32 = (1 << 5) - 1
)

// Style transition flag bits (WY_STYLE_TRANSITION_FLAG_* and WY_STYLE_FLAG_*).
const (
	StyleTransitionFlagIgnoreReducedMotion uint32 = 1 << 0
	StyleFlagOpacityExplicit               uint32 = 1 << 16
)

// Generic window backdrop field bits (WY_WINDOW_BACKDROP_*).
const (
	WindowBackdropBlur       uint32 = 1 << 0
	WindowBackdropTint       uint32 = 1 << 1
	WindowBackdropNoise      uint32 = 1 << 2
	WindowBackdropDesaturate uint32 = 1 << 3
)

// Platform capability bit for generic native window backdrops
// (WY_PLATFORM_CAPABILITY_WINDOW_BACKDROP).
const PlatformCapabilityWindowBackdrop uint32 = 1 << 26

// Fill rules (wy_fill_rule).
const (
	FillNonZero int32 = 0
	FillEvenOdd int32 = 1
)

// Commit flags.
const (
	CommitNone  uint32 = 0
	CommitForce uint32 = 1 << 0
)

// Window event types (wy_window_event_type).
const (
	WindowEventNone           int32 = 0
	WindowEventQuit           int32 = 1
	WindowEventCloseRequested int32 = 2
	WindowEventMinimized      int32 = 3
	WindowEventRestored       int32 = 4
	WindowEventMaximized      int32 = 5
	WindowEventFocusGained    int32 = 6
	WindowEventFocusLost      int32 = 7
	WindowEventResized        int32 = 8
	WindowEventDPIChanged     int32 = 9
	WindowEventExposed        int32 = 10
	WindowEventThemeChanged   int32 = 11
)

// Window chrome hit-test regions (wy_window_chrome_region).
const (
	WindowChromeClient            int32 = 0
	WindowChromeDrag              int32 = 1
	WindowChromeMinimize          int32 = 2
	WindowChromeMaximize          int32 = 3
	WindowChromeClose             int32 = 4
	WindowChromeResizeLeft        int32 = 10
	WindowChromeResizeTop         int32 = 11
	WindowChromeResizeRight       int32 = 12
	WindowChromeResizeBottom      int32 = 13
	WindowChromeResizeTopLeft     int32 = 14
	WindowChromeResizeTopRight    int32 = 15
	WindowChromeResizeBottomLeft  int32 = 16
	WindowChromeResizeBottomRight int32 = 17
)

// Titlebar caption button bits (WY_TITLEBAR_BUTTON_*).
const (
	TitlebarButtonMinimize uint32 = 1 << 0
	TitlebarButtonMaximize uint32 = 1 << 1
	TitlebarButtonClose    uint32 = 1 << 2
)

// WindowDisplayPrimary mirrors WY_WINDOW_DISPLAY_PRIMARY: the sentinel that
// selects the primary monitor in wy_window_desc.display_index.
const WindowDisplayPrimary uint32 = 0xffffffff

// Value kinds (WY_VALUE_*).
const (
	ValueNone       uint32 = 0
	ValueI64        uint32 = 1
	ValueU64        uint32 = 2
	ValueF64        uint32 = 3
	ValueBool       uint32 = 4
	ValueStr        uint32 = 5
	ValueColor      uint32 = 6
	ValueRect       uint32 = 7
	ValueInsets     uint32 = 8
	ValueSize       uint32 = 9
	ValueCorners    uint32 = 10
	ValueHandle     uint32 = 11
	ValuePointer    uint32 = 12
	ValueDurationMS uint32 = 13
	ValueIndex      uint32 = 14
	ValueUnknown    uint32 = 15
	ValueOpaque     uint32 = 16
)

// String flags (WY_STR_*).
const (
	StrBorrowed uint32 = 1 << 0
	StrStatic   uint32 = 1 << 1
	StrOwned    uint32 = 1 << 2
	StrCopy     uint32 = 1 << 3
)

// Component state bits (WY_COMPONENT_STATE_*).
const (
	ComponentStateEnabled  uint32 = 1 << 0
	ComponentStateVisible  uint32 = 1 << 1
	ComponentStateFocused  uint32 = 1 << 2
	ComponentStateHovered  uint32 = 1 << 3
	ComponentStatePressed  uint32 = 1 << 4
	ComponentStateChecked  uint32 = 1 << 5
	ComponentStateSelected uint32 = 1 << 6
	ComponentStateOpen     uint32 = 1 << 7
	ComponentStateActive   uint32 = 1 << 8
	ComponentStateReadOnly uint32 = 1 << 9
	ComponentStateSecure   uint32 = 1 << 10
	// ComponentStateFocusVisible marks focus that should render focus visuals:
	// keyboard/programmatic focus and focused text inputs. Pointer focus on
	// non-text controls keeps ComponentStateFocused without this bit.
	ComponentStateFocusVisible uint32 = 1 << 11
)

// Component style states (WY_STYLE_STATE_*).
const (
	StyleStateNormal   uint32 = 1
	StyleStateHover    uint32 = 2
	StyleStatePressed  uint32 = 3
	StyleStateDisabled uint32 = 4
	StyleStateFocus    uint32 = 5
	StyleStateSelected uint32 = 6
	StyleStateError    uint32 = 7
)

// Event classes (WY_EVENT_CLASS_*).
const (
	EventClassInputPointer uint32 = 0
	EventClassInputKey     uint32 = 1
	EventClassInputText    uint32 = 2
	EventClassInputIME     uint32 = 3
	EventClassFocus        uint32 = 4
	EventClassActivation   uint32 = 5
	EventClassValue        uint32 = 6
	EventClassSelection    uint32 = 7
	EventClassScroll       uint32 = 8
	EventClassDragDrop     uint32 = 9
	EventClassGesture      uint32 = 10
	EventClassA11y         uint32 = 11
	EventClassStyle        uint32 = 12
	EventClassLifecycle    uint32 = 13
	EventClassData         uint32 = 14
	EventClassDiagnostic   uint32 = 15
	EventClass3D           uint32 = 16
	EventClassCustom       uint32 = 17
	EventClassTerm         uint32 = 18
)

// Event class mask helper (WY_EVENT_CLASS_MASK).
func EventClassMask(classIndex uint32) uint64 {
	if classIndex >= 64 {
		return 0
	}
	return uint64(1) << classIndex
}

// Event class all (WY_EVENT_CLASS_ALL).
const EventClassAll uint64 = ^uint64(0)

// Component event IDs from wenyi_components.h.
const (
	ComponentEventPointerDown        uint32 = 0x0020
	ComponentEventPointerUp          uint32 = 0x0021
	ComponentEventPointerMove        uint32 = 0x0022
	ComponentEventPointerEnter       uint32 = 0x0023
	ComponentEventPointerLeave       uint32 = 0x0024
	ComponentEventPointerCancel      uint32 = 0x0025
	ComponentEventWheel              uint32 = 0x0026
	ComponentEventGesture            uint32 = 0x0027
	ComponentEventKeyDown            uint32 = 0x0030
	ComponentEventKeyUp              uint32 = 0x0031
	ComponentEventTextInput          uint32 = 0x0032
	ComponentEventTextEditing        uint32 = 0x0033
	ComponentEventTextCandidates     uint32 = 0x0034
	ComponentEventFileDrop           uint32 = 0x0040
	ComponentEventDragEnter          uint32 = 0x0041
	ComponentEventDragOver           uint32 = 0x0042
	ComponentEventDragLeave          uint32 = 0x0043
	ComponentEventTermOutput         uint32 = 0x0701
	ComponentEventTermTitleChanged   uint32 = 0x0702
	ComponentEventTermBell           uint32 = 0x0703
	ComponentEventTermClipboard      uint32 = 0x0704
	ComponentEventTermResize         uint32 = 0x0705
	ComponentEventTermLinkActivated  uint32 = 0x0706
	ComponentEventTermSearchChanged  uint32 = 0x0707
	EventActivated                   uint32 = 0x0101
	EventToggled                     uint32 = 0x0102
	EventValueChanged                uint32 = 0x0103
	EventSelectionChanged            uint32 = 0x0104
	EventCheckedChanged              uint32 = 0x0105
	EventOpened                      uint32 = 0x0106
	EventClosed                      uint32 = 0x0107
	EventDismissed                   uint32 = 0x0108
	EventSubmitted                   uint32 = 0x0109
	EventHoverChanged                uint32 = 0x010A
	EventPressedChanged              uint32 = 0x010B
	EventFocusChanged                uint32 = 0x010C
	EventScrolled                    uint32 = 0x010D
	EventItemActivated               uint32 = 0x010E
	EventItemSelected                uint32 = 0x010F
	EventDataChanged                 uint32 = 0x0110
	EventVisibilityChanged           uint32 = 0x0111
	EventEnabledChanged              uint32 = 0x0112
	ComponentEventA11yAction         uint32 = 0x0113
	EventConfirmed                   uint32 = 0x0114
	EventCanceled                    uint32 = 0x0115
	EventShown                       uint32 = 0x0116
	EventHidden                      uint32 = 0x0117
	ComponentEventAnimationCompleted uint32 = 0x0118
	EventExpandedChanged             uint32 = 0x0119
	EventIndeterminateChanged        uint32 = 0x011A
	EventLayoutChanged               uint32 = 0x011B
	EventDismissRequested            uint32 = 0x011C
	EventTriggerChanged              uint32 = 0x011D
	EventCompositeActiveChanged      uint32 = 0x011E
	EventCompositeSelectionChanged   uint32 = 0x011F
	EventPresencePhaseChanged        uint32 = 0x0120
	EventPresenceEnterCompleted      uint32 = 0x0121
	EventPresenceExitCompleted       uint32 = 0x0122
	EventSlotChanged                 uint32 = 0x0123
	EventInvalidChanged              uint32 = 0x0124
)

// Component event flags.
const (
	ComponentEventFlagNone         uint32 = 0
	ComponentEventFlagRepeat       uint32 = 1 << 0
	ComponentEventFlagSecure       uint32 = 1 << 1
	ComponentEventFlagRawInput     uint32 = 1 << 2
	ComponentEventFlagFocusVisible uint32 = 1 << 3
)

// Component type IDs (WY_TYPE_*).
const (
	TypeComponent    uint32 = 1
	TypeButton       uint32 = 2
	TypeIconButton   uint32 = 3
	TypeCheckbox     uint32 = 4
	TypeRadio        uint32 = 5
	TypeToggle       uint32 = 6
	TypeRange        uint32 = 7
	TypeInput        uint32 = 8
	TypeTextArea     uint32 = 9
	TypeScrollArea   uint32 = 10
	TypeScrollBar    uint32 = 11
	TypeList         uint32 = 12
	TypeText         uint32 = 13
	TypeProgressBar  uint32 = 14
	TypeSpinner      uint32 = 15
	TypeBadge        uint32 = 16
	TypeDivider      uint32 = 17
	TypeSpacer       uint32 = 18
	TypeTooltip      uint32 = 19
	TypeModal        uint32 = 20
	TypeNotification uint32 = 21
	TypeFocusScope   uint32 = 22
	TypeRow          uint32 = 23
	TypeColumn       uint32 = 24
	TypeContainer    uint32 = 25
	// Type 26 is View3D (TypeView3D in view3d_media.go).
	TypeTerm        uint32 = 27
	TypeContextMenu uint32 = 28
	// Type 29 is MediaView (TypeMediaView in view3d_media.go).
	TypePopup uint32 = 30
)

// Popup placement values (WY_POPUP_PLACEMENT_*).
const (
	PopupPlacementBottomStart int32 = 0
	PopupPlacementBottomEnd   int32 = 1
	PopupPlacementTopStart    int32 = 2
	PopupPlacementTopEnd      int32 = 3
	PopupPlacementRightStart  int32 = 4
	PopupPlacementRightEnd    int32 = 5
	PopupPlacementLeftStart   int32 = 6
	PopupPlacementLeftEnd     int32 = 7
	PopupPlacementCenter      int32 = 8
)

// Overlay dismissal reasons carried in WY_EVENT_DISMISS_REQUESTED /
// WY_EVENT_DISMISSED payload.i64 and WY_PROP_LAST_DISMISS_REASON
// (WY_OVERLAY_DISMISS_REASON_*).
const (
	OverlayDismissReasonNone             int32 = 0
	OverlayDismissReasonProgrammatic     int32 = 1
	OverlayDismissReasonEscape           int32 = 2
	OverlayDismissReasonOutsidePointer   int32 = 3
	OverlayDismissReasonTriggerToggle    int32 = 4
	OverlayDismissReasonFocusLoss        int32 = 5
	OverlayDismissReasonAncestorClose    int32 = 6
	OverlayDismissReasonDestroy          int32 = 7
	OverlayDismissReasonAnchorDestroyed  int32 = 8
	OverlayDismissReasonTriggerDestroyed int32 = 9
)

// Overlay dismissal policy bits (WY_OVERLAY_DISMISS_POLICY_*).
const (
	OverlayDismissPolicyEscape         uint32 = 1 << 0
	OverlayDismissPolicyOutsidePointer uint32 = 1 << 1
	OverlayDismissPolicyFocusLoss      uint32 = 1 << 2
	OverlayDismissPolicyAncestorClose  uint32 = 1 << 3
)

// Overlay placement result bits (WY_OVERLAY_PLACEMENT_FLAG_*).
const (
	OverlayPlacementFlagFlippedX    uint32 = 1 << 0
	OverlayPlacementFlagFlippedY    uint32 = 1 << 1
	OverlayPlacementFlagShiftedX    uint32 = 1 << 2
	OverlayPlacementFlagShiftedY    uint32 = 1 << 3
	OverlayPlacementFlagRTL         uint32 = 1 << 4
	OverlayPlacementFlagMatchWidth  uint32 = 1 << 5
	OverlayPlacementFlagArrow       uint32 = 1 << 6
	OverlayPlacementFlagClamped     uint32 = 1 << 7
	OverlayPlacementFlagAnchorPoint uint32 = 1 << 8
)

// Overlay layer flags (WY_OVERLAY_LAYER_FLAG_*).
const (
	OverlayLayerFlagOpen          uint32 = 1 << 0
	OverlayLayerFlagModal         uint32 = 1 << 1
	OverlayLayerFlagFocusTrap     uint32 = 1 << 2
	OverlayLayerFlagScrollLock    uint32 = 1 << 3
	OverlayLayerFlagTopmost       uint32 = 1 << 4
	OverlayLayerFlagTopTrapping   uint32 = 1 << 5
	OverlayLayerFlagTopScrollLock uint32 = 1 << 6
	OverlayLayerFlagInert         uint32 = 1 << 7
)

// Composite orientation values (WY_COMPOSITE_ORIENTATION_*).
const (
	CompositeOrientationBoth       int32 = 0
	CompositeOrientationHorizontal int32 = 1
	CompositeOrientationVertical   int32 = 2
)

// Composite selection modes (WY_COMPOSITE_SELECTION_*).
const (
	CompositeSelectionNone     int32 = 0
	CompositeSelectionSingle   int32 = 1
	CompositeSelectionMultiple int32 = 2
	CompositeSelectionRange    int32 = 3
)

// Composite item flags carried in wy_composite_item.flags
// (WY_COMPOSITE_ITEM_*).
const (
	CompositeItemFocused     uint32 = 1 << 0
	CompositeItemActive      uint32 = 1 << 1
	CompositeItemSelected    uint32 = 1 << 2
	CompositeItemDisabled    uint32 = 1 << 3
	CompositeItemHidden      uint32 = 1 << 4
	CompositeItemRangeAnchor uint32 = 1 << 5
)

// Presence phases carried in wy_presence_state.phase and
// WY_EVENT_PRESENCE_PHASE_CHANGED payload.i64 (WY_PRESENCE_PHASE_*).
const (
	PresencePhaseHidden   int32 = 0
	PresencePhaseEntering int32 = 1
	PresencePhaseVisible  int32 = 2
	PresencePhaseExiting  int32 = 3
)

// Property IDs (WY_PROP_*).
const (
	PropVisible                    uint32 = 0x0001
	PropEnabled                    uint32 = 0x0002
	PropFocusable                  uint32 = 0x0003
	PropFocused                    uint32 = 0x0004
	PropDebugName                  uint32 = 0x0005
	PropStyleScope                 uint32 = 0x0006
	PropParent                     uint32 = 0x0007
	PropChildCount                 uint32 = 0x0008
	PropTypeID                     uint32 = 0x0009
	PropStableID                   uint32 = 0x000A
	PropTooltip                    uint32 = 0x000B
	PropCursor                     uint32 = 0x000C
	PropOpacity                    uint32 = 0x000D
	PropZIndex                     uint32 = 0x000E
	PropStyle                      uint32 = 0x000F
	PropLayoutRect                 uint32 = 0x0010
	PropBounds                     uint32 = 0x0011
	PropLifecycleState             uint32 = 0x0012
	PropText                       uint32 = 0x0101
	PropTextStyle                  uint32 = 0x0102
	PropPlaceholder                uint32 = 0x0103
	PropTextAlign                  uint32 = 0x0104
	PropTextWrap                   uint32 = 0x0105
	PropLineHeight                 uint32 = 0x0106
	PropLetterSpacing              uint32 = 0x0107
	PropTextColor                  uint32 = 0x0108
	PropTextSize                   uint32 = 0x0109
	PropFont                       uint32 = 0x010A
	PropLabel                      uint32 = 0x010B
	PropTitle                      uint32 = 0x010C
	PropMessage                    uint32 = 0x010D
	PropDescription                uint32 = 0x010E
	PropIcon                       uint32 = 0x010F
	PropValueText                  uint32 = 0x0110
	PropDisplayText                uint32 = 0x0111
	PropMaxLength                  uint32 = 0x0112
	PropReadOnly                   uint32 = 0x0113
	PropSecure                     uint32 = 0x0114
	PropInputScope                 uint32 = 0x0115
	PropCaret                      uint32 = 0x0116
	PropSelectionStart             uint32 = 0x0117
	PropSelectionEnd               uint32 = 0x0118
	PropCompositionStart           uint32 = 0x0119
	PropCompositionEnd             uint32 = 0x011A
	PropMultiline                  uint32 = 0x011B
	PropAcceptTab                  uint32 = 0x011C
	PropSelectable                 uint32 = 0x011D
	PropValue                      uint32 = 0x0201
	PropMin                        uint32 = 0x0202
	PropMax                        uint32 = 0x0203
	PropStep                       uint32 = 0x0204
	PropProgress                   uint32 = 0x0205
	PropCount                      uint32 = 0x0206
	PropMaxCount                   uint32 = 0x0207
	PropDurationMS                 uint32 = 0x0208
	PropDelayMS                    uint32 = 0x0209
	PropSize                       uint32 = 0x020A
	PropThickness                  uint32 = 0x020B
	PropVertical                   uint32 = 0x020C
	PropColor                      uint32 = 0x020D
	PropOffset                     uint32 = 0x020E
	PropMaxOffset                  uint32 = 0x020F
	PropViewportExtent             uint32 = 0x0210
	PropContentExtent              uint32 = 0x0211
	PropItemHeight                 uint32 = 0x0212
	PropSelectedIndex              uint32 = 0x0213
	PropItemCount                  uint32 = 0x0214
	PropMaterializedCount          uint32 = 0x0215
	PropFirstMaterialized          uint32 = 0x0216
	PropLastMaterialized           uint32 = 0x0217
	PropOrientation                uint32 = 0x0218
	PropRemainingMS                uint32 = 0x0219
	PropQueueCount                 uint32 = 0x021A
	PropScrollbarTrackColor        uint32 = 0x021B
	PropScrollbarThumbColor        uint32 = 0x021C
	PropScrollbarThumbHoverColor   uint32 = 0x021D
	PropScrollbarThumbPressedColor uint32 = 0x021E
	PropScrollbarRadius            uint32 = 0x021F
	PropControlSize                uint32 = 0x0220
	PropIndicatorSize              uint32 = 0x0221
	PropIndicatorColor             uint32 = 0x0222
	PropIndicatorBorderColor       uint32 = 0x0223
	PropIndicatorBackgroundColor   uint32 = 0x0224
	PropMarkColor                  uint32 = 0x0225
	PropTrackColor                 uint32 = 0x0226
	PropTrackActiveColor           uint32 = 0x0227
	PropThumbColor                 uint32 = 0x0228
	PropTrackSize                  uint32 = 0x0229
	PropThumbSize                  uint32 = 0x022A
	PropChecked                    uint32 = 0x0301
	PropSelected                   uint32 = 0x0302
	PropPressed                    uint32 = 0x0303
	PropHovered                    uint32 = 0x0304
	PropOpen                       uint32 = 0x0305
	PropExpanded                   uint32 = 0x0306
	PropIndeterminate              uint32 = 0x0307
	PropGroupID                    uint32 = 0x0308
	PropRadioGroup                 uint32 = 0x0309
	PropLastAccepted               uint32 = 0x030A
	PropActive                     uint32 = 0x030B
	PropFocusTrap                  uint32 = 0x030C
	PropReturnFocus                uint32 = 0x030D
	PropCanUndo                    uint32 = 0x030E
	PropCanRedo                    uint32 = 0x030F
	PropDragging                   uint32 = 0x0310
	PropEditable                   uint32 = 0x0311
	PropContextMenu                uint32 = 0x0312
	PropGap                        uint32 = 0x0407
	PropPadding                    uint32 = 0x0408
	PropMargin                     uint32 = 0x0409
	PropBackground                 uint32 = 0x040A
	PropBorderColor                uint32 = 0x040B
	PropBorderWidth                uint32 = 0x040C
	PropBorderRadius               uint32 = 0x040D
	PropAlignItems                 uint32 = 0x0410
	PropJustifyContent             uint32 = 0x0411
	PropDataProvider               uint32 = 0x0501
	PropOverscan                   uint32 = 0x0504
	PropRecycle                    uint32 = 0x0505
	PropVariableHeight             uint32 = 0x0506
	PropRowStateStyles             uint32 = 0x0507
	PropAnchor                     uint32 = 0x0601
	PropPlacement                  uint32 = 0x0602
	PropOffsetX                    uint32 = 0x0603
	PropOffsetY                    uint32 = 0x0604
	PropModal                      uint32 = 0x0605
	PropCloseOnEscape              uint32 = 0x0606
	PropCloseOnBackdrop            uint32 = 0x0607
	PropConfirmLabel               uint32 = 0x0608
	PropCancelLabel                uint32 = 0x0609
	PropQueueMax                   uint32 = 0x060A
	PropCollisionPadding           uint32 = 0x060C
	PropArrowSize                  uint32 = 0x060D
	PropMatchAnchorWidth           uint32 = 0x060E
	PropOverlayRTL                 uint32 = 0x060F
	PropOverlayZ                   uint32 = 0x0610
	PropCloseOnFocusLoss           uint32 = 0x0611
	PropScrollLock                 uint32 = 0x0612
	PropReturnFocusFallback        uint32 = 0x0613
	PropLastDismissReason          uint32 = 0x0614
	PropOverlayInert               uint32 = 0x0615
	PropTrigger                    uint32 = 0x0616
	PropCaretRect                  uint32 = 0x0701
	PropIMEArea                    uint32 = 0x0702
	PropCompositionText            uint32 = 0x0703
	PropCandidateCount             uint32 = 0x0704
	PropIMEActive                  uint32 = 0x0706
	PropFocusScope                 uint32 = 0x0901
	PropFocusableCount             uint32 = 0x0902
	PropFocusIndex                 uint32 = 0x0903
	PropCompositeOrientation       uint32 = 0x0904
	PropCompositeLoop              uint32 = 0x0905
	PropCompositeSelectionMode     uint32 = 0x0906
	PropCompositeFollowFocus       uint32 = 0x0907
	PropCompositeFollowSelection   uint32 = 0x0908
	PropCompositeRTL               uint32 = 0x0909
	PropCompositeTypeahead         uint32 = 0x090A
	PropCompositePageStride        uint32 = 0x090B
	PropCompositeActiveIndex       uint32 = 0x090C
	PropCompositeItemKey           uint32 = 0x090D
	PropA11yRole                   uint32 = 0x0B01
	PropA11yName                   uint32 = 0x0B02
	PropA11yDescription            uint32 = 0x0B03
	PropA11yFlags                  uint32 = 0x0B04
	PropA11yValueNow               uint32 = 0x0B05
	PropA11yLabelledBy             uint32 = 0x0B06
	PropA11yDescribedBy            uint32 = 0x0B07
	PropA11yControls               uint32 = 0x0B08
	PropA11yOwns                   uint32 = 0x0B09
	PropA11yActiveDescendant       uint32 = 0x0B0A
	PropInvalid                    uint32 = 0x0B0B
	PropRequired                   uint32 = 0x0B0C
	PropPresencePhase              uint32 = 0x0F01
	PropPresenceEnterMS            uint32 = 0x0F02
	PropPresenceExitMS             uint32 = 0x0F03
	PropPresenceHideOnExit         uint32 = 0x0F04
)

// Term component property IDs (WY_PROP_TERM_*).
const (
	PropTermCols                uint32 = 0x0D01
	PropTermRows                uint32 = 0x0D02
	PropTermFont                uint32 = 0x0D03
	PropTermFontSize            uint32 = 0x0D04
	PropTermCellWidth           uint32 = 0x0D05
	PropTermCellHeight          uint32 = 0x0D06
	PropTermScrollbackLimit     uint32 = 0x0D07
	PropTermScrollOffset        uint32 = 0x0D08
	PropTermScrollbackRows      uint32 = 0x0D09
	PropTermBufferRows          uint32 = 0x0D0A
	PropTermAlternateScreen     uint32 = 0x0D0B
	PropTermCursorVisible       uint32 = 0x0D0C
	PropTermCursorRow           uint32 = 0x0D0D
	PropTermCursorCol           uint32 = 0x0D0E
	PropTermCursorStyle         uint32 = 0x0D0F
	PropTermCursorBlink         uint32 = 0x0D10
	PropTermTitle               uint32 = 0x0D11
	PropTermBellCount           uint32 = 0x0D12
	PropTermMouseMode           uint32 = 0x0D13
	PropTermFocusReporting      uint32 = 0x0D14
	PropTermBracketedPaste      uint32 = 0x0D15
	PropTermApplicationCursor   uint32 = 0x0D16
	PropTermApplicationKeypad   uint32 = 0x0D17
	PropTermAutoWrap            uint32 = 0x0D18
	PropTermReverseVideo        uint32 = 0x0D19
	PropTermOriginMode          uint32 = 0x0D1A
	PropTermAutoFit             uint32 = 0x0D1B
	PropTermReflow              uint32 = 0x0D1C
	PropTermBackground          uint32 = 0x0D1D
	PropTermForeground          uint32 = 0x0D1E
	PropTermCursorColor         uint32 = 0x0D1F
	PropTermCursorTextColor     uint32 = 0x0D20
	PropTermSelectionColor      uint32 = 0x0D21
	PropTermSearchColor         uint32 = 0x0D22
	PropTermLinkColor           uint32 = 0x0D23
	PropTermLinkHoverColor      uint32 = 0x0D24
	PropTermLinkHoverBackground uint32 = 0x0D25
	PropTermScrollbarThumbColor uint32 = 0x0D26
	PropTermCompositionText     uint32 = 0x0D27
	PropTermSearchError         uint32 = 0x0D28
	PropTermActiveSearchMatch   uint32 = 0x0D29
	PropTermSearchMatchCount    uint32 = 0x0D2A
	PropTermHoveredLink         uint32 = 0x0D2B
	PropTermOSC52Clipboard      uint32 = 0x0D2C
	PropTermShowScrollbar       uint32 = 0x0D2D
	PropTermSelectionMode       uint32 = 0x0D2E
	PropTermIMEActive           uint32 = 0x0D2F
)

// Action IDs (WY_ACTION_*).
const (
	ActionFocus              uint32 = 0x0001
	ActionBlur               uint32 = 0x0002
	ActionActivate           uint32 = 0x0003
	ActionToggle             uint32 = 0x0004
	ActionSetValue           uint32 = 0x0005
	ActionIncrement          uint32 = 0x0006
	ActionDecrement          uint32 = 0x0007
	ActionOpen               uint32 = 0x0008
	ActionClose              uint32 = 0x0009
	ActionDismiss            uint32 = 0x000A
	ActionSubmit             uint32 = 0x000B
	ActionCancel             uint32 = 0x000C
	ActionConfirm            uint32 = 0x000D
	ActionSelect             uint32 = 0x000E
	ActionClearSelection     uint32 = 0x000F
	ActionScrollTo           uint32 = 0x0010
	ActionScrollBy           uint32 = 0x0011
	ActionEnsureVisible      uint32 = 0x0012
	ActionSelectIndex        uint32 = 0x0013
	ActionCopy               uint32 = 0x0014
	ActionCut                uint32 = 0x0015
	ActionPaste              uint32 = 0x0016
	ActionUndo               uint32 = 0x0017
	ActionRedo               uint32 = 0x0018
	ActionClear              uint32 = 0x0019
	ActionRefresh            uint32 = 0x001B
	ActionShow               uint32 = 0x001C
	ActionHide               uint32 = 0x001D
	ActionTick               uint32 = 0x001E
	ActionBeginEdit          uint32 = 0x001F
	ActionEndEdit            uint32 = 0x0020
	ActionCommitText         uint32 = 0x0021
	ActionSetSelection       uint32 = 0x0022
	ActionSetCaret           uint32 = 0x0023
	ActionFocusFirst         uint32 = 0x0024
	ActionFocusLast          uint32 = 0x0025
	ActionFocusNext          uint32 = 0x0026
	ActionFocusPrev          uint32 = 0x0027
	ActionAddFocusable       uint32 = 0x0028
	ActionRemoveFocusable    uint32 = 0x0029
	ActionClearFocusables    uint32 = 0x002A
	ActionActivateScope      uint32 = 0x002B
	ActionDeactivateScope    uint32 = 0x002C
	ActionAppendItem         uint32 = 0x002D
	ActionRemoveItem         uint32 = 0x002E
	ActionClearItems         uint32 = 0x002F
	ActionSetItemCount       uint32 = 0x0030
	ActionSetItemText        uint32 = 0x0031
	ActionSetTextProvider    uint32 = 0x0032
	ActionAdvance            uint32 = 0x0037
	ActionOpenAt             uint32 = 0x0038
	ActionDismissReason      uint32 = 0x0039
	ActionAttachTrigger      uint32 = 0x003A
	ActionDetachTrigger      uint32 = 0x003B
	ActionCompositeSetActive uint32 = 0x003C
	ActionCompositeHome      uint32 = 0x003D
	ActionCompositeEnd       uint32 = 0x003E
	ActionCompositePageUp    uint32 = 0x003F
	ActionCompositePageDown  uint32 = 0x0040
	ActionCompositeTypeahead uint32 = 0x0041
	ActionCompositeSelect    uint32 = 0x0042
	ActionCompositeSelectAll uint32 = 0x0043
	ActionPresenceShow       uint32 = 0x0044
	ActionPresenceHide       uint32 = 0x0045
	ActionSlotAttach         uint32 = 0x0046
	ActionSlotDetach         uint32 = 0x0047
	ActionSlotClear          uint32 = 0x0048
)

// Term component action IDs (WY_ACTION_TERM_*).
const (
	ActionTermWrite            uint32 = 0x0401
	ActionTermResize           uint32 = 0x0402
	ActionTermFit              uint32 = 0x0403
	ActionTermSetCellSize      uint32 = 0x0404
	ActionTermScrollLines      uint32 = 0x0405
	ActionTermScrollTo         uint32 = 0x0406
	ActionTermScrollToBottom   uint32 = 0x0407
	ActionTermSetSelection     uint32 = 0x0408
	ActionTermSetSelectionMode uint32 = 0x0409
	ActionTermCopySelection    uint32 = 0x040A
	ActionTermPasteClipboard   uint32 = 0x040B
	ActionTermPaste            uint32 = 0x040C
	ActionTermSendKey          uint32 = 0x040D
	ActionTermSendText         uint32 = 0x040E
	ActionTermSearch           uint32 = 0x040F
	ActionTermSearchNext       uint32 = 0x0410
	ActionTermSearchPrevious   uint32 = 0x0411
	ActionTermClearSearch      uint32 = 0x0412
	ActionTermScrollToMatch    uint32 = 0x0413
	ActionTermActivateLink     uint32 = 0x0414
	ActionTermSetPaletteColor  uint32 = 0x0415
	ActionTermResetPalette     uint32 = 0x0416
	ActionTermClearScrollback  uint32 = 0x0417
	ActionTermReset            uint32 = 0x0418
	ActionTermRefreshA11y      uint32 = 0x0419
	ActionTermTakeOutput       uint32 = 0x041A
)

// Accessibility action and flag values (wy_a11y_action / WY_A11Y_*).
const (
	A11yActionFocus     int32 = 0
	A11yActionActivate  int32 = 1
	A11yActionIncrement int32 = 2
	A11yActionDecrement int32 = 3
	A11yActionSetValue  int32 = 4
)

// Accessibility flags (WY_A11Y_*).
const (
	A11yFlagDisabled  uint32 = 1 << 0
	A11yFlagChecked   uint32 = 1 << 1
	A11yFlagSelected  uint32 = 1 << 2
	A11yFlagExpanded  uint32 = 1 << 3
	A11yFlagFocusable uint32 = 1 << 4
	A11yFlagHidden    uint32 = 1 << 5
	A11yFlagSecure    uint32 = 1 << 6
	A11yFlagHasPopup  uint32 = 1 << 7
	A11yFlagModal     uint32 = 1 << 8
	A11yFlagRequired  uint32 = 1 << 9
	A11yFlagInvalid   uint32 = 1 << 10
)

// Accessibility roles from wenyi_components.h (WY_A11Y_ROLE_*).
const (
	A11yRoleGroup    int32 = 14
	A11yRoleTooltip  int32 = 15
	A11yRoleStatus   int32 = 16
	A11yRoleAlert    int32 = 17
	A11yRoleMenu     int32 = 18
	A11yRoleMenuItem int32 = 19
)

// Easing values for wy_animation_key.easing (WY_EASING_*).
const (
	EasingLinear    uint32 = 0
	EasingEaseIn    uint32 = 1
	EasingEaseOut   uint32 = 2
	EasingEaseInOut uint32 = 3
	EasingStep      uint32 = 4
)

// Animation states for wy_animation_info.state (WY_ANIMATION_STATE_*).
const (
	AnimationStateIdle      uint32 = 0
	AnimationStatePlaying   uint32 = 1
	AnimationStatePaused    uint32 = 2
	AnimationStateCompleted uint32 = 3
	AnimationStateStopped   uint32 = 4
)

// Animation playback directions for wy_animation_desc.direction
// (WY_ANIMATION_DIRECTION_*).
const (
	AnimationDirectionNormal           uint32 = 0
	AnimationDirectionReverse          uint32 = 1
	AnimationDirectionAlternate        uint32 = 2
	AnimationDirectionAlternateReverse uint32 = 3
)

// Animation fill modes for wy_animation_desc.fill_mode (WY_ANIMATION_FILL_*).
const (
	AnimationFillNone      uint32 = 0
	AnimationFillForwards  uint32 = 1
	AnimationFillBackwards uint32 = 2
	AnimationFillBoth      uint32 = 3
)

// Item flags carried by wy_data_item.flags (WY_DATA_ITEM_FLAG_*).
const (
	DataItemFlagDisabled  uint32 = 1 << 0
	DataItemFlagSeparator uint32 = 1 << 1
)

// AnimationKey is wy_animation_key (168 bytes).
type AnimationKey struct {
	StructSize uint32
	Flags      uint32
	Prop       uint32
	Easing     uint32
	Time       float64
	Value      Value
	Reserved   [2]uint64
}

// AnimationDesc is wy_animation_desc (88 bytes).
type AnimationDesc struct {
	StructSize     uint32
	Flags          uint32
	Target         uint64
	KeyCount       uint32
	Reserved0      uint32
	Keys           *AnimationKey
	DurationMS     uint32
	DelayMS        uint32
	IterationCount uint32
	Direction      uint32
	FillMode       uint32
	Reserved1      uint32
	Reserved       [4]uint64
}

// AnimationInfo is wy_animation_info (40 bytes).
type AnimationInfo struct {
	StructSize    uint32
	State         uint32
	CurrentTimeMS uint32
	DurationMS    uint32
	Iteration     uint32
	Flags         uint32
	Reserved      [2]uint64
}

// Animation min sizes mirror WY_ANIMATION_*_MIN_SIZE.
var (
	AnimationKeyMinSize  = uint32(unsafe.Sizeof(AnimationKey{}))
	AnimationDescMinSize = uint32(unsafe.Sizeof(AnimationDesc{}))
	AnimationInfoMinSize = uint32(unsafe.Sizeof(AnimationInfo{}))
)

// DataItem is wy_data_item. Strings are borrowed for the duration of the
// provider callback and copied by the native component.
type DataItem struct {
	StructSize uint32
	Flags      uint32
	Height     float32
	A11yRole   int32
	Reserved0  uint32
	Text       Str
	A11yName   Str
	Reserved   [2]uint64
}

// DataProvider is wy_data_provider. User and callback fields are uintptr
// because the public C contract stores them as void* and the wy_data_count_fn,
// wy_data_item_fn, wy_data_text_fn and wy_data_row_fn function pointer types.
type DataProvider struct {
	StructSize uint32
	Flags      uint32
	User       uintptr
	Count      uintptr
	Item       uintptr
	Text       uintptr
	Reserved   [2]uint64
	RowBuilder uintptr
}

// DataItemMinSize mirrors WY_DATA_ITEM_MIN_SIZE.
var DataItemMinSize = uint32(unsafe.Sizeof(DataItem{}))

// DataProviderMinSize mirrors WY_DATA_PROVIDER_MIN_SIZE.
var DataProviderMinSize = uint32(unsafe.Sizeof(DataProvider{}))

// ScrollMetrics is wy_scroll_metrics (80 bytes). It is a borrowed query record;
// callers copy fields while the query callback is active.
type ScrollMetrics struct {
	StructSize     uint32
	Flags          uint32
	Offset         float64
	MaxOffset      float64
	ViewportExtent float64
	ContentExtent  float64
	FirstVisible   int64
	LastVisible    int64
	ItemCount      int64
	Reserved       [2]uint64
}

// VisibleRange is wy_visible_range (40 bytes).
type VisibleRange struct {
	StructSize uint32
	Count      uint32
	First      int64
	Last       int64
	Reserved   [2]uint64
}

// TextInputState is wy_text_input_state (64 bytes).
type TextInputState struct {
	StructSize       uint32
	Flags            uint32
	Caret            int32
	SelectionStart   int32
	SelectionEnd     int32
	CompositionStart int32
	CompositionEnd   int32
	CandidateCount   uint32
	IMEActive        uint32
	Secure           uint32
	ReadOnly         uint32
	Multiline        uint32
	Reserved         [2]uint64
}

// LineMetrics is wy_line_metrics (48 bytes).
type LineMetrics struct {
	StructSize uint32
	LineIndex  uint32
	ByteStart  int32
	ByteEnd    int32
	X          float32
	Y          float32
	Width      float32
	Height     float32
	Reserved   [2]uint64
}

// OverlayPlacement is wy_overlay_placement (144 bytes).
type OverlayPlacement struct {
	StructSize         uint32
	Flags              uint32
	RequestedPlacement int32
	ResolvedPlacement  int32
	Anchor             uint64
	Generation         uint32
	Reserved0          uint32
	Viewport           Rect
	AnchorRect         Rect
	Rect               Rect
	ArrowRect          Rect
	CollisionPadding   float32
	ArrowSize          float32
	Gap                float32
	Reserved1          uint32
	Reserved           [4]uint64
}

// OverlayLayer is wy_overlay_layer (112 bytes).
type OverlayLayer struct {
	StructSize          uint32
	Flags               uint32
	TypeID              uint32
	LastDismissReason   uint32
	DismissPolicy       uint32
	ScrollLockDepth     uint32
	Component           uint64
	Anchor              uint64
	ReturnFocus         uint64
	ReturnFocusFallback uint64
	Order               uint64
	ZIndex              int64
	Rank                int32
	Reserved0           uint32
	Reserved            [4]uint64
}

// CompositeState is wy_composite_state (104 bytes).
type CompositeState struct {
	StructSize      uint32
	Flags           uint32
	Orientation     int32
	SelectionMode   int32
	ActiveIndex     int64
	FocusIndex      int64
	ItemCount       int64
	SelectedCount   int64
	AnchorIndex     int64
	ActiveComponent uint64
	ActiveKey       uint64
	Reserved        [4]uint64
}

// CompositeItem is wy_composite_item (64 bytes).
type CompositeItem struct {
	StructSize uint32
	Flags      uint32
	Index      int32
	Reserved0  uint32
	Component  uint64
	Key        uint64
	Reserved   [4]uint64
}

// PresenceState is wy_presence_state (80 bytes).
type PresenceState struct {
	StructSize    uint32
	Flags         uint32
	Phase         uint32
	ReducedMotion uint32
	ElapsedMS     float64
	EnterMS       uint32
	ExitMS        uint32
	HideOnExit    uint32
	Component     uint64
	Reserved      [4]uint64
}

// A11yRelations is wy_a11y_relations (88 bytes).
type A11yRelations struct {
	StructSize       uint32
	Flags            uint32
	LabelledBy       uint64
	DescribedBy      uint64
	Controls         uint64
	Owns             uint64
	ActiveDescendant uint64
	Required         uint32
	Invalid          uint32
	Reserved         [4]uint64
}

// Query record min sizes mirror WY_*_MIN_SIZE.
var (
	ScrollMetricsMinSize    = uint32(unsafe.Sizeof(ScrollMetrics{}))
	VisibleRangeMinSize     = uint32(unsafe.Sizeof(VisibleRange{}))
	TextInputStateMinSize   = uint32(unsafe.Sizeof(TextInputState{}))
	LineMetricsMinSize      = uint32(unsafe.Sizeof(LineMetrics{}))
	OverlayPlacementMinSize = uint32(unsafe.Sizeof(OverlayPlacement{}))
	OverlayLayerMinSize     = uint32(unsafe.Sizeof(OverlayLayer{}))
	CompositeStateMinSize   = uint32(unsafe.Sizeof(CompositeState{}))
	CompositeItemMinSize    = uint32(unsafe.Sizeof(CompositeItem{}))
	PresenceStateMinSize    = uint32(unsafe.Sizeof(PresenceState{}))
	A11yRelationsMinSize    = uint32(unsafe.Sizeof(A11yRelations{}))
)

// Query IDs (WY_QUERY_*).
const (
	QueryInfo             uint32 = 0x0001
	QueryLayout           uint32 = 0x0002
	QueryBounds           uint32 = 0x0003
	QueryA11y             uint32 = 0x0004
	QueryComputedStyle    uint32 = 0x0005
	QueryStyle            uint32 = 0x0006
	QueryChildren         uint32 = 0x0008
	QueryParent           uint32 = 0x0009
	QueryState            uint32 = 0x000A
	QuerySlots            uint32 = 0x0010
	QueryTextCaretAt      uint32 = 0x0101
	QueryTextOffsetAt     uint32 = 0x0102
	QueryCaretRect        uint32 = 0x0103
	QuerySelectionRects   uint32 = 0x0104
	QueryLineCount        uint32 = 0x0105
	QueryLineMetrics      uint32 = 0x0106
	QueryTextMetrics      uint32 = 0x0107
	QueryComposition      uint32 = 0x0301
	QueryCandidates       uint32 = 0x0302
	QueryIMEArea          uint32 = 0x0303
	QueryTextInputState   uint32 = 0x0304
	QueryStyleState       uint32 = 0x0503
	QueryItemCount        uint32 = 0x0201
	QueryItemAt           uint32 = 0x0202
	QueryVisibleRange     uint32 = 0x0203
	QueryItemText         uint32 = 0x0204
	QueryItemRect         uint32 = 0x0205
	QueryScrollMetrics    uint32 = 0x0206
	QueryDataProvider     uint32 = 0x0207
	QueryOverlayLayer     uint32 = 0x0A01
	QueryOverlayPlacement uint32 = 0x0A02
	QueryCompositeState   uint32 = 0x0A03
	QueryCompositeItem    uint32 = 0x0A04
	QueryPresence         uint32 = 0x0A05
	QueryA11yRelations    uint32 = 0x0A06
)

// Term component query IDs (WY_QUERY_TERM_*).
const (
	QueryTermCellAt             uint32 = 0x0801
	QueryTermRowText            uint32 = 0x0802
	QueryTermMetrics            uint32 = 0x0803
	QueryTermSelection          uint32 = 0x0804
	QueryTermSelectedText       uint32 = 0x0805
	QueryTermSearchMatches      uint32 = 0x0806
	QueryTermLinks              uint32 = 0x0807
	QueryTermLinkAt             uint32 = 0x0808
	QueryTermAccessibilityLines uint32 = 0x0809
	QueryTermAccessibilityCells uint32 = 0x080A
	QueryTermPaletteColor       uint32 = 0x080B
)

// Pointer event types used by wy_context_inject_pointer.
const (
	EventPointerDown   int32 = 0
	EventPointerUp     int32 = 1
	EventPointerMove   int32 = 2
	EventPointerEnter  int32 = 3
	EventPointerLeave  int32 = 4
	EventWheel         int32 = 5
	EventPointerCancel int32 = 21
	EventKeyDown       int32 = 6
	EventKeyUp         int32 = 7
	EventTextInput     int32 = 8
	EventTextEditing   int32 = 9
	EventFocusIn       int32 = 10
	EventFocusOut      int32 = 11
	EventScroll        int32 = 12
)

// Query result callback return codes and component event callback decisions.
const (
	QueryContinue int = 0
	QueryStop     int = 1
	EventContinue int = 0
	EventStop     int = 1
)

// Str is wy_str: explicit-length borrowed UTF-8 bytes.
type Str struct {
	Len   uint32
	Flags uint32
	Data  *byte
}

// Color is wy_color.
type Color struct {
	R, G, B, A uint8
}

// Point is wy_point.
type Point struct {
	X, Y float32
}

// Rect is wy_rect.
type Rect struct {
	X, Y, W, H float32
}

// Insets is wy_insets.
type Insets struct {
	Top, Right, Bottom, Left float32
}

// Length is wy_length.
type Length struct {
	Kind  int32
	Value float32
}

// Style is wy_style. Layout matches the public C header exactly.
type Style struct {
	StructSize     uint32
	Display        int32
	Position       int32
	BoxSizing      int32
	Width          Length
	Height         Length
	Left           Length
	Top            Length
	Right          Length
	Bottom         Length
	MinWidth       Length
	MinHeight      Length
	MaxWidth       Length
	MaxHeight      Length
	Margin         [4]float32
	Padding        [4]float32
	BorderWidth    [4]float32
	Background     Color
	BorderColor    Color
	BorderRadius   [4]float32
	Gap            float32
	FlexGrow       float32
	FlexShrink     float32
	FlexBasis      Length
	AlignItems     int32
	AlignSelf      int32
	JustifyContent int32
	OverflowX      int32
	OverflowY      int32
	Opacity        float32
	ZIndex         int32
	Transform      [6]float32
	Cursor         int32
	BlendMode      int32
	BlurRadius     float32
	ShadowColor    Color
	ShadowOffsetX  float32
	ShadowOffsetY  float32
	ShadowBlur     float32
	// BorderColors holds optional per-side border colors in top, right,
	// bottom, left order. A side with alpha 0 falls back to BorderColor.
	BorderColors [4]Color
	// ShadowAmbientColor and its offset/blur fields describe an optional
	// secondary ambient outer shadow rendered beneath the primary shadow.
	// Alpha 0 disables it and preserves single-shadow rendering.
	ShadowAmbientColor   Color
	ShadowAmbientOffsetX float32
	ShadowAmbientOffsetY float32
	ShadowAmbientBlur    float32
	// Optional style-state transition. Zero duration or an empty properties
	// mask keeps instant behavior. TransitionEasing uses Easing* values;
	// TransitionProperties uses StyleTransition* bits and TransitionFlags uses
	// StyleTransitionFlag* / StyleFlag* bits.
	TransitionDurationMS uint32
	TransitionDelayMS    uint32
	TransitionEasing     int32
	TransitionProperties uint32
	TransitionFlags      uint32
}

// Font family size and style constants mirrored from wy_text_style.
const (
	FontFamilyMax          = 64
	FontStyleNormal  int32 = 0
	FontStyleItalic  int32 = 1
	FontStyleOblique int32 = 2
)

// TextStyle is wy_text_style.
type TextStyle struct {
	StructSize    uint32
	Font          uint64
	Size          float32
	LineHeight    float32
	Color         Color
	Align         int32
	Wrap          int32
	LetterSpacing float32
	// FontFamily is a NUL-terminated UTF-8 OpenType family name used when Font
	// is 0. FontWeight is OS/2 usWeightClass 1..1000 (0 means default 400) and
	// FontStyle is wy_font_style. An explicit Font handle is authoritative.
	FontFamily [FontFamilyMax]byte
	FontWeight int32
	FontStyle  int32
}

// TextCaret is wy_text_caret.
type TextCaret struct {
	StructSize uint32
	X          float32
	Y          float32
	Height     float32
	LineIndex  int32
	ByteOffset int32
}

// TextMetrics is wy_text_metrics.
type TextMetrics struct {
	StructSize uint32
	LineCount  int32
	Width      float32
	Height     float32
	LineHeight float32
	Ascent     float32
	Descent    float32
	Baseline   float32
	Reserved   uint32
}

// Config is wy_config.
type Config struct {
	StructSize            uint32
	Width                 int32
	Height                int32
	Renderer              int32
	PresentMode           int32
	AllowSoftwareFallback uint8
	Headless              uint8
	GPUDriver             *byte
	ContentScale          float32
	MaxFPS                uint32
	RasterThreads         uint32
	MaxFramesInFlight     uint8
	FontDir               *byte
	PlatformID            *byte
	BackendID             *byte
	OutputColorSpace      int32
}

// WindowBackdropDesc is wy_window_backdrop_desc. Flags selects requested
// WY_WINDOW_BACKDROP_* fields; fields not selected are ignored.
type WindowBackdropDesc struct {
	StructSize    uint32
	Flags         uint32
	BlurRadius    float32
	Tint          Color
	NoiseOpacity  float32
	Desaturate    float32
	FallbackColor Color
}

// WindowBackdropState is wy_window_backdrop_state (resolved per-window
// backdrop activation and native capability state).
type WindowBackdropState struct {
	StructSize           uint32
	SupportedFlags       uint32
	RequestedFlags       uint32
	ActiveFlags          uint32
	Supported            uint8
	Active               uint8
	NativeActive         uint8
	FallbackActive       uint8
	HighContrastDisabled uint8
	Reserved             [3]uint8
	FallbackColor        Color
}

// WindowDesc mirrors wy_window_desc. DefaultWindowDesc builds the current
// 96-byte layout explicitly with zero/default fields and the disabled opaque
// backdrop request; the exported wy_window_desc_init symbol initializes only
// the legacy 72-byte layout and wy_window_create accepts both declared sizes
// (zero struct_size is treated as the legacy 72-byte layout).
type WindowDesc struct {
	StructSize    uint32
	Title         *byte
	Width         int32
	Height        int32
	Resizable     uint8
	HighDPI       uint8
	Hidden        uint8
	Fullscreen    uint8
	PresentMode   int32
	DisplayIndex  uint32
	X             int32
	Y             int32
	Positioned    uint8
	Centered      uint8
	FitToWorkArea uint8
	Maximized     uint8
	CustomChrome  uint8
	Parent        unsafe.Pointer
	Modal         uint8
	Backdrop      WindowBackdropDesc
}

// SurfaceDesc is wy_surface_desc. NativeWindow and NativeDisplay are opaque
// platform-native handles interpreted by the selected platform adapter.
type SurfaceDesc struct {
	StructSize    uint32
	NativeWindow  unsafe.Pointer
	NativeDisplay unsafe.Pointer
	Width         int32
	Height        int32
	PresentMode   int32
}

// Color scheme values (wy_color_scheme). Unknown means the selected adapter
// has no system-theme route.
const (
	ColorSchemeUnknown int32 = 0
	ColorSchemeLight   int32 = 1
	ColorSchemeDark    int32 = 2
)

// System theme flag bits (WY_SYSTEM_THEME_*).
const (
	SystemThemeHighContrast  uint32 = 1 << 0
	SystemThemeReducedMotion uint32 = 1 << 1
	SystemThemeSystemColors  uint32 = 1 << 2
)

// SystemTheme is wy_system_theme (OS appearance snapshot, not a design theme).
type SystemTheme struct {
	StructSize  uint32
	ColorScheme int32
	Flags       uint32
	Accent      Color
	Background  Color
	Surface     Color
	Text        Color
}

// Info is wy_info.
type Info struct {
	StructSize                 uint32
	Renderer                   int32
	Driver                     *byte
	Adapter                    *byte
	PixelWidth                 int32
	PixelHeight                int32
	DisplayScale               float32
	HDR                        uint8
	SoftwareFallback           uint8
	PlatformID                 *byte
	BackendID                  *byte
	Capabilities               uint32
	OutputColorSpace           int32
	InputCapabilities          uint32
	ServiceCapabilities        uint32
	SystemTheme                SystemTheme
	FontCapabilities           uint32
	WindowBackdropCapabilities uint32
}

// WindowMetrics is wy_window_metrics.
type WindowMetrics struct {
	StructSize    uint32
	LogicalWidth  int32
	LogicalHeight int32
	PixelWidth    int32
	PixelHeight   int32
	Scale         float32
	DisplayScale  float32
	Minimized     uint8
	Fullscreen    uint8
	Focused       uint8
	Visible       uint8
	Maximized     uint8
	Backdrop      WindowBackdropState
}

// WindowChromeMetrics is wy_window_chrome_metrics.
type WindowChromeMetrics struct {
	StructSize         uint32
	TitlebarHeight     float32
	CaptionButtonWidth float32
	CaptionButtons     uint32
	ResizeBorder       float32
}

// DisplayInfo is wy_display_info. Bounds and WorkArea are physical desktop
// pixels; Scale maps logical window units to physical pixels.
type DisplayInfo struct {
	StructSize uint32
	Index      uint32
	Primary    uint8
	Bounds     Rect
	WorkArea   Rect
	Scale      float32
}

// FrameStats is wy_frame_stats (152 bytes). The Go field layout mirrors the
// public C record, including natural alignment padding around uint64/uint8
// fields.
type FrameStats struct {
	StructSize         uint32
	FrameIndex         uint64
	LayoutUS           uint32
	PaintUS            uint32
	RasterUS           uint32
	UploadUS           uint32
	CompositeUS        uint32
	DirtyRects         uint32
	DrawCalls          uint32
	Instances          uint32
	Triangles          uint32
	Skipped            uint8
	TileCount          uint32
	TileRasterized     uint32
	TileCacheHits      uint32
	TileCacheMisses    uint32
	TileDrawCalls      uint32
	EncodeUS           uint32
	SubmitUS           uint32
	PresentWaitUS      uint32
	GPUWaitUS          uint32
	GPUUS              uint32
	TimingCapabilities uint32
	GPUTimingValid     uint8
	CommandAcquireUS   uint32
	PresentTileBlits   uint32
	FrameTargetReused  uint8
	GPUDrawCalls       uint32
	GlyphAtlasDraws    uint32
	GlyphAtlasGlyphs   uint32
	GlyphPathDraws     uint32
	LayerCacheHits     uint32
	LayerCacheMisses   uint32
	LayerCacheEntries  uint32
	LayerCacheBytes    uint64
}

// PresentStats is wy_present_stats (336 bytes). The Go field layout mirrors
// the public C record, including natural alignment padding around uint64
// fields.
type PresentStats struct {
	StructSize                 uint32
	PresentAttempts            uint32
	PresentFrames              uint32
	PresentAcquires            uint32
	PresentWaits               uint32
	PresentSubmits             uint32
	PresentReadbacks           uint32
	PresentDownloads           uint32
	GPUSubmits                 uint32
	GPUReadbacks               uint32
	GPUDownloads               uint32
	FrameCacheHits             uint32
	FrameCacheMisses           uint32
	DeviceLostCount            uint32
	DamagePixels               uint64
	RenderedPixels             uint64
	GPUMemoryBytes             uint64
	TileCacheBytes             uint64
	TileCacheCapacityBytes     uint64
	GPUIdleWaits               uint32
	TilePresents               uint32
	SoftwarePresents           uint32
	PresentMode                uint32
	FramesInFlightLimit        uint32
	PresentConfigures          uint32
	PacingSleeps               uint32
	PacingSleepUS              uint64
	PresentEncodeUS            uint64
	PresentSubmitUS            uint64
	PresentWaitUS              uint64
	PresentGPUWaitUS           uint64
	TimingCapabilities         uint32
	PresentCommandAcquireUS    uint64
	PresentTileBlits           uint64
	PresentFullframePresents   uint32
	FrameTargetAllocations     uint32
	FrameTargetReuses          uint32
	PresentEncodeMaxUS         uint32
	PresentSubmitMaxUS         uint32
	PresentWaitMaxUS           uint32
	PresentCommandAcquireMaxUS uint32
	StreamBufferAllocations    uint32
	StreamBufferReuses         uint64
	TransientTargetAllocations uint32
	TransientTargetReuses      uint64
	PathGeometryCacheHits      uint64
	PathGeometryCacheMisses    uint64
	GlyphAtlasUploads          uint64
	GlyphAtlasFallbacks        uint64
	GlyphAtlasBytes            uint64
	GlyphAtlasPages            uint32
	GlyphAtlasEntries          uint32
	LayerCacheHits             uint64
	LayerCacheMisses           uint64
	LayerCacheEvictions        uint64
	LayerCacheBytes            uint64
	LayerCacheEntries          uint32
}

// WindowEvent is wy_window_event.
type WindowEvent struct {
	StructSize uint32
	Type       int32
	Width      int32
	Height     int32
	Scale      float32
	Timestamp  float64
}

// DialogFilter is wy_dialog_filter. Strings are UTF-8 and copied by the core
// when a dialog request is submitted.
type DialogFilter struct {
	StructSize uint32
	Name       *byte
	Pattern    *byte
}

// FileDialogDesc is wy_file_dialog_desc.
type FileDialogDesc struct {
	StructSize      uint32
	Title           *byte
	DefaultLocation *byte
	Filters         *DialogFilter
	FilterCount     uint32
	AllowMultiple   uint8
}

// MessageDialogDesc is wy_message_dialog_desc.
type MessageDialogDesc struct {
	StructSize    uint32
	Title         *byte
	Message       *byte
	Buttons       **byte
	ButtonCount   uint32
	DefaultButton int32
	CancelButton  int32
	Flags         uint32
}

// CanvasDesc is wy_canvas_desc.
type CanvasDesc struct {
	StructSize uint32
	Style      Style
	Antialias  uint8
}

// TextureDesc is wy_texture_desc.
type TextureDesc struct {
	StructSize uint32
	Pixels     unsafe.Pointer
	Width      uint32
	Height     uint32
	Stride     uint32
	Format     int32
}

// GradientStop is wy_gradient_stop.
type GradientStop struct {
	Offset float32
	Color  Color
}

// Gradient is wy_gradient.
type Gradient struct {
	StructSize uint32
	Type       int32
	Spread     int32
	Start      Point
	End        Point
	Radius     float32
	Angle      float32
	Stops      *GradientStop
	StopCount  uint32
}

// Stroke is wy_stroke.
type Stroke struct {
	StructSize uint32
	Width      float32
	Color      Color
	Cap        int32
	Join       int32
	MiterLimit float32
	Dash       *float32
	DashCount  uint32
	DashOffset float32
}

// Value is wy_value.
type Value struct {
	StructSize uint32
	Kind       uint32
	Flags      uint32
	Domain     uint32
	I64        int64
	U64        uint64
	F64        float64
	Str        Str
	Color      Color
	Rect       Rect
	Insets     Insets
	Ptr        unsafe.Pointer
	Handle     uint64
	Reserved   [2]uint64
}

// Prop is wy_prop.
type Prop struct {
	StructSize uint32
	ID         uint32
	Value      Value
}

// Slot is wy_slot.
type Slot struct {
	StructSize uint32
	SlotID     uint32
	Flags      uint32
	Reserved0  uint32
	Child      uint64
	Name       Str
	Reserved   [2]uint64
}

// ComponentDesc is wy_component_desc.
type ComponentDesc struct {
	StructSize uint32
	TypeID     uint32
	Flags      uint32
	Reserved0  uint32
	Parent     uint64
	DebugName  Str
	A11yName   Str
	A11yRole   int32
	A11yFlags  uint32
	Props      *Prop
	PropCount  uint32
	Reserved1  uint32
	Slots      *Slot
	SlotCount  uint32
	Reserved2  uint32
	Style      *Style
	TextStyle  *TextStyle
	Reserved   [4]uint64
}

// ComponentInfo is wy_component_info.
type ComponentInfo struct {
	StructSize uint32
	TypeID     uint32
	NodeKind   uint32
	Flags      uint32
	State      uint32
	Reserved0  uint32
	Parent     uint64
	Window     unsafe.Pointer
	StableID   uint64
	ChildCount uint32
	Index      uint32
	Reserved   [2]uint64
}

// ComponentEvent is wy_component_event.
type ComponentEvent struct {
	StructSize        uint32
	EventID           uint32
	EventClass        uint32
	Phase             uint32
	Flags             uint32
	Reserved0         uint32
	Target            uint64
	CurrentTarget     uint64
	TimestampUS       uint64
	Modifiers         uint64
	Payload           Value
	Text              Str
	Strings           *Str
	StringCount       uint32
	Index             int32
	PointerX          float32
	PointerY          float32
	DeltaX            float32
	DeltaY            float32
	Pressure          float32
	GestureScale      float32
	PointerID         int32
	PointerType       int32
	Button            int32
	Key               int32
	Repeat            uint32
	Gesture           int32
	SelectionStart    int32
	SelectionEnd      int32
	CompositionStart  int32
	CompositionEnd    int32
	CandidateCount    int32
	SelectedCandidate int32
	Reserved          [2]uint64
}

// Terminal cell/row/metrics/selection/search-match/link flags
// (WY_COMPONENT_TERM_*).
const (
	ComponentTermCellContinuation       uint32 = 1 << 0
	ComponentTermCellDefaultFG          uint32 = 1 << 1
	ComponentTermCellDefaultBG          uint32 = 1 << 2
	ComponentTermCellBold               uint32 = 1 << 3
	ComponentTermCellItalic             uint32 = 1 << 4
	ComponentTermCellBlink              uint32 = 1 << 5
	ComponentTermCellReverse            uint32 = 1 << 6
	ComponentTermCellConceal            uint32 = 1 << 7
	ComponentTermCellStrike             uint32 = 1 << 8
	ComponentTermCellSmall              uint32 = 1 << 9
	ComponentTermCellWide               uint32 = 1 << 10
	ComponentTermCellSelected           uint32 = 1 << 11
	ComponentTermCellCursor             uint32 = 1 << 12
	ComponentTermCellSearchMatch        uint32 = 1 << 13
	ComponentTermCellDoubleWidthLine    uint32 = 1 << 14
	ComponentTermCellDoubleHeightTop    uint32 = 1 << 15
	ComponentTermCellDoubleHeightBottom uint32 = 1 << 16
)

const (
	ComponentTermRowContinuation    uint32 = 1 << 0
	ComponentTermRowCursorRow       uint32 = 1 << 1
	ComponentTermRowAlternateScreen uint32 = 1 << 2
)

const (
	ComponentTermMetricsAlternateScreen   uint32 = 1 << 0
	ComponentTermMetricsCursorVisible     uint32 = 1 << 1
	ComponentTermMetricsCursorBlink       uint32 = 1 << 2
	ComponentTermMetricsMouseTracking     uint32 = 1 << 3
	ComponentTermMetricsFocusReporting    uint32 = 1 << 4
	ComponentTermMetricsBracketedPaste    uint32 = 1 << 5
	ComponentTermMetricsApplicationCursor uint32 = 1 << 6
	ComponentTermMetricsApplicationKeypad uint32 = 1 << 7
	ComponentTermMetricsAutoWrap          uint32 = 1 << 8
	ComponentTermMetricsReverseVideo      uint32 = 1 << 9
	ComponentTermMetricsOriginMode        uint32 = 1 << 10
	ComponentTermMetricsScrollbarVisible  uint32 = 1 << 11
	ComponentTermMetricsIMEActive         uint32 = 1 << 12
)

const (
	ComponentTermSelectionActive uint32 = 1 << 0
	ComponentTermSelectionBlock  uint32 = 1 << 1
)

const ComponentTermLinkExplicit uint32 = 1 << 0

// ComponentTermCell is wy_component_term_cell.
type ComponentTermCell struct {
	StructSize   uint32
	Flags        uint32
	BufferRow    int32
	Col          int32
	Width        int32
	Font         int32
	Underline    int32
	Baseline     int32
	DoubleHeight uint32
	DoubleWidth  uint32
	Reserved0    uint32
	FG           Color
	BG           Color
	ResolvedFG   Color
	ResolvedBG   Color
	Reserved     [2]uint64
}

// ComponentTermRow is wy_component_term_row.
type ComponentTermRow struct {
	StructSize uint32
	Flags      uint32
	BufferRow  int32
	Cols       int32
	CursorCol  int32
	Reserved0  uint32
	Reserved   [2]uint64
}

// ComponentTermMetrics is wy_component_term_metrics.
type ComponentTermMetrics struct {
	StructSize           uint32
	Flags                uint32
	Cols                 int32
	Rows                 int32
	ScrollbackRows       int32
	ScrollbackLimit      int32
	BufferRows           int32
	ScrollOffset         int32
	CursorRow            int32
	CursorCol            int32
	CursorStyle          int32
	MouseMode            int32
	SelectionMode        int32
	SearchMatchCount     int32
	ActiveSearchMatch    int32
	CellWidth            float32
	CellHeight           float32
	FontSize             float32
	Baseline             float32
	ScrollbarThumbTop    float32
	ScrollbarThumbHeight float32
	ScrollbarWidth       float32
	Reserved0            uint32
	Reserved             [4]uint64
}

// ComponentTermSelection is wy_component_term_selection.
type ComponentTermSelection struct {
	StructSize uint32
	Flags      uint32
	StartRow   int32
	StartCol   int32
	EndRow     int32
	EndCol     int32
	Reserved0  uint32
	Reserved   [2]uint64
}

// ComponentTermSearchMatch is wy_component_term_search_match.
type ComponentTermSearchMatch struct {
	StructSize uint32
	Flags      uint32
	Row        int32
	Col        int32
	EndRow     int32
	EndCol     int32
	Length     int32
	Reserved0  uint32
	Reserved   [2]uint64
}

// ComponentTermLink is wy_component_term_link.
type ComponentTermLink struct {
	StructSize uint32
	Flags      uint32
	StartRow   int32
	StartCol   int32
	EndRow     int32
	EndCol     int32
	Reserved0  uint32
	Reserved   [2]uint64
}

// QueryItem is wy_query_item.
type QueryItem struct {
	StructSize uint32
	QueryID    uint32
	Index      uint32
	Count      uint32
	Flags      uint32
	Reserved0  uint32
	Key        Str
	Value      Value
	Text       Str
	Data       unsafe.Pointer
	DataSize   uint64
	Reserved   [2]uint64
}

// Error is wy_error.
type Error struct {
	StructSize uint32
	Status     int32
	Domain     int32
	Code       int32
	Severity   int32
	Message    Str
	Operation  Str
	Detail     uint64
	Reserved   [2]uint64
}

// A11yInfo is wy_a11y_info.
type A11yInfo struct {
	StructSize  uint32
	Role        int32
	Flags       uint32
	Name        *byte
	Description *byte
	ValueMin    float32
	ValueMax    float32
	ValueNow    float32
	InputScope  int32
}

// ABIIdentity is wy_abi_identity.
type ABIIdentity struct {
	StructSize   uint32
	ABIMajor     uint32
	ABIMinor     uint32
	ABIRevision  uint32
	FeatureLevel uint32
	Flags        uint32
	BuildID      Str
	LockHash     Str
	Capabilities [4]uint64
	Reserved     [4]uint64
}

// ABIRequest is wy_abi_request (64 bytes).
type ABIRequest struct {
	StructSize       uint32
	ABIMajor         uint32
	ABIMinor         uint32
	ABIRevision      uint32
	RequiredFeatures [4]uint64
	Reserved         [2]uint64
}

// ABIReport is wy_abi_report (72 bytes).
type ABIReport struct {
	StructSize          uint32
	Status              int32
	LibraryMajor        uint32
	LibraryMinor        uint32
	LibraryRevision     uint32
	LibraryFeatureLevel uint32
	MissingFeatures     [4]uint64
	Reserved            [2]uint64
}

// Metadata is wy_metadata (112 bytes). Name and Description are static
// borrowed strings in the native content registry and are copied by callers.
type Metadata struct {
	StructSize  uint32
	Kind        uint32
	ID          uint32
	Owner       uint32
	Flags       uint32
	ValueKind   uint32
	EventClass  uint32
	BaseType    uint32
	Name        Str
	Description Str
	MinI64      int64
	MaxI64      int64
	Reserved    [4]uint64
}

// AppConfig is wy_app_config.
type AppConfig struct {
	StructSize uint32
	Flags      uint32
	Context    unsafe.Pointer
	Reserved   [2]uint64
}

// ScaleInfo is wy_scale_info.
type ScaleInfo struct {
	StructSize      uint32
	LayoutWidth     int32
	LayoutHeight    int32
	PhysicalWidth   int32
	PhysicalHeight  int32
	DeviceScale     float32
	PageZoom        float32
	PinchZoom       float32
	RenderScale     float32
	ContentOffsetX  float32
	ContentOffsetY  float32
	LayoutPasses    uint64
	LayoutSkips     uint64
	ScaleEpoch      uint64
	TileCacheResets uint64
}

// Sizes of public C records, computed once from the Go definitions.
var (
	SizeofStyle               = uint32(unsafe.Sizeof(Style{}))
	SizeofTextStyle           = uint32(unsafe.Sizeof(TextStyle{}))
	SizeofTextCaret           = uint32(unsafe.Sizeof(TextCaret{}))
	SizeofTextMetrics         = uint32(unsafe.Sizeof(TextMetrics{}))
	SizeofConfig              = uint32(unsafe.Sizeof(Config{}))
	SizeofWindowDesc          = uint32(unsafe.Sizeof(WindowDesc{}))
	SizeofSurfaceDesc         = uint32(unsafe.Sizeof(SurfaceDesc{}))
	SizeofWindowEvent         = uint32(unsafe.Sizeof(WindowEvent{}))
	SizeofDialogFilter        = uint32(unsafe.Sizeof(DialogFilter{}))
	SizeofFileDialogDesc      = uint32(unsafe.Sizeof(FileDialogDesc{}))
	SizeofMessageDialogDesc   = uint32(unsafe.Sizeof(MessageDialogDesc{}))
	SizeofSystemTheme         = uint32(unsafe.Sizeof(SystemTheme{}))
	SizeofInfo                = uint32(unsafe.Sizeof(Info{}))
	SizeofWindowBackdropDesc  = uint32(unsafe.Sizeof(WindowBackdropDesc{}))
	SizeofWindowBackdropState = uint32(unsafe.Sizeof(WindowBackdropState{}))
	SizeofWindowMetrics       = uint32(unsafe.Sizeof(WindowMetrics{}))
	SizeofWindowChromeMetrics = uint32(unsafe.Sizeof(WindowChromeMetrics{}))
	SizeofDisplayInfo         = uint32(unsafe.Sizeof(DisplayInfo{}))
	SizeofFrameStats          = uint32(unsafe.Sizeof(FrameStats{}))
	SizeofPresentStats        = uint32(unsafe.Sizeof(PresentStats{}))
	SizeofCanvasDesc          = uint32(unsafe.Sizeof(CanvasDesc{}))
	SizeofTextureDesc         = uint32(unsafe.Sizeof(TextureDesc{}))
	SizeofGradientStop        = uint32(unsafe.Sizeof(GradientStop{}))
	SizeofGradient            = uint32(unsafe.Sizeof(Gradient{}))
	SizeofStroke              = uint32(unsafe.Sizeof(Stroke{}))
	SizeofValue               = uint32(unsafe.Sizeof(Value{}))
	SizeofProp                = uint32(unsafe.Sizeof(Prop{}))
	SizeofComponentDesc       = uint32(unsafe.Sizeof(ComponentDesc{}))
	SizeofComponentInfo       = uint32(unsafe.Sizeof(ComponentInfo{}))
	SizeofComponentEvent      = uint32(unsafe.Sizeof(ComponentEvent{}))
	SizeofQueryItem           = uint32(unsafe.Sizeof(QueryItem{}))
	SizeofError               = uint32(unsafe.Sizeof(Error{}))
	SizeofA11yInfo            = uint32(unsafe.Sizeof(A11yInfo{}))
	SizeofABIIdentity         = uint32(unsafe.Sizeof(ABIIdentity{}))
	SizeofABIRequest          = uint32(unsafe.Sizeof(ABIRequest{}))
	SizeofABIReport           = uint32(unsafe.Sizeof(ABIReport{}))
	SizeofMetadata            = uint32(unsafe.Sizeof(Metadata{}))
	SizeofAppConfig           = uint32(unsafe.Sizeof(AppConfig{}))
	SizeofScaleInfo           = uint32(unsafe.Sizeof(ScaleInfo{}))
	SizeofDataItem            = uint32(unsafe.Sizeof(DataItem{}))
	SizeofDataProvider        = uint32(unsafe.Sizeof(DataProvider{}))
	SizeofScrollMetrics       = uint32(unsafe.Sizeof(ScrollMetrics{}))
	SizeofVisibleRange        = uint32(unsafe.Sizeof(VisibleRange{}))
	SizeofTextInputState      = uint32(unsafe.Sizeof(TextInputState{}))
	SizeofOverlayPlacement    = uint32(unsafe.Sizeof(OverlayPlacement{}))
	SizeofOverlayLayer        = uint32(unsafe.Sizeof(OverlayLayer{}))
	SizeofCompositeState      = uint32(unsafe.Sizeof(CompositeState{}))
	SizeofCompositeItem       = uint32(unsafe.Sizeof(CompositeItem{}))
	SizeofPresenceState       = uint32(unsafe.Sizeof(PresenceState{}))
	SizeofA11yRelations       = uint32(unsafe.Sizeof(A11yRelations{}))
	SizeofLineMetrics         = uint32(unsafe.Sizeof(LineMetrics{}))
	SizeofAnimationKey        = uint32(unsafe.Sizeof(AnimationKey{}))
	SizeofAnimationDesc       = uint32(unsafe.Sizeof(AnimationDesc{}))
	SizeofAnimationInfo       = uint32(unsafe.Sizeof(AnimationInfo{}))
)

// TextMetricsMinSize mirrors WY_TEXT_METRICS_MIN_SIZE.
const TextMetricsMinSize uint32 = 36

// Sizes of Term query records (wy_component_term_*).
var (
	SizeofComponentTermCell        = uint32(unsafe.Sizeof(ComponentTermCell{}))
	SizeofComponentTermRow         = uint32(unsafe.Sizeof(ComponentTermRow{}))
	SizeofComponentTermMetrics     = uint32(unsafe.Sizeof(ComponentTermMetrics{}))
	SizeofComponentTermSelection   = uint32(unsafe.Sizeof(ComponentTermSelection{}))
	SizeofComponentTermSearchMatch = uint32(unsafe.Sizeof(ComponentTermSearchMatch{}))
	SizeofComponentTermLink        = uint32(unsafe.Sizeof(ComponentTermLink{}))
)

// DefaultStyle mirrors wy_style_init in the public core.
func DefaultStyle() Style {
	return Style{
		StructSize:     SizeofStyle,
		Display:        DisplayBlock,
		Position:       PositionRelative,
		BoxSizing:      BoxBorderBox,
		Width:          Length{Kind: LengthAuto},
		Height:         Length{Kind: LengthAuto},
		Left:           Length{Kind: LengthAuto},
		Top:            Length{Kind: LengthAuto},
		Right:          Length{Kind: LengthAuto},
		Bottom:         Length{Kind: LengthAuto},
		MinWidth:       Length{Kind: LengthAuto},
		MinHeight:      Length{Kind: LengthAuto},
		MaxWidth:       Length{Kind: LengthAuto},
		MaxHeight:      Length{Kind: LengthAuto},
		FlexBasis:      Length{Kind: LengthAuto},
		FlexShrink:     1,
		AlignItems:     AlignStretch,
		AlignSelf:      AlignAuto,
		JustifyContent: JustifyStart,
		// Negative zero marks an unspecified gap while comparing equal to 0.
		Gap:       float32(math.Copysign(0, -1)),
		OverflowX: OverflowVisible,
		OverflowY: OverflowVisible,
		Opacity:   1,
		Transform: [6]float32{1, 0, 0, 1, 0, 0},
		BlendMode: BlendSrcOver,
	}
}

// DefaultWindowBackdropDesc mirrors wy_window_backdrop_desc_init.
func DefaultWindowBackdropDesc() WindowBackdropDesc {
	return WindowBackdropDesc{
		StructSize:    SizeofWindowBackdropDesc,
		FallbackColor: Color{0, 0, 0, 255},
	}
}

// DefaultTextStyle mirrors wy_text_style_init in the public core.
func DefaultTextStyle() TextStyle {
	return TextStyle{
		StructSize: SizeofTextStyle,
		Size:       16,
		Color:      Color{0, 0, 0, 255},
		Align:      TextAlignLeft,
		Wrap:       1,
		FontWeight: 400,
		FontStyle:  FontStyleNormal,
	}
}

// DefaultCanvasDesc mirrors wy_canvas_desc_init in the public core.
func DefaultCanvasDesc() CanvasDesc {
	return CanvasDesc{
		StructSize: SizeofCanvasDesc,
		Style:      DefaultStyle(),
		Antialias:  1,
	}
}

// DefaultConfig mirrors wy_config_init in the public core.
func DefaultConfig() Config {
	return Config{
		StructSize:            SizeofConfig,
		Width:                 800,
		Height:                600,
		Renderer:              RendererAuto,
		PresentMode:           0,
		AllowSoftwareFallback: 1,
		MaxFramesInFlight:     2,
		OutputColorSpace:      0,
	}
}

// DefaultSurfaceDesc mirrors wy_surface_desc_init.
func DefaultSurfaceDesc() SurfaceDesc {
	return SurfaceDesc{StructSize: SizeofSurfaceDesc, PresentMode: PresentModeDefault}
}

// DefaultWindowDesc mirrors the current-size (96-byte) wy_window_desc_init
// defaults, including the disabled 28-byte backdrop with opaque black
// fallback. The exported wy_window_desc_init symbol intentionally initializes
// only the legacy 72-byte layout.
func DefaultWindowDesc() WindowDesc {
	return WindowDesc{
		StructSize:   SizeofWindowDesc,
		Width:        800,
		Height:       600,
		Resizable:    1,
		HighDPI:      1,
		PresentMode:  0,
		DisplayIndex: 0xffffffff,
		Centered:     1,
		Backdrop:     DefaultWindowBackdropDesc(),
	}
}

// DefaultWindowChromeMetrics mirrors wy_window_chrome_metrics_init.
func DefaultWindowChromeMetrics() WindowChromeMetrics {
	return WindowChromeMetrics{
		StructSize:         SizeofWindowChromeMetrics,
		TitlebarHeight:     36,
		CaptionButtonWidth: 46,
		CaptionButtons:     TitlebarButtonMinimize | TitlebarButtonMaximize | TitlebarButtonClose,
		ResizeBorder:       6,
	}
}

// DefaultAppConfig mirrors wy_app_config_init.
func DefaultAppConfig() AppConfig {
	return AppConfig{StructSize: SizeofAppConfig}
}

// DefaultFileDialogDesc mirrors the field initialization of
// wy_file_dialog_desc_init. The Go wrapper supplies the default title string.
func DefaultFileDialogDesc() FileDialogDesc {
	return FileDialogDesc{StructSize: SizeofFileDialogDesc}
}

// DefaultMessageDialogDesc mirrors the field initialization of
// wy_message_dialog_desc_init. The Go wrapper supplies the default title string.
func DefaultMessageDialogDesc() MessageDialogDesc {
	return MessageDialogDesc{StructSize: SizeofMessageDialogDesc}
}

// MakeI64 builds a wy_value carrying an int64.
func MakeI64(v int64) Value {
	return Value{StructSize: SizeofValue, Kind: ValueI64, I64: v}
}

// MakeF64 builds a wy_value carrying a float64.
func MakeF64(v float64) Value {
	return Value{StructSize: SizeofValue, Kind: ValueF64, F64: v}
}

// MakeBool builds a wy_value carrying a boolean.
func MakeBool(v bool) Value {
	u := uint64(0)
	if v {
		u = 1
	}
	return Value{StructSize: SizeofValue, Kind: ValueBool, U64: u}
}

// MakeHandle builds a wy_value carrying a handle.
func MakeHandle(v uint64) Value {
	return Value{StructSize: SizeofValue, Kind: ValueHandle, Handle: v}
}

// MakeStr builds a wy_value carrying borrowed UTF-8 bytes.
func MakeStr(data *byte, n uint32) Value {
	return Value{
		StructSize: SizeofValue,
		Kind:       ValueStr,
		Str:        Str{Len: n, Flags: StrBorrowed, Data: data},
	}
}

// MakeColor builds a wy_value carrying a color.
func MakeColor(c Color) Value {
	return Value{StructSize: SizeofValue, Kind: ValueColor, Color: c}
}
