package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"path"
	"path/filepath"
	"regexp"
	"strings"
)

// Tweet is what @twitter and @x show about a post, taken from X's oEmbed
// service: the text without the widget, so no script has to run in the page.
// An empty Text means the post could not be read; a template can then fall
// back to the widget.
type Tweet struct {
	Name   string        `json:"name,omitempty"`
	Handle string        `json:"handle,omitempty"`
	Text   template.HTML `json:"text,omitempty"` // only <br> and links are kept
	Date   string        `json:"date,omitempty"`
	Link   string        `json:"link,omitempty"`
}

// newTweetCache reads data/tweets.json.
func newTweetCache(web *fetcher, memo *fetchMemo) (*jsonCache[Tweet], error) {
	c := &jsonCache[Tweet]{
		file:  filepath.Join(web.dir, "data", "tweets.json"),
		label: "tweet",
		fetch: web.fetchTweet,
		memo:  &memo.t,
	}
	return c, c.load()
}

func isTweetURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.TrimPrefix(u.Host, "www.")
	return (u.Scheme == "https" || u.Scheme == "http") && (h == "x.com" || h == "twitter.com") && strings.Contains(u.Path, "/status/")
}

func (f *fetcher) fetchTweet(u string) (Tweet, error) {
	if !isTweetURL(u) {
		return Tweet{}, fmt.Errorf("not the address of a post")
	}
	q := url.Values{"url": {u}, "omit_script": {"1"}, "lang": {"ja"}, "dnt": {"true"}}
	b, _, err := f.get("https://publish.x.com/oembed?"+q.Encode(), 1<<20)
	if err != nil {
		return Tweet{}, err
	}
	return parseTweet(b)
}

var (
	tweetBodyRe = regexp.MustCompile(`(?s)<p[^>]*>(.*?)</p>`)
	tweetDateRe = regexp.MustCompile(`(?s)</p>.*<a [^>]*>([^<]*)</a>\s*</blockquote>`)
	htmlTagRe   = regexp.MustCompile(`<(/?)([a-zA-Z]+)([^>]*)>`)
	hrefRe      = regexp.MustCompile(`href="(https?://[^"]*)"`)
)

func parseTweet(body []byte) (Tweet, error) {
	var o struct {
		URL        string `json:"url"`
		AuthorName string `json:"author_name"`
		AuthorURL  string `json:"author_url"`
		HTML       string `json:"html"`
	}
	if err := json.Unmarshal(body, &o); err != nil {
		return Tweet{}, err
	}
	m := tweetBodyRe.FindStringSubmatch(o.HTML)
	if m == nil {
		return Tweet{}, fmt.Errorf("no text in the response")
	}
	t := Tweet{Name: o.AuthorName, Link: o.URL, Text: template.HTML(cleanTweet(m[1]))}
	if u, err := url.Parse(o.AuthorURL); err == nil {
		t.Handle = path.Base(u.Path)
	}
	if d := tweetDateRe.FindStringSubmatch(o.HTML); d != nil {
		t.Date = strings.TrimSpace(d[1])
	}
	return t, nil
}

// cleanTweet keeps line breaks and plain links, and drops every other tag.
func cleanTweet(s string) string {
	open := 0
	s = htmlTagRe.ReplaceAllStringFunc(s, func(tag string) string {
		g := htmlTagRe.FindStringSubmatch(tag)
		switch strings.ToLower(g[2]) {
		case "br":
			return "<br>"
		case "a":
			if g[1] == "/" {
				if open > 0 {
					open--
					return "</a>"
				}
				return ""
			}
			if h := hrefRe.FindStringSubmatch(g[3]); h != nil {
				open++
				return `<a href="` + h[1] + `" target="_blank" rel="noopener nofollow ugc">`
			}
		}
		return ""
	})
	return s + strings.Repeat("</a>", open)
}
