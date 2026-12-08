package update

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"
)

// downloader is an external HTTPS client. oar ships no TLS stack of its own, so
// one of these has to exist on the host: curl is bundled with Windows 10+,
// macOS, and most Linux distributions; wget and PowerShell cover the rest.
type downloader struct {
	name string
	path string
}

func systemDownloader() (downloader, error) {
	for _, name := range []string{"curl", "wget"} {
		if path, err := exec.LookPath(name); err == nil {
			return downloader{name: name, path: path}, nil
		}
	}
	if runtime.GOOS == "windows" {
		for _, name := range []string{"powershell", "powershell.exe", "pwsh"} {
			if path, err := exec.LookPath(name); err == nil {
				return downloader{name: "powershell", path: path}, nil
			}
		}
	}
	return downloader{}, ErrNoDownloader
}

// Text returns the body of a URL as a string.
func (d downloader) Text(ctx context.Context, url string) (string, error) {
	var cmd *exec.Cmd
	switch d.name {
	case "curl":
		cmd = exec.CommandContext(ctx, d.path, "-fsSL", "--connect-timeout", "10", "--max-time", "60", url)
	case "wget":
		cmd = exec.CommandContext(ctx, d.path, "-q", "-O", "-", url)
	case "powershell":
		script := fmt.Sprintf(
			"$ProgressPreference='SilentlyContinue';"+
				"[Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12;"+
				"(New-Object Net.WebClient).DownloadString(%s)", psQuote(url))
		cmd = exec.CommandContext(ctx, d.path, "-NoProfile", "-NonInteractive", "-Command", script)
	default:
		return "", ErrNoDownloader
	}
	output, err := cmd.Output()
	if err != nil {
		return "", describeFailure(d.name, err)
	}
	return string(output), nil
}

// File downloads a URL to dst.
func (d downloader) File(ctx context.Context, url, dst string) error {
	_ = os.Remove(dst)
	var cmd *exec.Cmd
	switch d.name {
	case "curl":
		cmd = exec.CommandContext(ctx, d.path, "-fsSL", "--connect-timeout", "10", "--max-time", "600", "-o", dst, url)
	case "wget":
		cmd = exec.CommandContext(ctx, d.path, "-q", "-O", dst, url)
	case "powershell":
		script := fmt.Sprintf(
			"$ProgressPreference='SilentlyContinue';"+
				"[Net.ServicePointManager]::SecurityProtocol=[Net.SecurityProtocolType]::Tls12;"+
				"(New-Object Net.WebClient).DownloadFile(%s,%s)", psQuote(url), psQuote(dst))
		cmd = exec.CommandContext(ctx, d.path, "-NoProfile", "-NonInteractive", "-Command", script)
	default:
		return ErrNoDownloader
	}
	if output, err := cmd.CombinedOutput(); err != nil {
		_ = os.Remove(dst)
		return describeFailure(d.name, err, strings.TrimSpace(string(output)))
	}
	info, err := os.Stat(dst)
	if err != nil {
		return err
	}
	if info.Size() == 0 {
		_ = os.Remove(dst)
		return fmt.Errorf("%s wrote no data", d.name)
	}
	return nil
}

func describeFailure(name string, err error, detail ...string) error {
	message := strings.TrimSpace(strings.Join(detail, " "))
	if message == "" {
		message = err.Error()
	}
	if len(message) > 200 {
		message = message[:200]
	}
	return fmt.Errorf("%s failed: %s", name, message)
}

func psQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}

// fetchText tries the direct URL, then each mirror prefix, and returns the first
// successful body. GitHub API calls ignore mirrors; release files use them.
func fetchText(ctx context.Context, url string) (string, error) {
	client, err := systemDownloader()
	if err != nil {
		return "", err
	}
	return client.Text(ctx, url)
}

func fetchFirst(ctx context.Context, mirrors []string, url string) (string, error) {
	client, err := systemDownloader()
	if err != nil {
		return "", err
	}
	var lastErr error
	for _, candidate := range mirrorURLs(mirrors, url) {
		body, err := client.Text(ctx, candidate)
		if err == nil && strings.TrimSpace(body) != "" {
			return body, nil
		}
		if err != nil {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("empty response from %s", url)
	}
	return "", lastErr
}

func downloadFirst(ctx context.Context, mirrors []string, url, dst string) error {
	client, err := systemDownloader()
	if err != nil {
		return err
	}
	var lastErr error
	for _, candidate := range mirrorURLs(mirrors, url) {
		if err := client.File(ctx, candidate, dst); err == nil {
			return nil
		} else {
			lastErr = err
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no mirror could download %s", url)
	}
	return lastErr
}

func mirrorURLs(mirrors []string, url string) []string {
	if len(mirrors) == 0 {
		return []string{url}
	}
	urls := make([]string, 0, len(mirrors))
	for _, prefix := range mirrors {
		urls = append(urls, prefix+url)
	}
	return urls
}
