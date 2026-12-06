package pkg

import (
	"encoding/csv"
	. "gown/pkg/util"
	"os"
	"os/exec"
	"path/filepath"
)

const PluginFilename = "plugins.csv"

var PluginFilePath = filepath.Join(DataDir, PluginFilename)

// DownloadUserSpecified searches the plugins file for a matching domain, and, if it finds
// it, downloads it using the programme found.
//
// The left return value indicates if a handler in the plugins file had the given URL's root.
// The right returrn value holds any error encountered.
func DownloadUserSpecified(url string) (matches bool, err error) {
	_ = os.MkdirAll(DataDir, 0644)
	file, err := os.OpenFile(PluginFilePath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return false, err
	}
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return false, err
	}
	root := UrlRoot(url)
	for i := range records {
		if records[i][0] == root {
			cmd := exec.Command(records[i][1])
			if len(records[i]) > 2 {
				cmd.Args = append(cmd.Args, records[i][2:]...)
			}
			cmd.Args = append(cmd.Args, url)
			return true, cmd.Run()
		}
	}
	return false, nil
}
