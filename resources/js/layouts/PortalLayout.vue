<script setup lang="ts">
import { Link, router, usePage } from '@inertiajs/vue3';
import { computed } from 'vue';

interface NavItem {
    href: string;
    label: string;
}

interface Portal {
    label: string;
    items: NavItem[];
}

const page = usePage();

const component = computed(() => page.component ?? '');
const current = computed(() => (typeof page.url === 'string' ? page.url.split('?')[0] : ''));
const user = computed(() => (page.props.auth as { user?: { email: string } } | undefined)?.user);

const portals: Record<string, Portal> = {
    Admin: {
        label: 'Administración',
        items: [
            { href: '/admin', label: 'Resumen' },
            { href: '/admin/merchants', label: 'Comercios' },
            { href: '/admin/subscriptions', label: 'Suscripciones' },
            { href: '/admin/billing', label: 'Facturación' },
            { href: '/admin/leads', label: 'Solicitudes' },
            { href: '/admin/content', label: 'Contenido público' },
            { href: '/admin/categories', label: 'Categorías' },
            { href: '/admin/benefits', label: 'Beneficios' },
        ],
    },
    Organization: {
        label: 'Empresas',
        items: [
            { href: '/organization', label: 'Resumen' },
            { href: '/organization/members', label: 'Beneficiarios' },
            { href: '/organization/invitations', label: 'Invitaciones' },
            { href: '/organization/enrollment-requests', label: 'Solicitudes' },
            { href: '/organization/subscription', label: 'Suscripción' },
            { href: '/organization/reports', label: 'Informes' },
        ],
    },
    Merchant: {
        label: 'Comercios',
        items: [
            { href: '/merchant', label: 'Resumen' },
            { href: '/merchant/coupons', label: 'Cupones' },
            { href: '/merchant/benefits', label: 'Beneficios' },
            { href: '/merchant/branches', label: 'Sucursales' },
            { href: '/merchant/profile', label: 'Perfil' },
        ],
    },
};

const portal = computed<Portal | null>(() => portals[component.value.split('/')[0] ?? ''] ?? null);

function isActive(href: string): boolean {
    if (current.value === href) {
        return true;
    }

    // Las rutas raíz de cada portal solo se marcan exactas.
    if (href === '/admin' || href === '/organization' || href === '/merchant') {
        return false;
    }

    return current.value.startsWith(`${href}/`);
}

function signOut(): void {
    router.post('/logout');
}
</script>

<template>
    <div v-if="portal" class="cm-shell">
        <aside class="cm-sidebar">
            <Link href="/" class="cm-brand">
                Club Más
                <div class="cm-brand-sub">{{ portal.label }}</div>
            </Link>

            <nav class="cm-nav" aria-label="Navegación principal">
                <Link v-for="item in portal.items" :key="item.href" :href="item.href" class="cm-nav-item"
                    :aria-current="isActive(item.href) ? 'page' : undefined">
                    {{ item.label }}
                </Link>
            </nav>

            <div class="cm-sidebar-footer">
                <span v-if="user" class="cm-user-email">{{ user.email }}</span>
                <button type="button" class="cm-nav-item" @click="signOut">Cerrar sesión</button>
            </div>
        </aside>

        <main class="cm-main">
            <slot />
        </main>
    </div>

    <slot v-else />
</template>
