// Package update keeps an installed oar binary current.
//
// It deliberately does not link crypto/tls or net/http: HTTPS is delegated to
// curl, wget, or PowerShell, and the downloaded bytes are verified here with
// SHA-256. A self-contained TLS stack costs roughly 3.5 MB in every build, which
// is far more than an occasional background download is worth.
package update

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const (
	// DefaultRepo is the canonical release source.
	DefaultRepo = "neko233-com/OpenAgentRule"
	// CheckInterval is how long a successful check stays fresh.
	CheckInterval = 24 * time.Hour
	// RetryWindow throttles failed attempts.
	RetryWindow = 10 * time.Minute
	// HiddenStageCommand is the detached downloader entry point.
	HiddenStageCommand = "__update-stage"
)

// DefaultMirrors are probed concurrently; the fastest usable route is cached.
// The empty prefix is direct GitHub. Public proxies are availability routes,
// not independent trust anchors; SHA-256 still pins the published asset.
var DefaultMirrors = []string{
	"",
	"https://ghfast.top/",
	"https://ghproxy.net/",
	"https://gh-proxy.com/",
}

// ReleaseAPI is the canonical latest-release metadata endpoint.
const ReleaseAPI = "https://api.github.com/repos/" + DefaultRepo + "/releases/latest"

const RouteProbeTimeout = 2500 * time.Millisecond

// Options controls one upgrade or check.
type Options struct {
	Repo      string
	Mirrors   []string
	Version   string
	CheckOnly bool
	Force     bool
	JSON      bool
	// Base overrides the release download root; tests point it at a file tree.
	Base string
	Out  io.Writer
}

// Policy is the decision made before touching the network.
type Policy struct {
	Enabled     bool   `json:"enabled"`
	ShouldCheck bool   `json:"should_check"`
	Reason      string `json:"reason"`
	Version     string `json:"version"`
}

// CheckResult is what `oar upgrade --check --json` reports.
type CheckResult struct {
	Current   string `json:"current"`
	Latest    string `json:"latest"`
	Available bool   `json:"update_available"`
	Reason    string `json:"reason"`
}

// ErrUpToDate means the running version is already current.
var ErrUpToDate = errors.New("already up to date")

// ErrNoDownloader means no supported system downloader is installed.
var ErrNoDownloader = errors.New("no downloader found: install curl or wget, then run `oar upgrade`")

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

// Compare orders two semver-like versions.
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

// IsNewer reports whether latest is ahead of current. Dev builds never upgrade.
func IsNewer(latest, current string) bool {
	current = NormalizeVersion(current)
	if current == "" || current == "dev" {
		return false
	}
	return Compare(latest, current) > 0
}

// AssetName is the raw binary published alongside the release archives.
// Shipping the binary itself keeps zip/tar/gzip out of this package.
func AssetName(version, goos, goarch string) string {
	name := fmt.Sprintf("oar_%s_%s_%s", strings.TrimSpace(version), goos, goarch)
	if goos == "windows" {
		name += ".exe"
	}
	return name
}

// ChecksumFor finds the SHA-256 entry for an asset in checksums.txt.
func ChecksumFor(checksums, asset string) (string, error) {
	for _, line := range strings.Split(checksums, "\n") {
		fields := strings.Fields(strings.TrimSpace(line))
		if len(fields) != 2 {
			continue
		}
		if filepath.Base(strings.TrimPrefix(fields[1], "*")) == asset {
			return strings.ToLower(fields[0]), nil
		}
	}
	return "", fmt.Errorf("no checksum entry for %s", asset)
}

// Decide reports whether this invocation should look for an update, and why.
// The reason is stable text so an agent can decide whether to act.
func Decide(version string) Policy {
	policy := Policy{Version: NormalizeVersion(version)}
	if os.Getenv("OAR_NO_UPDATE") == "1" || strings.EqualFold(os.Getenv("OAR_UPDATE_POLICY"), "off") {
		policy.Reason = "disabled by OAR_NO_UPDATE/OAR_UPDATE_POLICY"
		return policy
	}
	policy.Enabled = true
	if os.Getenv("CI") != "" {
		policy.Reason = "ci environment"
		return policy
	}
	if policy.Version == "" || policy.Version == "dev" {
		policy.Reason = "development build"
		return policy
	}
	if _, ok := managedBinary(); !ok {
		policy.Reason = "binary is not named oar"
		return policy
	}
	if !stale() {
		policy.Reason = "checked within 24h"
		return policy
	}
	if attemptedRecently() {
		policy.Reason = "retry window"
		return policy
	}
	policy.ShouldCheck = true
	policy.Reason = "due"
	return policy
}

