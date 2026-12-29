# Literal Day ユーザーズガイド

[English](USERS_GUIDE.md) | 日本語

[README](../README.ja.md)

## 公開する

`literalday build` の結果は `public/` の中の普通のファイルで、サーバーも実行環境も要らない。公開の方法は2つある。

**手元でビルドして、フォルダをアップロードする。**

自分のマシンで `literalday build` を実行し、`public/` を静的ファイルを配信できる場所にコピーする。自前サーバーへの `rsync`、GitHub Pages のブランチ、Netlify のドラッグ&ドロップ、Cloudflare Pages の直接アップロード、S3 のバケットなど。ホスト側に必要なのはファイルだけ。

**ホストにビルドさせる。**

サイトのリポジトリを push すると、ホストが1つのコマンドを実行する。Cloudflare Pages はこの方法で動く(fumi.day もこれ)。Netlify や GitHub Pages(Actions 経由)なども、必要なのは Go と1つのコマンドだけなので同じように動くはずだが、試したのは Cloudflare Pages だけ。

### サイトのリポジトリでバージョンを固定する

ホストがテストしたのと同じバージョンでビルドするように、サイトのリポジトリにバージョンを記録しておく(最初に1回だけ)。

```
go mod init github.com/you/site
go get -tool github.com/256x/day/cmd/literalday@latest
```

そうすれば、ビルドコマンドは常に同じになる。

```
go tool literalday build
```

出力ディレクトリは `public`。更新するときは `go get -tool` の行をもう一度実行する。`go tool literalday version` で、使っているリリースが分かる。

ホストには Go が必要。`go.mod` の `tool` 行は Go 1.24 からの機能で、Literal Day 自体も Go 1.26 を必要とする(依存ライブラリの1つが要求するため)。そのため `go get -tool` を実行すると、サイトの `go` 行もそのバージョンに上がる。古い Go でも必要なツールチェーンは自動で取得されるが、ホストではバージョンを指定するほうが簡単。Cloudflare Pages なら、環境変数 `GO_VERSION` を設定する(たとえば `1.26.0` 以上)。ほかのホストにも同様の設定がある。

## サイトの構成

```
site.toml                title, base_url, lang, timezone, posts_dir, rss_limit, [[menu]]
content/posts/*.md       記事。/posts/<ファイル名>/ に出力
content/*.md             固定ページ(about, archives, search など)。/<ファイル名>/ に出力
templates/               base, home, single, list (必須), archives, search
templates/shortcodes/    @記法ごとに1ファイル
assets/css/style.css     圧縮してハッシュ付きの名前で出力
static/                  そのままコピー
data/ogp.json            リンクカードのキャッシュ
```

記事は `content/posts/` に置く。別の名前にするには `site.toml` に `posts_dir = "journal"` のように指定する。アドレスもそれに合わせて変わる。最新の記事がホームページになり、`/posts/` が全記事の一覧、`/archive/202601/` が月ごとの一覧になる。月は記事の日付から決まるので、タグ付けは要らない。

### front matter

```
---
title: "20260101"
date: 2026-01-01
---
```

TOML(`+++`)でも書ける。キーは `title`、`date`、`layout`、`image`、`url`(アドレスの上書き)、`draft`。未来の日付の記事はその日まで公開されない。

### サブタイトル

専用の項目はない。記事の本文にある最初の `###` 見出しがサブタイトルになる。見出しを記事の一部として書けば、一覧ではタイトルの横に表示され、フィードでは `20261209 | A day at the sea` の形になり、検索データにも入る。タイトルが日付の日記でも、その日が何の日だったかが分かる仕組み。`###` 見出しが無い記事には、サブタイトルが無いだけ。

## 言語とタイムゾーン

`site.toml` の `lang`(既定は `en`)でサイトの言語(フィードと `.Site.Lang`)、`timezone`(既定は `UTC`。`Asia/Tokyo` のような名前)でフッタの年とフィードの時刻を決める。

## 自分のものにする

雛形はごくシンプルにしてある。何かを変えたい時に、どのファイルを編集すればいいかは以下の通り。

| 変えたいもの | 編集するもの |
|---|---|
| サイト名、アドレス、記事のフォルダ | `site.toml` |
| ヘッダのメニュー(名前、アドレス、アイコン) | `site.toml` の `[[menu]]` |
| ファビコン | `static/favicon.svg` を差し替える(または `static/favicon.ico` を足して、`base.html` の `<link rel="icon">` を変える) |
| 色、フォント、余白 | `assets/css/style.css` |
| ヘッダ、メニュー、フッタ、`<head>` | `templates/base.html` |
| 記事1本の見た目 | `templates/single.html` |
| ホームページ | `templates/home.html` |
| 記事の一覧、月ごとの一覧 | `templates/list.html` |
| アーカイブの表、検索ページ | `templates/archives.html`、`templates/search.html` |
| about ページ | `content/about.md` |
| `@img`、`@card`、`@youtube`、`@spotify`、`@x` の見た目 | `templates/shortcodes/<名前>.html` |
| そのまま配信する画像などのファイル | `static/`(`@img` 用は `static/img/`) |

