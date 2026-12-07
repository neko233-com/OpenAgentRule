# Change: fast-lightweight-flow

## Why

OpenSpec-style proposal/design/scenario ceremony and task-by-task checkbox commands make small changes slow. Modern agents can implement from a short requirement delta; rigid schema checks add friction without improving correctness.

## What changes

- `oar start` creates a lightweight change with `tasks.md` and one spec delta; `--full` retains proposal/design for complex work.
- `oar done` validates, completes remaining tasks, and archives in one command.
- Requirement deltas become soft: bare requirement sections are accepted, scenarios/MUST-SHALL are guidance, and ADDED/MODIFIED both upsert by requirement name.
- Agent rules and project protocol default to the fast path; parallel leases remain available but are not mandatory.

Non-goal: removing evidence, dependency, scope, archive merge, or recovery safeguards.

## Capabilities

- change-workflow
- cli
- development-process

## Workstream and boundaries

- Stream: dx
- Depends on: —
- Scope: internal/**, agent-rule/**, website/**, README.md, scripts/**, .github/workflows/**

## Impact

- Existing changes remain readable; `full` defaults false but old directories containing proposal/design are not required to add `full: true`.
- Validation no longer rejects missing scenarios, MUST/SHALL, or ADDED/MODIFIED baseline mismatches. Merge becomes idempotent upsert.
- No project data migration.
