package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRejectsUnsafeDirectoryMappings(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, DirName)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"../outside","changes":"changes","archive":"archive"}}`
	if err := os.WriteFile(filepath.Join(configDir, ConfigFile), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := LoadAt(root); err == nil {
		t.Fatal("expected traversal in dirs.specs to be rejected")
	}
}

func TestLoadAcceptsUTF8BOMProjectConfig(t *testing.T) {
	root := t.TempDir()
	configDir := filepath.Join(root, DirName)
	if err := os.MkdirAll(configDir, 0o755); err != nil {
		t.Fatal(err)
	}
	data := "\ufeff" + `{"version":1,"language":"en","profile":"generic","dirs":{"specs":"specs","changes":"changes","archive":"archive"}}`
	if err := os.WriteFile(filepath.Join(configDir, ConfigFile), []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
	project, err := LoadAt(root)
	if err != nil {
		t.Fatalf("BOM project.json was rejected: %v", err)
	}
	if project.Profile != "generic" {
		t.Fatalf("unexpected project: %#v", project)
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
