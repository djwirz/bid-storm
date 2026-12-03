import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

test('the comparison page loads from the front page, links out only to pinned commits, and has no accessibility violations', async ({ page }) => {
  const errors: string[] = [];
  page.on('pageerror', (e) => errors.push(e.message));
  await page.goto('/');
  await page.getByRole('link', { name: /Holdfast and holdfast-ex/ }).click();
  await expect(page.getByRole('heading', { level: 1 })).toContainText('differ by design');
  await expect(page.getByText('nothing in them was measured')).toBeVisible();
  const hrefs = await page.locator('main a[href*="github.com/djwirz/holdfast"]').evaluateAll((as) => as.map((a) => (a as HTMLAnchorElement).href));
  expect(hrefs.length).toBeGreaterThan(10);
  for (const h of hrefs) expect(h, h).toMatch(/\/(blob|tree)\/[0-9a-f]{40}/);
  for (const scheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme: scheme });
    expect((await new AxeBuilder({ page }).analyze()).violations).toEqual([]);
  }
  expect(errors).toEqual([]);
});
