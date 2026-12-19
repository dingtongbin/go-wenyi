// SPDX-License-Identifier: Apache-2.0

package main

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dingtongbin/go-wenyi/pkg/wenyi"
)

func showcaseTestLibrary() string {
	if p := os.Getenv("WENYI_LIBRARY"); p != "" {
		return p
	}
	const dev = `D:\code\wenyi\build\shared\libwenyi.dll`
	if _, err := os.Stat(dev); err == nil {
		return dev
	}
	return ""
}

type treeStyle struct {
	Width        []float64 `json:"width"`
	Height       []float64 `json:"height"`
	Padding      []float64 `json:"padding"`
	BorderWidth  []float64 `json:"border_width"`
	BorderRadius []float64 `json:"border_radius"`
	Background   []float64 `json:"background"`
}

type treePaint struct {
	CanvasCommands int `json:"canvas_commands"`
}

type treeNode struct {
	ID        uint64    `json:"id"`
	Parent    uint64    `json:"parent"`
	Kind      string    `json:"kind"`
	DebugName string    `json:"debug_name"`
	Layout    []float64 `json:"layout"`
	Text      string    `json:"text"`
	Visible   bool      `json:"visible"`
	Style     treeStyle `json:"style"`
	Paint     treePaint `json:"paint"`
	Children  []uint64  `json:"children"`
}

type treeView struct {
	Nodes  []treeNode
	ByName map[string]*treeNode
	ByID   map[uint64]*treeNode
}

func decodeTreeView(t *testing.T, raw string) *treeView {
	t.Helper()
	var decoded struct {
		Nodes []treeNode `json:"nodes"`
	}
	if err := json.Unmarshal([]byte(raw), &decoded); err != nil {
		t.Fatalf("decode tree: %v", err)
	}
	view := &treeView{
		Nodes:  decoded.Nodes,
		ByName: make(map[string]*treeNode, len(decoded.Nodes)),
		ByID:   make(map[uint64]*treeNode, len(decoded.Nodes)),
	}
	for i := range view.Nodes {
		node := &view.Nodes[i]
		view.ByID[node.ID] = node
		if node.DebugName != "" {
			view.ByName[node.DebugName] = node
		}
	}
	return view
}

func (tv *treeView) named(t *testing.T, name string) *treeNode {
	t.Helper()
	node, ok := tv.ByName[name]
	if !ok {
		t.Fatalf("tree missing debug node %q", name)
	}
	return node
}

func (tv *treeView) hasText(want string) bool {
	for i := range tv.Nodes {
		if tv.Nodes[i].Text == want {
			return true
		}
	}
	return false
}

func (tv *treeView) texts() []string {
	out := make([]string, 0, len(tv.Nodes))
	for i := range tv.Nodes {
		if tv.Nodes[i].Text != "" {
			out = append(out, tv.Nodes[i].Text)
		}
	}
	return out
}

type rect struct {
	X, Y, W, H float64
}

func (n *treeNode) rect(t *testing.T) rect {
	t.Helper()
	if len(n.Layout) != 4 {
		t.Fatalf("node %q has invalid layout %v", n.DebugName, n.Layout)
	}
	return rect{X: n.Layout[0], Y: n.Layout[1], W: n.Layout[2], H: n.Layout[3]}
}

func mustRect(t *testing.T, tv *treeView, name string) rect {
	t.Helper()
	return tv.named(t, name).rect(t)
}

func assertNear(t *testing.T, label string, got, want, tolerance float64) {
	t.Helper()
	if math.Abs(got-want) > tolerance {
		t.Errorf("%s = %.2f, want %.2f (±%.2f)", label, got, want, tolerance)
	}
}

type showcaseEnv struct {
	app   *wenyi.App
	win   *wenyi.Window
	state *showcaseState
	tree  *treeView
}

func newShowcaseTestEnv(t *testing.T, width, height int) *showcaseEnv {
	t.Helper()
	app, err := wenyi.NewApp(wenyi.AppOptions{
		Width:       width,
		Height:      height,
		Headless:    true,
		Renderer:    wenyi.RendererSoftware,
		LibraryPath: showcaseTestLibrary(),
	})
	if err != nil {
		t.Fatalf("NewApp: %v", err)
	}
	t.Cleanup(app.Close)
	win, err := app.NewWindow(wenyi.WindowOptions{
		Title:  "showcase-test",
		Width:  width,
		Height: height,
		Show:   false,
	})
	if err != nil {
		t.Fatalf("NewWindow: %v", err)
	}
	t.Cleanup(func() { _ = win.Close() })
	state, err := buildShowcaseWithOptions(app, win, showcaseOptions{
		Width:    width,
		Height:   height,
		Renderer: "software",
	})
	if err != nil {
		t.Fatalf("buildShowcaseWithOptions: %v", err)
	}
	if err := win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	env := &showcaseEnv{app: app, win: win, state: state}
	env.tree = env.dump(t)
	return env
}

func (e *showcaseEnv) dump(t *testing.T) *treeView {
	t.Helper()
	raw, err := e.win.DumpTree()
	if err != nil {
		t.Fatalf("DumpTree: %v", err)
	}
	return decodeTreeView(t, raw)
}

func (e *showcaseEnv) commitAndDump(t *testing.T) *treeView {
	t.Helper()
	if err := e.win.Commit(true); err != nil {
		t.Fatalf("Commit: %v", err)
	}
	return e.dump(t)
}

func activate(t *testing.T, el *wenyi.Element, label string) {
	t.Helper()
	if el == nil {
		t.Fatalf("%s control is nil", label)
	}
	if err := el.Activate(); err != nil {
		t.Fatalf("%s Activate: %v", label, err)
	}
}

