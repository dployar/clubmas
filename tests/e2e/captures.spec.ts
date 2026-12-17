import { expect, test } from '@playwright/test';
import { PUBLIC_PATHS } from './public-paths';

for (const { path, name } of PUBLIC_PATHS) {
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
