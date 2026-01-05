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

		// Parse baris
		if inRequireBlock || strings.HasPrefix(line, "require ") {
			// Hapus keyword "require " jika ada (single line require)
			cleanLine := strings.TrimPrefix(line, "require ")
			parts := strings.Fields(cleanLine) // Split by whitespace

			if len(parts) >= 2 {
				name := parts[0]
				version := parts[1] // v1.2.3

				// Skip indirect dependencies (biasanya ada comment // indirect)
				// if strings.Contains(line, "// indirect") { continue } // Uncomment jika mau skip indirect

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