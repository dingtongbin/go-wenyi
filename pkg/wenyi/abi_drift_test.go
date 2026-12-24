// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func findWenyiCheckout(t *testing.T) string {
	t.Helper()
	candidates := make([]string, 0, 5)
	if root := os.Getenv("WENYI_ROOT"); root != "" {
		candidates = append(candidates, root)
	}
	if library := os.Getenv("WENYI_LIBRARY"); library != "" {
		// <root>/build/shared/libwenyi.dll -> <root>
		candidates = append(candidates, filepath.Join(filepath.Dir(library), "..", ".."))
	}
	candidates = append(candidates,
		filepath.Join("..", "..", "..", "wenyi"),
		filepath.Join("..", "..", "wenyi"),
	)
	for _, candidate := range candidates {
		root := filepath.Clean(candidate)
		if info, err := os.Stat(filepath.Join(root, "include", "wenyi", "wenyi_components.h")); err != nil || info.IsDir() {
			continue
		}
		if _, err := os.Stat(filepath.Join(root, "abi", "wenyi.api.lock.json")); err != nil {
			continue
		}
		return root
	}
	t.Skip("wenyi checkout with public headers and abi/wenyi.api.lock.json is unavailable")
	return ""
}

func normalizeABIName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for _, r := range name {
		if r == '_' {
			continue
		}
		if r >= 'A' && r <= 'Z' {
			r += 'a' - 'A'
		}
		b.WriteRune(r)
	}
	return b.String()
}

