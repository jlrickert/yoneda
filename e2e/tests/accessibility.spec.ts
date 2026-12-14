import type { Page } from '@playwright/test';
import { test, expect, everyPage } from '../harness/fixtures.ts';
import { findings } from '../harness/axe.ts';

// What axe finds does not depend on the engine that draws the page, so the
// sweeps run in one browser.
test.skip(({ browserName }) => browserName !== 'chromium', 'one browser is enough for a sweep');

/** What axe finds on the page as it is, in light and in dark. */
async function check(page: Page, what: string): Promise<string[]> {
  const found: string[] = [];
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme });
    for (const f of await findings(page)) found.push(`${what} (${colorScheme}): ${f}`);
  }
  return found;
}

test('every page has no WCAG 2.2 A or AA finding, in light and dark', async ({ page }) => {
  test.setTimeout(300_000);
  const found: string[] = [];
  for (const path of await everyPage(page)) {
    await page.goto(path);
    found.push(...(await check(page, path)));
  }
  expect(found).toEqual([]);
});

test('each menu, open, has no WCAG 2.2 A or AA finding, in light and dark', async ({ page }) => {
  await page.goto('/workspace/skills');
  const found: string[] = [];
  for (const name of ['Workspace: Personal', 'Menu']) {
    await page.getByRole('button', { name }).click();
    found.push(...(await check(page, `with ${name} open`)));
    await page.keyboard.press('Escape');
  }
  expect(found).toEqual([]);
});

test('the component gallery has no WCAG 2.2 A or AA finding in any theme, in light and dark', async ({ page }) => {
  test.setTimeout(300_000);
  await page.goto('/admin/components');
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  const theme = page.getByRole('combobox', { name: 'Theme' });
  const themes = await theme
    .getByRole('option')
    .evaluateAll((os) => os.map((o) => ({ value: (o as HTMLOptionElement).value, label: o.textContent!.trim() })));
  expect(themes.length).toBeGreaterThan(1);
  await page.keyboard.press('Escape');

  const found: string[] = [];
  for (const { value, label } of themes) {
    await page.getByRole('button', { name: 'Menu', exact: true }).click();
    await theme.selectOption({ label });
    await page.keyboard.press('Escape');
    // The default theme is the one a page has with no data-theme.
    if (value) await expect(page.locator('html')).toHaveAttribute('data-theme', value);
    else await expect(page.locator('html')).not.toHaveAttribute('data-theme');
    found.push(...(await check(page, label)));
  }
  expect(found).toEqual([]);
});
