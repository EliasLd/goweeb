package toonkotsuscraper

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"testing"

	"github.com/gen2brain/gav1d/avif"
)

// solidImage renders one W×H image of a single color, and encodes it
// as an AVIF still: the payload shape the site's page shells embed.
// The AV1 encoder quantizes color, so the color assertions allow a
// margin rather than exactness.
func solidImage(
	t *testing.T,
	width int,
	height int,
	fill color.RGBA,
) []byte {
	t.Helper()

	img := image.NewRGBA(image.Rect(0, 0, width, height))

	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			img.Set(x, y, fill)
		}
	}

	out := &bytes.Buffer{}

	err := avif.Encode(out, img, avif.EncodeOptions{Quality: 90, Speed: 8})
	if err != nil {
		t.Fatalf("avif.Encode() error: %v", err)
	}

	return out.Bytes()
}

// shard builds one slice element of a page shell: the data URI and
// the box it renders at.
func shard(index, y int, uri string) string {
	return fmt.Sprintf(
		`<image id="s%d" x="0" y="%d" width="4" height="3" `+
			`preserveAspectRatio="none" href="%s"/>`,
		index,
		y,
		uri,
	)
}

// shellDoc builds a page shell SVG of the given data URIs, laid out
// vertically like the site's pages, beside the decoy <use> the real
// stack covers.
func shellDoc(uris ...string) string {
	var doc bytes.Buffer

	doc.WriteString(
		`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="6">`,
	)
	doc.WriteString(`<use href="#s0" y="3"/>`)

	for i, uri := range uris {
		doc.WriteString(shard(i, i*3, uri))
	}

	doc.WriteString(`</svg>`)

	return doc.String()
}

func TestDecodeImageDataComposesTheShell(t *testing.T) {
	top := solidImage(t, 4, 3, color.RGBA{R: 160, G: 32, B: 64, A: 255})
	bottom := solidImage(t, 4, 3, color.RGBA{R: 32, G: 160, B: 64, A: 255})

	shell := []byte(shellDoc(
		"data:image/avif;base64,"+base64.StdEncoding.EncodeToString(top),
		"data:image/avif;base64,"+base64.StdEncoding.EncodeToString(bottom),
	))

	decoded, ok := DecodeImageData("https://toonkotsu.com/api/page/id/data/0", shell)
	if !ok || decoded == nil {
		t.Fatalf("expected the shell to transform, got ok=%v", ok)
	}

	// The result decodes as a JPEG of the canvas' size, with each
	// slice pasted at its own y.
	if !bytes.Equal(decoded[:3], []byte{0xff, 0xd8, 0xff}) {
		t.Errorf("expected a JPEG, got % x", decoded[:4])
	}

	img, err := jpeg.Decode(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("jpeg.Decode() error: %v", err)
	}

	if !img.Bounds().Size().Eq(image.Point{X: 4, Y: 6}) {
		t.Fatalf("expected a 4x6 canvas, got %+v", img.Bounds())
	}

	assertNearColor(t, img.At(2, 1), color.RGBA{R: 160, G: 32, B: 64, A: 255})
	assertNearColor(t, img.At(2, 4), color.RGBA{R: 32, G: 160, B: 64, A: 255})
}

func TestDecodeImageDataAcceptsAnXmlPreamble(t *testing.T) {
	slice := solidImage(t, 4, 3, color.RGBA{R: 200, G: 90, B: 40, A: 255})

	shell := []byte(
		`<?xml version="1.0" encoding="UTF-8"?>` +
			shellDoc("data:image/avif;base64,"+base64.StdEncoding.EncodeToString(slice)),
	)

	decoded, ok := DecodeImageData("https://toonkotsu.com/api/page/id/data/0", shell)
	if !ok || decoded == nil {
		t.Fatalf("expected the shell to transform, got ok=%v", ok)
	}
}

func TestDecodeImageDataFailsGracefully(t *testing.T) {
	payload := solidImage(t, 4, 3, color.RGBA{R: 160, G: 32, B: 64, A: 255})

	shells := map[string]string{
		"unknown slice mime": shellDoc(
			"data:image/png;base64," + base64.StdEncoding.EncodeToString(payload),
		),
		"broken base64": shellDoc(
			"data:image/avif;base64,%%%not-base64%%%",
		),
		"not an avif payload": shellDoc(
			"data:image/avif;base64," + base64.StdEncoding.EncodeToString([]byte("plain text")),
		),
		"unparseable document": `<svg width="4"><image href="data:image/avif;base64,Zm9v"`,
		"shell without slices": `<svg xmlns="x" width="4" height="6"></svg>`,
		"shell without size": `<svg xmlns="x">` + shard(
			0,
			0,
			"data:image/avif;base64,"+base64.StdEncoding.EncodeToString(payload),
		) + `</svg>`,
	}

	for name, shell := range shells {
		t.Run(name, func(t *testing.T) {
			decoded, ok := DecodeImageData("", []byte(shell))
			if ok || decoded != nil {
				t.Errorf("expected the shell to pass through, got %d bytes / ok=%v", len(decoded), ok)
			}
		})
	}
}

