# Browser tests

These tests drive yoneda's web interface with [Playwright](https://playwright.dev) in Chromium and Firefox, on a phone's screen, and in Chromium with scripts off. They check every page with [axe](https://github.com/dequelabs/axe-core) against WCAG 2.2 A and AA. They are a Node project of their own: nothing here is built into `yonedad`, the `yoneda` command or an image, and the Go tools ignore this folder.

## Running them

Requirements: [mise](https://mise.jdx.dev) (which installs the pinned Node), Go, and Podman with `podman compose` for the test database.

```sh
mise run e2e:install   # once, and after the packages change: npm ci and the two browsers
mise run test:e2e      # every test, against the compose test database
mise run test:all      # everything CI runs, these tests last
```

Inside `e2e/`, with `TEST_DATABASE_URL` set, `npx playwright test tests/shell.spec.ts --project chromium` runs one file in one browser, `--ui` opens Playwright's UI mode, and `npx playwright show-report` opens the report of the last run.

A run builds `yonedad` from this checkout, applies the migrations to the test database, and serves it on `127.0.0.1:8099` with the component gallery on. `YONEDA_E2E_PORT` names another port. Every worker shares that one server: the interface changes nothing on it.

## Writing a test

- **A test proves one rule, and its title is that rule**, in words, such as `choosing a page in the drawer closes it and shows the page`. A test with no rule to name is not kept.
- **Find things the way a screen reader does**: `getByRole`, `getByLabel`, `getByText`. No CSS selector or id, except where the rule itself is about one, such as `data-theme`. When a test cannot find something this way, the page is what needs fixing.
- **Check a page with `findings(page)`** (`harness/axe.ts`). Nothing is excluded: a finding is fixed in the page.
- **The guard** (`harness/fixtures.ts`) fails every test whose page loads something the Content-Security-Policy refuses, throws in a script, logs an error, or asks another site for anything. A test that expects a console error says so with `test.use({ allowConsole: [/…/] })`.
- **`everyPage(page)`** returns the address of every page reachable by following links, for a rule about all of them.
- **Tag a test `@phone`** to run it on a phone's screen, in the project `phone` only, and **`@noscript`** to run it with scripts off, in the project `chromium-noscript` only. Untagged tests run in desktop Chromium and Firefox.
