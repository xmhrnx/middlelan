package preferences

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/notification"
	"github.com/xmhrnx/middlelan/internal/updates"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// Only the UI thread changes this state.
type updateState struct {
	checking, downloading, installing bool
	release                           *updates.Release
	ready                             *updates.Download
	checked                           time.Time
	err                               string
	progress                          float32
}

func (s *SettingsScreen) checkUpdates(manual bool) {
	sh := s.shell
	u := &s.update
	if sh.Services.Updates == nil || u.checking || u.downloading || u.installing {
		return
	}
	ready := u.ready
	u.checking = true
	u.err = ""
	go func() {
		ctx, cancel := context.WithTimeout(sh.Context, 30*time.Second)
		defer cancel()
		rel, err := sh.Services.Updates.Check(ctx)
		current := err == nil && ready.ValidFor(rel)
		sh.Services.App.Post(func() {
			u.checking = false
			u.checked = time.Now()
			switch {
			case errors.Is(err, updates.ErrStoreBuild):
				return
			case errors.Is(err, updates.ErrDevBuild):
				if manual {
					sh.Toast(giode.ToastInfo, localize.T("This is a development build; updates come with released versions."))
				}
			case err != nil:
				u.err = err.Error()
				if manual {
					sh.Toast(giode.ToastWarning, localize.T("Couldn't check for updates: {error}", "error", u.err))
				}
			default:
				if current {
					if manual {
						s.announceUpdate(true)
					}
					return
				}
				if u.ready != nil {
					os.Remove(u.ready.Path)
				}
				u.ready = nil
				u.release = rel
				if rel == nil {
					if manual {
						sh.Toast(giode.ToastSuccess, localize.T("MiddleMan is up to date."))
					}
				} else if rel.CanDownload() && (manual || sh.Services.Settings.Get().CheckUpdates) {
					s.downloadUpdate(manual)
				} else {
					s.announceUpdate(manual)
				}
			}
		})
	}()
}

func (s *SettingsScreen) downloadUpdate(manual bool) {
	sh := s.shell
	u := &s.update
	rel := u.release
	u.downloading = true
	u.progress = 0
	u.err = ""
	go func() {
		ctx, cancel := context.WithTimeout(sh.Context, 15*time.Minute)
		defer cancel()
		dl, err := sh.Services.Updates.Download(ctx, rel, func(done, total int64) {
			if total > 0 {
				sh.Services.App.Post(func() { u.progress = float32(done) / float32(total) })
			}
		})
		sh.Services.App.Post(func() {
			u.downloading = false
			u.progress = 0
			if err != nil {
				u.err = err.Error()
				sh.Toast(giode.ToastWarning, localize.T("Update failed: {error}", "error", u.err))
				return
			}
			u.ready = dl
			s.announceUpdate(manual)
		})
	}()
}

func (s *SettingsScreen) announceUpdate(manual bool) {
	sh := s.shell
	version := s.update.release.Version
	msg := localize.T("MiddleMan {version} is available. See Settings → About.", "version", version)
	if s.update.ready != nil {
		msg = localize.T("MiddleMan {version} downloaded. See Settings → About.", "version", version)
	}
	sh.Toast(giode.ToastInfo, msg)
	if !manual {
		go notification.Notify(sh.Services.App, msg, localize.T("Open MiddleMan to update."))
	}
}

func (s *SettingsScreen) RunUpdateChecks(ctx context.Context) {
	if updates.StoreManaged() {
		return
	}
	timer := time.NewTimer(time.Minute)
	defer timer.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-timer.C:
			s.shell.Services.App.Post(func() {
				if s.shell.Services.Settings.Get().CheckUpdates {
					s.checkUpdates(false)
				}
			})
			timer.Reset(24 * time.Hour)
		}
	}
}
