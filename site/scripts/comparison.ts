// Builds comparison.html from docs/comparison/design.md and results.md, so the page and the documents are one text.
// Run by `pnpm build` and `pnpm dev`. The output is not committed.
import { readFileSync, writeFileSync } from 'node:fs';
import { marked } from 'marked';

const SOURCE = 'https://github.com/djwirz/bid-storm/blob/main/docs/comparison/design.md';
const read = (name: string) => readFileSync(new URL(`../../docs/comparison/${name}`, import.meta.url), 'utf8');
// One page has one h1: the results' headings go down a level. The line between the two says which part was measured.
const results = read('results.md').replace(/^(#+) /gm, '$1# ');
const markdown = `${read('design.md')}\n\n---\n\n*Everything above was written before any run and measured nothing. What follows was measured.*\n\n${results}`;

// Links in the document are relative to docs/comparison/, which the page can't serve. Send them to the repository.
marked.use({
  renderer: {
    link({ href, tokens }) {
      const text = this.parser.parseInline(tokens);
      return `<a href="${new URL(href, SOURCE).href}">${text}</a>`;
    },
  },
});

// A wide table scrolls sideways, so its wrapper is a region the keyboard can reach. Each is
// labelled differently, as a page may not have two landmarks with the same name.
let tables = 0;
const body = marked
  .parse(markdown, { async: false })
  .replaceAll('<table>', () => `<div class="table-scroll" tabindex="0" role="region" aria-label="Table ${++tables}">\n<table>`)
  .replaceAll('</table>', '</table>\n</div>');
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
      <p class="note">Generated from <a href="${SOURCE}">docs/comparison/design.md</a> and <a href="${SOURCE.replace('design', 'results')}">results.md</a>.</p>
    </main>
  </body>
</html>
`;
writeFileSync(new URL('../comparison.html', import.meta.url), page);
