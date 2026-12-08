// Package update implements oar's self-update path: release discovery, mirror
// racing, checksum verification, and in-place binary replacement.
//
// The check is deliberately cheap and bounded: at most one network round per
// CheckInterval, skipped in CI, and silent on failure. A successful update is
// applied to disk and takes effect on the next invocation.
package update

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	// DefaultRepo is the canonical release source.
	DefaultRepo = "neko233-com/OpenAgentRule"
	// CheckInterval is how often an automatic check may run.
	CheckInterval = 24 * time.Hour

	apiTimeout   = 2500 * time.Millisecond
	probeTimeout = 1500 * time.Millisecond
	fileTimeout  = 2 * time.Minute
)

// DefaultMirrors are tried in latency order. The empty prefix is direct GitHub.
var DefaultMirrors = []string{
	"",
	"https://ghfast.top/",
	"https://ghproxy.net/",
	"https://gh-proxy.com/",
}

// Options controls one upgrade run.
type Options struct {
	Repo     string
	Mirrors  []string
	Version  string
	CheckOnly bool
	Force    bool
	Out      io.Writer
}

// MirrorsFromEnv resolves the mirror list, honouring OAR_UPDATE_MIRRORS.
func MirrorsFromEnv() []string {
	raw := strings.TrimSpace(os.Getenv("OAR_UPDATE_MIRRORS"))
	if raw == "" {
		return append([]string(nil), DefaultMirrors...)
	}
	if raw == "off" || raw == "-" {
		return []string{""}
	}
	parts := strings.Split(raw, ",")
	mirrors := make([]string, 0, len(parts))
	for _, part := range parts {
		mirror := strings.TrimSpace(part)
		if mirror == "" {
			continue
		}
		if !strings.HasSuffix(mirror, "/") {
			mirror += "/"
		}
		mirrors = append(mirrors, mirror)
	}
	if len(mirrors) == 0 {
		return []string{""}
	}
	return mirrors
}

// RepoFromEnv resolves the release repository, honouring OAR_UPDATE_REPO.
func RepoFromEnv() string {
	if repo := strings.TrimSpace(os.Getenv("OAR_UPDATE_REPO")); repo != "" {
		return repo
	}
	return DefaultRepo
}

// NormalizeVersion strips decoration so v0.2.1 and 0.2.1 compare equal.
func NormalizeVersion(version string) string {
	return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(version), "v"))
}

// Compare orders two semver-like versions: -1 when a < b, 0 when equal, 1 when a > b.
func Compare(a, b string) int {
	ac, apre := splitVersion(a)
	bc, bpre := splitVersion(b)
	longest := len(ac)
	if len(bc) > longest {
		longest = len(bc)
	}
	for i := 0; i < longest; i++ {
		av, bv := 0, 0
		if i < len(ac) {
			av = ac[i]
		}
		if i < len(bc) {
			bv = bc[i]
		}
		if av != bv {
			if av < bv {
				return -1
			}
			return 1
		}
	}
	switch {
	case apre == bpre:
		return 0
	case apre == "":
		return 1
	case bpre == "":
		return -1
	case apre < bpre:
		return -1
	default:
		return 1
	}
}

func splitVersion(version string) ([]int, string) {
	normalized := NormalizeVersion(version)
	core, pre := normalized, ""
	if idx := strings.IndexAny(core, "-+"); idx >= 0 {
		pre = core[idx+1:]
		core = core[:idx]
	}
	parts := strings.Split(core, ".")
	numbers := make([]int, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.Atoi(part)
		if err != nil {
			numbers = append(numbers, 0)
			continue
		}
		numbers = append(numbers, value)
	}
	return numbers, pre
}

// IsNewer reports whether latest is a release ahead of current. Unknown local
// versions (dev builds) are never upgraded automatically.
func IsNewer(latest, current string) bool {
	current = NormalizeVersion(current)
	if current == "" || current == "dev" {
		return false
	}
	return Compare(latest, current) > 0
}

// AssetName is the release archive name produced by the release workflow. The
// tag keeps its leading v because the workflow names archives from GITHUB_REF_NAME.
func AssetName(version, goos, goarch string) string {
	ext := ".tar.gz"
	if goos == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("oar_%s_%s_%s%s", strings.TrimSpace(version), goos, goarch, ext)
}

