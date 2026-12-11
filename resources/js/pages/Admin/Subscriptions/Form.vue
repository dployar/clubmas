<script setup lang="ts">
import { router } from '@inertiajs/vue3';
import { reactive } from 'vue';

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

function act(organizationID: number, action: string) {
    router.post(`/admin/suscripciones/${organizationID}/${action}`);
}

function addPlan(organizationID: number) {
    router.post(`/admin/suscripciones/${organizationID}/tarifas`, {
        price_per_member: prices[organizationID] || 0,
        benefit_program_kind: kinds[organizationID] || '',
    });
}
</script>

<template>
    <main class="min-h-screen bg-gray-50 py-8 px-4 sm:px-6 lg:px-8">
        <div class="mx-auto max-w-6xl space-y-4">
            <div class="flex flex-wrap items-center justify-between gap-3">
                <h1 class="text-2xl font-bold text-green-800">Suscripciones</h1>
                <div class="flex gap-3 text-sm">
                    <a href="/admin/solicitudes" class="text-green-800 hover:underline">Solicitudes</a>
                    <a href="/admin/facturacion" class="text-green-800 hover:underline">Facturación</a>
                </div>
            </div>

            <div class="overflow-hidden rounded-lg bg-white shadow">
                <table class="min-w-full divide-y divide-gray-200 text-sm">
                    <thead class="bg-gray-50 text-left text-gray-600">
                        <tr>
                            <th class="px-4 py-3">Institución</th>
                            <th class="px-4 py-3">Suscripción</th>
                            <th class="px-4 py-3">Acciones</th>
                            <th class="px-4 py-3">Tarifa</th>
                        </tr>
                    </thead>
                    <tbody class="divide-y divide-gray-100 align-top">
                        <tr v-for="row in rows" :key="row.organization.id">
                            <td class="px-4 py-3">
                                <p class="font-medium text-gray-900">{{ row.organization.trade_name }}</p>
                                <p class="text-gray-500">{{ row.organization.email }}</p>
                            </td>
                            <td class="px-4 py-3">
                                <p>{{ statusLabels[row.status] || row.status }}</p>
                                <p v-if="row.subscription?.trial_ends_at" class="text-xs text-gray-500">
                                    Prueba hasta {{ new Date(row.subscription.trial_ends_at).toLocaleDateString('es-PY') }}
                                </p>
                                <p class="text-xs" :class="row.enabled ? 'text-green-700' : 'text-red-600'">
                                    {{ row.enabled ? 'Habilitada' : 'Bloqueada' }}
                                </p>
                            </td>
                            <td class="px-4 py-3">
                                <div class="flex flex-wrap gap-2">
                                    <button v-if="row.status === 'pending'" type="button" class="rounded bg-green-800 px-3 py-1 text-white" @click="act(row.organization.id, 'prueba')">Iniciar prueba</button>
                                    <button v-if="row.status === 'trialing'" type="button" class="rounded bg-green-800 px-3 py-1 text-white" @click="act(row.organization.id, 'aceptar')">Aceptar comercialmente</button>
                                    <button v-if="row.enabled" type="button" class="rounded bg-amber-600 px-3 py-1 text-white" @click="act(row.organization.id, 'suspender')">Suspender</button>
                                    <button v-if="row.status === 'suspended'" type="button" class="rounded bg-green-800 px-3 py-1 text-white" @click="act(row.organization.id, 'aceptar')">Reactivar</button>
                                    <button v-if="row.status !== 'cancelled'" type="button" class="rounded bg-red-700 px-3 py-1 text-white" @click="act(row.organization.id, 'cancelar')">Cancelar</button>
                                </div>
                            </td>
                            <td class="px-4 py-3">
                                <div class="flex flex-wrap gap-2">
                                    <input v-model.number="prices[row.organization.id]" type="number" min="1" placeholder="Gs. por miembro"
                                        class="w-28 rounded border-gray-300 text-sm" />
                                    <select v-model="kinds[row.organization.id]" class="rounded border-gray-300 text-sm">
                                        <option value="">General</option>
                                        <option value="employees">Empleados</option>
                                        <option value="customers">Clientes</option>
                                        <option value="partners">Socios</option>
                                    </select>
                                    <button type="button" class="rounded border border-green-800 px-3 py-1 text-green-800" @click="addPlan(row.organization.id)">
                                        Agregar
                                    </button>
                                </div>
                            </td>
                        </tr>
                    </tbody>
                </table>
            </div>

            <section class="rounded-lg bg-white p-6 shadow">
                <h2 class="font-semibold text-gray-900">Tarifas registradas</h2>
                <table class="mt-3 min-w-full text-sm">
                    <thead class="text-left text-gray-600">
                        <tr><th class="py-2">Institución</th><th class="py-2">Programa</th><th class="py-2">Precio</th></tr>
                    </thead>
                    <tbody class="divide-y">
                        <tr v-for="plan in plans" :key="plan.id">
                            <td class="py-2">{{ plan.organization_id ?? 'General' }}</td>
                            <td class="py-2">{{ plan.benefit_program_kind ?? 'Todos' }}</td>
                            <td class="py-2">Gs. {{ plan.price_per_member.toLocaleString('es-PY') }}</td>
                        </tr>
                        <tr v-if="plans.length === 0"><td colspan="3" class="py-4 text-center text-gray-500">Sin tarifas propias; se aplica Gs. 10.000.</td></tr>
                    </tbody>
                </table>
            </section>
        </div>
    </main>
</template>
