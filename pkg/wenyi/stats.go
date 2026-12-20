// SPDX-License-Identifier: Apache-2.0

package wenyi

import (
	"runtime"

	"github.com/dingtongbin/go-wenyi/internal/cabi"
)

// Stage-timing capability bits reported by FrameStats.TimingCapabilities and
// PresentStats.TimingCapabilities (WY_TIMING_CAP_*). A clear bit means the
// stage was not measured on the active path; it is not a zero-duration
// measurement. Consumers must check the matching bit before treating a timing
// field as evidence.
const (
	TimingCapLayout       uint32 = cabi.TimingCapLayout
	TimingCapPaint        uint32 = cabi.TimingCapPaint
	TimingCapCPURaster    uint32 = cabi.TimingCapCPURaster
	TimingCapCPUEncode    uint32 = cabi.TimingCapCPUEncode
	TimingCapCPUSubmit    uint32 = cabi.TimingCapCPUSubmit
	TimingCapPresentWait  uint32 = cabi.TimingCapPresentWait
	TimingCapGPUWait      uint32 = cabi.TimingCapGPUWait
	TimingCapGPUTimestamp uint32 = cabi.TimingCapGPUTimestamp
)

// FrameStats mirrors wy_frame_stats, the stage and paint evidence for the last
// committed frame. LayoutUS and PaintUS are always CPU commit time. RasterUS is
// CPU rasterization time for the software backend and 0 on the GPU path.
// EncodeUS, SubmitUS and GPUWaitUS are CPU time in those stages; PresentWaitUS
// is blocking display/acquire wait and is never included in the other stages.
// GPUUS is a GPU timestamp duration only when GPUTimingValid is true and may
// overlap the CPU stages. TimingCapabilities is the WY_TIMING_CAP_* mask for
// this frame.
type FrameStats struct {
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
	Skipped            bool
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
	GPUTimingValid     bool
	CommandAcquireUS   uint32
	PresentTileBlits   uint32
	FrameTargetReused  bool
	GPUDrawCalls       uint32
	GlyphAtlasDraws    uint32
	GlyphAtlasGlyphs   uint32
	GlyphPathDraws     uint32
	LayerCacheHits     uint32
	LayerCacheMisses   uint32
	LayerCacheEntries  uint32
	LayerCacheBytes    uint64
}

func frameStatsFromC(raw cabi.FrameStats) FrameStats {
	return FrameStats{
		FrameIndex:         raw.FrameIndex,
		LayoutUS:           raw.LayoutUS,
		PaintUS:            raw.PaintUS,
		RasterUS:           raw.RasterUS,
		UploadUS:           raw.UploadUS,
		CompositeUS:        raw.CompositeUS,
		DirtyRects:         raw.DirtyRects,
		DrawCalls:          raw.DrawCalls,
		Instances:          raw.Instances,
		Triangles:          raw.Triangles,
		Skipped:            raw.Skipped != 0,
		TileCount:          raw.TileCount,
		TileRasterized:     raw.TileRasterized,
		TileCacheHits:      raw.TileCacheHits,
		TileCacheMisses:    raw.TileCacheMisses,
		TileDrawCalls:      raw.TileDrawCalls,
		EncodeUS:           raw.EncodeUS,
		SubmitUS:           raw.SubmitUS,
		PresentWaitUS:      raw.PresentWaitUS,
		GPUWaitUS:          raw.GPUWaitUS,
		GPUUS:              raw.GPUUS,
		TimingCapabilities: raw.TimingCapabilities,
		GPUTimingValid:     raw.GPUTimingValid != 0,
		CommandAcquireUS:   raw.CommandAcquireUS,
		PresentTileBlits:   raw.PresentTileBlits,
		FrameTargetReused:  raw.FrameTargetReused != 0,
		GPUDrawCalls:       raw.GPUDrawCalls,
		GlyphAtlasDraws:    raw.GlyphAtlasDraws,
		GlyphAtlasGlyphs:   raw.GlyphAtlasGlyphs,
		GlyphPathDraws:     raw.GlyphPathDraws,
		LayerCacheHits:     raw.LayerCacheHits,
		LayerCacheMisses:   raw.LayerCacheMisses,
		LayerCacheEntries:  raw.LayerCacheEntries,
		LayerCacheBytes:    raw.LayerCacheBytes,
	}
}