// Begin starts the detached stager when the policy says a check is due.
func Begin(opts Options) {
	if !Decide(opts.Version).ShouldCheck {
		return
	}
	exe, ok := managedBinary()
	if !ok {
		return
	}
	removeStaleBackups(exe)
	markAttempt()
	_ = spawnStager(exe)
}

// RunStage is the body of the detached stager. Errors are silent: the parent
// has exited and only the staged result matters.
func RunStage(version string) {
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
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

// ApplyStaged installs a previously staged release without any download.
func ApplyStaged(current string, out io.Writer) {
	exe, ok := managedBinary()
	if !ok {
		return
	}
	applyPending(exe, current, discardOr(out))
}

// Run performs one explicit upgrade: resolve, download, verify, replace.
func Run(ctx context.Context, opts Options) error {
	repo := opts.Repo
	if repo == "" {
		repo = RepoFromEnv()
	}
	mirrors := opts.Mirrors
	if len(mirrors) == 0 {
		mirrors = MirrorsFromEnv()
	}
	out := discardOr(opts.Out)
	current := opts.Version
	if current == "" {
		current = "dev"
	}

	latest, err := LatestTag(ctx, repo, mirrors)
	if err != nil {
		return err
	}
	if opts.CheckOnly {
		result := CheckResult{
			Current:   NormalizeVersion(current),
			Latest:    NormalizeVersion(latest),
			Available: IsNewer(latest, current),
			Reason:    "manual",
		}
		if opts.JSON {
			payload, err := json.MarshalIndent(result, "", "  ")
			if err != nil {
				return err
			}
			fmt.Fprintln(out, string(payload))
			return nil
		}
		if result.Available {
			fmt.Fprintf(out, "update available: %s -> %s\n", result.Current, result.Latest)
		} else {
			fmt.Fprintf(out, "oar %s is up to date (latest %s)\n", result.Current, result.Latest)
		}
		return nil
	}
	if !opts.Force && !IsNewer(latest, current) {
		if NormalizeVersion(current) == "dev" {
			fmt.Fprintf(out, "dev build (latest release %s); run `oar upgrade --force` to install it\n", NormalizeVersion(latest))
			return nil
		}
		fmt.Fprintf(out, "oar %s is up to date (latest %s)\n", NormalizeVersion(current), NormalizeVersion(latest))
		return nil
	}

	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	item, err := stageRelease(ctx, releaseBase(opts.Base, repo), latest, mirrors, out)
	if err != nil {
		return err
	}
	if err := install(item, exe); err != nil {
		return err
	}
	fmt.Fprintf(out, "updated oar %s -> %s (applies on next run)\n", NormalizeVersion(current), item.Version)
	return nil
}

// Stage downloads and verifies a release into the cache without replacing the
// installed binary.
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
	_, err = stageRelease(ctx, releaseBase(opts.Base, repo), latest, mirrors, discardOr(opts.Out))
	return err
}

// releaseBase is the tag-less root holding one directory per release.
func releaseBase(base, repo string) string {
	if base == "" {
		base = strings.TrimSpace(os.Getenv("OAR_UPDATE_BASE"))
	}
	if base == "" {
		return fmt.Sprintf("https://github.com/%s/releases/download", repo)
	}
	return strings.TrimSuffix(base, "/")
}

// releaseURL joins a tag-less release root and a tag. Local filesystem roots
// may be passed as plain paths or file:// URLs.
func releaseURL(root, tag string) string {
	root = strings.TrimSuffix(root, "/")
	if strings.HasPrefix(root, "file://") {
		return root + "/" + tag + "/"
	}
	if info, err := os.Stat(root); err == nil && info.IsDir() {
		if _, err := os.Stat(filepath.Join(root, "checksums.txt")); err == nil {
			return pathToFileURL(root) + "/"
		}
	}
	return root + "/" + tag + "/"
}

func pathToFileURL(path string) string {
	absolute, err := filepath.Abs(path)
	if err != nil {
		absolute = path
	}
	slash := filepath.ToSlash(absolute)
	if !strings.HasPrefix(slash, "/") {
		slash = "/" + slash
	}
	return "file://" + slash
}

type staged struct {
	Version  string `json:"version"`
	Asset    string `json:"asset"`
	Path     string `json:"path"`
	Checksum string `json:"checksum"`
}

