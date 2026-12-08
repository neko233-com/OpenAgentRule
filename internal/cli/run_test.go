package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func runCLI(t *testing.T, cwd string, args ...string) (int, string, string) {
	t.Helper()
	var stdout, stderr bytes.Buffer
	code := Run(cwd, args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}

func TestInitProposeEvidenceArchiveAndHistory(t *testing.T) {
	root := filepath.Join(t.TempDir(), "game")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))

	code, out, errOut := runCLI(t, root, "init", "--lang", "zh-CN", "--profile", "unity")
	if code != 0 {
		t.Fatalf("init code=%d stdout=%s stderr=%s", code, out, errOut)
	}
	configBytes, err := os.ReadFile(filepath.Join(root, "agent-rule", "project.json"))
	if err != nil {
		t.Fatalf("read project config: %v", err)
	}
	var project map[string]any
	if err := json.Unmarshal(configBytes, &project); err != nil {
		t.Fatal(err)
	}
	dirs := project["dirs"].(map[string]any)
	if dirs["changes"] != "变更" || dirs["archive"] != "归档" || dirs["specs"] != "规范" {
		t.Fatalf("unexpected localized dirs: %#v", dirs)
	}
	if _, err := os.Stat(filepath.Join(root, "AGENTS.md")); err != nil {
		t.Fatalf("sync did not create AGENTS.md: %v", err)
	}
	if _, err := os.Stat(filepath.Join(root, "agent-rule", "规范")); err != nil {
		t.Fatal(err)
	}

	code, out, errOut = runCLI(t, root, "propose", "add-combat", "--capability", "combat", "--visual", "--full")
	if code != 0 {
		t.Fatalf("propose code=%d stdout=%s stderr=%s", code, out, errOut)
	}
	changeDir := filepath.Join(root, "agent-rule", "变更", "add-combat")
	for _, name := range []string{"proposal.md", "design.md", "tasks.md", "specs/combat/spec.md", "change.json"} {
		if _, err := os.Stat(filepath.Join(changeDir, filepath.FromSlash(name))); err != nil {
			t.Errorf("missing %s: %v", name, err)
		}
	}

	code, _, _ = runCLI(t, root, "validate", "add-combat")
	if code == 0 {
		t.Fatal("visual change without evidence should fail validation")
	}

	shot := filepath.Join(t.TempDir(), "combat.png")
	log := filepath.Join(t.TempDir(), "playtest.log")
	if err := os.WriteFile(shot, []byte("fake-png-for-hash-test"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(log, []byte("build and playtest passed"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLI(t, root, "evidence", "add", "add-combat", "--type", "screenshot", "--path", shot, "--description", "hit feedback at 60fps")
	if code != 0 {
		t.Fatalf("evidence screenshot: %d %s %s", code, out, errOut)
	}
	code, out, errOut = runCLI(t, root, "evidence", "add", "add-combat", "--type", "log", "--path", log, "--description", "Unity playtest log")
	if code != 0 {
		t.Fatalf("evidence log: %d %s %s", code, out, errOut)
	}
	code, out, errOut = runCLI(t, root, "validate", "add-combat")
	if code != 0 {
		t.Fatalf("validate with evidence: %d %s %s", code, out, errOut)
	}

	tasksPath := filepath.Join(changeDir, "tasks.md")
	tasks, err := os.ReadFile(tasksPath)
	if err != nil {
		t.Fatal(err)
	}
	completed := strings.ReplaceAll(string(tasks), "- [ ]", "- [x]")
	if err := os.WriteFile(tasksPath, []byte(completed), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLI(t, root, "archive", "add-combat")
	if code != 0 {
		t.Fatalf("archive: %d %s %s", code, out, errOut)
	}
	archived, err := filepath.Glob(filepath.Join(root, "agent-rule", "归档", "*add-combat"))
	if err != nil || len(archived) != 1 {
		t.Fatalf("archived dirs=%v err=%v", archived, err)
	}
	mainSpec, err := os.ReadFile(filepath.Join(root, "agent-rule", "规范", "combat", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSpec), "Requirement:") {
		t.Fatalf("requirement was not merged: %s", mainSpec)
	}
	history, err := os.ReadFile(filepath.Join(root, "agent-rule", "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(history), `"action":"archived"`) || !strings.Contains(string(history), "add-combat") {
		t.Fatalf("bad history: %s", history)
	}
	code, out, errOut = runCLI(t, root, "history")
	if code != 0 || !strings.Contains(out, "add-combat") {
		t.Fatalf("history command: %d %s %s", code, out, errOut)
	}
	if _, err := os.Stat(changeDir); !os.IsNotExist(err) {
		t.Fatalf("active change was not moved: %v", err)
	}
}

func TestProposeGraphDomainAndJSONStatus(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "base-work", "--capability", "core", "--stream", "core", "--scope", "src/core/**"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "ui-work", "--capability", "ui", "--stream", "ui", "--scope", "src/core/ui/**"); code != 0 {
		t.Fatal(errOut)
	}
	var statuses []struct {
		ID        string   `json:"id"`
		Stream    string   `json:"stream"`
		DependsOn []string `json:"depends_on"`
		Scope     []string `json:"scope"`
	}
	code, out, errOut := runCLI(t, root, "status", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	if err := json.Unmarshal([]byte(out), &statuses); err != nil {
		t.Fatalf("status JSON: %v\n%s", err, out)
	}
	if len(statuses) != 2 || statuses[1].Stream != "ui" || len(statuses[1].Scope) != 1 {
		t.Fatalf("unexpected status payload: %#v", statuses)
	}
	var graph struct {
		Changes []struct {
			ID        string   `json:"id"`
			BlockedBy []string `json:"blocked_by"`
		} `json:"changes"`
		Conflicts []struct {
			Change string `json:"change"`
			Other  string `json:"other"`
		} `json:"conflicts"`
		Problems []string `json:"problems"`
	}
	code, out, errOut = runCLI(t, root, "graph", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	if err := json.Unmarshal([]byte(out), &graph); err != nil {
		t.Fatalf("graph JSON: %v\n%s", err, out)
	}
	if len(graph.Conflicts) != 1 {
		t.Fatalf("expected one scope conflict: %s", out)
	}
	if code, _, _ := runCLI(t, root, "graph", "--strict"); code == 0 {
		t.Fatal("graph --strict should fail on scope conflict")
	}

	code, out, errOut = runCLI(t, root, "domain", "list", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	var domains []struct {
		Name   string `json:"name"`
		Origin string `json:"origin"`
	}
	if err := json.Unmarshal([]byte(out), &domains); err != nil {
		t.Fatalf("domain JSON: %v\n%s", err, out)
	}
	var blender, tabletop bool
	for _, item := range domains {
		if item.Name == "blender" && item.Origin == "builtin" {
			blender = true
		}
	}
	if !blender {
		t.Fatalf("blender missing from domain list: %s", out)
	}
	code, out, errOut = runCLI(t, root, "domain", "show", "blender")
	if code != 0 || !strings.Contains(out, "render") {
		t.Fatalf("domain show blender: %d %s %s", code, out, errOut)
	}

	custom := filepath.Join(t.TempDir(), "tabletop.json")
	payload := `{"name":"tabletop","label":"Tabletop","category":"game","description":"Cards and boards","evidence":{"primary":["document"],"verify":["log"],"always":true}}`
	// PowerShell 5 -Encoding utf8 writes a BOM; the CLI must accept it.
	if err := os.WriteFile(custom, []byte("\ufeff"+payload), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, root, "domain", "add", custom); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "domain", "use", "tabletop"); code != 0 {
		t.Fatal(errOut)
	}
	configBytes, err := os.ReadFile(filepath.Join(root, "agent-rule", "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(configBytes), `"profile": "tabletop"`) {
		t.Fatalf("project profile was not updated:\n%s", configBytes)
	}
	code, out, errOut = runCLI(t, root, "domain", "list", "--json")
	if code != 0 {
		t.Fatal(errOut)
	}
	if err := json.Unmarshal([]byte(out), &domains); err != nil {
		t.Fatal(err)
	}
	for _, item := range domains {
		if item.Name == "tabletop" && item.Origin == "project" {
			tabletop = true
		}
	}
	if !tabletop {
		t.Fatalf("custom domain missing: %s", out)
	}
	if code, _, _ := runCLI(t, root, "domain", "use", "missing-domain"); code == 0 {
		t.Fatal("unknown domain was accepted")
	}
}

func TestDoctorReportsAgentDriftAndStrictConflicts(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, out, errOut := runCLI(t, root, "doctor"); code != 0 {
		t.Fatalf("fresh project should be healthy: %d %s %s", code, out, errOut)
	}
	agentsPath := filepath.Join(root, "AGENTS.md")
	data, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	stale := strings.Replace(string(data), "oar graph", "old graph command", 1)
	if err := os.WriteFile(agentsPath, []byte(stale), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, _ := runCLI(t, root, "doctor", "--json")
	if code == 0 || !strings.Contains(out, "agent_drift") {
		t.Fatalf("doctor should report agent drift: %d %s", code, out)
	}
	if code, _, errOut := runCLI(t, root, "sync"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "a", "--capability", "core", "--scope", "src/**"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "b", "--capability", "core", "--scope", "src/ui/**"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "doctor", "--strict"); code == 0 {
		t.Fatalf("strict doctor should fail on scope conflict: %s", errOut)
	}
}

func TestVersionCommandReportsVersion(t *testing.T) {
	code, out, errOut := runCLI(t, ".", "--version")
	if code != 0 {
		t.Fatalf("version failed: %s", errOut)
	}
	if !strings.HasPrefix(out, "oar ") || strings.TrimSpace(out) == "oar" {
		t.Fatalf("unexpected version output: %q", out)
	}
}

func TestValidateAcceptsUTF8BOMFromPowerShell(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "bom-change", "--capability", "core"); code != 0 {
		t.Fatal(errOut)
	}
	dir := filepath.Join(root, "agent-rule", "changes", "bom-change")
	tasks := []byte("\ufeff- [x] 1.1 Done with BOM\r\n")
	if err := os.WriteFile(filepath.Join(dir, "tasks.md"), tasks, 0o644); err != nil {
		t.Fatal(err)
	}
	delta := []byte("\ufeff## ADDED Requirements\r\n\r\n### Requirement: BOM behavior\r\n\r\nThe system MUST accept BOM.\r\n\r\n#### Scenario: UTF-8 BOM\r\n- WHEN parsed\r\n- THEN it works\r\n")
	if err := os.WriteFile(filepath.Join(dir, "specs", "core", "spec.md"), delta, 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runCLI(t, root, "validate", "bom-change"); code != 0 {
		t.Fatalf("BOM validation failed: %d %s %s", code, out, errOut)
	}
}

func TestValidateAllAndJSONStatus(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "valid-one", "--capability", "core"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "broken-one", "--capability", "core"); code != 0 {
		t.Fatal(errOut)
	}
	if err := os.WriteFile(filepath.Join(root, "agent-rule", "changes", "broken-one", "tasks.md"), []byte("no stable task\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, root, "validate", "--all")
	if code == 0 || !strings.Contains(errOut, "broken-one") || !strings.Contains(out, "valid-one") {
		t.Fatalf("validate --all should report successes and failures: code=%d out=%s err=%s", code, out, errOut)
	}
	code, out, errOut = runCLI(t, root, "status", "--json")
	if code != 0 {
		t.Fatalf("status --json: %d %s", code, errOut)
	}
	var statuses []map[string]any
	if err := json.Unmarshal([]byte(out), &statuses); err != nil {
		t.Fatalf("status list is not a JSON array: %v\n%s", err, out)
	}
	if len(statuses) != 2 || statuses[0]["id"] != "broken-one" {
		t.Fatalf("unexpected status list: %#v", statuses)
	}
	if code, _, errOut = runCLI(t, root, "validate", "valid-one"); code != 0 {
		t.Fatal(errOut)
	}
}

func TestClaimLeaseAndContext(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "parallel-work", "--capability", "net"); code != 0 {
		t.Fatal(errOut)
	}

	code, _, errOut := runCLI(t, root, "claim", "parallel-work", "1.1", "--agent", "alpha", "--ttl", "30m")
	if code != 0 {
		t.Fatalf("first claim: %d %s", code, errOut)
	}
	code, _, _ = runCLI(t, root, "claim", "parallel-work", "1.1", "--agent", "beta", "--ttl", "30m")
	if code == 0 {
		t.Fatal("second agent claimed a live lease")
	}
	code, out, errOut := runCLI(t, root, "context", "parallel-work", "--agent", "alpha", "--task", "1.1")
	if code != 0 || !strings.Contains(out, "1.1") || !strings.Contains(out, "proposal") {
		t.Fatalf("owner context: %d %s %s", code, out, errOut)
	}
	code, _, _ = runCLI(t, root, "context", "parallel-work", "--agent", "beta", "--task", "1.1")
	if code == 0 {
		t.Fatal("non-owner received leased task context")
	}
	code, _, errOut = runCLI(t, root, "complete", "parallel-work", "1.1", "--agent", "alpha")
	if code != 0 {
		t.Fatalf("complete: %d %s", code, errOut)
	}
	code, _, _ = runCLI(t, root, "claim", "parallel-work", "1.1", "--agent", "beta")
	if code == 0 {
		t.Fatal("completed task was claimed again")
	}

	if code, _, errOut := runCLI(t, root, "workflow", "parallel-work", "--type", "team,loop"); code != 0 {
		t.Fatal(errOut)
	}
	changeDir := filepath.Join(root, "agent-rule", "changes", "parallel-work")
	for _, name := range []string{"team.md", "loop.md"} {
		if _, err := os.Stat(filepath.Join(changeDir, name)); err != nil {
			t.Errorf("missing workflow %s: %v", name, err)
		}
	}
}

func TestStartAndDoneUseLightweightFlow(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	if code, _, errOut := runCLI(t, root, "init", "--lang", "en"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, errOut := runCLI(t, root, "start", "quick-fix", "--capability", "cli")
	if code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	dir := filepath.Join(root, "agent-rule", "changes", "quick-fix")
	for _, name := range []string{"proposal.md", "design.md"} {
		if _, err := os.Stat(filepath.Join(dir, name)); !os.IsNotExist(err) {
			t.Fatalf("lightweight start should not create %s", name)
		}
	}
	delta := "### Requirement: Quick fix\n\nThe CLI prints one concise line.\n"
	if err := os.WriteFile(filepath.Join(dir, "specs", "cli", "spec.md"), []byte(delta), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut = runCLI(t, root, "done", "quick-fix", "--agent", "dogfood")
	if code != 0 {
		t.Fatalf("done: %d %s %s", code, out, errOut)
	}
	archived, err := filepath.Glob(filepath.Join(root, "agent-rule", "archive", "*quick-fix"))
	if err != nil || len(archived) != 1 {
		t.Fatalf("archived=%v err=%v", archived, err)
	}
	mainSpec, err := os.ReadFile(filepath.Join(root, "agent-rule", "specs", "cli", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(mainSpec), "### Requirement: Quick fix") {
		t.Fatalf("bare requirement was not merged:\n%s", mainSpec)
	}
}

func TestSyncPreservesUserContentAndDetectsDrift(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	agentsPath := filepath.Join(root, "AGENTS.md")
	original, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	withCustom := "# Team-specific instructions\n\nUse conventional commits.\n\n" + string(original)
	if err := os.WriteFile(agentsPath, []byte(withCustom), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runCLI(t, root, "sync", "--check"); code != 0 {
		t.Fatalf("check after user prepend: %d %s %s", code, out, errOut)
	}
	if err := os.WriteFile(agentsPath, []byte(strings.Replace(withCustom, "oar start", "deleted command", 1)), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, _ := runCLI(t, root, "sync", "--check"); code == 0 {
		t.Fatal("drift was not detected")
	}
	code, out, errOut := runCLI(t, root, "sync")
	if code != 0 {
		t.Fatalf("sync: %d %s %s", code, out, errOut)
	}
	updated, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(updated), "Use conventional commits.") || !strings.Contains(string(updated), "oar done") || !strings.Contains(string(updated), "oar doctor") {
		t.Fatalf("sync did not preserve custom content and restore current commands:\n%s", updated)
	}
	cursor, err := os.ReadFile(filepath.Join(root, ".cursor", "rules", "oar.mdc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(cursor), "---\nalwaysApply: true\n---") {
		t.Fatalf("Cursor rule missing alwaysApply frontmatter:\n%s", cursor)
	}
}

func TestTaskContextIncludesGlobalRules(t *testing.T) {
	home := t.TempDir()
	t.Setenv("OAR_HOME", home)
	t.Setenv("OAR_LANG", "en")
	root := t.TempDir()
	if code, _, errOut := runCLI(t, root, "init", "--global", "--lang", "en"); code != 0 {
		t.Fatal(errOut)
	}
	if err := os.WriteFile(filepath.Join(home, "project.md"), []byte("# Global\n\nAlways run security checks.\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "inherit-global", "--capability", "core"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, errOut := runCLI(t, root, "context", "inherit-global", "--agent", "alpha")
	if code != 0 || !strings.Contains(out, "Always run security checks") {
		t.Fatalf("global rule missing from task context: %d %s %s", code, out, errOut)
	}
}

func TestExpiredLeaseCanBeTakenOver(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "propose", "takeover", "--capability", "core"); code != 0 {
		t.Fatal(errOut)
	}
	if code, _, errOut := runCLI(t, root, "claim", "takeover", "1.1", "--agent", "old", "--ttl", "1ns"); code != 0 {
		t.Fatal(errOut)
	}
	code, out, errOut := runCLI(t, root, "claim", "takeover", "1.1", "--agent", "new", "--ttl", "30m")
	if code != 0 {
		t.Fatalf("expired lease should be takeover-able: %d %s %s", code, out, errOut)
	}
}

func TestEvidenceRejectsTraversalChangeID(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	t.Setenv("OAR_LANG", "en")
	if code, _, errOut := runCLI(t, root, "init"); code != 0 {
		t.Fatal(errOut)
	}
	source := filepath.Join(t.TempDir(), "evidence.log")
	if err := os.WriteFile(source, []byte("log"), 0o644); err != nil {
		t.Fatal(err)
	}
	code, _, _ := runCLI(t, root, "evidence", "add", "../escape", "--type", "log", "--path", source, "--description", "must reject")
	if code == 0 {
		t.Fatal("traversal change ID was accepted")
	}
	if _, err := os.Stat(filepath.Join(root, "agent-rule", "escape")); !os.IsNotExist(err) {
		t.Fatalf("evidence escaped changes directory: %v", err)
	}
}

func TestGlobalInitAndFallback(t *testing.T) {
	home := t.TempDir()
	t.Setenv("OAR_HOME", home)
	project := t.TempDir()
	code, out, errOut := runCLI(t, project, "init", "--global", "--lang", "en")
	if code != 0 {
		t.Fatalf("global init: %d %s %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(home, "project.json")); err != nil {
		t.Fatalf("global config missing: %v", err)
	}
	if code, out, errOut := runCLI(t, project, "context"); code != 0 || !strings.Contains(out, "Global rules") {
		t.Fatalf("global context fallback: %d %s %s", code, out, errOut)
	}
}

func setShipSteps(t *testing.T, root string, steps []map[string]string) {
	t.Helper()
	path := filepath.Join(root, "agent-rule", "project.json")
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	doc["ship"] = map[string]any{"steps": steps}
	payload, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, append(payload, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestShipRunsDeclaredChainAndRecordsEvidence(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	if code, out, errOut := runCLI(t, root, "init", "--lang", "en"); code != 0 {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "start", "ship-demo", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	setShipSteps(t, root, []map[string]string{
		{"name": "build", "run": "echo ship-build-ok"},
		{"name": "test", "run": "echo ship-test-ok"},
	})
	code, out, errOut := runCLI(t, root, "ship", "ship-demo")
	if code != 0 {
		t.Fatalf("ship: %d %s %s", code, out, errOut)
	}
	for _, marker := range []string{"ship-build-ok", "ship-test-ok", "Shipped ship-demo"} {
		if !strings.Contains(out, marker) {
			t.Errorf("missing %q in output:\n%s", marker, out)
		}
	}
	evidence, err := os.ReadFile(filepath.Join(root, "agent-rule", "changes", "ship-demo", "evidence.json"))
	if err != nil {
		t.Fatalf("evidence: %v", err)
	}
	if !strings.Contains(string(evidence), "ship: build") {
		t.Errorf("step log not attached: %s", evidence)
	}
}

func TestShipStopsAtFirstFailure(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	if code, out, errOut := runCLI(t, root, "init", "--lang", "en"); code != 0 {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "start", "ship-fail", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	setShipSteps(t, root, []map[string]string{
		{"name": "build", "run": "echo before"},
		{"name": "test", "run": "exit 3"},
		{"name": "publish", "run": "echo after"},
	})
	code, out, errOut := runCLI(t, root, "ship", "ship-fail")
	if code == 0 {
		t.Fatalf("ship should fail: %s", out)
	}
	if !strings.Contains(errOut, "test") {
		t.Errorf("failure should name the step: %s", errOut)
	}
	if strings.Contains(out, "after") {
		t.Errorf("later steps must not run:\n%s", out)
	}
	evidence, err := os.ReadFile(filepath.Join(root, "agent-rule", "changes", "ship-fail", "evidence.json"))
	if err != nil {
		t.Fatalf("failed step log missing: %v", err)
	}
	if !strings.Contains(string(evidence), "ship: test") {
		t.Errorf("failed step log not attached: %s", evidence)
	}
}

func TestShipWithoutChainExplainsWhereToDeclare(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	if code, out, errOut := runCLI(t, root, "init", "--lang", "en"); code != 0 {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "start", "no-chain", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	code, _, errOut := runCLI(t, root, "ship", "no-chain")
	if code == 0 {
		t.Fatal("ship without steps must fail")
	}
	if !strings.Contains(errOut, "ship.steps") {
		t.Errorf("error should name the config key: %s", errOut)
	}
}

func TestShipDryRunPrintsWithoutRunning(t *testing.T) {
	root := filepath.Join(t.TempDir(), "proj")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	if code, out, errOut := runCLI(t, root, "init", "--lang", "en"); code != 0 {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "start", "dry", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	setShipSteps(t, root, []map[string]string{{"name": "publish", "run": "echo should-not-run"}})
	code, out, errOut := runCLI(t, root, "ship", "dry", "--dry-run")
	if code != 0 {
		t.Fatalf("dry-run: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "publish: echo should-not-run") {
		t.Errorf("dry run should print the command: %s", out)
	}
	if strings.Contains(out, "Shipped") {
		t.Errorf("dry run must not execute: %s", out)
	}
}
