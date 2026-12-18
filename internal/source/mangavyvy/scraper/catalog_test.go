package mangavyvyscraper

import (
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"

	"github.com/EliasLd/goweeb/internal/logger"
)

func newTestLogger() *logger.Logger {
	return logger.New(io.Discard, logger.LevelInfo)
}

// Mirrors https://mangavyvy.com/search?q=. The v2 redesign serves
// results as "comic-card" articles whose title heading carries no
// semantic class, only its h3 tag.
const searchResultsPage = `<!DOCTYPE html>
<html>
<body>
	<div class="book-list">
		<article class="comic-card tw:group tw:relative tw:mb-4">
			<a href="/manga/one-piece-lqj66v1" class="tw:block tw:no-underline! tw:text-inherit">
				<img src="https://covers.test/thumbnail.png" title="One Piece" alt="One Piece">
				<h3 class="tw:mt-2 tw:text-sm tw:font-semibold">One Piece</h3>
				<p class="tw:text-xs">Ch. 1199</p>
			</a>
		</article>
		<article class="comic-card tw:group tw:relative tw:mb-4">
			<a href="/manga/one-piece-dj--boukyaku-countdown" class="tw:block tw:no-underline! tw:text-inherit">
				<img src="https://covers.test/other.png" title="Image-title-only card">
			</a>
		</article>
	</div>
</body>
</html>`

func TestSearchCatalogParsesTheRedesignedCards(t *testing.T) {
	var requests atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)

			w.Header().Set("Content-Type", "text/html; charset=UTF-8")
			_, _ = w.Write([]byte(searchResultsPage))
		},
	))
	defer server.Close()

	results, err := SearchCatalog(server.URL, "one piece", newTestLogger())
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if got := requests.Load(); got != 1 {
		t.Errorf("sent %d request(s), want 1", got)
	}

	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d (%v)", len(results), results)
	}

	// The title comes from the card's h3, not the link's text:
	// that way no chapter badge rides the label.
	if results[0].Title != "One Piece" {
		t.Errorf("title = %q, want %q", results[0].Title, "One Piece")
	}

	wantURL := server.URL + "/manga/one-piece-lqj66v1"
	if results[0].URL != wantURL {
		t.Errorf("URL = %q, want %q", results[0].URL, wantURL)
	}

	// A card carrying no text at all falls back to its href.
	if results[1].Title != "/manga/one-piece-dj--boukyaku-countdown" {
		t.Errorf(
			"fallback title = %q, want the href",
			results[1].Title,
		)
	}
}

func TestSearchCatalogNoResults(t *testing.T) {
	var requests atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			requests.Add(1)

			w.Header().Set("Content-Type", "text/html; charset=UTF-8")
			_, _ = w.Write([]byte("<html><body></body></html>"))
		},
	))
	defer server.Close()

	results, err := SearchCatalog(server.URL, "nothing matches", newTestLogger())
	if err != nil {
		t.Fatalf("SearchCatalog() error: %v", err)
	}

	if got := requests.Load(); got != 1 {
		t.Errorf("sent %d request(s), want 1", got)
	}

	// The provider reports no results as an empty list, not an error.
	if len(results) != 0 {
		t.Errorf("results = %v, want none", results)
	}
}
