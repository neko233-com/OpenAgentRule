package change

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func TestConcurrentArchivesDoNotLostCapabilityUpdates(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"one", "two"} {
		if err := CreateWithOptions(project, id, Options{Capability: "core"}); err != nil {
			t.Fatal(err)
		}
		dir := project.ChangeDir(id)
		if err := os.WriteFile(filepath.Join(dir, "tasks.md"), []byte("- [x] 1.1 Done\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		requirement := "Requirement: From" + id
		delta := "## ADDED Requirements\n\n### " + requirement + "\n\nThe system MUST persist " + id + ".\n\n#### Scenario: Added\n- WHEN archived\n- THEN it remains\n"
		if err := os.WriteFile(filepath.Join(dir, "specs", "core", "spec.md"), []byte(delta), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, id := range []string{"one", "two"} {
		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			_, err := Archive(project, id, "tester")
			errs <- err
		}(id)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("archive: %v", err)
		}
	}
	baseline, err := os.ReadFile(filepath.Join(project.SpecsDir(), "core", "spec.md"))
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Fromone", "Fromtwo"} {
		if !strings.Contains(string(baseline), "### Requirement: "+name) {
			t.Errorf("requirement %s lost from baseline:\n%s", name, baseline)
		}
	}
}

func TestArchiveWaitsForChangeLockBeforeMovingDirectory(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "archive-waits-for-change")
	changeLock, err := acquireChangeLock(dir, time.Second)
	if err != nil {
		t.Fatal(err)
	}
	type archiveResult struct {
		path string
		err  error
	}
	done := make(chan archiveResult, 1)
	go func() {
		path, err := Archive(project, "archive-waits-for-change", "tester")
		done <- archiveResult{path: path, err: err}
	}()
	movedEarly := false
	var result archiveResult
	select {
	case result = <-done:
		movedEarly = true
		t.Logf("archive returned while change lock held: %+v", result)
	case <-time.After(250 * time.Millisecond):
	}
	changeLock.release()
	if !movedEarly {
		result = <-done
	}
	if result.err != nil {
		t.Fatal(result.err)
	}
	if movedEarly {
		t.Fatal("archive moved/merged while another operation held the change lock")
	}
	if _, err := os.Stat(result.path); err != nil {
		t.Fatalf("archive did not finish after lock release: %v", err)
	}
	if _, err := os.Stat(filepath.Join(result.path, ".oar-lock")); !os.IsNotExist(err) {
		t.Fatalf("archive lock was left inside archived change: %v", err)
	}
}

