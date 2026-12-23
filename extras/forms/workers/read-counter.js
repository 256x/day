// Counts presses of the "read" button, one number per post (a Cloudflare Worker).
// Bindings: READ_KV (a KV namespace). Variables: ORIGIN (your site).
export default {
  async fetch(request, env) {
    const url = new URL(request.url);
    const reply = (status, body = null) =>
      new Response(body, { status, headers: { "Access-Control-Allow-Origin": env.ORIGIN } });

    if (request.method !== "POST" || url.pathname !== "/read") return reply(404);
    if (request.headers.get("Origin") !== env.ORIGIN) return reply(403);

    const slug = url.searchParams.get("slug");
    if (!slug || slug.length > 200) return reply(400);

    // KV has no atomic increment, so presses that arrive together can be
    // counted once. Good enough for a sense of who is reading.
    const current = parseInt((await env.READ_KV.get(slug)) || "0", 10);
    await env.READ_KV.put(slug, String(current + 1));
    return reply(200, "ok");
  },
};
