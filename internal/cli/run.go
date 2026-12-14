package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"strings"
	"time"

	"github.com/neko233-com/OpenAgentRule/internal/change"
	"github.com/neko233-com/OpenAgentRule/internal/config"
	"github.com/neko233-com/OpenAgentRule/internal/domain"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
	"github.com/neko233-com/OpenAgentRule/internal/launch"
	oarSync "github.com/neko233-com/OpenAgentRule/internal/sync"
	"github.com/neko233-com/OpenAgentRule/internal/templates"
	"github.com/neko233-com/OpenAgentRule/internal/update"
)

var version = "dev"

func Run(cwd string, args []string, stdout, stderr io.Writer) int {
	if len(args) > 0 && args[0] == update.HiddenStageCommand {
		update.RunStage(displayedVersion())
		return 0
	}
	update.ApplyStaged(displayedVersion(), stderr)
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
		fmt.Fprintf(stdout, "oar %s\n", displayedVersion())
		return 0
	}
	if command != "upgrade" && command != "update" && command != "bootstrap" {
		update.Begin(update.Options{Version: displayedVersion(), Out: stderr})
	}
	var err error
	switch command {
	case "upgrade", "update":
		err = runUpgrade(rest, stdout)
	case "bootstrap":
		err = runBootstrap(rest, stdout)
	case "init":
		err = runInit(cwd, rest, stdout)
	case "propose":
		err = runPropose(cwd, rest, stdout)
	case "start":
		err = runStart(cwd, rest, stdout)
	case "done":
		err = runDone(cwd, rest, stdout)
	case "ship":
		err = runShip(cwd, rest, stdout)
	case "status":
		err = runStatus(cwd, rest, stdout)
	case "validate":
		err = runValidate(cwd, rest, stdout)
	case "archive":
		err = runArchive(cwd, rest, stdout)
	case "graph":
		err = runGraph(cwd, rest, stdout)
	case "domain":
		err = runDomain(cwd, rest, stdout)
	case "doctor":
		err = runDoctor(cwd, rest, stdout)
	case "history":
		err = runHistory(cwd, rest, stdout)
	case "recover":
		err = runRecover(cwd, rest, stdout)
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

// displayedVersion prefers an explicit ldflags version. For `go install
// module@version`, it falls back to the module version and sum embedded by the
// Go toolchain. Local source builds report "dev".
func displayedVersion() string {
	if version != "" && version != "dev" {
		return version
	}
	if info, ok := debug.ReadBuildInfo(); ok {
		if v := info.Main.Version; v != "" && v != "(devel)" && info.Main.Sum != "" {
			return v
		}
	}
	if version != "" {
		return version
	}
	return "dev"
}

// runUpgrade checks, downloads, verifies, and replaces this binary explicitly.
func runUpgrade(args []string, out io.Writer) error {
	flags := newFlags("upgrade")
	checkOnly := flags.Bool("check", false, "report whether a newer release exists")
	force := flags.Bool("force", false, "reinstall the latest release even when versions match")
	asJSON := flags.Bool("json", false, "machine-readable output for agent-side decisions")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: oar upgrade [--check] [--json] [--force]")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	return update.Run(ctx, update.Options{
		Repo:      update.RepoFromEnv(),
		Mirrors:   update.MirrorsFromEnv(),
		Version:   displayedVersion(),
		CheckOnly: *checkOnly,
		Force:     *force,
		JSON:      *asJSON,
		Out:       out,
	})
}

