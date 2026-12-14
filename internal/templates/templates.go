package templates

import (
	"fmt"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/domain"
)

// ChangeInfo carries everything needed to render a change package.
type ChangeInfo struct {
	ID         string
	Capability string
	Profile    string
	Stream     string
	Visual     bool
	Full       bool
	DependsOn  []string
	Scope      []string
	Pack       domain.Pack
}

func (info ChangeInfo) requiresEvidence() bool {
	return info.Visual || info.Pack.Evidence.Always
}

func listOrDash(values []string) string {
	if len(values) == 0 {
		return "—"
	}
	return strings.Join(values, ", ")
}

func AgentsBlock(_ any) string {
	return `<!-- OAR:BEGIN managed by ` + "`oar sync`" + `; edits inside this block will be replaced -->
# OpenAgentRule

This repository uses OpenAgentRule for specification-driven development. The same managed block is written to every supported agent entry file, so Codex, Claude Code, OpenCode, WorkBuddy/CodeBuddy, Trae, Cursor, Copilot, Gemini, Windsurf, and Aider follow one rule set.

1. Read ` + "`agent-rule/project.json`" + ` to resolve the localized ` + "`specs`" + `, ` + "`changes`" + `, and ` + "`archive`" + ` directories. Never rename them ad hoc.
2. Default to the fast path: ` + "`oar start <change-id> --capability <name>`" + ` creates only tasks and a spec delta. Use ` + "`--full`" + ` for complex, cross-module, or high-risk work that genuinely needs proposal/design documents.
3. Write the smallest useful requirement delta. Names are merge keys; scenarios and MUST/SHALL are guidance, not a gate. Keep ` + "`stream`" + `, ` + "`depends_on`" + `, and ` + "`scope`" + ` explicit for parallel work, and run ` + "`oar graph`" + ` before parallel edits.
4. Claim tasks only when parallel ownership matters. After real verification, run ` + "`oar done <change-id>`" + ` to validate, complete remaining tasks, and archive in one step; use ` + "`oar validate`" + ` and ` + "`oar archive`" + ` separately when review requires checkpoints.
5. Evidence follows the domain pack: screenshots/videos/renders for visual work, logs/builds for execution proof, audio/model/document where applicable. Never invent verification. Run ` + "`oar sync --check`" + ` before handoff and preserve content outside the OAR markers.
6. Prefer the checked-in project launcher when ` + "`oar`" + ` is not on PATH:
   - Windows: ` + "`agent-rule\\bin\\oar.cmd <command>`" + `
   - Linux/macOS: ` + "`./agent-rule/bin/oar <command>`" + `
   The launcher automatically finds or downloads the verified platform binary into the user cache; commit the small launcher scripts, not a binary. Set OAR_BIN to an existing executable or OAR_LAUNCH_BASE to a trusted local/internal release directory when network is restricted.
   Global fallback installers: ` + "`https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1`" + ` (Windows) and ` + "`scripts/install.sh`" + ` (Unix). Released binaries check for updates in the background once/day; set OAR_NO_UPDATE=1 in restricted CI/offline environments.

Useful commands:

` + "```bash" + `
oar start <change-id> --capability <name>
oar context <change-id> --task <task-id>
oar graph --strict
oar done <change-id>
oar status
oar doctor
` + "```" + `
<!-- OAR:END -->`
}

// ProjectInstructions renders the team-authored project guidance for a domain.
func ProjectInstructions(pack domain.Pack) string {
	var hints strings.Builder
	for _, hint := range pack.DesignHints {
		fmt.Fprintf(&hints, "- %s\n", hint)
	}
	if hints.Len() == 0 {
		hints.WriteString("- Record the observable behavior and rollback path.\n")
	}
	return fmt.Sprintf(`# Project rules

This file contains team-authored guidance. Add architecture, coding standards, review policy, and exact test commands here. It is never replaced by `+"`oar sync`"+`.

## Domain: %s (%s, %s)

%s

%s

### Design checklist

%s
## Verification

- Add tests for behavior changes and run the project's existing quality checks.
- Record actual commands and results when useful; do not invent execution results.
- Keep parallel changes inside their declared scope; use `+"`oar graph`"+` to find overlap.
- Prefer the fast path. Do not write proposal/design ceremony unless the change is complex, risky, or needs review of alternatives.
`, pack.Label, pack.Name, pack.Category, strings.TrimSpace(pack.Description), strings.TrimSpace(pack.Guidance), hints.String())
}

