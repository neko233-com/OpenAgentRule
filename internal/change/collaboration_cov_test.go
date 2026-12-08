package change

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestClaimValidatesInput(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-inputs", Options{})
	if _, err := Claim(project, "../escape", "1.1", "alpha", time.Minute); err == nil {
		t.Fatal("unsafe change id must be rejected")
	}
	if _, err := Claim(project, "lease-inputs", "1.1", "", time.Minute); err == nil {
		t.Fatal("missing agent must be rejected")
	}
	if _, err := Claim(project, "lease-inputs", "1.1", "alpha", 0); err == nil {
		t.Fatal("zero TTL must be rejected")
	}
	if _, err := Claim(project, "lease-inputs", "9.9", "alpha", time.Minute); err == nil {
		t.Fatal("unknown task must be rejected")
	}
}

func TestClaimBlocksAnotherAgentUntilExpiry(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-conflict", Options{})
	lease, err := Claim(project, "lease-conflict", "1.1", "alpha", time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	if lease.Agent != "alpha" || !lease.ExpiresAt.After(lease.ClaimedAt) {
		t.Fatalf("unexpected lease: %#v", lease)
	}
	if _, err := Claim(project, "lease-conflict", "1.1", "beta", time.Minute); err == nil {
		t.Fatal("a live lease must block another agent")
	}
	// The same agent may refresh its own lease.
	if _, err := Claim(project, "lease-conflict", "1.1", "alpha", time.Minute); err != nil {
		t.Fatalf("self-renewal failed: %v", err)
	}
}

func TestClaimRejectsCompletedTask(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-done", Options{})
	if err := Complete(project, "lease-done", "1.1", "alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := Claim(project, "lease-done", "1.1", "beta", time.Minute); err == nil {
		t.Fatal("completed task must not be claimed")
	}
}

func TestReleaseRequiresMatchingLease(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-release", Options{})
	if err := Release(project, "lease-release", "1.1", "alpha"); err == nil {
		t.Fatal("releasing an unleased task must fail")
	}
	if _, err := Claim(project, "lease-release", "1.1", "alpha", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := Release(project, "lease-release", "1.1", "beta"); err == nil {
		t.Fatal("another agent must not release the lease")
	}
	if err := Release(project, "lease-release", "1.1", "alpha"); err != nil {
		t.Fatal(err)
	}
	leases, err := LoadLeases(project.ChangeDir("lease-release"))
	if err != nil {
		t.Fatal(err)
	}
	if _, ok := leases.Tasks["1.1"]; ok {
		t.Fatal("lease was not deleted")
	}
}

func TestCompleteRespectsForeignLeaseAndIsIdempotent(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-complete", Options{})
	if _, err := Claim(project, "lease-complete", "1.1", "alpha", time.Minute); err != nil {
		t.Fatal(err)
	}
	if err := Complete(project, "lease-complete", "1.1", "beta"); err == nil {
		t.Fatal("another agent must not complete a leased task")
	}
	if err := Complete(project, "lease-complete", "1.1", "alpha"); err != nil {
		t.Fatal(err)
	}
	tasks, err := Tasks(project.ChangeDir("lease-complete"))
	if err != nil {
		t.Fatal(err)
	}
	for _, task := range tasks {
		if task.ID == "1.1" && !task.Done {
			t.Fatal("task was not checked off")
		}
	}
	if err := Complete(project, "lease-complete", "1.1", "alpha"); err != nil {
		t.Fatalf("completing twice must be a no-op: %v", err)
	}
	if err := Complete(project, "lease-complete", "8.8", "alpha"); err == nil {
		t.Fatal("unknown task must be rejected")
	}
}

func TestNextSkipsTasksLeasedByOthers(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "lease-next", Options{})
	if _, err := Claim(project, "lease-next", "1.1", "alpha", time.Minute); err != nil {
		t.Fatal(err)
	}
	task, err := Next(project, "lease-next", "beta")
	if err != nil {
		t.Fatal(err)
	}
	if task.ID == "1.1" {
		t.Fatalf("next returned another agent's task: %#v", task)
	}
	if task, err := Next(project, "lease-next", "alpha"); err != nil || task.ID != "1.1" {
		t.Fatalf("owner should keep its task: %#v %v", task, err)
	}
	completeTasks(t, project, "lease-next")
	if _, err := Next(project, "lease-next", "alpha"); err == nil {
		t.Fatal("no incomplete tasks should remain")
	}
}

func TestContextSectionsAndGuards(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "dep-change", Options{Scope: []string{"src/dep/**"}})
	mustCreate(t, project, "ctx-change", Options{Stream: "core", Scope: []string{"src/core/**"}, DependsOn: []string{"dep-change"}, Visual: true})

	text, err := Context(project, "ctx-change", "alpha", "")
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{
		"# Scoped agent context",
		"- Change: ctx-change",
		"- Stream: core",
		"- Depends on: dep-change",
		"Active dependency: dep-change",
		"- Scope: src/core/**",
		"Edit only files matching: src/core/**",
		"## Tasks",
		"## Spec delta",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("context missing %q", want)
		}
	}

	if _, err := Context(project, "ctx-change", "", ""); err == nil {
		t.Fatal("task context without an agent must fail")
	}
	if _, err := Context(project, "../escape", "alpha", ""); err == nil {
		t.Fatal("unsafe change id must fail")
	}
	if _, err := Context(project, "ctx-change", "alpha", "9.9"); err == nil {
		t.Fatal("unknown task must fail")
	}
	if _, err := Claim(project, "ctx-change", "1.1", "alpha", time.Minute); err != nil {
		t.Fatal(err)
	}
	if _, err := Context(project, "ctx-change", "beta", "1.1"); err == nil {
		t.Fatal("context must not leak another agent's task")
	}
	if err := Complete(project, "ctx-change", "1.1", "alpha"); err != nil {
		t.Fatal(err)
	}
	if _, err := Context(project, "ctx-change", "alpha", "1.1"); err == nil {
		t.Fatal("completed task context must fail")
	}
}

