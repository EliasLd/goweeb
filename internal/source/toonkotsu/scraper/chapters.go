package toonkotsuscraper

import (
	"encoding/json"
	"fmt"
	"sort"
	"strconv"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
	"github.com/EliasLd/goweeb/internal/source/common"
)

// Chapter is one downloadable entry of a title listing.
type Chapter struct {
	Number common.ChapterNumber
	Label  string
	URL    string
}

// chaptersPath lists one work's chapters by id.
const chaptersPath = "/api/chapters/"

// chapterRow is one listing row: one upload per chapter number, the
// upload addressed in its packed shape ({titleId}~x~{uploadId}~
// ch{number}). pages is the site's own page count for the row; also
// names the alternate uploads of the same number, which goweeb
// leaves unraced — the listed row is the site's preferred copy.
type chapterRow struct {
	Upload string   `json:"id"`
	Volume *string  `json:"volume"`
	Number string   `json:"number"`
	Title  string   `json:"title"`
	Pages  int      `json:"pages"`
	Also   []string `json:"also"`
}

// listingResponse is the listing payload. numbersReset marks titles
// that restart their numbering per volume; goweeb never needed the
// flag, so it only rides along.
type listingResponse struct {
	Chapters     []chapterRow `json:"chapters"`
	NumbersReset bool         `json:"numbersReset"`
}

// getListing fetches and decodes one work's chapter listing.
func getListing(
	domain string,
	titleID string,
	log *logger.Logger,
) (listingResponse, error) {
	body, err := callAPI(
		domain,
		"chapter listing",
		chaptersPath+titleID,
		nil,
		log,
	)
	if err != nil {
		return listingResponse{}, err
	}

	var listing listingResponse
	if err := json.Unmarshal(body, &listing); err != nil {
		return listingResponse{}, fmt.Errorf(
			"failed to decode toonkotsu chapter listing %s: %w",
			titleID,
			err,
		)
	}

	return listing, nil
}

// ListChapters returns one title's name and its complete chapter
// list, in reading order.
//
// The listing answers one upload per number; a repeated number (a
// legacy payload's legacy shape) keeps the row with more pages.
// Unusable or unnumbered rows skip defensively. Each row's page
// count rides its entry URL's fragment, where a downloader will
// never put it on the wire.
func ListChapters(
	domain string,
	titleID string,
	log *logger.Logger,
) (string, []Chapter, error) {
	titleID = strings.TrimSpace(titleID)

	listing, err := getListing(domain, titleID, log)
	if err != nil {
		return "", nil, err
	}

	record, err := GetTitleRecord(domain, titleID, log)
	if err != nil {
		return "", nil, err
	}

	rows := make([]chapterRow, 0, len(listing.Chapters))

	for _, row := range listing.Chapters {
		if !usableRow(row) {
			if log != nil {
				log.Debug(
					"Skipping unusable toonkotsu chapter row: %q\n",
					row.Title,
				)
			}

			continue
		}

		rows = mergeRow(rows, row, log)
	}

	chapters := make([]Chapter, 0, len(rows))

	for _, row := range rows {
		chapters = append(chapters, chapterToEntry(row, domain))
	}

	// The payload arrives in reading order; the sort keeps that
	// order stable while guarding against a future reshuffle.
	sort.SliceStable(chapters, func(i, j int) bool {
		return chapters[i].Number.Compare(chapters[j].Number) < 0
	})

	if log != nil {
		log.Debug(
			"Found %d toonkotsu chapters\n",
			len(chapters),
		)
	}

	return titleName(record), chapters, nil
}

// usableRow reports whether a row names a usable upload and number.
func usableRow(row chapterRow) bool {
	if strings.TrimSpace(row.Upload) == "" {
		return false
	}

	_, err := common.ParseChapterNumber(row.Number)

	return err == nil
}

// mergeRow appends one row to the kept rows, folding a repeated
// number into its predecessor: same page count keeps the first row
// (the site's own preference order), a higher count wins.
func mergeRow(
	rows []chapterRow,
	row chapterRow,
	log *logger.Logger,
) []chapterRow {
	number, _ := common.ParseChapterNumber(row.Number)

	if n := len(rows); n > 0 {
		if lastNumber, err := common.ParseChapterNumber(rows[n-1].Number); err == nil &&
			lastNumber.Compare(number) == 0 {
			if row.Pages > rows[n-1].Pages {
				rows[n-1] = row
			}

			return rows
		}
	}

	return append(rows, row)
}

// chapterToEntry turns one listing row into an entry.
func chapterToEntry(row chapterRow, domain string) Chapter {
	number, _ := common.ParseChapterNumber(row.Number)

	return Chapter{
		Number: number,
		Label:  chapterLabel(row, number),
		URL:    entryURL(domain, row.Upload, row.Pages),
	}
}

// chapterLabel prefers the row's own chapter name and falls back to
// a "Chapter N" rendering.
func chapterLabel(row chapterRow, number common.ChapterNumber) string {
	if label := strings.TrimSpace(row.Title); label != "" {
		return label
	}

	return "Chapter " + number.String()
}

// entryURL folds one chapter upload and its page count into the URL
// the page step resolves: {domain}/read/{upload} with the count in
// the fragment, where the downloader never sends it.
func entryURL(domain string, upload string, pages int) string {
	return domain + "/read/" + upload + "#p=" + strconv.Itoa(pages)
}

// titleName surfaces the record's title, falling back to the site's
// name when a record carries none.
func titleName(record titleRecord) string {
	title := strings.TrimSpace(record.Title)
	if title == "" {
		return "Toonkotsu"
	}

	return title
}
