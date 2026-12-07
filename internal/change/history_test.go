package change

import (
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

func marshalHistoryEvent(event HistoryEvent) ([]byte, error) {
	// Use the same JSONL shape without depending on a failing main history file.
	return append([]byte(`{"time":"`+event.Time.Format(time.RFC3339Nano)+`","action":"`+event.Action+`","change":"`+event.Change+`"}`), '\n'), nil
}
