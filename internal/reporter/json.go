package reporter

import (
	"encoding/json"
	"os"
	"scvm-cli/internal/core"
)

func SaveJSON(filename string, results []core.ResultItem) error {
	report := core.ScanReport{
		TotalVulns: len(results),
		Results:    results,
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ")
	return encoder.Encode(report)
}