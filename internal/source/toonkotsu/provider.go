package toonkotsu

import (
	"fmt"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
	"github.com/EliasLd/goweeb/internal/source/common"
	toonkotsuscraper "github.com/EliasLd/goweeb/internal/source/toonkotsu/scraper"
	sourcetypes "github.com/EliasLd/goweeb/internal/source/types"
)

const defaultDomain = "https://toonkotsu.com"

type Provider struct {
	domain string
}

func New(customDomain string) *Provider {
	domain := strings.TrimSpace(customDomain)

	if domain == "" {
		domain = defaultDomain
	}

	return &Provider{
		domain: strings.TrimSuffix(domain, "/"),
	}
}

func (p *Provider) Name() string {
	return "toonkotsu"
}

// Search walks the catalogue's browse route: relevance-ordered rows
// carrying the work URL and cover.
func (p *Provider) Search(
	query string,
	log *logger.Logger,
) ([]sourcetypes.SearchResult, error) {
	results, err := toonkotsuscraper.SearchCatalog(
		p.domain,
		query,
		log,
	)
	if err != nil {
		return nil, err
	}

	out := make([]sourcetypes.SearchResult, 0, len(results))

	for _, result := range results {
		out = append(out, sourcetypes.SearchResult{
			Title:    result.Title,
			URL:      result.URL,
			CoverURL: result.CoverURL,
		})
	}

	return out, nil
}

// The relaunch left one listing per work; the selectable path stays
// for interface shape, its chapter count in the label, its value
// empty.
func (p *Provider) ListScanPaths(
	workURL string,
	log *logger.Logger,
) ([]common.SelectableItem, error) {
	items, err := toonkotsuscraper.GetScanPaths(
		p.domain,
		workURL,
		log,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get toonkotsu scan paths: %w",
			err,
		)
	}

	return items, nil
}

// Toonkotsu addresses the reader by chapter id; every upload of a
// number (the rows carrying it and their alternates) travels as
// comma-joined candidate ids. The scan path names an edition's
// listing when set.
func (p *Provider) ListEntries(
	workURL string,
	scanPath string,
	log *logger.Logger,
) (sourcetypes.Work, []sourcetypes.Entry, error) {
	workID, err := toonkotsuscraper.WorkIDFromURL(workURL)
	if err != nil {
		return sourcetypes.Work{}, nil, err
	}

	title, chapters, err := toonkotsuscraper.ListChapters(
		p.domain,
		workID,
		log,
	)
	if err != nil {
		return sourcetypes.Work{}, nil, fmt.Errorf(
			"failed to list toonkotsu chapters: %w",
			err,
		)
	}

	entries := make([]sourcetypes.Entry, 0, len(chapters))

	for _, chapter := range chapters {
		entries = append(entries, sourcetypes.Entry{
			Number: chapter.Number,
			Label:  chapter.Label,
			URL:    chapter.URL,
		})
	}

	return sourcetypes.Work{
		Title: title,
		Kind:  sourcetypes.ItemChapter,
	}, entries, nil
}

// WorkMetadata reads the work record the listings share, deriving
// the metadata parts it publishes: authors, artists, tags,
// description, cover, year and original language.
func (p *Provider) WorkMetadata(workURL string,
	log *logger.Logger,
) (sourcetypes.Metadata, error) {
	workID, err := toonkotsuscraper.WorkIDFromURL(workURL)
	if err != nil {
		return sourcetypes.Metadata{}, err
	}

	metadata, err := toonkotsuscraper.GetWorkMetadata(
		p.domain,
		workID,
		log,
	)
	if err != nil {
		return sourcetypes.Metadata{}, fmt.Errorf(
			"failed to get toonkotsu work metadata: %w",
			err,
		)
	}

	return metadata, nil
}

// The relaunched reader addresses full pages directly, each answered
// through a redirect to the site's expiring image host.
func (p *Provider) GetPageImageURLs(
	entryURL string,
	log *logger.Logger,
) ([]string, error) {
	urls, err := toonkotsuscraper.GetPageImageURLs(
		p.domain,
		entryURL,
		log,
	)
	if err != nil {
		return nil, fmt.Errorf(
			"failed to get toonkotsu page images: %w",
			err,
		)
	}

	return urls, nil
}

// DecodeImageData rewrites the site's page shells in place; only the
// SVG-shell pages the site serves transform, everything else passes
// through unchanged.
func (p *Provider) DecodeImageData(
	pageURL string,
	data []byte,
) ([]byte, bool) {
	return toonkotsuscraper.DecodeImageData(pageURL, data)
}

// ImageRequestHeaders carries what the site's hotlink rule demands:
// a bare "Mozilla/5.0" gets 403 on the page routes, while a full
// browser user agent passes everywhere. No referer is needed.
func (p *Provider) ImageRequestHeaders() map[string]string {
	return map[string]string{
		"User-Agent": toonkotsuscraper.BrowserUserAgent,
	}
}

// The site tags rows with the volume they belong to; volume mode
// groups them, untagged chapters staying chapter-mode only.
func (p *Provider) ListVolumes(
	workURL string,
	scanPath string,
	log *logger.Logger,
) (sourcetypes.Work, []sourcetypes.Volume, error) {
	workID, err := toonkotsuscraper.WorkIDFromURL(workURL)
	if err != nil {
		return sourcetypes.Work{}, nil, err
	}

	title, groups, err := toonkotsuscraper.ListVolumes(
		p.domain,
		workID,
		log,
	)
	if err != nil {
		return sourcetypes.Work{}, nil, fmt.Errorf(
			"failed to list toonkotsu volumes: %w",
			err,
		)
	}

	volumes := make([]sourcetypes.Volume, 0, len(groups))

	for _, group := range groups {
		entries := make([]sourcetypes.Entry, 0, len(group.Chapters))

		for _, chapter := range group.Chapters {
			entries = append(entries, sourcetypes.Entry{
				Number: chapter.Number,
				Label:  chapter.Label,
				URL:    chapter.URL,
			})
		}

		volumes = append(volumes, sourcetypes.Volume{
			Number:  group.Number,
			Entries: entries,
		})
	}

	return sourcetypes.Work{
		Title: title,
		Kind:  sourcetypes.ItemVolume,
	}, volumes, nil
}

// Compile-time: the volume capability is wired.
var _ sourcetypes.VolumeLister = New("")
