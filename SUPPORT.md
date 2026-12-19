# Support

Release line: **0.1.0**.

## Documentation

- [README](README.md) - project overview, build, API and verification notes.
- [Contributing guide](CONTRIBUTING.md) - development, testing and pull request
  guidance.
- [Governance](GOVERNANCE.md) - roles and decision process.
- [AI contribution policy](AI_POLICY.md) - AI authorship and merge gates.
- [Maintainers](MAINTAINERS.md) - current maintainers and areas.
- [Releases](RELEASES.md) - versioning and compatibility policy.
- [Security](SECURITY.md) - private vulnerability reporting.
- [Code of conduct](CODE_OF_CONDUCT.md) - community behavior and enforcement.
- [Changelog](CHANGELOG.md) - user-visible changes.

## Bugs and feature requests

Use the GitHub issue templates in `.github/ISSUE_TEMPLATE/`. Include:

- go-wenyi commit/module version and compatible wenyi version/ABI;
- Go version, OS and architecture;
- wenyi native library path, renderer/backend and driver;
- exact commands to reproduce;
- minimal code or scene;
- expected and actual behavior;
- tree/event/capture/status artifacts when available.

Security issues must follow [SECURITY.md](SECURITY.md), not a public issue.
Conduct issues must follow [CODE_OF_CONDUCT.md](CODE_OF_CONDUCT.md), not a public
issue.

## Platform scope

The primary desktop target is Windows amd64 with `CGO_ENABLED=0` and the public
wenyi shared library (`libwenyi.dll` plus sibling runtime DLLs). Android
Go-side loading and harness support exists but remains partial; an emulator or
headless run is not a real-device pass. Other platform profiles are not claimed
until the wenyi core and this repository record their own evidence.
