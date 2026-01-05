package osv

// --- Request Payload ---

type BatchQuery struct {
	Queries []Query `json:"queries"`
}

type Query struct {
	Package Package `json:"package"`
	Version string  `json:"version"`
}

type Package struct {
	Name      string `json:"name"`
	Ecosystem string `json:"ecosystem"`
}

// --- Response Payload ---

type BatchResponse struct {
	Results []BatchResult `json:"results"`
}

type BatchResult struct {
	Vulns []OsvVuln `json:"vulns,omitempty"`
}

type OsvVuln struct {
	ID               string                 `json:"id"`
	Summary          string                 `json:"summary"`
	Details          string                 `json:"details"`
	Severity         []Severity             `json:"severity"`
	References       []Reference            `json:"references"`
	DatabaseSpecific map[string]interface{} `json:"database_specific"`
	
	// Field baru untuk menangkap info versi
	Affected []Affected `json:"affected"`
}

type Affected struct {
	Ranges []Range `json:"ranges"`
}

type Range struct {
	Type   string  `json:"type"`
	Events []Event `json:"events"`
}

type Event struct {
	Fixed string `json:"fixed"`
}

type Severity struct {
	Type  string `json:"type"`
	Score string `json:"score"`
}

type Reference struct {
	Type string `json:"type"`
	URL  string `json:"url"`
}