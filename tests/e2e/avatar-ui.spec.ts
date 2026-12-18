import { expect, test } from '@playwright/test';

test.describe.configure({ mode: 'serial' });

async function loginDemo(page: import('@playwright/test').Page, email: string) {
    await page.goto('/login');
    await page.locator('#email').fill(email);
    await page.locator('#password').fill('password');
    await page.getByRole('button', { name: 'Entrar' }).click();
    await page.waitForURL((url) => !url.pathname.startsWith('/login'), { timeout: 15_000 });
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

type Scenario = {
    email: string;
    pagePath: string;
    label: string;
    uploadPath: string;
};

function scenarioFor(project: string): Scenario | null {
    if (project === 'mobile-390') {
        return {
            email: 'beneficiario@clubmas.test',
            pagePath: '/app/profile',
            label: 'Foto de perfil',
            uploadPath: '/app/profile/avatar',
        };
    }
    if (project === 'desktop-1440' || project === 'webkit-mobile-390') {
        return {
            email: 'empresa@clubmas.test',
            pagePath: '/organization',
            label: 'Imagen de la organización',
            uploadPath: '/organization/avatar',
        };
    }
    return null;
}

test('AvatarField permite subir, reemplazar, confirmar eliminación y operar con teclado', async ({ page }, testInfo) => {
    const scenario = scenarioFor(testInfo.project.name);
    if (!scenario) {
        test.skip(true, 'flujo de escritura solo en proyectos seleccionados');
        return;
    }
    if (testInfo.project.name === 'desktop-1440' && process.env.CI) {
        test.skip(true, 'en CI escritura se cubre en mobile-390 y WebKit');
        return;
    }

    await loginDemo(page, scenario.email);
    await page.goto(scenario.pagePath);
    await expect(page.getByRole('heading', { level: 1 })).toBeVisible();

    const section = page.locator('section', { hasText: scenario.label }).first();
    await expect(section).toBeVisible();

    const fileInput = section.locator('input[type="file"]');
    const remove = section.getByRole('button', { name: 'Quitar imagen' });
    if (await remove.isVisible()) {
        await remove.focus();
        await expect(remove).toBeFocused();
        await page.keyboard.press('Enter');
        const confirmExisting = section.getByRole('button', { name: 'Confirmar' });
        await confirmExisting.focus();
        await expect(confirmExisting).toBeFocused();
        await page.keyboard.press('Enter');
        await expect(remove).toBeHidden({ timeout: 15_000 });
        await expect(fileInput).toBeEnabled();
    }

    await expect(fileInput).toHaveAttribute('accept', 'image/jpeg,image/png,image/webp');
    await expect(fileInput).toBeEnabled();
    await fileInput.focus();
    await expect(fileInput).toBeFocused();
    const firstResponse = page.waitForResponse(
        (response) => response.url().includes(scenario.uploadPath) && response.request().method() === 'POST',
        { timeout: 30_000 },
    );
    await fileInput.setInputFiles({
        name: 'sintetica.png',
        mimeType: 'image/png',
        buffer: await syntheticPng(page),
    });
    await firstResponse;
    await expect(section.getByRole('status')).toHaveText('Imagen actualizada.', { timeout: 15_000 });
    await expect(fileInput).toBeEnabled();
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeVisible({ timeout: 15_000 });
    await expect(section.getByText('JPEG, PNG o WebP de hasta 2 MB')).toBeVisible();

    // Reemplazo desde la interfaz.
    const replaceResponse = page.waitForResponse(
        (response) => response.url().includes(scenario.uploadPath) && response.request().method() === 'POST',
        { timeout: 30_000 },
    );
    await fileInput.setInputFiles({
        name: 'sintetica-2.png',
        mimeType: 'image/png',
        buffer: await syntheticPng(page),
    });
    await replaceResponse;
    await expect(section.getByRole('status')).toHaveText('Imagen actualizada.', { timeout: 15_000 });
    await expect(fileInput).toBeEnabled();

    // Eliminación con confirmación usando teclado.
    const removeButton = section.getByRole('button', { name: 'Quitar imagen' });
    await expect(removeButton).toBeEnabled();
    await removeButton.focus();
    await expect(removeButton).toBeFocused();
    await page.keyboard.press('Enter');
    const confirmGroup = section.getByRole('group', { name: 'Confirmar eliminación de imagen' });
    await expect(confirmGroup).toBeVisible();
    const cancel = section.getByRole('button', { name: 'Cancelar' });
    await cancel.focus();
    await expect(cancel).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(confirmGroup).toBeHidden();

    await removeButton.focus();
    await page.keyboard.press('Enter');
    const confirm = section.getByRole('button', { name: 'Confirmar' });
    await confirm.focus();
    await expect(confirm).toBeFocused();
    await page.keyboard.press('Enter');
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeHidden({ timeout: 15_000 });
    await expect(fileInput).toBeEnabled();
});

test('capturas del AvatarField en móvil y escritorio', async ({ page }, testInfo) => {
    test.skip(process.env.AVATAR_CAPTURE !== '1', 'capturas solo bajo demanda local');
    test.skip(
        testInfo.project.name !== 'mobile-390' && testInfo.project.name !== 'desktop-1440',
        'capturas solo en mobile-390 y desktop-1440',
    );

    await loginDemo(page, 'beneficiario@clubmas.test');
    await page.goto('/app/profile');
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
    await section.getByRole('button', { name: 'Quitar imagen' }).click();
    await section.getByRole('button', { name: 'Confirmar' }).click();
    await expect(section.getByRole('button', { name: 'Quitar imagen' })).toBeHidden({ timeout: 15_000 });
});
