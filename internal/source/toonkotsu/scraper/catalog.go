package toonkotsuscraper

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
)

// searchPath is the relevance search route. One fetch answers the
// strongest matches — the route caps its item list server-side
// (eight items in December 2026) and reads no page parameter, so
// there is nothing to walk.
const searchPath = "/api/search"

type searchResponse struct {
	Items []titleRecord `json:"items"`
}

// MangaResult is one search match: the work URL the later methods
// consume, plus the cover the search screen renders for free.
type MangaResult struct {
	Title    string
	URL      string
	CoverURL string
}

// SearchCatalog reads the search route once: adult works filter out
// and unusable rows skip defensively, leaving the results a user
// sees with the site's own switch off.
func SearchCatalog(
	domain string,
	query string,
	log *logger.Logger,
) ([]MangaResult, error) {
	body, err := callAPI(
		domain,
		"title search",
		searchPath,
		url.Values{"q": {query}},
		log,
	)
	if err != nil {
		return nil, err
	}

	var response searchResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return nil, fmt.Errorf(
			"failed to decode toonkotsu title search: %w",
			err,
		)
	}

	results := make([]MangaResult, 0, len(response.Items))

	for _, item := range response.Items {
		workID := strings.TrimSpace(item.ID)
		title := strings.TrimSpace(item.Title)

		if workID == "" || title == "" {
			if log != nil {
				log.Debug(
					"Skipping toonkotsu search row without id or title: %q\n",
					item.Title,
				)
			}

			continue
		}

		if item.Adult != nil && *item.Adult {
			if log != nil {
				log.Debug(
					"Skipping adult toonkotsu work %s\n",
					workID,
				)
			}

			continue
		}

		results = append(results, MangaResult{
			Title:    title,
			URL:      workURL(domain, workID),
			CoverURL: coverURL(domain, item),
		})
	}

	if log != nil {
		log.Debug(
			"Found %d toonkotsu search results for %q\n",
			len(results),
			query,
		)
	}

	return results, nil
}
