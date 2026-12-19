package metadata

import (
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"time"

	"github.com/EliasLd/goweeb/internal/httpx"
	"github.com/EliasLd/goweeb/internal/logger"
)

// PageTransform rewrites one fetched image's bytes before they land.
// Covers reuse it so a provider that scrambles its page images
// decodes its scrambled covers the same way.
type PageTransform func(coverURL string, data []byte) ([]byte, bool)

// knownCoverExtensions are the image types cover CDNs serve; a
// recognizable extension is preserved, anything else falls back to
// jpg (the overwhelmingly common case).
var knownCoverExtensions = map[string]bool{
	".jpg":  true,
	".jpeg": true,
	".png":  true,
	".webp": true,
}

// CoverExtension derives the file extension of a cover address: the
// URL path's own extension when recognizable, .jpg otherwise (query
// strings and fragment do not leak into the result).
func CoverExtension(coverURL string) string {
	parsed, err := url.Parse(coverURL)
	if err != nil {
		return ".jpg"
	}

	extension := strings.ToLower(path.Ext(parsed.Path))

	if !knownCoverExtensions[extension] {
		return ".jpg"
	}

	return extension
}

// DownloadCover fetches the cover into the destination base name,
// choosing the extension from the URL, and returns the recorded file
// name. The download is atomic (temporary file renamed into place on
// success), so a half-written cover can never be recorded.
//
// The optional transform rewrites the cover's bytes before they are
// verified and written: providers that scramble their page images
// reuse the same decoder here, so a scrambled cover is recorded in
// the plain form the pages end up in.
func DownloadCover(
	coverURL string,
	basePath string,
	headers map[string]string,
	transform PageTransform,
	log *logger.Logger,
) (string, error) {
	destination := basePath + CoverExtension(coverURL)

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	request, err := http.NewRequest(http.MethodGet, coverURL, nil)
	if err != nil {
		return "", fmt.Errorf(
			"failed to create the cover request: %w",
			err,
		)
	}

	// Shared polite defaults; per-provider headers apply on top.
	request.Header.Set(
		"User-Agent",
		"goweeb (+https://github.com/EliasLd/goweeb)",
	)
	request.Header.Set("Accept", "image/*,*/*")

	for key, value := range headers {
		request.Header.Set(key, value)
	}

	result, err := httpx.ReadAll(client, request, log)
	if err != nil {
		return "", fmt.Errorf(
			"failed to download the cover: %w",
			err,
		)
	}

	if result.StatusCode != http.StatusOK {
		return "", fmt.Errorf(
			"unexpected status %d for %s",
			result.StatusCode,
			coverURL,
		)
	}

	payload := result.Body

	if transform != nil {
		if rewritten, ok := transform(coverURL, payload); ok &&
			rewritten != nil {
			payload = rewritten
		}
	}

	// A well-formed cover that is not an image (an error page
	// answering 200, for example) must not be recorded.
	if len(payload) == 0 {
		return "", errors.New("the cover file is empty")
	}

	head := payload
	if len(head) > 512 {
		head = head[:512]
	}

	if !looksLikeImage(head) {
		return "", errors.New("the cover file is not an image")
	}

	if err := writeFile(destination, payload); err != nil {
		return "", err
	}

	return filepath.Base(destination), nil
}

// writeFile writes the payload through a temporary file renamed into
// place, mirroring the downloader's atomic save.
func writeFile(destination string, payload []byte) error {
	out, err := os.CreateTemp(filepath.Dir(destination), ".goweeb-*.part")
	if err != nil {
		return fmt.Errorf("failed to create the temporary cover: %w", err)
	}

	tmpPath := out.Name()
	defer os.Remove(tmpPath)

	if _, err := out.Write(payload); err != nil {
		out.Close()
		return fmt.Errorf("failed to save the cover: %w", err)
	}

	if err := out.Close(); err != nil {
		return fmt.Errorf("failed to save the cover: %w", err)
	}

	if err := os.Rename(tmpPath, destination); err != nil {
		return fmt.Errorf("failed to save the cover: %w", err)
	}

	return nil
}

// looksLikeImage matches the magic bytes of the image types cover
// CDNs serve.
func looksLikeImage(head []byte) bool {
	switch {
	case len(head) >= 3 &&
		head[0] == 0xFF && head[1] == 0xD8 && head[2] == 0xFF:
		return true // JPEG

	case len(head) >= 8 &&
		string(head[:8]) == "\x89PNG\r\n\x1a\n":
		return true // PNG

	case len(head) >= 12 &&
		string(head[:4]) == "RIFF" &&
		string(head[8:12]) == "WEBP":
		return true // WEBP
	}

	return false
}
