# Design: baseline-specs

## Context

The v0.2.0 release introduced several capabilities that were validated by tests and documentation but not recorded in the project's own specification tree. Without a baseline, future changes cannot state which behavior they modify or remove.

## Decisions

- Use one multi-capability change to establish the baseline; archiving it exercises OAR's multi-delta merge.
- Write requirements about externally observable behavior, not internal package layout.
- Keep the baseline intentionally small: each capability records its durable contract, not every implementation detail.

## Boundaries

- Workstream: platform
- Depends on: —
- Scope: agent-rule/specs/**

## Verification plan

- Automated checks: `go test ./...`, `oar validate --all`, `oar graph --strict`
- Manual checks: review each requirement for clarity and testability
- Expected observable result: `agent-rule/specs/` contains six capability specs and the change is archived

## Software specifics

- No public API or data format changes.
- Rollback is a normal Git revert of the archived change and generated specs.
