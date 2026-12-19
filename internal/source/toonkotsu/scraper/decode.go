package toonkotsuscraper

import (
	"bytes"
	"encoding/base64"
	"encoding/xml"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"strings"

	"github.com/gen2brain/gav1d/avif"
)

// shellJPEGQuality sets the composite's JPEG quality. The pipeline
// stages every page as a .jpg file; a quality this high keeps the
// one decode/re-encode round-trip out of sight.
const shellJPEGQuality = 95

// pageShell is one page's SVG document: the canvas its root
// declares, and the AVIF slices it embeds as direct <image>
// children. Decoy <use> copies (drawn before the slices, fully
// covered by them) and any nested shape cannot reach a raster
// composite and are left out.
type pageShell struct {
	Width  int       `xml:"width,attr"`
	Height int       `xml:"height,attr"`
	Slices []sliceEl `xml:"image"`
}

// sliceEl is one <image> slice: a rectangle at its coordinates the
// browser renders, carrying one AVIF still behind a base64 data URI.
type sliceEl struct {
	X      int    `xml:"x,attr"`
	Y      int    `xml:"y,attr"`
	Width  int    `xml:"width,attr"`
	Height int    `xml:"height,attr"`
	Href   string `xml:"href,attr"`
}

// DecodeImageData rewrites one downloaded page into a plain image.
//
// The relaunched site serves full pages in two shapes, picked per
// upload: an SVG shell of AVIF slices — the browser composes that
// shell — or a plain AVIF still of the whole page. Any plain reader
// expecting one image gets one either way: the shell's slices decode
// here, paste at their coordinates in document order, and the
// composite re-encodes as JPEG; the still decodes straight.
//
// A body that is neither shape passes through unchanged (false),
// as does a shell that will not parse. The still checks the raw
// bytes: the image host pads its answers with whitespace the AVIF
// decoder reads around, so trimming must not happen there.
func DecodeImageData(pageURL string, data []byte) ([]byte, bool) {
	src := bytes.TrimSpace(data)
	if !bytes.HasPrefix(src, []byte("<svg")) &&
		!bytes.HasPrefix(src, []byte("<?xml")) {
		if img, ok := stillImage(data); ok {
			return jpegEncode(img), true
		}

		return nil, false
	}

	var shell pageShell
	if err := xml.Unmarshal(src, &shell); err != nil {
		return nil, false
	}

	if shell.Width <= 0 || shell.Height <= 0 || len(shell.Slices) == 0 {
		return nil, false
	}

	canvas := image.NewRGBA(image.Rect(0, 0, shell.Width, shell.Height))

	for _, slice := range shell.Slices {
		if slice.Width <= 0 || slice.Height <= 0 {
			return nil, false
		}

		img, err := sliceImage(slice.Href)
		if err != nil {
			return nil, false
		}

		// The element's box stretches its payload, matching the
		// browser's preserveAspectRatio="none" rendering.
		draw.Draw(
			canvas,
			image.Rect(
				slice.X,
				slice.Y,
				slice.X+slice.Width,
				slice.Y+slice.Height,
			),
			img,
			img.Bounds().Min,
			draw.Src,
		)
	}

	out := jpegEncode(canvas)
	if out == nil {
		return nil, false
	}

	return out, true
}

// stillImage decodes a plain AVIF still of a whole page. The stills
// ride the site's ISO-BMFF container: a four-byte box size, "ftyp",
// then the brand naming the payload. Other brands are not ours, and
// a broken still keeps the pass-through semantics.
func stillImage(src []byte) (image.Image, bool) {
	if len(src) < 12 ||
		string(src[4:8]) != "ftyp" {
		return nil, false
	}

	switch string(src[8:12]) {
	case "avif", "avis":
	default:
		return nil, false
	}

	img, err := avif.Decode(bytes.NewReader(src))
	if err != nil {
		return nil, false
	}

	return img, true
}

// jpegEncode renders one image as the pipeline's plain JPEG.
func jpegEncode(img image.Image) []byte {
	out := &bytes.Buffer{}

	err := jpeg.Encode(out, img, &jpeg.Options{Quality: shellJPEGQuality})
	if err != nil {
		return nil
	}

	return out.Bytes()
}

// sliceImage decodes one slice's data URI — an AVIF still — into an
// Image.
func sliceImage(href string) (image.Image, error) {
	const prefix = "data:image/avif;base64,"

	if !strings.HasPrefix(href, prefix) {
		return nil, fmt.Errorf(
			"unsupported toonkotsu slice payload %q",
			href,
		)
	}

	raw, err := base64.StdEncoding.DecodeString(strings.TrimPrefix(href, prefix))
	if err != nil {
		return nil, fmt.Errorf("invalid toonkotsu slice payload: %w", err)
	}

	img, err := avif.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("failed to decode toonkotsu slice: %w", err)
	}

	return img, nil
}
