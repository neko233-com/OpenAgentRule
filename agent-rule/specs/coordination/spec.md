# coordination Specification

## Purpose

coordination behavior and requirements.

## Requirements

### Requirement: Divide-and-conquer metadata

The system MUST record a workstream, file scope, and dependencies for a change and MUST surface them through graph output and scoped context.

#### Scenario: Scope conflict is reported

- **WHEN** two independent active changes declare overlapping scopes
- **THEN** `oar graph` reports the conflict and `oar graph --strict` exits nonzero.

### Requirement: TTL task leases

The system MUST serialize claims for a task with a time-limited lease and MUST prevent other agents from claiming or receiving leased task context.

#### Scenario: Concurrent claims have one winner

- **WHEN** multiple agents claim the same task concurrently
- **THEN** at most one claim succeeds and live leases owned by another agent are rejected.
