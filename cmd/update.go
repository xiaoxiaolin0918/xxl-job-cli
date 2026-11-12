package cmd

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/output"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/risk"
	"github.com/xiaoxiaolin0918/xxl-job-cli/internal/version"
)

const defaultUpdateAPIURL = "https://api.github.com/repos/xiaoxiaolin0918/xxl-job-cli/releases/latest"

var (
	updateHTTPClient = &http.Client{Timeout: 90 * time.Second}
	updateAPIURL     = defaultUpdateAPIURL
	updateExecutable = os.Executable
	updateGOOS       = runtime.GOOS
	updateGOARCH     = runtime.GOARCH
)

type ghReleaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
	Size               int64  `json:"size"`
}

type ghRelease struct {
	TagName string           `json:"tag_name"`
	HTMLURL string           `json:"html_url"`
	Assets  []ghReleaseAsset `json:"assets"`
}

type updateCheckResult struct {
	Name        string `json:"name"`
	Current     string `json:"current"`
	Latest      string `json:"latest"`
	Status      string `json:"status"`
	ReleaseURL  string `json:"release_url,omitempty"`
	Asset       string `json:"asset,omitempty"`
	AssetURL    string `json:"asset_url,omitempty"`
	ChecksumURL string `json:"checksum_url,omitempty"`
	Platform    string `json:"platform"`
	Hint        string `json:"hint,omitempty"`
}

type updateApplyResult struct {
	updateCheckResult
	Applied  bool   `json:"applied"`
	Binary   string `json:"binary,omitempty"`
	Backup   string `json:"backup,omitempty"`
	Verified bool   `json:"checksum_ok"`
}

func (a *App) newUpdateCmd() *cobra.Command {
	var checkOnly bool
	cmd := &cobra.Command{
		Use: "update",
		Long: `Check GitHub Releases for a newer xxljob binary, or install one.

Uses latest release of xiaoxiaolin0918/xxl-job-cli (assets:
xxljob_<os>_<arch>[.exe] + checksums.txt).

  xxljob update           # same as --check
  xxljob update --check   # compare; do not download
  xxljob update --yes     # download, verify SHA-256, replace this binary

Override repo: XXLJOB_CLI_GITHUB_REPO=owner/repo
Override API URL is not needed when the repo env is set.`,
		Example: `  xxljob update --check
  xxljob update --yes
  xxljob update --yes --dry-run`,
		RunE: func(cmd *cobra.Command, _ []string) error {
			if checkOnly || !a.yes {
				res, err := a.checkUpdate(cmd)
				if err != nil {
					return a.fail(cmd, risk.Read, err)
				}
				return a.ok(cmd, res)
			}
			if a.dryRun {
				res, err := a.checkUpdate(cmd)
				if err != nil {
					return a.fail(cmd, risk.High, err)
				}
				env := output.Envelope{
					OK:     true,
					DryRun: true,
					Risk:   risk.High,
					Would: map[string]any{
						"action":  "update apply",
						"current": res.Current,
						"latest":  res.Latest,
						"status":  res.Status,
						"asset":   res.Asset,
						"binary":  mustExePath(),
					},
					WouldRequire: []string{"--yes"},
				}
				return a.write(cmd, env)
			}
			if err := risk.HighRisk().Check(a.yes, "update"); err != nil {
				if g, ok := err.(risk.GateResult); ok {
					return a.failConfirmation(cmd, g)
				}
				return a.fail(cmd, risk.High, err)
			}
			res, err := a.applyUpdate(cmd)
			if err != nil {
				return a.fail(cmd, risk.High, err)
			}
			return a.ok(cmd, res)
		},
	}
	cmd.Flags().BoolVar(&checkOnly, "check", false, "only check latest release; do not download or replace")
	mark(cmd, risk.High, "Self-update from GitHub Releases (use --check to only compare)")
	return cmd
}

func mustExePath() string {
	p, err := updateExecutable()
	if err != nil || p == "" {
		return ""
	}
	return p
}

func releaseAssetName(goos, goarch string) (string, error) {
	switch goos {
	case "windows":
		if goarch == "amd64" {
			return "xxljob_windows_amd64.exe", nil
		}
	case "linux":
		switch goarch {
		case "amd64":
			return "xxljob_linux_amd64", nil
		case "arm64":
			return "xxljob_linux_arm64", nil
		}
	case "darwin":
		switch goarch {
		case "amd64":
			return "xxljob_darwin_amd64", nil
		case "arm64":
			return "xxljob_darwin_arm64", nil
		}
	}
	return "", fmt.Errorf("unsupported platform %s/%s (no release asset)", goos, goarch)
}

func statusVsLatest(current, latestTag string) string {
	rel := CompareSemver(current, latestTag)
	switch rel {
	case RelEqual:
		return "up_to_date"
	case RelOutdated:
		return "outdated"
	case RelAhead:
		return "ahead"
	default:
		return "unknown"
	}
}

func parseChecksums(text string) map[string]string {
	out := map[string]string{}
	for _, line := range strings.Split(text, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Fields(line)
		if len(fields) < 2 {
			continue
		}
		sum := strings.ToLower(fields[0])
		name := strings.TrimPrefix(fields[1], "*")
		name = filepath.Base(name)
		if len(sum) != 64 {
			continue
		}
		out[name] = sum
	}
	return out
}

func updateRepoAPIURL() string {
	repo := strings.TrimSpace(os.Getenv("XXLJOB_CLI_GITHUB_REPO"))
	if repo == "" {
		return updateAPIURL
	}
	return "https://api.github.com/repos/" + repo + "/releases/latest"
}