func TestShowcaseCatalogAndLayoutMetrics(t *testing.T) {
	wantIDs := []string{"actions", "text", "selection", "collections", "canvas", "registry"}
	if len(showcaseSections) != len(wantIDs) {
		t.Fatalf("section count = %d, want %d", len(showcaseSections), len(wantIDs))
	}
	seenPanels := make(map[string]bool)
	panelCount := 0
	for i, sec := range showcaseSections {
		if sec.ID != wantIDs[i] {
			t.Errorf("section[%d].ID = %q, want %q", i, sec.ID, wantIDs[i])
		}
		if sec.Title == "" || sec.Description == "" {
			t.Errorf("section %q missing title or description", sec.ID)
		}
		panels := showcasePanels(sec.ID)
		if len(panels) == 0 || len(panels)%2 != 0 {
			t.Errorf("section %q panel count = %d, want a non-empty even row grid", sec.ID, len(panels))
		}
		for _, panel := range panels {
			if !strings.HasPrefix(panel.ID, sec.ID+".") {
				t.Errorf("panel %q does not belong to section %q", panel.ID, sec.ID)
			}
			if panel.Title == "" || panel.Purpose == "" || panel.Build == nil {
				t.Errorf("panel %q incomplete: %+v", panel.ID, panel)
			}
			if seenPanels[panel.ID] {
				t.Errorf("duplicate panel ID %q", panel.ID)
			}
			seenPanels[panel.ID] = true
			panelCount++
		}
	}
	if panelCount != 12 {
		t.Fatalf("panel count = %d, want 12", panelCount)
	}
	if len(showcasePanels("missing")) != 0 {
		t.Fatal("unknown section should have no panels")
	}

	for _, tc := range []struct {
		width, height    int
		columns          int
		compact          bool
		contentW, cellW  float64
		innerW, controlW float64
	}{
		{1040, 820, 2, false, 992, 488, 454, 348},
		{1200, 900, 2, false, 1152, 568, 534, 428},
		{1000, 820, 2, false, 952, 468, 434, 328},
		{999, 820, 1, false, 951, 951, 917, 811},
		{940, 820, 1, false, 892, 892, 858, 752},
		{939, 820, 1, true, 891, 891, 857, 751},
		{820, 820, 1, true, 772, 772, 738, 632},
		{640, 820, 1, true, 592, 592, 558, 452},
	} {
		m := computeLayoutMetrics(float32(tc.width), float32(tc.height))
		if m.columns != tc.columns {
			t.Errorf("width %d columns = %d, want %d", tc.width, m.columns, tc.columns)
		}
		if m.compactHeader != tc.compact {
			t.Errorf("width %d compactHeader = %v, want %v", tc.width, m.compactHeader, tc.compact)
		}
		assertNear(t, fmt.Sprintf("width %d contentWidth", tc.width), float64(m.contentWidth), tc.contentW, 0.01)
		assertNear(t, fmt.Sprintf("width %d cellWidth", tc.width), float64(m.cellWidth), tc.cellW, 0.01)
		assertNear(t, fmt.Sprintf("width %d panelInnerWidth", tc.width), float64(m.panelInnerWidth), tc.innerW, 0.01)
		assertNear(t, fmt.Sprintf("width %d controlWidth", tc.width), float64(m.controlWidth), tc.controlW, 0.01)
	}
	if got := computeLayoutMetrics(0, 0); got.width != 1040 || got.height != 820 {
		t.Errorf("zero metrics = %.0fx%.0f, want 1040x820", got.width, got.height)
	}
}

func TestShowcaseParseRendererAndDisplayName(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want wenyi.Renderer
		ok   bool
	}{
		{"", wenyi.RendererAuto, true},
		{"auto", wenyi.RendererAuto, true},
		{"gpu", wenyi.RendererGPU, true},
		{"GPU", wenyi.RendererGPU, true},
		{"software", wenyi.RendererSoftware, true},
		{"sw", wenyi.RendererSoftware, true},
		{"null", wenyi.RendererNull, true},
		{"metal", wenyi.RendererAuto, false},
	} {
		got, err := parseRenderer(tc.in)
		if (err == nil) != tc.ok || got != tc.want {
			t.Errorf("parseRenderer(%q) = (%v, %v), want (%v, ok=%v)", tc.in, got, err, tc.want, tc.ok)
		}
	}
	if got := rendererDisplayName("auto", true); got != "software" {
		t.Errorf("headless auto display = %q, want software", got)
	}
	if got := rendererDisplayName("auto", false); got != "auto" {
		t.Errorf("visible auto display = %q, want auto", got)
	}
	if got := rendererDisplayName("sw", false); got != "software" {
		t.Errorf("sw display = %q, want software", got)
	}
	if got := rendererDisplayName("gpu", false); got != "gpu" {
		t.Errorf("gpu display = %q, want gpu", got)
	}
}

