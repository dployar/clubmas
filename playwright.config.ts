import { defineConfig } from '@playwright/test';

const chromiumProjects = [
    { name: 'mobile-320', use: { viewport: { width: 320, height: 640 } } },
    { name: 'mobile-360', use: { viewport: { width: 360, height: 800 } } },
    { name: 'mobile-375', use: { viewport: { width: 375, height: 812 } } },
    { name: 'mobile-390', use: { viewport: { width: 390, height: 844 } } },
    { name: 'mobile-412', use: { viewport: { width: 412, height: 915 } } },
    { name: 'mobile-430', use: { viewport: { width: 430, height: 932 } } },
    { name: 'landscape-844', use: { viewport: { width: 844, height: 390 } } },
    { name: 'tablet-768', use: { viewport: { width: 768, height: 1024 } } },
    { name: 'desktop-1024', use: { viewport: { width: 1024, height: 768 } } },
    { name: 'desktop-1440', use: { viewport: { width: 1440, height: 900 } } },
];

const isCI = (globalThis as { process?: { env: Record<string, string | undefined> } }).process?.env.CI;

// WebKit se ejecuta solo en CI: el entorno local no tiene el navegador instalado.
const projects = [
    ...chromiumProjects,
    ...(isCI
        ? [
              {
                  name: 'webkit-mobile-390',
                  use: { browserName: 'webkit' as const, viewport: { width: 390, height: 844 } },
              },
          ]
        : []),
];

export default defineConfig({
    testDir: './tests/e2e',
    timeout: 30_000,
    expect: { timeout: 5_000 },
    fullyParallel: true,
    reporter: [['list']],
    use: {
        baseURL: 'http://localhost:8000',
        browserName: 'chromium',
        trace: 'retain-on-failure',
    },
    projects,
    webServer: {
        command: 'GA4_MEASUREMENT_ID=G-TEST123456 GA4_ENABLED=true GOTOOLCHAIN=go1.27.5 go run .',
        url: 'http://localhost:8000/up',
        reuseExistingServer: true,
        timeout: 120_000,
    },
});
