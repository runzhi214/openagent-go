package tool

import (
	"archive/zip"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"

	"github.com/chromedp/chromedp"
	"github.com/yusheng-g/openagent-go/version"
)

// Chrome-for-Testing (CfT) auto-download.
//
// On first use the browser tools need a Chrome binary. If no system Chrome is
// found at standard install paths, this module downloads a pinned
// Chrome-for-Testing build into the user cache dir and reuses it thereafter.
// This avoids requiring the operator to install Chrome manually on a
// headless server (the primary deployment target).

// cftVersionURL is the JSON endpoint listing the last-known-good
// Chrome-for-Testing versions per platform. Injected at build time via
// -ldflags -X (see build.sh).
var cftVersionURL string

const (
	// cftDownloadRetries bounds download attempts; a flaky mirror should
	// not kill the whole tool.
	cftDownloadRetries = 3

	cftMaxManifestBytes int64 = 1 << 20 // 1 MiB
	cftMaxDownloadBytes int64 = 1 << 30 // 1 GiB
	cftMaxExtractBytes  int64 = 2 << 30 // 2 GiB total uncompressed
	cftMaxLinkBytes     int64 = 4 << 10 // 4 KiB symlink target
	cftMaxExtractFiles        = 20_000
)

// cftCacheDirName is the subdirectory under the OS cache dir, named after
// the binary identity (version.Name) so different builds isolate their
// Chrome caches.
var cftCacheDirName = version.Name + string(filepath.Separator) + "chrome-for-testing"

// cftVersionResponse models the relevant slice of the last-known-good JSON.
type cftVersionResponse struct {
	Channels struct {
		Stable struct {
			Version   string `json:"version"`
			Downloads struct {
				Chrome []struct {
					Platform string `json:"platform"`
					URL      string `json:"url"`
				} `json:"chrome"`
			} `json:"downloads"`
		} `json:"stable"`
	} `json:"channels"`
}

// cftPlatform maps GOOS/GOARCH to the Chrome-for-Testing platform string.
// Returns "" for unsupported platforms.
func cftPlatform() string {
	switch runtime.GOOS + "/" + runtime.GOARCH {
	case "linux/amd64":
		return "linux64"
	case "darwin/arm64":
		return "mac-arm64"
	case "darwin/amd64":
		return "mac-x64"
	case "windows/amd64":
		return "win64"
	case "windows/386":
		return "win32"
	default:
	}
	return ""
}

// cftExecutableRelPath is the path inside the extracted CfT archive to the
// Chrome binary, relative to the archive root. The internal directory name
// varies by platform+arch (chrome-linux64, chrome-mac-arm64, chrome-mac-x64,
// chrome-win64).
func cftExecutableRelPath() string {
	switch runtime.GOOS {
	case "darwin":
		dir := "chrome-mac-arm64"
		if runtime.GOARCH == "amd64" {
			dir = "chrome-mac-x64"
		}
		return filepath.Join(dir, "Google Chrome for Testing.app", "Contents", "MacOS", "Google Chrome for Testing")
	case "linux":
		return filepath.Join("chrome-linux64", "chrome")
	case "windows":
		return filepath.Join("chrome-win64", "chrome.exe")
	default:
	}
	return "chrome"
}