// ChecksumFor finds the SHA-256 entry for an asset in checksums.txt.
func ChecksumFor(checksums, asset string) (string, error) {
	for _, line := range strings.Split(checksums, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) != 2 {
			continue
		}
		name := strings.TrimPrefix(fields[1], "*")
		if filepath.Base(name) == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("no checksum entry for %s", asset)
}

// Run performs one explicit upgrade: discover, download, verify, replace.
func Run(ctx context.Context, opts Options) error {
	repo := opts.Repo
	if repo == "" {
		repo = RepoFromEnv()
	}
	mirrors := opts.Mirrors
	if len(mirrors) == 0 {
		mirrors = MirrorsFromEnv()
	}
	out := opts.Out
	if out == nil {
		out = io.Discard
	}
	current := opts.Version
	if current == "" {
		current = "dev"
	}

	latest, err := LatestTag(ctx, repo, mirrors)
	if err != nil {
		return err
	}
	if !opts.Force && !IsNewer(latest, current) {
		if NormalizeVersion(current) == "dev" {
			fmt.Fprintf(out, "dev build (latest release %s); run `oar upgrade --force` to install it\n", NormalizeVersion(latest))
			return nil
		}
		fmt.Fprintf(out, "oar %s is up to date (latest %s)\n", NormalizeVersion(current), NormalizeVersion(latest))
		return nil
	}
	if opts.CheckOnly {
		fmt.Fprintf(out, "update available: %s -> %s\n", NormalizeVersion(current), NormalizeVersion(latest))
		return nil
	}

	version := NormalizeVersion(latest)
	tempDir, err := os.MkdirTemp("", "oar-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tempDir)
	archivePath, _, err := downloadVerified(ctx, repo, latest, mirrors, tempDir)
	if err != nil {
		return err
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return err
	}
	binary, err := ExtractBinary(archivePath, filepath.Base(exe), tempDir)
	if err != nil {
		return err
	}
	if err := ReplaceExecutable(binary, exe); err != nil {
		return err
	}
	fmt.Fprintf(out, "updated oar %s -> %s (applies on next run)\n", NormalizeVersion(current), version)
	return nil
}

// downloadVerified resolves the asset for tag, races mirrors, and returns the
// archive path plus the published SHA-256 after a successful match.
func downloadVerified(ctx context.Context, repo, tag string, mirrors []string, dir string) (string, string, error) {
	asset := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	base := fmt.Sprintf("https://github.com/%s/releases/download/%s/", repo, tag)

	ordered := RankMirrors(ctx, mirrors, base+"checksums.txt")
	checksums, err := FetchText(ctx, prefixAll(ordered, base+"checksums.txt"))
	if err != nil {
		return "", "", fmt.Errorf("download checksums.txt: %w", err)
	}
	expected, err := ChecksumFor(checksums, asset)
	if err != nil {
		return "", "", err
	}
	archivePath := filepath.Join(dir, asset)
	if err := Download(ctx, prefixAll(ordered, base+asset), archivePath); err != nil {
		return "", "", fmt.Errorf("download %s: %w", asset, err)
	}
	actual, err := SHA256File(archivePath)
	if err != nil {
		return "", "", err
	}
	if actual != expected {
		return "", "", fmt.Errorf("checksum mismatch for %s: expected %s, got %s", asset, expected, actual)
	}
	return archivePath, expected, nil
}

// ErrUpToDate means the running version is already current.
var ErrUpToDate = errors.New("already up to date")

// HiddenStageCommand is the internal entry point that performs a background
// download in a detached process, so a short-lived command never waits for it.
const HiddenStageCommand = "__update-stage"

// Begin starts a detached staging process when a check is due. It returns
// immediately: the download happens in the background and the next invocation
// installs whatever is already staged.
func Begin(opts Options) {
	exe, ok := autoTarget(opts.Version)
	if !ok {
		return
	}
	removeStaleBackups(exe)
	if !stale() || attemptedRecently() {
		return
	}
	markAttempt()
	_ = spawnStager(exe)
}

// RunStage is the body of the detached stager. It never reports errors: the
// parent has already exited and only the cached result matters.
func RunStage(version string) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Minute)
	defer cancel()
	err := Stage(ctx, Options{
		Repo:    RepoFromEnv(),
		Mirrors: MirrorsFromEnv(),
		Version: version,
	})
	switch {
	case err == nil, errors.Is(err, ErrUpToDate):
		markChecked()
	}
}

// ApplyStaged installs a previously staged release without touching the
// network. This is the "next time you use it, it is already new" half of lazy
// updating and costs nothing when nothing is staged.
func ApplyStaged(current string, out io.Writer) {
	exe, ok := autoTarget(current)
	if !ok {
		return
	}
	applyPending(exe, current, discardOr(out))
}

