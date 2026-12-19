package session

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/internal/adblock"
	"github.com/xmhrnx/middlelan/internal/alerts"
	"github.com/xmhrnx/middlelan/internal/dnslog"
	"github.com/xmhrnx/middlelan/internal/firewall"
	"github.com/xmhrnx/middlelan/internal/geo"
	"github.com/xmhrnx/middlelan/internal/inventory"
	"github.com/xmhrnx/middlelan/internal/monitor"
	"github.com/xmhrnx/middlelan/internal/nettools"
	"github.com/xmhrnx/middlelan/internal/router"
	"github.com/xmhrnx/middlelan/internal/settings"
	"github.com/xmhrnx/middlelan/internal/speedlog"
	"github.com/xmhrnx/middlelan/internal/threat"
	"github.com/xmhrnx/middlelan/internal/updates"
)

// Services are the app's long-lived parts the UI reads and drives.
type Services struct {
	App       *giode.App
	Collector *monitor.Collector
	Resolver  *geo.Resolver
	Settings  *settings.File
	Inventory *inventory.Inventory
	Scanner   *inventory.Scanner
	Router    *router.Watcher
	Speed     *speedlog.Log
	Updates   *updates.Checker
	Firewall  *firewall.Firewall
	Alerts    *alerts.Watcher
	Threats   *threat.DB
	Names     *dnslog.Log
	AdBlock   *adblock.Blocker
}

type State struct {
	OpenTool          func(ToolID, string)
	FilterConnections func(string)
	ShowDetail        func(string)

	Services Services
	Current  Screen
	Toasts   *giode.ToasterElement

	// OnSettingsChanged lets main apply settings it owns (tray, keep-alive).
	OnSettingsChanged func(settings.Settings)

	Context context.Context

	redrawPending atomic.Bool
	Public        atomic.Pointer[nettools.PublicInfo]
	NetInfo       atomic.Pointer[nettools.NetInfo]
}

// Redraw asks for a frame from any goroutine, coalescing bursts (the
// resolver can report many lookups at once).
func (sh *State) Redraw() {
	if sh.redrawPending.Swap(true) {
		return
	}
	sh.Services.App.Post(func() { sh.redrawPending.Store(false) })
}

// Toast shows a message from any goroutine.
func (sh *State) Toast(kind giode.ToastKind, msg string) {
	sh.Toasts.Show(kind, msg)
}

// RefreshNetwork reloads the local and public network details in the
// background (at startup, and when the user asks).
func (sh *State) RefreshNetwork(ctx context.Context) {
	go func() {
		if ni, err := nettools.LocalNetInfo(); err == nil {
			sh.NetInfo.Store(&ni)
			sh.Redraw()
		}
		if !sh.Services.Settings.Get().OnlineLookups {
			return
		}
		ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
		defer cancel()
		if pi, err := nettools.PublicIPInfo(ctx); err == nil {
			sh.Public.Store(&pi)
			sh.Redraw()
		}
	}()
}

// Home is where this computer is, from its public address.
func (sh *State) Home() (nettools.PublicInfo, bool) {
	p := sh.Public.Load()
	if p == nil || (p.Lat == 0 && p.Lon == 0) {
		return nettools.PublicInfo{}, false
	}
	return *p, true
}

func (sh *State) Navigate(s Screen) {
	sh.Current = s
}

// OpenApp shows the detail page of one app.
func (sh *State) OpenApp(name string) {
	sh.ShowDetail(name)
	sh.Current = ScreenAppDetail
}

func (sh *State) TogglePause() {
	c := sh.Services.Collector
	c.SetPaused(!c.Paused())
}
