package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestCompare(t *testing.T) {
	cases := []struct {
		a, b string
		want int
	}{
		{"v0.2.1", "0.2.1", 0},
		{"0.3.0", "0.2.9", 1},
		{"0.2.0", "0.3.0", -1},
		{"0.2.1-rc1", "0.2.1", -1},
		{"0.2.1", "0.2.1-rc1", 1},
		{"1.0", "1.0.0", 0},
		{"0.10.0", "0.9.0", 1},
	}
	for _, tc := range cases {
		if got := Compare(tc.a, tc.b); got != tc.want {
			t.Errorf("Compare(%q,%q)=%d want %d", tc.a, tc.b, got, tc.want)
		}
	}
}

func TestIsNewerIgnoresDevBuilds(t *testing.T) {
	if IsNewer("v0.3.0", "dev") {
		t.Fatal("dev builds must not auto-upgrade")
	}
	if IsNewer("v0.3.0", "") {
		t.Fatal("unknown versions must not auto-upgrade")
	}
	if !IsNewer("v0.3.0", "v0.2.1") {
		t.Fatal("expected newer release to win")
	}
	if IsNewer("v0.2.1", "v0.2.1") {
		t.Fatal("equal versions must not upgrade")
	}
}

func TestAssetNameMatchesReleaseWorkflow(t *testing.T) {
	if got := AssetName("v0.2.1", "windows", "amd64"); got != "oar_v0.2.1_windows_amd64.zip" {
		t.Fatalf("windows asset=%q", got)
	}
	if got := AssetName("v0.2.1", "linux", "arm64"); got != "oar_v0.2.1_linux_arm64.tar.gz" {
		t.Fatalf("linux asset=%q", got)
	}
}

func TestChecksumFor(t *testing.T) {
	const checksums = "aaaa  oar_0.2.1_linux_amd64.tar.gz\nBBBB  *oar_0.2.1_windows_amd64.zip\n"
	got, err := ChecksumFor(checksums, "oar_0.2.1_windows_amd64.zip")
	if err != nil {
		t.Fatal(err)
	}
	if got != "bbbb" {
		t.Fatalf("checksum=%q", got)
	}
	if _, err := ChecksumFor(checksums, "missing.zip"); err == nil {
		t.Fatal("expected missing checksum error")
	}
}

func TestMirrorsFromEnv(t *testing.T) {
	t.Setenv("OAR_UPDATE_MIRRORS", "https://a.example, ,https://b.example/")
	mirrors := MirrorsFromEnv()
	if len(mirrors) != 2 || mirrors[0] != "https://a.example/" || mirrors[1] != "https://b.example/" {
		t.Fatalf("mirrors=%#v", mirrors)
	}
}

func TestExtractBinaryFromZip(t *testing.T) {
	dir := t.TempDir()
	target := "oar.exe"
	archive := filepath.Join(dir, "release.zip")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	writer := zip.NewWriter(file)
	entry, err := writer.Create("oar_0.2.1_windows_amd64/" + target)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := entry.Write([]byte("binary-payload")); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	file.Close()

	out, err := ExtractBinary(archive, target, dir)
	if err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != "binary-payload" {
		t.Fatalf("payload=%q", payload)
	}
}

func TestExtractBinaryFromTarGz(t *testing.T) {
	dir := t.TempDir()
	target := "oar"
	archive := filepath.Join(dir, "release.tar.gz")
	file, err := os.Create(archive)
	if err != nil {
		t.Fatal(err)
	}
	gz := gzip.NewWriter(file)
	writer := tar.NewWriter(gz)
	payload := []byte("binary-payload")
	if err := writer.WriteHeader(&tar.Header{Name: "oar_0.2.1_linux_amd64/" + target, Mode: 0o755, Size: int64(len(payload)), Typeflag: tar.TypeReg}); err != nil {
		t.Fatal(err)
	}
	if _, err := writer.Write(payload); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	file.Close()

	out, err := ExtractBinary(archive, target, dir)
	if err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "binary-payload" {
		t.Fatalf("payload=%q", got)
	}
}

func TestReplaceExecutableSwapsInPlace(t *testing.T) {
	dir := t.TempDir()
	exe := filepath.Join(dir, "oar.exe")
	if err := os.WriteFile(exe, []byte("old"), 0o755); err != nil {
		t.Fatal(err)
	}
	next := filepath.Join(dir, "oar.new")
	if err := os.WriteFile(next, []byte("new"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := ReplaceExecutable(next, exe); err != nil {
		t.Fatal(err)
	}
	payload, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(payload) != "new" {
		t.Fatalf("payload=%q", payload)
	}
	if _, err := os.Stat(exe + ".old"); !os.IsNotExist(err) {
		t.Fatalf("stale backup left behind: %v", err)
	}
}

func TestAutoTargetRefusesDevBuildsAndDisabledUpdates(t *testing.T) {
	if exe, ok := autoTarget("dev"); ok {
		t.Fatalf("dev build must not be auto-replaced: %q", exe)
	}
	t.Setenv("OAR_NO_UPDATE", "1")
	if exe, ok := autoTarget("v0.2.1"); ok {
		t.Fatalf("OAR_NO_UPDATE must disable replacement: %q", exe)
	}
}

func TestAutoTargetRefusesForeignBinaryName(t *testing.T) {
	// The test binary is not named oar, which is exactly the case that must be
	// refused even when the version looks upgradeable.
	if exe, ok := autoTarget("v0.2.1"); ok {
		t.Fatalf("foreign binary must not be replaced: %q", exe)
	}
}

func TestApplyStagedIgnoresMissingPending(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	// No refused/unresolvable executable here: the call must be a no-op rather
	// than panic when nothing is staged.
	ApplyStaged("dev", io.Discard)
}

func TestAssetNameUsesHostTriple(t *testing.T) {
	name := AssetName("v0.2.1", runtime.GOOS, runtime.GOARCH)
	if name == "" || filepath.Base(name) != name {
		t.Fatalf("asset name=%q", name)
	}
}
