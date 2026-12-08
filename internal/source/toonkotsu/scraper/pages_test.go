package toonkotsuscraper

import (
	"strings"
	"testing"
)

func TestGetPageImageURLsResolvesTheListingCountsPages(t *testing.T) {
	domain := "https://toonkotsu.com"

	urls, err := GetPageImageURLs(
		domain,
		domain+"/read/wqk4fp95b~x~zuil4tm7cpdh~ch0001#p=3",
		nil,
	)
	if err != nil {
		t.Fatalf("GetPageImageURLs() error: %v", err)
	}

	if len(urls) != 3 {
		t.Fatalf("expected 3 page URLs, got %d", len(urls))
	}

	expected := []string{
		domain + "/api/page/wqk4fp95b~x~zuil4tm7cpdh~ch0001/data/0",
		domain + "/api/page/wqk4fp95b~x~zuil4tm7cpdh~ch0001/data/1",
		domain + "/api/page/wqk4fp95b~x~zuil4tm7cpdh~ch0001/data/2",
	}

	for i, want := range expected {
		if urls[i] != want {
			t.Errorf("urls[%d] = %q, want %q", i, urls[i], want)
		}
	}
}

func TestGetPageImageURLsRefusesOldWorldURLs(t *testing.T) {
	domain := "https://toonkotsu.com"

	// The relaunch era carried every upload of a number as
	// comma-joined candidate ids under /manga/chapter/.
	_, err := GetPageImageURLs(
		domain,
		domain+"/manga/chapter/4581691,4581692",
		nil,
	)
	if err == nil || !strings.Contains(err.Error(), "site relaunch") {
		t.Fatalf("error = %v, want a relaunch re-add notice", err)
	}
}

func TestGetPageImageURLsRefusesMissingCounts(t *testing.T) {
	domain := "https://toonkotsu.com"

	tests := []struct {
		name     string
		entryURL string
	}{
		{
			name:     "no fragment",
			entryURL: domain + "/read/wqk4fp95b~x~upload1~ch0001",
		},
		{
			name:     "unusable count",
			entryURL: domain + "/read/wqk4fp95b~x~upload1~ch0001#p=many",
		},
		{
			name:     "zero count",
			entryURL: domain + "/read/wqk4fp95b~x~upload1~ch0001#p=0",
		},
	}

	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			if _, err := GetPageImageURLs(domain, testCase.entryURL, nil); err == nil {
				t.Fatal("expected an error for a count-less URL")
			}
		})
	}
}
