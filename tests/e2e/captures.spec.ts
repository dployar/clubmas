import { expect, test } from '@playwright/test';

const publicPaths = [
    { path: '/', name: 'home' },
    { path: '/precios', name: 'precios' },
    { path: '/preguntas-frecuentes', name: 'faq' },
];

for (const { path, name } of publicPaths) {
    test(`captura móvil completa de ${path}`, async ({ page }, testInfo) => {
        test.skip(testInfo.project.name !== 'mobile-390', 'capturas solo en móvil 390');

        await page.goto(path);
        const reject = page.getByRole('button', { name: 'Rechazar' });
        if (await reject.isVisible()) {
            await reject.click();
        }
        await expect(page.locator('main')).toBeVisible();
        await page.screenshot({ path: `docs/reviews/mobile/${name}-mobile.png`, fullPage: true });
    });
}
