import inertia from '@inertiajs/vite';
import ui from '@nuxt/ui/vite';
import vue from '@vitejs/plugin-vue';
import wgsl from '@vgpu/wgsl/loader-vite';
import laravel from 'laravel-vite-plugin';
import { defineConfig, lazyPlugins } from 'vite-plus';

export default defineConfig({
    lint: {
        ignorePatterns: ['public/**', 'bootstrap/ssr/**', 'storage/**'],
        options: { denyWarnings: true, typeAware: true, typeCheck: true },
    },
    fmt: {
        printWidth: 120,
        tabWidth: 4,
        singleQuote: true,
        ignorePatterns: ['**/*.md', 'resources/views/**'],
    },
    plugins: lazyPlugins(() => [
        laravel({
            input: ['resources/css/app.css', 'resources/css/landing.css', 'resources/js/app.ts', 'resources/js/consent.ts', 'resources/js/pricing.ts'],
            refresh: false,
            detectTls: false,
        }),
        inertia(),
        vue(),
        wgsl(),
        ui({
            router: 'inertia',
            ui: {
                colors: {
                    primary: 'nonify',
                    neutral: 'slate',
                },
            },
            icon: { clientBundle: { scan: true } },
        }),
    ]),
    server: {
        host: 'localhost',
        watch: { ignored: ['**/storage/**'] },
    },
});
