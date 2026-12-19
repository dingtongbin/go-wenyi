# Security policy

## Supported versions

The current release line is **0.1.x** (current version: 0.1.0). Security fixes
are applied to the latest patch release of supported lines.

## Reporting a vulnerability

Use the repository's **GitHub Security Advisories** private reporting channel:

1. Open the repository's **Security** tab.
2. Choose **Report a vulnerability**.
3. Include the details below.

Do not open a public issue for a suspected vulnerability. If the private
advisory form is unavailable, open a minimal public issue asking the maintainers
for a private contact channel; do not include exploit details, affected users or
reproduction steps in that issue.

Please include:

- affected commit/module version and wenyi native library version/ABI;
- Go version, OS/platform and architecture;
- a minimal reproducer or artifact;
- impact and whether read/write/control-flow/crash is involved;
- any suggested mitigation.

Reports should include a reproducible test case; unverified automated reports
are not sufficient on their own.

## Scope

Security-sensitive boundaries include:

- dynamic library loading paths and resolution (`LibraryPath`, `WENYI_LIBRARY`,
  `WENYI_ROOT`, staged/local directories, Android library directory parsing);
- purego callback thunks, closure lifetime and struct-by-value marshaling over
  the public wenyi C ABI;
- Android loader/JNI boundaries;
- UTF-8/text/font inputs, paths and display/event dump parsers;
- config and i18n layer parsing, JSON/env validation and schema checks;
- capture/tree/diagnostic buffers and native handles returned by wenyi;
- C ABI invalid handles, out-of-bounds reads/writes, integer overflow,
  use-after-free and denial-of-service inputs.

## Response

Maintainers will:

- acknowledge the report through the advisory channel;
- assess impact and affected versions;
- prepare a fix, tests and a backport plan for supported lines when applicable;
- coordinate a disclosure date with the reporter;
- publish an advisory and release artifacts when a fix is available.

These are best-effort targets, not contractual service levels. Do not publish
exploit details before a fix and advisory are available.

## Security releases

Critical fixes may bypass the normal feature cadence, but they do not bypass
the tests and verification applicable to the affected release.
