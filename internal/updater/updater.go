package updater

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

const (
	CurrentVersion = "1.0.1"
	DefaultRepo    = "swtmaxx/go-twinkle-tray"

	maxAPIBytes       = 2 << 20   // 2 MiB
	maxDownloadBytes  = 256 << 20 // 256 MiB
	defaultTimeout    = 15 * time.Second
	downloadTimeout   = 5 * time.Minute
)

type ReleaseInfo struct {
	TagName   string
	Version   string
	HTMLURL   string
	Body      string
	AssetName string
	AssetURL  string
	AssetSize int64
}

type ghRelease struct {
	TagName    string    `json:"tag_name"`
	HTMLURL    string    `json:"html_url"`
	Body       string    `json:"body"`
	Draft      bool      `json:"draft"`
	Prerelease bool      `json:"prerelease"`
	Assets     []ghAsset `json:"assets"`
}

type ghAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

// CompareVersions compares two semver strings (with optional leading 'v').
// Returns 1 if latest > cur, -1 if latest < cur, and 0 if equal.
func CompareVersions(cur, latest string) int {
	cNums, cPre := parseVersion(cur)
	lNums, lPre := parseVersion(latest)

	maxLen := len(cNums)
	if len(lNums) > maxLen {
		maxLen = len(lNums)
	}
	for i := 0; i < maxLen; i++ {
		var cv, lv int
		if i < len(cNums) {
			cv = cNums[i]
		}
		if i < len(lNums) {
			lv = lNums[i]
		}
		if lv > cv {
			return 1
		}
		if lv < cv {
			return -1
		}
	}

	if cPre == lPre {
		return 0
	}
	if cPre != "" && lPre == "" {
		return 1
	}
	if cPre == "" && lPre != "" {
		return -1
	}
	if lPre > cPre {
		return 1
	}
	return -1
}

func parseVersion(v string) ([]int, string) {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "v")
	v = strings.TrimPrefix(v, "V")
	if idx := strings.IndexByte(v, '+'); idx >= 0 {
		v = v[:idx]
	}
	var pre string
	if idx := strings.IndexByte(v, '-'); idx >= 0 {
		pre = v[idx+1:]
		v = v[:idx]
	}
	parts := strings.Split(v, ".")
	nums := make([]int, 0, len(parts))
	for _, p := range parts {
		if p == "" {
			nums = append(nums, 0)
			continue
		}
		n, err := strconv.Atoi(p)
		if err != nil {
			nums = append(nums, 0)
			continue
		}
		nums = append(nums, n)
	}
	return nums, pre
}

// ParseRelease decodes a GitHub Releases API JSON payload and picks the best Windows installer asset.
func ParseRelease(data []byte) (*ReleaseInfo, error) {
	var raw ghRelease
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parse release json: %w", err)
	}
	if strings.TrimSpace(raw.TagName) == "" {
		return nil, errors.New("release missing tag_name")
	}

	info := &ReleaseInfo{
		TagName: raw.TagName,
		Version: strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(raw.TagName), "v"), "V"),
		HTMLURL: raw.HTMLURL,
		Body:    raw.Body,
	}

	var fallbackSetup *ghAsset
	var fallbackExe *ghAsset
	for i := range raw.Assets {
		a := &raw.Assets[i]
		lower := strings.ToLower(a.Name)
		if !strings.HasSuffix(lower, ".exe") || a.BrowserDownloadURL == "" {
			continue
		}
		if strings.Contains(lower, "-setup-") && strings.HasSuffix(lower, "-amd64.exe") {
			info.AssetName = a.Name
			info.AssetURL = a.BrowserDownloadURL
			info.AssetSize = a.Size
			return info, nil
		}
		if fallbackSetup == nil && (strings.Contains(lower, "setup") || strings.Contains(lower, "installer")) {
			fallbackSetup = a
		}
		if fallbackExe == nil {
			fallbackExe = a
		}
	}
	if fallbackSetup != nil {
		info.AssetName = fallbackSetup.Name
		info.AssetURL = fallbackSetup.BrowserDownloadURL
		info.AssetSize = fallbackSetup.Size
	} else if fallbackExe != nil {
		info.AssetName = fallbackExe.Name
		info.AssetURL = fallbackExe.BrowserDownloadURL
		info.AssetSize = fallbackExe.Size
	}
	return info, nil
}

