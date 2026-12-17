import { expect, test } from '@playwright/test';

const publicPaths = ['/', '/preguntas-frecuentes', '/precios'];

for (const path of publicPaths) {
    test(`sin overflow horizontal en ${path}`, async ({ page }) => {
        const response = await page.goto(path);
        expect(response?.status()).toBe(200);

        const overflow = await page.evaluate(
            () => document.documentElement.scrollWidth - window.innerWidth,
        );
        expect(overflow).toBeLessThanOrEqual(1);
    });
}

test('el formulario de demo es operable en móvil', async ({ page }) => {
    await page.goto('/');

    const form = page.locator('form[action="/demo-request"]');
    await form.scrollIntoViewIfNeeded();
    await expect(form).toBeVisible();

    await form.locator('input[name="trade_name"]').fill('Comercio de prueba');
    await form.locator('input[name="legal_name"]').fill('Comercio de prueba S.A.');
    await form.locator('input[name="tax_id"]').fill('80000000-1');
    await form.locator('input[name="contact_name"]').fill('Persona de prueba');
    await form.locator('input[name="email"]').fill('prueba@example.com');
    await form.locator('input[name="phone"]').fill('+595 21 000 000');

    const button = form.locator('button[type="submit"]');
    await expect(button).toBeVisible();
    await expect(button).toBeEnabled();
});

test('la página 404 responde con estado real y sin overflow', async ({ page }) => {
    const response = await page.goto('/ruta-que-no-existe');
    expect(response?.status()).toBe(404);

    const overflow = await page.evaluate(
        () => document.documentElement.scrollWidth - window.innerWidth,
    );
    expect(overflow).toBeLessThanOrEqual(1);
});
