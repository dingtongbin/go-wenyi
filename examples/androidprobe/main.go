// SPDX-License-Identifier: Apache-2.0
//
// Android Go binding capability probe. Build it for android/amd64 or
// android/arm64 with CGO_ENABLED=1 and an Android NDK clang as CC (purego
// v0.11.3 needs cgo for Dlopen on Android; this program itself has no cgo
// source). It loads libwenyi.so through package wenyi, reports the ABI and
// platform capability snapshot, then runs a headless software scene. Native
// Android windows need an Activity host; see examples/androidapp.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func fail(op string, err error) {
	var structured *wenyi.Error
	if errors.As(err, &structured) {
		fmt.Fprintf(os.Stderr, "wenyi-go android probe: %s: %v\n", op, structured)
	} else {
		fmt.Fprintf(os.Stderr, "wenyi-go android probe: %s: %v\n", op, err)
	}
	os.Exit(1)
}

func main() {
	library := flag.String("library", "", "explicit libwenyi.so path")
	capture := flag.String("capture", "", "optional BMP capture path")
	tree := flag.String("tree", "", "optional tree JSON output path")
	width := flag.Int("width", 640, "logical width")
	height := flag.Int("height", 480, "logical height")
	flag.Parse()

	if err := wenyi.Load(*library); err != nil {
		fail("Load", err)
	}
	major, minor, patch, err := wenyi.Version()
	if err != nil {
		fail("Version", err)
	}
	abi, err := wenyi.QueryABIInfo()
	if err != nil {
		fail("QueryABIInfo", err)
	}
	fmt.Printf("wenyi-go android probe: library=%s version=%d.%d.%d abi=%d.%d.%d feature=%d build=%s\n",
		wenyi.LoadedLibraryPath(), major, minor, patch, abi.Major, abi.Minor, abi.Revision,
		abi.FeatureLevel, abi.BuildID)

	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:       *width,
		Height:      *height,
		Headless:    true,
		Renderer:    wenyi.RendererSoftware,
		LibraryPath: *library,
	})
	if err != nil {
		fail("NewApp", err)
	}
	defer app.Close()

	platform, err := app.PlatformInfo()
	if err != nil {
		fail("PlatformInfo", err)
	}
	fmt.Printf("wenyi-go android probe: platform=%s backend=%s renderer=%d driver=%s adapter=%s pixel=%dx%d scale=%.2f input=0x%x services=0x%x fonts=0x%x software_fallback=%t\n",
		platform.PlatformID, platform.BackendID, platform.Renderer, platform.Driver,
		platform.Adapter, platform.PixelWidth, platform.PixelHeight, platform.DisplayScale,
		platform.InputCapabilities, platform.ServiceCapabilities, platform.FontCapabilities,
		platform.SoftwareFallback)

	win, err := app.NewWindow(wenyi.WindowOptions{
		Title:  "wenyi-go-android-probe",
		Width:  *width,
		Height: *height,
		Show:   false,
	})
	if err != nil {
		fail("NewWindow", err)
	}
	defer win.Close()

	label := wenyi.NewText(win.Root(), "wenyi Go headless probe",
		wenyi.NewStyle().WidthPercent(100).Height(32),
		wenyi.NewTextStyle().Size(18))
	if err := label.Err(); err != nil {
		fail("NewText", err)
	}
	if err := win.Commit(true); err != nil {
		fail("Commit", err)
	}
	if err := win.SetIMEArea(wenyi.Rect{X: 8, Y: 8, W: 240, H: 32}, 16); err != nil {
		fail("SetIMEArea", err)
	}

	treeText, err := win.DumpTree()
	if err != nil {
		fail("DumpTree", err)
	}
	fmt.Printf("wenyi-go android probe: tree_bytes=%d\n", len(treeText))
	if *tree != "" {
		if err := os.WriteFile(*tree, []byte(treeText), 0o644); err != nil {
			fail("WriteTree", err)
		}
	}
	if *capture != "" {
		if err := win.CaptureBMP(*capture); err != nil {
			fail("CaptureBMP", err)
		}
		if info, err := os.Stat(*capture); err == nil {
			fmt.Printf("wenyi-go android probe: capture=%s bytes=%d\n", *capture, info.Size())
		}
	}

	frames := 0
	if err := win.Run(wenyi.RunOptions{
		MaxFrames: 3,
		OnFrame: func(dt float64) {
			frames++
		},
	}); err != nil {
		fail("Run", err)
	}
	fmt.Printf("wenyi-go android probe: frames=%d layout_passes=%d ok\n", frames, win.LayoutPasses())
}
