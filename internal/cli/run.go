package cli

import (
	"flag"
	"fmt"
	"io"
	"path/filepath"
	"strings"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/change"
	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	oarSync "github.com/neko233-com/OpenAgentRule/internal/sync"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
)

var version = "0.1.0"

func Run(cwd string, args []string, stdout, stderr io.Writer) int {
	if len(args) == 0 {
		printHelp(stdout)
		return 0
	}
	command, rest := args[0], args[1:]
	if command == "help" || command == "--help" || command == "-h" {
		printHelp(stdout)
		return 0
	}
	if command == "--version" || command == "-v" || command == "version" {
		fmt.Fprintf(stdout, "oar %s\n", version)
		return 0
	}
	var err error
	switch command {
	case "init":
		err = runInit(cwd, rest, stdout)
	case "propose":
		err = runPropose(cwd, rest, stdout)
	case "status":
		err = runStatus(cwd, rest, stdout)
	case "validate":
		err = runWithChange(cwd, rest, false, func(p *config.Project, id string) error {
			if err := change.Validate(p, id); err != nil {
				return err
			}
			fmt.Fprintf(stdout, "✓ %s is valid\n", id)
			return nil
		})
	case "archive":
		err = runArchive(cwd, rest, stdout)
	case "history":
		err = runHistory(cwd, rest, stdout)
	case "evidence":
		err = runEvidence(cwd, rest, stdout)
	case "claim":
		err = runClaim(cwd, rest, stdout)
	case "release":
		err = runRelease(cwd, rest, stdout)
	case "complete":
		err = runComplete(cwd, rest, stdout)
	case "next":
		err = runNext(cwd, rest, stdout)
	case "context":
		err = runContext(cwd, rest, stdout)
	case "workflow":
		err = runWorkflow(cwd, rest, stdout)
	case "sync":
		err = runSync(cwd, rest, stdout)
	case "show":
		err = runShow(cwd, rest, stdout)
	default:
		err = fmt.Errorf("unknown command %q; run `oar help`", command)
	}
	if err != nil {
		fmt.Fprintf(stderr, "oar: %v\n", err)
		return 1
	}
	return 0
}

func newFlags(name string) *flag.FlagSet {
	flags := flag.NewFlagSet(name, flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	return flags
}

func parse(flags *flag.FlagSet, args []string) error {
	var options, positional []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if arg == "--" {
			positional = append(positional, args[i+1:]...)
			break
		}
		if strings.HasPrefix(arg, "-") && arg != "-" {
			options = append(options, arg)
			name := strings.TrimLeft(strings.SplitN(arg, "=", 2)[0], "-")
			flag := flags.Lookup(name)
			needsValue := flag != nil && !isBoolFlag(flag.Value) && !strings.Contains(arg, "=")
			if needsValue && i+1 < len(args) {
				i++
				options = append(options, args[i])
			}
			continue
		}
		positional = append(positional, arg)
	}
	return flags.Parse(append(options, positional...))
}

func isBoolFlag(value flag.Value) bool {
	boolean, ok := value.(interface{ IsBoolFlag() bool })
	return ok && boolean.IsBoolFlag()
}

func runInit(cwd string, args []string, out io.Writer) error {
	flags := newFlags("init")
	language := flags.String("lang", config.DetectLanguage(), "directory language: en, zh-CN, zh-TW, ja, ko")
	profile := flags.String("profile", "generic", "project profile: generic, unity, godot, ue5")
	global := flags.Bool("global", false, "initialize user-level rules")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("init takes no positional arguments")
	}
	if err := config.ValidProfile(*profile); err != nil {
		return err
	}
	lang := config.NormalizeLanguage(*language)
	var root string
	if *global {
		globalRoot, err := config.GlobalRoot()
		if err != nil {
			return err
		}
		root = globalRoot
	} else {
		root = cwd
	}
	configDir := root
	if !*global {
		configDir = filepath.Join(root, config.DirName)
	}
	configPath := filepath.Join(configDir, config.ConfigFile)
	if fsutil.FileExists(configPath) {
		return fmt.Errorf("already initialized: %s", configPath)
	}
	p := config.Project{Language: lang, Profile: *profile, Dirs: config.DefaultDirs(lang), Root: root, ConfigDir: configDir, Global: *global}
	if err := config.Save(configDir, p); err != nil {
		return err
	}
	for _, directory := range []string{p.SpecsDir(), p.ChangesDir(), p.ArchiveDir()} {
		if err := fsutil.EnsureDirectory(directory); err != nil {
			return err
		}
	}
	if err := fsutil.WriteFile(filepath.Join(configDir, "project.md"), templates.ProjectInstructions(*profile)); err != nil {
		return err
	}
	if !*global {
		changed, err := oarSync.Update(&p, false)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Initialized %s (%s, %s)\n", configDir, lang, *profile)
		fmt.Fprintf(out, "Directory mapping: %s / %s / %s\n", p.Dirs.Specs, p.Dirs.Changes, p.Dirs.Archive)
		if len(changed) > 0 {
			fmt.Fprintf(out, "Agent entry points: %s\n", strings.Join(changed, ", "))
		}
	} else {
		fmt.Fprintf(out, "Initialized global rules at %s\n", configDir)
	}
	return nil
}

