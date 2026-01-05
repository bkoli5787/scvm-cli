package python

import (
	"bufio"
	"bytes"
	"path/filepath"
	"scvm-cli/internal/core"
	"strings"
)

type RequirementsParser struct{}

// Fungsi bawaan (JANGAN DIHAPUS agar interface tetap jalan)
func (p *RequirementsParser) IsSupported(filename string) bool {
	return filepath.Base(filename) == "requirements.txt"
}

func (p *RequirementsParser) GetEcosystem() core.Ecosystem {
	return core.EcosystemPyPI
}

// Logika Parse yang sudah diperbaiki (Fix Bug Backslash & Cleanup)
func (p *RequirementsParser) Parse(filePath string, content []byte) ([]core.Dependency, error) {
	var deps []core.Dependency
	scanner := bufio.NewScanner(bytes.NewReader(content))

	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())

		// 1. Skip komentar dan baris kosong
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}

		// 2. FIX BUG: Hapus Backslash (\) di akhir baris
		// Ini yang menyebabkan versi terbaca "43.0.1 \"
		line = strings.TrimSuffix(line, "\\")
		line = strings.TrimSpace(line)

		// 3. Parsing "name==version"
		if strings.Contains(line, "==") {
			parts := strings.SplitN(line, "==", 2)
			name := strings.TrimSpace(parts[0])
			rawVersion := parts[1]

			// 4. CLEANUP VERSION (PENTING!)
			// Hapus environment markers (setelah tanda ;)
			if idx := strings.Index(rawVersion, ";"); idx != -1 {
				rawVersion = rawVersion[:idx]
			}
			// Hapus inline comments (setelah tanda #)
			if idx := strings.Index(rawVersion, "#"); idx != -1 {
				rawVersion = rawVersion[:idx]
			}
			
			// Bersihkan spasi sisa
			version := strings.TrimSpace(rawVersion)
			version = strings.TrimSuffix(version, "\\") // Double check cleaning

			if name != "" && version != "" {
				deps = append(deps, core.Dependency{
					Name:      name,
					Version:   version,
					Ecosystem: core.EcosystemPyPI,
					FilePath:  filePath, // <--- Tetap pakai FilePath sesuai kode aslimu
				})
			}
		}
	}

	return deps, scanner.Err()
}