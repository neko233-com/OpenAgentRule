package templates

import (
	"fmt"
	"strings"
)

func AgentsBlock(p any) string {
	return `<!-- OAR:BEGIN managed by ` + "`oar sync`" + `; edits inside this block will be replaced -->
# OpenAgentRule

This repository uses OpenAgentRule for specification-driven development.

1. Read ` + "`agent-rule/project.json`" + ` to resolve the localized ` + "`specs`" + `, ` + "`changes`" + `, and ` + "`archive`" + ` directory names. Never translate or rename these directories ad hoc.
2. Before changing code, inspect the relevant active change under the configured changes directory and its ` + "`specs/`" + ` delta. Use ` + "`oar context <change-id> --agent <name> --task <task-id>`" + ` when a task is assigned.
3. Keep proposal, design, tasks, and requirement deltas current. Implement only scoped tasks; do not overwrite another agent's files or claims.
4. Use ` + "`oar claim`" + ` before parallel work, ` + "`oar complete`" + ` after verification, and ` + "`oar validate <change-id>`" + ` before claiming completion.
5. For Unity, Godot, Unreal, UI, VFX, animation, audio, or other visual changes, inspect the referenced screenshot/video and logs. Record evidence with ` + "`oar evidence add`" + `; a textual “tested” claim is not enough.
6. Run ` + "`oar sync --check`" + ` before handoff. Leave user content outside the OAR managed markers untouched.

Useful commands:

` + "```bash" + `
oar status
oar propose <change-id> --capability <name>
oar validate <change-id>
oar archive <change-id>
oar history
` + "```" + `
<!-- OAR:END -->`
}

func ProjectInstructions(profile string) string {
	profile = strings.ToLower(profile)
	extra := ""
	switch profile {
	case "unity":
		extra = `
## Unity / game evidence

- Record the Unity version, render pipeline, target platform, and test scene in design.md.
- Enter Play Mode or run a player build when relevant. Inspect Console errors and warnings.
- For visual or gameplay changes, attach at least one screenshot or video and one log/build report before archiving.
- Do not modify generated .meta files indiscriminately. Keep scene, prefab, animation, and asset changes scoped and explain them in the change.
`
	case "godot":
		extra = `
## Godot / game evidence

- Record the Godot version, renderer, target platform, and test scene in design.md.
- Run the relevant scene and check the Debugger/Output for script and shader errors.
- For visual or gameplay changes, attach at least one screenshot or video and one log/build report before archiving.
- Avoid formatting unrelated .tscn, .tres, or imported assets; document intentional resource and input-map changes.
`
	case "ue5":
		extra = `
## Unreal Engine 5 / game evidence

- Record the UE version, build configuration, target platform, map, and relevant plugins in design.md.
- Use PIE or a packaged build for verification. Save logs and include GPU crash or validation output when present.
- For visual or gameplay changes, attach at least one screenshot or video and one log/build report before archiving.
- Coordinate .umap, .uasset, Blueprint, and config edits; avoid unrelated resave/changelist noise.
`
	default:
		extra = `
## Verification

- Add tests for behavior changes and run the project's existing quality checks.
- Record actual commands and results in tasks.md or the change evidence; do not invent execution results.
`
	}
	return "# Project rules\n\nThis file contains team-authored guidance. Add architecture, coding standards, review policy, and exact test commands here. It is never replaced by `oar sync`.\n" + extra
}

func Proposal(id, capability, profile string, visual bool) string {
	visualLine := ""
	if visual {
		visualLine = "\n## Multimodal acceptance\n\nThis is a visual/gameplay change. Attach and inspect at least one screenshot or video plus a log or build report before archive.\n"
	}
	return fmt.Sprintf(`# Change: %s

## Why

Describe the problem, the people affected, and the evidence that makes this worth doing.

## What changes

- Add the observable behavior.
- Call out breaking changes, migrations, and non-goals.

## Capabilities

- %s

## Impact

- Affected code/assets:
- APIs/data/save compatibility:
- Risks and rollback:
%s`, id, capability, visualLine)
}

func Design(id, profile string) string {
	engine := map[string]string{"unity": "Unity", "godot": "Godot", "ue5": "Unreal Engine 5"}[profile]
	if engine == "" {
		engine = "the target"
	}
	return fmt.Sprintf(`# Design: %s

## Context

Record constraints, current behavior, and relevant links.

## Decisions

Describe the chosen approach and alternatives considered.

## Verification plan

- Automated checks:
- Manual checks:
- Expected observable result:

## %s specifics

Record exact version, target platform, test scene/map, asset scope, performance budget, and console/log checks where applicable.
`, id, engine)
}

func Tasks(id string) string {
	return `# Tasks

## 1. Specification

- [ ] 1.1 Review the current capability spec and define testable requirements.
- [ ] 1.2 Complete proposal, design, impact, and verification plan.

## 2. Implementation

- [ ] 2.1 Implement the scoped behavior.
- [ ] 2.2 Add or update focused tests and documentation.

## 3. Verification and handoff

- [ ] 3.1 Run checks and record actual results.
- [ ] 3.2 Validate requirements, scenarios, and required evidence.
- [ ] 3.3 Review scope, release notes, and rollback.

<!-- Task IDs are stable. ` + "`oar claim`" + ` stores leases separately; checkboxes remain the completion record. -->
`
}

func Delta(capability string) string {
	return fmt.Sprintf(`# %s Specification Delta

## ADDED Requirements

### Requirement: Observable outcome

The system MUST describe a verifiable outcome for %s.

#### Scenario: Primary success path

- **WHEN** the documented trigger occurs
- **THEN** the expected observable result happens

## MODIFIED Requirements

<!-- Optional. Include the complete replacement requirement and its scenarios. -->

## REMOVED Requirements

<!-- Optional. State the requirement and migration/reason. -->
`, capability, capability)
}

func TeamWorkflow() string {
	return `# Parallel agent team protocol

Assign one owner to each task and keep file boundaries explicit.

| Task | Owner | Scope / files | Depends on | Status |
| --- | --- | --- | --- | --- |
| 1.1 | unassigned | specs + design | — | open |
| 2.1 | unassigned | implementation | 1.1 | open |

1. Run ` + "`oar claim <change-id> <task-id> --agent <name>`" + ` before editing.
2. Run ` + "`oar context <change-id> --agent <name> --task <task-id>`" + ` and obey only the assigned scope.
3. Update task checkboxes only after actual verification.
4. Run ` + "`oar complete <change-id> <task-id> --agent <name>`" + `, then ` + "`oar next <change-id> --agent <name>`" + ` for another task.
5. Release abandoned work with ` + "`oar release ...`" + `. Expired leases can be claimed by another agent.

Leases coordinate work; they do not execute agents or prove correctness. Integrate through normal code review and CI.
`
}

func LoopWorkflow() string {
	return `# Loop development protocol

Use a short verify-fix loop for one task at a time.

1. Load the scoped requirement, design, and task context.
2. Make the smallest coherent change.
3. Run the narrowest relevant check; then run the full quality gate before handoff.
4. If verification fails, record the actual failure, identify the cause, and fix it before another attempt.
5. Inspect visual evidence or logs for game/UI work. Do not mark a task complete based only on self-report.
6. Stop when all assigned acceptance scenarios and evidence requirements pass, or when the same blocker persists and needs human input.

Each iteration should leave a concise result in tasks.md: command, pass/fail, and next action. Avoid unbounded retries and unrelated refactoring.
`
}
