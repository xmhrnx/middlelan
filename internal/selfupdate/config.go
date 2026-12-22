// Package selfupdate connects published builds to their GitHub releases.
package selfupdate

import (
	_ "embed"
	"strings"

	"github.com/xmhrnx/giode/autoupdate"
	"github.com/xmhrnx/giode/v2/system/notification"
)

// The release workflow records the exact tag, including any fourth
// component. Local builds must never overwrite a developer's executable.
//
//go:embed release.txt
var tag string

func Config() autoupdate.Config {
	return autoupdate.Config{
		Repo: "middlelan", Name: "MiddleMan", Version: strings.TrimSpace(tag),
		Notify: func(message string) {
			_, _ = notification.Show(notification.Notification{ID: "app-update", Title: "MiddleMan", Body: message})
		},
	}
}

var worker *autoupdate.Service

// SetEnabled is called on the UI thread when the preference changes.
func SetEnabled(on bool) {
	if worker != nil {
		worker.SetEnabled(on)
	} else if on {
		worker = Config().Start()
	}
}
