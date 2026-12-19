package session

import (
	"context"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/internal/nettools"
	"github.com/xmhrnx/middlelan/internal/speedlog"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// recordSpeed saves a speed test result with the current provider.
func (sh *State) RecordSpeed(res nettools.SpeedResult, scheduled bool) error {
	isp := ""
	if p := sh.Public.Load(); p != nil {
		isp = localize.NonEmpty(p.ISP, p.Org)
	}
	return sh.Services.Speed.Add(speedlog.Result{
		When: res.When, DownloadMbps: res.DownloadMbps, UploadMbps: res.UploadMbps,
		LatencyMs: res.LatencyMs, JitterMs: res.JitterMs, Scheduled: scheduled, ISP: isp,
	})
}

// RunSpeedSchedule runs scheduled speed tests until ctx ends, checking
// every few minutes whether one is due.
func (sh *State) RunSpeedSchedule(ctx context.Context) {
	for {
		select {
		case <-ctx.Done():
			return
		case <-time.After(5 * time.Minute):
		}
		st := sh.Services.Settings.Get()
		if !st.ScheduledSpeedTests {
			continue
		}
		last, _ := sh.Services.Speed.Last()
		if !speedlog.Due(last.When, time.Duration(st.SpeedEveryHours)*time.Hour, time.Now()) {
			continue
		}
		tctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		res, err := nettools.SpeedTest(tctx, nil)
		cancel()
		if err == nil {
			err = sh.RecordSpeed(res, true)
		}
		if err != nil && ctx.Err() == nil {
			sh.Toast(giode.ToastWarning, localize.T("Scheduled speed test failed: {error}", "error", err.Error()))
		}
		sh.Redraw()
	}
}
