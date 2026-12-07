# Change: release-v0-2-1

## Why

OpenAgentRule should stand on its own product model instead of defining itself through comparison with another specification tool. The repository also needs to use OAR as its own source of truth so the published workflow is continuously exercised by the project that ships it.

## What changes

- Remove external tool comparisons from README, website copy, and FAQ.
- Add a self-hosted OAR project baseline and document it.
- Add CI self-checks that build the OAR binary and run the project's own validation gates.
- Update release examples and installer defaults to v0.2.1.
- No runtime behavior changes.

## Capabilities

- release

## Workstream and boundaries

- Stream: release
- Depends on: —
- Scope: README.md, website/**, scripts/**, .github/workflows/**

## Impact

- Affected code/assets: documentation, release metadata, CI
- APIs/data/save compatibility: none
- Risks and rollback: revert the docs, CI, and version references; runtime is unchanged.
