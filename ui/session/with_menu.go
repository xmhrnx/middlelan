package session

import (
	"github.com/xmhrnx/giode/v2"
)

// withMenu anchors m to el and returns el.
func WithMenu(el giode.Element, m giode.ContextMenu) giode.Element {
	if c, ok := el.(contextual); ok {
		c.Context(m)
	}
	return el
}