// PresentStats mirrors wy_present_stats, the cumulative presentation and
// GPU-execution counters for the context lifetime. Production present paths
// keep PresentReadbacks and PresentDownloads at zero; capture/readback counters
// cover the explicit diagnostic path. PresentMode is the negotiated
// wy_present_mode of the last successful present. PacingSleepUS,
// PresentEncodeUS, PresentSubmitUS, PresentWaitUS, PresentGPUWaitUS and
// PresentCommandAcquireUS are cumulative CPU timings; the MaxUS fields record
// the largest single-present stage values.
type PresentStats struct {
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
	PresentMode                PresentMode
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

func presentStatsFromC(raw cabi.PresentStats) PresentStats {
	return PresentStats{
		PresentAttempts:            raw.PresentAttempts,
		PresentFrames:              raw.PresentFrames,
		PresentAcquires:            raw.PresentAcquires,
		PresentWaits:               raw.PresentWaits,
		PresentSubmits:             raw.PresentSubmits,
		PresentReadbacks:           raw.PresentReadbacks,
		PresentDownloads:           raw.PresentDownloads,
		GPUSubmits:                 raw.GPUSubmits,
		GPUReadbacks:               raw.GPUReadbacks,
		GPUDownloads:               raw.GPUDownloads,
		FrameCacheHits:             raw.FrameCacheHits,
		FrameCacheMisses:           raw.FrameCacheMisses,
		DeviceLostCount:            raw.DeviceLostCount,
		DamagePixels:               raw.DamagePixels,
		RenderedPixels:             raw.RenderedPixels,
		GPUMemoryBytes:             raw.GPUMemoryBytes,
		TileCacheBytes:             raw.TileCacheBytes,
		TileCacheCapacityBytes:     raw.TileCacheCapacityBytes,
		GPUIdleWaits:               raw.GPUIdleWaits,
		TilePresents:               raw.TilePresents,
		SoftwarePresents:           raw.SoftwarePresents,
		PresentMode:                PresentMode(raw.PresentMode),
		FramesInFlightLimit:        raw.FramesInFlightLimit,
		PresentConfigures:          raw.PresentConfigures,
		PacingSleeps:               raw.PacingSleeps,
		PacingSleepUS:              raw.PacingSleepUS,
		PresentEncodeUS:            raw.PresentEncodeUS,
		PresentSubmitUS:            raw.PresentSubmitUS,
		PresentWaitUS:              raw.PresentWaitUS,
		PresentGPUWaitUS:           raw.PresentGPUWaitUS,
		TimingCapabilities:         raw.TimingCapabilities,
		PresentCommandAcquireUS:    raw.PresentCommandAcquireUS,
		PresentTileBlits:           raw.PresentTileBlits,
		PresentFullframePresents:   raw.PresentFullframePresents,
		FrameTargetAllocations:     raw.FrameTargetAllocations,
		FrameTargetReuses:          raw.FrameTargetReuses,
		PresentEncodeMaxUS:         raw.PresentEncodeMaxUS,
		PresentSubmitMaxUS:         raw.PresentSubmitMaxUS,
		PresentWaitMaxUS:           raw.PresentWaitMaxUS,
		PresentCommandAcquireMaxUS: raw.PresentCommandAcquireMaxUS,
		StreamBufferAllocations:    raw.StreamBufferAllocations,
		StreamBufferReuses:         raw.StreamBufferReuses,
		TransientTargetAllocations: raw.TransientTargetAllocations,
		TransientTargetReuses:      raw.TransientTargetReuses,
		PathGeometryCacheHits:      raw.PathGeometryCacheHits,
		PathGeometryCacheMisses:    raw.PathGeometryCacheMisses,
		GlyphAtlasUploads:          raw.GlyphAtlasUploads,
		GlyphAtlasFallbacks:        raw.GlyphAtlasFallbacks,
		GlyphAtlasBytes:            raw.GlyphAtlasBytes,
		GlyphAtlasPages:            raw.GlyphAtlasPages,
		GlyphAtlasEntries:          raw.GlyphAtlasEntries,
		LayerCacheHits:             raw.LayerCacheHits,
		LayerCacheMisses:           raw.LayerCacheMisses,
		LayerCacheEvictions:        raw.LayerCacheEvictions,
		LayerCacheBytes:            raw.LayerCacheBytes,
		LayerCacheEntries:          raw.LayerCacheEntries,
	}
}

// FrameStats returns the last committed frame's stage and paint statistics for
// the app context (wy_context_get_frame_stats). It is owner-thread confined
// and returns structured StatusInvalidHandle/StatusWrongThread errors for
// closed/nil Apps or off-owner-thread calls.
func (a *App) FrameStats() (FrameStats, error) {
	const op = "App.FrameStats"
	if !a.alive() {
		return FrameStats{}, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return FrameStats{}, err
	}
	raw := cabi.FrameStats{StructSize: cabi.SizeofFrameStats}
	status := a.api.ContextGetFrameStats(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return FrameStats{}, contextError(a.ctx, op, status)
	}
	return frameStatsFromC(raw), nil
}

// FrameStats returns this window scene's last committed frame statistics.
// Native windows query wy_window_get_frame_stats; headless windows query their
// shared context scene through wy_context_get_frame_stats. Closed or nil
// windows return StatusInvalidHandle, off-owner-thread calls return
// StatusWrongThread.
func (w *Window) FrameStats() (FrameStats, error) {
	const op = "Window.FrameStats"
	if !w.valid() {
		return FrameStats{}, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return FrameStats{}, err
	}
	raw := cabi.FrameStats{StructSize: cabi.SizeofFrameStats}
	var status int32
	if w.headless {
		status = w.api.ContextGetFrameStats(w.ctx, &raw)
	} else {
		status = w.api.WindowGetFrameStats(w.native, &raw)
	}
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return FrameStats{}, contextError(w.ctx, op, status)
	}
	return frameStatsFromC(raw), nil
}

