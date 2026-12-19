package session

// ToolID identifies a network tool.
type ToolID int

const (
	ToolNone ToolID = iota
	ToolSpeed
	ToolPing
	ToolTrace
	ToolPorts
	ToolDNS
	ToolWhois
	ToolWake
	ToolNetInfo
	ToolDiscovery
	ToolRouter
	ToolTLS
	ToolSubnet
	ToolUptime
	ToolWifi
)