type pending struct {
	Version  string `json:"version"`
	Asset    string `json:"asset"`
	Archive  string `json:"archive"`
	Checksum string `json:"checksum"`
}

func cacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "oar"), nil
}

func pendingPath() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pending.json"), nil
}

// Stage downloads and verifies the newest release into the cache without
// touching the installed binary.
func Stage(ctx context.Context, opts Options) error {
	repo := opts.Repo
	if repo == "" {
		repo = RepoFromEnv()
	}
	mirrors := opts.Mirrors
	if len(mirrors) == 0 {
		mirrors = MirrorsFromEnv()
	}
	current := opts.Version
	if current == "" {
		current = "dev"
	}
	latest, err := LatestTag(ctx, repo, mirrors)
	if err != nil {
		return err
	}
	if !IsNewer(latest, current) {
		return ErrUpToDate
	}
	dir, err := cacheDir()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	archivePath, checksum, err := downloadVerified(ctx, repo, latest, mirrors, dir)
	if err != nil {
		return err
	}
	payload, err := json.Marshal(pending{
		Version:  NormalizeVersion(latest),
		Asset:    filepath.Base(archivePath),
		Archive:  archivePath,
		Checksum: checksum,
	})
	if err != nil {
		return err
	}
	path, err := pendingPath()
	if err != nil {
		return err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, payload, 0o644); err != nil {
		return err
	}
	return os.Rename(temp, path)
}

func applyPending(exe, current string, out io.Writer) bool {
	path, err := pendingPath()
	if err != nil {
		return false
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return false
	}
	var staged pending
	if err := json.Unmarshal(raw, &staged); err != nil {
		_ = os.Remove(path)
		return false
	}
	defer func() {
		_ = os.Remove(path)
		_ = os.Remove(staged.Archive)
	}()
	if !IsNewer(staged.Version, current) {
		return false
	}
	actual, err := SHA256File(staged.Archive)
	if err != nil || actual != staged.Checksum {
		return false
	}
	tempDir, err := os.MkdirTemp("", "oar-apply-")
	if err != nil {
		return false
	}
	defer os.RemoveAll(tempDir)
	binary, err := ExtractBinary(staged.Archive, filepath.Base(exe), tempDir)
	if err != nil {
		return false
	}
	if err := ReplaceExecutable(binary, exe); err != nil {
		return false
	}
	fmt.Fprintf(out, "updated oar %s -> %s (in effect on the next run)\n", NormalizeVersion(current), staged.Version)
	return true
}

// autoTarget reports the executable that may be replaced automatically, and
// refuses CI runs, dev builds, and binaries that are not oar.
func autoTarget(version string) (string, bool) {
	if os.Getenv("OAR_NO_UPDATE") == "1" || os.Getenv("CI") != "" {
		return "", false
	}
	if v := NormalizeVersion(version); v == "" || v == "dev" {
		return "", false
	}
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	exe, err = filepath.EvalSymlinks(exe)
	if err != nil {
		return "", false
	}
	base := strings.ToLower(filepath.Base(exe))
	if base != "oar" && base != "oar.exe" {
		return "", false
	}
	return exe, true
}

func discardOr(w io.Writer) io.Writer {
	if w == nil {
		return io.Discard
	}
	return w
}

type state struct {
	CheckedAt   time.Time `json:"checked_at"`
	AttemptedAt time.Time `json:"attempted_at"`
	Latest      string    `json:"latest,omitempty"`
}

func statePath() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "update-state.json"), nil
}

func readState() state {
	path, err := statePath()
	if err != nil {
		return state{}
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return state{}
	}
	var current state
	if err := json.Unmarshal(raw, &current); err != nil {
		return state{}
	}
	return current
}

func stale() bool {
	current := readState()
	return time.Since(current.CheckedAt) >= CheckInterval
}

// attemptedRecently throttles retries after a failed or interrupted check, so a
// broken network costs one attempt per window instead of one per command.
func attemptedRecently() bool {
	current := readState()
	return !current.AttemptedAt.IsZero() && time.Since(current.AttemptedAt) < 10*time.Minute
}

func markAttempt() {
	current := readState()
	current.AttemptedAt = time.Now().UTC()
	writeState(current)
}

func markChecked() {
	current := readState()
	current.CheckedAt = time.Now().UTC()
	current.AttemptedAt = current.CheckedAt
	writeState(current)
}

