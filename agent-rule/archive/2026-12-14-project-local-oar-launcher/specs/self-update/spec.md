## ADDED Requirements

### Requirement: Checked-in project launcher

`oar init` and `oar sync` MUST generate three committable launchers under the config directory's `bin/`: a POSIX `oar`, Windows `oar.cmd`, and `oar-bootstrap.ps1`. The launchers MUST locate an existing `OAR_BIN`, a per-user versioned cached binary, or a global installation before downloading. Downloads MUST use the matching OS/architecture raw release binary, verify SHA-256 against `checksums.txt` using built-in OS capabilities, and refuse execution on mismatch. Download diagnostics MUST go to stderr so machine-readable command output remains clean.

#### Scenario: No global oar in a fresh project

- **WHEN** an agent runs `agent-rule/bin/oar.cmd` on Windows or `./agent-rule/bin/oar` on Unix with no global oar and an empty user cache
- **THEN** the launcher downloads and verifies the pinned release, executes the requested command, and subsequent invocations reuse the cached binary

#### Scenario: Restricted internal network

- **WHEN** `OAR_LAUNCH_BASE` points to a trusted local/internal release directory and `OAR_BIN` is unset
- **THEN** the launcher uses that directory without contacting public mirrors and still verifies the checksum

### Requirement: Launcher drift detection

`sync --check` MUST report missing or stale project launcher scripts as drift, and `sync` MUST restore them while preserving executable permission on POSIX.

#### Scenario: Imported project lacks launchers

- **WHEN** an existing project runs `oar sync` after upgrading
- **THEN** all three launchers are added and become part of the reviewable Git diff
