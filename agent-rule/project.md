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

## Verification

- Add tests for behavior changes and run the project's existing quality checks.
- Record actual commands and results in tasks.md or the change evidence; do not invent execution results.
- Keep parallel changes inside their declared scope; use `oar graph` to find overlap.