func writeState(current state) {
	path, err := statePath()
	if err != nil {
		return
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return
	}
	payload, err := json.Marshal(current)
	if err != nil {
		return
	}
	_ = os.WriteFile(path, payload, 0o644)
}

// LatestTag resolves the newest release tag through the API, falling back to
// the /releases/latest redirect and finally the release page for networks where
// the API is rate limited or unreachable.
func LatestTag(ctx context.Context, repo string, mirrors []string) (string, error) {
	if tag, err := tagFromAPI(ctx, repo); err == nil && tag != "" {
		return tag, nil
	}
	var lastErr error
	for _, prefix := range mirrors {
		url := prefix + "https://github.com/" + repo + "/releases/latest"
		if tag, err := tagFromHead(ctx, url); err == nil && tag != "" {
			return tag, nil
		} else if err != nil {
			lastErr = err
		}
		if tag, err := tagFromPage(ctx, url); err == nil && tag != "" {
			return tag, nil
		} else if err != nil {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = errors.New("no release route available")
	}
	return "", fmt.Errorf("cannot resolve the latest oar release: %w", lastErr)
}

func tagFromHead(ctx context.Context, url string) (string, error) {
	client := &http.Client{
		Timeout:       apiTimeout,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "oar")
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	switch {
	case resp.StatusCode >= 300 && resp.StatusCode < 400:
		return tagFromReleaseURL(resp.Header.Get("Location")), nil
	case resp.StatusCode == http.StatusOK:
		return tagFromReleaseURL(resp.Request.URL.String()), nil
	}
	return "", fmt.Errorf("status %d for %s", resp.StatusCode, url)
}

var releaseTagPattern = regexp.MustCompile(`/releases/tag/([A-Za-z0-9._+-]+)`)

func tagFromPage(ctx context.Context, url string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "oar")
	resp, err := (&http.Client{Timeout: apiTimeout}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("status %d for %s", resp.StatusCode, url)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return "", err
	}
	if match := releaseTagPattern.FindSubmatch(body); len(match) == 2 {
		return string(match[1]), nil
	}
	return "", fmt.Errorf("no release tag on %s", url)
}

func tagFromAPI(ctx context.Context, repo string) (string, error) {
	url := "https://api.github.com/repos/" + repo + "/releases/latest"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("User-Agent", "oar")
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := (&http.Client{Timeout: apiTimeout}).Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github api status %d", resp.StatusCode)
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 1<<20)).Decode(&payload); err != nil {
		return "", err
	}
	return payload.TagName, nil
}

func tagFromReleaseURL(location string) string {
	idx := strings.LastIndex(location, "/tag/")
	if idx < 0 {
		return ""
	}
	return location[idx+len("/tag/"):]
}

// RankMirrors orders mirrors by probe latency, unsupported ones last.
func RankMirrors(ctx context.Context, mirrors []string, probeURL string) []string {
	type result struct {
		mirror  string
		latency time.Duration
		ok      bool
	}
	results := make([]result, len(mirrors))
	var wg sync.WaitGroup
	for i, mirror := range mirrors {
		wg.Add(1)
		go func(i int, mirror string) {
			defer wg.Done()
			results[i] = result{mirror: mirror, latency: probeTimeout}
			url := probeURL
			if mirror != "" {
				url = mirror + probeURL
			}
			start := time.Now()
			req, err := http.NewRequestWithContext(ctx, http.MethodHead, url, nil)
			if err != nil {
				return
			}
			req.Header.Set("User-Agent", "oar")
			resp, err := (&http.Client{Timeout: probeTimeout}).Do(req)
			if err != nil {
				return
			}
			resp.Body.Close()
			if resp.StatusCode >= 400 {
				return
			}
			results[i] = result{mirror: mirror, latency: time.Since(start), ok: true}
		}(i, mirror)
	}
	wg.Wait()
	sort.SliceStable(results, func(i, j int) bool {
		if results[i].ok != results[j].ok {
			return results[i].ok
		}
		return results[i].latency < results[j].latency
	})
	ordered := make([]string, 0, len(results))
	for _, item := range results {
		ordered = append(ordered, item.mirror)
	}
	return ordered
}

func prefixAll(mirrors []string, url string) []string {
	urls := make([]string, 0, len(mirrors))
	for _, mirror := range mirrors {
		urls = append(urls, mirror+url)
	}
	return urls
}

