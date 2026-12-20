// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"math"
	"path/filepath"
	"testing"
	"unsafe"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

func TestTimingCapabilityConstantsAndStatsConversions(t *testing.T) {
	caps := []struct {
		name string
		got  uint32
		want uint32
	}{
		{"TimingCapLayout", TimingCapLayout, 1 << 0},
		{"TimingCapPaint", TimingCapPaint, 1 << 1},
		{"TimingCapCPURaster", TimingCapCPURaster, 1 << 2},
		{"TimingCapCPUEncode", TimingCapCPUEncode, 1 << 3},
		{"TimingCapCPUSubmit", TimingCapCPUSubmit, 1 << 4},
		{"TimingCapPresentWait", TimingCapPresentWait, 1 << 5},
		{"TimingCapGPUWait", TimingCapGPUWait, 1 << 6},
		{"TimingCapGPUTimestamp", TimingCapGPUTimestamp, 1 << 7},
	}
	for _, tc := range caps {
		if tc.got != tc.want {
			t.Fatalf("%s = %#x, want %#x", tc.name, tc.got, tc.want)
		}
	}
	if cabi.SizeofFrameStats != 152 || uint32(unsafe.Sizeof(cabi.FrameStats{})) != 152 {
		t.Fatalf("SizeofFrameStats = %d, want 152", cabi.SizeofFrameStats)
	}
	if cabi.SizeofPresentStats != 336 || uint32(unsafe.Sizeof(cabi.PresentStats{})) != 336 {
		t.Fatalf("SizeofPresentStats = %d, want 336", cabi.SizeofPresentStats)
	}

	frameRaw := cabi.FrameStats{
		StructSize:         cabi.SizeofFrameStats,
		FrameIndex:         1,
		LayoutUS:           2,
		PaintUS:            3,
		RasterUS:           4,
		UploadUS:           5,
		CompositeUS:        6,
		DirtyRects:         7,
		DrawCalls:          8,
		Instances:          9,
		Triangles:          10,
		Skipped:            1,
		TileCount:          11,
		TileRasterized:     12,
		TileCacheHits:      13,
		TileCacheMisses:    14,
		TileDrawCalls:      15,
		EncodeUS:           16,
		SubmitUS:           17,
		PresentWaitUS:      18,
		GPUWaitUS:          19,
		GPUUS:              20,
		TimingCapabilities: TimingCapLayout | TimingCapPaint,
		GPUTimingValid:     1,
		CommandAcquireUS:   21,
		PresentTileBlits:   22,
		FrameTargetReused:  1,
		GPUDrawCalls:       23,
		GlyphAtlasDraws:    24,
		GlyphAtlasGlyphs:   25,
		GlyphPathDraws:     26,
		LayerCacheHits:     27,
		LayerCacheMisses:   28,
		LayerCacheEntries:  29,
		LayerCacheBytes:    30,
	}
	frameWant := FrameStats{
		FrameIndex:         1,
		LayoutUS:           2,
		PaintUS:            3,
		RasterUS:           4,
		UploadUS:           5,
		CompositeUS:        6,
		DirtyRects:         7,
		DrawCalls:          8,
		Instances:          9,
		Triangles:          10,
		Skipped:            true,
		TileCount:          11,
		TileRasterized:     12,
		TileCacheHits:      13,
		TileCacheMisses:    14,
		TileDrawCalls:      15,
		EncodeUS:           16,
		SubmitUS:           17,
		PresentWaitUS:      18,
		GPUWaitUS:          19,
		GPUUS:              20,
		TimingCapabilities: TimingCapLayout | TimingCapPaint,
		GPUTimingValid:     true,
		CommandAcquireUS:   21,
		PresentTileBlits:   22,
		FrameTargetReused:  true,
		GPUDrawCalls:       23,
		GlyphAtlasDraws:    24,
		GlyphAtlasGlyphs:   25,
		GlyphPathDraws:     26,
		LayerCacheHits:     27,
		LayerCacheMisses:   28,
		LayerCacheEntries:  29,
		LayerCacheBytes:    30,
	}
	if got := frameStatsFromC(frameRaw); got != frameWant {
		t.Fatalf("frameStatsFromC = %+v, want %+v", got, frameWant)
	}

	presentRaw := cabi.PresentStats{
		StructSize:                 cabi.SizeofPresentStats,
		PresentAttempts:            1,
		PresentFrames:              2,
		PresentAcquires:            3,
		PresentWaits:               4,
		PresentSubmits:             5,
		PresentReadbacks:           6,
		PresentDownloads:           7,
		GPUSubmits:                 8,
		GPUReadbacks:               9,
		GPUDownloads:               10,
		FrameCacheHits:             11,
		FrameCacheMisses:           12,
		DeviceLostCount:            13,
		DamagePixels:               14,
		RenderedPixels:             15,
		GPUMemoryBytes:             16,
		TileCacheBytes:             17,
		TileCacheCapacityBytes:     18,
		GPUIdleWaits:               19,
		TilePresents:               20,
		SoftwarePresents:           21,
		PresentMode:                uint32(PresentModeImmediate),
		FramesInFlightLimit:        22,
		PresentConfigures:          23,
		PacingSleeps:               24,
		PacingSleepUS:              25,
		PresentEncodeUS:            26,
		PresentSubmitUS:            27,
		PresentWaitUS:              28,
		PresentGPUWaitUS:           29,
		TimingCapabilities:         TimingCapPresentWait,
		PresentCommandAcquireUS:    30,
		PresentTileBlits:           31,
		PresentFullframePresents:   32,
		FrameTargetAllocations:     33,
		FrameTargetReuses:          34,
		PresentEncodeMaxUS:         35,
		PresentSubmitMaxUS:         36,
		PresentWaitMaxUS:           37,
		PresentCommandAcquireMaxUS: 38,
		StreamBufferAllocations:    39,
		StreamBufferReuses:         40,
		TransientTargetAllocations: 41,
		TransientTargetReuses:      42,
		PathGeometryCacheHits:      43,
		PathGeometryCacheMisses:    44,
		GlyphAtlasUploads:          45,
		GlyphAtlasFallbacks:        46,
		GlyphAtlasBytes:            47,
		GlyphAtlasPages:            48,
		GlyphAtlasEntries:          49,
		LayerCacheHits:             50,
		LayerCacheMisses:           51,
		LayerCacheEvictions:        52,
		LayerCacheBytes:            53,
		LayerCacheEntries:          54,
	}
	presentWant := PresentStats{
		PresentAttempts:            1,
		PresentFrames:              2,
		PresentAcquires:            3,
		PresentWaits:               4,
		PresentSubmits:             5,
		PresentReadbacks:           6,
		PresentDownloads:           7,
		GPUSubmits:                 8,
		GPUReadbacks:               9,
		GPUDownloads:               10,
		FrameCacheHits:             11,
		FrameCacheMisses:           12,
		DeviceLostCount:            13,
		DamagePixels:               14,
		RenderedPixels:             15,
		GPUMemoryBytes:             16,
		TileCacheBytes:             17,
		TileCacheCapacityBytes:     18,
		GPUIdleWaits:               19,
		TilePresents:               20,
		SoftwarePresents:           21,
		PresentMode:                PresentModeImmediate,
		FramesInFlightLimit:        22,
		PresentConfigures:          23,
		PacingSleeps:               24,
		PacingSleepUS:              25,
		PresentEncodeUS:            26,
		PresentSubmitUS:            27,
		PresentWaitUS:              28,
		PresentGPUWaitUS:           29,
		TimingCapabilities:         TimingCapPresentWait,
		PresentCommandAcquireUS:    30,
		PresentTileBlits:           31,
		PresentFullframePresents:   32,
		FrameTargetAllocations:     33,
		FrameTargetReuses:          34,
		PresentEncodeMaxUS:         35,
		PresentSubmitMaxUS:         36,
		PresentWaitMaxUS:           37,
		PresentCommandAcquireMaxUS: 38,
		StreamBufferAllocations:    39,
		StreamBufferReuses:         40,
		TransientTargetAllocations: 41,
		TransientTargetReuses:      42,
		PathGeometryCacheHits:      43,
		PathGeometryCacheMisses:    44,
		GlyphAtlasUploads:          45,
		GlyphAtlasFallbacks:        46,
		GlyphAtlasBytes:            47,
		GlyphAtlasPages:            48,
		GlyphAtlasEntries:          49,
		LayerCacheHits:             50,
		LayerCacheMisses:           51,
		LayerCacheEvictions:        52,
		LayerCacheBytes:            53,
		LayerCacheEntries:          54,
	}
	if got := presentStatsFromC(presentRaw); got != presentWant {
		t.Fatalf("presentStatsFromC = %+v, want %+v", got, presentWant)
	}
}

