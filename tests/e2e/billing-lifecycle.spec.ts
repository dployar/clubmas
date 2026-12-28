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
