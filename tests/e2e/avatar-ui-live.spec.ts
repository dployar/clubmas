import { expect, test } from '@playwright/test';

test.describe.configure({ mode: 'serial' });

async function loginDemo(page: import('@playwright/test').Page) {
    await page.goto('/login');
    await page.locator('#email').fill('beneficiario@clubmas.test');
    await page.locator('#password').fill('password');
    await page.getByRole('button', { name: 'Entrar' }).click();
    await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 15_000 });
    await page.goto('/app/profile');
    await expect(page.getByRole('heading', { name: 'Perfil', exact: true })).toBeVisible();
}

async function syntheticPng(page: import('@playwright/test').Page, fill: string, accent: string): Promise<Buffer> {
    const dataUrl = await page.evaluate(
        ([primary, secondary]) => {
            const canvas = document.createElement('canvas');
            canvas.width = 160;
            canvas.height = 160;
            const context = canvas.getContext('2d');
            if (!context) throw new Error('sin canvas');
            context.fillStyle = primary;
            context.fillRect(0, 0, 160, 160);
            context.fillStyle = secondary;
            context.fillRect(40, 40, 80, 80);
            return canvas.toDataURL('image/png');
        },
        [fill, accent],
    );
    return Buffer.from(dataUrl.split(',')[1] ?? '', 'base64');
}

async function clearExisting(section: import('@playwright/test').Locator) {
    const remove = section.getByRole('button', { name: 'Quitar imagen' });
    if (await remove.isVisible()) {
        await remove.click();
        await section.getByRole('button', { name: 'Confirmar' }).click();
        await expect(remove).toBeHidden({ timeout: 15_000 });
    }
}

test('CRUD visual de avatar contra Cloudinary Dev', async ({ page }, testInfo) => {
    test.skip(process.env.AVATAR_LIVE !== '1', 'prueba visual live solo con AVATAR_LIVE=1');
    test.skip(
        testInfo.project.name !== 'mobile-390' && testInfo.project.name !== 'desktop-1440',
        'solo mobile-390 y desktop-1440',
    );
    const suffix = testInfo.project.name === 'mobile-390' ? 'mobile' : 'desktop';

    await loginDemo(page);
    const section = page.locator('section', { hasText: 'Foto de perfil' }).first();
    await section.scrollIntoViewIfNeeded();
    await clearExisting(section);
    await section.screenshot({ path: `docs/reviews/avatars/empty-${suffix}.png` });

    const fileInput = section.locator('input[type="file"]');
    const avatarImage = section.locator('img');

    // Create
    await fileInput.setInputFiles({
        name: 'sintetica-1.png',
        mimeType: 'image/png',
        buffer: await syntheticPng(page, '#7047c7', '#fbbf24'),
    });
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeVisible({ timeout: 30_000 });
    await expect(avatarImage).toBeVisible({ timeout: 30_000 });
    await expect
        .poll(async () => avatarImage.getAttribute('src'), { timeout: 30_000 })
        .toContain('res.cloudinary.com');
    await expect
        .poll(async () => avatarImage.getAttribute('src'), { timeout: 30_000 })
        .toContain('nonify/development/users/avatars/');
    const firstSrc = await avatarImage.getAttribute('src');
    await expect
        .poll(async () => avatarImage.evaluate((element) => (element as HTMLImageElement).naturalWidth), { timeout: 30_000 })
        .toBeGreaterThan(0);
    await section.screenshot({ path: `docs/reviews/avatars/created-${suffix}.png` });

    // Update / replace
    const replaceResponse = page.waitForResponse(
        (response) => response.url().includes('/app/profile/avatar') && response.request().method() === 'POST',
        { timeout: 30_000 },
    );
    await fileInput.setInputFiles({
        name: 'sintetica-2.png',
        mimeType: 'image/png',
        buffer: await syntheticPng(page, '#60a5fa', '#f472b6'),
    });
    await replaceResponse;
    await expect
        .poll(async () => avatarImage.getAttribute('src'), { timeout: 30_000 })
        .toContain('nonify/development/users/avatars/');
    await expect
        .poll(async () => avatarImage.getAttribute('src'), { timeout: 30_000 })
        .not.toBe(firstSrc);
    const secondSrc = await avatarImage.getAttribute('src');
    expect(secondSrc).toContain('res.cloudinary.com');
    expect(secondSrc).toContain('nonify/development/users/avatars/');
    await expect
        .poll(async () => avatarImage.evaluate((element) => (element as HTMLImageElement).naturalWidth), { timeout: 30_000 })
        .toBeGreaterThan(0);
    await section.screenshot({ path: `docs/reviews/avatars/replaced-${suffix}.png` });

    // Delete con confirmación
    await section.getByRole('button', { name: 'Quitar imagen' }).click();
    await expect(section.getByRole('group', { name: 'Confirmar eliminación de imagen' })).toBeVisible();
    await section.screenshot({ path: `docs/reviews/avatars/confirm-${suffix}.png` });
    await section.getByRole('button', { name: 'Confirmar' }).click();
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeHidden({ timeout: 30_000 });
    await expect(fileInput).toBeEnabled();
    await section.screenshot({ path: `docs/reviews/avatars/deleted-${suffix}.png` });
});
