package toonkotsuscraper

import (
	"bytes"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
	sourcetypes "github.com/EliasLd/goweeb/internal/source/types"
	"github.com/PuerkitoBio/goquery"
)

// GetWorkMetadata reads one work's metadata: the structured fields
// off the title record, plus the description off the work page's
// OpenGraph meta. The record carries no description, and the full
// text rides the page's flight payload in a shape only the site's
// own scripts parse — the meta tag is the stable copy, truncated by
// the site with an ellipsis.
func GetWorkMetadata(
	domain string,
	titleID string,
	log *logger.Logger,
) (sourcetypes.Metadata, error) {
	record, err := GetTitleRecord(domain, titleID, log)
	if err != nil {
		return sourcetypes.Metadata{}, err
	}

	return sourcetypes.Metadata{
		Author:           joinNames(record.Authors),
		Artist:           joinNames(record.Artists),
		CoverURL:         coverURL(domain, record),
		Description:      workDescription(domain, titleID, log),
		Tags:             cleanTagList(record.Tags),
		OriginalLanguage: strings.TrimSpace(record.OriginalLanguage),
		Year:             record.Year,
	}, nil
}

// workDescription reads the work page's og:description meta tag.
// The description is a nicety, not a list the flow depends on: a
// page (or tag) that fails leaves it empty.
func workDescription(
	domain string,
	titleID string,
	log *logger.Logger,
) string {
	body, err := callPage(
		domain,
		"work page",
		"/manga/"+titleID,
		log,
	)
	if err != nil {
		if log != nil {
			log.Debug(
				"Reading the toonkotsu work page %s failed: %v\n",
				titleID,
				err,
			)
		}

		return ""
	}

	doc, err := goquery.NewDocumentFromReader(bytes.NewReader(body))
	if err != nil {
		if log != nil {
			log.Debug("Parsing the toonkotsu work page %s failed: %v\n", titleID, err)
		}

		return ""
	}

	description := strings.TrimSpace(
		doc.Find(`meta[property="og:description"]`).AttrOr("content", ""),
	)

	return description
}

// joinNames renders the payload's people arrays the way the other
// providers present theirs: one comma-joined line.
func joinNames(names []string) string {
	cleaned := make([]string, 0, len(names))

	for _, name := range names {
		name = strings.TrimSpace(name)
		if name != "" {
			cleaned = append(cleaned, name)
		}
	}

	return strings.Join(cleaned, ", ")
}

// cleanTagList trims each tag and drops empties; an all-empty list
// carries nothing.
func cleanTagList(tags []string) []string {
	cleaned := make([]string, 0, len(tags))

	for _, tag := range tags {
		tag = strings.TrimSpace(tag)
		if tag != "" {
			cleaned = append(cleaned, tag)
		}
	}

	if len(cleaned) == 0 {
		return nil
	}

	return cleaned
}
