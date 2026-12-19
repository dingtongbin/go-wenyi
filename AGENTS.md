# AGENTS.md

This is the public entry point for AI agents and automation working on
go-wenyi. The project allows and encourages AI development. AI agents may
author code, tests, documentation and review; authorship does not grant merge
or release authority.

Local development instructions may be supplied out-of-band by the operator.
They are not part of the public repository, do not override the documents
below, and must not be presented to contributors as project rules.

## Read order

1. `GOVERNANCE.md` - roles, decision making and escalation.
2. `AI_POLICY.md` - AI authorship and the three mandatory merge gates.
3. `CONTRIBUTING.md` - contribution, build, test and pull-request process.
4. `MAINTAINERS.md` - current maintainers and areas of responsibility.
5. `RELEASES.md` - versioning, compatibility and release policy.
6. `SECURITY.md` and `CODE_OF_CONDUCT.md` - private reporting channels.
7. `README.md` and `SUPPORT.md` - public binding, runtime and platform scope.
8. `go.mod`, `README.md` test sections and the touched Go packages.

## Merge gates for AI-authored or AI-assisted work

A change may merge only after all three gates pass:

1. **Full acceptance** - every applicable registered test, formatting/vet check,
   layout test and evidence artifact passes. Skipped, weakened or demo-only
   evidence is not a pass.
2. **Cross-AI verification** - an independent AI reviewer using a different
   agent, model or session reproduces the work and publishes its own evidence.
3. **Real-device testing** - the affected physical platform is exercised;
   emulators, headless software rendering and CI-only runs do not count.

The merging maintainer records the evidence bundle. If a gate cannot be
satisfied, the pull request is blocked. See `AI_POLICY.md` for the required
bundle and prohibited shortcuts.

## Public invariants

- go-wenyi is the only Go binding. It is a thin host over the public wenyi
  application C ABI (`wenyi.h`, `wenyi_components.h`, `wenyi_app.h`,
  `wenyi_diagnostics.h`); never import private wenyi headers.
- All scene, layout, paint, event, commit and application-runtime mechanics are
  owned by the native wenyi library. Do not implement a second state graph,
  router, window bus, scheduler or component runtime in Go.
- Desktop packages load the native library through `purego` with
  `CGO_ENABLED=0`; do not add `import "C"` to root desktop packages. Android
  cgo is limited to the existing loader/build path required by purego.
- Keep `github.com/dingtongbin/go-wenyi/pkg/wenyi` as the public binding
  package plus the
  optional `config` and `i18n` Go-side services over the public native Store.
- Do not add a `Theme`, theme tokens, theme scopes, ambient design state or
  package-global component registry. Kits are explicit per-App values.
- Public Go API or C layout changes require tests, documentation and a written
  compatibility decision; do not silently alter mirrored C struct layouts.
- Keep Go callbacks coarse (lifecycle/effects/messages/loaders), never
  per-property or per-frame synchronization. Do not block the owner thread on
  GPU readback.
- Examples and demos are capability probes over public APIs; do not add visual
  polish, demo-local performance workarounds, private access or framework fixes.
- All code comments are English. Go files carry the Apache-2.0 SPDX identifier.
- Do not claim a gate passed without the command, exit code and artifact.
- Do not open a public issue for a vulnerability or conduct report; follow
  `SECURITY.md` and `CODE_OF_CONDUCT.md`.

## Where things live

```text
pkg/wenyi/                   public package (wenyi): App/Window/Element,
                             runtime bindings, values and events
config/                      Go-side configuration service over native Store
i18n/                        Go-side localization service over native Store
internal/cabi/               internal purego tables and C record declarations
examples/showcase/           capability showcase desktop demo
examples/androidprobe/       pure-Go Android headless binding probe
examples/androidapp/         separate nested Android JNI harness module
scripts/                     staging and Android build helpers
```

## Build and test commands

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH
gofmt -l .
go vet ./...
go test ./...
```

Android loader/build changes also require the Android NDK build path described
in `README.md` and `scripts/`. Do not report an unrun or unavailable check as
passed.
