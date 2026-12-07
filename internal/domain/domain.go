package domain

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"github.com/neko233-com/OpenAgentRule/internal/fsutil"
)

// DomainsDir is where project-local domain packs live, relative to the
// OpenAgentRule config directory.
const DomainsDir = "domains"

var validName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]{0,79}$`)

var evidenceTypes = []string{"screenshot", "video", "log", "build", "render", "model", "audio", "document"}

var categories = []string{"software", "game", "dcc", "art", "media", "docs", "custom"}

// Policy describes which evidence kinds a domain requires. Primary evidence
// proves the observable result; Verify evidence proves it was produced by a
// real run or build.
type Policy struct {
	Primary []string `json:"primary"`
	Verify  []string `json:"verify"`
	Always  bool     `json:"always,omitempty"`
}

// Pack is one domain profile: a label, evidence policy, and guidance written
// into generated project rules and change templates.
type Pack struct {
	Name        string   `json:"name"`
	Label       string   `json:"label"`
	Category    string   `json:"category"`
	Description string   `json:"description"`
	Evidence    Policy   `json:"evidence"`
	Guidance    string   `json:"guidance,omitempty"`
	DesignHints []string `json:"design_hints,omitempty"`
	Custom      bool     `json:"-"`
	Source      string   `json:"-"`
}

// ValidName validates a domain pack name.
func ValidName(name string) error {
	if !validName.MatchString(name) || name == "." || name == ".." {
		return fmt.Errorf("invalid domain name %q: use letters, digits, dot, underscore or hyphen; start with a letter or digit", name)
	}
	return nil
}

// ValidEvidenceType reports whether kind is a supported evidence type.
func ValidEvidenceType(kind string) bool {
	for _, item := range evidenceTypes {
		if item == kind {
			return true
		}
	}
	return false
}

// EvidenceTypes returns the supported evidence types.
func EvidenceTypes() []string {
	return append([]string(nil), evidenceTypes...)
}

// Categories returns the allowed domain categories.
func Categories() []string {
	return append([]string(nil), categories...)
}

func validCategory(value string) bool {
	for _, item := range categories {
		if item == value {
			return true
		}
	}
	return false
}

// Validate checks a pack before it is saved or resolved.
func Validate(pack Pack) error {
	if err := ValidName(pack.Name); err != nil {
		return err
	}
	if strings.TrimSpace(pack.Label) == "" {
		return fmt.Errorf("domain %q is missing label", pack.Name)
	}
	if !validCategory(pack.Category) {
		return fmt.Errorf("domain %q has unsupported category %q (choose %s)", pack.Name, pack.Category, strings.Join(categories, ", "))
	}
	if strings.TrimSpace(pack.Description) == "" {
		return fmt.Errorf("domain %q is missing description", pack.Name)
	}
	seen := make(map[string]bool)
	checkList := func(field string, values []string) error {
		for _, value := range values {
			if !ValidEvidenceType(value) {
				return fmt.Errorf("domain %q has unsupported %s evidence type %q (choose %s)", pack.Name, field, value, strings.Join(evidenceTypes, ", "))
			}
			if seen[value] {
				return fmt.Errorf("domain %q lists evidence type %q more than once", pack.Name, value)
			}
			seen[value] = true
		}
		return nil
	}
	if err := checkList("primary", pack.Evidence.Primary); err != nil {
		return err
	}
	if err := checkList("verify", pack.Evidence.Verify); err != nil {
		return err
	}
	if pack.Evidence.Always && (len(pack.Evidence.Primary) == 0 || len(pack.Evidence.Verify) == 0) {
		return fmt.Errorf("domain %q sets evidence.always but has an empty primary or verify list", pack.Name)
	}
	return nil
}

// Builtins returns all built-in packs sorted by name.
func Builtins() []Pack {
	names := make([]string, 0, len(builtinPacks))
	for name := range builtinPacks {
		names = append(names, name)
	}
	sort.Strings(names)
	result := make([]Pack, 0, len(names))
	for _, name := range names {
		result = append(result, clone(builtinPacks[name]))
	}
	return result
}

// Sources describes where each domain pack was loaded from.
type Source struct {
	Pack   Pack
	Origin string
}

// List returns built-in packs followed by project-local custom packs.
func List(configDir string) ([]Source, error) {
	var result []Source
	for _, pack := range Builtins() {
		result = append(result, Source{Pack: pack, Origin: "builtin"})
	}
	custom, err := listCustom(configDir)
	if err != nil {
		return nil, err
	}
	for _, pack := range custom {
		result = append(result, Source{Pack: pack, Origin: "project"})
	}
	return result, nil
}

func listCustom(configDir string) ([]Pack, error) {
	dir := filepath.Join(configDir, DomainsDir)
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var result []Pack
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(strings.ToLower(entry.Name()), ".json") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		pack, err := LoadFile(path)
		if err != nil {
			return nil, err
		}
		expected := strings.TrimSuffix(entry.Name(), filepath.Ext(entry.Name()))
		if pack.Name != expected {
			return nil, fmt.Errorf("domain file %s declares name %q; rename the file or fix the name", path, pack.Name)
		}
		if _, builtin := builtinPacks[pack.Name]; builtin {
			return nil, fmt.Errorf("domain file %s shadows built-in domain %q; choose a different name", path, pack.Name)
		}
		pack.Custom = true
		pack.Source = path
		result = append(result, pack)
	}
	sort.Slice(result, func(i, j int) bool { return result[i].Name < result[j].Name })
	return result, nil
}

// LoadFile reads and validates a pack JSON file.
func LoadFile(path string) (Pack, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Pack{}, err
	}
	var pack Pack
	if err := json.Unmarshal(fsutil.TrimBOM(data), &pack); err != nil {
		return Pack{}, fmt.Errorf("parse domain pack %s: %w", path, err)
	}
	if err := Validate(pack); err != nil {
		return Pack{}, fmt.Errorf("%s: %w", path, err)
	}
	return pack, nil
}

// Resolve returns the built-in or project-local pack named name.
func Resolve(configDir, name string) (Pack, error) {
	if err := ValidName(name); err != nil {
		return Pack{}, err
	}
	if pack, ok := builtinPacks[name]; ok {
		return clone(pack), nil
	}
	path := filepath.Join(configDir, DomainsDir, name+".json")
	pack, err := LoadFile(path)
	if os.IsNotExist(err) {
		return Pack{}, fmt.Errorf("unknown domain %q; run `oar domain list` or add agent-rule/%s/%s.json", name, DomainsDir, name)
	}
	if err != nil {
		return Pack{}, err
	}
	pack.Custom = true
	pack.Source = path
	return pack, nil
}

// SaveCustom validates a pack and writes it to the project domain directory.
func SaveCustom(configDir string, pack Pack) (string, error) {
	pack.Custom = false
	pack.Source = ""
	if err := Validate(pack); err != nil {
		return "", err
	}
	if _, builtin := builtinPacks[pack.Name]; builtin {
		return "", fmt.Errorf("domain %q is built in; choose a different name", pack.Name)
	}
	path := filepath.Join(configDir, DomainsDir, pack.Name+".json")
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return "", err
	}
	data, err := json.MarshalIndent(pack, "", "  ")
	if err != nil {
		return "", err
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o644); err != nil {
		return "", err
	}
	return path, nil
}

func clone(pack Pack) Pack {
	pack.Evidence.Primary = append([]string(nil), pack.Evidence.Primary...)
	pack.Evidence.Verify = append([]string(nil), pack.Evidence.Verify...)
	pack.DesignHints = append([]string(nil), pack.DesignHints...)
	return pack
}

var builtinPacks = map[string]Pack{
	"generic": {
		Name:        "generic",
		Label:       "Generic project",
		Category:    "software",
		Description: "Default profile for application, library, CLI, and documentation work.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Prefer focused automated tests for behavior changes and run the project's existing quality gate.
- For UI or other observable changes, attach a screenshot or video plus a log/build report.
- Record actual commands and results; do not invent verification output.`,
		DesignHints: []string{"Affected modules and public APIs", "Compatibility and migration", "Rollback path"},
	},
	"software": {
		Name:        "software",
		Label:       "Software / backend",
		Category:    "software",
		Description: "Services, libraries, APIs, data pipelines, and infrastructure.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Record API, schema, and compatibility impact in design.md.
- Verify with unit/integration tests, build output, and real command logs.
- Do not claim deployment or performance results without captured output.`,
		DesignHints: []string{"API and data contracts", "Failure modes and retries", "Observability and rollback"},
	},
	"web": {
		Name:        "web",
		Label:       "Web / frontend",
		Category:    "software",
		Description: "Websites, web apps, dashboards, and browser-facing UI.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Verify desktop and mobile breakpoints and record viewport sizes.
- Capture console errors and network failures; a screenshot alone is not enough.
- Check accessibility basics: keyboard focus, labels, contrast, and reduced motion.`,
		DesignHints: []string{"Responsive breakpoints", "Loading/empty/error states", "Accessibility and performance budget"},
	},
	"docs": {
		Name:        "docs",
		Label:       "Documentation / content",
		Category:    "docs",
		Description: "READMEs, guides, specifications, localization, and editorial work.",
		Evidence:    Policy{Primary: []string{"document", "screenshot"}, Verify: []string{"log"}},
		Guidance: `- Keep commands copy-pasteable and test every example you add.
- Record the rendered page or diff as evidence; do not rely on prose claims.
- Update both languages when maintaining a bilingual document.`,
		DesignHints: []string{"Audience and task flow", "Links and examples verified", "Translation parity"},
	},
	"game": {
		Name:        "game",
		Label:       "Game development",
		Category:    "game",
		Description: "Engine-agnostic gameplay, level, UI, VFX, and performance work.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Record engine/version, target platform, scene or level, and performance budget.
- Run the real scene or a player build; capture console errors and frame-time data.
- Attach gameplay screenshot/video plus a playtest or build log before archive.`,
		DesignHints: []string{"Player-visible behavior", "Scene/prefab/resource scope", "Frame budget and failure states"},
	},
	"unity": {
		Name:        "unity",
		Label:       "Unity",
		Category:    "game",
		Description: "Unity scenes, prefabs, gameplay code, UI, and asset pipeline.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Record the Unity version, render pipeline, target platform, and test scene.
- Enter Play Mode or run a player build; inspect Console errors and warnings.
- Keep .meta, scene, prefab, and animation changes scoped; explain intentional changes.`,
		DesignHints: []string{"Scene and prefab ownership", "Render pipeline and shader cost", "Player build target"},
	},
	"godot": {
		Name:        "godot",
		Label:       "Godot",
		Category:    "game",
		Description: "Godot scenes, scripts, shaders, resources, and exported builds.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Record the Godot version, renderer, target platform, and test scene.
- Run the scene and check the Debugger/Output for script and shader errors.
- Avoid formatting unrelated .tscn/.tres files; document input-map and resource changes.`,
		DesignHints: []string{"Scene/resource ownership", "Renderer compatibility", "Export and platform settings"},
	},
	"ue5": {
		Name:        "ue5",
		Label:       "Unreal Engine 5",
		Category:    "game",
		Description: "UE5 maps, Blueprints, C++ gameplay, materials, and packaging.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}},
		Guidance: `- Record the UE version, build configuration, target platform, map, and plugins.
- Use PIE or a packaged build; save logs and include GPU/validation errors.
- Coordinate .umap/.uasset/Blueprint edits and avoid unrelated resave noise.`,
		DesignHints: []string{"Map/Blueprint ownership", "Shader and Nanite/Lumen cost", "Cook/package validation"},
	},
	"blender": {
		Name:        "blender",
		Label:       "Blender / 3D DCC",
		Category:    "dcc",
		Description: "Modeling, sculpting, rigging, shading, lighting, and rendering in Blender.",
		Evidence:    Policy{Primary: []string{"render", "screenshot", "video"}, Verify: []string{"log", "build"}, Always: true},
		Guidance: `- Record Blender version, render engine, color management, sample count, and add-ons.
- Capture a render or viewport screenshot plus the render/log output and scene statistics.
- State polycount and texture budgets; do not modify unrelated assets or linked libraries.`,
		DesignHints: []string{"Topology/polycount budget", "UV, material, and texture ownership", "Render engine, samples, and color management", "Export format and scale"},
	},
	"art": {
		Name:        "art",
		Label:       "Art / visual review",
		Category:    "art",
		Description: "Concept art, illustration, UI art, VFX, and visual review workflows.",
		Evidence:    Policy{Primary: []string{"screenshot", "render", "video"}, Verify: []string{"log", "document"}, Always: true},
		Guidance: `- Record the brief, art direction, target resolution, and review checklist.
- Attach the reviewed image/video plus review notes or a QA log.
- Call out intentional deviations from the brief; do not claim visual approval without inspection.`,
		DesignHints: []string{"Brief and acceptance criteria", "Resolution/format and color space", "Reviewer and revision history"},
	},
	"animation": {
		Name:        "animation",
		Label:       "Animation / motion",
		Category:    "art",
		Description: "Character animation, motion graphics, cinematics, and timing review.",
		Evidence:    Policy{Primary: []string{"video", "render"}, Verify: []string{"log"}, Always: true},
		Guidance: `- Record frame rate, duration, rig, and target platform.
- Attach a video or frame sequence plus timing/import logs.
- Inspect looping, root motion, and interpolation; textual claims alone are insufficient.`,
		DesignHints: []string{"Frame rate and duration", "Rig/skeleton ownership", "Looping and root motion", "Engine import settings"},
	},
	"audio": {
		Name:        "audio",
		Label:       "Audio / sound",
		Category:    "media",
		Description: "SFX, music, voice, mixing, and interactive audio.",
		Evidence:    Policy{Primary: []string{"audio"}, Verify: []string{"log"}, Always: true},
		Guidance: `- Record loudness targets, sample rate, format, and playback platform.
- Attach the audio file plus an import/mix log or analyzer output.
- Check clipping, looping, and channel layout; do not claim a listen test you did not perform.`,
		DesignHints: []string{"Loudness and dynamic range", "Format and channel layout", "Loop points and licensing"},
	},
	"film": {
		Name:        "film",
		Label:       "Film / cinematics",
		Category:    "media",
		Description: "Live-action, cinematic, and previsualization pipelines.",
		Evidence:    Policy{Primary: []string{"video", "render"}, Verify: []string{"log"}, Always: true},
		Guidance: `- Record resolution, frame rate, color pipeline, and delivery format.
- Attach a review video or render sequence plus render/transcode logs.
- Document shot scope and any generated or licensed media.`,
		DesignHints: []string{"Shot and frame ownership", "Color pipeline", "Render/transcode budget", "Delivery format"},
	},
	"ui": {
		Name:        "ui",
		Label:       "UI / UX",
		Category:    "software",
		Description: "Interaction design, product UI, and usability changes.",
		Evidence:    Policy{Primary: []string{"screenshot", "video"}, Verify: []string{"log", "build"}, Always: true},
		Guidance: `- Capture each changed state: default, hover/focus, loading, empty, and error.
- Verify keyboard navigation and narrow/wide layouts.
- Record the review viewport and any accessibility findings.`,
		DesignHints: []string{"State matrix", "Keyboard and screen-reader behavior", "Responsive breakpoints"},
	},
	"qa": {
		Name:        "qa",
		Label:       "QA / test workflow",
		Category:    "software",
		Description: "Test plans, exploratory testing, bug verification, and release sign-off.",
		Evidence:    Policy{Primary: []string{"document", "screenshot"}, Verify: []string{"log"}, Always: true},
		Guidance: `- Record the build under test, environment, and test data.
- Attach the test report or annotated evidence plus the execution log.
- Distinguish pass, fail, blocked, and not-run; never infer results.`,
		DesignHints: []string{"Build/environment matrix", "Coverage and risk", "Defect reproduction steps"},
	},
}
