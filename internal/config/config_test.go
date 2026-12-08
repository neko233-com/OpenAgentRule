package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeConfig(t *testing.T, root, body string) string {
	t.Helper()
	configDir := filepath.Join(root, DirName)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(configDir, ConfigFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return configDir
}

func TestLoadRejectsUnsafeDirectoryMappings(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"../outside","changes":"changes","archive":"archive"}}`)
	if _, err := LoadAt(root); err == nil {
		t.Fatal("expected traversal in dirs.specs to be rejected")
	}
}

func TestLoadAcceptsUTF8BOMProjectConfig(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, "\ufeff"+`{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`)
	project, err := LoadAt(root)
	if err != nil {
		t.Fatalf("BOM project.json was rejected: %v", err)
	}
	if project.Profile != "generic" {
		t.Fatalf("unexpected project: %#v", project)
	}
	if project.Root != root || project.ConfigDir != filepath.Join(root, DirName) || project.Global {
		t.Fatalf("resolved paths wrong: %#v", project)
	}
}

func TestLanguageDetectionAndDirectoryMappings(t *testing.T) {
	cases := map[string]string{
		"zh_CN": "zh-CN", "zh-Hant": "zh-TW", "ja_JP.UTF-8": "ja", "ko-KR": "ko", "fr_FR": "en",
	}
	for input, expected := range cases {
		if actual := NormalizeLanguage(input); actual != expected {
			t.Errorf("NormalizeLanguage(%q)=%q, want %q", input, actual, expected)
		}
	}
	if DefaultDirs("zh-CN").Changes != "变更" || DefaultDirs("ja").Specs != "仕様" {
		t.Fatal("unexpected localized defaults")
	}
}

func TestSaveThenLoadRoundTrip(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, DirName)
	project := Project{Language: "en", Profile: "generic", Dirs: DefaultDirs("en")}
	if err := Save(configDir, project); err != nil {
		t.Fatal(err)
	}
	loaded, err := LoadAt(root)
	if err != nil {
		t.Fatal(err)
	}
	if loaded.Version != FormatVersion || loaded.Profile != "generic" || loaded.Language != "en" {
		t.Fatalf("round trip lost fields: %#v", loaded)
	}
	if loaded.SpecsDir() != filepath.Join(configDir, "specs") ||
		loaded.ChangesDir() != filepath.Join(configDir, "changes") ||
		loaded.ArchiveDir() != filepath.Join(configDir, "archive") ||
		loaded.Home() != configDir {
		t.Fatalf("derived paths wrong: %#v", loaded)
	}
}

func TestSaveRejectsUnknownDomainAndBadDirs(t *testing.T) {
	root := t.TempDir()
	if err := Save(root, Project{Profile: "no-such-domain", Dirs: DefaultDirs("en")}); err == nil {
		t.Fatal("unknown profile must be rejected")
	}
	if err := Save(root, Project{Profile: "generic", Dirs: Dirs{Specs: "a/b", Changes: "changes", Archive: "archive"}}); err == nil {
		t.Fatal("nested directory mapping must be rejected")
	}
	if err := Save(root, Project{Profile: "generic", Dirs: Dirs{Specs: "same", Changes: "same", Archive: "archive"}}); err == nil {
		t.Fatal("duplicate directory mapping must be rejected")
	}
}

func TestLoadRejectsBadConfigs(t *testing.T) {
	cases := map[string]string{
		"format version": `{"version":99,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`,
		"missing dirs":   `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs"}}`,
		"unknown domain": `{"version":1,"language":"en","profile":"nope","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`,
		"duplicate dirs": `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"specs","archive":"archive"}}`,
		"broken json":    `{"version":1,`,
		"bad ship step":  `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"},"ship":{"steps":[{"name":"build","run":""}]}}`,
	}
	for name, body := range cases {
		root := t.TempDir()
		writeConfig(t, root, body)
		if _, err := LoadAt(root); err == nil {
			t.Errorf("%s: expected an error", name)
		}
	}
	missing := t.TempDir()
	if _, err := LoadAt(missing); err == nil || !strings.Contains(err.Error(), "oar init") {
		t.Fatalf("missing config should point at `oar init`: %v", err)
	}
}