// FetchText downloads a small text file, trying each URL in order.
func FetchText(ctx context.Context, urls []string) (string, error) {
	var lastErr error
	for _, url := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "oar")
		resp, err := (&http.Client{Timeout: apiTimeout}).Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("status %d for %s", resp.StatusCode, url)
			continue
		}
		body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if err != nil {
			lastErr = err
			continue
		}
		return string(body), nil
	}
	if lastErr == nil {
		lastErr = errors.New("no download route available")
	}
	return "", lastErr
}

// Download writes the first reachable URL to dst.
func Download(ctx context.Context, urls []string, dst string) error {
	var lastErr error
	for _, url := range urls {
		req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
		if err != nil {
			lastErr = err
			continue
		}
		req.Header.Set("User-Agent", "oar")
		resp, err := (&http.Client{Timeout: fileTimeout}).Do(req)
		if err != nil {
			lastErr = err
			continue
		}
		if resp.StatusCode != http.StatusOK {
			resp.Body.Close()
			lastErr = fmt.Errorf("status %d for %s", resp.StatusCode, url)
			continue
		}
		file, err := os.Create(dst)
		if err != nil {
			resp.Body.Close()
			return err
		}
		_, copyErr := io.Copy(file, resp.Body)
		closeErr := file.Close()
		resp.Body.Close()
		if copyErr != nil {
			lastErr = copyErr
			continue
		}
		if closeErr != nil {
			return closeErr
		}
		return nil
	}
	if lastErr == nil {
		lastErr = errors.New("no download route available")
	}
	return lastErr
}

// SHA256File returns the lowercase hex digest of a file.
func SHA256File(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}
	return hex.EncodeToString(hash.Sum(nil)), nil
}

// ExtractBinary pulls the oar executable out of a release archive.
func ExtractBinary(archivePath, targetName, dstDir string) (string, error) {
	if strings.HasSuffix(strings.ToLower(archivePath), ".zip") {
		return extractZip(archivePath, targetName, dstDir)
	}
	return extractTarGz(archivePath, targetName, dstDir)
}

func extractZip(archivePath, targetName, dstDir string) (string, error) {
	reader, err := zip.OpenReader(archivePath)
	if err != nil {
		return "", err
	}
	defer reader.Close()
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() || filepath.Base(entry.Name) != targetName {
			continue
		}
		src, err := entry.Open()
		if err != nil {
			return "", err
		}
		dst := filepath.Join(dstDir, "oar.new")
		if err := writeExecutable(dst, src); err != nil {
			src.Close()
			return "", err
		}
		src.Close()
		return dst, nil
	}
	return "", fmt.Errorf("%s not found in %s", targetName, archivePath)
}

func extractTarGz(archivePath, targetName, dstDir string) (string, error) {
	file, err := os.Open(archivePath)
	if err != nil {
		return "", err
	}
	defer file.Close()
	gz, err := gzip.NewReader(file)
	if err != nil {
		return "", err
	}
	defer gz.Close()
	reader := tar.NewReader(gz)
	for {
		header, err := reader.Next()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return "", err
		}
		if header.Typeflag != tar.TypeReg || filepath.Base(header.Name) != targetName {
			continue
		}
		dst := filepath.Join(dstDir, "oar.new")
		if err := writeExecutable(dst, reader); err != nil {
			return "", err
		}
		return dst, nil
	}
	return "", fmt.Errorf("%s not found in %s", targetName, archivePath)
}

func writeExecutable(path string, src io.Reader) error {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(file, src); err != nil {
		file.Close()
		os.Remove(path)
		return err
	}
	if err := file.Close(); err != nil {
		os.Remove(path)
		return err
	}
	return os.Chmod(path, 0o755)
}

// ReplaceExecutable swaps a running binary on disk. Windows permits renaming a
// running image, so the old file is moved aside and removed on a later run.
func ReplaceExecutable(newPath, exePath string) error {
	if err := os.MkdirAll(filepath.Dir(exePath), 0o755); err != nil {
		return err
	}
	backup := exePath + ".old"
	_ = os.Remove(backup)
	if err := os.Rename(exePath, backup); err != nil {
		return err
	}
	if err := os.Rename(newPath, exePath); err != nil {
		_ = os.Rename(backup, exePath)
		return err
	}
	_ = os.Remove(backup)
	return nil
}

func removeStaleBackups(exePath string) {
	matches, err := filepath.Glob(exePath + ".old*")
	if err != nil {
		return
	}
	for _, match := range matches {
		_ = os.Remove(match)
	}
}
