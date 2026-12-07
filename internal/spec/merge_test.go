package spec

import (
	"strings"
	"testing"
)

func TestMergeDeltaAddsModifiesAndRemovesNamedRequirements(t *testing.T) {
	baseline := `# combat Specification

## Purpose

Original purpose.

## Requirements

### Requirement: Health

Health MUST reach zero.

#### Scenario: Damage

- **WHEN** damage exceeds health
- **THEN** the actor is defeated

### Requirement: Old

Old behavior.
`
	delta := `## ADDED Requirements

### Requirement: Hit feedback

The system MUST show hit feedback.

#### Scenario: Hit

- **WHEN** a hit lands
- **THEN** feedback is visible

## MODIFIED Requirements

### Requirement: Health

Health MUST be clamped to zero.

#### Scenario: Lethal damage

- **WHEN** damage exceeds health
- **THEN** health remains zero

## REMOVED Requirements

### Requirement: Old

Remove obsolete behavior.
`
	result, err := Merge("combat", baseline, delta)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(result, "### Requirement: Old") {
		t.Fatal("removed requirement remains")
	}
	if strings.Count(result, "### Requirement: Health") != 1 || !strings.Contains(result, "clamped to zero") {
		t.Fatalf("modified requirement was not replaced exactly once:\n%s", result)
	}
	if !strings.Contains(result, "### Requirement: Hit feedback") || !strings.Contains(result, "## Purpose") {
		t.Fatalf("added requirement or purpose missing:\n%s", result)
	}
}

func TestParseRejectsDuplicateSectionsUnknownContentAndDuplicateNames(t *testing.T) {
	cases := map[string]string{
		"duplicate section": "## ADDED Requirements\n\n### Requirement: A\nMUST work.\n#### Scenario: S\n- WHEN x\n\n## ADDED Requirements\n\n### Requirement: B\nMUST work.\n#### Scenario: S\n- WHEN x\n",
		"unknown section":   "## ADDED Requirements\n\n### Requirement: A\nMUST work.\n#### Scenario: S\n- WHEN x\n\n## Random Notes\nDo not silently ignore this.\n",
		"duplicate name":    "## ADDED Requirements\n\n### Requirement: A\nMUST work.\n#### Scenario: S\n- WHEN x\n\n### Requirement: A\nMUST work again.\n#### Scenario: T\n- WHEN y\n",
	}
	for name, input := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := ParseDelta(input); err == nil {
				t.Fatal("expected parse error")
			}
		})
	}
}

func TestMergePreservesFollowingH2Section(t *testing.T) {
	baseline := "## Requirements\n\n### Requirement: Old\nOld body.\n\n#### Scenario: Old\n- WHEN x\n\n## Notes\n\nKeep this section.\n"
	result, err := Merge("core", baseline, "## REMOVED Requirements\n\n### Requirement: Old\nRemove.\n")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(result, "## Notes") || !strings.Contains(result, "Keep this section.") {
		t.Fatalf("following H2 section was lost:\n%s", result)
	}
}

func TestAddRequirementStaysBeforeFollowingH2(t *testing.T) {
	baseline := "## Requirements\n\n### Requirement: Old\nOld.\n\n#### Scenario: S\n- WHEN x\n\n## Notes\n\nKeep.\n"
	result, err := Merge("core", baseline, "## ADDED Requirements\n\n### Requirement: New\nMUST exist.\n\n#### Scenario: N\n- WHEN y\n")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Index(result, "### Requirement: New") > strings.Index(result, "## Notes") {
		t.Fatalf("new requirement landed after Notes:\n%s", result)
	}
}

func TestValidateDeltaUsesSoftConstraintsAndAllowsUpsert(t *testing.T) {
	delta := "## MODIFIED Requirements\n\n### Requirement: Missing\n\nReplacement without a scenario.\n"
	if err := ValidateDelta(delta, ""); err != nil {
		t.Fatalf("soft validation rejected a usable delta: %v", err)
	}
	merged, err := Merge("core", "", delta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(merged, "### Requirement: Missing") || !strings.Contains(merged, "Replacement without a scenario.") {
		t.Fatalf("MODIFIED should upsert into a missing baseline:\n%s", merged)
	}
}

func TestParseBareRequirementsAsUpsert(t *testing.T) {
	delta := "### Requirement: Quick fix\n\nThe CLI prints one concise line.\n"
	parsed, err := ParseDelta(delta)
	if err != nil {
		t.Fatal(err)
	}
	if len(parsed.Added) != 1 || parsed.Added[0].Name != "Quick fix" {
		t.Fatalf("unexpected parsed delta: %#v", parsed)
	}
	merged, err := Merge("cli", "", delta)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(merged, "### Requirement: Quick fix") {
		t.Fatalf("bare requirement was not merged:\n%s", merged)
	}
}
