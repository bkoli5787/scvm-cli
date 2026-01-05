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

	// State machine sederhana
	inSpecs := false

	for scanner.Scan() {
		line := scanner.Text() // Jangan trim dulu untuk cek indentasi

		// 1. Deteksi blok "specs:" (tempat list library berada)
		if strings.TrimSpace(line) == "specs:" {
			inSpecs = true
			continue
		}

		// Jika ketemu section lain (tidak ada indentasi), berhenti baca specs
		if inSpecs && line != "" && !strings.HasPrefix(line, " ") {
			inSpecs = false
		}

		if inSpecs {
			trimmed := strings.TrimSpace(line)
			if trimmed == "" {
				continue
			}

			// Format Gemfile.lock biasanya:
			//     railties (7.0.4.3)
			//       actionpack (= 7.0.4.3)  <-- Ini sub-dependency, kita skip
			
			// Kita hanya ambil level utama (biasanya indentasi 4 spasi)
			// Tapi untuk simplifikasi, kita ambil baris yang punya format "nama (versi)"
			
			if strings.Contains(trimmed, "(") && strings.Contains(trimmed, ")") {
				parts := strings.Split(trimmed, " (")
				if len(parts) < 2 {
					continue
				}

				name := parts[0]
				rawVersion := strings.TrimSuffix(parts[1], ")")
				
				// Kadang versi ada koma, misal (1.2.3, 1.2.4). Ambil yg pertama aja.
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