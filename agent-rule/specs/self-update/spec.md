# self-update Specification

## Purpose

Version reporting and update behavior.

## Requirements

### Requirement: Version reporting only

The binary MUST report its version through `oar --version`, and MUST NOT contain an HTTP client, TLS stack, background process, or persistent update state.

#### Scenario: No network on any path

- **WHEN** any command runs, including `oar upgrade`
- **THEN** no socket is opened and no child process is spawned to fetch anything

### Requirement: Out-of-band update guidance

`oar upgrade` MUST print the current version, the release page URL, the installer one-liners, and the raw-binary asset pattern for agents, then exit successfully without touching the network or writing files.

#### Scenario: Agent asks how to update

- **WHEN** an agent runs `oar upgrade`
- **THEN** the output names the release URL and the `oar_<version>_<os>_<arch>[.exe]` asset the agent can download and verify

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

Downloads MUST be verified against `checksums.txt` before staging and again before replacement, and mirrors MUST be tried in configured order instead of being raced by latency probes.

### Requirement: No bundled TLS stack

The binary MUST NOT link `crypto/tls` or `net/http`. HTTPS MUST be delegated to a system downloader (`curl`, then `wget`, then PowerShell on Windows), and the release MUST publish raw per-platform binaries next to the archives so the updater needs no archive decoder.

#### Scenario: No downloader installed

- **WHEN** none of `curl`, `wget`, or PowerShell resolves on `PATH`
- **THEN** the update fails with an explicit message naming the missing tools and the installed binary is unchanged

### Requirement: Policy decides, not every command

The updater MUST expose its decision as `(enabled, should_check, reason)` through `update.Decide`, MUST refuse to check in CI, on `dev` builds, when the binary is not named `oar`/`oar.exe`, inside the 24-hour window, and during the 10-minute retry cooldown, and MUST offer `oar upgrade --check --json` so an agent can decide whether to spend a download.

#### Scenario: Agent asks before spending a download

- **WHEN** an agent runs `oar upgrade --check --json`
- **THEN** it receives `{current, latest, update_available, reason}` and decides whether to call `oar upgrade`
