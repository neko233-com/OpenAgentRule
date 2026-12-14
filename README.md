# OpenAgentRule

English | [简体中文](README-CN.md)

**One rule system for every agent, every teammate, and every domain.**

OpenAgentRule (`oar`) is a generic, specification-driven development CLI. It keeps one explicit, reviewable change model — a task or requirement delta, bounded workstreams, acceptance evidence, an archive — for any repository, agent, or teammate.

Domain is a configuration detail, not the premise. Software, web, docs, data, and multimodal work such as games, Blender/3D, animation, audio, film, art review, and UI/QA all use the same model; the pack only decides which evidence counts.

It is a local, Git-friendly coordination layer—not a hosted agent orchestrator. It does not call model APIs or execute agents for you.

## Why OAR

- **Generic by default**: `oar init` starts on the `generic` pack. Nothing assumes a game engine, a language, a framework, or a hosting provider; switch packs when the evidence rules differ.
- **Single Go binary** for Windows, macOS, and Linux — about 3.8 MB on Windows; no npm, Node, Python, or runtime package manager. HTTPS uses the host's curl/wget/PowerShell, and downloads are SHA-256 verified.
- **Fast where it matters**: commands do their local work without waiting for the network. On the first normal use of a release, OAR starts a detached background update check (at most once per day); applying a staged binary happens on the next invocation. Disable it with `OAR_NO_UPDATE=1`.
- **Domain packs, not a fixed engine list**: 15 built-in packs (`generic`, `software`, `web`, `docs`, `game`, `unity`, `godot`, `ue5`, `blender`, `art`, `animation`, `audio`, `film`, `ui`, `qa`) plus project-local JSON packs. Each pack declares its required evidence kinds and guidance.
- **Divide and conquer**: split work into `stream`s with explicit `scope` boundaries and `depends_on` ordering; `oar graph` finds overlapping file ownership and dependency cycles before agents collide.
- **Team consistency across agents**: one managed block written to `AGENTS.md` (Codex is the highest-priority integration, and OpenCode reads this file too), `CLAUDE.md`, `CODEBUDDY.md`, `GEMINI.md`, `CONVENTIONS.md`, `.github/copilot-instructions.md`, `.cursor/rules/oar.mdc`, `.trae/rules/oar.md`, `.windsurf/rules/oar.md`, and `.codebuddy/rules/oar.md`. Content outside the markers is preserved; `--check` detects drift.
- **Fast by default, formal when needed**: `oar start` creates only tasks + a short capability delta; `--full` adds proposal/design for complex work. `oar done` validates, completes tasks, and archives in one step.
- **Soft requirement schema**: requirement names are merge keys. Bare requirement notes are accepted; scenarios and MUST/SHALL improve review but are not a paperwork gate. ADDED/MODIFIED upsert by name.
- **Multimodal evidence, cheap to carry**: screenshots, video, renders, models, audio, documents, logs, and builds are copied, checksummed, and classified—so a game or 3D repo gets real acceptance proof without making every command heavy.
- **Parallel agents**: atomic task leases with TTL, scoped context that includes stream/dependency/scope boundaries, completion/release/next-task commands, and team/loop workflow templates.
- **Language-independent paths**: each teammate can use English, Simplified/Traditional Chinese, Japanese, or Korean directory names while sharing stable logical keys.

## Self-hosted

This repository uses OAR on itself. [`agent-rule/project.json`](agent-rule/project.json) points to the in-repo specs, changes, and archive; the baseline capability specs live under `agent-rule/specs/`; and every release change is archived under `agent-rule/archive/`.

CI builds the OAR binary from the checkout and runs the same gates documented for users:

```bash
oar sync --check
oar validate --all
oar graph --strict
oar doctor
```

This keeps the published workflow continuously exercised by the project that ships it.

## Install

### Windows PowerShell

```powershell
# Download the current main script, inspect it, then run:
Invoke-WebRequest -UseBasicParsing `
  https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1 `
  -OutFile .\install-oar.ps1
notepad .\install-oar.ps1
.\install-oar.ps1 -Version v0.4.0
oar --version
```

