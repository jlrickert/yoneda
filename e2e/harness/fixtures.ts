import { test as base, expect, type Page } from '@playwright/test';

export { expect };

interface Fixtures {
  /** Console errors the test expects, which the guard lets through. */
  allowConsole: RegExp[];
  /** Watches every test's page; see below. */
  guard: void;
}

/**
 * Every test runs under a guard that fails it when its page does what no
 * page may do: load something the Content-Security-Policy refuses, throw
 * in a script, log an error, or ask another site for anything.
 */
export const test = base.extend<Fixtures>({
  allowConsole: [[], { option: true }],
  guard: [
    async ({ page, baseURL, allowConsole }, use) => {
      const problems: string[] = [];
      const here = (p: Page) => new URL(p.url()).pathname;
      await page.exposeBinding('__yonedaRefused', (_source, what: string) => {
        problems.push(`the CSP refused ${what}`);
      });
      await page.addInitScript(() => {
        document.addEventListener('securitypolicyviolation', (e) => {
          const report = (window as unknown as { __yonedaRefused: (s: string) => void }).__yonedaRefused;
          report(`${e.blockedURI || 'inline'} (${e.violatedDirective}) on ${location.pathname}`);
        });
      });
      page.on('pageerror', (e) => problems.push(`a script failed on ${here(page)}: ${e.message}`));
      page.on('console', (m) => {
        if (m.type() === 'error' && !allowConsole.some((r) => r.test(m.text()))) {
          problems.push(`the console said on ${here(page)}: ${m.text()}`);
        }
      });
      const origin = new URL(baseURL!).origin;
      page.on('request', (r) => {
        const url = new URL(r.url());
        if (url.protocol.startsWith('http') && url.origin !== origin) {
          problems.push(`${here(page)} asked another site for ${url.origin}`);
        }
      });
      await use();
      expect(problems, 'what the guard saw').toEqual([]);
    },
    { auto: true },
  ],
});

/**
 * The address of every page reachable by following links from `start`,
 * each visited once. Addresses that are not pages are left out.
 */
export async function everyPage(page: Page, start = '/'): Promise<string[]> {
  const seen = new Set<string>();
  const queue = [start];
  let origin = '';
  while (queue.length > 0) {
    const path = queue.shift()!;
    const res = await page.goto(path);
    expect(res?.ok(), `${path} answers`).toBe(true);
    origin ||= new URL(page.url()).origin;
    // An address that redirects is known by where it leads.
    const at = new URL(page.url()).pathname;
    if (seen.has(at)) continue;
    seen.add(at);
    const links = await page.locator('a[href]').evaluateAll((as) => as.map((a) => (a as HTMLAnchorElement).href));
    for (const href of links) {
      const url = new URL(href);
      if (url.origin !== origin || url.pathname.startsWith('/static/')) continue;
      if (!seen.has(url.pathname) && !queue.includes(url.pathname)) queue.push(url.pathname);
    }
  }
  return [...seen].sort();
}
