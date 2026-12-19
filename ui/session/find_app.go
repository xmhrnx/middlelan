package session

import (
	"github.com/xmhrnx/middlelan/internal/monitor"
)

// FindApp looks an app up in the latest snapshot.
func (sh *State) FindApp(name string) (monitor.App, bool) {
	for _, a := range sh.Services.Collector.Snapshot().Apps {
		if a.Name == name {
			return a, true
		}
	}
	return monitor.App{}, false
}
