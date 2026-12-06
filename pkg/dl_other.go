package main

import (
	"encoding/csv"
	"os"
)

func matchesUserSpecified(url string) error {
	contents, err := os.ReadFile(DataDir, "plugins.csv")
	if err != nil {
		return err
	}
	records, err := csv.Read
}
