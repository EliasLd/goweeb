package toonkotsuscraper

import (
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/EliasLd/goweeb/internal/logger"
)

func testDiscardLogger() *logger.Logger {
	return logger.New(io.Discard, logger.LevelInfo)
}

func TestSearchCatalogBuildsSiteURLs(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[`+
			`{"id":"wqk4fp95b","title":"Black Clover","cover":"9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg"},`+
			`{"id":"w3mswvp5p","title":"Black Clover (Pre-Serialization)","cover":null}]`+
			`,"page":0,"pages":1,"results":2,"total":2}`)
	}))
	t.Cleanup(server.Close)

	results, err := SearchCatalog(
		server.URL,
		"black clover",
		testDiscardLogger(),
	)
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}

	if results[0].URL != server.URL+"/manga/wqk4fp95b" {
		t.Errorf("unexpected work URL: %q", results[0].URL)
	}

	// The cover route addresses the record's cover file by id.
	if results[0].CoverURL !=
		server.URL+"/api/cover/wqk4fp95b/9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("unexpected cover URL: %q", results[0].CoverURL)
	}

	// A record without a cover leaves the field empty.
	if results[1].CoverURL != "" {
		t.Errorf("unexpected cover for a coverless record: %q", results[1].CoverURL)
	}
}

func TestSearchCatalogQueriesTheRoute(t *testing.T) {
	var gotQuery string

	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		gotQuery = r.URL.Query().Get("q")

		_, _ = fmt.Fprint(w, `{"items":[]}`)
	}))
	t.Cleanup(server.Close)

	if _, err := SearchCatalog(server.URL, "jujutsu kaisen", nil); err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if gotQuery != "jujutsu kaisen" {
		t.Errorf("query = %q", gotQuery)
	}
}

func TestSearchCatalogFiltersAdultWorks(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[`+
			`{"id":"wclean1","title":"Clean work"},`+
			`{"id":"wadult1","title":"Adult work","adult":true},`+
			`{"id":"wadult2","title":"Adult again","adult":true}]`+
			`,"page":0,"pages":1,"total":3}`)
	}))
	t.Cleanup(server.Close)

	results, err := SearchCatalog(server.URL, "anything", testDiscardLogger())
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if len(results) != 1 || results[0].URL != server.URL+"/manga/wclean1" {
		t.Errorf("expected only the clean work, got %+v", results)
	}
}

func TestSearchCatalogSkipsUnusableRows(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[`+
			`{"title":"No id"},`+
			`{"id":"wlonely1","title":""},`+
			`{"id":"wgood1","title":"Good"}]`+
			`,"page":0,"pages":1,"total":3}`)
	}))
	t.Cleanup(server.Close)

	results, err := SearchCatalog(server.URL, "anything", testDiscardLogger())
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if len(results) != 1 || results[0].URL != server.URL+"/manga/wgood1" {
		t.Errorf("expected only the usable row, got %+v", results)
	}
}

func TestSearchCatalogEmptyMatch(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[],"page":0,"pages":1,"results":0,"total":0}`)
	}))
	t.Cleanup(server.Close)

	results, err := SearchCatalog(server.URL, "zzzzzzzz", testDiscardLogger())
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if len(results) != 0 {
		t.Errorf("expected no results, got %d", len(results))
	}
}

func TestSearchCatalogMalformedPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":"not-a-list"}`)
	}))
	t.Cleanup(server.Close)

	_, err := SearchCatalog(server.URL, "anything", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to decode toonkotsu title search") {
		t.Fatalf("error = %v, want a decode failure", err)
	}
}

func TestSearchCatalogStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	_, err := SearchCatalog(server.URL, "anything", nil)
	if err == nil || !strings.Contains(err.Error(), "returned status 403") {
		t.Fatalf("error = %v, want a brand-named status failure", err)
	}
}
