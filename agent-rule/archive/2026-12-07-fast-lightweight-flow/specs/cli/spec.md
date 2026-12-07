## ADDED Requirements

### Requirement: One-command completion

The CLI MUST provide `oar done <change-id>` to validate a change, mark all incomplete tasks complete, and archive it through the existing dependency-checked archive flow.

#### Scenario: Verified work is finished quickly

- **WHEN** checks have actually run and the agent invokes `oar done`
- **THEN** the change is validated, remaining task checkboxes are marked complete, specs are merged, and the directory moves to archive

### Requirement: Fast start command

The CLI MUST provide `oar start` as an alias for the default lightweight proposal flow and MUST accept the same capability, profile, visual, stream, dependency, and scope options.

#### Scenario: Agent starts a small fix

- **WHEN** an agent runs `oar start fix-name --capability cli`
- **THEN** a minimal change package is created without proposal/design prompts
