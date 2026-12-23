---
name: unfurl
description: "Use only when the user asks to unfurl a link, page or site, or asks for its share image, preview card, OG tags or SEO meta."
---

Unfurl means a pasted link shows a branded preview card in WhatsApp, Slack, X and LinkedIn, and the page carries the brand in the tab too. Add the standard Open Graph and Twitter tags as usual, in the static HTML, because unfurl bots don't run JavaScript. On top of that:

1. **Make the brand assets when they're missing.** Use the project's own logo, or make one simple original SVG mark (a wordmark or a single glyph); third-party logos come from svgl (https://svgl.app/docs/api). Build the 1200×630 share image from the mark and the one-liner in the product's colours, with nothing important near the edges. Add favicons (SVG plus a PNG fallback), an `apple-touch-icon` and `theme-color`.
2. **Demos, decks and internal tools get `noindex` and the full card anyway.** Link-preview bots ignore `noindex`, so the card still shows while search engines stay out. A public product serves `robots.txt` (allow all) and `sitemap.xml` instead. When the link carries an access key, the card's URLs must work with that key or without any gate.
3. **Check the live link.** After deploy, fetch the exact URL you'll send, without cookies, and confirm every tag renders with absolute URLs and the image returns 200. Done when the card shows the right title, text and image.
