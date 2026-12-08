package cli

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShipJSONResumesAndArchives(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "ship-json", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	setShipSteps(t, root, []map[string]string{
		{"name": "build", "run": "echo build-ok"},
		{"name": "test", "run": "echo test-ok"},
	})

	code, out, errOut := runCLI(t, root, "ship", "ship-json", "--json")
	if code != 0 {
		t.Fatalf("ship json: %d %s %s", code, out, errOut)
	}
	var results []map[string]any
	if err := json.Unmarshal([]byte(out), &results); err != nil {
		t.Fatalf("ship json payload invalid: %v (%s)", err, out)
	}
	if len(results) != 2 || results[0]["name"] != "build" || results[0]["status"] != "ok" {
		t.Fatalf("unexpected ship results: %s", out)
	}
	if strings.Contains(out, "build-ok") {
		t.Fatalf("json mode must not stream step output: %s", out)
	}

	code, out, errOut = runCLI(t, root, "ship", "ship-json", "--from", "test")
	if code != 0 {
		t.Fatalf("ship --from: %d %s %s", code, out, errOut)
	}
	if strings.Contains(out, "build-ok") || !strings.Contains(out, "test-ok") {
		t.Fatalf("--from must resume at the named step:\n%s", out)
	}
	if code, _, errOut := runCLI(t, root, "ship", "ship-json", "--from", "nope"); code == 0 || !strings.Contains(errOut, "nope") {
		t.Fatalf("unknown --from step must fail: %s", errOut)
	}

	// --fast completes the remaining tasks and archives the change.
	code, out, errOut = runCLI(t, root, "ship", "ship-json", "--fast")
	if code != 0 {
		t.Fatalf("ship --fast: %d %s %s", code, out, errOut)
	}
	if !strings.Contains(out, "archived") {
		t.Fatalf("--fast should archive:\n%s", out)
	}
	if _, err := os.Stat(filepath.Join(root, "agent-rule", "changes", "ship-json")); !os.IsNotExist(err) {
		t.Fatalf("change still active after --fast: %v", err)
	}
}

func TestShipRejectsUnknownChange(t *testing.T) {
	root := newProject(t)
	setShipSteps(t, root, []map[string]string{{"name": "build", "run": "echo ok"}})
	if code, _, _ := runCLI(t, root, "ship", "missing-change"); code == 0 {
		t.Fatal("shipping an unknown change must fail")
	}
}

func TestHistoryFiltersAndJSON(t *testing.T) {
	root := newProject(t)
	if code, out, errOut := runCLI(t, root, "start", "hist-change", "--capability", "core"); code != 0 {
		t.Fatalf("start: %d %s %s", code, out, errOut)
	}
	if code, out, errOut := runCLI(t, root, "done", "hist-change"); code != 0 {
		t.Fatalf("done: %d %s %s", code, out, errOut)
	}
	code, out, _ := runCLI(t, root, "history")
	if code != 0 || !strings.Contains(out, "hist-change") {
		t.Fatalf("history: %d %s", code, out)
	}
	code, out, _ = runCLI(t, root, "history", "--limit", "1")
	if code != 0 {
		t.Fatalf("history --limit: %d %s", code, out)
	}
	if code, _, _ := runCLI(t, root, "history", "--limit", "not-a-number"); code == 0 {
		t.Fatal("invalid --limit must fail")
	}
	if code, _, _ := runCLI(t, root, "history", "extra"); code == 0 {
		t.Fatal("history takes no positional arguments")
	}
}

func TestDoctorJSONAndStrict(t *testing.T) {
	root := newProject(t)
	code, out, _ := runCLI(t, root, "doctor", "--json")
	if code != 0 {
		t.Fatalf("doctor json: %d %s", code, out)
	}
	var report map[string]any
	if err := json.Unmarshal([]byte(out), &report); err != nil {
		t.Fatalf("doctor json invalid: %v (%s)", err, out)
	}
	if code, out, errOut := runCLI(t, root, "doctor", "--strict"); code != 0 {
		t.Fatalf("clean doctor --strict: %d %s %s", code, out, errOut)
	}
	if code, _, _ := runCLI(t, root, "doctor", "extra"); code == 0 {
		t.Fatal("doctor takes no positional arguments")
	}
}

func TestInitVariantsAndReinit(t *testing.T) {
	root := filepath.Join(t.TempDir(), "variants")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	code, out, errOut := runCLI(t, root, "init", "--lang", "zh-TW", "--profile", "docs")
	if code != 0 {
		t.Fatalf("init zh-TW: %d %s %s", code, out, errOut)
	}
	if _, err := os.Stat(filepath.Join(root, "agent-rule", "規範")); err != nil {
		t.Fatalf("localized specs dir missing: %v", err)
	}
	if code, out, errOut := runCLI(t, root, "init", "--lang", "en"); code == 0 {
		t.Fatalf("re-init must refuse to overwrite: %s %s", out, errOut)
	} else if !strings.Contains(errOut, "already initialized") {
		t.Fatalf("unexpected re-init error: %s", errOut)
	}
	if code, _, _ := runCLI(t, root, "init", "--lang", "klingon", "--profile", "nope"); code == 0 {
		t.Fatal("unknown profile must fail")
	}
	if code, _, _ := runCLI(t, root, "init", "extra"); code == 0 {
		t.Fatal("init takes no positional arguments")
	}
}

func TestCommandsRequireAProject(t *testing.T) {
	empty := t.TempDir()
	for _, args := range [][]string{
		{"status"},
		{"validate", "--all"},
		{"graph"},
		{"doctor"},
		{"history"},
		{"recover"},
		{"sync"},
		{"domain", "use", "generic"},
		{"show", "x"},
		{"start", "x", "--capability", "core"},
		{"done", "x"},
		{"ship", "x"},
		{"evidence", "list", "x"},
		{"workflow", "x"},
		{"context", "x"},
	} {
		if code, out, errOut := runCLI(t, empty, args...); code == 0 {
			t.Errorf("%v outside a project should fail; stdout=%s stderr=%s", args, out, errOut)
		}
	}
}
