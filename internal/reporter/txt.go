package reporter

import (
	"fmt"
	"os"
	"scvm-cli/internal/core"
	"strings"
	"time"
)

// SaveTXT menyimpan laporan dalam format teks polos yang rapi
func SaveTXT(filename string, repoUrl string, results []core.ResultItem) error {
	file, err := os.Create(filename)
	if err != nil {
		return err
	}
	defer file.Close()

	// 1. Tulis Header Laporan
	timestamp := time.Now().Format("2006-01-02 15:04:05")
	separator := strings.Repeat("=", 80)
	
	fmt.Fprintln(file, separator)
	fmt.Fprintln(file, "SCVM SECURITY SCAN REPORT")
	fmt.Fprintln(file, separator)
	fmt.Fprintf(file, "Target Repository : %s\n", repoUrl)
	fmt.Fprintf(file, "Scan Date         : %s\n", timestamp)
	fmt.Fprintf(file, "Total Issues      : %d\n", len(results))
	fmt.Fprintln(file, separator)
	fmt.Fprintln(file, "") // Spasi kosong

	if len(results) == 0 {
		fmt.Fprintln(file, "Status: CLEAN (No vulnerabilities found)")
		return nil
	}

	// 2. Format Tabel (Sama seperti Compact Table tapi TANPA WARNA)
	headerFmt := "%-18s %-10s %-10s %-10s %-10s %-21s %s\n"
	rowFmt    := "%-18s %-10s %-10s %-10s %-10s %-21s %s\n" // Gak pake trik warna

	// Tulis Header Tabel
	fmt.Fprintf(file, headerFmt, "LIBRARY", "VERSION", "ECOSYSTEM", "SEVERITY", "FIXED", "VULN ID", "SUMMARY")
	fmt.Fprintln(file, strings.Repeat("-", 100))

	// 3. Tulis Baris Data
	for _, item := range results {
		vuln := item.Vulnerability
		dep := item.Dependency

		// Clean data
		fixed := vuln.FixedVersion
		if fixed == "" {
			fixed = "-"
		}

		summary := truncate(vuln.Summary, 50)
		if summary == "" {
			summary = "-"
		}

		// Tulis ke file
		fmt.Fprintf(file, rowFmt,
			truncate(dep.Name, 16),
			truncate(dep.Version, 9),
			truncate(string(dep.Ecosystem), 9),
			truncate(vuln.Severity, 9), // Raw severity string
			truncate(fixed, 9),
			vuln.ID,
			summary,
		)
	}

	fmt.Fprintln(file, "")
	fmt.Fprintln(file, "[End of Report]")
	
	return nil
}