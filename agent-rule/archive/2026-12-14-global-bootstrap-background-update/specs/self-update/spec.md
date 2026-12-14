# self-update Specification Delta

## MODIFIED Requirements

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

## ADDED Requirements

### Requirement: Missing-binary global bootstrap

The installer scripts MUST default to the latest release, support Windows/Linux/macOS on amd64/arm64, verify SHA-256, install into a stable per-user global directory, and add that directory to the user PATH or shell profile when possible. `OAR_INSTALL_DIR` and `OAR_NO_PATH_UPDATE=1` MUST override those defaults. `oar bootstrap` MUST print the platform one-liners for agents.

#### Scenario: No oar on PATH

- **WHEN** an agent follows the Windows or Unix bootstrap command in a clean environment
- **THEN** the latest matching archive is installed globally and `oar --version` reports the installed release in a new shell

#### Scenario: Restricted machine

- **WHEN** the environment forbids PATH or profile edits
- **THEN** the user can set `OAR_NO_PATH_UPDATE=1`, keep the printed absolute binary path, and no shell configuration is modified
