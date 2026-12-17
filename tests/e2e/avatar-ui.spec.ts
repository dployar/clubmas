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

async function syntheticPng(page: import('@playwright/test').Page): Promise<Buffer> {
    const dataUrl = await page.evaluate(() => {
        const canvas = document.createElement('canvas');
        canvas.width = 96;
        canvas.height = 96;
        const context = canvas.getContext('2d');
        if (!context) throw new Error('sin canvas');
        context.fillStyle = '#7047c7';
        context.fillRect(0, 0, 96, 96);
        context.fillStyle = '#fbbf24';
        context.fillRect(24, 24, 48, 48);
        return canvas.toDataURL('image/png');
    });
    return Buffer.from(dataUrl.split(',')[1] ?? '', 'base64');
}

test('AvatarField permite subir, confirmar eliminación y muestra estados accesibles', async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'mobile-390', 'flujo de escritura solo en mobile-390');
    await loginDemo(page);
    const section = page.locator('section', { hasText: 'Foto de perfil' }).first();
    await expect(section).toBeVisible();

    // Si quedó una imagen de una ejecución previa, se elimina primero.
    const removeButton = section.getByRole('button', { name: 'Quitar imagen' });
    if (await removeButton.isVisible()) {
        await removeButton.click();
        await section.getByRole('button', { name: 'Confirmar' }).click();
        await expect(removeButton).toBeHidden();
    }

    const fileInput = section.locator('input[type="file"]');
    await expect(fileInput).toHaveAttribute('accept', 'image/jpeg,image/png,image/webp');
    await fileInput.setInputFiles({
        name: 'sintetica.png',
        mimeType: 'image/png',
        buffer: await syntheticPng(page),
    });

    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeVisible({ timeout: 15_000 });
    await expect(section.getByText('JPEG, PNG o WebP de hasta 2 MB')).toBeVisible();

    await section.getByRole('button', { name: 'Quitar imagen' }).click();
    const confirmGroup = section.getByRole('group', { name: 'Confirmar eliminación de imagen' });
    await expect(confirmGroup).toBeVisible();
    await expect(section.getByRole('button', { name: 'Confirmar' })).toBeVisible();
    await expect(section.getByRole('button', { name: 'Cancelar' })).toBeVisible();

    await section.getByRole('button', { name: 'Confirmar' }).click();
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeHidden({ timeout: 15_000 });
    await expect(fileInput).toBeEnabled();
});

test('AvatarField accesible en WebKit móvil', async ({ page }, testInfo) => {
    test.skip(testInfo.project.name !== 'webkit-mobile-390', 'solo WebKit en CI');
    await loginDemo(page);
    const section = page.locator('section', { hasText: 'Foto de perfil' }).first();
    await expect(section).toBeVisible();
    await expect(section.locator('input[type="file"]')).toHaveAttribute('accept', 'image/jpeg,image/png,image/webp');
    await expect(section.getByText('JPEG, PNG o WebP de hasta 2 MB')).toBeVisible();
});

test('capturas del AvatarField en móvil y escritorio', async ({ page }, testInfo) => {
    test.skip(process.env.AVATAR_CAPTURE !== '1', 'capturas solo bajo demanda local');
    test.skip(
        testInfo.project.name !== 'mobile-390' && testInfo.project.name !== 'desktop-1440',
        'capturas solo en mobile-390 y desktop-1440',
    );

    await loginDemo(page);
    const section = page.locator('section', { hasText: 'Foto de perfil' }).first();
    await section.scrollIntoViewIfNeeded();

    const suffix = testInfo.project.name === 'mobile-390' ? 'mobile' : 'desktop';
    const removeButton = section.getByRole('button', { name: 'Quitar imagen' });
    if (!(await removeButton.isVisible())) {
        await section.locator('input[type="file"]').setInputFiles({
            name: 'sintetica.png',
            mimeType: 'image/png',
            buffer: await syntheticPng(page),
        });
        await expect(removeButton).toBeVisible({ timeout: 15_000 });
    }
    await section.screenshot({ path: `docs/reviews/avatars/avatar-field-${suffix}.png` });
    await removeButton.click();
    await expect(section.getByRole('group', { name: 'Confirmar eliminación de imagen' })).toBeVisible();
    await section.screenshot({ path: `docs/reviews/avatars/avatar-confirm-${suffix}.png` });
    await section.getByRole('button', { name: 'Cancelar' }).click();
    // Limpia la imagen para no dejar estado en el usuario demo.
    await section.getByRole('button', { name: 'Quitar imagen' }).click();
    await section.getByRole('button', { name: 'Confirmar' }).click();
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeHidden({ timeout: 15_000 });
});
