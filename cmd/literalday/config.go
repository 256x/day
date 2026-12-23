package main

import (
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"time"
	_ "time/tzdata" // zone names work on hosts without a zoneinfo database

	"github.com/BurntSushi/toml"
)

// Config is site.toml.
type Config struct {
	Title       string     `toml:"title"`
	BaseURL     string     `toml:"base_url"` // without trailing slash
	RSSLimit    int        `toml:"rss_limit"`
	HogePerPage int        `toml:"hoge_per_page"` // older name of short.per_page
	Short       Short      `toml:"short"`
	PostsDir    string     `toml:"posts_dir"` // directory under content/ that holds the posts
	Menu        []MenuItem `toml:"menu"`
	Lang        string     `toml:"lang"`     // language code of the site, for <html lang> and the feed
	Timezone    string     `toml:"timezone"` // IANA name; the clock of the footer year and the feed

	Loc *time.Location `toml:"-"` // Timezone, loaded
}

// Short is [short] of site.toml: short posts kept apart from the others.
type Short struct {
	Dir     string `toml:"dir"`      // directory under content/, the address, and the template's name
	Title   string `toml:"title"`    // <title> of the list pages
	PerPage int    `toml:"per_page"` // posts per list page
}

// reserved are names that already mean something under content/ or templates/.
var reserved = []string{"", ".", "..", "about", "archive", "archives", "home", "list", "search", "single"}

func plainDir(name string) bool {
	return !strings.ContainsAny(name, "/\\") && !slices.Contains(reserved, name)
}

// MenuItem is one [[menu]] entry of site.toml, for the templates to list.
type MenuItem struct {
	Name string `toml:"name"` // text, and the label of an icon
	URL  string `toml:"url"`
	Icon string `toml:"icon"` // class names of an icon font, such as "fa-solid fa-house"
}

func loadConfig(dir string) (Config, error) {
	c := Config{RSSLimit: 20, HogePerPage: 12, PostsDir: "posts", Lang: "en", Timezone: "UTC", Short: Short{Dir: "hoge"}}
	if _, err := toml.DecodeFile(filepath.Join(dir, "site.toml"), &c); err != nil {
		return c, err
	}
	c.BaseURL = strings.TrimSuffix(c.BaseURL, "/")
	loc, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return c, fmt.Errorf("site.toml: timezone must be a name such as \"UTC\" or \"Asia/Tokyo\": %v", err)
	}
	c.Loc = loc
	if c.Short.Title == "" && c.Short.Dir != "" {
		c.Short.Title = capitalize(c.Short.Dir)
	}
	switch {
	case hostOf(c.BaseURL) == "":
		return c, fmt.Errorf("site.toml: base_url must be an absolute URL")
	case c.HogePerPage < 1:
		return c, fmt.Errorf("site.toml: hoge_per_page must be at least 1")
	case !plainDir(c.Short.Dir):
		return c, fmt.Errorf("site.toml: short.dir must be a plain directory name under content/, not %q", c.Short.Dir)
	case c.Short.PerPage < 0:
		return c, fmt.Errorf("site.toml: short.per_page must not be negative")
	case !plainDir(c.PostsDir) || c.PostsDir == c.Short.Dir:
		return c, fmt.Errorf("site.toml: posts_dir must be a plain directory name under content/, not %q", c.PostsDir)
	case c.RSSLimit < 0:
		return c, fmt.Errorf("site.toml: rss_limit must not be negative")
	}
	if c.Short.PerPage == 0 {
		c.Short.PerPage = c.HogePerPage
	}
	for i, m := range c.Menu {
		if m.Name == "" || m.URL == "" {
			return c, fmt.Errorf("site.toml: menu entry %d needs both name and url", i+1)
		}
	}
	return c, nil
}
