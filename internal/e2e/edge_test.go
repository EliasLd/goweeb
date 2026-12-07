package e2e

// Edge answer detection for the live provider suite. This file is
// deliberately ungated: the logic is pure string matching on provider
// errors, so it compiles and is unit-tested in the hermetic gates
// beside its use in the -tags live flow (providers_live_test.go),
// with no live traffic attached.

import (
	"errors"
	"fmt"
	"strings"
	"testing"

	"github.com/EliasLd/goweeb/internal/httpx"
)

// Edge answer markers, taken from the answers the mangaball edge
// serves to flagged IP ranges: the managed challenge of the nightly
// report 2026-11-07 (page title and challenge script host) and the
// WAF block page its moved zone now answers datacenter IPs with
// (page title). A real provider outage never carries these markers,
// and goweeb cannot make an edge answer them by accident: any request
// answered by one was blocked for who asked, not by what goweeb
// requested.
const (
	challengeTitle = "Just a moment"
	challengeHost  = "challenges.cloudflare.com"

	blockPageTitle = "Attention Required"
)

// edgeChallenge reports whether a live call failed because the
// site's edge answered a bot-protection mitigation — a managed
// challenge or an explicit WAF block — instead of the application:
// answers no HTTP client can turn into the resource, keyed to the
// requester's IP reputation alone. From them nothing can be
// concluded about the provider code under test, so the live suite
// skips instead of failing.
func edgeChallenge(err error) bool {
	if err == nil {
		return false
	}

	// Short-circuited answers carry the sentinel; body-excerpted
	// ones reach the markers below.
	if errors.Is(err, httpx.ErrEdgeChallenge) {
		return true
	}

	return matchesChallengeText(err.Error())
}

// matchesChallengeText reports whether a message or a recorded log
// trail identifies an edge mitigation: the httpx sentinel error, the
// managed-challenge page title, its script host, or the WAF block
// page title. Beside the error-path detector, the live suite sniffs
// each check's own trail with it — a mitigation caught mid-download
// never reaches the test as an error, only as the run's log text.
func matchesChallengeText(s string) bool {
	return strings.Contains(s, httpx.ErrEdgeChallenge.Error()) ||
		strings.Contains(s, challengeTitle) ||
		strings.Contains(s, challengeHost) ||
		strings.Contains(s, blockPageTitle)
}

// shortEdgeMessage trims a blocked-response error to the leading
// slice of its message: the challenge page is thousands of bytes of
// scripts and styles no test log needs. The trim is diagnostic only
// and byte-based on purpose.
func shortEdgeMessage(err error) string {
	const limit = 160

	message := err.Error()
	if len(message) <= limit {
		return message
	}

	return message[:limit] + " (truncated)"
}

func TestEdgeChallengeRecognizesTheChallengePage(t *testing.T) {
	// The real body from the nightly job (2026-11-07), reduced to
	// the identifying parts.
	blocked := errors.New(`MangaBall title search returned status 403: ` +
		`<!DOCTYPE html><html lang="en-US"><head>` +
		`<title>Just a moment...</title>` +
		`<script nonce="x">(function(){window._cf_chl_opt={` +
		`cRay:"a574233f5a7fa213",cZone:"mangaball.com"};})()</script>` +
		`<meta http-equiv="content-security-policy" content="` +
		`script-src 'unsafe-inline' https://challenges.cloudflare.com">`)

	if !edgeChallenge(blocked) {
		t.Error("expected the managed challenge to be recognized")
	}

	// The skip reason stays human-sized: the header line of the
	// answer, not the whole challenge page.
	if got := shortEdgeMessage(blocked); len(got) > 172 {
		t.Errorf("shortEdgeMessage() = %d bytes, want the trimmed form", len(got))
	}
}

// The WAF block page the moved zone serves datacenter IPs with
// (nightly rerun 2026-12-07), reduced to the identifying parts. It
// carries none of the managed-challenge markers and no cf-mitigated
// header: the title is the only usable fingerprint.
func TestEdgeChallengeRecognizesTheWafBlockPage(t *testing.T) {
	blocked := errors.New(`MangaBall title search returned status 403: ` +
		`<!DOCTYPE html><html class="no-js ie6 oldie" lang="en-US"><head>` +
		`<title>Attention Required! | Cloudflare</title>` +
		`<h1 data-translate="block_headline">Sorry, you have been ` +
		`blocked</h1>`)

	if !edgeChallenge(blocked) {
		t.Error("expected the WAF block page to be recognized")
	}

	if got := shortEdgeMessage(blocked); len(got) > 172 {
		t.Errorf("shortEdgeMessage() = %d bytes, want the trimmed form", len(got))
	}
}

// The typed sentinel from the httpx short-circuit reaches the
// detector through any wrapping, e.g. the page download chain.
func TestEdgeChallengeRecognizesTheSentinel(t *testing.T) {
	wrapped := fmt.Errorf(
		"failed to download page 1: GET https://mangadot.net/x.webp: %w",
		httpx.ErrEdgeChallenge,
	)

	if !edgeChallenge(wrapped) {
		t.Errorf("the sentinel went unrecognized: %v", wrapped)
	}
}

func TestEdgeChallengeLeavesOtherFailuresAlone(t *testing.T) {
	failures := []error{
		errors.New("Mangadex manga detail returned status: 503"),
		errors.New("failed to decode MangaBall title search: EOF"),
		errors.New("no results to choose from"),
		errors.New("the AniList API answered status 429"),
		nil,
	}

	for _, err := range failures {
		if edgeChallenge(err) {
			t.Errorf("edgeChallenge(%v) = true, want false", err)
		}
	}
}

// A marker in a mid-page position still matches: the title tag
// travels before or after other headers depending on the edge.
func TestEdgeChallengeMatchesRegardlessOfPosition(t *testing.T) {
	suffix := errors.New("MangaBall title detail returned status 503: " +
		strings.Repeat("noise ", 40) + "Just a moment…")

	if !edgeChallenge(suffix) {
		t.Error("expected a trailing marker to match")
	}
}

// The live suite matches recorded trails the same way it detects
// error-path challenges: the sentinel text survives any wrapping.
func TestMatchesChallengeText(t *testing.T) {
	trails := []struct {
		name    string
		trail   string
		matches bool
	}{
		{
			name: "sentinel from a download failure",
			trail: fmt.Sprintf(
				"not bundled: failed to download page 16: %s (cf-mitigated: challenge)",
				httpx.ErrEdgeChallenge,
			),
			matches: true,
		},
		{
			name:    "challenge page title",
			trail:   "GET https://x/: <title>Just a moment...</title>",
			matches: true,
		},
		{
			name:    "challenge script host",
			trail:   "script-src https://challenges.cloudflare.com",
			matches: true,
		},
		{
			name: "WAF block page title",
			trail: "MangaBall title search returned status 403: " +
				"<title>Attention Required! | Cloudflare</title>",
			matches: true,
		},
		{
			name:    "ordinary download failure",
			trail:   "not bundled: unexpected status 403 for https://x/016.bin",
			matches: false,
		},
		{
			name:    "empty trail",
			trail:   "",
			matches: false,
		},
	}

	for _, tc := range trails {
		if got := matchesChallengeText(tc.trail); got != tc.matches {
			t.Errorf(
				"matchesChallengeText(%s) = %v, want %v",
				tc.name,
				got,
				tc.matches,
			)
		}
	}
}
