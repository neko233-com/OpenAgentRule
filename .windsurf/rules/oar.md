---
trigger: always_on
---

<!-- OAR:BEGIN managed by `oar sync`; edits inside this block will be replaced -->
# OpenAgentRule

This repository uses OpenAgentRule for specification-driven development. The same managed block is written to every supported agent entry file, so Codex, Claude Code, OpenCode, WorkBuddy/CodeBuddy, Trae, Cursor, Copilot, Gemini, Windsurf, and Aider follow one rule set.

1. Read `agent-rule/project.json` to resolve the localized `specs`, `changes`, and `archive` directory names. Never translate or rename these directories ad hoc.
2. Before editing, inspect the active change and its `specs/` delta. Use `oar context <change-id> --agent <name> --task <task-id>` when a task is assigned.
3. Divide work by explicit boundaries: read `stream`, `depends_on`, and `scope` in `change.json`, and run `oar graph` before parallel work. Do not edit files outside your change scope.
4. Use `oar claim` before parallel work, `oar complete` after verification, and `oar validate <change-id>` before claiming completion. In CI, run `oar validate --all` and `oar graph --strict`.
5. Evidence follows the domain pack: screenshots/videos/renders for visual work, logs/builds for execution proof, audio/model/document where applicable. A textual “tested” claim is not evidence.
6. Never archive before dependencies are archived. Run `oar sync --check` before handoff and leave content outside the OAR markers untouched.

Useful commands:

```bash
oar status
oar graph
oar propose <change-id> --capability <name>
oar validate --all
oar archive <change-id>
oar history
oar recover
```
<!-- OAR:END -->
