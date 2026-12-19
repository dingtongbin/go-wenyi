## Summary

<!-- What does this change and why? Link related issues. -->

## Type of change

- [ ] Bug fix
- [ ] Feature
- [ ] Documentation
- [ ] Build/tooling
- [ ] Public Go API change

## Verification

<!-- List the exact commands you ran, exit codes and results. -->
- [ ] `gofmt -l .`
- [ ] `go vet ./...`
- [ ] `go test ./...`
- [ ] Touched nested module/Android checks:
- [ ] Other checks:

## Public API / native ABI

<!-- Describe any public Go API, C record layout or wenyi ABI compatibility change. Otherwise write "None". -->

## Evidence bundle

<!-- For AI-authored or AI-assisted changes, include or link the bundle required by AI_POLICY.md. -->

## Checklist

- [ ] I read `CONTRIBUTING.md` and kept the binding thin over the public wenyi C ABI.
- [ ] Tests are added or updated for behavior changes.
- [ ] Documentation and changelog are updated for user-visible changes.
- [ ] No private wenyi headers, second runtime, global theme or demo-local optimization was added.
- [ ] No build outputs, staged binaries, local notes or internal documents are included.
- [ ] DCO sign-off is included: `Signed-off-by: Name <email@example.com>`

## Related issues

<!-- Closes #... / Fixes #... -->
