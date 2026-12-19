package preferences

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/open"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// Only install on an explicit click. GitHub packages are revealed, never executed.
func (s *SettingsScreen) installUpdate() {
	sh := s.shell
	u := &s.update
	rel, dl := u.release, u.ready
	if rel == nil || u.checking || u.downloading || u.installing {
		return
	}
	if dl == nil && rel.CanDownload() {
		s.downloadUpdate(true)
		return
	}
	u.installing = true
	go func() {
		var err error
		switch {
		case dl == nil:
			err = open.URL(sh.Context, sh.Services.App, rel.URL)
		case rel.Installable:
			err = dl.Install()
		default:
			err = open.Reveal(sh.Context, sh.Services.App, dl.Path)
		}
		sh.Services.App.Post(func() {
			u.installing = false
			if err != nil {
				u.err = err.Error()
				sh.Toast(giode.ToastError, localize.T("Update failed: {error}", "error", u.err))
			}
		})
	}()
}