func TestShowcaseInformationArchitectureAndBaseTypes(t *testing.T) {
	env := newShowcaseTestEnv(t, 1040, 820)
	// All 25 public base component types are instantiated through uiBuilder.
	for typeID := uint32(1); typeID <= 25; typeID++ {
		if !env.state.types[typeID] {
			t.Errorf("base component type %d was not constructed", typeID)
		}
	}
	if len(env.state.types) != 25 {
		t.Errorf("recorded %d base component types, want 25", len(env.state.types))
	}

	tv := env.tree
	for _, want := range []string{
		"wenyi Go binding capability showcase",
		"Plain base components over the public wenyi C ABI",
		env.state.versionText,
		env.state.runtimeText,
		env.state.rendererText,
	} {
		if !tv.hasText(want) {
			t.Errorf("tree missing app-bar text %q", want)
		}
	}
	if !strings.HasPrefix(env.state.versionText, "wenyi ") {
		t.Errorf("version badge text = %q", env.state.versionText)
	}
	if !strings.Contains(env.state.runtimeText, "purego") || !strings.Contains(env.state.runtimeText, "CGO_ENABLED=0") {
		t.Errorf("runtime badge text = %q", env.state.runtimeText)
	}
	if env.state.rendererText != "renderer: software" {
		t.Errorf("renderer badge text = %q", env.state.rendererText)
	}

	for _, sec := range showcaseSections {
		tv.named(t, "showcase.section."+sec.ID)
		tv.named(t, "showcase.section."+sec.ID+".title")
		tv.named(t, "showcase.section."+sec.ID+".desc")
		if !tv.hasText(sec.Title) || !tv.hasText(sec.Description) {
			t.Errorf("section %q title/description missing from tree", sec.ID)
		}
		for _, panel := range showcasePanels(sec.ID) {
			tv.named(t, "showcase.panel."+panel.ID)
			tv.named(t, "showcase.panel."+panel.ID+".title")
			tv.named(t, "showcase.panel."+panel.ID+".desc")
			tv.named(t, "showcase.panel."+panel.ID+".demo")
			if !tv.hasText(panel.Title) || !tv.hasText(panel.Purpose) {
				t.Errorf("panel %q title/purpose missing from tree", panel.ID)
			}
		}
	}

	for _, name := range []string{
		"showcase.appbar", "showcase.title", "showcase.subtitle", "showcase.badge",
		"showcase.badge.runtime", "showcase.badge.renderer", "showcase.app.status",
		"showcase.appbar.divider", "showcase.content.host", "showcase.content.scroll", "showcase.content",
		"showcase.increment", "showcase.reset", "showcase.icon", "showcase.icon-plus",
		"showcase.disable-increment", "showcase.clicks", "showcase.status",
		"showcase.input", "showcase.clear-input", "showcase.input.status",
		"showcase.notes", "showcase.notes.status", "showcase.checkbox", "showcase.toggle",
		"showcase.radio-a", "showcase.radio-b", "showcase.select.status",
		"showcase.range", "showcase.progress", "showcase.range.status",
		"showcase.list", "showcase.list.focus-scope", "showcase.append-item", "showcase.select-next", "showcase.list.status",
		"showcase.scrollarea", "showcase.scrollbar", "showcase.scroll-down", "showcase.scroll-up", "showcase.scroll.status",
		"showcase.canvas.box", "showcase.open-dialog", "showcase.notify", "showcase.tooltip-button", "showcase.overlay.status",
		"showcase.sample-stat", "showcase.registry.status", "showcase.composition.box",
		"showcase.composition.component", "showcase.composition.badge",
		"showcase.spinner", "showcase.badge2", "showcase.modal", "showcase.modal.confirm",
		"showcase.modal.cancel", "showcase.notification", "showcase.notification.dismiss", "showcase.tooltip",
	} {
		tv.named(t, name)
	}

	if names := env.app.ComponentNames(); len(names) != 1 || names[0] != "sample.stat" {
		t.Fatalf("ComponentNames = %v, want [sample.stat]", names)
	}
	for _, want := range []string{"Kit component", "sample.stat", "Row + Text + Badge"} {
		if !tv.hasText(want) {
			t.Errorf("registry panel missing text %q", want)
		}
	}
	if got := env.state.list.ItemCount(); got != 8 {
		t.Errorf("List.ItemCount = %d, want 8", got)
	}
	// Canvas is a raw scene node with a recorded display list.
	canvasFound := false
	for i := range tv.Nodes {
		node := &tv.Nodes[i]
		if node.Kind == "canvas" && node.Paint.CanvasCommands > 0 {
			r := node.rect(t)
			if r.W > 20 && r.H > 20 {
				canvasFound = true
			}
		}
	}
	if !canvasFound {
		t.Fatal("tree missing retained Canvas node with recorded commands")
	}

	// Overlay nodes are mounted under the root and hidden before opening.
	for _, name := range []string{"showcase.modal", "showcase.notification", "showcase.tooltip"} {
		r := mustRect(t, tv, name)
		if r.W != 0 || r.H != 0 {
			t.Errorf("%s should start hidden, layout=%+v", name, r)
		}
	}
	if env.state.modal.Open() || env.state.notify.Open() || env.state.tooltip.Open() {
		t.Fatal("overlays should start closed")
	}

	// Standalone ScrollBar uses unified core defaults: no background, border,
	// radius, padding or thickness overrides were applied.
	bar := tv.named(t, "showcase.scrollbar")
	if len(bar.Style.Background) != 4 || bar.Style.Background[0] != 0 || bar.Style.Background[1] != 0 ||
		bar.Style.Background[2] != 0 || bar.Style.Background[3] != 0 {
		t.Errorf("standalone scrollbar background overridden: %v", bar.Style.Background)
	}
	for _, v := range bar.Style.BorderWidth {
		if v != 0 {
			t.Errorf("standalone scrollbar border overridden: %v", bar.Style.BorderWidth)
			break
		}
	}
	for _, v := range bar.Style.BorderRadius {
		if v != 0 {
			t.Errorf("standalone scrollbar radius overridden: %v", bar.Style.BorderRadius)
			break
		}
	}
	for _, v := range bar.Style.Padding {
		if v != 0 {
			t.Errorf("standalone scrollbar padding overridden: %v", bar.Style.Padding)
			break
		}
	}
	barRect := bar.rect(t)
	assertNear(t, "standalone scrollbar default width", barRect.W, 4, 0.5)
	assertNear(t, "standalone scrollbar viewport height", barRect.H, 120, 0.5)

	// Core ScrollArea metrics.
	contentExtent, viewportExtent := env.state.contentScroll.ContentExtent(), env.state.contentScroll.ViewportExtent()
	if contentExtent <= viewportExtent || viewportExtent <= 0 {
		t.Fatalf("content scroll extents content=%.1f viewport=%.1f", contentExtent, viewportExtent)
	}
	if env.state.contentScroll.MaxOffset() <= 0 {
		t.Fatalf("content MaxOffset = %.1f, want scrollable content", env.state.contentScroll.MaxOffset())
	}
	if env.state.area.MaxOffset() <= 0 {
		t.Fatalf("nested scroll area MaxOffset = %.1f, want scrollable rows", env.state.area.MaxOffset())
	}
}