func stageRelease(ctx context.Context, baseRoot, tag string, mirrors []string, out io.Writer) (staged, error) {
	version := NormalizeVersion(tag)
	asset := AssetName(tag, runtime.GOOS, runtime.GOARCH)
	base := releaseURL(baseRoot, tag)
	dir, err := cacheDir()
	if err != nil {
		return staged{}, err
	}
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return staged{}, err
	}

	checksums, err := fetchFirst(ctx, mirrors, base+"checksums.txt")
	if err != nil {
		return staged{}, fmt.Errorf("download checksums.txt: %w", err)
	}
	expected, err := ChecksumFor(checksums, asset)
	if err != nil {
		return staged{}, err
	}
	target := filepath.Join(dir, asset)
	if err := downloadFirst(ctx, mirrors, base+asset, target); err != nil {
		return staged{}, fmt.Errorf("download %s: %w", asset, err)
	}
	actual, err := SHA256File(target)
	if err != nil {
		return staged{}, err
	}
	if actual != expected {
		_ = os.Remove(target)
		return staged{}, fmt.Errorf("checksum mismatch for %s: expected %s, got %s", asset, expected, actual)
	}
	item := staged{Version: version, Asset: asset, Path: target, Checksum: expected}
	payload, err := json.Marshal(item)
	if err != nil {
		return staged{}, err
	}
	path, err := pendingPath()
	if err != nil {
		return staged{}, err
	}
	temp := path + ".tmp"
	if err := os.WriteFile(temp, payload, 0o644); err != nil {
		return staged{}, err
	}
	if err := os.Rename(temp, path); err != nil {
		return staged{}, err
	}
	fmt.Fprintf(out, "staged oar %s\n", version)
	return item, nil
}

func applyPending(exe, current string, out io.Writer) {
	path, err := pendingPath()
	if err != nil {
		return
	}
	raw, err := os.ReadFile(path)
	if err != nil {
		return
	}
	var item staged
	if err := json.Unmarshal(raw, &item); err != nil {
		_ = os.Remove(path)
		return
	}
	if !IsNewer(item.Version, current) {
		_ = os.Remove(path)
		_ = os.Remove(item.Path)
		return
	}
	if err := install(item, exe); err != nil {
		return
	}
	fmt.Fprintf(out, "updated oar %s -> %s (in effect on the next run)\n", NormalizeVersion(current), item.Version)
}

// install verifies the staged binary once more, then swaps it into place.
func install(item staged, exe string) error {
	actual, err := SHA256File(item.Path)
	if err != nil {
		return err
	}
	if actual != item.Checksum {
		return fmt.Errorf("staged binary no longer matches its checksum")
	}
	if err := ReplaceExecutable(item.Path, exe); err != nil {
		return err
	}
	_ = os.Remove(item.Path)
	if path, err := pendingPath(); err == nil {
		_ = os.Remove(path)
	}
	return nil
}

// managedBinary reports the executable that may be replaced automatically.
func managedBinary() (string, bool) {
	exe, err := os.Executable()
	if err != nil {
		return "", false
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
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
	Route       string    `json:"route,omitempty"`
	RouteAt     time.Time `json:"route_at,omitempty"`
}

func cacheDir() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "oar"), nil
}

func statePath() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "update-state.json"), nil
}

func pendingPath() (string, error) {
	dir, err := cacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "pending.json"), nil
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
	return time.Since(readState().CheckedAt) >= CheckInterval
}

func attemptedRecently() bool {
	current := readState()
	return !current.AttemptedAt.IsZero() && time.Since(current.AttemptedAt) < RetryWindow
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

// LatestTag resolves the newest release tag through the API, then the release
// page; both go through the system downloader.
func LatestTag(ctx context.Context, repo string, mirrors []string) (string, error) {
	if override := strings.TrimSpace(os.Getenv("OAR_UPDATE_LATEST")); regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+([.-][A-Za-z0-9.-]+)?$`).MatchString(override) {
		return override, nil
	}
	if tag, err := tagFromAPI(ctx, repo); err == nil && tag != "" {
		return tag, nil
	}
	var lastErr error
	for _, prefix := range mirrors {
		url := prefix + "https://github.com/" + repo + "/releases/latest"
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

func tagFromAPI(ctx context.Context, repo string) (string, error) {
	url := "https://api.github.com/repos/" + repo + "/releases/latest"
	body, err := fetchText(ctx, url)
	if err != nil {
		return "", err
	}
	var payload struct {
		TagName string `json:"tag_name"`
	}
	if err := json.Unmarshal([]byte(body), &payload); err != nil {
		return "", err
	}
	return payload.TagName, nil
}

var releaseTagPattern = regexp.MustCompile(`/releases/tag/([A-Za-z0-9._+-]+)`)

func tagFromPage(ctx context.Context, url string) (string, error) {
	body, err := fetchText(ctx, url)
	if err != nil {
		return "", err
	}
	if match := releaseTagPattern.FindStringSubmatch(body); len(match) == 2 {
		return match[1], nil
	}
	return "", fmt.Errorf("no release tag on %s", url)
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
