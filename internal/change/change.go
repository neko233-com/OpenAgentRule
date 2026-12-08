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
	"github.com/neko233-com/OpenAgentRule/internal/domain"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/spec"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

type Metadata struct {
	ID         string    `json:"id"`
	Capability string    `json:"capability"`
	Profile    string    `json:"profile"`
	Visual     bool      `json:"visual"`
	Full       bool      `json:"full,omitempty"`
	Stream     string    `json:"stream,omitempty"`
	DependsOn  []string  `json:"depends_on,omitempty"`
	Scope      []string  `json:"scope,omitempty"`
	CreatedAt  time.Time `json:"created_at"`
}

// Options controls change creation. Zero values inherit the project profile
// and create an unassigned, unscoped change.
type Options struct {
	Capability string
	Profile    string
	Visual     bool
	Full       bool
	Stream     string
	DependsOn  []string
	Scope      []string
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

func CreateWithOptions(project *config.Project, id string, opts Options) error {
	if err := config.ValidName(id); err != nil {
		return err
	}
	if err := config.ValidName(opts.Capability); err != nil {
		return fmt.Errorf("invalid capability: %w", err)
	}
	profile := strings.TrimSpace(opts.Profile)
	if profile == "" {
		profile = project.Profile
	}
	pack, err := domain.Resolve(project.Home(), profile)
	if err != nil {
		return err
	}
	stream := strings.TrimSpace(opts.Stream)
	if stream != "" {
		if err := config.ValidName(stream); err != nil {
			return fmt.Errorf("invalid stream: %w", err)
		}
	}
	depends, err := normalizeDepends(id, opts.DependsOn)
	if err != nil {
		return err
	}
	scope, err := normalizeScope(opts.Scope)
	if err != nil {
		return err
	}
	dir := project.ChangeDir(id)
	if _, err := os.Stat(dir); err == nil {
		return fmt.Errorf("change %q already exists at %s", id, dir)
	} else if !os.IsNotExist(err) {
		return err
	}
	info := templates.ChangeInfo{
		ID: id, Capability: opts.Capability, Profile: profile, Stream: stream,
		Visual: opts.Visual, Full: opts.Full, DependsOn: depends, Scope: scope, Pack: pack,
	}
	if opts.Full {
		if err := fsutil.WriteFile(filepath.Join(dir, "proposal.md"), templates.Proposal(info)); err != nil {
			return err
		}
		if err := fsutil.WriteFile(filepath.Join(dir, "design.md"), templates.Design(info)); err != nil {
			return err
		}
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "tasks.md"), templates.Tasks(info)); err != nil {
		return err
	}
	if err := fsutil.WriteFile(filepath.Join(dir, "specs", opts.Capability, "spec.md"), templates.Delta(opts.Capability)); err != nil {
		return err
	}
	meta := Metadata{
		ID: id, Capability: opts.Capability, Profile: profile, Visual: opts.Visual, Full: opts.Full,
		Stream: stream, DependsOn: depends, Scope: scope, CreatedAt: time.Now().UTC(),
	}
	if err := writeJSON(filepath.Join(dir, "change.json"), meta); err != nil {
		return err
	}
	if err := writeJSON(filepath.Join(dir, "evidence.json"), EvidenceFile{Items: []Evidence{}}); err != nil {
		return err
	}
	return AppendHistory(project, HistoryEvent{Action: "proposed", Change: id, Details: opts.Capability})
}

func normalizeDepends(id string, values []string) ([]string, error) {
	var result []string
	seen := make(map[string]bool)
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(item)
			if item == "" {
				continue
			}
			if err := config.ValidName(item); err != nil {
				return nil, fmt.Errorf("invalid dependency: %w", err)
			}
			if item == id {
				return nil, fmt.Errorf("change %q cannot depend on itself", id)
			}
			if seen[item] {
				continue
			}
			seen[item] = true
			result = append(result, item)
		}
	}
	return result, nil
}

