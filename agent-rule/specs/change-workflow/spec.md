# change-workflow Specification

## Purpose

change-workflow behavior and requirements.

## Requirements

### Requirement: Change packages and capability deltas

The system MUST create a change package containing proposal, design, tasks, metadata, and at least one capability delta, and MUST reject invalid delta structure.

#### Scenario: Invalid delta is rejected

- **WHEN** a delta uses duplicate sections, duplicate requirement names, or unknown non-empty sections
- **THEN** validation fails with a specific error.

### Requirement: Dependency-ordered archive

The system MUST refuse to archive a change while a declared dependency is still active.

#### Scenario: Active dependency blocks archive

- **WHEN** a change declares a dependency that remains in the active changes directory
- **THEN** archive fails and the change stays active.