他のサイトのフォントやスクリプトは、`base.html` の `<head>` に書く。

### メニュー

```
[[menu]]
name = "Archive"
url = "/archives/"
icon = "fa-regular fa-calendar"   # 省略可
```

1項目が1ブロック。書いた順に並ぶ。`icon`([Font Awesome](https://fontawesome.com/search?o=r&m=free) の無料版のクラス名)を指定すると、アイコンだけが表示され、名前はツールチップと読み上げ用のラベルとして残る。`icon` が無ければ、名前が文字で表示される。雛形の `base.html` は Font Awesome を CDN から読み込み、`.Site.Menu` を並べている。アイコンを使わないなら、`<link>` を消してよい。

## 検索

ビルドのたびに `index.json` が作られる。全記事のタイトルと本文が入っている。雛形の `search.html` がそれを読み込み、ブラウザの中で絞り込むので、動かすものも、設定するものも要らない。検索が要らなければ、`content/search.md`、`templates/search.html`、`site.toml` の `[[menu]]` にある Search の項目を削除する。

## @記法

コードブロックの外にある、`@` で始まる行(@記法)は、`templates/shortcodes/<名前>.html` の出力に置き換えられる。

```
@img photo.jpg                       /img/photo.jpg 。static/img/ から
@card https://example.com/           リンクカード
@youtube PT2_F-1esPk                 ID または URL
@spotify https://open.spotify.com/track/7BKLCZ1jbUBVqRi2FVlTVw
@x https://x.com/jack/status/20      X の投稿を埋め込む
```

未知の名前があると、ビルドがそのファイル名を示して止まる。

### リンクカード

`@card URL` は、そのページ自身の OGP タグから作られる。`@card URL タイトル` でタイトルを上書きでき、`@card URL 画像のURL タイトル` で画像も指定できる。

キャッシュに無いページはビルド中に取得する。ビルドのたびにネットワークへ接続したくなければ、一度キャッシュしておく。

```
literalday fetch        # 新しい URL を data/ogp.json に追加
```

`data/ogp.json` はコミットしておく。キャッシュ済みのカードはネットワーク無しでそのまま使われる。取得したくない URL はこのファイルに `"https://…": {}` と書いておく。自分のサイト(`base_url`)へのリンクはローカルの記事から取得する。100KB を超えるカード画像は、縮小したコピーを `static/ogp/` に保存する。これもコミットする。

`@twitter` と `@x` はウィジェットのスクリプト無しで表示できる。テンプレート関数 `tweet` が、投稿の名前・ID・本文・日付・リンク(`.Name`、`.Handle`、`.Text`、`.Date`、`.Link`)を返す。X の oEmbed から読み取り、`literalday fetch` が `data/tweets.json` にキャッシュする。画像・いいね数・返信は含まれない。`.Text` が空なら投稿を読めなかったので、テンプレートでウィジェットに戻せる。

`literalday fetch` はカードのサイトのアイコンも `static/favicons/<ホスト>.<拡張子>` に保存する。ページが他のサイトにアイコンを取りに行くことはない。テンプレート関数 `favicon` はホストを受け取ってアイコンの URL を返す。見つからなければ空文字列。`{{ with favicon .Host }}<img src="{{ . }}">{{ end }}`。フォルダごとコミットする。

### 自分の@記法を作る

`templates/shortcodes/hello.html` を作る。

```
<p>Hello, {{ .Get 0 }}!</p>
```

記事に `@hello world` と書く。`.Get 0`、`.Get 1` … は、名前の後ろに空白で区切って書いた語。`.Rest 1` は、最初の語より後ろの全部。名前でも取れる。`.Get "url"`(`"src"` も同じ)は最初の語、`"title"` はその後ろ、`"text"` は行全体。2語目以降の `loop` のような語は `.Get "loop"` で有無が分かる。`.Page` は、いま表示している記事。雛形の about ページに、例として `@ldbadge`(`version` 関数で、Literal Day のバージョンを表示するバッジ)が入っている。

### ブックマークレット

次の1行をブックマークのアドレスとして保存する。ページを開いて押すと、そのページ用の行(YouTube、Spotify、X は `@youtube`、`@spotify`、`@x`、その他は `@card`)がコピーされるので、記事に貼る。

```
javascript:(()=>{const l=location,h=l.hostname.replace(/^(www|m|music)\./,''),p=l.pathname;const n=h==='youtu.be'||h==='youtube.com'&&/^\/(watch|shorts\/|live\/)/.test(p)?'youtube':h==='open.spotify.com'&&/\/(track|album|playlist|artist|episode|show)\//.test(p)?'spotify':/^(x|twitter)\.com$/.test(h)&&/\/status\//.test(p)?'x':'card';const s='@'+n+' '+l.href;navigator.clipboard.writeText(s).catch(()=>prompt('copy',s))})()
```

## テンプレート

テンプレートは Go の [`html/template`](https://pkg.go.dev/html/template) で、Hugo と同じエンジン。ページのテンプレートが `main` を定義し、`base.html` がそれを包む。

```
{{ define "main" }} … {{ end }}
```

**レイアウト**: `home`、`single`、`list` は必須。固定ページは front matter の `layout:` で別のレイアウトを選べる(`content/search.md` や `content/archives.md` がそうしている)。`archives` は `.Years`(年×月の表)を受け取る。

**データ**(`.`)

| | |
|---|---|
| `.Site` | `Title`、`BaseURL`、`RSSLimit`、`Lang`、`Year`、`Menu`、`CSS`、`Integrity`(後ろの2つは `<link rel="stylesheet">` に使う) |
| `.Title` | ページの `<title>`。ホームでは空 |
| `.Page` | 記事: `Title`、`Date`、`Base`(ファイル名)、`URL`、`Content`、`Plain`、`Subtitle`、`Image`(front matter の `image`、なければ最初の `@img`) |
| `.Prev`、`.Next` | 古い記事 / 新しい記事 |
| `.Pages` | 一覧ページの記事。新しい順 |
| `.Years` | `archives` で、各年とその12か月(`Num`、`Key`、`Has`) |
| `.Same` | 別の年の、同じ月日の記事 |
| `.Older`、`.Newer` | 月ごとの一覧で、前の月 / 次の月のアドレス |

**関数**: `abs`(ルート相対 URL を絶対 URL に)、`truncate N s`、`base`、`dir`、`linkify`、`num`、`srcattr`(非 ASCII の URL を読める形のまま保つ `src` 属性)、`version`(ジェネレータのリリース。`v0.3.1` など。ソースからのビルドなら `dev`)、リンクカード用の `webcard`、`@twitter` と `@x` 用の `tweet`。

雛形のテンプレートがいちばん短い動く例。

## Hugo との違い

テンプレートの構文は同じで、共通するのはそれだけ。タクソノミーの設定も、`partial` も、`.Site.Pages` も、テーマも、ショートコードの `{{< >}}` 構文も無い。@記法は `@` で始まる1行。そのかわり、覚えることがほとんど無い。

## 短い投稿

`content/hoge/` にある記事は日記とは別の短い投稿になる。専用のページは無く、記事の一覧にも、フィードにも、検索にも出ない。フォルダ名、一覧のタイトル、1ページの件数は `site.toml` で変えられる。

```toml
[short]
dir = "notes"       # content/notes/、/notes/、templates/notes.html(省略時は "hoge")
title = "メモ"      # 一覧の <title>(省略時はフォルダ名)
per_page = 12
```

古い順に番号が振られ(`.Num`)、新しい順に一覧になる。一覧にはフォルダと同じ名前のテンプレートが必要。最新のものが `.Site.Latest`。`{{ short "12" }}` は12番を返すので、埋め込み用の@記法のテンプレートで使う。フォルダ名のタグが付いた記事も短い投稿になる。短い投稿の中では、@記法は解釈されない(スマホで打つ想定のため)。旧名の `.HogeNum`、`hoge`、`hoge_per_page` も使える。メールでの投稿のしかたは、[email-posting.md](email-posting.md)(英語)。

そのフォルダに Markdown ファイルを置ける手段なら、何からでも投稿できる。コマンドラインや Android アプリから投稿したい場合は、GitHub の Issue で連絡を。

## 作者のサイト固有の機能

ふつうのサイトには要らないので、雛形には入れていない。[fumi.day](https://fumi.day) が使っているため、ジェネレータの中には入っている。

### そのほかの@記法

`@amazon URL [画像] タイトル | 著者`(Amazon のページのカード)、`@mixi2`、`@tiktok`、`@twitter`(`@x` と同じ)、`@video SRC [autoplay] [loop]`、`@message [入力欄の文言]`。それぞれ、同じ名前のテンプレートが `templates/shortcodes/` に必要。`@message` は入力欄の文言を渡すだけで、フォームと、送信を受け取る処理はサイトの側にある。
