<script setup lang="ts">
import { router } from '@inertiajs/vue3'
import PortalLayout from '../../../layouts/PortalLayout.vue'
import { statusLabel } from '../../../lib/labels'
import { formatDate, formatGuaranies } from '../../../lib/format'
import PricingForm from './Form.vue'

interface Organization {
    id: number
    trade_name: string
    email: string
}

interface Subscription {
    id: number
    status: string
    billing_interval: string
    trial_ends_at: string | null
    commercial_acceptance_at: string | null
    contract_ends_on: string | null
    protected_until: string | null
    annual_prepaid_at: string | null
    accepted_price_per_member: number | null
    billing_starts_on: string | null
    cutoff_day: number
}

interface Terms {
    plan_id: number
    minimum_fee: number
    included_members: number
    price_per_member: number
    annual_discount_percent: number
    protection_months: number
    currency: string
}

interface Row {
    organization: Organization
    subscription: Subscription | null
    status: string
    enabled: boolean
    terms: Terms
}

interface Plan {
    id: number
    organization_id: number | null
    benefit_program_kind: string | null
    price_per_member: number
    minimum_fee: number
    included_members: number
    annual_discount_percent: number
    protection_months: number
    currency: string
    notes: string | null
    starts_at: string | null
    ends_at: string | null
}

defineProps<{ rows: Row[]; plans: Plan[]; globalTerms: Terms }>()

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    trialing: 'En prueba',
    active: 'Activa',
    expired: 'Vencida',
    suspended: 'Suspendida',
    cancelled: 'Cancelada',
}

const statusBadges: Record<string, string> = {
    pending: 'cm-badge-warning',
    trialing: 'cm-badge-info',
    active: 'cm-badge-success',
    expired: 'cm-badge-warning',
    suspended: 'cm-badge-warning',
    cancelled: 'cm-badge-danger',
}

function formatGs(amount: number): string {
    return formatGuaranies(amount)
}

function act(organizationID: number, action: string): void {
    router.post(`/admin/subscriptions/${organizationID}/${action}`)
}

function endPlan(planID: number): void {
    router.post(`/admin/pricing/${planID}/end`)
}

