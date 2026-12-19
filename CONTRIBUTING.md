# Contributing

go-wenyi is the pure-Go host over the public wenyi C ABI and application
runtime. The public wenyi C headers are the contract; go-wenyi binds them with
`purego` and does not import private headers or implement a second UI runtime.

Release line: **0.1.0**. The primary implemented desktop platform is
**Windows amd64**; Android support is partial and documented in `README.md`.

## Ways to contribute

- Report a reproducible bug through the issue templates.
- Propose a feature or API change through the feature-request template.
- Improve the binding, runtime services (`config`, `i18n`), examples, tests or
  documentation.
- Submit a focused pull request.
- Review pull requests in your area of expertise.
- Report security issues privately through [SECURITY.md](SECURITY.md).
- Report conduct issues privately through [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md).

For significant Go API or architecture changes, open an issue first. See
[GOVERNANCE.md](GOVERNANCE.md) for the decision process.

## Before changing code

1. Read `README.md`, the relevant public wenyi headers described there, and the
   touched Go package.
2. Keep all component, style, layout, event, Canvas, frame commit, capture and
   application-runtime behavior in the native wenyi library. The Go layer owns
   only loading, value-style builders, typed wrappers, per-App registries and
   coarse callback closure management.
3. Do not add private wenyi headers, a second state graph/router/scheduler or a
   package-global component registry.
4. Do not add `import "C"` or cgo to root desktop packages. Android loader
   support is isolated to the existing Android build path.
5. Do not add a `Theme`, theme tokens, theme scopes or ambient design state.
   Design kits live outside the core binding and stay per-App explicit values.
6. Do not add build outputs, local notes, staged binaries or internal
   development documents to a pull request.
7. Keep comments and documentation in English; all Go source files carry an
   SPDX Apache-2.0 identifier.

## Build and test

Desktop tests run with `CGO_ENABLED=0` against a built `libwenyi` shared
library and its sibling DLLs (`SDL3.dll`, `libfreetype-6.dll`,
`libharfbuzz-0.dll` on Windows):

```powershell
$env:CGO_ENABLED = "0"
$env:WENYI_LIBRARY = "D:\code\wenyi\build\shared\libwenyi.dll"
$env:PATH = "D:\code\wenyi\build\shared;" + $env:PATH

gofmt -l .
go vet ./...
go test ./...
```

Alternatively stage the native libraries with `scripts\\stage.ps1` and point
`WENYI_LIBRARY` at the staged `libwenyi.dll`, or set `WENYI_ROOT` to a wenyi
checkout/build tree.

Android Go-side changes require the Android NDK toolchain with
`CGO_ENABLED=1` for the purego loader path; follow `README.md` and the scripts
under `scripts/`. Desktop PRs must not make Android cgo a requirement for the
root module.

Run the checks relevant to your change. If a toolchain, native library or host
feature is unavailable, say what was not run and why; do not claim an unrun
check.

## Pull requests

- Keep commits focused and use an imperative subject of at most 72 characters.
- Explain why the change is needed, what changed, risk and verification.
- Add or update tests for behavior changes, including native C ABI layout and
  wrapper behavior when the public surface changes.
- Update `README.md`, `CHANGELOG.md` and license/NOTICE records when public
  behavior or dependencies change.
- Include a Developer Certificate of Origin sign-off:

  ```text
  Signed-off-by: Your Name <you@example.com>
  ```

The submitting account supplies the sign-off and is responsible for the change.

Use the pull request template in `.github/PULL_REQUEST_TEMPLATE.md`. Include
the evidence bundle required by [AI_POLICY.md](AI_POLICY.md) for AI-authored or
AI-assisted changes; author-run tests do not replace independent review or
real-device evidence where required.

## Coding notes

- Follow standard Go formatting (`gofmt`) and keep `go vet ./...` clean.
- Keep the public package (`pkg/wenyi`, package name `wenyi`) thin and coarse-grained; callbacks
  remain lifecycle/effect/message/request/loader level, not per-property or
  per-frame synchronization.
- Preserve C layout compatibility tests whenever Go structs mirror public C
  records.
- Do not hide errors or panic across native callback boundaries.
- Keep Android platform mechanics in the wenyi core/platform layer; the Go
  Android code is a thin loader/wrapper only.
- Do not turn examples into product UI or add demo-local optimization; demos
  are capability probes over public APIs.

## License

Contributions are licensed under the Apache License 2.0. See
[LICENSE](LICENSE) and [NOTICE](NOTICE).
