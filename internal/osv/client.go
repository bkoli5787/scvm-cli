package osv

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"scvm-cli/internal/core"
	"scvm-cli/internal/logger"
	"sync"
	"time"
)

const (
	OsvApiUrl     = "https://api.osv.dev/v1/querybatch"
	OsvDetailBase = "https://api.osv.dev/v1/vulns/%s"
)

type Client struct {
	httpClient       *http.Client
	cache            map[string][]core.Vulnerability
	cacheMutex       sync.RWMutex
	vulnIdCache      map[string]core.Vulnerability
	vulnIdCacheMutex sync.RWMutex
}

func NewClient() *Client {
	return &Client{
		httpClient:  &http.Client{Timeout: 30 * time.Second},
		cache:       make(map[string][]core.Vulnerability),
		vulnIdCache: make(map[string]core.Vulnerability),
	}
}

// Helper untuk mengekstrak Fixed Version dari raw data OSV
func extractFixedVersion(raw OsvVuln) string {
	for _, aff := range raw.Affected {
		for _, rng := range aff.Ranges {
			for _, evt := range rng.Events {
				if evt.Fixed != "" {
					return evt.Fixed
				}
			}
		}
	}
	return ""
}

func (c *Client) fetchVulnDetail(vulnID string) (core.Vulnerability, error) {
	c.vulnIdCacheMutex.RLock()
	if v, found := c.vulnIdCache[vulnID]; found {
		c.vulnIdCacheMutex.RUnlock()
		return v, nil
	}
	c.vulnIdCacheMutex.RUnlock()

	// logger.Debug("Fetching details for VulnID: %s", vulnID) // Optional log

	url := fmt.Sprintf(OsvDetailBase, vulnID)
	resp, err := c.httpClient.Get(url)
	if err != nil {
		return core.Vulnerability{ID: vulnID, Severity: "UNKNOWN"}, err
	}
	defer resp.Body.Close()

	var rawVuln OsvVuln
	if err := json.NewDecoder(resp.Body).Decode(&rawVuln); err != nil {
		return core.Vulnerability{ID: vulnID, Severity: "UNKNOWN"}, err
	}

	v := c.mapRawToCore(rawVuln)

	c.vulnIdCacheMutex.Lock()
	c.vulnIdCache[vulnID] = v
	c.vulnIdCacheMutex.Unlock()

	return v, nil
}

func (c *Client) mapRawToCore(rawVuln OsvVuln) core.Vulnerability {
	v := core.Vulnerability{
		ID:           rawVuln.ID,
		Summary:      rawVuln.Summary,
		Details:      rawVuln.Details,
		Severity:     "UNKNOWN",
		FixedVersion: extractFixedVersion(rawVuln),
	}

	if rawVuln.DatabaseSpecific != nil {
		if sev, ok := rawVuln.DatabaseSpecific["severity"].(string); ok {
			v.Severity = sev
		}
	}
	if v.Severity == "UNKNOWN" && len(rawVuln.Severity) > 0 {
		v.Severity = rawVuln.Severity[0].Score
	}

	if v.Summary == "" {
		if len(v.Details) > 60 {
			v.Summary = v.Details[:57] + "..."
		} else if len(v.Details) > 0 {
			v.Summary = v.Details
		} else {
			v.Summary = "Vulnerability Detected"
		}
	}

	for _, ref := range rawVuln.References {
		v.References = append(v.References, ref.URL)
	}
	
	return v
}

func (c *Client) CheckBatch(deps []core.Dependency) ([]core.ResultItem, error) {
	if len(deps) == 0 {
		return nil, nil
	}
	
	logger.Debug("Checking %d dependencies against OSV Database...", len(deps))

	var queries []Query
	var queryIndices []int
	var results []core.ResultItem

	c.cacheMutex.RLock()
	for i, dep := range deps {
		cacheKey := fmt.Sprintf("%s:%s:%s", dep.Ecosystem, dep.Name, dep.Version)
		if cachedVulns, found := c.cache[cacheKey]; found {
			for _, v := range cachedVulns {
				results = append(results, core.ResultItem{
					Dependency:    dep,
					Vulnerability: v,
				})
			}
		} else {
			queries = append(queries, Query{
				Package: Package{
					Name:      dep.Name,
					Ecosystem: string(dep.Ecosystem),
				},
				Version: dep.Version,
			})
			queryIndices = append(queryIndices, i)
		}
	}
	c.cacheMutex.RUnlock()

	if len(queries) == 0 {
		logger.Debug("All dependencies found in cache!")
		return results, nil
	}

	logger.Debug("Sending Batch Query for %d items (Cache Miss)", len(queries))

	payload := BatchQuery{Queries: queries}
	jsonPayload, _ := json.Marshal(payload)

	resp, err := c.httpClient.Post(OsvApiUrl, "application/json", bytes.NewBuffer(jsonPayload))
	if err != nil {
		logger.Debug("OSV API Request Failed: %v", err)
		return nil, err
	}
	defer resp.Body.Close()

	var batchResp BatchResponse
	if err := json.NewDecoder(resp.Body).Decode(&batchResp); err != nil {
		return nil, err
	}

	c.cacheMutex.Lock()
	defer c.cacheMutex.Unlock()

	hydrationCount := 0
	for i, res := range batchResp.Results {
		originalDepIndex := queryIndices[i]
		originalDep := deps[originalDepIndex]
		var mappedVulns []core.Vulnerability

		for _, rawVuln := range res.Vulns {
			isLite := rawVuln.Summary == "" && rawVuln.DatabaseSpecific == nil && len(rawVuln.Severity) == 0
			
			var v core.Vulnerability
			if isLite {
				hydrationCount++
				fullData, err := c.fetchVulnDetail(rawVuln.ID)
				if err == nil {
					v = fullData
				} else {
					v = core.Vulnerability{ID: rawVuln.ID, Severity: "ERROR", Summary: "Fetch Failed"}
				}
			} else {
				v = c.mapRawToCore(rawVuln)
			}

			mappedVulns = append(mappedVulns, v)
			results = append(results, core.ResultItem{
				Dependency:    originalDep,
				Vulnerability: v,
			})
		}

		cacheKey := fmt.Sprintf("%s:%s:%s", originalDep.Ecosystem, originalDep.Name, originalDep.Version)
		c.cache[cacheKey] = mappedVulns
	}

	if hydrationCount > 0 {
		logger.Debug("Hydrated details for %d vulnerabilities", hydrationCount)
	}

	return results, nil
}