func TestArchiveFailureRollsBackEveryCapability(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	if err := CreateWithOptions(project, "rollback", Options{Capability: "alpha"}); err != nil {
		t.Fatal(err)
	}
	dir := project.ChangeDir("rollback")
	if err := os.WriteFile(filepath.Join(dir, "tasks.md"), []byte("- [x] 1.1 Done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	originalAlpha := "# alpha Specification\n\n## Requirements\n\n### Requirement: Existing alpha\n\nThe system MUST remain stable.\n\n#### Scenario: Existing\n- WHEN unchanged\n- THEN it remains\n"
	alphaPath := filepath.Join(project.SpecsDir(), "alpha", "spec.md")
	if err := os.MkdirAll(filepath.Dir(alphaPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alphaPath, []byte(originalAlpha), 0o644); err != nil {
		t.Fatal(err)
	}
	alphaDelta := "## ADDED Requirements\n\n### Requirement: New alpha\n\nThe system MUST add alpha behavior.\n\n#### Scenario: Added\n- WHEN archived\n- THEN it merges\n"
	if err := os.WriteFile(filepath.Join(dir, "specs", "alpha", "spec.md"), []byte(alphaDelta), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "specs", "beta"), 0o755); err != nil {
		t.Fatal(err)
	}
	betaDelta := "## ADDED Requirements\n\n### Requirement: New beta\n\nThe system MUST add beta behavior.\n\n#### Scenario: Added\n- WHEN archived\n- THEN it merges\n"
	if err := os.WriteFile(filepath.Join(dir, "specs", "beta", "spec.md"), []byte(betaDelta), 0o644); err != nil {
		t.Fatal(err)
	}
	// A regular file where the archive directory should be forces the final
	// MkdirAll to fail after both capability baselines have been merged.
	if err := os.WriteFile(project.ArchiveDir(), []byte("not a directory"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Archive(project, "rollback", "tester"); err == nil {
		t.Fatal("archive succeeded despite archive path being a file")
	}
	actualAlpha, err := os.ReadFile(alphaPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(actualAlpha) != originalAlpha {
		t.Fatalf("alpha baseline was not rolled back:\n%s", actualAlpha)
	}
	if _, err := os.Stat(filepath.Join(project.SpecsDir(), "beta", "spec.md")); !os.IsNotExist(err) {
		t.Fatalf("beta baseline should not exist after rollback, stat error=%v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("active change was moved after failed archive: %v", err)
	}
}

func TestRecoverInterruptedArchiveRollsBackMergedBaselines(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "crash-before-rename")
	plan := archiveJournal{
		Version: 1, ID: "crash-before-rename", Phase: "prepared",
		ArchiveName: "2026-12-07-crash-before-rename",
		Specs: []journalSpec{{
			Capability: "alpha", Before: []byte("# alpha Specification\n"), Existed: true,
			MergedSHA256: hashBytes([]byte("merged partial state")),
		}},
	}
	if err := writeArchiveJournal(dir, plan); err != nil {
		t.Fatal(err)
	}
	alphaPath := filepath.Join(project.SpecsDir(), "alpha", "spec.md")
	if err := os.MkdirAll(filepath.Dir(alphaPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alphaPath, []byte("merged partial state"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(alphaPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != string(plan.Specs[0].Before) {
		t.Fatalf("recovery did not restore baseline: %q", actual)
	}
	if _, err := os.Stat(archiveJournalPath(dir)); !os.IsNotExist(err) {
		t.Fatalf("journal was not removed after rollback: %v", err)
	}
	if _, err := os.Stat(dir); err != nil {
		t.Fatalf("active change should remain: %v", err)
	}
}

func TestRecoverInterruptedArchiveCompletesMovedChange(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "crash-after-rename")
	archivePath := filepath.Join(project.ArchiveDir(), "2026-12-07-crash-after-rename")
	plan := archiveJournal{
		Version: 1, ID: "crash-after-rename", Phase: "moved", ArchiveName: filepath.Base(archivePath),
		HistoryID: "archive-history-1",
		Specs:     []journalSpec{{Capability: "alpha", Existed: false, MergedSHA256: hashBytes([]byte("merged"))}},
	}
	if err := writeArchiveJournal(dir, plan); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project.ArchiveDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, archivePath); err != nil {
		t.Fatal(err)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(archivePath, "change.json")); err != nil {
		t.Fatalf("archived change is missing: %v", err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[1].Action != "archived" || events[1].Change != plan.ID {
		t.Fatalf("archive history was not completed: %#v", events)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatal(err)
	}
	events, err = History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("repeated recovery duplicated history: %#v", events)
	}
	if _, err := os.Stat(archiveJournalPath(archivePath)); !os.IsNotExist(err) {
		t.Fatalf("journal was not removed after completion: %v", err)
	}
}

func TestArchiveCrashJournalSurvivesProcessExitAndRecovers(t *testing.T) {
	if os.Getenv("OAR_ARCHIVE_CRASH_HELPER") == "1" {
		t.Skip("helper process")
	}
	project, dir := readyArchiveRecoveryProject(t, "crash-process")
	alphaPath := filepath.Join(project.SpecsDir(), "alpha", "spec.md")
	if err := os.MkdirAll(filepath.Dir(alphaPath), 0o755); err != nil {
		t.Fatal(err)
	}
	merged := []byte("merged state after sudden process exit")
	if err := os.WriteFile(alphaPath, merged, 0o644); err != nil {
		t.Fatal(err)
	}
	cmd := exec.Command(os.Args[0], "-test.run=TestArchiveCrashHelper", "-test.count=1")
	cmd.Env = append(os.Environ(),
		"OAR_ARCHIVE_CRASH_HELPER=1",
		"OAR_ARCHIVE_CRASH_ROOT="+project.ConfigDir,
		"OAR_ARCHIVE_CRASH_ID=crash-process",
		"OAR_ARCHIVE_CRASH_MERGED_SHA="+hashBytes(merged),
	)
	err := cmd.Run()
	var exitErr *exec.ExitError
	if !errors.As(err, &exitErr) || exitErr.ExitCode() != 97 {
		t.Fatalf("helper did not exit with simulated crash: %v", err)
	}
	if _, err := os.Stat(archiveJournalPath(dir)); err != nil {
		t.Fatalf("journal did not survive process exit: %v", err)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatal(err)
	}
	actual, err := os.ReadFile(alphaPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != "original baseline" {
		t.Fatalf("unexpected recovered baseline: %q", actual)
	}
}

func TestRecoverArchiveWhenMovedPhaseUpdateWasLost(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "lost-moved-phase")
	archivePath := filepath.Join(project.ArchiveDir(), "2026-12-07-lost-moved-phase")
	plan := archiveJournal{
		Version: 1, ID: "lost-moved-phase", Phase: "prepared", ArchiveName: filepath.Base(archivePath),
		HistoryID: "lost-phase-history", Specs: []journalSpec{{Capability: "alpha", MergedSHA256: hashBytes([]byte("merged"))}},
	}
	if err := writeArchiveJournal(dir, plan); err != nil {
		t.Fatal(err)
	}
	if err := os.MkdirAll(project.ArchiveDir(), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Rename(dir, archivePath); err != nil {
		t.Fatal(err)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatalf("rename should be accepted as commit point: %v", err)
	}
	if _, err := os.Stat(archiveJournalPath(archivePath)); !os.IsNotExist(err) {
		t.Fatalf("journal was not removed: %v", err)
	}
}

func TestRecoverMovedJournalWithActiveDirectoryNeedsReview(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "moved-but-active")
	plan := archiveJournal{
		Version: 1, ID: "moved-but-active", Phase: "moved", ArchiveName: "2026-12-07-moved-but-active",
		HistoryID: "history-id", Specs: []journalSpec{{Capability: "alpha", MergedSHA256: hashBytes([]byte("merged"))}},
	}
	if err := writeArchiveJournal(dir, plan); err != nil {
		t.Fatal(err)
	}
	if err := RecoverArchives(project); err == nil || !strings.Contains(err.Error(), "journal says moved") {
		t.Fatalf("expected inconsistent phase error, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "change.json")); err != nil {
		t.Fatalf("active directory should not be rolled back or removed: %v", err)
	}
}

func TestRecoverInterruptedArchiveRefusesToOverwriteManualEdits(t *testing.T) {
	project, dir := readyArchiveRecoveryProject(t, "crash-edited")
	merged := []byte("merged partial state")
	plan := archiveJournal{
		Version: 1, ID: "crash-edited", Phase: "prepared", ArchiveName: "2026-12-07-crash-edited",
		Specs: []journalSpec{{Capability: "alpha", Before: []byte("before"), Existed: true, MergedSHA256: hashBytes(merged)}},
	}
	if err := writeArchiveJournal(dir, plan); err != nil {
		t.Fatal(err)
	}
	alphaPath := filepath.Join(project.SpecsDir(), "alpha", "spec.md")
	if err := os.MkdirAll(filepath.Dir(alphaPath), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(alphaPath, []byte("manual edit after crash"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := RecoverArchives(project); err == nil || !strings.Contains(err.Error(), "refusing to overwrite") {
		t.Fatalf("expected manual-edit protection error, got %v", err)
	}
	actual, err := os.ReadFile(alphaPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(actual) != "manual edit after crash" {
		t.Fatalf("manual edit was overwritten: %q", actual)
	}
	if _, err := os.Stat(archiveJournalPath(dir)); err != nil {
		t.Fatalf("journal should remain for manual review: %v", err)
	}
}

func readyArchiveRecoveryProject(t *testing.T, id string) (*config.Project, string) {
	t.Helper()
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	if err := CreateWithOptions(project, id, Options{Capability: "alpha"}); err != nil {
		t.Fatal(err)
	}
	dir := project.ChangeDir(id)
	if err := os.WriteFile(filepath.Join(dir, "tasks.md"), []byte("- [x] 1.1 Done\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return project, dir
}

func TestConcurrentEvidenceAddsDoNotLoseItems(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	if err := CreateWithOptions(project, "evidence-race", Options{Capability: "core", Visual: true}); err != nil {
		t.Fatal(err)
	}
	dir := project.ChangeDir("evidence-race")
	const count = 8
	var wg sync.WaitGroup
	errs := make(chan error, count)
	for i := 0; i < count; i++ {
		source := filepath.Join(t.TempDir(), "input.log")
		if err := os.WriteFile(source, []byte(fmt.Sprintf("log-%d", i)), 0o644); err != nil {
			t.Fatal(err)
		}
		wg.Add(1)
		go func(i int, source string) {
			defer wg.Done()
			_, err := AddEvidence(dir, "log", source, fmt.Sprintf("evidence %d", i), "tester")
			errs <- err
		}(i, source)
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		if err != nil {
			t.Errorf("add evidence: %v", err)
		}
	}
	items, err := EvidenceList(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(items.Items) != count {
		t.Fatalf("got %d evidence items, want %d", len(items.Items), count)
	}
	for _, item := range items.Items {
		if _, err := FileSHA256(filepath.Join(dir, filepath.FromSlash(item.Path))); err != nil {
			t.Errorf("missing evidence %s: %v", item.ID, err)
		}
	}
}
