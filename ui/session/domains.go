package session

import (
	"slices"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/internal/settings"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// allow stops blocking a domain (and its subdomains).
func (sh *State) AllowDomain(name string) {
	sh.UpdateSettings(func(st *settings.Settings) {
		if !slices.Contains(st.AdBlockAllow, name) {
			st.AdBlockAllow = append(st.AdBlockAllow, name)
		}
	})
	sh.Toast(giode.ToastSuccess, localize.T("{domain} is no longer blocked", "domain", name))
}

// disallow blocks a domain again.
func (sh *State) DisallowDomain(name string) {
	sh.UpdateSettings(func(st *settings.Settings) {
		st.AdBlockAllow = slices.DeleteFunc(st.AdBlockAllow, func(s string) bool { return s == name })
	})
}
