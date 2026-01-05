package reporter

import (
	"encoding/json"
	"os"
	"scvm-cli/internal/core"
)

func SaveJSON(filename string, results []core.ResultItem) error {
	// Kita bungkus dalam struct report agar lebih informatif
	report := core.ScanReport{
		TotalVulns: len(results),
		Results:    results,
		// Field lain seperti RepoURL bisa diisi di layer engine nanti
	}

	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	encoder := json.NewEncoder(file)
	encoder.SetIndent("", "  ") // Pretty print JSON
	return encoder.Encode(report)
}