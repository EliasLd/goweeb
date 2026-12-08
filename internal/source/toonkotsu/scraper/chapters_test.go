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

// newListingServer serves one chapter listing per title id and one
// title record beside it, the way the listing flow reads both.
func newListingServer(
	t *testing.T,
	listings map[string]string,
	records map[string]string,
	queries *[]string,
) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		r *http.Request,
	) {
		header := func() {
			w.Header().Set("Content-Type", "application/json")
		}

		if r.URL.Path == "/api/titles" {
			ids := r.URL.Query()["ids"]

			if queries != nil {
				*queries = append(*queries, "titles:"+strings.Join(ids, ","))
			}

			header()

			if len(ids) > 0 {
				_, _ = fmt.Fprint(w, records[ids[0]])
			}

			return
		}

		titleID := strings.TrimPrefix(r.URL.Path, "/api/chapters/")

		if queries != nil {
			*queries = append(*queries, "chapters:"+titleID)
		}

		header()

		body, ok := listings[titleID]
		if !ok {
			http.NotFound(w, r)

			return
		}

		_, _ = fmt.Fprint(w, body)
	}))
	t.Cleanup(server.Close)

	return server
}

func TestListChaptersBuildsEntryURLs(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wqk4fp95b": `{"chapters":[` +
				`{"id":"wqk4fp95b~x~2pqm6inwk2xz~ch0392.5","number":"392.5","title":null,"pages":14},` +
				`{"id":"wqk4fp95b~x~zuil4tm7cpdh~ch0001","number":"1","title":"The Boy's Vow","pages":55},` +
				`{"id":"wqk4fp95b~x~dn77kv4shkdu~ch0002","number":"2","title":"","pages":18}` +
				`],"numbersReset":false}`,
		},
		map[string]string{
			"wqk4fp95b": `{"items":[{"id":"wqk4fp95b","title":"Black Clover","chapters":393}]}`,
		},
		nil,
	)

	title, chapters, err := ListChapters(server.URL, "wqk4fp95b", nil)
	if err != nil {
		t.Fatalf("ListChapters() error: %v", err)
	}

	if title != "Black Clover" {
		t.Errorf("title = %q", title)
	}

	// Reading order comes out of any payload order.
	if len(chapters) != 3 ||
		chapters[0].Number.String() != "1" ||
		chapters[1].Number.String() != "2" ||
		chapters[2].Number.String() != "392.5" {
		t.Fatalf("unexpected chapters: %+v", chapters)
	}

	// The named chapters keep their site name, the nameless ones
	// fall back to the number.
	if chapters[0].Label != "The Boy's Vow" ||
		chapters[1].Label != "Chapter 2" ||
		chapters[2].Label != "Chapter 392.5" {
		t.Errorf(
			"labels = %q / %q / %q",
			chapters[0].Label,
			chapters[1].Label,
			chapters[2].Label,
		)
	}

	// Each entry URL carries its upload and the listing's page
	// count in the fragment the pages step reads back.
	if chapters[0].URL !=
		server.URL+"/read/wqk4fp95b~x~zuil4tm7cpdh~ch0001#p=55" {
		t.Errorf("unexpected first entry URL: %q", chapters[0].URL)
	}

	if chapters[2].URL !=
		server.URL+"/read/wqk4fp95b~x~2pqm6inwk2xz~ch0392.5#p=14" {
		t.Errorf("unexpected last entry URL: %q", chapters[2].URL)
	}
}

func TestListChaptersRepeatedNumberKeepsMorePages(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wlegacy1": `{"chapters":[` +
				`{"id":"wlegacy1~x~upload1~ch0001","number":"1","pages":10},` +
				`{"id":"wlegacy1~x~upload2~ch0001","number":"1","pages":9},` +
				`{"id":"wlegacy1~x~upload3~ch0001","number":"1","pages":9}` +
				`]}`,
		},
		map[string]string{
			"wlegacy1": `{"items":[{"id":"wlegacy1","title":"Legacy"}]}`,
		},
		nil,
	)

	_, chapters, err := ListChapters(server.URL, "wlegacy1", nil)
	if err != nil {
		t.Fatalf("ListChapters() error: %v", err)
	}

	if len(chapters) != 1 ||
		chapters[0].URL != server.URL+"/read/wlegacy1~x~upload1~ch0001#p=10" {
		t.Fatalf("expected one entry keeping the fuller row, got %+v", chapters)
	}
}

func TestListChaptersSkipsUnusableRows(t *testing.T) {
	log := logger.New(io.Discard, logger.LevelDebug)
	server := newListingServer(
		t,
		map[string]string{
			"wdirty1": `{"chapters":[` +
				`{"number":"1"},` +
				`{"id":"wdirty1~x~upload2~ch0002","number":"not-a-number","pages":5},` +
				`{"id":"wdirty1~x~upload3~ch0003","number":"3","pages":5}` +
				`]}`,
		},
		map[string]string{
			"wdirty1": `{"items":[{"id":"wdirty1","title":"Dirty"}]}`,
		},
		nil,
	)

	_, chapters, err := ListChapters(server.URL, "wdirty1", log)
	if err != nil {
		t.Fatalf("ListChapters() error: %v", err)
	}

	if len(chapters) != 1 || chapters[0].Number.String() != "3" {
		t.Fatalf("expected one usable entry, got %+v", chapters)
	}
}

func TestListChaptersEmptyListing(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wsolo1": `{"chapters":[],"numbersReset":false}`,
		},
		map[string]string{
			"wsolo1": `{"items":[{"id":"wsolo1","title":"Solo"}]}`,
		},
		nil,
	)

	title, chapters, err := ListChapters(server.URL, "wsolo1", nil)
	if err != nil {
		t.Fatalf("ListChapters() error: %v", err)
	}

	if title != "Solo" || len(chapters) != 0 {
		t.Errorf("expected an empty chapter list, got %q / %d", title, len(chapters))
	}
}

func TestListChaptersFallsBackToTheSiteName(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wmute1": `{"chapters":[]}`,
		},
		map[string]string{
			"wmute1": `{"items":[{"id":"wmute1","title":""}]}`,
		},
		nil,
	)

	title, _, err := ListChapters(server.URL, "wmute1", nil)
	if err != nil {
		t.Fatalf("ListChapters() error: %v", err)
	}

	if title != "Toonkotsu" {
		t.Errorf("title = %q", title)
	}
}

func TestListChaptersMalformedPayload(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wbad1": `{"chapters":"nope"}`,
		},
		map[string]string{},
		nil,
	)

	_, _, err := ListChapters(server.URL, "wbad1", nil)
	if err == nil || !strings.Contains(err.Error(), "failed to decode toonkotsu chapter listing") {
		t.Fatalf("error = %v, want a decode failure", err)
	}
}

func TestListChaptersStatusError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(
		w http.ResponseWriter,
		_ *http.Request,
	) {
		http.Error(w, "forbidden", http.StatusForbidden)
	}))
	t.Cleanup(server.Close)

	_, _, err := ListChapters(server.URL, "wqk4fp95b", nil)
	if err == nil || !strings.Contains(err.Error(), "returned status 403") {
		t.Fatalf("error = %v, want a brand-named status failure", err)
	}
}
