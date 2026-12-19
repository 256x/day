package main

import (
	"encoding/json"
	"fmt"
	"html/template"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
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

type tweetCache struct {
	og      *ogpCache // its HTTP client, and the site directory
	mu      sync.Mutex
	entries map[string]Tweet
	memo    *fetchMemo
}

func loadTweets(og *ogpCache, memo *fetchMemo) (*tweetCache, error) {
	c := &tweetCache{og: og, entries: map[string]Tweet{}, memo: memo}
	b, err := os.ReadFile(filepath.Join(og.dir, "data", "tweets.json"))
	if os.IsNotExist(err) {
		return c, nil
	}
	if err != nil {
		return nil, err
	}
	return c, json.Unmarshal(b, &c.entries)
}

func (c *tweetCache) save() error {
	if len(c.entries) == 0 {
		return nil
	}
	b, err := json.MarshalIndent(c.entries, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Join(c.og.dir, "data"), 0o755); err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(c.og.dir, "data", "tweets.json"), append(b, '\n'), 0o644)
}

// lookup uses the cache and fetches an unknown post without storing it on disk.
func (c *tweetCache) lookup(u string) Tweet {
	if t, ok := c.entries[u]; ok {
		return t
	}
	once, _ := c.memo.t.LoadOrStore(u, sync.OnceValue(func() Tweet {
		t, err := c.fetch(u)
		if err != nil {
			fmt.Fprintf(os.Stderr, "warning: tweet %s: %v\n", u, err)
		}
		return t
	}))
	return once.(func() Tweet)()
}

func isTweetURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil {
		return false
	}
	h := strings.TrimPrefix(u.Host, "www.")
	return (u.Scheme == "https" || u.Scheme == "http") && (h == "x.com" || h == "twitter.com") && strings.Contains(u.Path, "/status/")
}

func (c *tweetCache) fetch(u string) (Tweet, error) {
	if !isTweetURL(u) {
		return Tweet{}, fmt.Errorf("not the address of a post")
	}
	q := url.Values{"url": {u}, "omit_script": {"1"}, "lang": {"ja"}, "dnt": {"true"}}
	b, _, err := c.og.get("https://publish.x.com/oembed?"+q.Encode(), 1<<20)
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

// uncached returns the posts that the cache file lacks.
func (c *tweetCache) uncached(pages []*Page) map[string]bool {
	todo := map[string]bool{}
	for _, p := range pages {
		directives(p.Raw, func(name, args string) string {
			if name == "twitter" || name == "x" {
				u := parseDirective(name, args, p).Get("url")
				if _, ok := c.entries[u]; !ok && isTweetURL(u) {
					todo[u] = true
				}
			}
			return ""
		})
	}
	return todo
}

// store fetches one post into the cache. Temporary failures are not recorded.
func (c *tweetCache) store(u string) {
	t, err := c.fetch(u)
	if err != nil {
		fmt.Printf("failed %s: %v\n", u, err)
	}
	if transient(err) {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[u] = t
}