// runBootstrap prints the shortest trusted-path install commands for agents
// that discovered this repository before oar is on PATH.
func runBootstrap(args []string, out io.Writer) error {
	if len(args) != 0 {
		return fmt.Errorf("usage: oar bootstrap")
	}
	fmt.Fprintln(out, "If oar is missing, install globally and verify SHA-256:")
	fmt.Fprintln(out, `  Windows: powershell -NoProfile -ExecutionPolicy Bypass -Command "iwr -useb https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.ps1 | iex"`)
	fmt.Fprintln(out, `  Unix:    curl -fsSL https://raw.githubusercontent.com/neko233-com/OpenAgentRule/main/scripts/install.sh | sh`)
	fmt.Fprintln(out, "The installers resolve the latest release, select windows/linux/darwin + amd64/arm64, and add the per-user install directory to PATH when possible.")
	fmt.Fprintln(out, "After installation, first normal use checks in the background once per day. Disable with OAR_NO_UPDATE=1 or OAR_UPDATE_POLICY=off.")
	return nil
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
	profile := flags.String("profile", "generic", "domain pack name; run `oar domain list`")
	global := flags.Bool("global", false, "initialize user-level rules")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("init takes no positional arguments")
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
	pack, err := domain.Resolve(configDir, *profile)
	if err != nil {
		return err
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
	if err := fsutil.WriteFile(filepath.Join(configDir, "project.md"), templates.ProjectInstructions(pack)); err != nil {
		return err
	}
	if !*global {
		launchers, err := launch.Update(configDir, false)
		if err != nil {
			return err
		}
		for _, relative := range launchers {
			fmt.Fprintf(out, "Project launcher: %s\n", filepath.Join(config.DirName, relative))
		}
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
	profile := flags.String("profile", "", "domain pack for this change; defaults to the project profile")
	visual := flags.Bool("visual", false, "require visual evidence even if the domain is not always multimodal")
	full := flags.Bool("full", false, "create proposal.md and design.md for complex changes")
	stream := flags.String("stream", "", "workstream name for divide-and-conquer grouping")
	dependsOn := flags.String("depends-on", "", "comma-separated change IDs that must be archived first")
	scope := flags.String("scope", "", "comma-separated relative paths or globs owned by this change")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar propose <change-id> --capability <name> [--profile <domain>] [--visual] [--stream <name>] [--depends-on a,b] [--scope \"path/**,other/**\"]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	id := flags.Arg(0)
	err = change.CreateWithOptions(p, id, change.Options{
		Capability: *capability,
		Profile:    *profile,
		Visual:     *visual,
		Full:       *full,
		Stream:     *stream,
		DependsOn:  []string{*dependsOn},
		Scope:      []string{*scope},
	})
	if err != nil {
		return err
	}
	meta, err := change.LoadMetadata(p.ChangeDir(id))
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Created %s\n", p.ChangeDir(id))
	fmt.Fprintf(out, "Domain: %s\n", meta.Profile)
	if meta.Stream != "" {
		fmt.Fprintf(out, "Stream: %s\n", meta.Stream)
	}
	if len(meta.DependsOn) > 0 {
		fmt.Fprintf(out, "Depends on: %s\n", strings.Join(meta.DependsOn, ", "))
	}
	if len(meta.Scope) > 0 {
		fmt.Fprintf(out, "Scope: %s\n", strings.Join(meta.Scope, ", "))
	}
	fmt.Fprintln(out, "Next: edit tasks and the spec delta, then run `oar done "+id+"` (or `oar validate` before review)")
	return nil
}

// start is the fast path: create a lightweight change without generated
// proposal/design ceremony. Flags match propose so agents can use either verb.
func runStart(cwd string, args []string, out io.Writer) error {
	filtered := make([]string, 0, len(args)+1)
	for _, arg := range args {
		if arg == "--full" {
			continue
		}
		filtered = append(filtered, arg)
	}
	if len(filtered) == 0 {
		return fmt.Errorf("usage: oar start <change-id> --capability <name> [--scope \"path/**\"] [--stream name] [--depends-on ids] [--visual]")
	}
	return runPropose(cwd, append(filtered, "--full=false"), out)
}

// done validates, checks every task, and archives in one step. Verification
// remains the agent's responsibility; this only removes checkbox/command
// ceremony after checks have actually run.
func runDone(cwd string, args []string, out io.Writer) error {
	flags := newFlags("done")
	agent := flags.String("agent", "agent", "agent or person recording completion")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar done <change-id> [--agent <name>]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	id := flags.Arg(0)
	if err := change.Validate(p, id); err != nil {
		return err
	}
	tasks, err := change.Tasks(p.ChangeDir(id))
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if !task.Done {
			if err := change.Complete(p, id, task.ID, *agent); err != nil {
				return err
			}
		}
	}
	destination, err := change.Archive(p, id, *agent)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Done: %s archived to %s\n", id, destination)
	return nil
}

type changeStatus struct {
	ID         string   `json:"id"`
	Capability string   `json:"capability"`
	Profile    string   `json:"profile"`
	Stream     string   `json:"stream,omitempty"`
	Visual     bool     `json:"visual"`
	TasksTotal int      `json:"tasks_total"`
	TasksDone  int      `json:"tasks_done"`
	DependsOn  []string `json:"depends_on,omitempty"`
	Scope      []string `json:"scope,omitempty"`
}

func runShip(cwd string, args []string, out io.Writer) error {
	flags := newFlags("ship")
	fast := flags.Bool("fast", false, "archive the change after a successful chain")
	from := flags.String("from", "", "resume at this step")
	dryRun := flags.Bool("dry-run", false, "print resolved commands without running them")
	asJSON := flags.Bool("json", false, "emit machine-readable step results")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar ship <change-id> [--fast] [--from <step>] [--dry-run] [--json]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	id := flags.Arg(0)
	if err := change.Validate(p, id); err != nil {
		return err
	}
	if p.Ship == nil || len(p.Ship.Steps) == 0 {
		return fmt.Errorf("no ship chain declared: add ship.steps to %s", filepath.Join(config.DirName, config.ConfigFile))
	}
	start := 0
	if *from != "" {
		start = -1
		for i, step := range p.Ship.Steps {
			if step.Name == *from {
				start = i
				break
			}
		}
		if start < 0 {
			return fmt.Errorf("no ship step named %q", *from)
		}
	}
	steps := p.Ship.Steps[start:]
	if *dryRun {
		for _, step := range steps {
			fmt.Fprintf(out, "%s: %s\n", step.Name, step.Run)
		}
		return nil
	}

	changeDir := p.ChangeDir(id)
	results := make([]shipStepResult, 0, len(steps))
	var failure error
	for _, step := range steps {
		if !*asJSON {
			fmt.Fprintf(out, "→ %s\n", step.Name)
		}
		started := time.Now()
		command := exec.Command(shellBinary(), shellFlag(), step.Run)
		command.Dir = p.Root
		var captured bytes.Buffer
		var sink io.Writer = &captured
		if !*asJSON {
			sink = io.MultiWriter(out, &captured)
		}
		command.Stdout = sink
		command.Stderr = sink
		runErr := command.Run()
		result := shipStepResult{Name: step.Name, Duration: time.Since(started).Round(time.Millisecond).String()}
		if runErr != nil {
			result.Status = "failed"
			result.ExitCode = exitCodeOf(runErr)
		} else {
			result.Status = "ok"
		}
		if p.Ship.RecordsEvidence() {
			if evidenceErr := recordShipLog(p, changeDir, step.Name, captured.Bytes(), result.ExitCode); evidenceErr != nil && !*asJSON {
				fmt.Fprintf(out, "  evidence not recorded: %v\n", evidenceErr)
			}
		}
		results = append(results, result)
		if runErr != nil {
			failure = fmt.Errorf("ship step %q failed (exit %d)", step.Name, result.ExitCode)
			break
		}
	}
	if *asJSON {
		payload, err := json.MarshalIndent(results, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(payload))
	}
	if failure != nil {
		return failure
	}
	if *fast {
		if err := finishChange(p, id, "ship", out); err != nil {
			return err
		}
	}
	if !*asJSON {
		fmt.Fprintf(out, "Shipped %s: %d step(s) passed\n", id, len(results))
	}
	return nil
}

type shipStepResult struct {
	Name     string `json:"name"`
	Duration string `json:"duration"`
	Status   string `json:"status"`
	ExitCode int    `json:"exit_code,omitempty"`
}

func shellBinary() string {
	if runtime.GOOS == "windows" {
		return "cmd"
	}
	return "sh"
}

func shellFlag() string {
	if runtime.GOOS == "windows" {
		return "/c"
	}
	return "-c"
}

func exitCodeOf(err error) int {
	var exitErr *exec.ExitError
	if errors.As(err, &exitErr) {
		return exitErr.ExitCode()
	}
	return 1
}

func recordShipLog(p *config.Project, changeDir, step string, output []byte, exitCode int) error {
	if len(output) == 0 {
		output = []byte(fmt.Sprintf("step %q exited with %d and produced no output\n", step, exitCode))
	}
	temp, err := os.CreateTemp("", "oar-ship-*.log")
	if err != nil {
		return err
	}
	defer os.Remove(temp.Name())
	if _, err := temp.Write(output); err != nil {
		temp.Close()
		return err
	}
	if err := temp.Close(); err != nil {
		return err
	}
	_, err = change.AddEvidence(changeDir, "log", temp.Name(), "ship: "+step, "ship")
	return err
}

// finishChange completes every remaining task and archives, matching `oar done`.
func finishChange(p *config.Project, id, agent string, out io.Writer) error {
	tasks, err := change.Tasks(p.ChangeDir(id))
	if err != nil {
		return err
	}
	for _, task := range tasks {
		if !task.Done {
			if err := change.Complete(p, id, task.ID, agent); err != nil {
				return err
			}
		}
	}
	destination, err := change.Archive(p, id, agent)
	if err != nil {
		return err
	}
	fmt.Fprintf(out, "Done: %s archived to %s\n", id, destination)
	return nil
}

func loadChangeStatus(p *config.Project, id string) (changeStatus, error) {
	if err := config.ValidName(id); err != nil {
		return changeStatus{}, err
	}
	dir := p.ChangeDir(id)
	meta, err := change.LoadMetadata(dir)
	if err != nil {
		return changeStatus{}, err
	}
	tasks, err := change.Tasks(dir)
	if err != nil {
		return changeStatus{}, err
	}
	done := 0
	for _, task := range tasks {
		if task.Done {
			done++
		}
	}
	return changeStatus{
		ID: meta.ID, Capability: meta.Capability, Profile: meta.Profile, Stream: meta.Stream,
		Visual: meta.Visual, TasksTotal: len(tasks), TasksDone: done,
		DependsOn: meta.DependsOn, Scope: meta.Scope,
	}, nil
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
		if *jsonOutput {
			statuses := make([]changeStatus, 0, len(changes))
			for _, meta := range changes {
				status, err := loadChangeStatus(p, meta.ID)
				if err != nil {
					return err
				}
				statuses = append(statuses, status)
			}
			data, err := json.MarshalIndent(statuses, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(out, string(data))
			return nil
		}
		if len(changes) == 0 {
			fmt.Fprintln(out, "No active changes. Run `oar propose <change-id>`.")
			return nil
		}
		for _, meta := range changes {
			stream := meta.Stream
			if stream == "" {
				stream = "-"
			}
			fmt.Fprintf(out, "%-28s %-18s %-14s visual=%t\n", meta.ID, meta.Capability, stream, meta.Visual)
		}
		return nil
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar status [change-id] [--json]")
	}
	id := flags.Arg(0)
	status, err := loadChangeStatus(p, id)
	if err != nil {
		return err
	}
	if *jsonOutput {
		data, err := json.Marshal(status)
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(data))
		return nil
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
	fmt.Fprintf(out, "Change: %s\nCapability: %s\nDomain: %s\nTasks: %d/%d complete\n", meta.ID, meta.Capability, meta.Profile, status.TasksDone, status.TasksTotal)
	if meta.Stream != "" {
		fmt.Fprintf(out, "Stream: %s\n", meta.Stream)
	}
	if len(meta.DependsOn) > 0 {
		fmt.Fprintf(out, "Depends on: %s\n", strings.Join(meta.DependsOn, ", "))
	}
	if len(meta.Scope) > 0 {
		fmt.Fprintf(out, "Scope: %s\n", strings.Join(meta.Scope, ", "))
	}
	for _, task := range tasks {
		box := " "
		if task.Done {
			box = "x"
		}
		fmt.Fprintf(out, "[%s] %s %s\n", box, task.ID, task.Text)
	}
	return nil
}

func runValidate(cwd string, args []string, out io.Writer) error {
	flags := newFlags("validate")
	all := flags.Bool("all", false, "validate every active change")
	if err := parse(flags, args); err != nil {
		return err
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if *all {
		if flags.NArg() != 0 {
			return fmt.Errorf("usage: oar validate --all")
		}
		changes, err := change.List(p)
		if err != nil {
			return err
		}
		var failures []string
		valid := 0
		for _, meta := range changes {
			if err := change.Validate(p, meta.ID); err != nil {
				failures = append(failures, meta.ID+": "+err.Error())
				continue
			}
			valid++
			fmt.Fprintf(out, "✓ %s is valid\n", meta.ID)
		}
		if len(failures) > 0 {
			return fmt.Errorf("%d change(s) failed validation:\n- %s", len(failures), strings.Join(failures, "\n- "))
		}
		fmt.Fprintf(out, "All %d active change(s) are valid\n", valid)
		return nil
	}
	if flags.NArg() != 1 {
		return fmt.Errorf("usage: oar validate <change-id> | oar validate --all")
	}
	id := flags.Arg(0)
	if err := change.Validate(p, id); err != nil {
		return err
	}
	fmt.Fprintf(out, "✓ %s is valid\n", id)
	return nil
}

func runGraph(cwd string, args []string, out io.Writer) error {
	flags := newFlags("graph")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	strict := flags.Bool("strict", false, "exit nonzero on scope conflicts or dependency problems")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: oar graph [--json] [--strict]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	graph, err := change.BuildGraph(p)
	if err != nil {
		return err
	}
	if *jsonOutput {
		data, err := json.MarshalIndent(graph, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(data))
	} else if len(graph.Changes) == 0 {
		fmt.Fprintln(out, "No active changes.")
	} else {
		current := ""
		for _, item := range graph.Changes {
			stream := item.Stream
			if stream == "" {
				stream = "(unassigned)"
			}
			if stream != current {
				fmt.Fprintf(out, "\n[%s]\n", stream)
				current = stream
			}
			fmt.Fprintf(out, "  %-28s %-16s tasks=%d/%d", item.ID, item.Capability, item.TasksDone, item.TasksTotal)
			if len(item.BlockedBy) > 0 {
				fmt.Fprintf(out, " blocked-by=%s", strings.Join(item.BlockedBy, ","))
			}
			fmt.Fprintln(out)
			if len(item.Scope) > 0 {
				fmt.Fprintf(out, "      scope: %s\n", strings.Join(item.Scope, ", "))
			}
		}
		for _, conflict := range graph.Conflicts {
			fmt.Fprintf(out, "\nscope conflict: %s <> %s at %s\n", conflict.Change, conflict.Other, conflict.Scope)
		}
		for _, problem := range graph.Problems {
			fmt.Fprintf(out, "\nproblem: %s\n", problem)
		}
	}
	if *strict {
		if len(graph.Conflicts) > 0 || len(graph.Problems) > 0 {
			return fmt.Errorf("graph check failed: %d scope conflict(s), %d problem(s)", len(graph.Conflicts), len(graph.Problems))
		}
	}
	return nil
}

type doctorReport struct {
	Project         string                 `json:"project"`
	Profile         string                 `json:"profile"`
	AgentDrift      []string               `json:"agent_drift,omitempty"`
	AgentTargets    int                    `json:"agent_targets"`
	PendingHistory  bool                   `json:"pending_history"`
	PendingRecovery []string               `json:"pending_recovery,omitempty"`
	Problems        []string               `json:"problems,omitempty"`
	Conflicts       []change.ScopeConflict `json:"scope_conflicts,omitempty"`
}

func runDoctor(cwd string, args []string, out io.Writer) error {
	flags := newFlags("doctor")
	jsonOutput := flags.Bool("json", false, "emit JSON")
	strict := flags.Bool("strict", false, "treat scope conflicts as failures")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: oar doctor [--json] [--strict]")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	report := doctorReport{Project: p.Home(), Profile: p.Profile, AgentTargets: len(oarSync.Targets())}
	drift, err := oarSync.Update(p, true)
	if err != nil {
		return err
	}
	report.AgentDrift = drift
	pending, err := change.PendingRecoveries(p)
	if err != nil {
		return err
	}
	report.PendingRecovery = pending
	report.PendingHistory = fsutil.FileExists(filepath.Join(p.Home(), "history-pending.jsonl"))
	if !fsutil.FileExists(filepath.Join(p.Home(), "project.md")) {
		report.Problems = append(report.Problems, "project.md is missing")
	}
	for _, dir := range []string{p.SpecsDir(), p.ChangesDir(), p.ArchiveDir()} {
		info, err := os.Stat(dir)
		if err != nil || !info.IsDir() {
			report.Problems = append(report.Problems, "missing directory: "+dir)
		}
	}
	graph, err := change.BuildGraph(p)
	if err != nil {
		return err
	}
	report.Problems = append(report.Problems, graph.Problems...)
	report.Conflicts = graph.Conflicts

	if *jsonOutput {
		data, err := json.MarshalIndent(report, "", "  ")
		if err != nil {
			return err
		}
		fmt.Fprintln(out, string(data))
	} else {
		fmt.Fprintf(out, "Project: %s\nDomain: %s\n", report.Project, report.Profile)
		if len(report.AgentDrift) == 0 {
			fmt.Fprintf(out, "Agent entry files: up to date (%d targets)\n", report.AgentTargets)
		} else {
			fmt.Fprintf(out, "Agent entry files: drift in %s (run `oar sync`)\n", strings.Join(report.AgentDrift, ", "))
		}
		if report.PendingHistory {
			fmt.Fprintln(out, "Pending history: present (run `oar history` or `oar recover`)")
		} else {
			fmt.Fprintln(out, "Pending history: none")
		}
		if len(report.PendingRecovery) == 0 {
			fmt.Fprintln(out, "Interrupted archives: none")
		} else {
			fmt.Fprintf(out, "Interrupted archives: %s (run `oar recover`)\n", strings.Join(report.PendingRecovery, ", "))
		}
		if len(report.Problems) == 0 {
			fmt.Fprintln(out, "Dependency problems: none")
		} else {
			for _, problem := range report.Problems {
				fmt.Fprintf(out, "Dependency problem: %s\n", problem)
			}
		}
		if len(report.Conflicts) == 0 {
			fmt.Fprintln(out, "Scope conflicts: none")
		} else {
			for _, conflict := range report.Conflicts {
				fmt.Fprintf(out, "Scope conflict: %s <> %s at %s\n", conflict.Change, conflict.Other, conflict.Scope)
			}
		}
	}
	issues := len(report.AgentDrift) > 0 || report.PendingHistory || len(report.PendingRecovery) > 0 || len(report.Problems) > 0
	if *strict && len(report.Conflicts) > 0 {
		issues = true
	}
	if issues {
		return fmt.Errorf("doctor found issues")
	}
	if !*jsonOutput {
		fmt.Fprintln(out, "Doctor: OK")
	}
	return nil
}

func runDomain(cwd string, args []string, out io.Writer) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: oar domain list|show <name>|add <file>|use <name>")
	}
	action := args[0]
	switch action {
	case "list":
		flags := newFlags("domain list")
		jsonOutput := flags.Bool("json", false, "emit JSON")
		if err := parse(flags, args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 0 {
			return fmt.Errorf("usage: oar domain list [--json]")
		}
		p, err := loadProject(cwd)
		if err != nil {
			return err
		}
		sources, err := domain.List(p.Home())
		if err != nil {
			return err
		}
		if *jsonOutput {
			type view struct {
				Name     string   `json:"name"`
				Label    string   `json:"label"`
				Category string   `json:"category"`
				Origin   string   `json:"origin"`
				Always   bool     `json:"always_evidence"`
				Primary  []string `json:"primary"`
				Verify   []string `json:"verify"`
			}
			views := make([]view, 0, len(sources))
			for _, source := range sources {
				views = append(views, view{
					Name: source.Pack.Name, Label: source.Pack.Label, Category: source.Pack.Category,
					Origin: source.Origin, Always: source.Pack.Evidence.Always,
					Primary: source.Pack.Evidence.Primary, Verify: source.Pack.Evidence.Verify,
				})
			}
			data, err := json.MarshalIndent(views, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(out, string(data))
			return nil
		}
		for _, source := range sources {
			marker := " "
			if source.Pack.Evidence.Always {
				marker = "*"
			}
			fmt.Fprintf(out, "%-14s %-9s %-8s %s primary=%s verify=%s\n", source.Pack.Name, source.Pack.Category, source.Origin, marker,
				strings.Join(source.Pack.Evidence.Primary, ","), strings.Join(source.Pack.Evidence.Verify, ","))
		}
		fmt.Fprintln(out, "\n* always requires evidence, even without --visual")
		return nil
	case "show":
		flags := newFlags("domain show")
		if err := parse(flags, args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("usage: oar domain show <name>")
		}
		p, err := loadProject(cwd)
		if err != nil {
			return err
		}
		pack, err := domain.Resolve(p.Home(), flags.Arg(0))
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "%s — %s (%s)\n%s\n", pack.Name, pack.Label, pack.Category, pack.Description)
		fmt.Fprintf(out, "\nPrimary evidence: %s\n", strings.Join(pack.Evidence.Primary, ", "))
		fmt.Fprintf(out, "Verification evidence: %s\n", strings.Join(pack.Evidence.Verify, ", "))
		fmt.Fprintf(out, "Always required: %t\n", pack.Evidence.Always)
		if pack.Guidance != "" {
			fmt.Fprintf(out, "\nGuidance:\n%s\n", strings.TrimSpace(pack.Guidance))
		}
		if len(pack.DesignHints) > 0 {
			fmt.Fprintln(out, "\nDesign hints:")
			for _, hint := range pack.DesignHints {
				fmt.Fprintf(out, "- %s\n", hint)
			}
		}
		return nil
	case "add":
		flags := newFlags("domain add")
		force := flags.Bool("force", false, "overwrite an existing project domain")
		if err := parse(flags, args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("usage: oar domain add <path/to/domain.json> [--force]")
		}
		p, err := loadProject(cwd)
		if err != nil {
			return err
		}
		pack, err := domain.LoadFile(flags.Arg(0))
		if err != nil {
			return err
		}
		target := filepath.Join(p.Home(), domain.DomainsDir, pack.Name+".json")
		if fsutil.FileExists(target) && !*force {
			return fmt.Errorf("domain %q already exists at %s; pass --force to replace it", pack.Name, target)
		}
		saved, err := domain.SaveCustom(p.Home(), pack)
		if err != nil {
			return err
		}
		fmt.Fprintf(out, "Saved domain %q to %s\n", pack.Name, saved)
		return nil
	case "use":
		flags := newFlags("domain use")
		if err := parse(flags, args[1:]); err != nil {
			return err
		}
		if flags.NArg() != 1 {
			return fmt.Errorf("usage: oar domain use <name>")
		}
		p, err := loadProject(cwd)
		if err != nil {
			return err
		}
		pack, err := domain.Resolve(p.Home(), flags.Arg(0))
		if err != nil {
			return err
		}
		p.Profile = pack.Name
		if err := config.Save(p.Home(), *p); err != nil {
			return err
		}
		fmt.Fprintf(out, "Project domain is now %q\n", pack.Name)
		fmt.Fprintln(out, "project.md is team-authored and was not modified; add domain-specific guidance if needed")
		return nil
	default:
		return fmt.Errorf("unknown domain action %q; use list, show, add or use", action)
	}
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
	if flags.NArg() != 0 {
		return fmt.Errorf("usage: oar history [--limit 20]")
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

func runRecover(cwd string, args []string, out io.Writer) error {
	flags := newFlags("recover")
	if err := parse(flags, args); err != nil {
		return err
	}
	if flags.NArg() != 0 {
		return fmt.Errorf("recover takes no positional arguments")
	}
	p, err := loadProject(cwd)
	if err != nil {
		return err
	}
	if err := change.RecoverArchives(p); err != nil {
		return err
	}
	if _, err := change.History(p, 0); err != nil {
		return err
	}
	fmt.Fprintln(out, "Recovery complete; pending history has been checked")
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
	kind := flags.String("type", "", "screenshot, video, log, build, render, model, audio or document")
	path := flags.String("path", "", "source file to copy")
	description := flags.String("description", "", "what was observed or verified")
	agent := flags.String("agent", "", "agent or person adding evidence")
	if err := parse(flags, args[1:]); err != nil {
		return err
	}
	if flags.NArg() != 1 || *path == "" {
		return fmt.Errorf("usage: oar evidence add <change-id> --type screenshot|video|log|build|render|model|audio|document --path <file> --description <text>")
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
  init [--lang en|zh-CN|zh-TW|ja|ko] [--profile <domain>] [--global]
  sync [--check]                         Update/check every agent entry file
  doctor [--json] [--strict]             Diagnose drift, dependencies, recovery state
  domain list|show <name>|add <file>|use <name>

Changes:
  start <id> --capability <name> [--scope "path/**"] [--stream name]
          Fast path: tasks + spec delta only; add --full for proposal/design
  propose <id> --capability <name> [--profile <domain>] [--visual] [--full]
          [--stream <name>] [--depends-on a,b] [--scope "path/**,asset/**"]
  status [id] [--json]
  graph [--json] [--strict]              Workstreams, dependencies, scope conflicts
  show <id>
  validate <id> | validate --all
  done <id> [--agent <name>]           Validate, complete tasks, and archive
  ship <id> [--fast] [--from <step>] [--dry-run] [--json]
          Run the project's ship.steps: build, test, package, publish
  archive <id> [--agent <name>]
  history [--limit 20]
  recover                                Recover interrupted archives and replay history

Evidence:
  evidence add <id> --type screenshot|video|log|build|render|model|audio|document
               --path <file> --description <text>
  evidence list <id>

Parallel agents:
  claim <id> <task> --agent <name> [--ttl 30m]
  release <id> <task> --agent <name>
  complete <id> <task> --agent <name>
  next <id> --agent <name>
  context <id> [--agent <name>] [--task <id>]
  workflow <id> --type team,loop

Install and update:
  bootstrap                              Print global install one-liners for a missing oar
  upgrade [--check] [--json] [--force]   Verify and replace this binary
  update                                 Alias for upgrade
                                         First normal use checks in background once/day;
                                         OAR_NO_UPDATE=1 or OAR_UPDATE_POLICY=off disables it

Get started:
  cd your-project
  oar init --profile generic
  oar domain list
  oar start my-change --capability core --scope "src/**"
  oar done my-change

Project configuration is stored in agent-rule/project.json.
`)
}
