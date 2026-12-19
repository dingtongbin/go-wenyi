# Release policy

Current version: **0.1.0**. This is the initial release line.

## Versioning

go-wenyi uses Semantic Versioning for the Go module:

```text
MAJOR.MINOR.PATCH
```

- `MAJOR` changes for incompatible public Go API changes after 1.0.
- `MINOR` changes for backward-compatible functionality.
- `PATCH` changes for backward-compatible fixes.

The Go module version is expressed by Git tags `vMAJOR.MINOR.PATCH`. The
binding also requires a compatible wenyi native library ABI and reports the
loaded wenyi version/ABI identity through the public runtime diagnostics. A
release must state the compatible wenyi ABI line (currently **0.1.0**); native
and Go versions are not silently interchanged.

## Branches and tags

- `main` is the development branch and is expected to build and pass tests.
- Release candidates are tagged `vMAJOR.MINOR.PATCH-rc.N`.
- Final releases are tagged `vMAJOR.MINOR.PATCH`.
- Tags are immutable. A bad release is superseded by a new patch release, never
  by moving an existing tag.

A release tag must agree with the changelog, module metadata, license/NOTICE
records and the compatible wenyi native library version.

## Release criteria

A release is published only when:

1. the applicable test commands pass on supported platforms (`go test ./...`,
   `go vet ./...`, `gofmt -l .` empty, and touched nested module checks);
2. desktop purego/no-cgo and Android loader checks pass for the touched code;
3. C struct layout tests and public wenyi ABI compatibility checks pass;
4. `README.md`, `CHANGELOG.md` and license/NOTICE records agree with the
   release;
5. real-window or real-device checks required for the supported platform are
   recorded.

Skipped tests are not treated as passes. Unsupported platforms are listed as
unsupported and are not implied by a Windows or Android pass.

## Compatibility

Public Go packages in this module (`github.com/dingtongbin/go-wenyi/pkg/wenyi`, its
`config` and `i18n` services) follow Semantic Versioning once a release line is
established. The public `pkg/wenyi` package is a thin binding over the public wenyi C ABI;
private headers, internal packages and raw C ABI declarations are not public
contracts. Pre-1.0 releases may still make incompatible changes with a clear
changelog entry, but published compatibility rules should be followed where
possible.

Desktop builds remain pure-Go (`CGO_ENABLED=0`). Android builds use cgo only
where required by purego's Android `dlopen` support and the Android NDK
toolchain; an Android release status is explicitly partial until the platform
gates in the wenyi repository and this repository's device evidence are met.

## Deprecation

When a public Go API is deprecated, documentation identifies the replacement
and the planned removal version. Pre-1.0 deprecations may be removed in a later
minor release with a changelog entry.

## Security releases

Critical security fixes may be released outside the normal feature cadence. See
[SECURITY.md](SECURITY.md).

## Support

There is no guaranteed support window for pre-1.0 releases beyond the latest
patch of the current release line. Supported platforms and known limitations
are documented in [README.md](README.md) and [SUPPORT.md](SUPPORT.md).
