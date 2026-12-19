package session

import (
	"context"
	"errors"
	"fmt"
	"io"
	"time"

	"github.com/xmhrnx/giode/v2"
	"github.com/xmhrnx/giode/v2/system/files"
	"github.com/xmhrnx/middlelan/internal/export"
	"github.com/xmhrnx/middlelan/ui/localize"
)

// exportData builds the export source from the app's stores.
func (sh *State) exportData() export.Data {
	return export.Data{
		Store: sh.Services.Collector.Store(), Devices: sh.Services.Scanner.Inventory(), Speed: sh.Services.Speed,
		Describe: func(ip string) (string, string, string) {
			info, _ := sh.Services.Resolver.Peek(ip)
			return localize.NonEmpty(info.Domain, info.Host), info.Owner(), info.Country
		},
	}
}

// SaveExport asks where to save and writes one export there. The picker
// blocks, so it runs on its own goroutine.
func (sh *State) SaveExport(name string, write func(export.Data, io.Writer) error) {
	data := sh.exportData()
	go func() {
		f, err := files.Save(context.Background(), sh.Services.App, name)
		if errors.Is(err, giode.ErrCanceled) {
			return
		}
		if err == nil {
			err = write(data, f)
			if cerr := f.Close(); err == nil {
				err = cerr
			}
		}
		if err != nil {
			sh.Toast(giode.ToastError, localize.T("Export failed: {error}", "error", err.Error()))
			return
		}
		sh.Toast(giode.ToastSuccess, localize.T("Exported {file}", "file", name))
	}()
}

// ExportName is a file name with today's date.
func ExportName(what, ext string) string {
	return fmt.Sprintf("middleman-%s-%s.%s", what, time.Now().Format("2006-01-02"), ext)
}
