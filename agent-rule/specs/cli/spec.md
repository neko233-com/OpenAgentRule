# cli Specification

## Purpose

cli behavior and requirements.

## Requirements

### Requirement: Single-binary command surface

OpenAgentRule MUST provide project initialization, change management, evidence, coordination, graph, recovery, and diagnostic commands from a single Go binary without requiring npm or Node.js at runtime.

#### Scenario: Initialize a clean repository

- **WHEN** `oar init` runs in a repository without project configuration
- **THEN** it creates `project.json`, localized directories, `project.md`, and the supported agent entry files.

### Requirement: Machine-readable status and graph

The CLI MUST provide structured JSON for status and the coordination graph.

#### Scenario: Status JSON is consumable

- **WHEN** `oar status --json` runs without a change ID
- **THEN** it emits a JSON array whose entries include id, capability, profile, stream, task counts, dependencies, and scope.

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