func TestContextWithoutScopeWarns(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "ctx-noscope", Options{})
	text, err := Context(project, "ctx-noscope", "alpha", "")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(text, "No file scope was declared") {
		t.Fatalf("missing scope warning:\n%s", text)
	}
}

func TestWorkflowWritesKnownKindsOnly(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "wf-change", Options{})
	written, err := Workflow(project, "wf-change", []string{"team"})
	if err != nil {
		t.Fatal(err)
	}
	if len(written) != 1 || filepath.Base(written[0]) != "team.md" {
		t.Fatalf("written=%v", written)
	}
	if again, err := Workflow(project, "wf-change", []string{"team"}); err != nil || len(again) != 0 {
		t.Fatalf("existing workflow should be skipped: %v %v", again, err)
	}
	if _, err := Workflow(project, "wf-change", []string{"bogus"}); err == nil {
		t.Fatal("unknown workflow kind must fail")
	}
	if _, err := Workflow(project, "missing-change", []string{"team"}); err == nil {
		t.Fatal("unknown change must fail")
	}
}

func TestLoadLeasesHandlesMissingAndBrokenFiles(t *testing.T) {
	dir := t.TempDir()
	leases, err := LoadLeases(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(leases.Tasks) != 0 {
		t.Fatalf("expected no leases: %#v", leases)
	}
	if err := os.WriteFile(filepath.Join(dir, "leases.json"), []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadLeases(dir); err == nil {
		t.Fatal("broken leases.json must be reported")
	}
}

func TestReadTextAndPendingRecoveries(t *testing.T) {
	dir := t.TempDir()
	if got := ReadText(filepath.Join(dir, "missing.md")); got != "" {
		t.Fatalf("missing file must read as empty: %q", got)
	}
	file := filepath.Join(dir, "note.md")
	if err := os.WriteFile(file, []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := ReadText(file); got != "hello" {
		t.Fatalf("ReadText=%q", got)
	}

	project := newTestProject(t)
	pending, err := PendingRecoveries(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("fresh project has no pending recoveries: %v", pending)
	}
}

func TestArchiveNameKeepsOneDatePrefix(t *testing.T) {
	now := time.Date(2026, 12, 8, 10, 0, 0, 0, time.UTC)
	cases := map[string]string{
		"add-combat":           "2026-12-08-add-combat",
		"2026-12-07-old-fix":   "2026-12-07-old-fix",
		"2026-12-08-dated":     "2026-12-08-dated",
		"fix-2026-12-08-inner": "2026-12-08-fix-2026-12-08-inner",
	}
	for id, want := range cases {
		if got := archiveNameFor(now, id); got != want {
			t.Errorf("archiveNameFor(%q)=%q want %q", id, got, want)
		}
	}
}
