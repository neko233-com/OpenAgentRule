package change

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/spec"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

type Metadata struct {
	ID         string    `json:"id"`
	Capability string    `json:"capability"`
	Profile    string    `json:"profile"`
	Visual     bool      `json:"visual"`
	CreatedAt  time.Time `json:"created_at"`
}

type Evidence struct {
	ID          string    `json:"id"`
	Type        string    `json:"type"`
	Path        string    `json:"path"`
	Original    string    `json:"original_name"`
	SHA256      string    `json:"sha256"`
	Description string    `json:"description"`
	AddedBy     string    `json:"added_by,omitempty"`
	AddedAt     time.Time `json:"added_at"`
}

type EvidenceFile struct {
	Items []Evidence `json:"items"`
}

type Lease struct {
	Agent     string    `json:"agent"`
	ClaimedAt time.Time `json:"claimed_at"`
	ExpiresAt time.Time `json:"expires_at"`
}

type Leases struct {
	Tasks map[string]Lease `json:"tasks"`
}

type Task struct {
	ID   string
	Done bool
	Text string
	Line int
}

var taskPattern = regexp.MustCompile(`^- \[([ xX])\]\s+(\d+(?:\.\d+)+)\s+(.*)$`)

func Create(project *config.Project, id, capability string, visual bool) error {
	if err := config.ValidName(id); err != nil {
		return err
	}
	if err := config.ValidName(capability); err != nil {
		return fmt.Errorf("invalid capability: %w", err)
	}
	dir := project.ChangeDir(id)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("change %q already exists at %s", id, dir)
	} else if !os.IsNotExist(err) {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "proposal.md"), templates.Proposal(id, capability, project.Profile, visual)); err != nil {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "design.md"), templates.Design(id, project.Profile)); err != nil {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "tasks.md"), templates.Tasks(id)); err != nil {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "specs", capability, "spec.md"), templates.Delta(capability)); err != nil {
		return err
	}
	meta := Metadata{ID: id, Capability: capability, Profile: project.Profile, Visual: visual, CreatedAt: time.Now().UTC()}
	if err := writeJSON(filepath.Join(dir, "change.json"), meta); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "evidence.json"), EvidenceFile{Items: []Evidence{}}); err != nil {
		return err
	}
	return AppendHistory(project, HistoryEvent{Action: "proposed", Change: id, Details: capability})
}

func LoadMetadata(dir string) (Metadata, error) {
	if dir == "" {
		return Metadata{}, fmt.Errorf("invalid change ID")
	}
	var meta Metadata
	data, err := os.ReadFile(filepath.Join(dir, "change.json"))
	if err != nil {
		return meta, fmt.Errorf("read change metadata: %w", err)
	}
	if err := json.Unmarshal(data, &meta); err != nil {
		return meta, fmt.Errorf("parse change metadata: %w", err)
	}
	return meta, nil
}

func List(project *config.Project) ([]Metadata, error) {
	entries, err := os.ReadDir(project.ChangesDir())
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []Metadata
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		meta, err := LoadMetadata(filepath.Join(project.ChangesDir(), entry.Name()))
		if err != nil {
			return nil, err
		}
		result = append(result, meta)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].ID < result[j].ID })
	return result, nil
}

func Tasks(dir string) ([]Task, error) {
	file, err := os.Open(filepath.Join(dir, "tasks.md"))
	if err != nil {
		return nil, err
	}
	defer file.Close()
	var tasks []Task
	scanner := bufio.NewScanner(file)
	line := 0
	for scanner.Scan() {
		line++
		match := taskPattern.FindStringSubmatch(scanner.Text())
		if match == nil {
			continue
		}
		tasks = append(tasks, Task{ID: match[2], Done: strings.EqualFold(match[1], "x"), Text: strings.TrimSpace(match[3]), Line: line})
	}
	return tasks, scanner.Err()
}

