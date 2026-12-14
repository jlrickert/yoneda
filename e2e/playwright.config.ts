import { defineConfig, devices } from '@playwright/test';

const ci = !!process.env.CI;

if (!process.env.TEST_DATABASE_URL) {
  throw new Error('TEST_DATABASE_URL is not set: run the browser tests with `mise run test:e2e`');
}

// The loopback port the tests' yonedad listens on.
const port = process.env.YONEDA_E2E_PORT ?? '8099';
const address = `http://127.0.0.1:${port}`;

// Tests tagged @noscript say what a page does with scripts off, and tests
// tagged @phone what it does on a narrow touch screen. Each runs in a
// project of its own, and only there.
const noscript = /@noscript/;
const phone = /@phone/;

export default defineConfig({
  testDir: 'tests',
  fullyParallel: true,
  forbidOnly: ci,
  retries: ci ? 1 : 0,
  reporter: ci
    ? [['list'], ['html', { open: 'never' }], ['github']]
    : [['list'], ['html', { open: 'never' }]],
  use: {
    baseURL: address,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
    locale: 'en-US',
    timezoneId: 'UTC',
    serviceWorkers: 'block',
  },
  // The real yonedad, built from this checkout, on the test database with
  // the component gallery on. Nothing a test does changes the server, so
  // every worker shares it.
  webServer: {
    command: `go build -o e2e/.bin/yonedad ./cmd/yonedad && e2e/.bin/yonedad migrate up && exec e2e/.bin/yonedad serve --addr 127.0.0.1:${port}`,
    cwd: '..',
    url: `${address}/readyz`,
    reuseExistingServer: false,
    timeout: 180_000,
    gracefulShutdown: { signal: 'SIGTERM', timeout: 10_000 },
    env: {
      YONEDA_DATABASE_URL: process.env.TEST_DATABASE_URL,
      YONEDA_MIGRATE_DATABASE_URL: '',
      YONEDA_DEV_GALLERY: '1',
    },
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'] }, grepInvert: [noscript, phone] },
    { name: 'firefox', use: { ...devices['Desktop Firefox'] }, grepInvert: [noscript, phone] },
    { name: 'phone', use: { ...devices['Pixel 7'] }, grep: phone },
    {
      name: 'chromium-noscript',
      use: { ...devices['Desktop Chrome'], javaScriptEnabled: false },
      grep: noscript,
    },
  ],
});
