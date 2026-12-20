// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestPublicStructSizes(t *testing.T) {
	// Expected sizes measured from the public C headers with the MSYS2 UCRT64
	// C++ compiler (see README, ABI layout section).
	cases := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"wy_color", unsafe.Sizeof(cabi.Color{}), 4},
		{"wy_point", unsafe.Sizeof(cabi.Point{}), 8},
		{"wy_rect", unsafe.Sizeof(cabi.Rect{}), 16},
		{"wy_insets", unsafe.Sizeof(cabi.Insets{}), 16},
		{"wy_length", unsafe.Sizeof(cabi.Length{}), 8},
		{"wy_style", unsafe.Sizeof(cabi.Style{}), 268},
		{"wy_text_style", unsafe.Sizeof(cabi.TextStyle{}), 40},
		{"wy_config", unsafe.Sizeof(cabi.Config{}), 80},
		{"wy_window_desc", unsafe.Sizeof(cabi.WindowDesc{}), 72},
		{"wy_window_event", unsafe.Sizeof(cabi.WindowEvent{}), 32},
		{"wy_dialog_filter", unsafe.Sizeof(cabi.DialogFilter{}), 24},
		{"wy_file_dialog_desc", unsafe.Sizeof(cabi.FileDialogDesc{}), 40},
		{"wy_message_dialog_desc", unsafe.Sizeof(cabi.MessageDialogDesc{}), 48},
		{"wy_system_theme", unsafe.Sizeof(cabi.SystemTheme{}), 28},
		{"wy_info", unsafe.Sizeof(cabi.Info{}), 104},
		{"wy_window_metrics", unsafe.Sizeof(cabi.WindowMetrics{}), 36},
		{"wy_window_chrome_metrics", unsafe.Sizeof(cabi.WindowChromeMetrics{}), 20},
		{"wy_display_info", unsafe.Sizeof(cabi.DisplayInfo{}), 48},
		{"wy_canvas_desc", unsafe.Sizeof(cabi.CanvasDesc{}), 276},
		{"wy_texture_desc", unsafe.Sizeof(cabi.TextureDesc{}), 32},
		{"wy_stroke", unsafe.Sizeof(cabi.Stroke{}), 40},
		{"wy_str", unsafe.Sizeof(cabi.Str{}), 16},
		{"wy_value", unsafe.Sizeof(cabi.Value{}), 128},
		{"wy_prop", unsafe.Sizeof(cabi.Prop{}), 136},
		{"wy_slot", unsafe.Sizeof(cabi.Slot{}), 56},
		{"wy_component_desc", unsafe.Sizeof(cabi.ComponentDesc{}), 144},
		{"wy_component_info", unsafe.Sizeof(cabi.ComponentInfo{}), 72},
		{"wy_component_event", unsafe.Sizeof(cabi.ComponentEvent{}), 304},
		{"wy_query_item", unsafe.Sizeof(cabi.QueryItem{}), 216},
		{"wy_error", unsafe.Sizeof(cabi.Error{}), 80},
		{"wy_a11y_info", unsafe.Sizeof(cabi.A11yInfo{}), 48},
		{"wy_abi_identity", unsafe.Sizeof(cabi.ABIIdentity{}), 120},
		{"wy_app_config", unsafe.Sizeof(cabi.AppConfig{}), 32},
		{"wy_scale_info", unsafe.Sizeof(cabi.ScaleInfo{}), 80},
		{"wy_automation_query_desc", unsafe.Sizeof(cabi.AutomationQueryDesc{}), 40},
		{"wy_diff_desc", unsafe.Sizeof(cabi.DiffDesc{}), 56},
		{"wy_diag_crash_info", unsafe.Sizeof(cabi.CrashInfo{}), 32},
		{"wy_component_term_cell", unsafe.Sizeof(cabi.ComponentTermCell{}), 80},
		{"wy_component_term_row", unsafe.Sizeof(cabi.ComponentTermRow{}), 40},
		{"wy_component_term_metrics", unsafe.Sizeof(cabi.ComponentTermMetrics{}), 128},
		{"wy_component_term_selection", unsafe.Sizeof(cabi.ComponentTermSelection{}), 48},
		{"wy_component_term_search_match", unsafe.Sizeof(cabi.ComponentTermSearchMatch{}), 48},
		{"wy_component_term_link", unsafe.Sizeof(cabi.ComponentTermLink{}), 48},
		{"wy_data_item", unsafe.Sizeof(cabi.DataItem{}), 72},
		{"wy_data_provider", unsafe.Sizeof(cabi.DataProvider{}), 56},
	}
	for _, tc := range cases {
		if tc.got != tc.want {
			t.Errorf("%s size = %d, want %d", tc.name, tc.got, tc.want)
		}
	}
}

