package toonkotsuscraper

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
)

// seriesPath serves one work by its code: its record, the full inline
// chapter list (every chapter, one response) and its color editions.
const seriesPath = "/cdn/v1/series/"

// seriesRecord is the work itself.
type seriesRecord struct {
	Title string `json:"title"`
}

// rawID is a chapter id the payloads deliver as either a JSON number
// or a string; both travel through the pipeline as text.
type rawID string

func (id *rawID) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)

	if string(trimmed) == "null" {
		*id = ""

		return nil
	}

	if len(trimmed) > 0 && trimmed[0] == '"' {
		var text string
		if err := json.Unmarshal(trimmed, &text); err != nil {
			return err
		}

		*id = rawID(text)

		return nil
	}

	var number json.Number
	if err := json.Unmarshal(trimmed, &number); err != nil {
		return err
	}

	*id = rawID(number.String())

	return nil
}

// altRow is one alternate upload of the same chapter number.
type altRow struct {
	ID rawID `json:"id"`
}

// chapterRow is one row of the inline chapter list. n is nullable and
// may be fractional; json.Number keeps its exact text, null decodes
// as nil. vol is the site's tag for the volume the chapter belongs
// to, also nullable.
type chapterRow struct {
	ID    rawID        `json:"id"`
	N     *json.Number `json:"n"`
	Vol   string       `json:"vol"`
	Label string       `json:"label"`
	Alts  []altRow     `json:"alts"`
}

// editionRecord is one variant publication (e.g. an official colored
// relaunch): it has its own code and its own chapter set. The count
// is the site's own figure for the label.
type editionRecord struct {
	Code     string `json:"code"`
	Title    string `json:"title"`
	Chapters int    `json:"chapters"`
}

type seriesResponse struct {
	Series   seriesRecord    `json:"series"`
	Chapters []chapterRow    `json:"chapters"`
	Editions []editionRecord `json:"editions"`
}

// GetSeries fetches one series payload by code.
func GetSeries(
	domain string,
	code string,
	log *logger.Logger,
) (seriesResponse, error) {
	body, err := callAPI(
		domain,
		"series",
		seriesPath+code,
		nil,
		log,
	)
	if err != nil {
		return seriesResponse{}, err
	}

	var response seriesResponse
	if err := json.Unmarshal(body, &response); err != nil {
		return seriesResponse{}, fmt.Errorf(
			"failed to decode toonkotsu series %s: %w",
			code,
			err,
		)
	}

	return response, nil
}

// WorkCodeFromURL extracts the work code from a toonkotsu title URL.
//
// Expected shape: {domain}/title/{code}-{slug}; the code is the
// prefix before the first hyphen, and the slug may itself contain
// hyphens.
func WorkCodeFromURL(workURL string) (string, error) {
	workURL = strings.TrimSpace(workURL)

	parsed, err := url.Parse(workURL)
	if err != nil {
		return "", fmt.Errorf(
			"invalid toonkotsu title URL %q: %w",
			workURL,
			err,
		)
	}

	path := strings.TrimSuffix(parsed.Path, "/")

	// Expected: ["", "title", "{code}-{slug}"]
	segments := strings.Split(path, "/")

	if len(segments) != 3 || segments[1] != "title" {
		return "", fmt.Errorf(
			"unexpected toonkotsu title URL: %q",
			workURL,
		)
	}

	code := strings.TrimSpace(
		strings.SplitN(segments[2], "-", 2)[0],
	)

	if code == "" {
		return "", fmt.Errorf(
			"unexpected toonkotsu title URL: %q",
			workURL,
		)
	}

	return code, nil
}

// titlesPath serves work records by id: the fields the search items
// carry, plus the chapter count the scan-path label quotes.
const titlesPath = "/api/titles"

// titleRecord is one work record; the search items and the
// single-work fetch share the shape. cover addresses a file under
// the cover route and is absent when the record names none; adult
// flags the works goweeb filters out, absent when unset.
type titleRecord struct {
	ID               string   `json:"id"`
	Title            string   `json:"title"`
	Cover            *string  `json:"cover"`
	Authors          []string `json:"authors"`
	Artists          []string `json:"artists"`
	Tags             []string `json:"tagNames"`
	OriginalLanguage string   `json:"originalLanguage"`
	Year             int      `json:"year"`
	Chapters         int      `json:"chapters"`
	Adult            *bool    `json:"adult"`
}

type titleRecords struct {
	Items []titleRecord `json:"items"`
}

// GetTitleRecord fetches one work record by its id.
func GetTitleRecord(
	domain string,
	workID string,
	log *logger.Logger,
) (titleRecord, error) {
	body, err := callAPI(
		domain,
		"title record",
		titlesPath,
		url.Values{"ids": {workID}},
		log,
	)
	if err != nil {
		return titleRecord{}, err
	}

	var records titleRecords
	if err := json.Unmarshal(body, &records); err != nil {
		return titleRecord{}, fmt.Errorf(
			"failed to decode toonkotsu title record %s: %w",
			workID,
			err,
		)
	}

	if len(records.Items) == 0 {
		return titleRecord{}, fmt.Errorf(
			"toonkotsu title record %s is unknown",
			workID,
		)
	}

	return records.Items[0], nil
}

// workURL builds the site-canonical work URL: /manga/{id}.
func workURL(domain string, workID string) string {
	return domain + "/manga/" + workID
}

// coverURL builds a record's cover image URL: the cover route
// addresses each file by the record id and the file name the record
// carries.
func coverURL(domain string, record titleRecord) string {
	if record.Cover == nil {
		return ""
	}

	cover := strings.Trim(strings.TrimSpace(*record.Cover), "/")

	if cover == "" {
		return ""
	}

	return domain + "/api/cover/" + record.ID + "/" + cover
}

// WorkIDFromURL extracts one work's id from a toonkotsu work URL.
//
// Expected shape: {domain}/manga/{id} — with the relaunch's
// predecessor {domain}/title/{code}-{slug} still accepted, where the
// code is the segment before the first hyphen because the slug may
// itself carry hyphens.
func WorkIDFromURL(workURL string) (string, error) {
	workURL = strings.TrimSpace(workURL)

	parsed, err := url.Parse(workURL)
	if err != nil {
		return "", fmt.Errorf(
			"invalid toonkotsu work URL %q: %w",
			workURL,
			err,
		)
	}

	path := strings.TrimSuffix(parsed.Path, "/")

	// Expected: ["", "manga", "{id}"] or ["", "title", "{code}-{slug}"]
	segments := strings.Split(path, "/")

	var workID string

	switch {
	case len(segments) == 3 && segments[1] == "manga":
		workID = strings.TrimSpace(segments[2])
	case len(segments) == 3 && segments[1] == "title":
		workID = strings.TrimSpace(
			strings.SplitN(segments[2], "-", 2)[0],
		)
	}

	if workID == "" {
		return "", fmt.Errorf(
			"unexpected toonkotsu work URL: %q",
			workURL,
		)
	}

	return workID, nil
}