function intervalLabel(interval: string | undefined): string {
    return interval === 'annual' ? 'Anual' : 'Mensual'
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Suscripciones</h1>
            <p class="cm-subtitle">
                Gestioná las condiciones comerciales de cada institución
            </p>
        </div>
        <div class="cm-toolbar">
            <a href="/admin/pricing/history" class="cm-btn cm-btn-outline"
                >Historial de tarifas</a
            >
            <a href="/admin/billing" class="cm-btn cm-btn-outline"
                >Facturación</a
            >
        </div>
    </header>

    <PricingForm
        :organization-id="null"
        :terms="globalTerms"
        title="Tarifa base global"
    />

    <section class="cm-card">
        <table class="cm-table">
            <thead>
                <tr>
                    <th>Institución</th>
                    <th>Suscripción</th>
                    <th>Condiciones vigentes</th>
                    <th>Acciones</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="row in rows" :key="row.organization.id">
                    <td>
                        <strong>{{ row.organization.trade_name }}</strong>
                        <div class="cm-muted">{{ row.organization.email }}</div>
                    </td>
                    <td>
                        <span
                            :class="[
                                'cm-badge',
                                statusBadges[row.status] || 'cm-badge-neutral',
                            ]"
                        >
                            {{ statusLabel(row.status) }}
                        </span>
                        <div class="cm-muted">
                            {{
                                intervalLabel(
                                    row.subscription?.billing_interval,
                                )
                            }}
                        </div>
                        <div
                            v-if="row.subscription?.trial_ends_at"
                            class="cm-muted"
                        >
                            Prueba hasta
                            {{ formatDate(row.subscription.trial_ends_at) }}
                        </div>
                        <div
                            v-if="row.subscription?.protected_until"
                            class="cm-muted"
                        >
                            Protegida hasta
                            {{ formatDate(row.subscription.protected_until) }}
                        </div>
                        <div
                            class="cm-muted"
                            :style="{
                                color: row.enabled
                                    ? 'var(--color-success)'
                                    : 'var(--color-danger)',
                            }"
                        >
                            {{ row.enabled ? 'Habilitada' : 'Bloqueada' }}
                        </div>
                    </td>
                    <td>
                        <div>
                            {{ formatGs(row.terms.minimum_fee) }} mínimo ·
                            {{ row.terms.included_members }} incluidos
                        </div>
                        <div class="cm-muted">
                            {{ formatGs(row.terms.price_per_member) }} por
                            adicional
                        </div>
                        <div class="cm-muted">
                            {{ row.terms.annual_discount_percent }}% anual ·
                            {{ row.terms.protection_months }} meses
                        </div>
                    </td>
                    <td>
                        <div class="cm-toolbar">
                            <button
                                v-if="row.status === 'pending'"
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-success"
                                @click="act(row.organization.id, 'trial')"
                            >
                                Iniciar prueba
                            </button>
                            <button
                                v-if="row.status === 'trialing'"
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-success"
                                @click="act(row.organization.id, 'accept')"
                            >
                                Activar contrato firmado
                            </button>
                            <button
                                v-if="
                                    row.subscription?.contract_ends_on &&
                                    row.subscription.commercial_acceptance_at
                                "
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-outline"
                                @click="act(row.organization.id, 'renew')"
                            >
                                Registrar renovación firmada
                            </button>
                            <button
                                v-if="row.enabled"
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-warning"
                                @click="act(row.organization.id, 'suspend')"
                            >
                                Suspender
                            </button>
                            <button
                                v-if="row.status === 'suspended'"
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-success"
                                @click="act(row.organization.id, 'reactivate')"
                            >
                                Reactivar
                            </button>
                            <button
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-outline"
                                @click="
                                    act(row.organization.id, 'annual-payment')
                                "
                            >
                                Registrar pago anual
                            </button>
                            <button
                                v-if="row.status !== 'cancelled'"
                                type="button"
                                class="cm-btn cm-btn-sm cm-btn-danger"
                                @click="act(row.organization.id, 'cancel')"
                            >
                                Cancelar
                            </button>
                        </div>
                    </td>
                </tr>
                <tr v-if="rows.length === 0">
                    <td colspan="4" class="cm-empty">
                        No hay instituciones con suscripción.
                    </td>
                </tr>
            </tbody>
        </table>
    </section>

    <section class="cm-card" style="padding: 22px 0 8px">
        <h2 class="cm-title-sm" style="padding: 0 24px">Versiones de tarifa</h2>
        <table class="cm-table" style="margin-top: 14px">
            <thead>
                <tr>
                    <th>Alcance</th>
                    <th>Programa</th>
                    <th>Mínimo</th>
                    <th>Incluidos</th>
                    <th>Adicional</th>
                    <th>Anual</th>
                    <th>Protección</th>
                    <th>Vigencia</th>
                    <th></th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="plan in plans" :key="plan.id">
                    <td>{{ plan.organization_id ?? 'General' }}</td>
                    <td>{{ plan.benefit_program_kind ?? 'Todos' }}</td>
                    <td>{{ formatGs(plan.minimum_fee) }}</td>
                    <td>{{ plan.included_members }}</td>
                    <td>{{ formatGs(plan.price_per_member) }}</td>
                    <td>{{ plan.annual_discount_percent }}%</td>
                    <td>{{ plan.protection_months }} meses</td>
                    <td>
                        <span v-if="plan.ends_at" class="cm-muted"
                            >Finalizada</span
                        >
                        <span v-else class="cm-badge cm-badge-success"
                            >Vigente</span
                        >
                    </td>
                    <td>
                        <button
                            v-if="!plan.ends_at"
                            type="button"
                            class="cm-btn cm-btn-sm cm-btn-outline"
                            @click="endPlan(plan.id)"
                        >
                            Finalizar
                        </button>
                    </td>
                </tr>
                <tr v-if="plans.length === 0">
                    <td colspan="9" class="cm-empty">
                        Sin tarifas propias; se aplica la configuración inicial.
                    </td>
                </tr>
            </tbody>
        </table>
    </section>

    <section
        v-for="row in rows"
        :key="`form-${row.organization.id}`"
        style="margin-top: 16px"
    >
        <PricingForm
            :organization-id="row.organization.id"
            :terms="row.terms"
            :title="`Acuerdo particular · ${row.organization.trade_name}`"
        />
    </section>
</template>
