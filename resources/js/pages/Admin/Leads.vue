<script setup lang="ts">
import { router } from '@inertiajs/vue3'
import { ref } from 'vue'
import PortalLayout from '../../layouts/PortalLayout.vue'
import { statusLabel } from '../../lib/labels'

interface Lead {
    id: number
    kind: string
    trade_name: string
    legal_name: string
    tax_id: string
    contact_name: string
    position: string | null
    email: string
    phone: string
    source: string | null
    marketing_consent: boolean
    approximate_beneficiaries: number | null
    program_kind: string | null
    message: string | null
    status: string
    rejection_reason: string | null
    created_at: string
}

defineProps<{ leads: Lead[] }>()

const rejecting = ref<number | null>(null)
const reason = ref('')

const statusLabels: Record<string, string> = {
    new: 'Nueva',
    contacted: 'Contactada',
    qualified: 'Calificada',
    demo_scheduled: 'Demo agendada',
    approved: 'Aprobada',
    converted: 'Convertida',
    rejected: 'Rechazada',
    discarded: 'Descartada',
}
const statusBadges: Record<string, string> = {
    new: 'cm-badge-info',
    contacted: 'cm-badge-info',
    qualified: 'cm-badge-info',
    demo_scheduled: 'cm-badge-warning',
    approved: 'cm-badge-success',
    converted: 'cm-badge-success',
    rejected: 'cm-badge-danger',
    discarded: 'cm-badge-neutral',
}
const workflowStatuses = [
    { value: 'new', label: 'Nueva' },
    { value: 'contacted', label: 'Contactada' },
    { value: 'qualified', label: 'Calificada' },
    { value: 'demo_scheduled', label: 'Demo agendada' },
    { value: 'discarded', label: 'Descartada' },
]
const convertibleStatuses = ['new', 'contacted', 'qualified', 'demo_scheduled']

function canConvert(status: string): boolean {
    return convertibleStatuses.includes(status)
}

function changeStatus(id: number, event: Event): void {
    const value = (event.target as HTMLSelectElement).value
    router.post(`/admin/leads/${id}/status`, { status: value })
}

function approve(id: number): void {
    router.post(`/admin/leads/${id}/approve`)
}

function reject(id: number): void {
    router.post(
        `/admin/leads/${id}/reject`,
        { reason: reason.value },
        {
            onSuccess: () => {
                rejecting.value = null
                reason.value = ''
            },
        },
    )
}

defineOptions({ layout: PortalLayout })
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Solicitudes comerciales</h1>
            <p class="cm-subtitle">
                Empresas y comercios que quieren sumarse al club
            </p>
        </div>
        <a href="/admin/content" class="cm-btn cm-btn-outline"
            >Contenido público</a
        >
    </header>

    <section class="cm-card">
        <table class="cm-table">
            <thead>
                <tr>
                    <th>Solicitud</th>
                    <th>Contacto</th>
                    <th>Estado</th>
                    <th style="text-align: right">Acciones</th>
                </tr>
            </thead>
            <tbody>
                <tr
                    v-for="lead in leads"
                    :id="`lead-${lead.id}`"
                    :key="lead.id"
                >
                    <td>
                        <strong>{{ lead.trade_name }}</strong>
                        <div class="cm-muted">
                            {{ lead.legal_name }} · RUC {{ lead.tax_id }}
                        </div>
                        <div class="cm-muted">
                            Tipo:
                            {{
                                lead.kind === 'merchant'
                                    ? 'Comercio'
                                    : 'Empresa'
                            }}
                        </div>
                    </td>
                    <td>
                        <div>{{ lead.contact_name }}</div>
                        <div v-if="lead.position" class="cm-muted">
                            {{ lead.position }}
                        </div>
                        <div class="cm-muted">{{ lead.email }}</div>
                        <div class="cm-muted">{{ lead.phone }}</div>
                        <div v-if="lead.source" class="cm-muted">
                            Origen: {{ lead.source }}
                        </div>
                        <div v-if="lead.marketing_consent" class="cm-muted">
                            Acepta novedades comerciales
                        </div>
                    </td>
                    <td>
                        <span
                            :class="[
                                'cm-badge',
                                statusBadges[lead.status] || 'cm-badge-neutral',
                            ]"
                        >
                            {{ statusLabel(lead.status) }}
                        </span>
                        <div
                            v-if="lead.rejection_reason"
                            class="cm-muted"
                            style="color: var(--color-danger)"
                        >
                            {{ lead.rejection_reason }}
                        </div>
                        <select
                            v-if="
                                canConvert(lead.status) ||
                                lead.status === 'discarded'
                            "
                            class="cm-input"
                            style="margin-top: 8px; max-width: 190px"
                            :value="lead.status"
                            aria-label="Estado comercial"
                            @change="changeStatus(lead.id, $event)"
                        >
                            <option
                                v-for="option in workflowStatuses"
                                :key="option.value"
                                :value="option.value"
                            >
                                {{ option.label }}
                            </option>
                        </select>
                    </td>
                    <td style="text-align: right">
                        <template v-if="canConvert(lead.status)">
                            <div
                                class="cm-toolbar"
                                style="justify-content: flex-end"
                            >
                                <button
                                    type="button"
                                    class="cm-btn cm-btn-sm cm-btn-success"
                                    @click="approve(lead.id)"
                                >
                                    Aprobar
                                </button>
                                <button
                                    type="button"
                                    class="cm-btn cm-btn-sm cm-btn-danger"
                                    @click="rejecting = lead.id"
                                >
                                    Rechazar
                                </button>
                            </div>
                            <div
                                v-if="rejecting === lead.id"
                                class="cm-toolbar"
                                style="
                                    margin-top: 8px;
                                    justify-content: flex-end;
                                "
                            >
                                <input
                                    v-model="reason"
                                    type="text"
                                    placeholder="Motivo"
                                    class="cm-input"
                                    style="max-width: 220px"
                                    aria-label="Motivo de rechazo"
                                />
                                <button
                                    type="button"
                                    class="cm-btn cm-btn-sm cm-btn-danger"
                                    @click="reject(lead.id)"
                                >
                                    Confirmar
                                </button>
                            </div>
                        </template>
                    </td>
                </tr>
                <tr v-if="leads.length === 0">
                    <td colspan="4" class="cm-empty">No hay solicitudes.</td>
                </tr>
            </tbody>
        </table>
    </section>
</template>
