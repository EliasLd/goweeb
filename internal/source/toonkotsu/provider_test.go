package toonkotsu

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	sourcetypes "github.com/EliasLd/goweeb/internal/source/types"
)

func TestNew(t *testing.T) {
	cases := []struct {
		name         string
		customDomain string
		expected     string
	}{
		{
			name:     "default domain",
			expected: "https://toonkotsu.com",
		},
		{
			name:         "whitespace falls back to default",
			customDomain: "   ",
			expected:     "https://toonkotsu.com",
		},
		{
			name:         "custom domain is trimmed",
			customDomain: "  https://mirror.example.org  ",
			expected:     "https://mirror.example.org",
		},
		{
			name:         "trailing slash is trimmed",
			customDomain: "https://mirror.example.org/",
			expected:     "https://mirror.example.org",
		},
	}

	for _, testCase := range cases {
		t.Run(testCase.name, func(t *testing.T) {
			provider := New(testCase.customDomain)

			if provider.domain != testCase.expected {
				t.Errorf(
					"expected domain %q, got %q",
					testCase.expected,
					provider.domain,
				)
			}
		})
	}
}

func TestName(t *testing.T) {
	provider := New("")

	if provider.Name() != "toonkotsu" {
		t.Errorf(
			"expected name toonkotsu, got %q",
			provider.Name(),
		)
	}
}

func TestSearch(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/search": jsonRoute(
			`{"items":[{"id":"wqk4fp95b","title":"Black Clover",` +
				`"cover":"9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg"}]}`,
		),
	})

	results, err := provider.Search("black clover", nil)
	if err != nil {
		t.Fatalf("Search() error: %v", err)
	}

	if len(results) != 1 {
		t.Fatalf("expected 1 result, got %d", len(results))
	}

	if results[0].Title != "Black Clover" ||
		results[0].URL != provider.domain+"/manga/wqk4fp95b" {
		t.Errorf(
			"unexpected result: %q / %q",
			results[0].Title,
			results[0].URL,
		)
	}

	if results[0].CoverURL !=
		provider.domain+"/api/cover/wqk4fp95b/9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("unexpected cover: %q", results[0].CoverURL)
	}
}

func TestSearchErrorPropagation(t *testing.T) {
	provider := newTestProvider(t, nil)

	_, err := provider.Search("anything", nil)
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestGetPageImageURLs(t *testing.T) {
	provider := newTestProvider(t, nil)

	imageURLs, err := provider.GetPageImageURLs(
		provider.domain+"/read/wqk4fp95b~x~zuil4tm7cpdh~ch0001#p=2",
		nil,
	)
	if err != nil {
		t.Fatalf("GetPageImageURLs() error: %v", err)
	}

	upload := "wqk4fp95b~x~zuil4tm7cpdh~ch0001"

	expected := []string{
		provider.domain + "/api/page/" + upload + "/data/0",
		provider.domain + "/api/page/" + upload + "/data/1",
	}

	for i, want := range expected {
		if imageURLs[i] != want {
			t.Errorf("imageURLs[%d] = %q, want %q", i, imageURLs[i], want)
		}
	}
}

func TestGetPageImageURLsInvalidEntryURL(t *testing.T) {
	provider := newTestProvider(t, nil)

	_, err := provider.GetPageImageURLs(
		provider.domain+"/not-a-chapter/471959",
		nil,
	)
	if err == nil {
		t.Fatal("expected an error for an unexpected entry URL")
	}
}

func TestDecodeImageDataPassesThroughPlainPages(t *testing.T) {
	provider := New("")

	decoded, ok := provider.DecodeImageData(
		provider.domain+"/api/cover/wqk4fp95b/cover.jpg",
		[]byte("anything"),
	)

	if ok || decoded != nil {
		t.Errorf(
			"expected the page to pass through, got %v / %v",
			decoded,
			ok,
		)
	}
}

// Compile-time: the optional decode capability is wired.
var _ sourcetypes.ImageDecoder = New("")

func TestImageRequestHeaders(t *testing.T) {
	provider := New("")

	headers := provider.ImageRequestHeaders()

	// The downloader's default bare "Mozilla/5.0" is rejected.
	if headers["User-Agent"] == "Mozilla/5.0" {
		t.Error("expected the bare default UA to be overridden")
	}

	if headers["User-Agent"] == "" {
		t.Error("expected a full browser user agent")
	}
}

// Compile-time: the image request headers capability is wired.
var _ sourcetypes.ImageRequestConfigurer = New("")

func TestWorkMetadata(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/titles": jsonRoute(`{"items":[{` +
			`"id":"wqk4fp95b",` +
			`"title":"Black Clover",` +
			`"cover":"9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg",` +
			`"authors":["Yuuki Tabata"],` +
			`"artists":["Yuuki Tabata"],` +
			`"tagNames":["Action","Supernatural"],` +
			`"originalLanguage":"ja",` +
			`"year":2015}]}`),
		"/manga/wqk4fp95b": textRoute(
			`<meta property="og:description" content="Young Asta was born with no magic ability.">`,
		),
	})

	metadata, err := provider.WorkMetadata(
		provider.domain+"/manga/wqk4fp95b",
		nil,
	)
	if err != nil {
		t.Fatalf("WorkMetadata() error: %v", err)
	}

	if metadata.Author != "Yuuki Tabata" {
		t.Errorf("author = %q", metadata.Author)
	}

	if len(metadata.Tags) != 2 {
		t.Errorf("tags = %+v", metadata.Tags)
	}

	if metadata.Year != 2015 {
		t.Errorf("year = %d", metadata.Year)
	}

	if metadata.CoverURL !=
		provider.domain+"/api/cover/wqk4fp95b/9d9ac62248e9deb5a90fbf4ac6c954612fd03535.jpg" {
		t.Errorf("cover = %q", metadata.CoverURL)
	}

	if metadata.Description != "Young Asta was born with no magic ability." {
		t.Errorf("description = %q", metadata.Description)
	}
}

