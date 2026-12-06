package pkg

import (
	"encoding/csv"
	"errors"
	. "gown/pkg/util"
	"os"
	"os/exec"
	"path/filepath"
)

func matchesUserSpecified(url string) error {
	filePath := filepath.Join(DataDir, "plugins.csv")
	file, err := os.Open(filePath)
	if err != nil {
		return err
	}
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return err
	}
	root := UrlRoot(url)
	for i := range records {
		if records[i][0] == root {
			cmd := exec.Command(records[i][1])
			if len(records[i]) > 2 {
				cmd.Args = append(cmd.Args, records[i][2:]...)
			}
			return cmd.Run()
		}
	}
	return errors.New("no URL root equal to '" + root + "' found in '" + filePath + "'")
}
