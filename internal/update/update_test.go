package update

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestNewer(t *testing.T) {
	cases := []struct {
		latest, current string
		want            bool
	}{
		{"v0.2.0", "0.1.0", true},
		{"v0.1.0", "0.1.0", false},
		{"v0.1.0", "0.2.0", false},
		{"v1.0.0", "0.9.9", true},
		{"v0.10.0", "0.9.0", true},
		{"v0.2.0", "dev", false},
	}
	for _, c := range cases {
		if got := Newer(c.latest, c.current); got != c.want {
			t.Errorf("Newer(%q, %q) = %v, want %v", c.latest, c.current, got, c.want)
		}
	}
	for v, want := range map[string]bool{"0.1.0": true, "v1.2.3": true, "dev": false, "0.0.0-SNAPSHOT-abc": false} {
		if IsRelease(v) != want {
			t.Errorf("IsRelease(%q) != %v", v, want)
		}
	}
}

func tarGz(t *testing.T, name string, body []byte) []byte {
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	tw := tar.NewWriter(gz)
	for _, f := range []struct {
		name string
		body []byte
	}{{"README.md", []byte("readme")}, {name, body}} {
		if err := tw.WriteHeader(&tar.Header{Name: f.name, Mode: 0o755, Size: int64(len(f.body)), Typeflag: tar.TypeReg}); err != nil {
			t.Fatal(err)
		}
		tw.Write(f.body)
	}
	tw.Close()
	gz.Close()
	return buf.Bytes()
}

func zipped(t *testing.T, name string, body []byte) []byte {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	w.Write(body)
	zw.Close()
	return buf.Bytes()
}

// fakeGitHub serves /releases/latest as a redirect plus the release assets.
func fakeGitHub(t *testing.T, tag string, assets map[string][]byte, corrupt bool) {
	var sums strings.Builder
	for name, b := range assets {
		h := sha256.Sum256(b)
		if corrupt {
			h[0] ^= 0xff
		}
		fmt.Fprintf(&sums, "%s  %s\n", hex.EncodeToString(h[:]), name)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/"+Repo+"/releases/latest", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/"+Repo+"/releases/tag/"+tag, http.StatusFound)
	})
	mux.HandleFunc("/"+Repo+"/releases/download/"+tag+"/", func(w http.ResponseWriter, r *http.Request) {
		name := filepath.Base(r.URL.Path)
		if name == "checksums.txt" {
			w.Write([]byte(sums.String()))
			return
		}
		b, ok := assets[name]
		if !ok {
			http.NotFound(w, r)
			return
		}
		w.Write(b)
	})
	srv := httptest.NewServer(mux)
	t.Cleanup(srv.Close)
	old := BaseURL
	BaseURL = srv.URL
	t.Cleanup(func() { BaseURL = old })
}

func TestLatestRelease(t *testing.T) {
	fakeGitHub(t, "v9.8.7", nil, false)
	r, err := LatestRelease(context.Background())
	if err != nil || r.Tag != "v9.8.7" || r.Version() != "9.8.7" {
		t.Fatalf("got %+v, %v", r, err)
	}
}

func TestApplyTo(t *testing.T) {
	newBin := []byte("#!/bin/sh\necho new\n")
	fakeGitHub(t, "v0.2.0", map[string][]byte{
		"whichport_linux_amd64.tar.gz": tarGz(t, "whichport", newBin),
		"whichport_windows_amd64.zip":  zipped(t, "whichport.exe", newBin),
	}, false)

	for _, goos := range []string{"linux", "windows"} {
		t.Run(goos, func(t *testing.T) {
			dir := t.TempDir()
			target := filepath.Join(dir, "whichport")
			os.WriteFile(target, []byte("old"), 0o755)

			if err := ApplyTo(context.Background(), Release{Tag: "v0.2.0"}, target, goos, "amd64", nil); err != nil {
				t.Fatal(err)
			}
			got, _ := os.ReadFile(target)
			if !bytes.Equal(got, newBin) {
				t.Fatalf("binary not replaced, got %q", got)
			}
			// Windows has no Unix permission bits to preserve.
			if fi, _ := os.Stat(target); runtime.GOOS != "windows" && fi.Mode().Perm() != 0o755 {
				t.Errorf("mode = %v", fi.Mode())
			}
			entries, _ := os.ReadDir(dir)
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), ".whichport-update-") {
					t.Errorf("temp file left behind: %s", e.Name())
				}
			}
			if goos == "windows" {
				if old, _ := os.ReadFile(target + ".old"); string(old) != "old" {
					t.Errorf("old binary not moved aside")
				}
			}
		})
	}
}

func TestApplyRejectsBadChecksum(t *testing.T) {
	fakeGitHub(t, "v0.2.0", map[string][]byte{
		"whichport_linux_amd64.tar.gz": tarGz(t, "whichport", []byte("evil")),
	}, true)
	target := filepath.Join(t.TempDir(), "whichport")
	os.WriteFile(target, []byte("old"), 0o755)

	err := ApplyTo(context.Background(), Release{Tag: "v0.2.0"}, target, "linux", "amd64", nil)
	if err == nil || !strings.Contains(err.Error(), "checksum mismatch") {
		t.Fatalf("expected checksum error, got %v", err)
	}
	if got, _ := os.ReadFile(target); string(got) != "old" {
		t.Fatalf("binary was modified despite bad checksum")
	}
}

func TestCheckUsesCacheAndSkip(t *testing.T) {
	t.Setenv("XDG_CACHE_HOME", t.TempDir())
	t.Setenv("HOME", t.TempDir())
	fakeGitHub(t, "v0.3.0", nil, false)

	r, ok, err := Check(context.Background(), "0.2.0")
	if err != nil || !ok || r.Tag != "v0.3.0" {
		t.Fatalf("got %+v %v %v", r, ok, err)
	}
	if _, ok, _ := Check(context.Background(), "0.3.0"); ok {
		t.Fatal("up-to-date version should not be offered an update")
	}
	Skip(r)
	if _, ok, _ := Check(context.Background(), "0.2.0"); ok {
		t.Fatal("skipped version offered again")
	}
	if _, ok, _ := Check(context.Background(), "dev"); ok {
		t.Fatal("dev builds should not be prompted")
	}
}
