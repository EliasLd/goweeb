package toonkotsuscraper

import (
	"fmt"

	"github.com/EliasLd/goweeb/internal/logger"
	"github.com/EliasLd/goweeb/internal/source/common"
)

// GetScanPaths lists one work's selectable listing.
//
// The relaunch folded the separate color-edition listings away — the
// record's editions now only name cover-art variants — so one item
// remains. Its value rides the work's id like the main listing
// always did: an empty value would collide with the app's
// cancellation sentinel, and the listings step ignores the value.
func GetScanPaths(
	domain string,
	workURL string,
	log *logger.Logger,
) ([]common.SelectableItem, error) {
	workID, err := WorkIDFromURL(workURL)
	if err != nil {
		return nil, err
	}

	record, err := GetTitleRecord(domain, workID, log)
	if err != nil {
		return nil, err
	}

	items := []common.SelectableItem{{
		Label: scanPathLabel("Toonkotsu", record.Chapters),
		Value: workID,
	}}

	if log != nil {
		log.Debug(
			"Found %d toonkotsu scan paths for %s\n",
			len(items),
			workID,
		)
	}

	return items, nil
}

// scanPathLabel formats the scan-path label with the chapter count,
// singular-aware like the rest of the app's scan-path labels.
func scanPathLabel(name string, count int) string {
	if count == 1 {
		return fmt.Sprintf("%s (1 chapter)", name)
	}

	return fmt.Sprintf("%s (%d chapters)", name, count)
}