func loadProject(cwd string) (*config.Project, error) {
	return config.Load(cwd)
}

func runPropose(cwd string, args []string, out io.Writer) error {
	flags := newFlags("propose")
	capability := flags.String("capability", "core", "capability name")
	visual := flags.Bool("visual", false, "require screenshot/video and log/build evidence")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar propose <change-id> --capability <name> [--visual]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	id := flags.Arg(0)
	if err := change.Create(p, id, *capability, *visual); err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s\n", p.ChangeDir(id))
	fmt.Fprintln(out, "Next: complete proposal/design/tasks, then run `oar validate "+id+"`")
	return nil
}

func runStatus(cwd string, args []string, out io.Writer) error {
	flags := newFlags("status")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	if err := parse(flags, args); err != nil {
		return err
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if flags.NArg() == 0 {
		changes, err := change.List(p)
		if err != nil {
			return err
		}
		if len(changes) == 0 {
			fmt.Fprintln(out, "No active changes. Run `oar propose <change-id>`.")
			return nil
		}
		for _, meta := range changes {
			fmt.Fprintf(out, "%-28s %-20s visual=%t\n", meta.ID, meta.Capability, meta.Visual)
		}
		return nil
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar status [change-id] [--json]")
	}
	id := flags.Arg(0)
	if err := config.ValidName(id); err != nil {
		return err
	}
	dir := p.ChangeDir(id)
	meta, err := change.LoadMetadata(dir)
	if err != nil {
		return err
	}
	tasks, err := change.Tasks(dir)
	if err != nil {
		return err
	}
	done := 0
	for _, task := range tasks {
		if task.Done {
			done++
		}
	}
	if *jsonOutput {
		fmt.Fprintf(out, `{"id":%q,"capability":%q,"visual":%t,"tasks_total":%d,"tasks_done":%d}`+"\n", meta.ID, meta.Capability, meta.Visual, len(tasks), done)
		return nil
	}
	fmt.Fprintf(out, "Change: %s\nCapability: %s\nProfile: %s\nTasks: %d/%d complete\n", meta.ID, meta.Capability, meta.Profile, done, len(tasks))
	for _, task := range tasks {
		box := " "
		if task.Done {
			box = "x"
		}
		fmt.Fprintf(out, "[%s] %s %s\n", box, task.ID, task.Text)
	}
	return nil
}

func runWithChange(cwd string, args []string, allowMissing bool, fn func(*config.Project, string) error) error {
	flags := newFlags("command")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar <command> <change-id>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		if allowMissing {
			return err
		}
		return err
	}
	return fn(p, flags.Arg(0))
}

func runArchive(cwd string, args []string, out io.Writer) error {
	flags := newFlags("archive")
	agent := flags.String("agent", "", "agent or person recording the archive")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar archive <change-id> [--agent <name>]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	destination, err := change.Archive(p, flags.Arg(0), *agent)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Archived to %s\n", destination)
	return nil
}

