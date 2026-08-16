package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

// Catalog maps a shared object name to the package that ships it.
type Catalog map[string]string

// catalogDocument is the wire shape served by the catalog endpoint.
type catalogDocument struct {
	Sonames map[string]string `json:"sonames"`
}

var httpClient = &http.Client{Timeout: 5 * time.Second}

// fetchCatalog downloads and decodes a soname catalog from rawURL.
func fetchCatalog(rawURL string) (Catalog, error) {
	if _, err := url.ParseRequestURI(rawURL); err != nil {
		return nil, fmt.Errorf("catalog url: %w", err)
	}
	resp, err := httpClient.Get(rawURL)
	if err != nil {
		return nil, fmt.Errorf("catalog fetch: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("catalog fetch: unexpected status %s", resp.Status)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, fmt.Errorf("catalog read: %w", err)
	}
	var doc catalogDocument
	if err := json.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("catalog decode: %w", err)
	}
	if len(doc.Sonames) == 0 {
		return nil, fmt.Errorf("catalog decode: no sonames")
	}
	return Catalog(doc.Sonames), nil
}
