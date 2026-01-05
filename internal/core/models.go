package core

// Ecosystem type
type Ecosystem string

const (
	EcosystemGo        Ecosystem = "Go"
	EcosystemNPM       Ecosystem = "npm"
	EcosystemPyPI      Ecosystem = "PyPI"
	EcosystemMaven     Ecosystem = "Maven"
	EcosystemPackagist Ecosystem = "Packagist"
	EcosystemCrates    Ecosystem = "crates.io"
	EcosystemRubyGems  Ecosystem = "RubyGems"
)

type Dependency struct {
	Name      string    `json:"name"`
	Version   string    `json:"version"`
	Ecosystem Ecosystem `json:"ecosystem"`
	FilePath  string    `json:"file_path"`
	Line      int       `json:"line"`
}

type Vulnerability struct {
	ID           string   `json:"id"`
	Summary      string   `json:"summary"`
	Details      string   `json:"details"`
	Severity     string   `json:"severity"`
	References   []string `json:"references"`
	FixedVersion string   `json:"fixed_version"` // <--- Field Baru
}

type ResultItem struct {
	Dependency    Dependency    `json:"dependency"`
	Vulnerability Vulnerability `json:"vulnerability"`
}

type ScanReport struct {
	RepoURL    string       `json:"repo_url"`
	TotalDeps  int          `json:"total_dependencies"`
	TotalVulns int          `json:"total_vulnerabilities"`
	Results    []ResultItem `json:"results"`
}