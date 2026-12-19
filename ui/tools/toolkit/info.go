package toolkit

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/ui/session"
)

// ToolInfo describes a tool in the catalog.
type ToolInfo struct {
	ID    session.ToolID
	Name  string
	Desc  string
	Icon  string
	Color giode.Color
}
