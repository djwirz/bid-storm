import { readFileSync } from 'node:fs';
import { describe, expect, it } from 'vitest';

const markdown = readFileSync(new URL('../../docs/comparison/design.md', import.meta.url), 'utf8');
const links = [...markdown.matchAll(/\]\(([^)\s]+)\)/g)].map((m) => m[1] as string);

const results = readFileSync(new URL('../../docs/comparison/results.md', import.meta.url), 'utf8');

describe('the comparison results', () => {
  it('claims no winner and says what is missing', () => {
    expect(results).toMatch(/no winner/i);
    expect(results).toMatch(/no system has all three/);
  });

  it('has a row for every published recording', () => {
    const rows = results.split('<!-- table:start -->')[1]?.split('<!-- table:end -->')[0]?.match(/^\| \d+ \|/gm);
    expect(rows?.length).toBe(7);
  });
});

describe('the comparison document', () => {
  it('pins every link into Holdfast or holdfast-ex to a full commit', () => {
    const projects = links.filter((l) => /github\.com\/djwirz\/holdfast(-ex)?\//.test(l));
    expect(projects.length).toBeGreaterThan(10);
    for (const l of projects) expect(l, l).toMatch(/\/(blob|tree)\/[0-9a-f]{40}(\/|$)/);
  });

  it('uses the same commit for each project throughout', () => {
    for (const project of ['holdfast', 'holdfast-ex']) {
      const shas = new Set(
        links.map((l) => new RegExp(`github\\.com/djwirz/${project}/(?:blob|tree)/([0-9a-f]{40})`).exec(l)?.[1]).filter(Boolean),
      );
      expect(shas.size, project).toBe(1);
    }
  });

  it('claims no winner', () => {
    expect(markdown).toMatch(/no winner/i);
    expect(markdown).toMatch(/nothing in them was measured/);
  });
});
