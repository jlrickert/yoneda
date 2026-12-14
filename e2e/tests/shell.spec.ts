import { test, expect } from '../harness/fixtures.ts';

/** Marks the document, so a test can tell whether a new one was loaded. */
const mark = (page: import('@playwright/test').Page) =>
  page.evaluate(() => {
    (window as unknown as { kept: boolean }).kept = true;
  });
const kept = (page: import('@playwright/test').Page) =>
  page.evaluate(() => (window as unknown as { kept?: boolean }).kept === true);

test('the root address leads to the workspace', async ({ page }) => {
  await page.goto('/');
  await expect(page).toHaveURL(/\/workspace\/skills$/);
  await expect(page.getByRole('heading', { level: 1, name: 'Skills' })).toBeVisible();
});

test('choosing a tab changes the page, its title and the current tab, and keeps the shell', async ({ page }) => {
  await page.goto('/workspace/skills');
  await mark(page);
  const tabs = page.getByRole('navigation', { name: 'Workspace', exact: true });
  await tabs.getByRole('link', { name: 'Chats' }).click();

  await expect(page).toHaveURL(/\/workspace\/chats$/);
  await expect(page).toHaveTitle('Chats - yoneda');
  await expect(page.getByRole('heading', { level: 1, name: 'Chats' })).toBeVisible();
  await expect(tabs.getByRole('link', { name: 'Chats' })).toHaveAttribute('aria-current', 'page');
  await expect(tabs.getByRole('link', { name: 'Skills' })).not.toHaveAttribute('aria-current');
  expect(await kept(page), 'the document was not loaded again').toBe(true);
});

test('after a page changes, the keyboard is in the page', async ({ page }) => {
  await page.goto('/workspace/skills');
  await page.getByRole('navigation', { name: 'Workspace', exact: true }).getByRole('link', { name: 'Memory', exact: true }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Memory' })).toBeVisible();
  await expect(page.getByRole('main')).toBeFocused();
});

test('the workspace menu leads to another workflow, whose tabs and rail replace the last one\'s', async ({ page }) => {
  await page.goto('/workspace/skills');
  await mark(page);
  await page.getByRole('button', { name: 'Workspace: Personal' }).click();
  await page.getByRole('navigation', { name: 'Workflows', exact: true }).getByRole('link', { name: 'Library' }).click();

  await expect(page.getByRole('heading', { level: 1, name: 'Workspaces' })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Workflows', exact: true })).toBeHidden();
  await expect(page.getByRole('navigation', { name: 'Library', exact: true }).getByRole('link', { name: 'Flights' })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Workspace', exact: true })).toHaveCount(0);
  const rail = page.getByRole('complementary', { name: 'Sections' });
  await expect(rail.getByRole('navigation', { name: 'Organization' }).getByRole('link', { name: /Grants/ })).toBeVisible();
  expect(await kept(page)).toBe(true);
});

test('going back shows the page before, with its own tabs', async ({ page }) => {
  await page.goto('/workspace/skills');
  await page.getByRole('button', { name: 'Workspace: Personal' }).click();
  await page.getByRole('navigation', { name: 'Workflows', exact: true }).getByRole('link', { name: 'Explore' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'People' })).toBeVisible();

  await page.goBack();
  await expect(page.getByRole('heading', { level: 1, name: 'Skills' })).toBeVisible();
  await expect(page.getByRole('navigation', { name: 'Workspace', exact: true }).getByRole('link', { name: 'Skills' })).toHaveAttribute(
    'aria-current',
    'page',
  );
});

test('a page that is not built says so', async ({ page }) => {
  await page.goto('/library/organization/policies');
  await expect(page.getByRole('heading', { level: 1, name: 'Policies' })).toBeVisible();
  await expect(page.getByText('Planned. This page is not built yet.')).toBeVisible();
  await expect(page.getByRole('main').getByRole('table')).toHaveCount(0);
});

test('the menu leads to the administration, which shows that the server can serve', async ({ page }) => {
  await page.goto('/');
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await page.getByRole('navigation', { name: 'More' }).getByRole('link', { name: 'Administration' }).click();

  await expect(page.getByRole('heading', { level: 1, name: 'Status' })).toBeVisible();
  await expect(page.getByRole('main').getByText('ready', { exact: true })).toBeVisible();
  await expect(page.getByRole('complementary', { name: 'Sections' }).getByRole('link', { name: 'Components' })).toBeVisible();
});

test('the rail beside a page is there only when the page has something to say in it', async ({ page }) => {
  await page.goto('/admin/components');
  await expect(page.getByRole('complementary', { name: 'Details' }).getByRole('heading', { name: 'release-checklist' })).toBeVisible();

  await page.getByRole('complementary', { name: 'Sections' }).getByRole('link', { name: 'Status' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Status' })).toBeVisible();
  await expect(page.getByRole('complementary', { name: 'Details' })).toBeHidden();
});

test('the skip link is the first stop of the keyboard and leads to the page', async ({ page }) => {
  await page.goto('/workspace/skills');
  await page.keyboard.press('Tab');
  const skip = page.getByRole('link', { name: 'Skip to the content' });
  await expect(skip).toBeFocused();
  await expect(skip).toBeInViewport();
  await page.keyboard.press('Enter');
  await expect(page.getByRole('main')).toBeFocused();
});

test('a menu closes on Escape and on a press outside it', async ({ page }) => {
  await page.goto('/workspace/skills');
  const menu = page.getByRole('navigation', { name: 'More' });
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await expect(menu).toBeVisible();
  await page.keyboard.press('Escape');
  await expect(menu).toBeHidden();

  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await expect(menu).toBeVisible();
  await page.getByRole('heading', { level: 1 }).click();
  await expect(menu).toBeHidden();
});
