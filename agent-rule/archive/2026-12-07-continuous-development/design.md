# Design: continuous-development

## Context

The baseline specs and the v0.2.1 release change are archived, and CI already builds OAR from the checkout and runs the repository's own gates. `agent-rule/project.md` is team-authored guidance that `oar sync` never replaces, which makes it the correct place for a repository-specific protocol.

## Decisions

- Use OAR itself as the source of truth instead of a separate `CONTRIBUTING` document that could drift from the change model.
- Enforce the protocol in CI rather than relying on reviewer memory.
- Require explicit `stream`, `scope`, and `depends_on` metadata whenever work can run in parallel, so `oar graph --strict` fails before agents collide.
- Treat releases as changes: a release is prepared, validated, archived, and only then tagged.

## Boundaries

- Workstream: governance
- Depends on: —
- Scope: agent-rule/**

## Verification plan

- Automated checks: `go test ./...`, `go vet ./...`, `oar sync --check`, `oar validate --all`, `oar graph --strict`, `oar doctor`.
- Manual checks: read `agent-rule/project.md` and confirm the protocol matches the new capability spec.
- Expected observable result: every command exits zero; the archive contains the merged `development-process` spec.

## Software / backend specifics

- Record API, schema, and compatibility impact in design.md.
- Verify with unit/integration tests, build output, and real command logs.
- Do not claim deployment or performance results without captured output.

- API and data contracts: no public API changes.
- Failure modes and retries: CI fails closed if sync, validation, graph, or doctor reports drift.
- Observability and rollback: git history plus `oar history` record each archived change; rollback is a normal revert.
