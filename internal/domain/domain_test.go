package domain

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuiltinsAreValidAndCoverMultipleDomains(t *testing.T) {
	packs := Builtins()
	if len(packs) < 10 {
		t.Fatalf("expected a broad built-in catalog, got %d", len(packs))
	}
	seen := make(map[string]bool)
	categories := make(map[string]bool)
	for _, pack := range packs {
		if seen[pack.Name] {
			t.Fatalf("duplicate built-in %q", pack.Name)
		}
		seen[pack.Name] = true
		categories[pack.Category] = true
		if err := Validate(pack); err != nil {
			t.Fatalf("built-in %q is invalid: %v", pack.Name, err)
		}
	}
	for _, name := range []string{"generic", "game", "blender", "art", "animation", "audio", "ui", "qa"} {
		if !seen[name] {
			t.Errorf("missing built-in domain %q", name)
		}
	}
	for _, category := range []string{"software", "game", "dcc", "art", "media", "docs"} {
		if !categories[category] {
			t.Errorf("missing category %q", category)
		}
	}
	blender, err := Resolve(t.TempDir(), "blender")
	if err != nil {
		t.Fatal(err)
	}
	if !blender.Evidence.Always || len(blender.Evidence.Primary) == 0 {
		t.Fatalf("blender should always require multimodal evidence: %#v", blender.Evidence)
	}
}

func TestResolveRejectsUnknownAndUnsafeNames(t *testing.T) {
	if _, err := Resolve(t.TempDir(), "does-not-exist"); err == nil || !strings.Contains(err.Error(), "unknown domain") {
		t.Fatalf("expected unknown domain error, got %v", err)
	}
	if _, err := Resolve(t.TempDir(), "../escape"); err == nil {
		t.Fatal("path traversal domain name was accepted")
	}
}

func TestCustomDomainRoundTrip(t *testing.T) {
	configDir := t.TempDir()
	pack := Pack{
		Name:        "tabletop",
		Label:       "Tabletop / board game",
		Category:    "game",
		Description: "Rules, cards, and print-and-play assets.",
		Evidence:    Policy{Primary: []string{"document", "screenshot"}, Verify: []string{"log"}, Always: true},
		Guidance:    "Record print size and rulebook version.",
		DesignHints: []string{"Component list", "Print resolution"},
	}
	path, err := SaveCustom(configDir, pack)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(path); err != nil {
		t.Fatal(err)
	}
	resolved, err := Resolve(configDir, "tabletop")
	if err != nil {
		t.Fatal(err)
	}
	if !resolved.Custom || resolved.Label != pack.Label || !resolved.Evidence.Always {
		t.Fatalf("unexpected resolved pack: %#v", resolved)
	}
	sources, err := List(configDir)
	if err != nil {
		t.Fatal(err)
	}
	var found bool
	for _, source := range sources {
		if source.Pack.Name == "tabletop" && source.Origin == "project" {
			found = true
		}
	}
	if !found {
		t.Fatal("custom domain missing from list")
	}
}

func TestCustomDomainFileMustMatchDeclaredName(t *testing.T) {
	configDir := t.TempDir()
	dir := filepath.Join(configDir, DomainsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"name":"declared","label":"L","category":"custom","description":"D","evidence":{"primary":["log"],"verify":["log"]}}`
	if err := os.WriteFile(filepath.Join(dir, "wrong.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := List(configDir); err == nil {
		t.Fatal("mismatched domain filename was accepted")
	}
}

func TestCustomDomainCannotShadowBuiltin(t *testing.T) {
	configDir := t.TempDir()
	pack := Pack{Name: "blender", Label: "Shadow", Category: "dcc", Description: "D", Evidence: Policy{Primary: []string{"render"}, Verify: []string{"log"}}}
	if _, err := SaveCustom(configDir, pack); err == nil {
		t.Fatal("built-in domain name was accepted as a custom pack")
	}
	dir := filepath.Join(configDir, DomainsDir)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"name":"blender","label":"Shadow","category":"dcc","description":"D","evidence":{"primary":["render"],"verify":["log"]}}`
	if err := os.WriteFile(filepath.Join(dir, "blender.json"), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := List(configDir); err == nil {
		t.Fatal("shadowing domain file was accepted")
	}
}

func TestLoadFileAcceptsUTF8BOM(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bom.json")
	data := "\ufeff" + `{"name":"bom-domain","label":"BOM","category":"custom","description":"PowerShell UTF-8 BOM","evidence":{"primary":["log"],"verify":["build"]}}`
	if err := os.WriteFile(path, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	pack, err := LoadFile(path)
	if err != nil {
		t.Fatalf("BOM domain pack was rejected: %v", err)
	}
	if pack.Name != "bom-domain" {
		t.Fatalf("unexpected pack: %#v", pack)
	}
}

func TestValidateRejectsBadPolicies(t *testing.T) {
	cases := []Pack{
		{Name: "x", Label: "X", Category: "unknown", Description: "D"},
		{Name: "x", Label: "X", Category: "custom", Description: "D", Evidence: Policy{Primary: []string{"hologram"}}},
		{Name: "x", Label: "X", Category: "custom", Description: "D", Evidence: Policy{Primary: []string{"log"}, Verify: []string{"log"}}},
		{Name: "x", Label: "X", Category: "custom", Description: "D", Evidence: Policy{Always: true}},
		{Name: "..", Label: "X", Category: "custom", Description: "D"},
	}
	for _, pack := range cases {
		if err := Validate(pack); err == nil {
			t.Fatalf("expected invalid pack %#v to be rejected", pack)
		}
	}
	for _, kind := range EvidenceTypes() {
		if !ValidEvidenceType(kind) {
			t.Fatalf("evidence type %q reported invalid", kind)
		}
	}
	if ValidEvidenceType("hologram") {
		t.Fatal("unknown evidence type accepted")
	}
	if len(Categories()) == 0 {
		t.Fatal("categories must not be empty")
	}
	for _, category := range Categories() {
		if !validCategory(category) {
			t.Fatalf("category %q reported invalid", category)
		}
	}
}
