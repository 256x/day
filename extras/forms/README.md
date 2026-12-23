# Forms kit: message form, per-post note, "read" button

[日本語](README.ja.md)

Optional. `literalday` only builds static files; receiving something from a
reader needs a server, and this kit uses two Cloudflare Workers for that. With
another service, point the forms at your own endpoint instead.

| What | Files |
|---|---|
| `@message [placeholder]` form | `templates/shortcodes/message.html`, `static/js/message.js`, `workers/message.js` |
| note and "read" buttons under a post | `templates/post-actions.html`, `static/js/*.js`, `workers/*.js` |

## Setup

1. Copy `static/js/` and `templates/shortcodes/message.html` into your site.
2. Append `assets/forms.css` to your `assets/css/style.css`.
3. Add the scripts to `templates/base.html`, once, just before `</body>`:
   ```html
   <script src="/js/message.js"></script>
   <script src="/js/note.js"></script>
   <script src="/js/read.js"></script>
   ```
4. For the buttons, paste `templates/post-actions.html` into
   `templates/base.html` and call `{{ template "postactions" .Page }}` in
   `templates/single.html`.
5. Create the Workers in the Cloudflare dashboard:
   - `workers/message.js`: a Send Email binding `MAIL`, variables `ORIGIN`,
     `FROM`, `TO`
   - `workers/read-counter.js`: a KV namespace binding `READ_KV`, variable
     `ORIGIN`
6. Replace `YOUR-MESSAGE-WORKER` and `YOUR-READ-WORKER` with your Worker URLs.

`ORIGIN` has no trailing slash. The Workers reject other origins, so sending
from `literalday serve` fails, as it should. Pushing your site does not update
a Worker.
