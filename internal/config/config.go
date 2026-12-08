package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/domain"
	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
)

const (
	DirName       = "agent-rule"
	ConfigFile    = "project.json"
	FormatVersion = 1
)

var validName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$`)

type Dirs struct {
	Specs   string `json:"specs"`
	Changes string `json:"changes"`
	Archive string `json:"archive"`
}

type Project struct {
	Version   int    `json:"version"`
	Language  string `json:"language"`
	Profile   string `json:"profile"`
	Dirs      Dirs   `json:"dirs"`
	Ship      *Ship  `json:"ship,omitempty"`
	Root      string `json:"-"`
	ConfigDir string `json:"-"`
	Global    bool   `json:"-"`
}

// ShipStep is one command in the project's release chain.
type ShipStep struct {
	Name string `json:"name"`
	Run  string `json:"run"`
}

// Ship declares how this project goes from a finished change to a published
// artifact. Steps are explicit: OAR never guesses a build system.
type Ship struct {
	Steps    []ShipStep `json:"steps,omitempty"`
	Evidence *bool      `json:"evidence,omitempty"`
}

// RecordsEvidence reports whether ship steps attach their output as evidence.
func (s *Ship) RecordsEvidence() bool {
	return s == nil || s.Evidence == nil || *s.Evidence
}

// ValidateShip checks the declared chain before anything runs.
func ValidateShip(ship *Ship) error {
	if ship == nil || len(ship.Steps) == 0 {
		return nil
	}
	seen := make(map[string]bool, len(ship.Steps))
	for i, step := range ship.Steps {
		name := strings.TrimSpace(step.Name)
		if name == "" {
			return fmt.Errorf("ship step %d is missing a name", i+1)
		}
		if strings.ContainsAny(name, " \t") {
			return fmt.Errorf("ship step name %q must not contain spaces", name)
		}
		if seen[name] {
			return fmt.Errorf("ship step name %q is declared twice", name)
		}
		seen[name] = true
		if strings.TrimSpace(step.Run) == "" {
			return fmt.Errorf("ship step %q is missing run", name)
		}
	}
	return nil
}

func DefaultDirs(language string) Dirs {
	switch NormalizeLanguage(language) {
	case "zh-CN":
		return Dirs{Specs: "规范", Changes: "变更", Archive: "归档"}
	case "zh-TW":
		return Dirs{Specs: "規範", Changes: "變更", Archive: "封存"}
	case "ja":
		return Dirs{Specs: "仕様", Changes: "変更", Archive: "アーカイブ"}
	case "ko":
		return Dirs{Specs: "사양", Changes: "변경", Archive: "보관"}
	default:
		return Dirs{Specs: "specs", Changes: "changes", Archive: "archive"}
	}
}

func NormalizeLanguage(value string) string {
	value = strings.TrimSpace(strings.ReplaceAll(value, "_", "-"))
	lower := strings.ToLower(value)
	switch {
	case lower == "zh-cn" || lower == "zh-hans" || strings.HasPrefix(lower, "zh-cn") || strings.HasPrefix(lower, "zh-sg"):
		return "zh-CN"
	case lower == "zh-tw" || lower == "zh-hk" || lower == "zh-mo" || lower == "zh-hant" || strings.HasPrefix(lower, "zh-tw"):
		return "zh-TW"
	case strings.HasPrefix(lower, "ja"):
		return "ja"
	case strings.HasPrefix(lower, "ko"):
		return "ko"
	default:
		return "en"
	}
}

func ValidName(value string) error {
	if !validName.MatchString(value) || value == "." || value == ".." {
		return fmt.Errorf("invalid name %q: use letters, digits, dot, underscore or hyphen; start with a letter or digit", value)
	}
	return nil
}

func validateDirs(_ string, dirs Dirs) error {
	values := map[string]string{"specs": dirs.Specs, "changes": dirs.Changes, "archive": dirs.Archive}
	seen := make(map[string]bool)
	for key, value := range values {
		if value == "" || filepath.IsAbs(value) || value == "." || value == ".." ||
			strings.ContainsAny(value, `/\`) || strings.ContainsRune(value, 0) {
			return fmt.Errorf("directory mapping %s=%q must be a single relative directory name", key, value)
		}
		clean := filepath.Clean(value)
		if clean != value || seen[clean] {
			return fmt.Errorf("directory mapping %s=%q is unsafe or duplicates another mapping", key, value)
		}
		seen[clean] = true
	}
	return nil
}

func Save(root string, p Project) error {
	if _, err := domain.Resolve(root, p.Profile); err != nil {
		return err
	}
	if err := validateDirs(root, p.Dirs); err != nil {
		return err
	}
	p.Version = FormatVersion
	data, err := json.MarshalIndent(p, "", "  ")
	if err != nil {
		return err
	}
	data = append(data, '\n')
	if err := os.MkdirAll(root, 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(root, ConfigFile), data, 0o644)
}

func Load(start string) (*Project, error) {
	root, err := FindRoot(start)
	if err != nil {
		return nil, err
	}
	return LoadAt(root)
}

func LoadAt(root string) (*Project, error) {
	configDir := filepath.Join(root, DirName)
	return loadDirect(root, configDir, false)
}

func loadDirect(root, configDir string, global bool) (*Project, error) {
	data, err := os.ReadFile(filepath.Join(configDir, ConfigFile))
	if err != nil {
		return nil, fmt.Errorf("not an OpenAgentRule project (run `oar init`): %w", err)
	}
	var p Project
	if err := json.Unmarshal(fsutil.TrimBOM(data), &p); err != nil {
		return nil, fmt.Errorf("parse %s: %w", filepath.Join(root, DirName, ConfigFile), err)
	}
	if p.Version != FormatVersion {
		return nil, fmt.Errorf("unsupported project format version %d", p.Version)
	}
	if p.Dirs.Specs == "" || p.Dirs.Changes == "" || p.Dirs.Archive == "" {
		return nil, errors.New("project.json is missing localized directory mappings")
	}
	if err := validateDirs(configDir, p.Dirs); err != nil {
		return nil, err
	}
	if err := ValidateShip(p.Ship); err != nil {
		return nil, err
	}
	if _, err := domain.Resolve(configDir, p.Profile); err != nil {
		return nil, err
	}
	p.Root = root
	p.ConfigDir = configDir
	p.Global = global
	return &p, nil
}

func FindRoot(start string) (string, error) {
	dir, err := filepath.Abs(start)
	if err != nil {
		return "", err
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, DirName, ConfigFile)); err == nil {
			return dir, nil
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			return "", fmt.Errorf("no %s/%s found from %s; run `oar init` first", DirName, ConfigFile, start)
		}
		dir = parent
	}
}

func (p *Project) Home() string {
	return p.ConfigDir
}

func (p *Project) SpecsDir() string {
	return filepath.Join(p.Home(), p.Dirs.Specs)
}

func (p *Project) ChangesDir() string {
	return filepath.Join(p.Home(), p.Dirs.Changes)
}

func (p *Project) ArchiveDir() string {
	return filepath.Join(p.Home(), p.Dirs.Archive)
}

func (p *Project) ChangeDir(id string) string {
	if ValidName(id) != nil {
		return ""
	}
	return filepath.Join(p.ChangesDir(), id)
}

func (p *Project) ResolveChangeDir(id string) (string, error) {
	if err := ValidName(id); err != nil {
		return "", err
	}
	return filepath.Join(p.ChangesDir(), id), nil
}

func GlobalRoot() (string, error) {
	if value := os.Getenv("OAR_HOME"); value != "" {
		return filepath.Abs(value)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".agent-rule"), nil
}

func LoadGlobal() (*Project, error) {
	configDir, err := GlobalRoot()
	if err != nil {
		return nil, err
	}
	return loadDirect(configDir, configDir, true)
}