The default directory is `%LOCALAPPDATA%\Programs\oar`. The script does not change execution policy or user PATH; follow the printed PATH instruction when needed. If script execution is blocked, use the manual archive below. If your security policy permits a one-off exception, you may invoke only this inspected file with `powershell -NoProfile -ExecutionPolicy Bypass -File .\install-oar.ps1`; do **not** change the machine-wide execution policy.

### Linux / macOS

```bash
# Download the current main script, inspect it, then:
curl -fL https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.sh -o install-oar.sh
less install-oar.sh
sh install-oar.sh
oar --version
```

The default directory is `~/.local/bin`. Set `OAR_INSTALL_DIR` to change it.

The installers download a release archive and `checksums.txt`, verify SHA-256 **before** copying the binary, and refuse to install on a mismatch. They do not modify shell profiles. The scripts select Windows amd64/arm64, Linux amd64/arm64, and macOS amd64/arm64. The default is the current stable release, `v0.4.0`.

### Go

```bash
go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest
```

The command above installs the latest tagged release. Use `@main` to track unreleased changes before the next tag:

```bash
go install github.com/neko233-com/OpenAgentRule/cmd/oar@main
```

For networks where `proxy.golang.org` is slow or unavailable, use the public Go module proxy maintained for developers in China:

```bash
# Current shell only
GOPROXY=https://goproxy.cn,direct go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest

# Or persist for the current user's Go toolchain
go env -w GOPROXY=https://goproxy.cn,direct
```

```powershell
$env:GOPROXY = 'https://goproxy.cn,direct'
go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest
```

`goproxy.cn` proxies Go modules and the checksum database; it does **not** make GitHub Release archive downloads faster. Keep the Go checksum database enabled for public modules. For private modules, configure `GOPRIVATE`/`GONOSUMDB` according to your organization's policy instead of disabling verification globally.

### Manual download and checksum verification