// PresentStats returns the cumulative presentation and GPU counters for the
// app context (wy_context_get_present_stats). It is owner-thread confined and
// returns structured StatusInvalidHandle/StatusWrongThread errors for closed or
// nil Apps and off-owner-thread calls.
func (a *App) PresentStats() (PresentStats, error) {
	const op = "App.PresentStats"
	if !a.alive() {
		return PresentStats{}, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return PresentStats{}, err
	}
	raw := cabi.PresentStats{StructSize: cabi.SizeofPresentStats}
	status := a.api.ContextGetPresentStats(a.ctx, &raw)
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return PresentStats{}, contextError(a.ctx, op, status)
	}
	return presentStatsFromC(raw), nil
}

// PresentStats returns this window scene's cumulative presentation and GPU
// counters. Native windows query wy_window_get_present_stats; headless windows
// query their shared context scene through wy_context_get_present_stats.
// Closed or nil windows return StatusInvalidHandle, off-owner-thread calls
// return StatusWrongThread.
func (w *Window) PresentStats() (PresentStats, error) {
	const op = "Window.PresentStats"
	if !w.valid() {
		return PresentStats{}, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return PresentStats{}, err
	}
	raw := cabi.PresentStats{StructSize: cabi.SizeofPresentStats}
	var status int32
	if w.headless {
		status = w.api.ContextGetPresentStats(w.ctx, &raw)
	} else {
		status = w.api.WindowGetPresentStats(w.native, &raw)
	}
	runtime.KeepAlive(&raw)
	if status != cabi.OK {
		return PresentStats{}, contextError(w.ctx, op, status)
	}
	return presentStatsFromC(raw), nil
}

// copyDamageRects applies the public two-call damage-rect query convention:
// the callback receives a nil output with capacity 0 to query the total count,
// then writes up to capacity rectangles and returns the total count. The loop
// retries if the rectangle count grows past the allocated capacity, and the
// returned Go slice is always a fresh copy.
func copyDamageRects(query func(out *cabi.Rect, capacity uint32) uint32) []Rect {
	count := query(nil, 0)
	if count == 0 {
		return nil
	}
	for {
		raw := make([]cabi.Rect, count)
		out := &raw[0]
		got := query(out, uint32(len(raw)))
		runtime.KeepAlive(raw)
		if got <= uint32(len(raw)) {
			if got == 0 {
				return nil
			}
			rects := make([]Rect, int(got))
			for i := range rects {
				rects[i] = rectFromC(raw[i])
			}
			return rects
		}
		count = got
	}
}

// DamageRects returns the damage rectangles produced by the last software
// rasterization of the app context (wy_context_get_damage_rects) as a fresh Go
// slice, or nil when no rectangles are recorded. The count/copy query is
// retried if the rectangle count grows between calls; native memory is never
// retained. It is owner-thread confined and returns structured errors for
// closed/nil Apps and off-owner-thread calls.
func (a *App) DamageRects() ([]Rect, error) {
	const op = "App.DamageRects"
	if !a.alive() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(a, a.ctx, op); err != nil {
		return nil, err
	}
	return copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
		return a.api.ContextGetDamageRects(a.ctx, out, capacity)
	}), nil
}

// DamageRects returns the damage rectangles produced by the last software
// rasterization of this window scene as a fresh Go slice, or nil when none are
// recorded. Native windows query wy_window_get_damage_rects; headless windows
// query their shared context scene through wy_context_get_damage_rects. Closed
// or nil windows return StatusInvalidHandle, off-owner-thread calls return
// StatusWrongThread.
func (w *Window) DamageRects() ([]Rect, error) {
	const op = "Window.DamageRects"
	if !w.valid() {
		return nil, invalidHandleError(op)
	}
	if err := requireOwnerThread(w.app, w.ctx, op); err != nil {
		return nil, err
	}
	if w.headless {
		return copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
			return w.api.ContextGetDamageRects(w.ctx, out, capacity)
		}), nil
	}
	return copyDamageRects(func(out *cabi.Rect, capacity uint32) uint32 {
		return w.api.WindowGetDamageRects(w.native, out, capacity)
	}), nil
}
