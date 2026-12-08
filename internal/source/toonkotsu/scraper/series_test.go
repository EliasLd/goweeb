package toonkotsuscraper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestGetTitleRecord(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[{`+
			`"id":"wqk4fp95b",`+
			`"title":"Black Clover",`+
			`"cover":"9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg",`+
			`"authors":["Yuuki Tabata"],`+
			`"artists":["Yuuki Tabata"],`+
			`"tagNames":["Action","Fantasy"],`+
			`"originalLanguage":"ja",`+
			`"year":2015,`+
			`"chapters":393,`+
			`"suggestive":true,`+
			`"editions":{"o":"a8ce3755"}}]}`)
	}))
	t.Cleanup(server.Close)

	record, err := GetTitleRecord(server.URL, "wqk4fp95b", nil)
	if err != nil {
		t.Fatalf("GetTitleRecord() error: %v", err)
	}

	if record.Title != "Black Clover" || record.Year != 2015 || record.Chapters != 393 {
		t.Errorf("unexpected record: %+v", record)
	}

	if len(record.Tags) != 2 {
		t.Errorf("tags = %+v", record.Tags)
	}

	if record.Cover == nil || *record.Cover != "9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("cover = %v", record.Cover)
	}

	// The record fetches by id, not by whatever else arrives.
	if record.Adult != nil && *record.Adult {
		t.Error("expected the record to stay with the clean flow")
	}
}

func TestGetTitleRecordUnknownWork(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		_, _ = fmt.Fprint(w, `{"items":[]}`)
	}))
	t.Cleanup(server.Close)

	_, err := GetTitleRecord(server.URL, "wlonely1", nil)
	if err == nil || !strings.Contains(err.Error(), "is unknown") {
		t.Fatalf("error = %v, want an unknown-record failure", err)
	}
}

func TestWorkIDFromURL(t *testing.T) {
	tests := []struct {
		name    string
		workURL string
		want    string
		wantErr bool
	}{
		{
			name:    "canonical title page",
			workURL: "https://toonkotsu.com/manga/wqk4fp95b",
			want:    "wqk4fp95b",
		},
		{
			name:    "trailing slash",
			workURL: "https://toonkotsu.com/manga/wqk4fp95b/",
			want:    "wqk4fp95b",
		},
		{
			name:    "pre-relaunch title URL",
			workURL: "https://toonkotsu.com/title/wqk4fp95b-black-clover",
			want:    "wqk4fp95b",
		},
		{
			name:    "pre-relaunch URL, slug with dashes",
			workURL: "https://toonkotsu.com/title/wqk4fp95b-black-clover-tv-2",
			want:    "wqk4fp95b",
		},
		{
			name:    "wrong path segment",
			workURL: "https://toonkotsu.com/wrong/wqk4fp95b",
			wantErr: true,
		},
		{
			name:    "no id",
			workURL: "https://toonkotsu.com/manga/",
			wantErr: true,
		},
		{
			name:    "shorter path",
			workURL: "https://toonkotsu.com/manga",
			wantErr: true,
		},
		{
			name:    "invalid URL",
			workURL: "://toonkotsu.com/manga/wqk4fp95b",
			wantErr: true,
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := WorkIDFromURL(testCase.workURL)

			if testCase.wantErr {
				if err == nil {
					t.Fatalf("expected an error, got id %q", got)
				}

				return
			}

			if err != nil {
				t.Fatalf("WorkIDFromURL() error: %v", err)
			}

			if got != testCase.want {
				t.Errorf("id = %q, want %q", got, testCase.want)
			}
		})
	}
}

func TestCoverURL(t *testing.T) {
	record := titleRecord{
		ID:    "wqk4fp95b",
		Title: "Black Clover",
	}

	// A record without a cover carries none.
	if url := coverURL("https://toonkotsu.com", record); url != "" {
		t.Errorf("unexpected cover for a coverless record: %q", url)
	}

	blank := record
	blankValue := ""
	blank.Cover = &blankValue
	if url := coverURL("https://toonkotsu.com", blank); url != "" {
		t.Errorf("unexpected cover for a blank cover name: %q", url)
	}

	full := record
	fullValue := "9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg"
	full.Cover = &fullValue
	if url := coverURL("https://toonkotsu.com", full); url !=
		"https://toonkotsu.com/api/cover/wqk4fp95b/9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("cover = %q", url)
	}
}
