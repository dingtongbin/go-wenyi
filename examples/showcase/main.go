// SPDX-License-Identifier: Apache-2.0
//
// wenyi Go binding capability showcase.
//
// Plain base-component capability probe over the public wenyi C ABI through
// package wenyi (purego, no cgo). The window is a persistent app bar above a
// core ScrollArea whose content is organized into named sections built from
// one shared section/example-panel template. It demonstrates composition,
// all 25 base component types, live events and state updates, the per-App
// component registry with a tiny local kit, and the retained Canvas display
// list. It deliberately uses no theme, design system or global registry.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func check(err error, what string) {
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: %s: %v\n", what, err)
		os.Exit(1)
	}
}

func parseRenderer(name string) (wenyi.Renderer, error) {
	switch strings.ToLower(name) {
	case "", "auto":
		return wenyi.RendererAuto, nil
	case "gpu":
		return wenyi.RendererGPU, nil
	case "software", "sw":
		return wenyi.RendererSoftware, nil
	case "null":
		return wenyi.RendererNull, nil
	default:
		return wenyi.RendererAuto, fmt.Errorf("unknown renderer %q (want auto|gpu|software|null)", name)
	}
}

func rendererDisplayName(flagValue string, headless bool) string {
	switch strings.ToLower(flagValue) {
	case "", "auto":
		if headless {
			return "software"
		}
		return "auto"
	case "sw":
		return "software"
	case "gpu":
		return "gpu"
	case "software":
		return "software"
	case "null":
		return "null"
	default:
		return strings.ToLower(flagValue)
	}
}

func main() {
	headless := flag.Bool("headless", false, "run without a native window")
	frames := flag.Int("frames", 0, "maximum frames (0 = until close; headless defaults to 3)")
	seconds := flag.Float64("seconds", 0, "maximum run seconds (0 = until close)")
	capture := flag.String("capture", "", "write the last committed frame to this BMP path")
	tree := flag.String("tree", "", "write the tree/geometry JSON dump to this path")
	rendererFlag := flag.String("renderer", "auto", "renderer: auto, gpu, software or null")
	gpuDriver := flag.String("gpu-driver", "", "GPU backend override (d3d12, vulkan; empty uses the framework default)")
	width := flag.Int("width", 1040, "window width")
	height := flag.Int("height", 820, "window height")
	title := flag.String("title", "wenyi Go binding showcase", "window title")
	library := flag.String("library", "", "optional path to libwenyi")
	flag.Parse()

	renderer, err := parseRenderer(*rendererFlag)
	check(err, "renderer flag")
	if *headless && (*rendererFlag == "" || strings.EqualFold(*rendererFlag, "auto")) {
		renderer = wenyi.RendererSoftware
	}
	maxFrames := *frames
	if *headless && maxFrames == 0 && *seconds == 0 {
		maxFrames = 3
	}

	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:       *width,
		Height:      *height,
		Headless:    *headless,
		Renderer:    renderer,
		GPUDriver:   *gpuDriver,
		LibraryPath: *library,
	})
	if err != nil {
		var structured *wenyi.Error
		if errors.As(err, &structured) {
			fmt.Fprintf(os.Stderr, "showcase: NewApp: %v\n", structured)
		} else {
			fmt.Fprintf(os.Stderr, "showcase: NewApp: %v\n", err)
		}
		os.Exit(1)
	}
	defer app.Close()

	window, err := app.NewWindow(wenyi.WindowOptions{
		Title:        *title,
		Width:        *width,
		Height:       *height,
		Show:         !*headless,
		Resizable:    true,
		HighDPI:      true,
		CustomChrome: false,
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: NewWindow: %v\n", err)
		os.Exit(1)
	}
	defer window.Close()

	state, err := buildShowcaseWithOptions(app, window, showcaseOptions{
		Width:    *width,
		Height:   *height,
		Renderer: rendererDisplayName(*rendererFlag, *headless),
	})
	if err != nil {
		fmt.Fprintf(os.Stderr, "showcase: build: %v\n", err)
		os.Exit(1)
	}

	eventsSeen := 0
	runErr := window.Run(wenyi.RunOptions{
		MaxFrames:  maxFrames,
		MaxSeconds: *seconds,
		Present:    !*headless,
		OnFrame:    state.onFrame,
		OnEvent: func(ev wenyi.WindowEvent) {
			eventsSeen++
		},
	})
	if runErr != nil {
		fmt.Fprintf(os.Stderr, "showcase: Run: %v\n", runErr)
		os.Exit(1)
	}

	// Ensure the latest state is committed before capture/dump.
	check(window.Commit(true), "final commit")

	if *capture != "" {
		if dir := filepath.Dir(*capture); dir != "." && dir != "" {
			check(os.MkdirAll(dir, 0o755), "create capture directory")
		}
		check(window.CaptureBMP(*capture), "capture BMP")
		info, statErr := os.Stat(*capture)
		if statErr == nil {
			fmt.Printf("showcase: captured %s (%d bytes)\n", *capture, info.Size())
		} else {
			fmt.Printf("showcase: captured %s\n", *capture)
		}
	}
	if *tree != "" {
		if dir := filepath.Dir(*tree); dir != "." && dir != "" {
			check(os.MkdirAll(dir, 0o755), "create tree directory")
		}
		dump, dumpErr := window.DumpTree()
		check(dumpErr, "dump tree")
		check(os.WriteFile(*tree, []byte(dump+"\n"), 0o644), "write tree dump")
		fmt.Printf("showcase: tree %s (%d bytes)\n", *tree, len(dump)+1)
	}
	fmt.Printf("showcase: headless=%v renderer=%s clicks=%d components=%d layout_passes=%d window_events=%d\n",
		*headless, *rendererFlag, state.clicks, len(app.ComponentNames()), window.LayoutPasses(), eventsSeen)
}
