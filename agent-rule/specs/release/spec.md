# release Specification

## Purpose

release behavior and requirements.

## Requirements

### Requirement: Independent product positioning

Product documentation MUST describe OpenAgentRule on its own terms and MUST NOT define the product by comparison with another specification tool.

#### Scenario: Documentation audit

- **WHEN** a reader opens the README or the official website
- **THEN** the positioning, feature claims, and FAQ explain OAR's own model without naming another specification tool.

### Requirement: Self-hosted specification source

This repository MUST maintain its own OAR project configuration, capability specs, archived changes, and CI self-checks.

#### Scenario: CI enforces the project's own rules

- **WHEN** CI runs for a push or pull request
- **THEN** it builds the OAR binary and runs `oar sync --check`, `oar validate --all`, `oar graph --strict`, and `oar doctor`.
