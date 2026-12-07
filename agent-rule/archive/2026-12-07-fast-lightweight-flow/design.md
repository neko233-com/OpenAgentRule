# Design: fast-lightweight-flow

## Decisions

1. Keep the existing package format and archive history. Lightweight mode simply omits two optional documents; no new storage layout.
2. `Metadata.Full` records whether proposal/design are required. To stay backward compatible, validation treats missing `full` as full when those files already exist, and as lightweight when they do not.
3. Parse deltas leniently: normalize common section aliases, accept bare `### Requirement:` content, and preserve unknown non-empty section errors to catch accidental corruption.
4. Merge uses requirement names as the idempotency key. ADDED and MODIFIED both replace an existing same-name requirement or insert it when absent.
5. `done` is a convenience orchestration command, not a bypass: it validates first and uses the existing archive dependency/merge/recovery path.

## Verification

- Unit/integration tests for lightweight start/done, bare requirements, upsert behavior, and full-mode legacy flow.
- Full `go test`, `go vet`, `oar sync --check`, `validate --all`, `graph --strict`, `doctor`.
- Build and smoke-test the new commands on this repository.