// resolveChromePath returns the Chrome binary to use for chromedp.
//
// Resolution order:
//  1. CHROME_PATH env var (operator override).
//  2. System Chrome at standard install paths (no download needed).
//  3. Chrome-for-Testing downloaded into the cache dir.
//
// The CfT download runs at most once per process (guarded by
// cftResolveOnce); subsequent calls reuse the resolved path.
func resolveChromePath(ctx context.Context) (string, error) {
	// 1. Operator override.
	if p := strings.TrimSpace(os.Getenv("CHROME_PATH")); p != "" {
		if _, err := os.Stat(p); err == nil { // #nosec G703 -- CHROME_PATH is an operator-controlled override.
			return p, nil
		}
	}

	// 2. System Chrome.
	if p := findSystemChrome(); p != "" {
		return p, nil
	}

	// 3. CfT download (once per process).
	// Chrome-for-Testing only publishes linux64 (amd64), not linux/arm64 —
	// on arm64 we can't auto-download, so surface an actionable install
	// command. The error text is consumed by the agent (which can run the
	// shell tool to install), so it must contain a ready-to-run command,
	// not just a hint.
	if cftPlatform() == "" {
		return "", fmt.Errorf("no Chrome/Chromium binary found on %s/%s and auto-download is unsupported on this platform. Install Chromium then retry, e.g. run: sudo apt-get install -y chromium  (Debian/Ubuntu)  or  sudo dnf install -y chromium  (Fedora/RHEL). Alternatively set CHROME_PATH=/path/to/chromium",
			runtime.GOOS, runtime.GOARCH)
	}
	cftResolveOnce.Do(func() {
		cftResolvedPath, cftResolveErr = downloadChromeForTesting(ctx)
	})
	if cftResolveErr != nil {
		return "", fmt.Errorf("chrome not found and CfT download failed: %w. Install Chromium then retry, e.g. run: sudo apt-get install -y chromium  (Debian/Ubuntu)  or  sudo dnf install -y chromium  (Fedora/RHEL). Alternatively set CHROME_PATH=/path/to/chromium", cftResolveErr)
	}
	return cftResolvedPath, nil
}

var (
	cftResolveOnce  sync.Once
	cftResolvedPath string
	cftResolveErr   error
)

// findSystemChrome searches standard install paths for an existing Chrome or
// Chromium binary. Returns "" if none found.
func findSystemChrome() string {
	var candidates []string
	switch runtime.GOOS {
	case "linux":
		candidates = []string{
			"/usr/bin/google-chrome",
			"/usr/bin/google-chrome-stable",
			"/usr/bin/chromium",
			"/usr/bin/chromium-browser",
			"/snap/bin/chromium",
		}
	case "darwin":
		candidates = []string{
			"/Applications/Google Chrome.app/Contents/MacOS/Google Chrome",
			"/Applications/Chromium.app/Contents/MacOS/Chromium",
		}
	case "windows":
		candidates = []string{
			filepath.Join(os.Getenv("ProgramFiles"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("ProgramFiles(x86)"), "Google", "Chrome", "Application", "chrome.exe"),
			filepath.Join(os.Getenv("LocalAppData"), "Google", "Chrome", "Application", "chrome.exe"),
		}
	default:
	}
	for _, c := range candidates {
		if c == "" {
			continue
		}
		if info, err := os.Stat(c); err == nil && !info.IsDir() { // #nosec G703 -- c is from a fixed system path list.
			return c
		}
	}
	return ""
}

// downloadChromeForTesting fetches the last-known-good version JSON, downloads
// the platform zip, and extracts the Chrome binary into the cache dir. Returns
// the absolute path to the extracted binary.
func downloadChromeForTesting(ctx context.Context) (string, error) {
	platform := cftPlatform()
	if platform == "" {
		return "", fmt.Errorf("unsupported platform %s/%s for CfT download", runtime.GOOS, runtime.GOARCH)
	}

	// Fetch the version manifest.
	manifest, err := fetchCFTManifest(ctx)
	if err != nil {
		return "", err
	}

	// Find the download URL for this platform.
	var downloadURL, version string
	version = manifest.Channels.Stable.Version
	for _, d := range manifest.Channels.Stable.Downloads.Chrome {
		if d.Platform == platform {
			downloadURL = d.URL
			break
		}
	}
	if downloadURL == "" {
		return "", fmt.Errorf("no CfT download for platform %q (version %s)", platform, version)
	}

	// Cache dir: <os cache>/openagent/chrome-for-testing/<version>
	cacheDir, err := os.UserCacheDir()
	if err != nil {
		return "", fmt.Errorf("resolve cache dir: %w", err)
	}
	versionDir := filepath.Join(cacheDir, cftCacheDirName, version)
	execPath := filepath.Join(versionDir, cftExecutableRelPath())

	// Already downloaded? Reuse.
	if info, err := os.Stat(execPath); err == nil && !info.IsDir() {
		return execPath, nil
	}

	// Download + extract the zip.
	zipPath := filepath.Join(versionDir, "chrome.zip")
	if err := os.MkdirAll(versionDir, 0o700); err != nil {
		return "", fmt.Errorf("create cache dir: %w", err)
	}
	if err := downloadWithRetries(ctx, downloadURL, zipPath); err != nil {
		return "", fmt.Errorf("download CfT zip: %w", err)
	}
	if err := extractZipSafe(zipPath, versionDir); err != nil {
		return "", fmt.Errorf("extract CfT zip: %w", err)
	}
	// Clean up the zip; the extracted tree is the cache.
	cleanupRemove(zipPath)

	// macOS / Linux: ensure the binary is executable.
	if runtime.GOOS != "windows" {
		if err := os.Chmod(execPath, 0o755); err != nil {
			return "", fmt.Errorf("chmod chrome binary: %w", err)
		}
	}

	if _, err := os.Stat(execPath); err != nil {
		return "", fmt.Errorf("chrome binary not found after extraction at %s: %w", execPath, err)
	}
	return execPath, nil
}

// fetchCFTManifest GETs the last-known-good-versions JSON.
func fetchCFTManifest(ctx context.Context) (*cftVersionResponse, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cftVersionURL, nil)
	if err != nil {
		return nil, err
	}
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch CfT manifest: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("CfT manifest HTTP %d", resp.StatusCode)
	}
	var m cftVersionResponse
	if err := json.NewDecoder(io.LimitReader(resp.Body, cftMaxManifestBytes+1)).Decode(&m); err != nil {
		return nil, fmt.Errorf("decode CfT manifest: %w", err)
	}
	if m.Channels.Stable.Version == "" {
		return nil, fmt.Errorf("CfT manifest has no stable version")
	}
	return &m, nil
}

