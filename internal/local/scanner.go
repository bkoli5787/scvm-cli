package local

import (
	"os"
	"path/filepath"
)

// ScanDirectory mencari file target di dalam folder lokal secara rekursif
func ScanDirectory(rootPath string, targetFiles []string) (map[string]string, error) {
	results := make(map[string]string)

	// Konversi targetFiles ke map biar pencariannya cepat
	targets := make(map[string]bool)
	for _, t := range targetFiles {
		targets[t] = true
	}

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		// 1. Optimasi: Skip folder sampah (node_modules, vendor, .git)
		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == "vendor" || d.Name() == ".git" || d.Name() == ".idea" {
				return filepath.SkipDir
			}
		}

		// 2. Cek apakah file ini adalah target (misal: package.json)
		if !d.IsDir() && targets[d.Name()] {
			// Simpan path. Value-nya "LOCAL" sebagai penanda ini file lokal
			results[path] = "LOCAL"
		}

		return nil
	})

	return results, err
}