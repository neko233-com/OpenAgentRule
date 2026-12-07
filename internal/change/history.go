package change

import (
	"bufio"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
)

type HistoryEvent struct {
	ID      string    `json:"id,omitempty"`
	Time    time.Time `json:"time"`
	Action  string    `json:"action"`
	Change  string    `json:"change"`
	Agent   string    `json:"agent,omitempty"`
	Details string    `json:"details,omitempty"`
}

func AppendHistory(project *config.Project, event HistoryEvent) error {
	return withProjectLock(project.Home(), func() error {
		return appendHistoryLocked(project, event)
	})
}

func appendHistoryLocked(project *config.Project, event HistoryEvent) error {
	deduplicate := event.ID != ""
	if event.ID == "" {
		id, err := newHistoryEventID()
		if err != nil {
			return err
		}
		event.ID = id
	}
	event.Time = time.Now().UTC()
	data, err := json.Marshal(event)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(project.Home(), 0o755); err != nil {
		return err
	}
	mainPath := filepath.Join(project.Home(), "history.jsonl")
	pendingPath := filepath.Join(project.Home(), "history-pending.jsonl")
	if _, err := repairIncompleteHistoryTail(mainPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	if _, err := repairIncompleteHistoryTail(pendingPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	line := append(data, '\n')
	if deduplicate {
		for _, path := range []string{mainPath, pendingPath} {
			exists, err := historyContainsEventID(path, event.ID)
			if err != nil {
				return err
			}
			if exists {
				return nil
			}
		}
	}
	if err := appendLine(mainPath, line); err == nil {
		return nil
	} else if pendingErr := appendLine(pendingPath, line); pendingErr != nil {
		return &HistoryWriteError{Main: err, Pending: pendingErr}
	}
	return nil
}

func newHistoryEventID() (string, error) {
	var bytes [16]byte
	if _, err := rand.Read(bytes[:]); err != nil {
		return "", fmt.Errorf("generate history event ID: %w", err)
	}
	return hex.EncodeToString(bytes[:]), nil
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
	if err := RecoverArchives(project); err != nil {
		return nil, err
	}
	var events []HistoryEvent
	err := withProjectLock(project.Home(), func() error {
		mainPath := filepath.Join(project.Home(), "history.jsonl")
		pendingPath := filepath.Join(project.Home(), "history-pending.jsonl")
		if err := flushPendingHistory(mainPath, pendingPath); err != nil {
			return err
		}
		var err error
		events, err = readHistory(mainPath)
		return err
	})
	if err != nil {
		return nil, err
	}
	if limit > 0 && len(events) > limit {
		events = events[len(events)-limit:]
	}
	return events, nil
}

func historyContainsEventID(path, id string) (bool, error) {
	events, err := readHistory(path)
	if os.IsNotExist(err) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	for _, event := range events {
		if event.ID == id {
			return true, nil
		}
	}
	return false, nil
}

func flushPendingHistory(mainPath, pendingPath string) error {
	if _, err := repairIncompleteHistoryTail(mainPath); err != nil && !os.IsNotExist(err) {
		return err
	}
	pendingLines, err := repairIncompleteHistoryTail(pendingPath)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	if len(pendingLines) == 0 {
		return os.Remove(pendingPath)
	}
	mainEvents, err := readHistory(mainPath)
	if err != nil {
		return err
	}
	seenIDs := make(map[string]bool)
	seenLegacy := make(map[string]bool)
	for _, event := range mainEvents {
		if event.ID != "" {
			seenIDs[event.ID] = true
		}
		seenLegacy[legacyHistoryFingerprint(event)] = true
	}
	var replay [][]byte
	for _, line := range pendingLines {
		var event HistoryEvent
		if err := json.Unmarshal(line, &event); err != nil {
			return fmt.Errorf("parse pending history: %w", err)
		}
		fingerprint := legacyHistoryFingerprint(event)
		if event.ID != "" && seenIDs[event.ID] {
			continue
		}
		if event.ID == "" && seenLegacy[fingerprint] {
			continue
		}
		replay = append(replay, line)
		if event.ID != "" {
			seenIDs[event.ID] = true
		}
		seenLegacy[fingerprint] = true
	}
	if len(replay) > 0 {
		file, err := os.OpenFile(mainPath, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			return err
		}
		for _, line := range replay {
			if _, err := file.Write(append(line, '\n')); err != nil {
				file.Close()
				return err
			}
		}
		if err := file.Sync(); err != nil {
			file.Close()
			return err
		}
		if err := file.Close(); err != nil {
			return err
		}
	}
	return os.Remove(pendingPath)
}

// repairIncompleteHistoryTail preserves a partial final write in a quarantine
// file. Completed JSON lines are never discarded. A complete JSON event without
// its trailing newline is finalized instead of being quarantined.
func repairIncompleteHistoryTail(path string) ([][]byte, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	if len(data) == 0 || data[len(data)-1] == '\n' {
		return splitHistoryLines(data)
	}
	lastNewline := strings.LastIndexByte(string(data), '\n')
	complete := data
	tail := data
	if lastNewline >= 0 {
		complete = data[:lastNewline+1]
		tail = data[lastNewline+1:]
	} else {
		complete = nil
	}
	var event HistoryEvent
	if json.Unmarshal(tail, &event) == nil {
		complete = append(complete, tail...)
		complete = append(complete, '\n')
		if err := fsutil.AtomicWriteFile(path, complete); err != nil {
			return nil, err
		}
		return splitHistoryLines(complete)
	}
	quarantine := path + ".incomplete-" + time.Now().UTC().Format("20060102T150405.000000000Z")
	if err := os.WriteFile(quarantine, tail, 0o644); err != nil {
		return nil, fmt.Errorf("preserve incomplete history tail: %w", err)
	}
	if err := fsutil.AtomicWriteFile(path, complete); err != nil {
		return nil, err
	}
	return splitHistoryLines(complete)
}

func splitHistoryLines(data []byte) ([][]byte, error) {
	var lines [][]byte
	for len(data) > 0 {
		index := strings.IndexByte(string(data), '\n')
		if index < 0 {
			index = len(data)
		}
		line := data[:index]
		data = data[index:]
		if len(data) > 0 && data[0] == '\n' {
			data = data[1:]
		}
		if len(strings.TrimSpace(string(line))) == 0 {
			continue
		}
		lines = append(lines, line)
	}
	return lines, nil
}

func readHistoryRawLines(path string) ([][]byte, error) {
	file, err := os.Open(path)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var lines [][]byte
	scanner := bufio.NewScanner(file)
	buffer := make([]byte, 64*1024)
	scanner.Buffer(buffer, 1024*1024)
	for scanner.Scan() {
		if len(strings.TrimSpace(scanner.Text())) > 0 {
			lines = append(lines, append([]byte(nil), scanner.Bytes()...))
		}
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return lines, nil
}

func legacyHistoryFingerprint(event HistoryEvent) string {
	return strings.Join([]string{
		event.Time.UTC().Format(time.RFC3339Nano), event.Action, event.Change, event.Agent, event.Details,
	}, "\x00")
}

func readHistory(path string) ([]HistoryEvent, error) {
	lines, err := readHistoryRawLines(path)
	if err != nil {
		return nil, err
	}
	var events []HistoryEvent
	for _, line := range lines {
		var event HistoryEvent
		if err := json.Unmarshal(fsutil.TrimBOM(line), &event); err != nil {
			return nil, fmt.Errorf("parse history line (completed JSON lines are not truncated automatically): %w", err)
		}
		events = append(events, event)
	}
	return events, nil
}
