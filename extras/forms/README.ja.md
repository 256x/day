# フォームキット: 一言フォーム、記事ごとのひとこと、「読んだよ」ボタン

[English](README.md)

任意の追加。`literalday` は静的ファイルを作るだけで、読者から何かを受け取るには
サーバーが必要。このキットは Cloudflare Worker を2つ使う。別のサービスを使う場合は、
フォームの送り先を自分の受け口に変える。

| 機能 | ファイル |
|---|---|
| `@message [入力欄の文言]` のフォーム | `templates/shortcodes/message.html`、`static/js/message.js`、`workers/message.js` |
| 記事の下の「ひとこと」と「読んだよ」 | `templates/post-actions.html`、`static/js/*.js`、`workers/*.js` |

## 入れ方

1. `static/js/` と `templates/shortcodes/message.html` をサイトにコピー。
2. `assets/forms.css` を自分の `assets/css/style.css` の末尾に追加。
3. `templates/base.html` の `</body>` の直前に、スクリプトを1回だけ読み込む:
   ```html
   <script src="/js/message.js"></script>
   <script src="/js/note.js"></script>
   <script src="/js/read.js"></script>
   ```
4. ボタンを使う場合、`templates/post-actions.html` を `templates/base.html` に貼り、
   `templates/single.html` で `{{ template "postactions" .Page }}` を呼ぶ。
5. Cloudflare のダッシュボードで Worker を作成:
   - `workers/message.js`: Send Email のバインディング `MAIL`、変数 `ORIGIN`、`FROM`、`TO`
   - `workers/read-counter.js`: KV のバインディング `READ_KV`、変数 `ORIGIN`
6. `YOUR-MESSAGE-WORKER` と `YOUR-READ-WORKER` を自分の Worker の URL に置き換える。

`ORIGIN` は末尾のスラッシュなし。Worker は他のオリジンを拒否するので、
`literalday serve` からの送信は失敗するのが正常。サイトを push しても Worker は
更新されない。
