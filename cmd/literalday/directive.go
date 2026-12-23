package main

import (
	"bytes"
	"fmt"
	"net/url"
	"path"
	"regexp"
	"strings"

	"github.com/yuin/goldmark/parser"
)

// A directive is a line such as "@card https://example.com/ Title".
var directiveRe = regexp.MustCompile(`^@([A-Za-z]\w*)(?:[ \t]+(.*?))?[ \t\r]*$`)

// Shortcode is the data given to templates/shortcodes/<name>.html.
type Shortcode struct {
	Name  string
	Page  *Page
	args  string
	named map[string]string
	pos   []string
}

// Get returns a parameter by name (string) or position (int), "" if absent.
func (s *Shortcode) Get(key any) string {
	switch k := key.(type) {
	case string:
		return s.named[k]
	case int:
		if k >= 0 && k < len(s.pos) {
			return s.pos[k]
		}
	}
	return ""
}

func isLink(s string) bool {
	return strings.HasPrefix(s, "https://") || strings.HasPrefix(s, "http://") || strings.HasPrefix(s, "/")
}

// parseDirective turns the arguments of a directive into named parameters.
// Every directive, a site's own included, gets:
//
//	url, src  the first word
//	title     what follows the first word
//	text      the whole line after the name
//
// and each later word as a parameter of its own name, for flags such as
// "autoplay". The directives below read their arguments differently.
// Titles are always last and run to the end of the line.
func parseDirective(name, args string, page *Page) *Shortcode {
	sc := &Shortcode{Name: name, Page: page, args: args, named: map[string]string{}, pos: strings.Fields(args)}
	at := func(i int) string { return sc.Get(i) }
	for _, word := range sc.pos[min(1, len(sc.pos)):] {
		sc.named[word] = word
	}
	sc.named["url"], sc.named["src"] = at(0), at(0)
	sc.named["title"], sc.named["text"] = sc.Rest(1), sc.Rest(0)
	switch name {
	case "card", "amazon": // URL [image] title
		delete(sc.named, "image")
		if isLink(at(1)) {
			sc.named["image"], sc.named["title"] = at(1), sc.Rest(2)
		}
	case "youtube": // ID or URL
		sc.named["id"] = youtubeID(at(0))
	case "spotify": // type ID, or URL
		sc.named["type"], sc.named["id"] = at(0), at(1)
		if u, err := url.Parse(at(0)); err == nil && u.Host == "open.spotify.com" {
			seg := strings.Split(strings.Trim(u.Path, "/"), "/")
			if len(seg) >= 2 {
				sc.named["type"], sc.named["id"] = seg[len(seg)-2], seg[len(seg)-1]
			}
		}
	case "img": // name (webp under /img) or name.ext
		n := at(0)
		ext := path.Ext(n)
		sc.named["alt"] = strings.TrimSuffix(n, ext)
		delete(sc.named, "border")
		if ext == "" {
			n, sc.named["border"] = n+".webp", "2"
		}
		if !isLink(n) {
			n = "/img/" + n
		}
		sc.named["src"] = n
	}
	return sc
}

// Rest returns what follows the first n words of the line, keeping its spacing.
func (s *Shortcode) Rest(n int) string {
	rest := strings.TrimSpace(s.args)
	for ; n > 0 && rest != ""; n-- {
		i := strings.IndexAny(rest, " \t")
		if i < 0 {
			return ""
		}
		rest = strings.TrimSpace(rest[i:])
	}
	return rest
}

func youtubeID(s string) string {
	u, err := url.Parse(s)
	if err != nil || u.Host == "" {
		return s
	}
	if v := u.Query().Get("v"); v != "" {
		return v
	}
	return path.Base(u.Path)
}

// directives replaces every directive line outside code fences with the result
// of fn.
func directives(src string, fn func(name, args string) string) string {
	lines := strings.Split(src, "\n")
	fence := ""
	for i, line := range lines {
		t := strings.TrimSpace(line)
		switch {
		case fence != "":
			if strings.HasPrefix(t, fence) {
				fence = ""
			}
		case strings.HasPrefix(t, "```") || strings.HasPrefix(t, "~~~"):
			fence = t[:3]
		default:
			if g := directiveRe.FindStringSubmatch(line); g != nil {
				lines[i] = fn(g[1], g[2])
			}
		}
	}
	return strings.Join(lines, "\n")
}

// eachDirective calls fn for every directive of every page.
func eachDirective(pages []*Page, fn func(*Shortcode)) {
	for _, p := range pages {
		directives(p.Raw, func(name, args string) string {
			fn(parseDirective(name, args, p))
			return ""
		})
	}
}

// renderMarkdown expands directives around the markdown conversion so that
// their HTML is never touched by the markdown parser.
func renderMarkdown(p *Page, run func(*Shortcode) (string, error)) (string, error) {
	var outputs []string
	var err error
	src := p.Raw
	// Hoge posts are typed on a phone: "@someone" there is just text.
	if !p.IsHoge() {
		src = directives(src, func(name, args string) string {
			out, e := run(parseDirective(name, args, p))
			if e != nil && err == nil {
				err = e
			}
			outputs = append(outputs, out)
			return fmt.Sprintf("LDSC%dX", len(outputs)-1)
		})
	}
	if err != nil {
		return "", err
	}
	var buf bytes.Buffer
	ctx := parser.NewContext(parser.WithIDs(&headingIDs{used: map[string]int{}}))
	if err := md.Convert([]byte(src), &buf, parser.WithContext(ctx)); err != nil {
		return "", err
	}
	res := buf.String()
	for i := len(outputs) - 1; i >= 0; i-- {
		token := fmt.Sprintf("LDSC%dX", i)
		res = strings.ReplaceAll(res, "<p>"+token+"</p>", outputs[i])
		res = strings.ReplaceAll(res, token, outputs[i])
	}
	return res, nil
}
