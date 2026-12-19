package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// AppMenu is the menu of a program.
func (sh *State) AppMenu(name string) *menu.Menu {
	return giode.Keyed("app-menu", menuKey(name), func() *menu.Menu {
		m := newMenu().
			Item(localize.T("Open details"), func() { sh.OpenApp(name) }).
			Item(localize.T("Show its connections"), func() {
				sh.FilterConnections(name)
				sh.Navigate(ScreenConnections)
			})
		if fw := sh.Services.Firewall; fw != nil && fw.Capabilities().PerApp {
			m.Separator().CheckItem(localize.T("Block network access"),
				func() bool { return sh.AppBlockRule(name) != "" },
				func() { sh.ToggleAppBlock(name) })
		}
		m.Separator().Item(localize.T("Copy name"), func() { sh.copyText(name) })
		if a, ok := sh.FindApp(name); ok && a.Exe != "" {
			exe := a.Exe
			m.Item(localize.T("Copy program path"), func() { sh.copyText(exe) })
		}
		return m
	})
}