func TestWenyiLockedLayoutDrift(t *testing.T) {
	root := findWenyiCheckout(t)
	data, err := os.ReadFile(filepath.Join(root, "abi", "wenyi.api.lock.json"))
	if err != nil {
		t.Fatalf("read wenyi API lock: %v", err)
	}
	var lock struct {
		Layout []struct {
			Align   int            `json:"align"`
			Name    string         `json:"name"`
			Offsets map[string]int `json:"offsets"`
			Size    int            `json:"size"`
		} `json:"layout"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		t.Fatalf("parse wenyi API lock: %v", err)
	}
	layouts := make(map[string]struct {
		Align   int
		Offsets map[string]int
		Size    int
	}, len(lock.Layout))
	for _, entry := range lock.Layout {
		layouts[entry.Name] = struct {
			Align   int
			Offsets map[string]int
			Size    int
		}{entry.Align, entry.Offsets, entry.Size}
	}

	// Records mirrored by internal/cabi. Checking them against wenyi's locked
	// x64 layout catches appended fields and reordered/shifted members before
	// they cause WY_ERR_ABI_STRUCT_TOO_SMALL failures at runtime.
	mirrors := map[string]reflect.Type{
		"wy_color":                       reflect.TypeOf(cabi.Color{}),
		"wy_point":                       reflect.TypeOf(cabi.Point{}),
		"wy_rect":                        reflect.TypeOf(cabi.Rect{}),
		"wy_insets":                      reflect.TypeOf(cabi.Insets{}),
		"wy_length":                      reflect.TypeOf(cabi.Length{}),
		"wy_str":                         reflect.TypeOf(cabi.Str{}),
		"wy_value":                       reflect.TypeOf(cabi.Value{}),
		"wy_prop":                        reflect.TypeOf(cabi.Prop{}),
		"wy_style":                       reflect.TypeOf(cabi.Style{}),
		"wy_text_style":                  reflect.TypeOf(cabi.TextStyle{}),
		"wy_text_caret":                  reflect.TypeOf(cabi.TextCaret{}),
		"wy_text_metrics":                reflect.TypeOf(cabi.TextMetrics{}),
		"wy_canvas_desc":                 reflect.TypeOf(cabi.CanvasDesc{}),
		"wy_texture_desc":                reflect.TypeOf(cabi.TextureDesc{}),
		"wy_gradient_stop":               reflect.TypeOf(cabi.GradientStop{}),
		"wy_gradient":                    reflect.TypeOf(cabi.Gradient{}),
		"wy_stroke":                      reflect.TypeOf(cabi.Stroke{}),
		"wy_component_desc":              reflect.TypeOf(cabi.ComponentDesc{}),
		"wy_component_info":              reflect.TypeOf(cabi.ComponentInfo{}),
		"wy_component_event":             reflect.TypeOf(cabi.ComponentEvent{}),
		"wy_query_item":                  reflect.TypeOf(cabi.QueryItem{}),
		"wy_error":                       reflect.TypeOf(cabi.Error{}),
		"wy_a11y_info":                   reflect.TypeOf(cabi.A11yInfo{}),
		"wy_abi_identity":                reflect.TypeOf(cabi.ABIIdentity{}),
		"wy_abi_request":                 reflect.TypeOf(cabi.ABIRequest{}),
		"wy_abi_report":                  reflect.TypeOf(cabi.ABIReport{}),
		"wy_metadata":                    reflect.TypeOf(cabi.Metadata{}),
		"wy_window_desc":                 reflect.TypeOf(cabi.WindowDesc{}),
		"wy_window_backdrop_desc":        reflect.TypeOf(cabi.WindowBackdropDesc{}),
		"wy_window_backdrop_state":       reflect.TypeOf(cabi.WindowBackdropState{}),
		"wy_surface_desc":                reflect.TypeOf(cabi.SurfaceDesc{}),
		"wy_config":                      reflect.TypeOf(cabi.Config{}),
		"wy_system_theme":                reflect.TypeOf(cabi.SystemTheme{}),
		"wy_info":                        reflect.TypeOf(cabi.Info{}),
		"wy_window_event":                reflect.TypeOf(cabi.WindowEvent{}),
		"wy_window_metrics":              reflect.TypeOf(cabi.WindowMetrics{}),
		"wy_frame_stats":                 reflect.TypeOf(cabi.FrameStats{}),
		"wy_present_stats":               reflect.TypeOf(cabi.PresentStats{}),
		"wy_camera":                      reflect.TypeOf(cabi.Camera{}),
		"wy_vertex":                      reflect.TypeOf(cabi.Vertex{}),
		"wy_mesh_desc":                   reflect.TypeOf(cabi.MeshDesc{}),
		"wy_material_desc":               reflect.TypeOf(cabi.MaterialDesc{}),
		"wy_instance_desc":               reflect.TypeOf(cabi.InstanceDesc{}),
		"wy_view3d_desc":                 reflect.TypeOf(cabi.View3DDesc{}),
		"wy_component_view3d_pick":       reflect.TypeOf(cabi.ComponentView3DPick{}),
		"wy_component_media_backend":     reflect.TypeOf(cabi.ComponentMediaBackend{}),
		"wy_data_item":                   reflect.TypeOf(cabi.DataItem{}),
		"wy_data_provider":               reflect.TypeOf(cabi.DataProvider{}),
		"wy_scroll_metrics":              reflect.TypeOf(cabi.ScrollMetrics{}),
		"wy_visible_range":               reflect.TypeOf(cabi.VisibleRange{}),
		"wy_text_input_state":            reflect.TypeOf(cabi.TextInputState{}),
		"wy_line_metrics":                reflect.TypeOf(cabi.LineMetrics{}),
		"wy_overlay_placement":           reflect.TypeOf(cabi.OverlayPlacement{}),
		"wy_overlay_layer":               reflect.TypeOf(cabi.OverlayLayer{}),
		"wy_composite_state":             reflect.TypeOf(cabi.CompositeState{}),
		"wy_composite_item":              reflect.TypeOf(cabi.CompositeItem{}),
		"wy_presence_state":              reflect.TypeOf(cabi.PresenceState{}),
		"wy_a11y_relations":              reflect.TypeOf(cabi.A11yRelations{}),
		"wy_animation_key":               reflect.TypeOf(cabi.AnimationKey{}),
		"wy_animation_desc":              reflect.TypeOf(cabi.AnimationDesc{}),
		"wy_animation_info":              reflect.TypeOf(cabi.AnimationInfo{}),
		"wy_component_term_cell":         reflect.TypeOf(cabi.ComponentTermCell{}),
		"wy_component_term_row":          reflect.TypeOf(cabi.ComponentTermRow{}),
		"wy_component_term_metrics":      reflect.TypeOf(cabi.ComponentTermMetrics{}),
		"wy_component_term_selection":    reflect.TypeOf(cabi.ComponentTermSelection{}),
		"wy_component_term_search_match": reflect.TypeOf(cabi.ComponentTermSearchMatch{}),
		"wy_component_term_link":         reflect.TypeOf(cabi.ComponentTermLink{}),
	}

	names := make([]string, 0, len(mirrors))
	for name := range mirrors {
		names = append(names, name)
	}
	sort.Strings(names)
	for _, name := range names {
		entry, ok := layouts[name]
		if !ok {
			t.Errorf("wenyi API lock is missing mirrored record %s", name)
			continue
		}
		typ := mirrors[name]
		if int(typ.Size()) != entry.Size {
			t.Errorf("%s size = %d, locked wenyi layout = %d", name, typ.Size(), entry.Size)
		}
		if int(typ.Align()) != entry.Align {
			t.Errorf("%s align = %d, locked wenyi layout = %d", name, typ.Align(), entry.Align)
		}
		fields := make(map[string]int, typ.NumField())
		for i := 0; i < typ.NumField(); i++ {
			field := typ.Field(i)
			if field.PkgPath != "" {
				continue
			}
			fields[normalizeABIName(field.Name)] = int(field.Offset)
		}
		for fieldName, wantOffset := range entry.Offsets {
			gotOffset, present := fields[normalizeABIName(fieldName)]
			if !present {
				t.Errorf("%s is missing Go field for locked member %q (offset %d)", name, fieldName, wantOffset)
				continue
			}
			if gotOffset != wantOffset {
				t.Errorf("%s.%s offset = %d, locked wenyi layout = %d", name, fieldName, gotOffset, wantOffset)
			}
		}
		if len(fields) != len(entry.Offsets) {
			var extra []string
			locked := make(map[string]struct{}, len(entry.Offsets))
			for fieldName := range entry.Offsets {
				locked[normalizeABIName(fieldName)] = struct{}{}
			}
			for fieldName := range fields {
				if _, ok := locked[fieldName]; !ok {
					extra = append(extra, fieldName)
				}
			}
			sort.Strings(extra)
			t.Errorf("%s mirrors %d Go fields but wenyi lock has %d members (extra Go fields: %v)",
				name, len(fields), len(entry.Offsets), extra)
		}
	}
}

func readCabiSources(t *testing.T) string {
	t.Helper()
	entries, err := os.ReadDir(filepath.Join("..", "..", "internal", "cabi"))
	if err != nil {
		t.Fatalf("read internal/cabi: %v", err)
	}
	var b strings.Builder
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".go") || strings.HasSuffix(entry.Name(), "_test.go") {
			continue
		}
		data, err := os.ReadFile(filepath.Join("..", "..", "internal", "cabi", entry.Name()))
		if err != nil {
			t.Fatalf("read internal/cabi/%s: %v", entry.Name(), err)
		}
		b.Write(data)
		b.WriteByte('\n')
	}
	return b.String()
}

func readWenyiHeader(t *testing.T, root, relative string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, filepath.FromSlash(relative)))
	if err != nil {
		t.Fatalf("read %s: %v", relative, err)
	}
	return string(data)
}

func cHeaderValue(header, name string) (string, bool) {
	pattern := regexp.MustCompile(`(?m)\b` + regexp.QuoteMeta(name) + `\s*=\s*([^,\n}]+)`)
	match := pattern.FindStringSubmatch(header)
	if match == nil {
		return "", false
	}
	return strings.TrimSpace(match[1]), true
}

type cIntegerParser struct {
	text string
	pos  int
}

func (p *cIntegerParser) skipSpace() {
	for p.pos < len(p.text) && (p.text[p.pos] == ' ' || p.text[p.pos] == '\t' ||
		p.text[p.pos] == '\r' || p.text[p.pos] == '\n') {
		p.pos++
	}
}

func (p *cIntegerParser) consume(token string) bool {
	p.skipSpace()
	if strings.HasPrefix(p.text[p.pos:], token) {
		p.pos += len(token)
		return true
	}
	return false
}

func (p *cIntegerParser) parseOr() (uint64, bool) {
	value, ok := p.parseXor()
	for ok && p.consume("|") {
		var rhs uint64
		rhs, ok = p.parseXor()
		value |= rhs
	}
	return value, ok
}

func (p *cIntegerParser) parseXor() (uint64, bool) {
	value, ok := p.parseAnd()
	for ok && p.consume("^") {
		var rhs uint64
		rhs, ok = p.parseAnd()
		value ^= rhs
	}
	return value, ok
}

func (p *cIntegerParser) parseAnd() (uint64, bool) {
	value, ok := p.parseShift()
	for ok && p.consume("&") {
		var rhs uint64
		rhs, ok = p.parseShift()
		value &= rhs
	}
	return value, ok
}

func (p *cIntegerParser) parseShift() (uint64, bool) {
	value, ok := p.parseAdd()
	for ok {
		p.skipSpace()
		switch {
		case strings.HasPrefix(p.text[p.pos:], "<<"):
			p.pos += 2
			var shift uint64
			shift, ok = p.parseAdd()
			if !ok || shift >= 64 {
				return 0, false
			}
			value <<= shift
		case strings.HasPrefix(p.text[p.pos:], ">>"):
			p.pos += 2
			var shift uint64
			shift, ok = p.parseAdd()
			if !ok || shift >= 64 {
				return 0, false
			}
			value >>= shift
		default:
			return value, true
		}
	}
	return value, false
}

func (p *cIntegerParser) parseAdd() (uint64, bool) {
	value, ok := p.parseUnary()
	for ok {
		p.skipSpace()
		if p.pos < len(p.text) && p.text[p.pos] == '+' {
			p.pos++
			var rhs uint64
			rhs, ok = p.parseUnary()
			value += rhs
		} else if p.pos < len(p.text) && p.text[p.pos] == '-' {
			p.pos++
			var rhs uint64
			rhs, ok = p.parseUnary()
			if !ok || value < rhs {
				return 0, false
			}
			value -= rhs
		} else {
			return value, true
		}
	}
	return value, false
}

func (p *cIntegerParser) parseUnary() (uint64, bool) {
	if p.consume("+") {
		return p.parseUnary()
	}
	if p.consume("-") {
		value, ok := p.parseUnary()
		if !ok || value != 0 {
			return 0, false
		}
		return 0, true
	}
	return p.parsePrimary()
}

func (p *cIntegerParser) parsePrimary() (uint64, bool) {
	p.skipSpace()
	if p.consume("(") {
		value, ok := p.parseOr()
		if !ok || !p.consume(")") {
			return 0, false
		}
		return value, true
	}
	start := p.pos
	for p.pos < len(p.text) {
		c := p.text[p.pos]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') {
			p.pos++
			continue
		}
		break
	}
	if p.pos == start {
		return 0, false
	}
	token := strings.TrimRight(p.text[start:p.pos], "uUlL")
	value, err := strconv.ParseUint(token, 0, 64)
	if err != nil {
		return 0, false
	}
	return value, true
}

func parseCInteger(expr string) (uint64, bool) {
	parser := cIntegerParser{text: expr}
	value, ok := parser.parseOr()
	parser.skipSpace()
	if !ok || parser.pos != len(parser.text) {
		return 0, false
	}
	return value, true
}

func TestWenyiHeaderConstantsDrift(t *testing.T) {
	root := findWenyiCheckout(t)
	components := readWenyiHeader(t, root, "include/wenyi/wenyi_components.h")
	core := readWenyiHeader(t, root, "include/wenyi/wenyi.h")
	platform := readWenyiHeader(t, root, "include/wenyi/wenyi_platform.h")
	cabiSources := readCabiSources(t)

	// Every component event ID in the public header must be mirrored by an
	// equivalent internal/cabi constant.
	headerEvents := make(map[string]uint32)
	eventPattern := regexp.MustCompile(`\b(WY_(?:EVENT|COMPONENT_EVENT)_[A-Z0-9_]+)\s*=\s*(0x[0-9A-Fa-f]+)`)
	for _, match := range eventPattern.FindAllStringSubmatch(components, -1) {
		value, err := strconv.ParseUint(match[2][2:], 16, 32)
		if err != nil {
			t.Fatalf("parse header event %s = %s: %v", match[1], match[2], err)
		}
		headerEvents[match[1]] = uint32(value)
	}
	if len(headerEvents) == 0 {
		t.Fatal("no component event IDs parsed from wenyi_components.h")
	}
	goEvents := make(map[string]uint32)
	goEventPattern := regexp.MustCompile(`(?m)^\s*(?:Event|ComponentEvent)([A-Za-z0-9_]+)\s+uint32\s*=\s*(0x[0-9A-Fa-f]+)`)
	for _, match := range goEventPattern.FindAllStringSubmatch(cabiSources, -1) {
		value, err := strconv.ParseUint(match[2][2:], 16, 32)
		if err != nil {
			t.Fatalf("parse cabi event %s = %s: %v", match[1], match[2], err)
		}
		goEvents[normalizeABIName(match[1])] = uint32(value)
	}
	for name, want := range headerEvents {
		key := normalizeABIName(strings.TrimPrefix(strings.TrimPrefix(name, "WY_COMPONENT_EVENT_"), "WY_EVENT_"))
		got, ok := goEvents[key]
		if !ok {
			t.Errorf("header event %s (0x%04X) has no internal/cabi Event/ComponentEvent mirror", name, want)
		} else if got != want {
			t.Errorf("header event %s = 0x%04X, internal/cabi mirror = 0x%04X", name, want, got)
		}
	}
	if want, ok := headerEvents["WY_EVENT_LAYOUT_CHANGED"]; !ok {
		t.Fatal("WY_EVENT_LAYOUT_CHANGED not found in wenyi_components.h")
	} else if uint32(EventLayoutChanged) != want {
		t.Fatalf("EventLayoutChanged = %#x, header WY_EVENT_LAYOUT_CHANGED = %#x", EventLayoutChanged, want)
	} else if cabi.EventLayoutChanged != want {
		t.Fatalf("cabi.EventLayoutChanged = %#x, header WY_EVENT_LAYOUT_CHANGED = %#x", cabi.EventLayoutChanged, want)
	}
	if expression, ok := cHeaderValue(components, "WY_EVENT_CLASS_LIFECYCLE"); !ok {
		t.Fatal("WY_EVENT_CLASS_LIFECYCLE not found in wenyi_components.h")
	} else if value, ok := parseCInteger(expression); !ok {
		t.Fatalf("cannot parse WY_EVENT_CLASS_LIFECYCLE = %q", expression)
	} else if uint32(value) != EventClassLifecycle {
		t.Fatalf("WY_EVENT_CLASS_LIFECYCLE = %d, EventClassLifecycle = %d", value, EventClassLifecycle)
	} else if uint32(value) != cabi.EventClassLifecycle {
		t.Fatalf("WY_EVENT_CLASS_LIFECYCLE = %d, cabi.EventClassLifecycle = %d", value, cabi.EventClassLifecycle)
	}

	// Scrollbar and indicator property IDs in the synced 0x021B..0x022A range
	// must match both internal/cabi and the exported Property constants.
	headerProps := make(map[string]uint32)
	propPattern := regexp.MustCompile(`\b(WY_PROP_[A-Z0-9_]+)\s*=\s*(0x[0-9A-Fa-f]+)`)
	for _, match := range propPattern.FindAllStringSubmatch(components, -1) {
		value, err := strconv.ParseUint(match[2][2:], 16, 32)
		if err != nil {
			t.Fatalf("parse header property %s = %s: %v", match[1], match[2], err)
		}
		headerProps[match[1]] = uint32(value)
	}
	goProps := make(map[string]uint32)
	goPropPattern := regexp.MustCompile(`(?m)^\s*Prop([A-Za-z0-9_]+)\s+uint32\s*=\s*(0x[0-9A-Fa-f]+)`)
	for _, match := range goPropPattern.FindAllStringSubmatch(cabiSources, -1) {
		value, err := strconv.ParseUint(match[2][2:], 16, 32)
		if err != nil {
			t.Fatalf("parse cabi property %s = %s: %v", match[1], match[2], err)
		}
		goProps[normalizeABIName(match[1])] = uint32(value)
	}
	publicProps := map[string]Property{
		"WY_PROP_COMPOSITION_START":             PropCompositionStart,
		"WY_PROP_COMPOSITION_END":               PropCompositionEnd,
		"WY_PROP_MULTILINE":                     PropMultiline,
		"WY_PROP_ACCEPT_TAB":                    PropAcceptTab,
		"WY_PROP_MATERIALIZED_COUNT":            PropMaterializedCount,
		"WY_PROP_FIRST_MATERIALIZED":            PropFirstMaterialized,
		"WY_PROP_LAST_MATERIALIZED":             PropLastMaterialized,
		"WY_PROP_ORIENTATION":                   PropOrientation,
		"WY_PROP_REMAINING_MS":                  PropRemainingMS,
		"WY_PROP_QUEUE_COUNT":                   PropQueueCount,
		"WY_PROP_CAN_UNDO":                      PropCanUndo,
		"WY_PROP_CAN_REDO":                      PropCanRedo,
		"WY_PROP_EDITABLE":                      PropEditable,
		"WY_PROP_CARET_RECT":                    PropCaretRect,
		"WY_PROP_IME_AREA":                      PropIMEArea,
		"WY_PROP_COMPOSITION_TEXT":              PropCompositionText,
		"WY_PROP_CANDIDATE_COUNT":               PropCandidateCount,
		"WY_PROP_IME_ACTIVE":                    PropIMEActive,
		"WY_PROP_SCROLLBAR_TRACK_COLOR":         PropScrollbarTrackColor,
		"WY_PROP_SCROLLBAR_THUMB_COLOR":         PropScrollbarThumbColor,
		"WY_PROP_SCROLLBAR_THUMB_HOVER_COLOR":   PropScrollbarThumbHoverColor,
		"WY_PROP_SCROLLBAR_THUMB_PRESSED_COLOR": PropScrollbarThumbPressedColor,
		"WY_PROP_SCROLLBAR_RADIUS":              PropScrollbarRadius,
		"WY_PROP_CONTROL_SIZE":                  PropControlSize,
		"WY_PROP_INDICATOR_SIZE":                PropIndicatorSize,
		"WY_PROP_INDICATOR_COLOR":               PropIndicatorColor,
		"WY_PROP_INDICATOR_BORDER_COLOR":        PropIndicatorBorderColor,
		"WY_PROP_INDICATOR_BACKGROUND_COLOR":    PropIndicatorBackgroundColor,
		"WY_PROP_MARK_COLOR":                    PropMarkColor,
		"WY_PROP_TRACK_COLOR":                   PropTrackColor,
		"WY_PROP_TRACK_ACTIVE_COLOR":            PropTrackActiveColor,
		"WY_PROP_THUMB_COLOR":                   PropThumbColor,
		"WY_PROP_TRACK_SIZE":                    PropTrackSize,
		"WY_PROP_THUMB_SIZE":                    PropThumbSize,
		"WY_PROP_ROW_STATE_STYLES":              PropRowStateStyles,
		"WY_PROP_ANCHOR":                        PropAnchor,
		"WY_PROP_PLACEMENT":                     PropPlacement,
		"WY_PROP_OFFSET_X":                      PropOffsetX,
		"WY_PROP_OFFSET_Y":                      PropOffsetY,
		"WY_PROP_COLLISION_PADDING":             PropCollisionPadding,
		"WY_PROP_ARROW_SIZE":                    PropArrowSize,
		"WY_PROP_MATCH_ANCHOR_WIDTH":            PropMatchAnchorWidth,
		"WY_PROP_OVERLAY_RTL":                   PropOverlayRTL,
		"WY_PROP_OVERLAY_Z":                     PropOverlayZ,
		"WY_PROP_CLOSE_ON_FOCUS_LOSS":           PropCloseOnFocusLoss,
		"WY_PROP_SCROLL_LOCK":                   PropScrollLock,
		"WY_PROP_RETURN_FOCUS_FALLBACK":         PropReturnFocusFallback,
		"WY_PROP_LAST_DISMISS_REASON":           PropLastDismissReason,
		"WY_PROP_OVERLAY_INERT":                 PropOverlayInert,
		"WY_PROP_TRIGGER":                       PropTrigger,
		"WY_PROP_COMPOSITE_ORIENTATION":         PropCompositeOrientation,
		"WY_PROP_COMPOSITE_LOOP":                PropCompositeLoop,
		"WY_PROP_COMPOSITE_SELECTION_MODE":      PropCompositeSelectionMode,
		"WY_PROP_COMPOSITE_FOLLOW_FOCUS":        PropCompositeFollowFocus,
		"WY_PROP_COMPOSITE_FOLLOW_SELECTION":    PropCompositeFollowSelection,
		"WY_PROP_COMPOSITE_RTL":                 PropCompositeRTL,
		"WY_PROP_COMPOSITE_TYPEAHEAD":           PropCompositeTypeahead,
		"WY_PROP_COMPOSITE_PAGE_STRIDE":         PropCompositePageStride,
		"WY_PROP_COMPOSITE_ACTIVE_INDEX":        PropCompositeActiveIndex,
		"WY_PROP_COMPOSITE_ITEM_KEY":            PropCompositeItemKey,
		"WY_PROP_A11Y_LABELLED_BY":              PropA11yLabelledBy,
		"WY_PROP_A11Y_DESCRIBED_BY":             PropA11yDescribedBy,
		"WY_PROP_A11Y_CONTROLS":                 PropA11yControls,
		"WY_PROP_A11Y_OWNS":                     PropA11yOwns,
		"WY_PROP_A11Y_ACTIVE_DESCENDANT":        PropA11yActiveDescendant,
		"WY_PROP_INVALID":                       PropInvalid,
		"WY_PROP_REQUIRED":                      PropRequired,
		"WY_PROP_PRESENCE_PHASE":                PropPresencePhase,
		"WY_PROP_PRESENCE_ENTER_MS":             PropPresenceEnterMS,
		"WY_PROP_PRESENCE_EXIT_MS":              PropPresenceExitMS,
		"WY_PROP_PRESENCE_HIDE_ON_EXIT":         PropPresenceHideOnExit,
	}
	for name, public := range publicProps {
		want, ok := headerProps[name]
		if !ok {
			t.Errorf("wenyi_components.h is missing %s", name)
			continue
		}
		if uint32(public) != want {
			t.Errorf("%s public Property = %#x, wenyi header = %#x", name, uint32(public), want)
		}
		key := normalizeABIName(strings.TrimPrefix(name, "WY_PROP_"))
		if got, ok := goProps[key]; !ok {
			t.Errorf("%s has no internal/cabi Prop mirror", name)
		} else if got != want {
			t.Errorf("%s internal/cabi mirror = %#x, wenyi header = %#x", name, got, want)
		}
	}
	for name, want := range headerProps {
		if want < 0x021B || want > 0x022A {
			continue
		}
		if _, ok := publicProps[name]; !ok {
			t.Errorf("header property %s (0x%04X) in synced range has no public Property mirror", name, want)
		}
	}

	// Focused checks for the text/IME query IDs mirrored by T2.1a. Do not
	// require every future header query to exist yet: these are additive
	// mirrors of the public header revision synced into this binding.
	queryChecks := map[string]uint32{
		"WY_QUERY_TEXT_CARET_AT":     QueryTextCaretAt,
		"WY_QUERY_TEXT_OFFSET_AT":    QueryTextOffsetAt,
		"WY_QUERY_CARET_RECT":        QueryCaretRect,
		"WY_QUERY_SELECTION_RECTS":   QuerySelectionRects,
		"WY_QUERY_LINE_COUNT":        QueryLineCount,
		"WY_QUERY_LINE_METRICS":      QueryLineMetrics,
		"WY_QUERY_TEXT_METRICS":      QueryTextMetrics,
		"WY_QUERY_OVERLAY_LAYER":     QueryOverlayLayer,
		"WY_QUERY_OVERLAY_PLACEMENT": QueryOverlayPlacement,
		"WY_QUERY_COMPOSITE_STATE":   QueryCompositeState,
		"WY_QUERY_COMPOSITE_ITEM":    QueryCompositeItem,
		"WY_QUERY_PRESENCE":          QueryPresence,
		"WY_QUERY_A11Y_RELATIONS":    QueryA11yRelations,
	}
	if uint32(QueryOverlayLayer) != cabi.QueryOverlayLayer ||
		uint32(QueryOverlayPlacement) != cabi.QueryOverlayPlacement ||
		uint32(QueryCompositeState) != cabi.QueryCompositeState ||
		uint32(QueryCompositeItem) != cabi.QueryCompositeItem ||
		uint32(QueryPresence) != cabi.QueryPresence ||
		uint32(QueryA11yRelations) != cabi.QueryA11yRelations {
		t.Fatal("new exported query IDs differ from internal/cabi mirrors")
	}
	for name, public := range queryChecks {
		expression, ok := cHeaderValue(components, name)
		if !ok {
			t.Errorf("%s not found in wenyi_components.h", name)
			continue
		}
		parsed, ok := parseCInteger(expression)
		if !ok {
			t.Errorf("cannot parse %s = %q", name, expression)
			continue
		}
		if uint32(parsed) != public {
			t.Errorf("%s = 0x%04X, internal/cabi mirror = 0x%04X", name, parsed, public)
		}
	}

	// State/focus bit macros and font metadata constants are parsed directly
	// from the public headers.
	bitChecks := []struct {
		header string
		value  uint32
	}{
		{"WY_COMPONENT_STATE_FOCUS_VISIBLE", ComponentStateFocusVisible},
		{"WY_COMPONENT_EVENT_FLAG_FOCUS_VISIBLE", EventFlagFocusVisible},
	}
	for _, check := range bitChecks {
		expression, ok := cHeaderValue(components, check.header)
		if !ok {
			t.Errorf("%s not found in wenyi_components.h", check.header)
			continue
		}
		parsed, ok := parseCInteger(expression)
		if !ok {
			t.Errorf("cannot parse %s = %q", check.header, expression)
			continue
		}
		if uint32(parsed) != check.value {
			t.Errorf("%s = %#x, public constant = %#x", check.header, parsed, check.value)
		}
	}
	fontMaxPattern := regexp.MustCompile(`(?m)^\s*#define\s+WY_FONT_FAMILY_MAX\s+(\d+)`)
	match := fontMaxPattern.FindStringSubmatch(core)
	if match == nil {
		t.Error("WY_FONT_FAMILY_MAX not found in wenyi.h")
	} else {
		value, err := strconv.ParseUint(match[1], 10, 32)
		if err != nil {
			t.Errorf("parse WY_FONT_FAMILY_MAX = %q: %v", match[1], err)
		} else if uint32(value) != FontFamilyMax {
			t.Errorf("WY_FONT_FAMILY_MAX = %d, public FontFamilyMax = %d", value, FontFamilyMax)
		} else if uint32(value) != cabi.FontFamilyMax {
			t.Errorf("WY_FONT_FAMILY_MAX = %d, cabi.FontFamilyMax = %d", value, cabi.FontFamilyMax)
		}
	}
	fontStyles := []struct {
		header string
		value  FontStyle
		cabi   int32
	}{
		{"WY_FONT_STYLE_NORMAL", FontStyleNormal, cabi.FontStyleNormal},
		{"WY_FONT_STYLE_ITALIC", FontStyleItalic, cabi.FontStyleItalic},
		{"WY_FONT_STYLE_OBLIQUE", FontStyleOblique, cabi.FontStyleOblique},
	}
	for _, fontStyle := range fontStyles {
		expression, ok := cHeaderValue(core, fontStyle.header)
		if !ok {
			t.Errorf("%s not found in wenyi.h", fontStyle.header)
			continue
		}
		parsed, ok := parseCInteger(expression)
		if !ok {
			t.Errorf("cannot parse %s = %q", fontStyle.header, expression)
			continue
		}
		if int32(parsed) != int32(fontStyle.value) || int32(parsed) != fontStyle.cabi {
			t.Errorf("%s = %d, public/cabi = %d/%d", fontStyle.header, parsed, fontStyle.value, fontStyle.cabi)
		}
	}

	// Style transition, window backdrop, platform capability, Popup type and
	// placement constants are compared header-by-header.
	enumChecks := []struct {
		header string
		text   string
		public uint32
		cabi   uint32
	}{
		{"WY_STYLE_TRANSITION_BACKGROUND", core, uint32(StyleTransitionBackground), cabi.StyleTransitionBackground},
		{"WY_STYLE_TRANSITION_BORDER", core, uint32(StyleTransitionBorder), cabi.StyleTransitionBorder},
		{"WY_STYLE_TRANSITION_OPACITY", core, uint32(StyleTransitionOpacity), cabi.StyleTransitionOpacity},
		{"WY_STYLE_TRANSITION_TRANSFORM", core, uint32(StyleTransitionTransform), cabi.StyleTransitionTransform},
		{"WY_STYLE_TRANSITION_GEOMETRY", core, uint32(StyleTransitionGeometry), cabi.StyleTransitionGeometry},
		{"WY_STYLE_TRANSITION_ALL", core, uint32(StyleTransitionAll), cabi.StyleTransitionAll},
		{"WY_STYLE_TRANSITION_FLAG_IGNORE_REDUCED_MOTION", core, StyleTransitionFlagIgnoreReducedMotion, cabi.StyleTransitionFlagIgnoreReducedMotion},
		{"WY_STYLE_FLAG_OPACITY_EXPLICIT", core, StyleFlagOpacityExplicit, cabi.StyleFlagOpacityExplicit},
		{"WY_WINDOW_BACKDROP_BLUR", core, WindowBackdropBlur, cabi.WindowBackdropBlur},
		{"WY_WINDOW_BACKDROP_TINT", core, WindowBackdropTint, cabi.WindowBackdropTint},
		{"WY_WINDOW_BACKDROP_NOISE", core, WindowBackdropNoise, cabi.WindowBackdropNoise},
		{"WY_WINDOW_BACKDROP_DESATURATE", core, WindowBackdropDesaturate, cabi.WindowBackdropDesaturate},
		{"WY_TYPE_POPUP", components, TypePopup, cabi.TypePopup},
		{"WY_POPUP_PLACEMENT_BOTTOM_START", components, uint32(PopupPlacementBottomStart), uint32(cabi.PopupPlacementBottomStart)},
		{"WY_POPUP_PLACEMENT_BOTTOM_END", components, uint32(PopupPlacementBottomEnd), uint32(cabi.PopupPlacementBottomEnd)},
		{"WY_POPUP_PLACEMENT_TOP_START", components, uint32(PopupPlacementTopStart), uint32(cabi.PopupPlacementTopStart)},
		{"WY_POPUP_PLACEMENT_TOP_END", components, uint32(PopupPlacementTopEnd), uint32(cabi.PopupPlacementTopEnd)},
		{"WY_POPUP_PLACEMENT_RIGHT_START", components, uint32(PopupPlacementRightStart), uint32(cabi.PopupPlacementRightStart)},
		{"WY_POPUP_PLACEMENT_RIGHT_END", components, uint32(PopupPlacementRightEnd), uint32(cabi.PopupPlacementRightEnd)},
		{"WY_POPUP_PLACEMENT_LEFT_START", components, uint32(PopupPlacementLeftStart), uint32(cabi.PopupPlacementLeftStart)},
		{"WY_POPUP_PLACEMENT_LEFT_END", components, uint32(PopupPlacementLeftEnd), uint32(cabi.PopupPlacementLeftEnd)},
		{"WY_POPUP_PLACEMENT_CENTER", components, uint32(PopupPlacementCenter), uint32(cabi.PopupPlacementCenter)},
		{"WY_PLATFORM_CAPABILITY_WINDOW_BACKDROP", platform, PlatformCapabilityWindowBackdrop, cabi.PlatformCapabilityWindowBackdrop},
	}
	for _, check := range enumChecks {
		expression, ok := cHeaderValue(check.text, check.header)
		if !ok {
			t.Errorf("%s not found in public wenyi headers", check.header)
			continue
		}
		parsed, ok := parseCInteger(expression)
		if !ok {
			t.Errorf("cannot parse %s = %q", check.header, expression)
			continue
		}
		if uint32(parsed) != check.public {
			t.Errorf("%s = %d, public constant = %d", check.header, parsed, check.public)
		}
		if uint32(parsed) != check.cabi {
			t.Errorf("%s = %d, cabi constant = %d", check.header, parsed, check.cabi)
		}
	}
}

