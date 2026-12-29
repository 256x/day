package main

import (
	"fmt"
	"html"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
	"unicode/utf8"
)

// OGP is what a webcard shows about an external page.
type OGP struct {
	Title       string `json:"title,omitempty"`
	Description string `json:"description,omitempty"`
	Image       string `json:"image,omitempty"`
}

var (
	metaRe    = regexp.MustCompile(`(?i)<meta\s[^>]*>`)
	keyRe     = regexp.MustCompile(`(?i)(?:property|name)\s*=\s*["']([^"']+)["']`)
	contentRe = regexp.MustCompile(`(?i)content\s*=\s*(?:"([^"]*)"|'([^']*)')`)
)

func parseOGP(pageURL, body string) OGP {
	meta := map[string]string{}
	for _, tag := range metaRe.FindAllString(body, -1) {
		k, v := keyRe.FindStringSubmatch(tag), contentRe.FindStringSubmatch(tag)
		if k == nil || v == nil {
			continue
		}
		key := strings.ToLower(k[1])
		if _, ok := meta[key]; !ok && utf8.ValidString(v[1]+v[2]) {
			meta[key] = v[1] + v[2]
		}
	}
	first := func(keys ...string) string {
		for _, k := range keys {
			if meta[k] != "" {
				return meta[k]
			}
		}
		return ""
	}
	o := OGP{
		Title:       html.UnescapeString(first("og:title")),
		Description: strings.TrimSpace(tagRe.ReplaceAllString(html.UnescapeString(first("og:description", "description")), "")),
	}
	if img := html.UnescapeString(first("og:image", "twitter:image")); img != "" {
		base, err1 := url.Parse(pageURL)
		ref, err2 := url.Parse(img)
		if err1 == nil && err2 == nil {
			o.Image = base.ResolveReference(ref).String()
		}
	}
	return o
}

// newOGPCache reads data/ogp.json.
func newOGPCache(web *fetcher, memo *fetchMemo) (*jsonCache[OGP], error) {
	c := &jsonCache[OGP]{
		file:  filepath.Join(web.dir, "data", "ogp.json"),
		label: "webcard",
		fetch: web.fetchOGP,
		memo:  &memo.m,
		onLookup: func(o *OGP) {
			if strings.HasPrefix(o.Image, "http://") {
				o.Image = "" // mixed content
			}
		},
		onStore: func(o *OGP) {
			if !strings.HasPrefix(o.Image, "http://") {
				if strings.HasPrefix(o.Image, "https://") {
					o.Image = web.shrink(o.Image)
				}
				return
			}
			local, err := web.localize(o.Image)
			if err != nil {
				fmt.Printf("failed image %s: %v\n", o.Image, err)
			}
			o.Image = local
		},
	}
	return c, c.load()
}

func (f *fetcher) fetchOGP(u string) (OGP, error) {
	b, _, err := f.get(u, 4<<20)
	if err != nil {
		return OGP{}, err
	}
	return parseOGP(u, string(b)), nil
}
