# Change: continuous-development

## Why

The repository now ships v0.2.1, keeps its baseline capability specs under `agent-rule/specs/`, and runs OAR on itself in CI. Without an explicit rule for how its own future work is planned, verified, and archived, contributors could bypass the change model or fall back to chat history.

## What changes

- Add a `development-process` capability that makes the OAR loop mandatory for every repository change, including documentation, CI, and releases.
- Record the same protocol in `agent-rule/project.md` so every agent reads it as project guidance.
- Keep CI as the enforcement point: tests, vet, `oar sync --check`, `oar validate --all`, `oar graph --strict`, and `oar doctor`.

Non-goals: no new CLI behavior, no user-facing release, and no change to the documented workflow for downstream projects.

## Capabilities

- development-process

## Workstream and boundaries

- Stream: governance
- Depends on: —
- Scope: agent-rule/**

This change owns only the project's own specification tree and `project.md`. It does not edit the CLI, website, or installer scripts.

## Impact

- Affected code/assets: `agent-rule/project.md`, `agent-rule/specs/development-process/spec.md`
- APIs/data/save compatibility: none
- Risks and rollback: the protocol adds review overhead for trivial edits; rollback is removing the capability delta and the `project.md` section.
