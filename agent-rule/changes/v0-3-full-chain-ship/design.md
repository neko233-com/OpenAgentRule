# Design: full-chain ship and self-update

## Self-update

**Where the check runs.** `cli.Run` calls `maybeSelfUpdate` before dispatch, except for `upgrade`, `help`, and version flags. It writes only to stderr so `--json` output stays parseable.

**Cost control.**

- One attempt per `CheckInterval` (24h), recorded in `os.UserCacheDir()/oar/update-state.json`. A missing or corrupt file counts as first use, which is exactly the "update on first use" case.
- Every network call is bounded: 2.5s for metadata, 1.5s per mirror probe, 2min for the archive.
- Failures are silent; the timestamp is still written so a broken network costs one attempt per day, not one per command.

**Safety.**

- Automatic updates apply only when `filepath.Base(os.Executable())` is `oar` or `oar.exe`; `go test` and renamed copies are never touched.
- `CI` set or `OAR_NO_UPDATE=1` disables the check entirely.
- Version comparison refuses `dev` and empty versions, so source builds never self-replace.
- SHA-256 from `checksums.txt` is verified before extraction; a mismatch aborts without touching the binary.

**Routing.** Mirrors are probed concurrently by HEAD latency and tried in that order; direct GitHub is itself a candidate. The API is tried first, then the `/releases/latest` redirect, then the release page HTML — the last two cover GitHub API rate limits and blocked `api.github.com`.

**Replacement.** The archive is extracted to a temp file next to the target, the running binary is renamed to `oar.old`, and the new file is renamed into place. Windows permits renaming a running image, so no separate updater process is needed. `oar.old` is removed on the next run.

## Ship

**Model.** A ship is an ordered list of steps on the project config:

```json
{
  "ship": {
    "steps": [
      {"name": "build", "run": "go build -o dist/oar.exe ./cmd/oar"},
      {"name": "test", "run": "go test ./..."},
      {"name": "publish", "run": "gh release create v0.3.0 dist/* --generate-notes"}
    ],
    "evidence": true
  }
}
```

Resolution order: `project.json` `ship.steps` → the change's profile pack `ship.steps` → error that names both places. Packs supply `{{version}}`, `{{change}}`, `{{profile}}` substitutions; nothing else is templated.

**Execution.** Steps run sequentially in the project root with the platform shell (`cmd /c` on Windows, `sh -c` elsewhere) and inherit the environment. `--from <step>` resumes at a step; `--dry-run` prints the resolved commands without executing. The first non-zero exit stops the chain, and the command returns that exit code.

**Evidence.** When `ship.evidence` is true (default), each step's combined output is written to the change's evidence directory as a `log` evidence entry; a step that produces a file under `dist/` also registers a `build` entry. Failures record the log before returning, so a failed ship is diagnosable from the change alone.

**Fast path.** `--fast` skips requirement deltas and proposals: it validates the change, runs the chain, and archives with `oar done` on success. For game packs the default chain is build → package → publish; for software it is build → test → package → publish. The flag exists so a one-line fix costs two commands, not a ceremony.

**Non-goals.** Uploads, tag creation, and signing stay inside the step commands. OAR never embeds provider APIs, tokens, or engine SDKs.
