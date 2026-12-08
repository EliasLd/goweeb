package toonkotsuscraper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetWorkMetadata(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/api/titles" {
			_, _ = fmt.Fprint(w, `{"items":[{`+
				`"id":"wqk4fp95b",`+
				`"title":"Black Clover",`+
				`"cover":"9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg",`+
				`"authors":["Yuuki Tabata"],`+
				`"artists":["Yuuki Tabata"],`+
				`"tagNames":["Action","Supernatural"],`+
				`"originalLanguage":"ja",`+
				`"year":2015}]}`)

			return
		}

		if r.URL.Path == "/manga/wqk4fp95b" {
			_, _ = fmt.Fprint(w, `<html><head>`+
				`<meta property="og:title" content="Black Clover">`+
				`<meta property="og:description" content="Young Asta was born with no magic ability.">`+
				`</head><body></body></html>`)

			return
		}

		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	metadata, err := GetWorkMetadata(server.URL, "wqk4fp95b", nil)
	if err != nil {
		t.Fatalf("GetWorkMetadata() error: %v", err)
	}

	if metadata.Author != "Yuuki Tabata" || metadata.Artist != "Yuuki Tabata" {
		t.Errorf("people = %q / %q", metadata.Author, metadata.Artist)
	}

	if metadata.Description != "Young Asta was born with no magic ability." {
		t.Errorf("description = %q", metadata.Description)
	}

	if metadata.CoverURL !=
		server.URL+"/api/cover/wqk4fp95b/9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("cover = %q", metadata.CoverURL)
	}

	if len(metadata.Tags) != 2 || metadata.Year != 2015 || metadata.OriginalLanguage != "ja" {
		t.Errorf("facts = %+v", metadata)
	}
}

func TestGetWorkMetadataJoinsSeveralPeople(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/api/titles" {
			_, _ = fmt.Fprint(w, `{"items":[{"id":"wduo1","authors":["A One","B Two"],"artists":[" ","B Two"]}]}`)

			return
		}

		http.NotFound(w, r)
	}))
	t.Cleanup(server.Close)

	metadata, err := GetWorkMetadata(server.URL, "wduo1", nil)
	if err != nil {
		t.Fatalf("GetWorkMetadata() error: %v", err)
	}

	if metadata.Author != "A One, B Two" {
		t.Errorf("author = %q", metadata.Author)
	}

	// Blank names never join the line.
	if metadata.Artist != "B Two" {
		t.Errorf("artist = %q", metadata.Artist)
	}
}

func TestGetWorkMetadataToleratesAPageFailure(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/api/titles" {
			_, _ = fmt.Fprint(w, `{"items":[{"id":"wlonely1","title":"Lonely"}]}`)

			return
		}

		// The work page is down; the rest still publishes.
		http.Error(w, "gone", http.StatusGone)
	}))
	t.Cleanup(server.Close)

	metadata, err := GetWorkMetadata(server.URL, "wlonely1", nil)
	if err != nil {
		t.Fatalf("GetWorkMetadata() error: %v", err)
	}

	if metadata.Description != "" {
		t.Errorf("description = %q, want empty", metadata.Description)
	}
}

func TestGetWorkMetadataEmptyPayload(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		if r.URL.Path == "/api/titles" {
			_, _ = fmt.Fprint(w, `{"items":[{"id":"wbare1","tagNames":[],"authors":[]}]}`)

			return
		}

		_, _ = fmt.Fprint(w, `<html><head></head></html>`)
	}))
	t.Cleanup(server.Close)

	metadata, err := GetWorkMetadata(server.URL, "wbare1", nil)
	if err != nil {
		t.Fatalf("GetWorkMetadata() error: %v", err)
	}

	if metadata.Author != "" || metadata.Tags != nil {
		t.Errorf("expected empty facts, got %+v", metadata)
	}
}

func TestGetWorkMetadataUnknownWork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[]}`)
	}))
	t.Cleanup(server.Close)

	_, err := GetWorkMetadata(server.URL, "wlonely1", nil)
	if err == nil || !strings.Contains(err.Error(), "is unknown") {
		t.Fatalf("error = %v, want an unknown-record failure", err)
	}
}
