# Tasks

- [x] 1.1 Add `internal/update`: version compare, release discovery (API → redirect → page), mirror latency ranking, checksum verification, archive extraction, in-place replacement.
- [x] 1.2 Wire `oar upgrade [--check] [--force]` and the once-per-day automatic check into `cli.Run`, stderr-only, with `OAR_NO_UPDATE`/CI/dev-build guards.
- [x] 1.3 Unit tests for comparison, asset naming, checksums, mirror parsing, zip/tar extraction, and replacement; live `upgrade --check` and `upgrade --force` verified against the published v0.2.1 release.
- [ ] 2.1 Add `ship` config to `project.json` (`ship.steps`, `ship.evidence`) and pack defaults for `game`, `unity`, `godot`, `ue5`, `software`, `web`, `docs`.
- [ ] 2.2 Implement `oar ship <change-id> [--fast] [--from <step>] [--dry-run] [--json]`: validate, run steps in order, fail fast, record `log`/`build` evidence.
- [ ] 2.3 `--fast` archives on success; document the two-command game loop and the non-game equivalent in README and website.
- [ ] 2.4 Tests: step resolution precedence, failure short-circuit, evidence attachment, dry run, fast archive.

<!-- Edit freely. Stable numeric IDs keep parallel claims working. `oar done <change-id>` checks all boxes and archives. -->
