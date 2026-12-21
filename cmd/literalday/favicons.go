package main

import (
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Favicons are saved under static/favicons/<host>.<ext> by literalday fetch, so a
// page never asks another site for them. A host whose icon could not be
// found has no file, and a template shows nothing for it.

const faviconLimit = 128 << 10

var (
	linkTagRe = regexp.MustCompile(`(?i)<link\s[^>]*>`)
	relRe     = regexp.MustCompile(`(?i)\brel\s*=\s*["']([^"']+)["']`)
	hrefAttr  = regexp.MustCompile(`(?i)\bhref\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

func faviconName(host string) string {
	return strings.NewReplacer(":", "_", "/", "_", "\\", "_").Replace(host)
}

// faviconPath returns the URL of the saved icon for host, or "".
func faviconPath(dir, host string) string {
	if host == "" {
		return ""
	}
	m, _ := filepath.Glob(filepath.Join(dir, "static", "favicons", faviconName(host)+".*"))
	if len(m) == 0 {
		return ""
	}
	return "/favicons/" + filepath.Base(m[0])
}

// faviconCandidates lists where a page says its icon is, then /favicon.ico.
// A touch icon comes last because it is much larger.
func faviconCandidates(pageURL, body string) []string {
	base, err := url.Parse(pageURL)
	if err != nil {
		return nil
	}
	var icons, touch []string
	for _, tag := range linkTagRe.FindAllString(body, -1) {
		r, h := relRe.FindStringSubmatch(tag), hrefAttr.FindStringSubmatch(tag)
		if r == nil || h == nil {
			continue
		}
		ref, err := url.Parse(strings.TrimSpace(h[1] + h[2]))
		if err != nil || ref.String() == "" {
			continue
		}
		abs := base.ResolveReference(ref).String()
		for _, w := range strings.Fields(strings.ToLower(r[1])) {
			switch w {
			case "icon":
				icons = append(icons, abs)
			case "apple-touch-icon":
				touch = append(touch, abs)
			}
		}
	}
	fallback := base.ResolveReference(&url.URL{Path: "/favicon.ico"}).String()
	return append(append(icons, fallback), touch...)
}

// faviconExt names the format of an image, or "" if b is not one we keep.
func faviconExt(b []byte, ctype string) string {
	switch http.DetectContentType(b) {
	case "image/png":
		return ".png"
	case "image/jpeg":
		return ".jpg"
	case "image/gif":
		return ".gif"
	case "image/webp":
		return ".webp"
	case "image/x-icon":
		return ".ico"
	}
	if strings.Contains(strings.ToLower(ctype), "svg") && strings.Contains(string(b), "<svg") {
		return ".svg"
	}
	return ""
}

// storeFavicon saves the icon of host; it reports whether one was found.
func (c *ogpCache) storeFavicon(host string) bool {
	root := "https://" + host + "/"
	var cands []string
	if page, _, err := c.get(root, 2<<20); err == nil {
		cands = faviconCandidates(root, string(page))
	} else {
		cands = faviconCandidates(root, "")
	}
	for _, u := range cands {
		if !strings.HasPrefix(u, "https://") {
			continue // mixed content
		}
		b, ctype, err := c.get(u, faviconLimit+1)
		if err != nil || len(b) == 0 || len(b) > faviconLimit {
			continue
		}
		ext := faviconExt(b, ctype)
		if ext == "" {
			continue
		}
		dir := filepath.Join(c.dir, "static", "favicons")
		if err := os.MkdirAll(dir, 0o755); err != nil {
			fmt.Printf("failed favicon %s: %v\n", host, err)
			return false
		}
		if err := os.WriteFile(filepath.Join(dir, faviconName(host)+ext), b, 0o644); err != nil {
			fmt.Printf("failed favicon %s: %v\n", host, err)
			return false
		}
		return true
	}
	return false
}

// faviconHosts returns the hosts whose icons a site shows and that are not
// saved yet: those of external cards, x.com for posts, amazon.co.jp for @amazon.
func (c *ogpCache) faviconHosts(baseURL string, pages []*Page) []string {
	set := map[string]bool{}
	for _, p := range pages {
		directives(p.Raw, func(name, args string) string {
			switch name {
			case "card":
				if h := hostOf(parseDirective(name, args, p).Get("url")); h != "" && !isOwnHost(baseURL, h) {
					set[h] = true
				}
			case "twitter", "x":
				set["x.com"] = true
			case "amazon":
				set["amazon.co.jp"] = true
			}
			return ""
		})
	}
	var todo []string
	for h := range set {
		if faviconPath(c.dir, h) == "" {
			todo = append(todo, h)
		}
	}
	sort.Strings(todo)
	return todo
}

// fetchFavicons saves the missing icons and reports how many were found.
func (c *ogpCache) fetchFavicons(hosts []string) (found int) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	sem := make(chan struct{}, 8)
	for _, h := range hosts {
		sem <- struct{}{}
		wg.Go(func() {
			defer func() { <-sem }()
			ok := c.storeFavicon(h)
			mu.Lock()
			defer mu.Unlock()
			if ok {
				found++
			} else {
				fmt.Printf("no favicon %s\n", h)
			}
		})
	}
	wg.Wait()
	return found
}
