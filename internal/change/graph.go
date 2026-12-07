package change

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
)

// IsActive reports whether the change currently exists in the changes directory.
func IsActive(project *config.Project, id string) bool {
	if config.ValidName(id) != nil {
		return false
	}
	return fsutil.FileExists(filepath.Join(project.ChangeDir(id), "change.json"))
}

// IsArchived reports whether an archived directory exists for the change.
func IsArchived(project *config.Project, id string) bool {
	if config.ValidName(id) != nil {
		return false
	}
	archived, err := archivedIDs(project)
	if err != nil {
		return false
	}
	return archived[id]
}

func changeExists(project *config.Project, id string) bool {
	return IsActive(project, id) || IsArchived(project, id)
}

func archivedIDs(project *config.Project) (map[string]bool, error) {
	result := make(map[string]bool)
	entries, err := os.ReadDir(project.ArchiveDir())
	if os.IsNotExist(err) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		name := entry.Name()
		if len(name) > 11 && name[4] == '-' && name[7] == '-' && name[10] == '-' {
			rest := name[11:]
			parts := strings.SplitN(rest, "-", 2)
			if len(parts) == 2 && allDigits(parts[0]) {
				rest = parts[1]
			}
			if config.ValidName(rest) == nil {
				result[rest] = true
				continue
			}
		}
		if config.ValidName(name) == nil {
			result[name] = true
		}
	}
	return result, nil
}

func allDigits(value string) bool {
	if value == "" {
		return false
	}
	for _, r := range value {
		if r < '0' || r > '9' {
			return false
		}
	}
	return true
}

func hasEvidenceType(items []Evidence, types []string) bool {
	for _, item := range items {
		for _, kind := range types {
			if item.Type == kind {
				return true
			}
		}
	}
	return false
}

// dependencyCycle returns a cycle path reachable from id among active changes,
// or nil when there is no cycle.
func dependencyCycle(project *config.Project, id string) []string {
	metas, err := List(project)
	if err != nil {
		return nil
	}
	edges := make(map[string][]string, len(metas))
	for _, meta := range metas {
		edges[meta.ID] = append([]string(nil), meta.DependsOn...)
	}
	if _, ok := edges[id]; !ok {
		return nil
	}
	state := make(map[string]int)
	var stack []string
	var cycle []string
	var visit func(string) bool
	visit = func(node string) bool {
		state[node] = 1
		stack = append(stack, node)
		for _, next := range edges[node] {
			if _, active := edges[next]; !active {
				continue
			}
			switch state[next] {
			case 0:
				if visit(next) {
					return true
				}
			case 1:
				for i, item := range stack {
					if item == next {
						cycle = append(append([]string(nil), stack[i:]...), next)
						break
					}
				}
				return true
			}
		}
		stack = stack[:len(stack)-1]
		state[node] = 2
		return false
	}
	visit(id)
	return cycle
}

func findCycles(metas []Metadata) [][]string {
	edges := make(map[string][]string, len(metas))
	for _, meta := range metas {
		edges[meta.ID] = append([]string(nil), meta.DependsOn...)
	}
	state := make(map[string]int)
	var stack []string
	var cycles [][]string
	seen := make(map[string]bool)
	var visit func(string)
	visit = func(node string) {
		state[node] = 1
		stack = append(stack, node)
		for _, next := range edges[node] {
			if _, active := edges[next]; !active {
				continue
			}
			switch state[next] {
			case 0:
				visit(next)
			case 1:
				for i, item := range stack {
					if item == next {
						path := append(append([]string(nil), stack[i:]...), next)
						key := canonicalCycle(path)
						if !seen[key] {
							seen[key] = true
							cycles = append(cycles, path)
						}
						break
					}
				}
			}
		}
		stack = stack[:len(stack)-1]
		state[node] = 2
	}
	for _, meta := range metas {
		if state[meta.ID] == 0 {
			visit(meta.ID)
		}
	}
	return cycles
}

func canonicalCycle(path []string) string {
	if len(path) < 2 {
		return strings.Join(path, "->")
	}
	nodes := path[:len(path)-1]
	best := ""
	for i := range nodes {
		rotated := append(append([]string(nil), nodes[i:]...), nodes[:i]...)
		key := strings.Join(rotated, "->")
		if best == "" || key < best {
			best = key
		}
	}
	return best
}

// GraphChange is one active change in the coordination graph.
type GraphChange struct {
	ID         string   `json:"id"`
	Capability string   `json:"capability"`
	Profile    string   `json:"profile"`
	Stream     string   `json:"stream,omitempty"`
	Visual     bool     `json:"visual"`
	TasksTotal int      `json:"tasks_total"`
	TasksDone  int      `json:"tasks_done"`
	DependsOn  []string `json:"depends_on,omitempty"`
	BlockedBy  []string `json:"blocked_by,omitempty"`
	Scope      []string `json:"scope,omitempty"`
}