func TestShowcaseGeometryAlignmentAndResponsiveGrid(t *testing.T) {
	for _, width := range []int{1040, 820, 640} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			const height = 820
			env := newShowcaseTestEnv(t, width, height)
			tv := env.tree
			m := env.state.metrics

			appBarH := float64(appBarWideHeight)
			rowCount := 2
			if m.compactHeader {
				appBarH = float64(appBarCompactHeight)
				rowCount = 3
			}
			appBar := mustRect(t, tv, "showcase.appbar")
			assertNear(t, "appbar x", appBar.X, 0, 0.5)
			assertNear(t, "appbar y", appBar.Y, 0, 0.5)
			assertNear(t, "appbar width", appBar.W, float64(width), 0.5)
			assertNear(t, "appbar height", appBar.H, appBarH, 0.5)

			divider := mustRect(t, tv, "showcase.appbar.divider")
			assertNear(t, "divider y", divider.Y, appBarH, 0.5)
			assertNear(t, "divider height", divider.H, 1, 0.5)
			assertNear(t, "divider width", divider.W, float64(width), 0.5)

			host := mustRect(t, tv, "showcase.content.host")
			scroll := mustRect(t, tv, "showcase.content.scroll")
			for label, r := range map[string]rect{"content host": host, "content scroll": scroll} {
				assertNear(t, label+" x", r.X, 0, 0.5)
				assertNear(t, label+" y", r.Y, appBarH+1, 0.5)
				assertNear(t, label+" width", r.W, float64(width), 0.5)
				assertNear(t, label+" height", r.H, float64(height)-appBarH-1, 0.5)
			}

			// Persistent app-bar children stay inside the bar at every width.
			for _, name := range []string{
				"showcase.title", "showcase.subtitle", "showcase.badge",
				"showcase.badge.runtime", "showcase.badge.renderer", "showcase.app.status",
			} {
				r := mustRect(t, tv, name)
				if r.W <= 0 || r.H <= 0 {
					t.Errorf("%s has empty layout %+v", name, r)
				}
				if r.X < -0.5 || r.X+r.W > float64(width)+0.5 {
					t.Errorf("%s clipped horizontally: %+v (window %d)", name, r, width)
				}
				if r.Y < appBar.Y-0.5 || r.Y+r.H > appBar.Y+appBar.H+0.5 {
					t.Errorf("%s clipped vertically: %+v (appbar %+v)", name, r, appBar)
				}
			}
			padH := float64(contentPadH)
			if m.compactHeader {
				padH = 16
			}
			prevRowBottom := -1.0
			for i := 0; i < rowCount; i++ {
				row := mustRect(t, tv, fmt.Sprintf("showcase.appbar.row.%d", i))
				assertNear(t, fmt.Sprintf("appbar row %d x", i), row.X, padH, 0.5)
				assertNear(t, fmt.Sprintf("appbar row %d width", i), row.W, float64(width)-2*padH, 0.5)
				if row.Y <= prevRowBottom-0.5 {
					t.Errorf("appbar row %d overlaps previous row: %+v", i, row)
				}
				prevRowBottom = row.Y + row.H
			}
			if _, extra := tv.ByName[fmt.Sprintf("showcase.appbar.row.%d", rowCount)]; extra {
				t.Errorf("unexpected appbar row %d at width %d", rowCount, width)
			}
			// Badges share the 22px compact badge height and never overlap.
			badgeNames := []string{"showcase.badge", "showcase.badge.runtime", "showcase.badge.renderer"}
			for _, name := range badgeNames {
				r := mustRect(t, tv, name)
				assertNear(t, name+" height", r.H, 22, 0.5)
			}
			if m.compactHeader {
				// Compact header splits badges across rows: version, renderer, runtime.
				v := mustRect(t, tv, "showcase.badge")
				ren := mustRect(t, tv, "showcase.badge.renderer")
				run := mustRect(t, tv, "showcase.badge.runtime")
				if !(v.Y < ren.Y && ren.Y < run.Y) {
					t.Errorf("compact badge rows out of order: version=%+v renderer=%+v runtime=%+v", v, ren, run)
				}
			} else {
				v := mustRect(t, tv, "showcase.badge")
				run := mustRect(t, tv, "showcase.badge.runtime")
				ren := mustRect(t, tv, "showcase.badge.renderer")
				assertNear(t, "wide badge row y", run.Y, v.Y, 0.5)
				assertNear(t, "wide badge row y", ren.Y, v.Y, 0.5)
				assertNear(t, "version/runtime badge gap", run.X-(v.X+v.W), 8, 0.5)
				assertNear(t, "runtime/renderer badge gap", ren.X-(run.X+run.W), 8, 0.5)
			}

			content := mustRect(t, tv, "showcase.content")
			assertNear(t, "content x", content.X, 0, 0.5)
			assertNear(t, "content y", content.Y, appBarH+1, 0.5)
			assertNear(t, "content width", content.W, float64(width), 0.5)
			if content.H <= scroll.H {
				t.Fatalf("content height %.1f should overflow scroll viewport %.1f", content.H, scroll.H)
			}

			prevSectionBottom := scroll.Y + float64(contentPadTop) - float64(sectionGap)
			var lastSectionBottom float64
			for sIdx, sec := range showcaseSections {
				secTitle := mustRect(t, tv, "showcase.section."+sec.ID+".title")
				secDesc := mustRect(t, tv, "showcase.section."+sec.ID+".desc")
				secRect := mustRect(t, tv, "showcase.section."+sec.ID)
				assertNear(t, "section "+sec.ID+" x", secRect.X, float64(contentPadH), 0.5)
				assertNear(t, "section "+sec.ID+" width", secRect.W, float64(m.contentWidth), 0.5)
				if sIdx == 0 {
					assertNear(t, "first section y", secRect.Y, scroll.Y+float64(contentPadTop), 0.5)
				} else {
					assertNear(t, "section "+sec.ID+" gap", secRect.Y-prevSectionBottom, float64(sectionGap), 0.5)
				}
				assertNear(t, "section "+sec.ID+" title x", secTitle.X, secRect.X, 0.5)
				assertNear(t, "section "+sec.ID+" title width", secTitle.W, secRect.W, 0.5)
				assertNear(t, "section "+sec.ID+" title y", secTitle.Y, secRect.Y, 0.5)
				assertNear(t, "section "+sec.ID+" desc x", secDesc.X, secRect.X, 0.5)
				assertNear(t, "section "+sec.ID+" desc width", secDesc.W, secRect.W, 0.5)
				assertNear(t, "section "+sec.ID+" desc y", secDesc.Y, secTitle.Y+float64(sectionTitleHeight)+2, 0.5)

				panels := showcasePanels(sec.ID)
				rows := (len(panels) + m.columns - 1) / m.columns
				prevGridRowBottom := 0.0
				lastPanelBottom := 0.0
				for rIdx := 0; rIdx < rows; rIdx++ {
					rowFirst := rect{}
					for cIdx := 0; cIdx < m.columns; cIdx++ {
						idx := rIdx*m.columns + cIdx
						if idx >= len(panels) {
							continue
						}
						panel := panels[idx]
						p := mustRect(t, tv, "showcase.panel."+panel.ID)
						assertNear(t, "panel "+panel.ID+" width", p.W, float64(m.cellWidth), 0.5)
						wantX := float64(contentPadH) + float64(cIdx)*(float64(m.cellWidth)+float64(gridGap))
						assertNear(t, "panel "+panel.ID+" x", p.X, wantX, 0.5)
						if cIdx == 0 {
							rowFirst = p
							if rIdx > 0 {
								assertNear(t, "panel "+panel.ID+" row gap", p.Y-prevGridRowBottom, float64(gridGap), 0.5)
							}
						} else {
							assertNear(t, "panel "+panel.ID+" row y", p.Y, rowFirst.Y, 0.5)
							assertNear(t, "panel "+panel.ID+" row height", p.H, rowFirst.H, 0.5)
						}
						innerX := p.X + float64(panelBorder) + float64(panelPadding)
						innerW := p.W - 2*float64(panelBorder) - 2*float64(panelPadding)
						title := mustRect(t, tv, "showcase.panel."+panel.ID+".title")
						desc := mustRect(t, tv, "showcase.panel."+panel.ID+".desc")
						demo := mustRect(t, tv, "showcase.panel."+panel.ID+".demo")
						for label, r := range map[string]rect{"title": title, "desc": desc, "demo": demo} {
							assertNear(t, "panel "+panel.ID+" "+label+" inner x", r.X, innerX, 0.5)
							assertNear(t, "panel "+panel.ID+" "+label+" inner width", r.W, innerW, 0.5)
						}
						assertNear(t, "panel "+panel.ID+" title y", title.Y, p.Y+float64(panelBorder)+float64(panelPadding), 0.5)
						assertNear(t, "panel "+panel.ID+" desc y", desc.Y, title.Y+float64(panelTitleHeight)+2, 0.5)
						assertNear(t, "panel "+panel.ID+" demo y", demo.Y, desc.Y+float64(panelPurposeHeight)+float64(panelGap), 0.5)
						lastPanelBottom = p.Y + p.H
					}
					prevGridRowBottom = lastPanelBottom
				}
				lastSectionBottom = secRect.Y + secRect.H
				assertNear(t, "section "+sec.ID+" height", lastSectionBottom, lastPanelBottom, 0.5)
				prevSectionBottom = lastSectionBottom
			}
			assertNear(t, "content bottom padding", content.Y+content.H-(lastSectionBottom), float64(contentPadBottom), 0.5)

			// Every example row shares the same label/control/status columns.
			rowLabelCount := 0
			for i := range tv.Nodes {
				node := &tv.Nodes[i]
				if !strings.HasPrefix(node.DebugName, "showcase.row.") || !strings.HasSuffix(node.DebugName, ".label") {
					continue
				}
				rowID := strings.TrimSuffix(node.DebugName, ".label")
				controlNode, ok := tv.ByName[rowID+".control"]
				if !ok {
					t.Errorf("row %q missing control column", rowID)
					continue
				}
				rowLabelCount++
				lr := node.rect(t)
				cr := controlNode.rect(t)
				assertNear(t, rowID+" label width", lr.W, float64(labelColumnWidth), 0.5)
				assertNear(t, rowID+" label height", lr.H, float64(statusHeight), 0.5)
				assertNear(t, rowID+" label inset", lr.Y-cr.Y, float64(rowLabelInsetTop), 0.5)
				assertNear(t, rowID+" row gap", cr.X-(lr.X+lr.W), float64(rowGap), 0.5)
				assertNear(t, rowID+" control width", cr.W, float64(m.controlWidth), 0.5)
			}
			if rowLabelCount < 18 {
				t.Errorf("row label count = %d, want all example rows", rowLabelCount)
			}
			statusPairs := map[string]string{
				"showcase.clicks":          "showcase.row.actions.buttons.control",
				"showcase.status":          "showcase.row.actions.buttons.control",
				"showcase.input.status":    "showcase.row.text.input.control",
				"showcase.notes.status":    "showcase.row.text.notes.control",
				"showcase.select.status":   "showcase.row.selection.radio.control",
				"showcase.range.status":    "showcase.row.selection.range.control",
				"showcase.list.status":     "showcase.row.collections.list-actions.control",
				"showcase.scroll.status":   "showcase.row.collections.scroll.control",
				"showcase.overlay.status":  "showcase.row.canvas.overlays.control",
				"showcase.registry.status": "showcase.row.registry.direct.control",
			}
			for statusName, controlName := range statusPairs {
				sr := mustRect(t, tv, statusName)
				cr := mustRect(t, tv, controlName)
				assertNear(t, statusName+" status x", sr.X, cr.X, 0.5)
				assertNear(t, statusName+" status width", sr.W, float64(m.controlWidth), 0.5)
				assertNear(t, statusName+" status height", sr.H, float64(statusHeight), 0.5)
				if sr.Y < cr.Y-0.5 {
					t.Errorf("%s status above control column: %+v vs %+v", statusName, sr, cr)
				}
			}

			// Same-height controls in a row and the documented size ramp.
			controlRows := map[string][]string{
				"showcase.row.actions.buttons.controls":            {"showcase.increment", "showcase.reset", "showcase.icon-plus", "showcase.icon"},
				"showcase.row.text.input.controls":                 {"showcase.input", "showcase.clear-input"},
				"showcase.row.selection.flags.controls":            {"showcase.checkbox", "showcase.toggle"},
				"showcase.row.selection.radio.controls":            {"showcase.radio-a", "showcase.radio-b"},
				"showcase.row.collections.scroll-actions.controls": {"showcase.scroll-down", "showcase.scroll-up"},
				"showcase.row.canvas.overlays.controls":            {"showcase.open-dialog", "showcase.notify", "showcase.tooltip-button"},
				"showcase.row.registry.kit.controls":               {"showcase.sample-stat"},
			}
			for rowName, children := range controlRows {
				rowRect := mustRect(t, tv, rowName)
				for _, child := range children {
					cr := mustRect(t, tv, child)
					if cr.X < rowRect.X-0.5 || cr.X+cr.W > rowRect.X+rowRect.W+0.5 {
						t.Errorf("%s child %s overflows row: child=%+v row=%+v", rowName, child, cr, rowRect)
					}
					if child == "showcase.sample-stat" {
						assertNear(t, child+" height", cr.H, 22, 0.5)
						assertNear(t, child+" vertical center", cr.Y+cr.H/2, rowRect.Y+rowRect.H/2, 0.5)
					} else {
						assertNear(t, child+" height", cr.H, float64(controlHeight), 0.5)
						assertNear(t, child+" vertical center", cr.Y+cr.H/2, rowRect.Y+rowRect.H/2, 0.5)
					}
				}
			}
			// The List action row lives in a plain FocusScope that wraps both
			// focusable buttons at the standard control height.
			scope := mustRect(t, tv, "showcase.list.focus-scope")
			scopeBody := mustRect(t, tv, "showcase.row.collections.list-actions.control")
			assertNear(t, "list FocusScope x", scope.X, scopeBody.X, 0.5)
			assertNear(t, "list FocusScope y", scope.Y, scopeBody.Y, 0.5)
			assertNear(t, "list FocusScope width", scope.W, float64(m.controlWidth), 0.5)
			assertNear(t, "list FocusScope height", scope.H, float64(controlHeight), 0.5)
			prevButtonRight := 0.0
			for i, buttonName := range []string{"showcase.append-item", "showcase.select-next"} {
				br := mustRect(t, tv, buttonName)
				assertNear(t, buttonName+" height", br.H, float64(controlHeight), 0.5)
				assertNear(t, buttonName+" vertical center", br.Y+br.H/2, scope.Y+scope.H/2, 0.5)
				if br.X < scope.X-0.5 || br.X+br.W > scope.X+scope.W+0.5 {
					t.Errorf("%s overflows FocusScope: %+v vs %+v", buttonName, br, scope)
				}
				if i > 0 {
					assertNear(t, buttonName+" gap", br.X-prevButtonRight, 8, 0.5)
				}
				prevButtonRight = br.X + br.W
			}
			for _, tc := range []struct {
				name string
				h    float64
			}{
				{"showcase.increment", float64(controlHeight)},
				{"showcase.input", float64(controlHeight)},
				{"showcase.clear-input", float64(controlHeight)},
				{"showcase.notes", 72},
				{"showcase.range", 28},
				{"showcase.progress", 12},
				{"showcase.list", float64(listHeight)},
				{"showcase.scrollarea", float64(scrollViewport)},
				{"showcase.scrollbar", float64(scrollViewport)},
				{"showcase.canvas.box", float64(canvasHeight)},
				{"showcase.badge", 22},
				{"showcase.badge2", 22},
				{"showcase.spinner", 22},
			} {
				r := mustRect(t, tv, tc.name)
				assertNear(t, tc.name+" size ramp height", r.H, tc.h, 0.75)
			}

			// No visible node, text or control is clipped horizontally.
			for i := range tv.Nodes {
				node := &tv.Nodes[i]
				if !node.Visible || len(node.Layout) != 4 {
					continue
				}
				r := node.rect(t)
				if r.W <= 0 || r.H <= 0 {
					continue
				}
				if r.X < -0.5 || r.X+r.W > float64(width)+0.5 {
					t.Errorf("width %d: node kind=%s name=%q text=%q clipped horizontally: x=%.1f w=%.1f",
						width, node.Kind, node.DebugName, node.Text, r.X, r.W)
				}
			}
		})
	}
}

