// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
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
		{"wy_style", unsafe.Sizeof(cabi.Style{}), 320},
		{"wy_text_style", unsafe.Sizeof(cabi.TextStyle{}), 112},
		{"wy_text_caret", unsafe.Sizeof(cabi.TextCaret{}), 24},
		{"wy_text_metrics", unsafe.Sizeof(cabi.TextMetrics{}), 36},
		{"wy_config", unsafe.Sizeof(cabi.Config{}), 80},
		{"wy_window_desc", unsafe.Sizeof(cabi.WindowDesc{}), 96},
		{"wy_window_backdrop_desc", unsafe.Sizeof(cabi.WindowBackdropDesc{}), 28},
		{"wy_window_backdrop_state", unsafe.Sizeof(cabi.WindowBackdropState{}), 28},
		{"wy_surface_desc", unsafe.Sizeof(cabi.SurfaceDesc{}), 40},
		{"wy_window_event", unsafe.Sizeof(cabi.WindowEvent{}), 32},
		{"wy_dialog_filter", unsafe.Sizeof(cabi.DialogFilter{}), 24},
		{"wy_file_dialog_desc", unsafe.Sizeof(cabi.FileDialogDesc{}), 40},
		{"wy_message_dialog_desc", unsafe.Sizeof(cabi.MessageDialogDesc{}), 48},
		{"wy_system_theme", unsafe.Sizeof(cabi.SystemTheme{}), 28},
		{"wy_info", unsafe.Sizeof(cabi.Info{}), 112},
		{"wy_window_metrics", unsafe.Sizeof(cabi.WindowMetrics{}), 64},
		{"wy_window_chrome_metrics", unsafe.Sizeof(cabi.WindowChromeMetrics{}), 20},
		{"wy_display_info", unsafe.Sizeof(cabi.DisplayInfo{}), 48},
		{"wy_frame_stats", unsafe.Sizeof(cabi.FrameStats{}), 152},
		{"wy_present_stats", unsafe.Sizeof(cabi.PresentStats{}), 336},
		{"wy_canvas_desc", unsafe.Sizeof(cabi.CanvasDesc{}), 328},
		{"wy_texture_desc", unsafe.Sizeof(cabi.TextureDesc{}), 32},
		{"wy_gradient_stop", unsafe.Sizeof(cabi.GradientStop{}), 8},
		{"wy_gradient", unsafe.Sizeof(cabi.Gradient{}), 56},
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
		{"wy_abi_request", unsafe.Sizeof(cabi.ABIRequest{}), 64},
		{"wy_abi_report", unsafe.Sizeof(cabi.ABIReport{}), 72},
		{"wy_metadata", unsafe.Sizeof(cabi.Metadata{}), 112},
		{"wy_app_config", unsafe.Sizeof(cabi.AppConfig{}), 32},
		{"wy_scale_info", unsafe.Sizeof(cabi.ScaleInfo{}), 80},
		{"wy_automation_query_desc", unsafe.Sizeof(cabi.AutomationQueryDesc{}), 40},
		{"wy_diff_desc", unsafe.Sizeof(cabi.DiffDesc{}), 56},
		{"wy_diag_crash_info", unsafe.Sizeof(cabi.CrashInfo{}), 32},
		{"wy_tree_dump_desc", unsafe.Sizeof(cabi.TreeDumpDesc{}), 48},
		{"wy_component_term_cell", unsafe.Sizeof(cabi.ComponentTermCell{}), 80},
		{"wy_component_term_row", unsafe.Sizeof(cabi.ComponentTermRow{}), 40},
		{"wy_component_term_metrics", unsafe.Sizeof(cabi.ComponentTermMetrics{}), 128},
		{"wy_component_term_selection", unsafe.Sizeof(cabi.ComponentTermSelection{}), 48},
		{"wy_component_term_search_match", unsafe.Sizeof(cabi.ComponentTermSearchMatch{}), 48},
		{"wy_component_term_link", unsafe.Sizeof(cabi.ComponentTermLink{}), 48},
		{"wy_data_item", unsafe.Sizeof(cabi.DataItem{}), 72},
		{"wy_data_provider", unsafe.Sizeof(cabi.DataProvider{}), 64},
		{"wy_scroll_metrics", unsafe.Sizeof(cabi.ScrollMetrics{}), 80},
		{"wy_visible_range", unsafe.Sizeof(cabi.VisibleRange{}), 40},
		{"wy_text_input_state", unsafe.Sizeof(cabi.TextInputState{}), 64},
		{"wy_line_metrics", unsafe.Sizeof(cabi.LineMetrics{}), 48},
		{"wy_animation_key", unsafe.Sizeof(cabi.AnimationKey{}), 168},
		{"wy_animation_desc", unsafe.Sizeof(cabi.AnimationDesc{}), 88},
		{"wy_animation_info", unsafe.Sizeof(cabi.AnimationInfo{}), 40},
		{"wy_camera", unsafe.Sizeof(cabi.Camera{}), 60},
		{"wy_vertex", unsafe.Sizeof(cabi.Vertex{}), 32},
		{"wy_mesh_desc", unsafe.Sizeof(cabi.MeshDesc{}), 40},
		{"wy_material_desc", unsafe.Sizeof(cabi.MaterialDesc{}), 32},
		{"wy_instance_desc", unsafe.Sizeof(cabi.InstanceDesc{}), 88},
		{"wy_view3d_desc", unsafe.Sizeof(cabi.View3DDesc{}), 396},
		{"wy_component_view3d_pick", unsafe.Sizeof(cabi.ComponentView3DPick{}), 72},
		{"wy_component_media_backend", unsafe.Sizeof(cabi.ComponentMediaBackend{}), 136},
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
		{"Style.BorderColors", unsafe.Offsetof(cabi.Style{}.BorderColors), 268},
		{"Style.ShadowAmbientColor", unsafe.Offsetof(cabi.Style{}.ShadowAmbientColor), 284},
		{"Style.ShadowAmbientOffsetX", unsafe.Offsetof(cabi.Style{}.ShadowAmbientOffsetX), 288},
		{"Style.ShadowAmbientOffsetY", unsafe.Offsetof(cabi.Style{}.ShadowAmbientOffsetY), 292},
		{"Style.ShadowAmbientBlur", unsafe.Offsetof(cabi.Style{}.ShadowAmbientBlur), 296},
		{"Style.TransitionDurationMS", unsafe.Offsetof(cabi.Style{}.TransitionDurationMS), 300},
		{"Style.TransitionDelayMS", unsafe.Offsetof(cabi.Style{}.TransitionDelayMS), 304},
		{"Style.TransitionEasing", unsafe.Offsetof(cabi.Style{}.TransitionEasing), 308},
		{"Style.TransitionProperties", unsafe.Offsetof(cabi.Style{}.TransitionProperties), 312},
		{"Style.TransitionFlags", unsafe.Offsetof(cabi.Style{}.TransitionFlags), 316},
		{"TextStyle.Font", unsafe.Offsetof(cabi.TextStyle{}.Font), 8},
		{"TextStyle.Size", unsafe.Offsetof(cabi.TextStyle{}.Size), 16},
		{"TextStyle.LineHeight", unsafe.Offsetof(cabi.TextStyle{}.LineHeight), 20},
		{"TextStyle.Color", unsafe.Offsetof(cabi.TextStyle{}.Color), 24},
		{"TextStyle.Align", unsafe.Offsetof(cabi.TextStyle{}.Align), 28},
		{"TextStyle.Wrap", unsafe.Offsetof(cabi.TextStyle{}.Wrap), 32},
		{"TextStyle.LetterSpacing", unsafe.Offsetof(cabi.TextStyle{}.LetterSpacing), 36},
		{"TextStyle.FontFamily", unsafe.Offsetof(cabi.TextStyle{}.FontFamily), 40},
		{"TextStyle.FontWeight", unsafe.Offsetof(cabi.TextStyle{}.FontWeight), 104},
		{"TextStyle.FontStyle", unsafe.Offsetof(cabi.TextStyle{}.FontStyle), 108},
		{"TextCaret.StructSize", unsafe.Offsetof(cabi.TextCaret{}.StructSize), 0},
		{"TextCaret.X", unsafe.Offsetof(cabi.TextCaret{}.X), 4},
		{"TextCaret.Y", unsafe.Offsetof(cabi.TextCaret{}.Y), 8},
		{"TextCaret.Height", unsafe.Offsetof(cabi.TextCaret{}.Height), 12},
		{"TextCaret.LineIndex", unsafe.Offsetof(cabi.TextCaret{}.LineIndex), 16},
		{"TextCaret.ByteOffset", unsafe.Offsetof(cabi.TextCaret{}.ByteOffset), 20},
		{"TextMetrics.StructSize", unsafe.Offsetof(cabi.TextMetrics{}.StructSize), 0},
		{"TextMetrics.LineCount", unsafe.Offsetof(cabi.TextMetrics{}.LineCount), 4},
		{"TextMetrics.Width", unsafe.Offsetof(cabi.TextMetrics{}.Width), 8},
		{"TextMetrics.Height", unsafe.Offsetof(cabi.TextMetrics{}.Height), 12},
		{"TextMetrics.LineHeight", unsafe.Offsetof(cabi.TextMetrics{}.LineHeight), 16},
		{"TextMetrics.Ascent", unsafe.Offsetof(cabi.TextMetrics{}.Ascent), 20},
		{"TextMetrics.Descent", unsafe.Offsetof(cabi.TextMetrics{}.Descent), 24},
		{"TextMetrics.Baseline", unsafe.Offsetof(cabi.TextMetrics{}.Baseline), 28},
		{"TextMetrics.Reserved", unsafe.Offsetof(cabi.TextMetrics{}.Reserved), 32},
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
		{"WindowDesc.Backdrop", unsafe.Offsetof(cabi.WindowDesc{}.Backdrop), 68},
		{"WindowBackdropDesc.StructSize", unsafe.Offsetof(cabi.WindowBackdropDesc{}.StructSize), 0},
		{"WindowBackdropDesc.Flags", unsafe.Offsetof(cabi.WindowBackdropDesc{}.Flags), 4},
		{"WindowBackdropDesc.BlurRadius", unsafe.Offsetof(cabi.WindowBackdropDesc{}.BlurRadius), 8},
		{"WindowBackdropDesc.Tint", unsafe.Offsetof(cabi.WindowBackdropDesc{}.Tint), 12},
		{"WindowBackdropDesc.NoiseOpacity", unsafe.Offsetof(cabi.WindowBackdropDesc{}.NoiseOpacity), 16},
		{"WindowBackdropDesc.Desaturate", unsafe.Offsetof(cabi.WindowBackdropDesc{}.Desaturate), 20},
		{"WindowBackdropDesc.FallbackColor", unsafe.Offsetof(cabi.WindowBackdropDesc{}.FallbackColor), 24},
		{"WindowBackdropState.StructSize", unsafe.Offsetof(cabi.WindowBackdropState{}.StructSize), 0},
		{"WindowBackdropState.SupportedFlags", unsafe.Offsetof(cabi.WindowBackdropState{}.SupportedFlags), 4},
		{"WindowBackdropState.RequestedFlags", unsafe.Offsetof(cabi.WindowBackdropState{}.RequestedFlags), 8},
		{"WindowBackdropState.ActiveFlags", unsafe.Offsetof(cabi.WindowBackdropState{}.ActiveFlags), 12},
		{"WindowBackdropState.Supported", unsafe.Offsetof(cabi.WindowBackdropState{}.Supported), 16},
		{"WindowBackdropState.Active", unsafe.Offsetof(cabi.WindowBackdropState{}.Active), 17},
		{"WindowBackdropState.NativeActive", unsafe.Offsetof(cabi.WindowBackdropState{}.NativeActive), 18},
		{"WindowBackdropState.FallbackActive", unsafe.Offsetof(cabi.WindowBackdropState{}.FallbackActive), 19},
		{"WindowBackdropState.HighContrastDisabled", unsafe.Offsetof(cabi.WindowBackdropState{}.HighContrastDisabled), 20},
		{"WindowBackdropState.Reserved", unsafe.Offsetof(cabi.WindowBackdropState{}.Reserved), 21},
		{"WindowBackdropState.FallbackColor", unsafe.Offsetof(cabi.WindowBackdropState{}.FallbackColor), 24},
		{"SurfaceDesc.StructSize", unsafe.Offsetof(cabi.SurfaceDesc{}.StructSize), 0},
		{"SurfaceDesc.NativeWindow", unsafe.Offsetof(cabi.SurfaceDesc{}.NativeWindow), 8},
		{"SurfaceDesc.NativeDisplay", unsafe.Offsetof(cabi.SurfaceDesc{}.NativeDisplay), 16},
		{"SurfaceDesc.Width", unsafe.Offsetof(cabi.SurfaceDesc{}.Width), 24},
		{"SurfaceDesc.Height", unsafe.Offsetof(cabi.SurfaceDesc{}.Height), 28},
		{"SurfaceDesc.PresentMode", unsafe.Offsetof(cabi.SurfaceDesc{}.PresentMode), 32},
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
		{"Info.WindowBackdropCapabilities", unsafe.Offsetof(cabi.Info{}.WindowBackdropCapabilities), 104},
		{"SystemTheme.ColorScheme", unsafe.Offsetof(cabi.SystemTheme{}.ColorScheme), 4},
		{"SystemTheme.Flags", unsafe.Offsetof(cabi.SystemTheme{}.Flags), 8},
		{"SystemTheme.Accent", unsafe.Offsetof(cabi.SystemTheme{}.Accent), 12},
		{"SystemTheme.Background", unsafe.Offsetof(cabi.SystemTheme{}.Background), 16},
		{"SystemTheme.Surface", unsafe.Offsetof(cabi.SystemTheme{}.Surface), 20},
		{"SystemTheme.Text", unsafe.Offsetof(cabi.SystemTheme{}.Text), 24},
		{"WindowMetrics.LogicalWidth", unsafe.Offsetof(cabi.WindowMetrics{}.LogicalWidth), 4},
		{"WindowMetrics.PixelHeight", unsafe.Offsetof(cabi.WindowMetrics{}.PixelHeight), 16},
		{"WindowMetrics.Scale", unsafe.Offsetof(cabi.WindowMetrics{}.Scale), 20},
		{"WindowMetrics.DisplayScale", unsafe.Offsetof(cabi.WindowMetrics{}.DisplayScale), 24},
		{"WindowMetrics.Minimized", unsafe.Offsetof(cabi.WindowMetrics{}.Minimized), 28},
		{"WindowMetrics.Maximized", unsafe.Offsetof(cabi.WindowMetrics{}.Maximized), 32},
		{"WindowMetrics.Backdrop", unsafe.Offsetof(cabi.WindowMetrics{}.Backdrop), 36},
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
		{"FrameStats.StructSize", unsafe.Offsetof(cabi.FrameStats{}.StructSize), 0},
		{"FrameStats.FrameIndex", unsafe.Offsetof(cabi.FrameStats{}.FrameIndex), 8},
		{"FrameStats.LayoutUS", unsafe.Offsetof(cabi.FrameStats{}.LayoutUS), 16},
		{"FrameStats.PaintUS", unsafe.Offsetof(cabi.FrameStats{}.PaintUS), 20},
		{"FrameStats.RasterUS", unsafe.Offsetof(cabi.FrameStats{}.RasterUS), 24},
		{"FrameStats.UploadUS", unsafe.Offsetof(cabi.FrameStats{}.UploadUS), 28},
		{"FrameStats.CompositeUS", unsafe.Offsetof(cabi.FrameStats{}.CompositeUS), 32},
		{"FrameStats.DirtyRects", unsafe.Offsetof(cabi.FrameStats{}.DirtyRects), 36},
		{"FrameStats.DrawCalls", unsafe.Offsetof(cabi.FrameStats{}.DrawCalls), 40},
		{"FrameStats.Instances", unsafe.Offsetof(cabi.FrameStats{}.Instances), 44},
		{"FrameStats.Triangles", unsafe.Offsetof(cabi.FrameStats{}.Triangles), 48},
		{"FrameStats.Skipped", unsafe.Offsetof(cabi.FrameStats{}.Skipped), 52},
		{"FrameStats.TileCount", unsafe.Offsetof(cabi.FrameStats{}.TileCount), 56},
		{"FrameStats.TileRasterized", unsafe.Offsetof(cabi.FrameStats{}.TileRasterized), 60},
		{"FrameStats.TileCacheHits", unsafe.Offsetof(cabi.FrameStats{}.TileCacheHits), 64},
		{"FrameStats.TileCacheMisses", unsafe.Offsetof(cabi.FrameStats{}.TileCacheMisses), 68},
		{"FrameStats.TileDrawCalls", unsafe.Offsetof(cabi.FrameStats{}.TileDrawCalls), 72},
		{"FrameStats.EncodeUS", unsafe.Offsetof(cabi.FrameStats{}.EncodeUS), 76},
		{"FrameStats.SubmitUS", unsafe.Offsetof(cabi.FrameStats{}.SubmitUS), 80},
		{"FrameStats.PresentWaitUS", unsafe.Offsetof(cabi.FrameStats{}.PresentWaitUS), 84},
		{"FrameStats.GPUWaitUS", unsafe.Offsetof(cabi.FrameStats{}.GPUWaitUS), 88},
		{"FrameStats.GPUUS", unsafe.Offsetof(cabi.FrameStats{}.GPUUS), 92},
		{"FrameStats.TimingCapabilities", unsafe.Offsetof(cabi.FrameStats{}.TimingCapabilities), 96},
		{"FrameStats.GPUTimingValid", unsafe.Offsetof(cabi.FrameStats{}.GPUTimingValid), 100},
		{"FrameStats.CommandAcquireUS", unsafe.Offsetof(cabi.FrameStats{}.CommandAcquireUS), 104},
		{"FrameStats.PresentTileBlits", unsafe.Offsetof(cabi.FrameStats{}.PresentTileBlits), 108},
		{"FrameStats.FrameTargetReused", unsafe.Offsetof(cabi.FrameStats{}.FrameTargetReused), 112},
		{"FrameStats.GPUDrawCalls", unsafe.Offsetof(cabi.FrameStats{}.GPUDrawCalls), 116},
		{"FrameStats.GlyphAtlasDraws", unsafe.Offsetof(cabi.FrameStats{}.GlyphAtlasDraws), 120},
		{"FrameStats.GlyphAtlasGlyphs", unsafe.Offsetof(cabi.FrameStats{}.GlyphAtlasGlyphs), 124},
		{"FrameStats.GlyphPathDraws", unsafe.Offsetof(cabi.FrameStats{}.GlyphPathDraws), 128},
		{"FrameStats.LayerCacheHits", unsafe.Offsetof(cabi.FrameStats{}.LayerCacheHits), 132},
		{"FrameStats.LayerCacheMisses", unsafe.Offsetof(cabi.FrameStats{}.LayerCacheMisses), 136},
		{"FrameStats.LayerCacheEntries", unsafe.Offsetof(cabi.FrameStats{}.LayerCacheEntries), 140},
		{"FrameStats.LayerCacheBytes", unsafe.Offsetof(cabi.FrameStats{}.LayerCacheBytes), 144},
		{"PresentStats.StructSize", unsafe.Offsetof(cabi.PresentStats{}.StructSize), 0},
		{"PresentStats.PresentAttempts", unsafe.Offsetof(cabi.PresentStats{}.PresentAttempts), 4},
		{"PresentStats.PresentFrames", unsafe.Offsetof(cabi.PresentStats{}.PresentFrames), 8},
		{"PresentStats.PresentAcquires", unsafe.Offsetof(cabi.PresentStats{}.PresentAcquires), 12},
		{"PresentStats.PresentWaits", unsafe.Offsetof(cabi.PresentStats{}.PresentWaits), 16},
		{"PresentStats.PresentSubmits", unsafe.Offsetof(cabi.PresentStats{}.PresentSubmits), 20},
		{"PresentStats.PresentReadbacks", unsafe.Offsetof(cabi.PresentStats{}.PresentReadbacks), 24},
		{"PresentStats.PresentDownloads", unsafe.Offsetof(cabi.PresentStats{}.PresentDownloads), 28},
		{"PresentStats.GPUSubmits", unsafe.Offsetof(cabi.PresentStats{}.GPUSubmits), 32},
		{"PresentStats.GPUReadbacks", unsafe.Offsetof(cabi.PresentStats{}.GPUReadbacks), 36},
		{"PresentStats.GPUDownloads", unsafe.Offsetof(cabi.PresentStats{}.GPUDownloads), 40},
		{"PresentStats.FrameCacheHits", unsafe.Offsetof(cabi.PresentStats{}.FrameCacheHits), 44},
		{"PresentStats.FrameCacheMisses", unsafe.Offsetof(cabi.PresentStats{}.FrameCacheMisses), 48},
		{"PresentStats.DeviceLostCount", unsafe.Offsetof(cabi.PresentStats{}.DeviceLostCount), 52},
		{"PresentStats.DamagePixels", unsafe.Offsetof(cabi.PresentStats{}.DamagePixels), 56},
		{"PresentStats.RenderedPixels", unsafe.Offsetof(cabi.PresentStats{}.RenderedPixels), 64},
		{"PresentStats.GPUMemoryBytes", unsafe.Offsetof(cabi.PresentStats{}.GPUMemoryBytes), 72},
		{"PresentStats.TileCacheBytes", unsafe.Offsetof(cabi.PresentStats{}.TileCacheBytes), 80},
		{"PresentStats.TileCacheCapacityBytes", unsafe.Offsetof(cabi.PresentStats{}.TileCacheCapacityBytes), 88},
		{"PresentStats.GPUIdleWaits", unsafe.Offsetof(cabi.PresentStats{}.GPUIdleWaits), 96},
		{"PresentStats.TilePresents", unsafe.Offsetof(cabi.PresentStats{}.TilePresents), 100},
		{"PresentStats.SoftwarePresents", unsafe.Offsetof(cabi.PresentStats{}.SoftwarePresents), 104},
		{"PresentStats.PresentMode", unsafe.Offsetof(cabi.PresentStats{}.PresentMode), 108},
		{"PresentStats.FramesInFlightLimit", unsafe.Offsetof(cabi.PresentStats{}.FramesInFlightLimit), 112},
		{"PresentStats.PresentConfigures", unsafe.Offsetof(cabi.PresentStats{}.PresentConfigures), 116},
		{"PresentStats.PacingSleeps", unsafe.Offsetof(cabi.PresentStats{}.PacingSleeps), 120},
		{"PresentStats.PacingSleepUS", unsafe.Offsetof(cabi.PresentStats{}.PacingSleepUS), 128},
		{"PresentStats.PresentEncodeUS", unsafe.Offsetof(cabi.PresentStats{}.PresentEncodeUS), 136},
		{"PresentStats.PresentSubmitUS", unsafe.Offsetof(cabi.PresentStats{}.PresentSubmitUS), 144},
		{"PresentStats.PresentWaitUS", unsafe.Offsetof(cabi.PresentStats{}.PresentWaitUS), 152},
		{"PresentStats.PresentGPUWaitUS", unsafe.Offsetof(cabi.PresentStats{}.PresentGPUWaitUS), 160},
		{"PresentStats.TimingCapabilities", unsafe.Offsetof(cabi.PresentStats{}.TimingCapabilities), 168},
		{"PresentStats.PresentCommandAcquireUS", unsafe.Offsetof(cabi.PresentStats{}.PresentCommandAcquireUS), 176},
		{"PresentStats.PresentTileBlits", unsafe.Offsetof(cabi.PresentStats{}.PresentTileBlits), 184},
		{"PresentStats.PresentFullframePresents", unsafe.Offsetof(cabi.PresentStats{}.PresentFullframePresents), 192},
		{"PresentStats.FrameTargetAllocations", unsafe.Offsetof(cabi.PresentStats{}.FrameTargetAllocations), 196},
		{"PresentStats.FrameTargetReuses", unsafe.Offsetof(cabi.PresentStats{}.FrameTargetReuses), 200},
		{"PresentStats.PresentEncodeMaxUS", unsafe.Offsetof(cabi.PresentStats{}.PresentEncodeMaxUS), 204},
		{"PresentStats.PresentSubmitMaxUS", unsafe.Offsetof(cabi.PresentStats{}.PresentSubmitMaxUS), 208},
		{"PresentStats.PresentWaitMaxUS", unsafe.Offsetof(cabi.PresentStats{}.PresentWaitMaxUS), 212},
		{"PresentStats.PresentCommandAcquireMaxUS", unsafe.Offsetof(cabi.PresentStats{}.PresentCommandAcquireMaxUS), 216},
		{"PresentStats.StreamBufferAllocations", unsafe.Offsetof(cabi.PresentStats{}.StreamBufferAllocations), 220},
		{"PresentStats.StreamBufferReuses", unsafe.Offsetof(cabi.PresentStats{}.StreamBufferReuses), 224},
		{"PresentStats.TransientTargetAllocations", unsafe.Offsetof(cabi.PresentStats{}.TransientTargetAllocations), 232},
		{"PresentStats.TransientTargetReuses", unsafe.Offsetof(cabi.PresentStats{}.TransientTargetReuses), 240},
		{"PresentStats.PathGeometryCacheHits", unsafe.Offsetof(cabi.PresentStats{}.PathGeometryCacheHits), 248},
		{"PresentStats.PathGeometryCacheMisses", unsafe.Offsetof(cabi.PresentStats{}.PathGeometryCacheMisses), 256},
		{"PresentStats.GlyphAtlasUploads", unsafe.Offsetof(cabi.PresentStats{}.GlyphAtlasUploads), 264},
		{"PresentStats.GlyphAtlasFallbacks", unsafe.Offsetof(cabi.PresentStats{}.GlyphAtlasFallbacks), 272},
		{"PresentStats.GlyphAtlasBytes", unsafe.Offsetof(cabi.PresentStats{}.GlyphAtlasBytes), 280},
		{"PresentStats.GlyphAtlasPages", unsafe.Offsetof(cabi.PresentStats{}.GlyphAtlasPages), 288},
		{"PresentStats.GlyphAtlasEntries", unsafe.Offsetof(cabi.PresentStats{}.GlyphAtlasEntries), 292},
		{"PresentStats.LayerCacheHits", unsafe.Offsetof(cabi.PresentStats{}.LayerCacheHits), 296},
		{"PresentStats.LayerCacheMisses", unsafe.Offsetof(cabi.PresentStats{}.LayerCacheMisses), 304},
		{"PresentStats.LayerCacheEvictions", unsafe.Offsetof(cabi.PresentStats{}.LayerCacheEvictions), 312},
		{"PresentStats.LayerCacheBytes", unsafe.Offsetof(cabi.PresentStats{}.LayerCacheBytes), 320},
		{"PresentStats.LayerCacheEntries", unsafe.Offsetof(cabi.PresentStats{}.LayerCacheEntries), 328},
		{"CanvasDesc.Style", unsafe.Offsetof(cabi.CanvasDesc{}.Style), 4},
		{"CanvasDesc.Antialias", unsafe.Offsetof(cabi.CanvasDesc{}.Antialias), 324},
		{"GradientStop.Offset", unsafe.Offsetof(cabi.GradientStop{}.Offset), 0},
		{"GradientStop.Color", unsafe.Offsetof(cabi.GradientStop{}.Color), 4},
		{"Gradient.StructSize", unsafe.Offsetof(cabi.Gradient{}.StructSize), 0},
		{"Gradient.Type", unsafe.Offsetof(cabi.Gradient{}.Type), 4},
		{"Gradient.Spread", unsafe.Offsetof(cabi.Gradient{}.Spread), 8},
		{"Gradient.Start", unsafe.Offsetof(cabi.Gradient{}.Start), 12},
		{"Gradient.End", unsafe.Offsetof(cabi.Gradient{}.End), 20},
		{"Gradient.Radius", unsafe.Offsetof(cabi.Gradient{}.Radius), 28},
		{"Gradient.Angle", unsafe.Offsetof(cabi.Gradient{}.Angle), 32},
		{"Gradient.Stops", unsafe.Offsetof(cabi.Gradient{}.Stops), 40},
		{"Gradient.StopCount", unsafe.Offsetof(cabi.Gradient{}.StopCount), 48},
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
		{"ABIRequest.StructSize", unsafe.Offsetof(cabi.ABIRequest{}.StructSize), 0},
		{"ABIRequest.ABIMajor", unsafe.Offsetof(cabi.ABIRequest{}.ABIMajor), 4},
		{"ABIRequest.ABIMinor", unsafe.Offsetof(cabi.ABIRequest{}.ABIMinor), 8},
		{"ABIRequest.ABIRevision", unsafe.Offsetof(cabi.ABIRequest{}.ABIRevision), 12},
		{"ABIRequest.RequiredFeatures", unsafe.Offsetof(cabi.ABIRequest{}.RequiredFeatures), 16},
		{"ABIRequest.Reserved", unsafe.Offsetof(cabi.ABIRequest{}.Reserved), 48},
		{"ABIReport.StructSize", unsafe.Offsetof(cabi.ABIReport{}.StructSize), 0},
		{"ABIReport.Status", unsafe.Offsetof(cabi.ABIReport{}.Status), 4},
		{"ABIReport.LibraryMajor", unsafe.Offsetof(cabi.ABIReport{}.LibraryMajor), 8},
		{"ABIReport.LibraryMinor", unsafe.Offsetof(cabi.ABIReport{}.LibraryMinor), 12},
		{"ABIReport.LibraryRevision", unsafe.Offsetof(cabi.ABIReport{}.LibraryRevision), 16},
		{"ABIReport.LibraryFeatureLevel", unsafe.Offsetof(cabi.ABIReport{}.LibraryFeatureLevel), 20},
		{"ABIReport.MissingFeatures", unsafe.Offsetof(cabi.ABIReport{}.MissingFeatures), 24},
		{"ABIReport.Reserved", unsafe.Offsetof(cabi.ABIReport{}.Reserved), 56},
		{"Metadata.StructSize", unsafe.Offsetof(cabi.Metadata{}.StructSize), 0},
		{"Metadata.Kind", unsafe.Offsetof(cabi.Metadata{}.Kind), 4},
		{"Metadata.ID", unsafe.Offsetof(cabi.Metadata{}.ID), 8},
		{"Metadata.Owner", unsafe.Offsetof(cabi.Metadata{}.Owner), 12},
		{"Metadata.Flags", unsafe.Offsetof(cabi.Metadata{}.Flags), 16},
		{"Metadata.ValueKind", unsafe.Offsetof(cabi.Metadata{}.ValueKind), 20},
		{"Metadata.EventClass", unsafe.Offsetof(cabi.Metadata{}.EventClass), 24},
		{"Metadata.BaseType", unsafe.Offsetof(cabi.Metadata{}.BaseType), 28},
		{"Metadata.Name", unsafe.Offsetof(cabi.Metadata{}.Name), 32},
		{"Metadata.Description", unsafe.Offsetof(cabi.Metadata{}.Description), 48},
		{"Metadata.MinI64", unsafe.Offsetof(cabi.Metadata{}.MinI64), 64},
		{"Metadata.MaxI64", unsafe.Offsetof(cabi.Metadata{}.MaxI64), 72},
		{"Metadata.Reserved", unsafe.Offsetof(cabi.Metadata{}.Reserved), 80},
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
		{"TreeDumpDesc.StructSize", unsafe.Offsetof(cabi.TreeDumpDesc{}.StructSize), 0},
		{"TreeDumpDesc.Flags", unsafe.Offsetof(cabi.TreeDumpDesc{}.Flags), 4},
		{"TreeDumpDesc.Node", unsafe.Offsetof(cabi.TreeDumpDesc{}.Node), 8},
		{"TreeDumpDesc.DebugName", unsafe.Offsetof(cabi.TreeDumpDesc{}.DebugName), 16},
		{"TreeDumpDesc.DebugNamePrefix", unsafe.Offsetof(cabi.TreeDumpDesc{}.DebugNamePrefix), 24},
		{"TreeDumpDesc.KindMask", unsafe.Offsetof(cabi.TreeDumpDesc{}.KindMask), 32},
		{"TreeDumpDesc.Indent", unsafe.Offsetof(cabi.TreeDumpDesc{}.Indent), 36},
		{"TreeDumpDesc.Reserved", unsafe.Offsetof(cabi.TreeDumpDesc{}.Reserved), 40},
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
		{"DataItem.StructSize", unsafe.Offsetof(cabi.DataItem{}.StructSize), 0},
		{"DataItem.Flags", unsafe.Offsetof(cabi.DataItem{}.Flags), 4},
		{"DataItem.Height", unsafe.Offsetof(cabi.DataItem{}.Height), 8},
		{"DataItem.A11yRole", unsafe.Offsetof(cabi.DataItem{}.A11yRole), 12},
		{"DataItem.Reserved0", unsafe.Offsetof(cabi.DataItem{}.Reserved0), 16},
		{"DataItem.Text", unsafe.Offsetof(cabi.DataItem{}.Text), 24},
		{"DataItem.A11yName", unsafe.Offsetof(cabi.DataItem{}.A11yName), 40},
		{"DataItem.Reserved", unsafe.Offsetof(cabi.DataItem{}.Reserved), 56},
		{"DataProvider.StructSize", unsafe.Offsetof(cabi.DataProvider{}.StructSize), 0},
		{"DataProvider.Flags", unsafe.Offsetof(cabi.DataProvider{}.Flags), 4},
		{"DataProvider.User", unsafe.Offsetof(cabi.DataProvider{}.User), 8},
		{"DataProvider.Count", unsafe.Offsetof(cabi.DataProvider{}.Count), 16},
		{"DataProvider.Item", unsafe.Offsetof(cabi.DataProvider{}.Item), 24},
		{"DataProvider.Text", unsafe.Offsetof(cabi.DataProvider{}.Text), 32},
		{"DataProvider.Reserved", unsafe.Offsetof(cabi.DataProvider{}.Reserved), 40},
		{"DataProvider.RowBuilder", unsafe.Offsetof(cabi.DataProvider{}.RowBuilder), 56},
		{"ScrollMetrics.StructSize", unsafe.Offsetof(cabi.ScrollMetrics{}.StructSize), 0},
		{"ScrollMetrics.Flags", unsafe.Offsetof(cabi.ScrollMetrics{}.Flags), 4},
		{"ScrollMetrics.Offset", unsafe.Offsetof(cabi.ScrollMetrics{}.Offset), 8},
		{"ScrollMetrics.MaxOffset", unsafe.Offsetof(cabi.ScrollMetrics{}.MaxOffset), 16},
		{"ScrollMetrics.ViewportExtent", unsafe.Offsetof(cabi.ScrollMetrics{}.ViewportExtent), 24},
		{"ScrollMetrics.ContentExtent", unsafe.Offsetof(cabi.ScrollMetrics{}.ContentExtent), 32},
		{"ScrollMetrics.FirstVisible", unsafe.Offsetof(cabi.ScrollMetrics{}.FirstVisible), 40},
		{"ScrollMetrics.LastVisible", unsafe.Offsetof(cabi.ScrollMetrics{}.LastVisible), 48},
		{"ScrollMetrics.ItemCount", unsafe.Offsetof(cabi.ScrollMetrics{}.ItemCount), 56},
		{"ScrollMetrics.Reserved", unsafe.Offsetof(cabi.ScrollMetrics{}.Reserved), 64},
		{"VisibleRange.StructSize", unsafe.Offsetof(cabi.VisibleRange{}.StructSize), 0},
		{"VisibleRange.Count", unsafe.Offsetof(cabi.VisibleRange{}.Count), 4},
		{"VisibleRange.First", unsafe.Offsetof(cabi.VisibleRange{}.First), 8},
		{"VisibleRange.Last", unsafe.Offsetof(cabi.VisibleRange{}.Last), 16},
		{"VisibleRange.Reserved", unsafe.Offsetof(cabi.VisibleRange{}.Reserved), 24},
		{"TextInputState.StructSize", unsafe.Offsetof(cabi.TextInputState{}.StructSize), 0},
		{"TextInputState.Flags", unsafe.Offsetof(cabi.TextInputState{}.Flags), 4},
		{"TextInputState.Caret", unsafe.Offsetof(cabi.TextInputState{}.Caret), 8},
		{"TextInputState.SelectionStart", unsafe.Offsetof(cabi.TextInputState{}.SelectionStart), 12},
		{"TextInputState.SelectionEnd", unsafe.Offsetof(cabi.TextInputState{}.SelectionEnd), 16},
		{"TextInputState.CompositionStart", unsafe.Offsetof(cabi.TextInputState{}.CompositionStart), 20},
		{"TextInputState.CompositionEnd", unsafe.Offsetof(cabi.TextInputState{}.CompositionEnd), 24},
		{"TextInputState.CandidateCount", unsafe.Offsetof(cabi.TextInputState{}.CandidateCount), 28},
		{"TextInputState.IMEActive", unsafe.Offsetof(cabi.TextInputState{}.IMEActive), 32},
		{"TextInputState.Secure", unsafe.Offsetof(cabi.TextInputState{}.Secure), 36},
		{"TextInputState.ReadOnly", unsafe.Offsetof(cabi.TextInputState{}.ReadOnly), 40},
		{"TextInputState.Multiline", unsafe.Offsetof(cabi.TextInputState{}.Multiline), 44},
		{"TextInputState.Reserved", unsafe.Offsetof(cabi.TextInputState{}.Reserved), 48},
		{"LineMetrics.StructSize", unsafe.Offsetof(cabi.LineMetrics{}.StructSize), 0},
		{"LineMetrics.LineIndex", unsafe.Offsetof(cabi.LineMetrics{}.LineIndex), 4},
		{"LineMetrics.ByteStart", unsafe.Offsetof(cabi.LineMetrics{}.ByteStart), 8},
		{"LineMetrics.ByteEnd", unsafe.Offsetof(cabi.LineMetrics{}.ByteEnd), 12},
		{"LineMetrics.X", unsafe.Offsetof(cabi.LineMetrics{}.X), 16},
		{"LineMetrics.Y", unsafe.Offsetof(cabi.LineMetrics{}.Y), 20},
		{"LineMetrics.Width", unsafe.Offsetof(cabi.LineMetrics{}.Width), 24},
		{"LineMetrics.Height", unsafe.Offsetof(cabi.LineMetrics{}.Height), 28},
		{"LineMetrics.Reserved", unsafe.Offsetof(cabi.LineMetrics{}.Reserved), 32},
		{"AnimationKey.StructSize", unsafe.Offsetof(cabi.AnimationKey{}.StructSize), 0},
		{"AnimationKey.Flags", unsafe.Offsetof(cabi.AnimationKey{}.Flags), 4},
		{"AnimationKey.Prop", unsafe.Offsetof(cabi.AnimationKey{}.Prop), 8},
		{"AnimationKey.Easing", unsafe.Offsetof(cabi.AnimationKey{}.Easing), 12},
		{"AnimationKey.Time", unsafe.Offsetof(cabi.AnimationKey{}.Time), 16},
		{"AnimationKey.Value", unsafe.Offsetof(cabi.AnimationKey{}.Value), 24},
		{"AnimationKey.Reserved", unsafe.Offsetof(cabi.AnimationKey{}.Reserved), 152},
		{"AnimationDesc.StructSize", unsafe.Offsetof(cabi.AnimationDesc{}.StructSize), 0},
		{"AnimationDesc.Flags", unsafe.Offsetof(cabi.AnimationDesc{}.Flags), 4},
		{"AnimationDesc.Target", unsafe.Offsetof(cabi.AnimationDesc{}.Target), 8},
		{"AnimationDesc.KeyCount", unsafe.Offsetof(cabi.AnimationDesc{}.KeyCount), 16},
		{"AnimationDesc.Reserved0", unsafe.Offsetof(cabi.AnimationDesc{}.Reserved0), 20},
		{"AnimationDesc.Keys", unsafe.Offsetof(cabi.AnimationDesc{}.Keys), 24},
		{"AnimationDesc.DurationMS", unsafe.Offsetof(cabi.AnimationDesc{}.DurationMS), 32},
		{"AnimationDesc.DelayMS", unsafe.Offsetof(cabi.AnimationDesc{}.DelayMS), 36},
		{"AnimationDesc.IterationCount", unsafe.Offsetof(cabi.AnimationDesc{}.IterationCount), 40},
		{"AnimationDesc.Direction", unsafe.Offsetof(cabi.AnimationDesc{}.Direction), 44},
		{"AnimationDesc.FillMode", unsafe.Offsetof(cabi.AnimationDesc{}.FillMode), 48},
		{"AnimationDesc.Reserved1", unsafe.Offsetof(cabi.AnimationDesc{}.Reserved1), 52},
		{"AnimationDesc.Reserved", unsafe.Offsetof(cabi.AnimationDesc{}.Reserved), 56},
		{"AnimationInfo.StructSize", unsafe.Offsetof(cabi.AnimationInfo{}.StructSize), 0},
		{"AnimationInfo.State", unsafe.Offsetof(cabi.AnimationInfo{}.State), 4},
		{"AnimationInfo.CurrentTimeMS", unsafe.Offsetof(cabi.AnimationInfo{}.CurrentTimeMS), 8},
		{"AnimationInfo.DurationMS", unsafe.Offsetof(cabi.AnimationInfo{}.DurationMS), 12},
		{"AnimationInfo.Iteration", unsafe.Offsetof(cabi.AnimationInfo{}.Iteration), 16},
		{"AnimationInfo.Flags", unsafe.Offsetof(cabi.AnimationInfo{}.Flags), 20},
		{"AnimationInfo.Reserved", unsafe.Offsetof(cabi.AnimationInfo{}.Reserved), 24},
		{"Camera.StructSize", unsafe.Offsetof(cabi.Camera{}.StructSize), 0},
		{"Camera.Projection", unsafe.Offsetof(cabi.Camera{}.Projection), 4},
		{"Camera.Position", unsafe.Offsetof(cabi.Camera{}.Position), 8},
		{"Camera.Target", unsafe.Offsetof(cabi.Camera{}.Target), 20},
		{"Camera.Up", unsafe.Offsetof(cabi.Camera{}.Up), 32},
		{"Camera.FovYDegrees", unsafe.Offsetof(cabi.Camera{}.FovYDegrees), 44},
		{"Camera.OrthoHeight", unsafe.Offsetof(cabi.Camera{}.OrthoHeight), 48},
		{"Camera.NearZ", unsafe.Offsetof(cabi.Camera{}.NearZ), 52},
		{"Camera.FarZ", unsafe.Offsetof(cabi.Camera{}.FarZ), 56},
		{"Vertex.Position", unsafe.Offsetof(cabi.Vertex{}.Position), 0},
		{"Vertex.Normal", unsafe.Offsetof(cabi.Vertex{}.Normal), 12},
		{"Vertex.UV", unsafe.Offsetof(cabi.Vertex{}.UV), 24},
		{"MeshDesc.Vertices", unsafe.Offsetof(cabi.MeshDesc{}.Vertices), 8},
		{"MeshDesc.VertexCount", unsafe.Offsetof(cabi.MeshDesc{}.VertexCount), 16},
		{"MeshDesc.Indices", unsafe.Offsetof(cabi.MeshDesc{}.Indices), 24},
		{"MeshDesc.IndexCount", unsafe.Offsetof(cabi.MeshDesc{}.IndexCount), 32},
		{"MaterialDesc.StructSize", unsafe.Offsetof(cabi.MaterialDesc{}.StructSize), 0},
		{"MaterialDesc.Model", unsafe.Offsetof(cabi.MaterialDesc{}.Model), 4},
		{"MaterialDesc.BaseColor", unsafe.Offsetof(cabi.MaterialDesc{}.BaseColor), 8},
		{"MaterialDesc.BaseTexture", unsafe.Offsetof(cabi.MaterialDesc{}.BaseTexture), 16},
		{"MaterialDesc.CullBackfaces", unsafe.Offsetof(cabi.MaterialDesc{}.CullBackfaces), 24},
		{"InstanceDesc.StructSize", unsafe.Offsetof(cabi.InstanceDesc{}.StructSize), 0},
		{"InstanceDesc.Mesh", unsafe.Offsetof(cabi.InstanceDesc{}.Mesh), 8},
		{"InstanceDesc.Material", unsafe.Offsetof(cabi.InstanceDesc{}.Material), 16},
		{"InstanceDesc.Transform", unsafe.Offsetof(cabi.InstanceDesc{}.Transform), 24},
		{"View3DDesc.StructSize", unsafe.Offsetof(cabi.View3DDesc{}.StructSize), 0},
		{"View3DDesc.Style", unsafe.Offsetof(cabi.View3DDesc{}.Style), 4},
		{"View3DDesc.Camera", unsafe.Offsetof(cabi.View3DDesc{}.Camera), 324},
		{"View3DDesc.ClearColor", unsafe.Offsetof(cabi.View3DDesc{}.ClearColor), 384},
		{"View3DDesc.MSAA", unsafe.Offsetof(cabi.View3DDesc{}.MSAA), 388},
		{"View3DDesc.Depth", unsafe.Offsetof(cabi.View3DDesc{}.Depth), 389},
		{"View3DDesc.Continuous", unsafe.Offsetof(cabi.View3DDesc{}.Continuous), 390},
		{"View3DDesc.RenderScale", unsafe.Offsetof(cabi.View3DDesc{}.RenderScale), 392},
		{"ComponentView3DPick.StructSize", unsafe.Offsetof(cabi.ComponentView3DPick{}.StructSize), 0},
		{"ComponentView3DPick.Flags", unsafe.Offsetof(cabi.ComponentView3DPick{}.Flags), 4},
		{"ComponentView3DPick.Instance", unsafe.Offsetof(cabi.ComponentView3DPick{}.Instance), 8},
		{"ComponentView3DPick.InstanceIndex", unsafe.Offsetof(cabi.ComponentView3DPick{}.InstanceIndex), 16},
		{"ComponentView3DPick.InstanceID", unsafe.Offsetof(cabi.ComponentView3DPick{}.InstanceID), 24},
		{"ComponentView3DPick.Depth", unsafe.Offsetof(cabi.ComponentView3DPick{}.Depth), 32},
		{"ComponentView3DPick.Distance", unsafe.Offsetof(cabi.ComponentView3DPick{}.Distance), 36},
		{"ComponentView3DPick.Hit", unsafe.Offsetof(cabi.ComponentView3DPick{}.Hit), 40},
		{"ComponentView3DPick.Reserved", unsafe.Offsetof(cabi.ComponentView3DPick{}.Reserved), 56},
		{"ComponentMediaBackend.StructSize", unsafe.Offsetof(cabi.ComponentMediaBackend{}.StructSize), 0},
		{"ComponentMediaBackend.Available", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Available), 4},
		{"ComponentMediaBackend.State", unsafe.Offsetof(cabi.ComponentMediaBackend{}.State), 8},
		{"ComponentMediaBackend.Buffering", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Buffering), 12},
		{"ComponentMediaBackend.PositionMS", unsafe.Offsetof(cabi.ComponentMediaBackend{}.PositionMS), 16},
		{"ComponentMediaBackend.DurationMS", unsafe.Offsetof(cabi.ComponentMediaBackend{}.DurationMS), 24},
		{"ComponentMediaBackend.VideoWidth", unsafe.Offsetof(cabi.ComponentMediaBackend{}.VideoWidth), 32},
		{"ComponentMediaBackend.VideoHeight", unsafe.Offsetof(cabi.ComponentMediaBackend{}.VideoHeight), 36},
		{"ComponentMediaBackend.HasAudio", unsafe.Offsetof(cabi.ComponentMediaBackend{}.HasAudio), 40},
		{"ComponentMediaBackend.HasVideo", unsafe.Offsetof(cabi.ComponentMediaBackend{}.HasVideo), 44},
		{"ComponentMediaBackend.Muted", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Muted), 48},
		{"ComponentMediaBackend.Loop", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Loop), 52},
		{"ComponentMediaBackend.Volume", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Volume), 56},
		{"ComponentMediaBackend.PlaybackRate", unsafe.Offsetof(cabi.ComponentMediaBackend{}.PlaybackRate), 64},
		{"ComponentMediaBackend.BackendName", unsafe.Offsetof(cabi.ComponentMediaBackend{}.BackendName), 72},
		{"ComponentMediaBackend.Error", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Error), 88},
		{"ComponentMediaBackend.Reserved", unsafe.Offsetof(cabi.ComponentMediaBackend{}.Reserved), 104},
	}
	for _, check := range checks {
		if check.got != check.want {
			t.Errorf("%s offset = %d, want %d", check.name, check.got, check.want)
		}
	}
}

