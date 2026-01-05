package php

import (
	"testing"
)

// TestComposerParser tests the ComposerParser with a mock composer.lock content.
func TestComposerParser(t *testing.T) {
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

	parser := &ComposerParser{}
	deps, err := parser.Parse("composer.lock", mockContent)

	if err != nil {
		t.Fatalf("Parser error: %v", err)
	}

	expectedCount := 3
	if len(deps) != expectedCount {
		t.Errorf("Expected %d dependencies, got %d", expectedCount, len(deps))
	}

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