func TestShowcaseContentAndNestedScroll(t *testing.T) {
	env := newShowcaseTestEnv(t, 1040, 820)
	if env.state.contentScroll.Offset() != 0 {
		t.Fatalf("initial content offset = %.1f, want 0", env.state.contentScroll.Offset())
	}
	maxOffset := env.state.contentScroll.MaxOffset()
	if maxOffset <= 100 {
		t.Fatalf("content MaxOffset = %.1f, want a long scrollable page", maxOffset)
	}
	before := env.tree
	appBarBefore := mustRect(t, before, "showcase.appbar")
	scrollBefore := mustRect(t, before, "showcase.content.scroll")
	actionsBefore := mustRect(t, before, "showcase.section.actions")

	const delta = 160.0
	if err := env.state.contentScroll.ScrollBy(delta); err != nil {
		t.Fatalf("content ScrollBy: %v", err)
	}
	offset := env.state.contentScroll.Offset()
	assertNear(t, "content offset", offset, delta, 0.5)
	after := env.commitAndDump(t)
	if appBarAfter := mustRect(t, after, "showcase.appbar"); appBarAfter != appBarBefore {
		t.Errorf("app bar moved during content scroll: before=%+v after=%+v", appBarBefore, appBarAfter)
	}
	if scrollAfter := mustRect(t, after, "showcase.content.scroll"); scrollAfter != scrollBefore {
		t.Errorf("scroll viewport moved during content scroll: before=%+v after=%+v", scrollBefore, scrollAfter)
	}
	actionsAfter := mustRect(t, after, "showcase.section.actions")
	assertNear(t, "section scroll delta", actionsBefore.Y-actionsAfter.Y, offset, 1.0)
	if err := env.state.contentScroll.ScrollTo(0); err != nil {
		t.Fatalf("content ScrollTo: %v", err)
	}
	if env.state.contentScroll.Offset() != 0 {
		t.Fatalf("content offset after ScrollTo(0) = %.1f", env.state.contentScroll.Offset())
	}

	// Nested ScrollArea + buttons + status.
	nestedMax := env.state.area.MaxOffset()
	if nestedMax <= 0 {
		t.Fatalf("nested area MaxOffset = %.1f, want > 0", nestedMax)
	}
	activate(t, env.state.scrollDown, "Scroll +40")
	nestedOffset := env.state.area.Offset()
	if nestedOffset <= 0 {
		t.Fatalf("nested offset after Scroll +40 = %.1f", nestedOffset)
	}
	wantDown := fmt.Sprintf("ScrollBy +40 — offset: %.0f / max %.0f", nestedOffset, nestedMax)
	if got := env.state.scrollStatus.Text(); got != wantDown {
		t.Errorf("scroll status after down = %q, want %q", got, wantDown)
	}
	activate(t, env.state.scrollUp, "Scroll -40")
	if env.state.area.Offset() >= nestedOffset {
		t.Errorf("nested offset after Scroll -40 = %.1f, want < %.1f", env.state.area.Offset(), nestedOffset)
	}
	if got := env.state.scrollStatus.Text(); !strings.Contains(got, "ScrollBy -40") {
		t.Errorf("scroll status after up = %q", got)
	}
	// The standalone ScrollBar remains on unified defaults even after scrolling.
	bar := env.tree.named(t, "showcase.scrollbar")
	for _, v := range append(append([]float64{}, bar.Style.Background...), bar.Style.BorderRadius...) {
		if v != 0 {
			t.Errorf("standalone scrollbar style overridden after scroll: %+v", bar.Style)
			break
		}
	}
}

