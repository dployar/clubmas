import { defineConfig } from '@playwright/test';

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
    projects: [
        { name: 'mobile-320', use: { viewport: { width: 320, height: 640 } } },
        { name: 'mobile-375', use: { viewport: { width: 375, height: 812 } } },
        { name: 'mobile-390', use: { viewport: { width: 390, height: 844 } } },
    ],
    webServer: {
        command: 'GOTOOLCHAIN=go1.27.5 go run .',
        url: 'http://localhost:8000/up',
        reuseExistingServer: true,
        timeout: 120_000,
    },
});
