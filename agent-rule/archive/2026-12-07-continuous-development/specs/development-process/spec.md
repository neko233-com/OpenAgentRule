# development-process Specification Delta

## ADDED Requirements

### Requirement: Change-driven repository work

Every change to this repository MUST be represented by an OAR change package containing a proposal, design, task list, and capability delta. The change MUST be validated and archived before it is considered complete.

#### Scenario: Starting new work

- **WHEN** a contributor or agent begins work that changes code, documentation, CI, or release metadata
- **THEN** an active OAR change with a declared capability exists and is updated with the actual implementation

#### Scenario: Completing work

- **WHEN** the tasks are finished and verification has passed
- **THEN** the change is validated, its tasks are marked complete, and it is archived into the main specs

### Requirement: Explicit work boundaries

Changes that can run in parallel MUST declare a `stream`, a `scope`, and `depends_on` relationships. `oar graph --strict` MUST pass before merge.

#### Scenario: Overlapping ownership

- **WHEN** two active changes declare overlapping scopes without a dependency relationship
- **THEN** `oar graph --strict` reports the conflict and exits nonzero

#### Scenario: Dependency ordering

- **WHEN** a change depends on another active change
- **THEN** archiving is refused until the dependency is archived

### Requirement: Reproducible verification

Every change MUST record the actual commands and results used to verify it, and CI MUST run the repository quality gate: `go test ./...`, `go vet ./...`, `oar sync --check`, `oar validate --all`, `oar graph --strict`, and `oar doctor`.

#### Scenario: Verification evidence

- **WHEN** a change claims that checks pass
- **THEN** captured logs or build output support the claim, and a textual assertion alone is not accepted

#### Scenario: CI enforcement

- **WHEN** CI runs for a push or pull request
- **THEN** it builds OAR from the checkout and fails if any quality-gate command fails

### Requirement: Release discipline

A tagged release MUST originate from an archived release change, MUST build assets from the tagged commit, and MUST publish checksums that the official installers verify before installation.

#### Scenario: Preparing a release

- **WHEN** a release is proposed
- **THEN** the release change is validated and archived before the tag is created

#### Scenario: Verifying a release

- **WHEN** the release workflow finishes
- **THEN** every advertised asset, checksum, and installer path is checked against the published release

## MODIFIED Requirements

<!-- Optional. Include the complete replacement requirement and its scenarios. -->

## REMOVED Requirements

<!-- Optional. State the requirement and migration/reason. -->
