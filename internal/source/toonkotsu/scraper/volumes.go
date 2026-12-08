package toonkotsuscraper

import (
	"sort"
	"strings"

	"github.com/EliasLd/goweeb/internal/logger"
	"github.com/EliasLd/goweeb/internal/source/common"
)

// VolumeGroup is one site-tagged volume and its chapters, reading
// order.
type VolumeGroup struct {
	Number   string
	Chapters []Chapter
}

// ListVolumes groups the listing's chapters into volumes from the
// rows' own volume tags: each tagged row carries exactly one volume
// number, reading order holds, and the numbers ascend. Untagged rows
// and unparseable tags stay chapter-mode only.
func ListVolumes(
	domain string,
	titleID string,
	log *logger.Logger,
) (string, []VolumeGroup, error) {
	titleID = strings.TrimSpace(titleID)

	listing, err := getListing(domain, titleID, log)
	if err != nil {
		return "", nil, err
	}

	record, err := GetTitleRecord(domain, titleID, log)
	if err != nil {
		return "", nil, err
	}

	grouped := make(map[common.ChapterNumber][]Chapter)

	var numbers []common.ChapterNumber

	for _, row := range listing.Chapters {
		if _, err := common.ParseChapterNumber(row.Number); strings.TrimSpace(row.Upload) == "" || err != nil {
			if log != nil {
				log.Debug(
					"Skipping unusable toonkotsu chapter volume row: %q\n",
					row.Title,
				)
			}

			continue
		}

		tag := volumeTag(row, log)
		if tag == "" {
			continue
		}

		if _, seen := grouped[tag]; !seen {
			numbers = append(numbers, tag)
		}

		grouped[tag] = append(grouped[tag], chapterToEntry(row, domain))
	}

	// Chapters within a volume keep reading order even if the
	// payload shuffles.
	sort.Slice(numbers, func(i, j int) bool {
		return numbers[i].Compare(numbers[j]) < 0
	})

	volumes := make([]VolumeGroup, 0, len(numbers))

	for _, number := range numbers {
		chapters := grouped[number]

		sort.SliceStable(chapters, func(i, j int) bool {
			return chapters[i].Number.Compare(chapters[j].Number) < 0
		})

		volumes = append(volumes, VolumeGroup{
			Number:   number.String(),
			Chapters: chapters,
		})
	}

	if log != nil {
		log.Debug(
			"Found %d toonkotsu volume(s)\n",
			len(volumes),
		)
	}

	return titleName(record), volumes, nil
}

// volumeTag canonicalizes one row's volume tag; an absent or
// unparseable tag means the chapter is untagged.
func volumeTag(row chapterRow, log *logger.Logger) common.ChapterNumber {
	if row.Volume == nil {
		return ""
	}

	tag := strings.TrimSpace(*row.Volume)
	if tag == "" {
		return ""
	}

	volume, err := common.ParseChapterNumber(tag)
	if err != nil {
		if log != nil {
			log.Debug(
				"Ignoring toonkotsu volume tag %q on chapter %s\n",
				tag,
				row.Title,
			)
		}

		return ""
	}

	return volume
}
