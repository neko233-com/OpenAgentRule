## MODIFIED Requirements

### Requirement: Missing-binary global bootstrap

Every managed agent entry point MUST include the direct Windows and Unix bootstrap commands, so an agent that encounters `oar: command not found` can install the CLI without first having a working `oar bootstrap` command.

#### Scenario: Agent has no oar binary

- **WHEN** an agent reads AGENTS.md, CLAUDE.md, Trae/Cursor/Windsurf rules, or another managed entry and finds that `oar` is unavailable
- **THEN** it has the platform install one-liner directly in context and can install, verify, and use the global binary when policy and network permit
