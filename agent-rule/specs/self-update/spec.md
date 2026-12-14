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

The updater SHOULD race configured direct/proxy routes, cache the first usable route, and retry other routes when the cached route fails. Public proxies provide availability only; checksum verification remains mandatory and is not independent provenance when the same untrusted route supplies both files.

#### Scenario: Slow direct route loses

- **WHEN** direct GitHub responds more slowly than a reachable configured proxy
- **THEN** the faster usable route is selected and persisted for subsequent checks

### Requirement: Missing-binary global bootstrap

The installer scripts MUST default to the latest release, support Windows/Linux/macOS on amd64/arm64, verify SHA-256, install into a stable per-user global directory, and add that directory to the user PATH or shell profile when possible. `OAR_INSTALL_DIR` and `OAR_NO_PATH_UPDATE=1` MUST override those defaults. `oar bootstrap` MUST print the platform one-liners for agents.

#### Scenario: No oar on PATH

- **WHEN** an agent follows the Windows or Unix bootstrap command in a clean environment
- **THEN** the latest matching archive is installed globally and `oar --version` reports the installed release in a new shell

#### Scenario: Restricted machine

- **WHEN** the environment forbids PATH or profile edits
- **THEN** the user can set `OAR_NO_PATH_UPDATE=1`, keep the printed absolute binary path, and no shell configuration is modified
