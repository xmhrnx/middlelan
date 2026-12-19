package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/middlelan/internal/firewall"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// HostMenu is the menu of a remote address; host is its name, if known.
func (sh *State) HostMenu(ip, host string) *menu.Menu {
	return giode.Keyed("host-menu", menuKey(ip+"|"+host), func() *menu.Menu {
		m := newMenu().Item(localize.T("Copy address"), func() { sh.copyText(ip) })
		if host != "" {
			m.Item(localize.T("Copy host name"), func() { sh.copyText(host) })
		}
		target := localize.NonEmpty(host, ip)
		m.Separator().
			Item(localize.T("Ping"), func() { sh.OpenTool(ToolPing, ip) }).
			Item(localize.T("Traceroute"), func() { sh.OpenTool(ToolTrace, ip) }).
			Item(localize.T("WHOIS"), func() { sh.OpenTool(ToolWhois, ip) })
		if host != "" {
			m.Item(localize.T("DNS lookup"), func() { sh.OpenTool(ToolDNS, target) })
		}
		if fw := sh.Services.Firewall; fw != nil && fw.Capabilities().PerDestination {
			m.Separator().CheckItem(localize.T("Block this address"),
				func() bool { return sh.destBlockRule(ip) != "" },
				func() {
					if id := sh.destBlockRule(ip); id != "" {
						sh.FirewallChange(func(fw *firewall.Firewall) error { return fw.Remove(id) })
						return
					}
					sh.BlockRule(firewall.Rule{Dest: ip, Note: localize.T("Blocked from a connection")})
				})
		}
		return m
	})
}
