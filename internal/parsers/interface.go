package parsers

import "scvm-cli/internal/core"

// PackageParser adalah interface yang harus diimplementasikan oleh setiap parser bahasa (PHP, Go, JS, dll)
type PackageParser interface {
	// Parse menerima konten file (byte) dan mengembalikan list dependensi
	Parse(filePath string, content []byte) ([]core.Dependency, error)
	
	// IsSupported mengecek apakah nama file ini bisa diproses oleh parser ini
	// Contoh: parser PHP akan return true jika filename == "composer.lock"
	IsSupported(filename string) bool
	
	// GetEcosystem mengembalikan jenis ekosistem parser ini
	GetEcosystem() core.Ecosystem
}