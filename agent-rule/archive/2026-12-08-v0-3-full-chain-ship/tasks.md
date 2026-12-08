# Tasks

- [x] 1.1 Add `internal/update`: version compare, release discovery (API → redirect → page), mirror latency ranking, checksum verification, archive extraction, in-place replacement.
- [x] 1.2 Wire `oar upgrade [--check] [--force]` and the once-per-day automatic check into `cli.Run`, stderr-only, with `OAR_NO_UPDATE`/CI/dev-build guards.
- [x] 1.3 Unit tests for comparison, asset naming, checksums, mirror parsing, zip/tar extraction, and replacement; live `upgrade --check` and `upgrade --force` verified against the published v0.2.1 release.
- [x] 1.4 Make updating lazy: detached `__update-stage` process stages a verified archive, `applyPending` installs it at the next start, attempts throttled to one per 10 minutes; verified end to end (v0.1.0 → v0.2.1 in a second invocation).
- [x] 2.1 Add `ship.steps` / `ship.evidence` to `project.json` with validation; no pack defaults, so nothing is guessed.
- [x] 2.2 Implement `oar ship <change-id> [--fast] [--from <step>] [--dry-run] [--json]`: validate, run steps in order, fail fast, record `log` evidence including failures.
- [x] 2.3 `--fast` archives on success; README documents the two-command loop and the non-game equivalent.
- [x] 2.4 Tests: chain order, failure short-circuit, evidence attachment, missing-chain error, dry run.

<!-- Edit freely. Stable numeric IDs keep parallel claims working. `oar done <change-id>` checks all boxes and archives. -->
