package core

import "strings"

// GetSeverityScore mengubah string severity menjadi angka untuk perbandingan
func GetSeverityScore(severity string) int {
	s := strings.ToUpper(severity)
	
	if strings.Contains(s, "CRITICAL") {
		return 4
	}
	if strings.Contains(s, "HIGH") {
		return 3
	}
	if strings.Contains(s, "MODERATE") || strings.Contains(s, "MEDIUM") {
		return 2
	}
	if strings.Contains(s, "LOW") {
		return 1
	}
	
	return 0
}