func normalizeScope(values []string) ([]string, error) {
	var result []string
	seen := make(map[string]bool)
	for _, value := range values {
		for _, item := range strings.Split(value, ",") {
			item = strings.TrimSpace(strings.ReplaceAll(item, `\`, "/"))
			item = strings.TrimSuffix(item, "/")
			if item == "" {
				continue
			}
			if err := validScopePattern(item); err != nil {
				return nil, err
			}
			if seen[item] {
				continue
			}
			seen[item] = true
			result = append(result, item)
		}
	}
	return result, nil
}

func validScopePattern(value string) error {
	if value == "" || value == "." {
		return fmt.Errorf("invalid scope %q: use a relative path or glob", value)
	}
	if strings.HasPrefix(value, "/") || strings.Contains(value, ":") {
		return fmt.Errorf("invalid scope %q: absolute paths and drive letters are not allowed", value)
	}
	for _, segment := range strings.Split(value, "/") {
		if segment == ".." {
			return fmt.Errorf("invalid scope %q: parent traversal is not allowed", value)
		}
	}
	for _, r := range value {
		if r < 0x20 {
			return fmt.Errorf("invalid scope %q: control characters are not allowed", value)
		}
	}
	return nil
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
	if err := json.Unmarshal(fsutil.TrimBOM(data), &meta); err != nil {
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
		text := strings.TrimPrefix(scanner.Text(), "\ufeff")
		match := taskPattern.FindStringSubmatch(text)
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
	full := meta.Full || (fsutil.FileExists(filepath.Join(dir, "proposal.md")) && fsutil.FileExists(filepath.Join(dir, "design.md")))
	required := []string{"tasks.md"}
	if full {
		required = append(required, "proposal.md", "design.md")
	}
	for _, name := range required {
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
	pack, packErr := domain.Resolve(project.Home(), meta.Profile)
	if packErr != nil {
		problems = append(problems, packErr.Error())
	}
	if meta.Stream != "" {
		if err := config.ValidName(meta.Stream); err != nil {
			problems = append(problems, "stream: "+err.Error())
		}
	}
	for _, dep := range meta.DependsOn {
		if err := config.ValidName(dep); err != nil {
			problems = append(problems, fmt.Sprintf("dependency %q: %v", dep, err))
			continue
		}
		if dep == id {
			problems = append(problems, "change cannot depend on itself")
			continue
		}
		if !changeExists(project, dep) {
			problems = append(problems, fmt.Sprintf("dependency %q is neither an active change nor an archived change", dep))
		}
	}
	for _, scope := range meta.Scope {
		if err := validScopePattern(scope); err != nil {
			problems = append(problems, err.Error())
		}
	}
	if cycle := dependencyCycle(project, id); len(cycle) > 0 {
		problems = append(problems, "dependency cycle: "+strings.Join(cycle, " -> "))
	}
	evidence, err := EvidenceList(dir)
	if err != nil {
		return err
	}
	for _, item := range evidence.Items {
		if !domain.ValidEvidenceType(item.Type) {
			problems = append(problems, fmt.Sprintf("evidence %s has unsupported type %q", item.ID, item.Type))
		}
		stored := filepath.Join(dir, filepath.FromSlash(item.Path))
		actual, err := FileSHA256(stored)
		if err != nil {
			problems = append(problems, fmt.Sprintf("evidence %s is missing or unreadable", item.ID))
		} else if actual != item.SHA256 {
			problems = append(problems, fmt.Sprintf("evidence %s failed SHA-256 verification", item.ID))
		}
	}
	if packErr == nil && (meta.Visual || pack.Evidence.Always) {
		if len(pack.Evidence.Primary) > 0 && !hasEvidenceType(evidence.Items, pack.Evidence.Primary) {
			problems = append(problems, fmt.Sprintf("domain %q requires primary evidence: one of %s", pack.Name, strings.Join(pack.Evidence.Primary, ", ")))
		}
		if len(pack.Evidence.Verify) > 0 && !hasEvidenceType(evidence.Items, pack.Evidence.Verify) {
			problems = append(problems, fmt.Sprintf("domain %q requires verification evidence: one of %s", pack.Name, strings.Join(pack.Evidence.Verify, ", ")))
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
	if err := recoverArchives(project, id); err != nil {
		return "", fmt.Errorf("recover interrupted archive for %s first: %w", id, err)
	}
	var destination string
	err := withChangeAndProjectLock(project.Home(), project.ChangeDir(id), func(lock *changeLock) error {
		var err error
		destination, err = archiveLocked(project, id, agent, lock)
		return err
	})
	return destination, err
}

func archiveLocked(project *config.Project, id, agent string, changeLock *changeLock) (destination string, err error) {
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
	meta, err := LoadMetadata(dir)
	if err != nil {
		return "", err
	}
	for _, dep := range meta.DependsOn {
		if IsActive(project, dep) {
			return "", fmt.Errorf("cannot archive before dependency %q is archived; finish %s first", dep, dep)
		}
		if !IsArchived(project, dep) {
			return "", fmt.Errorf("dependency %q is neither active nor archived", dep)
		}
	}
	capabilities, err := capabilities(dir)
	if err != nil {
		return "", err
	}
	writes := make([]archiveSpecWrite, 0, len(capabilities))
	for _, capability := range capabilities {
		if err := config.ValidName(capability); err != nil {
			return "", fmt.Errorf("invalid capability directory %q: %w", capability, err)
		}
		deltaBytes, err := os.ReadFile(filepath.Join(dir, "specs", capability, "spec.md"))
		if err != nil {
			return "", err
		}
		baselinePath := filepath.Join(project.SpecsDir(), capability, "spec.md")
		baselineBytes, err := os.ReadFile(baselinePath)
		existed := err == nil
		baseline := ""
		if existed {
			baseline = string(baselineBytes)
		} else if !os.IsNotExist(err) {
			return "", err
		}
		merged, err := spec.Merge(capability, baseline, string(deltaBytes))
		if err != nil {
			return "", fmt.Errorf("merge %s: %w", capability, err)
		}
		writes = append(writes, archiveSpecWrite{capability: capability, path: baselinePath, before: baselineBytes, existed: existed, merged: []byte(merged)})
	}
	// Change ids are commonly written as 2026-12-08-my-change. Prefixing today's
	// date again produced 2026-12-08-2026-12-08-my-change, so an id that already
	// starts with a date is used as its own archive name.
	archiveName := archiveNameFor(time.Now().UTC(), id)
	for suffix := 2; fsutil.FileExists(filepath.Join(project.ArchiveDir(), archiveName)) || directoryExists(filepath.Join(project.ArchiveDir(), archiveName)); suffix++ {
		archiveName = fmt.Sprintf("%s-%d", archiveNameFor(time.Now().UTC(), id), suffix)
	}
	historyID, err := newHistoryEventID()
	if err != nil {
		return "", err
	}
	journal := journalFromWrites(id, archiveName, historyID, agent, writes)
	if err := writeArchiveJournal(dir, journal); err != nil {
		return "", fmt.Errorf("write archive recovery journal: %w", err)
	}
	moved := false
	applied := 0
	defer func() {
		if moved {
			return
		}
		if rollbackErr := restoreArchiveSpecs(project, writes, applied); rollbackErr != nil {
			destination = ""
			err = errors.Join(err, fmt.Errorf("archive rollback failed; recovery journal retained: %w", rollbackErr))
			return
		}
		if removeErr := os.Remove(archiveJournalPath(dir)); removeErr != nil && !os.IsNotExist(removeErr) {
			err = errors.Join(err, fmt.Errorf("remove archive recovery journal: %w", removeErr))
		}
	}()
	for i := range writes {
		if err := fsutil.AtomicWriteFile(writes[i].path, writes[i].merged); err != nil {
			return "", fmt.Errorf("merge %s into baseline: %w", writes[i].capability, err)
		}
		applied++
	}
	if err := os.MkdirAll(project.ArchiveDir(), 0o755); err != nil {
		return "", err
	}
	destination = filepath.Join(project.ArchiveDir(), archiveName)
	if err := os.Rename(dir, destination); err != nil {
		return "", fmt.Errorf("move change to archive: %w", err)
	}
	moved = true
	changeLock.moveTo(destination)
	journal.Phase = "moved"
	if err := writeArchiveJournal(destination, journal); err != nil {
		return destination, fmt.Errorf("archive moved but could not update recovery journal; run `oar recover`: %w", err)
	}
	if err := appendHistoryLocked(project, HistoryEvent{ID: historyID, Action: "archived", Change: id, Agent: agent, Details: archiveName}); err != nil {
		return destination, err
	}
	if err := os.Remove(archiveJournalPath(destination)); err != nil && !os.IsNotExist(err) {
		return destination, fmt.Errorf("remove completed archive journal: %w", err)
	}
	return destination, nil
}

func directoryExists(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

var leadingDate = regexp.MustCompile(`^\d{4}-\d{2}-\d{2}-`)

// archiveNameFor dates an archive exactly once: ids without a date get today's,
// ids that already carry one keep it so the archive sorts by the change's date.
func archiveNameFor(now time.Time, id string) string {
	if leadingDate.MatchString(id) {
		return id
	}
	return now.Format("2006-01-02") + "-" + id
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
	if !domain.ValidEvidenceType(kind) {
		return Evidence{}, fmt.Errorf("evidence type must be one of %s", strings.Join(domain.EvidenceTypes(), ", "))
	}
	if !fsutil.FileExists(source) {
		return Evidence{}, fmt.Errorf("evidence file does not exist: %s", source)
	}
	hash, err := FileSHA256(source)
	if err != nil {
		return Evidence{}, err
	}
	var item Evidence
	err = withChangeLock(dir, func(_ *changeLock) error {
		// Evidence does not append history; keeping its change-local lock avoids
		// nesting project locks in this API used by CLI and tests.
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
	if err := json.Unmarshal(fsutil.TrimBOM(data), &evidence); err != nil {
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