func TestShowcaseInteractionsAndStateUpdates(t *testing.T) {
	env := newShowcaseTestEnv(t, 1040, 820)
	s := env.state
	if s.clicks != 0 || s.click.Text() != "Clicks: 0" {
		t.Fatalf("initial click state = %d %q", s.clicks, s.click.Text())
	}

	activate(t, s.increment, "Increment")
	if s.clicks != 1 || s.click.Text() != "Clicks: 1" {
		t.Errorf("after Increment: clicks=%d text=%q", s.clicks, s.click.Text())
	}
	if got := s.statusText.Text(); got != "Increment activated (1)" {
		t.Errorf("panel status = %q", got)
	}
	if got := s.appStatus.Text(); got != "Increment activated (1)" {
		t.Errorf("app status = %q", got)
	}

	activate(t, s.iconPlus, "Icon +")
	if s.clicks != 2 || s.click.Text() != "Clicks: 2" {
		t.Errorf("after Icon +: clicks=%d text=%q", s.clicks, s.click.Text())
	}
	if got := s.appStatus.Text(); got != "Icon button + activated (2)" {
		t.Errorf("app status after icon + = %q", got)
	}

	activate(t, s.icon, "Info icon")
	if got := s.overlayState.Text(); got != "icon button activated" {
		t.Errorf("overlay state after info icon = %q", got)
	}
	if got := s.appStatus.Text(); got != "Info icon button activated" {
		t.Errorf("app status after info icon = %q", got)
	}

	// Disabling Increment through the checkbox toggles the control state.
	if err := s.disableIncrement.SetChecked(true); err != nil {
		t.Fatalf("SetChecked: %v", err)
	}
	if s.increment.Enabled() {
		t.Fatal("Increment should be disabled")
	}
	if got := s.statusText.Text(); got != "Increment disabled via SetEnabled(false)" {
		t.Errorf("status after disable = %q", got)
	}
	if got := s.appStatus.Text(); got != "Increment disabled via SetEnabled(false)" {
		t.Errorf("app status after disable = %q", got)
	}
	if err := s.disableIncrement.SetChecked(false); err != nil {
		t.Fatalf("SetChecked false: %v", err)
	}
	if !s.increment.Enabled() {
		t.Fatal("Increment should be enabled again")
	}
	if got := s.statusText.Text(); got != "Increment enabled again" {
		t.Errorf("status after enable = %q", got)
	}

	// Range drives both the status line and the ProgressBar.
	if err := s.rangeEl.SetValue(70.0); err != nil {
		t.Fatalf("Range.SetValue: %v", err)
	}
	if got := s.rangeStatus.Text(); got != "range: 70" {
		t.Errorf("range status = %q, want range: 70", got)
	}
	assertNear(t, "progress after range=70", s.progress.Progress(), 0.70, 0.001)

	// Checkbox, Toggle and Radio share the selection status line.
	if err := s.checkBox.SetChecked(true); err != nil {
		t.Fatalf("checkbox SetChecked: %v", err)
	}
	if err := s.toggle.SetChecked(true); err != nil {
		t.Fatalf("toggle SetChecked: %v", err)
	}
	if err := s.radioB.Select(); err != nil {
		t.Fatalf("radioB Select: %v", err)
	}
	if got := s.selectStatus.Text(); got != "selection: checkbox=true toggle=true radio=B" {
		t.Errorf("selection status = %q", got)
	}

	// Reset restores click, range/progress and selection state.
	activate(t, s.reset, "Reset")
	if s.clicks != 0 || s.click.Text() != "Clicks: 0" {
		t.Errorf("after Reset: clicks=%d text=%q", s.clicks, s.click.Text())
	}
	if got := s.rangeStatus.Text(); got != "range: 35" {
		t.Errorf("range status after Reset = %q", got)
	}
	assertNear(t, "progress after Reset", s.progress.Progress(), 0.35, 0.001)
	if got := s.selectStatus.Text(); got != "selection: checkbox=false toggle=false radio=A" {
		t.Errorf("selection status after Reset = %q", got)
	}
	if got := s.statusText.Text(); got != "Reset programmatically via public actions" {
		t.Errorf("status after Reset = %q", got)
	}
	if got := s.appStatus.Text(); got != "Reset programmatically via public actions" {
		t.Errorf("app status after Reset = %q", got)
	}

	// Input clear and live subscription.
	if got := s.input.StringValue(); got != "Go" {
		t.Fatalf("initial input = %q, want Go", got)
	}
	activate(t, s.clearInput, "Clear input")
	if got := s.input.StringValue(); got != "" {
		t.Errorf("input after Clear = %q, want empty", got)
	}
	if got := s.inputStatus.Text(); got != "input cleared" {
		t.Errorf("input status after Clear = %q", got)
	}
	if err := s.input.SetStringValue("Gopher"); err != nil {
		t.Fatalf("input SetStringValue: %v", err)
	}
	if got := s.input.StringValue(); got != "Gopher" {
		t.Errorf("input after SetStringValue = %q", got)
	}
	if err := s.notes.SetStringValue("updated notes"); err != nil {
		t.Fatalf("notes SetStringValue: %v", err)
	}
	if got := s.notes.StringValue(); got != "updated notes" {
		t.Errorf("notes value = %q", got)
	}

	// List append and wrapped selection through the FocusScope-owned buttons.
	if got := s.list.ItemCount(); got != 8 {
		t.Fatalf("initial List.ItemCount = %d, want 8", got)
	}
	activate(t, s.appendButton, "Append item")
	if got := s.list.ItemCount(); got != 9 {
		t.Errorf("List.ItemCount after append = %d, want 9", got)
	}
	if got := s.listStatus.Text(); got != "appended item 9 (9 items)" {
		t.Errorf("list status after append = %q", got)
	}
	activate(t, s.nextButton, "Select next")
	if got := s.list.SelectedIndex(); got != 0 {
		t.Errorf("SelectedIndex after first next = %d, want 0", got)
	}
	if got := s.listStatus.Text(); got != "selected: 0 (9 items)" {
		t.Errorf("list status = %q", got)
	}
	if err := s.list.Select(8); err != nil {
		t.Fatalf("List.Select(8): %v", err)
	}
	activate(t, s.nextButton, "Select next wrap")
	if got := s.list.SelectedIndex(); got != 0 {
		t.Errorf("SelectedIndex after wrap = %d, want 0", got)
	}
	if got := s.listStatus.Text(); got != "selected: 0 (9 items)" {
		t.Errorf("list status after wrap = %q", got)
	}
	if s.listScope.FocusableCount() < 2 {
		t.Errorf("list FocusScope focusable count = %d, want >= 2", s.listScope.FocusableCount())
	}

	// Modal open/confirm/cancel/hide paths.
	activate(t, s.openDialog, "Open dialog")
	if !s.modal.Open() || s.overlayState.Text() != "modal open" {
		t.Errorf("after Open dialog: open=%v state=%q", s.modal.Open(), s.overlayState.Text())
	}
	tree := env.commitAndDump(t)
	modalRect := mustRect(t, tree, "showcase.modal")
	if modalRect.W <= 0 || modalRect.H <= 0 || modalRect.X < 0 || modalRect.X+modalRect.W > 1040.5 {
		t.Errorf("open modal layout = %+v", modalRect)
	}
	activate(t, s.confirmButton, "Confirm")
	if s.modal.Open() {
		t.Error("modal should close after Confirm")
	}
	if got := s.overlayState.Text(); got != "modal confirmed" {
		t.Errorf("overlay state after Confirm = %q", got)
	}
	activate(t, s.openDialog, "Open dialog again")
	activate(t, s.cancelButton, "Cancel")
	if s.modal.Open() {
		t.Error("modal should close after Cancel")
	}
	if got := s.overlayState.Text(); got != "modal canceled" {
		t.Errorf("overlay state after Cancel = %q", got)
	}
	activate(t, s.openDialog, "Open dialog third")
	activate(t, s.openDialog, "Hide dialog")
	if s.modal.Open() || s.overlayState.Text() != "modal hidden" {
		t.Errorf("after toggle hide: open=%v state=%q", s.modal.Open(), s.overlayState.Text())
	}

	// Notification show/dismiss.
	activate(t, s.notifyButton, "Notify")
	if !s.notify.Open() || s.overlayState.Text() != "notification shown" {
		t.Errorf("after Notify: open=%v state=%q", s.notify.Open(), s.overlayState.Text())
	}
	tree = env.commitAndDump(t)
	notifyRect := mustRect(t, tree, "showcase.notification")
	if notifyRect.W <= 0 || notifyRect.H <= 0 || notifyRect.X < 0 || notifyRect.X+notifyRect.W > 1040.5 {
		t.Errorf("open notification layout = %+v", notifyRect)
	}
	activate(t, s.dismissButton, "Dismiss notification")
	if s.notify.Open() || s.overlayState.Text() != "notification dismissed" {
		t.Errorf("after Dismiss: open=%v state=%q", s.notify.Open(), s.overlayState.Text())
	}

	// Tooltip show/hide anchored to the app-bar version badge.
	activate(t, s.tooltipButton, "Tooltip")
	if !s.tooltip.Open() || s.overlayState.Text() != "tooltip shown" {
		t.Errorf("after Tooltip: open=%v state=%q", s.tooltip.Open(), s.overlayState.Text())
	}
	tree = env.commitAndDump(t)
	tooltipRect := mustRect(t, tree, "showcase.tooltip")
	if tooltipRect.W <= 0 || tooltipRect.H <= 0 || tooltipRect.X < 0 || tooltipRect.X+tooltipRect.W > 1040.5 {
		t.Errorf("open tooltip layout = %+v", tooltipRect)
	}
	activate(t, s.tooltipButton, "Hide tooltip")
	if s.tooltip.Open() || s.overlayState.Text() != "tooltip hidden" {
		t.Errorf("after hide tooltip: open=%v state=%q", s.tooltip.Open(), s.overlayState.Text())
	}

	// Frame hook ticks the spinner without extra state.
	s.onFrame(1.0 / 60.0)
	s.onFrame(1.0 / 30.0)

	// Committed tree reflects live status text and updated list state.
	tree = env.commitAndDump(t)
	for _, want := range []string{
		"Clicks: 0",
		"Reset programmatically via public actions",
		"range: 35",
		"selection: checkbox=false toggle=false radio=A",
		"selected: 0 (9 items)",
	} {
		if !tree.hasText(want) {
			t.Errorf("committed tree missing live text %q", want)
		}
	}
	if s.clicks != 0 {
		t.Errorf("final clicks = %d", s.clicks)
	}
}

