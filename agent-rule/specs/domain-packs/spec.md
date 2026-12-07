# domain-packs Specification

## Purpose

domain-packs behavior and requirements.

## Requirements

### Requirement: Declarative domain packs

The system MUST resolve built-in and project-local domain packs and MUST enforce their declared primary and verification evidence policies.

#### Scenario: Blender work requires multimodal evidence

- **WHEN** a change uses the `blender` domain and records no evidence
- **THEN** validation fails until a render, screenshot, or video and a log or build are present.

### Requirement: Extensible project domains

The system MUST allow project-local JSON packs whose name does not shadow a built-in pack.

#### Scenario: Custom domain is used

- **WHEN** a valid project-local pack is added and selected
- **THEN** new changes inherit its evidence policy and guidance.
