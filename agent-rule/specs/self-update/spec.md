# self-update Specification

## Purpose

self-update behavior and requirements.

## Requirements

### Requirement: Automatic update on first use

`oar` MUST check for a newer release on first use after installation and at most once every 24 hours afterwards, MUST download it in a detached process so the triggering command never waits, and MUST install an already-staged release before the next command performs its work.

#### Scenario: Fresh install catches up without an installer

- **WHEN** a user runs any `oar` command for the first time after installing an older release
- **THEN** the command returns immediately, the newer release is downloaded and verified in the background, and the following invocation reports and runs the new version

#### Scenario: Short command still updates

- **WHEN** the triggering command exits in milliseconds
- **THEN** the detached downloader keeps running to completion and leaves a staged release for the next invocation

#### Scenario: Repeated commands stay offline

- **WHEN** a second command runs within the same 24-hour window
- **THEN** no network request is made

### Requirement: Policy decides, not every command

The updater MUST expose its decision as `(enabled, should_check, reason)` through `update.Decide`, and MUST refuse to check when the environment is CI, the build is `dev`, the binary is not named `oar`/`oar.exe`, the last check is under 24 hours old, or a failed attempt is under 10 minutes old.

#### Scenario: Agent asks before spending a download

- **WHEN** an agent runs `oar upgrade --check --json`
- **THEN** it receives `{current, latest, update_available, reason}` and decides whether to call `oar upgrade`

#### Scenario: CI run

- **WHEN** `CI` is set in the environment
- **THEN** the policy reports `ci environment` and no staging process is spawned

#### Scenario: Network keeps failing

- **WHEN** staging fails
- **THEN** the policy reports `retry window` for the next 10 minutes instead of retrying on every command

### Requirement: No bundled TLS stack

The binary MUST NOT link `crypto/tls` or `net/http`. HTTPS MUST be delegated to a system downloader (`curl`, then `wget`, then PowerShell on Windows), and the release MUST publish raw per-platform binaries next to the archives so the updater needs no archive decoder.

#### Scenario: No downloader installed

- **WHEN** none of `curl`, `wget`, or PowerShell resolves on `PATH`
- **THEN** the update fails with an explicit message naming the missing tools and the installed binary is unchanged

#### Scenario: Legacy release without raw assets

- **WHEN** the target release has no `checksums.txt` entry for the raw binary
- **THEN** the update aborts before downloading and the installed binary is unchanged

### Requirement: Verified downloads

The updater MUST verify the downloaded binary's SHA-256 from the release `checksums.txt` before staging, MUST verify it again before replacing the installed binary, and MUST abort without modifying the installed binary on mismatch.

#### Scenario: Corrupt or truncated download

- **WHEN** the downloaded bytes do not match the published checksum
- **THEN** the staged file is deleted, the error names the expected and actual digests, and the installed binary is unchanged

#### Scenario: Direct GitHub is blocked

- **WHEN** the direct route fails
- **THEN** configured mirror prefixes are tried in order until one returns a verifiable file

### Requirement: Manual control

The CLI MUST provide `oar upgrade [--check] [--json] [--force]` to inspect or force the update explicitly, and MUST honour `OAR_UPDATE_REPO`, `OAR_UPDATE_MIRRORS`, `OAR_NO_UPDATE=1`, and `OAR_UPDATE_POLICY=off`.

#### Scenario: Checking without changing the binary

- **WHEN** `oar upgrade --check` runs and a newer release exists
- **THEN** it prints the current and available versions and exits without downloading
