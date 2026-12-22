package preferences

import "github.com/xmhrnx/middlelan/internal/selfupdate"

type updateState struct {
	checking bool
	status   string
}

func (s *SettingsScreen) checkUpdates() {
	if s.update.checking {
		return
	}
	s.update.checking = true
	sh := s.shell
	go func() {
		message, _ := selfupdate.Updates.Check(sh.Context)
		sh.Services.App.Post(func() { s.update.checking = false; s.update.status = message })
	}()
}
