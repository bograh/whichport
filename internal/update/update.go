// Package update checks GitHub Releases for a newer whichport and replaces
// the running binary with it.
package update

import (
	"archive/tar"
	"archive/zip"
	"bufio"
	"bytes"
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
	"path"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// These are variables so tests can point them at a local server.
var (
	Repo    = "bograh/whichport"
	BaseURL = "https://github.com"
)

const (
	checkInterval = 24 * time.Hour
	maxDownload   = 200 << 20
)

var httpClient = &http.Client{Timeout: 2 * time.Minute}

// Release identifies a published version.
type Release struct {
	Tag string // e.g. "v0.2.0"
}

// Version returns the tag without the leading "v".
func (r Release) Version() string { return strings.TrimPrefix(r.Tag, "v") }

// LatestRelease asks GitHub which tag /releases/latest points to. It follows
// the web redirect rather than calling the API, so it isn't rate limited.
func LatestRelease(ctx context.Context) (Release, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodHead, BaseURL+"/"+Repo+"/releases/latest", nil)
	if err != nil {
		return Release{}, err
	}
	client := *httpClient
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return Release{}, fmt.Errorf("checking for updates: %w", err)
	}
	resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return Release{}, errors.New("no releases have been published yet")
	}
	loc := resp.Header.Get("Location")
	if resp.StatusCode/100 != 3 || loc == "" {
		return Release{}, fmt.Errorf("checking for updates: unexpected response %s", resp.Status)
	}
	tag := path.Base(loc)
	if _, ok := parse(tag); !ok {
		return Release{}, fmt.Errorf("checking for updates: unexpected release tag %q", tag)
	}
	return Release{Tag: tag}, nil
}

// parse reads "v1.2.3" or "1.2.3" (pre-release/build suffixes ignored).
func parse(v string) ([3]int, bool) {
	var out [3]int
	v = strings.TrimPrefix(v, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	parts := strings.Split(v, ".")
	if len(parts) != 3 {
		return out, false
	}
	for i, p := range parts {
		n, err := strconv.Atoi(p)
		if err != nil || n < 0 {
			return out, false
		}
		out[i] = n
	}
	return out, true
}

// IsRelease reports whether v is a proper release version, as opposed to a
// development or snapshot build.
func IsRelease(v string) bool {
	_, ok := parse(v)
	return ok && !strings.ContainsAny(strings.TrimPrefix(v, "v"), "-+")
}

// Newer reports whether latest is a higher version than current.
func Newer(latest, current string) bool {
	l, ok1 := parse(latest)
	c, ok2 := parse(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

// state is persisted between runs so we don't hit the network every launch
// and can remember versions the user chose to skip.
type state struct {
	CheckedAt time.Time `json:"checked_at"`
	Latest    string    `json:"latest"`
	Skipped   string    `json:"skipped,omitempty"`
}

func statePath() (string, error) {
	dir, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "whichport", "update-check.json"), nil
}

func loadState() state {
	var st state
	if p, err := statePath(); err == nil {
		if b, err := os.ReadFile(p); err == nil {
			_ = json.Unmarshal(b, &st)
		}
	}
	return st
}

func saveState(st state) {
	p, err := statePath()
	if err != nil {
		return
	}
	if os.MkdirAll(filepath.Dir(p), 0o755) != nil {
		return
	}
	if b, err := json.Marshal(st); err == nil {
		_ = os.WriteFile(p, b, 0o644)
	}
}

// Check reports whether a release newer than current exists and the user
// hasn't skipped it. The network is consulted at most once a day.
func Check(ctx context.Context, current string) (Release, bool, error) {
	if !IsRelease(current) {
		return Release{}, false, nil
	}
	st := loadState()
	if st.Latest == "" || time.Since(st.CheckedAt) > checkInterval {
		r, err := LatestRelease(ctx)
		if err != nil {
			return Release{}, false, err
		}
		st.Latest, st.CheckedAt = r.Tag, time.Now()
		saveState(st)
	}
	if Newer(st.Latest, current) && st.Skipped != st.Latest {
		return Release{Tag: st.Latest}, true, nil
	}
	return Release{}, false, nil
}

// Skip stops the startup prompt for this release. A later release will
// still be offered.
func Skip(r Release) {
	st := loadState()
	st.Skipped = r.Tag
	saveState(st)
}

// AssetName is the release archive for a platform, matching .goreleaser.yaml.
func AssetName(goos, goarch string) string {
	if goos == "windows" {
		return fmt.Sprintf("whichport_%s_%s.zip", goos, goarch)
	}
	return fmt.Sprintf("whichport_%s_%s.tar.gz", goos, goarch)
}

// Executable returns the real path of the running binary.
func Executable() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	return filepath.EvalSymlinks(exe)
}

// Apply downloads r and replaces the running binary. It returns the path
// that was updated.
func Apply(ctx context.Context, r Release, progress func(string)) (string, error) {
	exe, err := Executable()
	if err != nil {
		return "", fmt.Errorf("locating the whichport binary: %w", err)
	}
	return exe, ApplyTo(ctx, r, exe, runtime.GOOS, runtime.GOARCH, progress)
}

// ApplyTo downloads the release asset for goos/goarch, verifies it against
// checksums.txt and atomically replaces target with the binary inside.
func ApplyTo(ctx context.Context, r Release, target, goos, goarch string, progress func(string)) error {
	if progress == nil {
		progress = func(string) {}
	}
	// Fail fast, before downloading, if we can't write next to the binary.
	tmp, err := os.CreateTemp(filepath.Dir(target), ".whichport-update-*")
	if err != nil {
		if errors.Is(err, os.ErrPermission) {
			return fmt.Errorf("no permission to replace %s (%s)", target, elevateHint())
		}
		return err
	}
	tmpName := tmp.Name()
	defer os.Remove(tmpName) // no-op once renamed into place

	asset := AssetName(goos, goarch)
	base := BaseURL + "/" + Repo + "/releases/download/" + r.Tag

	progress("Downloading " + asset)
	archive, err := fetch(ctx, base+"/"+asset)
	if err != nil {
		tmp.Close()
		return err
	}
	sums, err := fetch(ctx, base+"/checksums.txt")
	if err != nil {
		tmp.Close()
		return err
	}
	if err := verify(archive, sums, asset); err != nil {
		tmp.Close()
		return err
	}
	progress("Checksum verified")

	bin := "whichport"
	if goos == "windows" {
		bin += ".exe"
	}
	data, err := extract(archive, asset, bin)
	if err != nil {
		tmp.Close()
		return err
	}

	mode := os.FileMode(0o755)
	if fi, err := os.Stat(target); err == nil {
		mode = fi.Mode().Perm()
	}
	if _, err := tmp.Write(data); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpName, mode); err != nil {
		return err
	}
	return replace(tmpName, target, goos)
}