func TestScrollbarPropertyReset(t *testing.T) {
	app := newHeadlessTestApp(t)
	window := newHeadlessTestWindow(t, app)
	root := window.Root()
	area := NewScrollArea(root, 120, true, NewStyle().Width(180))
	bar := NewScrollBar(root, true, 0.25, 0, 1, 12, NewStyle().Width(12).Height(120))
	if area.Err() != nil || bar.Err() != nil {
		t.Fatalf("scroll constructors: area=%v bar=%v", area.Err(), bar.Err())
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	defaultThumb := RGB(0x9E, 0x9E, 0x9E)
	for _, element := range []*Element{area, bar} {
		if err := element.SetScrollbarTrackColor(RGBA(10, 20, 30, 40)); err != nil {
			t.Fatalf("SetScrollbarTrackColor: %v", err)
		}
		if err := element.SetScrollbarThumbColor(RGB(1, 2, 3)); err != nil {
			t.Fatalf("SetScrollbarThumbColor: %v", err)
		}
		if err := element.SetScrollbarThumbHoverColor(RGB(4, 5, 6)); err != nil {
			t.Fatalf("SetScrollbarThumbHoverColor: %v", err)
		}
		if err := element.SetScrollbarThumbPressedColor(RGB(7, 8, 9)); err != nil {
			t.Fatalf("SetScrollbarThumbPressedColor: %v", err)
		}
		if err := element.SetScrollbarRadius(4); err != nil {
			t.Fatalf("SetScrollbarRadius: %v", err)
		}
		if err := element.ResetProperty(PropScrollbarTrackColor); err != nil {
			t.Fatalf("ResetProperty(PropScrollbarTrackColor): %v", err)
		}
		if got := element.ScrollbarTrackColor(); got != (Color{}) {
			t.Fatalf("track color after reset = %v, want transparent", got)
		}
		for _, prop := range []Property{
			PropScrollbarThumbColor,
			PropScrollbarThumbHoverColor,
			PropScrollbarThumbPressedColor,
		} {
			if err := element.ResetProperty(prop); err != nil {
				t.Fatalf("ResetProperty(%#x): %v", uint32(prop), err)
			}
		}
		if element.ScrollbarThumbColor() != defaultThumb ||
			element.ScrollbarThumbHoverColor() != defaultThumb ||
			element.ScrollbarThumbPressedColor() != defaultThumb {
			t.Fatalf("thumb colors after reset = %v/%v/%v, want %v",
				element.ScrollbarThumbColor(), element.ScrollbarThumbHoverColor(),
				element.ScrollbarThumbPressedColor(), defaultThumb)
		}
		if err := element.ResetProperty(PropScrollbarRadius); err != nil {
			t.Fatalf("ResetProperty(PropScrollbarRadius): %v", err)
		}
		if got := element.ScrollbarRadius(); got != -1 {
			t.Fatalf("scrollbar radius after reset = %v, want -1", got)
		}
	}
	if err := window.Commit(true); err != nil {
		t.Fatalf("Commit after resets: %v", err)
	}
}
