## MODIFIED Requirements

### Requirement: Drift detection and preservation

`sync --check` MUST compare agent entry content without treating CRLF/LF differences as drift. Generated files MUST use stable LF output, and the repository MUST declare normalized text handling so Windows and Linux checkouts produce identical managed blocks.

#### Scenario: Cross-platform CI

- **WHEN** a Windows checkout syncs agent files and Linux CI checks the same commit
- **THEN** `oar sync --check` reports no line-ending-only drift
