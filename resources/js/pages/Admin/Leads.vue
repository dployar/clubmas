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
    email: string
    phone: string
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
    approved: 'Aprobada',
    rejected: 'Rechazada',
}
const statusBadges: Record<string, string> = {
    new: 'cm-badge-info',
    approved: 'cm-badge-success',
    rejected: 'cm-badge-danger',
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
                <tr v-for="lead in leads" :key="lead.id">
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
                        <div class="cm-muted">{{ lead.email }}</div>
                        <div class="cm-muted">{{ lead.phone }}</div>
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
                    </td>
                    <td style="text-align: right">
                        <template v-if="lead.status === 'new'">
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