func Proposal(info ChangeInfo) string {
	var evidence strings.Builder
	if info.requiresEvidence() {
		evidence.WriteString("\n## Required evidence\n\n")
		if info.Visual {
			evidence.WriteString("This change is marked visual. ")
		}
		fmt.Fprintf(&evidence, "The `%s` domain requires primary evidence (one of: %s)", info.Pack.Name, listOrDash(info.Pack.Evidence.Primary))
		if len(info.Pack.Evidence.Verify) > 0 {
			fmt.Fprintf(&evidence, " and verification evidence (one of: %s)", listOrDash(info.Pack.Evidence.Verify))
		}
		evidence.WriteString(".\n\n```bash\n")
		if len(info.Pack.Evidence.Primary) > 0 {
			fmt.Fprintf(&evidence, "oar evidence add %s --type %s --path <primary-file> --description \"what is visible\"\n", info.ID, info.Pack.Evidence.Primary[0])
		}
		if len(info.Pack.Evidence.Verify) > 0 {
			fmt.Fprintf(&evidence, "oar evidence add %s --type %s --path <verification-file> --description \"command and result\"\n", info.ID, info.Pack.Evidence.Verify[0])
		}
		evidence.WriteString("```\n")
	}
	return fmt.Sprintf(`# Change: %s

## Why

Describe the problem, the people affected, and the evidence that makes this worth doing.

## What changes

- Add the observable behavior.
- Call out breaking changes, migrations, and non-goals.

## Capabilities

- %s

## Workstream and boundaries

- Stream: %s
- Depends on: %s
- Scope: %s

State which files, assets, scenes, or documents this change owns. If two active changes overlap, split the work instead of editing the same files.

## Impact

- Affected code/assets:
- APIs/data/save compatibility:
- Risks and rollback:
%s`, info.ID, info.Capability, valueOrDash(info.Stream), listOrDash(info.DependsOn), listOrDash(info.Scope), evidence.String())
}

func Design(info ChangeInfo) string {
	var hints strings.Builder
	for _, hint := range info.Pack.DesignHints {
		fmt.Fprintf(&hints, "- %s\n", hint)
	}
	return fmt.Sprintf(`# Design: %s

## Context

Record constraints, current behavior, and relevant links.

## Decisions

Describe the chosen approach and alternatives considered.

## Boundaries

- Workstream: %s
- Depends on: %s
- Scope: %s

## Verification plan

- Automated checks:
- Manual checks:
- Expected observable result:

## %s specifics

%s

%s
`, info.ID, valueOrDash(info.Stream), listOrDash(info.DependsOn), listOrDash(info.Scope), info.Pack.Label, strings.TrimSpace(info.Pack.Guidance), hints.String())
}

func Tasks(info ChangeInfo) string {
	if !info.Full {
		return `# Tasks

- [ ] 1.1 Implement the smallest coherent change.
- [ ] 2.1 Run the relevant checks and record the result.

<!-- Edit freely. Stable numeric IDs keep parallel claims working. ` + "`oar done <change-id>`" + ` checks all boxes and archives. -->
`
	}
	return `# Tasks

## 0. Coordination

- [ ] 0.1 Read ` + "`oar graph`" + ` and confirm this change's scope does not overlap another active change.
- [ ] 0.2 Confirm every dependency is archived before merging spec deltas.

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

The change MUST describe a verifiable outcome for %s.

#### Scenario: Primary success path

- **WHEN** the documented trigger occurs
- **THEN** the expected observable result happens

<!-- For an existing requirement, move it to MODIFIED with the same name.
     For a small fix, delete unused sections and keep only the changed requirement.
     Names are the merge key; scenarios and MUST/SHALL are review guidance. -->
`, capability, capability)
}

func TeamWorkflow() string {
	return `# Parallel agent team protocol

Divide by stream, capability, and explicit file scope; then integrate through dependency order.

| Task | Owner | Scope / files | Depends on | Status |
| --- | --- | --- | --- | --- |
| 0.1 | unassigned | specs + design | — | open |
| 2.1 | unassigned | declared scope only | 0.1 | open |

1. Run ` + "`oar graph --strict`" + ` and resolve scope conflicts before parallel work.
2. Run ` + "`oar claim <change-id> <task-id> --agent <name>`" + ` before editing.
3. Run ` + "`oar context <change-id> --agent <name> --task <task-id>`" + ` and obey only the assigned scope.
4. Update task checkboxes only after actual verification.
5. Run ` + "`oar complete <change-id> <task-id> --agent <name>`" + `, then ` + "`oar next <change-id> --agent <name>`" + ` for another task.
6. Release abandoned work with ` + "`oar release ...`" + `. Expired leases can be claimed by another agent.

Leases coordinate work; they do not execute agents or prove correctness. Integrate through normal code review and CI.
`
}

func LoopWorkflow() string {
	return `# Loop development protocol

Use a short verify-fix loop for one task at a time.

1. Load the scoped requirement, design, and task context.
2. Make the smallest coherent change inside your declared scope.
3. Run the narrowest relevant check; then run the full quality gate before handoff.
4. If verification fails, record the actual failure, identify the cause, and fix it before another attempt.
5. Inspect the domain's required evidence (image/video/render/audio/log/build). Do not mark a task complete based only on self-report.
6. Stop when all assigned acceptance scenarios and evidence requirements pass, or when the same blocker persists and needs human input.

Each iteration should leave a concise result in tasks.md: command, pass/fail, and next action. Avoid unbounded retries and unrelated refactoring.
`
}

func valueOrDash(value string) string {
	if strings.TrimSpace(value) == "" {
		return "—"
	}
	return value
}
