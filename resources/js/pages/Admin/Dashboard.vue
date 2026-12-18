<script setup lang="ts">
import PortalLayout from '../../layouts/PortalLayout.vue'
import { formatGuaranies } from '../../lib/format'

interface PlatformMetrics {
    affiliated_organizations: number
    trialing_organizations: number
    paying_organizations: number
    active_merchants: number
    enabled_beneficiaries: number
    active_beneficiaries: number
    coupons_generated: number
    coupons_used: number
    monthly_recurring_revenue: number
    trial_conversion: number
    organization_cancellations: number
}

defineProps<{ metrics: PlatformMetrics }>()

const cards = [
    { key: 'affiliated_organizations', label: 'Empresas afiliadas' },
    { key: 'trialing_organizations', label: 'En prueba' },
    { key: 'paying_organizations', label: 'De pago' },
    { key: 'active_merchants', label: 'Comercios activos' },
    { key: 'enabled_beneficiaries', label: 'Beneficiarios habilitados' },
    { key: 'active_beneficiaries', label: 'Beneficiarios activos' },
    { key: 'coupons_generated', label: 'Cupones generados' },
    { key: 'coupons_used', label: 'Cupones utilizados' },
] as const

const quickLinks = [
    { href: '/admin/merchants', label: 'Comercios' },
    { href: '/admin/subscriptions', label: 'Suscripciones' },
    { href: '/admin/billing', label: 'Facturación' },
    { href: '/admin/leads', label: 'Solicitudes comerciales' },
    { href: '/admin/content', label: 'Contenido público' },
]

function exportReport(): void {
    window.print()
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Administración general</h1>
            <p class="cm-subtitle">
                Estado de la plataforma, empresas y comercios
            </p>
        </div>
        <button type="button" class="cm-btn" @click="exportReport">
            Exportar reporte
        </button>
    </header>

    <section
        class="cm-grid"
        style="grid-template-columns: repeat(auto-fit, minmax(180px, 1fr))"
    >
        <article v-for="card in cards" :key="card.key" class="cm-stat">
            <span class="cm-stat-label">{{ card.label }}</span>
            <span class="cm-stat-value">{{ metrics[card.key] }}</span>
        </article>
    </section>

    <section
        class="cm-grid"
        style="grid-template-columns: repeat(auto-fit, minmax(220px, 1fr))"
    >
        <article class="cm-stat">
            <span class="cm-stat-label">Ingresos recurrentes mensuales</span>
            <span
                class="cm-stat-value"
                style="color: var(--color-primary); font-size: 28px"
            >
                {{ formatGuaranies(metrics.monthly_recurring_revenue) }}</span
            >
        </article>
        <article class="cm-stat">
            <span class="cm-stat-label">Conversión de pruebas</span>
            <span class="cm-stat-value"
                >{{ metrics.trial_conversion.toFixed(1) }}%</span
            >
        </article>
        <article class="cm-stat">
            <span class="cm-stat-label">Cancelaciones empresariales</span>
            <span class="cm-stat-value" style="color: var(--color-danger)">{{
                metrics.organization_cancellations
            }}</span>
        </article>
    </section>

    <section
        class="cm-card cm-card-body"
        style="display: flex; flex-direction: column; gap: 14px"
    >
        <h2 class="cm-title-sm">Accesos rápidos</h2>
        <div class="cm-toolbar">
            <a
                v-for="link in quickLinks"
                :key="link.href"
                :href="link.href"
                class="cm-btn cm-btn-outline"
                >{{ link.label }}</a
            >
        </div>
    </section>
</template>