func TestValidateShip(t *testing.T) {
	if err := ValidateShip(nil); err != nil {
		t.Fatalf("nil ship must be valid: %v", err)
	}
	if err := ValidateShip(&Ship{}); err != nil {
		t.Fatalf("empty ship must be valid: %v", err)
	}
	good := &Ship{Steps: []ShipStep{{Name: "build", Run: "go build ./..."}, {Name: "test", Run: "go test ./..."}}}
	if err := ValidateShip(good); err != nil {
		t.Fatalf("valid ship rejected: %v", err)
	}
	bad := map[string]*Ship{
		"missing name":   {Steps: []ShipStep{{Run: "go build"}}},
		"spaced name":    {Steps: []ShipStep{{Name: "go build", Run: "go build"}}},
		"duplicate name": {Steps: []ShipStep{{Name: "build", Run: "a"}, {Name: "build", Run: "b"}}},
		"missing run":    {Steps: []ShipStep{{Name: "build"}}},
	}
	for name, ship := range bad {
		if err := ValidateShip(ship); err == nil {
			t.Errorf("%s: expected validation error", name)
		}
	}
}

func TestShipRecordsEvidence(t *testing.T) {
	var absent *Ship
	if !absent.RecordsEvidence() {
		t.Fatal("nil ship records evidence by default")
	}
	if !(&Ship{}).RecordsEvidence() {
		t.Fatal("unset evidence flag records by default")
	}
	off := false
	if (&Ship{Evidence: &off}).RecordsEvidence() {
		t.Fatal("explicit false must disable evidence")
	}
	on := true
	if !(&Ship{Evidence: &on}).RecordsEvidence() {
		t.Fatal("explicit true must keep evidence")
	}
}

func TestFindRootWalksUp(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`)
	nested := filepath.Join(root, "src", "deep", "deeper")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	found, err := FindRoot(nested)
	if err != nil {
		t.Fatal(err)
	}
	if found != root {
		t.Fatalf("found=%q want %q", found, root)
	}
	if _, err := FindRoot(t.TempDir()); err == nil {
		t.Fatal("empty tree must not resolve a root")
	}
}

func TestGlobalRootAndLoadGlobal(t *testing.T) {
	home := t.TempDir()
	t.Setenv("OAR_HOME", home)
	root, err := GlobalRoot()
	if err != nil {
		t.Fatal(err)
	}
	if root != home {
		t.Fatalf("GlobalRoot=%q want %q", root, home)
	}
	if _, err := LoadGlobal(); err == nil {
		t.Fatal("global config without project.json must fail")
	}
	body := `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`
	if err := os.WriteFile(filepath.Join(home, ConfigFile), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err := LoadGlobal()
	if err != nil {
		t.Fatal(err)
	}
	if !project.Global || project.ConfigDir != home {
		t.Fatalf("global project wrong: %#v", project)
	}
}

func TestLoadWalksUpFromNestedDirectory(t *testing.T) {
	root := t.TempDir()
	writeConfig(t, root, `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`)
	nested := filepath.Join(root, "pkg", "deep")
	if err := os.MkdirAll(nested, 0o755); err != nil {
		t.Fatal(err)
	}
	project, err := Load(nested)
	if err != nil {
		t.Fatal(err)
	}
	if project.Root != root {
		t.Fatalf("Load root=%q want %q", project.Root, root)
	}
	if _, err := Load(t.TempDir()); err == nil {
		t.Fatal("Load outside a project must fail")
	}
}

func TestGlobalRootDefaultsToHome(t *testing.T) {
	t.Setenv("OAR_HOME", "")
	home, err := os.UserHomeDir()
	if err != nil {
		t.Skip("no home directory:", err)
	}
	root, err := GlobalRoot()
	if err != nil {
		t.Fatal(err)
	}
	if root != filepath.Join(home, ".agent-rule") {
		t.Fatalf("GlobalRoot=%q want %q", root, filepath.Join(home, ".agent-rule"))
	}
}

func TestValidNameAndChangeDirs(t *testing.T) {
	valid := []string{"a", "add-combat", "2026-12-08-fix.v2", "A_b-9"}
	for _, name := range valid {
		if err := ValidName(name); err != nil {
			t.Errorf("ValidName(%q) rejected: %v", name, err)
		}
	}
	invalid := []string{"", "-leading", ".hidden", "a/b", "a b", "..", strings.Repeat("x", 81)}
	for _, name := range invalid {
		if err := ValidName(name); err == nil {
			t.Errorf("ValidName(%q) accepted", name)
		}
	}

	root := t.TempDir()
	writeConfig(t, root, `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`)
	project, err := LoadAt(root)
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(project.Home(), "changes", "add-combat")
	if got, err := project.ResolveChangeDir("add-combat"); err != nil || got != want {
		t.Fatalf("ResolveChangeDir=%q,%v want %q", got, err, want)
	}
	if got := project.ChangeDir("add-combat"); got != want {
		t.Fatalf("ChangeDir=%q want %q", got, want)
	}
	if got := project.ChangeDir("../escape"); got != "" {
		t.Fatalf("unsafe id must resolve to empty: %q", got)
	}
	if _, err := project.ResolveChangeDir("../escape"); err == nil {
		t.Fatal("unsafe id must be rejected")
	}
}
