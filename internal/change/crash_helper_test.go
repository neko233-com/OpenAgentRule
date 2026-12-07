package change

import (
	"os"
	"testing"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

// TestArchiveCrashHelper is not a normal test. It is invoked as a child process
// by archive_crash_test.go and exits immediately after writing a recovery journal.
func TestArchiveCrashHelper(t *testing.T) {
	if os.Getenv("OAR_ARCHIVE_CRASH_HELPER") != "1" {
		t.Skip("helper process only")
	}
	root := os.Getenv("OAR_ARCHIVE_CRASH_ROOT")
	if root == "" {
		t.Fatal("missing OAR_ARCHIVE_CRASH_ROOT")
	}
	project := &config.Project{Root: root, ConfigDir: root, Dirs: config.DefaultDirs("en")}
	dir := project.ChangeDir(os.Getenv("OAR_ARCHIVE_CRASH_ID"))
	journal := archiveJournal{
		Version: 1, ID: os.Getenv("OAR_ARCHIVE_CRASH_ID"), Phase: "prepared",
		ArchiveName: "2026-12-07-crash-process",
		Specs: []journalSpec{{
			Capability: "alpha", Before: []byte("original baseline"), Existed: true,
			MergedSHA256: os.Getenv("OAR_ARCHIVE_CRASH_MERGED_SHA"),
		}},
	}
	if err := writeArchiveJournal(dir, journal); err != nil {
		t.Fatal(err)
	}
	os.Exit(97)
}
