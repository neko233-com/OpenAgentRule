# self-update Specification Delta

## ADDED Requirements

### Requirement: Automatic update on first use

`oar` MUST check for a newer release on first use after installation and at most once every 24 hours afterwards, and MUST apply a newer release before returning control to the requested command.

#### Scenario: Fresh install catches up without an installer

- **WHEN** a user runs any `oar` command for the first time after installing an older release
- **THEN** the newer release is downloaded, verified, and installed, one line is written to stderr, and the requested command still runs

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

An automatic check MUST NOT delay a command by more than a few seconds, MUST write only to stderr, and MUST be disabled by `OAR_NO_UPDATE=1` or a CI environment.

#### Scenario: CI run

- **WHEN** `CI` is set in the environment
- **THEN** no update check or download is attempted

#### Scenario: Unsigned local build

- **WHEN** the running binary is not named `oar`/`oar.exe`, or reports version `dev`
- **THEN** automatic replacement is refused

### Requirement: Manual control

The CLI MUST provide `oar upgrade [--check] [--force]` to inspect or force the update explicitly, and MUST honour `OAR_UPDATE_REPO` and `OAR_UPDATE_MIRRORS`.

#### Scenario: Checking without changing the binary

- **WHEN** `oar upgrade --check` runs and a newer release exists
- **THEN** it prints the current and available versions and exits without downloading
