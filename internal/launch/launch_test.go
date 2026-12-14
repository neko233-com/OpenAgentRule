package launch

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestUpdateWritesProjectLaunchersAndDetectsDrift(t *testing.T) {
	configDir := t.TempDir()
	changed, err := Update(configDir, false)
	if err != nil {
		t.Fatal(err)
	}
	if len(changed) != 3 {
		t.Fatalf("changed=%v, want 3 launchers", changed)
	}
	bin := filepath.Join(configDir, "bin")
	for _, name := range []string{"oar", "oar.cmd", "oar-bootstrap.ps1"} {
		path := filepath.Join(bin, name)
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("missing %s: %v", name, err)
		}
		text := string(data)
		if filepath.Base(name) == "oar.cmd" {
			for _, want := range []string{"oar-bootstrap.ps1", "%*"} {
				if !strings.Contains(text, want) {
					t.Errorf("%s missing %q", name, want)
				}
			}
		} else {
			for _, want := range []string{DefaultVersion, "OAR_LAUNCH_BASE", "checksums.txt"} {
				if !strings.Contains(text, want) {
					t.Errorf("%s missing %q", name, want)
				}
			}
		}
	}
	if runtime.GOOS != "windows" {
		info, err := os.Stat(filepath.Join(bin, "oar"))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm()&0o100 == 0 {
			t.Fatalf("POSIX launcher is not executable: %v", info.Mode())
		}
	}
	changed, err = Update(configDir, true)
	if err != nil || len(changed) != 0 {
		t.Fatalf("fresh check changed=%v err=%v", changed, err)
	}
	if err := os.WriteFile(filepath.Join(bin, "oar.cmd"), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	changed, err = Update(configDir, true)
	if err != nil || len(changed) != 1 {
		t.Fatalf("drift check changed=%v err=%v", changed, err)
	}
}

func TestPowerShellLauncherUsesBaseClassSha256(t *testing.T) {
	text := powerShellLauncher()
	if strings.Contains(text, "Get-FileHash") {
		t.Fatal("launcher must not depend on optional PowerShell modules")
	}
	for _, want := range []string{"System.Security.Cryptography.SHA256", "System.IO.File]::OpenRead", "SHA-256 mismatch"} {
		if !strings.Contains(text, want) {
			t.Fatalf("PowerShell launcher missing %q", want)
		}
	}
}

func TestCachePathIsUserGlobalAndPlatformSpecific(t *testing.T) {
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)
	path, err := ExecutableCachePath("v1.2.3", "linux", "amd64")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(path, "oar") || !strings.Contains(path, "v1.2.3") || !strings.HasSuffix(path, "oar") {
		t.Fatalf("cache path=%q", path)
	}
}
