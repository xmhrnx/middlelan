package session

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/ui/components/menu"
	"github.com/xmhrnx/middlelan/internal/inventory"
	"github.com/xmhrnx/middlelan/internal/nettools"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// DeviceMenu is the menu of a device on the local network.
func (sh *State) DeviceMenu(dev inventory.Device, details func()) *menu.Menu {
	return giode.Keyed("device-menu", menuKey(dev.Key+"|"+dev.IP+"|"+dev.MAC), func() *menu.Menu {
		ip, mac := dev.IP, dev.MAC
		m := newMenu().Item(localize.T("Details…"), details)
		if ip != "" {
			m.Separator().
				Item(localize.T("Ping"), func() { sh.OpenTool(ToolPing, ip) }).
				Item(localize.T("Scan ports"), func() { sh.OpenTool(ToolPorts, ip) })
		}
		if mac != "" {
			m.Item(localize.T("Wake"), func() {
				if err := nettools.WakeOnLAN(mac, ""); err != nil {
					sh.Toast(giode.ToastError, localize.T("Wake on LAN failed: {error}", "error", err.Error()))
					return
				}
				sh.Toast(giode.ToastSuccess, localize.T("Wake-up packet sent to {device}", "device", dev.Name()))
			})
		}
		m.Separator()
		if ip != "" {
			m.Item(localize.T("Copy address"), func() { sh.copyText(ip) })
		}
		if mac != "" {
			m.Item(localize.T("Copy MAC address"), func() { sh.copyText(mac) })
		}
		return m
	})
}
