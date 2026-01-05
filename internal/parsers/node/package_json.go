package node

import (
	"encoding/json"
	"path/filepath"
	"scvm-cli/internal/core"
	"strings"
)

type PackageJsonParser struct{}

// Struktur package.json beda dgn package-lock.json
// Di sini dependencies isinya map[string]string (bukan struct)
type packageJson struct {
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func (p *PackageJsonParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "package.json"
}

func (p *PackageJsonParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemNPM
}

func (p *PackageJsonParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var pkg packageJson
	if err := json.Unmarshal(content, &pkg); err != nil {
		return nil, err
	}

	var deps []core.Dependency
	
	// Fungsi helper untuk memproses map dependency
	processDeps := func(source map[string]string) {
		for name, version := range source {
			// Bersihkan simbol versioning (e.g. ^1.0.0 -> 1.0.0) agar OSV bisa baca
			cleanVersion := strings.TrimLeft(version, "^~>=<v")
			
			deps = append(deps, core.Dependency{
				Name:      name,
				Version:   cleanVersion,
				Ecosystem: core.EcosystemNPM,
				FilePath:  filePath,
			})
		}
	}

	processDeps(pkg.Dependencies)
	processDeps(pkg.DevDependencies) // Optional: Mau scan dev dependencies juga atau tidak

	return deps, nil
}