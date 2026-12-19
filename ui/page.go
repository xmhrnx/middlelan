package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/ui/session"
)

// page returns the current page's content.
func (sh *Shell) page() giode.Element {
	switch sh.Current {
	case session.ScreenApps:
		return sh.apps.View()
	case session.ScreenAppDetail:
		giode.HandleBack(func() { sh.Current = session.ScreenApps })
		return sh.detail.View()
	case session.ScreenConnections:
		return sh.connections.View()
	case session.ScreenMap:
		return sh.worldMap.View()
	case session.ScreenDevices:
		return sh.devices.View()
	case session.ScreenTools:
		return sh.tools.View()
	case session.ScreenSettings:
		return sh.settings.View()
	case session.ScreenHistory:
		return sh.history.View()
	case session.ScreenSecurity:
		return sh.security.View()
	}
	return sh.dashboard.View()
}