func TestDefaultStructSizesPopulated(t *testing.T) {
	s := NewStyle().toC()
	if s.StructSize != cabi.SizeofStyle || s.StructSize != 320 {
		t.Fatalf("style struct_size = %d", s.StructSize)
	}
	if s.BorderColors != [4]cabi.Color{} {
		t.Fatalf("default style border colors = %v, want zero fallback", s.BorderColors)
	}
	if s.ShadowAmbientColor != (cabi.Color{}) || s.ShadowAmbientOffsetX != 0 ||
		s.ShadowAmbientOffsetY != 0 || s.ShadowAmbientBlur != 0 {
		t.Fatalf("default ambient shadow = %+v/%v/%v/%v, want disabled",
			s.ShadowAmbientColor, s.ShadowAmbientOffsetX, s.ShadowAmbientOffsetY, s.ShadowAmbientBlur)
	}
	if s.TransitionDurationMS != 0 || s.TransitionDelayMS != 0 || s.TransitionEasing != 0 ||
		s.TransitionProperties != 0 || s.TransitionFlags != 0 {
		t.Fatalf("default transition = %d/%d/%d/%#x/%#x, want disabled",
			s.TransitionDurationMS, s.TransitionDelayMS, s.TransitionEasing,
			s.TransitionProperties, s.TransitionFlags)
	}
	if s.Opacity != 1 || s.FlexShrink != 1 || s.Transform[0] != 1 || s.Transform[3] != 1 {
		t.Fatalf("unexpected style defaults: %+v", s)
	}
	if !math.Signbit(float64(s.Gap)) {
		t.Fatalf("default style gap = %v, want negative zero sentinel", s.Gap)
	}
	ts := NewTextStyle().toC()
	if ts.StructSize != cabi.SizeofTextStyle || ts.Size != 16 || ts.Color.A != 255 || ts.Wrap != 1 ||
		ts.FontWeight != 400 || ts.FontStyle != cabi.FontStyleNormal ||
		ts.FontFamily != [cabi.FontFamilyMax]byte{} {
		t.Fatalf("unexpected text style defaults: %+v", ts)
	}
	// Zero style and text style normalize to the native defaults.
	if got := (Style{}).toC(); got.Display != 0 || got.Opacity != 1 || got.FlexShrink != 1 || got.StructSize != 320 ||
		got.ShadowAmbientColor != (cabi.Color{}) || got.ShadowAmbientBlur != 0 ||
		got.TransitionDurationMS != 0 || got.TransitionProperties != 0 || got.TransitionFlags != 0 {
		t.Fatalf("zero style did not normalize: %+v", got)
	}
	if cabi.DefaultStyle().StructSize != 320 || cabi.SizeofStyle != 320 {
		t.Fatalf("cabi default style struct_size = %d sizeof = %d, want 320",
			cabi.DefaultStyle().StructSize, cabi.SizeofStyle)
	}
	if got := (TextStyle{}).toC(); got.Size != 16 || got.Wrap != 1 || got.Color.A != 255 ||
		got.StructSize != 112 || got.FontWeight != 400 || got.FontStyle != cabi.FontStyleNormal {
		t.Fatalf("zero text style did not normalize: %+v", got)
	}
	if cabi.SizeofTextStyle != 112 || cabi.FontFamilyMax != 64 {
		t.Fatalf("text style ABI constants = sizeof %d family max %d, want 112/64",
			cabi.SizeofTextStyle, cabi.FontFamilyMax)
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
	if cabi.SizeofTreeDumpDesc != 48 || cabi.TreeDumpDescMinSize != 48 {
		t.Fatalf("tree dump desc sizes = sizeof %d min %d", cabi.SizeofTreeDumpDesc, cabi.TreeDumpDescMinSize)
	}
	if cabi.SizeofTreeDumpDesc != cabi.TreeDumpDescMinSize {
		t.Fatalf("tree dump desc sizeof %d differs from min %d", cabi.SizeofTreeDumpDesc, cabi.TreeDumpDescMinSize)
	}
	if cabi.SizeofDataItem != 72 || cabi.DataItemMinSize != 72 || cabi.DataItemMinSize != cabi.SizeofDataItem {
		t.Fatalf("data item sizes = sizeof %d min %d, want 72", cabi.SizeofDataItem, cabi.DataItemMinSize)
	}
	if cabi.SizeofDataProvider != 64 || cabi.DataProviderMinSize != 64 || cabi.DataProviderMinSize != cabi.SizeofDataProvider {
		t.Fatalf("data provider sizes = sizeof %d min %d, want 64", cabi.SizeofDataProvider, cabi.DataProviderMinSize)
	}
	if cabi.SizeofAnimationKey != 168 || cabi.AnimationKeyMinSize != 168 || cabi.AnimationKeyMinSize != cabi.SizeofAnimationKey {
		t.Fatalf("animation key sizes = sizeof %d min %d, want 168", cabi.SizeofAnimationKey, cabi.AnimationKeyMinSize)
	}
	if cabi.SizeofAnimationDesc != 88 || cabi.AnimationDescMinSize != 88 || cabi.AnimationDescMinSize != cabi.SizeofAnimationDesc {
		t.Fatalf("animation desc sizes = sizeof %d min %d, want 88", cabi.SizeofAnimationDesc, cabi.AnimationDescMinSize)
	}
	if cabi.SizeofAnimationInfo != 40 || cabi.AnimationInfoMinSize != 40 || cabi.AnimationInfoMinSize != cabi.SizeofAnimationInfo {
		t.Fatalf("animation info sizes = sizeof %d min %d, want 40", cabi.SizeofAnimationInfo, cabi.AnimationInfoMinSize)
	}
	if cabi.SizeofSurfaceDesc != 40 || uint32(unsafe.Sizeof(cabi.SurfaceDesc{})) != 40 {
		t.Fatalf("surface desc size = %d/%d, want 40", cabi.SizeofSurfaceDesc, unsafe.Sizeof(cabi.SurfaceDesc{}))
	}
	if cabi.SizeofABIRequest != 64 || cabi.SizeofABIReport != 72 || cabi.SizeofMetadata != 112 {
		t.Fatalf("ABI/registry record sizes = request %d report %d metadata %d, want 64/72/112",
			cabi.SizeofABIRequest, cabi.SizeofABIReport, cabi.SizeofMetadata)
	}
	if cabi.ABIFeatureLevel != 1 {
		t.Fatalf("ABI feature level = %d, want 1", cabi.ABIFeatureLevel)
	}
	if cabi.SizeofCamera != 60 || cabi.SizeofVertex != 32 || cabi.SizeofMeshDesc != 40 ||
		cabi.SizeofMaterialDesc != 32 || cabi.SizeofInstanceDesc != 88 || cabi.SizeofView3DDesc != 396 ||
		cabi.SizeofComponentView3DPick != 72 || cabi.SizeofComponentMediaBackend != 136 ||
		cabi.ComponentView3DPickMinSize != 72 || cabi.ComponentMediaBackendMinSize != 136 {
		t.Fatalf("3D/media struct sizes do not match the public C ABI")
	}
	if cabi.View3DVersionPacked != (1<<16) || cabi.View3DVersionMajor != 1 ||
		cabi.View3DVersionMinor != 0 || cabi.View3DVersionPatch != 0 {
		t.Fatalf("3D version constants = packed %#x %d.%d.%d", cabi.View3DVersionPacked,
			cabi.View3DVersionMajor, cabi.View3DVersionMinor, cabi.View3DVersionPatch)
	}
	if cabi.SizeofCanvasDesc != 328 || cabi.SizeofStyle != 320 {
		t.Fatalf("canvas/style sizes = %d/%d, want 328/320", cabi.SizeofCanvasDesc, cabi.SizeofStyle)
	}
	if wd := cabi.DefaultWindowDesc(); wd.StructSize != 96 || wd.Backdrop.StructSize != 28 ||
		wd.Backdrop.Flags != 0 || wd.Backdrop.FallbackColor != (cabi.Color{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("DefaultWindowDesc() = %+v, want 96-byte desc with default backdrop", wd)
	}
	if bd := cabi.DefaultWindowBackdropDesc(); bd.StructSize != cabi.SizeofWindowBackdropDesc ||
		bd.StructSize != 28 || bd.Flags != 0 || bd.FallbackColor != (cabi.Color{R: 0, G: 0, B: 0, A: 255}) {
		t.Fatalf("DefaultWindowBackdropDesc() = %+v, want 28-byte disabled desc", bd)
	}
	if cabi.SizeofWindowBackdropState != 28 || cabi.SizeofWindowMetrics != 64 ||
		cabi.SizeofInfo != 112 || cabi.SizeofWindowDesc != 96 {
		t.Fatalf("window backdrop record sizes = desc %d state %d metrics %d info %d, want 96/28/64/112",
			cabi.SizeofWindowDesc, cabi.SizeofWindowBackdropState, cabi.SizeofWindowMetrics, cabi.SizeofInfo)
	}
	if sd := cabi.DefaultSurfaceDesc(); sd.StructSize != 40 || sd.PresentMode != cabi.PresentModeDefault {
		t.Fatalf("DefaultSurfaceDesc() = %+v, want 40-byte default present mode", sd)
	}
}
