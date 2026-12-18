<script setup lang="ts">
import PortalLayout from '../../../layouts/PortalLayout.vue'
import {
    formatDate as formatCalendarDate,
    formatGuaranies,
} from '../../../lib/format'
import { programKindLabel } from '../../../lib/labels'

interface Plan {
    id: number
    organization_id: number | null
    benefit_program_kind: string | null
    minimum_fee: number
    included_members: number
    price_per_member: number
    annual_discount_percent: number
    protection_months: number
    currency: string
    notes: string | null
    starts_at: string | null
    ends_at: string | null
    created_by: number | null
}

interface Paginator {
    data: Plan[]
    current_page: number
    last_page: number
    prev_page_url: string | null
    next_page_url: string | null
    total: number
}

defineProps<{ plans: Paginator }>()

function formatGs(amount: number): string {
    return formatGuaranies(amount)
}

function formatPlanDate(value: string | null): string {
    return formatCalendarDate(value)
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Historial de tarifas</h1>
            <p class="cm-subtitle">
                Versiones registradas, con su vigencia y valores
            </p>
        </div>
        <div class="cm-toolbar">
            <a href="/admin/subscriptions" class="cm-btn cm-btn-outline"
                >Volver a suscripciones</a
            >
        </div>
    </header>

    <section class="cm-card">
        <table class="cm-table">
            <thead>
                <tr>
                    <th>Estado</th>
                    <th>Alcance</th>
                    <th>Programa</th>
                    <th>Mínimo</th>
                    <th>Incluidos</th>
                    <th>Adicional</th>
                    <th>Anual</th>
                    <th>Protección</th>
                    <th>Desde</th>
                    <th>Hasta</th>
                    <th>Motivo</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="plan in plans.data" :key="plan.id">
                    <td>{{ plan.ends_at ? 'Histórica' : 'Vigente' }}</td>
                    <td>
                        {{
                            plan.organization_id
                                ? 'Institución específica'
                                : 'General'
                        }}
                    </td>
                    <td>{{ programKindLabel(plan.benefit_program_kind) }}</td>
                    <td>{{ formatGs(plan.minimum_fee) }}</td>
                    <td>{{ plan.included_members }}</td>
                    <td>{{ formatGs(plan.price_per_member) }}</td>
                    <td>{{ plan.annual_discount_percent }}%</td>
                    <td>{{ plan.protection_months }} meses</td>
                    <td>{{ formatPlanDate(plan.starts_at) }}</td>
                    <td>
                        {{
                            plan.ends_at
                                ? formatPlanDate(plan.ends_at)
                                : 'Sin fecha de fin'
                        }}
                    </td>
                    <td>{{ plan.notes ?? '—' }}</td>
                </tr>
                <tr v-if="plans.data.length === 0">
                    <td colspan="11" class="cm-empty">
                        Todavía no hay versiones de tarifa.
                    </td>
                </tr>
            </tbody>
        </table>

        <div class="cm-toolbar" style="padding: 16px 24px">
            <a
                v-if="plans.prev_page_url"
                :href="plans.prev_page_url"
                class="cm-btn cm-btn-sm cm-btn-outline"
                >Anterior</a
            >
            <span class="cm-muted"
                >Página {{ plans.current_page }} de {{ plans.last_page }}</span
            >
            <a
                v-if="plans.next_page_url"
                :href="plans.next_page_url"
                class="cm-btn cm-btn-sm cm-btn-outline"
                >Siguiente</a
            >
        </div>
    </section>
</template>
