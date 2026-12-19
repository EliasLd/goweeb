package metadata

import (
	"bytes"
	"errors"
	"image"
	"image/jpeg"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/EliasLd/goweeb/internal/logger"
)

func newCoverTestLogger() *logger.Logger {
	return logger.New(&bytes.Buffer{}, logger.LevelDebug)
}

// avifCoverServing answers with the AVIF still one scrambled-cover
// provider serves at its .jpg address.
func avifCoverServing(body []byte) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			w.Header().Set("Content-Type", "image/jpeg")
			_, _ = w.Write(body)
		},
	))
}

func TestDownloadCoverDecodesThroughTheProviderTransform(t *testing.T) {
	avif := []byte("\x00\x00\x00\x1cftypavif\x00\x00\x00\x00avif:toonkotsu-shape")
	jpegOut := &bytes.Buffer{}
	if err := jpeg.Encode(jpegOut, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatalf("jpeg.Encode() error: %v", err)
	}

	server := avifCoverServing(avif)
	defer server.Close()

	base := filepath.Join(t.TempDir(), "cover")

	name, err := DownloadCover(
		server.URL+"/api/cover/id/file.jpg",
		base,
		nil,
		func(_ string, data []byte) ([]byte, bool) {
			if !bytes.Equal(data, avif) {
				t.Fatalf("unexpected body: %q", data[:14])
			}

			return jpegOut.Bytes(), true
		},
		newCoverTestLogger(),
	)
	if err != nil {
		t.Fatalf("DownloadCover() error: %v", err)
	}

	if name != "cover.jpg" {
		t.Errorf("recorded %q, want cover.jpg", name)
	}

	// The recorded file carries the transform's output.
	if payload, err := os.ReadFile(base + ".jpg"); err != nil {
		t.Fatalf("ReadFile() error: %v", err)
	} else if !bytes.Equal(payload, jpegOut.Bytes()) {
		t.Fatalf("recorded %d stray bytes, want the decoded form", len(payload))
	}
}

func TestDownloadCoverRejectsTheUnknownImage(t *testing.T) {
	// The same AVIF body, no transform: not an image to the generic
	// sniff, and nothing is recorded.
	server := avifCoverServing(
		[]byte("\x00\x00\x00\x1cftypavif\x00\x00\x00\x00avifmif1isom"),
	)
	defer server.Close()

	base := filepath.Join(t.TempDir(), "cover")

	_, err := DownloadCover(
		server.URL+"/api/cover/id/file.jpg",
		base,
		nil,
		nil,
		newCoverTestLogger(),
	)
	if err == nil || !strings.Contains(err.Error(), "not an image") {
		t.Fatalf("DownloadCover() error = %v, want the image rejection", err)
	}

	if _, statErr := os.Stat(base + ".jpg"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("the rejected cover survived on disk: %v", statErr)
	}
}

func TestDownloadCoverRecordsPlainImages(t *testing.T) {
	jpegOut := &bytes.Buffer{}
	if err := jpeg.Encode(jpegOut, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatalf("jpeg.Encode() error: %v", err)
	}

	server := avifCoverServing(jpegOut.Bytes())
	defer server.Close()

	base := filepath.Join(t.TempDir(), "cover")

	name, err := DownloadCover(
		server.URL+"/api/cover/id/file.jpg",
		base,
		nil,
		nil,
		newCoverTestLogger(),
	)
	if err != nil {
		t.Fatalf("DownloadCover() error: %v", err)
	}

	if name != "cover.jpg" {
		t.Errorf("recorded %q, want cover.jpg", name)
	}
}

func TestDownloadCoverFailsOnServerErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(
		func(w http.ResponseWriter, _ *http.Request) {
			http.Error(w, "gone", http.StatusNotFound)
		},
	))
	defer server.Close()

	base := filepath.Join(t.TempDir(), "cover")

	_, err := DownloadCover(
		server.URL+"/api/cover/id/file.jpg",
		base,
		nil,
		nil,
		newCoverTestLogger(),
	)
	if err == nil {
		t.Fatal("DownloadCover() succeeded on a 404")
	}

	if _, statErr := os.Stat(base + ".jpg"); !errors.Is(statErr, os.ErrNotExist) {
		t.Fatalf("a failed cover landed on disk: %v", statErr)
	}
}
