// Package update finds new Hiedra releases on GitHub and replaces the
// running installation with them.
//
// A release is a GitHub release whose tag is vX.Y.Z and whose assets
// include the per-platform binaries (AssetName) and a SHA256SUMS file.
package update

import (
	"archive/zip"
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"hiedra/internal/i18n"
)

// Repo is the GitHub repository that publishes the releases.
const Repo = "jpmdev79/hiedra"

// API is the repository's REST endpoint.
const API = "https://api.github.com/repos/" + Repo

// LatestAPI is the public endpoint of the newest release (drafts and
// pre-releases excluded); no token needed.
const LatestAPI = API + "/releases/latest"

// SumsName is the checksum file every release must carry.
const SumsName = "SHA256SUMS"

// maxDownload bounds what is read from the network.
const maxDownload = 300 << 20

// Release is a published version.
type Release struct {
	Version string            // without the leading "v"
	Notes   string            // release description (Markdown)
	URL     string            // web page of the release
	Assets  map[string]string // file name -> download URL
}

// Latest fetches the newest release from api (normally LatestAPI).
func Latest(ctx context.Context, api string) (*Release, error) {
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	body, err := get(ctx, api, 1<<20)
	if err != nil {
		return nil, err
	}
	var r struct {
		Tag    string `json:"tag_name"`
		Body   string `json:"body"`
		URL    string `json:"html_url"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(body, &r); err != nil {
		return nil, i18n.Errorf("unexpected response from GitHub: %w", err)
	}
	if _, err := parse(r.Tag); err != nil {
		return nil, err
	}
	rel := &Release{
		Version: strings.TrimPrefix(r.Tag, "v"),
		Notes:   r.Body,
		URL:     r.URL,
		Assets:  map[string]string{},
	}
	for _, a := range r.Assets {
		rel.Assets[a.Name] = a.URL
	}
	return rel, nil
}

// Newer reports whether version a (e.g. "2.1.0" or "v2.1.0") is greater
// than b. Unparseable versions are never newer.
func Newer(a, b string) bool {
	va, err := parse(a)
	if err != nil {
		return false
	}
	vb, err := parse(b)
	if err != nil {
		return true
	}
	for i := range va {
		if va[i] != vb[i] {
			return va[i] > vb[i]
		}
	}
	return false
}

func parse(v string) ([3]int, error) {
	var out [3]int
	parts := strings.Split(strings.TrimPrefix(v, "v"), ".")
	if len(parts) != 3 {
		return out, i18n.Errorf("invalid version: %q", v)
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, i18n.Errorf("invalid version: %q", v)
		}
		out[i] = n
	}
	return out, nil
}

// AssetName is the release file for a platform, or "" if none is built.
func AssetName(goos, goarch string) string {
	switch {
	case goos == "linux" && goarch == "amd64":
		return "hiedra-linux-amd64"
	case goos == "windows" && goarch == "amd64":
		return "hiedra-windows-amd64.exe"
	case goos == "darwin":
		return "hiedra-macos-universal.zip"
	}
	return ""
}

// Download fetches url, bounded in time and size.
func Download(ctx context.Context, url string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Minute)
	defer cancel()
	return get(ctx, url, maxDownload)
}

func get(ctx context.Context, url string, limit int64) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > limit {
		return nil, i18n.Errorf("GET %s: response too large", url)
	}
	return b, nil
}

// Verify checks data against its line in a SHA256SUMS file
// ("<hex>  <name>", as written by sha256sum).
func Verify(data []byte, name string, sums []byte) error {
	for line := range strings.SplitSeq(string(sums), "\n") {
		f := strings.Fields(line)
		if len(f) != 2 || strings.TrimPrefix(f[1], "*") != name {
			continue
		}
		got := sha256.Sum256(data)
		if !strings.EqualFold(hex.EncodeToString(got[:]), f[0]) {
			return i18n.Errorf("%s does not match %s: the download is corrupt or has been tampered with", name, SumsName)
		}
		return nil
	}
	return i18n.Errorf("%s is not listed in %s", name, SumsName)
}

// Target is what an update replaces: the executable itself, or on macOS
// the .app bundle that contains it.
func Target(exe, goos string) (string, error) {
	exe, err := filepath.EvalSymlinks(exe)
	if err != nil {
		return "", err
	}
	if goos != "darwin" {
		return exe, nil
	}
	// .../Hiedra.app/Contents/MacOS/Hiedra
	bundle := filepath.Dir(filepath.Dir(filepath.Dir(exe)))
	if !strings.HasSuffix(bundle, ".app") {
		return "", i18n.Error("Hiedra is not running from an .app bundle")
	}
	return bundle, nil
}

// Writable reports whether files can be created next to target, which
// replacing it needs.
func Writable(target string) error {
	f, err := os.CreateTemp(filepath.Dir(target), ".hiedra-update-*")
	if err != nil {
		return err
	}
	f.Close()
	return os.Remove(f.Name())
}

// Install replaces target with the downloaded asset. The new file is
// written next to the old one first, so a failure leaves the old one in
// place.
func Install(goos, target string, data []byte) error {
	switch goos {
	case "darwin":
		return installBundle(target, data)
	case "windows":
		// A running .exe can't be overwritten but can be renamed; the old
		// copy is deleted on the next start (Cleanup).
		tmp, err := writeTemp(target, data)
		if err != nil {
			return err
		}
		old := target + ".old"
		os.Remove(old)
		if err := os.Rename(target, old); err != nil {
			os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, target); err != nil {
			os.Rename(old, target)
			os.Remove(tmp)
			return err
		}
		return nil
	default:
		// Renaming over a running binary is fine on Unix: the old inode
		// lives on until the process exits.
		tmp, err := writeTemp(target, data)
		if err != nil {
			return err
		}
		if err := os.Rename(tmp, target); err != nil {
			os.Remove(tmp)
			return err
		}
		return nil
	}
}

// Cleanup removes what a previous Windows update left behind.
func Cleanup(exe string) {
	os.Remove(exe + ".old")
}

func writeTemp(target string, data []byte) (string, error) {
	f, err := os.CreateTemp(filepath.Dir(target), ".hiedra-update-*")
	if err != nil {
		return "", err
	}
	_, err = f.Write(data)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(f.Name(), 0o755)
	}
	if err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// installBundle swaps the .app bundle at target for the one in the zip.
func installBundle(target string, data []byte) error {
	dir, err := os.MkdirTemp(filepath.Dir(target), ".hiedra-update-")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	if err := unzip(data, dir); err != nil {
		return err
	}
	apps, _ := filepath.Glob(filepath.Join(dir, "*.app"))
	if len(apps) != 1 {
		return i18n.Error("the release .zip does not contain exactly one .app bundle")
	}
	old := filepath.Join(dir, "old.app")
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(apps[0], target); err != nil {
		os.Rename(old, target)
		return err
	}
	return nil // the old bundle goes with dir
}

func unzip(data []byte, dir string) error {
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		return err
	}
	for _, f := range zr.File {
		name := filepath.FromSlash(f.Name)
		if !filepath.IsLocal(name) {
			return i18n.Errorf("invalid path in the .zip: %s", f.Name)
		}
		path := filepath.Join(dir, name)
		mode := f.Mode()
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(path, 0o755); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return err
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		b, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		if mode&os.ModeSymlink != 0 {
			if err := os.Symlink(string(b), path); err != nil {
				return err
			}
			continue
		}
		if err := os.WriteFile(path, b, mode.Perm()|0o200); err != nil {
			return err
		}
	}
	return nil
}
