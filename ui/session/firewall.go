package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/internal/firewall"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// FirewallChange runs a firewall edit in the background and reports errors.
func (sh *State) FirewallChange(edit func(*firewall.Firewall) error) {
	fw := sh.Services.Firewall
	if fw == nil {
		return
	}
	go func() {
		if err := edit(fw); err != nil {
			sh.Toast(giode.ToastError, localize.T("Firewall: {error}", "error", err.Error()))
		}
		sh.Redraw()
	}()
}

// BlockRule adds a block rule; with the firewall off it's saved and takes
// effect when the firewall is turned on.
func (sh *State) BlockRule(r firewall.Rule) {
	r.Enabled = true
	sh.FirewallChange(func(fw *firewall.Firewall) error {
		if _, err := fw.Add(r); err != nil {
			return err
		}
		what := localize.NonEmpty(r.App, r.Dest)
		if fw.Enabled() {
			sh.Toast(giode.ToastSuccess, localize.T("Blocked {target}", "target", what))
		} else {
			sh.Toast(giode.ToastInfo, localize.T("Rule saved for {target}. It applies once you turn the firewall on in Security.", "target", what))
		}
		return nil
	})
}
