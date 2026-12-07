package change

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func TestConcurrentArchivesDoNotLostCapabilityUpdates(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"one", "two"} {
		if err := Create(project, id, "core", false); err != nil {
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

func TestConcurrentEvidenceAddsDoNotLoseItems(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	if err := Create(project, "evidence-race", "core", true); err != nil {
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