func (a *App) fetchLatestRelease(cmd *cobra.Command) (*ghRelease, error) {
	api := updateRepoAPIURL()
	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, api, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := updateHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("fetch release: %w", err)
	}
	defer resp.Body.Close()
	body, err := io.ReadAll(io.LimitReader(resp.Body, 2<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GitHub Releases HTTP %d (publish a release or set XXLJOB_CLI_GITHUB_REPO)", resp.StatusCode)
	}
	var rel ghRelease
	if err := json.Unmarshal(body, &rel); err != nil {
		return nil, fmt.Errorf("parse release JSON: %w", err)
	}
	if strings.TrimSpace(rel.TagName) == "" {
		return nil, fmt.Errorf("release missing tag_name")
	}
	return &rel, nil
}

func findAsset(rel *ghRelease, name string) (ghReleaseAsset, bool) {
	for _, a := range rel.Assets {
		if a.Name == name {
			return a, true
		}
	}
	return ghReleaseAsset{}, false
}

func (a *App) checkUpdate(cmd *cobra.Command) (*updateCheckResult, error) {
	rel, err := a.fetchLatestRelease(cmd)
	if err != nil {
		return nil, err
	}
	assetName, err := releaseAssetName(updateGOOS, updateGOARCH)
	if err != nil {
		return nil, err
	}
	asset, ok := findAsset(rel, assetName)
	sumAsset, _ := findAsset(rel, "checksums.txt")
	res := &updateCheckResult{
		Name:        version.Name,
		Current:     version.Version,
		Latest:      strings.TrimPrefix(strings.TrimSpace(rel.TagName), "v"),
		Status:      statusVsLatest(version.Version, rel.TagName),
		ReleaseURL:  rel.HTMLURL,
		Asset:       assetName,
		Platform:    updateGOOS + "/" + updateGOARCH,
		ChecksumURL: sumAsset.BrowserDownloadURL,
	}
	if ok {
		res.AssetURL = asset.BrowserDownloadURL
	} else {
		res.Hint = "no matching asset in latest release; download manually from release_url"
	}
	switch res.Status {
	case "outdated":
		if res.Hint == "" {
			res.Hint = "run: xxljob update --yes"
		}
	case "up_to_date":
		if res.Hint == "" {
			res.Hint = "already on latest release"
		}
	case "ahead":
		if res.Hint == "" {
			res.Hint = "local version is newer than latest release tag"
		}
	}
	return res, nil
}

func (a *App) downloadURL(cmd *cobra.Command, rawURL string) ([]byte, error) {
	req, err := http.NewRequestWithContext(cmd.Context(), http.MethodGet, rawURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", version.UserAgent())
	resp, err := updateHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("download HTTP %d: %s", resp.StatusCode, rawURL)
	}
	return io.ReadAll(io.LimitReader(resp.Body, 200<<20))
}

func (a *App) applyUpdate(cmd *cobra.Command) (*updateApplyResult, error) {
	check, err := a.checkUpdate(cmd)
	if err != nil {
		return nil, err
	}
	out := &updateApplyResult{updateCheckResult: *check}
	if check.Status == "up_to_date" {
		out.Applied = false
		out.Hint = "already on latest release; nothing to install"
		out.Binary = mustExePath()
		return out, nil
	}
	if check.AssetURL == "" {
		return nil, fmt.Errorf("no asset URL for %s", check.Asset)
	}
	if check.ChecksumURL == "" {
		return nil, fmt.Errorf("checksums.txt missing from release")
	}
	sumBody, err := a.downloadURL(cmd, check.ChecksumURL)
	if err != nil {
		return nil, fmt.Errorf("download checksums: %w", err)
	}
	sums := parseChecksums(string(sumBody))
	want, ok := sums[check.Asset]
	if !ok {
		return nil, fmt.Errorf("checksums.txt has no entry for %s", check.Asset)
	}
	binBody, err := a.downloadURL(cmd, check.AssetURL)
	if err != nil {
		return nil, fmt.Errorf("download binary: %w", err)
	}
	sum := sha256.Sum256(binBody)
	got := hex.EncodeToString(sum[:])
	if !strings.EqualFold(got, want) {
		return nil, fmt.Errorf("checksum mismatch for %s: got %s want %s", check.Asset, got, want)
	}
	out.Verified = true

	exe, err := updateExecutable()
	if err != nil || exe == "" {
		return nil, fmt.Errorf("resolve executable path: %w", err)
	}
	exe, err = filepath.Abs(exe)
	if err != nil {
		return nil, err
	}
	out.Binary = exe

	dir := filepath.Dir(exe)
	tmp, err := os.CreateTemp(dir, "xxljob-update-*.tmp")
	if err != nil {
		return nil, fmt.Errorf("temp file beside binary: %w", err)
	}
	tmpName := tmp.Name()
	defer func() { _ = os.Remove(tmpName) }()
	if _, err := tmp.Write(binBody); err != nil {
		_ = tmp.Close()
		return nil, err
	}
	_ = tmp.Chmod(0o755)
	if err := tmp.Close(); err != nil {
		return nil, err
	}

	bak := exe + ".bak"
	_ = os.Remove(bak)
	if err := os.Rename(exe, bak); err != nil {
		return nil, fmt.Errorf("backup current binary: %w (close other xxljob processes and retry)", err)
	}
	out.Backup = bak
	if err := os.Rename(tmpName, exe); err != nil {
		_ = os.Rename(bak, exe)
		return nil, fmt.Errorf("replace binary: %w", err)
	}
	_ = os.Remove(bak)
	out.Backup = ""
	out.Applied = true
	out.Status = "up_to_date"
	out.Current = check.Latest
	out.Hint = "binary replaced; re-run xxljob --version to confirm"
	return out, nil
}
