package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// newProject initialises a throwaway project and returns its root.
func newProject(t *testing.T) string {
	t.Helper()
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	code, out, errOut := runCLI(t, root, "init", "--lang", "en", "--profile", "generic")
	if code != 0 {
		t.Fatalf("init: %d %s %s", code, out, errOut)
	}
	return root
}

func changePath(root, id string) string {
	return filepath.Join(root, "agent-rule", "changes", id)
}

func TestHelpAndUpgradePrintGuidance(t *testing.T) {
	root := t.TempDir()
	code, out, errOut := runCLI(t, root)
	if code != 0 || !strings.Contains(out, "Usage: oar <command>") || !strings.Contains(out, "oar init") {
		t.Fatalf("help: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "Install and update:") {
		t.Fatalf("help must describe install and update behavior: %s", out)
	}
	if strings.Contains(out, "out of band, no network") {
		t.Fatalf("help still describes the removed no-network updater: %s", out)
	}
	for _, flag := range []string{"--help", "-h", "help"} {
		code, out, _ := runCLI(t, root, flag)
		if code != 0 || !strings.Contains(out, "Usage: oar <command>") {
			t.Fatalf("%s: %d %s", flag, code, out)
		}
	}
	// Keep the explicit upgrade test offline: dev builds only resolve metadata
	// and report the latest release, without downloading or replacing.
	t.Setenv("OAR_NO_UPDATE", "1")
	t.Setenv("OAR_UPDATE_BASE", t.TempDir())
	code, out, errOut = runCLI(t, root, "bootstrap")
	if code != 0 {
		t.Fatalf("bootstrap: %d %s %s", code, out, errOut)
	}
	for _, want := range []string{"install.ps1", "install.sh", "OAR_NO_UPDATE=1"} {
		if !strings.Contains(out, want) {
			t.Errorf("bootstrap output missing %q:\n%s", want, out)
		}
	}
}

func TestUnknownCommandAndUsageErrors(t *testing.T) {
	root := newProject(t)
	cases := [][]string{
		{"not-a-command"},
		{"status", "a", "b"},
		{"validate"},
		{"graph", "extra"},
		{"show"},
		{"recover", "extra"},
		{"sync", "extra"},
		{"evidence"},
		{"evidence", "list"},
		{"evidence", "list", "a", "b"},
		{"evidence", "bogus", "x"},
		{"claim", "only-one"},
		{"claim", "a", "1", "--agent", "me", "--ttl", "not-a-duration"},
		{"release", "a", "1"},
		{"complete", "a", "1"},
		{"next", "a"},
		{"context", "a", "b"},
		{"workflow", "a", "b"},
		{"upgrade", "--watch"},
	}
	for _, args := range cases {
		code, out, errOut := runCLI(t, root, args...)
		if code == 0 {
			t.Errorf("%v should fail; stdout=%s stderr=%s", args, out, errOut)
		}
		if strings.TrimSpace(errOut) == "" && strings.TrimSpace(out) == "" {
			t.Errorf("%v produced no diagnostic", args)
		}
	}
}

func TestStatusListAndDetailModes(t *testing.T) {
	root := newProject(t)
	code, out, _ := runCLI(t, root, "status")
	if code != 0 || !strings.Contains(out, "No active changes") {
		t.Fatalf("empty status: %d %s", code, out)
	}
	code, out, _ = runCLI(t, root, "status", "--json")
	if code != 0 {
		t.Fatalf("empty json status: %d %s", code, out)
	}
	var empty []map[string]any
	if err := json.Unmarshal([]byte(out), &empty); err != nil {
		t.Fatalf("empty status json: %v (%s)", err, out)
	}
	if len(empty) != 0 {
		t.Fatalf("expected no changes: %s", out)
	}

	if code, out, errOut := runCLI(t, root, "start", "add-core", "--capability", "core", "--scope", "src/**", "--stream", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	code, out, _ = runCLI(t, root, "status")
	if code != 0 || !strings.Contains(out, "add-core") || !strings.Contains(out, "visual=false") {
		t.Fatalf("list status: %d %s", code, out)
	}
	code, out, _ = runCLI(t, root, "status", "add-core")
	for _, want := range []string{"Change: add-core", "Capability: core", "Stream: core", "Scope: src/**", "Tasks:"} {
		if !strings.Contains(out, want) {
			t.Errorf("detail status missing %q:\n%s", want, out)
		}
	}
	code, out, _ = runCLI(t, root, "status", "add-core", "--json")
	if code != 0 {
		t.Fatalf("json detail: %d %s", code, out)
	}
	var status map[string]any
	if err := json.Unmarshal([]byte(out), &status); err != nil {
		t.Fatal(err)
	}
	if status["id"] != "add-core" || status["capability"] != "core" {
		t.Fatalf("unexpected status payload: %s", out)
	}
	if code, _, _ := runCLI(t, root, "status", "missing-change"); code == 0 {
		t.Fatal("unknown change should fail")
	}
}

func TestShowPrintsChangeDocuments(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "propose", "add-doc", "--capability", "docs", "--full"); code != 0 {
		t.Fatalf("propose: %d %s %s", code, out, errOut)
	}
	code, out, _ := runCLI(t, root, "show", "add-doc")
	if code != 0 {
		t.Fatalf("show: %d", code)
	}
	for _, want := range []string{"===== proposal.md =====", "===== design.md =====", "===== tasks.md =====", "# Change: add-doc"} {
		if !strings.Contains(out, want) {
			t.Errorf("show missing %q", want)
		}
	}
	if code, _, _ := runCLI(t, root, "show", "../escape"); code == 0 {
		t.Fatal("show must reject path traversal")
	}
	code, out, _ = runCLI(t, root, "show", "no-such-change")
	if code != 0 || strings.TrimSpace(out) != "" {
		t.Fatalf("missing change should print nothing: %d %q", code, out)
	}
}

func TestLeaseLifecycleReleaseCompleteNext(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "lease-flow", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "claim", "lease-flow", "1.1", "--agent", "alpha", "--ttl", "5m"); code != 0 {
		t.Fatalf("claim: %d %s %s", code, out, errOut)
	}
	code, out, errOut := runCLI(t, root, "complete", "lease-flow", "1.1", "--agent", "alpha")
	if code != 0 || !strings.Contains(out, "Task 1.1 marked complete") {
		t.Fatalf("complete: %d %s %s", code, out, errOut)
	}
	code, out, errOut = runCLI(t, root, "next", "lease-flow", "--agent", "alpha")
	if code != 0 || !strings.Contains(out, "Claim with: oar claim lease-flow") {
		t.Fatalf("next: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "claim", "lease-flow", "2.1", "--agent", "beta"); code != 0 {
		t.Fatalf("claim 2.1: %d %s %s", code, out, errOut)
	}
	code, out, errOut = runCLI(t, root, "release", "lease-flow", "2.1", "--agent", "beta")
	if code != 0 || !strings.Contains(out, "Lease released") {
		t.Fatalf("release: %d %s %s", code, out, errOut)
	}
}

func TestWorkflowAndEvidenceListing(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "flow", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	code, out, errOut := runCLI(t, root, "workflow", "flow", "--type", "team,loop")
	if code != 0 || !strings.Contains(out, "team.md") || !strings.Contains(out, "loop.md") {
		t.Fatalf("workflow: %d %s %s", code, out, errOut)
	}
	code, out, _ = runCLI(t, root, "workflow", "flow")
	if code != 0 || !strings.Contains(out, "already exist") {
		t.Fatalf("workflow rerun: %d %s", code, out)
	}

	code, out, _ = runCLI(t, root, "evidence", "list", "flow")
	if code != 0 || !strings.Contains(out, "No evidence recorded") {
		t.Fatalf("empty evidence list: %d %s", code, out)
	}
	log := filepath.Join(t.TempDir(), "run.log")
	if err := os.WriteFile(log, []byte("ok"), 0o644); err != nil {
		t.Fatal(err)
	}
	if code, out, errOut := runCLI(t, root, "evidence", "add", "flow", "--type", "log", "--path", log, "--description", "pipeline green", "--agent", "alpha"); code != 0 {
		t.Fatalf("evidence add: %d %s %s", code, out, errOut)
	}
	code, out, _ = runCLI(t, root, "evidence", "list", "flow")
	if code != 0 || !strings.Contains(out, "log") || !strings.Contains(out, "pipeline green") {
		t.Fatalf("evidence list: %d %s", code, out)
	}
	if code, _, _ := runCLI(t, root, "evidence", "add", "flow", "--type", "bogus", "--path", log); code == 0 {
		t.Fatal("unknown evidence type must fail")
	}
}

func TestGraphJSONAndStrictConflict(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "a-change", "--capability", "core", "--scope", "src/**"); code != 0 {
		t.Fatalf("start a: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "start", "b-change", "--capability", "core", "--scope", "src/**"); code != 0 {
		t.Fatalf("start b: %d %s %s", code, out, errOut)
	}
	code, out, _ := runCLI(t, root, "graph", "--json")
	if code != 0 {
		t.Fatalf("graph json: %d %s", code, out)
	}
	var payload map[string]any
	if err := json.Unmarshal([]byte(out), &payload); err != nil {
		t.Fatalf("graph json invalid: %v (%s)", err, out)
	}
	if code, out, errOut := runCLI(t, root, "graph", "--strict"); code == 0 {
		t.Fatalf("scope conflict must fail strict mode: %s %s", out, errOut)
	}
}

func TestRecoverReportsCleanState(t *testing.T) {
	root := newProject(t)
	code, out, errOut := runCLI(t, root, "recover")
	if code != 0 || !strings.Contains(out, "Recovery complete") {
		t.Fatalf("recover: %d %s %s", code, out, errOut)
	}
}

func TestDomainShowAddAndUse(t *testing.T) {
	root := newProject(t)
	code, out, _ := runCLI(t, root, "domain", "list")
	if code != 0 || !strings.Contains(out, "generic") {
		t.Fatalf("domain list: %d %s", code, out)
	}
	code, out, _ = runCLI(t, root, "domain", "show", "generic")
	if code != 0 || !strings.Contains(strings.ToLower(out), "generic") {
		t.Fatalf("domain show: %d %s", code, out)
	}
	custom := filepath.Join(t.TempDir(), "docs-pack.json")
	pack := `{"name":"docs-pack","label":"Docs Pack","category":"docs","description":"docs","evidence":{"primary":["document"]}}`
	if err := os.WriteFile(custom, []byte(pack), 0o644); err != nil {
		t.Fatal(err)
	}
	code, out, errOut := runCLI(t, root, "domain", "add", custom)
	if code != 0 {
		t.Fatalf("domain add: %d %s %s", code, out, errOut)
	}
	code, out, _ = runCLI(t, root, "domain", "show", "docs-pack")
	if code != 0 || !strings.Contains(out, "Docs Pack") {
		t.Fatalf("custom domain show: %d %s", code, out)
	}
	code, out, errOut = runCLI(t, root, "domain", "use", "docs-pack")
	if code != 0 {
		t.Fatalf("domain use: %d %s %s", code, out, errOut)
	}
	data, err := os.ReadFile(filepath.Join(root, "agent-rule", "project.json"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), `"profile": "docs-pack"`) {
		t.Fatalf("profile not switched: %s", data)
	}
	if code, _, _ := runCLI(t, root, "domain", "use", "unknown-pack"); code == 0 {
		t.Fatal("unknown domain must be rejected")
	}
}

func TestDoneCompletesTasksAndArchives(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "2026-12-08-dated-change", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	code, out, errOut := runCLI(t, root, "done", "2026-12-08-dated-change", "--agent", "alpha")
	if code != 0 {
		t.Fatalf("done: %d %s %s", code, out, errOut)
	}
	// A change id that already carries a date must not get a second one.
	archived := filepath.Join(root, "agent-rule", "archive", "2026-12-08-dated-change")
	if info, err := os.Stat(archived); err != nil || !info.IsDir() {
		entries, _ := os.ReadDir(filepath.Join(root, "agent-rule", "archive"))
		var names []string
		for _, entry := range entries {
			names = append(names, entry.Name())
		}
		t.Fatalf("expected %s, found %v", archived, names)
	}
	if code, _, _ := runCLI(t, root, "done", "2026-12-08-dated-change"); code == 0 {
		t.Fatal("archiving twice must fail")
	}
}

func TestDatedChangeIDsKeepOneDatePrefix(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "undated-change", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "done", "undated-change"); code != 0 {
		t.Fatalf("done: %d %s %s", code, out, errOut)
	}
	matches, err := filepath.Glob(filepath.Join(root, "agent-rule", "archive", "*-undated-change"))
	if err != nil || len(matches) != 1 {
		t.Fatalf("archived=%v err=%v", matches, err)
	}
	base := filepath.Base(matches[0])
	if strings.Count(base, "undated-change") != 1 || len(base) < len("2026-01-01-undated-change") {
		t.Fatalf("unexpected archive name %q", base)
	}
}
