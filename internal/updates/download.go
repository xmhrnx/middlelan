package updates

import (
	"context"
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/xmhrnx/giode/v2/system/update"
)

// Download is ready for a user action. Only a signed feed can replace the app.
type Download struct {
	Path   string
	signed *update.Download
	digest string
}

func (r *Release) CanDownload() bool { return r != nil && (r.feed != nil || r.asset != nil) }

// ValidFor checks the package against fresh metadata, including republished releases.
func (d *Download) ValidFor(r *Release) bool {
	if d == nil || !r.CanDownload() {
		return false
	}
	if r.feed != nil {
		return d.signed != nil && d.signed.Release.Version == r.Version && d.signed.Release.Asset == r.feed.Asset && matches(d.Path, r.feed.Asset.SHA256)
	}
	return d.signed == nil && filepath.Base(d.Path) == r.asset.Name && matches(d.Path, strings.TrimPrefix(r.asset.Digest, "sha256:"))
}

func (d *Download) Install() error {
	if StoreManaged() {
		return ErrStoreBuild
	}
	if d.signed == nil {
		return errors.New("open the downloaded package with the system installer")
	}
	if !matches(d.Path, d.digest) {
		return errors.New("the staged update changed; check for updates again")
	}
	return d.signed.Install()
}

func matches(path, digest string) bool {
	f, err := os.Open(path)
	if err != nil {
		return false
	}
	defer f.Close()
	h := sha256.New()
	_, err = io.Copy(h, f)
	return err == nil && strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), digest)
}

func (c *Checker) Download(ctx context.Context, r *Release, progress func(int64, int64)) (*Download, error) {
	if StoreManaged() {
		return nil, ErrStoreBuild
	}
	if !r.CanDownload() {
		return nil, errors.New("no compatible package")
	}
	if r.feed != nil {
		d, err := c.updater.Download(ctx, r.feed, progress)
		if err != nil {
			return nil, err
		}
		return &Download{Path: d.Path, signed: d, digest: r.feed.Asset.SHA256}, nil
	}
	dir, err := os.UserCacheDir()
	if err != nil {
		return nil, err
	}
	return c.fetch(ctx, r.asset, filepath.Join(dir, "MiddleMan", "updates"), progress)
}

// Stage packages atomically. A partial or corrupt file must never appear ready.
func (c *Checker) fetch(ctx context.Context, a *asset, dir string, progress func(int64, int64)) (*Download, error) {
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	path := filepath.Join(dir, a.Name)
	digest := strings.TrimPrefix(a.Digest, "sha256:")
	if matches(path, digest) {
		return &Download{Path: path, digest: digest}, nil
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, a.URL, nil)
	if err != nil {
		return nil, err
	}
	resp, err := c.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("downloading update: %s", resp.Status)
	}
	f, err := os.CreateTemp(dir, ".partial-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	h := sha256.New()
	dst := io.MultiWriter(f, h)
	src := io.LimitReader(resp.Body, a.Size+1)
	var n int64
	for {
		count, err := io.CopyN(dst, src, 512<<10)
		n += count
		if progress != nil {
			progress(n, a.Size)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, err
		}
	}
	if n != a.Size || !strings.EqualFold(fmt.Sprintf("%x", h.Sum(nil)), digest) {
		return nil, errors.New("update size or SHA-256 mismatch")
	}
	if err := f.Close(); err != nil {
		return nil, err
	}
	if err := os.Rename(f.Name(), path); err != nil {
		return nil, err
	}
	return &Download{Path: path, digest: digest}, nil
}
