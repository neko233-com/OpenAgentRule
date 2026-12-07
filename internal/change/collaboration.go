package change

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/domain"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

func LoadLeases(dir string) (Leases, error) {
	leases := Leases{Tasks: make(map[string]Lease)}
	data, err := os.ReadFile(filepath.Join(dir, "leases.json"))
	if os.IsNotExist(err) {
		return leases, nil
	}
	if err != nil {
		return leases, err
	}
	if err := json.Unmarshal(fsutil.TrimBOM(data), &leases); err != nil {
		return leases, err
	}
	if leases.Tasks == nil {
		leases.Tasks = make(map[string]Lease)
	}
	return leases, nil
}

func Claim(project *config.Project, id, taskID, agent string, ttl time.Duration) (Lease, error) {
	if err := config.ValidName(id); err != nil {
		return Lease{}, err
	}
	if agent == "" {
		return Lease{}, fmt.Errorf("--agent is required")
	}
	if ttl <= 0 {
		return Lease{}, fmt.Errorf("--ttl must be positive")
	}
	dir := project.ChangeDir(id)
	tasks, err := Tasks(dir)
	if err != nil {
		return Lease{}, err
	}
	task, err := findTask(tasks, taskID)
	if err != nil {
		return Lease{}, err
	}
	if task.Done {
		return Lease{}, fmt.Errorf("task %s is already complete", taskID)
	}
	var lease Lease
	err = withChangeAndProjectLock(project.Home(), dir, func(_ *changeLock) error {
		leases, err := LoadLeases(dir)
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if current, ok := leases.Tasks[taskID]; ok && now.Before(current.ExpiresAt) && current.Agent != agent {
			return fmt.Errorf("task %s is leased by %s until %s", taskID, current.Agent, current.ExpiresAt.Format(time.RFC3339))
		}
		lease = Lease{Agent: agent, ClaimedAt: now, ExpiresAt: now.Add(ttl)}
		leases.Tasks[taskID] = lease
		if err := writeJSON(filepath.Join(dir, "leases.json"), leases); err != nil {
			return err
		}
		return appendHistoryLocked(project, HistoryEvent{Action: "claimed", Change: id, Agent: agent, Details: taskID})
	})
	return lease, err
}

func Release(project *config.Project, id, taskID, agent string) error {
	if err := config.ValidName(id); err != nil {
		return err
	}
	dir := project.ChangeDir(id)
	return withChangeAndProjectLock(project.Home(), dir, func(_ *changeLock) error {
		leases, err := LoadLeases(dir)
		if err != nil {
			return err
		}
		current, ok := leases.Tasks[taskID]
		if !ok {
			return fmt.Errorf("task %s has no lease", taskID)
		}
		if current.Agent != agent {
			return fmt.Errorf("task %s is leased by %s, not %s", taskID, current.Agent, agent)
		}
		delete(leases.Tasks, taskID)
		if err := writeJSON(filepath.Join(dir, "leases.json"), leases); err != nil {
			return err
		}
		return appendHistoryLocked(project, HistoryEvent{Action: "released", Change: id, Agent: agent, Details: taskID})
	})
}

func Complete(project *config.Project, id, taskID, agent string) error {
	if err := config.ValidName(id); err != nil {
		return err
	}
	dir := project.ChangeDir(id)
	tasks, err := Tasks(dir)
	if err != nil {
		return err
	}
	task, err := findTask(tasks, taskID)
	if err != nil {
		return err
	}
	if task.Done {
		return nil
	}
	return withChangeAndProjectLock(project.Home(), dir, func(_ *changeLock) error {
		leases, err := LoadLeases(dir)
		if err != nil {
			return err
		}
		if current, ok := leases.Tasks[taskID]; ok && current.Agent != agent && time.Now().UTC().Before(current.ExpiresAt) {
			return fmt.Errorf("task %s is leased by %s", taskID, current.Agent)
		}
		path := filepath.Join(dir, "tasks.md")
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
		index := task.Line - 1
		lines[index] = strings.Replace(lines[index], "[ ]", "[x]", 1)
		lines[index] = strings.Replace(lines[index], "[X]", "[x]", 1)
		if err := fsutil.WriteFile(path, strings.Join(lines, "\n")); err != nil {
			return err
		}
		delete(leases.Tasks, taskID)
		if err := writeJSON(filepath.Join(dir, "leases.json"), leases); err != nil {
			return err
		}
		return appendHistoryLocked(project, HistoryEvent{Action: "completed-task", Change: id, Agent: agent, Details: taskID})
	})
}

func Next(project *config.Project, id, agent string) (Task, error) {
	if err := config.ValidName(id); err != nil {
		return Task{}, err
	}
	dir := project.ChangeDir(id)
	tasks, err := Tasks(dir)
	if err != nil {
		return Task{}, err
	}
	leases, err := LoadLeases(dir)
	if err != nil {
		return Task{}, err
	}
	now := time.Now().UTC()
	for _, task := range tasks {
		if task.Done {
			continue
		}
		if lease, ok := leases.Tasks[task.ID]; ok && now.Before(lease.ExpiresAt) && lease.Agent != agent {
			continue
		}
		return task, nil
	}
	return Task{}, fmt.Errorf("no unclaimed incomplete tasks")
}

