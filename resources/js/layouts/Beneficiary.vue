<script setup lang="ts">
import { Link, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

const page = usePage();
const current = computed(() => (typeof page.url === 'string' ? page.url.split('?')[0] : ''));

const links = [
    { href: '/app', label: 'Inicio', icon: '⌂' },
    { href: '/app/beneficios', label: 'Beneficios', icon: '◇' },
    { href: '/app/cupones', label: 'Mis cupones', icon: '▣' },
    { href: '/app/favoritos', label: 'Favoritos', icon: '♡' },
    { href: '/app/perfil', label: 'Perfil', icon: '☺' },
];

function isActive(href: string): boolean {
    if (href === '/app') {
        return current.value === '/app';
    }
    return current.value.startsWith(href);
}
</script>

<template>
    <div class="min-h-screen bg-gray-50 pb-20 md:pb-0">
        <header class="hidden border-b bg-white md:block">
            <div class="mx-auto flex max-w-6xl items-center justify-between px-6 py-3">
                <Link href="/app" class="text-lg font-bold text-green-800">Club Más</Link>
                <nav class="flex gap-1 text-sm">
                    <Link v-for="link in links" :key="link.href" :href="link.href"
                        :aria-current="isActive(link.href) ? 'page' : undefined"
                        :class="['rounded px-3 py-2', isActive(link.href) ? 'bg-green-50 font-medium text-green-800' : 'text-gray-600 hover:bg-gray-50']">
                        {{ link.label }}
                    </Link>
                </nav>
            </div>
        </header>

        <slot />

        <nav class="fixed inset-x-0 bottom-0 z-20 border-t bg-white md:hidden">
            <div class="grid grid-cols-5">
                <Link v-for="link in links" :key="link.href" :href="link.href"
                    :aria-current="isActive(link.href) ? 'page' : undefined"
                    :class="['flex flex-col items-center gap-1 py-2 text-xs', isActive(link.href) ? 'text-green-800' : 'text-gray-500']">
                    <span class="text-lg leading-none">{{ link.icon }}</span>
                    {{ link.label }}
                </Link>
            </div>
        </nav>
    </div>
</template>
