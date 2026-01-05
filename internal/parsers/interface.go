package parsers

import "scvm-cli/internal/core"

type PackageParser interface {
	Parse(filePath string, content []byte) ([]core.Dependency, error)
	
	IsSupported(filename string) bool
	
	GetEcosystem() core.Ecosystem
}