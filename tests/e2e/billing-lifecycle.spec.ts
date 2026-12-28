import { expect, test } from '@playwright/test';

async function loginOrgAdmin(page: import('@playwright/test').Page) {
    await page.goto('/login');
    await page.locator('#email').fill('empresa@clubmas.test');
    await page.locator('#password').fill('password');
    await page.getByRole('button', { name: 'Entrar' }).click();
    await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 15_000 });
}

test('suscripción muestra capacidad contratada reutilizable y acciones explícitas', async ({ page }) => {
    await loginOrgAdmin(page);
    await page.goto('/organization/subscription');

    await expect(page.getByRole('heading', { level: 1, name: 'Mi suscripción' })).toBeVisible();
    await expect(page.getByRole('heading', { name: 'Capacidad contratada' })).toBeVisible();
    await expect(page.getByText('Incluida en el plan')).toBeVisible();
    await expect(page.getByText('Plazas disponibles')).toBeVisible();
    await expect(page.getByRole('button', { name: 'Solicitar cotización' })).toBeVisible();
    await expect(page.getByRole('button', { name: 'Confirmar ampliación' })).toHaveCount(0);
    await expect(page.getByRole('button', { name: 'Solicitar cancelación' })).toBeVisible();

    const diagnostics = await page.evaluate(() => {
        const overflowing = Array.from(document.querySelectorAll('body *'))
            .filter((el) => {
                if (el.closest('.cm-nav') || el.closest('.overflow-x-auto')) return false;
                const rect = el.getBoundingClientRect();
                return rect.width > 0 && rect.right > window.innerWidth + 1;
            })
            .map((el) => ({ tag: el.tagName, cls: String(el.className), right: el.getBoundingClientRect().right }))
            .slice(0, 8);
        return {
            overflow: document.documentElement.scrollWidth - window.innerWidth,
            overflowing,
        };
    });
    expect(diagnostics.overflow).toBeLessThanOrEqual(1);
    expect(diagnostics.overflowing).toEqual([]);
});

test('muestra el importe, descarta una cotización y reintenta la confirmación con la misma clave', async ({ page }) => {
    const quoteUrl = '/organization/subscription/capacity/quote';
    const confirmUrl = '/organization/subscription/capacity/expand';
    const confirmed: string[] = [];
    let requested = 0;

    await page.route(`**${quoteUrl}`, async (route) => {
        requested++;
        await route.fulfill({
            json: {
                id: `quote-fixture-${requested}`,
                current: 15,
                available: 2,
                delta: 5,
                new_capacity: 20,
                terms: { price_per_member: 10000 },
                period_start: '2026-12-15T00:00:00-03:00',
                period_end: '2027-01-15T00:00:00-03:00',
                effective_on: '2026-12-28T00:00:00-03:00',
                expires_at: '2026-12-28T17:10:00Z',
                months: 1,
                subtotal: 50000,
                discount: 0,
                net: 50000,
                tax: 5000,
                total: 55000,
                monthly_net: 200000,
                annual: false,
            },
        });
    });
    await page.route(`**${confirmUrl}`, async (route) => {
        confirmed.push(route.request().postDataJSON().quote_id);
        if (confirmed.length === 1) {
            await route.abort('failed');
        } else {
            await route.fulfill({ json: { message: 'Capacidad ampliada.' } });
        }
    });

    await loginOrgAdmin(page);
    await page.goto('/organization/subscription');
    await page.getByLabel('Plazas adicionales a contratar').fill('5');
    const request = page.getByRole('button', { name: 'Solicitar cotización' });
    const confirm = page.getByRole('button', { name: 'Confirmar ampliación' });
    const summary = page.getByRole('region', { name: 'Cotización de ampliación' });

    await request.click();
    await expect(summary).toContainText('55.000');
    await expect(summary).toContainText('200.000');
    const overflow = await page.evaluate(() => document.documentElement.scrollWidth - window.innerWidth);
    expect(overflow).toBeLessThanOrEqual(1);
    await page.getByRole('button', { name: 'Descartar cotización' }).click();
    await expect(confirm).toHaveCount(0);
    expect(confirmed).toEqual([]);

    await request.click();
    await confirm.click();
    await expect(page.getByRole('alert')).toContainText('reintentá esta cotización');
    await confirm.click();
    await expect(page.getByRole('status').filter({ hasText: 'Capacidad ampliada.' })).toBeVisible();
    expect(confirmed).toEqual(['quote-fixture-2', 'quote-fixture-2']);
});
