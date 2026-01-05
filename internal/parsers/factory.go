package parsers

import (
	"strings"
	
	"scvm-cli/internal/parsers/golang"
	"scvm-cli/internal/parsers/java"
	"scvm-cli/internal/parsers/node"
	"scvm-cli/internal/parsers/php"
	"scvm-cli/internal/parsers/python"
	"scvm-cli/internal/parsers/ruby"
)

func LoadParsers() []PackageParser {
	return []PackageParser{
		&php.ComposerParser{},
		&node.NpmParser{},
		&node.PackageJsonParser{},
		&golang.ModParser{},
		&python.RequirementsParser{},
		&java.MavenParser{},
		&ruby.GemfileParser{},
	}
}

// GetParser loads the appropriate parser based on the filename.
func GetParser(filename string) PackageParser {
	parsers := LoadParsers()
	for _, p := range parsers {
		if p.IsSupported(strings.ToLower(filename)) {
			return p
		}
	}
	return nil
}