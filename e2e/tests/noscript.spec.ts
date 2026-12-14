import { test, expect, everyPage } from '../harness/fixtures.ts';

// What the interface does with scripts off. These run in the project
// `chromium-noscript` only.

test('with scripts off every page loads whole, with its heading and its place in the navigation @noscript', async ({ page }) => {
  test.setTimeout(120_000);
  const pages = await everyPage(page);
  expect(pages.length).toBeGreaterThan(20);
  for (const path of pages) {
    await page.goto(path);
    await expect(page.getByRole('heading', { level: 1 }), path).toBeVisible();
    await expect(page.locator('[aria-current="page"]').first(), path).toBeAttached();
  }
});

test('with scripts off a tab is a link to its page @noscript', async ({ page }) => {
  await page.goto('/workspace/skills');
  await page.getByRole('navigation', { name: 'Workspace', exact: true }).getByRole('link', { name: 'Settings' }).click();
  await expect(page).toHaveURL(/\/workspace\/settings$/);
  await expect(page.getByRole('heading', { level: 1, name: 'Settings' })).toBeVisible();
});

test('with scripts off the menus still open, and offer no appearance control that could not work @noscript', async ({ page }) => {
  await page.goto('/workspace/skills');
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await expect(page.getByRole('navigation', { name: 'More' }).getByRole('link', { name: 'Administration' })).toBeVisible();
  await expect(page.getByRole('combobox', { name: 'Theme' })).toBeHidden();
  await expect(page.getByRole('combobox', { name: 'Appearance' })).toBeHidden();
});

test.describe(() => {
  test.use({ viewport: { width: 390, height: 720 } });

  test('with scripts off on a narrow screen, Sections is a link to the rail, which follows the page @noscript', async ({ page }) => {
    await page.goto('/library/workspaces');
    const rail = page.getByRole('complementary', { name: 'Sections' });
    await expect(rail.getByRole('link', { name: /Members/ })).toBeVisible();
    await expect(rail.getByRole('link', { name: 'Close' })).toBeHidden();

    await page.getByRole('link', { name: 'Sections' }).click();
    await expect(page).toHaveURL(/#rail$/);
    await expect(rail.getByRole('link', { name: /Members/ })).toBeInViewport();

    await rail.getByRole('link', { name: /Members/ }).click();
    await expect(page.getByRole('heading', { level: 1, name: 'Members' })).toBeVisible();
  });
});