If you cannot download or execute the installer script, download the correct archive from [GitHub Releases](https://github.com/neko233-com/OpenAgentRule/releases) and unpack it manually. Replace `v0.4.0` with the version you intend to install and verify the asset name.

```powershell
# Example for Windows amd64; run in the directory containing the downloaded files.
$version = 'v0.4.0'
$asset = "oar_${version}_windows_amd64.zip"
$line = Get-Content .\checksums.txt | Where-Object {
  $parts = $_.Trim() -split '\s+', 2
  $parts.Count -eq 2 -and $parts[1].Trim().TrimStart('*') -eq $asset
} | Select-Object -First 1
if (-not $line) { throw "Missing checksum entry for $asset" }
$expected = ($line.Trim() -split '\s+')[0].ToLowerInvariant()
$actual = (Get-FileHash .\$asset -Algorithm SHA256).Hash.ToLowerInvariant()
if ($actual -ne $expected) { throw "SHA-256 mismatch: $actual" }
Expand-Archive .\$asset -DestinationPath .\oar-unpacked
```

```bash
# Example for Linux amd64; use the matching asset for your OS/architecture.
grep '  oar_v0.4.0_linux_amd64.tar.gz$' checksums.txt | sha256sum -c -
tar -xzf oar_v0.4.0_linux_amd64.tar.gz
```

The Release workflow publishes Windows/Linux/macOS archives for amd64 and arm64 plus `checksums.txt`.

If GitHub release downloads are unavailable, an HTTPS reverse-proxy prefix may be used. **A proxy can see or alter downloaded bytes; SHA-256 verification against the same proxy is not an independent trust anchor.** For stronger assurance, obtain `checksums.txt` through a separate trusted channel, or verify a signed tag/release through your organization's software-supply-chain process.

```bash
# Example only: public prefixes are third-party services, not OAR mirrors or guarantees.
# gh-proxy.com returned checksums.txt in one probe on 2026-12-07; availability varies.
# Confirm the current service and your organization's policy before use.
OAR_GITHUB_PREFIX='https://gh-proxy.com/' OAR_VERSION=v0.4.0 sh install-oar.sh
```

```powershell
$env:OAR_GITHUB_PREFIX = 'https://gh-proxy.com/'
.\install-oar.ps1 -Version v0.4.0
```

If a prefix fails, retry the official URL or another independently administered source; do not keep switching proxies blindly. Enterprise teams can host the six archives and `checksums.txt` internally:

```bash
OAR_RELEASE_BASE_URL='https://artifacts.example.com/oar/v0.4.0' sh install-oar.sh
```

```powershell
.\install-oar.ps1 -Version v0.4.0 -ReleaseBaseUrl 'https://artifacts.example.com/oar/v0.4.0'
```

### Offline / air-gapped installation

1. On a connected machine, download the correct archive and `checksums.txt`.
2. Verify the SHA-256 values and, where required by your organization, scan the binary and verify provenance.
3. Copy the archive and trusted `checksums.txt` to the target machine.
4. Run the installer with the local archive and checksum file, or manually unpack and place `oar`/`oar.exe` on PATH.

```bash
OAR_ARCHIVE_FILE=/path/to/oar_v0.4.0_linux_amd64.tar.gz \
OAR_CHECKSUMS_FILE=/path/to/trusted/checksums.txt \
sh install-oar.sh
```

```powershell
.\install-oar.ps1 -Version v0.4.0 `
  -ArchiveFile C:\path\to\oar_v0.4.0_windows_amd64.zip `
  -ChecksumsFile C:\path\to\trusted\checksums.txt
```

`OAR_CHECKSUMS_FILE` supplies the expected hashes; it does not make an untrusted checksum file trustworthy. Without Go or a prebuilt binary, the alternative is to vendor the source and build with `CGO_ENABLED=0 go build ./cmd/oar` in a controlled build environment.

### Missing `oar`: project-local launcher (recommended)

Projects initialized by this release contain three tiny, committable scripts under `agent-rule/bin/`:

```text
agent-rule/bin/oar                 # Linux/macOS POSIX launcher
agent-rule/bin/oar.cmd             # Windows entry point
agent-rule/bin/oar-bootstrap.ps1   # Windows download/hash/exec helper
```

An agent does **not** need a global `oar`. From the project root it can run:

```powershell
# Windows
.\agent-rule\bin\oar.cmd status
```

```bash
# Linux/macOS
./agent-rule/bin/oar status
```

The launcher first uses `OAR_BIN`, then the per-user versioned cache, then an existing global installation. If none exists it selects GitHub/direct proxy routes, downloads the matching raw binary, verifies `checksums.txt` with built-in OS hashing, and executes it. Download progress goes to stderr so `--json` output remains clean. Commit only the scripts, never the downloaded binary. `oar sync` keeps them current and `oar sync --check` detects drift.

For restricted networks, set `OAR_LAUNCH_BASE` to a trusted local or internal release directory containing `oar_<version>_<os>_<arch>[.exe]` and `checksums.txt`; set `OAR_BIN=/absolute/path/to/oar` to use an existing executable. The embedded launcher version is bumped with each release.

For a machine-wide install without using the project launcher, both installers default to the latest release, select Windows/Linux/macOS × amd64/arm64, verify SHA-256, and install into a stable per-user global directory:

```powershell
# Windows: %LOCALAPPDATA%\Programs\oar, added to the user PATH when possible.
powershell -NoProfile -ExecutionPolicy Bypass -Command "iwr -useb https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1 | iex"
```

```bash
# Linux/macOS: ~/.local/bin, added to the active shell profile when possible.
curl -fsSL https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.sh | sh
```

Agents can print these commands with `oar bootstrap` (useful from a source checkout where a locally built binary exists but is not installed). Set `OAR_INSTALL_DIR` to override the location, or `OAR_NO_PATH_UPDATE=1` to leave shell/PATH configuration untouched.

### Version and automatic updates

```bash
oar --version          # current version
oar upgrade --check    # explicit check; --json is agent-friendly
oar upgrade            # download, verify, and replace now
oar upgrade --force    # reinstall the latest release
```

On the first normal invocation of a released binary, OAR checks once in the background and at most once every 24 hours afterward. It races direct GitHub and configured proxy routes, caches the fastest usable route, downloads the platform's raw binary, verifies `checksums.txt`, and stages it. The next invocation verifies the staged digest again and swaps the executable when safe. Failures are silent and non-blocking; the current binary keeps working.

- **Controls:** `OAR_NO_UPDATE=1` or `OAR_UPDATE_POLICY=off` disables background checks; `CI` and local `dev` builds also skip them. `OAR_UPDATE_MIRRORS` is a comma-separated route-prefix list, and `off` means direct GitHub only.
- **State:** cached route, check timestamps, and pending downloads live under the OS user-cache directory (`oar/`). Project files are never modified by an update.
- **Trust:** proxies only provide availability. SHA-256 verification does not independently authenticate a proxy that also supplies `checksums.txt`; use a trusted checksum channel or signed release verification for high-security environments.

Every release carries `checksums.txt` covering both archives and raw binaries, so manual or agent-driven replacement remains possible.

## Quick start

```bash
cd your-project
oar init --lang en --profile generic
oar domain list

# Fast path for a small change: tasks + one spec delta.
oar start readme-tweak --capability docs --scope "README.md"

# For cross-module/risky work, add streams, dependencies, and full documents.
oar propose core-spec --capability combat --stream combat --scope "src/core/**" --full
oar propose hit-feedback --capability combat --stream combat \
  --depends-on core-spec --scope "src/combat/feedback/**" --visual --full
oar graph                       # inspect streams, blockers, scope conflicts

# Edit tasks.md and specs/<capability>/spec.md. Proposal/design are optional.
oar validate hit-feedback
oar status hit-feedback --json

# Attach actual inspected evidence required by the domain.
oar evidence add hit-feedback --type screenshot --path ./capture.png --description "Hit feedback at 60 FPS"
oar evidence add hit-feedback --type log --path ./playtest.log --description "Playtest log: no console errors"

oar graph --strict              # CI: fail on scope conflicts or dependency problems
oar done hit-feedback --agent your-name   # validate + check remaining tasks + archive
oar history
oar recover                     # only after an interrupted archive/history write
oar doctor                      # diagnose drift, dependencies, and recovery state
```

`start` and `propose` only create templates; they do not turn them into approved requirements. `done` is a shortcut after real verification, not proof that tests ran. It validates first and still enforces dependency, evidence, merge, and archive safety. Use separate `oar validate`, `oar complete`, and `oar archive` commands when code review requires checkpoints.

### Core concepts

| Concept | Meaning |
| --- | --- |
| **Change package** | `agent-rule/<changes>/<id>/` with tasks, `change.json`, evidence, leases, capability deltas, and optional proposal/design documents. |
| **Requirement delta** | `specs/<capability>/spec.md` with named requirements; ADDED/MODIFIED upsert on archive and REMOVED deletes by name. |
| **Domain pack** | Declarative profile defining guidance and required evidence kinds. Built-in or project-local JSON. |
| **Stream** | Workstream label used to group related changes for coordination and reporting. |
| **Scope** | Relative paths/globs a change owns. `oar graph` flags overlaps between independent changes. |
| **Dependency** | Another change that must be archived before this change may archive. |
| **Evidence** | Files copied into the change with SHA-256, classified as primary or verification evidence. |
| **Lease** | Time-limited task ownership for parallel agents. Leases coordinate; they do not prove correctness. |

## Ship: from change to release in one command

`oar ship <change-id>` runs the chain declared in `project.json`. OAR never guesses a build system: you name the commands, so the same command works for a Unity player build, a Go CLI, or a docs deploy.

```json
{
  "ship": {
    "steps": [
      {"name": "build", "run": "go build -trimpath -o dist/oar.exe ./cmd/oar"},
      {"name": "test", "run": "go test ./... -count=1"},
      {"name": "publish", "run": "gh release create v0.4.0 dist/* --generate-notes"}
    ]
  }
}
```

- Stops at the first failing step, names it, and returns its exit code.
- Every step's output is attached to the change as `log` evidence, failures included.
- `--from <step>` resumes, `--dry-run` prints the resolved commands, `--json` reports per step.
- `--fast` archives on success, so a hotfix costs `oar start` plus `oar ship --fast`.
- `"evidence": false` opts out of log capture.

## Domain packs

A domain pack declares how a kind of work is verified. `init --profile` accepts any built-in or project-local pack; individual changes may override it with `propose --profile`.

| Pack | Category | Primary evidence | Verification evidence | Always required |
| --- | --- | --- | --- | --- |
| `generic` | software | screenshot, video | log, build | no |
| `software` | software | screenshot, video | log, build | no |
| `web` | software | screenshot, video | log, build | no |
| `docs` | docs | document, screenshot | log | no |
| `game` | game | screenshot, video | log, build | no |
| `unity` / `godot` / `ue5` | game | screenshot, video | log, build | no |
| `blender` | dcc | render, screenshot, video | log, build | **yes** |
| `art` | art | screenshot, render, video | log, document | **yes** |
| `animation` | art | video, render | log | **yes** |
| `audio` | media | audio | log | **yes** |
| `film` | media | video, render | log | **yes** |
| `ui` | software | screenshot, video | log, build | **yes** |
| `qa` | software | document, screenshot | log | **yes** |

“Always required” means evidence is enforced even if `--visual` is not passed—appropriate for Blender, art, animation, audio, film, UI, and QA work.

### Custom domain packs

Create `agent-rule/domains/<name>.json`, then activate it:

```json
{
  "name": "tabletop",
  "label": "Tabletop / board game",
  "category": "game",
  "description": "Rules, cards, and print-and-play assets.",
  "evidence": {
    "primary": ["document", "screenshot"],
    "verify": ["log"],
    "always": true
  },
  "guidance": "Record print size, component list, and rulebook version.",
  "design_hints": ["Component list", "Print resolution", "Playtest matrix"]
}
```

```bash
oar domain add ./tabletop.json     # validate and copy into agent-rule/domains/
oar domain list
oar domain show tabletop
oar domain use tabletop            # update project.json (project.md is untouched)
```

Supported evidence types are `screenshot`, `video`, `log`, `build`, `render`, `model`, `audio`, and `document`. Categories are `software`, `game`, `dcc`, `art`, `media`, `docs`, and `custom`.

## Divide and conquer

OAR models parallelism explicitly instead of hoping agents do not collide:

1. **Divide by stream and capability** — one change per independently verifiable outcome.
2. **Declare file ownership** — `--scope` accepts comma-separated relative paths or globs.
3. **Order merges with dependencies** — `--depends-on a,b`; `archive` refuses while a dependency is still active.
4. **Inspect the graph before parallel work** — `oar graph` shows streams, task progress, `blocked-by`, cycles, and overlapping scopes.
5. **Coordinate execution with leases** — `oar claim` / `oar complete` keep agents off each other's tasks.

```bash
oar propose ui-shell --capability ui --stream ui --scope "src/ui/**"
oar propose ui-theme --capability ui --stream ui \
  --depends-on ui-shell --scope "src/ui/theme/**"
oar graph --strict
```

Scope conflict detection is a conservative prefix/glob heuristic: `src/ui/**` conflicts with `src/ui/theme/**`, and exact patterns conflict. It is a planning aid, not a filesystem sandbox. `archive` enforces dependency order; `validate` rejects unknown dependencies, self-dependencies, and cycles.

### CI recipe

Commit `agent-rule/project.json`, `project.md`, specs, active/archived changes, history (if desired), and generated entry-point files. Do not commit `.oar-lock/` directories. Then run:

```bash
oar sync --check
oar validate --all
oar graph --strict
oar doctor
```

Run these from the repository root or a subdirectory; OAR discovers the project by walking upward. Archive merges should be reviewed in the same Git change as the implementation.

`oar init` detects the system language when `--lang` is omitted. Supported values are `en`, `zh-CN`, `zh-TW`, `ja`, and `ko`. `OAR_LANG` overrides detection.

Default logical directory mappings:

| Language | `specs` | `changes` | `archive` |
| --- | --- | --- | --- |
| en | `specs` | `changes` | `archive` |
| zh-CN | `规范` | `变更` | `归档` |
| zh-TW | `規範` | `變更` | `封存` |
| ja | `仕様` | `変更` | `アーカイブ` |
| ko | `사양` | `변경` | `보관` |

Do not rename these directories independently. Agents should resolve them through `project.json`.

## Parallel agent protocol

```bash
oar graph --strict
oar workflow add-combat --type team,loop
oar claim add-combat 1.1 --agent alpha --ttl 30m
oar context add-combat --agent alpha --task 1.1   # includes stream/deps/scope

# Work only on the assigned scope and verify the result.
oar complete add-combat 1.1 --agent alpha
oar next add-combat --agent alpha   # returns a task ID; it does not claim it
oar claim add-combat 2.1 --agent alpha --ttl 30m
oar release add-combat 2.1 --agent alpha
```

Leases prevent two active claims on the same task. Expired leases can be taken over. Task checkboxes remain the completion record; `complete` updates the assigned checkbox. Lease state is local coordination data, so run agents against the same working tree or synchronize the relevant files through your normal Git workflow.

For multiple clones/worktrees, commit and merge specification changes like any other project files. Do not assume a lease in one clone is visible in another.

## Evidence and multimodal workflows

Evidence is classified by kind, not by product:

| Kind | Typical use |
| --- | --- |
| `screenshot` | UI state, viewport, art review, QA evidence |
| `video` | gameplay, animation, interaction flow, cinematics |
| `render` | Blender/3D final or preview render, frame sequence |
| `model` | exported `.blend`/`.fbx`/`.gltf`/asset bundle under review |
| `audio` | SFX, music, voice, mix reference |
| `document` | art brief, QA report, test plan, print specification |
| `log` | console output, render log, playtest/QA execution log |
| `build` | engine build, package, export, or CI artifact summary |

Examples:

```bash
# Blender: always requires a render/screenshot/video plus log/build.
oar propose sculpt-helmet --profile blender --capability assets \
  --stream characters --scope "assets/characters/helmet/**"
oar evidence add sculpt-helmet --type render --path ./helmet.png --description "Final render, 128 samples"
oar evidence add sculpt-helmet --type log --path ./render.log --description "Blender 4.x Cycles render log"

# Art review: always requires visual evidence plus review notes or a QA log.
oar propose ui-pass --profile art --capability ui-art --scope "art/ui/**"
oar evidence add ui-pass --type screenshot --path ./menu.png --description "Reviewed 1440p menu"
oar evidence add ui-pass --type document --path ./review.md --description "Art review notes and revisions"

# Audio: always requires the audio file plus an import/mix log.
oar propose sword-sfx --profile audio --capability audio --scope "audio/sfx/**"
oar evidence add sword-sfx --type audio --path ./sword.wav --description "Final SFX, -14 LUFS"
oar evidence add sword-sfx --type log --path ./import.log --description "Engine import and mix log"
```

`validate` verifies evidence files exist and their SHA-256 hashes match, and enforces the domain's primary/verification lists. `context` tells agents to inspect the actual medium; if an agent cannot view images/video/audio/render output, it must state that limitation and request human or multimodal verification rather than claiming success.

Hashing detects accidental modification or missing files. It does not prove a screenshot is authentic, that a render is final, or that tests passed. Review evidence and use CI for reproducible verification.

## Agent consistency

`oar sync` writes the same managed block to every supported entry file:

| Agent | File |
| --- | --- |
| **Codex (highest priority)** | `AGENTS.md` |
| OpenCode | `AGENTS.md` (also reads `CLAUDE.md` as fallback) |
| Claude Code | `CLAUDE.md` |
| WorkBuddy / CodeBuddy | `CODEBUDDY.md` and `.codebuddy/rules/oar.md` |
| Gemini CLI | `GEMINI.md` |
| Aider | `CONVENTIONS.md` |
| GitHub Copilot | `.github/copilot-instructions.md` |
| Cursor | `.cursor/rules/oar.mdc` (`alwaysApply: true`) |
| Trae | `.trae/rules/oar.md` |
| Windsurf | `.windsurf/rules/oar.md` (`trigger: always_on`) |

```bash
oar sync --check   # CI / pre-handoff drift check
oar sync           # repair managed blocks
oar doctor         # combined drift + dependency + recovery diagnosis
```

Only content between `<!-- OAR:BEGIN ... -->` and `<!-- OAR:END -->` is replaced. Your own instructions outside those markers are preserved. `project.md` is team-authored and is never overwritten by `sync`. Entry files are generated guidance, not a guarantee that a vendor tool loads them; confirm your agent's discovery rules and version.

Add this to CI after running tests:

```bash
oar sync --check
```

## Command reference

Run `oar help` for the full local command list.

| Command | Purpose |
| --- | --- |
| `init [--global] [--profile <domain>]` | Create project/global configuration and directories |
| `domain list/show/add/use` | Inspect built-in/custom domain packs and switch the project domain |
| `start <id> --capability <name>` | Fast lightweight change: tasks + spec delta; accepts the same coordination flags as `propose` |
| `propose <id> --capability <name> [--full]` | Create a change; `--full` adds proposal/design; supports `--profile`, `--visual`, `--stream`, `--depends-on`, `--scope` |
| `status [id] [--json]` | List changes or task progress; JSON includes domain, stream, dependencies, and scope |
| `graph [--json] [--strict]` | Show workstreams, blocked-by dependencies, cycles, and scope conflicts |
| `show <id>` | Show proposal/design when present and tasks |
| `validate <id>` / `validate --all` | Check one or all active changes, dependencies, requirement structure, tasks, and evidence |
| `done <id>` | Validate, mark all remaining tasks complete, and archive in one step |
| `archive <id>` | Merge deltas, archive the change, append history; refuses active dependencies |
| `history [--limit N]` | Replay pending events and show recent history |
| `recover` | Finish/roll back interrupted archives and replay pending history |
| `evidence add/list` | Copy, checksum, and list evidence |
| `claim/release/complete/next` | Coordinate task ownership |
| `context <id>` | Build scoped context with global/project rules, boundaries, and evidence policy |
| `workflow <id> --type team,loop` | Add collaboration protocols |
| `sync [--check]` | Update or verify every agent entry-point block |
| `doctor [--json] [--strict]` | Diagnose drift, dependency problems, pending history, and interrupted archives |
| `upgrade` | Print the out-of-band update path (no network, no self-replace) |
| `ship <id> [--fast] [--from <step>] [--dry-run] [--json]` | Run the project's `ship.steps` chain and record evidence |

## Repository layout

```text
cmd/oar/                 CLI entry point
internal/cli/            Argument parsing and command output
internal/config/         Language, paths, and project config
internal/domain/         Built-in and project-local domain packs
internal/spec/           Requirement delta parsing and merging
internal/change/         Tasks, evidence, leases, graph, archive, history
internal/sync/           Managed agent entry-point blocks
internal/templates/      Change and workflow templates
website/                 Static bilingual official website and docs
```

## Development

```bash
CGO_ENABLED=0 go test ./... -count=1
CGO_ENABLED=0 go vet ./...
CGO_ENABLED=0 go build ./cmd/oar
```

Go 1.22+ is supported; the author's verified environment is Go 1.27.4 with `CGO_ENABLED=0`.

The website needs no npm install or build step. Serve `website/` with any static HTTP server.

## Scope and limitations

- Requirement parsing uses exact `## ADDED Requirements`, `## MODIFIED Requirements`, and `## REMOVED Requirements` sections with `### Requirement:` and `#### Scenario:` entries. Duplicate sections, duplicate names and unknown non-empty sections are rejected.
- Archiving merges named requirements into `agent-rule/<specs>/<capability>/spec.md` while preserving following H2 sections. A project-level lock serializes archives and baseline writes use atomic replacement. A recovery journal stores original baseline bytes and merged hashes. Ordinary failures before the directory rename restore all capabilities; after a crash, `oar recover` rolls back only unchanged merged baselines or completes an already-moved archive. If a baseline was manually edited after the crash, recovery stops rather than overwriting it. This is crash recovery for a local directory, not a multi-directory filesystem transaction or power-loss durability guarantee; commit/sync through Git for team recovery.
- Leases and evidence writes use locks for agents sharing one `agent-rule` directory; they are not distributed consensus, sandboxing, or agent process supervision. History writes that fail are retained in `history-pending.jsonl` and replayed by `oar history`. Archive history events carry stable IDs to avoid duplicate replay. An incomplete final JSON line is preserved in a `.incomplete-*` quarantine file before new appends; structurally complete but semantically invalid JSON still requires review.
- Domain packs and evidence policies are declarative. `oar` enforces file presence, required kinds, and SHA-256, but it cannot judge whether a render is good, whether art direction was followed, or whether a playtest was representative.
- Scope conflict detection is a conservative prefix/glob heuristic over declared metadata. It does not parse build graphs or lock the filesystem. Use it as a planning gate, not a sandbox.
- `depends_on` orders archive/merge. It does not block an agent from starting exploratory work; `oar graph` exposes active blockers and `archive` enforces them.
- Agent entry files follow each vendor's documented discovery mechanism as of this release. Vendors can change precedence or filenames; `oar doctor` checks OAR-managed drift, not vendor behavior.
- The CLI does not provide accounts, cloud sync, telemetry, or a model gateway.

## License

MIT. See [LICENSE](LICENSE).





