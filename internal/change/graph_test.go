package change

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/neko233-com/OpenAgentRule/internal/config"
)

func newTestProject(t *testing.T) *config.Project {
	t.Helper()
	root := t.TempDir()
	project := &config.Project{Root: root, ConfigDir: filepath.Join(root, "agent-rule"), Profile: "generic", Dirs: config.DefaultDirs("en")}
	if err := config.Save(project.ConfigDir, *project); err != nil {
		t.Fatal(err)
	}
	for _, dir := range []string{project.SpecsDir(), project.ChangesDir(), project.ArchiveDir()} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return project
}

func mustCreate(t *testing.T, project *config.Project, id string, opts Options) {
	t.Helper()
	opts.Capability = firstNonEmpty(opts.Capability, "core")
	if err := CreateWithOptions(project, id, opts); err != nil {
		t.Fatal(err)
	}
}

func firstNonEmpty(values ...string) string {
	for _, value := range values {
		if value != "" {
			return value
		}
	}
	return ""
}

func completeTasks(t *testing.T, project *config.Project, id string) {
	t.Helper()
	path := filepath.Join(project.ChangeDir(id), "tasks.md")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(strings.ReplaceAll(string(data), "- [ ]", "- [x]")), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestGraphDetectsScopeConflictsButSkipsDependentChanges(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "core-work", Options{Stream: "core", Scope: []string{"src/core/**"}})
	mustCreate(t, project, "ui-work", Options{Stream: "ui", Scope: []string{"src/ui/**"}})
	mustCreate(t, project, "ui-followup", Options{Stream: "ui", DependsOn: []string{"ui-work"}, Scope: []string{"src/ui/**"}})
	mustCreate(t, project, "art-work", Options{Stream: "art", Scope: []string{"src/art/**"}})
	mustCreate(t, project, "vfx-work", Options{Stream: "vfx", Scope: []string{"src/art/vfx/**"}})

	graph, err := BuildGraph(project)
	if err != nil {
		t.Fatal(err)
	}
	if len(graph.Conflicts) != 1 {
		t.Fatalf("expected one independent scope conflict, got %#v", graph.Conflicts)
	}
	conflict := graph.Conflicts[0]
	if conflict.Change != "art-work" || conflict.Other != "vfx-work" {
		t.Fatalf("unexpected conflict pair: %#v", conflict)
	}
	if len(graph.Changes) != 5 {
		t.Fatalf("expected five active changes, got %d", len(graph.Changes))
	}
	for _, item := range graph.Changes {
		if item.ID == "ui-followup" && (len(item.BlockedBy) != 1 || item.BlockedBy[0] != "ui-work") {
			t.Fatalf("dependent change should be blocked by its active dependency: %#v", item)
		}
	}
}

func TestArchiveRequiresDependenciesToBeArchived(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "base", Options{Capability: "base", Scope: []string{"src/base/**"}})
	mustCreate(t, project, "child", Options{Capability: "child", DependsOn: []string{"base"}, Scope: []string{"src/child/**"}})
	completeTasks(t, project, "child")
	if err := Validate(project, "child"); err != nil {
		t.Fatalf("active dependency should be a valid plan: %v", err)
	}
	if _, err := Archive(project, "child", "tester"); err == nil || !strings.Contains(err.Error(), "cannot archive before dependency") {
		t.Fatalf("archive should be blocked by active dependency, got %v", err)
	}
	completeTasks(t, project, "base")
	if _, err := Archive(project, "base", "tester"); err != nil {
		t.Fatal(err)
	}
	if !IsArchived(project, "base") || IsActive(project, "base") {
		t.Fatal("archived change state is wrong")
	}
	if _, err := Archive(project, "child", "tester"); err != nil {
		t.Fatalf("child should archive after dependency: %v", err)
	}
}

func TestValidateDetectsDependencyCycleAndUnknownDependency(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "alpha", Options{DependsOn: []string{"beta"}})
	mustCreate(t, project, "beta", Options{DependsOn: []string{"alpha"}})
	if err := Validate(project, "alpha"); err == nil || !strings.Contains(err.Error(), "dependency cycle") {
		t.Fatalf("expected cycle detection, got %v", err)
	}
	mustCreate(t, project, "ghost-ref", Options{DependsOn: []string{"missing-change"}})
	if err := Validate(project, "ghost-ref"); err == nil || !strings.Contains(err.Error(), "neither an active change nor an archived change") {
		t.Fatalf("expected unknown dependency failure, got %v", err)
	}
	graph, err := BuildGraph(project)
	if err != nil {
		t.Fatal(err)
	}
	var cyclic, missing bool
	for _, problem := range graph.Problems {
		if strings.Contains(problem, "dependency cycle") {
			cyclic = true
		}
		if strings.Contains(problem, "missing-change") {
			missing = true
		}
	}
	if !cyclic || !missing {
		t.Fatalf("graph problems missing cycle/unknown dependency: %#v", graph.Problems)
	}
}

func TestBlenderDomainAlwaysRequiresRenderAndLog(t *testing.T) {
	project := newTestProject(t)
	mustCreate(t, project, "sculpt", Options{Profile: "blender"})
	if err := Validate(project, "sculpt"); err == nil || !strings.Contains(err.Error(), "requires primary evidence") {
		t.Fatalf("blender without evidence should fail, got %v", err)
	}
	render := filepath.Join(t.TempDir(), "render.png")
	log := filepath.Join(t.TempDir(), "render.log")
	if err := os.WriteFile(render, []byte("render-bytes"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(log, []byte("cycles=64 samples=128"), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := AddEvidence(project.ChangeDir("sculpt"), "render", render, "final render", "artist"); err != nil {
		t.Fatal(err)
	}
	if _, err := AddEvidence(project.ChangeDir("sculpt"), "log", log, "render log", "artist"); err != nil {
		t.Fatal(err)
	}
	if err := Validate(project, "sculpt"); err != nil {
		t.Fatalf("blender change with render and log should validate: %v", err)
	}
}

func TestCreateRejectsUnsafeScopeAndSelfDependency(t *testing.T) {
	project := newTestProject(t)
	if err := CreateWithOptions(project, "unsafe", Options{Capability: "core", Scope: []string{"../outside"}}); err == nil {
		t.Fatal("parent traversal scope was accepted")
	}
	if err := CreateWithOptions(project, "self", Options{Capability: "core", DependsOn: []string{"self"}}); err == nil {
		t.Fatal("self dependency was accepted")
	}
	if err := CreateWithOptions(project, "unknown-domain", Options{Capability: "core", Profile: "not-a-domain"}); err == nil {
		t.Fatal("unknown domain was accepted")
	}
}
