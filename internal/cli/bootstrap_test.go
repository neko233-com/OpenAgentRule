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
		for _, token := range []string{"latest", "api.github.com/repos/neko233-com/OpenAgentRule/releases/latest", ".local/bin", ".profile"} {
			if !strings.Contains(script, token) {
				t.Errorf("install.sh missing %q", token)
			}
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
