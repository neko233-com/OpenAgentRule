package update

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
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

func TestAssetNameIsRawBinary(t *testing.T) {
	if got := AssetName("v0.2.1", "windows", "amd64"); got != "oar_v0.2.1_windows_amd64.exe" {
		t.Fatalf("windows asset=%q", got)
	}
	if got := AssetName("v0.2.1", "linux", "arm64"); got != "oar_v0.2.1_linux_arm64" {
		t.Fatalf("linux asset=%q", got)
	}
}

func TestChecksumFor(t *testing.T) {
	const checksums = "aaaa  oar_v0.2.1_linux_amd64\nBBBB  *oar_v0.2.1_windows_amd64.exe\n"
	got, err := ChecksumFor(checksums, "oar_v0.2.1_windows_amd64.exe")
	if err != nil {
		t.Fatal(err)
	}
	if got != "bbbb" {
		t.Fatalf("checksum=%q", got)
	}
	if _, err := ChecksumFor(checksums, "missing.exe"); err == nil {
		t.Fatal("expected missing checksum error")
	}
}

func TestMirrorsFromEnv(t *testing.T) {
	t.Setenv("OAR_UPDATE_MIRRORS", "https://a.example, ,https://b.example/")
	mirrors := MirrorsFromEnv()
	if len(mirrors) != 2 || mirrors[0] != "https://a.example/" || mirrors[1] != "https://b.example/" {
		t.Fatalf("mirrors=%#v", mirrors)
	}
	t.Setenv("OAR_UPDATE_MIRRORS", "off")
	if mirrors := MirrorsFromEnv(); len(mirrors) != 1 || mirrors[0] != "" {
		t.Fatalf("off must mean direct only: %#v", mirrors)
	}
}

func TestMirrorURLsPrefixEveryCandidate(t *testing.T) {
	urls := mirrorURLs([]string{"", "https://ghfast.top/"}, "https://github.com/x")
	want := []string{"https://github.com/x", "https://ghfast.top/https://github.com/x"}
	if len(urls) != len(want) {
		t.Fatalf("urls=%#v", urls)
	}
	for i := range want {
		if urls[i] != want[i] {
			t.Fatalf("urls[%d]=%q want %q", i, urls[i], want[i])
		}
	}
}

func TestChecksumSurvivesRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "asset")
	if err := os.WriteFile(path, []byte("binary-payload"), 0o644); err != nil {
		t.Fatal(err)
	}
	digest, err := SHA256File(path)
	if err != nil {
		t.Fatal(err)
	}
	again, err := SHA256File(path)
	if err != nil {
		t.Fatal(err)
	}
	if digest != again || len(digest) != 64 {
		t.Fatalf("digest=%q again=%q", digest, again)
	}
	other := filepath.Join(dir, "asset2")
	if err := os.WriteFile(other, []byte("other-payload"), 0o644); err != nil {
		t.Fatal(err)
	}
	otherDigest, err := SHA256File(other)
	if err != nil {
		t.Fatal(err)
	}
	if otherDigest == digest {
		t.Fatal("different content must hash differently")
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

func TestDecideRefusesUnmanagedContexts(t *testing.T) {
	if policy := Decide("dev"); policy.ShouldCheck {
		t.Fatalf("dev build must not check: %#v", policy)
	}
	t.Setenv("OAR_NO_UPDATE", "1")
	if policy := Decide("v0.2.1"); policy.ShouldCheck || policy.Enabled {
		t.Fatalf("OAR_NO_UPDATE must disable checks: %#v", policy)
	}
	t.Setenv("OAR_NO_UPDATE", "")
	t.Setenv("OAR_UPDATE_POLICY", "off")
	if policy := Decide("v0.2.1"); policy.ShouldCheck {
		t.Fatalf("OAR_UPDATE_POLICY=off must disable checks: %#v", policy)
	}
	t.Setenv("OAR_UPDATE_POLICY", "")
	t.Setenv("CI", "true")
	if policy := Decide("v0.2.1"); policy.ShouldCheck {
		t.Fatalf("CI must not check: %#v", policy)
	}
}

func TestDecideRefusesForeignBinaryName(t *testing.T) {
	t.Setenv("CI", "")
	// The test binary is not named oar: nothing may be replaced, and the reason
	// must say why instead of silently doing nothing.
	policy := Decide("v0.2.1")
	if policy.ShouldCheck {
		t.Fatalf("foreign binary must not check: %#v", policy)
	}
	if policy.Version != "0.2.1" {
		t.Fatalf("version=%q", policy.Version)
	}
	if policy.Reason == "" {
		t.Fatal("a policy decision must explain itself")
	}
}

func TestStageAndApplyFromLocalRelease(t *testing.T) {
	client, err := systemDownloader()
	if err != nil {
		t.Skip("no system downloader:", err)
	}
	if client.name == "powershell" {
		t.Skip("powershell cannot read file:// URLs")
	}
	root := t.TempDir()
	const tag = "v9.9.9"
	dir := filepath.Join(root, tag)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	asset := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	payload := []byte("fake-binary-payload")
	assetPath := filepath.Join(dir, asset)
	if err := os.WriteFile(assetPath, payload, 0o644); err != nil {
		t.Fatal(err)
	}
	digest, err := SHA256File(assetPath)
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "checksums.txt"), []byte(digest+"  "+asset+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)

	base := "file:///" + strings.TrimPrefix(filepath.ToSlash(root), "/")
	if _, err := stageRelease(context.Background(), base, tag, []string{""}, io.Discard); err != nil {
		t.Fatalf("stageRelease: %v", err)
	}

	install := t.TempDir()
	exe := filepath.Join(install, "oar.exe")
	if err := os.WriteFile(exe, []byte("old-binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	applyPending(exe, "0.1.0", io.Discard)
	got, err := os.ReadFile(exe)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != string(payload) {
		t.Fatalf("installed payload=%q", got)
	}
}

func TestStageRejectsCorruptPayload(t *testing.T) {
	client, err := systemDownloader()
	if err != nil || client.name == "powershell" {
		t.Skip("no file:// capable downloader")
	}
	root := t.TempDir()
	const tag = "v9.9.8"
	dir := filepath.Join(root, tag)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	asset := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	if err := os.WriteFile(filepath.Join(dir, asset), []byte("tampered"), 0o644); err != nil {
		t.Fatal(err)
	}
	const bogus = "0000000000000000000000000000000000000000000000000000000000000000"
	if err := os.WriteFile(filepath.Join(dir, "checksums.txt"), []byte(bogus+"  "+asset+"\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cache := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", cache)
	t.Setenv("LOCALAPPDATA", cache)

	base := "file:///" + strings.TrimPrefix(filepath.ToSlash(root), "/")
	if _, err := stageRelease(context.Background(), base, tag, []string{""}, io.Discard); err == nil {
		t.Fatal("checksum mismatch must abort the stage")
	}
}

func TestApplyStagedIgnoresMissingPending(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("LOCALAPPDATA", t.TempDir())
	ApplyStaged("dev", io.Discard)
}

func TestReleaseURLAcceptsFlatLocalArtifactDirectory(t *testing.T) {
	root := t.TempDir()
	if err := os.WriteFile(filepath.Join(root, "checksums.txt"), []byte("hash\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got := releaseURL(root, "v9.9.9")
	if !strings.HasSuffix(got, "/") || strings.Contains(got, "v9.9.9/v9.9.9") {
		t.Fatalf("flat local root produced %q", got)
	}
	if !strings.HasPrefix(got, "file://") {
		t.Fatalf("local path must become file URL: %q", got)
	}
	nested := t.TempDir()
	got = releaseURL(nested, "v9.9.9")
	if !strings.HasSuffix(got, "/v9.9.9/") {
		t.Fatalf("tagged root should append version: %q", got)
	}
}

func TestLatestOverrideSupportsOfflineStaging(t *testing.T) {
	t.Setenv("OAR_UPDATE_LATEST", "v9.9.9")
	tag, err := LatestTag(context.Background(), DefaultRepo, []string{"off"})
	if err != nil {
		t.Fatal(err)
	}
	if tag != "v9.9.9" {
		t.Fatalf("tag=%q", tag)
	}
}

func TestAssetNameUsesHostTriple(t *testing.T) {
	name := AssetName("v0.2.1", runtime.GOOS, runtime.GOARCH)
	if name == "" || filepath.Base(name) != name {
		t.Fatalf("asset name=%q", name)
	}
}
