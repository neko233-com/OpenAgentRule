# quality Specification

## Purpose

Automated verification for this repository: what CI runs and what it must refuse.

## Requirements

### Requirement: Automated test and coverage gates

CI SHALL run the full test suite on Linux, Windows, and macOS, run `go vet`, run the race detector on Linux, and SHALL fail when total statement coverage drops below 70%.

#### Scenario: Coverage regression

- **WHEN** a change lowers total statement coverage reported by `go test ./... -coverprofile`
- **THEN** the coverage gate step exits non-zero and the workflow fails

#### Scenario: Data race introduced

- **WHEN** a change introduces unsynchronized access reachable from any test
- **THEN** `go test -race ./...` fails on the Linux job

### Requirement: Installer verification

CI SHALL install a locally built Windows release archive offline, verify the reported `--version`, and SHALL reject an install whose SHA-256 does not match `checksums.txt`.

#### Scenario: Tampered archive

- **WHEN** `install.ps1` receives an archive whose hash differs from the checksum file
- **THEN** installation aborts before copying the binary
