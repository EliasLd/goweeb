package toonkotsuscraper

import (
	"testing"
)

func TestListVolumesGroupsByTheRowsOwnTag(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wvol1": `{"chapters":[` +
				`{"id":"wvol1~x~u7~ch0002","number":"2","volume":"7","pages":15},` +
				`{"id":"wvol1~x~u1~ch0001","number":"1","volume":"07","pages":15},` +
				`{"id":"wvol1~x~u3~ch0003","number":"3","volume":null,"pages":15}` +
				`]}`,
		},
		map[string]string{
			"wvol1": `{"items":[{"id":"wvol1","title":"Tagged"}]}`,
		},
		nil,
	)

	title, volumes, err := ListVolumes(server.URL, "wvol1", nil)
	if err != nil {
		t.Fatalf("ListVolumes() error: %v", err)
	}

	if title != "Tagged" {
		t.Errorf("title = %q", title)
	}

	if len(volumes) != 1 {
		t.Fatalf("expected 1 volume, got %d", len(volumes))
	}

	// The tag canonicalizes: "07" and "7" are one volume.
	if volumes[0].Number != "7" {
		t.Errorf("volume number = %q, want 7", volumes[0].Number)
	}

	// The untagged row never enters volume mode.
	if len(volumes[0].Chapters) != 2 ||
		volumes[0].Chapters[0].Number.String() != "1" {
		t.Errorf(
			"unexpected volume entries: %+v",
			volumes[0].Chapters,
		)
	}
}

func TestListVolumesNoVolumeData(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wbare1": `{"chapters":[` +
				`{"id":"wbare1~x~u1~ch0001","number":"1","volume":null,"pages":15}` +
				`]}`,
		},
		map[string]string{
			"wbare1": `{"items":[{"id":"wbare1","title":"Bare"}]}`,
		},
		nil,
	)

	_, volumes, err := ListVolumes(server.URL, "wbare1", nil)
	if err != nil {
		t.Fatalf("ListVolumes() error: %v", err)
	}

	// Untagged works keep chapter mode: an empty volume listing
	// makes the app's volume probe fall back harmlessly.
	if len(volumes) != 0 {
		t.Errorf("expected no volumes, got %d", len(volumes))
	}
}

func TestListVolumesSortsAscending(t *testing.T) {
	server := newListingServer(
		t,
		map[string]string{
			"wback1": `{"chapters":[` +
				`{"id":"wback1~x~u2~ch0001","number":"1","volume":"2","pages":15},` +
				`{"id":"wback1~x~u1~ch0001","number":"1","volume":"12","pages":15}` +
				`]}`,
		},
		map[string]string{
			"wback1": `{"items":[{"id":"wback1","title":"Backwards"}]}`,
		},
		nil,
	)

	_, volumes, err := ListVolumes(server.URL, "wback1", nil)
	if err != nil {
		t.Fatalf("ListVolumes() error: %v", err)
	}

	if len(volumes) != 2 ||
		volumes[0].Number != "2" ||
		volumes[1].Number != "12" {
		t.Fatalf("unexpected volumes: %+v", volumes)
	}
}
