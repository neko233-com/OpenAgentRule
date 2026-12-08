# Proposal: full-chain ship and self-update

## Why

OAR today plans and coordinates work, then stops at `oar done`. Two gaps keep it from being the single tool a team lives in:

1. **Distribution drift.** A teammate with an old binary cannot follow the workflow the specs describe. Every project that depends on OAR has to tell people to reinstall.
2. **The chain breaks before release.** Fix → verify → build → tag → publish is still manual, and each domain (game, web, library, art pack) re-invents it. Game teams feel this worst: builds are long, packaging differs per engine, and release day is the slowest day of the week.

The result is a tool that describes the work instead of finishing it, and one that reads as game-only even though fifteen domain packs ship with it.

## What

### 1. Self-update (`upgrade`, automatic first use)

- `oar upgrade [--check] [--force]` updates the installed binary to the latest GitHub release.
- On first use after install, and at most once every 24 hours, the first command starts a background check. The download runs in a detached process, so that command never waits; the staged release is installed the next time `oar` starts.
- Downloads are checksum-verified, mirror-raced for the fastest reachable route, and swapped in place; the previous binary is kept as `oar.old` until the next run.
- Escape hatches: `OAR_NO_UPDATE=1`, `OAR_UPDATE_MIRRORS`, `OAR_UPDATE_REPO`, automatic skip in CI, and refusal to touch any executable that is not `oar`.

### 2. Full-chain ship (`ship`)

- `oar ship <change-id>` runs the project's declared chain — validate → build → test → package → tag → publish — and stops at the first failure with the failing step and its log.
- Steps are data, not code: `project.json` names the commands. OAR never guesses an engine, language, or provider, so one command fits a Unity build, a Go CLI release, and a documentation deploy.
- Every step's output is captured as evidence on the change, so `oar done` after a ship is already evidenced.
- `--fast` is the game path: no proposal ceremony, no prompts, one command from a clean tree to a published build.

## Non-goals

- Hosting releases, signing keys, or notarisation. `ship` orchestrates local tools (`gh`, engine CLIs, `cf`); it does not replace them.
- Background update agents, daemons, or telemetry.
- Making OAR a game-only product. Game is the fastest path, not the only path.

## Success

- A fresh install reaches the latest release without the user running an installer twice.
- A game fix goes from `oar start` to a published build with two commands.
- A non-game project (web, library, docs) uses the same two commands with its own steps.
