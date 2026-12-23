package main

import (
	"crypto/sha256"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// fetcher asks other sites for what a site shows about them, and saves files
// into the site directory.
type fetcher struct {
	dir    string
	client *http.Client
}

func newFetcher(dir string) *fetcher {
	return &fetcher{dir: dir, client: &http.Client{Timeout: 15 * time.Second}}
}

type statusError struct {
	code   int
	status string
}

func (e statusError) Error() string { return "status " + e.status }

// transient reports errors worth retrying on a later fetch.
func transient(err error) bool {
	var s statusError
	if errors.As(err, &s) {
		return s.code == http.StatusTooManyRequests || s.code >= 500
	}
	return err != nil
}

func (f *fetcher) get(u string, limit int64) ([]byte, string, error) {
	req, err := http.NewRequest("GET", u, nil)
	if err != nil {
		return nil, "", err
	}
	req.Header.Set("User-Agent", "literalday")
	res, err := f.client.Do(req)
	if err != nil {
		return nil, "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, "", statusError{res.StatusCode, res.Status}
	}
	b, err := io.ReadAll(io.LimitReader(res.Body, limit))
	return b, res.Header.Get("Content-Type"), err
}

// localize stores an http image under static/ogp so https pages can show it.
func (f *fetcher) localize(img string) (string, error) {
	b, ctype, err := f.get(img, 8<<20)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(ctype, "image/") {
		return "", fmt.Errorf("not an image: %s", ctype)
	}
	u, err := url.Parse(img)
	if err != nil {
		return "", err
	}
	ext := strings.ToLower(path.Ext(u.Path))
	if ext == "" {
		ext = "." + strings.TrimPrefix(strings.Split(ctype, ";")[0], "image/")
	}
	sum := sha256.Sum256(b)
	name := fmt.Sprintf("%x", sum[:8]) + ext
	if err := os.MkdirAll(filepath.Join(f.dir, "static", "ogp"), 0o755); err != nil {
		return "", err
	}
	return "/ogp/" + name, os.WriteFile(filepath.Join(f.dir, "static", "ogp", name), b, 0o644)
}

// parallel runs the jobs, a few at a time, and waits for all of them.
func parallel(jobs []func()) {
	var wg sync.WaitGroup
	sem := make(chan struct{}, 8)
	for _, job := range jobs {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			job()
		})
	}
	wg.Wait()
}

// uncached returns the URLs that the directives of the pages ask for and the
// cache lacks. want picks the URL of a directive, or reports false.
func uncached[T any](c *jsonCache[T], pages []*Page, want func(*Shortcode) (string, bool)) map[string]bool {
	todo := map[string]bool{}
	eachDirective(pages, func(s *Shortcode) {
		if u, ok := want(s); ok {
			if _, cached := c.entries[u]; !cached {
				todo[u] = true
			}
		}
	})
	return todo
}

// fetchAll adds every uncached external webcard URL to data/ogp.json, every
// uncached post to data/tweets.json, and saves the missing favicons.
func fetchAll(dir string) error {
	conf, err := loadConfig(dir)
	if err != nil {
		return err
	}
	pages, err := loadPages(dir, conf.Short.Dir)
	if err != nil {
		return err
	}
	web, memo := newFetcher(dir), newFetchMemo()
	c, err := newOGPCache(web, memo)
	if err != nil {
		return err
	}
	t, err := newTweetCache(web, memo)
	if err != nil {
		return err
	}
	todo := uncached(c, pages, func(s *Shortcode) (string, bool) {
		u := s.Get("url")
		host := hostOf(u)
		return u, s.Name == "card" && host != "" && !isOwnHost(conf.BaseURL, host)
	})
	posts := uncached(t, pages, func(s *Shortcode) (string, bool) {
		u := s.Get("url")
		return u, (s.Name == "twitter" || s.Name == "x") && isTweetURL(u)
	})
	var jobs []func()
	for u := range todo {
		jobs = append(jobs, func() { c.store(u) })
	}
	for u := range posts {
		jobs = append(jobs, func() { t.store(u) })
	}
	parallel(jobs)
	icons := web.faviconHosts(conf.BaseURL, pages)
	nIcons := web.fetchFavicons(icons)
	fmt.Printf("fetched %d, cached %d\n", len(todo), len(c.entries))
	if len(icons) > 0 {
		fmt.Printf("favicons: tried %d, saved %d\n", len(icons), nIcons)
	}
	if len(posts) > 0 || len(t.entries) > 0 {
		fmt.Printf("posts: fetched %d, cached %d\n", len(posts), len(t.entries))
	}
	// A site without posts gets no tweets.json.
	if len(t.entries) > 0 {
		if err := t.save(); err != nil {
			return err
		}
	}
	return c.save()
}