func Context(project *config.Project, id, agent, taskID string) (string, error) {
	if err := config.ValidName(id); err != nil {
		return "", err
	}
	dir := project.ChangeDir(id)
	meta, err := LoadMetadata(dir)
	if err != nil {
		return "", err
	}
	if taskID != "" {
		tasks, err := Tasks(dir)
		if err != nil {
			return "", err
		}
		task, err := findTask(tasks, taskID)
		if err != nil {
			return "", err
		}
		if task.Done {
			return "", fmt.Errorf("task %s is already complete", taskID)
		}
		leases, err := LoadLeases(dir)
		if err != nil {
			return "", err
		}
		if lease, ok := leases.Tasks[taskID]; ok && lease.Agent != agent && time.Now().UTC().Before(lease.ExpiresAt) {
			return "", fmt.Errorf("task %s belongs to %s until %s", taskID, lease.Agent, lease.ExpiresAt.Format(time.RFC3339))
		}
	} else if agent == "" {
		return "", fmt.Errorf("--agent is required when requesting task context")
	}
	var out strings.Builder
	pack, packErr := domain.Resolve(project.Home(), meta.Profile)
	domainLabel := meta.Profile
	if packErr == nil {
		domainLabel = pack.Label + " / " + meta.Profile
	}
	fmt.Fprintf(&out, "# Scoped agent context\n\n- Change: %s\n- Capability: %s\n- Domain: %s\n- Visual: %t\n", meta.ID, meta.Capability, domainLabel, meta.Visual)
	if taskID != "" {
		fmt.Fprintf(&out, "- Assigned task: %s\n", taskID)
	}
	if meta.Stream != "" {
		fmt.Fprintf(&out, "- Stream: %s\n", meta.Stream)
	}
	if len(meta.DependsOn) > 0 {
		fmt.Fprintf(&out, "- Depends on: %s\n", strings.Join(meta.DependsOn, ", "))
		for _, dep := range meta.DependsOn {
			if IsActive(project, dep) {
				fmt.Fprintf(&out, "- Active dependency: %s (must be archived before this change can archive)\n", dep)
			}
		}
	}
	if len(meta.Scope) > 0 {
		fmt.Fprintf(&out, "- Scope: %s\n", strings.Join(meta.Scope, ", "))
	}
	out.WriteString("\n## Divide-and-conquer boundaries\n\n")
	if len(meta.Scope) == 0 {
		out.WriteString("No file scope was declared for this change. Before parallel work, add `--scope` (or edit `change.json`) so other agents can avoid conflicts.\n")
	} else {
		fmt.Fprintf(&out, "Edit only files matching: %s\n", strings.Join(meta.Scope, ", "))
		out.WriteString("Do not edit another active change's scope. If the task requires files outside this scope, stop and ask the coordinator to split the change rather than widening it silently.\n")
	}
	out.WriteString("Run `oar graph` to inspect dependent work and scope conflicts.\n")
	out.WriteString("\nRead all of the following before editing.\n\n")
	for _, item := range []struct {
		title string
		path  string
	}{
		{"Proposal", filepath.Join(dir, "proposal.md")},
		{"Design", filepath.Join(dir, "design.md")},
		{"Tasks", filepath.Join(dir, "tasks.md")},
		{"Spec delta", filepath.Join(dir, "specs", meta.Capability, "spec.md")},
		{"Project rules", filepath.Join(project.Home(), "project.md")},
	} {
		if item.title == "Project rules" {
			if global, err := config.LoadGlobal(); err == nil {
				if globalRules := ReadText(filepath.Join(global.Home(), "project.md")); globalRules != "" {
					fmt.Fprintf(&out, "\n## Global rules\n\n%s\n", globalRules)
				}
			}
		}
		text := ReadText(item.path)
		if text == "" {
			continue
		}
		fmt.Fprintf(&out, "\n## %s\n\n%s\n", item.title, text)
	}
	if packErr == nil && (meta.Visual || pack.Evidence.Always) {
		fmt.Fprintf(&out, "\n## Required evidence\n\nDomain `%s` requires primary evidence (one of: %s)", pack.Name, strings.Join(pack.Evidence.Primary, ", "))
		if len(pack.Evidence.Verify) > 0 {
			fmt.Fprintf(&out, " and verification evidence (one of: %s)", strings.Join(pack.Evidence.Verify, ", "))
		}
		out.WriteString(".\n\nOpen and inspect the actual image/video/render/audio/document and the log/build output. If you cannot inspect a medium, state that limitation and request human or multimodal-agent verification; do not claim validation you did not perform.\n")
	}
	return out.String(), nil
}

func Workflow(project *config.Project, id string, kinds []string) ([]string, error) {
	if err := config.ValidName(id); err != nil {
		return nil, err
	}
	dir := project.ChangeDir(id)
	if _, err := LoadMetadata(dir); err != nil {
		return nil, err
	}
	var written []string
	for _, kind := range kinds {
		var name, content string
		switch strings.TrimSpace(kind) {
		case "team":
			name, content = "team.md", templates.TeamWorkflow()
		case "loop":
			name, content = "loop.md", templates.LoopWorkflow()
		default:
			return nil, fmt.Errorf("unknown workflow %q (choose team,loop)", kind)
		}
		path := filepath.Join(dir, name)
		if fsutil.FileExists(path) {
			continue
		}
		if err := fsutil.WriteFile(path, content); err != nil {
			return nil, err
		}
		written = append(written, path)
	}
	return written, nil
}

func findTask(tasks []Task, id string) (Task, error) {
	for _, task := range tasks {
		if task.ID == id {
			return task, nil
		}
	}
	return Task{}, fmt.Errorf("task %s not found; use stable IDs such as 1.1", id)
}
