package updates

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
)

func TestChooseAsset(t *testing.T) {
	const prefix = "https://github.com/xmhrnx/middlelan/releases/download/v1.2.3.4/"
	for _, tc := range []struct {
		platform, arch, name string
		want                 bool
	}{
		{"windows", "amd64", "MiddleMan-1.2.3-amd64-setup.exe", true},
		{"windows", "arm64", "MiddleMan-1.2.3-amd64-setup.exe", false},
		{"windows", "amd64", "MiddleMan-1.2.3-amd64.exe", false},
		{"darwin", "arm64", "MiddleMan-1.2.3-universal.dmg", true},
		{"darwin", "arm64", "MiddleMan-1.2.2-universal.dmg", false},
		{"android", "arm64", "MiddleMan.apk", false},
	} {
		a := asset{Name: tc.name, Size: 50, URL: prefix + tc.name, Digest: "sha256:" + strings.Repeat("f", 64)}
		match := func() bool { return chooseAsset([]asset{a}, "v1.2.3.4", tc.platform, tc.arch) != nil }
		if match() != tc.want {
			t.Errorf("unexpected selection for %+v", tc)
		}
		a.URL = "https://example.org/file"
		if match() {
			t.Error("accepted unrelated download host")
		}
		a.URL = prefix + a.Name
		a.Digest = ""
		if match() {
			t.Error("accepted missing digest")
		}
	}
}

func TestDownloadPackage(t *testing.T) {
	const payload = "verified package"
	var hits atomic.Int32
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		fmt.Fprint(w, payload)
	}))
	defer srv.Close()
	c := New("1.0.0")
	a := asset{Name: "test.deb", URL: srv.URL, Size: int64(len(payload)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(payload)))}
	dir := t.TempDir()
	var done int64
	dl, err := c.fetch(t.Context(), &a, dir, func(n, total int64) { done = n })
	if err != nil {
		t.Fatal(err)
	}
	if done != a.Size || dl.Path != filepath.Join(dir, a.Name) {
		t.Fatalf("download %+v, bytes %d", dl, done)
	}
	if !dl.ValidFor(&Release{asset: &a}) {
		t.Fatal("verified download missing")
	}
	if dl.Install() == nil {
		t.Error("unsigned package offered in-place install")
	}
	if _, err = c.fetch(t.Context(), &a, dir, nil); err != nil || hits.Load() != 1 {
		t.Fatalf("cache miss: %v", err)
	}
	if err = os.WriteFile(dl.Path, []byte("damaged"), 0600); err != nil {
		t.Fatal(err)
	}
	if dl.ValidFor(&Release{asset: &a}) {
		t.Fatal("damaged cache still valid")
	}
	if _, err = c.fetch(t.Context(), &a, dir, nil); err != nil || hits.Load() != 2 {
		t.Fatalf("did not repair cache: %v", err)
	}
}

func TestRejectBadDownload(t *testing.T) {
	const data = "package"
	for _, tc := range []struct {
		name, body string
		status     int
	}{
		{"corrupt", "garbage", 200}, {"short", "pack", 200}, {"oversized", "package!", 200}, {"missing", "", 404},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
				fmt.Fprint(w, tc.body)
			}))
			defer srv.Close()
			c := New("1.0.0")
			a := asset{Name: "test.deb", URL: srv.URL, Size: int64(len(data)), Digest: fmt.Sprintf("sha256:%x", sha256.Sum256([]byte(data)))}
			dir := t.TempDir()
			if _, err := c.fetch(t.Context(), &a, dir, nil); err == nil {
				t.Fatal("accepted invalid response")
			}
			ctx, cancel := context.WithCancel(t.Context())
			cancel()
			if _, err := c.fetch(ctx, &a, dir, nil); !errors.Is(err, context.Canceled) {
				t.Fatalf("cancel: %v", err)
			}
			if files, err := os.ReadDir(dir); err != nil || len(files) != 0 {
				t.Fatalf("partial files: %v, %v", files, err)
			}
		})
	}
}
