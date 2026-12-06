package pkg

import (
	"encoding/csv"
	"errors"
	. "gown/pkg/util"
	"os"
	"os/exec"
	"path/filepath"
)

func MatchesUserSpecified(url string) bool {
	filePath := filepath.Join(DataDir, "plugins.csv")
	_ = os.MkdirAll(DataDir, 0644)
	file, err := os.OpenFile(filePath, os.O_RDONLY|os.O_CREATE, 0644)
	if err != nil {
		return false
	}
	reader := csv.NewReader(file)
	records, err := reader.ReadAll()
	if err != nil {
		return false
	}
	root := UrlRoot(url)
	for i := range records {
		if records[i][0] == root {
			return true
		}
	}
	return false
}

func DownloadUserSpecified(url string) error {
	filePath := filepath.Join(DataDir, "plugins.csv")
	_ = os.MkdirAll(DataDir, 0644)
	file, err := os.OpenFile(filePath, os.O_RDONLY|os.O_CREATE, 0644)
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
			cmd.Args = append(cmd.Args, url)
			return cmd.Run()
		}
	}
	return errors.New("no URL root equal to '" + root + "' found in '" + filePath + "'")
}
