# OpenAgentRule

**One rule system for every agent, every teammate, and every engine.**

OpenAgentRule (`oar`) is a spec-driven development CLI in the spirit of OpenSpec, with first-class support for localized rule directories, parallel agent task leases, team/loop protocols, and multimodal evidence for games and interactive software.

It is a local, Git-friendly coordination layer—not a hosted agent orchestrator. It does not call model APIs or execute agents for you.

## Why OAR

- **Single Go binary** for Windows, macOS, and Linux. No npm, Node, Python, or runtime package manager required.
- **Project + global rules** with `agent-rule/project.json` and `~/.agent-rule/project.md`.
- **Language-independent paths**: each teammate can use English, Simplified/Traditional Chinese, Japanese, or Korean directory names while sharing stable logical keys.
- **Spec delta workflow**: proposal, design, tasks, capability deltas, validation, archive, requirement merge, and append-only JSONL history.
- **Parallel agents**: atomic task leases with TTL, scoped context, completion/release/next-task commands, and team/loop workflow templates.
- **Game and multimodal evidence**: Unity, Godot, and UE5 profiles; screenshots, video, logs, and builds are copied into the change and checksummed.
- **Team consistency**: managed blocks in `AGENTS.md`, `CLAUDE.md`, `.trae/rules/oar.md`, and `.cursor/rules/oar.mdc`, preserving content outside the markers and detecting drift with `--check`.

## Install

### Go

```bash
go install github.com/neko233-com/OpenAgentRule/cmd/oar@latest
```

### Release archives

Download the archive for your platform from [GitHub Releases](https://github.com/neko233-com/OpenAgentRule/releases). Release assets are produced by the tag workflow; available versions and checksums are listed with each release.

No curl/PowerShell install script is provided yet.

## Quick start

```bash
cd your-project
oar init --lang en --profile generic
oar propose add-combat --capability combat --visual

# Complete proposal.md, design.md, tasks.md, and specs/combat/spec.md.
oar validate add-combat
oar status add-combat

# For a visual change, attach actual inspected evidence.
oar evidence add add-combat --type screenshot --path ./capture.png --description "Hit feedback at 60 FPS"
oar evidence add add-combat --type log --path ./playtest.log --description "Unity playtest: no console errors"

oar archive add-combat
oar history
```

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
oar workflow add-combat --type team,loop
oar claim add-combat 1.1 --agent alpha --ttl 30m
oar context add-combat --agent alpha --task 1.1

# Work only on the assigned scope and verify the result.
oar complete add-combat 1.1 --agent alpha
oar next add-combat --agent alpha   # returns a task ID; it does not claim it
oar claim add-combat 2.1 --agent alpha --ttl 30m
oar release add-combat 2.1 --agent alpha
```

Leases prevent two active claims on the same task. Expired leases can be taken over. Task checkboxes remain the completion record; `complete` updates the assigned checkbox. Lease state is local coordination data, so run agents against the same working tree or synchronize the relevant files through your normal Git workflow.

For multiple clones/worktrees, commit and merge specification changes like any other project files. Do not assume a lease in one clone is visible in another.

## Game projects

Use `--profile unity`, `--profile godot`, or `--profile ue5` during `init`. Profiles add engine-specific verification guidance.

A `--visual` change must include:

- at least one `screenshot` or `video`;
- at least one `log` or `build`.

`validate` verifies that evidence files exist and their SHA-256 hashes match. `context` instructs agents to inspect visual evidence and read logs; if an agent cannot view images/video, it must say so and request multimodal or human verification rather than claiming success.

Evidence hashing detects accidental modification or missing files; it does not prove that a screenshot is authentic or that tests passed. Review evidence and use CI for reproducible verification.

## Rule synchronization

```bash
oar sync --check   # CI / pre-handoff drift check
oar sync           # repair managed blocks
```

Only content between `<!-- OAR:BEGIN ... -->` and `<!-- OAR:END -->` is replaced. Your own instructions outside those markers are preserved. `project.md` is team-authored and is never overwritten by `sync`.

Add this to CI after running tests:

```bash
oar sync --check
```

## Command reference

Run `oar help` for the full local command list.

| Command | Purpose |
| --- | --- |
| `init [--global]` | Create project/global configuration and directories |
| `propose <id> --capability <name> [--visual]` | Create a change from templates |
| `status [id] [--json]` | List changes or task progress |
| `show <id>` | Show proposal, design, and tasks |
| `validate <id>` | Check required files, requirements, tasks, and evidence |
| `archive <id>` | Merge deltas, archive the change, append history |
| `history [--limit N]` | Show recent local history events |
| `evidence add/list` | Copy, checksum, and list evidence |
| `claim/release/complete/next` | Coordinate task ownership |
| `context <id>` | Build scoped agent context with global/project rules |
| `workflow <id> --type team,loop` | Add collaboration protocols |
| `sync [--check]` | Update or verify agent entry-point blocks |

## Repository layout

```text
cmd/oar/                 CLI entry point
internal/cli/            Argument parsing and command output
internal/config/         Language, paths, and project config
internal/spec/           Requirement delta parsing and merging
internal/change/         Tasks, evidence, leases, archive, history
internal/sync/           Managed agent entry-point blocks
internal/templates/      Change and workflow templates
website/                 Static bilingual official website and docs
```

## Development

```bash
go test ./... -count=1
go vet ./...
go build ./cmd/oar
```

The website needs no npm install or build step. Serve `website/` with any static HTTP server.

## Scope and limitations

- Requirement parsing uses exact `## ADDED Requirements`, `## MODIFIED Requirements`, and `## REMOVED Requirements` sections with `### Requirement:` and `#### Scenario:` entries. Duplicate sections, duplicate names and unknown non-empty sections are rejected.
- Archiving merges named requirements into `agent-rule/<specs>/<capability>/spec.md` while preserving following H2 sections. A project-level lock serializes archives and baseline writes use atomic replacement. Multi-capability archive is not a single filesystem transaction: if a later write fails, earlier merged baselines may remain and the active change is not moved. Inspect the error before retrying.
- Leases and evidence writes use locks for agents sharing one `agent-rule` directory; they are not distributed consensus, sandboxing, or agent process supervision. History writes that fail are retained in `history-pending.jsonl` and replayed by `oar history`.
- The CLI does not provide accounts, cloud sync, telemetry, or a model gateway.
- No claim of official deep integration with every AI coding tool. Supported targets are the documented Markdown rule entry points.

## License

MIT. See [LICENSE](LICENSE).