// CheckLatest queries GitHub Releases API for the latest release of repo.
func CheckLatest(ctx context.Context, repo, currentVersion string) (*ReleaseInfo, bool, error) {
	if strings.TrimSpace(repo) == "" {
		repo = DefaultRepo
	}
	endpoint := fmt.Sprintf("https://api.github.com/repos/%s/releases/latest", repo)
	return checkLatestFromURL(ctx, &http.Client{Timeout: defaultTimeout}, endpoint, currentVersion)
}

func checkLatestFromURL(ctx context.Context, client *http.Client, endpoint, currentVersion string) (*ReleaseInfo, bool, error) {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, defaultTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, false, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "go-twinkle-tray/"+currentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return nil, false, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, false, fmt.Errorf("github api status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxAPIBytes))
	if err != nil {
		return nil, false, err
	}
	info, err := ParseRelease(data)
	if err != nil {
		return nil, false, err
	}
	return info, CompareVersions(currentVersion, info.Version) > 0, nil
}

// ValidateAssetURL ensures release asset downloads stay on HTTPS GitHub hosts.
func ValidateAssetURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return err
	}
	if !strings.EqualFold(u.Scheme, "https") {
		return fmt.Errorf("disallowed download scheme %q", u.Scheme)
	}
	host := strings.ToLower(u.Hostname())
	if host == "github.com" || host == "objects.githubusercontent.com" ||
		strings.HasSuffix(host, ".github.com") || strings.HasSuffix(host, ".githubusercontent.com") {
		return nil
	}
	return fmt.Errorf("disallowed download host %q", host)
}

// DefaultTempInstallerPath returns a safe temporary file path for the given asset filename.
func DefaultTempInstallerPath(assetName string) string {
	base := filepath.Base(strings.TrimSpace(assetName))
	if base == "" || base == "." || base == string(filepath.Separator) {
		base = "go-twinkle-tray-setup.exe"
	}
	return filepath.Join(os.TempDir(), base)
}

// DownloadInstaller downloads assetURL atomically to destPath via a temporary file.
func DownloadInstaller(ctx context.Context, assetURL, destPath string) error {
	if err := ValidateAssetURL(assetURL); err != nil {
		return err
	}
	return downloadWithClient(ctx, &http.Client{
		Timeout: downloadTimeout,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 10 {
				return errors.New("too many redirects")
			}
			return ValidateAssetURL(req.URL.String())
		},
	}, assetURL, destPath)
}

func downloadWithClient(ctx context.Context, client *http.Client, assetURL, destPath string) error {
	if ctx == nil {
		ctx = context.Background()
	}
	reqCtx, cancel := context.WithTimeout(ctx, downloadTimeout)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, assetURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "go-twinkle-tray/"+CurrentVersion)

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download status %d", resp.StatusCode)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0o755); err != nil {
		return err
	}
	tmpPath := destPath + ".tmp"
	f, err := os.OpenFile(tmpPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o755)
	if err != nil {
		return err
	}

	_, copyErr := io.Copy(f, io.LimitReader(resp.Body, maxDownloadBytes))
	closeErr := f.Close()
	if copyErr != nil {
		_ = os.Remove(tmpPath)
		return copyErr
	}
	if closeErr != nil {
		_ = os.Remove(tmpPath)
		return closeErr
	}
	if err := os.Rename(tmpPath, destPath); err != nil {
		_ = os.Remove(tmpPath)
		return err
	}
	return nil
}
