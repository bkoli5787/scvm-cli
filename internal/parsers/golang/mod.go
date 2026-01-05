package golang

import (
	"bufio"
	"bytes"
	"path/filepath"
	"scvm-cli/internal/core"
	"strings"
)

type ModParser struct{}

func (p *ModParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "go.mod"
}

func (p *ModParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemGo
}

func (p *ModParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var deps []core.Dependency
	scanner := bufio.NewScanner(bytes.NewReader(content))
	
	inRequireBlock := false

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		
		// Handle blok require ( ... )
		if strings.HasPrefix(line, "require (") {
			inRequireBlock = true
			continue
		}
		if inRequireBlock && line == ")" {
			inRequireBlock = false
			continue
		}

		if inRequireBlock || strings.HasPrefix(line, "require ") {
			cleanLine := strings.TrimPrefix(line, "require ")
			parts := strings.Fields(cleanLine)

			if len(parts) >= 2 {
				name := parts[0]
				version := parts[1] 
				deps = append(deps, core.Dependency{
					Name:      name,
					Version:   version,
					Ecosystem: core.EcosystemGo,
					FilePath:  filePath,
				})
			}
		}
	}

	return deps, scanner.Err()
}