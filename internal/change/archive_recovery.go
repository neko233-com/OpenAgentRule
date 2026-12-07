package change

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
)

const archiveJournalFile = "archive-journal.json"

type archiveJournal struct {
	Version     int           `json:"version"`
	ID          string        `json:"id"`
	Phase       string        `json:"phase"`
	ArchiveName string        `json:"archive_name"`
	HistoryID   string        `json:"history_id"`
	Agent       string        `json:"agent,omitempty"`
	Specs       []journalSpec `json:"specs"`
}

type journalSpec struct {
	Capability   string `json:"capability"`
	Before       []byte `json:"before,omitempty"`
	Existed      bool   `json:"existed"`
	MergedSHA256 string `json:"merged_sha256"`
}

type archiveSpecWrite struct {
	capability string
	path       string
	before     []byte
	existed    bool
	merged     []byte
}

func archiveJournalPath(dir string) string {
	return filepath.Join(dir, archiveJournalFile)
}

func writeArchiveJournal(dir string, journal archiveJournal) error {
	journal.Version = 1
	if journal.Phase == "" {
		journal.Phase = "prepared"
	}
	if err := validateArchiveJournal(journal); err != nil {
		return err
	}
	return writeJSON(archiveJournalPath(dir), journal)
}

func loadArchiveJournal(dir string) (archiveJournal, error) {
	var journal archiveJournal
	data, err := os.ReadFile(archiveJournalPath(dir))
	if err != nil {
		return journal, err
	}
	if err := json.Unmarshal(fsutil.TrimBOM(data), &journal); err != nil {
		return journal, fmt.Errorf("parse %s: %w", archiveJournalPath(dir), err)
	}
	if err := validateArchiveJournal(journal); err != nil {
		return journal, fmt.Errorf("%s: %w", archiveJournalPath(dir), err)
	}
	return journal, nil
}

func validateArchiveJournal(journal archiveJournal) error {
	if journal.Version != 1 {
		return fmt.Errorf("unsupported archive journal version %d", journal.Version)
	}
	if err := config.ValidName(journal.ID); err != nil {
		return err
	}
	if journal.Phase != "prepared" && journal.Phase != "moved" {
		return fmt.Errorf("invalid archive journal phase %q", journal.Phase)
	}
	if err := config.ValidName(journal.ArchiveName); err != nil {
		return fmt.Errorf("invalid archive name: %w", err)
	}
	if len(journal.Specs) == 0 {
		return errors.New("archive journal has no capability specs")
	}
	seen := make(map[string]bool)
	for _, spec := range journal.Specs {
		if err := config.ValidName(spec.Capability); err != nil {
			return fmt.Errorf("invalid journal capability: %w", err)
		}
		if seen[spec.Capability] {
			return fmt.Errorf("duplicate journal capability %q", spec.Capability)
		}
		seen[spec.Capability] = true
		if len(spec.MergedSHA256) != 64 {
			return fmt.Errorf("invalid merged SHA-256 for %q", spec.Capability)
		}
	}
	return nil
}

func journalFromWrites(id, archiveName, historyID, agent string, writes []archiveSpecWrite) archiveJournal {
	journal := archiveJournal{Version: 1, ID: id, Phase: "prepared", ArchiveName: archiveName, HistoryID: historyID, Agent: agent}
	for _, write := range writes {
		hash := sha256.Sum256(write.merged)
		journal.Specs = append(journal.Specs, journalSpec{
			Capability: write.capability, Before: append([]byte(nil), write.before...), Existed: write.existed,
			MergedSHA256: hex.EncodeToString(hash[:]),
		})
	}
	return journal
}

func RecoverArchives(project *config.Project) error {
	return recoverArchives(project, "")
}

// PendingRecoveries lists change/archive directories that still contain an
// interrupted-archive journal. It is read-only.
func PendingRecoveries(project *config.Project) ([]string, error) {
	return journalContainingDirs(project)
}

