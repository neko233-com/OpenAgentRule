# Design: full-chain ship and self-update

## Self-update

**Where the check runs.** `cli.Run` calls `update.ApplyStaged` first, then `update.Begin` before dispatch, except for `upgrade` and the hidden stager command. Nothing is written to stdout.

**Lazy, not blocking.** `Begin` only decides *whether* a check is due and spawns a detached `oar __update-stage` process (`DETACHED_PROCESS` on Windows, `setsid` elsewhere). That process performs discovery, mirror racing, download, and checksum verification, then writes `pending.json` into the user cache. The triggering command exits immediately. The next `oar` invocation finds `pending.json` at startup, re-verifies the cached archive, and replaces the binary in milliseconds — the "use it, and it is already new" model.

**Cost control.**

- One successful check per `CheckInterval` (24h) recorded in `os.UserCacheDir()/oar/update-state.json`; a missing file counts as first use.
- Attempts are throttled separately: a failed or interrupted staging is retried after 10 minutes, not on every command.
- Every network call is bounded: 2.5s for metadata, 1.5s per mirror probe, 2min for the archive, 5min total in the stager.

**Safety.**

- Automatic updates apply only when `filepath.Base(os.Executable())` is `oar` or `oar.exe`; `go test` and renamed copies are never touched.
- `CI` set or `OAR_NO_UPDATE=1` disables both staging and applying.
- Version comparison refuses `dev` and empty versions, so source builds never self-replace.
- SHA-256 is verified twice: when staging and again when applying, so a corrupted cache entry is discarded instead of installed.

**Routing.** Mirrors are probed concurrently by HEAD latency and tried in that order; direct GitHub is itself a candidate. The API is tried first, then the `/releases/latest` redirect, then the release page HTML — the last two cover GitHub API rate limits and blocked `api.github.com`.

**Replacement.** The archive is extracted to a temp file next to the target, the running binary is renamed to `oar.old`, and the new file is renamed into place. Windows permits renaming a running image, so no separate updater process is needed. `oar.old` is removed on the next run.

## Ship

**Model.** A ship is an ordered list of steps on the project config, and that is the only source — nothing is inferred from the domain pack:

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

A project without `ship.steps` gets an error naming that exact key; there is no hidden default chain to debug. Steps are shell commands, so engine CLIs, `gh`, `cf`, and plain `go` all work the same way.

**Execution.** Steps run sequentially in the project root with the platform shell (`cmd /c` on Windows, `sh -c` elsewhere) and inherit the environment. `--from <step>` resumes at a step; `--dry-run` prints the resolved commands without executing. The first non-zero exit stops the chain, and the command returns that exit code.

**Evidence.** When `ship.evidence` is true (default), each step's combined output is written to the change's evidence directory as a `log` entry. A step that fails still records its output, and a step with no output records its exit code, so a failed ship is diagnosable from the change alone.

**Fast path.** `--fast` skips the "come back later and archive" step: it validates the change, runs the chain, and archives on success. A one-line fix costs `oar start` + `oar ship --fast`.

**Non-goals.** Tag creation, uploads, and signing stay inside the step commands. OAR never embeds provider APIs, tokens, or engine SDKs.
