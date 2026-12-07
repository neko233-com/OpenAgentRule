package change

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func TestHistoryReplaysPendingEvents(t *testing.T) {
	home := t.TempDir()
	project := &config.Project{ConfigDir: home}
	event := HistoryEvent{Time: time.Now().UTC(), Action: "archived", Change: "recover-me"}
	line, err := marshalHistoryEvent(event)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "history-pending.jsonl"), line, 0o644); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].Change != "recover-me" {
		t.Fatalf("unexpected replayed history: %#v", events)
	}
	if _, err := os.Stat(filepath.Join(home, "history-pending.jsonl")); !os.IsNotExist(err) {
		t.Fatalf("pending queue was not removed after replay: %v", err)
	}
}

func TestHistoryReplayDeduplicatesAlreadyAppendedPendingEvent(t *testing.T) {
	home := t.TempDir()
	project := &config.Project{ConfigDir: home}
	event := HistoryEvent{ID: "archive-event-1", Time: time.Now().UTC(), Action: "archived", Change: "same"}
	line, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	line = append(line, '\n')
	if err := os.WriteFile(filepath.Join(home, "history.jsonl"), line, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "history-pending.jsonl"), line, 0o644); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("replayed duplicate event: got %d events", len(events))
	}
}

func TestHistoryReplayDeduplicatesLegacyEventWithoutID(t *testing.T) {
	home := t.TempDir()
	project := &config.Project{ConfigDir: home}
	event := HistoryEvent{Time: time.Now().UTC(), Action: "archived", Change: "legacy", Details: "2026-12-07-legacy"}
	line, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	line = append(line, '\n')
	if err := os.WriteFile(filepath.Join(home, "history.jsonl"), line, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(home, "history-pending.jsonl"), line, 0o644); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 {
		t.Fatalf("legacy pending event was duplicated: %d events", len(events))
	}
}

func TestHistoryRepairsTruncatedFinalJSONLine(t *testing.T) {
	home := t.TempDir()
	project := &config.Project{ConfigDir: home}
	event := HistoryEvent{ID: "complete-event", Time: time.Now().UTC(), Action: "proposed", Change: "complete"}
	line, err := json.Marshal(event)
	if err != nil {
		t.Fatal(err)
	}
	line = append(line, '\n')
	truncated := append(append([]byte{}, line...), []byte(`{"id":"partial","action":"archived"`)...)
	if err := os.WriteFile(filepath.Join(home, "history.jsonl"), truncated, 0o644); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 1 || events[0].ID != "complete-event" {
		t.Fatalf("truncated tail was not isolated: %#v", events)
	}
	data, err := os.ReadFile(filepath.Join(home, "history.jsonl"))
	if err != nil {
		t.Fatal(err)
	}
	if string(data) != string(line) {
		t.Fatalf("unexpected repaired history: %q", data)
	}
}

func TestAppendHistoryDoesNotJoinIncompleteTail(t *testing.T) {
	home := t.TempDir()
	project := &config.Project{ConfigDir: home}
	complete := HistoryEvent{ID: "complete-before-crash", Time: time.Now().UTC(), Action: "proposed", Change: "complete"}
	line, err := json.Marshal(complete)
	if err != nil {
		t.Fatal(err)
	}
	truncated := append(append(line, '\n'), []byte(`{"id":"broken"`)...)
	if err := os.WriteFile(filepath.Join(home, "history.jsonl"), truncated, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := AppendHistory(project, HistoryEvent{Action: "archived", Change: "new"}); err != nil {
		t.Fatal(err)
	}
	events, err := History(project, 0)
	if err != nil {
		t.Fatal(err)
	}
	if len(events) != 2 || events[0].ID != complete.ID || events[1].Change != "new" {
		t.Fatalf("append corrupted history: %#v", events)
	}
}

func marshalHistoryEvent(event HistoryEvent) ([]byte, error) {
	// Use the same JSONL shape without depending on a failing main history file.
	return append([]byte(`{"time":"`+event.Time.Format(time.RFC3339Nano)+`","action":"`+event.Action+`","change":"`+event.Change+`"}`), '\n'), nil
}
