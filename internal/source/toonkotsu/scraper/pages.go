package toonkotsuscraper

import (
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
)

// pagePath is the full-page route: zero-based indices, each answer
// carrying a redirect to the site's expiring image host. The reader
// shell for an entry (the /read/ page) is never fetched.
const pagePath = "/api/page/"

// GetPageImageURLs resolves the ordered full-page URLs of one
// chapter entry.
//
// The entry URL embeds the listing's page count in its fragment;
// pages address as {pagePath}{upload}/data/{n}, zero-based. The
// count is the site's own figure at listing time — a stale one
// surfaces as the downloader's 404 on the first missing page.
func GetPageImageURLs(
	domain string,
	entryURL string,
	log *logger.Logger,
) ([]string, error) {
	upload, pages, err := chapterFromURL(entryURL)
	if err != nil {
		return nil, err
	}

	urls := make([]string, 0, pages)

	for page := range pages {
		urls = append(
			urls,
			domain+pagePath+upload+"/data/"+strconv.Itoa(page),
		)
	}

	if log != nil {
		log.Debug("Found %d toonkotsu page images\n", pages)
	}

	return urls, nil
}

// chapterFromURL splits a chapter entry URL into its upload id and
// page count.
//
// Expected shape: {domain}/read/{upload}#p={count} — the count rides
// the fragment, which a downloader never sends on the wire.
// Chapter URLs saved before the site relaunch (/manga/chapter/{ids})
// no longer resolve anywhere on the new API and are refused.
func chapterFromURL(entryURL string) (string, int, error) {
	parsed, err := url.Parse(strings.TrimSpace(entryURL))
	if err != nil {
		return "", 0, fmt.Errorf(
			"invalid toonkotsu chapter URL %q: %w",
			entryURL,
			err,
		)
	}

	path := strings.TrimSuffix(parsed.Path, "/")

	// Expected: ["", "read", "{upload}"]
	segments := strings.Split(path, "/")

	if len(segments) != 3 || segments[1] != "read" {
		return "", 0, fmt.Errorf(
			"unexpected toonkotsu chapter URL: %q "+
				"(chapter URLs saved before the site relaunch "+
				"need the series re-added)",
			entryURL,
		)
	}

	upload := strings.TrimSpace(segments[2])

	counts, err := url.ParseQuery(parsed.Fragment)
	if err != nil || counts.Get("p") == "" {
		return "", 0, fmt.Errorf(
			"toonkotsu chapter URL without a page count: %q",
			entryURL,
		)
	}

	pages, err := strconv.Atoi(counts.Get("p"))
	if err != nil || pages <= 0 {
		return "", 0, fmt.Errorf(
			"toonkotsu chapter URL carries an unusable page count: %q",
			entryURL,
		)
	}

	return upload, pages, nil
}