func runHistory(cwd string, args []string, out io.Writer) error {
	flags := newFlags("history")
	limit := flags.Int("limit", 20, "maximum recent events; 0 for all")
	if err := parse(flags, args); err != nil {
		return err
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	events, err := change.History(p, *limit)
	if err != nil {
		return err
	}
	if len(events) == 0 {
		fmt.Fprintln(out, "No history yet.")
		return nil
	}
	for _, event := range events {
		fmt.Fprintf(out, "%s  %-16s %s", event.Time.Format("2006-01-02 15:04"), event.Action, event.Change)
		if event.Agent != "" {
			fmt.Fprintf(out, "  agent=%s", event.Agent)
		}
		if event.Details != "" {
			fmt.Fprintf(out, "  %s", event.Details)
		}
		fmt.Fprintln(out)
	}
	return nil
}

func runEvidence(cwd string, args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: oar evidence add|list <change-id> ...")
	}
	action := args[0]
	if action == "list" {
		if len(args) != 2 {
			return fmt.Errorf("usage: oar evidence list <change-id>")
		}
		p, err := loadProject(cwd)
		if err != nil {
			return err
		}
		if err := config.ValidName(args[1]); err != nil {
			return err
		}
		items, err := change.EvidenceList(p.ChangeDir(args[1]))
		if err != nil {
			return err
		}
		if len(items.Items) == 0 {
			fmt.Fprintln(out, "No evidence recorded.")
			return nil
		}
		for _, item := range items.Items {
			fmt.Fprintf(out, "%s  %-10s %s  %s\n", item.ID, item.Type, item.Path, item.Description)
		}
		return nil
	}
	if action != "add" {
		return fmt.Errorf("unknown evidence action %q", action)
	}
	flags := newFlags("evidence add")
	kind := flags.String("type", "", "screenshot, video, log or build")
	path := flags.String("path", "", "source file to copy")
	description := flags.String("description", "", "what was observed or verified")
	agent := flags.String("agent", "", "agent or person adding evidence")
	if err := parse(flags, args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 1 || *path == "" {
		return fmt.Errorf("usage: oar evidence add <change-id> --type screenshot|video|log|build --path <file> --description <text>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if err := config.ValidName(flags.Arg(0)); err != nil {
		return err
	}
	item, err := change.AddEvidence(p.ChangeDir(flags.Arg(0)), *kind, *path, *description, *agent)
	if err != nil {
		return err
	}
	if err := change.AppendHistory(p, change.HistoryEvent{Action: "evidence", Change: flags.Arg(0), Agent: *agent, Details: item.ID + " " + item.Type}); err != nil {
		return err
	}
	fmt.Fprintf(out, "Added %s (%s) %s\n", item.ID, item.Type, item.SHA256[:12])
	return nil
}

func runClaim(cwd string, args []string, out io.Writer) error {
	flags := newFlags("claim")
	agent := flags.String("agent", "", "agent name")
	ttlText := flags.String("ttl", "30m", "lease duration, for example 30m or 2h")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 2 {
		return fmt.Errorf("usage: oar claim <change-id> <task-id> --agent <name> [--ttl 30m]")
	}
	ttl, err := time.ParseDuration(*ttlText)
	if err != nil {
		return fmt.Errorf("invalid --ttl: %w", err)
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	lease, err := change.Claim(p, flags.Arg(0), flags.Arg(1), *agent, ttl)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s claimed %s/%s until %s\n", lease.Agent, flags.Arg(0), flags.Arg(1), lease.ExpiresAt.Format(time.RFC3339))
	return nil
}

func runRelease(cwd string, args []string, out io.Writer) error {
	flags := newFlags("release")
	agent := flags.String("agent", "", "agent name")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 2 || *agent == "" {
		return fmt.Errorf("usage: oar release <change-id> <task-id> --agent <name>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if err := change.Release(p, flags.Arg(0), flags.Arg(1), *agent); err != nil {
		return err
	}
	fmt.Fprintln(out, "Lease released")
	return nil
}

func runComplete(cwd string, args []string, out io.Writer) error {
	flags := newFlags("complete")
	agent := flags.String("agent", "", "agent name")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 2 || *agent == "" {
		return fmt.Errorf("usage: oar complete <change-id> <task-id> --agent <name>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if err := change.Complete(p, flags.Arg(0), flags.Arg(1), *agent); err != nil {
		return err
	}
	fmt.Fprintf(out, "Task %s marked complete\n", flags.Arg(1))
	return nil
}

func runNext(cwd string, args []string, out io.Writer) error {
	flags := newFlags("next")
	agent := flags.String("agent", "", "agent name")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 || *agent == "" {
		return fmt.Errorf("usage: oar next <change-id> --agent <name>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	task, err := change.Next(p, flags.Arg(0), *agent)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "%s %s\n", task.ID, task.Text)
	fmt.Fprintf(out, "Claim with: oar claim %s %s --agent %s\n", flags.Arg(0), task.ID, *agent)
	return nil
}

func runContext(cwd string, args []string, out io.Writer) error {
	flags := newFlags("context")
	agent := flags.String("agent", "", "agent name")
	taskID := flags.String("task", "", "task ID")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() > 1 {
		return fmt.Errorf("usage: oar context [change-id] [--agent <name>] [--task <id>]")
	}
	p, projectErr := loadProject(cwd)
	if flags.NArg() == 0 {
		global, globalErr := config.LoadGlobal()
		if globalErr == nil {
			fmt.Fprintln(out, "Global rules")
			fmt.Fprintf(out, "------------\n%s\n", change.ReadText(filepath.Join(global.Home(), "project.md")))
		}
		if projectErr == nil {
			fmt.Fprintf(out, "\nProject profile: %s\nLanguage: %s\n", p.Profile, p.Language)
		} else if globalErr != nil {
			return projectErr
		}
		return nil
	}
	if projectErr != nil {
		return projectErr
	}
	text, err := change.Context(p, flags.Arg(0), *agent, *taskID)
	if err != nil {
		return err
	}
	_, err = io.WriteString(out, text)
	return err
}

func runWorkflow(cwd string, args []string, out io.Writer) error {
	flags := newFlags("workflow")
	types := flags.String("type", "team,loop", "comma-separated workflow types: team,loop")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar workflow <change-id> --type team,loop")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	written, err := change.Workflow(p, flags.Arg(0), strings.Split(*types, ","))
	if err != nil {
		return err
	}
	if len(written) == 0 {
		fmt.Fprintln(out, "Workflow files already exist")
		return nil
	}
	for _, path := range written {
		fmt.Fprintf(out, "Created %s\n", path)
	}
	return nil
}

func runSync(cwd string, args []string, out io.Writer) error {
	flags := newFlags("sync")
	check := flags.Bool("check", false, "check for drift without writing")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("sync takes no positional arguments")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	changed, err := oarSync.Update(p, *check)
	if err != nil {
		return err
	}
	if *check && len(changed) > 0 {
		return fmt.Errorf("agent rule drift detected in: %s (run `oar sync`)", strings.Join(changed, ", "))
	}
	if len(changed) == 0 {
		fmt.Fprintln(out, "Agent entry points are up to date")
		return nil
	}
	if *check {
		fmt.Fprintf(out, "Up to date: %s\n", strings.Join(changed, ", "))
	} else {
		fmt.Fprintf(out, "Updated: %s\n", strings.Join(changed, ", "))
	}
	return nil
}

func runShow(cwd string, args []string, out io.Writer) error {
	flags := newFlags("show")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar show <change-id>")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if err := config.ValidName(flags.Arg(0)); err != nil {
		return err
	}
	dir := p.ChangeDir(flags.Arg(0))
	for _, name := range []string{"proposal.md", "design.md", "tasks.md"} {
		text := change.ReadText(filepath.Join(dir, name))
		if text != "" {
			fmt.Fprintf(out, "\n===== %s =====\n%s\n", name, text)
		}
	}
	return nil
}

func printHelp(out io.Writer) {
	fmt.Fprint(out, `OpenAgentRule — specification and team coordination for coding agents

Usage: oar <command> [arguments]

Project:
  init [--lang en|zh-CN|zh-TW|ja|ko] [--profile generic|unity|godot|ue5] [--global]
  sync [--check]                         Update/check AGENTS.md, CLAUDE.md, Trae, Cursor

Changes:
  propose <id> --capability <name> [--visual]
  status [id] [--json]
  show <id>
  validate <id>
  archive <id> [--agent <name>]
  history [--limit 20]

Evidence for visual/game changes:
  evidence add <id> --type screenshot|video|log|build --path <file> --description <text>
  evidence list <id>

Parallel agents:
  claim <id> <task> --agent <name> [--ttl 30m]
  release <id> <task> --agent <name>
  complete <id> <task> --agent <name>
  next <id> --agent <name>
  context <id> [--agent <name>] [--task <id>]
  workflow <id> --type team,loop

Get started:
  cd your-project
  oar init --profile generic
  oar propose my-change --capability core

Project configuration is stored in agent-rule/project.json.
`)
}