// downloadWithRetries downloads url to destPath with up to cftDownloadRetries
// attempts. Each attempt streams to a temp file then renames, so a partial
// download never leaves a corrupt destPath.
func downloadWithRetries(ctx context.Context, url, destPath string) error {
	var lastErr error
	for attempt := 0; attempt < cftDownloadRetries; attempt++ {
		if attempt > 0 {
			timer := time.NewTimer(time.Duration(1<<attempt) * time.Second)
			select {
			case <-timer.C:
			case <-ctx.Done():
				timer.Stop()
				return ctx.Err()
			}
		}
		if err := downloadFile(ctx, url, destPath); err != nil {
			lastErr = err
			continue
		}
		return nil
	}
	return lastErr
}

// downloadFile streams url to destPath via a temp file + atomic rename.
func downloadFile(ctx context.Context, url, destPath string) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	client := &http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	if resp.ContentLength > cftMaxDownloadBytes {
		return fmt.Errorf("download exceeds %d byte limit", cftMaxDownloadBytes)
	}

	tmpPath := destPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return err
	}
	if _, err := copyLimited(f, resp.Body, cftMaxDownloadBytes); err != nil {
		cleanupClose(f)
		cleanupRemove(tmpPath)
		return err
	}
	if err := f.Close(); err != nil {
		cleanupRemove(tmpPath)
		return err
	}
	return os.Rename(tmpPath, destPath)
}

// copyLimited copies at most limit bytes from src to dst and errors when the
// source produces more than limit bytes.
func copyLimited(dst io.Writer, src io.Reader, limit int64) (int64, error) {
	n, err := io.Copy(dst, io.LimitReader(src, limit+1))
	if err != nil {
		return n, err
	}
	if n > limit {
		return n, fmt.Errorf("copy exceeds %d byte limit", limit)
	}
	return n, nil
}

// safeZipEntryPath joins a zip entry name under destAbs and rejects names
// that would escape it (including absolute paths and ".." segments).
func safeZipEntryPath(destAbs, name string) (string, error) {
	if name == "" {
		return "", fmt.Errorf("zip entry has empty name")
	}
	native := filepath.FromSlash(name)
	if filepath.IsAbs(native) {
		return "", fmt.Errorf("zip entry %q is absolute", name)
	}
	target := filepath.Join(destAbs, native)
	rel, err := filepath.Rel(destAbs, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("zip-slip: entry %q escapes destination", name)
	}
	return target, nil
}

