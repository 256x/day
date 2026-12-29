# Literal Day users guide

English | [日本語](USERS_GUIDE.ja.md)

[README](../README.md)

## Publish

The result of `literalday build` is plain files in `public/`: no server and
no runtime. Two ways to put them online.

**Build here, upload the folder.** Run `literalday build` on your own machine
and copy `public/` to whatever serves static files: `rsync` to your own server,
a GitHub Pages branch, Netlify's drag and drop, Cloudflare Pages' direct upload,
an S3 bucket. The host needs nothing but the files.

**Let the host build it.** Push the site repository and have the host run one
command whenever you push. Cloudflare Pages works this way (it is what runs
fumi.day). Netlify, GitHub Pages with Actions and similar hosts should work the
same, since all they need is Go and one command, but only Cloudflare Pages has
been tried.

### Pin the version in your site repository

So that the host builds with exactly the version you tested, record it in the
site repository, once:

```
go mod init github.com/you/site
go get -tool github.com/256x/day/cmd/literalday@latest
```

Then the build command is always the same:

```
go tool literalday build
```

with output directory `public`. Run the `go get -tool` line again to upgrade.
`go tool literalday version` prints which release you are running.

The host needs Go. The `tool` line in `go.mod` is from Go 1.24, and
Literal Day itself needs Go 1.26 (one of its libraries does), so `go get -tool`
raises the `go` line of your site to that. An older Go downloads the toolchain
it needs by itself, but on a host it is simpler to ask for a version: on
Cloudflare Pages set the environment variable `GO_VERSION` (to `1.26.0` or
newer, for instance). Other hosts have a similar setting.

## Site layout

```
site.toml                title, base_url, lang, timezone, posts_dir, rss_limit, [[menu]]
content/posts/*.md       the posts, at /posts/<file name>/
content/*.md             fixed pages (about, archives, search ...), at /<file name>/
templates/               base, home, single, list  (required), archives, search
templates/shortcodes/    one file per @directive
assets/css/style.css     minified and fingerprinted
static/                  copied as is
data/ogp.json            link card cache
```

The posts live in `content/posts/`. To use another name, set `posts_dir = "journal"`
in `site.toml`; the address follows. The newest post is the home page,
`/posts/` lists all posts, and `/archive/202601/` lists a month.
Months come from the post dates; there is nothing to tag.

### Front matter

```
---
title: "20260101"
date: 2026-01-01
---
```

TOML (`+++`) works as well. Keys: `title`, `date`, `layout`, `image`,
`url` (override the address), `draft`. A post dated in the future is not
published until that day.

### The subtitle

There is no field for it. The first `###` heading in the body of a post is its
subtitle: write the heading as part of the post, and the lists show it beside
the title, the feed gives it as `20261209 | A day at the sea`, and the search
index carries it. That is how a diary whose titles are dates still says what
each day was about. A post without a
`###` heading simply has no subtitle.

## Language and time zone

`lang` (default `en`) is the language of the site, for the feed and `.Site.Lang`;
`timezone` (default `UTC`, or a name such as `Asia/Tokyo`) is the clock of
the footer year and the feed. Both are set in `site.toml`.

## Make it yours

The starter is plain on purpose. Where to change what:

| to change | edit |
|---|---|
| site name, address, posts folder | `site.toml` |
| the menu in the header (names, addresses, icons) | `[[menu]]` in `site.toml` |
| favicon | replace `static/favicon.svg` (or add `static/favicon.ico` and change the `<link rel="icon">` in `base.html`) |
| colors, fonts, spacing | `assets/css/style.css` |
| header, menu, footer, `<head>` | `templates/base.html` |
| how one post looks | `templates/single.html` |
| the home page | `templates/home.html` |
| lists of posts, a month's posts | `templates/list.html` |
| the archive table, the search page | `templates/archives.html`, `templates/search.html` |
| the about page | `content/about.md` |
| how an `@img`, `@card`, `@youtube`, `@spotify` or `@x` looks | `templates/shortcodes/<name>.html` |
| images and other files served as they are | `static/` (`static/img/` for `@img`) |

Fonts and scripts from other sites go in the `<head>` of `base.html`.

### The menu

```
[[menu]]
name = "Archive"
url = "/archives/"
icon = "fa-regular fa-calendar"   # optional
```

