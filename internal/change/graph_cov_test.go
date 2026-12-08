package change

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func TestIsArchivedHandlesSuffixedArchiveNames(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "archived-change", Options{})
	completeTasks(t, project, "archived-change")
	if _, err := Archive(project, "archived-change", "alpha"); err != nil {
		t.Fatal(err)
	}
	if !IsArchived(project, "archived-change") {
		t.Fatal("archived change not detected")
	}
	if IsArchived(project, "never-existed") {
		t.Fatal("unknown change must not be reported as archived")
	}

	// A second change with the same id collides and gets a "-2" suffix; the
	// detector must still recognise the archived id.
	mustCreate(t, project, "archived-change", Options{})
	completeTasks(t, project, "archived-change")
	if _, err := Archive(project, "archived-change", "alpha"); err != nil {
		t.Fatal(err)
	}
	entries, err := os.ReadDir(project.ArchiveDir())
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, entry := range entries {
		names = append(names, entry.Name())
	}
	if len(names) != 2 {
		t.Fatalf("expected two archives, got %v", names)
	}
	if !IsArchived(project, "archived-change") {
		t.Fatalf("suffixed archive not recognised: %v", names)
	}
}

func TestIsActiveTracksChangeAndArchive(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "active-change", Options{})
	if !IsActive(project, "active-change") {
		t.Fatal("active change not detected")
	}
	if IsActive(project, "other-change") {
		t.Fatal("unknown change must not be active")
	}
	completeTasks(t, project, "active-change")
	if _, err := Archive(project, "active-change", "alpha"); err != nil {
		t.Fatal(err)
	}
	if IsActive(project, "active-change") {
		t.Fatal("archived change must not stay active")
	}
}

func TestGraphRecordsTaskAndChangeDependencies(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "base-change", Options{Scope: []string{"src/base/**"}})
	mustCreate(t, project, "follower", Options{DependsOn: []string{"base-change", "1.1"}})
	graph, err := BuildGraph(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Changes) != 2 {
		t.Fatalf("changes=%#v", graph.Changes)
	}
	for _, node := range graph.Changes {
		if node.ID == "follower" {
			joined := strings.Join(node.DependsOn, ",")
			if !strings.Contains(joined, "base-change") || !strings.Contains(joined, "1.1") {
				t.Fatalf("dependencies not recorded: %#v", node.DependsOn)
			}
		}
	}
}

func TestCreateRejectsDuplicateAndUnsafeIDs(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "dup-change", Options{})
	if err := CreateWithOptions(project, "dup-change", Options{Capability: "core"}); err == nil {
		t.Fatal("creating the same change twice must fail")
	}
	if err := CreateWithOptions(project, "../escape", Options{Capability: "core"}); err == nil {
		t.Fatal("unsafe change id must be rejected")
	}
	if err := CreateWithOptions(project, "no-capability", Options{}); err == nil {
		t.Fatal("missing capability must be rejected")
	}
}

func TestValidateReportsMissingSpecDelta(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "broken-change", Options{Capability: "core"})
	if err := os.Remove(filepath.Join(project.ChangeDir("broken-change"), "specs", "core", "spec.md")); err != nil {
		t.Fatal(err)
	}
	err := Validate(project, "broken-change")
	if err == nil || !strings.Contains(err.Error(), "spec") {
		t.Fatalf("missing spec delta should be reported: %v", err)
	}
}

func TestHistoryWriteErrorFormatsBothCauses(t *testing.T) {
	err := &HistoryWriteError{Main: errors.New("disk full"), Pending: errors.New("readonly")}
	message := err.Error()
	if !strings.Contains(message, "disk full") || !strings.Contains(message, "readonly") {
		t.Fatalf("both causes must be reported: %s", message)
	}
}

func TestHistoryKeepsNewestEventsWithinLimit(t *testing.T) {
	project := newTestProject(t)
	for _, action := range []string{"started", "claimed", "completed-task"} {
		if err := AppendHistory(project, HistoryEvent{Action: action, Change: "history-change"}); err != nil {
			t.Fatal(err)
		}
	}
	events, err := History(project, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 {
		t.Fatalf("limit not applied: %d", len(events))
	}
	if events[len(events)-1].Action != "completed-task" {
		t.Fatalf("events are not ordered oldest-last: %#v", events)
	}
	all, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(all) != 3 {
		t.Fatalf("limit 0 must return everything: %d", len(all))
	}
}

func TestAppendHistoryDeduplicatesEventIDs(t *testing.T) {
	project := newTestProject(t)
	event := HistoryEvent{ID: "fixed-id", Action: "started", Change: "dedupe", Time: time.Now().UTC()}
	if err := AppendHistory(project, event); err != nil {
		t.Fatal(err)
	}
	if err := AppendHistory(project, event); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	count := 0
	for _, item := range events {
		if item.ID == "fixed-id" {
			count++
		}
	}
	if count != 1 {
		t.Fatalf("duplicate event id appended %d times", count)
	}
}

func TestLoadProjectCompatibilityHelpers(t *testing.T) {
	project := newTestProject(t)
	if project.Home() != project.ConfigDir {
		t.Fatal("Home must be the config directory")
	}
	if _, err := config.Load(project.Root); err != nil {
		t.Fatalf("config.Load should find the project root: %v", err)
	}
	if pending, err := PendingRecoveries(project); err != nil || len(pending) != 0 {
		t.Fatalf("pending=%v err=%v", pending, err)
	}
	if err := RecoverArchives(project); err != nil {
		t.Fatalf("recover on a clean project: %v", err)
	}
}
