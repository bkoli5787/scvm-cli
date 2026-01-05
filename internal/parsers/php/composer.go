package php

import (
	"encoding/json"
	"path/filepath"
	"scvm-cli/internal/core"
)

type ComposerParser struct{}

// Struct untuk memetakan JSON composer.lock
type composerLock struct {
	Packages    []composerPackage `json:"packages"`
	PackagesDev []composerPackage `json:"packages-dev"` // Kita scan juga dev-deps
}

type composerPackage struct {
	Name    string `json:"name"`
	Version string `json:"version"`
}

func (p *ComposerParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "composer.lock"
}

func (p *ComposerParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemPackagist
}

func (p *ComposerParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var lockFile composerLock
	if err := json.Unmarshal(content, &lockFile); err != nil {
		return nil, err
	}

	var deps []core.Dependency
	
	// Gabungkan packages main dan dev
	allPackages := append(lockFile.Packages, lockFile.PackagesDev...)

	for _, pkg := range allPackages {
		deps = append(deps, core.Dependency{
			Name:      pkg.Name,
			Version:   pkg.Version,
			Ecosystem: core.EcosystemPackagist,
			FilePath:  filePath,
		})
	}

	return deps, nil
}