One block per item, in the order shown. With an `icon` (a set of
[Font Awesome](https://fontawesome.com/search?o=r&m=free) free class names) only
the icon is shown, and the name stays as its tooltip and screen reader label.
Without an `icon` the name is shown as text. The starter's `base.html` loads Font
Awesome from a CDN and lists `.Site.Menu`; remove the `<link>` if you use no
icons.

## Search

Every build writes `index.json`, the title and text of every post. The starter's
`search.html` loads it and filters in the browser, so there is nothing to run
and nothing to configure. If you do not want it, delete `content/search.md`,
`templates/search.html` and the Search entry of `[[menu]]` in `site.toml`.

## Directives

A line that starts with `@`, outside code blocks, is replaced by the output of
`templates/shortcodes/<name>.html`.

```
@img photo.jpg                       /img/photo.jpg, from static/img/
@card https://example.com/           link card
@youtube PT2_F-1esPk                 an ID or a URL
@spotify https://open.spotify.com/track/7BKLCZ1jbUBVqRi2FVlTVw
@x https://x.com/jack/status/20      embed a post from X
```

An unknown name stops the build and names the file.

### Link cards

`@card URL` is built from the page's own OGP tags. Write `@card URL Title` to
override the title, or `@card URL IMAGE-URL Title` to set the image too.

Pages are fetched while building when they are not cached. To avoid network
access on every build, cache them once:

```
literalday fetch        # adds new URLs to data/ogp.json
```

Commit `data/ogp.json`. Cached cards are used as they are, with no network.
A card image over 100 KB is saved as a small copy under `static/ogp/`; commit
that too.
To keep a URL from ever being fetched, put `"https://…": {}` in the file.
Links to your own site (`base_url`) are read from the local posts.

`@twitter` and `@x` can show a post without the widget script. The `tweet`
template function returns the name, handle, text, date and link of the post
(`.Name`, `.Handle`, `.Text`, `.Date`, `.Link`), read from X's oEmbed service
and cached in `data/tweets.json` by `literalday fetch`. Images, counts and replies are
not included. When `.Text` is empty, the post could not be read, and a template
can fall back to the widget.

`literalday fetch` also saves each card's site icon as `static/favicons/<host>.<ext>`,
so pages never ask another site for it. The `favicon` template function takes a
host and returns the icon's URL, or an empty string when none was found:
`{{ with favicon .Host }}<img src="{{ . }}">{{ end }}`. Commit the folder.

### Your own directives

Create `templates/shortcodes/hello.html`:

```
<p>Hello, {{ .Get 0 }}!</p>
```

and write `@hello world` in a post. `.Get 0`, `.Get 1` … are the
space-separated words after the name, and `.Rest 1` is the line after the
first word. By name: `.Get "url"` (also `"src"`) is the first word, `"title"`
what follows it, `"text"` the whole line, and a later word such as `loop` is
a flag, `.Get "loop"`. `.Page` is the post being rendered.
The starter's about page has one, `@ldbadge`: a badge that shows the version of
Literal Day, with the `version` function.

### Bookmarklet

Save this as the address of a bookmark. On any page, it copies the line for
that page: `@youtube`, `@spotify` or `@x` where it fits, `@card` otherwise.
Paste it into a post.

```
javascript:(()=>{const l=location,h=l.hostname.replace(/^(www|m|music)\./,''),p=l.pathname;const n=h==='youtu.be'||h==='youtube.com'&&/^\/(watch|shorts\/|live\/)/.test(p)?'youtube':h==='open.spotify.com'&&/\/(track|album|playlist|artist|episode|show)\//.test(p)?'spotify':/^(x|twitter)\.com$/.test(h)&&/\/status\//.test(p)?'x':'card';const s='@'+n+' '+l.href;navigator.clipboard.writeText(s).catch(()=>prompt('copy',s))})()
```

## Templates

Templates are Go [`html/template`](https://pkg.go.dev/html/template), the same
engine Hugo uses. A page template defines `main`, and `base.html` wraps it:

```
{{ define "main" }} … {{ end }}
```

**Layouts**: `home`, `single`, `list` are required. A fixed page can choose
another with `layout:` in its front matter, as `content/search.md` and
`content/archives.md` do. `archives` receives `.Years`, a year-by-month table.

**Data** (`.`):

| | |
|---|---|
| `.Site` | `Title`, `BaseURL`, `RSSLimit`, `Lang`, `Year`, `Menu`, `CSS`, `Integrity` (use the last two in `<link rel="stylesheet">`) |
| `.Title` | page `<title>`, empty on the home page |
| `.Page` | the post: `Title`, `Date`, `Base` (file name), `URL`, `Content`, `Plain`, `Subtitle`, `Image` (front matter `image`, or the first `@img`) |
| `.Prev`, `.Next` | older / newer post |
| `.Pages` | posts on a list page, newest first |
| `.Years` | on `archives`: each year with its 12 months (`Num`, `Key`, `Has`) |
| `.Same` | posts of the same month and day in other years |
| `.Older`, `.Newer` | on a month list: the previous / next month's address |

**Functions**: `abs` (root-relative URL to absolute), `truncate N s`, `base`,
`dir`, `linkify`, `num`, `srcattr` (an `src` attribute that keeps non-ASCII
URLs readable), `version` (the generator's release, such as `v0.3.1`, or `dev`
for a build from source), `webcard` for link cards, and `tweet` for `@twitter` and `@x`.

The starter templates are the shortest working example.

## Differences from Hugo

Same template syntax, nothing else shared. There are no taxonomies to
configure, no `partial`, no `.Site.Pages`, no themes and no shortcode
`{{< >}}` syntax. Directives are one line starting with `@`. In exchange there
is almost nothing to learn.

## Short posts

Posts in `content/hoge/` are short posts apart from the diary: no page of
their own, and not in the post list, the feed or the search. The folder, the
title of the list and its length can be changed in `site.toml`:

```toml
[short]
dir = "notes"       # content/notes/, /notes/, templates/notes.html (default "hoge")
title = "Notes"     # <title> of the list (default: the folder name)
per_page = 12
```

They are numbered from the oldest (`.Num`) and listed newest first, which needs
a template named after the folder. The newest is `.Site.Latest`, and
`{{ short "12" }}` returns number 12, for a directive template that embeds one.
A post tagged with the folder name counts too. Directives are not interpreted
inside short posts, because they are meant to be typed on a phone. The older
names `.HogeNum`, `hoge` and `hoge_per_page` still work. Posting by email is
described in [email-posting.md](email-posting.md).

Anything that can add a Markdown file to that folder can post. If you want to
post from a command line tool or an Android app, open an issue on GitHub.

## Features of the author's own site

Not needed for an ordinary site, and left out of the starter. They are in the
generator because [fumi.day](https://fumi.day) uses them.

### Other directives

`@amazon URL [image] Title | Author` (a card for an Amazon page), `@mixi2`,
`@tiktok`, `@twitter` (the same as `@x`), `@video SRC [autoplay] [loop]` and
`@message [placeholder]`. They need a template of the same name in
`templates/shortcodes/`. `@message` only passes the placeholder text on; the form
and what receives it belong to the site.
