package session

import (
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/internal/settings"
	"github.com/xmhrnx/middlelan/ui/localize"
	"github.com/xmhrnx/middlelan/ui/palette"
)

// ApplySettings puts the current settings into effect.
func (sh *State) ApplySettings() {
	st := sh.Services.Settings.Get()
	palette.ApplyTheme(st.Theme)
	sh.Services.Resolver.SetOnline(st.OnlineLookups)
	if st.FastSampling {
		sh.Services.Collector.SetInterval(time.Second)
	} else {
		sh.Services.Collector.SetInterval(0)
	}
	if !IsMobile {
		sh.Services.App.SetCloseToTray(st.CloseToTray && giode.TraySupported())
	}
	if sh.OnSettingsChanged != nil {
		sh.OnSettingsChanged(st)
	}
}

// UpdateSettings changes and saves settings, then applies them.
func (sh *State) UpdateSettings(fn func(*settings.Settings)) {
	if err := sh.Services.Settings.Update(fn); err != nil {
		sh.Toast(giode.ToastError, localize.T("Couldn't save settings: {error}", "error", err.Error()))
	}
	sh.ApplySettings()
}
