import { expect, test } from '@playwright/test';
import { PUBLIC_PATHS } from './public-paths';

const publicPaths = PUBLIC_PATHS.map(({ path }) => path);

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

async function clippedElements(page: import('@playwright/test').Page) {
    return page.evaluate(() =>
        [...document.querySelectorAll('main h1, main h2, main p, main a, main button, main label, main input, header nav a, footer a, footer button')]
            .filter((element) => {
                const style = getComputedStyle(element);
                if (style.display === 'none' || style.visibility === 'hidden' || style.opacity === '0') return false;
                const rect = element.getBoundingClientRect();
                return rect.width > 0 && rect.height > 0 && (rect.left < -1 || rect.right > window.innerWidth + 1);
            })
            .map((element) => (element.textContent ?? element.tagName).trim().slice(0, 30)),
    );
}

test('home muestra hero, tarjetas, navegación y CTA sin recortes', async ({ page }) => {
    await page.goto('/');
    await expect(page.getByRole('heading', { level: 1 })).toContainText('El club de beneficios');
    await expect(page.locator('header nav a').first()).toBeVisible();
    await expect(page.locator('.feature-card')).toHaveCount(3);
    await expect(page.getByRole('link', { name: 'Afiliá a tu empresa' })).toBeVisible();
    await expect(page.locator('form[action="/demo-request"]')).toBeVisible();
    expect(await clippedElements(page)).toEqual([]);
    expect((await page.locator('main').innerText()).length).toBeGreaterThan(500);
});

test('precios muestra calculadora, tarjetas y CTA sin recortes', async ({ page }) => {
    await page.goto('/precios');
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Beneficios corporativos al alcance');
    await expect(page.locator('#pricing-calculator')).toBeVisible();
    await expect(page.locator('#pricing-collaborators')).toBeEnabled();
    await expect(page.getByRole('radio')).toHaveCount(2);
    await expect(page.getByRole('link', { name: 'Solicitar una demo' })).toBeVisible();
    expect(await clippedElements(page)).toEqual([]);
    expect((await page.locator('main').innerText()).length).toBeGreaterThan(500);
});

test('FAQ muestra todas las preguntas sin recortes', async ({ page }) => {
    await page.goto('/preguntas-frecuentes');
    await expect(page.getByRole('heading', { level: 1 })).toContainText('Preguntas frecuentes');
    await expect(page.locator('main article')).toHaveCount(6);
    expect(await clippedElements(page)).toEqual([]);
});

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
