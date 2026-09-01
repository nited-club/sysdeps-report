package main

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestFetchCatalog(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write([]byte(`{"sonames":{"libssl.so.3":"libssl3"}}`))
	}))
	defer server.Close()

	catalog, err := fetchCatalog(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if catalog["libssl.so.3"] != "libssl3" {
		t.Fatalf("unexpected catalog: %v", catalog)
	}
}

func TestFetchCatalogStatus(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, "nope", http.StatusInternalServerError)
	}))
	defer server.Close()

	if _, err := fetchCatalog(server.URL); err == nil {
		t.Fatal("expected an error for a non-200 response")
	}
}

func TestFetchCatalogBadURL(t *testing.T) {
	if _, err := fetchCatalog("://bad"); err == nil {
		t.Fatal("expected an error for a malformed url")
	}
}
