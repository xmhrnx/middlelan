package session

import (
	"github.com/xmhrnx/middlelan/ui/localize"
)

// Screen identifies a top-level page.
type Screen int

const (
	ScreenDashboard Screen = iota
	ScreenApps
	ScreenConnections
	ScreenMap
	ScreenDevices
	ScreenTools
	ScreenSettings
	ScreenHistory
	ScreenSecurity
	// screenAppDetail shows one app; it isn't in the navigation.
	ScreenAppDetail
)

// NavItem describes a page in the navigation.
type NavItem struct {
	Screen Screen
	Label  string
	Icon   string
	// compact pages appear in the phone's bottom bar.
	Compact bool
}

var NavItems = []NavItem{
	{ScreenDashboard, localize.Msg("Overview"), "layout-dashboard", true},
	{ScreenApps, localize.Msg("Apps"), "app-window", true},
	{ScreenConnections, localize.Msg("Connections"), "waypoints", false},
	{ScreenMap, localize.Msg("Map"), "globe", false},
	{ScreenHistory, localize.Msg("History"), "clock-arrow-up", false},
	{ScreenDevices, localize.Msg("Devices"), "radar", true},
	{ScreenSecurity, localize.Msg("Security"), "shield-check", true},
	{ScreenTools, localize.Msg("Tools"), "wrench", true},
	{ScreenSettings, localize.Msg("Settings"), "settings", false},
}

func (s Screen) title() string {
	for _, n := range NavItems {
		if n.Screen == s {
			return localize.T(n.Label)
		}
	}
	return ""
}