func fetch(ctx context.Context, url string) ([]byte, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, err
	}
	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", path.Base(url), err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading %s: %s", path.Base(url), resp.Status)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, maxDownload+1))
	if err != nil {
		return nil, fmt.Errorf("downloading %s: %w", path.Base(url), err)
	}
	if len(b) > maxDownload {
		return nil, fmt.Errorf("downloading %s: file is unexpectedly large", path.Base(url))
	}
	return b, nil
}

func verify(archive, sums []byte, asset string) error {
	sc := bufio.NewScanner(bytes.NewReader(sums))
	for sc.Scan() {
		f := strings.Fields(sc.Text())
		if len(f) == 2 && f[1] == asset {
			got := sha256.Sum256(archive)
			if hex.EncodeToString(got[:]) != strings.ToLower(f[0]) {
				return fmt.Errorf("checksum mismatch for %s; the download may be corrupted", asset)
			}
			return nil
		}
	}
	return fmt.Errorf("%s is not listed in checksums.txt", asset)
}

func extract(archive []byte, asset, bin string) ([]byte, error) {
	if strings.HasSuffix(asset, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(archive), int64(len(archive)))
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", asset, err)
		}
		for _, f := range zr.File {
			if path.Base(f.Name) == bin && !f.FileInfo().IsDir() {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, maxDownload))
			}
		}
		return nil, fmt.Errorf("%s does not contain %s", asset, bin)
	}

	gz, err := gzip.NewReader(bytes.NewReader(archive))
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", asset, err)
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err == io.EOF {
			return nil, fmt.Errorf("%s does not contain %s", asset, bin)
		}
		if err != nil {
			return nil, fmt.Errorf("reading %s: %w", asset, err)
		}
		if h.Typeflag == tar.TypeReg && path.Base(h.Name) == bin {
			return io.ReadAll(io.LimitReader(tr, maxDownload))
		}
	}
}

// replace moves the new binary over target. Windows won't let a running
// executable be overwritten, but it can be renamed, so the old one is moved
// aside to target.old and removed on the next start (see CleanupOld).
func replace(newPath, target, goos string) error {
	if goos != "windows" {
		return os.Rename(newPath, target)
	}
	old := target + ".old"
	_ = os.Remove(old)
	if err := os.Rename(target, old); err != nil {
		return err
	}
	if err := os.Rename(newPath, target); err != nil {
		_ = os.Rename(old, target)
		return err
	}
	return nil
}

// CleanupOld removes a binary left behind by a previous update on Windows.
func CleanupOld() {
	if exe, err := Executable(); err == nil {
		_ = os.Remove(exe + ".old")
	}
}

func elevateHint() string {
	if runtime.GOOS == "windows" {
		return "run whichport --update from an Administrator terminal"
	}
	return "run: sudo whichport --update"
}
