package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRunReportsVersionAndHelp(t *testing.T) {
	var stdout, stderr bytes.Buffer
	if code := run(t.TempDir(), []string{"--version"}, &stdout, &stderr); code != 0 {
		t.Fatalf("version exit=%d stderr=%s", code, stderr.String())
	}
	if !strings.HasPrefix(stdout.String(), "oar ") {
		t.Fatalf("version output=%q", stdout.String())
	}

	stdout.Reset()
	stderr.Reset()
	if code := run(t.TempDir(), nil, &stdout, &stderr); code != 0 {
		t.Fatalf("help exit=%d", code)
	}
	if !strings.Contains(stdout.String(), "Usage: oar <command>") {
		t.Fatalf("help output=%q", stdout.String())
	}
}

func TestRunReturnsFailureForUnknownCommand(t *testing.T) {
	var stdout, stderr bytes.Buffer
	code := run(t.TempDir(), []string{"definitely-not-a-command"}, &stdout, &stderr)
	if code == 0 {
		t.Fatal("unknown command must exit nonzero")
	}
	if strings.TrimSpace(stderr.String()) == "" {
		t.Fatalf("expected a diagnostic on stderr, got stdout=%q", stdout.String())
	}
}

func TestRunInitialisesProjectInCwd(t *testing.T) {
	root := filepath.Join(t.TempDir(), "repo")
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	var stdout, stderr bytes.Buffer
	if code := run(root, []string{"init", "--lang", "en", "--profile", "generic"}, &stdout, &stderr); code != 0 {
		t.Fatalf("init exit=%d stdout=%s stderr=%s", code, stdout.String(), stderr.String())
	}
	if _, err := os.Stat(filepath.Join(root, "agent-rule", "project.json")); err != nil {
		t.Fatalf("project.json missing: %v", err)
	}
}