func TestCopyDamageRectsQueryConvention(t *testing.T) {
	t.Run("empty", func(t *testing.T) {
		calls := 0
		got := copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			calls++
			if out != nil || capacity != 0 {
				t.Fatalf("query call = out %p cap %d, want nil/0", out, capacity)
			}
			return 0
		})
		if got != nil || calls != 1 {
			t.Fatalf("copyDamageRects empty = %v calls=%d, want nil/1", got, calls)
		}
	})

	t.Run("copy", func(t *testing.T) {
		calls := 0
		got := copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			calls++
			if calls == 1 {
				if out != nil || capacity != 0 {
					t.Fatalf("count query = out %p cap %d", out, capacity)
				}
				return 2
			}
			if out == nil || capacity != 2 {
				t.Fatalf("copy query = out %p cap %d, want 2", out, capacity)
			}
			rects := unsafe.Slice(out, capacity)
			rects[0] = cabi.Rect{X: 1, Y: 2, W: 3, H: 4}
			rects[1] = cabi.Rect{X: 5, Y: 6, W: 7, H: 8}
			return 2
		})
		want := []Rect{{X: 1, Y: 2, W: 3, H: 4}, {X: 5, Y: 6, W: 7, H: 8}}
		if calls != 2 || len(got) != len(want) {
			t.Fatalf("copyDamageRects calls=%d got=%v", calls, got)
		}
		for i := range want {
			if got[i] != want[i] {
				t.Fatalf("rect %d = %+v, want %+v", i, got[i], want[i])
			}
		}
	})

	t.Run("capacity growth retries", func(t *testing.T) {
		calls := 0
		got := copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			calls++
			switch calls {
			case 1:
				return 2
			case 2:
				if capacity != 2 {
					t.Fatalf("second query capacity = %d, want 2", capacity)
				}
				rects := unsafe.Slice(out, capacity)
				rects[0] = cabi.Rect{X: 1, W: 1, H: 1}
				rects[1] = cabi.Rect{X: 2, W: 1, H: 1}
				return 3
			default:
				if capacity != 3 {
					t.Fatalf("third query capacity = %d, want 3", capacity)
				}
				rects := unsafe.Slice(out, capacity)
				rects[0] = cabi.Rect{X: 1, W: 1, H: 1}
				rects[1] = cabi.Rect{X: 2, W: 1, H: 1}
				rects[2] = cabi.Rect{X: 3, W: 1, H: 1}
				return 3
			}
		})
		if calls != 3 || len(got) != 3 || got[2].X != 3 {
			t.Fatalf("growth copyDamageRects calls=%d got=%v, want 3 rects capping at x=3", calls, got)
		}
	})

	t.Run("count shrink and empty retry", func(t *testing.T) {
		calls := 0
		got := copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			calls++
			if calls == 1 {
				return 5
			}
			unsafe.Slice(out, capacity)[0] = cabi.Rect{X: 9, W: 2, H: 2}
			return 1
		})
		if calls != 2 || len(got) != 1 || got[0] != (Rect{X: 9, W: 2, H: 2}) {
			t.Fatalf("shrink copyDamageRects calls=%d got=%v", calls, got)
		}
		calls = 0
		got = copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			calls++
			if calls == 1 {
				return 4
			}
			return 0
		})
		if calls != 2 || got != nil {
			t.Fatalf("zero retry copyDamageRects calls=%d got=%v, want nil", calls, got)
		}
	})
}

