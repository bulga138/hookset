package commands

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"runtime"
	"strings"

	"github.com/spf13/cobra"
)

const (
	owner       = "bulga138"
	repo        = "hookset"
	latestURL   = "https://api.github.com/repos/%s/%s/releases/latest"
	releasesURL = "https://api.github.com/repos/%s/%s/releases"
	downloadURL = "https://github.com/%s/%s/releases/download/%s/%s"
)

var (
	updateDryRun  bool
	updateVersion string
	updateBeta    bool
)

var updateCmd = &cobra.Command{
	Use:   "update",
	Short: "Self-update hookset binary from GitHub Releases",
	Long: `Downloads and replaces the hookset binary from GitHub Releases.

The archive checksum is verified against the release's checksums.txt before
the binary is replaced.

Use --version to pin to a specific release.
Use --beta to include prereleases.
Use --dry-run to see what would be downloaded without replacing.

Examples:
  hookset update              # Update to latest stable
  hookset update --beta       # Update to latest release, including betas
  hookset update --version v1.2.3`,
	RunE: func(cmd *cobra.Command, args []string) error {
		return runUpdate()
	},
}

type release struct {
	TagName    string `json:"tag_name"`
	Prerelease bool   `json:"prerelease"`
}

func runUpdate() error {
	tag, err := resolveTag()
	if err != nil {
		return err
	}

	filename := assetName(tag)
	url := fmt.Sprintf(downloadURL, owner, repo, tag, filename)

	fmt.Printf("[hookset] Current version: %s\n", buildVersion())
	fmt.Printf("[hookset] Target release: %s\n", tag)
	fmt.Printf("[hookset] Asset: %s\n", url)

	if updateDryRun {
		fmt.Println("[hookset] DRY RUN: nothing downloaded or replaced")
		return nil
	}

	archive, err := download(url)
	if err != nil {
		return fmt.Errorf("download failed: %w", err)
	}
	if err := verifyChecksum(archive, filename, tag); err != nil {
		return err
	}
	binary, err := extractBinary(archive, filename)
	if err != nil {
		return fmt.Errorf("failed to extract binary: %w", err)
	}
	if err := replaceBinary(binary); err != nil {
		return err
	}

	fmt.Printf("[hookset] Updated to %s\n", tag)
	fmt.Println("[hookset] Run 'hookset version' to verify")
	return nil
}

// resolveTag returns the release tag to install, with a leading "v".
func resolveTag() (string, error) {
	if updateVersion != "" {
		if strings.HasPrefix(updateVersion, "v") {
			return updateVersion, nil
		}
		return "v" + updateVersion, nil
	}

	apiURL := fmt.Sprintf(latestURL, owner, repo)
	if updateBeta {
		apiURL = fmt.Sprintf(releasesURL, owner, repo)
	}
	body, err := download(apiURL)
	if err != nil {
		return "", fmt.Errorf("failed to query releases: %w", err)
	}

	if updateBeta {
		var releases []release
		if err := json.Unmarshal(body, &releases); err != nil {
			return "", fmt.Errorf("failed to parse releases: %w", err)
		}
		if len(releases) == 0 {
			return "", fmt.Errorf("no releases found")
		}
		// GitHub lists releases newest first, prereleases included.
		return releases[0].TagName, nil
	}

	var rel release
	if err := json.Unmarshal(body, &rel); err != nil {
		return "", fmt.Errorf("failed to parse release: %w", err)
	}
	if rel.TagName == "" {
		return "", fmt.Errorf("no tag_name in release response")
	}
	return rel.TagName, nil
}

// assetName mirrors the archive naming in .goreleaser.yml.
func assetName(tag string) string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("hookset_%s_%s_%s%s", strings.TrimPrefix(tag, "v"), runtime.GOOS, arch(), ext)
}

func download(url string) ([]byte, error) {
	resp, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer func() { _ = resp.Body.Close() }()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for %s", resp.StatusCode, url)
	}
	return io.ReadAll(resp.Body)
}

func verifyChecksum(archive []byte, filename, tag string) error {
	sums, err := download(fmt.Sprintf(downloadURL, owner, repo, tag, "checksums.txt"))
	if err != nil {
		return fmt.Errorf("failed to download checksums.txt: %w", err)
	}
	want := ""
	for _, line := range strings.Split(string(sums), "\n") {
		fields := strings.Fields(line)
		if len(fields) == 2 && fields[1] == filename {
			want = fields[0]
			break
		}
	}
	if want == "" {
		return fmt.Errorf("no checksum for %s in checksums.txt", filename)
	}
	got := fmt.Sprintf("%x", sha256.Sum256(archive))
	if !strings.EqualFold(got, want) {
		return fmt.Errorf("checksum mismatch for %s: got %s, want %s", filename, got, want)
	}
	return nil
}

func extractBinary(archive []byte, filename string) ([]byte, error) {
	if strings.HasSuffix(filename, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if f.Name == binaryName() {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer func() { _ = rc.Close() }()
				return io.ReadAll(rc)
			}
		}
		return nil, fmt.Errorf("%s not found in archive", binaryName())
	}

	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
		if hdr.Name == binaryName() {
			return io.ReadAll(tr)
		}
	}
	return nil, fmt.Errorf("%s not found in archive", binaryName())
}

func binaryName() string {
	if runtime.GOOS == "windows" {
		return "hookset.exe"
	}
	return "hookset"
}

func replaceBinary(newBinary []byte) error {
	newPath := os.Args[0]
	if p, err := os.Executable(); err == nil {
		newPath = p
	}
	backupPath := newPath + ".bak"

	if err := os.Rename(newPath, backupPath); err != nil {
		return fmt.Errorf("failed to backup current binary: %w", err)
	}
	if err := os.WriteFile(newPath, newBinary, 0755); err != nil {
		_ = os.Rename(backupPath, newPath)
		return fmt.Errorf("failed to write new binary: %w", err)
	}
	_ = os.Remove(backupPath)
	return nil
}

func arch() string {
	if runtime.GOARCH == "amd64" {
		return "x86_64"
	}
	if runtime.GOARCH == "arm64" {
		return "arm64"
	}
	return runtime.GOARCH
}

func init() {
	updateCmd.Flags().BoolVar(&updateDryRun, "dry-run", false,
		"Show what would be downloaded without replacing")
	updateCmd.Flags().StringVar(&updateVersion, "version", "",
		"Specific version to install")
	updateCmd.Flags().BoolVar(&updateBeta, "beta", false,
		"Include beta releases")
	rootCmd.AddCommand(updateCmd)
}
