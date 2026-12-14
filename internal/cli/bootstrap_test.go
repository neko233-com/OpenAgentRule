package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestBootstrapScriptsAreGlobalAndResolveLatest(t *testing.T) {
	root := filepath.Join("..", "..")
	if runtime.GOOS == "windows" {
		raw, err := os.ReadFile(filepath.Join(root, "scripts", "install.ps1"))
		if err != nil {
			t.Fatal(err)
		}
		script := string(raw)
		for _, token := range []string{"latest", "$repo", "releases/latest", "Programs\\oar", "SetEnvironmentVariable", "Path"} {
			if !strings.Contains(script, token) {
				t.Errorf("install.ps1 missing %q", token)
			}
		}
	} else {
		raw, err := os.ReadFile(filepath.Join(root, "scripts", "install.sh"))
		if err != nil {
			t.Fatal(err)
		}
		script := string(raw)
		for _, token := range []string{"latest", "REPO=", "releases/latest", ".local/bin", ".profile"} {
			if !strings.Contains(script, token) {
				t.Errorf("install.sh missing %q", token)
			}
		}
	}
}

func TestInitCreatesCommittableProjectLaunchers(t *testing.T) {
	root := t.TempDir()
	t.Setenv("OAR_HOME", filepath.Join(t.TempDir(), "global"))
	code, _, errOut := runCLI(t, root, "init", "--lang", "en")
	if code != 0 {
		t.Fatalf("init: %s", errOut)
	}
	for _, name := range []string{"oar", "oar.cmd", "oar-bootstrap.ps1"} {
		path := filepath.Join(root, "agent-rule", "bin", name)
		info, err := os.Stat(path)
		if err != nil || info.Size() == 0 {
			t.Fatalf("launcher %s missing or empty: %v", name, err)
		}
	}
}

func TestHelpDescribesBootstrapAndBackgroundUpdates(t *testing.T) {
	var out bytes.Buffer
	printHelp(&out)
	for _, want := range []string{"bootstrap", "OAR_NO_UPDATE=1", "upgrade"} {
		if !strings.Contains(out.String(), want) {
			t.Fatalf("help missing %q:\n%s", want, out.String())
		}
	}
}
