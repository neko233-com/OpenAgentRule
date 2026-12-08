# ship Specification Delta

## ADDED Requirements

### Requirement: One-command fix-to-release chain

`oar ship <change-id>` MUST run the project's declared build, test, package, and publish steps in order, MUST stop at the first failure, and MUST return a non-zero exit code in that case.

#### Scenario: A step fails

- **WHEN** the build step exits non-zero
- **THEN** later steps do not run, the failing step name and its output are reported, and the command exits non-zero

#### Scenario: Whole chain passes

- **WHEN** every step exits zero
- **THEN** the command reports each step's duration and leaves the change ready to archive

### Requirement: Steps are declared, not hard-coded

Ship steps MUST resolve from `project.json` `ship.steps` first and from the change's domain pack second, and MUST fail with a message naming both locations when neither declares a chain.

#### Scenario: Project overrides pack defaults

- **WHEN** a project declares its own `ship.steps`
- **THEN** the pack defaults are ignored entirely

#### Scenario: No chain declared

- **WHEN** neither the project nor the pack declares steps
- **THEN** `oar ship` refuses to run and prints both the config key and the pack name to edit

### Requirement: Ship results become evidence

Ship MUST record each step's combined output as `log` evidence on the change, and MUST record produced artifacts under `dist/` as `build` evidence, including for failed steps when output exists.

#### Scenario: Failed publish is diagnosable

- **WHEN** the publish step fails
- **THEN** its log is attached to the change before the command returns

### Requirement: Fast game path

`oar ship --fast` MUST skip proposal and design ceremony, run the declared chain, and archive the change on success, so a game fix reaches a release in two commands.

#### Scenario: Hotfix to published build

- **WHEN** a developer runs `oar ship <change-id> --fast` on a change with complete tasks
- **THEN** validation, build, package, publish, and archive complete without further prompts

#### Scenario: Dry run

- **WHEN** `--dry-run` is set
- **THEN** resolved commands are printed and nothing executes

### Requirement: Domain-neutral by construction

The ship chain MUST NOT assume a game engine, a language, or a hosting provider; any project that can express its release as shell commands MUST be able to ship through the same command.

#### Scenario: Non-game project ships

- **WHEN** a documentation or web project declares `ship.steps`
- **THEN** `oar ship` runs them with the same evidence and exit-code behaviour as a game project
