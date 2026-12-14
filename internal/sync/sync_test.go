package sync

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/launch"
)

func TestUpdateWritesEveryAgentEntryAndDetectsDrift(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic"}
	changed, err := Update(project, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != len(Targets())+len(launch.Files()) {
		t.Fatalf("expected %d changes, updated %d: %v", len(Targets())+len(launch.Files()), len(changed), changed)
	}
	for _, target := range Targets() {
		path := filepath.Join(root, filepath.FromSlash(target.Path))
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing %s: %v", target.Path, err)
		}
		text := string(data)
		if !strings.Contains(text, "<!-- OAR:BEGIN") || !strings.Contains(text, "<!-- OAR:END -->") {
			t.Fatalf("%s is missing the managed block", target.Path)
		}
		if !strings.Contains(text, "scripts/install.ps1") || !strings.Contains(text, "scripts/install.sh") {
			t.Fatalf("%s does not contain no-oar bootstrap commands", target.Path)
		}
		if target.Name == "codex-opencode" {
			if !strings.Contains(text, "Codex") || !strings.Contains(text, "OpenCode") || !strings.Contains(text, "oar graph") {
				t.Fatalf("AGENTS.md does not describe the shared agent contract:\n%s", text)
			}
		}
	}
	cursor, err := os.ReadFile(filepath.Join(root, ".cursor", "rules", "oar.mdc"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(cursor), "---\nalwaysApply: true\n---") {
		t.Fatalf("cursor frontmatter missing:\n%s", cursor)
	}
	windsurf, err := os.ReadFile(filepath.Join(root, ".windsurf", "rules", "oar.md"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(string(windsurf), "---\ntrigger: always_on\n---") {
		t.Fatalf("windsurf frontmatter missing:\n%s", windsurf)
	}
	changed, err = Update(project, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("fresh sync reported drift: %v", changed)
	}
}

func TestUpdatePreservesUserContentAndReportsDrift(t *testing.T) {
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic"}
	if _, err := Update(project, false); err != nil {
		t.Fatal(err)
	}
	agentsPath := filepath.Join(root, "AGENTS.md")
	data, err := os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	custom := "# Team notes\n\nKeep this paragraph.\n\n" + string(data)
	if err := os.WriteFile(agentsPath, []byte(custom), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := Update(project, false); err != nil {
		t.Fatal(err)
	}
	data, err = os.ReadFile(agentsPath)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "Keep this paragraph.") {
		t.Fatal("custom content outside the managed block was lost")
	}
	outside := string(data) + "\nmanual note outside the block\n"
	if err := os.WriteFile(agentsPath, []byte(outside), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err := Update(project, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 0 {
		t.Fatalf("user content outside the block must not count as drift: %v", changed)
	}
	drifted := strings.Replace(string(data), "oar graph", "stale graph command", 1)
	if drifted == string(data) {
		t.Fatal("fixture did not alter the managed block")
	}
	if err := os.WriteFile(agentsPath, []byte(drifted), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err = Update(project, true)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 1 || changed[0] != "AGENTS.md" {
		t.Fatalf("expected AGENTS.md drift, got %v", changed)
	}
}