func TestWorkMetadataPropagation(t *testing.T) {
	provider := newTestProvider(t, nil)

	_, err := provider.WorkMetadata(
		provider.domain+"/not-a-title/bm0ssx",
		nil,
	)
	if err == nil {
		t.Fatal("expected an error")
	}
}

func TestListVolumes(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/chapters/wqk4fp95b": jsonRoute(`{"chapters":[` +
			`{"id":"wqk4fp95b~x~u2~ch0002","number":"2","volume":"7","pages":16,"also":[]},` +
			`{"id":"wqk4fp95b~x~u1~ch0001","number":"1","volume":"07","pages":15,"also":[]},` +
			`{"id":"wqk4fp95b~x~u3~ch0003","number":"3","volume":null,"pages":15,"also":[]}]}`),
		"/api/titles": jsonRoute(`{"items":[{"id":"wqk4fp95b","title":"Black Clover"}]}`),
	})

	work, volumes, err := provider.ListVolumes(
		provider.domain+"/manga/wqk4fp95b",
		"",
		nil,
	)
	if err != nil {
		t.Fatalf("ListVolumes() error: %v", err)
	}

	if work.Title != "Black Clover" || work.Kind != sourcetypes.ItemVolume {
		t.Errorf(
			"unexpected work: %q / %d",
			work.Title,
			work.Kind,
		)
	}

	if len(volumes) != 1 {
		t.Fatalf("expected 1 volume, got %d", len(volumes))
	}

	if volumes[0].Number != "7" {
		t.Errorf("volume number = %q, want 7", volumes[0].Number)
	}

	if len(volumes[0].Entries) != 2 ||
		volumes[0].Entries[0].Number.String() != "1" {
		t.Errorf(
			"unexpected volume entries: %+v",
			volumes[0].Entries,
		)
	}
}

func TestListVolumesNoVolumeData(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/chapters/wbare1": jsonRoute(
			`{"chapters":[{"id":"wbare1~x~u1~ch0001","number":"1","volume":null,"pages":15,"also":[]}]}`,
		),
		"/api/titles": jsonRoute(`{"items":[{"id":"wbare1","title":"Bare"}]}`),
	})

	_, volumes, err := provider.ListVolumes(
		provider.domain+"/manga/wbare1",
		"",
		nil,
	)
	if err != nil {
		t.Fatalf("ListVolumes() error: %v", err)
	}

	// Untagged works keep chapter mode: an empty volume listing
	// makes the app's volume probe fall back harmlessly.
	if len(volumes) != 0 {
		t.Errorf("expected no volumes, got %d", len(volumes))
	}
}

// Compile-time: the volume capability is wired.
var _ sourcetypes.VolumeLister = New("")

