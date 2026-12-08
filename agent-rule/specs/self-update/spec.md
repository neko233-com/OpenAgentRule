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
