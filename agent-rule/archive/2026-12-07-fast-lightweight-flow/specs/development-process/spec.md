## MODIFIED Requirements

### Requirement: Change-driven repository work

Every change to this repository SHOULD be represented by an OAR change package with tasks and a capability delta. Proposal and design documents are reserved for complex, risky, or cross-module work and MUST NOT be mandatory for routine fixes. The change MUST be validated and archived before it is considered complete.

#### Scenario: Starting small work quickly

- **WHEN** a contributor or agent begins a routine fix
- **THEN** `oar start` creates the minimal package and implementation proceeds without writing separate proposal/design documents

#### Scenario: Completing work

- **WHEN** verification has passed
- **THEN** `oar done` validates, completes remaining tasks, and archives the change into the main specs