func TestHeadlessStatsDamageRectsAndHitTest(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)

	// Fresh contexts report zeroed stats and no damage rectangles.
	if stats, err := app.FrameStats(); err != nil || stats != (FrameStats{}) {
		t.Fatalf("initial App.FrameStats = %+v, err=%v", stats, err)
	}
	if stats, err := win.FrameStats(); err != nil || stats != (FrameStats{}) {
		t.Fatalf("initial Window.FrameStats = %+v, err=%v", stats, err)
	}
	if stats, err := app.PresentStats(); err != nil || stats != (PresentStats{}) {
		t.Fatalf("initial App.PresentStats = %+v, err=%v", stats, err)
	}
	if stats, err := win.PresentStats(); err != nil || stats != (PresentStats{}) {
		t.Fatalf("initial Window.PresentStats = %+v, err=%v", stats, err)
	}
	if rects, err := app.DamageRects(); err != nil || len(rects) != 0 {
		t.Fatalf("initial App.DamageRects = %v, err=%v", rects, err)
	}
	if rects, err := win.DamageRects(); err != nil || len(rects) != 0 {
		t.Fatalf("initial Window.DamageRects = %v, err=%v", rects, err)
	}

	root := win.Root()
	box := NewContainer(root, NewStyle().Width(220).Height(120).Background(RGB(220, 230, 240)))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	if err := box.SetDebugName("stats.box"); err != nil {
		t.Fatalf("SetDebugName: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}

	stats, err := win.FrameStats()
	if err != nil {
		t.Fatalf("Window.FrameStats: %v", err)
	}
	if stats.FrameIndex == 0 {
		t.Fatal("Window.FrameStats FrameIndex = 0 after commit")
	}
	if stats.TimingCapabilities&TimingCapLayout == 0 || stats.TimingCapabilities&TimingCapPaint == 0 {
		t.Fatalf("FrameStats timing capabilities = %#x, want layout and paint", stats.TimingCapabilities)
	}
	if stats.Skipped || stats.GPUTimingValid || stats.GPUUS != 0 {
		t.Fatalf("unexpected skipped/GPU timing stats: %+v", stats)
	}
	appStats, err := app.FrameStats()
	if err != nil {
		t.Fatalf("App.FrameStats: %v", err)
	}
	if appStats != stats {
		t.Fatalf("headless App.FrameStats = %+v, want Window.FrameStats %+v", appStats, stats)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("second Commit: %v", err)
	}
	nextStats, err := win.FrameStats()
	if err != nil {
		t.Fatalf("Window.FrameStats after second commit: %v", err)
	}
	if nextStats.FrameIndex != stats.FrameIndex+1 {
		t.Fatalf("FrameIndex after second commit = %d, want %d", nextStats.FrameIndex, stats.FrameIndex+1)
	}

	// Damage rectangles are produced by software rasterization (capture on a
	// headless scene) and copied into fresh Go slices.
	if rects, err := win.DamageRects(); err != nil || len(rects) != 0 {
		t.Fatalf("DamageRects before rasterization = %v, err=%v; want empty", rects, err)
	}
	if err := win.CaptureBMP(filepath.Join(t.TempDir(), "stats.bmp")); err != nil {
		t.Fatalf("CaptureBMP: %v", err)
	}
	rects, err := win.DamageRects()
	if err != nil {
		t.Fatalf("Window.DamageRects: %v", err)
	}
	if len(rects) == 0 {
		t.Fatal("Window.DamageRects = empty after CaptureBMP")
	}
	for i, rect := range rects {
		if math.IsNaN(float64(rect.X)) || math.IsNaN(float64(rect.Y)) ||
			math.IsNaN(float64(rect.W)) || math.IsNaN(float64(rect.H)) ||
			math.IsInf(float64(rect.X), 0) || math.IsInf(float64(rect.Y), 0) ||
			math.IsInf(float64(rect.W), 0) || math.IsInf(float64(rect.H), 0) ||
			rect.W < 0 || rect.H < 0 || rect.X < 0 || rect.Y < 0 ||
			rect.X+rect.W > 800+0.5 || rect.Y+rect.H > 600+0.5 {
			t.Fatalf("damage rect %d = %+v is outside the 800x600 scene", i, rect)
		}
	}
	appRects, err := app.DamageRects()
	if err != nil {
		t.Fatalf("App.DamageRects: %v", err)
	}
	if len(appRects) != len(rects) {
		t.Fatalf("App.DamageRects len = %d, want %d", len(appRects), len(rects))
	}
	for i := range rects {
		if appRects[i] != rects[i] {
			t.Fatalf("App.DamageRects[%d] = %+v, want %+v", i, appRects[i], rects[i])
		}
	}
	// Returned slices are fresh copies: mutating one does not touch native state.
	originalFirst := rects[0]
	rects[0].X += 777
	again, err := win.DamageRects()
	if err != nil {
		t.Fatalf("Window.DamageRects second call: %v", err)
	}
	if len(again) != len(rects) || again[0] != originalFirst {
		t.Fatalf("DamageRects after mutating returned slice = %v, want first rect %+v", again, originalFirst)
	}

	// Raw hit test returns wrapped live nodes or (nil, nil) for a miss. The raw
	// query is read-only and does not perform input/hover state changes.
	layout, err := box.Layout()
	if err != nil {
		t.Fatalf("box.Layout: %v", err)
	}
	hit, err := win.HitTest(layout.X+layout.W/2, layout.Y+layout.H/2)
	if err != nil {
		t.Fatalf("Window.HitTest: %v", err)
	}
	if hit == nil || !hit.Valid() {
		t.Fatalf("Window.HitTest center = %v, want live element wrapper", hit)
	}
	if hit.Handle() != box.Handle() || hit.TypeID() != cabi.TypeContainer {
		t.Fatalf("Window.HitTest center handle/type = %d/%d, want %d/%d",
			hit.Handle(), hit.TypeID(), box.Handle(), cabi.TypeContainer)
	}
	if miss, err := win.HitTest(5000, 5000); err != nil || miss != nil {
		t.Fatalf("Window.HitTest miss = %v, err=%v; want nil, nil", miss, err)
	}
	requireErrorStatusOp(t, func() error {
		_, err := win.HitTest(float32(math.NaN()), 10)
		return err
	}(), StatusInvalidArgument, "Window.HitTest")
	requireErrorStatusOp(t, func() error {
		_, err := win.HitTest(10, float32(math.Inf(1)))
		return err
	}(), StatusInvalidArgument, "Window.HitTest")

	// Closed window wrappers report structured invalid-handle errors.
	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if _, err := win.FrameStats(); err == nil {
		t.Fatal("closed Window.FrameStats should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.FrameStats")
	}
	if _, err := win.PresentStats(); err == nil {
		t.Fatal("closed Window.PresentStats should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.PresentStats")
	}
	if _, err := win.DamageRects(); err == nil {
		t.Fatal("closed Window.DamageRects should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.DamageRects")
	}
	if _, err := win.HitTest(1, 1); err == nil {
		t.Fatal("closed Window.HitTest should fail")
	} else {
		requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.HitTest")
	}
	// The App context remains usable after closing its headless window.
	if _, err := app.FrameStats(); err != nil {
		t.Fatalf("App.FrameStats after Window.Close: %v", err)
	}
	if _, err := app.PresentStats(); err != nil {
		t.Fatalf("App.PresentStats after Window.Close: %v", err)
	}
	if _, err := app.DamageRects(); err != nil {
		t.Fatalf("App.DamageRects after Window.Close: %v", err)
	}
}

func TestAppAndWindowObservabilityInvalidHandles(t *testing.T) {
	checkApp := func(app *App) {
		t.Helper()
		if _, err := app.FrameStats(); err == nil {
			t.Fatal("App.FrameStats should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.FrameStats")
		}
		if _, err := app.PresentStats(); err == nil {
			t.Fatal("App.PresentStats should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.PresentStats")
		}
		if _, err := app.DamageRects(); err == nil {
			t.Fatal("App.DamageRects should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.DamageRects")
		}
		if _, err := app.ClipboardReadText(); err == nil {
			t.Fatal("App.ClipboardReadText should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.ClipboardReadText")
		}
		if err := app.ClipboardWriteText("x"); err == nil {
			t.Fatal("App.ClipboardWriteText should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "App.ClipboardWriteText")
		}
		if app.WindowCount() != 0 {
			t.Fatalf("invalid App.WindowCount = %d, want 0", app.WindowCount())
		}
		if app.Windows() != nil {
			t.Fatalf("invalid App.Windows = %v, want nil", app.Windows())
		}
	}
	checkWindow := func(win *Window) {
		t.Helper()
		if _, err := win.FrameStats(); err == nil {
			t.Fatal("Window.FrameStats should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.FrameStats")
		}
		if _, err := win.PresentStats(); err == nil {
			t.Fatal("Window.PresentStats should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.PresentStats")
		}
		if _, err := win.DamageRects(); err == nil {
			t.Fatal("Window.DamageRects should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.DamageRects")
		}
		if _, err := win.HitTest(1, 1); err == nil {
			t.Fatal("Window.HitTest should fail")
		} else {
			requireErrorStatusOp(t, err, StatusInvalidHandle, "Window.HitTest")
		}
	}

	var nilApp *App
	var nilWindow *Window
	checkApp(nilApp)
	checkWindow(nilWindow)

	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	if err := app.ClipboardWriteText("x"); err == nil {
		t.Fatal("headless App.ClipboardWriteText should fail")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.ClipboardWriteText")
	}
	if err := win.Close(); err != nil {
		t.Fatalf("Close: %v", err)
	}
	checkWindow(win)
	app.Close()
	checkApp(app)
	checkWindow(win)
}

func TestStatsAndHitTestWrongThread(t *testing.T) {
	app := newHeadlessTestApp(t)
	win := newHeadlessTestWindow(t, app)
	run := func(fn func() error) error {
		ch := make(chan error, 1)
		go func() { ch <- fn() }()
		return <-ch
	}
	checks := []struct {
		op   string
		call func() error
	}{
		{"App.FrameStats", func() error { _, err := app.FrameStats(); return err }},
		{"App.PresentStats", func() error { _, err := app.PresentStats(); return err }},
		{"App.DamageRects", func() error { _, err := app.DamageRects(); return err }},
		{"App.ClipboardReadText", func() error { _, err := app.ClipboardReadText(); return err }},
		{"App.ClipboardWriteText", func() error { return app.ClipboardWriteText("x") }},
		{"Window.FrameStats", func() error { _, err := win.FrameStats(); return err }},
		{"Window.PresentStats", func() error { _, err := win.PresentStats(); return err }},
		{"Window.DamageRects", func() error { _, err := win.DamageRects(); return err }},
		{"Window.HitTest", func() error { _, err := win.HitTest(1, 1); return err }},
	}
	for _, check := range checks {
		if err := run(check.call); err == nil {
			t.Fatalf("%s off-owner-thread should fail", check.op)
		} else {
			requireErrorStatusOp(t, err, StatusWrongThread, check.op)
		}
	}
}

func TestHeadlessWindowEnumeration(t *testing.T) {
	app := newHeadlessTestApp(t)
	if count := app.WindowCount(); count != 0 {
		t.Fatalf("initial WindowCount = %d, want 0", count)
	}
	if windows := app.Windows(); windows != nil {
		t.Fatalf("initial Windows = %v, want nil", windows)
	}
	w1 := newHeadlessTestWindow(t, app)
	w2 := newHeadlessTestWindow(t, app)
	if count := app.WindowCount(); count != 2 {
		t.Fatalf("WindowCount = %d, want 2", count)
	}
	windows := app.Windows()
	if len(windows) != 2 || windows[0] != w1 || windows[1] != w2 {
		t.Fatalf("Windows = %v, want [%p %p]", windows, w1, w2)
	}
	// Returned slices are fresh copies of the wrapper list.
	windows[0] = nil
	if again := app.Windows(); len(again) != 2 || again[0] != w1 || again[1] != w2 {
		t.Fatalf("Windows after mutating returned slice = %v", again)
	}
	if err := w1.Close(); err != nil {
		t.Fatalf("Close w1: %v", err)
	}
	if count := app.WindowCount(); count != 1 {
		t.Fatalf("WindowCount after closing w1 = %d, want 1", count)
	}
	if windows := app.Windows(); len(windows) != 1 || windows[0] != w2 {
		t.Fatalf("Windows after closing w1 = %v, want [%p]", windows, w2)
	}
	if err := w2.Close(); err != nil {
		t.Fatalf("Close w2: %v", err)
	}
	if count := app.WindowCount(); count != 0 || app.Windows() != nil {
		t.Fatalf("after closing all windows: count=%d windows=%v", count, app.Windows())
	}
	app.Close()
	if count := app.WindowCount(); count != 0 || app.Windows() != nil {
		t.Fatalf("closed App: count=%d windows=%v", count, app.Windows())
	}
}

func TestNativeWindowStatsPresentDamageEnumerationAndHitTest(t *testing.T) {
	resetFakeControlState()
	app := newFakeControlApp(t, testControlPlatformID, AppOptions{Width: 400, Height: 300})
	if count := app.WindowCount(); count != 0 || app.Windows() != nil {
		t.Fatalf("initial native app: count=%d windows=%v", count, app.Windows())
	}
	// The fake control platform has no clipboard route.
	if _, err := app.ClipboardReadText(); err == nil {
		t.Fatal("native adapter without clipboard should fail read")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.ClipboardReadText")
	}
	if err := app.ClipboardWriteText("x"); err == nil {
		t.Fatal("native adapter without clipboard should fail write")
	} else {
		requireErrorStatusOp(t, err, StatusUnsupported, "App.ClipboardWriteText")
	}

	primary := newFakeControlWindow(t, app, WindowOptions{Title: "primary", Width: 400, Height: 300})
	secondary := newFakeControlWindow(t, app, WindowOptions{Title: "secondary", Width: 200, Height: 150})
	third := newFakeControlWindow(t, app, WindowOptions{Title: "third", Width: 200, Height: 150})
	if count := app.WindowCount(); count != 3 {
		t.Fatalf("WindowCount = %d, want 3", count)
	}
	windows := app.Windows()
	if len(windows) != 3 || windows[0] != primary || windows[1] != secondary || windows[2] != third {
		t.Fatalf("Windows = %v, want primary/secondary/third wrappers", windows)
	}
	if err := secondary.Close(); err != nil {
		t.Fatalf("Close secondary: %v", err)
	}
	if count := app.WindowCount(); count != 2 {
		t.Fatalf("WindowCount after closing secondary = %d, want 2", count)
	}
	if windows := app.Windows(); len(windows) != 2 || windows[0] != primary || windows[1] != third {
		t.Fatalf("Windows after closing secondary = %v, want primary/third", windows)
	}

	// Primary windows reuse the application scene; additional windows own a
	// window-scoped scene. Bindings must preserve that distinction.
	box := NewContainer(primary.Root(), NewStyle().Width(180).Height(90).Background(RGB(210, 220, 230)))
	if box.Err() != nil {
		t.Fatalf("NewContainer: %v", box.Err())
	}
	if err := primary.Commit(true); err != nil {
		t.Fatalf("primary Commit 1: %v", err)
	}
	if err := primary.Commit(true); err != nil {
		t.Fatalf("primary Commit 2: %v", err)
	}
	primaryStats, err := primary.FrameStats()
	if err != nil {
		t.Fatalf("primary FrameStats: %v", err)
	}
	if primaryStats.FrameIndex < 2 || primaryStats.TimingCapabilities&(TimingCapLayout|TimingCapPaint) == 0 {
		t.Fatalf("primary FrameStats = %+v, want frame >= 2 with layout/paint caps", primaryStats)
	}
	appStats, err := app.FrameStats()
	if err != nil {
		t.Fatalf("App.FrameStats: %v", err)
	}
	if appStats != primaryStats {
		t.Fatalf("primary App.FrameStats = %+v, want primary window stats %+v", appStats, primaryStats)
	}
	thirdBox := NewContainer(third.Root(), NewStyle().Width(120).Height(60).Background(RGB(230, 220, 210)))
	if thirdBox.Err() != nil {
		t.Fatalf("third NewContainer: %v", thirdBox.Err())
	}
	if err := third.Commit(true); err != nil {
		t.Fatalf("third Commit: %v", err)
	}
	thirdStats, err := third.FrameStats()
	if err != nil {
		t.Fatalf("third FrameStats: %v", err)
	}
	if thirdStats.FrameIndex == 0 || thirdStats.FrameIndex >= primaryStats.FrameIndex {
		t.Fatalf("third FrameStats frame = %d, want nonzero and independent of primary %d",
			thirdStats.FrameIndex, primaryStats.FrameIndex)
	}
	primaryAfter, err := primary.FrameStats()
	if err != nil || primaryAfter != primaryStats {
		t.Fatalf("primary FrameStats after secondary commit = %+v, err=%v; want %+v", primaryAfter, err, primaryStats)
	}

	// Header hit test on the primary scene and a secondary window-scoped scene.
	layout, err := box.Layout()
	if err != nil {
		t.Fatalf("box.Layout: %v", err)
	}
	hit, err := primary.HitTest(layout.X+layout.W/2, layout.Y+layout.H/2)
	if err != nil {
		t.Fatalf("primary HitTest: %v", err)
	}
	if hit == nil || !hit.Valid() || hit.Handle() != box.Handle() {
		t.Fatalf("primary HitTest = %v, want box handle %d", hit, box.Handle())
	}
	thirdLayout, err := thirdBox.Layout()
	if err != nil {
		t.Fatalf("thirdBox.Layout: %v", err)
	}
	thirdHit, err := third.HitTest(thirdLayout.X+thirdLayout.W/2, thirdLayout.Y+thirdLayout.H/2)
	if err != nil {
		t.Fatalf("third HitTest: %v", err)
	}
	if thirdHit == nil || !thirdHit.Valid() || thirdHit.Handle() != thirdBox.Handle() {
		t.Fatalf("third HitTest = %v, want thirdBox handle %d", thirdHit, thirdBox.Handle())
	}
	if miss, err := third.HitTest(1000, 1000); err != nil || miss != nil {
		t.Fatalf("third HitTest miss = %v, err=%v; want nil, nil", miss, err)
	}

	// Cumulative present stats stay per scene; the software present path keeps
	// production readbacks/downloads at zero.
	beforePresent, err := primary.PresentStats()
	if err != nil {
		t.Fatalf("primary PresentStats before present: %v", err)
	}
	if beforePresent != (PresentStats{}) {
		t.Fatalf("primary PresentStats before present = %+v, want zero", beforePresent)
	}
	if err := primary.Present(); err != nil {
		t.Fatalf("primary Present: %v", err)
	}
	afterPresent, err := primary.PresentStats()
	if err != nil {
		t.Fatalf("primary PresentStats after present: %v", err)
	}
	if afterPresent.PresentAttempts <= beforePresent.PresentAttempts ||
		afterPresent.PresentFrames == 0 || afterPresent.SoftwarePresents == 0 {
		t.Fatalf("primary PresentStats after present = %+v", afterPresent)
	}
	if afterPresent.PresentReadbacks != 0 || afterPresent.PresentDownloads != 0 ||
		afterPresent.GPUSubmits != 0 || afterPresent.PresentMode != PresentModeDefault {
		t.Fatalf("primary PresentStats production invariants = %+v", afterPresent)
	}
	appPresent, err := app.PresentStats()
	if err != nil {
		t.Fatalf("App.PresentStats: %v", err)
	}
	if appPresent != afterPresent {
		t.Fatalf("App.PresentStats = %+v, want primary window stats %+v", appPresent, afterPresent)
	}
	thirdPresentBefore, err := third.PresentStats()
	if err != nil {
		t.Fatalf("third PresentStats before present: %v", err)
	}
	if err := third.Present(); err != nil {
		t.Fatalf("third Present: %v", err)
	}
	thirdPresent, err := third.PresentStats()
	if err != nil {
		t.Fatalf("third PresentStats after present: %v", err)
	}
	if thirdPresent.PresentAttempts != thirdPresentBefore.PresentAttempts+1 {
		t.Fatalf("third PresentStats attempts = %d, want %d", thirdPresent.PresentAttempts, thirdPresentBefore.PresentAttempts+1)
	}
	primaryPresentAgain, err := primary.PresentStats()
	if err != nil || primaryPresentAgain != afterPresent {
		t.Fatalf("primary PresentStats after third present = %+v, err=%v; want %+v",
			primaryPresentAgain, err, afterPresent)
	}

	// Damage rectangles are window-scene scoped and copied into Go slices.
	primaryRects, err := primary.DamageRects()
	if err != nil {
		t.Fatalf("primary DamageRects: %v", err)
	}
	if len(primaryRects) == 0 {
		t.Fatal("primary DamageRects = empty after present")
	}
	appRects, err := app.DamageRects()
	if err != nil || len(appRects) != len(primaryRects) {
		t.Fatalf("App.DamageRects = %v, err=%v; want %d rects", appRects, err, len(primaryRects))
	}
	for i := range primaryRects {
		if appRects[i] != primaryRects[i] {
			t.Fatalf("App.DamageRects[%d] = %+v, want %+v", i, appRects[i], primaryRects[i])
		}
	}
	thirdRects, err := third.DamageRects()
	if err != nil {
		t.Fatalf("third DamageRects: %v", err)
	}
	if len(thirdRects) == 0 {
		t.Fatal("third DamageRects = empty after present")
	}
	primaryRectsAgain, err := primary.DamageRects()
	if err != nil || len(primaryRectsAgain) != len(primaryRects) || primaryRectsAgain[0] != primaryRects[0] {
		t.Fatalf("primary DamageRects changed after third present: %v, err=%v", primaryRectsAgain, err)
	}

	if err := third.Close(); err != nil {
		t.Fatalf("Close third: %v", err)
	}
	if count := app.WindowCount(); count != 1 || len(app.Windows()) != 1 || app.Windows()[0] != primary {
		t.Fatalf("after closing third: count=%d windows=%v", count, app.Windows())
	}
	if err := primary.Close(); err != nil {
		t.Fatalf("Close primary: %v", err)
	}
	if count := app.WindowCount(); count != 0 || app.Windows() != nil {
		t.Fatalf("after closing all native windows: count=%d windows=%v", count, app.Windows())
	}
}
