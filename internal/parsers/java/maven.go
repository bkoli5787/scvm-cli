package java

import (
	"encoding/xml"
	"path/filepath"
	"scvm-cli/internal/core"
)

type MavenParser struct{}

// Struktur XML pom.xml sederhana
type project struct {
	Dependencies []dependency `xml:"dependencies>dependency"`
}

type dependency struct {
	GroupId    string `xml:"groupId"`
	ArtifactId string `xml:"artifactId"`
	Version    string `xml:"version"`
}

func (p *MavenParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "pom.xml"
}

func (p *MavenParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemMaven
}

func (p *MavenParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var proj project
	if err := xml.Unmarshal(content, &proj); err != nil {
		return nil, err
	}

	var deps []core.Dependency
	for _, d := range proj.Dependencies {
		// Maven dependency name format: groupId:artifactId
		// OSV biasanya mengenali format ini
		fullName := d.GroupId + ":" + d.ArtifactId
		
		// Skip jika version kosong (biasanya inherited dari parent pom, handling ini kompleks)
		if d.Version == "" {
			continue 
		}

		deps = append(deps, core.Dependency{
			Name:      fullName,
			Version:   d.Version,
			Ecosystem: core.EcosystemMaven,
			FilePath:  filePath,
		})
	}

	return deps, nil
}