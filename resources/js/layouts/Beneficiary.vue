<script setup lang="ts">
import BrandWordmark from '../components/BrandWordmark.vue'
import { Link, router, usePage } from '@inertiajs/vue3'
import { computed } from 'vue'
import Avatar from '../components/Avatar.vue'
import type { AvatarProps } from '../types/avatar'

const page = usePage()
const current = computed(() =>
    typeof page.url === 'string' ? page.url.split('?')[0] : '',
)
const user = computed(
    () => (page.props.auth as { user?: { email: string } } | undefined)?.user,
)
const avatar = computed(
    () =>
        (page.props.auth as { avatar?: AvatarProps } | undefined)?.avatar ??
        null,
)

const links = [
    { href: '/app', label: 'Inicio', icon: '⌂' },
    { href: '/app/benefits', label: 'Beneficios', icon: '◇' },
    { href: '/app/coupons', label: 'Mis cupones', icon: '▣' },
    { href: '/app/favorites', label: 'Favoritos', icon: '♡' },
    { href: '/app/profile', label: 'Perfil', icon: '☺' },
]

function isActive(href: string): boolean {
    if (href === '/app') {
        return current.value === '/app'
    }
    return current.value.startsWith(href)
}

function signOut(): void {
    router.post('/logout')
}
</script>

<template>
    <div class="cm-shell">
        <aside
            class="cm-sidebar"
            style="display: none"
            id="beneficiary-sidebar"
        >
            <Link href="/app" class="cm-brand">
                <BrandWordmark subtitle="Beneficiario" />
            </Link>
            <nav class="cm-nav" aria-label="Navegación principal">
                <Link
                    v-for="link in links"
                    :key="link.href"
                    :href="link.href"
                    class="cm-nav-item"
                    :aria-current="isActive(link.href) ? 'page' : undefined"
                >
                    {{ link.label }}
                </Link>
            </nav>
            <div class="cm-sidebar-footer">
                <div v-if="user" class="flex items-center gap-2">
                    <Avatar :avatar="avatar" size="sm" decorative />
                    <span class="cm-user-email">{{ user.email }}</span>
                </div>
                <UButton
                    type="button"
                    color="neutral"
                    variant="ghost"
                    block
                    class="justify-start"
                    @click="signOut"
                >
                    Cerrar sesión
                </UButton>
            </div>
        </aside>

        <main class="cm-main beneficiary-main">
            <slot />
        </main>

        <nav
            class="fixed inset-x-0 bottom-0 z-20 border-t border-border bg-surface md:hidden"
            aria-label="Navegación principal"
        >
            <div class="grid grid-cols-5">
                <Link
                    v-for="link in links"
                    :key="link.href"
                    :href="link.href"
                    :aria-current="isActive(link.href) ? 'page' : undefined"
                    :class="[
                        'flex flex-col items-center gap-1 py-2 text-xs',
                        isActive(link.href)
                            ? 'font-semibold text-foreground'
                            : 'text-muted-foreground',
                    ]"
                >
                    <span
                        class="text-lg leading-none"
                        :style="
                            isActive(link.href)
                                ? { color: 'var(--color-primary)' }
                                : undefined
                        "
                        >{{ link.icon }}</span
                    >
                    {{ link.label }}
                </Link>
            </div>
        </nav>
    </div>
</template>

<style scoped>
.beneficiary-main {
    padding-bottom: 96px;
}

@media (min-width: 1024px) {
    #beneficiary-sidebar {
        display: flex !important;
    }

    .beneficiary-main {
        padding-bottom: 36px;
    }
}
</style>
