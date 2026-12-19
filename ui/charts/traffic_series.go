package charts

import (
	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/middlelan/ui/localize"
	"github.com/xmhrnx/middlelan/ui/palette"
)

func TrafficSeries(rx, tx []float64) []giode.ChartSeries {
	return []giode.ChartSeries{
		{Name: localize.T("Download"), Color: string(palette.ColDown), Values: rx},
		{Name: localize.T("Upload"), Color: string(palette.ColUp), Values: tx},
	}
}

func ByteAxis() giode.ChartAxis {
	return giode.ChartAxis{Format: func(v float64) string { return localize.FormatBytes(uint64(max(0, v))) }}
}