func TestListScanPaths(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/titles": jsonRoute(
			`{"items":[{"id":"wqk4fp95b","title":"Black Clover","chapters":393}]}`,
		),
	})

	items, err := provider.ListScanPaths(
		provider.domain+"/manga/wqk4fp95b",
		nil,
	)
	if err != nil {
		t.Fatalf("ListScanPaths() error: %v", err)
	}

	if len(items) != 1 {
		t.Fatalf("expected the one listing, got %d paths", len(items))
	}

	// The value rides the work id so the app's auto-select keeps
	// a non-cancelled selection.
	if items[0].Label != "Toonkotsu (393 chapters)" || items[0].Value != "wqk4fp95b" {
		t.Errorf(
			"unexpected listing path: %q / %q",
			items[0].Label,
			items[0].Value,
		)
	}
}

func TestListScanPathsInvalidWorkURL(t *testing.T) {
	provider := newTestProvider(t, nil)

	_, err := provider.ListScanPaths(
		provider.domain+"/not-a-title/bm0ssx",
		nil,
	)
	if err == nil {
		t.Fatal("expected an error for an unexpected work URL")
	}
}

func TestListEntries(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/chapters/wqk4fp95b": jsonRoute(`{"chapters":[` +
			`{"id":"wqk4fp95b~x~u1~ch0001","number":"1","title":"The Boy's Vow","pages":55,"also":[` +
			`"wqk4fp95b~x~u2~ch0001"]},` +
			`{"id":"wqk4fp95b~x~u3~ch0002","number":"2","title":"","pages":18,"also":[]}]}`),
		"/api/titles": jsonRoute(`{"items":[{"id":"wqk4fp95b","title":"Black Clover"}]}`),
	})

	work, entries, err := provider.ListEntries(
		provider.domain+"/manga/wqk4fp95b",
		"",
		nil,
	)
	if err != nil {
		t.Fatalf("ListEntries() error: %v", err)
	}

	if work.Title != "Black Clover" {
		t.Errorf("unexpected work title: %q", work.Title)
	}

	if work.Kind != sourcetypes.ItemChapter {
		t.Errorf("unexpected work kind: %d", work.Kind)
	}

	if len(entries) != 2 {
		t.Fatalf("expected 2 entries, got %d", len(entries))
	}

	if entries[0].Number.String() != "1" || entries[0].Label != "The Boy's Vow" {
		t.Errorf(
			"unexpected first entry: %q / %q",
			entries[0].Number.String(),
			entries[0].Label,
		)
	}

	// The entry URL stays opaque: it is what the new URL shape
	// carries, with the page count in the fragment.
	expectedURL := provider.domain + "/read/wqk4fp95b~x~u1~ch0001#p=55"

	if entries[0].URL != expectedURL {
		t.Errorf("expected URL %q, got %q", expectedURL, entries[0].URL)
	}

	if entries[1].Number.String() != "2" || entries[1].Label != "Chapter 2" {
		t.Errorf("unexpected second entry: %q / %q", entries[1].Number.String(), entries[1].Label)
	}
}

func TestListEntriesEmptyListing(t *testing.T) {
	provider := newTestProvider(t, map[string]http.HandlerFunc{
		"/api/chapters/wbare1": jsonRoute(`{"chapters":[],"numbersReset":false}`),
		"/api/titles":          jsonRoute(`{"items":[{"id":"wbare1","title":"Bare"}]}`),
	})

	_, entries, err := provider.ListEntries(
		provider.domain+"/manga/wbare1",
		"",
		nil,
	)
	if err != nil {
		t.Fatalf("ListEntries() error: %v", err)
	}

	if len(entries) != 0 {
		t.Errorf("expected no entries, got %d", len(entries))
	}
}

func TestListEntriesInvalidWorkURL(t *testing.T) {
	provider := newTestProvider(t, nil)

	_, _, err := provider.ListEntries(
		provider.domain+"/not-a-title/bm0ssx",
		"",
		nil,
	)
	if err == nil {
		t.Fatal("expected an error for an unexpected work URL")
	}
}

func newTestProvider(
	t *testing.T,
	handlers map[string]http.HandlerFunc,
) *Provider {
	t.Helper()

	mux := http.NewServeMux()

	for path, handler := range handlers {
		mux.HandleFunc(path, handler)
	}

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return New(server.URL)
}

func jsonRoute(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		_, _ = fmt.Fprint(w, body)
	}
}

func textRoute(body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")

		_, _ = fmt.Fprint(w, body)
	}
}
