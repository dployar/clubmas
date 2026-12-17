import AxeBuilder from '@axe-core/playwright';
import { expect, test } from '@playwright/test';

const publicPaths = ['/', '/preguntas-frecuentes', '/precios'];

for (const path of publicPaths) {
    test(`sin violaciones WCAG 2.2 AA en ${path}`, async ({ page }) => {
        await page.goto(path);

        const results = await new AxeBuilder({ page })
            .withTags(['wcag2a', 'wcag2aa', 'wcag21a', 'wcag21aa', 'wcag22aa'])
            .analyze();

        expect(results.violations).toEqual([]);
    });
}
