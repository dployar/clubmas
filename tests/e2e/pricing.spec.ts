import { expect, test } from '@playwright/test';

test('la calculadora mensual coincide con las condiciones del servidor', async ({ page }) => {
    await page.goto('/precios');
    await page.locator('#pricing-collaborators').fill('20');

    await expect(page.locator('#pricing-subtotal')).toHaveText('Gs. 200.000');
    await expect(page.locator('#pricing-vat')).toHaveText('Gs. 20.000');
    await expect(page.locator('#pricing-total')).toHaveText('Gs. 220.000');
});

test('la calculadora anual aplica el descuento y muestra el ahorro', async ({ page }) => {
    await page.goto('/precios');
    await page.locator('#pricing-collaborators').fill('20');
    await page.getByRole('radio', { name: /Anual/ }).check();

    await expect(page.locator('#pricing-subtotal')).toHaveText('Gs. 2.160.000');
    await expect(page.locator('#pricing-saving')).toHaveText('Gs. 240.000');
    await expect(page.locator('#pricing-total')).toHaveText('Gs. 2.376.000');
});

test('valida los límites de la calculadora', async ({ page }) => {
    await page.goto('/precios');

    await page.locator('#pricing-collaborators').fill('0');
    await expect(page.locator('#pricing-collaborators')).toHaveValue('1');

    await page.locator('#pricing-collaborators').fill('99999');
    await expect(page.locator('#pricing-collaborators')).toHaveValue('1000');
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
