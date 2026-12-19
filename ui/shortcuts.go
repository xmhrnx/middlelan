package ui

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/ui/navigation"
	"github.com/xmhrnx/middlelan/ui/session"
)

// newShortcuts builds the app-wide keyboard shortcuts.
func newShortcuts(sh *Shell) []giode.KeyShortcut {
	list := []giode.KeyShortcut{
		giode.Shortcut("Mod+,", func() { sh.Navigate(session.ScreenSettings) }),
		giode.Shortcut("Mod+P", sh.TogglePause),
		giode.Shortcut("F5", func() {
			sh.Services.Collector.Refresh()
			if sh.Current == session.ScreenDevices {
				sh.Services.Scanner.Start(sh.Context)
			}
		}),
		giode.Shortcut("Mod+F", sh.focusSearch),
	}
	for i, n := range session.NavItems {
		if n.Screen == session.ScreenSettings {
			continue
		}
		s := n.Screen
		list = append(list, giode.Shortcut(navigation.NavShortcut(i), func() { sh.Navigate(s) }))
	}
	return list
}

// focusSearch puts the cursor in the current page's search field,
// opening Apps when the page has none.
func (sh *Shell) focusSearch() {
	switch sh.Current {
	case session.ScreenConnections:
		sh.connections.Search.Focus()
	default:
		sh.Navigate(session.ScreenApps)
		sh.apps.Search.Focus()
	}
}
