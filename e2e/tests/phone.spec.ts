import { test, expect, everyPage } from '../harness/fixtures.ts';
import { findings } from '../harness/axe.ts';

// What the shell does on a narrow touch screen. These run in the project
// `phone` only.

test('the bottom bar leads to each workflow @phone', async ({ page }) => {
  await page.goto('/workspace/skills');
  const bar = page.getByRole('navigation', { name: 'Workflows, at the bottom' });
  await expect(bar.getByRole('link', { name: 'Workspace' })).toHaveAttribute('aria-current', 'true');

  await bar.getByRole('link', { name: 'Library' }).click();
  await expect(page.getByRole('heading', { level: 1, name: 'Workspaces' })).toBeVisible();
  await expect(bar.getByRole('link', { name: 'Library' })).toHaveAttribute('aria-current', 'true');
  await expect(bar.getByRole('link', { name: 'Workspace' })).not.toHaveAttribute('aria-current');
  await expect(bar).toBeInViewport();
});

test('Sections opens the workflow\'s rail as a dialog over the page, and Escape closes it and returns the focus @phone', async ({
  page,
}) => {
  await page.goto('/library/workspaces');
  const toggle = page.getByRole('button', { name: 'Sections' });
  await expect(toggle).toHaveAttribute('aria-expanded', 'false');
  const drawer = page.getByRole('dialog', { name: 'Sections' });
  await expect(drawer).toBeHidden();

  await toggle.click();
  await expect(drawer).toBeVisible();
  await expect(toggle).toHaveAttribute('aria-expanded', 'true');
  await expect(drawer.getByRole('link', { name: 'Close' })).toBeFocused();
  // The page behind cannot be reached while the drawer is open.
  await expect(page.locator('main')).toHaveAttribute('inert');

  await page.keyboard.press('Escape');
  await expect(drawer).toBeHidden();
  await expect(toggle).toBeFocused();
  await expect(page.locator('main')).not.toHaveAttribute('inert');
});

test('choosing a page in the drawer closes it and shows the page @phone', async ({ page }) => {
  await page.goto('/library/workspaces');
  await page.getByRole('button', { name: 'Sections' }).click();
  const drawer = page.getByRole('dialog', { name: 'Sections' });
  await drawer.getByRole('link', { name: /Groups/ }).click();

  await expect(page.getByRole('heading', { level: 1, name: 'Groups' })).toBeVisible();
  await expect(drawer).toBeHidden();
  await expect(page.locator('main')).not.toHaveAttribute('inert');
});

test('Close and a press on the dimmed page each close the drawer @phone', async ({ page }) => {
  await page.goto('/library/workspaces');
  const toggle = page.getByRole('button', { name: 'Sections' });
  const drawer = page.getByRole('dialog', { name: 'Sections' });

  await toggle.click();
  await drawer.getByRole('link', { name: 'Close' }).click();
  await expect(drawer).toBeHidden();
  await expect(page).toHaveURL(/\/library\/workspaces$/);

  await toggle.click();
  await expect(drawer).toBeVisible();
  const { width, height } = page.viewportSize()!;
  await page.mouse.click(width - 5, height / 2);
  await expect(drawer).toBeHidden();
});

test('Details is offered only on a page with something beside it, and opens it from the other edge @phone', async ({ page }) => {
  await page.goto('/admin');
  await expect(page.getByRole('button', { name: 'Details' })).toBeHidden();

  await page.goto('/admin/components');
  await page.getByRole('button', { name: 'Details' }).click();
  const drawer = page.getByRole('dialog', { name: 'Details' });
  await expect(drawer.getByRole('heading', { name: 'release-checklist' })).toBeVisible();
  const box = (await drawer.boundingBox())!;
  expect(Math.round(box.x + box.width)).toBe(page.viewportSize()!.width);
});

test('a drawer that is open has no WCAG 2.2 A or AA finding, in light and dark @phone', async ({ page }) => {
  await page.goto('/library/workspaces');
  await page.getByRole('button', { name: 'Sections' }).click();
  await expect(page.getByRole('dialog', { name: 'Sections' })).toBeVisible();
  const found: string[] = [];
  for (const colorScheme of ['light', 'dark'] as const) {
    await page.emulateMedia({ colorScheme });
    for (const f of await findings(page)) found.push(`${colorScheme}: ${f}`);
  }
  expect(found).toEqual([]);
});

test('on a page shorter than the screen, the header is no taller than what it holds @phone', async ({ page }) => {
  await page.goto('/workspace/skills');
  const header = (await page.getByRole('banner').first().boundingBox())!;
  const tabs = (await page.getByRole('navigation', { name: 'Workspace', exact: true }).boundingBox())!;
  expect(header.height).toBeLessThanOrEqual(tabs.y + tabs.height + 8);
});

for (const width of [320, 390]) {
  test.describe(() => {
    test.use({ viewport: { width, height: 720 } });

    test(`no page scrolls sideways at ${width}px @phone`, async ({ page }) => {
      test.setTimeout(120_000);
      const wide: string[] = [];
      for (const path of await everyPage(page)) {
        await page.goto(path);
        const over = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
        if (over > 0) wide.push(`${path} is ${over}px wider than the screen`);
      }
      expect(wide).toEqual([]);
    });

    test(`every control a finger presses is at least 44px high at ${width}px @phone`, async ({ page }) => {
      await page.goto('/admin/components');
      const small = await page
        .locator('.header a, .header button, .bottom-bar a')
        .evaluateAll((els) =>
          els
            .filter((el) => (el as HTMLElement).checkVisibility())
            .map((el) => ({ name: el.textContent!.trim(), height: el.getBoundingClientRect().height }))
            .filter((c) => c.height < 44),
        );
      expect(small).toEqual([]);
    });
  });
}
