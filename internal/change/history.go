package change

import (
	"bufio"
	"encoding/json"
	"os"
	"path/filepath"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

type HistoryEvent struct {
	Time    time.Time `json:"time"`
	Action  string    `json:"action"`
	Change  string    `json:"change"`
	Agent   string    `json:"agent,omitempty"`
	Details string    `json:"details,omitempty"`
}

func AppendHistory(project *config.Project, event HistoryEvent) error {
	event.Time = time.Now().UTC()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(project.Home(), 0o755); err != nil {
		return err
	}
	line := append(data, '\n')
	if err := appendLine(filepath.Join(project.Home(), "history.jsonl"), line); err == nil {
		return nil
	} else if pendingErr := appendLine(filepath.Join(project.Home(), "history-pending.jsonl"), line); pendingErr != nil {
		return &HistoryWriteError{Main: err, Pending: pendingErr}
	}
	return nil
}

type HistoryWriteError struct {
	Main    error
	Pending error
}

func (err *HistoryWriteError) Error() string {
	return "history append failed and pending queue also failed: main=" + err.Main.Error() + "; pending=" + err.Pending.Error()
}

func appendLine(path string, line []byte) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = file.Write(line)
	return err
}

func History(project *config.Project, limit int) ([]HistoryEvent, error) {
	mainPath := filepath.Join(project.Home(), "history.jsonl")
	pendingPath := filepath.Join(project.Home(), "history-pending.jsonl")
	if err := flushPendingHistory(mainPath, pendingPath); err != nil {
		return nil, err
	}
	events, err := readHistory(mainPath)
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	return events, nil
}

func flushPendingHistory(mainPath, pendingPath string) error {
	pending, err := os.ReadFile(pendingPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(pending) == 0 {
		return os.Remove(pendingPath)
	}
	file, err := os.OpenFile(mainPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return err
	}
	if _, err := file.Write(pending); err != nil {
		file.Close()
		return err
	}
	if err := file.Sync(); err != nil {
		file.Close()
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Remove(pendingPath)
}

func readHistory(path string) ([]HistoryEvent, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var events []HistoryEvent
	scanner := bufio.NewScanner(file)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		var event HistoryEvent
		if err := json.Unmarshal(scanner.Bytes(), &event); err != nil {
			return nil, err
		}
		events = append(events, event)
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return events, nil
}
