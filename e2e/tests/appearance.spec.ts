import { test, expect } from '../harness/fixtures.ts';

test('a chosen theme is applied at once and kept across pages and visits', async ({ page }) => {
  await page.goto('/workspace/skills');
  const html = page.locator('html');
  await expect(html).not.toHaveAttribute('data-theme');

  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await page.getByRole('combobox', { name: 'Theme' }).selectOption({ label: 'Gyrus' });
  await expect(html).toHaveAttribute('data-theme', 'gyrus');

  await page.goto('/admin');
  await expect(html).toHaveAttribute('data-theme', 'gyrus');
  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await expect(page.getByRole('combobox', { name: 'Theme' })).toHaveValue('gyrus');

  await page.getByRole('combobox', { name: 'Theme' }).selectOption({ label: 'Cortex' });
  await expect(html).not.toHaveAttribute('data-theme');
});

test('a chosen appearance wins over the system\'s, and System follows it again', async ({ page }) => {
  await page.emulateMedia({ colorScheme: 'light' });
  await page.goto('/workspace/skills');
  const html = page.locator('html');
  const surface = () => page.evaluate(() => getComputedStyle(document.body).backgroundColor);
  const light = await surface();

  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  const appearance = page.getByRole('combobox', { name: 'Appearance' });
  await appearance.selectOption({ label: 'Dark' });
  await expect(html).toHaveAttribute('data-scheme', 'dark');
  expect(await surface()).not.toBe(light);

  await page.reload();
  await expect(html).toHaveAttribute('data-scheme', 'dark');

  await page.getByRole('button', { name: 'Menu', exact: true }).click();
  await appearance.selectOption({ label: 'System' });
  await expect(html).not.toHaveAttribute('data-scheme');
  expect(await surface()).toBe(light);
});

test('a stored theme this server does not have is forgotten', async ({ page }) => {
  await page.addInitScript(() => localStorage.setItem('yoneda-theme', 'no-such-theme'));
  await page.goto('/workspace/skills');
  await expect(page.locator('html')).not.toHaveAttribute('data-theme');
});
