// Receives the message forms and mails them to you (a Cloudflare Worker).
// Bindings: MAIL (Send Email).
// Variables: ORIGIN (your site, e.g. https://example.com), FROM (a sender on
// your domain), TO (a verified destination address).
const MAX = 1000;

export default {
  async fetch(request, env) {
    const reply = (status) =>
      new Response(null, { status, headers: { "Access-Control-Allow-Origin": env.ORIGIN } });

    if (request.method !== "POST") return reply(405);
    if (request.headers.get("Origin") !== env.ORIGIN) return reply(403);
    if (Number(request.headers.get("Content-Length")) > 20000) return reply(413);

    const form = new URLSearchParams(await request.text());
    // A field people cannot see. A filled one means a bot: pretend it worked.
    if (form.get("url")) return reply(204);

    const message = (form.get("message") || "").trim();
    if (!message || message.length > MAX) return reply(400);

    // The post the message was sent from, added only if it is on your site.
    const p = form.get("page") || "";
    const page = p.startsWith(`${env.ORIGIN}/`) && p.length < 200 ? p : "";

    try {
      await env.MAIL.send({ from: env.FROM, to: env.TO, subject: "message from your site", text: page ? `${message}\n\n--\n${page}` : message });
    } catch (e) {
      console.error(e.code, e.message);
      return reply(502);
    }
    return reply(204);
  },
};
