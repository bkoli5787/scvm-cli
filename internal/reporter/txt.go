package reporter

import (
	"fmt"
	"os"
	"scvm-cli/internal/core"
	"strings"
	"time"
)

func SaveTXT(filename string, repoUrl string, results []core.ResultItem) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	timestamp := time.Now().Format("2006-01-02 15:04:05")
	separator := strings.Repeat("=", 80)
	
	fmt.Fprintln(file, separator)
	fmt.Fprintln(file, "SCVM SECURITY SCAN REPORT")
	fmt.Fprintln(file, separator)
	fmt.Fprintf(file, "Target Repository : %s\n", repoUrl)
	fmt.Fprintf(file, "Scan Date         : %s\n", timestamp)
	fmt.Fprintf(file, "Total Issues      : %d\n", len(results))
	fmt.Fprintln(file, separator)
	fmt.Fprintln(file, "")

	if len(results) == 0 {
		fmt.Fprintln(file, "Status: CLEAN (No vulnerabilities found)")
		return nil
	}

	headerFmt := "%-18s %-10s %-10s %-10s %-10s %-21s %s\n"
	rowFmt    := "%-18s %-10s %-10s %-10s %-10s %-21s %s\n"

	fmt.Fprintf(file, headerFmt, "LIBRARY", "VERSION", "ECOSYSTEM", "SEVERITY", "FIXED", "VULN ID", "SUMMARY")
	fmt.Fprintln(file, strings.Repeat("-", 100))

	for _, item := range results {
		vuln := item.Vulnerability
		dep := item.Dependency

		fixed := vuln.FixedVersion
		if fixed == "" {
			fixed = "-"
		}

		summary := truncate(vuln.Summary, 50)
		if summary == "" {
			summary = "-"
		}

		fmt.Fprintf(file, rowFmt,
			truncate(dep.Name, 16),
			truncate(dep.Version, 9),
			truncate(string(dep.Ecosystem), 9),
			truncate(vuln.Severity, 9),
			truncate(fixed, 9),
			vuln.ID,
			summary,
		)
	}

	fmt.Fprintln(file, "")
	fmt.Fprintln(file, "[End of Report]")
	
	return nil
}