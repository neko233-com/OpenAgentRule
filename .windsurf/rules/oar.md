---
trigger: always_on
---

<!-- OAR:BEGIN managed by `oar sync`; edits inside this block will be replaced -->
# OpenAgentRule

This repository uses OpenAgentRule for specification-driven development. The same managed block is written to every supported agent entry file, so Codex, Claude Code, OpenCode, WorkBuddy/CodeBuddy, Trae, Cursor, Copilot, Gemini, Windsurf, and Aider follow one rule set.

1. Read `agent-rule/project.json` to resolve the localized `specs`, `changes`, and `archive` directories. Never rename them ad hoc.
2. Default to the fast path: `oar start <change-id> --capability <name>` creates only tasks and a spec delta. Use `--full` for complex, cross-module, or high-risk work that genuinely needs proposal/design documents.
3. Write the smallest useful requirement delta. Names are merge keys; scenarios and MUST/SHALL are guidance, not a gate. Keep `stream`, `depends_on`, and `scope` explicit for parallel work, and run `oar graph` before parallel edits.
4. Claim tasks only when parallel ownership matters. After real verification, run `oar done <change-id>` to validate, complete remaining tasks, and archive in one step; use `oar validate` and `oar archive` separately when review requires checkpoints.
5. Evidence follows the domain pack: screenshots/videos/renders for visual work, logs/builds for execution proof, audio/model/document where applicable. Never invent verification. Run `oar sync --check` before handoff and preserve content outside the OAR markers.
6. Prefer the checked-in project launcher when `oar` is not on PATH:
   - Windows: `agent-rule\bin\oar.cmd <command>`
   - Linux/macOS: `./agent-rule/bin/oar <command>`
   The launcher automatically finds or downloads the verified platform binary into the user cache; commit the small launcher scripts, not a binary. Set OAR_BIN to an existing executable or OAR_LAUNCH_BASE to a trusted local/internal release directory when network is restricted.
   Global fallback installers: `https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1` (Windows) and `scripts/install.sh` (Unix). Released binaries check for updates in the background once/day; set OAR_NO_UPDATE=1 in restricted CI/offline environments.

Useful commands:

```bash
oar start <change-id> --capability <name>
oar context <change-id> --task <task-id>
oar graph --strict
oar done <change-id>
oar status
oar doctor
```
<!-- OAR:END -->