func recoverArchives(project *config.Project, onlyID string) error {
	dirs, err := journalContainingDirs(project)
	if err != nil {
		return err
	}
	var problems []error
	for _, dir := range dirs {
		journal, err := loadArchiveJournal(dir)
		if err != nil {
			problems = append(problems, err)
			continue
		}
		if onlyID != "" && journal.ID != onlyID {
			continue
		}
		activeDir := project.ChangeDir(journal.ID)
		archiveDir := filepath.Join(project.ArchiveDir(), journal.ArchiveName)
		if filepath.Clean(dir) != filepath.Clean(activeDir) && filepath.Clean(dir) != filepath.Clean(archiveDir) {
			problems = append(problems, fmt.Errorf("archive journal for %q is in unexpected directory %s", journal.ID, dir))
			continue
		}
		err = withChangeAndProjectLock(project.Home(), dir, func(lock *changeLock) error {
			if err := recoverOneArchive(project, dir, journal); err != nil {
				return err
			}
			if filepath.Clean(dir) == filepath.Clean(filepath.Join(project.ArchiveDir(), journal.ArchiveName)) {
				lock.release()
			}
			return nil
		})
		if err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

func journalContainingDirs(project *config.Project) ([]string, error) {
	var result []string
	for _, root := range []string{project.ChangesDir(), project.ArchiveDir()} {
		entries, err := os.ReadDir(root)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil {
			return nil, err
		}
		for _, entry := range entries {
			if entry.IsDir() && fsutil.FileExists(archiveJournalPath(filepath.Join(root, entry.Name()))) {
				result = append(result, filepath.Join(root, entry.Name()))
			}
		}
	}
	sort.Strings(result)
	return result, nil
}

func recoverOneArchive(project *config.Project, journalDir string, journal archiveJournal) error {
	activeDir := project.ChangeDir(journal.ID)
	archivePath := filepath.Join(project.ArchiveDir(), journal.ArchiveName)
	_, activeErr := os.Stat(activeDir)
	activeExists := activeErr == nil
	_, archiveErr := os.Stat(archivePath)
	archiveExists := archiveErr == nil
	if activeErr != nil && !os.IsNotExist(activeErr) {
		return activeErr
	}
	if archiveErr != nil && !os.IsNotExist(archiveErr) {
		return archiveErr
	}
	if archiveExists && activeExists {
		return fmt.Errorf("archive recovery for %q needs review: both active change and %s exist", journal.ID, archivePath)
	}
	if archiveExists {
		if filepath.Clean(journalDir) != filepath.Clean(archivePath) {
			return fmt.Errorf("archive recovery for %q needs review: archive exists but journal is in %s", journal.ID, journalDir)
		}
		// The rename is the commit point. Phase=moved may not have been written
		// before a crash, but a journal inside the archive proves the move.
		journal.Phase = "moved"
		if journal.HistoryID == "" {
			return fmt.Errorf("archive journal for %q has no history event ID", journal.ID)
		}
		if err := appendHistoryLocked(project, HistoryEvent{ID: journal.HistoryID, Action: "archived", Change: journal.ID, Agent: journal.Agent, Details: journal.ArchiveName}); err != nil {
			return err
		}
		if err := os.Remove(archiveJournalPath(archivePath)); err != nil && !os.IsNotExist(err) {
			return err
		}
		return nil
	}
	if !activeExists {
		return fmt.Errorf("archive recovery for %q needs review: neither active change nor %s exists", journal.ID, archivePath)
	}
	if journal.Phase == "moved" {
		return fmt.Errorf("archive recovery for %q needs review: journal says moved, but archive %s is absent and the active directory exists", journal.ID, archivePath)
	}
	if filepath.Clean(journalDir) != filepath.Clean(activeDir) {
		return fmt.Errorf("archive journal for %q is in unexpected directory %s", journal.ID, journalDir)
	}
	for _, spec := range journal.Specs {
		if err := rollbackJournalSpec(project, spec); err != nil {
			return fmt.Errorf("rollback %s: %w", spec.Capability, err)
		}
	}
	if err := os.Remove(archiveJournalPath(activeDir)); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func rollbackJournalSpec(project *config.Project, spec journalSpec) error {
	path := filepath.Join(project.SpecsDir(), spec.Capability, "spec.md")
	current, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		if spec.Existed {
			return fmt.Errorf("baseline %s is missing; refusing to reconstruct without manual review", path)
		}
		return nil
	}
	if err != nil {
		return err
	}
	if spec.Existed && bytes.Equal(current, spec.Before) {
		return nil
	}
	merged, err := hex.DecodeString(spec.MergedSHA256)
	if err != nil {
		return err
	}
	actual := sha256.Sum256(current)
	if !bytes.Equal(actual[:], merged) {
		return fmt.Errorf("baseline %s changed after the interrupted archive; refusing to overwrite manual edits", path)
	}
	if spec.Existed {
		return fsutil.AtomicWriteFile(path, spec.Before)
	}
	if err := os.Remove(path); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func restoreArchiveSpecs(project *config.Project, writes []archiveSpecWrite, applied int) error {
	var problems []error
	for i := applied - 1; i >= 0; i-- {
		write := writes[i]
		spec := journalSpec{
			Capability: write.capability, Before: write.before, Existed: write.existed,
			MergedSHA256: hashBytes(write.merged),
		}
		if err := rollbackJournalSpec(project, spec); err != nil {
			problems = append(problems, err)
		}
	}
	return errors.Join(problems...)
}

func hashBytes(data []byte) string {
	hash := sha256.Sum256(data)
	return hex.EncodeToString(hash[:])
}
