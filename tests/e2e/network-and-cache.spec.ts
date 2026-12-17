import { expect, test } from '@playwright/test';

test('home carga en 3G lenta sin overflow', async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'mobile-390', 'medición de red solo en móvil 390');

    const client = await page.context().newCDPSession(page);
    await client.send('Network.enable');
    await client.send('Network.emulateNetworkConditions', {
        offline: false,
        latency: 400,
        downloadThroughput: (400 * 1024) / 8,
        uploadThroughput: (400 * 1024) / 8,
    });

    const response = await page.goto('/', { waitUntil: 'domcontentloaded', timeout: 60_000 });
    expect(response?.status()).toBe(200);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow).toBeLessThanOrEqual(1);

    await client.send('Network.emulateNetworkConditions', {
        offline: false,
        latency: 0,
        downloadThroughput: -1,
        uploadThroughput: -1,
    });
});

test('segunda visita usa caché del navegador', async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'mobile-390', 'medición de caché solo en móvil 390');

    await page.goto('/');
    await page.reload();

    const cached = await page.evaluate(() =>
        performance
            .getEntriesByType('resource')
            .map((entry) => entry as PerformanceResourceTiming)
            .filter((entry) => entry.transferSize === 0 && entry.decodedBodySize > 0)
            .map((entry) => entry.name),
    );

    expect(cached.length).toBeGreaterThan(0);
});

for (const path of ['/', '/precios']) {
    test(`objetivos táctiles en ${path}`, async ({ page }, testInfo) => {
        test.skip(testInfo.project.name !== 'mobile-390', 'auditoría táctil solo en móvil 390');

        await page.goto(path);
        const small = await page.evaluate(() =>
            [...document.querySelectorAll('button, input, select, textarea, a.btn, .consent-primary, .consent-secondary')]
                .map((element) => {
                    const target =
                        element instanceof HTMLInputElement && ['radio', 'checkbox'].includes(element.type)
                            ? (element.closest('label') ?? element)
                            : element;
                    const rect = target.getBoundingClientRect();
                    return {
                        tag: element.tagName,
                        text: (element.textContent ?? '').trim().slice(0, 25),
                        width: Math.round(rect.width),
                        height: Math.round(rect.height),
                    };
                })
                .filter((item) => item.width > 0 && item.height > 0 && (item.width < 40 || item.height < 40)),
        );

        expect(small).toEqual([]);
    });
}
