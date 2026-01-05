package ruby

import (
	"bufio"
	"bytes"
	"path/filepath"
	"scvm-cli/internal/core"
	"strings"
)

type GemfileParser struct{}

func (p *GemfileParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "gemfile.lock"
}

func (p *GemfileParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemRubyGems
}

func (p *GemfileParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var deps []core.Dependency
	scanner := bufio.NewScanner(bytes.NewReader(content))

	inSpecs := false

	for scanner.Scan() {
		line := scanner.Text()

		if strings.TrimSpace(line) == "specs:" {
			inSpecs = true
			continue
		}

		if inSpecs && line != "" && !strings.HasPrefix(line, " ") {
			inSpecs = false
		}

		if inSpecs {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}

			if strings.Contains(trimmed, "(") && strings.Contains(trimmed, ")") {
				parts := strings.Split(trimmed, " (")
				if len(parts) < 2 {
					continue
				}

				name := parts[0]
				rawVersion := strings.TrimSuffix(parts[1], ")")
				
				if strings.Contains(rawVersion, ",") {
					rawVersion = strings.Split(rawVersion, ",")[0]
				}

				deps = append(deps, core.Dependency{
					Name:      name,
					Version:   rawVersion,
					Ecosystem: core.EcosystemRubyGems,
					FilePath:  filePath,
				})
			}
		}
	}

	return deps, scanner.Err()
}