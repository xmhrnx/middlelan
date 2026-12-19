package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/giode/v2/ui/i18n"
	"github.com/xmhrnx/middlelan/internal/firewall"
	"github.com/xmhrnx/middlelan/ui/localize"
	"github.com/xmhrnx/middlelan/ui/palette"
)

// contextual is what giode's elements and components implement.
type contextual interface {
	Context(giode.ContextMenu)
}

// newMenu is a menu in the app's colors.
func newMenu() *menu.Menu {
	return giode.Menu(palette.StyleMenu).SeparatorColor(giode.Mix("theme.text", "theme.surface", 0.16))
}

func menuKey(id string) [2]any { return [2]any{i18n.Version(), id} }

// copyText puts text on the clipboard and says so.
func (sh *State) copyText(text string) {
	sh.Services.App.SetClipboard(text)
	sh.Toast(giode.ToastSuccess, localize.T("Copied {text}", "text", text))
}

// AppBlockRule is the ID of the rule blocking a whole program, or "".
func (sh *State) AppBlockRule(name string) string {
	if sh.Services.Firewall == nil {
		return ""
	}
	for _, r := range sh.Services.Firewall.Rules() {
		if r.App == name && r.Dest == "" {
			return r.ID
		}
	}
	return ""
}

// destBlockRule is the ID of the rule blocking an address for every
// program, or "".
func (sh *State) destBlockRule(ip string) string {
	if sh.Services.Firewall == nil {
		return ""
	}
	for _, r := range sh.Services.Firewall.Rules() {
		if r.Dest == ip && r.App == "" {
			return r.ID
		}
	}
	return ""
}

// ToggleAppBlock blocks a program, or lifts its block.
func (sh *State) ToggleAppBlock(name string) {
	if id := sh.AppBlockRule(name); id != "" {
		sh.FirewallChange(func(fw *firewall.Firewall) error { return fw.Remove(id) })
		return
	}
	a, _ := sh.FindApp(name)
	sh.BlockRule(firewall.Rule{App: name, Exe: a.Exe, Note: localize.T("Blocked from the app's page")})
}
