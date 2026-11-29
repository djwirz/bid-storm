// Screenshots the pictures in the README and case study. Run `make site` first, then `pnpm readme-image`.
import { chromium } from '@playwright/test';
import { preview } from 'vite';

const server = await preview({ preview: { port: 4174, strictPort: true, host: '127.0.0.1' } });
const browser = await chromium.launch();
try {
  const page = await browser.newPage({ viewport: { width: 1000, height: 900 }, colorScheme: 'light', deviceScaleFactor: 2 });
  await page.goto('http://127.0.0.1:4174/');
  await page.locator('#staircase svg').waitFor();
  await page.addStyleTag({ content: '.controls, .note, .ring { display: none }' });
  await page.locator('section[aria-labelledby="stairs-title"]').screenshot({ path: '../docs/img/staircase.png' });

  // The accepted-bids chart of the rate and hold-delay sweeps, and nothing else.
  // Narrow, so the two charts stack and fill the picture.
  await page.setViewportSize({ width: 560, height: 900 });
  await page.goto('http://127.0.0.1:4174/sweeps.html');
  await page.locator('#sweep-hold_ms svg').first().waitFor();
  await page.addStyleTag({
    content:
      'main > header, main > section, main > p, #legend, #sweep-decline, #sweeps details, #sweeps figure:not(:first-child) { display: none }',
  });
  await page.locator('#sweeps').screenshot({ path: '../docs/img/sweep.png' });
} finally {
  await browser.close();
  await server.close();
}