func TestShowcaseHeadlessCaptureDefaultAndNarrow(t *testing.T) {
	for _, width := range []int{1040, 820} {
		t.Run(fmt.Sprintf("width_%d", width), func(t *testing.T) {
			env := newShowcaseTestEnv(t, width, 820)
			path := filepath.Join(t.TempDir(), fmt.Sprintf("showcase-%d.bmp", width))
			if err := env.win.CaptureBMP(path); err != nil {
				t.Fatalf("CaptureBMP: %v", err)
			}
			data, err := os.ReadFile(path)
			if err != nil {
				t.Fatalf("read capture: %v", err)
			}
			if len(data) < 54 || data[0] != 'B' || data[1] != 'M' {
				t.Fatal("capture is not a BMP")
			}
			gotW := int(int32(binary.LittleEndian.Uint32(data[18:22])))
			gotH := int(int32(binary.LittleEndian.Uint32(data[22:26])))
			if gotH < 0 {
				gotH = -gotH
			}
			if gotW != width || gotH != 820 {
				t.Fatalf("capture size = %dx%d, want %dx820", gotW, gotH, width)
			}
			// Ensure the capture is painted (contains non-white pixels).
			offset := int(binary.LittleEndian.Uint32(data[10:14]))
			nonWhite := 0
			for i := offset; i+2 < len(data); i += 37 * 4 {
				if data[i] != 255 || data[i+1] != 255 || data[i+2] != 255 {
					nonWhite++
				}
			}
			if nonWhite == 0 {
				t.Fatal("capture appears blank")
			}
		})
	}
}
