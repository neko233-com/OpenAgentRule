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

This repository is developed with OAR on itself. Every change, including documentation, CI, and release work, follows the same loop.

1. Create a change before editing: `oar propose <id> --capability <name> --stream <stream> --scope "<paths>"`. Complete `proposal.md`, `design.md`, `tasks.md`, and the capability delta.
2. Declare `--depends-on` when ordering matters, and run `oar graph --strict` before parallel work.
3. Record actual verification commands and results. The required gate is:
   - `go test ./...`
   - `go vet ./...`
   - `oar sync --check`
   - `oar validate --all`
   - `oar graph --strict`
   - `oar doctor`
4. Mark tasks with `oar complete`, validate the change, then archive it. Do not archive while a dependency is active.
5. Releases are changes too: archive the release change, tag the commit, and verify every asset, checksum, and installer against the published release.

## Verification

- Add tests for behavior changes and run the project's existing quality checks.
- Record actual commands and results in tasks.md or the change evidence; do not invent execution results.
- Keep parallel changes inside their declared scope; use `oar graph` to find overlap.
