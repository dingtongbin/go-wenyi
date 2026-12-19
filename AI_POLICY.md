# AI contribution policy

Status: active for the 0.1.0 development line.

go-wenyi allows and encourages AI development. AI agents may design,
implement, test, document and review changes, and AI may be the author or
co-author of a commit or pull request. This policy defines the evidence a
change must carry before it can merge. It applies equally to AI-authored,
AI-assisted and human-authored work.

## 1. Authorship

- AI agents may be authors or co-authors. A commit or pull request may identify
  the agent, model or tool that produced it.
- There is **no mandatory AI-use disclosure** and no requirement that a human be
  the author of record.
- Authorship does not grant merge or release authority. Merge and release
  authority is defined by `MAINTAINERS.md`.
- The project evaluates the change, not the species of its author. The same
  acceptance, compatibility, security and review standards apply to everyone.

Recommended but optional identification:

```text
Authored-by: <agent name/model> <tool or operator>
Co-authored-by: <agent name/model> <tool or operator>
```

The project may use these trailers for traceability, but their absence is not a
reason to reject a change.

## 2. Merge gates

An AI-authored or AI-assisted change may merge only when all three gates below
pass. A maintainer must verify the evidence and record it before merging.

### 2.1 Full acceptance

The change must pass every applicable gate:

- the repository test commands for the touched platform and language surface;
- `go test ./...` for the root module and any touched nested module;
- `go vet ./...` and formatting checks (`gofmt -l .` must be empty);
- compile and runtime checks with `CGO_ENABLED=1` when Android loader/build
  code changes, while desktop builds remain `CGO_ENABLED=0` purego;
- documentation, changelog and license/NOTICE updates required by the change.

Evidence must include the exact command, exit code and the artifact or output
that proves the result. A skipped gate is not a pass. A screenshot without a
tree/display dump, or a prose claim without a command, is not acceptance
evidence.

### 2.2 Cross-AI verification

An independent AI reviewer must verify the change:

- the reviewer must not be the author, and must use a different agent, model or
  session from the author;
- the reviewer must build and run the relevant tests itself, not only read the
  diff;
- the reviewer must inspect produced artifacts (captures, tree dumps, logs,
  hashes) and compare them with the claimed behavior;
- the reviewer publishes a verification report containing commands, exit codes,
  observed results and any residual risk.

The author's own test run does not satisfy cross-AI verification. A review
comment such as "LGTM" without an executed verification is not sufficient.

### 2.3 Real-device testing

The affected platform must be exercised on physical hardware:

- record the device model, OS build, Go version, wenyi native version/backend,
  display scale and relevant runtime versions;
- run the interactive or device path, not only headless software rendering;
- capture real-device artifacts: screenshots, tree/display/event dumps, frame
  statistics and logs where applicable;
- verify input, IME, accessibility, resize/DPI and present behavior where the
  change affects them.

Emulators, virtual machines without GPU passthrough, headless CI and software
rendering do not satisfy real-device testing. If the required hardware is not
available, the pull request is blocked and the missing device is recorded as a
blocker. A platform that has not been tested on real hardware must not be
claimed as supported by the change.

Real-device testing applies to changes that affect runtime behavior, rendering,
input, platform integration, packaging or performance. A documentation-only
change records `real device: not applicable` and verifies the rendered
documentation; it must not claim a hardware result.

## 3. Evidence bundle

Every AI-authored pull request includes or links an evidence bundle:

```text
Author:
Agent/model/session:
Change:
Commands and exit codes:
Acceptance gates:
Cross-AI reviewer:
Cross-AI commands and results:
Real device:
Device evidence:
Artifacts and hashes:
Known limitations:
Rollback plan:
```

The bundle may be a pull-request comment, a file under a build/artifacts
directory, or a CI artifact. It must be reproducible from the repository and the
recorded device configuration.

## 4. Prohibited behavior

The following are merge blockers and may lead to the change being reverted:

- merging without full acceptance, cross-AI verification or real-device
  evidence;
- self-verification by the authoring agent or session;
- fabricating, editing or selectively presenting test output, screenshots,
  benchmarks or device evidence;
- claiming real-device coverage from an emulator, virtual machine or headless
  run;
- deleting, skipping, weakening or quarantining a failing gate to make a change
  pass;
- bypassing the public ABI/API process, the code of conduct or the security
  policy;
- submitting code copied from an incompatible license or undisclosed source.

## 5. Provenance and licensing

AI tools do not change the project's license obligations. The person or agent
submitting a change is responsible for ensuring that:

- the contribution can be licensed under Apache-2.0;
- generated code is not copied from an incompatible source;
- third-party code is disclosed and recorded in `NOTICE` as required by the
  dependency policy.

If the provenance is uncertain, the change is blocked until it is resolved.

## 6. Security and conduct reports

AI-assisted security or conduct reports are welcome. They must include an
independently verifiable reproducer or concrete evidence. Do not publish exploit
details, private data or unverified accusations in a public issue; follow
`SECURITY.md` and `CODE_OF_CONDUCT.md`.

## 7. Relationship to local agent instructions

`AGENTS.md` is the public entry point for agents. Detailed local development
instructions are supplied out-of-band and are not part of the public
repository. When a local instruction conflicts with this policy, this policy
wins for any public issue, pull request, review, release or security response.

## 8. Enforcement

A maintainer may block, close or revert a change that does not meet this
policy. Repeated violations may lead to restrictions under
`CODE_OF_CONDUCT.md` or removal of commit access under `GOVERNANCE.md`.
