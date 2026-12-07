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

	code, out, errOut = runCLI(t, root, "propose", "add-combat", "--capability", "combat", "--visual")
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
	if err := os.WriteFile(agentsPath, []byte(strings.Replace(withCustom, "oar propose", "deleted command", 1)), 0o644); err != nil {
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
	if !strings.Contains(string(updated), "Use conventional commits.") || !strings.Contains(string(updated), "oar propose") {
		t.Fatalf("sync did not preserve custom content and restore block:\n%s", updated)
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
