# self-update Specification

## Purpose

Version reporting and update behavior.

## Requirements

### Requirement: Version reporting only

The binary MUST report its version through `oar --version`, and MUST NOT contain an HTTP client, TLS stack, background process, or persistent update state.

### Requirement: Out-of-band update guidance

`oar upgrade` MUST print the current version, the release page URL, the installer one-liners, and the raw-binary asset pattern for agents, then exit without touching the network or writing files.

### Requirement: Releases stay verifiable and replaceable

Every release MUST publish per-platform archives, the matching raw binaries, and a `checksums.txt` covering both, so an agent can replace a single file without an archive decoder.

#### Scenario: Agent replaces the binary

- **WHEN** an agent downloads the raw binary for its platform and verifies it against `checksums.txt`
- **THEN** the file is a complete, directly executable `oar` build

### Requirement: Update decisions stay outside the binary

Whether an update is worth applying MUST be decided by the agent or the user, not by a timer or policy compiled into `oar`.

#### Scenario: Stale install left alone

- **WHEN** an older `oar` runs without anyone checking the release page
- **THEN** it keeps working and never phones home

### Requirement: Verified, fastest-route downloads

Update sources MUST accept either a tag-less release root or a flat local artifact directory containing `checksums.txt` and platform binaries. Plain local paths MUST be converted to file URLs for the system downloader. The Windows CI upgrade smoke test MUST exercise this flat layout.

#### Scenario: CI supplies one local artifacts directory

- **WHEN** `OAR_UPDATE_BASE` points directly at a directory containing the raw binary and `checksums.txt`
- **THEN** `oar upgrade --force` downloads from that directory without appending a duplicate version path and replaces the verified executable

### Requirement: Version reporting and explicit updates

The binary MUST report its version through `oar --version` and MUST provide `oar upgrade` / `oar update` with optional `--check`, `--json`, and `--force` flags. Explicit updates resolve the latest release, download the matching raw binary, verify SHA-256 against `checksums.txt`, and replace the executable only after verification.

#### Scenario: Agent checks for an update

- **WHEN** an agent runs `oar upgrade --check --json`
- **THEN** it receives current/latest versions, availability, and a stable reason without modifying the executable

#### Scenario: Corrupt download is rejected

- **WHEN** the downloaded binary digest does not match `checksums.txt`
- **THEN** the file is discarded and the currently installed binary is left untouched

### Requirement: First-use background updates

A released binary SHOULD start one detached, non-blocking update check on its first normal invocation and at most once per 24 hours thereafter. The update MUST be staged outside the project and applied only after a second digest verification on a later invocation. `OAR_NO_UPDATE=1`, `OAR_UPDATE_POLICY=off`, CI, and local dev builds MUST disable background checks.

#### Scenario: First command stays fast

- **WHEN** a user runs a normal project command on a stale released binary
- **THEN** the command completes without waiting for the download, and a background process may stage a verified newer release

#### Scenario: Offline failure is non-blocking

- **WHEN** every update route fails or the host has no supported downloader
- **THEN** the user's command still succeeds and the current executable remains usable

### Requirement: Fastest-route download selection

Route-probe tests MUST synchronize request counters with atomic operations so the race detector passes.

### Requirement: Missing-binary global bootstrap

Every managed agent entry point MUST include the direct Windows and Unix bootstrap commands, so an agent that encounters `oar: command not found` can install the CLI without first having a working `oar bootstrap` command.

#### Scenario: Agent has no oar binary

- **WHEN** an agent reads AGENTS.md, CLAUDE.md, Trae/Cursor/Windsurf rules, or another managed entry and finds that `oar` is unavailable
- **THEN** it has the platform install one-liner directly in context and can install, verify, and use the global binary when policy and network permit

### Requirement: Checked-in project launcher

`oar init` and `oar sync` MUST generate three committable launchers under the config directory's `bin/`: a POSIX `oar`, Windows `oar.cmd`, and `oar-bootstrap.ps1`. The launchers MUST locate an existing `OAR_BIN`, a per-user versioned cached binary, or a global installation before downloading. Downloads MUST use the matching OS/architecture raw release binary, verify SHA-256 against `checksums.txt` using built-in OS capabilities, and refuse execution on mismatch. Download diagnostics MUST go to stderr so machine-readable command output remains clean.

#### Scenario: No global oar in a fresh project

- **WHEN** an agent runs `agent-rule/bin/oar.cmd` on Windows or `./agent-rule/bin/oar` on Unix with no global oar and an empty user cache
- **THEN** the launcher downloads and verifies the pinned release, executes the requested command, and subsequent invocations reuse the cached binary

#### Scenario: Restricted internal network

- **WHEN** `OAR_LAUNCH_BASE` points to a trusted local/internal release directory and `OAR_BIN` is unset
- **THEN** the launcher uses that directory without contacting public mirrors and still verifies the checksum

### Requirement: Launcher drift detection

`sync --check` MUST report missing or stale project launcher scripts as drift, and `sync` MUST restore them while preserving executable permission on POSIX.

#### Scenario: Imported project lacks launchers

- **WHEN** an existing project runs `oar sync` after upgrading
- **THEN** all three launchers are added and become part of the reviewable Git diff
