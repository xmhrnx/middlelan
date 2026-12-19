package devices

import (
	"github.com/xmhrnx/middlelan/ui/localize"
)

// DeviceIcon maps a device kind to its icon.
func DeviceIcon(kind string) string {
	switch kind {
	case "router":
		return "router"
	case "phone":
		return "smartphone"
	case "computer":
		return "laptop"
	case "printer":
		return "printer"
	case "tv":
		return "tv"
	case "camera":
		return "camera"
	case "speaker":
		return "speaker"
	case "iot":
		return "cpu"
	}
	return "circle-question-mark"
}

// deviceKindLabel names a device kind for people.
func deviceKindLabel(kind string) string {
	switch kind {
	case "router":
		return localize.T("Router")
	case "phone":
		return localize.T("Phone or tablet")
	case "computer":
		return localize.T("Computer")
	case "printer":
		return localize.T("Printer")
	case "tv":
		return localize.T("TV or streamer")
	case "camera":
		return localize.T("Camera")
	case "speaker":
		return localize.T("Speaker")
	case "iot":
		return localize.T("Smart device")
	}
	return localize.T("Unknown device")
}
