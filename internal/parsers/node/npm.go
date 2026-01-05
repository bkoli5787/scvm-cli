package node

import (
	"encoding/json"
	"path/filepath"
	"scvm-cli/internal/core"
)

type NpmParser struct{}

type packageLock struct {
	Dependencies map[string]npmDependency `json:"dependencies"`
}

type npmDependency struct {
	Version string `json:"version"`
	// NPM bisa punya nested dependencies, tapi untuk MVP kita ambil level 1 dulu
	// atau gunakan rekursif jika ingin deep scan (opsional nanti)
}

func (p *NpmParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "package-lock.json"
}

func (p *NpmParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemNPM
}

func (p *NpmParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var lock packageLock
	if err := json.Unmarshal(content, &lock); err != nil {
		return nil, err
	}

	var deps []core.Dependency
	for name, details := range lock.Dependencies {
		deps = append(deps, core.Dependency{
			Name:      name,
			Version:   details.Version,
			Ecosystem: core.EcosystemNPM,
			FilePath:  filePath,
		})
	}

	return deps, nil
}