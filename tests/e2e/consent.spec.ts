import { expect, test } from '@playwright/test';

let analyticsRequests: string[] = [];

test.beforeEach(async ({ page }) => {
    analyticsRequests = [];

    for (const origin of [
        'https://www.googletagmanager.com',
        'https://www.google-analytics.com',
        'https://region1.google-analytics.com',
    ]) {
        await page.route(`${origin}/**`, async (route) => {
            analyticsRequests.push(route.request().url());
            await route.fulfill({
                status: 200,
                contentType: 'application/javascript',
                body: 'window.dataLayer = window.dataLayer || [];',
            });
        });
    }
});

test('primera visita: banner visible y sin solicitudes analíticas', async ({ page }) => {
    await page.goto('/');

    await expect(page.locator('#consent-banner')).toBeVisible();
    await expect(page.locator('#consent-dialog')).toBeHidden();
    expect(analyticsRequests).toEqual([]);
});

test('rechazo: no carga analítica y persiste la decisión', async ({ page }) => {
    await page.goto('/');
    await page.getByRole('button', { name: 'Rechazar' }).click();

    await expect(page.locator('#consent-banner')).toBeHidden();
    const stored = await page.evaluate(() => JSON.parse(localStorage.getItem('nonify_consent') ?? '{}'));
    expect(stored).toMatchObject({ analytics: false, policyVersion: '0.2', schemaVersion: 1 });
    expect(typeof stored.decidedAt).toBe('string');
    expect(analyticsRequests).toEqual([]);

    await page.reload();
    await expect(page.locator('#consent-banner')).toBeHidden();
});

test('aceptación: Consent Mode v2 básico y carga posterior', async ({ page }) => {
    await page.goto('/');
    await page.getByRole('button', { name: 'Aceptar analítica' }).click();

    await expect.poll(() => analyticsRequests.length).toBeGreaterThan(0);

    const consentCalls = await page.evaluate(() => {
        const dataLayer = (window as unknown as { dataLayer?: unknown[][] }).dataLayer ?? [];
        return dataLayer
            .map((entry) => Array.from(entry as ArrayLike<unknown>))
            .filter((entry) => entry[0] === 'consent')
            .map((entry) => entry[2]);
    });
    expect(consentCalls[0]).toMatchObject({
        ad_storage: 'denied',
        ad_user_data: 'denied',
        ad_personalization: 'denied',
        analytics_storage: 'denied',
    });
    expect(consentCalls[1]).toMatchObject({ analytics_storage: 'granted', ad_storage: 'denied' });

    const stored = await page.evaluate(() => JSON.parse(localStorage.getItem('nonify_consent') ?? '{}'));
    expect(stored).toMatchObject({ analytics: true });
});

test('revocación: borra preferencia y cookies analíticas', async ({ page }) => {
    await page.goto('/');
    await page.getByRole('button', { name: 'Aceptar analítica' }).click();
    await expect.poll(() => analyticsRequests.length).toBeGreaterThan(0);

    await page.evaluate(() => {
        document.cookie = '_ga=prueba; path=/';
    });

    await page.getByRole('button', { name: 'Preferencias de cookies' }).click();
    await expect(page.locator('#consent-dialog')).toBeVisible();
    await page.getByRole('button', { name: 'Revocar consentimiento' }).click();

    await expect(page.locator('#consent-banner')).toBeVisible();
    expect(await page.evaluate(() => localStorage.getItem('nonify_consent'))).toBeNull();
    expect(await page.evaluate(() => document.cookie)).not.toContain('_ga=');
});

test('cambio de preferencias: desactivar desde el panel', async ({ page }) => {
    await page.goto('/');
    await page.getByRole('button', { name: 'Aceptar analítica' }).click();
    await expect.poll(() => analyticsRequests.length).toBeGreaterThan(0);
    const loadedRequests = analyticsRequests.length;

    await page.getByRole('button', { name: 'Preferencias de cookies' }).click();
    await page.locator('#consent-analytics').uncheck();
    await page.getByRole('button', { name: 'Guardar preferencias' }).click();

    const stored = await page.evaluate(() => JSON.parse(localStorage.getItem('nonify_consent') ?? '{}'));
    expect(stored).toMatchObject({ analytics: false });
    expect(analyticsRequests.length).toBe(loadedRequests);
});

test('capturas del banner y del panel de preferencias', async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'mobile-390', 'capturas solo en móvil 390');

    await page.goto('/');
    await expect(page.locator('#consent-banner')).toBeVisible();
    await page.screenshot({ path: 'docs/reviews/consent/consent-banner-mobile.png' });

    await page.getByRole('button', { name: 'Preferencias', exact: true }).click();
    await expect(page.locator('#consent-dialog')).toBeVisible();
    await page.screenshot({ path: 'docs/reviews/consent/consent-preferences-mobile.png' });
});
