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

### Requirement: Verified, fastest-route downloads

The updater MUST verify the archive SHA-256 from the release `checksums.txt` before replacing the binary, MUST abort without modifying the installed binary on mismatch, and MUST choose among configured mirrors by measured latency.

#### Scenario: Corrupt or truncated archive

- **WHEN** the downloaded archive does not match the published checksum
- **THEN** the update fails with the expected and actual digests and the installed binary is unchanged

#### Scenario: Direct GitHub is slow

- **WHEN** a configured mirror responds faster than `github.com`
- **THEN** the archive is fetched through that mirror first and the fallback order follows measured latency

### Requirement: Bounded and interruptible checks

An automatic check MUST NOT delay a command, MUST write only to stderr, MUST throttle failed attempts, and MUST be disabled by `OAR_NO_UPDATE=1` or a CI environment.

#### Scenario: CI run

- **WHEN** `CI` is set in the environment
- **THEN** no staging process is spawned and no staged release is installed

#### Scenario: Network keeps failing

- **WHEN** staging fails
- **THEN** the next attempt is at least 10 minutes away instead of running on every command

#### Scenario: Unsigned local build

- **WHEN** the running binary is not named `oar`/`oar.exe`, or reports version `dev`
- **THEN** automatic replacement is refused

### Requirement: Manual control

The CLI MUST provide `oar upgrade [--check] [--force]` to inspect or force the update explicitly, and MUST honour `OAR_UPDATE_REPO` and `OAR_UPDATE_MIRRORS`.

#### Scenario: Checking without changing the binary

- **WHEN** `oar upgrade --check` runs and a newer release exists
- **THEN** it prints the current and available versions and exits without downloading
