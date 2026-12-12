<script setup lang="ts">
import { Link } from '@inertiajs/vue3';
import LogoutButton from '../../components/LogoutButton.vue';

interface PlatformMetrics {
    affiliated_organizations: number;
    trialing_organizations: number;
    paying_organizations: number;
    active_merchants: number;
    enabled_beneficiaries: number;
    active_beneficiaries: number;
    coupons_generated: number;
    coupons_used: number;
    monthly_recurring_revenue: number;
    trial_conversion: number;
    organization_cancellations: number;
}

defineProps<{ metrics: PlatformMetrics }>();

const cards = [
    { key: 'affiliated_organizations', label: 'Empresas afiliadas' },
    { key: 'trialing_organizations', label: 'En prueba' },
    { key: 'paying_organizations', label: 'De pago' },
    { key: 'active_merchants', label: 'Comercios activos' },
    { key: 'enabled_beneficiaries', label: 'Beneficiarios habilitados' },
    { key: 'active_beneficiaries', label: 'Beneficiarios activos' },
    { key: 'coupons_generated', label: 'Cupones generados' },
    { key: 'coupons_used', label: 'Cupones utilizados' },
] as const;

const links = [
    { href: '/admin/merchants', label: 'Comercios' },
    { href: '/admin/subscriptions', label: 'Suscripciones' },
    { href: '/admin/billing', label: 'Facturación' },
    { href: '/admin/leads', label: 'Solicitudes comerciales' },
    { href: '/admin/content', label: 'Contenido público' },
];
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-6xl space-y-6">
            <header class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-green-800">Administración general</h1>
                <LogoutButton />
            </header>

            <section class="grid gap-4 sm:grid-cols-2 lg:grid-cols-4">
                <article v-for="card in cards" :key="card.key" class="rounded-lg bg-white p-5 shadow">
                    <p class="text-sm text-gray-500">{{ card.label }}</p>
                    <p class="mt-2 text-3xl font-bold text-gray-900">{{ metrics[card.key] }}</p>
                </article>
                <article class="rounded-lg bg-white p-5 shadow">
                    <p class="text-sm text-gray-500">Ingresos recurrentes mensuales</p>
                    <p class="mt-2 text-2xl font-bold text-green-700">Gs. {{ metrics.monthly_recurring_revenue.toLocaleString('es-PY') }}</p>
                </article>
                <article class="rounded-lg bg-white p-5 shadow">
                    <p class="text-sm text-gray-500">Conversión de pruebas</p>
                    <p class="mt-2 text-3xl font-bold text-gray-900">{{ metrics.trial_conversion.toFixed(1) }}%</p>
                </article>
                <article class="rounded-lg bg-white p-5 shadow">
                    <p class="text-sm text-gray-500">Cancelaciones empresariales</p>
                    <p class="mt-2 text-3xl font-bold text-red-700">{{ metrics.organization_cancellations }}</p>
                </article>
            </section>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="text-lg font-semibold text-gray-900">Gestión</h2>
                <div class="mt-3 flex flex-wrap gap-2">
                    <Link v-for="link in links" :key="link.href" :href="link.href"
                        class="rounded border px-4 py-2 text-sm text-gray-700 hover:border-green-700 hover:text-green-800">
                        {{ link.label }}
                    </Link>
                </div>
            </section>
        </div>
    </main>
</template>
