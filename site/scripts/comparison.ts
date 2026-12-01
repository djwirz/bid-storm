// Builds comparison.html from docs/comparison/design.md, so the page and the document are one text.
// Run by `pnpm build` and `pnpm dev`. The output is not committed.
import { readFileSync, writeFileSync } from 'node:fs';
import { marked } from 'marked';

const SOURCE = 'https://github.com/djwirz/bid-storm/blob/main/docs/comparison/design.md';
const markdown = readFileSync(new URL('../../docs/comparison/design.md', import.meta.url), 'utf8');

// Links in the document are relative to docs/comparison/, which the page can't serve. Send them to the repository.
marked.use({
  renderer: {
    link({ href, tokens }) {
      const text = this.parser.parseInline(tokens);
      return `<a href="${new URL(href, SOURCE).href}">${text}</a>`;
    },
  },
});

const body = marked.parse(markdown, { async: false });
const page = `<!doctype html>
<html lang="en">
  <head>
    <meta charset="utf-8" />
    <meta name="viewport" content="width=device-width, initial-scale=1" />
    <meta name="description" content="How Holdfast and holdfast-ex differ by design, what a fair test of each difference needs, and what cannot be tested here." />
    <title>bid-storm: how Holdfast and holdfast-ex differ</title>
    <link rel="stylesheet" href="./src/style.css" />
  </head>
  <body>
    <main class="doc">
      <p><a href="./">← Anatomy of one storm</a></p>
      ${body}
      <p class="note">Generated from <a href="${SOURCE}">docs/comparison/design.md</a>.</p>
    </main>
  </body>
</html>
`;
writeFileSync(new URL('../comparison.html', import.meta.url), page);
