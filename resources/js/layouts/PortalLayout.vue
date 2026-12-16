<script setup lang="ts">
import BrandWordmark from '../components/BrandWordmark.vue'
import { Link, router, usePage } from '@inertiajs/vue3'
import { computed } from 'vue'

interface NavItem {
    href: string
    label: string
    /** Capacidad que debe estar habilitada para mostrar el ítem. */
    capability?: string
}

interface Portal {
    label: string
    items: NavItem[]
}

const page = usePage()

const component = computed(() => page.component ?? '')
const current = computed(() =>
    typeof page.url === 'string' ? page.url.split('?')[0] : '',
)
const user = computed(
    () => (page.props.auth as { user?: { email: string } } | undefined)?.user,
)
const capabilities = computed(
    () =>
        (page.props as { capabilities?: Record<string, boolean> })
            .capabilities ?? {},
)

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
            {
                href: '/merchant/coupons',
                label: 'Cupones',
                capability: 'can_redeem_coupons',
            },
            {
                href: '/merchant/benefits',
                label: 'Beneficios',
                capability: 'can_manage_benefits',
            },
            {
                href: '/merchant/branches',
                label: 'Sucursales',
                capability: 'can_manage_profile',
            },
            {
                href: '/merchant/profile',
                label: 'Perfil',
                capability: 'can_manage_profile',
            },
        ],
    },
}

const portal = computed<Portal | null>(() => {
    const found = portals[component.value.split('/')[0] ?? '']
    if (!found) {
        return null
    }

    return {
        ...found,
        items: found.items.filter(
            (item) =>
                !item.capability ||
                capabilities.value[item.capability] === true,
        ),
    }
})

function isActive(href: string): boolean {
    if (current.value === href) {
        return true
    }

    // Las rutas raíz de cada portal solo se marcan exactas.
    if (href === '/admin' || href === '/organization' || href === '/merchant') {
        return false
    }

    return current.value.startsWith(`${href}/`)
}

function signOut(): void {
    router.post('/logout')
}
</script>

<template>
    <div v-if="portal" class="cm-shell">
        <aside class="cm-sidebar">
            <Link :href="portal.items[0]?.href ?? '/'" class="cm-brand">
                <BrandWordmark :subtitle="portal.label" />
            </Link>

            <nav class="cm-nav" aria-label="Navegación principal">
                <Link
                    v-for="item in portal.items"
                    :key="item.href"
                    :href="item.href"
                    class="cm-nav-item"
                    :aria-current="isActive(item.href) ? 'page' : undefined"
                >
                    {{ item.label }}
                </Link>
            </nav>

            <div class="cm-sidebar-footer">
                <span v-if="user" class="cm-user-email">{{ user.email }}</span>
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

        <main class="cm-main">
            <slot />
        </main>
    </div>

    <slot v-else />
</template>
