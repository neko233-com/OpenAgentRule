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

### Requirement: Generic positioning with first-class multimodal evidence

Product documentation MUST present OAR as a domain-neutral specification tool whose default is the `generic` pack, and MUST describe multimodal work (games, 3D, art, animation, audio, film, UI/QA) as a supported class of repository rather than the product's premise.

#### Scenario: A non-game reader opens the README or website

- **WHEN** a reader evaluates OAR for a web, docs, data, or library project
- **THEN** the opening copy, feature list, and FAQ establish that nothing assumes a game engine, and that the same change model applies

#### Scenario: A multimodal repository evaluates OAR

- **WHEN** a game, 3D, or media repository evaluates OAR
- **THEN** documentation states which evidence kinds are recorded and how the tool stays light on such repositories

### Requirement: Lightweight and fast claims are concrete

Documentation SHOULD state the measurable cost of running OAR — single static binary size, per-command latency, absence of a daemon, and absence of network calls on the normal path — instead of vague "lightweight" wording.

#### Scenario: Performance claim check

- **WHEN** a reader asks how heavy OAR is
- **THEN** the README states the release binary size and that ordinary commands neither contact the network nor start a background service

### Requirement: Release version is consistent everywhere

A release MUST update the default version in both installers, the install examples in the README, and the website handbook, and MUST publish archives whose names and checksums match that version.

#### Scenario: Installer default matches the published tag

- **WHEN** a user runs `install.ps1` or `install.sh` without `-Version`
- **THEN** it resolves the tag that was actually released, and `checksums.txt` contains an entry for its archive

### Requirement: Observable outcome

The change MUST describe a verifiable outcome for release.

#### Scenario: Primary success path

- **WHEN** the documented trigger occurs
- **THEN** the expected observable result happens

<!-- For an existing requirement, move it to MODIFIED with the same name.
     For a small fix, delete unused sections and keep only the changed requirement.
     Names are the merge key; scenarios and MUST/SHALL are review guidance. -->