func TestPublicStructOffsets(t *testing.T) {
	// Key offsets checked against the C headers.
	checks := []struct {
		name string
		got  uintptr
		want uintptr
	}{
		{"Style.Display", unsafe.Offsetof(cabi.Style{}.Display), 4},
		{"Style.Width", unsafe.Offsetof(cabi.Style{}.Width), 16},
		{"Style.Margin", unsafe.Offsetof(cabi.Style{}.Margin), 96},
		{"Style.Padding", unsafe.Offsetof(cabi.Style{}.Padding), 112},
		{"Style.BorderWidth", unsafe.Offsetof(cabi.Style{}.BorderWidth), 128},
		{"Style.Background", unsafe.Offsetof(cabi.Style{}.Background), 144},
		{"Style.BorderRadius", unsafe.Offsetof(cabi.Style{}.BorderRadius), 152},
		{"Style.FlexBasis", unsafe.Offsetof(cabi.Style{}.FlexBasis), 180},
		{"Style.Opacity", unsafe.Offsetof(cabi.Style{}.Opacity), 208},
		{"Style.Transform", unsafe.Offsetof(cabi.Style{}.Transform), 216},
		{"Style.ShadowColor", unsafe.Offsetof(cabi.Style{}.ShadowColor), 252},
		{"Style.ShadowBlur", unsafe.Offsetof(cabi.Style{}.ShadowBlur), 264},
		{"TextStyle.Font", unsafe.Offsetof(cabi.TextStyle{}.Font), 8},
		{"TextStyle.Size", unsafe.Offsetof(cabi.TextStyle{}.Size), 16},
		{"TextStyle.Color", unsafe.Offsetof(cabi.TextStyle{}.Color), 24},
		{"TextStyle.LetterSpacing", unsafe.Offsetof(cabi.TextStyle{}.LetterSpacing), 36},
		{"Config.Headless", unsafe.Offsetof(cabi.Config{}.Headless), 21},
		{"Config.GPUDriver", unsafe.Offsetof(cabi.Config{}.GPUDriver), 24},
		{"Config.ContentScale", unsafe.Offsetof(cabi.Config{}.ContentScale), 32},
		{"Config.FontDir", unsafe.Offsetof(cabi.Config{}.FontDir), 48},
		{"Config.OutputColorSpace", unsafe.Offsetof(cabi.Config{}.OutputColorSpace), 72},
		{"WindowDesc.Title", unsafe.Offsetof(cabi.WindowDesc{}.Title), 8},
		{"WindowDesc.Width", unsafe.Offsetof(cabi.WindowDesc{}.Width), 16},
		{"WindowDesc.Resizable", unsafe.Offsetof(cabi.WindowDesc{}.Resizable), 24},
		{"WindowDesc.PresentMode", unsafe.Offsetof(cabi.WindowDesc{}.PresentMode), 28},
		{"WindowDesc.CustomChrome", unsafe.Offsetof(cabi.WindowDesc{}.CustomChrome), 48},
		{"WindowDesc.Parent", unsafe.Offsetof(cabi.WindowDesc{}.Parent), 56},
		{"WindowDesc.Modal", unsafe.Offsetof(cabi.WindowDesc{}.Modal), 64},
		{"WindowEvent.Timestamp", unsafe.Offsetof(cabi.WindowEvent{}.Timestamp), 24},
		{"DialogFilter.Name", unsafe.Offsetof(cabi.DialogFilter{}.Name), 8},
		{"DialogFilter.Pattern", unsafe.Offsetof(cabi.DialogFilter{}.Pattern), 16},
		{"FileDialogDesc.Title", unsafe.Offsetof(cabi.FileDialogDesc{}.Title), 8},
		{"FileDialogDesc.DefaultLocation", unsafe.Offsetof(cabi.FileDialogDesc{}.DefaultLocation), 16},
		{"FileDialogDesc.Filters", unsafe.Offsetof(cabi.FileDialogDesc{}.Filters), 24},
		{"TextureDesc.StructSize", unsafe.Offsetof(cabi.TextureDesc{}.StructSize), 0},
		{"TextureDesc.Pixels", unsafe.Offsetof(cabi.TextureDesc{}.Pixels), 8},
		{"TextureDesc.Width", unsafe.Offsetof(cabi.TextureDesc{}.Width), 16},
		{"TextureDesc.Height", unsafe.Offsetof(cabi.TextureDesc{}.Height), 20},
		{"TextureDesc.Stride", unsafe.Offsetof(cabi.TextureDesc{}.Stride), 24},
		{"TextureDesc.Format", unsafe.Offsetof(cabi.TextureDesc{}.Format), 28},
		{"FileDialogDesc.FilterCount", unsafe.Offsetof(cabi.FileDialogDesc{}.FilterCount), 32},
		{"FileDialogDesc.AllowMultiple", unsafe.Offsetof(cabi.FileDialogDesc{}.AllowMultiple), 36},
		{"MessageDialogDesc.Title", unsafe.Offsetof(cabi.MessageDialogDesc{}.Title), 8},
		{"MessageDialogDesc.Message", unsafe.Offsetof(cabi.MessageDialogDesc{}.Message), 16},
		{"MessageDialogDesc.Buttons", unsafe.Offsetof(cabi.MessageDialogDesc{}.Buttons), 24},
		{"MessageDialogDesc.ButtonCount", unsafe.Offsetof(cabi.MessageDialogDesc{}.ButtonCount), 32},
		{"MessageDialogDesc.DefaultButton", unsafe.Offsetof(cabi.MessageDialogDesc{}.DefaultButton), 36},
		{"MessageDialogDesc.CancelButton", unsafe.Offsetof(cabi.MessageDialogDesc{}.CancelButton), 40},
		{"MessageDialogDesc.Flags", unsafe.Offsetof(cabi.MessageDialogDesc{}.Flags), 44},
		{"Info.Renderer", unsafe.Offsetof(cabi.Info{}.Renderer), 4},
		{"Info.Driver", unsafe.Offsetof(cabi.Info{}.Driver), 8},
		{"Info.Adapter", unsafe.Offsetof(cabi.Info{}.Adapter), 16},
		{"Info.PixelWidth", unsafe.Offsetof(cabi.Info{}.PixelWidth), 24},
		{"Info.DisplayScale", unsafe.Offsetof(cabi.Info{}.DisplayScale), 32},
		{"Info.SoftwareFallback", unsafe.Offsetof(cabi.Info{}.SoftwareFallback), 37},
		{"Info.PlatformID", unsafe.Offsetof(cabi.Info{}.PlatformID), 40},
		{"Info.BackendID", unsafe.Offsetof(cabi.Info{}.BackendID), 48},
		{"Info.Capabilities", unsafe.Offsetof(cabi.Info{}.Capabilities), 56},
		{"Info.InputCapabilities", unsafe.Offsetof(cabi.Info{}.InputCapabilities), 64},
		{"Info.ServiceCapabilities", unsafe.Offsetof(cabi.Info{}.ServiceCapabilities), 68},
		{"Info.SystemTheme", unsafe.Offsetof(cabi.Info{}.SystemTheme), 72},
		{"Info.FontCapabilities", unsafe.Offsetof(cabi.Info{}.FontCapabilities), 100},
		{"SystemTheme.ColorScheme", unsafe.Offsetof(cabi.SystemTheme{}.ColorScheme), 4},
		{"SystemTheme.Flags", unsafe.Offsetof(cabi.SystemTheme{}.Flags), 8},
		{"SystemTheme.Text", unsafe.Offsetof(cabi.SystemTheme{}.Text), 24},
		{"WindowMetrics.LogicalWidth", unsafe.Offsetof(cabi.WindowMetrics{}.LogicalWidth), 4},
		{"WindowMetrics.PixelHeight", unsafe.Offsetof(cabi.WindowMetrics{}.PixelHeight), 16},
		{"WindowMetrics.Scale", unsafe.Offsetof(cabi.WindowMetrics{}.Scale), 20},
		{"WindowMetrics.DisplayScale", unsafe.Offsetof(cabi.WindowMetrics{}.DisplayScale), 24},
		{"WindowMetrics.Minimized", unsafe.Offsetof(cabi.WindowMetrics{}.Minimized), 28},
		{"WindowMetrics.Maximized", unsafe.Offsetof(cabi.WindowMetrics{}.Maximized), 32},
		{"WindowChromeMetrics.StructSize", unsafe.Offsetof(cabi.WindowChromeMetrics{}.StructSize), 0},
		{"WindowChromeMetrics.TitlebarHeight", unsafe.Offsetof(cabi.WindowChromeMetrics{}.TitlebarHeight), 4},
		{"WindowChromeMetrics.CaptionButtonWidth", unsafe.Offsetof(cabi.WindowChromeMetrics{}.CaptionButtonWidth), 8},
		{"WindowChromeMetrics.CaptionButtons", unsafe.Offsetof(cabi.WindowChromeMetrics{}.CaptionButtons), 12},
		{"WindowChromeMetrics.ResizeBorder", unsafe.Offsetof(cabi.WindowChromeMetrics{}.ResizeBorder), 16},
		{"DisplayInfo.StructSize", unsafe.Offsetof(cabi.DisplayInfo{}.StructSize), 0},
		{"DisplayInfo.Index", unsafe.Offsetof(cabi.DisplayInfo{}.Index), 4},
		{"DisplayInfo.Primary", unsafe.Offsetof(cabi.DisplayInfo{}.Primary), 8},
		{"DisplayInfo.Bounds", unsafe.Offsetof(cabi.DisplayInfo{}.Bounds), 12},
		{"DisplayInfo.WorkArea", unsafe.Offsetof(cabi.DisplayInfo{}.WorkArea), 28},
		{"DisplayInfo.Scale", unsafe.Offsetof(cabi.DisplayInfo{}.Scale), 44},
		{"CanvasDesc.Style", unsafe.Offsetof(cabi.CanvasDesc{}.Style), 4},
		{"CanvasDesc.Antialias", unsafe.Offsetof(cabi.CanvasDesc{}.Antialias), 272},
		{"Stroke.Dash", unsafe.Offsetof(cabi.Stroke{}.Dash), 24},
		{"Stroke.DashCount", unsafe.Offsetof(cabi.Stroke{}.DashCount), 32},
		{"Value.Kind", unsafe.Offsetof(cabi.Value{}.Kind), 4},
		{"Value.I64", unsafe.Offsetof(cabi.Value{}.I64), 16},
		{"Value.F64", unsafe.Offsetof(cabi.Value{}.F64), 32},
		{"Value.Str", unsafe.Offsetof(cabi.Value{}.Str), 40},
		{"Value.Color", unsafe.Offsetof(cabi.Value{}.Color), 56},
		{"Value.Rect", unsafe.Offsetof(cabi.Value{}.Rect), 60},
		{"Value.Insets", unsafe.Offsetof(cabi.Value{}.Insets), 76},
		{"Value.Ptr", unsafe.Offsetof(cabi.Value{}.Ptr), 96},
		{"Value.Handle", unsafe.Offsetof(cabi.Value{}.Handle), 104},
		{"Value.Reserved", unsafe.Offsetof(cabi.Value{}.Reserved), 112},
		{"Prop.Value", unsafe.Offsetof(cabi.Prop{}.Value), 8},
		{"ComponentDesc.Parent", unsafe.Offsetof(cabi.ComponentDesc{}.Parent), 16},
		{"ComponentDesc.DebugName", unsafe.Offsetof(cabi.ComponentDesc{}.DebugName), 24},
		{"ComponentDesc.Props", unsafe.Offsetof(cabi.ComponentDesc{}.Props), 64},
		{"ComponentDesc.Slots", unsafe.Offsetof(cabi.ComponentDesc{}.Slots), 80},
		{"ComponentDesc.Style", unsafe.Offsetof(cabi.ComponentDesc{}.Style), 96},
		{"ComponentDesc.TextStyle", unsafe.Offsetof(cabi.ComponentDesc{}.TextStyle), 104},
		{"ComponentDesc.Reserved", unsafe.Offsetof(cabi.ComponentDesc{}.Reserved), 112},
		{"ComponentInfo.Parent", unsafe.Offsetof(cabi.ComponentInfo{}.Parent), 24},
		{"ComponentInfo.Window", unsafe.Offsetof(cabi.ComponentInfo{}.Window), 32},
		{"ComponentInfo.StableID", unsafe.Offsetof(cabi.ComponentInfo{}.StableID), 40},
		{"ComponentEvent.Target", unsafe.Offsetof(cabi.ComponentEvent{}.Target), 24},
		{"ComponentEvent.Payload", unsafe.Offsetof(cabi.ComponentEvent{}.Payload), 56},
		{"ComponentEvent.Text", unsafe.Offsetof(cabi.ComponentEvent{}.Text), 184},
		{"ComponentEvent.Strings", unsafe.Offsetof(cabi.ComponentEvent{}.Strings), 200},
		{"ComponentEvent.PointerX", unsafe.Offsetof(cabi.ComponentEvent{}.PointerX), 216},
		{"ComponentEvent.SelectedCandidate", unsafe.Offsetof(cabi.ComponentEvent{}.SelectedCandidate), 284},
		{"ComponentEvent.Reserved", unsafe.Offsetof(cabi.ComponentEvent{}.Reserved), 288},
		{"QueryItem.Key", unsafe.Offsetof(cabi.QueryItem{}.Key), 24},
		{"QueryItem.Value", unsafe.Offsetof(cabi.QueryItem{}.Value), 40},
		{"QueryItem.Data", unsafe.Offsetof(cabi.QueryItem{}.Data), 184},
		{"Error.Message", unsafe.Offsetof(cabi.Error{}.Message), 24},
		{"Error.Detail", unsafe.Offsetof(cabi.Error{}.Detail), 56},
		{"ABIIdentity.BuildID", unsafe.Offsetof(cabi.ABIIdentity{}.BuildID), 24},
		{"ABIIdentity.Capabilities", unsafe.Offsetof(cabi.ABIIdentity{}.Capabilities), 56},
		{"ABIIdentity.Reserved", unsafe.Offsetof(cabi.ABIIdentity{}.Reserved), 88},
		{"ScaleInfo.LayoutWidth", unsafe.Offsetof(cabi.ScaleInfo{}.LayoutWidth), 4},
		{"ScaleInfo.PhysicalWidth", unsafe.Offsetof(cabi.ScaleInfo{}.PhysicalWidth), 12},
		{"ScaleInfo.DeviceScale", unsafe.Offsetof(cabi.ScaleInfo{}.DeviceScale), 20},
		{"ScaleInfo.PageZoom", unsafe.Offsetof(cabi.ScaleInfo{}.PageZoom), 24},
		{"ScaleInfo.PinchZoom", unsafe.Offsetof(cabi.ScaleInfo{}.PinchZoom), 28},
		{"ScaleInfo.RenderScale", unsafe.Offsetof(cabi.ScaleInfo{}.RenderScale), 32},
		{"ScaleInfo.ContentOffsetX", unsafe.Offsetof(cabi.ScaleInfo{}.ContentOffsetX), 36},
		{"ScaleInfo.ContentOffsetY", unsafe.Offsetof(cabi.ScaleInfo{}.ContentOffsetY), 40},
		{"ScaleInfo.LayoutPasses", unsafe.Offsetof(cabi.ScaleInfo{}.LayoutPasses), 48},
		{"ScaleInfo.LayoutSkips", unsafe.Offsetof(cabi.ScaleInfo{}.LayoutSkips), 56},
		{"ScaleInfo.ScaleEpoch", unsafe.Offsetof(cabi.ScaleInfo{}.ScaleEpoch), 64},
		{"ScaleInfo.TileCacheResets", unsafe.Offsetof(cabi.ScaleInfo{}.TileCacheResets), 72},
		{"AutomationQueryDesc.AutomationID", unsafe.Offsetof(cabi.AutomationQueryDesc{}.AutomationID), 8},
		{"AutomationQueryDesc.Role", unsafe.Offsetof(cabi.AutomationQueryDesc{}.Role), 16},
		{"AutomationQueryDesc.Name", unsafe.Offsetof(cabi.AutomationQueryDesc{}.Name), 24},
		{"AutomationQueryDesc.Limit", unsafe.Offsetof(cabi.AutomationQueryDesc{}.Limit), 32},
		{"DiffDesc.BeforeJSON", unsafe.Offsetof(cabi.DiffDesc{}.BeforeJSON), 8},
		{"DiffDesc.BeforeSize", unsafe.Offsetof(cabi.DiffDesc{}.BeforeSize), 16},
		{"DiffDesc.AfterJSON", unsafe.Offsetof(cabi.DiffDesc{}.AfterJSON), 24},
		{"DiffDesc.AfterSize", unsafe.Offsetof(cabi.DiffDesc{}.AfterSize), 32},
		{"DiffDesc.IgnorePaths", unsafe.Offsetof(cabi.DiffDesc{}.IgnorePaths), 40},
		{"DiffDesc.IgnoreCount", unsafe.Offsetof(cabi.DiffDesc{}.IgnoreCount), 48},
		{"DiffDesc.Reserved", unsafe.Offsetof(cabi.DiffDesc{}.Reserved), 52},
		{"CrashInfo.Code", unsafe.Offsetof(cabi.CrashInfo{}.Code), 8},
		{"CrashInfo.ThreadID", unsafe.Offsetof(cabi.CrashInfo{}.ThreadID), 12},
		{"CrashInfo.Address", unsafe.Offsetof(cabi.CrashInfo{}.Address), 16},
		{"CrashInfo.MaxFrames", unsafe.Offsetof(cabi.CrashInfo{}.MaxFrames), 24},
		{"CrashInfo.Reserved", unsafe.Offsetof(cabi.CrashInfo{}.Reserved), 28},
		{"TermCell.Flags", unsafe.Offsetof(cabi.ComponentTermCell{}.Flags), 4},
		{"TermCell.BufferRow", unsafe.Offsetof(cabi.ComponentTermCell{}.BufferRow), 8},
		{"TermCell.Width", unsafe.Offsetof(cabi.ComponentTermCell{}.Width), 16},
		{"TermCell.Baseline", unsafe.Offsetof(cabi.ComponentTermCell{}.Baseline), 28},
		{"TermCell.DoubleHeight", unsafe.Offsetof(cabi.ComponentTermCell{}.DoubleHeight), 32},
		{"TermCell.Reserved0", unsafe.Offsetof(cabi.ComponentTermCell{}.Reserved0), 40},
		{"TermCell.FG", unsafe.Offsetof(cabi.ComponentTermCell{}.FG), 44},
		{"TermCell.BG", unsafe.Offsetof(cabi.ComponentTermCell{}.BG), 48},
		{"TermCell.ResolvedFG", unsafe.Offsetof(cabi.ComponentTermCell{}.ResolvedFG), 52},
		{"TermCell.ResolvedBG", unsafe.Offsetof(cabi.ComponentTermCell{}.ResolvedBG), 56},
		{"TermCell.Reserved", unsafe.Offsetof(cabi.ComponentTermCell{}.Reserved), 64},
		{"TermRow.Flags", unsafe.Offsetof(cabi.ComponentTermRow{}.Flags), 4},
		{"TermRow.BufferRow", unsafe.Offsetof(cabi.ComponentTermRow{}.BufferRow), 8},
		{"TermRow.Cols", unsafe.Offsetof(cabi.ComponentTermRow{}.Cols), 12},
		{"TermRow.CursorCol", unsafe.Offsetof(cabi.ComponentTermRow{}.CursorCol), 16},
		{"TermRow.Reserved", unsafe.Offsetof(cabi.ComponentTermRow{}.Reserved), 24},
		{"TermMetrics.Cols", unsafe.Offsetof(cabi.ComponentTermMetrics{}.Cols), 8},
		{"TermMetrics.ScrollbackRows", unsafe.Offsetof(cabi.ComponentTermMetrics{}.ScrollbackRows), 16},
		{"TermMetrics.BufferRows", unsafe.Offsetof(cabi.ComponentTermMetrics{}.BufferRows), 24},
		{"TermMetrics.CursorRow", unsafe.Offsetof(cabi.ComponentTermMetrics{}.CursorRow), 32},
		{"TermMetrics.CursorStyle", unsafe.Offsetof(cabi.ComponentTermMetrics{}.CursorStyle), 40},
		{"TermMetrics.SelectionMode", unsafe.Offsetof(cabi.ComponentTermMetrics{}.SelectionMode), 48},
		{"TermMetrics.ActiveSearchMatch", unsafe.Offsetof(cabi.ComponentTermMetrics{}.ActiveSearchMatch), 56},
		{"TermMetrics.CellWidth", unsafe.Offsetof(cabi.ComponentTermMetrics{}.CellWidth), 60},
		{"TermMetrics.FontSize", unsafe.Offsetof(cabi.ComponentTermMetrics{}.FontSize), 68},
		{"TermMetrics.ScrollbarThumbTop", unsafe.Offsetof(cabi.ComponentTermMetrics{}.ScrollbarThumbTop), 76},
		{"TermMetrics.ScrollbarWidth", unsafe.Offsetof(cabi.ComponentTermMetrics{}.ScrollbarWidth), 84},
		{"TermMetrics.Reserved0", unsafe.Offsetof(cabi.ComponentTermMetrics{}.Reserved0), 88},
		{"TermMetrics.Reserved", unsafe.Offsetof(cabi.ComponentTermMetrics{}.Reserved), 96},
		{"TermSelection.Flags", unsafe.Offsetof(cabi.ComponentTermSelection{}.Flags), 4},
		{"TermSelection.StartRow", unsafe.Offsetof(cabi.ComponentTermSelection{}.StartRow), 8},
		{"TermSelection.EndCol", unsafe.Offsetof(cabi.ComponentTermSelection{}.EndCol), 20},
		{"TermSelection.Reserved", unsafe.Offsetof(cabi.ComponentTermSelection{}.Reserved), 32},
		{"TermSearchMatch.Row", unsafe.Offsetof(cabi.ComponentTermSearchMatch{}.Row), 8},
		{"TermSearchMatch.EndCol", unsafe.Offsetof(cabi.ComponentTermSearchMatch{}.EndCol), 20},
		{"TermSearchMatch.Length", unsafe.Offsetof(cabi.ComponentTermSearchMatch{}.Length), 24},
		{"TermSearchMatch.Reserved", unsafe.Offsetof(cabi.ComponentTermSearchMatch{}.Reserved), 32},
		{"TermLink.StartRow", unsafe.Offsetof(cabi.ComponentTermLink{}.StartRow), 8},
		{"TermLink.EndCol", unsafe.Offsetof(cabi.ComponentTermLink{}.EndCol), 20},
		{"TermLink.Reserved", unsafe.Offsetof(cabi.ComponentTermLink{}.Reserved), 32},
		{"DataItem.Flags", unsafe.Offsetof(cabi.DataItem{}.Flags), 4},
		{"DataItem.Height", unsafe.Offsetof(cabi.DataItem{}.Height), 8},
		{"DataItem.A11yRole", unsafe.Offsetof(cabi.DataItem{}.A11yRole), 12},
		{"DataItem.Text", unsafe.Offsetof(cabi.DataItem{}.Text), 24},
		{"DataItem.A11yName", unsafe.Offsetof(cabi.DataItem{}.A11yName), 40},
		{"DataItem.Reserved", unsafe.Offsetof(cabi.DataItem{}.Reserved), 56},
		{"DataProvider.User", unsafe.Offsetof(cabi.DataProvider{}.User), 8},
		{"DataProvider.Count", unsafe.Offsetof(cabi.DataProvider{}.Count), 16},
		{"DataProvider.Item", unsafe.Offsetof(cabi.DataProvider{}.Item), 24},
		{"DataProvider.Text", unsafe.Offsetof(cabi.DataProvider{}.Text), 32},
		{"DataProvider.Reserved", unsafe.Offsetof(cabi.DataProvider{}.Reserved), 40},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s offset = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestDefaultStructSizesPopulated(t *testing.T) {
	s := NewStyle().toC()
	if s.StructSize != cabi.SizeofStyle || s.StructSize != 268 {
		t.Fatalf("style struct_size = %d", s.StructSize)
	}
	if s.Opacity != 1 || s.FlexShrink != 1 || s.Transform[0] != 1 || s.Transform[3] != 1 {
		t.Fatalf("unexpected style defaults: %+v", s)
	}
	ts := NewTextStyle().toC()
	if ts.StructSize != cabi.SizeofTextStyle || ts.Size != 16 || ts.Color.A != 255 || ts.Wrap != 1 {
		t.Fatalf("unexpected text style defaults: %+v", ts)
	}
	// Zero style and text style normalize to the native defaults.
	if got := (Style{}).toC(); got.Display != 0 || got.Opacity != 1 || got.FlexShrink != 1 || got.StructSize != 268 {
		t.Fatalf("zero style did not normalize: %+v", got)
	}
	if got := (TextStyle{}).toC(); got.Size != 16 || got.Wrap != 1 || got.Color.A != 255 {
		t.Fatalf("zero text style did not normalize: %+v", got)
	}
	if fd := cabi.DefaultFileDialogDesc(); fd.StructSize != cabi.SizeofFileDialogDesc || fd.StructSize != 40 {
		t.Fatalf("file dialog desc struct_size = %d", fd.StructSize)
	}
	if md := cabi.DefaultMessageDialogDesc(); md.StructSize != cabi.SizeofMessageDialogDesc || md.StructSize != 48 {
		t.Fatalf("message dialog desc struct_size = %d", md.StructSize)
	}
	if cm := cabi.DefaultWindowChromeMetrics(); cm.StructSize != cabi.SizeofWindowChromeMetrics || cm.StructSize != 20 {
		t.Fatalf("window chrome metrics struct_size = %d", cm.StructSize)
	}
	if di := (cabi.DisplayInfo{StructSize: cabi.SizeofDisplayInfo}); di.StructSize != 48 {
		t.Fatalf("display info struct_size = %d", di.StructSize)
	}
}
