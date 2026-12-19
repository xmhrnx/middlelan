package ui

import (
	"context"
	"sync"
	"time"

	"github.com/xmhrnx/middlelan/internal/monitor"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// Start runs the UI's background jobs until ctx ends: scheduled speed
// tests and update checks.
func (sh *Shell) Start(ctx context.Context) {
	go sh.RunSpeedSchedule(ctx)
	go sh.settings.RunUpdateChecks(ctx)
}

// widgetEvery limits how often the Android widget is redrawn.
const widgetEvery = 30 * time.Second

var widgetMu sync.Mutex

var widgetLast time.Time

// OnSample runs after each traffic sample, on the collector's goroutine:
// it feeds the home screen widget.
func (sh *Shell) OnSample(s *monitor.Snapshot) {
	widgetMu.Lock()
	due := time.Since(widgetLast) >= widgetEvery
	if due {
		widgetLast = time.Now()
	}
	widgetMu.Unlock()
	if !due {
		return
	}
	top := ""
	if len(s.Apps) > 0 && s.Apps[0].TodayRx+s.Apps[0].TodayTx > 0 {
		top = localize.T("Top: {app} · {amount}", "app", s.Apps[0].Name, "amount", localize.FormatBytes(s.Apps[0].TodayRx+s.Apps[0].TodayTx))
	}
	_ = pushWidget(localize.FormatRate(s.RateRx), localize.FormatRate(s.RateTx), localize.FormatBytes(s.TodayRx+s.TodayTx), top) // the widget is optional
}

// ShowApp brings the window up on an app's page (from the tray).
func (sh *Shell) ShowApp(name string) {
	sh.Services.App.Post(func() {
		sh.Services.App.ShowWindow()
		sh.OpenApp(name)
	})
}
