package app

import (
	"strings"
	"testing"

	"github.com/EliasLd/goweeb/internal/source"
)

func TestProvidersListing(t *testing.T) {
	listing := providersListing()

	if !strings.HasPrefix(listing, "Available providers:\n") {
		t.Errorf("the listing lacks its header: %q", listing)
	}

	// One aligned row per provider, in the registry's label-sorted
	// order; the listing must keep up with the registry as it grows.
	last := -1

	for _, provider := range source.AvailableProviders() {
		row := strings.Index(listing, provider.ID)
		if row == -1 {
			t.Fatalf("the listing misses %q", provider.ID)
		}

		if !strings.Contains(listing, provider.Label) {
			t.Errorf("the listing misses the label %q", provider.Label)
		}

		if row < last {
			t.Errorf("the listing is out of order at %q", provider.ID)
		}

		last = row
	}
}
