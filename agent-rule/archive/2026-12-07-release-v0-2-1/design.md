# Design: release-v0-2-1

## Context

The v0.2.0 baseline is archived in `agent-rule/archive/` and the generated specs live in `agent-rule/specs/`. Product copy still references another tool, and CI does not run OAR on the repository itself.

## Decisions

- Position OAR by its own capabilities: domain packs, divide-and-conquer coordination, evidence, agent consistency, recovery, and localization.
- Keep self-hosting in the same repository rather than a separate demo, so every change exercises the real workflow.
- Build the OAR binary in CI from the checkout, then run the same gates documented for users.

## Boundaries

- Workstream: release
- Depends on: —
- Scope: README.md, website/**, scripts/**, .github/workflows/**

## Verification plan

- Automated checks: Go tests, `node --check`, documentation anchor check, `oar sync --check`, `oar validate --all`, `oar graph --strict`, `oar doctor`
- Manual checks: review README, website, and FAQ for external-tool references
- Expected observable result: product copy is independent and CI runs OAR on itself

## Software specifics

- Installer defaults and examples move to v0.2.1.
- No command or data-format changes.
