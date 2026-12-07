# recovery Specification

## Purpose

recovery behavior and requirements.

## Requirements

### Requirement: Crash-safe archive recovery

The system MUST journal archive intent and MUST either restore merged baselines or complete an already-moved archive without overwriting manual edits.

#### Scenario: Interrupted archive is recovered

- **WHEN** a process exits after merging a baseline but before the directory rename
- **THEN** `oar recover` restores the original baseline and keeps the change active.

### Requirement: Idempotent history replay

The system MUST replay pending history events without duplicating an event that was already written to the main history.

#### Scenario: Pending event already appended

- **WHEN** the same archive event exists in both main history and the pending queue
- **THEN** replay records it once.
