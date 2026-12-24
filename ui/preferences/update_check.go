package preferences

import (
	"github.com/xmhrnx/giode/autoupdate"

	"github.com/xmhrnx/middlelan/internal/selfupdate"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// runUpdateStep starts the step on the button, never one that replaced it
// since.
func (s *SettingsScreen) runUpdateStep() { selfupdate.Updates.Begin(s.updateStep) }

// syncUpdates points the button at the next step.
func (s *SettingsScreen) syncUpdates() autoupdate.Status {
	state := selfupdate.Updates.Status()
	s.updateStep = state.Action
	label := state.Action.Label()
	if state.Action == autoupdate.Check {
		label = localize.T("Check now")
	}
	s.nextUpdate.Label(label).Disabled(state.Busy)
	return state
}
