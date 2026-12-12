<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { reactive } from 'vue';
import PortalLayout from '../../../layouts/PortalLayout.vue';

interface Organization {
    id: number;
    trade_name: string;
    email: string;
}

interface Subscription {
    id: number;
    status: string;
    trial_ends_at: string | null;
    commercial_acceptance_at: string | null;
    accepted_price_per_member: number | null;
    billing_starts_on: string | null;
    cutoff_day: number;
}

interface Row {
    organization: Organization;
    subscription: Subscription | null;
    status: string;
    enabled: boolean;
}

interface Plan {
    id: number;
    organization_id: number | null;
    benefit_program_kind: string | null;
    price_per_member: number;
}

defineProps<{ rows: Row[]; plans: Plan[] }>();

const prices = reactive<Record<number, number>>({});
const kinds = reactive<Record<number, string>>({});

const statusLabels: Record<string, string> = {
    pending: 'Pendiente',
    trialing: 'En prueba',
    active: 'Activa',
    expired: 'Vencida',
    suspended: 'Suspendida',
    cancelled: 'Cancelada',
};

const statusBadges: Record<string, string> = {
    pending: 'cm-badge-warning',
    trialing: 'cm-badge-info',
    active: 'cm-badge-success',
    expired: 'cm-badge-warning',
    suspended: 'cm-badge-warning',
    cancelled: 'cm-badge-danger',
};

function act(organizationID: number, action: string): void {
    router.post(`/admin/subscriptions/${organizationID}/${action}`);
}

function addPlan(organizationID: number): void {
    router.post(`/admin/subscriptions/${organizationID}/pricing`, {
        price_per_member: prices[organizationID] || 0,
        benefit_program_kind: kinds[organizationID] || '',
    });
}

defineOptions({ layout: PortalLayout });
</script>

<template>
    <header class="cm-page-header">
        <div>
            <h1 class="cm-title">Suscripciones</h1>
            <p class="cm-subtitle">Gestioná el estado comercial de cada institución</p>
        </div>
        <div class="cm-toolbar">
            <a href="/admin/leads" class="cm-btn cm-btn-outline">Solicitudes</a>
            <a href="/admin/billing" class="cm-btn cm-btn-outline">Facturación</a>
        </div>
    </header>

    <section class="cm-card">
        <table class="cm-table">
            <thead>
                <tr>
                    <th>Institución</th>
                    <th>Suscripción</th>
                    <th>Acciones</th>
                    <th>Tarifa</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="row in rows" :key="row.organization.id">
                    <td>
                        <strong>{{ row.organization.trade_name }}</strong>
                        <div class="cm-muted">{{ row.organization.email }}</div>
                    </td>
                    <td>
                        <span :class="['cm-badge', statusBadges[row.status] || 'cm-badge-neutral']">
                            {{ statusLabels[row.status] || row.status }}
                        </span>
                        <div v-if="row.subscription?.trial_ends_at" class="cm-muted">
                            Hasta {{ new Date(row.subscription.trial_ends_at).toLocaleDateString('es-PY') }}
                        </div>
                        <div v-if="row.subscription?.billing_starts_on" class="cm-muted">
                            Primer período pago: {{ new Date(row.subscription.billing_starts_on).toLocaleDateString('es-PY') }}
                        </div>
                        <div v-if="row.subscription?.accepted_price_per_member" class="cm-muted">
                            Tarifa acordada: Gs. {{ row.subscription.accepted_price_per_member.toLocaleString('es-PY') }}
                        </div>
                        <div class="cm-muted" :style="{ color: row.enabled ? '#067647' : '#B42318' }">
                            {{ row.enabled ? 'Habilitada' : 'Bloqueada' }}
                        </div>
                    </td>
                    <td>
                        <div class="cm-toolbar">
                            <button v-if="row.status === 'pending'" type="button" class="cm-btn cm-btn-sm cm-btn-success" @click="act(row.organization.id, 'prueba')">Iniciar prueba</button>
                            <button v-if="row.status === 'trialing'" type="button" class="cm-btn cm-btn-sm cm-btn-success" @click="act(row.organization.id, 'aceptar')">Aceptar comercialmente</button>
                            <button v-if="row.enabled" type="button" class="cm-btn cm-btn-sm cm-btn-warning" @click="act(row.organization.id, 'suspender')">Suspender</button>
                            <button v-if="row.status === 'suspended'" type="button" class="cm-btn cm-btn-sm cm-btn-success" @click="act(row.organization.id, 'aceptar')">Reactivar</button>
                            <button v-if="row.status !== 'cancelled'" type="button" class="cm-btn cm-btn-sm cm-btn-danger" @click="act(row.organization.id, 'cancelar')">Cancelar</button>
                        </div>
                    </td>
                    <td>
                        <div class="cm-toolbar">
                            <input v-model.number="prices[row.organization.id]" type="number" min="1" placeholder="Gs. por miembro" class="cm-input" style="max-width: 150px" aria-label="Precio por miembro" />
                            <select v-model="kinds[row.organization.id]" class="cm-input" style="max-width: 130px" aria-label="Programa">
                                <option value="">General</option>
                                <option value="employees">Empleados</option>
                                <option value="customers">Clientes</option>
                                <option value="partners">Socios</option>
                            </select>
                            <button type="button" class="cm-btn cm-btn-sm cm-btn-outline" @click="addPlan(row.organization.id)">Agregar</button>
                        </div>
                    </td>
                </tr>
                <tr v-if="rows.length === 0">
                    <td colspan="4" class="cm-empty">No hay instituciones con suscripción.</td>
                </tr>
            </tbody>
        </table>
    </section>

    <section class="cm-card" style="padding: 22px 0 8px">
        <h2 class="cm-title-sm" style="padding: 0 24px">Tarifas registradas</h2>
        <table class="cm-table" style="margin-top: 14px">
            <thead>
                <tr>
                    <th>Institución</th>
                    <th>Programa</th>
                    <th>Precio</th>
                </tr>
            </thead>
            <tbody>
                <tr v-for="plan in plans" :key="plan.id">
                    <td>{{ plan.organization_id ?? 'General' }}</td>
                    <td>{{ plan.benefit_program_kind ?? 'Todos' }}</td>
                    <td>Gs. {{ plan.price_per_member.toLocaleString('es-PY') }}</td>
                </tr>
                <tr v-if="plans.length === 0">
                    <td colspan="3" class="cm-empty">Sin tarifas propias; se aplica la tarifa general de Gs. 10.000 por miembro.</td>
                </tr>
            </tbody>
        </table>
    </section>
</template>
