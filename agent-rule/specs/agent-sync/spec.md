# agent-sync Specification

## Purpose

agent-sync behavior and requirements.

## Requirements

### Requirement: Managed agent entry consistency

The system MUST write one managed block to every supported agent entry file while preserving content outside the OAR markers.

#### Scenario: Drift is detected

- **WHEN** a managed block is edited without running sync
- **THEN** `oar sync --check` and `oar doctor` report drift.

### Requirement: Supported agent matrix

The system MUST maintain documented entry files for Codex/OpenCode, Claude Code, WorkBuddy/CodeBuddy, Gemini, Aider, Copilot, Cursor, Trae, and Windsurf.

#### Scenario: Sync initializes a repository

- **WHEN** `oar init` or `oar sync` runs
- **THEN** all documented entry files exist with the managed block.

### Requirement: Drift detection and preservation

`sync --check` MUST compare agent entry content without treating CRLF/LF differences as drift. Generated files MUST use stable LF output, and the repository MUST declare normalized text handling so Windows and Linux checkouts produce identical managed blocks.

#### Scenario: Cross-platform CI

- **WHEN** a Windows checkout syncs agent files and Linux CI checks the same commit
- **THEN** `oar sync --check` reports no line-ending-only drift
