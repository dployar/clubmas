import { expect, test } from '@playwright/test';

async function loginOrgAdmin(page: import('@playwright/test').Page) {
    await page.goto('/login');
    await page.locator('#email').fill('empresa@clubmas.test');
    await page.locator('#password').fill('password');
    await page.getByRole('button', { name: 'Entrar' }).click();
    await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 15_000 });
}

test('centro de consentimientos: casillas opcionales no preseleccionadas y layout móvil', async ({ page }) => {
    await loginOrgAdmin(page);
    await page.goto('/legal/consents');

    await expect(page.getByRole('heading', { level: 1, name: 'Centro de consentimientos' })).toBeVisible();
    await expect(page.locator('#consent-marketing')).not.toBeChecked();
    await expect(page.locator('#consent-cookies')).not.toBeChecked();
    await expect(page.getByText('Comunicaciones comerciales')).toBeVisible();
    await expect(page.getByText('Cookies analíticas y de medición')).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Historial de versiones aceptadas' })).toBeVisible();

    const overflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth + 1);
    expect(overflow).toBe(false);
});

test('documento no aprobado o inexistente no se presenta para aceptación', async ({ page }) => {
    await loginOrgAdmin(page);
    const response = await page.goto('/legal/documents/DOC-TEST-E2E/current');
    expect(response?.status()).toBe(404);
});