// extractZipSafe extracts a zip into dest, rejecting entries whose path
// escapes dest (zip-slip protection), special files, unsafe symlinks, and
// archives that exceed the file-count or decompressed-size limits.
func extractZipSafe(zipPath, dest string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	destAbs, err := filepath.Abs(dest)
	if err != nil {
		return err
	}
	if len(r.File) > cftMaxExtractFiles {
		return fmt.Errorf("zip contains too many entries: %d > %d", len(r.File), cftMaxExtractFiles)
	}

	var total int64
	for _, f := range r.File {
		target, err := safeZipEntryPath(destAbs, f.Name)
		if err != nil {
			return err
		}
		mode := f.Mode()

		if mode.IsDir() {
			if err := os.MkdirAll(target, 0o700); err != nil {
				return err
			}
			continue
		}
		if !mode.IsRegular() && mode&os.ModeSymlink == 0 {
			return fmt.Errorf("zip entry %q has unsupported file type %s", f.Name, mode.Type())
		}
		if f.UncompressedSize64 > uint64(cftMaxExtractBytes) {
			return fmt.Errorf("zip entry %q exceeds %d byte limit", f.Name, cftMaxExtractBytes)
		}
		if total+int64(f.UncompressedSize64) > cftMaxExtractBytes {
			return fmt.Errorf("zip exceeds %d byte total decompressed limit", cftMaxExtractBytes)
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o700); err != nil {
			return err
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		if mode&os.ModeSymlink != 0 {
			linkPath, err := io.ReadAll(io.LimitReader(rc, cftMaxLinkBytes+1))
			cleanupClose(rc)
			if err != nil {
				return err
			}
			if int64(len(linkPath)) > cftMaxLinkBytes {
				return fmt.Errorf("zip symlink %q target exceeds %d byte limit", f.Name, cftMaxLinkBytes)
			}
			linkTarget := string(linkPath)
			if filepath.IsAbs(linkTarget) {
				return fmt.Errorf("zip symlink %q has absolute target", f.Name)
			}
			resolved := filepath.Join(filepath.Dir(target), linkTarget)
			rel, err := filepath.Rel(destAbs, resolved)
			if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
				return fmt.Errorf("zip-slip: symlink %q escapes destination", f.Name)
			}
			cleanupRemove(target)
			if err := os.Symlink(linkTarget, target); err != nil {
				return fmt.Errorf("create symlink %q: %w", f.Name, err)
			}
			continue
		}

		// Strip group/other bits and any setuid/setgid; preserve execute bit
		// only as owner-execute.
		perm := os.FileMode(0o600)
		if mode.Perm()&0o111 != 0 {
			perm = 0o700
		}
		out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, perm)
		if err != nil {
			cleanupClose(rc)
			return err
		}
		n, copyErr := copyLimited(out, rc, cftMaxExtractBytes-total)
		closeErr := out.Close()
		cleanupClose(rc)
		if copyErr != nil {
			cleanupRemove(target)
			return copyErr
		}
		if closeErr != nil {
			cleanupRemove(target)
			return closeErr
		}
		total += n
	}
	return nil
}

// chromeAllocatorOptions builds the chromedp exec-allocator options for the
// resolved Chrome binary, tuned for a headless server. Shared by the one-shot
// browser tools and the persistent browser_use session manager.
//
// headless="new" uses Chrome's new headless mode (full rendering, not the
// legacy --headless=old shell). no-sandbox is required when running as root
// (typical in containers). disable-dev-shm-usage prevents /dev/shm exhaustion
// in containers with a small tmpfs. enable-automation=false +
// disable-blink-features=AutomationControlled reduce bot-detection signals
// (the primary reason WebFetch is blocked by Cloudflare).
func chromeAllocatorOptions(execPath string) []chromedp.ExecAllocatorOption {
	opts := append(chromedp.DefaultExecAllocatorOptions[:],
		chromedp.ExecPath(execPath),
		chromedp.Flag("headless", "new"),
		chromedp.Flag("no-sandbox", true),
		chromedp.Flag("disable-gpu", true),
		chromedp.Flag("disable-dev-shm-usage", true),
		chromedp.Flag("enable-automation", false),
		chromedp.Flag("disable-blink-features", "AutomationControlled"),
		chromedp.Flag("lang", "zh-CN"),
		chromedp.UserAgent(webUserAgent),
		chromedp.WindowSize(1280, 900),
	)
	return opts
}
