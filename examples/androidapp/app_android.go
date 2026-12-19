// SPDX-License-Identifier: Apache-2.0

//go:build android

package main

import (
	"fmt"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

// runApp is called from SDLActivity's native main thread through the exported
// JNI entry point. It uses only the public go-wenyi API: the binding resolves
// libwenyi.so from the APK native library directory discovered via
// /proc/self/maps, and every window/input/lifecycle operation executes in the
// wenyi core.
func runApp() {
	androidLogInfo("nativeRun start")
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:    800,
		Height:   600,
		Renderer: wenyi.RendererGPU,
	})
	if err != nil {
		androidLogError("NewApp failed: " + err.Error())
		return
	}
	defer app.Close()

	if info, err := app.PlatformInfo(); err != nil {
		androidLogError("PlatformInfo failed: " + err.Error())
	} else {
		androidLogInfo(fmt.Sprintf(
			"platform=%s backend=%s renderer=%d driver=%s adapter=%s pixel=%dx%d scale=%.2f input=0x%x services=0x%x fonts=0x%x software_fallback=%t",
			info.PlatformID, info.BackendID, info.Renderer, info.Driver, info.Adapter,
			info.PixelWidth, info.PixelHeight, info.DisplayScale, info.InputCapabilities,
			info.ServiceCapabilities, info.FontCapabilities, info.SoftwareFallback))
	}

	win, err := app.NewWindow(wenyi.WindowOptions{
		Title:     "wenyi Go",
		Width:     800,
		Height:    600,
		Show:      true,
		Resizable: true,
		HighDPI:   true,
	})
	if err != nil {
		androidLogError("NewWindow failed: " + err.Error())
		return
	}
	defer win.Close()

	status := wenyi.NewText(win.Root(), "wenyi Go Android: touch 0 key 0 text 0",
		wenyi.NewStyle().WidthPercent(100).Height(40),
		wenyi.NewTextStyle().Size(22))
	if err := status.Err(); err != nil {
		androidLogError("NewText failed: " + err.Error())
		return
	}
	input := wenyi.NewInput(win.Root(), "type here", "",
		wenyi.NewStyle().WidthPercent(100).Height(44),
		wenyi.NewTextStyle().Size(18))
	if err := input.Err(); err != nil {
		androidLogError("NewInput failed: " + err.Error())
		return
	}
	if err := input.Focus(); err != nil {
		androidLogError("Input.Focus failed: " + err.Error())
	}

	var pointerEvents, keyEvents, textEvents, frames int
	statusDirty := false
	updateStatus := func() {
		statusDirty = true
	}

	root := win.Root()
	if sub, err := root.Subscribe(wenyi.EventClassMask(wenyi.EventClassPointer), 0, func(ev wenyi.Event) {
		pointerEvents++
		updateStatus()
		androidLogInfo(fmt.Sprintf(
			"pointer event=0x%x id=%d type=%s x=%.1f y=%.1f pressure=%.2f",
			ev.ID, ev.PointerID, ev.PointerType, ev.PointerX, ev.PointerY, ev.Pressure))
	}); err != nil {
		androidLogError("subscribe pointer failed: " + err.Error())
	} else {
		defer sub.Close()
	}
	if sub, err := input.Subscribe(wenyi.EventClassMask(wenyi.EventClassKey), wenyi.EventKeyDown, func(ev wenyi.Event) {
		keyEvents++
		updateStatus()
		androidLogInfo(fmt.Sprintf("key_down key=%d modifiers=%d repeat=%t", ev.Key, ev.Modifiers, ev.Repeat))
	}); err != nil {
		androidLogError("subscribe key failed: " + err.Error())
	} else {
		defer sub.Close()
	}
	if sub, err := input.Subscribe(wenyi.EventClassMask(wenyi.EventClassText)|wenyi.EventClassMask(wenyi.EventClassIME), 0, func(ev wenyi.Event) {
		textEvents++
		updateStatus()
		androidLogInfo(fmt.Sprintf(
			"text event=0x%x class=%d text=%q selection=%d..%d composition=%d..%d candidates=%d/%d",
			ev.ID, ev.Class, ev.Text, ev.SelectionStart, ev.SelectionEnd, ev.CompositionStart,
			ev.CompositionEnd, ev.SelectedCandidate, ev.CandidateCount))
	}); err != nil {
		androidLogError("subscribe text failed: " + err.Error())
	} else {
		defer sub.Close()
	}

	if err := win.SetIMEArea(wenyi.Rect{X: 8, Y: 8, W: 360, H: 40}, 12); err != nil {
		androidLogError("SetIMEArea failed: " + err.Error())
	}

	firstFrame := true
	if err := win.Run(wenyi.RunOptions{
		MaxSeconds: 120,
		Present:    true,
		OnEvent: func(ev wenyi.WindowEvent) {
			androidLogInfo(fmt.Sprintf("window_event type=%d width=%d height=%d scale=%.2f",
				ev.Type, ev.Width, ev.Height, ev.Scale))
		},
		OnFrame: func(dt float64) {
			frames++
			if firstFrame {
				firstFrame = false
				if metrics, err := win.Metrics(); err != nil {
					androidLogError("Metrics failed: " + err.Error())
				} else {
					androidLogInfo(fmt.Sprintf(
						"metrics logical=%dx%d pixel=%dx%d scale=%.2f display_scale=%.2f focused=%t visible=%t fullscreen=%t minimized=%t",
						metrics.LogicalWidth, metrics.LogicalHeight, metrics.PixelWidth,
						metrics.PixelHeight, metrics.Scale, metrics.DisplayScale, metrics.Focused,
						metrics.Visible, metrics.Fullscreen, metrics.Minimized))
				}
				if tree, err := win.DumpTree(); err != nil {
					androidLogError("DumpTree failed: " + err.Error())
				} else {
					androidLogInfo(fmt.Sprintf("tree_bytes=%d", len(tree)))
				}
			}
			if statusDirty {
				statusDirty = false
				_ = status.SetText(fmt.Sprintf("wenyi Go Android: touch %d key %d text %d",
					pointerEvents, keyEvents, textEvents))
			}
		},
	}); err != nil {
		androidLogError("Run failed: " + err.Error())
	}
	androidLogInfo(fmt.Sprintf("nativeRun done frames=%d pointer=%d keys=%d text=%d",
		frames, pointerEvents, keyEvents, textEvents))
}
