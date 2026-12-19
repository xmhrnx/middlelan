package controls

import (
	"github.com/xmhrnx/middlelan/ui/localize"
)

func translateInto(dst, labels []string) {
	for i := range dst {
		if i < len(labels) {
			dst[i] = localize.T(labels[i])
		}
	}
}
