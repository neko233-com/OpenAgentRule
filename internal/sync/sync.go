package sync

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

var markerPattern = regexp.MustCompile(`(?s)<!-- OAR:BEGIN.*?<!-- OAR:END -->`)

func Targets(root string) []string {
	return []string{
		filepath.Join(root, "AGENTS.md"),
		filepath.Join(root, "CLAUDE.md"),
		filepath.Join(root, ".trae", "rules", "oar.md"),
		filepath.Join(root, ".cursor", "rules", "oar.mdc"),
	}
}

func Update(project *config.Project, check bool) ([]string, error) {
	block := templates.AgentsBlock(project)
	var changed []string
	for _, path := range Targets(project.Root) {
		relative, _ := filepath.Rel(project.Root, path)
		originalBytes, err := os.ReadFile(path)
		original := ""
		if err == nil {
			original = string(originalBytes)
		} else if !os.IsNotExist(err) {
			return nil, err
		}
		begin := strings.Contains(original, "<!-- OAR:BEGIN")
		end := strings.Contains(original, "<!-- OAR:END -->")
		if begin != end {
			return nil, fmt.Errorf("%s has unmatched OAR markers; fix them manually", relative)
		}
		updated := replaceBlock(original, block)
		if original == "" && filepath.Clean(path) == filepath.Clean(filepath.Join(project.Root, ".cursor", "rules", "oar.mdc")) {
			updated = "---\nalwaysApply: true\n---\n\n" + updated
		}
		if check {
			if normalizeNewlines(original) != normalizeNewlines(updated) {
				changed = append(changed, relative)
			}
			continue
		}
		if original == updated && err == nil {
			continue
		}
		if err := fsutil.WriteFile(path, updated); err != nil {
			return nil, err
		}
		changed = append(changed, relative)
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