func Validate(project *config.Project, id string) error {
	if err := config.ValidName(id); err != nil {
		return err
	}
	dir := project.ChangeDir(id)
	meta, err := LoadMetadata(dir)
	if err != nil {
		return err
	}
	for _, name := range []string{"proposal.md", "design.md", "tasks.md"} {
		if !fsutil.FileExists(filepath.Join(dir, name)) {
			return fmt.Errorf("missing required file %s", name)
		}
	}
	tasks, err := Tasks(dir)
	if err != nil {
		return err
	}
	if len(tasks) == 0 {
		return errors.New("tasks.md must contain stable tasks such as `- [ ] 1.1 Define behavior`")
	}
	capabilities, err := capabilities(dir)
	if err != nil {
		return err
	}
	if len(capabilities) == 0 {
		return errors.New("change must contain at least one specs/<capability>/spec.md delta")
	}
	var problems []string
	for _, capability := range capabilities {
		deltaBytes, err := os.ReadFile(filepath.Join(dir, "specs", capability, "spec.md"))
		if err != nil {
			return err
		}
		baselineBytes, err := os.ReadFile(filepath.Join(project.SpecsDir(), capability, "spec.md"))
		baseline := ""
		if err == nil {
			baseline = string(baselineBytes)
		} else if !os.IsNotExist(err) {
			return err
		}
		if err := spec.ValidateDelta(string(deltaBytes), baseline); err != nil {
			problems = append(problems, capability+": "+err.Error())
		}
	}
	if meta.Visual {
		evidence, err := EvidenceList(dir)
		if err != nil {
			return err
		}
		var visual, verification bool
		for _, item := range evidence.Items {
			switch item.Type {
			case "screenshot", "video":
				visual = true
			case "log", "build":
				verification = true
			}
			stored := filepath.Join(dir, filepath.FromSlash(item.Path))
			actual, err := FileSHA256(stored)
			if err != nil {
				problems = append(problems, fmt.Sprintf("evidence %s is missing or unreadable", item.ID))
			} else if actual != item.SHA256 {
				problems = append(problems, fmt.Sprintf("evidence %s failed SHA-256 verification", item.ID))
			}
		}
		if !visual {
			problems = append(problems, "visual change requires at least one screenshot or video")
		}
		if !verification {
			problems = append(problems, "visual change requires at least one log or build report")
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("validation failed:\n- %s", strings.Join(problems, "\n- "))
	}
	return nil
}

func Archive(project *config.Project, id, agent string) (string, error) {
	if err := config.ValidName(id); err != nil {
		return "", err
	}
	var destination string
	err := withProjectLock(project.Home(), func() error {
		var err error
		destination, err = archiveLocked(project, id, agent)
		return err
	})
	return destination, err
}

func archiveLocked(project *config.Project, id, agent string) (string, error) {
	dir := project.ChangeDir(id)
	if err := Validate(project, id); err != nil {
		return "", err
	}
	tasks, err := Tasks(dir)
	if err != nil {
		return "", err
	}
	var pending []string
	for _, task := range tasks {
		if !task.Done {
			pending = append(pending, task.ID)
		}
	}
	if len(pending) > 0 {
		return "", fmt.Errorf("cannot archive with incomplete tasks: %s", strings.Join(pending, ", "))
	}
	capabilities, err := capabilities(dir)
	if err != nil {
		return "", err
	}
	for _, capability := range capabilities {
		deltaBytes, err := os.ReadFile(filepath.Join(dir, "specs", capability, "spec.md"))
		if err != nil {
			return "", err
		}
		baselinePath := filepath.Join(project.SpecsDir(), capability, "spec.md")
		baselineBytes, err := os.ReadFile(baselinePath)
		baseline := ""
		if err == nil {
			baseline = string(baselineBytes)
		} else if !os.IsNotExist(err) {
			return "", err
		}
		merged, err := spec.Merge(capability, baseline, string(deltaBytes))
		if err != nil {
			return "", fmt.Errorf("merge %s: %w", capability, err)
		}
		if err := fsutil.AtomicWriteFile(baselinePath, []byte(merged)); err != nil {
			return "", err
		}
	}
	archiveID := time.Now().UTC().Format("2006-01-02") + "-" + id
	destination := filepath.Join(project.ArchiveDir(), archiveID)
	for suffix := 2; fsutil.FileExists(destination) || directoryExists(destination); suffix++ {
		destination = filepath.Join(project.ArchiveDir(), fmt.Sprintf("%s-%d-%s", time.Now().UTC().Format("2006-01-02"), suffix, id))
	}
	if err := os.MkdirAll(project.ArchiveDir(), 0o755); err != nil {
		return "", err
	}
	if err := os.Rename(dir, destination); err != nil {
		return "", fmt.Errorf("move change to archive: %w", err)
	}
	if err := AppendHistory(project, HistoryEvent{Action: "archived", Change: id, Agent: agent, Details: filepath.Base(destination)}); err != nil {
		return destination, err
	}
	return destination, nil
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

func capabilities(dir string) ([]string, error) {
	root := filepath.Join(dir, "specs")
	entries, err := os.ReadDir(root)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []string
	for _, entry := range entries {
		if entry.IsDir() && fsutil.FileExists(filepath.Join(root, entry.Name(), "spec.md")) {
			result = append(result, entry.Name())
		}
	}
	sort.Strings(result)
	return result, nil
}

func AddEvidence(dir, kind, source, description, agent string) (Evidence, error) {
	if dir == "" {
		return Evidence{}, fmt.Errorf("invalid change ID")
	}
	switch kind {
	case "screenshot", "video", "log", "build":
	default:
		return Evidence{}, fmt.Errorf("evidence type must be screenshot, video, log or build")
	}
	if !fsutil.FileExists(source) {
		return Evidence{}, fmt.Errorf("evidence file does not exist: %s", source)
	}
	hash, err := FileSHA256(source)
	if err != nil {
		return Evidence{}, err
	}
	var item Evidence
	err = withChangeLock(dir, func() error {
		evidence, err := EvidenceList(dir)
		if err != nil {
			return err
		}
		item = Evidence{
			ID:          fmt.Sprintf("ev-%03d", len(evidence.Items)+1),
			Type:        kind,
			Path:        filepath.ToSlash(filepath.Join("evidence", fmt.Sprintf("%03d%s", len(evidence.Items)+1, strings.ToLower(filepath.Ext(source))))),
			Original:    filepath.Base(source),
			SHA256:      hash,
			Description: description,
			AddedBy:     agent,
			AddedAt:     time.Now().UTC(),
		}
		destination := filepath.Join(dir, filepath.FromSlash(item.Path))
		if err := fsutil.CopyFile(source, destination); err != nil {
			return err
		}
		evidence.Items = append(evidence.Items, item)
		return writeJSON(filepath.Join(dir, "evidence.json"), evidence)
	})
	return item, err
}

func EvidenceList(dir string) (EvidenceFile, error) {
	if dir == "" {
		return EvidenceFile{}, fmt.Errorf("invalid change ID")
	}
	var evidence EvidenceFile
	data, err := os.ReadFile(filepath.Join(dir, "evidence.json"))
	if os.IsNotExist(err) {
		return evidence, nil
	}
	if err != nil {
		return evidence, err
	}
	if err := json.Unmarshal(data, &evidence); err != nil {
		return evidence, fmt.Errorf("parse evidence.json: %w", err)
	}
	return evidence, nil
}

func FileSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

func ReadText(path string) string {
	data, err := os.ReadFile(path)
	if err != nil {
		return ""
	}
	return string(data)
}

func writeJSON(path string, value any) error {
	data, err := json.MarshalIndent(value, "", "  ")
	if err != nil {
		return err
	}
	return fsutil.AtomicWriteFile(path, []byte(string(data)+"\n"))
}
