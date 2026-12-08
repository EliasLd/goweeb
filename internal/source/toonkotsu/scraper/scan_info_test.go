package toonkotsuscraper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetScanPathsNamesTheSingleListing(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/api/titles" {
			_, _ = fmt.Fprint(w,
				`{"items":[{"id":"wqk4fp95b","title":"Black Clover","chapters":393}]}`,
			)

			return
		}

		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	items, err := GetScanPaths(
		server.URL,
		server.URL+"/manga/wqk4fp95b",
		nil,
	)
	if err != nil {
		t.Fatalf("GetScanPaths() error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected one path, got %d", len(items))
	}

	if items[0].Label != "Toonkotsu (393 chapters)" {
		t.Errorf("label = %q", items[0].Label)
	}

	// The value rides the work id so the app's auto-select keeps
	// a non-cancelled selection.
	if items[0].Value != "wqk4fp95b" {
		t.Errorf("value = %q", items[0].Value)
	}
}

func TestGetScanPathsSingularLabel(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w,
			`{"items":[{"id":"wsolo1","title":"Solo","chapters":1}]}`,
		)
	}))
	t.Cleanup(server.Close)

	items, err := GetScanPaths(
		server.URL,
		server.URL+"/manga/wsolo1",
		nil,
	)
	if err != nil {
		t.Fatalf("GetScanPaths() error: %v", err)
	}

	if items[0].Label != "Toonkotsu (1 chapter)" {
		t.Errorf("label = %q", items[0].Label)
	}
}

func TestGetScanPathsInvalidWorkURL(t *testing.T) {
	// An unexpected work URL fails before any fetch; the server is
	// only there for a well-formed flow that never happens.
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		http.NotFound(w, nil)
	}))
	t.Cleanup(server.Close)

	_, err := GetScanPaths(
		server.URL,
		server.URL+"/not-a-title/bm0ssx",
		nil,
	)
	if err == nil {
		t.Fatal("expected an error for an unexpected work URL")
	}
}
