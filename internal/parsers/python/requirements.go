package python

import (
	"bufio"
	"bytes"
	"path/filepath"
	"scvm-cli/internal/core"
	"strings"
)

type RequirementsParser struct{}

func (p *RequirementsParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "requirements.txt"
}

func (p *RequirementsParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemPyPI
}

func (p *RequirementsParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var deps []core.Dependency
	scanner := bufio.NewScanner(bytes.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		line = strings.TrimSuffix(line, "\\")
		line = strings.TrimSpace(line)

		if strings.Contains(line, "==") {
			parts := strings.SplitN(line, "==", 2)
			name := strings.TrimSpace(parts[0])
			rawVersion := parts[1]

			if idx := strings.Index(rawVersion, ";"); idx != -1 {
				rawVersion = rawVersion[:idx]
			}
			if idx := strings.Index(rawVersion, "#"); idx != -1 {
				rawVersion = rawVersion[:idx]
			}
			
			version := strings.TrimSpace(rawVersion)
			version = strings.TrimSuffix(version, "\\")

			if name != "" && version != "" {
				deps = append(deps, core.Dependency{
					Name:      name,
					Version:   version,
					Ecosystem: core.EcosystemPyPI,
					FilePath:  filePath,
				})
			}
		}
	}

	return deps, scanner.Err()
}