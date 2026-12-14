package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/launch"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

var markerPattern = regexp.MustCompile(`(?s)<!-- OAR:BEGIN.*?<!-- OAR:END -->`)

// Target is one agent entry file that receives the managed OAR block.
type Target struct {
	// Name identifies the agent family in status output.
	Name string
	// Path is relative to the project root.
	Path string
	// Header is prepended only when the file is first created.
	Header string
}

// Targets lists every supported agent entry file. AGENTS.md is the shared
// standard read by Codex and OpenCode; the other files cover vendor-specific
// discovery.
func Targets() []Target {
	return []Target{
		{Name: "codex-opencode", Path: "AGENTS.md"},
		{Name: "claude", Path: "CLAUDE.md"},
		{Name: "gemini", Path: "GEMINI.md"},
		{Name: "workbuddy", Path: "CODEBUDDY.md"},
		{Name: "aider", Path: "CONVENTIONS.md"},
		{Name: "copilot", Path: ".github/copilot-instructions.md"},
		{Name: "cursor", Path: ".cursor/rules/oar.mdc", Header: "---\nalwaysApply: true\n---\n\n"},
		{Name: "trae", Path: ".trae/rules/oar.md"},
		{Name: "windsurf", Path: ".windsurf/rules/oar.md", Header: "---\ntrigger: always_on\n---\n\n"},
		{Name: "workbuddy-rules", Path: ".codebuddy/rules/oar.md"},
	}
}

func Update(project *config.Project, check bool) ([]string, error) {
	block := templates.AgentsBlock(project)
	launcherChanges, err := launch.Update(project.ConfigDir, check)
	if err != nil {
		return nil, err
	}
	var changed []string
	for _, path := range launcherChanges {
		changed = append(changed, filepath.Join(config.DirName, filepath.FromSlash(path)))
	}
	for _, target := range Targets() {
		path := filepath.Join(project.Root, filepath.FromSlash(target.Path))
		originalBytes, err := os.ReadFile(path)
		original := ""
		exists := err == nil
		if exists {
			original = string(originalBytes)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		begin := strings.Contains(original, "<!-- OAR:BEGIN")
		end := strings.Contains(original, "<!-- OAR:END -->")
		if begin != end {
			return nil, fmt.Errorf("%s has unmatched OAR markers; fix them manually", target.Path)
		}
		updated := replaceBlock(original, block)
		if !exists && target.Header != "" {
			updated = target.Header + updated
		}
		if check {
			if normalizeNewlines(original) != normalizeNewlines(updated) {
				changed = append(changed, target.Path)
			}
			continue
		}
		if exists && original == updated {
			continue
		}
		if err := fsutil.WriteFile(path, updated); err != nil {
			return nil, err
		}
		changed = append(changed, target.Path)
	}
	return changed, nil
}

func normalizeNewlines(value string) string {
	return strings.ReplaceAll(value, "\r\n", "\n")
}

func replaceBlock(original, block string) string {
	original = strings.ReplaceAll(original, "\r\n", "\n")
	if markerPattern.MatchString(original) {
		return markerPattern.ReplaceAllString(original, block)
	}
	original = strings.TrimRight(original, "\n")
	if original == "" {
		return block + "\n"
	}
	return original + "\n\n" + block + "\n"
}
