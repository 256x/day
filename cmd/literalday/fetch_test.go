package main

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type fakeWeb map[string]struct{ ctype, body string }

func (f fakeWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	u := r.URL.String()
	if r.URL.Host == "publish.x.com" {
		u = "oembed"
	}
	res := &http.Response{Request: r, Header: http.Header{}, StatusCode: http.StatusOK, Status: "200 OK"}
	page, ok := f[u]
	switch {
	case strings.Contains(u, "busy"):
		res.StatusCode, res.Status = http.StatusServiceUnavailable, "503 Service Unavailable"
	case !ok:
		res.StatusCode, res.Status = http.StatusNotFound, "404 Not Found"
	}
	res.Header.Set("Content-Type", page.ctype)
	res.Body = io.NopCloser(strings.NewReader(page.body))
	return res, nil
}

// TestFetchAll fixes what fetch writes: cards, their http images, favicons and
// posts. Temporary failures are not recorded; permanent ones are.
func TestFetchAll(t *testing.T) {
	png := "\x89PNG\r\n\x1a\nxxxx"
	old := http.DefaultTransport
	defer func() { http.DefaultTransport = old }()
	http.DefaultTransport = fakeWeb{
		"https://a.example/p":     {"text/html", `<meta property="og:title" content="A &amp; B"><meta property="og:image" content="http://a.example/i.png">`},
		"http://a.example/i.png":  {"image/png", png},
		"https://a.example/":      {"text/html", `<link rel="icon" href="/f.png">`},
		"https://a.example/f.png": {"image/png", png},
		"oembed":                  {"application/json", `{"url":"https://x.com/u/status/1","author_name":"N","author_url":"https://x.com/u","html":"<blockquote><p>hi<br>yo</p> <a href=\"x\">May 1</a></blockquote>"}`},
	}
	dir := writeSite(t, map[string]string{
		"site.toml": "base_url = \"https://me.example\"\n",
		"content/posts/20260101.md": "@card https://a.example/p\n@card https://gone.example/x\n" +
			"@card https://busy.example/x\n@card https://www.me.example/own\n@x https://x.com/u/status/1\n",
	})
	if err := fetchAll(dir); err != nil {
		t.Fatal(err)
	}
	ogp := read(t, filepath.Join(dir, "data", "ogp.json"))
	for _, want := range []string{`"title": "A \u0026 B"`, `"image": "/ogp/`, `"https://gone.example/x": {}`} {
		if !strings.Contains(ogp, want) {
			t.Errorf("ogp.json lacks %s:\n%s", want, ogp)
		}
	}
	for _, not := range []string{"busy.example", "me.example"} {
		if strings.Contains(ogp, not) {
			t.Errorf("ogp.json should not record %s", not)
		}
	}
	tw := read(t, filepath.Join(dir, "data", "tweets.json"))
	if !strings.Contains(tw, `"handle": "u"`) || !strings.Contains(tw, `"date": "May 1"`) {
		t.Errorf("tweets.json:\n%s", tw)
	}
	if _, err := os.Stat(filepath.Join(dir, "static", "favicons", "a.example.png")); err != nil {
		t.Error(err)
	}
}
