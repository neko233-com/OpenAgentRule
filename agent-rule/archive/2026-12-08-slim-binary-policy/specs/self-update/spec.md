# self-update Specification Delta

## ADDED Requirements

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

## MODIFIED Requirements

### Requirement: Verified, fastest-route downloads

Downloads MUST be verified against `checksums.txt` before staging and again before replacement, and mirrors MUST be tried in configured order instead of being raced by latency probes.

## REMOVED Requirements

### Requirement: Archive downloads

<!-- zip/tar/gzip decoding is gone: raw per-platform binaries only. -->
