package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// BlockedDomainMenu is the menu of a domain ad blocking refused.
func (sh *State) BlockedDomainMenu(name string) *menu.Menu {
	return giode.Keyed("blocked-domain-menu", menuKey(name), func() *menu.Menu {
		return newMenu().
			Item(localize.T("Allow"), func() { sh.AllowDomain(name) }).
			Item(localize.T("DNS lookup"), func() { sh.OpenTool(ToolDNS, name) }).
			Separator().
			Item(localize.T("Copy host name"), func() { sh.copyText(name) })
	})
}
