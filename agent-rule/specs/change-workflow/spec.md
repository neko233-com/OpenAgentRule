# change-workflow Specification

## Purpose

change-workflow behavior and requirements.

## Requirements

### Requirement: Change packages and capability deltas

The system MUST create a change package containing tasks, metadata, and at least one capability delta. Proposal and design documents MUST be required only for changes explicitly created in full mode. The system MUST reject structurally invalid delta sections and duplicate requirement names within a section.

#### Scenario: Lightweight change starts quickly

- **WHEN** `oar start` creates a change without `--full`
- **THEN** it writes tasks, metadata, and the spec delta without proposal.md or design.md, and validation accepts the package

#### Scenario: Full change retains review documents

- **WHEN** `oar propose --full` creates a change
- **THEN** proposal.md and design.md are present and required during validation

### Requirement: Dependency-ordered archive

The system MUST refuse to archive a change while a declared dependency is still active.

#### Scenario: Active dependency blocks archive

- **WHEN** a change declares a dependency that remains in the active changes directory
- **THEN** archive fails and the change stays active.

### Requirement: Soft requirement merge

Validation MUST treat requirement names as merge keys rather than enforcing scenarios, MUST/SHALL wording, or ADDED-versus-MODIFIED baseline membership as hard schema requirements. ADDED and MODIFIED MUST upsert a same-named requirement, and bare requirement headings MUST be accepted.

#### Scenario: Small delta merges without ceremony

- **WHEN** a delta contains one bare requirement heading and a short body
- **THEN** validation accepts it and archive inserts or replaces that requirement by name

#### Scenario: Malformed delta is still rejected

- **WHEN** a delta contains duplicate sections, duplicate requirement names in one section, or unknown non-empty sections
- **THEN** validation fails with a specific error
