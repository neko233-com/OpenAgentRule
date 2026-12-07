# Change: baseline-specs

## Why

OpenAgentRule now has domain packs, divide-and-conquer coordination, expanded agent entry sync, crash-safe recovery, and the released v0.2.0 command surface. The repository needs an internal specification baseline so future changes are reviewed against explicit, testable requirements instead of chat history.

## What changes

- Establish baseline capability specs for the CLI, domain packs, change workflow, coordination, agent synchronization, and recovery.
- Record the baseline through OAR's own propose → validate → archive flow.
- No runtime behavior changes in this change.

## Capabilities

- cli
- domain-packs
- change-workflow
- coordination
- agent-sync
- recovery

## Workstream and boundaries

- Stream: platform
- Depends on: —
- Scope: agent-rule/specs/**

## Impact

- Affected code/assets: `agent-rule/specs/`, `agent-rule/archive/`
- APIs/data/save compatibility: none
- Risks and rollback: revert the spec files; there is no runtime effect.