func TestDecodeImageDataDecodesThePlainStill(t *testing.T) {
	// The Code Geass shape: a plain AVIF still of the whole page,
	// no shell around it.
	still := solidImage(t, 4, 3, color.RGBA{R: 160, G: 32, B: 64, A: 255})

	decoded, ok := DecodeImageData(
		"https://toonkotsu.com/api/page/id/data/0",
		still,
	)
	if !ok || decoded == nil {
		t.Fatalf("expected the still to transform, got ok=%v", ok)
	}

	if !bytes.Equal(decoded[:3], []byte{0xff, 0xd8, 0xff}) {
		t.Errorf("expected a JPEG, got % x", decoded[:4])
	}

	img, err := jpeg.Decode(bytes.NewReader(decoded))
	if err != nil {
		t.Fatalf("jpeg.Decode() error: %v", err)
	}

	if !img.Bounds().Size().Eq(image.Point{X: 4, Y: 3}) {
		t.Fatalf("expected a 4x3 image, got %+v", img.Bounds())
	}

	assertNearColor(t, img.At(2, 1), color.RGBA{R: 160, G: 32, B: 64, A: 255})

	// The image host pads stills with trailing whitespace, and the
	// AV1 payload ends inside the padding: the raw bytes decode,
	// a trimmed copy would not.
	padded := append(append([]byte(nil), still...), 0x20, 0x09, '\n')

	decoded, ok = DecodeImageData(
		"https://toonkotsu.com/api/page/id/data/0",
		padded,
	)
	if !ok || decoded == nil {
		t.Fatalf("expected the padded still to transform, got ok=%v", ok)
	}
}

func TestDecodeImageDataPassesPlainPagesThrough(t *testing.T) {
	// A plain image download of the non-AVIF kinds: the transform
	// must leave it be.
	jpegOut := &bytes.Buffer{}
	if err := jpeg.Encode(jpegOut, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatalf("jpeg.Encode() error: %v", err)
	}

	if decoded, ok := DecodeImageData("", jpegOut.Bytes()); ok || decoded != nil {
		t.Fatalf("expected the plain image to pass through, got ok=%v", ok)
	}

	// A different ISO-BMFF brand is not the site's AVIF either.
	heic := []byte("\x00\x00\x00\x18ftypheic\x00\x00\x00\x00heicmif1")
	if decoded, ok := DecodeImageData("", heic); ok || decoded != nil {
		t.Fatalf("expected the heic body to pass through, got ok=%v", ok)
	}

	// A brand-named body that does not decode passes through too.
	broken := append([]byte("\x00\x00\x00\x18ftypavif\x00\x00\x00\x00avifmif1"), 0x99)
	if decoded, ok := DecodeImageData("", broken); ok || decoded != nil {
		t.Fatalf("expected the broken still to pass through, got ok=%v", ok)
	}

	// So does whitespace-wrapped JSON, the 404 shape a missing
	// page answers with.
	absent := []byte("\n {\"error\":\"not found\"} \n")
	if decoded, ok := DecodeImageData("", absent); ok || decoded != nil {
		t.Fatalf("expected the error body to pass through, got ok=%v", ok)
	}
}

// assertNearColor checks one pixel within the encoder stacks'
// quantization noise, comparing the 8-bit rendering of each channel.
func assertNearColor(
	t *testing.T,
	got color.Color,
	want color.RGBA,
) {
	t.Helper()

	r, g, b, a := got.RGBA()

	for _, channel := range [][2]uint32{
		{r / 0x101, uint32(want.R)},
		{g / 0x101, uint32(want.G)},
		{b / 0x101, uint32(want.B)},
	} {
		if near(channel[0], channel[1]) {
			continue
		}

		t.Fatalf(
			"color too far: got (%d,%d,%d), want (%d,%d,%d)",
			r/0x101,
			g/0x101,
			b/0x101,
			want.R,
			want.G,
			want.B,
		)
	}

	if a == 0 {
		t.Fatal("expected an opaque pixel")
	}
}

// near reports whether two 8-bit channels sit within tolerance.
func near(got, want uint32) bool {
	distance := int64(got) - int64(want)
	if distance < 0 {
		distance = -distance
	}

	return distance <= 24
}
