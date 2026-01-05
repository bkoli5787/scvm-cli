package reporter

import (
	"fmt"
	"scvm-cli/internal/core"
	"strings"
)

const (
	Reset  = "\033[0m"
	Red    = "\033[31m"
	Green  = "\033[32m"
	Yellow = "\033[33m"
	Blue   = "\033[34m"
	Bold   = "\033[1m"
)

func truncate(text string, maxLen int) string {
	if len(text) > maxLen {
		return text[:maxLen-2] + ".."
	}
	return text
}

func PrintTable(results []core.ResultItem) {
	fmt.Println("\n" + Bold + "=== SCVM SECURITY SCAN REPORT ===" + Reset)
	
	if len(results) == 0 {
		fmt.Println(Green + "✔ No vulnerabilities found! Your dependencies look clean." + Reset)
		return
	}

	// === FORMAT COMPACT ===
	headerFmt := "%-18s %-10s %-10s %-10s %-10s %-21s %s\n"
	
	rowFmt    := "%-18s %-10s %-10s %s%-10s%s %s%-10s%s %-21s %s\n" 

	fmt.Printf(headerFmt, "LIBRARY", "VERSION", "ECOSYSTEM", "SEVERITY", "FIXED", "VULN ID", "SUMMARY")
	fmt.Println(strings.Repeat("-", 100))

	for _, item := range results {
		vuln := item.Vulnerability
		dep := item.Dependency

		// Logic Severity Color
		severityColor := Green
		sev := strings.ToUpper(vuln.Severity)
		if strings.Contains(sev, "CRITICAL") || strings.Contains(sev, "HIGH") {
			severityColor = Red
		} else if strings.Contains(sev, "MODERATE") || strings.Contains(sev, "MEDIUM") {
			severityColor = Yellow
		}

		// Logic Fixed Version
		fixed := vuln.FixedVersion
		fixedColor := Reset
		if fixed == "" {
			fixed = "-"
		} else {
			fixedColor = Green 
		}

		summary := truncate(vuln.Summary, 50)
		if summary == "" {
			summary = "-"
		}

		// Print row with truncation
		fmt.Printf(rowFmt,
			truncate(dep.Name, 16),      // Max 16 char
			truncate(dep.Version, 9),    // Max 9 char
			truncate(string(dep.Ecosystem), 9),
			severityColor, truncate(sev, 9), Reset,  // Max 9 char (MEDIUM fit)
			fixedColor, truncate(fixed, 9), Reset,   // Max 9 char
			vuln.ID,                     // ID GHSA
			summary,
		)
	}

	fmt.Printf("\n" + Red + "Found %d vulnerabilities." + Reset + "\n", len(results))
}