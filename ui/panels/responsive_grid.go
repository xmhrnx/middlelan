package panels

import (
	"github.com/xmhrnx/giode/v2"
)

// ResponsiveGrid picks the column count from the available width.
func ResponsiveGrid(minCell, maxCols, gap int, children ...giode.Element) giode.Element {
	bps := make([]giode.Breakpoint, 0, maxCols)
	for c := 1; c < maxCols; c++ {
		cols := c
		bps = append(bps, giode.Breakpoint{MaxWidth: (c+1)*minCell + c*gap, View: func() giode.Element { return grid(cols, gap, children...) }})
	}
	bps = append(bps, giode.Breakpoint{View: func() giode.Element { return grid(maxCols, gap, children...) }})
	return giode.Responsive(bps...)
}
