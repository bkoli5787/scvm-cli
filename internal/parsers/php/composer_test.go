package php

import (
	"testing"
)

func TestComposerParser(t *testing.T) {
	// 1. Persiapan Data Dummy (Simulasi isi composer.lock)
	mockContent := []byte(`{
		"packages": [
			{
				"name": "laravel/framework",
				"version": "v8.0.0"
			},
			{
				"name": "monolog/monolog",
				"version": "2.0.0"
			}
		],
		"packages-dev": [
			{
				"name": "phpunit/phpunit",
				"version": "9.5.0"
			}
		]
	}`)

	// 2. Eksekusi Parser
	parser := &ComposerParser{}
	deps, err := parser.Parse("composer.lock", mockContent)

	// 3. Validasi Error (Harusnya tidak error)
	if err != nil {
		t.Fatalf("Parser error: %v", err)
	}

	// 4. Validasi Jumlah Dependency
	// Kita punya 2 di packages + 1 di packages-dev = 3 total
	expectedCount := 3
	if len(deps) != expectedCount {
		t.Errorf("Expected %d dependencies, got %d", expectedCount, len(deps))
	}

	// 5. Validasi Data Spesifik
	// Cek apakah laravel/framework terdeteksi dengan benar
	foundLaravel := false
	for _, d := range deps {
		if d.Name == "laravel/framework" {
			foundLaravel = true
			if d.Version != "v8.0.0" {
				t.Errorf("Expected version v8.0.0, got %s", d.Version)
			}
		}
	}

	if !foundLaravel {
		t.Error("Dependency 'laravel/framework' not found in results")
	}
}