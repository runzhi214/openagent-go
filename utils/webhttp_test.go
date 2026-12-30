package utils

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestValidateRequestURL(t *testing.T) {
	good := []string{"http://example.com/", "https://example.com/a?b=c"}
	for _, u := range good {
		if _, err := ValidateRequestURL(u); err != nil {
			t.Errorf("%s should validate, got %v", u, err)
		}
	}
	bad := []string{
		"ftp://example.com/",           // bad scheme
		"http://evil@169.254.169.254/", // userinfo
		"http://",                      // no host
		"://broken",                    // unparseable
	}
	for _, u := range bad {
		if _, err := ValidateRequestURL(u); err == nil {
			t.Errorf("%s should be rejected", u)
		}
	}
}
func TestScrubURL(t *testing.T) {
	cases := []struct{ in, want string }{
		{"https://example.com/a?token=secret", "https://example.com/a"},
		{"https://example.com/a#frag", "https://example.com/a"},
		{"https://example.com/a?x=1#f", "https://example.com/a"},
		{"https://user:pass@example.com/a", "https://user:pass@example.com/a"}, // userinfo retained (scrub only drops query+fragment)
		// "not a url" parses "successfully" in Go (space → %20), so ScrubURL
		// round-trips it through url.String rather than returning it verbatim.
		// This is the documented behavior (best-effort; malformed is unlikely
		// to carry a usable secret), so we assert the round-trip output.
		{"not a url", "not%20a%20url"},
	}
	for _, c := range cases {
		if got := ScrubURL(c.in); got != c.want {
			t.Errorf("ScrubURL(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestWrapUntrusted(t *testing.T) {
	if got := WrapUntrusted(""); got != "" {
		t.Errorf("empty input should return empty, got %q", got)
	}
	got := WrapUntrusted("hello")
	if !strings.HasPrefix(got, "[Untrusted web content]\n") || !strings.HasSuffix(got, "[/Untrusted web content]") {
		t.Errorf("output must be bracketed, got %q", got)
	}
	if !strings.Contains(got, "hello") {
		t.Errorf("content lost, got %q", got)
	}
}

func TestReadErrorSnippet(t *testing.T) {
	// Reads up to 2 KiB then stops; larger bodies are truncated, not errored.
	big := strings.Repeat("x", 5000)
	snip := ReadErrorSnippet(strings.NewReader(big))
	if len(snip) > 2048 {
		t.Errorf("snippet should be <= 2048 bytes, got %d", len(snip))
	}
	if ReadErrorSnippet(strings.NewReader("")) != "" {
		t.Error("empty body should yield empty snippet")
	}
}

func TestDrainAndClose(t *testing.T) {
	// Serve a body, drain+close it — should not panic and should allow the
	// test server to shut down cleanly (the real contract: connection reuse).
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		testWriteBytes(w, []byte("payload"))
	}))
	defer srv.Close()
	resp, err := http.Get(srv.URL)
	if err != nil {
		t.Fatal(err)
	}
	DrainAndClose(resp.Body) // must not panic
}
