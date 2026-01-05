package local

import (
	"os"
	"path/filepath"
)

// ScanDirectory looks for target files in the given rootPath directory
// and its subdirectories, skipping certain unwanted folders.
// It returns a map where keys are the paths of found target files
// and values are set to "LOCAL".
func ScanDirectory(rootPath string, targetFiles []string) (map[string]string, error) {
	results := make(map[string]string)

	targets := make(map[string]bool)
	for _, t := range targetFiles {
		targets[t] = true
	}

	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if d.Name() == "node_modules" || d.Name() == "vendor" || d.Name() == ".git" || d.Name() == ".idea" {
				return filepath.SkipDir
			}
		}

		if !d.IsDir() && targets[d.Name()] {
			results[path] = "LOCAL"
		}

		return nil
	})

	return results, err
}