// ScopeConflict reports overlapping file boundaries between independent changes.
type ScopeConflict struct {
	Change string `json:"change"`
	Other  string `json:"other"`
	Scope  string `json:"scope"`
}

// Graph is the machine-readable divide-and-conquer view of active work.
type Graph struct {
	Changes   []GraphChange   `json:"changes"`
	Conflicts []ScopeConflict `json:"conflicts"`
	Problems  []string        `json:"problems,omitempty"`
}

// BuildGraph collects active changes, dependency readiness, cycles, and scope
// conflicts. It does not mutate the working tree.
func BuildGraph(project *config.Project) (Graph, error) {
	metas, err := List(project)
	if err != nil {
		return Graph{}, err
	}
	graph := Graph{Changes: make([]GraphChange, 0, len(metas))}
	byID := make(map[string]Metadata, len(metas))
	for _, meta := range metas {
		byID[meta.ID] = meta
		tasks, err := Tasks(project.ChangeDir(meta.ID))
		if err != nil {
			return Graph{}, err
		}
		done := 0
		for _, task := range tasks {
			if task.Done {
				done++
			}
		}
		change := GraphChange{
			ID: meta.ID, Capability: meta.Capability, Profile: meta.Profile, Stream: meta.Stream,
			Visual: meta.Visual, TasksTotal: len(tasks), TasksDone: done,
			DependsOn: append([]string(nil), meta.DependsOn...), Scope: append([]string(nil), meta.Scope...),
		}
		for _, dep := range meta.DependsOn {
			if err := config.ValidName(dep); err != nil {
				graph.Problems = append(graph.Problems, fmt.Sprintf("%s: invalid dependency %q", meta.ID, dep))
				continue
			}
			if dep == meta.ID {
				graph.Problems = append(graph.Problems, fmt.Sprintf("%s: cannot depend on itself", meta.ID))
				continue
			}
			if IsActive(project, dep) {
				change.BlockedBy = append(change.BlockedBy, dep)
				continue
			}
			if !IsArchived(project, dep) {
				graph.Problems = append(graph.Problems, fmt.Sprintf("%s: dependency %q is neither active nor archived", meta.ID, dep))
			}
		}
		graph.Changes = append(graph.Changes, change)
	}
	for _, cycle := range findCycles(metas) {
		graph.Problems = append(graph.Problems, "dependency cycle: "+strings.Join(cycle, " -> "))
	}
	for i := 0; i < len(metas); i++ {
		for j := i + 1; j < len(metas); j++ {
			a, b := metas[i], metas[j]
			if dependsOn(byID, a.ID, b.ID) || dependsOn(byID, b.ID, a.ID) {
				continue
			}
			for _, left := range a.Scope {
				for _, right := range b.Scope {
					if scopesOverlap(left, right) {
						graph.Conflicts = append(graph.Conflicts, ScopeConflict{Change: a.ID, Other: b.ID, Scope: left})
						break
					}
				}
			}
		}
	}
	sort.Slice(graph.Changes, func(i, j int) bool {
		if graph.Changes[i].Stream != graph.Changes[j].Stream {
			return graph.Changes[i].Stream < graph.Changes[j].Stream
		}
		return graph.Changes[i].ID < graph.Changes[j].ID
	})
	return graph, nil
}

func dependsOn(metas map[string]Metadata, start, target string) bool {
	visited := make(map[string]bool)
	queue := []string{start}
	for len(queue) > 0 {
		node := queue[0]
		queue = queue[1:]
		if node == target {
			return true
		}
		if visited[node] {
			continue
		}
		visited[node] = true
		meta, ok := metas[node]
		if !ok {
			continue
		}
		queue = append(queue, meta.DependsOn...)
	}
	return false
}

func scopesOverlap(a, b string) bool {
	left := normalizeScopePattern(a)
	right := normalizeScopePattern(b)
	if left == "" || right == "" || left == right {
		return true
	}
	if left == "**" || right == "**" || left == "*" || right == "*" {
		return true
	}
	return isScopePrefix(left, right) || isScopePrefix(right, left)
}

func normalizeScopePattern(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, `\`, "/"))
	value = strings.TrimSuffix(value, "/**")
	value = strings.TrimSuffix(value, "/*")
	return strings.TrimSuffix(value, "/")
}

func isScopePrefix(parent, child string) bool {
	if parent == "" || parent == "." {
		return true
	}
	return child == parent || strings.HasPrefix(child, parent+"/")
}
