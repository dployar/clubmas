import { readFileSync } from 'node:fs';
import { expect, test } from '@playwright/test';

type PricingVector = {
    collaborators: number;
    monthly: { subtotal: number; vat: number; total: number; saving: number };
    annual: { subtotal: number; vat: number; total: number; saving: number };
};

const vectors = JSON.parse(
    readFileSync(new URL('../../tests/fixtures/pricing-vectors.json', import.meta.url), 'utf8'),
) as PricingVector[];

function guaranies(value: number): string {
    return `Gs. ${String(value).replace(/\B(?=(\d{3})+(?!\d))/g, '.')}`;
}

for (const vector of vectors) {
    test(`calculadora paridad para ${vector.collaborators} colaboradores`, async ({ page }) => {
        await page.goto('/precios');
        await page.locator('#pricing-collaborators').fill(String(vector.collaborators));

        await expect(page.locator('#pricing-subtotal')).toHaveText(guaranies(vector.monthly.subtotal));
        await expect(page.locator('#pricing-vat')).toHaveText(guaranies(vector.monthly.vat));
        await expect(page.locator('#pricing-total')).toHaveText(guaranies(vector.monthly.total));

        await page.getByRole('radio', { name: /Anual/ }).check();
        await expect(page.locator('#pricing-subtotal')).toHaveText(guaranies(vector.annual.subtotal));
        await expect(page.locator('#pricing-vat')).toHaveText(guaranies(vector.annual.vat));
        await expect(page.locator('#pricing-total')).toHaveText(guaranies(vector.annual.total));
        await expect(page.locator('#pricing-saving')).toHaveText(guaranies(vector.annual.saving));
    });
}

test('valida los límites de la calculadora', async ({ page }) => {
    await page.goto('/precios');

    await page.locator('#pricing-collaborators').fill('0');
    await expect(page.locator('#pricing-collaborators')).toHaveValue('1');

    await page.locator('#pricing-collaborators').fill('99999');
    await expect(page.locator('#pricing-collaborators')).toHaveValue('1000');
});

test('sin datos válidos del servidor la calculadora se deshabilita sin importes', async ({ page }) => {
    await page.route('**/precios', async (route) => {
        const response = await route.fetch();
        const html = (await response.text()).replace('data-minimum="150000"', '');
        await route.fulfill({ response, body: html });
    });

    await page.goto('/precios');
    await expect(page.locator('#pricing-unavailable')).toBeVisible();
    await expect(page.locator('#pricing-collaborators')).toBeDisabled();
    await expect(page.locator('#pricing-total')).not.toHaveText('Gs. 0');
});

test('capturas de precios en móvil y escritorio', async ({ page }, testInfo) => {
    if (testInfo.project.name !== 'mobile-390' && testInfo.project.name !== 'desktop-1440') {
        test.skip();
    }

    await page.goto('/precios');
    const reject = page.getByRole('button', { name: 'Rechazar' });
    if (await reject.isVisible()) {
        await reject.click();
    }

    if (testInfo.project.name === 'mobile-390') {
        await page.screenshot({ path: 'docs/reviews/pricing/precios-mobile.png', fullPage: true });
    } else {
        await page.screenshot({ path: 'docs/reviews/pricing/precios-desktop.png', fullPage: true });
    }
});
