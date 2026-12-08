package templates

import (
	"strings"
	"testing"

	"github.com/neko233-com/OpenAgentRule/internal/domain"
)

func TestAgentsBlockIsSelfContained(t *testing.T) {
	block := AgentsBlock(nil)
	if !strings.HasPrefix(block, "<!-- OAR:BEGIN") {
		t.Fatalf("missing opening marker: %.40s", block)
	}
	if !strings.HasSuffix(block, "<!-- OAR:END -->") {
		t.Fatalf("missing closing marker: %s", block[len(block)-40:])
	}
	for _, want := range []string{"oar start", "oar graph", "oar done", "oar sync --check"} {
		if !strings.Contains(block, want) {
			t.Errorf("agent instructions must mention %q", want)
		}
	}
}

func TestProjectInstructionsUsesDomainHints(t *testing.T) {
	pack := domain.Pack{
		Name:        "unity",
		Label:       "Unity",
		Category:    "game",
		Description: "Engine project.",
		Guidance:    "Keep scenes small.",
		DesignHints: []string{"Name the scene", "State the frame budget"},
	}
	text := ProjectInstructions(pack)
	for _, want := range []string{"Domain: Unity (unity, game)", "Keep scenes small.", "Name the scene", "State the frame budget", "## Verification"} {
		if !strings.Contains(text, want) {
			t.Errorf("project instructions missing %q", want)
		}
	}
	if !strings.Contains(text, "never replaced by") {
		t.Error("team-authored section must state it is not overwritten")
	}
}

func TestProjectInstructionsFallsBackToDefaultHint(t *testing.T) {
	text := ProjectInstructions(domain.Pack{Name: "generic", Label: "Generic", Category: "software"})
	if !strings.Contains(text, "Record the observable behavior and rollback path.") {
		t.Fatalf("default hint missing:\n%s", text)
	}
}

func TestProposalOmitsEvidenceWhenNotRequired(t *testing.T) {
	text := Proposal(ChangeInfo{ID: "add-x", Capability: "core"})
	if strings.Contains(text, "Required evidence") {
		t.Fatalf("evidence section should be absent: %s", text)
	}
	for _, want := range []string{"# Change: add-x", "- core", "- Stream: —", "- Depends on: —", "- Scope: —"} {
		if !strings.Contains(text, want) {
			t.Errorf("proposal missing %q", want)
		}
	}
}

func TestProposalListsEvidenceCommands(t *testing.T) {
	info := ChangeInfo{
		ID:         "add-visual",
		Capability: "combat",
		Stream:     "combat",
		Visual:     true,
		DependsOn:  []string{"core-spec"},
		Scope:      []string{"src/combat/**", "art/**"},
		Pack: domain.Pack{
			Name:     "unity",
			Evidence: domain.Policy{Primary: []string{"screenshot"}, Verify: []string{"log"}},
		},
	}
	text := Proposal(info)
	for _, want := range []string{
		"## Required evidence",
		"This change is marked visual.",
		"oar evidence add add-visual --type screenshot",
		"oar evidence add add-visual --type log",
		"- Stream: combat",
		"- Depends on: core-spec",
		"- Scope: src/combat/**, art/**",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("proposal missing %q", want)
		}
	}
}

func TestProposalHonoursAlwaysEvidencePolicy(t *testing.T) {
	info := ChangeInfo{ID: "ship-doc", Capability: "docs", Pack: domain.Pack{
		Name:     "docs",
		Evidence: domain.Policy{Primary: []string{"document"}, Always: true},
	}}
	text := Proposal(info)
	if !strings.Contains(text, "--type document") {
		t.Fatalf("always-policy should require evidence: %s", text)
	}
	if strings.Contains(text, "--type log") {
		t.Fatalf("no verification evidence was declared: %s", text)
	}
}

func TestDesignAndTasksVariants(t *testing.T) {
	fast := Tasks(ChangeInfo{ID: "quick"})
	if strings.Contains(fast, "## 0. Coordination") {
		t.Fatal("fast path must stay two tasks")
	}
	if !strings.Contains(fast, "1.1") || !strings.Contains(fast, "2.1") {
		t.Fatalf("fast tasks missing ids: %s", fast)
	}
	full := Tasks(ChangeInfo{ID: "big", Full: true})
	for _, want := range []string{"## 0. Coordination", "## 1. Specification", "## 3. Verification and handoff"} {
		if !strings.Contains(full, want) {
			t.Errorf("full tasks missing %q", want)
		}
	}
	design := Design(ChangeInfo{ID: "big", Pack: domain.Pack{Label: "Unity", Guidance: "Frame budget", DesignHints: []string{"Name the level"}}})
	for _, want := range []string{"# Design: big", "Unity specifics", "Frame budget", "Name the level"} {
		if !strings.Contains(design, want) {
			t.Errorf("design missing %q", want)
		}
	}
}

func TestDeltaAndWorkflows(t *testing.T) {
	delta := Delta("combat")
	if !strings.Contains(delta, "# combat Specification Delta") || !strings.Contains(delta, "## ADDED Requirements") {
		t.Fatalf("delta header wrong: %s", delta)
	}
	team := TeamWorkflow()
	for _, want := range []string{"oar claim", "oar complete", "oar graph --strict", "oar release"} {
		if !strings.Contains(team, want) {
			t.Errorf("team workflow missing %q", want)
		}
	}
	loop := LoopWorkflow()
	for _, want := range []string{"verify-fix loop", "required evidence", "Avoid unbounded retries"} {
		if !strings.Contains(loop, want) {
			t.Errorf("loop workflow missing %q", want)
		}
	}
}
