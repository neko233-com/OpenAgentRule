# Project rules

This file contains team-authored guidance. Add architecture, coding standards, review policy, and exact test commands here. It is never replaced by `oar sync`.

## Domain: Software / backend (software, software)

Services, libraries, APIs, data pipelines, and infrastructure.

- Record API, schema, and compatibility impact in design.md.
- Verify with unit/integration tests, build output, and real command logs.
- Do not claim deployment or performance results without captured output.

### Design checklist

- API and data contracts
- Failure modes and retries
- Observability and rollback

## Continuous development protocol

This repository is developed with OAR on itself. Optimize for speed: modern agents do not need duplicated planning documents for routine work. If `oar` is unavailable, use `agent-rule/bin/oar.cmd` on Windows or `./agent-rule/bin/oar` on Unix before attempting a global install.

1. Default to `oar start <id> --capability <name> --scope "<paths>"`. Write tasks and only the requirement delta that changes. Add `--full` (proposal/design) only for cross-module, risky, or genuinely ambiguous work.
2. Requirement names are merge keys. A short bare requirement is enough; scenarios and MUST/SHALL are review aids, not a paperwork gate.
3. Declare `--depends-on` and run `oar graph --strict` only when work is parallel or ordering matters. Leases/`oar claim` are optional for shared-tree parallel agents, not mandatory for solo work.
4. After real verification, run `oar done <id>` to validate, complete remaining tasks, and archive in one step. Do not claim checks that did not run.
5. Required gate before handoff: `go test ./...`, `go vet ./...`, `oar sync --check`, `oar validate --all`, `oar graph --strict`, `oar doctor`.
6. Releases remain changes: archive the release change, tag the commit, and verify assets/checksums/installers.

## Verification

- Add tests for behavior changes and run the project's existing quality checks.
- Record actual commands and results in tasks.md or the change evidence; do not invent execution results.
- Keep parallel changes inside their declared scope; use `oar graph` to find overlap.
